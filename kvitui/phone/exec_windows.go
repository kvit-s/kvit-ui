package phone

import (
	"os/exec"
	"syscall"

	"golang.org/x/sys/windows"
)

// withoutWindow runs cmd with no console window: the app has a window of its
// own, or none in the tray, and a console flashing up would take the focus
// from what the owner is doing.
func withoutWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
}
