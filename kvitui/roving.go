package kvitui

import (
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/mod"
)

// A group of controls that acts as one, a row of tabs, a segmented control,
// a radio group, the sidebar, is one stop in the Tab order, and the arrow
// keys move inside it (KEY-9): Tab lands on the chosen member, or the first
// when none is chosen, and leaves the group again.

// siblings are the members of a group: the controls of one kind among a
// panel's parent's children, in order.
func siblings[T unison.Paneler](p *unison.Panel) []T {
	var out []T
	parent := p.Parent()
	if parent == nil {
		return out
	}
	for _, c := range parent.Children() {
		if m, ok := c.Self.(T); ok && !c.Hidden {
			out = append(out, m)
		}
	}
	return out
}

// roveStep is RoveStep, under the name the library's own groups call it by.
func roveStep[T unison.Paneler](members []T, from T, key unison.KeyCode, vertical, wrap bool) (T, bool) {
	return RoveStep(members, from, key, vertical, wrap)
}

// RoveStep is the member of a group a key moves to from one: the arrow keys
// along the group's way (Up and Down where vertical is set, Left and Right
// otherwise) to the member before or after, Home and End to the ends, and
// round from the last to the first where wrap is set. A disabled member is
// passed by.
//
// The caller builds members, so it decides which of a list's rows are passed
// by beyond the disabled ones, by leaving them out. A caller whose list has
// no Home and End does not pass those keys in.
//
// The second result is false when the key does not move: it is not an arrow
// along the group's way, Home or End, or there are fewer than two members,
// or from is not among them. The zero T with true means the key moves but
// there is nowhere to go, which is the end of a list that does not wrap; a
// caller that passes the key on at the end of its list treats that as the
// key not being used.
func RoveStep[T unison.Paneler](members []T, from T, key unison.KeyCode, vertical, wrap bool) (T, bool) {
	var none T
	at := -1
	for i, m := range members {
		if m.AsPanel() == from.AsPanel() {
			at = i
		}
	}
	n := len(members)
	// A member alone is no group: its keys go on to what holds it.
	if at < 0 || n < 2 {
		return none, false
	}
	back, forward := unison.KeyLeft, unison.KeyRight
	if vertical {
		back, forward = unison.KeyUp, unison.KeyDown
	}
	by := 0
	switch key {
	case back:
		by = -1
	case forward:
		by = 1
	case unison.KeyHome:
		at, by = -1, 1
	case unison.KeyEnd:
		at, by = n, -1
	default:
		return none, false
	}
	for range n {
		next := at + by
		if next < 0 || next >= n {
			if !wrap || key == unison.KeyHome || key == unison.KeyEnd {
				return none, true
			}
			next = (next + n) % n
		}
		at = next
		if members[at].AsPanel().Enabled() {
			return members[at], true
		}
	}
	return none, true
}

// oneStop makes one member of a group the group's one stop in the Tab order:
// the member holding the keyboard, which the arrows or a press moved to, or
// with the keyboard elsewhere the chosen member, or the first when none is
// chosen.
func oneStop[T unison.Paneler](members []T, chosen func(T) bool) {
	stop, found := 0, false
	for i, m := range members {
		if holdsKeyboard(m.AsPanel()) {
			stop = i
			break
		}
		if !found && chosen(m) {
			stop, found = i, true
		}
	}
	for i, m := range members {
		m.AsPanel().SetFocusable(i == stop)
	}
}

// holdsKeyboard reports whether a panel has its window's keyboard focus,
// which it keeps while another window is in front.
func holdsKeyboard(p *unison.Panel) bool {
	w := p.Window()
	return w != nil && p.Is(w.CurrentFocus())
}

// rove makes the control a member of a group that is one stop in the Tab
// order; stop is the group's oneStop. Only the stop can take the keyboard, so
// a press on another member first lets that one take it, and the stop goes
// where the keyboard goes: to the member it comes to, and back to the chosen
// one when it leaves the group. Called straight after initControl, whose
// callbacks it wraps.
func (c *control) rove(stop func()) {
	down, gained, lost := c.MouseDownCallback, c.GainedFocusCallback, c.LostFocusCallback
	c.MouseDownCallback = func(where geom.Point, button, clicks int, mods mod.Modifiers) bool {
		if button != unison.ButtonLeft || !c.Enabled() {
			return down(where, button, clicks, mods)
		}
		c.SetFocusable(true)
		used := down(where, button, clicks, mods)
		// Where what held the keyboard kept it, the stop stays where it was.
		stop()
		return used
	}
	c.GainedFocusCallback = func() {
		gained()
		stop()
	}
	c.LostFocusCallback = func() {
		lost()
		// The control still holds the keyboard while this runs.
		unison.InvokeTask(stop)
	}
}
