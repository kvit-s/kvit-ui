//go:build !windows

package platform

// windowsClipboardFiles is no files: only a Windows program reads Windows'
// clipboard for them.
func windowsClipboardFiles() []string { return nil }
