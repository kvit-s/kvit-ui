package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// scratch is the folder for a test program's temporary files. Where /tmp is a folder in
// memory, what a program that is ended leaves there keeps its memory, so testroom has to
// know what to remove.
//
// testroom has the folder locked for as long as the tests run, and marked with the sticky
// bit, which means nothing for a folder that only its owner can write in. When it keeps the
// folder of failed tests, it takes the bit off. A folder with the bit that nobody has locked
// is one whose testroom was killed. The next testroom removes it, and ends what the killed
// one had started, which it knows from the mark that the folder has too (removeKilled).
type scratch struct {
	path string
	// lock is nil where folders cannot be locked, and the folder then has no sticky bit.
	lock *os.File
}

// scratchName is how the names of the folders begin. They are short because the path of a
// Unix socket, which tests make there, can have no more than 107 bytes. They are not "tr"
// and a number: Kvit Works' test runner names its own folders so, and removes each one there
// that no runner has locked.
const scratchName = "room"

// makeScratch makes a folder, nil when it cannot. mark is what the programs have in their
// environment that get the folder (markVariable).
func makeScratch(in, mark string) *scratch {
	for i := range int64(10000) {
		path := filepath.Join(in, scratchName+strconv.FormatInt(i, 36))
		err := os.Mkdir(path, 0o700)
		if err == nil {
			s := &scratch{path: path, lock: openOwn(path)}
			if s.lock != nil && lockAlone(s.lock) {
				putMark(path, mark)
				_ = s.lock.Chmod(0o700 | os.ModeSticky)
			}
			return s
		}
		if !errors.Is(err, os.ErrExist) {
			break
		}
	}
	return nil
}

// clear removes the folder with all that is in it, or only when it is empty, and returns its
// path when it is still there. What failed tests left may say why they did.
func (s *scratch) clear(all bool) (kept string) {
	if s == nil {
		return ""
	}
	if s.lock != nil {
		defer s.lock.Close()
	}
	if all {
		removeAll(s.path)
		return ""
	}
	if os.Remove(s.path) == nil {
		return ""
	}
	if s.lock != nil {
		_ = s.lock.Chmod(0o700)
	}
	return s.path
}

// removeAll removes a folder with all that is in it, also where a test had made a folder that
// it cannot write in, to see what a program does then, and was ended before it could undo that.
func removeAll(path string) {
	if os.RemoveAll(path) == nil {
		return
	}
	_ = filepath.WalkDir(path, func(path string, entry fs.DirEntry, _ error) error {
		if entry != nil && entry.IsDir() {
			if info, err := entry.Info(); err == nil {
				_ = os.Chmod(path, info.Mode()|0o700)
			}
		}
		return nil
	})
	_ = os.RemoveAll(path)
}

// removeKilled removes the folders of tests and other programs whose testroom was killed. It
// ends what is still running of those first, and returns how many processes that were.
// Something that a program left running on purpose goes on, since its testroom was not
// killed and removed the folder itself.
func removeKilled(in string) (ended int) {
	entries, _ := os.ReadDir(in)
	for _, entry := range entries {
		if !strings.HasPrefix(entry.Name(), scratchName) {
			continue
		}
		path := filepath.Join(in, entry.Name())
		// One without the bit may be about to be locked by the testroom that made it.
		if is, err := os.Lstat(path); err != nil || is.Mode()&os.ModeSticky == 0 {
			continue
		}
		folder := openOwn(path)
		if folder == nil {
			continue
		}
		if lockAlone(folder) {
			// Before the lock its testroom may have ended after all, and kept the folder, or
			// removed it, and another may have made a new one of that name.
			was, err := folder.Stat()
			is, gone := os.Lstat(path)
			if err == nil && gone == nil && was.Mode()&os.ModeSticky != 0 && os.SameFile(was, is) {
				ended += endMarked(markOn(path))
				removeAll(path)
			}
		}
		folder.Close()
	}
	return ended
}

// endedKilled says how many processes removeKilled has ended.
func endedKilled(ended int) string {
	return fmt.Sprintf("ended %d processes that went on after their testroom was killed", ended)
}
