package main

import (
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

// A run is stopped by a signal, or by the end of the script that started it, which may not
// have passed a signal on.
func TestAStoppedRunLeavesNothing(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("there is no go command here")
	}
	project := t.TempDir()
	for name, text := range map[string]string{
		"go.mod": "module example.com/project\n\ngo 1.27\n",
		// Its tests take SIGTERM themselves, and start a program in a session of its own.
		"main_test.go": `package main

import (
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"testing"
	"time"
)

func TestGoesOn(t *testing.T) {
	signal.Notify(make(chan os.Signal, 1), os.Interrupt, syscall.SIGTERM)
	cmd := exec.Command("sleep", "60")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(t.TempDir()+"/picture", nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(os.Getenv("PROJECT_STARTED"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	time.Sleep(time.Minute)
}
`,
	} {
		if err := os.WriteFile(filepath.Join(project, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	kill := func(pid int, s syscall.Signal) {
		if err := syscall.Kill(pid, s); err != nil {
			t.Error(err)
		}
	}
	for _, c := range []struct {
		name, nohup string
		stop        func(script, testroom int)
	}{
		{"a signal to testroom", "", func(_, testroom int) { kill(testroom, syscall.SIGINT) }},
		{"the end of the script", "", func(script, _ int) { kill(script, syscall.SIGKILL) }},
		{"the end of a script under nohup", "trap '' HUP; ", func(script, _ int) { kill(script, syscall.SIGKILL) }},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			temporary, notes := t.TempDir(), t.TempDir()
			started, pid := notes+"/started", notes+"/pid"
			cmd := exec.Command("sh", "-c", c.nohup+`"$0" go test ./... & echo $! > "$1"; wait`, testBinary(t), pid)
			cmd.Dir = project
			cmd.Env = append(os.Environ(), actVariable+"=1", "TESTROOM_DIR="+notes, "PROJECT_STARTED="+started, "TMPDIR="+temporary, "GOTMPDIR=", "GOFLAGS=", "GOWORK=off")
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			defer func() { _ = cmd.Wait() }()
			if !within(time.Minute, func() bool { _, err := os.Stat(started); return err == nil }) {
				_ = cmd.Process.Kill()
				t.Fatal("the tests did not start")
			}
			written, _ := os.ReadFile(pid)
			testroom, err := strconv.Atoi(strings.TrimSpace(string(written)))
			if err != nil {
				t.Fatal(err)
			}
			c.stop(cmd.Process.Pid, testroom)
			if !within(20*time.Second, func() bool { return len(runningWith("PROJECT_STARTED="+started)) == 0 }) {
				t.Errorf("still running: %v", runningWith("PROJECT_STARTED="+started))
			}
			left, _ := filepath.Glob(temporary + "/*")
			below, _ := filepath.Glob(temporary + "/*/*")
			if len(left) != 1 || !strings.HasPrefix(filepath.Base(left[0]), buildFolderName) || len(below) != 0 {
				t.Errorf("left behind: %v, %v", left, below)
			}
		})
	}
}

func TestTestroomOutlivesItsParentOnlyUnderNohupOfItsOwn(t *testing.T) {
	outliving := func(script string) string {
		cmd := exec.Command("sh", "-c", script, testBinary(t))
		cmd.Env = append(os.Environ(), playVariable+"=outlives")
		said, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%v: %s", err, said)
		}
		_, last, _ := strings.Cut(strings.TrimSpace(string(said)), "\n")
		return last
	}
	for script, want := range map[string]string{
		`"$0"; true`:                     "false",
		`trap '' HUP; "$0"; true`:        "false",
		`(trap '' HUP; exec "$0"); true`: "true",
	} {
		if got := outliving(script); got != want {
			t.Errorf("%s: %q", script, got)
		}
	}
}

func within(limit time.Duration, done func() bool) bool {
	for until := time.Now().Add(limit); time.Now().Before(until); time.Sleep(20 * time.Millisecond) {
		if done() {
			return true
		}
	}
	return false
}

// runningWith are the command lines of the processes with a variable in their environment.
func runningWith(variable string) (all []string) {
	for _, pid := range pidsWith(variable) {
		line, _ := os.ReadFile(fmt.Sprintf("/proc/%d/cmdline", pid))
		all = append(all, strings.ReplaceAll(string(line), "\x00", " "))
	}
	return all
}

// pidsWith are the processes with a variable in their environment.
func pidsWith(variable string) (all []int) {
	environments, _ := filepath.Glob("/proc/[0-9]*/environ")
	for _, name := range environments {
		data, _ := os.ReadFile(name)
		if slices.Contains(strings.Split(string(data), "\x00"), variable) {
			pid, _ := strconv.Atoi(filepath.Base(filepath.Dir(name)))
			all = append(all, pid)
		}
	}
	return all
}
