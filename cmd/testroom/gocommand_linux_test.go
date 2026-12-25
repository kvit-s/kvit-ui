package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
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

// When there is no testroom that works yet, plain go builds it, which leaves its folder
// behind when a signal ends it.
func TestAScriptStoppedWhileItBuildsTheFirstTestroomLeavesNothing(t *testing.T) {
	remove, err := exec.LookPath("rm")
	if err != nil {
		t.Fatal(err)
	}
	project, temporary, programs := t.TempDir(), t.TempDir(), t.TempDir()
	if err := os.Mkdir(project+"/build", 0o700); err != nil {
		t.Fatal(err)
	}
	for file, text := range map[string]string{
		// An earlier stop left it empty.
		project + "/build/testroom": "",
		programs + "/go": `#!/bin/sh
mkdir "${GOTMPDIR:-$TMPDIR}/go-build1" && touch "$STARTED" && sleep 60
`,
		// Another Ctrl+C, and the end of the terminal.
		programs + "/rm": `#!/bin/sh
[ ! -e "$STARTED" ] || { kill -INT 0; kill -HUP 0; }
exec "$REMOVE" "$@"
`,
	} {
		if err := os.WriteFile(file, []byte(text), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	lines, err := filepath.Abs("testroom.sh")
	if err != nil {
		t.Fatal(err)
	}
	started := programs + "/started"
	var said bytes.Buffer
	cmd := bash(t, project, `. "$LINES_FILE"; build_testroom; echo went on`,
		"LINES_FILE="+lines, "PATH="+programs+":"+os.Getenv("PATH"), "TMPDIR="+temporary, "GOTMPDIR=", "STARTED="+started, "REMOVE="+remove)
	cmd.Stdout, cmd.Stderr = &said, &said
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	if !within(time.Minute, func() bool { _, err := os.Stat(started); return err == nil }) {
		t.Error("the build did not start")
	}
	// The dot is for the searches of other go commands, which pass over such a folder.
	if in, _ := filepath.Glob(project + "/build/.*/go-build1"); len(in) != 1 {
		t.Error("go does not build in a folder in build/ whose name starts with a dot")
	}
	// As Ctrl+C does.
	if err := syscall.Kill(-cmd.Process.Pid, syscall.SIGINT); err != nil {
		t.Error(err)
	}
	_ = cmd.Wait()
	if strings.Contains(said.String(), "went on") {
		t.Errorf("the script went on: %s", &said)
	}
	for _, folder := range []string{temporary, project + "/build"} {
		if left, _ := filepath.Glob(folder + "/*"); len(left) != 0 {
			t.Errorf("left behind: %v; %s", left, &said)
		}
	}
}

// The lines that other projects have in their scripts load testroom.sh from the kvit-ui that
// their go.mod names, which is read-only in Go's module cache.
func TestAnotherProjectBuildsTheTestroomThatGoModNames(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("there is no go command here")
	}
	guide, err := os.ReadFile("../../CLAUDE.md")
	if err != nil {
		t.Fatal(err)
	}
	lines := regexp.MustCompile(`(?ms)^ *testroom=\$\(go list .*?^ *build_testroom$`).FindString(string(guide))
	if lines == "" {
		t.Fatal("CLAUDE.md has no lines that build testroom")
	}
	functions, err := os.ReadFile("testroom.sh")
	if err != nil {
		t.Fatal(err)
	}
	// Two versions of kvit-ui whose testroom says which one it is of, and runs a command.
	folder := t.TempDir()
	files := map[string]string{
		"project/go.mod": "module example.com/project\n\ngo 1.27\n\nrequire github.com/kvit-s/kvit-ui v0.0.0\n\nreplace github.com/kvit-s/kvit-ui => ../first\n",
	}
	for _, version := range []string{"first", "second"} {
		files[version+"/go.mod"] = "module github.com/kvit-s/kvit-ui\n\ngo 1.27\n"
		files[version+"/cmd/testroom/testroom.sh"] = string(functions)
		files[version+"/cmd/testroom/main.go"] = `package main

import (
	"fmt"
	"os"
	"os/exec"
)

func main() {
	fmt.Fprintln(os.Stderr, "` + version + `")
	if len(os.Args) > 1 {
		if err := os.WriteFile("built-by-` + version + `", nil, 0o600); err != nil {
			panic(err)
		}
		if err := exec.Command(os.Args[1], os.Args[2:]...).Run(); err != nil {
			os.Exit(1)
		}
	}
}
`
	}
	for name, text := range files {
		path := filepath.Join(folder, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		mode := os.FileMode(0o400)
		if name == "project/go.mod" {
			mode = 0o600
		}
		if err := os.WriteFile(path, []byte(text), mode); err != nil {
			t.Fatal(err)
		}
	}
	project := filepath.Join(folder, "project")
	cmd := bash(t, project, lines+`
build/testroom
[ ! -e built-by-first ]
go mod edit -replace github.com/kvit-s/kvit-ui=../second
build_testroom
build/testroom
[ -e built-by-first ]
echo 'package main; func main() {}' > main.go
build_program -work -o build/app .
build/app
[ -e built-by-second ]
`, "GOFLAGS=", "GOWORK=off", "GOPROXY=off", "GOTMPDIR=")
	said, err := cmd.CombinedOutput()
	if err != nil || string(said) != "first\nsecond\nsecond\n" {
		t.Errorf("%v: %s", err, said)
	}
	// With -work go keeps the folder that it built the program in. Searches of other go
	// commands pass over .go.
	left, _ := filepath.Glob(project + "/build/*")
	built, _ := filepath.Glob(project + "/build/.go/go-build*")
	if len(left) != 3 || len(built) != 1 {
		t.Errorf("in build/: %v, and in .go %v", left, built)
	}
}

// A script on Linux builds the tests that it then runs on Windows.
func TestAScriptBuildsATestProgramForWindows(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("there is no go command here")
	}
	lines, err := filepath.Abs("testroom.sh")
	if err != nil {
		t.Fatal(err)
	}
	project := t.TempDir()
	if err := os.Mkdir(project+"/build", 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(testBinary(t), project+"/build/testroom"); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{
		"go.mod":       "module example.com/project\n\ngo 1.27\n",
		"main_test.go": "package main\n\nimport \"testing\"\n\nfunc TestNothing(*testing.T) {}\n",
	} {
		if err := os.WriteFile(filepath.Join(project, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	// With -work go says which folder it builds the program in.
	said, err := bash(t, project, `. "$LINES_FILE"
GOOS=windows GOARCH=amd64 build_test_program -work -o build/project.test.exe .
echo "afterwards: ${GOTMPDIR-}"
`, "LINES_FILE="+lines, actVariable+"=1", "TESTROOM_DIR="+t.TempDir(), "GOTMPDIR=", "GOFLAGS=", "GOWORK=off", "CGO_ENABLED=0").CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %s", err, said)
	}
	if in := "WORK=" + project + "/build/.go/"; !strings.HasPrefix(string(said), in) || !strings.HasSuffix(string(said), "afterwards: \n") {
		t.Errorf("it should say %s… and then no folder: %s", in, said)
	}
	// Programs for Windows start with these letters.
	if program, err := os.ReadFile(project + "/build/project.test.exe"); err != nil || !bytes.HasPrefix(program, []byte("MZ")) {
		t.Errorf("no program for Windows, %v", err)
	}
}

// bash is a script that stops at the first error, as projects' scripts do.
func bash(t *testing.T, folder, script string, environment ...string) *exec.Cmd {
	program, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("there is no bash here")
	}
	cmd := exec.Command(program, "-c", "set -euo pipefail\n"+script)
	cmd.Dir, cmd.Env = folder, append(os.Environ(), environment...)
	return cmd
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
