package kvitui

import (
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/mod"
)

// NewScrollBar returns a scroll bar that occupies a strip of its own rather
// than floating over what it scrolls. A bar drawn over the content hides the
// right-hand column of a table and the last character of every cut-short
// label, and content that moves aside when a bar appears is worse, so the
// strip is kept whether or not the bar is showing. The bar is hidden when
// everything fits: a full-length handle says "there is more" when there is
// not.
//
// It is unison's scroll bar, so dragging, clicking the track and what a
// screen reader is told are unison's, drawn in the Kvit colours: the panel
// ground, and a handle in the border colour that turns the strong border
// colour under the pointer or while dragged. In a system look it is drawn as
// the system's (scrolllook.go), the strip as wide as the system's bar.
func NewScrollBar(ui *UI, horizontal bool) *unison.ScrollBar {
	return newScrollBar(ui, horizontal, func() bool { return false })
}

// newScrollBar is NewScrollBar for a bar that lies over what it scrolls
// whenever onContent says so. Kvit's own look then draws the handle alone:
// the ground of the strip would hide the content's edge, as a card's outline.
func newScrollBar(ui *UI, horizontal bool, onContent func() bool) *unison.ScrollBar {
	b := unison.NewScrollBar(horizontal)
	b.ThumbIndent = 0
	var hovered, dragging bool
	look := &scrollLook{ui: ui, bar: b, horizontal: horizontal}
	fit := func() {
		if l, ok := ui.lookMetrics(); ok {
			look.fit(l)
			return
		}
		m := ui.Interface
		b.MinimumThickness = float32(m.SpaceWide())
		// A handle sized in proportion to 250,000 rows is a fraction of a
		// pixel, and cannot be grabbed.
		b.MinimumThumb = float32(m.Px(24))
	}
	fit()
	b.SetBorder(scrollBarInset{ui, horizontal})
	b.SetSizer(func(hint geom.Size) (minSize, prefSize, maxSize geom.Size) {
		fit()
		return b.DefaultSizes(hint)
	})
	b.DrawCallback = func(gc *unison.Canvas, _ geom.Rect) {
		fit()
		if idleScrollBar(b) {
			return
		}
		if l, ok := ui.systemLook(); ok {
			look.dragging = dragging
			look.draw(gc, l)
			return
		}
		t := ui.Theme.Tokens()
		p := painterFor(gc, ui)
		if !onContent() {
			p.fill(b.ContentRect(true), t.PanelBackground)
		}
		thumb := b.Thumb()
		if thumb.Empty() {
			return
		}
		ink := t.Border
		if hovered || dragging {
			ink = t.BorderStrong
		}
		p.round(thumb, min(thumb.Width, thumb.Height)/2, ink)
	}
	track := func(where geom.Point) {
		look.track(where, true)
		if over := where.In(b.Thumb()); over != hovered {
			hovered = over
			b.MarkForRedraw()
		}
	}
	b.MouseMoveCallback = func(where geom.Point, mods mod.Modifiers) bool {
		track(where)
		return b.DefaultMouseMove(where, mods)
	}
	b.MouseEnterCallback = func(where geom.Point, mods mod.Modifiers) bool {
		track(where)
		return b.DefaultMouseEnter(where, mods)
	}
	b.MouseExitCallback = func() bool {
		hovered = false
		look.track(geom.Point{}, false)
		b.MarkForRedraw()
		return b.DefaultMouseExit()
	}
	b.MouseDownCallback = func(where geom.Point, button, clicks int, mods mod.Modifiers) bool {
		if idleScrollBar(b) {
			return false
		}
		if look.press(where) {
			return true
		}
		dragging = true
		return b.DefaultMouseDown(where, button, clicks, mods)
	}
	b.MouseDragCallback = func(where geom.Point, button int, mods mod.Modifiers) bool {
		if look.held != 0 {
			// An arrow is held: the pointer may leave it and come back, and
			// the handle stays where it is.
			look.track(where, true)
			return true
		}
		return b.DefaultMouseDrag(where, button, mods)
	}
	b.MouseUpCallback = func(where geom.Point, button int, mods mod.Modifiers) bool {
		dragging, look.dragging, look.held = false, false, 0
		track(where)
		return b.DefaultMouseUp(where, button, mods)
	}
	return b
}

// idleScrollBar reports whether a bar has nothing to scroll, when it draws
// nothing and takes no press.
func idleScrollBar(b *unison.ScrollBar) bool { return b.Extent() >= b.Max()*0.999 }

// scrollBarInset keeps the handle a tight space in from both long edges of
// its strip, and in a system look clear of the arrows at its ends.
type scrollBarInset struct {
	ui         *UI
	horizontal bool
}

func (s scrollBarInset) Insets() geom.Insets {
	if _, ok := s.ui.lookMetrics(); ok {
		// The handle is drawn narrower than the strip, and grabbed anywhere
		// across it.
		room := s.ui.scrollArrowRoom()
		if s.horizontal {
			return geom.Insets{Left: room, Right: room}
		}
		return geom.Insets{Top: room, Bottom: room}
	}
	w := float32(s.ui.Interface.SpaceTight())
	if s.horizontal {
		return geom.Insets{Top: w, Bottom: w}
	}
	return geom.Insets{Left: w, Right: w}
}

func (s scrollBarInset) Draw(*unison.Canvas, geom.Rect) {}
