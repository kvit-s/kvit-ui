// Package testlist is the list of the test programs that run or wait for memory on this
// machine, and what follows from it: whether another may start, and which one gives its
// memory back when memory runs short. testroom puts each test program on it. When a
// project starts its test programs with a runner of its own, that runner puts them on the
// list with this package, and they and the testrooms' then share the memory.
//
// The runner has an Entry for each test program:
//
//	entry, err := testlist.Join(testlist.Folder(), testlist.Tests{Name: "example.com/app", Needs: 500 << 20})
//	defer entry.Close()
//	for !entry.TryStart(time.Now()) {
//		time.Sleep(testlist.LookEvery)
//	}
//	// Start the program.
//	entry.Follow(pid)
//	// Every LookEvery until the program ends:
//	if entry.Look(time.Now()) {
//		// End the program and all it started, and begin again with TryStart.
//	}
//
// An entry is used by one goroutine at a time. Several entries, in one program or in
// several, can be used at once.
//
// This works on Linux. On Windows and macOS Join returns a nil Entry, with which every
// program may start at once and none has to give its memory back, so a runner needs no
// case of its own for them.
package testlist

import (
	"os"
	"path/filepath"
	"time"
)

// LookEvery is how often a waiting program asks whether it may start, and a running one
// is looked at.
const LookEvery = 500 * time.Millisecond

// Inside is the environment variable that is set for the tests of a program on the list.
// Join returns a nil Entry where it is set. When a test runs tests itself, it waits for
// them, so they cannot wait for the memory that the test holds.
const Inside = "TESTROOM_INSIDE"

// Tests is what the others are told of a test program.
type Tests struct {
	// Name is the package it tests, for a person who reads the list.
	Name string
	// Needs is the most memory it is taken to hold, in bytes.
	Needs int64
	// Stays says that it is never ended to give its memory back, as when what it printed
	// is out already.
	Stays bool
}

// Folder is where the list of this user's test programs is. TESTROOM_DIR names another
// folder.
func Folder() string {
	if folder := os.Getenv("TESTROOM_DIR"); folder != "" {
		return folder
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		cache = os.TempDir()
	}
	return filepath.Join(cache, "kvit", "budget", "testroom")
}
