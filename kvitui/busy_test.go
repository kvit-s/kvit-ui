package kvitui_test

import (
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/unison"
)

// The busy pointer shows over a window while Busy holds it, where the arrow
// would be, including over a component that sets the arrow itself, while a
// field keeps its I-beam; the arrow comes back with the last of overlapping
// calls, and calling done twice ends only one. It does not show on the macOS
// form, nor while a progress bar or ring is in the window (FDB-2).
func TestTheBusyPointer(t *testing.T) {
	var words *kvitui.Label
	var field *kvitui.Field
	var link *kvitui.Link
	var ring *kvitui.ProgressRing
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		words = kvitui.NewLabel(ui, "Accounts")
		field = kvitui.NewField(ui)
		field.Label = "Payee"
		link = kvitui.NewLink(ui, "Open the statement")
		link.SetEnabled(false)
		ring = kvitui.NewProgressRing(ui, "Reading the statement")
		ring.Hidden = true
		return kvitui.Column(ui, kvitui.SizeSpace, kvitui.Left(words), kvitui.Width(ui, kvitui.Px(240), field), kvitui.Left(link), kvitui.Left(ring))
	})
	over := func(p unison.Paneler) *unison.Cursor {
		s.Screen.MouseMove(s.Screen.PanelCenter(p), 0)
		s.Sync()
		return s.Screen.Cursor()
	}
	busyNow := func(what string, p unison.Paneler, want bool) {
		t.Helper()
		var busy *unison.Cursor
		s.Do(func() { busy = kvitui.BusyPointer() })
		if got := over(p) == busy; got != want {
			t.Errorf("%s: the busy pointer shows: %v, want %v", what, got, want)
		}
	}
	busyNow("before Busy", words, false)
	var first, second func()
	s.Do(func() { first = s.Window.Busy() })
	busyNow("while busy, over words", words, true)
	busyNow("while busy, over a link that cannot be followed", link, true)
	if c := over(field); c != unison.TextCursor() {
		t.Error("while busy, a field lost its I-beam")
	}
	s.Do(func() { second = s.Window.Busy() })
	s.Do(first)
	s.Do(first)
	busyNow("with one of two calls ended, the first twice", words, true)

	s.Do(func() {
		ring.Hidden = false
		s.Window.Content().MarkForLayoutRecursively()
	})
	s.Sync()
	busyNow("with a ring in the window", words, false)
	s.Do(func() { ring.Hidden = true })
	s.Sync()
	busyNow("with the ring hidden again", words, true)

	s.SetForm(kvitui.FormMac)
	busyNow("on the macOS form", words, false)
	s.SetForm(kvitui.FormWindows)
	busyNow("back on the Windows form", words, true)

	s.Do(second)
	busyNow("once both calls ended", words, false)
}
