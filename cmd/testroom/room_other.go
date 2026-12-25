//go:build !linux

package main

import "syscall"

// openMemory gives none: there is no limit to read here, so the tests start at once.
func openMemory(folder string, args []string) (memory, error) { return nil, nil }

// attributes are what the test program is started with.
func attributes() *syscall.SysProcAttr { return nil }
