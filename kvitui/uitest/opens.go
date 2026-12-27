package uitest

import (
	"errors"
	"slices"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/richardwilkes/unison"
)

// CheckOpens does act, which should be what opens a dialog, a popover, a menu
// or a window, lets the window settle, and fails the test when nothing opened
// or when something panicked on the way. what names what should open, as in
// "the New plant dialog".
//
// Use it for every dialog that asks the app's model for something while it is
// built, over a model that answers at once, as one in the same process does.
// The answer then arrives in the middle of building the dialog, and a callback
// that reads a field built further down panics. Over a connection the answer
// comes later, when every field is there, so using the app does not show it.
func (s *Session) CheckOpens(what string, act func()) {
	s.t.Helper()
	s.failRecovered(what + " was not tried")
	shown := func() (popups []*kvitui.Popup, windows []*unison.Window) {
		s.Do(func() {
			// A tooltip, or a tip that the window shows by itself, is not
			// what was asked for.
			popups = slices.DeleteFunc(s.Window.Popups(), func(p *kvitui.Popup) bool { return p.Passive || p.Ambient })
			windows = slices.Clone(unison.Windows())
		})
		return popups, windows
	}
	popupsBefore, windowsBefore := shown()
	act()
	s.Sync()
	if found := s.Recovered(); len(found) > 0 {
		s.t.Errorf("%s did not open properly: %v", what, errors.Join(found...))
		return
	}
	popups, windows := shown()
	opened := slices.ContainsFunc(popups, func(p *kvitui.Popup) bool { return !slices.Contains(popupsBefore, p) }) ||
		slices.ContainsFunc(windows, func(w *unison.Window) bool { return !slices.Contains(windowsBefore, w) })
	if !opened {
		s.t.Errorf("%s did not open: no dialog, popover, menu or window was added", what)
	}
}
