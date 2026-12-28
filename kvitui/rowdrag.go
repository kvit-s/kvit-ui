package kvitui

import (
	"math"

	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/mod"
)

// Dragging a row to another place: what a Table and a DualList share. The row
// is lifted over the others and follows the pointer, and the others make room
// where it would go. The app's list changes when the row is let go, and Escape
// puts it back. Alt with an arrow key does the same from the keyboard.

// dragStart is how far the pointer moves with a row pressed before the row is
// lifted, in design pixels.
const dragStart = 6

// dragBegins reports whether the pointer has gone far enough from where a row
// was pressed to lift it.
func (u *UI) dragBegins(pressed, pointer geom.Point) bool {
	far := float64(u.Interface.Px(dragStart))
	return math.Hypot(float64(pointer.X-pressed.X), float64(pointer.Y-pressed.Y)) >= far
}

// heldTop is where a lifted row is drawn, from the top of the view: at top,
// where the pointer has it, but whole inside the view and among the rows.
func (v rowView) heldTop(top float32) float32 {
	last := min(v.height, float32(v.count)*v.rowH-v.scroll) - v.rowH
	return max(0, min(last, top))
}

// placeAt is the place a lifted row drawn at top is over.
func (v rowView) placeAt(top float32) int {
	return max(0, min(v.count-1, int(math.Round(float64((top+v.scroll)/v.rowH)))))
}

// roll is how far the rows scroll in one frame while the pointer has a lifted
// row at top: not at all inside the view, and past an end faster the further
// past it is, from a tenth of a row to half a row.
func (v rowView) roll(top float32) float32 {
	const slow, fast = 0.1, 0.5
	last := v.height - v.rowH
	travel := float32(v.count)*v.rowH - v.height
	past := min(0, top) + max(0, top-last)
	if past == 0 || past < 0 && v.scroll <= 0 || past > 0 && v.scroll >= travel {
		return 0
	}
	by := min(fast*v.rowH, slow*(v.rowH+float32(math.Abs(float64(past)))))
	if past < 0 {
		return -by
	}
	return by
}

// rowStep is where Alt and an arrow key move a row: 1 for a place down, -1 for
// one up, and 0 for any other key.
func rowStep(key unison.KeyCode, mods mod.Modifiers) int {
	if mods&mod.NonSticky != mod.Option {
		return 0
	}
	switch key {
	case unison.KeyUp:
		return -1
	case unison.KeyDown:
		return 1
	}
	return 0
}

// drawLifted draws the surface a lifted row is on: solid, so that the words it
// passes do not show through, outlined, and in a system look with the shadow of
// what the system lifts.
func (u *UI) drawLifted(gc *unison.Canvas, box geom.Rect) {
	if look, ok := u.systemLook(); ok {
		shape := surface{radius: look.px(look.m.RowRadius), elevation: tokens.ElevationTip}
		at := look.rowGround(box)
		look.drawSurface(gc, at, shape)
		look.drawShadow(gc, at, shape)
		return
	}
	drawRounded(gc, u, box, float32(u.Interface.RadiusControl()))
}

// sayPlace tells a screen reader where something the reader moved is now, since
// no change to the window says so: "Lamp, 3 of 6", or "Hall, 2 of 3 in Garden"
// with the name of what holds it. Several things that stand together are told
// from the first of them to the last: "2 rows, 3 to 4 of 6".
func (u *UI) sayPlace(what string, first, many, count int, in string) {
	place := u.Number(first + 1)
	if many > 1 {
		place += " to " + u.Number(first+many)
	}
	words := what + ", " + place + " of " + u.Number(count)
	if in != "" {
		words += " in " + in
	}
	unison.AnnounceForAccessibility(words)
}
