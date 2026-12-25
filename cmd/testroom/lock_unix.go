//go:build unix

package main

import (
	"os"
	"syscall"
)

// openOwn opens a folder of this user's, and gives nil for anything else, such as a link:
// everybody can write in /tmp, and testroom empties the folder.
func openOwn(path string) *os.File {
	folder, err := os.OpenFile(path, os.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return nil
	}
	if info, err := folder.Stat(); err == nil {
		if about, ok := info.Sys().(*syscall.Stat_t); ok && int(about.Uid) == os.Getuid() {
			return folder
		}
	}
	folder.Close()
	return nil
}

// lockAlone locks a folder for testroom alone, if no other testroom has it.
func lockAlone(folder *os.File) bool {
	return syscall.Flock(int(folder.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) == nil
}

// lockShared locks a folder together with others, once none has it alone.
func lockShared(folder *os.File) {
	for syscall.Flock(int(folder.Fd()), syscall.LOCK_SH) == syscall.EINTR {
	}
}
