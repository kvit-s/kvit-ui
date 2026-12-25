package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// go test does not say that it keeps results of tests started with -exec, so this fails
// when a later Go no longer does (keepResult). Then every whole run tests everything
// again, and CLAUDE.md has to say so.
func TestResultsAreReused(t *testing.T) {
	t.Run("go test with -exec", func(t *testing.T) {
		resultsAreReused(t, "go", "test", "-exec", "'"+testBinary(t)+"' -timeout 1m", "./...")
	})
	t.Run("testroom go test", func(t *testing.T) {
		resultsAreReused(t, testBinary(t), "-timeout", "1m", "go", "test", "./...")
	})
}

func testBinary(t *testing.T) string {
	program, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return program
}

// resultsAreReused runs the tests of a project with a command several times. They use a
// temporary folder and list the project's folder, whose .git changes when go list looks up
// the version, unless testroom keeps git from it.
func resultsAreReused(t *testing.T, command ...string) {
	t.Helper()
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("there is no go command here")
	}
	project, notes, temporary := t.TempDir(), t.TempDir(), t.TempDir()
	write := func(name, text string) {
		if err := os.WriteFile(filepath.Join(project, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module example.com/project\n\ngo 1.27\n")
	write("main.go", "package main\n\nfunc main() {}\n")
	write("main_test.go", `package main

import (
	"os"
	"testing"
)

func TestReads(t *testing.T) {
	t.Log(os.Getenv("PROJECT_WORD"), t.TempDir())
	if _, err := os.ReadDir("."); err != nil {
		t.Fatal(err)
	}
}
`)
	if git, err := exec.LookPath("git"); err == nil {
		for _, args := range [][]string{{"init", "-q"}, {"add", "."}, {"-c", "user.name=Ada", "-c", "user.email=ada@example.com", "commit", "-qm", "All"}} {
			cmd := exec.Command(git, args...)
			cmd.Dir = project
			if said, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("git %v: %v: %s", args, err, said)
			}
		}
	}
	runs := func(word string, command ...string) string {
		cmd := exec.Command(command[0], command[1:]...)
		cmd.Dir = project
		cmd.Env = append(os.Environ(), actVariable+"=1", "TESTROOM_DIR="+notes, "TMPDIR="+temporary, "GOTMPDIR=", "PROJECT_WORD="+word, "GOFLAGS=", "GOWORK=off")
		said, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%v: %s", err, said)
		}
		return string(said)
	}
	run := func(word string) string {
		runs(word, testBinary(t), "go", "list", "./...")
		return runs(word, command...)
	}
	// The words are this run's own, so that an earlier run of this test left no result.
	if said := run(notes + "one"); strings.Contains(said, "(cached)") {
		t.Fatalf("the first time: %s", said)
	}
	if said := run(notes + "one"); !strings.Contains(said, "(cached)") {
		t.Errorf("the second time: %s", said)
	}
	if said := run(notes + "two"); strings.Contains(said, "(cached)") {
		t.Errorf("after what the tests read has changed: %s", said)
	}
}
