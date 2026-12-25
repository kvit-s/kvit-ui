package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestWhatTheFlagsSayAboutTheTests(t *testing.T) {
	for _, c := range []struct {
		args                 []string
		prints, runsOn, some bool
	}{
		{args: []string{"-test.paniconexit0", "-test.timeout=10m0s"}},
		{args: []string{"-test.v=true"}, prints: true},
		{args: []string{"-test.v=test2json"}, prints: true},
		{args: []string{"-test.v"}, prints: true},
		{args: []string{"-test.v=false", "-test.short=false", "-test.run="}},
		{args: []string{"-test.vary=true"}},
		{args: []string{"-test.bench=."}, prints: true, runsOn: true, some: true},
		{args: []string{"-test.fuzz=FuzzA"}, prints: true, runsOn: true, some: true},
		{args: []string{"-test.run=TestA"}, some: true},
		{args: []string{"-test.skip=TestA"}, some: true},
		{args: []string{"-test.short=true"}, some: true},
	} {
		args := append([]string{"a.test"}, c.args...)
		if printsAsItGoes(args) != c.prints || runsOn(args) != c.runsOn || wholePackage(args) == c.some {
			t.Errorf("%v: prints %v, runs on %v, whole %v", c.args, printsAsItGoes(args), runsOn(args), wholePackage(args))
		}
	}
}

func TestTheWaitDoesNotCountTowardTheTestsOwnLimit(t *testing.T) {
	for _, c := range []struct {
		goTest             string
		own, waited, limit time.Duration
		cut                bool
	}{
		{goTest: "3h0m0s", own: 25 * time.Minute, waited: time.Hour, limit: 25 * time.Minute},
		{goTest: "30m0s", own: 25 * time.Minute, waited: 20 * time.Minute, limit: 10 * time.Minute, cut: true},
		{goTest: "10m0s", waited: 4 * time.Minute, limit: 6 * time.Minute, cut: true},
		{goTest: "10m0s", waited: 900 * time.Millisecond, limit: 10 * time.Minute},
		{goTest: "10m0s", waited: time.Hour, limit: time.Second, cut: true},
		{goTest: "0s", waited: time.Hour},
		{goTest: "0s", own: time.Minute, waited: time.Hour, limit: time.Minute},
	} {
		limit, cut := timeLimit([]string{"a.test", "-test.timeout=" + c.goTest}, c.own, c.waited)
		if limit != c.limit || cut != c.cut {
			t.Errorf("%+v: %v, %v", c, limit, cut)
		}
	}
}

func TestTheTimeLimitIsReplaced(t *testing.T) {
	args := []string{"a.test", "-test.paniconexit0", "-test.timeout=3h0m0s", "-test.run=TestA"}
	if got := withLimit(args, 25*time.Minute); !slices.Equal(got, []string{"a.test", "-test.timeout=25m0s", "-test.paniconexit0", "-test.run=TestA"}) {
		t.Errorf("%q", got)
	}
	if got := withLimit(args, 0); !slices.Equal(got, []string{"a.test", "-test.paniconexit0", "-test.run=TestA"}) {
		t.Errorf("without a limit: %q", got)
	}
}

func TestTheListOfFilesReadIsAskedForOnlyWhereGoTestFindsIt(t *testing.T) {
	program := filepath.Join("tmp", "go-build123", "b001", "a.test")
	want := "-test.testlogfile=" + filepath.Join("tmp", "go-build123", "b001", "testlog.txt")
	if got := keepResult([]string{program, "-test.v"}); !slices.Equal(got, []string{program, want, "-test.v"}) {
		t.Errorf("%q", got)
	}
	for _, args := range [][]string{{program, "-test.testlogfile=other"}, {filepath.Join("project", "b001", "a.test")}, {"a.test"}} {
		if got := keepResult(args); !slices.Equal(got, args) {
			t.Errorf("%q became %q", args, got)
		}
	}
}

func TestATestProgramSaysWhichPackageItTests(t *testing.T) {
	program, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if got := nameOf([]string{program, "-test.v"}); got != "github.com/kvit-s/kvit-ui/cmd/testroom" {
		t.Errorf("this one tests %q", got)
	}
	folder := t.TempDir()
	t.Chdir(folder)
	folder, _ = os.Getwd()
	folder = filepath.ToSlash(folder)
	if got := nameOf([]string{"none.test", "-test.v"}); got != folder {
		t.Errorf("one that does not say tests %q", got)
	}
	if got, want := nameOf([]string{"npm", "run", "a\n  b"}), folder+" npm run a b"; got != want {
		t.Errorf("another program is %q, want %q", got, want)
	}
}

// Each piece of work on a project has a copy of its own, in a folder of another name.
func TestAProgramIsTheSameInEveryCopyOfAProject(t *testing.T) {
	name := func(goMod, below string) string {
		top := t.TempDir()
		if goMod != "" {
			if err := os.WriteFile(filepath.Join(top, "go.mod"), []byte(goMod), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		folder := filepath.Join(top, below)
		if err := os.MkdirAll(folder, 0o700); err != nil {
			t.Fatal(err)
		}
		t.Chdir(folder)
		return nameOf([]string{"npm", "test"})
	}
	const goMod = "// The app.\nmodule example.com/app // with a page\n\ngo 1.27\n"
	for _, c := range []struct{ goMod, below, want string }{
		{goMod, "", "example.com/app npm test"},
		{goMod, "web", "example.com/app/web npm test"},
		{goMod, "web", "example.com/app/web npm test"},
		{"module \"example.com/quoted\"\n", "web/admin", "example.com/quoted/web/admin npm test"},
	} {
		if got := name(c.goMod, c.below); got != c.want {
			t.Errorf("in %q of %q it is %q", c.below, c.goMod, got)
		}
	}
	if a, b := name("", "web"), name("", "web"); a == b {
		t.Errorf("two folders outside of a module are both %q", a)
	}
}

func TestOnlyTestProgramsKnowTheFlagsOfOne(t *testing.T) {
	for program, want := range map[string]bool{testBinary(t): true, "a.test": true, "a.test.exe": true, "npm": false, "/usr/bin/a.tester": false} {
		if isTests([]string{program}) != want {
			t.Errorf("%s: %v", program, !want)
		}
	}
}
