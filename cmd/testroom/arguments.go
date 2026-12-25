package main

import (
	"debug/buildinfo"
	"os"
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

// testsName is the package a test program tests, by its import path, so that every copy
// of a project shares what is remembered about it. When the program does not say, it is
// the folder the tests run in.
func testsName(program string) string {
	if info, err := buildinfo.ReadFile(program); err == nil && strings.HasSuffix(info.Path, ".test") {
		return strings.TrimSuffix(info.Path, ".test")
	}
	folder, _ := os.Getwd()
	return filepath.ToSlash(folder)
}
