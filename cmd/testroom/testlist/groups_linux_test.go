package testlist

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"testing"
)

// kernel is a folder with the files of /proc and /sys/fs/cgroup that testroom reads, for
// a sandbox in the group /agents/one, whose path the sandbox does not see.
func kernel(t *testing.T) (proc, cgroups string, write func(name, text string)) {
	root := t.TempDir()
	write = func(name, text string) {
		t.Helper()
		name = filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("proc/meminfo", "MemTotal:       32106540 kB\nMemAvailable:    2048000 kB\n")
	write("proc/pressure/memory", "some avg10=9.00 avg60=0.00 avg300=0.00 total=1\nfull avg10=1.81 avg60=0.32 avg300=0.08 total=233049\n")
	write("proc/self/cgroup", "0::/\n")
	write("cgroup/cgroup.procs", "0\n0\n")
	write("cgroup/agents/cgroup.procs", "")
	write("cgroup/agents/one/cgroup.procs", fmt.Sprintf("0\n%d\n", os.Getpid()))
	write("cgroup/agents/two/cgroup.procs", "0\n")
	return root + "/proc", root + "/cgroup", write
}

func TestInASandboxTheGroupIsTheOneThatListsTheProgram(t *testing.T) {
	proc, cgroups, write := kernel(t)
	if group, found := searchGroup(proc, cgroups); !found || group != "/agents/one" {
		t.Errorf("in a sandbox: %q, %v", group, found)
	}
	write("proc/self/cgroup", "0::/../two\n")
	if group, found := searchGroup(proc, cgroups); !found || group != "/agents/one" {
		t.Errorf("in a sandbox, moved to another group: %q, %v", group, found)
	}
	write("proc/self/cgroup", "0::/agents/one\n")
	if group, found := searchGroup(proc, cgroups); !found || group != "/agents/one" {
		t.Errorf("without a sandbox: %q, %v", group, found)
	}
	write("cgroup/agents/one/cgroup.procs", "0\n")
	if group, found := searchGroup(proc, cgroups); found {
		t.Errorf("found %q, which does not list the program", group)
	}
}

func TestTheGroupIsSearchedForOnce(t *testing.T) {
	proc, cgroups, write := kernel(t)
	expect := func(want, when string) {
		t.Helper()
		if group, found := ownGroup(proc, cgroups); !found || group != want {
			t.Errorf("%s: %q, %v", when, group, found)
		}
	}
	expect("/agents/one", "at first")
	// A search would now come to this group before the other.
	write("cgroup/agents/another/cgroup.procs", fmt.Sprintln(os.Getpid()))
	expect("/agents/one", "the second time")
	write("cgroup/agents/one/cgroup.procs", "0\n")
	expect("/agents/another", "moved to another group")
	proc, cgroups, _ = kernel(t)
	expect("/agents/one", "below another folder")
}

func TestTheLimitsAreThoseOfTheGroupsAroundTheProgramAndTheMachine(t *testing.T) {
	proc, cgroups, write := kernel(t)
	read := func() string {
		said := ""
		for _, l := range limits(proc, cgroups) {
			r := l.read()
			said += fmt.Sprintf("%q %d MB %.0f%% %v; ", l.group, r.room/mb, r.pressure, r.waited)
		}
		return said
	}
	if got := read(); got != `"" 2000 MB 1% 233.049ms; ` {
		t.Errorf("groups without a limit: %s", got)
	}
	// What a group keeps of files (inactive and active) counts as room, and what it has in
	// a folder in memory (shmem) does not.
	write("cgroup/agents/memory.high", fmt.Sprintln(1000*mb))
	write("cgroup/agents/memory.max", fmt.Sprintln(1200*mb))
	write("cgroup/agents/memory.current", fmt.Sprintln(900*mb))
	write("cgroup/agents/memory.stat", fmt.Sprintf("anon %d\nfile %d\nshmem %d\nworkingset_inactive_file 7\ninactive_file %d\nactive_file %d\n", 500*mb, 400*mb, 100*mb, 200*mb, 100*mb))
	write("cgroup/agents/memory.pressure", "some avg10=80.00 avg60=1.00 avg300=1.00 total=9\nfull avg10=35.50 avg60=1.00 avg300=1.00 total=8\n")
	if got := read(); got != `"/agents" 400 MB 35% 8µs; "" 2000 MB 1% 233.049ms; ` {
		t.Errorf("with a limit: %s", got)
	}
	write("cgroup/agents/one/memory.high", "max\n")
	write("cgroup/agents/one/memory.max", fmt.Sprintln(300*mb))
	write("cgroup/agents/one/memory.current", fmt.Sprintln(400*mb))
	if got := read(); got != `"/agents/one" -100 MB 0% 0s; "/agents" 400 MB 35% 8µs; "" 2000 MB 1% 233.049ms; ` {
		t.Errorf("with a nearer limit, already passed: %s", got)
	}
}

func TestWithoutTheMachinesMemoryThereIsNoLimit(t *testing.T) {
	if got := limits(t.TempDir(), t.TempDir()); got != nil {
		t.Fatalf("%v", got)
	}
}

func TestTheNumbersInTheKernelsFiles(t *testing.T) {
	for text, want := range map[string]int64{"": 0, "max\n": 0, "0\n": 0, "  42 kB": 42, "3221225472\n": 3221225472} {
		if got, _ := number([]byte(text)); got != want {
			t.Errorf("%q reads as %d", text, got)
		}
	}
	if got := (*readAgain)(nil).number(); got != math.MaxInt64 {
		t.Errorf("a file that is not there reads as %d", got)
	}
}
