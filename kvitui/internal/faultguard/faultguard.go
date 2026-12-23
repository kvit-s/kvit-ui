// Package faultguard keeps a fault that another program's code has already
// dealt with from ending this program on Windows.
//
// An open, save or folder chooser runs inside the program that opens it. A
// right click in it loads the menu add-ons of every program that adds to that
// menu into the same process. An add-on written in .NET may read address 0,
// which .NET expects: its vectored exception handler moves the instruction
// pointer to .NET's own code for a null reference and tells Windows to go on.
// Windows then calls the vectored continue handlers, and the last of them is
// the Go runtime's (lastcontinuehandler in runtime/signal_windows.go), which
// takes every fault outside Go's code that reaches it for one nobody handled
// and exits with status 2. A program started from its icon has no standard
// error to print the report to, so it closes with no message.
//
// The guard is a continue handler that runs before the Go runtime's and lets
// the program go on when a handler has moved the instruction pointer away
// from the fault's address. A fault nobody handled still ends the program with
// Go's report. So do one handled by going on at the same address, which looks
// the same from here, and any breakpoint.
package faultguard

import "sync"

// Install turns the guard on for the whole process, for as long as it runs. A
// second call does nothing but answer what the first one did. On anything but
// Windows on amd64 there is nothing to turn on, and it answers nil.
var Install = sync.OnceValue(install)
