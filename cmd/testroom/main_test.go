package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/kvit-s/kvit-ui/cmd/testroom/testlist"
)

// The tests start this test binary again, as testroom itself or as a test program that
// does what the variable playVariable says.
const playVariable = "TESTROOM_TEST_PLAYS"

// actVariable makes this test binary testroom for go test too, which starts it with nothing
// but testroom's own arguments.
const actVariable = "TESTROOM_TEST_ACTS"

func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == "as-testroom" {
		os.Exit(command(os.Args[2:]))
	}
	if os.Getenv(actVariable) != "" {
		os.Exit(command(os.Args[1:]))
	}
	if part := os.Getenv(playVariable); part != "" {
		play(part)
	}
	// These tests are often run by testroom themselves.
	os.Unsetenv(testlist.Inside)
	os.Exit(m.Run())
}

// held is the memory that a playing program holds until it ends.
var held [][]byte

// play is a test program. It prints how it was started, and then does its part, whose
// steps are separated by commas.
func play(part string) {
	limit, _ := argument(os.Args, "timeout")
	fmt.Printf("started with a limit of %q\n", limit)
	for step := range strings.SplitSeq(part, ",") {
		name, value, _ := strings.Cut(step, "=")
		switch name {
		case "exit":
			code, _ := strconv.Atoi(value)
			os.Exit(code)
		case "sleep":
			d, _ := time.ParseDuration(value)
			time.Sleep(d)
		case "outlives":
			fmt.Println(outlives(os.Getppid()))
		case "ignore":
			// Code that takes the signals itself, as an app's may.
			signal.Notify(make(chan os.Signal, 1), os.Interrupt, syscall.SIGTERM)
		case "leave":
			// A file among the temporary ones, as a test that is ended leaves it.
			if err := os.WriteFile(os.TempDir()+"/"+value, []byte("left"), 0o600); err != nil {
				panic(err)
			}
		case "hold":
			// So many megabytes of memory.
			megabytes, _ := strconv.Atoi(value)
			for range megabytes {
				held = append(held, bytes.Repeat([]byte{1}, 1<<20))
			}
		case "start":
			// A program that goes on after this one, with its output still open.
			cmd := exec.Command(os.Args[0])
			cmd.Env = append(os.Environ(), playVariable+"=sleep="+value)
			cmd.Stdout = os.Stdout
			if err := cmd.Start(); err != nil {
				panic(err)
			}
			fmt.Printf("started process %d\n", cmd.Process.Pid)
		case "return":
			// A program that goes on after this one, as headless Chrome does for a moment, and
			// then makes its folder again. Its environment does not show who started it, and its
			// command line names the folder only when it is told to.
			script, folder := `mkdir -p "$FOLDER"; sleep 0.5; mkdir -p "$FOLDER"`, os.TempDir()+"/profile"
			cmd := exec.Command("sh", "-c", script)
			if value == "named" {
				cmd.Args = append(cmd.Args, "sh", folder)
			}
			cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "FOLDER=" + folder}
			if err := cmd.Start(); err != nil {
				panic(err)
			}
		}
	}
	os.Exit(0)
}

// playing is the command line of a test program that plays a part.
func playing(t *testing.T, part string, args ...string) []string {
	t.Setenv(playVariable, part)
	program, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return append([]string{program}, args...)
}

// testroom runs testroom as a program of its own.
func testroom(t *testing.T, args ...string) (output string, code int) {
	t.Helper()
	return testroomIn(t, t.TempDir(), args...)
}

// testroomIn is testroom with its notes in a folder.
func testroomIn(t *testing.T, folder string, args ...string) (output string, code int) {
	t.Helper()
	program, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	temporary := t.TempDir()
	cmd := exec.Command(program, append([]string{"as-testroom"}, args...)...)
	cmd.Env = append(os.Environ(), "TESTROOM_DIR="+folder, "TMPDIR="+temporary)
	said, _ := cmd.CombinedOutput()
	if left, _ := os.ReadDir(temporary); len(left) != 0 {
		t.Errorf("testroom left %v", left)
	}
	return string(said), cmd.ProcessState.ExitCode()
}

func TestTheOutputAndTheExitCodeAreTheTestPrograms(t *testing.T) {
	for _, code := range []int{0, 1, 2} {
		said, got := testroom(t, playing(t, "exit="+strconv.Itoa(code), "-test.timeout=10m0s")...)
		if got != code || said != "started with a limit of \"10m0s\"\n" {
			t.Errorf("exit code %d came as %d, with %q", code, got, said)
		}
	}
}

func TestTheTestsGetTestroomsOwnTimeLimit(t *testing.T) {
	said, code := testroom(t, append([]string{"-timeout", "25m"}, playing(t, "exit=0", "-test.timeout=3h0m0s")...)...)
	if code != 0 || !strings.Contains(said, `limit of "25m0s"`) {
		t.Fatalf("%d, %q", code, said)
	}
}

func TestWithoutAProgramItSaysHowItIsUsed(t *testing.T) {
	if said, code := testroom(t); code != 2 || !strings.Contains(said, "usage: testroom -timeout 25m go test") || !strings.Contains(said, "exec ../build/testroom npm run build") {
		t.Fatalf("%d, %q", code, said)
	}
}

func TestAProgramThatIsNotThereFails(t *testing.T) {
	if said, code := testroom(t, t.TempDir()+"/none.test"); code != 1 || !strings.Contains(said, "testroom: ") {
		t.Fatalf("%d, %q", code, said)
	}
}

func TestTheLogSaysWhatHappenedToWhichTests(t *testing.T) {
	folder := t.TempDir()
	for _, size := range []int64{0, 2 << 20} {
		if err := os.WriteFile(folder+"/log", make([]byte, size), 0o600); err != nil {
			t.Fatal(err)
		}
		for _, tests := range []string{"example.com/a", "example.com/b"} {
			l, err := openLog(folder, tests)
			if err != nil {
				t.Fatal(err)
			}
			r := &run{notes: l}
			r.note("the tests waited %s for memory", short(35*time.Second))
			l.file.Close()
		}
		said, err := os.ReadFile(folder + "/log")
		lines := strings.Split(string(said), "\n")
		if err != nil || len(lines) != 3 || !strings.HasSuffix(lines[0], " example.com/a: the tests waited 35s for memory") || !strings.HasSuffix(lines[1], " example.com/b: the tests waited 35s for memory") {
			t.Fatalf("with %d bytes before: %q, %v", size, said, err)
		}
	}
}
