package kvitui

import (
	"cmp"
	"math"
	"slices"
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
//
// An item is drawn on its way over what it passes, with Ground behind it,
// since most items have no background of their own. The one that travels
// furthest passes in front of the others.
type Transition struct {
	unison.Panel
	// Ground is the colour of the surface the items stand on. Unless set, it
	// is that of the Panel or the SettingsPanes around the transition, as in
	// a window's sidebar, or else the window's background. Set it for any other surface, such as
	// InkListBackground in a card and InkPopupBackground in a popover, and
	// where the app paints a ground of its own.
	Ground  Ink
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
// on the interface thread. Removed items shrink a little and fade out, new
// items fade in and the others move to their new places, a moment later when
// an item was removed, so that the reader sees what left before the gap closes. In a scrolled list they go past its
// edge when the new place is out of view, and come from there when the old one
// was. The pointer, keyboard and screen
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
	gone       float32 // how far what leaves has faded, from 0 to 1
	motion     tokens.Motion
	height     float32
	resizing   bool
	before     map[string]formerItem // those that were in view
	away       map[string]itemPlace  // those that were scrolled out of view
	moving     []movingItem
	bars       []geom.Rect // scroll bars that lie over the items
}

// An item that leaves fades over leaveLength while it shrinks to leaveScale of
// its size, and by no more than leaveMost design pixels at either side, since
// the words at the start of a wide row would otherwise seem to move along it. When items were removed, the others wait for gapWait before they
// close the gap.
const (
	leaveLength = 160 * time.Millisecond
	leaveScale  = 0.94
	leaveMost   = 8
	gapWait     = 90 * time.Millisecond
)

// Only a picture of an old item is kept, never its controls. It is of the
// whole item, also when part was scrolled out of view, unless the item is
// larger than the view. An item that was out of view has no picture, and one
// that is new has no box either.
type formerItem struct {
	box     geom.Rect
	view    geom.Rect
	picture *unison.Image
	offset  geom.Point
}

type movingItem struct {
	itemPlace
	panel *unison.Panel
	from  formerItem
}

// itemPlace is where an item is, in the transition's coordinates.
type itemPlace struct {
	box geom.Rect
	// shown is the part of box that the groups around the item leave of it,
	// which goes with the item on its way.
	shown geom.Rect
	// view is what can be seen of the scrolled area the item is in, which
	// stays where it is while the item moves.
	view geom.Rect
}

// inView reports whether any of the item can be seen.
func (at itemPlace) inView() bool { return !at.shown.Intersect(at.view).Empty() }

// items visits the outermost keyed panels, also those scrolled out of view.
// It leaves out those in a scrolled area that is itself out of view.
func (t *Transition) items(visit func(*unison.Panel, itemPlace)) {
	root := t.AsPanel()
	view := seenPart(root)
	// groups is nil while no group is between the view and the panel.
	var walk func(p *unison.Panel, groups *geom.Rect, view geom.Rect)
	walk = func(p *unison.Panel, groups *geom.Rect, view geom.Rect) {
		if p.Hidden {
			return
		}
		box := p.RectTo(p.ContentRect(true), root)
		shown := box
		if groups != nil {
			shown = shown.Intersect(*groups)
		}
		if shown.Empty() || view.Empty() {
			return
		}
		if p.RefKey != "" {
			visit(p, itemPlace{box: box, shown: shown, view: view})
			return
		}
		groups = &shown
		if scrolledView(p) {
			// Everything around a scrolled area stays put as well.
			groups, view = nil, shown.Intersect(view)
		}
		for _, c := range p.Children() {
			walk(c, groups, view)
		}
	}
	for _, c := range t.Children() {
		walk(c, nil, view)
	}
}

// seenPart is the part of a panel that the panels around it leave in view, in
// its own coordinates.
func seenPart(p *unison.Panel) geom.Rect {
	seen := p.ContentRect(true)
	for a := p.Parent(); a != nil; a = a.Parent() {
		seen = seen.Intersect(a.RectTo(a.ContentRect(true), p))
	}
	return seen
}

func (t *Transition) capture(w *unison.Window) *transitionRun {
	r := &transitionRun{motion: t.ui.motion().Reorder, height: t.ContentRect(true).Height, before: make(map[string]formerItem), away: make(map[string]itemPlace)}
	const points = 72
	scale := w.BackingScale()
	ppi := int(math.Round(points * float64(max(1, scale.X, scale.Y))))
	t.items(func(p *unison.Panel, at itemPlace) {
		if !at.inView() {
			r.away[p.RefKey] = at
			return
		}
		box, part := at.box, at.shown
		if part.Width > at.view.Width || part.Height > at.view.Height {
			part = part.Intersect(at.view)
		}
		size := part.Size.Ceil()
		offset := part.Point.Sub(box.Point)
		img, err := unison.NewImageFromDrawing(int(size.Width), int(size.Height), ppi, func(gc *unison.Canvas) {
			gc.Translate(geom.Point{}.Sub(offset))
			drawItem(gc, p, box)
		})
		if err == nil {
			r.before[p.RefKey] = formerItem{box: box, view: at.view, picture: img, offset: offset}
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
	if at != r.at || t.gone() != r.gone {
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

// gone is how far what leaves has faded, from 0 to 1.
func (t *Transition) gone() float32 {
	if t.run.moving == nil {
		return 0
	}
	return min(1, float32(t.ui.now().Sub(t.run.start))/float32(leaveLength))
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
		r.bars = t.barsOver()
		t.items(func(p *unison.Panel, to itemPlace) {
			from, seen := r.before[p.RefKey]
			if !seen {
				if !to.inView() {
					return
				}
				if was, ok := r.away[p.RefKey]; ok && was.box != to.box {
					from = formerItem{box: was.box, view: was.view}
				}
			}
			delete(r.before, p.RefKey)
			if from.box != to.box {
				r.moving = append(r.moving, movingItem{itemPlace: to, panel: p, from: from})
			}
		})
		// The item with the longest way is the one to follow, so it passes in
		// front of the others, and one that opens is in front of those that
		// make room for it. Otherwise the first in the new list is in front.
		slices.SortStableFunc(r.moving, func(a, b movingItem) int {
			if a.opens() != b.opens() {
				if a.opens() {
					return -1
				}
				return 1
			}
			return cmp.Compare(b.way(), a.way())
		})
		if len(r.moving) == 0 && len(r.before) == 0 && !r.resizing {
			t.finish()
			return
		}
		travels := func(item movingItem) bool { return !item.fadesIn() }
		if len(r.before) > 0 && (r.resizing || slices.ContainsFunc(r.moving, travels)) {
			r.motion.Wait += gapWait
		}
	}
	r.at, r.gone = t.progress(), t.gone()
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
	// Draw the old card first. When it goes back into the list, its row
	// appears there as the chosen row comes forward.
	leave := func(old formerItem) {
		pos := old.box.Point.Add(old.offset)
		box := geom.Rect{Point: pos, Size: old.picture.LogicalSize()}
		less := min(1-leaveScale, 2*leaveMost*float32(t.ui.Interface.Scale())/old.box.Width)
		about, size := old.box.Center(), 1-less*r.gone
		gc.Save()
		gc.ClipRect(box.Intersect(old.view), pathop.Intersect, false)
		faded(gc, 1-r.gone, func() {
			t.drawGround(gc, box)
			gc.Translate(about)
			gc.Scale(geom.NewPoint(size, size))
			gc.Translate(geom.Point{}.Sub(about))
			gc.DrawImage(old.picture, pos, pictureSampling, nil)
		})
		gc.Restore()
	}
	for _, old := range r.before {
		leave(old)
	}
	for _, item := range r.moving {
		if item.closes() {
			leave(item.from)
		}
	}
	for i := len(r.moving) - 1; i >= 0; i-- {
		t.drawMoving(gc, r.moving[i], at)
	}
}

// partWay maps one part of the movement to the range from 0 to 1.
func partWay(at, start, end float32) float32 {
	return max(0, min(1, (at-start)/(end-start)))
}

// opens reports whether the item grows, as a row that becomes a card does.
func (item movingItem) opens() bool {
	return item.from.picture != nil && item.from.box.Height < item.box.Height
}

// closes reports whether the item shrinks, as a card that becomes a row does.
func (item movingItem) closes() bool {
	return item.from.picture != nil && item.from.box.Height > item.box.Height
}

// fadesIn reports whether the item appears at its new place, rather than
// coming there from the old one.
func (item movingItem) fadesIn() bool { return item.from.box.Empty() || item.closes() }

// travel is how far the item moves as it is drawn. When one end of its way is
// out of view, that is at most twice the size of the view. An item that goes
// far down a long list would otherwise be gone before the reader sees which
// way it went. Items that move by the same distance also stay as far apart as
// they are, since the limit is the same for all that fit in the view.
func (item movingItem) travel() geom.Point {
	from, was, v := item.from.box.Point, item.from.view, item.view
	if item.from.picture == nil {
		// The item comes into view in its new size, and starts with all of
		// that out of view.
		if item.from.box.Right() <= was.X {
			from.X = item.from.box.Right() - item.box.Width
		}
		if item.from.box.Bottom() <= was.Y {
			from.Y = item.from.box.Bottom() - item.box.Height
		}
	}
	by := item.box.Point.Sub(from)
	if item.from.picture != nil && item.inView() {
		return by
	}
	across := v.Width + max(v.Width, item.box.Width, item.from.box.Width)
	down := v.Height + max(v.Height, item.box.Height, item.from.box.Height)
	return geom.NewPoint(max(-across, min(across, by.X)), max(-down, min(down, by.Y)))
}

// way is the length of the item's travel: nothing when it fades in.
func (item movingItem) way() float32 {
	if item.fadesIn() {
		return 0
	}
	by := item.travel()
	return max(by.X, -by.X, by.Y, -by.Y)
}

// place gives the position, visible area and opacity of the live panel.
// Make room before showing a new row. When a row grows into a card,
// switch titles once there is room for the larger type.
func (item movingItem) place(at float32) (pos geom.Point, clip geom.Rect, alpha float32) {
	from, to := item.from.box, item.box
	pos, clip, alpha = to.Point, item.shown, 1
	view := item.view
	switch {
	case item.closes():
		alpha = partWay(at, 0.72, 1)
	case item.fadesIn():
		alpha = partWay(at, 0.48, 0.93)
	default:
		if item.from.picture != nil {
			pos = from.Point.Add(item.travel().Mul(at))
		} else {
			pos = to.Point.Sub(item.travel().Mul(1 - at))
		}
		view = view.Union(item.from.view)
		if item.opens() {
			if at < 0.64 {
				alpha = 0
			}
			h := from.Height + (to.Height-from.Height)*partWay(at, 0.56, 1)
			clip = clip.Intersect(geom.NewRect(to.X, to.Y, to.Width, h))
		}
	}
	clip.Point = clip.Point.Add(pos.Sub(to.Point))
	return pos, clip.Intersect(view), alpha
}

func (t *Transition) drawMoving(gc *unison.Canvas, item movingItem, at float32) {
	pos, clip, alpha := item.place(at)
	gc.Save()
	defer gc.Restore()
	gc.ClipRect(clip, pathop.Intersect, false)
	if alpha == 0 && item.opens() {
		// The item travels in its old form until there is room for the new.
		t.drawGround(gc, clip)
		gc.DrawImage(item.from.picture, pos.Add(item.from.offset), pictureSampling, nil)
	}
	faded(gc, alpha, func() {
		t.drawGround(gc, clip)
		gc.Translate(pos)
		drawItem(gc, item.panel, item.box)
	})
}

// drawGround puts the surface the items stand on behind one of them, so that
// the words it passes do not show through it. It leaves out what lies on that
// surface at rest: the outline of the layer a look sets the window's body on,
// and a scroll bar over the items.
func (t *Transition) drawGround(gc *unison.Canvas, box geom.Rect) {
	gc.Save()
	defer gc.Restore()
	for _, bar := range t.run.bars {
		gc.ClipRect(bar, pathop.Difference, false)
	}
	t.ui.drawUnder(gc, t.AsPanel(), box, t.ground(), 1)
}

// ground is Ground, or what the transition stands on when the app leaves it
// unset.
func (t *Transition) ground() Ink {
	if t.Ground != nil {
		return t.Ground
	}
	return groundUnder(t.AsPanel())
}

// barsOver returns the boxes of the scroll bars that lie over the content of
// the regions inside the transition (Region.BarOverContent).
func (t *Transition) barsOver() []geom.Rect {
	var bars []geom.Rect
	var walk func(*unison.Panel)
	walk = func(p *unison.Panel) {
		if p.Hidden {
			return
		}
		if r, ok := p.Self.(*Region); ok && r.over && !r.vbar.Hidden {
			bars = append(bars, r.vbar.RectTo(r.vbar.ContentRect(true), t.AsPanel()))
		}
		for _, c := range p.Children() {
			walk(c)
		}
	}
	walk(t.AsPanel())
	return bars
}

// The window draws the focus ring separately. Move it with the item, and
// keep it off the screen until the control itself comes into view.
func (t *Transition) moveRing(content, p *unison.Panel, box, clip geom.Rect, width float32) (geom.Rect, geom.Rect) {
	if t.run != nil && t.run.at < 1 {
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
