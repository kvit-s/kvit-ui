package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestTheFoldersOfKilledTestsAreRemovedAndNoOthers(t *testing.T) {
	if os.PathSeparator == '\\' {
		t.Skip("folders are not locked on Windows")
	}
	in := t.TempDir()
	made := func() *scratch {
		s := makeScratch(in, "1-1")
		if s == nil || s.lock == nil {
			t.Fatalf("the folder is %v", s)
		}
		if err := os.WriteFile(s.path+"/picture", nil, 0o600); err != nil {
			t.Fatal(err)
		}
		// A test of what a program does when it cannot save makes such a folder.
		if err := os.MkdirAll(s.path+"/disk/full", 0o700); err != nil {
			t.Fatal(err)
		}
		for _, folder := range []string{"/disk/full", "/disk"} {
			if err := os.WriteFile(s.path+folder+"/file", nil, 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(s.path+folder, 0); err != nil {
				t.Fatal(err)
			}
		}
		return s
	}
	running, failed, killed, passed := made(), made(), made(), made()
	if kept := failed.clear(false); kept != failed.path {
		t.Errorf("what failed tests left is in %q", kept)
	}
	passed.clear(true)
	// The system closes the files of a program that is killed.
	killed.lock.Close()
	// An earlier testroom did not lock its folders, and other programs have some too.
	for _, name := range []string{"roomy", "rooms"} {
		if err := os.Mkdir(filepath.Join(in, name), 0o700); err != nil {
			t.Fatal(err)
		}
	}

	removeKilled(in)
	var left []string
	entries, _ := os.ReadDir(in)
	for _, entry := range entries {
		left = append(left, filepath.Join(in, entry.Name()))
	}
	want := []string{running.path, failed.path, filepath.Join(in, "rooms"), filepath.Join(in, "roomy")}
	if !slices.Equal(left, want) {
		t.Errorf("left are %v, want %v", left, want)
	}
	if _, err := os.Stat(running.path + "/picture"); err != nil {
		t.Error(err)
	}
	running.clear(true)
	if _, err := os.Lstat(running.path); err == nil {
		t.Error("the folder of tests that ended is still there")
	}
	removeAll(failed.path) // t.TempDir cannot
}
