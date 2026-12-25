// Command testroom runs go test so that each test program starts once there is memory for
// it, and any other go command so that nothing is left of it when it is stopped:
//
//	go build -o build/testroom github.com/kvit-s/kvit-ui/cmd/testroom
//	build/testroom go vet ./...
//	build/testroom -timeout 25m go test ./...
//
// go test then starts every test program through testroom too. It can also be told to
// without the testroom in front, which leaves out what is said below of go commands:
//
//	go test -timeout 3h -exec "$PWD/build/testroom -timeout 25m" ./...
//
// # Memory
//
// When several projects are tested on one machine at once, their test programs can fill
// its memory, or the limit of the memory group they all run in. The kernel then holds
// every process of the group back, and the tests stand still until their time limits end
// them. testroom avoids this in two ways:
//
//   - It remembers the most memory each package's test program held, and starts the
//     program only where there is room for that, beside what the test programs already
//     running have still to take. When none is running, it starts one however short memory
//     is.
//   - When memory has been short for ten seconds all the same, the largest test program is
//     ended, and started again once there is room. While that has not helped, the next one
//     follows every five seconds. The one that started first is never ended, so the tests
//     always get on.
//
// The testrooms of all projects see each other through one file in the user's cache
// folder, kvit/budget/testroom/programs, which has a line for each test program that is
// running or waiting. The file log beside it says which tests waited and which were ended.
// TESTROOM_DIR names another folder. When a project starts its test programs with a runner
// of its own, that runner puts them on the same list with the package testlist, which also
// decides which program may start and which is ended.
//
// The time a test program waits counts toward go test's -timeout, so that one has to be
// long, and testroom's own -timeout is the limit the tests get. The seconds go test
// prints beside a package have the wait in them.
//
// # A run that is stopped
//
// testroom ends what it runs when it is sent SIGINT, SIGTERM or SIGHUP, and when the
// program that started it has ended, as a script that was sent a signal alone. It passes
// the signal on, ends what goes on after two seconds with SIGKILL, and then ends what the
// tests had started and removes their temporary files. The go command builds in a folder
// that testroom empties, which go itself does not do when a signal ends it. After SIGKILL
// to all of them at once, the project's next run empties that folder, and the next testroom
// removes the tests' files (removeKilled). Those of tests that failed stay.
//
// # Results that are used again
//
// go test prints "(cached)" for a package when all it noted about the tests is as before.
// testroom has it note which files the tests read (keepResult), gives the folder it builds
// in the same name in every run (buildFolder), and keeps git status from changing .git.
// CLAUDE.md says what a project's script has to see to.
//
// # Other systems
//
// This works on Linux. On Windows and macOS testroom starts the test programs at once, and
// does not look for what they had started. On Windows it does not empty the folder that go
// builds in either.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/kvit-s/kvit-ui/cmd/testroom/testlist"
)

func main() { os.Exit(command(os.Args[1:])) }

func command(args []string) int {
	began := time.Now()
	flags := flag.NewFlagSet("testroom", flag.ContinueOnError)
	limit := flags.Duration("timeout", 0, "the tests' own time limit, without the wait for memory (default 10m in front of go test, and after -exec what is left of go test's own)")
	flags.Usage = func() {
		fmt.Fprintln(flags.Output(), `usage: testroom -timeout 25m go test PACKAGES
       testroom go vet PACKAGES
       go test -timeout 3h -exec "testroom -timeout 25m" PACKAGES`)
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if flags.NArg() == 0 {
		flags.Usage()
		return 2
	}

	if flags.Arg(0) == "go" {
		g := &goCommand{args: flags.Args(), limit: *limit, stop: stopSignals(!outlives(os.Getppid())), notes: os.Stderr}
		code, stopped := g.run()
		if stopped != nil && stopped != syscall.SIGQUIT {
			endBy(stopped)
		}
		return code
	}

	r := &run{args: flags.Args(), limit: *limit, began: began, stop: stopSignals(true), out: os.Stdout, notes: os.Stderr}
	var err error
	if r.memory, err = openMemory(testlist.Folder(), r.args); err != nil {
		// Tests that run without the others' knowing are better than none.
		r.note("the tests start without a look at the memory: %v", err)
	}
	if r.memory != nil {
		if log, err := openLog(testlist.Folder(), testsName(r.args[0])); err == nil {
			defer log.file.Close()
			r.notes = io.MultiWriter(r.notes, log)
		}
	}
	return r.run()
}

// stopSignals gets the signals that end what testroom runs. When the program that started
// testroom ends first, such as a script or go test that was ended alone, it gets SIGTERM,
// if withParent.
func stopSignals(withParent bool) chan os.Signal {
	stop := make(chan os.Signal, 4)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM, syscall.SIGQUIT)
	if !signal.Ignored(syscall.SIGHUP) { // as nohup has it
		signal.Notify(stop, syscall.SIGHUP)
	}
	// Without this testroom would end when it writes what the tests said to a go test that
	// is gone, before it has removed their files.
	signal.Notify(make(chan os.Signal, 1), syscall.SIGPIPE)
	if parent := os.Getppid(); withParent {
		go func() {
			for os.Getppid() == parent && !tookOver(parent) {
				time.Sleep(testlist.LookEvery)
			}
			stop <- syscall.SIGTERM
		}()
	}
	return stop
}

// outlives reports whether testroom was started to go on after its parent, with nohup. When a
// script was started so, the script ignores the signal too, and testroom ends with it.
func outlives(parent int) bool {
	return signal.Ignored(syscall.SIGHUP) && !ignoresHangup(parent)
}

// endBy ends testroom by a signal that it was sent. A shell goes on with its script after
// Ctrl+C when the command that ran then ends in any other way.
func endBy(s os.Signal) {
	signal.Reset(s)
	if self, err := os.FindProcess(os.Getpid()); err == nil && self.Signal(s) == nil {
		time.Sleep(time.Second)
	}
}

// log is the file that keeps what testrooms said about their tests, such as how long they
// waited: go test does not show what tests that passed have printed.
type log struct {
	file  *os.File
	tests string
}

func openLog(folder, tests string) (*log, error) {
	name := filepath.Join(folder, "log")
	how := os.O_APPEND
	if info, err := os.Stat(name); err == nil && info.Size() > 1<<20 {
		how |= os.O_TRUNC
	}
	file, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|how, 0o644)
	return &log{file: file, tests: tests}, err
}

func (l *log) Write(said []byte) (int, error) {
	_, err := fmt.Fprintf(l.file, "%s %s: %s", time.Now().Format(time.DateTime), l.tests, bytes.TrimPrefix(said, []byte("testroom: ")))
	return len(said), err
}
