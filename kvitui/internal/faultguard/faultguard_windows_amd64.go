package faultguard

import (
	"fmt"

	"golang.org/x/sys/windows"
)

var procAddVectoredContinueHandler = windows.NewLazySystemDLL("kernel32.dll").NewProc("AddVectoredContinueHandler")

// handlerAddress is where continueHandled begins, as Windows calls it. The
// handler is assembly rather than a Go callback (windows.NewCallback) because
// it runs in the middle of a fault, on any thread, where Go code may not.
func handlerAddress() uintptr

// install puts the guard before the continue handlers there are, the Go
// runtime's among them.
func install() error {
	// Call panics when Windows has no such function; Find says so instead.
	if err := procAddVectoredContinueHandler.Find(); err != nil {
		return err
	}
	const first = 1
	if handler, _, err := procAddVectoredContinueHandler.Call(first, handlerAddress()); handler == 0 {
		return fmt.Errorf("AddVectoredContinueHandler: %w", err)
	}
	return nil
}
