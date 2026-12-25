package testlist

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestAProgramHoldsWhatAllThatItStartedHold(t *testing.T) {
	statm := func(all, shared int64) process {
		name, page := filepath.Join(t.TempDir(), "statm"), int64(os.Getpagesize())
		if err := os.WriteFile(name, fmt.Appendf(nil, "999999 %d %d 9 0 9 0\n", all*mb/page, shared*mb/page), 0o644); err != nil {
			t.Fatal(err)
		}
		return process{statm: open(name).file}
	}
	p := &processes{all: []process{statm(90, 40), statm(200, 50), statm(300, 45)}}
	defer p.close()
	if got := p.look() / mb; got != 50+150+255+50 {
		t.Errorf("together they hold %d MB", got)
	}
	p.all = p.all[:1]
	if got := p.look() / mb; got != 90 || p.most/mb != 505 {
		t.Errorf("one alone holds %d MB, and the most was %d", got, p.most/mb)
	}
}

// eventually asks for up to ten seconds until something is so.
func eventually(is func() bool) bool {
	for until := time.Now().Add(10 * time.Second); time.Now().Before(until); time.Sleep(10 * time.Millisecond) {
		if is() {
			return true
		}
	}
	return false
}

func TestWhatAProgramStartsIsFoundAndForgottenAtItsEnd(t *testing.T) {
	// The second sleep's shell ends when its input does.
	cmd := exec.Command("sh", "-c", `sleep 60 & echo $!; sh -c 'sleep 60 & echo $!; read go'; wait`)
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Skip(err)
	}
	var sleeps []int
	for said := bufio.NewScanner(out); len(sleeps) < 2 && said.Scan(); {
		pid, err := strconv.Atoi(said.Text())
		if err != nil {
			t.Fatal(err)
		}
		sleeps = append(sleeps, pid)
	}
	p := &processes{}
	p.follow(cmd.Process.Pid)
	expect := func(when string, want ...int) {
		t.Helper()
		var found []int
		if !eventually(func() bool {
			p.look()
			found = found[:0]
			for _, one := range p.all {
				found = append(found, one.pid)
			}
			slices.Sort(found)
			return slices.Equal(found, want)
		}) {
			t.Errorf("%s: %v, want %v", when, found, want)
		}
	}
	shells := startedBy(cmd.Process.Pid)
	shells = slices.DeleteFunc(shells, func(pid int) bool { return pid == sleeps[0] })
	all := append(shells, cmd.Process.Pid, sleeps[0], sleeps[1])
	slices.Sort(all)
	if len(all) != 4 {
		t.Errorf("the program is %v", all)
	}
	expect("while all run", all...)
	in.Close()
	all = slices.DeleteFunc(all, func(pid int) bool { return pid == shells[0] })
	expect("after the second shell has ended", all...)
	for _, pid := range sleeps {
		_ = syscall.Kill(pid, syscall.SIGKILL)
	}
	_ = cmd.Wait()
	expect("after the end of all")
	p.follow(os.Getpid())
	p.look()
	p.close()

	var left []string
	if !eventually(func() bool {
		left = nil
		files, _ := filepath.Glob("/proc/self/fd/*")
		for _, file := range files {
			if name, _ := os.Readlink(file); strings.HasSuffix(name, "/statm") {
				left = append(left, name)
			}
		}
		return len(left) == 0
	}) {
		t.Errorf("still open: %v", left)
	}
}

// Memory runs short just when a program starts many others. What it needs would be taken to be
// little, and it would start again at once after it was ended.
func TestWhatAProgramStartsInAShortageCountsToo(t *testing.T) {
	there := &reading{room: 9000 * mb}
	e := entryIn(t, t.TempDir(), there)
	defer e.Close()
	at := time.Now()
	if !e.TryStart(at) {
		t.Fatal("it did not start")
	}
	there.room = 0
	e.Look(at)
	cmd := exec.Command("sh", "-c", "sleep 60 & sleep 60 & wait")
	if err := cmd.Start(); err != nil {
		t.Skip(err)
	}
	e.Follow(cmd.Process.Pid)
	if !eventually(func() bool {
		e.Look(at.Add(settleWithin + time.Second))
		return len(e.running.all) == 3
	}) {
		t.Errorf("it looks at %d processes of 3", len(e.running.all))
	}
	if alone := e.running.all[0]; e.Most() <= 0 || alone.pid != cmd.Process.Pid {
		t.Errorf("the most they held is %d, and the first is %d", e.Most(), alone.pid)
	}
	for _, one := range e.running.all {
		_ = syscall.Kill(one.pid, syscall.SIGKILL)
	}
	_ = cmd.Wait()
}
