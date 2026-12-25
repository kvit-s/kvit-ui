package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// These are the tests of programs that are not Go's test programs. Shells stand in for npm,
// which starts a shell, which starts node, which starts others.

// startedVariable names a file that such a program makes once it has started all the others.
// It is also what the tests find them by (runningWith).
const startedVariable = "PROGRAM_STARTED"

// chain is a program that starts a chain of others, all of which go on: one that does not
// react to SIGTERM, one in a session of its own, and one whose parent has ended.
const chain = `
sh -c 'trap "" TERM; sh -c "sleep 60; true"; sleep 60; true' &
setsid sleep 60 &
(sleep 60 &)
touch "$PROGRAM_STARTED"
wait`

// startsIn is a file that does not exist yet, for startedVariable.
func startsIn(t *testing.T) string {
	started := filepath.Join(t.TempDir(), "started")
	t.Setenv(startedVariable, started)
	t.Cleanup(func() {
		if left := runningWith(startedVariable + "=" + started); len(left) != 0 {
			t.Errorf("still running: %v", left)
		}
	})
	return started
}

func exists(name string) bool {
	_, err := os.Stat(name)
	return err == nil
}

func TestTheExitCodeAndTheOutputAreTheProgramsAndNoFileOfItsStays(t *testing.T) {
	// testroom fails the test when something stays in the folder for temporary files.
	said, code := testroom(t, "sh", "-c", `echo cache > "$TMPDIR/cache"; echo "$@"; sh -c 'echo wrong type >&2; exit 7'`, "sh", "run", "-test.v")
	if code != 7 || said != "run -test.v\nwrong type\n" {
		t.Errorf("exit code %d, with %q", code, said)
	}
	if said, code := testroom(t, "sh", "-c", "echo built"); code != 0 || said != "built\n" {
		t.Errorf("exit code %d, with %q", code, said)
	}
}

func TestAProgramNeedsWhatAllThatItStartedHeld(t *testing.T) {
	const mb = 1 << 20
	notes := t.TempDir()
	// playing sets what the test binary does when the shells start it.
	program := playing(t, "hold=60,sleep=2500ms")[0]
	args := []string{"sh", "-c", `sh -c '"$0" & "$0" & "$0"; wait' "$0"`, program}
	if said, code := testroomIn(t, notes, args...); code != 0 {
		t.Fatalf("exit code %d: %s", code, said)
	}
	if got := newRoom(notes, args).needs / mb; got < 3*60 {
		t.Errorf("three programs with 60 MB each are remembered with %d MB", got)
	}
	if got := newRoom(notes, []string{"sh", "-c", "another"}).needs; got != unknownNeeds {
		t.Errorf("another program in the same folder is taken to need %d", got)
	}
}

func TestALongCommandLineIsRememberedToo(t *testing.T) {
	folder := t.TempDir()
	long := []string{"npx", "prettier"}
	for i := range 100 {
		long = append(long, fmt.Sprintf("source/file%d.ts", i))
	}
	newRoom(folder, long).remember(5)
	if got := newRoom(folder, long).needs; got != 5 {
		t.Errorf("it is taken to need %d", got)
	}
	if got := newRoom(folder, append(long, "last.ts")).needs; got != unknownNeeds {
		t.Errorf("one that differs at the end is taken to need %d", got)
	}
}

// Nobody knows whether a build had as much to do as the one before.
func TestAProgramThatHeldLessBringsTheFigureDownByATenth(t *testing.T) {
	folder, args := t.TempDir(), []string{"npm", "run", "build"}
	cmd := exec.Command("true")
	if err := cmd.Run(); err != nil {
		t.Skip(err)
	}
	needs := func(most int64, passed bool) int64 {
		r := newRoom(folder, args)
		r.entry = &place{most: most}
		r.ended(cmd.ProcessState, passed)
		return newRoom(folder, args).needs
	}
	if got := needs(1000<<20, true); got != 1000<<20 {
		t.Errorf("after the first run: %d", got)
	}
	if got := needs(100<<20, true); got != 900<<20 {
		t.Errorf("after one that held a tenth: %d", got)
	}
	if got := needs(100<<20, false); got != 900<<20 {
		t.Errorf("after one that failed: %d", got)
	}
}

func TestAStoppedProgramEndsWithAllThatItStarted(t *testing.T) {
	for _, c := range []struct {
		name, script string
		signal       syscall.Signal
	}{
		{"testroom", `exec "$0" sh -c "$1"`, syscall.SIGINT},
		{"its script alone", `"$0" sh -c "$1"; true`, syscall.SIGTERM},
		{"its script with a subshell", `(cd / && exec "$0" sh -c "$1"); true`, syscall.SIGTERM},
	} {
		t.Run(c.name, func(t *testing.T) {
			started, temporary := startsIn(t), t.TempDir()
			cmd := exec.Command("sh", "-c", c.script, testBinary(t), chain)
			cmd.Env = append(os.Environ(), actVariable+"=1", "TESTROOM_DIR="+t.TempDir(), "TMPDIR="+temporary)
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			if !within(time.Minute, func() bool { return exists(started) }) {
				t.Error("the program did not start")
			}
			if err := cmd.Process.Signal(c.signal); err != nil {
				t.Error(err)
			}
			// A shell goes on with its script after a command that did not end by the signal.
			if _ = cmd.Wait(); endedBy(cmd.ProcessState) != c.signal {
				t.Errorf("it ended with %v", cmd.ProcessState)
			}
			if !within(10*time.Second, func() bool { return len(runningWith(startedVariable+"="+started)) == 0 }) {
				t.Error("it goes on")
			}
			if left, _ := os.ReadDir(temporary); len(left) != 0 {
				t.Errorf("left behind: %v", left)
			}
		})
	}
}

// When memory is short, Linux may choose testroom itself, and only the first process ends
// with it.
func TestTheNextTestroomEndsWhatAKilledOneLeft(t *testing.T) {
	temporary, probe := t.TempDir(), t.TempDir()
	if putMark(probe, "1-1"); markOn(probe) != "1-1" {
		t.Skip("folders have no attributes here")
	}
	start := func(script string) (*exec.Cmd, *bytes.Buffer) {
		var said bytes.Buffer
		cmd := exec.Command(testBinary(t), "as-testroom", "sh", "-c", script)
		cmd.Env = append(os.Environ(), "TESTROOM_DIR="+t.TempDir(), "TMPDIR="+temporary)
		cmd.Stdout, cmd.Stderr = &said, &said
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		return cmd, &said
	}
	// This one leaves a program on purpose.
	onPurpose := startsIn(t)
	leaves, said := start(`sleep 60 > /dev/null 2>&1 & touch "$PROGRAM_STARTED"`)
	if err := leaves.Wait(); err != nil {
		t.Fatalf("%v: %s", err, said)
	}
	started := startsIn(t)
	killed, _ := start(chain)
	beside := startsIn(t)
	runs, _ := start(chain)
	if !within(time.Minute, func() bool { return exists(started) && exists(beside) }) {
		t.Error("they did not start")
	}
	_ = killed.Process.Kill()
	_ = killed.Wait()
	running := func(started string) int { return len(runningWith(startedVariable + "=" + started)) }
	if running(started) == 0 {
		t.Error("all ended with testroom, so there is nothing to test")
	}

	next, said := start("echo the next")
	if err := next.Wait(); err != nil || !strings.HasSuffix(said.String(), " processes that went on after their testroom was killed\nthe next\n") {
		t.Errorf("%v: it said %q", err, said)
	}
	if running(started) != 0 || running(beside) < 5 || running(onPurpose) != 1 {
		t.Errorf("%d go on of the killed one, %d of the one beside it, and %d that was left on purpose", running(started), running(beside), running(onPurpose))
	}
	_ = runs.Process.Signal(syscall.SIGTERM)
	_ = runs.Wait()
	if left, _ := os.ReadDir(temporary); len(left) != 0 {
		t.Errorf("left behind: %v", left)
	}
	for _, pid := range pidsWith(startedVariable + "=" + onPurpose) {
		_ = syscall.Kill(pid, syscall.SIGKILL)
	}
	within(10*time.Second, func() bool { return running(onPurpose) == 0 })
}

func TestAMarkIsFoundOnlyAmongTheMarks(t *testing.T) {
	environment := []byte("OTHER=5-5\x00" + markVariable + "= 1-10 2-20\x00LAST=")
	for mark, want := range map[string]bool{"1-10": true, "2-20": true, "1-1": false, "5-5": false, "": false} {
		if hasMark(environment, mark) != want {
			t.Errorf("%q: %v", mark, !want)
		}
	}
	if got := markOn(t.TempDir()); got != "" {
		t.Errorf("a folder without a mark has %q", got)
	}
}

func TestAProgramUnderNohupGoesOnAfterItsScript(t *testing.T) {
	started := startsIn(t)
	cmd := exec.Command("sh", "-c", `(trap '' HUP; exec "$0" sh -c "$1"); true`, testBinary(t), `touch "$PROGRAM_STARTED"; sleep 2; touch "$PROGRAM_STARTED.done"`)
	cmd.Env = append(os.Environ(), actVariable+"=1", "TESTROOM_DIR="+t.TempDir(), "TMPDIR="+t.TempDir())
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	if !within(time.Minute, func() bool { return exists(started) }) {
		t.Error("the program did not start")
	}
	_ = cmd.Process.Kill()
	_ = cmd.Wait()
	if !within(10*time.Second, func() bool { return exists(started + ".done") }) {
		t.Error("it was ended")
	}
	within(10*time.Second, func() bool { return len(runningWith(startedVariable+"="+started)) == 0 })
}

// runsProgram is a run of a shell script in this process.
func runsProgram(t *testing.T, script string, on entry) (r *run, out, noted *bytes.Buffer) {
	t.Helper()
	t.Setenv("TMPDIR", t.TempDir())
	out, noted = &bytes.Buffer{}, &bytes.Buffer{}
	args := []string{"sh", "-c", script}
	held := newRoom(t.TempDir(), args)
	held.entry = on
	return &run{args: args, command: "sh", began: time.Now(), memory: held, stop: make(chan os.Signal, 1), out: out, notes: noted}, out, noted
}

// givesBackOnce is a place on the list of a program that has to give its memory back once it
// has started the others, and may keep it the second time.
type givesBackOnce struct {
	place
	started string
	runs    int
	// left is what was still running when the program started again.
	left []string
}

func (g *givesBackOnce) TryStart(time.Time) bool {
	if g.runs++; g.runs > 1 {
		g.left = runningWith(startedVariable + "=" + g.started)
	}
	return true
}

func (g *givesBackOnce) Look(time.Time) bool { return g.runs == 1 && exists(g.started) }

func TestAProgramStartsAgainAfterItGaveItsMemoryBack(t *testing.T) {
	on := &givesBackOnce{started: startsIn(t)}
	r, out, noted := runsProgram(t, `[ -e "$PROGRAM_STARTED" ] && echo the second time && exit 5; echo the first time`+chain, on)
	if code := r.run(); code != 5 || on.runs != 2 || out.String() != "the second time\n" {
		t.Errorf("exit code %d after %d starts, with %q", code, on.runs, out)
	}
	if len(on.left) != 0 {
		t.Errorf("it started again beside %v", on.left)
	}
	if !strings.HasPrefix(noted.String(), "testroom: memory ran short, so testroom ended sh after ") {
		t.Errorf("testroom said %q", noted)
	}
}

func TestAProgramIsEndedAtItsTimeLimit(t *testing.T) {
	for _, c := range []struct {
		script string
		code   int
	}{
		{chain, 128 + 15},
		// One that says it ended well was not done all the same.
		{`trap 'exit 0' TERM;` + chain, 1},
	} {
		startsIn(t)
		on := &place{}
		on.starts.Store(true)
		r, _, noted := runsProgram(t, c.script, on)
		r.limit = 500 * time.Millisecond
		if code := r.run(); code != c.code || r.stopped != nil || noted.String() != "testroom: the time limit of 500ms was over, so testroom ended sh\n" {
			t.Errorf("exit code %d, want %d, and it said %q", code, c.code, noted)
		}
	}
}

// Ctrl+C reaches the program too, and one such as npx then ends as if by itself. A script
// must not go on.
func TestAProgramThatTakesTheSignalItselfIsStillStopped(t *testing.T) {
	started := startsIn(t)
	on := &place{}
	on.starts.Store(true)
	r, _, _ := runsProgram(t, `trap 'exit 0' INT;`+chain, on)
	go func() {
		within(time.Minute, func() bool { return exists(started) })
		r.stop <- syscall.SIGINT
	}()
	if code := r.run(); code != 128+2 || r.stopped != syscall.SIGINT {
		t.Errorf("exit code %d, stopped by %v", code, r.stopped)
	}
}

func TestAProgramThatWaitsForMemoryIsStoppedToo(t *testing.T) {
	r, _, noted := runsProgram(t, "echo no", &place{})
	r.stop <- syscall.SIGTERM
	if code := r.run(); code != 128+15 || r.stopped != syscall.SIGTERM || !strings.Contains(noted.String(), "while it waited for memory: terminated") {
		t.Errorf("exit code %d, stopped by %v, and it said %q", code, r.stopped, noted)
	}
}

// Something that the program left can hold its output open for as long as it runs.
func TestAProgramIsStoppedWhileSomethingHoldsItsOutput(t *testing.T) {
	started := startsIn(t)
	on := &place{}
	on.starts.Store(true)
	r, _, _ := runsProgram(t, `sleep 60 & touch "$PROGRAM_STARTED"`, on)
	go func() {
		within(time.Minute, func() bool { return exists(started) })
		time.Sleep(500 * time.Millisecond)
		r.stop <- syscall.SIGTERM
	}()
	began := time.Now()
	if code := r.run(); code != 128+15 || time.Since(began) > 30*time.Second {
		t.Errorf("exit code %d after %s", code, time.Since(began))
	}
}

func TestALongCommandLineIsCutInWhatTestroomSays(t *testing.T) {
	if got := (&run{command: "npx " + strings.Repeat("ä", 100)}).what(); got != "npx "+strings.Repeat("ä", 56)+"…" {
		t.Errorf("%q", got)
	}
	if got := (&run{command: "npm run build"}).what(); got != "npm run build" {
		t.Errorf("%q", got)
	}
}
