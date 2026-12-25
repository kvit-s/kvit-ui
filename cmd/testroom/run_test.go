package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/kvit-s/kvit-ui/cmd/testroom/testlist"
)

// pretend is a memory whose answers the test sets.
type pretend struct {
	t *testing.T
	// endAfter are how long each start may run before it has to give its memory back, 0
	// for one that may end by itself.
	endAfter []time.Duration
	short    bool
	refuse   error

	starts, leftoversEnded int
	passed                 []bool
}

func (p *pretend) enter(stop <-chan os.Signal, until time.Time) error {
	p.starts++
	return p.refuse
}

func (p *pretend) watch(process *os.Process) bool {
	if p.starts > len(p.endAfter) || p.endAfter[p.starts-1] == 0 {
		return false
	}
	time.Sleep(p.endAfter[p.starts-1])
	if err := process.Kill(); err != nil {
		p.t.Error(err)
	}
	return true
}

func (p *pretend) endLeftovers()                       { p.leftoversEnded++ }
func (p *pretend) wasShort(time.Time) bool             { return p.short }
func (p *pretend) ended(_ *os.ProcessState, pass bool) { p.passed = append(p.passed, pass) }
func (p *pretend) close()                              {}

// runWith runs a test program that plays a part, with a folder of its own for temporary
// files, whose path it returns.
func runWith(t *testing.T, memory *pretend, limit time.Duration, args []string) (said, notes string, code int, temporary string) {
	t.Helper()
	temporary = t.TempDir()
	t.Setenv("TMPDIR", temporary)
	t.Setenv("TMP", temporary)
	memory.t = t
	var out, noted bytes.Buffer
	r := &run{args: args, limit: limit, began: time.Now(), memory: memory, stop: make(chan os.Signal, 1), out: &out, notes: &noted}
	code = r.run()
	return out.String(), noted.String(), code, temporary
}

// onlyWithALimit skips a test of the folder for temporary files, which tests are given
// only where there is a limit to read. Windows names that folder with other variables.
func onlyWithALimit(t *testing.T) {
	if os.PathSeparator == '\\' {
		t.Skip("tests on Windows get no folder of their own")
	}
}

func leftIn(t *testing.T, folder string) []string {
	t.Helper()
	left, err := filepath.Glob(folder + "/*/*")
	if err != nil {
		t.Fatal(err)
	}
	return left
}

func TestAProgramThatGaveItsMemoryBackStartsAgainAndPrintsOnce(t *testing.T) {
	onlyWithALimit(t)
	memory := &pretend{endAfter: []time.Duration{300 * time.Millisecond}}
	said, notes, code, temporary := runWith(t, memory, 0, playing(t, "leave=picture,sleep=1s"))
	if code != 0 || memory.starts != 2 || memory.leftoversEnded != 1 {
		t.Fatalf("exit code %d after %d starts, notes %q", code, memory.starts, notes)
	}
	if strings.Count(said, "started with") != 1 || !strings.Contains(notes, "memory ran short") {
		t.Errorf("it said %q, and testroom %q", said, notes)
	}
	if len(memory.passed) != 2 || memory.passed[0] || !memory.passed[1] {
		t.Errorf("passed: %v", memory.passed)
	}
	// Where temporary files are kept in memory, one left there would keep it.
	if folders, _ := os.ReadDir(temporary); len(folders) != 0 {
		t.Errorf("left behind: %v", folders)
	}
}

func TestTestsEndedBySomethingElseStartAgainOnceWhileMemoryIsShort(t *testing.T) {
	if os.PathSeparator == '\\' {
		t.Skip("Windows does not say that a program was ended by another")
	}
	ends := func(short bool, args ...string) (code, starts int) {
		// The pretended memory ends the program and says that it did not.
		memory := &pretend{short: short}
		silent := &endsSilently{pretend: memory}
		var out, noted bytes.Buffer
		r := &run{args: playing(t, "sleep=1m", args...), began: time.Now(), memory: silent, stop: make(chan os.Signal, 1), out: &out, notes: &noted}
		return r.run(), memory.starts
	}
	if code, starts := ends(true); code != 128+9 || starts != 2 {
		t.Errorf("with memory short: exit code %d after %d starts", code, starts)
	}
	if code, starts := ends(false); code != 128+9 || starts != 1 {
		t.Errorf("with enough memory: exit code %d after %d starts", code, starts)
	}
	if code, starts := ends(true, "-test.v=true"); code != 128+9 || starts != 1 {
		t.Errorf("one that prints as it goes: exit code %d after %d starts", code, starts)
	}
}

type endsSilently struct{ *pretend }

func (e *endsSilently) watch(process *os.Process) bool {
	time.Sleep(100 * time.Millisecond)
	_ = process.Kill()
	return false
}

func TestWhatFailedTestsLeaveIsKept(t *testing.T) {
	onlyWithALimit(t)
	_, notes, code, temporary := runWith(t, &pretend{}, 0, playing(t, "leave=picture,exit=1"))
	if left := leftIn(t, temporary); code != 1 || len(left) != 1 || !strings.Contains(notes, filepath.Dir(left[0])) {
		t.Fatalf("exit code %d, left %v, notes %q", code, left, notes)
	}
	if _, notes, code, temporary = runWith(t, &pretend{}, 0, playing(t, "leave=picture")); code != 0 || len(leftIn(t, temporary)) != 0 || notes != "" {
		t.Fatalf("tests that passed: exit code %d, left %v, notes %q", code, leftIn(t, temporary), notes)
	}
}

func TestStoppedTestsAreEndedAndLeaveNothing(t *testing.T) {
	onlyWithALimit(t)
	defer func(d time.Duration) { killAfter = d }(killAfter)
	killAfter = 300 * time.Millisecond
	stopWith := func(s os.Signal, part string) (code int, left []string, notes string) {
		temporary := t.TempDir()
		t.Setenv("TMPDIR", temporary)
		var out, noted bytes.Buffer
		r := &run{args: playing(t, part), began: time.Now(), memory: &pretend{t: t}, stop: make(chan os.Signal, 1), out: &out, notes: &noted}
		go func() {
			for len(leftIn(t, temporary)) == 0 {
				time.Sleep(10 * time.Millisecond)
			}
			r.stop <- s
		}()
		code = r.run()
		return code, leftIn(t, temporary), noted.String()
	}
	if code, left, notes := stopWith(syscall.SIGTERM, "ignore,leave=picture,sleep=1m"); code != 128+9 || len(left) != 0 {
		t.Errorf("tests that take the signal themselves: exit code %d, left %v, notes %q", code, left, notes)
	}
	if code, left, notes := stopWith(syscall.SIGTERM, "leave=picture,sleep=1m"); code != 128+15 || len(left) != 0 {
		t.Errorf("tests that end: exit code %d, left %v, notes %q", code, left, notes)
	}
	// go test sends this one to tests that hang.
	if code, left, notes := stopWith(syscall.SIGQUIT, "leave=picture,sleep=1m"); code != 2 || len(left) != 1 {
		t.Errorf("tests that are asked what they do: exit code %d, left %v, notes %q", code, left, notes)
	}
}

func TestTestsThatDoNotEndAtTheirLimitAreEnded(t *testing.T) {
	defer func(d time.Duration) { stopAfter = d }(stopAfter)
	stopAfter = 300 * time.Millisecond
	said, notes, code, _ := runWith(t, &pretend{}, 200*time.Millisecond, playing(t, "sleep=1m"))
	if code == 0 || !strings.Contains(notes, "did not end at their time limit of 200ms") {
		t.Fatalf("exit code %d, notes %q", code, notes)
	}
	// Go prints what every goroutine is doing when it is told to end this way.
	if os.PathSeparator == '/' && !strings.Contains(said, "SIGQUIT") {
		t.Errorf("it said %q", said)
	}
}

func TestSomethingThatHoldsTheOutputOpenFailsTheTests(t *testing.T) {
	defer func(d time.Duration) { outputAfter = d }(outputAfter)
	outputAfter = 300 * time.Millisecond
	said, notes, code, _ := runWith(t, &pretend{}, 0, playing(t, "start=5s"))
	if code != 1 || !strings.Contains(notes, "held their output open") || !strings.Contains(said, "started process") {
		t.Fatalf("exit code %d, notes %q, output %q", code, notes, said)
	}
}

func TestTheTestsFailWhenThereWasNoMemoryInTime(t *testing.T) {
	said, notes, code, _ := runWith(t, &pretend{refuse: errors.New("no room")}, 0, playing(t, "exit=0"))
	if code != 1 || said != "" || notes != "testroom: no room\n" {
		t.Fatalf("exit code %d, output %q, notes %q", code, said, notes)
	}
}

func TestATestroomInsideAnotherDoesNotLookAtTheMemory(t *testing.T) {
	folder := filepath.Join(t.TempDir(), "notes")
	args := playing(t, "exit=0")
	t.Setenv(testlist.Inside, "1")
	if said, code := testroomIn(t, folder, args...); code != 0 {
		t.Fatalf("exit code %d: %s", code, said)
	}
	if _, err := os.Stat(folder); err == nil {
		t.Fatal("it noted its program for the others")
	}
}

// Kvit Works' test runner removes the folders tr0, tr1 and so on when it starts, as ones
// that its earlier runs left.
func TestNoOtherRunnerTakesTheTemporaryFolderForItsOwn(t *testing.T) {
	temporary := t.TempDir()
	t.Setenv("TMPDIR", temporary)
	t.Setenv("TMP", temporary)
	for range 40 {
		if folder := makeScratch(testsFilesIn()); folder == nil || filepath.Dir(folder.path) != temporary {
			t.Fatalf("the folder is %v", folder)
		}
	}
	if taken, _ := filepath.Glob(filepath.Join(temporary, "tr[0-9]*")); len(taken) != 0 {
		t.Errorf("the runner would remove %q", taken)
	}
}
