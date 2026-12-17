//go:build !windows

package phone

import "os/exec"

// withoutWindow leaves cmd as it is: a program here starts no console.
func withoutWindow(*exec.Cmd) {}
