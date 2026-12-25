package testlist

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// needs is what the programs of these tests are taken to hold.
const needs = 1000 * mb

// entryIn is an entry for a test program, under a limit whose reading the test sets.
func entryIn(t *testing.T, folder string, r *reading) *Entry {
	t.Helper()
	under := []limit{{group: "/agents", read: func() reading { return *r }}}
	made, err := join(folder, Tests{Name: "a.test", Needs: needs}, under)
	if err != nil {
		t.Fatal(err)
	}
	return made
}

func TestProgramsAreOnTheListUntilTheyEnd(t *testing.T) {
	folder, there := t.TempDir(), &reading{room: 2*needs + shortRoom}
	a, b, c := entryIn(t, folder, there), entryIn(t, folder, there), entryIn(t, folder, there)
	defer c.Close()
	if !a.TryStart(time.Now()) || !b.TryStart(time.Now()) || c.TryStart(time.Now()) {
		t.Fatal("not two of three started where there is room for two")
	}
	if a.me.Started >= b.me.Started {
		t.Error("two started at the same time")
	}
	// Closing a file gives up its locks, as the end of a program does, however it ends.
	a.register.file.Close()
	if got := c.register.others(); len(got) != 1 || got[0] != b.me {
		t.Errorf("with one gone, the others are %+v", got)
	}
	if !c.TryStart(time.Now()) {
		t.Error("the room of the one that is gone is not given")
	}
	d := entryIn(t, folder, there)
	defer d.Close()
	if d.register.line != 1 {
		t.Errorf("the free line was not taken, but line %d", d.register.line)
	}
	b.Close()
	data, err := os.ReadFile(filepath.Join(folder, "programs"))
	if err != nil || !strings.HasPrefix(string(data), headings) || len(data)%lineSize != 0 {
		t.Errorf("the file reads %q, %v", data, err)
	}
}

func TestALongNameFitsIntoItsLine(t *testing.T) {
	folder, there := t.TempDir(), &reading{room: 1000 * mb}
	a, b := entryIn(t, folder, there), entryIn(t, folder, there)
	defer a.Close()
	defer b.Close()
	a.me.Tests = strings.Repeat("long/", 400)
	if err := a.register.note(a.me); err != nil {
		t.Fatal(err)
	}
	if got := b.register.others(); len(got) != 1 || got[0].Group != "/agents" || !strings.HasPrefix(a.me.Tests, got[0].Tests) {
		t.Errorf("read back as %+v", got)
	}
	a.me.Group = strings.Repeat("/group", 400)
	if a.register.note(a.me) == nil {
		t.Error("the name of a group was cut")
	}
}

func TestTestsRunWhenTheOthersCannotBeTold(t *testing.T) {
	r := entryIn(t, t.TempDir(), &reading{room: 5000 * mb})
	r.register.file.Close()
	if !r.TryStart(time.Now()) {
		t.Fatal("it waits")
	}
}

func TestAShortageEndsProgramsOneAfterAnother(t *testing.T) {
	folder, there := t.TempDir(), &reading{room: 9000 * mb}
	var entries []*Entry
	for _, holds := range []int64{900, 100, 500} {
		r := entryIn(t, folder, there)
		defer r.Close()
		if !r.TryStart(time.Now()) {
			t.Fatal("it did not start")
		}
		statm := filepath.Join(t.TempDir(), "statm")
		if err := os.WriteFile(statm, fmt.Appendf(nil, "999999 %d 5 0 0 0 0\n", holds*mb/int64(os.Getpagesize())), 0o644); err != nil {
			t.Fatal(err)
		}
		r.running.all = []process{{statm: open(statm).file}}
		entries = append(entries, r)
	}
	at := time.Now()
	// look has all look every half a second until so long after the start, while processes
	// wait for memory for that share of the time, and says which had to give theirs back.
	last, waiting := time.Duration(0), time.Duration(0)
	look := func(until time.Duration) string {
		ended := ""
		for ; last <= until; last += LookEvery {
			there.waited += waiting * LookEvery / 100
			for i, r := range entries {
				if r.Look(at.Add(last)) && !strings.Contains(ended, strconv.Itoa(i)) {
					ended += strconv.Itoa(i)
				}
			}
		}
		return ended
	}
	expect := func(until time.Duration, want, when string) {
		t.Helper()
		if got := look(until); got != want {
			t.Errorf("%s: %q gave their memory back, want %q", when, got, want)
		}
	}
	there.pressure, waiting = 60, 60
	expect(9*time.Second, "", "before ten seconds")
	there.pressure, waiting = 0, 0
	expect(10*time.Second, "", "after the shortage")
	// It is short again from 10.5 s on, also without anything that waits yet.
	there.room = shortRoom - 1
	expect(20*time.Second, "", "a shortage before does not count")
	expect(21*time.Second, "2", "after ten seconds, the largest that did not start first")
	entries[2].Close()
	entries = entries[:2]
	expect(25*time.Second, "", "the next, which is now the largest, has five more seconds")
	// The room is back, and only the average still says that memory is short.
	there.room, there.pressure, waiting = 5000*mb, 30, 5
	expect(35*time.Second, "", "while the average falls")
	waiting = 60
	expect(36*time.Second, "", "when processes have waited for a moment")
	expect(38*time.Second, "1", "when they go on waiting")
	expect(5*time.Minute, "1", "the first, however long")
	if !entries[0].WasShort(at.Add(5*time.Minute)) || entries[0].WasShort(at.Add(6*time.Minute)) {
		t.Error("whether memory was short a moment ago")
	}
	// One that starts again has nothing to do with the shortage before.
	there.room, there.pressure = 9000*mb, 0
	if !entries[1].TryStart(time.Now()) {
		t.Fatal("it did not start again")
	}
	there.room = 0
	if entries[1].Look(at.Add(5*time.Minute + time.Second)) {
		t.Error("it was ended at once after it started again")
	}
}

// While memory is short, the kernel stops a thread that needs more of it for seconds.
func TestLookingAtTheMemoryTakesNone(t *testing.T) {
	proc, cgroups, write := kernel(t)
	write("cgroup/agents/memory.high", fmt.Sprintln(100*mb))
	write("cgroup/agents/memory.max", "max\n")
	write("cgroup/agents/memory.current", fmt.Sprintln(90*mb))
	write("cgroup/agents/memory.stat", "anon 1\ninactive_file 5\nactive_file 5\n")
	write("cgroup/agents/memory.pressure", "some avg10=80.00 avg60=1.00 avg300=1.00 total=9\nfull avg10=35.50 avg60=1.00 avg300=1.00 total=8\n")
	folder := t.TempDir()
	r, err := join(folder, Tests{Name: "a.test", Needs: needs}, limits(proc, cgroups))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	other := entryIn(t, folder, &reading{room: 9000 * mb})
	defer other.Close()
	if !r.TryStart(time.Now()) || !other.TryStart(time.Now()) {
		t.Fatal("they did not start")
	}
	// The test answers for the search, which does take memory.
	r.running = processes{all: []process{{0, openStatm(os.Getpid())}, {1, openStatm(os.Getpid())}}, ask: make(chan []process, 1), found: make(chan []process, 1)}
	at := time.Now()
	r.Look(at)
	if len(r.register.list) != 1 {
		t.Fatalf("it sees %v", r.register.list)
	}
	if got := testing.AllocsPerRun(100, func() {
		// In the first seconds of a shortage it does the most.
		r.me.Holds = 0
		r.Look(at.Add(time.Second))
		r.running.found <- <-r.running.ask
	}); got != 0 {
		t.Errorf("a look takes new memory %.0f times", got)
	}
	if len(r.running.all) != 2 || r.Most() == 0 {
		t.Errorf("it looked at %d processes, which held %d", len(r.running.all), r.Most())
	}
}

func TestAnEntryLeavesNoFileOpen(t *testing.T) {
	// A collection would close the files that an entry leaves open.
	defer debug.SetGCPercent(debug.SetGCPercent(-1))
	proc, cgroups, write := kernel(t)
	for _, group := range []string{"cgroup/agents", "cgroup/agents/one"} {
		write(group+"/memory.max", fmt.Sprintln(5000*mb))
		for _, name := range []string{"high", "current", "stat", "pressure"} {
			write(group+"/memory."+name, "0\n")
		}
	}
	root, err := filepath.EvalSymlinks(filepath.Dir(proc))
	if err != nil {
		t.Fatal(err)
	}
	openFiles := func() (names []string) {
		files, err := filepath.Glob("/proc/self/fd/*")
		if err != nil || len(files) == 0 {
			t.Fatalf("the open files cannot be listed: %v", err)
		}
		for _, file := range files {
			if name, _ := os.Readlink(file); strings.HasPrefix(name, root) {
				names = append(names, strings.TrimPrefix(name, root))
			}
		}
		return names
	}

	folder := filepath.Join(root, "list")
	e, err := join(folder, Tests{Name: "a.test", Needs: needs}, limits(proc, cgroups))
	if err != nil {
		t.Fatal(err)
	}
	// The list, two files of the machine's and five of each group's.
	if got := openFiles(); len(got) != 13 {
		t.Errorf("an entry has %d files open: %q", len(got), got)
	}
	e.Close()
	if got := openFiles(); len(got) != 0 {
		t.Errorf("open after Close: %q", got)
	}

	if e, err := join(filepath.Join(folder, "programs"), Tests{Name: "a.test"}, limits(proc, cgroups)); err == nil {
		e.Close()
		t.Fatal("a file served as the folder of the list")
	}
	if got := openFiles(); len(got) != 0 {
		t.Errorf("open when the list could not be opened: %q", got)
	}
	write("proc/meminfo", "MemTotal:       32106540 kB\n")
	if got := limits(proc, cgroups); got != nil {
		t.Errorf("limits without the machine's memory: %v", got)
	}
	if got := openFiles(); len(got) != 0 {
		t.Errorf("open without a limit: %q", got)
	}
}

// A runner that starts the test programs itself has an entry for each, on goroutines of
// one program.
func TestTheEntriesOfOneProgramCountEachOther(t *testing.T) {
	folder, there := t.TempDir(), &reading{room: 3*needs + shortRoom}
	var running, most, started atomic.Int64
	var all sync.WaitGroup
	for range 12 {
		e := entryIn(t, folder, there)
		all.Go(func() {
			defer e.Close()
			for !e.TryStart(time.Now()) {
				time.Sleep(time.Millisecond)
			}
			started.Add(1)
			now := running.Add(1)
			for old := most.Load(); now > old && !most.CompareAndSwap(old, now); old = most.Load() {
			}
			time.Sleep(20 * time.Millisecond)
			running.Add(-1)
		})
	}
	all.Wait()
	if started.Load() != 12 || most.Load() != 3 {
		t.Fatalf("%d started, and %d ran at once where there is room for 3", started.Load(), most.Load())
	}
}

func TestAProgramThatStartsAgainIsNotedAsWaitingAtOnce(t *testing.T) {
	folder, there := t.TempDir(), &reading{room: 5 * needs}
	first, again := entryIn(t, folder, there), entryIn(t, folder, there)
	defer first.Close()
	defer again.Close()
	at := time.Now()
	if !first.TryStart(at) || !again.TryStart(at) {
		t.Fatal("they did not start")
	}
	there.room = 0
	again.NeedsAtLeast(2 * needs)
	again.NeedsAtLeast(needs / 2)
	if again.TryStart(at.Add(time.Millisecond)) {
		t.Fatal("it started again without room")
	}
	if got := first.register.others(); len(got) != 1 || got[0].running() || got[0].Needs != 2*needs {
		t.Errorf("the others see %+v", got)
	}
}

func TestWithoutAnEntryAProgramStartsAtOnce(t *testing.T) {
	folder := filepath.Join(t.TempDir(), "list")
	t.Setenv(Inside, "1")
	e, err := Join(folder, Tests{Name: "a.test", Needs: needs})
	if e != nil || err != nil {
		t.Fatalf("inside other tests: %v, %v", e, err)
	}
	if _, err := os.Stat(folder); err == nil {
		t.Error("it is on the list")
	}
	e.Follow(os.Getpid())
	e.NeedsAtLeast(needs)
	if !e.TryStart(time.Now()) || e.Look(time.Now()) || e.WasShort(time.Now()) || e.Most() != 0 {
		t.Error("it is held back")
	}
	e.Close()
}
