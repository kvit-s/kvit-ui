package tokens

import "time"

// How long Kvit's own look, Windows 11 and macOS take to open a menu, move a
// switch's knob or slide a pane, and along which curve. This file is edited by
// hand, as look.go is.
//
// The Windows values are WinUI 3's own (microsoft/microsoft-ui-xaml). Its
// theme files under controls/dev give those of the dialog, the toggle switch's
// knob size, the slider, the scroll bar, the selector bar, the expander, the
// split view, the buttons and the navigation view; its source gives those of
// the navigation view's mark (NavigationView.cpp), of the menu
// (MenuFlyout_Partial.cpp, LayoutTransition_partial.cpp), of a combo box's
// list (ThemeAnimations.cpp) and of the teaching tip (TeachingTip.cpp). Four
// are asked of Windows itself there, by name: a flyout's coming and going, a
// fade in, a fade out and a move to a new place. Their values are the ones
// Microsoft's WinJS gives the animations of those names (winjs/winjs,
// src/js/WinJS/Animations.js).
//
// Apple publishes no lengths for its controls. Everything that moves in the
// Mac's look takes AppKit's default length for an animation, a quarter of a
// second, on Core Animation's default curve, and what it moves is not from a
// published source; all of it is to be checked against a Mac
// (docs/system-look-plan.md).

// Curve is a cubic Bézier curve from 0 to 1, given by its two control points
// as XAML's KeySpline and CSS's cubic-bezier give it. The zero Curve is a
// steady pace.
type Curve struct{ X1, Y1, X2, Y2 float64 }

// At is how far along the motion is once a share of its time has gone by.
func (c Curve) At(share float64) float64 {
	switch {
	case share <= 0:
		return 0
	case share >= 1:
		return 1
	case c == Curve{}:
		return share
	}
	at := func(a, b, t float64) float64 {
		u := 1 - t
		return 3*u*u*t*a + 3*u*t*t*b + t*t*t
	}
	// The curve's x never falls while X1 and X2 are between 0 and 1, so the
	// point over a share of the time is found by halving.
	low, high := 0.0, 1.0
	for range 40 {
		mid := (low + high) / 2
		if at(c.X1, c.X2, mid) < share {
			low = mid
		} else {
			high = mid
		}
	}
	return at(c.Y1, c.Y2, (low+high)/2)
}

// Motion is one movement: how long it takes, after what wait, and along which
// curve. The zero Motion is over as it starts.
type Motion struct {
	Wait, Length time.Duration
	Curve        Curve
}

// End is how long after its start the motion is over.
func (m Motion) End() time.Duration { return m.Wait + m.Length }

// At is how far along the motion is a time after it started, from 0 to 1.
func (m Motion) At(since time.Duration) float64 {
	if since >= m.End() {
		return 1
	}
	if since <= m.Wait {
		return 0
	}
	return m.Curve.At(float64(since-m.Wait) / float64(m.Length))
}

// Passage is how a surface comes into a window, or how it leaves one. The zero
// Passage is at once.
type Passage struct {
	// Fade is how it comes to be seen through less and less, or leaves the
	// other way about.
	Fade Motion
	// Move is the motion of everything below, none of which moves without it.
	Move Motion
	// Scale is the size it comes from or leaves at, as a share of its own, 0
	// for one that keeps its size.
	Scale float64
	// Slide is how far it starts towards what it opened from, in pixels.
	Slide int
	// Roll is the share of its height not yet shown as it starts to roll out
	// from what it opened from, its contents sliding along with its far edge.
	Roll float64
	// Split is the share of its height shown as it starts to open both ways
	// from its chosen line, or as it ends closing back to it, 0 for neither.
	Split float64
	// Point is the width and height it grows from beside what it points at,
	// or shrinks to, 0 for neither.
	Point int
	// Grow says it grows out of what it opened from: it starts beside that,
	// as wide as that is, or at the point pressed for a context menu. Half of
	// the difference in size is taken up by drawing it smaller and the rest by
	// not showing what is farthest from where it started. A surface that is
	// not beside what it opened from only fades.
	Grow bool
}

// End is how long after its start the passage is over.
func (p Passage) End() time.Duration { return max(p.Fade.End(), p.Move.End()) }

// SurfaceMotion is how a surface comes and goes.
type SurfaceMotion struct{ In, Out Passage }

// LookMotion is how a look moves what moves in it.
type LookMotion struct {
	// Dialog is a dialog's, and that of the shade behind it.
	Dialog SurfaceMotion
	// Menu is a menu's, Submenu that of one opened from a line of another, and
	// List that of a select's options.
	Menu, Submenu, List SurfaceMotion
	// Flyout is a popover's.
	Flyout SurfaceMotion
	// Tip is the motion of what only informs: a tooltip, a hover card, a toast.
	Tip SurfaceMotion
	// Pointer is that of a teaching tip, which points at what it explains.
	Pointer SurfaceMotion
	// Knob moves a switch's knob along its track, and KnobSize changes the
	// knob's size under the pointer and while it is pressed.
	Knob, KnobSize Motion
	// Dot brings the dot in a slider's thumb back to its size at rest, and
	// DotOver changes it under the pointer and while it is dragged.
	Dot, DotOver Motion
	// Widen and Narrow change the width of a scroll bar the pointer came onto
	// or left.
	Widen, Narrow Motion
	// Open and Close move a sidebar and a pane.
	Open, Close Motion
	// Unfold and Fold open and close a section, and the strip that asks for
	// confirmation in place.
	Unfold, Fold Motion
	// Mark grows the accent mark under the chosen one of a row from MarkFrom
	// of its width.
	Mark     Motion
	MarkFrom float64
	// Ground changes the colour of a button's ground under the pointer and
	// while it is pressed.
	Ground Motion
	// Reorder moves the items of a list, and the rows of a table, when their
	// order changes.
	Reorder Motion
	// Page brings another page in, as the one shown leaves.
	Page Motion
	// Reach and Follow move the accent mark of the sidebar to another place:
	// its edge on that side goes there first, and the other edge follows.
	// Swap is for a place further in or out, where the mark of the one
	// shrinks away as that of the other grows.
	Reach, Follow, Swap Motion
}

// KvitMotion is how Kvit's own look moves popups, the ground of a control
// under the pointer and the items of a list. What else moves in it, as the
// sidebar does, has its length in the component.
func KvitMotion() LookMotion {
	const quick, short = 100 * time.Millisecond, 120 * time.Millisecond
	leave := Passage{Fade: Motion{Length: quick}}
	fade := SurfaceMotion{In: Passage{Fade: Motion{Length: short}}, Out: leave}
	// Seen in full halfway through its growth, so that its words can be read
	// before it is in its place.
	const growth = 180 * time.Millisecond
	grow := SurfaceMotion{
		In:  Passage{Fade: Motion{Length: growth / 2}, Move: Motion{Length: growth, Curve: Curve{0.2, 0, 0, 1}}, Grow: true},
		Out: leave,
	}
	return LookMotion{
		Dialog: fade, Tip: fade,
		Menu: grow, Submenu: grow, List: grow, Flyout: grow, Pointer: grow,
		Ground:  Motion{Length: short},
		Reorder: Motion{Length: 320 * time.Millisecond, Curve: Curve{0.35, 0, 0.2, 1}},
		Page:    Motion{Length: 240 * time.Millisecond, Curve: Curve{0.2, 0, 0, 1}},
		Unfold:  Motion{Length: 200 * time.Millisecond, Curve: Curve{0.2, 0, 0, 1}},
		Fold:    Motion{Length: 160 * time.Millisecond, Curve: Curve{0.2, 0, 0, 1}},
	}
}

// The lengths WinUI 3 moves its controls in, by the names it gives them.
const (
	controlFaster = 83 * time.Millisecond
	controlFast   = 167 * time.Millisecond
	controlNormal = 250 * time.Millisecond
)

// WindowsMotion is how Windows 11 moves its controls, as WinUI 3 does.
func WindowsMotion() LookMotion {
	// ControlFastOutSlowInKeySpline: fast at first, coming to rest slowly.
	settle := Curve{0, 0, 0, 1}
	// The curve of the animations Windows keeps in its own theme.
	glide := Curve{0.1, 0.9, 0.2, 1}
	fade := Motion{Length: controlFaster}
	leave := Passage{Fade: fade}
	return LookMotion{
		Dialog: SurfaceMotion{
			In:  Passage{Fade: fade, Move: Motion{Length: controlNormal, Curve: settle}, Scale: 1.05},
			Out: Passage{Fade: fade, Move: Motion{Length: controlFast, Curve: settle}, Scale: 1.05},
		},
		Menu:    SurfaceMotion{In: Passage{Move: Motion{Length: controlNormal, Curve: settle}, Roll: 0.5}, Out: leave},
		Submenu: SurfaceMotion{In: Passage{Move: Motion{Length: controlNormal, Curve: settle}, Roll: 0.67}, Out: leave},
		List: SurfaceMotion{
			In: Passage{Move: Motion{Length: controlNormal, Curve: settle}, Split: 0.5},
			Out: Passage{Move: Motion{Length: controlFast, Curve: settle}, Split: 0.15,
				Fade: Motion{Wait: controlFast - controlFaster, Length: controlFaster}},
		},
		Flyout: SurfaceMotion{
			In: Passage{Fade: Motion{Wait: controlFaster, Length: controlFaster},
				Move: Motion{Length: 367 * time.Millisecond, Curve: glide}, Slide: 50},
			Out: leave,
		},
		Tip: SurfaceMotion{In: Passage{Fade: Motion{Length: controlNormal}}, Out: Passage{Fade: Motion{Length: controlFast}}},
		Pointer: SurfaceMotion{
			In:  Passage{Move: Motion{Length: 300 * time.Millisecond, Curve: glide}, Point: 20},
			Out: Passage{Move: Motion{Length: 200 * time.Millisecond, Curve: Curve{0.7, 0, 1, 0.5}}, Point: 20},
		},
		Knob:     Motion{Length: 367 * time.Millisecond, Curve: glide},
		KnobSize: Motion{Length: controlFaster, Curve: settle},
		Dot:      Motion{Length: controlFast, Curve: settle},
		DotOver:  Motion{Length: controlNormal, Curve: settle},
		Widen:    Motion{Wait: 400 * time.Millisecond, Length: controlFast, Curve: settle},
		Narrow:   Motion{Wait: 500 * time.Millisecond, Length: controlFast, Curve: settle},
		Open:     Motion{Length: 350 * time.Millisecond, Curve: glide},
		Close:    Motion{Length: 120 * time.Millisecond, Curve: glide},
		Unfold:   Motion{Length: 333 * time.Millisecond, Curve: settle},
		Fold:     Motion{Length: controlFast, Curve: Curve{1, 1, 0, 1}},
		Mark:     Motion{Length: controlFast, Curve: settle},
		MarkFrom: 0.25,
		Ground:   fade,
		// Use the normal duration with a slow start so a row crossing a
		// list stays in view long enough to follow.
		Reorder: Motion{Length: controlNormal, Curve: Curve{0.4, 0, 0.2, 1}},
		// Not from WinUI's files: its normal length, coming to rest slowly.
		Page: Motion{Length: controlNormal, Curve: settle},
		// NavigationView.cpp: a third of 600 ms, and the rest of it. The
		// curve of the swap is not given there, so it goes at a steady pace.
		Reach:  Motion{Length: 200 * time.Millisecond, Curve: Curve{0.9, 0.1, 1, 0.2}},
		Follow: Motion{Wait: 200 * time.Millisecond, Length: 400 * time.Millisecond, Curve: glide},
		Swap:   Motion{Length: 600 * time.Millisecond},
	}
}

// MacMotion is how macOS moves its controls. Its menus open at once and fade
// as they close, and so do its tooltips; its dialogs and popovers fade both
// ways.
func MacMotion() LookMotion {
	usual := Motion{Length: 250 * time.Millisecond, Curve: Curve{0.25, 0.1, 0.25, 1}}
	fade := Passage{Fade: usual}
	closing := SurfaceMotion{Out: fade}
	both := SurfaceMotion{In: fade, Out: fade}
	return LookMotion{
		Dialog: both, Menu: closing, Submenu: closing, List: closing, Flyout: both, Tip: closing, Pointer: both,
		Knob: usual, Open: usual, Close: usual, Unfold: usual, Fold: usual, Reorder: usual, Page: usual,
	}
}
