package kvitui

import "github.com/richardwilkes/unison"

// KeyTurn reports whether a window is handling a key press now, so that
// focus gained now was moved by a key. It is false for a press of the
// pointer and for the focus a window hands its first control when it opens.
func (u *UI) KeyTurn() bool { return u.keyTurn }

// WatchKeys makes a window report its key presses to KeyTurn, and draw the
// focus ring of whichever Kvit control holds its keyboard focus. A Kvit
// window, and any window a Kvit control is laid out in, is watched already;
// this is for a panel of an application's own in any other unison window.
// Calling it again for the same window does nothing.
//
// The watch wraps the window's KeyDownCallback and calls the one it
// replaced. An application that sets its own afterwards has to call the one
// it replaces.
func (u *UI) WatchKeys(w *unison.Window) {
	if w != nil {
		u.watchWindow(w)
	}
}

// FocusPressed gives p the focus because the pointer was pressed on it. Call it
// from the MouseDownCallback of a panel of an application's own, in place of
// the panel's RequestFocus. Kvit's controls do the same.
//
// A Region or a Sidebar around p then leaves it where it is, though it would
// bring all of p into view for the keyboard. Content that scrolls while the
// button is held takes p from under the pointer, so that the release misses it,
// falls on another of its rows or counts as a drag.
func (u *UI) FocusPressed(p unison.Paneler) { u.whilePressed(p.AsPanel(), p.AsPanel().RequestFocus) }

// whilePressed runs do, which gives p the focus because of a press on it.
func (u *UI) whilePressed(p *unison.Panel, do func()) {
	previous := u.pressed
	u.pressed = p
	defer func() { u.pressed = previous }()
	do()
}

// tookPress reports whether the focus is coming to p from a press on it or on
// what holds it.
func (u *UI) tookPress(p *unison.Panel) bool { return u.pressed != nil && within(p, u.pressed) }

// KeyFocus tracks, for a panel that takes the focus itself, whether the
// focus it holds came from the keyboard, by the rule Kvit's controls use: a
// key moved it there, or the component asked for it as an arrow key does,
// and a press of the pointer did not. The panel shows its focus ring while
// Shows answers true.
//
// Call Pressed from the panel's MouseDownCallback before it asks for the
// focus, which it does with UI.FocusPressed, Asked before the component gives
// the panel the focus itself, Gained from its GainedFocusCallback and Lost
// from its LostFocusCallback.
type KeyFocus struct {
	// KeptOnPress keeps the keyboard focus shown on a panel that holds it
	// when the panel is pressed, where Pressed otherwise ends it. A press on
	// a panel that does not hold the focus still gives it focus that does
	// not show.
	KeptOnPress bool

	pressed, asked, keyboard bool
}

// Pressed says a press is about to give the panel the focus. A press on a
// panel that holds the focus already ends any keyboard focus shown, unless
// KeptOnPress.
func (f *KeyFocus) Pressed() {
	f.pressed = true
	if !f.KeptOnPress {
		f.keyboard = false
	}
}

// Asked says the component is about to give the panel the focus itself, as
// an arrow key in a list does.
func (f *KeyFocus) Asked() { f.asked = true }

// Gained records where the focus just gained came from.
func (f *KeyFocus) Gained(ui *UI) {
	f.keyboard = !f.pressed && (f.asked || ui.keyTurn)
	f.pressed, f.asked = false, false
}

// Lost records that the focus has gone.
func (f *KeyFocus) Lost() { f.pressed, f.asked, f.keyboard = false, false, false }

// Shows reports whether p holds the focus and it came from the keyboard.
func (f *KeyFocus) Shows(p *unison.Panel) bool { return f.keyboard && p != nil && p.Focused() }
