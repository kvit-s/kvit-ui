package kvitui

import (
	"time"

	"github.com/richardwilkes/unison"
)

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

// SetRingClock makes progress rings read the time from now, and returns what
// puts the clock back. A test registers the return with t.Cleanup before it
// starts a headless screen, so it runs once the screen has stopped.
func SetRingClock(now func() time.Time) (restore func()) {
	saved := ringNow
	ringNow = now
	return func() { ringNow = saved }
}

// SetRedrawScheduler makes progress rings and progress bars ask to be drawn
// again through after rather than through unison's timer, so a test sees
// each request and runs its task when it chooses; it returns what puts
// unison's timer back.
func SetRedrawScheduler(after func(task func(), wait time.Duration)) (restore func()) {
	saved := redrawAfter
	redrawAfter = after
	return func() { redrawAfter = saved }
}

// BusyPointer is the pointer Window.Busy shows.
func BusyPointer() *unison.Cursor { return busyArrow() }

// NativeBarTitles are the titles of the menus, after the app menu, that the
// bar puts in the system's menu bar on a Mac, read from unison's own menu bar
// here, which is built by the same code.
func NativeBarTitles(b *MenuBar, w *Window) []string {
	b.installNative(w)
	var titles []string
	for i := 1; i < b.ui.nativeBar.Count(); i++ {
		titles = append(titles, b.ui.nativeBar.ItemAtIndex(i).Title())
	}
	return titles
}

// WholeTipsTold are the tooltips with Whole that the window last told the
// pointer is on their panels.
func (w *Window) WholeTipsTold() (tips []*Tooltip) {
	for _, p := range w.tips.told {
		if t := p.Value(); t != nil {
			tips = append(tips, t)
		}
	}
	return tips
}
