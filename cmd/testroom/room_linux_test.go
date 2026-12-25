package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

// place is a place on the list whose answers the test sets.
type place struct {
	starts, giveBack atomic.Bool
	pid              int
	needs, most      int64
}

func (p *place) TryStart(time.Time) bool  { return p.starts.Load() }
func (p *place) Follow(pid int)           { p.pid = pid }
func (p *place) Look(time.Time) bool      { return p.giveBack.Load() }
func (p *place) Most() int64              { return p.most }
func (p *place) WasShort(time.Time) bool  { return false }
func (p *place) NeedsAtLeast(bytes int64) { p.needs = bytes }
func (p *place) Close()                   {}

func TestTheWaitEndsWithTheTimeOrASignal(t *testing.T) {
	on := &place{}
	r := &room{entry: on}
	if err := r.enter(nil, time.Now().Add(-time.Second)); err == nil || !strings.Contains(err.Error(), "longer -timeout") {
		t.Errorf("after the time: %v", err)
	}
	stop := make(chan os.Signal, 1)
	stop <- syscall.SIGTERM
	if err := r.enter(stop, time.Time{}); err == nil || !strings.Contains(err.Error(), "terminated") {
		t.Errorf("after a signal: %v", err)
	}
	time.AfterFunc(100*time.Millisecond, func() { on.starts.Store(true) })
	if err := r.enter(nil, time.Now().Add(time.Minute)); err != nil {
		t.Errorf("once there is room: %v", err)
	}
}

func TestWhatAPackageHeldIsRemembered(t *testing.T) {
	const mb = 1 << 20
	folder := t.TempDir()
	cmd := exec.Command("true")
	if err := cmd.Run(); err != nil {
		t.Skip(err)
	}
	held := cmd.ProcessState.SysUsage().(*syscall.Rusage).Maxrss * 1024
	needs := func(before int64, passed bool, args ...string) int64 {
		if before != 0 {
			newRoom(folder, []string{"a.test"}).remember(before)
		}
		on, r := &place{}, newRoom(folder, append([]string{"a.test"}, args...))
		r.entry = on
		r.ended(cmd.ProcessState, passed)
		if on.needs != held {
			t.Errorf("the others are told that it held %d, want %d", on.needs, held)
		}
		return newRoom(folder, []string{"a.test"}).needs
	}
	if r := newRoom(folder, []string{"a.test"}); r.needs != unknownNeeds {
		t.Errorf("a package not seen before needs %d", r.needs)
	}
	if got := needs(0, false); got != held {
		t.Errorf("after a first run that failed: %d, want %d", got, held)
	}
	if got := needs(700*mb, true); got != held {
		t.Errorf("after whole tests that held less: %d, want %d", got, held)
	}
	if got := needs(700*mb, false); got != 700*mb {
		t.Errorf("after tests that failed: %d", got)
	}
	if got := needs(700*mb, true, "-test.run=TestA"); got != 630*mb {
		t.Errorf("after some of the tests: %d", got)
	}
	if got := needs(1, true, "-test.run=TestA"); got != held {
		t.Errorf("after some of the tests, which held more: %d, want %d", got, held)
	}
	if left, _ := filepath.Glob(folder + "/new-*"); len(left) != 0 {
		t.Errorf("left behind: %v", left)
	}
}

func TestWhatATestProgramStartedIsEndedWithIt(t *testing.T) {
	on := &place{}
	on.giveBack.Store(true)
	r := &room{entry: on}

	args := playing(t, "start=1m,sleep=1m")
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	cmd, err := start(args, os.Environ(), writer, writer)
	writer.Close()
	if err != nil {
		t.Fatal(err)
	}
	said := ""
	buf := make([]byte, 1<<10)
	for !strings.Contains(said, "started process") || !strings.HasSuffix(said, "\n") {
		n, err := reader.Read(buf)
		if err != nil {
			t.Fatal(err)
		}
		said += string(buf[:n])
	}
	_, number, _ := strings.Cut(said, "started process ")
	number, _, _ = strings.Cut(number, "\n") // The started one says something too.
	pid, err := strconv.Atoi(number)
	if err != nil {
		t.Fatalf("%q", said)
	}
	if !r.watch(cmd.Process) {
		t.Fatal("it was not ended")
	}
	if err := cmd.Wait(); err == nil {
		t.Fatal("it ended by itself")
	}
	if on.pid != cmd.Process.Pid {
		t.Errorf("process %d was followed, not %d", on.pid, cmd.Process.Pid)
	}
	r.endLeftovers()
	if err := syscall.Kill(pid, 0); err != syscall.ESRCH {
		_ = syscall.Kill(pid, syscall.SIGKILL)
		t.Fatalf("what it started goes on: %v", err)
	}
}

// Ctrl+C ends the tests themselves, often before testroom has the signal.
func TestWhatStoppedTestsStartedIsEnded(t *testing.T) {
	var out, noted bytes.Buffer
	r := &run{args: playing(t, "start=1m,sleep=1m"), began: time.Now(), memory: &endsBySignal{&pretend{}}, stop: make(chan os.Signal, 1), out: &out, notes: &noted}
	if code := r.run(); code != 128+2 {
		t.Fatalf("exit code %d, notes %q", code, noted.String())
	}
	_, after, _ := strings.Cut(out.String(), "started process ")
	number, _, _ := strings.Cut(after, "\n")
	pid, err := strconv.Atoi(number)
	if err != nil {
		t.Fatalf("%q", out.String())
	}
	status, err := os.ReadFile(fmt.Sprintf("/proc/%d/status", pid))
	if err == nil && !strings.Contains(string(status), "State:\tZ") {
		_ = syscall.Kill(pid, syscall.SIGKILL)
		t.Fatal("what they started goes on")
	}
}

// endsBySignal is a memory that interrupts the test program once it has started another.
type endsBySignal struct{ *pretend }

func (e *endsBySignal) watch(process *os.Process) bool {
	within(10*time.Second, func() bool {
		started, _ := filepath.Glob(fmt.Sprintf("/proc/%d/task/*/children", process.Pid))
		return slices.ContainsFunc(started, func(list string) bool {
			text, _ := os.ReadFile(list)
			return len(text) > 0
		})
	})
	time.Sleep(100 * time.Millisecond)
	_ = process.Signal(os.Interrupt)
	return false
}

func TestATestProgramEndsWithItsTestroom(t *testing.T) {
	args := playing(t, "sleep=1m")
	program, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(program, append([]string{"as-testroom"}, args...)...)
	cmd.Env = append(os.Environ(), "TESTROOM_DIR="+t.TempDir(), "TMPDIR="+t.TempDir())
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	var tests []string
	for range 100 {
		data, _ := filepath.Glob(fmt.Sprintf("/proc/%d/task/*/children", cmd.Process.Pid))
		for _, list := range data {
			text, _ := os.ReadFile(list)
			tests = append(tests, strings.Fields(string(text))...)
		}
		if len(tests) > 0 {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	_ = cmd.Process.Kill()
	_ = cmd.Wait()
	if len(tests) != 1 {
		t.Fatalf("testroom started %v", tests)
	}
	for range 100 {
		status, err := os.ReadFile("/proc/" + tests[0] + "/status")
		if err != nil || strings.Contains(string(status), "State:\tZ") {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("the tests go on without their testroom")
}
