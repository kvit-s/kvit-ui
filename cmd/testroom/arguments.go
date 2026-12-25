package main

import (
	"debug/buildinfo"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// argument is the value of one of a test program's own flags, as go test writes them:
// -test.run=TestName, or -test.v alone.
func argument(args []string, name string) (value string, given bool) {
	for _, a := range args[1:] {
		flag, v, valued := strings.Cut(a, "=")
		if flag != "-test."+name {
			continue
		}
		if !valued {
			v = "true"
		}
		value, given = v, true
	}
	return value, given
}

// chosen reports whether a flag was given a value other than the one it has without it.
func chosen(args []string, name string) bool {
	value, _ := argument(args, name)
	return value != "" && value != "false"
}

// printsAsItGoes reports whether the test program was asked to print while it runs, as
// go test -v, -json, -bench and -fuzz do.
func printsAsItGoes(args []string) bool {
	return chosen(args, "v") || runsOn(args)
}

// runsOn reports whether the tests may go on past their time limit, which does not count
// for benchmarks and fuzzing.
func runsOn(args []string) bool { return chosen(args, "bench") || chosen(args, "fuzz") }

// wholePackage reports whether the test program runs all of its tests, so that what it
// holds is what the package needs.
func wholePackage(args []string) bool {
	return !slices.ContainsFunc([]string{"run", "skip", "short", "list", "bench", "fuzz"}, func(name string) bool { return chosen(args, name) })
}

// timeLimit is the limit the tests get when they start now: own, or what the wait has
// left of go test's where that is less. go test ends what it started once its limit is
// over, the wait in it, and a test program that ends itself first says which test hung.
// 0 is no limit. cut reports whether the wait took part of the tests' time.
func timeLimit(args []string, own, waited time.Duration) (limit time.Duration, cut bool) {
	whole := goLimit(args)
	if whole <= 0 {
		return own, false
	}
	waited = waited.Truncate(time.Second)
	left := max(whole-waited, time.Second)
	if own > 0 && own <= left {
		return own, false
	}
	return left, waited > 0
}

// goLimit is the time limit go test gave the test program, 0 for none.
func goLimit(args []string) time.Duration {
	value, _ := argument(args, "timeout")
	limit, _ := time.ParseDuration(value)
	return limit
}

// withLimit is the test program's command line with another time limit.
func withLimit(args []string, limit time.Duration) []string {
	args = slices.DeleteFunc(slices.Clone(args), func(a string) bool { return strings.HasPrefix(a, "-test.timeout=") })
	if limit <= 0 {
		return args
	}
	return slices.Insert(args, 1, "-test.timeout="+limit.String())
}

// keepResult is the test program's command line with the flag that lets go test reuse the
// result. go test keeps the result of a package's tests together with the list of files
// and environment variables they read, which the test program writes to testlog.txt
// beside itself. With -exec, go test does not ask for that list, since the program might
// run on another machine, but it does take a list it finds. When a later Go looks for it
// elsewhere, packages are no longer "(cached)", and TestResultsAreReused fails.
func keepResult(args []string) []string {
	if _, given := argument(args, "testlogfile"); given || !inBuildFolder(args[0]) {
		return args
	}
	return slices.Insert(slices.Clone(args), 1, "-test.testlogfile="+filepath.Join(filepath.Dir(args[0]), "testlog.txt"))
}

// inBuildFolder reports whether a program is in the temporary folder go test builds in,
// such as /tmp/go-build123/b001, where it finds the list and which it removes.
func inBuildFolder(program string) bool {
	return strings.HasPrefix(filepath.Base(filepath.Dir(filepath.Dir(program))), "go-build")
}

// isTests reports whether a command line starts a test program that Go built, rather than
// any other program, such as npm. Only the first knows the flags that this file is about.
func isTests(args []string) bool {
	return testedPackage(args[0]) != "" || strings.HasSuffix(strings.TrimSuffix(args[0], ".exe"), ".test")
}

// testedPackage is the import path of the package that a test program tests, "" when the
// program does not say.
func testedPackage(program string) string {
	info, err := buildinfo.ReadFile(program)
	if err != nil || !strings.HasSuffix(info.Path, ".test") {
		return ""
	}
	return strings.TrimSuffix(info.Path, ".test")
}

// nameOf is what a program is remembered by and what the list calls it, the same in every
// copy of a project, so that all of them share what is remembered. For tests it is the
// package's import path. When they do not say, it is the folder they run in, and for another
// program that folder with the command line.
func nameOf(args []string) string {
	if tested := testedPackage(args[0]); tested != "" {
		return tested
	}
	folder, _ := os.Getwd()
	if folder = inModule(folder); isTests(args) {
		return folder
	}
	return folder + " " + commandLine(args)
}

// inModule is a folder by the Go module it is in, such as example.com/app/web, whatever is in
// it. Outside of any module it is the folder's own path.
func inModule(folder string) string {
	for top := folder; ; top = filepath.Dir(top) {
		if module := modulePath(filepath.Join(top, "go.mod")); module != "" {
			below, _ := filepath.Rel(top, folder)
			return path.Join(module, filepath.ToSlash(below))
		}
		if top == filepath.Dir(top) {
			return filepath.ToSlash(folder)
		}
	}
}

// modulePath is the path that a go.mod gives its module, "" when there is none.
func modulePath(file string) string {
	text, _ := os.ReadFile(file)
	for line := range strings.Lines(string(text)) {
		if words := strings.Fields(line); len(words) > 1 && words[0] == "module" {
			return strings.Trim(words[1], "\"`")
		}
	}
	return ""
}

// commandLine is a command line as one line of text.
func commandLine(args []string) string {
	return strings.Join(strings.Fields(strings.Join(args, " ")), " ")
}
