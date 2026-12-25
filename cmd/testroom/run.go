package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/kvit-s/kvit-ui/cmd/testroom/testlist"
)

var (
	// stopAfter is how long after their time limit tests that did not end themselves are
	// told to, and ended after as long again. go test does the same a minute after its own
	// limit, which with testroom is much later.
	stopAfter = 20 * time.Second
	// killAfter is how long after a signal such as SIGTERM the tests are ended when they
	// go on: the code they test may take that signal itself. Another program has as long
	// after its time limit.
	killAfter = 2 * time.Second
	// outputAfter is how long the output is read on after the test program ended, when
	// something it started still holds it open.
	outputAfter = time.Minute
)

// markVariable is the environment variable by which testroom finds what the tests started
// (endStarted). It has a mark for each testroom that the program is in, so that one also
// finds what a testroom among its tests started.
const markVariable = "TESTROOM_MARKS"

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

// stoppedWaiting says that a signal came before there was memory for the program.
type stoppedWaiting struct{ by os.Signal }

func (s stoppedWaiting) Error() string {
	return fmt.Sprintf("a signal ended testroom while it waited for memory: %v", s.by)
}

// run is one call of testroom: a test program of Go's, or another program, which starts
// again when it had to give its memory back.
type run struct {
	args []string
	// command is the command line of a program that is not a test program, "" for one that
	// is. Such a program does not end itself at the time limit.
	command string
	limit   time.Duration
	began   time.Time
	memory  memory
	stop    chan os.Signal
	// out is where the tests' output goes, and notes what testroom says itself.
	out, notes io.Writer
	// killed says that something else ended the tests while memory was short.
	killed bool
	// stopped is the signal that ended the run, nil when none did.
	stopped os.Signal
}

// what is what testroom calls the program in its notes.
func (r *run) what() string {
	const longest = 60
	if r.command == "" {
		return "the tests"
	}
	if letters := []rune(r.command); len(letters) > longest {
		return string(letters[:longest]) + "…"
	}
	return r.command
}

func (r *run) run() int {
	if ended := removeKilled(testsFilesIn()); ended > 0 {
		r.note("%s", endedKilled(ended))
	}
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
			if s, ok := errors.AsType[stoppedWaiting](err); ok {
				r.stopped = s.by
				return signalCode(s.by)
			}
			return 1
		}
		if waited := time.Since(came); waited > time.Second {
			r.note("%s waited %s for memory", r.what(), short(waited))
		}
		if code, again := r.once(); !again {
			return code
		}
	}
}

func (r *run) note(format string, args ...any) {
	fmt.Fprintf(r.notes, "testroom: "+format+"\n", args...)
}

// once runs the program to its end, and returns the exit code to pass on, or again when it
// was ended for its memory and has to start again.
func (r *run) once() (code int, again bool) {
	args, limit, cut := r.args, r.limit, false
	// Tests end themselves at their limit, and are told to when they are late. Another
	// program is told at the limit.
	lateAfter, killLate, late := limit, killAfter, false
	tell := syscall.SIGTERM
	if r.command == "" {
		limit, cut = timeLimit(args, r.limit, time.Since(r.began))
		args = keepResult(withLimit(args, limit))
		lateAfter, killLate, tell = limit+stopAfter, stopAfter, syscall.SIGQUIT
	}

	mark := fmt.Sprintf("%d-%d", os.Getpid(), time.Now().UnixNano())
	env := append(os.Environ(), testlist.Inside+"=1", markVariable+"="+os.Getenv(markVariable)+" "+mark)
	var files *scratch
	if r.memory != nil {
		files = makeScratch(testsFilesIn(), mark)
	}
	folder := ""
	if files != nil {
		folder = files.path
		// Tests would put their temporary files in GOTMPDIR where it is set.
		env = slices.DeleteFunc(env, func(v string) bool { return strings.HasPrefix(v, "GOTMPDIR=") })
		env = append(env, "TMPDIR="+folder)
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
			files.clear(true)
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
		files.clear(true)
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
		over = time.After(lateAfter)
	}
	var kill <-chan time.Time
	var stopped os.Signal
	for running := true; running; {
		select {
		case err = <-done:
			running = false
		case s := <-r.stop:
			if stopped == nil {
				stopped, kill = s, time.After(killAfter)
				// What the tests started comes to testroom when they end (endStarted).
				adoptOrphans(true)
			}
			_ = cmd.Process.Signal(s)
		case <-kill:
			_ = cmd.Process.Kill()
		case <-over:
			adoptOrphans(true)
			if late || cmd.Process.Signal(tell) != nil {
				_ = cmd.Process.Kill()
			}
			late = true
			over = time.After(killLate)
		}
	}
	lasted := time.Since(began)
	gaveBack := <-watched
	if gaveBack {
		r.memory.endLeftovers()
	}
	if s := endedBy(cmd.ProcessState); !late && (s == syscall.SIGINT || s == syscall.SIGTERM || s == syscall.SIGHUP) {
		// Ctrl+C reaches the tests too, which can end before testroom has the signal.
		stopped = s
	}
	if stopped == nil {
		// A program that takes Ctrl+C itself, as npx does, can end before testroom has seen
		// the signal.
		select {
		case stopped = <-r.stop:
		default:
		}
	}
	readOn := outputAfter
	if gaveBack || stopped != nil || late {
		endStarted(mark, folder)
		readOn = min(readOn, time.Second)
	}

	complete := true
	if r.memory != nil {
		given := time.After(readOn)
		for reading := true; reading; {
			select {
			case <-copied:
				reading = false
			case stopped = <-r.stop:
				endStarted(mark, folder)
				given = time.After(time.Second)
			case <-given:
				complete, reading = false, false
				_ = output.SetReadDeadline(time.Now())
				<-copied
			}
		}
		r.memory.ended(cmd.ProcessState, err == nil)
	}
	if gaveBack && err != nil && stopped == nil && !late {
		files.clear(true)
		r.note("memory ran short, so testroom ended %s after %s, to start again when there is room", r.what(), short(lasted))
		return 0, true
	}
	signal := endedBy(cmd.ProcessState)
	if signal == syscall.SIGKILL && stopped == nil && !late && !r.killed && !printsAsItGoes(args) && r.memory != nil && r.memory.wasShort(time.Now()) {
		// Kvit Works and Linux end large programs too when memory is short.
		r.killed = true
		endStarted(mark, folder)
		files.clear(true)
		r.note("something else ended %s after %s while memory was short, and testroom starts again when there is room", r.what(), short(lasted))
		return 0, true
	}

	_, _ = r.out.Write(kept.Bytes())
	// Nobody looks for why tests failed that were stopped. SIGQUIT is for finding out what
	// tests are doing, and go test sends it to tests that hang. Another program leaves
	// things there that do not say why it failed, such as npm its cache.
	if left := files.clear(err == nil || stopped != nil && stopped != syscall.SIGQUIT || r.command != ""); left != "" {
		r.note("what the failed tests left of their temporary files is in %s", left)
	}
	if late {
		r.note("the time limit of %s was over, so testroom ended %s", limit, r.what())
	}
	if err != nil && cut && lasted >= limit {
		r.note("the wait for memory left the tests %s of go test's time limit; give go test a longer -timeout", short(limit))
	}
	if !complete {
		r.note("something that %s started still held the output open %s after the end", r.what(), readOn)
	}
	r.stopped = stopped
	switch {
	case signal != 0:
		if !late {
			r.note("a signal ended %s: %v", r.what(), signal)
		}
		return signalCode(signal), false
	case stopped != nil && r.command != "":
		return signalCode(stopped), false
	case err != nil || late:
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

// signalCode is the exit code for something that a signal ended, as shells have it.
func signalCode(s os.Signal) int {
	if s, ok := s.(syscall.Signal); ok {
		return 128 + int(s)
	}
	return 1
}

// short is a length of time to the second.
func short(d time.Duration) string { return d.Round(time.Second).String() }
