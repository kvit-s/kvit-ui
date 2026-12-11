package kvitui

import "time"

// SetCaretRestAfter shortens, for a test, how long a field's caret blinks
// with the field left alone, and returns what puts it back. A test registers
// the return with t.Cleanup before it starts a headless screen, so it runs
// once the screen has stopped.
func SetCaretRestAfter(d time.Duration) (restore func()) {
	saved := caretRestAfter
	caretRestAfter = d
	return func() { caretRestAfter = saved }
}

// NativeMenuLines are the lines the system's menu bar on a Mac shows now in
// one of its menus, as that menu asks for them each time it opens: those of
// the bar of the window in front. A standard menu is named by its kind, with
// title "", and one of the app's own by its title without the access key,
// with std MenuNone.
func NativeMenuLines(u *UI, std StdMenu, title string) []MenuItem {
	return u.nativeLines(barKey{std: std, title: title})
}
