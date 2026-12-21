package kvitui

import "github.com/richardwilkes/unison"

// tellHiddenFocus has OnFocusHidden told when the frame just drawn is the
// first without the control that has the keyboard. It is called once the frame
// is drawn and every popup the window drew itself is shown again (see
// holdPassing), so a popup on its way in does not count as hidden.
//
// The application is told after the frame rather than in the middle of it,
// since what it does moves the focus and may lay the window out again. By then
// it may have moved the keyboard itself or shown the control again, and is told
// nothing.
func (w *Window) tellHiddenFocus() {
	focus := w.CurrentFocus()
	if focus == nil || allShown(focus) {
		w.hiddenFocus = nil
		return
	}
	if w.OnFocusHidden == nil || focus == w.hiddenFocus {
		return
	}
	w.hiddenFocus = focus
	unison.InvokeTask(func() {
		if w.ui.windows[w.Window] == w && w.CurrentFocus() == focus && !allShown(focus) {
			if w.OnFocusHidden != nil {
				w.OnFocusHidden(focus)
			}
			return
		}
		if w.hiddenFocus == focus {
			w.hiddenFocus = nil
		}
	})
}
