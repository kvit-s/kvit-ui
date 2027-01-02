package kvitui

import (
	"math"
	"time"

	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/mod"
)

// fieldPress keeps a field where it is while it is pressed, and brings all of
// it into view afterwards, since a field that was pressed is about to be typed
// in.
//
// unison's field scrolls its caret into view as it gains the focus and as its
// selection changes, and a region brings a field that gains the focus into
// view. Content that moves while the button is held puts another line under
// the pointer, and the next small movement of the mouse selects all the lines
// in between.
type fieldPress struct {
	// still is set while nothing around the field may scroll for it: from the
	// press until the pointer has left the place of the press.
	still bool
	// at is where the press was, in the field's coordinates.
	at geom.Point
	// shows is set from a press that gave the field the focus until the field
	// has been brought into view for it.
	shows bool
	// count is how many presses there were, so that a wait can tell there was
	// another one since.
	count int
}

// watchPress wraps the callbacks of unison's field for fieldPress.
func (f *Field) watchPress() {
	e := f.edit
	// Answering true says the scrolling is done.
	e.ScrollRectIntoViewCallback = func(geom.Rect) bool { return f.press.still || f.ui.tookPress(e.AsPanel()) }
	down, drag, up := e.MouseDownCallback, e.MouseDragCallback, e.MouseUpCallback
	e.MouseDownCallback = func(where geom.Point, button, clicks int, mods mod.Modifiers) bool {
		had := e.Focused()
		f.press.count++
		f.press.at = where
		f.press.still = button == unison.ButtonLeft
		used := false
		f.ui.whilePressed(e.AsPanel(), func() { used = down(where, button, clicks, mods) })
		if button == unison.ButtonLeft && !had {
			f.press.shows = e.Focused()
		}
		return used
	}
	e.MouseDragCallback = func(where geom.Point, button int, mods mod.Modifiers) bool {
		// Once the reader drags to select, the text scrolls to follow.
		if _, drift := unison.DoubleClickParameters(); f.press.still &&
			math.Hypot(float64(where.X-f.press.at.X), float64(where.Y-f.press.at.Y)) > float64(drift) {
			f.press.still = false
		}
		return drag(where, button, mods)
	}
	e.MouseUpCallback = func(where geom.Point, button int, mods mod.Modifiers) bool {
		used := up(where, button, mods)
		f.press.still = false
		if f.press.shows {
			f.showPressed()
		}
		return used
	}
}

// showPressed brings the field into view once no second click can follow,
// which has to find the same word under the pointer. It leaves the field where
// it is when something has moved it by then, such as the reader turning the
// wheel.
func (f *Field) showPressed() {
	place := func(f *Field) float32 { return f.edit.PointToRoot(geom.Point{}).Y }
	count, was := f.press.count, place(f)
	wait, _ := unison.DoubleClickParameters()
	Later(f, wait+time.Millisecond, func(f *Field) {
		if f.press.count != count {
			return
		}
		f.press.shows = false
		e := f.edit
		if !e.Focused() || place(f) != was {
			return
		}
		for p := e.Parent(); p != nil; p = p.Parent() {
			if r, ok := p.Self.(*Region); ok {
				r.reveal(e.AsPanel())
			}
		}
		// In a field taller than the view, and in a scroll view that is not a
		// Region, the caret's line.
		e.ScrollSelectionIntoView()
	})
}
