package kvitui

import (
	"time"

	"github.com/kvit-s/kvit-ui/kvitui/palette"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/accessibility"
	"github.com/richardwilkes/unison/enums/paintstyle"
)

// scrollLook is a scroll bar drawn as a system draws it. Windows' is a thin
// line until the pointer is on the strip, when it widens to a handle on a
// track with an arrow at either end. The Mac's, in the style AppKit draws for
// a bar that is always there, is a round handle on a faint track, darker
// under the pointer.
type scrollLook struct {
	ui         *UI
	bar        *unison.ScrollBar
	horizontal bool
	over       bool // the pointer is on the strip
	onThumb    bool // the pointer is on the handle
	dragging   bool // the handle is being dragged
	// arrow is the arrow the pointer is on and held the one being pressed: -1
	// for the one that scrolls back, 1 for the one that scrolls on, and 0 for
	// neither.
	arrow, held int
	presses     int   // how many times an arrow was pressed
	grown       glide // how far it has widened, 0 to 1
}

// scrollStrip is the width of the strip a scroll bar takes.
func (u *UI) scrollStrip() float32 {
	if m, ok := u.lookMetrics(); ok {
		return float32(u.Interface.Px(m.ScrollStrip))
	}
	return float32(u.Interface.SpaceWide())
}

// scrollArrowRoom is the length an arrow takes at each end of a scroll bar.
func (u *UI) scrollArrowRoom() float32 {
	return u.lookPx(func(m tokens.LookMetrics) int { return m.ScrollArrow })
}

// widened is how far the bar has widened, from 0 at rest to 1 at its full
// width, which it has while the pointer is on it or holds a part of it.
// Windows waits a moment before it widens the bar and before it narrows it, so
// that the pointer can cross it.
func (s *scrollLook) widened() float32 {
	k, _ := s.ui.lookMotion()
	if s.over || s.dragging || s.held != 0 {
		return s.grown.to(s.ui, s.bar.AsPanel(), 1, k.Widen)
	}
	return s.grown.to(s.ui, s.bar.AsPanel(), 0, k.Narrow)
}

// fit sets the sizes unison's scroll bar works with.
func (s *scrollLook) fit(m tokens.LookMetrics) {
	s.bar.MinimumThickness = s.ui.scrollStrip()
	r := s.bar.ContentRect(false)
	length := r.Height
	if s.horizontal {
		length = r.Width
	}
	// In a strip shorter than the least handle, the handle fills it.
	s.bar.MinimumThumb = min(float32(s.ui.Interface.Px(m.ScrollLeast)), max(0, length))
}

// handle is the part of the strip the handle is drawn in, thumb being the
// whole width of the strip where the handle is, which is what can be grabbed,
// and wide how far the bar has widened.
func (s *scrollLook) handle(l systemLook, thumb geom.Rect, wide float32) geom.Rect {
	inset, rest := l.px(l.m.ScrollInset), l.px(l.m.ScrollThumbRest)
	thick := rest + (l.px(l.m.ScrollThumb)-rest)*wide
	if s.horizontal {
		return geom.NewRect(thumb.X+inset, thumb.Bottom()-inset-thick, max(0, thumb.Width-2*inset), thick)
	}
	return geom.NewRect(thumb.Right()-inset-thick, thumb.Y+inset, thick, max(0, thumb.Height-2*inset))
}

func (s *scrollLook) draw(gc *unison.Canvas, l systemLook) {
	p := painterFor(gc, s.ui)
	r := s.bar.ContentRect(true)
	hairline := float32(s.ui.Interface.Hairline())
	if t := l.c.ScrollTrack; t.Shown() {
		p.fillTint(r, t.Color, float32(t.Share))
	}
	if t := l.c.ScrollEdge; t.Shown() {
		edge := geom.NewRect(r.X, r.Y, hairline, r.Height)
		if s.horizontal {
			edge = geom.NewRect(r.X, r.Y, r.Width, hairline)
		}
		p.fillTint(edge, t.Color, float32(t.Share))
	}
	wide := s.widened()
	if l.m.ScrollArrow > 0 && wide > 0 {
		faded(gc, wide, func() {
			radius := min(r.Width, r.Height) / 2
			p.round(r, radius, l.t.PopupBackground)
			if l.theme == tokens.HighContrast {
				p.outline(r, radius, hairline, l.t.BorderStrong)
			}
			s.drawArrow(gc, l, r, -1)
			s.drawArrow(gc, l, r, 1)
		})
	}
	thumb := s.bar.Thumb()
	if thumb.Empty() {
		return
	}
	ink := l.c.ScrollThumb
	if s.onThumb || s.dragging {
		ink = l.c.ScrollThumbHeld
	}
	h := s.handle(l, thumb, wide)
	p.roundTint(h, min(h.Width, h.Height)/2, ink.Color, float32(ink.Share))
}

// drawArrow draws the arrow at one end of the strip, pointing the way it
// scrolls, a little smaller while it is pressed.
func (s *scrollLook) drawArrow(gc *unison.Canvas, l systemLook, strip geom.Rect, way int) {
	var ink palette.Color
	share := float32(1)
	if s.arrow == way || s.held == way {
		ink = l.t.TextSecondary
	} else {
		ink, share = l.c.ScrollThumb.Color, float32(l.c.ScrollThumb.Share)
	}
	half := l.px(l.m.ScrollArrowSize) / 2
	if s.held == way {
		half *= 0.875 // ScrollBarButtonArrowScalePressed
	}
	// The arrow stands in the two thirds of its button nearer the handle.
	room := s.ui.scrollArrowRoom()
	in := room * 2 / 3
	tip := half / 2 * float32(way)
	path := unison.NewPath()
	if s.horizontal {
		at := geom.NewPoint(strip.X+in, strip.CenterY())
		if way > 0 {
			at.X = strip.Right() - in
		}
		path.MoveTo(geom.NewPoint(at.X+tip, at.Y))
		path.LineTo(geom.NewPoint(at.X-tip, at.Y-half))
		path.LineTo(geom.NewPoint(at.X-tip, at.Y+half))
	} else {
		at := geom.NewPoint(strip.CenterX(), strip.Y+in)
		if way > 0 {
			at.Y = strip.Bottom() - in
		}
		path.MoveTo(geom.NewPoint(at.X, at.Y+tip))
		path.LineTo(geom.NewPoint(at.X-half, at.Y-tip))
		path.LineTo(geom.NewPoint(at.X+half, at.Y-tip))
	}
	path.Close()
	gc.DrawPath(path, Color(ink).SetAlphaIntensity(share).Paint(gc, strip, paintstyle.Fill))
}

// arrowAt is the arrow at a point of the strip: -1, 1, or 0 for none.
func (s *scrollLook) arrowAt(where geom.Point) int {
	room := s.ui.scrollArrowRoom()
	r := s.bar.ContentRect(true)
	if room <= 0 || !where.In(r) {
		return 0
	}
	at, length := where.Y-r.Y, r.Height
	if s.horizontal {
		at, length = where.X-r.X, r.Width
	}
	switch {
	case at < room:
		return -1
	case at >= length-room:
		return 1
	}
	return 0
}

// track notices where the pointer is.
func (s *scrollLook) track(where geom.Point, on bool) {
	was := *s
	s.over = on && where.In(s.bar.ContentRect(true))
	s.onThumb = s.over && where.In(s.bar.Thumb())
	s.arrow = 0
	if s.over {
		s.arrow = s.arrowAt(where)
	}
	if was != *s {
		s.bar.MarkForRedraw()
	}
}

// press scrolls a step when the pointer is on an arrow, and goes on for as
// long as it is held there, after half a second, as a RepeatButton does.
func (s *scrollLook) press(where geom.Point) bool {
	way := s.arrowAt(where)
	if way == 0 {
		return false
	}
	s.held, s.arrow = way, way
	s.presses++
	s.step(way)
	press := s.presses
	var again func()
	again = func() {
		if s.held != way || s.presses != press || s.bar.Window() == nil {
			return
		}
		if s.arrow == way {
			s.step(way)
		}
		unison.InvokeTaskAfter(again, 50*time.Millisecond)
	}
	unison.InvokeTaskAfter(again, 500*time.Millisecond)
	s.bar.MarkForRedraw()
	return true
}

// step scrolls by the step a screen reader takes.
func (s *scrollLook) step(way int) {
	action := accessibility.Increment
	if way < 0 {
		action = accessibility.Decrement
	}
	s.bar.PerformAccessibilityAction(accessibility.ActionRequest{Action: action})
}
