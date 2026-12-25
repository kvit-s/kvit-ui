package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"syscall"
	"time"

	"github.com/kvit-s/kvit-ui/cmd/testroom/testlist"
)

var (
	// stopAfter is how long after their time limit tests that did not end themselves are
	// told to, and ended after as long again. go test does the same a minute after its own
	// limit, which with testroom is much later.
	stopAfter = 20 * time.Second
	// outputAfter is how long the output is read on after the test program ended, when
	// something it started still holds it open.
	outputAfter = time.Minute
)

// memory is what testroom knows of the memory for its tests. It is nil where there is no
// limit to read.
type memory interface {
	// enter returns once the test program may start, or with an error when a signal came
	// or the time is over; the zero time is never over.
	enter(stop <-chan os.Signal, until time.Time) error
	// watch returns once the test program has ended, and reports whether it ended it so
	// that it gives its memory back.
	watch(process *os.Process) (gaveBack bool)
	// endLeftovers ends what the test program had started, after watch ended it.
	endLeftovers()
	// wasShort reports whether memory was short a moment ago.
	wasShort(now time.Time) bool
	// ended says that the test program ended, and whether its tests passed.
	ended(state *os.ProcessState, passed bool)
	close()
}

// run is one call of testroom: a test program, which starts again when it had to give its
// memory back.
type run struct {
	args   []string
	limit  time.Duration
	began  time.Time
	memory memory
	stop   chan os.Signal
	// out is where the tests' output goes, and notes what testroom says itself.
	out, notes io.Writer
	// killed says that something else ended the tests while memory was short.
	killed bool
}

func (r *run) run() int {
	if r.memory == nil {
		code, _ := r.once()
		return code
	}
	defer r.memory.close()
	var until time.Time
	if whole := goLimit(r.args); whole > 0 {
		until = r.began.Add(whole)
	}
	for {
		came := time.Now()
		if err := r.memory.enter(r.stop, until); err != nil {
			r.note("%v", err)
			return 1
		}
		if waited := time.Since(came); waited > time.Second {
			r.note("the tests waited %s for memory", short(waited))
		}
		if code, again := r.once(); !again {
			return code
		}
	}
}

func (r *run) note(format string, args ...any) {
	fmt.Fprintf(r.notes, "testroom: "+format+"\n", args...)
}

// once runs the test program to its end, and returns the exit code to pass on, or again
// when it was ended for its memory and has to start again.
func (r *run) once() (code int, again bool) {
	limit, cut := timeLimit(r.args, r.limit, time.Since(r.began))
	args := keepResult(withLimit(r.args, limit))

	env, scratch := append(os.Environ(), testlist.Inside+"=1"), ""
	if r.memory != nil {
		scratch = makeScratch()
	}
	if scratch != "" {
		env = append(env, "TMPDIR="+scratch)
	}

	// Without a look at the memory the output goes straight on. Otherwise it is kept until
	// the end, so that tests that start again print once, and a reader sees no result of
	// tests that did not finish.
	var kept bytes.Buffer
	var output *os.File
	copied := make(chan struct{})
	stdout, stderr := os.Stdout, os.Stderr
	if r.memory != nil {
		into := io.Writer(&kept)
		if printsAsItGoes(args) {
			into = r.out
		}
		reader, writer, err := os.Pipe()
		if err != nil {
			clearScratch(scratch, true)
			r.note("%v", err)
			return 1, false
		}
		output, stdout, stderr = reader, writer, writer
		go func() {
			defer close(copied)
			_, _ = io.Copy(into, reader)
		}()
	}

	// On Linux the test program ends when the thread that started it does, so this one
	// stays for as long as the program runs.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	cmd, err := start(args, env, stdout, stderr)
	if r.memory != nil {
		stdout.Close()
		defer output.Close()
	}
	if err != nil {
		clearScratch(scratch, true)
		r.note("%v", err)
		return 1, false
	}

	began := time.Now()
	watched := make(chan bool, 1)
	if r.memory != nil {
		go func() { watched <- r.memory.watch(cmd.Process) }()
	} else {
		watched <- false
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	var over <-chan time.Time
	if limit > 0 && !runsOn(args) {
		over = time.After(limit + stopAfter)
	}
	stopped, late := false, false
	for running := true; running; {
		select {
		case err = <-done:
			running = false
		case s := <-r.stop:
			stopped = true
			_ = cmd.Process.Signal(s)
		case <-over:
			if late || cmd.Process.Signal(syscall.SIGQUIT) != nil {
				_ = cmd.Process.Kill()
			}
			late = true
			over = time.After(stopAfter)
		}
	}
	lasted := time.Since(began)
	gaveBack := <-watched
	if gaveBack {
		r.memory.endLeftovers()
	}

	complete := true
	if r.memory != nil {
		select {
		case <-copied:
		case <-time.After(outputAfter):
			complete = false
			_ = output.SetReadDeadline(time.Now())
			<-copied
		}
		r.memory.ended(cmd.ProcessState, err == nil)
	}
	if gaveBack && err != nil && !stopped && !late {
		clearScratch(scratch, true)
		r.note("memory ran short, so the tests were ended after %s, to start again when there is room", short(lasted))
		return 0, true
	}
	signal := endedBy(cmd.ProcessState)
	if signal == syscall.SIGKILL && !stopped && !late && !r.killed && !printsAsItGoes(args) && r.memory != nil && r.memory.wasShort(time.Now()) {
		// Kvit Works and Linux end large programs too when memory is short.
		r.killed = true
		clearScratch(scratch, true)
		r.note("something else ended the tests after %s while memory was short, so they start again when there is room", short(lasted))
		return 0, true
	}

	_, _ = r.out.Write(kept.Bytes())
	if left := clearScratch(scratch, err == nil); left != "" {
		r.note("what the failed tests left of their temporary files is in %s", left)
	}
	if late {
		r.note("the tests did not end at their time limit of %s, so testroom ended them", limit)
	}
	if err != nil && cut && lasted >= limit {
		r.note("the wait for memory left the tests %s of go test's time limit; give go test a longer -timeout", short(limit))
	}
	if !complete {
		r.note("something the tests started still held their output open %s after they ended", outputAfter)
	}
	switch {
	case signal != 0:
		r.note("the tests were ended by a signal: %v", signal)
		return 128 + int(signal), false
	case err != nil:
		return max(1, cmd.ProcessState.ExitCode()), false
	case !complete:
		return 1, false
	}
	return 0, false
}

// start starts the test program. While go test starts others, one of those can hold the
// file go test has just written open for a moment, and the system then refuses to run it.
func start(args, env []string, stdout, stderr *os.File) (*exec.Cmd, error) {
	for try := 1; ; try++ {
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Env = env
		cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, stdout, stderr
		cmd.SysProcAttr = attributes()
		err := cmd.Start()
		if errors.Is(err, syscall.ETXTBSY) && try < 20 {
			time.Sleep(50 * time.Millisecond)
			continue
		}
		return cmd, err
	}
}

// endedBy is the signal that ended a program, 0 when it ended itself.
func endedBy(state *os.ProcessState) syscall.Signal {
	if status, ok := state.Sys().(syscall.WaitStatus); ok && status.Signaled() {
		return status.Signal()
	}
	return 0
}

// makeScratch makes a folder for the test program's temporary files, "" when it cannot.
// Where /tmp is a folder in memory, what a program that is ended leaves there keeps its
// memory, so testroom has to know what to remove. The name is short because the path of a
// Unix socket, which tests make there, can have no more than 107 bytes. It is not "tr" and
// a number: Kvit Works' test runner names its own folders so, and removes each one there
// that no runner has locked.
func makeScratch() string {
	for i := range int64(10000) {
		folder := filepath.Join(os.TempDir(), "room"+strconv.FormatInt(i, 36))
		err := os.Mkdir(folder, 0o700)
		if err == nil {
			return folder
		}
		if !errors.Is(err, os.ErrExist) {
			break
		}
	}
	return ""
}

// clearScratch removes the folder with all that is in it, or only when it is empty, and
// returns its path when it is still there. What failed tests left may say why they did.
func clearScratch(folder string, all bool) string {
	if folder == "" {
		return ""
	}
	if all {
		_ = os.RemoveAll(folder)
		return ""
	}
	if os.Remove(folder) != nil {
		return folder
	}
	return ""
}

// short is a length of time to the second.
func short(d time.Duration) string { return d.Round(time.Second).String() }
