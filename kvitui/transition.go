package kvitui

import (
	"math"
	"time"

	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/pathop"
	"github.com/richardwilkes/unison/enums/role"
)

// Transition shows where items went when the app changes a list. Give each
// item a unique RefKey on its panel. Keep the key when rebuilding a panel,
// even when the same item changes from a row to a card. A keyed panel moves
// as a whole, including everything inside it. Leave the groups around the
// items unkeyed so items can move between groups.
//
// Call Change for an action the reader needs to follow. Build the initial
// list and make ordinary background updates directly.
type Transition struct {
	unison.Panel
	ui      *UI
	run     *transitionRun
	waiting bool
}

// NewTransition wraps content in a panel that takes its size from content.
// Wrap the scrolling Region if the change also scrolls to another item.
func NewTransition(ui *UI, content unison.Paneler) *Transition {
	t := &Transition{ui: ui}
	t.Self = t
	t.Accessibility.Role = role.None
	t.AddChild(content)
	t.SetLayout(transitionLayout{t: t})
	t.DrawCallback = t.prepare
	t.DrawOverCallback = t.draw
	return t
}

// Change runs update once, immediately, and asks for a new layout. Call it
// on the interface thread. Removed items fade out, new items fade in and
// the others move to their new places. The pointer, keyboard and screen
// reader use the new layout throughout. A second change replaces the first
// animation. With reduced motion or outside a window, only the update and
// layout take place.
func (t *Transition) Change(update func()) {
	t.finish()
	w := t.Window()
	var run *transitionRun
	if w != nil && allShown(t.AsPanel()) && !t.ui.Theme.ReducedMotion() && !t.ContentRect(true).Empty() {
		run = t.capture(w)
	}
	update()
	Relayout(t, true)
	if run == nil || t.run != nil || t.Window() != w || t.ui.Theme.ReducedMotion() {
		return
	}
	run.start = t.ui.now()
	run.disconnect = t.ui.Theme.OnReducedMotionChanged(func() {
		if t.ui.Theme.ReducedMotion() {
			t.finish()
		}
	})
	t.run = run
	t.nextFrame()
}

type transitionRun struct {
	disconnect func()
	start      time.Time
	at         float32
	motion     tokens.Motion
	height     float32
	resizing   bool
	before     map[string]formerItem
	moving     []movingItem
}

// Only the visible part of an old item is kept, never its controls.
type formerItem struct {
	box     geom.Rect
	picture *unison.Image
	offset  geom.Point
}

type movingItem struct {
	panel *unison.Panel
	box   geom.Rect
	clip  geom.Rect
	from  formerItem
}

// items visits the outermost keyed panels that can be seen through their
// containers. Both rectangles are in the transition's coordinates.
func (t *Transition) items(visit func(*unison.Panel, geom.Rect, geom.Rect)) {
	root := t.AsPanel()
	clip := t.ContentRect(true)
	for a := t.Parent(); a != nil; a = a.Parent() {
		clip = clip.Intersect(a.RectTo(a.ContentRect(true), root))
	}
	var walk func(*unison.Panel, geom.Rect)
	walk = func(p *unison.Panel, clip geom.Rect) {
		if p.Hidden {
			return
		}
		box := p.RectTo(p.ContentRect(true), root)
		visible := clip.Intersect(box)
		if visible.Empty() {
			return
		}
		if p.RefKey != "" {
			visit(p, box, visible)
			return
		}
		for _, c := range p.Children() {
			walk(c, visible)
		}
	}
	for _, c := range t.Children() {
		walk(c, clip)
	}
}

func (t *Transition) capture(w *unison.Window) *transitionRun {
	motion := tokens.Motion{Length: 320 * time.Millisecond, Curve: tokens.Curve{X1: 0.35, Y1: 0, X2: 0.2, Y2: 1}}
	if m, ok := t.ui.lookMotion(); ok {
		motion = m.Reorder
	}
	r := &transitionRun{motion: motion, height: t.ContentRect(true).Height, before: make(map[string]formerItem)}
	const points = 72
	scale := w.BackingScale()
	ppi := int(math.Round(points * float64(max(1, scale.X, scale.Y))))
	t.items(func(p *unison.Panel, box, visible geom.Rect) {
		size := visible.Size.Ceil()
		offset := visible.Point.Sub(box.Point)
		img, err := unison.NewImageFromDrawing(int(size.Width), int(size.Height), ppi, func(gc *unison.Canvas) {
			gc.Translate(geom.Point{}.Sub(offset))
			drawItem(gc, p, box)
		})
		if err == nil {
			r.before[p.RefKey] = formerItem{box: box, picture: img, offset: offset}
		}
	})
	return r
}

// drawItem draws a live item at the origin, including any scale between the
// item and the transition. Panel.Draw applies the panel's own scale.
func drawItem(gc *unison.Canvas, p *unison.Panel, box geom.Rect) {
	gc.Save()
	frame := p.FrameRect()
	gc.Scale(geom.NewPoint(box.Width/frame.Width, box.Height/frame.Height))
	p.Draw(gc, p.ContentRect(true))
	gc.Restore()
}

func (t *Transition) nextFrame() {
	if !t.waiting {
		t.waiting = true
		Later(t, frameTime, (*Transition).step)
	}
}

func (t *Transition) finish() {
	if r := t.run; r != nil {
		t.run = nil
		r.disconnect()
		t.redraw(r)
	}
}

func (t *Transition) step() {
	t.waiting = false
	r := t.run
	if r == nil {
		return
	}
	at := t.progress()
	if w := t.Window(); w == nil || !w.IsValid() || !allShown(t.AsPanel()) || at >= 1 {
		t.finish()
		return
	}
	t.nextFrame()
	if at != r.at {
		t.redraw(r)
	}
}

func (t *Transition) redraw(r *transitionRun) {
	if r.resizing {
		Relayout(t, false)
	} else {
		t.MarkForRedraw()
	}
}

func (t *Transition) progress() float32 {
	if t.run == nil || t.ui.Theme.ReducedMotion() {
		return 1
	}
	since := t.ui.now().Sub(t.run.start)
	// Wait for the first draw, but release the pictures even if the
	// window stays minimized.
	if t.run.moving == nil && since < time.Second {
		return 0
	}
	return float32(t.run.motion.At(since))
}

// A stack takes exactly the height of its children. Close the gap under it
// as the remaining rows move up, even when the last child leaves. A region
// has a range of heights and keeps all the space the window gives it.
type transitionLayout struct {
	OwnSizeLayout
	t *Transition
}

func (l transitionLayout) LayoutSizes(target *unison.Panel, hint geom.Size) (lo, pref, hi geom.Size) {
	lo, pref, hi = l.OwnSizeLayout.LayoutSizes(target, hint)
	if r := l.t.run; r != nil && lo.Height == hi.Height && pref.Height < r.height {
		r.resizing = true
		h := r.height + (pref.Height-r.height)*l.t.progress()
		lo.Height, pref.Height, hi.Height = h, h, h
	}
	return lo, pref, hi
}

// prepare runs after layout. As for popups, keep unison from drawing the
// moving panels twice. Restore them in draw, within the same frame.
func (t *Transition) prepare(_ *unison.Canvas, _ geom.Rect) {
	r := t.run
	if r == nil {
		return
	}
	if r.moving == nil {
		// Count the animation from the first drawing. A slow layout must
		// not use up the time in which the reader can follow the row.
		r.start = t.ui.now()
		r.moving = []movingItem{}
		t.items(func(p *unison.Panel, box, visible geom.Rect) {
			from := r.before[p.RefKey]
			delete(r.before, p.RefKey)
			if from.box != box {
				r.moving = append(r.moving, movingItem{panel: p, box: box, clip: visible, from: from})
			}
		})
		if len(r.moving) == 0 && len(r.before) == 0 && !r.resizing {
			t.finish()
			return
		}
	}
	r.at = t.progress()
	if r.at >= 1 {
		return
	}
	for _, item := range r.moving {
		p := item.panel
		if !within(p, t.AsPanel()) || !allShown(p) || p.RectTo(p.ContentRect(true), t.AsPanel()) != item.box {
			// A scroll, resize or another rebuild has moved the destination.
			t.finish()
			return
		}
	}
	for _, item := range r.moving {
		item.panel.Hidden = true
	}
}

func (t *Transition) draw(gc *unison.Canvas, _ geom.Rect) {
	r := t.run
	if r == nil || r.at >= 1 {
		return
	}
	for _, item := range r.moving {
		item.panel.Hidden = false
	}
	at := r.at
	lift := float32(t.ui.Interface.SpaceLoose())
	// Draw the old card first. When it goes back into the list, its row
	// appears there as the chosen row comes forward.
	leave := func(old formerItem) {
		away := partWay(at, 0, 0.58)
		pos := old.box.Point.Add(old.offset).Sub(geom.NewPoint(0, lift*away))
		gc.Save()
		gc.ClipRect(geom.Rect{Point: pos, Size: old.picture.LogicalSize()}, pathop.Intersect, false)
		faded(gc, 1-away, func() { gc.DrawImage(old.picture, pos, pictureSampling, nil) })
		gc.Restore()
	}
	for _, old := range r.before {
		leave(old)
	}
	for _, item := range r.moving {
		if item.from.box.Height > item.box.Height {
			leave(item.from)
		}
	}
	// The first item in the new list draws over the rows it crosses.
	for i := len(r.moving) - 1; i >= 0; i-- {
		t.drawMoving(gc, r.moving[i], at)
	}
}

// partWay maps one part of the movement to the range from 0 to 1.
func partWay(at, start, end float32) float32 {
	return max(0, min(1, (at-start)/(end-start)))
}

// place gives the position, visible area and opacity of the live panel.
// Make room before showing a new row. When a row grows into a card,
// switch titles once there is room for the larger type.
func (item movingItem) place(at float32) (pos geom.Point, clip geom.Rect, alpha float32) {
	from, to := item.from.box, item.box
	pos, clip, alpha = to.Point, item.clip, 1
	switch {
	case item.from.picture == nil:
		alpha = partWay(at, 0.48, 0.93)
	case from.Height > to.Height:
		alpha = partWay(at, 0.72, 1)
	default:
		pos = from.Point.Add(to.Point.Sub(from.Point).Mul(at))
		if from.Height < to.Height {
			if at < 0.64 {
				alpha = 0
			}
			h := from.Height + (to.Height-from.Height)*partWay(at, 0.56, 1)
			clip = clip.Intersect(geom.NewRect(to.X, to.Y, to.Width, h))
		}
	}
	clip.Point = clip.Point.Add(pos.Sub(to.Point))
	return pos, clip, alpha
}

func (t *Transition) drawMoving(gc *unison.Canvas, item movingItem, at float32) {
	pos, clip, alpha := item.place(at)
	gc.Save()
	defer gc.Restore()
	gc.ClipRect(clip, pathop.Intersect, false)
	gc.Translate(pos)
	if alpha == 0 && item.from.box.Height < item.box.Height && item.from.picture != nil {
		// Keep the travelling row opaque over the words it passes.
		row := geom.Rect{Size: item.from.box.Size}
		painterFor(gc, t.ui).fill(row, t.ui.Theme.Tokens().ListBackground)
		gc.DrawImage(item.from.picture, item.from.offset, pictureSampling, nil)
	}
	faded(gc, alpha, func() { drawItem(gc, item.panel, item.box) })
}

// The window draws the focus ring separately. Move it with the item, and
// keep it off the screen until the control itself comes into view.
func (t *Transition) moveRing(content, p *unison.Panel, box, clip geom.Rect, width float32) (geom.Rect, geom.Rect) {
	if t.run.at < 1 {
		for _, item := range t.run.moving {
			if within(p, item.panel) {
				pos, visible, alpha := item.place(t.run.at)
				if alpha == 0 {
					return box, geom.Rect{}
				}
				by := t.PointTo(pos, content).Sub(t.PointTo(item.box.Point, content))
				box.Point = box.Point.Add(by)
				clip.Point = clip.Point.Add(by)
				clip = clip.Intersect(t.RectTo(visible, content).Inset(geom.NewUniformInsets(-width)))
				break
			}
		}
	}
	return box, clip
}
