package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestGoTestStartsTheTestsThroughTestroom(t *testing.T) {
	for _, c := range []struct {
		args  string
		limit time.Duration
		want  []string
	}{
		{"go vet ./...", time.Minute, []string{"go", "vet", "./..."}},
		{"go test -race ./...", 25 * time.Minute, []string{"go", "test", "-timeout", "3h0m0s", "-exec", "'/a b/testroom' -timeout 25m0s", "-race", "./..."}},
		{"go test", 0, []string{"go", "test", "-timeout", "3h0m0s", "-exec", "'/a b/testroom' -timeout 10m0s"}},
	} {
		if got := throughTestroom(strings.Fields(c.args), "/a b/testroom", c.limit); !slices.Equal(got, c.want) {
			t.Errorf("%s became %q", c.args, got)
		}
	}
}

// The testroom of a script's last run builds the new one in its own place (CLAUDE.md).
func TestTestroomIsReplacedWhileItRuns(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("there is no go command here")
	}
	project, temporary := t.TempDir(), t.TempDir()
	testroom := filepath.Join(project, "testroom"+filepath.Ext(testBinary(t)))
	program, err := os.ReadFile(testBinary(t))
	if err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string][]byte{
		filepath.Join(project, "go.mod"):  []byte("module example.com/project\n\ngo 1.27\n"),
		filepath.Join(project, "main.go"): []byte("package main\n\nimport \"fmt\"\n\nfunc main() { fmt.Print(\"the new one\") }\n"),
		testroom:                          program,
	} {
		if err := os.WriteFile(name, data, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command(testroom, "as-testroom", "go", "build", "-o", testroom, ".")
	cmd.Dir = project
	cmd.Env = append(os.Environ(), "TMPDIR="+temporary, "GOTMPDIR=", "GOFLAGS=", "GOWORK=off")
	if said, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, said)
	}
	if said, err := exec.Command(testroom).CombinedOutput(); err != nil || string(said) != "the new one" {
		t.Errorf("afterwards it says %q, %v", said, err)
	}
}

func TestTheRunsOfAProjectShareAFolderAndTheLastEmptiesIt(t *testing.T) {
	if os.PathSeparator == '\\' {
		t.Skip("folders are not locked on Windows")
	}
	in := t.TempDir()
	build := func(f *buildFolder, name string) {
		if err := os.MkdirAll(filepath.Join(f.path, name, "b001"), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	built := func(f *buildFolder) (names []string) {
		left, err := os.ReadDir(f.path)
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range left {
			names = append(names, entry.Name())
		}
		return names
	}
	killed, other := openBuildFolder(in, "/a/go.mod"), openBuildFolder(in, "/b/go.mod")
	if killed == nil || other == nil || killed.path == other.path {
		t.Fatalf("two projects build in %v and %v", killed, other)
	}
	build(killed, "go-build1")
	killed.lock.Close()

	first := openBuildFolder(in, "/a/go.mod")
	if first.path != killed.path || len(built(first)) != 0 {
		t.Fatalf("the next run builds in %s, with %v there; the one before in %s", first.path, built(first), killed.path)
	}
	build(first, "go-build2")
	second := openBuildFolder(in, "/a/go.mod")
	build(second, "go-build3")
	if second.path != first.path || len(built(first)) != 2 {
		t.Fatalf("a run beside it builds in %s, with %v there", second.path, built(first))
	}
	first.leave()
	if len(built(second)) != 2 {
		t.Errorf("the first to end took from the other: %v is left", built(second))
	}
	second.leave()
	if len(built(second)) != 0 {
		t.Errorf("the last one left %v", built(second))
	}

	// Anybody can put a link in /tmp.
	mine := t.TempDir()
	if err := os.WriteFile(mine+"/letter", nil, 0o600); err != nil {
		t.Fatal(err)
	}
	other.leave()
	if err := errors.Join(os.Remove(other.path), os.Symlink(mine, other.path)); err != nil {
		t.Fatal(err)
	}
	if folder := openBuildFolder(in, "/b/go.mod"); folder != nil {
		t.Errorf("a link was taken for a folder: %v", folder)
	}
	if _, err := os.Stat(mine + "/letter"); err != nil {
		t.Error(err)
	}
}

func TestTestsKeepTheirFilesOutOfTheBuildFolder(t *testing.T) {
	t.Setenv("TMPDIR", "/a")
	t.Setenv("TMP", "/a")
	for set, want := range map[string]string{"": "/a", "/big": "/big", "/big/" + buildFolderName + "0a1b2c3d": "/big"} {
		t.Setenv("GOTMPDIR", set)
		if got := testsFilesIn(); got != filepath.FromSlash(want) && got != want {
			t.Errorf("with GOTMPDIR %q they are in %q", set, got)
		}
	}
}
