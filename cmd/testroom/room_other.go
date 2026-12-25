//go:build !linux

package main

import (
	"syscall"
	"time"
)

// openMemory gives none: there is no limit to read here, so the tests start at once.
func openMemory(folder string, args []string) (memory, error) { return nil, nil }

// attributes are what the test program is started with.
func attributes() *syscall.SysProcAttr { return nil }

// tookOver and ignoresHangup cannot tell here.
func tookOver(parent int) bool   { return false }
func ignoresHangup(pid int) bool { return false }

// These do nothing: only on Linux does testroom find the programs that the tests started.
func adoptOrphans(bool)         {}
func endLeftovers(time.Time)    {}
func endStarted(string, string) {}
func endMarked(string) int      { return 0 }
func putMark(string, string)    {}
func markOn(string) string      { return "" }
