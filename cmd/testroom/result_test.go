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
	goCommand, err := exec.LookPath("go")
	if err != nil {
		t.Skip("there is no go command here")
	}
	program, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	project, notes := t.TempDir(), t.TempDir()
	write := func(name, text string) {
		if err := os.WriteFile(filepath.Join(project, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module example.com/project\n\ngo 1.27\n")
	write("project_test.go", "package project\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestReads(t *testing.T) { t.Log(os.Getenv(\"PROJECT_WORD\")) }\n")
	run := func(word string) string {
		cmd := exec.Command(goCommand, "test", "-exec", "'"+program+"' as-testroom -timeout 1m", "./...")
		cmd.Dir = project
		cmd.Env = append(os.Environ(), "TESTROOM_DIR="+notes, "PROJECT_WORD="+word, "GOFLAGS=", "GOWORK=off")
		said, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%v: %s", err, said)
		}
		return string(said)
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
