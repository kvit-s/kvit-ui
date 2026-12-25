// Command testroom runs one test program once there is memory for it. go test starts
// every test program through it with -exec:
//
//	go build -o build/testroom github.com/kvit-s/kvit-ui/cmd/testroom
//	go test -timeout 3h -exec "$PWD/build/testroom -timeout 25m" ./...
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
// go test prints "(cached)" for a package that has not changed, and does so for a run
// with testroom too (keepResult in arguments.go).
//
// This works on Linux. On Windows and macOS testroom starts the program at once.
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
	limit := flags.Duration("timeout", 0, "the tests' own time limit, without the wait for memory; 0 leaves them what is left of go test's")
	flags.Usage = func() {
		fmt.Fprintln(flags.Output(), `usage: go test -timeout 3h -exec "testroom -timeout 25m" PACKAGES`)
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if flags.NArg() == 0 {
		flags.Usage()
		return 2
	}

	r := &run{args: flags.Args(), limit: *limit, began: began, stop: make(chan os.Signal, 4), out: os.Stdout, notes: os.Stderr}
	signal.Notify(r.stop, os.Interrupt, syscall.SIGTERM, syscall.SIGQUIT)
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
