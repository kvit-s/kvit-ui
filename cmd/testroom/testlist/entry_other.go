//go:build !linux

package testlist

import "time"

// Entry is a test program's place on the list, which only Linux has.
type Entry struct{}

// Join returns nil: there is no limit to read here.
func Join(folder string, tests Tests) (*Entry, error) { return nil, nil }

// TryStart reports that the program may start.
func (e *Entry) TryStart(now time.Time) bool { return true }

// Follow does nothing here.
func (e *Entry) Follow(pid int) {}

// Look reports that the program keeps its memory.
func (e *Entry) Look(now time.Time) (giveBack bool) { return false }

// Most is 0 here.
func (e *Entry) Most() int64 { return 0 }

// WasShort reports that memory was not short.
func (e *Entry) WasShort(now time.Time) bool { return false }

// NeedsAtLeast does nothing here.
func (e *Entry) NeedsAtLeast(bytes int64) {}

// Close does nothing here.
func (e *Entry) Close() {}
