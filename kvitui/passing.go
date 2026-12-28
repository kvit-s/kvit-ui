package kvitui

import (
	"math"
	"slices"
	"time"

	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/pathop"
)

// A popup coming into a window or leaving it. The popup takes
// the pointer, the keys and the focus from the moment it is shown, and is gone
// from the window from the moment it is taken away; only its drawing moves.
// While it does, the window draws the popup itself, over everything below it:
// a panel can neither fade nor change its size while it draws, and cannot draw
// outside its box. A popup on its way out is drawn from a picture of it.

// moves is a popup's panel whose coming and going is animated.
type moves interface {
	floats
	passage(m tokens.LookMotion) tokens.SurfaceMotion
}

// passing is a popup on its way into the window, or out of it.
type passing struct {
	popup *Popup
	panel moves
	how   tokens.Passage
	// asked is when it was shown or taken away, and begun when it was first
	// drawn on its way, which is when the movement starts: a popup that takes
	// long to lay out still shows all of it.
	asked, begun time.Time
	// shade says the shade over the window comes or goes with it.
	shade bool

	// Of a popup on its way out: its picture, where it was and what it opened
	// from, how far it had come in, and how many popups were under it.
	picture *unison.Image
	box     geom.Rect
	opener  geom.Rect
	had     pose
	under   int
}

// pose is how a popup is drawn at one moment of its way.
type pose struct {
	opacity float32
	// scale is its size as a share of its own, about a point.
	scale, about geom.Point
	// by is how far it stands from its place.
	by geom.Point
	// top and bottom are how much of its height is not shown at either end,
	// left and right the same of its width, and roll how far what it holds has
	// still to slide down.
	top, bottom, left, right, roll float32
}

// whole is the share of something that is all of it.
const whole float32 = 1

// still is the pose of a popup in its place.
var still = pose{opacity: whole, scale: geom.NewPoint(whole, whole)}

// after is the pose of a popup that starts to leave before it has come in.
func (p pose) after(had pose) pose {
	p.opacity *= had.opacity
	if p.scale == still.scale {
		p.about = had.about
	}
	p.scale = geom.NewPoint(p.scale.X*had.scale.X, p.scale.Y*had.scale.Y)
	p.by = p.by.Add(had.by)
	p.top, p.bottom, p.roll = max(p.top, had.top), max(p.bottom, had.bottom), p.roll+had.roll
	p.left, p.right = max(p.left, had.left), max(p.right, had.right)
	return p
}

// towards is the way from what a popup opened from to the popup: 1 or -1
// across the window or down it, and 0 both ways for one that stands over what
// it opened from, or opened from nothing.
type towards struct{ across, down float32 }

// beside is where a popup in box stands from what it opened from.
func beside(box, opener geom.Rect) towards {
	const touch = 1 // two boxes that share a pixel stand beside each other
	switch {
	case opener.Empty():
	case box.Y >= opener.Bottom()-touch:
		return towards{down: 1}
	case box.Bottom() <= opener.Y+touch:
		return towards{down: -1}
	case box.X >= opener.Right()-touch:
		return towards{across: 1}
	case box.Right() <= opener.X+touch:
		return towards{across: -1}
	}
	return towards{}
}

// openedFrom is the part of the window a popup opened from.
func (p *Popup) openedFrom() geom.Rect {
	switch {
	case p.OpenedFrom != nil:
		return p.OpenedFrom()
	case p.Anchor != nil && p.Anchor.AsPanel().Window() != nil:
		return anchorIn(p.Anchor)
	}
	return geom.Rect{}
}

// origin is the part of the window a popup grows out of: the line of a menu a
// submenu opened from, and otherwise what it opened from. A context menu's has
// no size, and is the point pressed. ok is false for a popup that opened from
// nothing.
func (p *Popup) origin() (r geom.Rect, ok bool) {
	if m, isMenu := p.Panel.(*menu); isMenu && m.parent != nil {
		return partIn(m.parent, m.parent.lineBox(m.parent.subLine)), true
	}
	if p.OpenedFrom == nil && (p.Anchor == nil || p.Anchor.AsPanel().Window() == nil) {
		return geom.Rect{}, false
	}
	return p.openedFrom(), true
}

// grownReach is how far from what it opened from a popup may stand and still
// grow out of it, in design pixels.
const grownReach = 16

// grown is how a popup that stands in box is drawn when it has grown the share
// at of the way out of origin.
func (p pose) grown(box, origin geom.Rect, at, px float32) pose {
	near := box.Inset(geom.NewUniformInsets(-grownReach * px))
	if origin.X > near.Right() || origin.Right() < near.X || origin.Y > near.Bottom() || origin.Bottom() < near.Y {
		return p
	}
	// Along the way it opened it starts as thick as what it opened from is at
	// its thinnest: a submenu does not start as wide as the line it came from.
	thin := min(origin.Width, origin.Height)
	way := beside(box, origin)
	// start is where it starts along one axis, from is where along it that
	// lies, as the point that stays in place, and share how much of its length
	// it starts with.
	start := func(low, length, originLow, originLength float32, way float32) (from, share float32) {
		size := min(length, originLength)
		if way != 0 {
			size = min(length, thin)
		}
		share = size / length
		if share >= whole {
			return low, whole
		}
		first := max(low, min(low+length-size, originLow))
		switch {
		case way > 0:
			first = low
		case way < 0:
			first = low + length - size
		}
		return (first - share*low) / (1 - share), share
	}
	x, wide := start(box.X, box.Width, origin.X, origin.Width, way.across)
	y, high := start(box.Y, box.Height, origin.Y, origin.Height, way.down)
	wide, high = wide+(1-wide)*at, high+(1-high)*at
	size := 1 - (1-max(wide, high))/2
	p.scale, p.about = geom.NewPoint(size, size), geom.NewPoint(x, y)
	unseenX, unseenY := 1-wide/size, 1-high/size
	p.left, p.right = (x-box.X)*unseenX, (box.Right()-x)*unseenX
	p.top, p.bottom = (y-box.Y)*unseenY, (box.Bottom()-y)*unseenY
	return p
}

// poseAt is how a popup that stands in box is drawn a time after it started to
// come in, or with leaving set to leave. px is a pixel of the look at the
// interface size.
func poseAt(how tokens.Passage, leaving bool, since time.Duration, box, opener geom.Rect, middle, px float32) pose {
	p := still
	// here is how far it is from being away: 0 as it starts to come in, and 1
	// in its place.
	here := func(m tokens.Motion) float32 {
		if leaving {
			return float32(1 - m.At(since))
		}
		return float32(m.At(since))
	}
	if how.Fade.End() > 0 {
		p.opacity = here(how.Fade)
	}
	if how.Move.End() == 0 {
		return p
	}
	at, way := here(how.Move), beside(box, opener)
	between := func(away, place float32) float32 { return away + (place-away)*at }
	if how.Scale > 0 {
		size := between(float32(how.Scale), whole)
		p.scale = geom.NewPoint(size, size)
		p.about = box.Center()
	}
	if how.Point > 0 {
		size := float32(how.Point) * px
		p.scale = geom.NewPoint(between(min(whole, size/box.Width), whole), between(min(whole, size/box.Height), whole))
		p.about = geom.NewPoint(box.CenterX()-way.across*box.Width/2, box.CenterY()-way.down*box.Height/2)
	}
	if how.Slide > 0 {
		far := between(-float32(how.Slide)*px, 0)
		p.by = geom.NewPoint(way.across*far, way.down*far)
	}
	if how.Roll > 0 {
		hidden := box.Height * between(float32(how.Roll), 0)
		if way.down < 0 {
			p.top, p.roll = hidden, hidden
		} else {
			p.bottom, p.roll = hidden, -hidden
		}
	}
	if how.Split > 0 {
		p.top, p.bottom = split(float32(how.Split), at, box.Height, middle)
	}
	return p
}

// split is how much of a height h is not shown above and below a part that
// opens both ways from middle, at being how far it has opened and share the
// part shown at first. The part keeps the same pace up and down, so it is
// longer than h when it is open and middle is not its middle; and where it
// would reach past an end at first, it is made longer by as much.
func split(share, at, h, middle float32) (above, below float32) {
	off := float32(math.Abs(float64(middle - h/2)))
	closed := share + max(0, off-h*(1-share)/2)/h*2
	half := h * (closed + (1+2*off/h-closed)*at) / 2
	return max(0, min(h, middle-half)), max(0, min(h, h-middle-half))
}

// passageOf is how a popup's panel comes and goes now, or false when it does
// so at once: with motion reduced, and for a popup the looks do not animate.
func (w *Window) passageOf(p *Popup) (moves, tokens.SurfaceMotion, bool) {
	if w.ui.Theme.MotionScale() == 0 {
		return nil, tokens.SurfaceMotion{}, false
	}
	panel, ok := p.Panel.AsPanel().Self.(moves)
	if !ok {
		return nil, tokens.SurfaceMotion{}, false
	}
	return panel, panel.passage(w.ui.motion()), true
}

// modal is the place of the topmost modal popup, or -1.
func (w *Window) modal() int {
	for i := len(w.popups) - 1; i >= 0; i-- {
		if w.popups[i].Modal {
			return i
		}
	}
	return -1
}

// arrive starts a popup that has just been shown on its way in.
func (w *Window) arrive(p *Popup) {
	panel, how, ok := w.passageOf(p)
	if !ok || how.In.End() == 0 {
		return
	}
	first := p.Modal && !slices.ContainsFunc(w.popups, func(o *Popup) bool { return o != p && o.Modal })
	w.passing = append(w.passing, &passing{popup: p, panel: panel, how: how.In, asked: w.ui.now(), shade: first})
	w.movePassing()
}

// leave starts a popup that is about to be taken away on its way out, with a
// picture of it as it is now. One that was never laid out leaves nothing.
func (w *Window) leave(p *Popup) {
	var had *passing
	if i := slices.IndexFunc(w.passing, func(o *passing) bool { return o.popup == p && o.picture == nil }); i >= 0 {
		had = w.passing[i]
		w.passing = slices.Delete(w.passing, i, i+1)
	}
	panel, how, ok := w.passageOf(p)
	shown := p.Panel.AsPanel()
	if !ok || how.Out.End() == 0 || len(w.held) > 0 || shown.Window() != w.Window || shown.FrameRect().Empty() {
		return
	}
	box := shown.FrameRect()
	now := w.ui.now()
	out := &passing{popup: p, panel: panel, how: how.Out, asked: now, box: box, opener: p.openedFrom(), had: still,
		under: slices.Index(w.popups, p)}
	if had != nil {
		if had.begun.IsZero() {
			return // it was never drawn
		}
		out.had = w.poseOf(had, now)
	}
	out.shade = p.Modal && !slices.ContainsFunc(w.popups, func(o *Popup) bool { return o != p && o.Modal })
	const points = 72 // the dots per inch unison counts as one pixel to one
	scale := w.BackingScale()
	wide, high := int(math.Ceil(float64(box.Width))), int(math.Ceil(float64(box.Height)))
	picture, err := unison.NewImageFromDrawing(wide, high, int(math.Round(points*float64(max(1, scale.X, scale.Y)))),
		func(gc *unison.Canvas) { shown.Draw(gc, geom.Rect{Size: box.Size}) })
	if err != nil {
		return
	}
	out.picture = picture
	w.passing = append(w.passing, out)
	w.movePassing()
}

// movePassing draws the window again and again until every popup is in its
// place or gone.
func (w *Window) movePassing() {
	if w.moving {
		return
	}
	w.moving = true
	var step func()
	step = func() {
		if w.ui.windows[w.Window] != w {
			w.passing, w.moving = nil, false
			return
		}
		now := w.ui.now()
		w.passing = slices.DeleteFunc(w.passing, func(p *passing) bool {
			if p.picture == nil && !w.Showing(p.popup) {
				return true
			}
			if p.begun.IsZero() {
				// A window that is not drawn, as a minimized one, does not
				// keep it for ever.
				return now.Sub(p.asked) > p.how.End()+time.Second
			}
			return now.Sub(p.begun) >= p.how.End()
		})
		w.Content().MarkForRedraw()
		if len(w.passing) == 0 {
			w.moving = false
			return
		}
		unison.InvokeTaskAfter(step, frameTime)
	}
	unison.InvokeTaskAfter(step, frameTime)
}

// poseOf is how a popup on its way is drawn now.
func (w *Window) poseOf(p *passing, now time.Time) pose {
	since := time.Duration(0)
	if !p.begun.IsZero() {
		since = now.Sub(p.begun)
	}
	leaving := p.picture != nil
	box, opener := p.box, p.opener
	if !leaving {
		box, opener = p.popup.Panel.AsPanel().FrameRect(), p.popup.openedFrom()
	}
	middle := box.Height / 2
	if m, ok := p.panel.(*menu); ok {
		middle = max(0, min(box.Height, m.middle()))
	}
	px := float32(w.ui.Interface.Scale())
	at := poseAt(p.how, leaving, since, box, opener, middle, px)
	if p.how.Grow && !leaving {
		if origin, ok := p.popup.origin(); ok {
			at = at.grown(box, origin, float32(p.how.Move.At(since)), px)
		}
	}
	if leaving {
		at = at.after(p.had)
	}
	return at
}

// lowest is the place among the popups of the lowest one on its way, or of
// the lowest a popup on its way out stood on; the window draws that one and
// all above it. It is the number of popups when none is on its way.
func (w *Window) lowest() int {
	low := len(w.popups)
	for _, p := range w.passing {
		if p.picture != nil {
			low = min(low, p.under)
		} else if i := slices.Index(w.popups, p.popup); i >= 0 {
			low = min(low, i)
		}
	}
	return low
}

// holdPassing keeps unison from drawing the popups the window draws itself in
// this frame, which drawPassing does once everything else is drawn. unison
// draws in one go, so nothing else finds them hidden.
func (w *Window) holdPassing() {
	low := w.lowest()
	hold := func(p *unison.Panel) {
		if !p.Hidden {
			p.Hidden = true
			w.held = append(w.held, p)
		}
	}
	for _, p := range w.popups[low:] {
		hold(p.Panel.AsPanel())
	}
	if w.scrim != nil && w.scrim.Parent() != nil && w.modal() >= low {
		hold(w.scrim.AsPanel())
	}
}

// drawPassing draws the popups on their way, and those above them, in their
// order.
func (w *Window) drawPassing(gc *unison.Canvas) {
	for _, p := range w.held {
		p.Hidden = false
	}
	w.held = w.held[:0]
	if len(w.passing) == 0 {
		return
	}
	now := w.ui.now()
	start := func(p *passing) pose {
		if p.begun.IsZero() {
			p.begun = now
		}
		return w.poseOf(p, now)
	}
	modal := w.modal()
	// The ones on their way out, the lowest first.
	out := slices.DeleteFunc(slices.Clone(w.passing), func(p *passing) bool { return p.picture == nil })
	slices.SortStableFunc(out, func(a, b *passing) int { return a.under - b.under })
	for i := w.lowest(); i <= len(w.popups); i++ {
		for _, p := range out {
			if min(p.under, len(w.popups)) != i {
				continue
			}
			at := start(p)
			if p.shade {
				faded(gc, at.opacity, func() { w.ui.drawShade(gc, w.Content().ContentRect(true)) })
			}
			w.ui.drawPosed(gc, p.box, w.ui.shapeOf(p.popup.Panel.AsPanel()), at, func() {
				gc.DrawImageInRect(p.picture, geom.Rect{Size: p.picture.LogicalSize()}, pictureSampling, nil)
			}, nil)
		}
		if i == len(w.popups) {
			return
		}
		p, at, shade := w.popups[i], still, float32(1)
		if j := slices.IndexFunc(w.passing, func(o *passing) bool { return o.popup == p && o.picture == nil }); j >= 0 {
			at = start(w.passing[j])
			if w.passing[j].shade {
				shade = at.opacity
			}
		}
		if i == modal && w.scrim != nil && w.scrim.Parent() != nil {
			faded(gc, shade, func() { w.scrim.Draw(gc, w.scrim.ContentRect(true)) })
		}
		panel := p.Panel.AsPanel()
		box := panel.FrameRect()
		draw := func() { panel.Draw(gc, geom.Rect{Size: box.Size}) }
		ring := func() {
			if f := w.CurrentFocus(); f != nil && within(f, panel) {
				w.ui.drawFocusRing(gc, w.Window)
			}
		}
		w.ui.drawPosed(gc, box, w.ui.shapeOf(panel), at, draw, ring)
	}
}

// drawsRing reports whether drawPassing draws the focus ring in this frame,
// because the focus is in one of the popups it draws.
func (w *Window) drawsRing() bool {
	f := w.CurrentFocus()
	return len(w.passing) > 0 && f != nil && slices.ContainsFunc(w.popups[w.lowest():], func(p *Popup) bool {
		return within(f, p.Panel.AsPanel())
	})
}

// within reports whether p is in the panel around or is that panel.
func within(p, around *unison.Panel) bool {
	for ; p != nil; p = p.Parent() {
		if p == around {
			return true
		}
	}
	return false
}

// faded draws something at an opacity.
func faded(gc *unison.Canvas, opacity float32, draw func()) {
	switch {
	case opacity <= 0:
	case opacity >= 1:
		draw()
	default:
		gc.SaveWithOpacity(opacity)
		draw()
		gc.Restore()
	}
}

// drawPosed draws a popup that stands in box, its shadow included, as at says.
// draw draws it with its corner at the origin, and over, when set, what the
// window draws on top of it, in the window's coordinates.
func (u *UI) drawPosed(gc *unison.Canvas, box geom.Rect, shape surface, at pose, draw, over func()) {
	faded(gc, at.opacity, func() {
		gc.Save()
		defer gc.Restore()
		if at.scale != still.scale {
			gc.Translate(at.about)
			gc.Scale(at.scale)
			gc.Translate(geom.Point{}.Sub(at.about))
		}
		gc.Translate(at.by)
		shown := geom.NewRect(box.X+at.left, box.Y+at.top, box.Width-at.left-at.right, box.Height-at.top-at.bottom)
		if shown.Empty() {
			return
		}
		cut := func() {}
		gc.Save()
		if shown != box {
			// The part shown has corners and an outline of its own, and the
			// popup's are cut away.
			line := float32(u.Interface.Hairline())
			u.drawSurfaceOf(gc, shown, shape)
			inner := shape
			inner.radius = max(0, shape.radius-line)
			cut = func() {
				gc.ClipPath(inner.path(shown.Inset(geom.NewUniformInsets(line))), pathop.Intersect, true)
			}
			cut()
		}
		gc.Translate(geom.NewPoint(box.X, box.Y+at.roll))
		draw()
		gc.Restore()
		// After the popup, as drawShadows draws it, so that its corners do not
		// change as it comes to its place.
		if l, ok := u.systemLook(); ok && shape.elevation > 0 {
			l.drawShadow(gc, shown, shape)
		}
		if over != nil {
			cut()
			gc.Translate(geom.NewPoint(0, at.roll))
			over()
		}
	})
}
