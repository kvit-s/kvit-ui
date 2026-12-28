package kvitui

import (
	"slices"

	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/pathop"
)

// Dragging an item of a DualList to a place among the chosen ones, from either
// list, and back among the available ones, which have no order of their own and
// take it at their end.

// dualDrag is a press on an item, and the drag it becomes. Its points are in
// the DualList's coordinates.
type dualDrag struct {
	from, over *dualSide // the list the item comes from, and the one it is over
	at, to     int       // its place in each
	item       Option
	pressed    geom.Point
	pointer    geom.Point
	grab       geom.Point // where in the item it was pressed
	cursors    [2]int     // the lists' cursors before the drag
	was        [2][]Option
	lifted     bool
	rolling    bool // the list is scrolling under the item
}

// sides are the two lists, the available items first.
func (d *DualList) sides() [2]*dualSide { return [2]*dualSide{d.left, d.right} }

// lifting reports whether an item is in the reader's hand.
func (d *DualList) lifting() bool { return d.drag != nil && d.drag.lifted }

// press notes a press on an item at a point of its list, which a drag may
// follow.
func (s *dualSide) press(i int, where geom.Point) {
	d := s.d
	at := s.PointTo(where, d.AsPanel())
	r := s.ContentRect(false)
	this := &dualDrag{from: s, over: s, at: i, to: i, item: s.items()[i], pressed: at, pointer: at,
		grab:    geom.NewPoint(where.X-r.X, where.Y-r.Y+s.scrollY-float32(i)*s.rowHeight()),
		cursors: [2]int{d.left.cursor, d.right.cursor}, was: [2][]Option{slices.Clone(d.Available), slices.Clone(d.Chosen)}}
	d.drag = this
	if w := d.ui.windowOf(d); w != nil {
		w.watchRelease(func() {
			// The release went to another panel, as it does after a second
			// button was pressed on one.
			if d.drag == this {
				d.release(false)
			}
		})
	}
}

// dragTo follows the pointer to a point of the DualList.
func (d *DualList) dragTo(where geom.Point) {
	g := d.drag
	if g == nil {
		return
	}
	g.pointer = where
	if !g.lifted {
		if !d.ui.dragBegins(g.pressed, where) {
			return
		}
		g.lifted = true
		if w := d.ui.windowOf(d); w != nil {
			w.startDrag(d.abandon)
		}
	}
	d.follow()
	d.roll()
}

// heldIn is where the pointer has the top left of the lifted item, from the
// top left of a list's view.
func (g *dualDrag) heldIn(s *dualSide) geom.Point {
	return s.d.PointTo(g.pointer, s.AsPanel()).Sub(s.ContentRect(false).Point).Sub(g.grab)
}

// follow gives the lifted item the list and the place it is over.
func (d *DualList) follow() {
	g := d.drag
	g.over = d.left
	if g.pointer.X >= d.buttons.FrameRect().CenterX() {
		g.over = d.right
	}
	for i, s := range d.sides() {
		items := slices.Clone(g.was[i])
		if s == g.from {
			items = slices.Delete(items, g.at, g.at+1)
		}
		s.order, s.cursor = items, min(g.cursors[i], len(items)-1)
	}
	s := g.over
	rest := len(s.order)
	switch {
	case s.chosen:
		v := s.view()
		v.count = rest + 1
		g.to = v.placeAt(v.heldTop(g.heldIn(s).Y))
	case s == g.from:
		g.to = g.at
	default:
		g.to = rest
	}
	s.order = slices.Insert(s.order, g.to, g.item)
	s.cursor = g.to
	d.redraw()
}

func (d *DualList) redraw() {
	d.MarkForLayoutAndRedraw()
	d.left.MarkForRedraw()
	d.right.MarkForRedraw()
}

// roll scrolls the chosen items for as long as the lifted one is held at their
// top or their bottom.
func (d *DualList) roll() {
	g := d.drag
	if g == nil || !g.lifted || g.rolling || !g.over.chosen || g.over.view().roll(g.heldIn(g.over).Y) == 0 {
		return
	}
	g.rolling = true
	Later(d, frameTime, func(d *DualList) {
		g.rolling = false
		if d.drag != g || d.Window() == nil {
			return
		}
		if s := g.over; s.chosen {
			s.scrollTo(s.scrollY + s.view().roll(g.heldIn(s).Y))
		}
		d.follow()
		d.roll()
	})
}

// release ends a press or a drag. An item that was not dragged is moved across
// when pressed says the press ended on it and it is an available one. The app
// is told when a dragged item is in another place, and not when it changed the
// lists itself during the drag.
func (d *DualList) release(pressed bool) {
	g := d.drag
	switch {
	case g == nil:
		return
	case !g.lifted:
		d.drag = nil
		if pressed && !g.from.chosen {
			d.moveAcross(false, g.at)
		}
		return
	}
	defer d.hoverAt(g.pointer)
	available, chosen := d.left.order, d.right.order
	d.letGo()
	same := func(a, b []Option) bool {
		return slices.EqualFunc(a, b, func(a, b Option) bool { return a.Value == b.Value && a.Label == b.Label })
	}
	if !same(d.Available, g.was[0]) || !same(d.Chosen, g.was[1]) || g.from == g.over && g.at == g.to {
		return
	}
	d.Available, d.Chosen = available, chosen
	if g.over != g.from {
		g.over.revealCursor()
	}
	d.changed()
	d.sayItem(g.item, g.over.chosen, g.over != g.from)
}

// abandon puts a lifted item back where it was.
func (d *DualList) abandon() {
	g := d.drag
	if g == nil {
		return
	}
	if !g.lifted {
		d.drag = nil
		return
	}
	d.letGo()
	d.left.cursor, d.right.cursor = g.cursors[0], g.cursors[1]
	d.hoverAt(g.pointer)
}

// hoverAt marks the item under a point of the DualList after a drag, since the
// window tells a panel where the pointer is only once it moves again.
func (d *DualList) hoverAt(where geom.Point) {
	for _, s := range d.sides() {
		s.hover(s.rowAt(d.PointTo(where, s.AsPanel())))
	}
}

// letGo ends the drag, and has the item go from where it was drawn to its
// place.
func (d *DualList) letGo() {
	d.drag.over.moves.again = true
	d.drag, d.left.order, d.right.order = nil, nil, nil
	if w := d.ui.windowOf(d); w != nil {
		w.endDrag()
	}
	d.redraw()
}

// view is a list's rows as they stand now.
func (s *dualSide) view() rowView {
	items := s.items()
	return rowView{height: s.ContentRect(false).Height, scroll: s.scrollY, rowH: s.rowHeight(), count: len(items), lifted: -1,
		key: func(i int) string { return itemKey(items[i]) }, keep: func(i int) any { return s.drawn(i) }}
}

func itemKey(o Option) string {
	if o.Value != "" {
		return o.Value
	}
	return o.Label
}

// held is where the lifted item is drawn, from the top left of the view of the
// list it is over: under the pointer, inside that list's height, and inside
// both lists' width.
func (d *DualList) held() offset {
	g := d.drag
	s := g.over
	r := s.RectTo(s.ContentRect(false), d.AsPanel())
	at := g.heldIn(s)
	return offset{x: max(-r.X, min(d.ContentRect(false).Right()-r.Right(), at.X)), y: s.view().heldTop(at.Y)}
}

// drawItems draws the items, those on their way to other places on their way.
// The lifted one is drawn by drawHeld, over both lists.
func (s *dualSide) drawItems(gc *unison.Canvas, b geom.Rect) {
	ui, v := s.d.ui, s.view()
	if s.d.lifting() {
		v.taken = itemKey(s.d.drag.item)
		if s == s.d.drag.over {
			v.lifted, v.at = s.d.drag.to, s.d.held()
		}
	}
	places := s.moves.places(ui, s.AsPanel(), v, ui.motion().Reorder)
	if places == nil {
		for i := range v.count {
			if at := s.rowBox(i); at.Bottom() >= b.Y && at.Y < b.Bottom() {
				s.drawRow(gc, s.drawn(i), at)
			}
		}
		return
	}
	places = slices.DeleteFunc(places, func(p movingRow) bool { return p.lifted })
	look, inLook := ui.systemLook()
	ground := ui.Theme.Tokens().PanelBackground
	gc.Save()
	defer gc.Restore()
	if inLook {
		// The list's ground has the corners of a card.
		ground = ui.Theme.Tokens().ListBackground
		inside := b.Inset(geom.NewUniformInsets(float32(ui.Interface.Hairline())))
		gc.ClipPath(surface{radius: look.px(look.m.CardRadius)}.path(inside), pathop.Intersect, true)
	}
	ui.drawRows(gc, b, places, s.rowBox,
		func(at geom.Rect, share float32) { painterFor(gc, ui).fillTint(at, ground, share) },
		func(p movingRow) {
			item, gone := p.gone.(drawnItem)
			if !gone {
				item = s.drawn(p.row)
			}
			s.drawRow(gc, item, s.rowBox(p.row))
		})
}

// drawHeld draws the item in the reader's hand, over both lists.
func (d *DualList) drawHeld(gc *unison.Canvas) {
	if !d.lifting() {
		return
	}
	s := d.drag.over
	if d.drag.to >= len(s.items()) {
		return // the app changed the list during the drag
	}
	r := s.ContentRect(false)
	at := d.held()
	box := geom.NewRect(r.X+at.x, r.Y+at.y, r.Width, s.rowHeight())
	gc.Save()
	defer gc.Restore()
	gc.Translate(s.PointTo(geom.Point{}, d.AsPanel()))
	d.ui.drawLifted(gc, box)
	s.drawRow(gc, s.drawn(d.drag.to), box)
}
