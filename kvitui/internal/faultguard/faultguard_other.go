//go:build !windows || !amd64

package faultguard

// install does nothing here: only Windows loads other programs' code into a
// file chooser, and the handler is written for amd64 alone.
func install() error { return nil }
