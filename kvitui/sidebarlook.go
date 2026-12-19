package kvitui

import (
	"slices"

	"github.com/kvit-s/kvit-ui/kvitui/icons"
	"github.com/kvit-s/kvit-ui/kvitui/text"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
)

// The sidebar's rows in a system look: WinUI's navigation pane, whose items
// have the mark that opens and closes them at their end, and the Mac's source
// list, which has it before the symbol and draws the selected place on a grey
// ground with its symbol in the accent.

// lookSymbolBox is where the symbol stands in the item's content rectangle r.
func (it *SidebarItem) lookSymbolBox(l tokens.LookMetrics, r geom.Rect) geom.Rect {
	m := it.ui.Interface
	s := float32(m.Px(l.SidebarSymbol))
	x := r.X + float32(m.Px(l.SidebarStart)+it.depth*m.Px(l.SidebarStep))
	switch {
	case it.Collapsed:
		x = r.X + (r.Width-s)/2
	case it.inTree && !l.SidebarArrowLast:
		x += float32(m.Px(l.SidebarArrowRoom))
	}
	return geom.NewRect(x, r.Y+(r.Height-s)/2, s, s)
}

// lookMarkBox is the part of the row the open-and-close mark is centred in.
func (it *SidebarItem) lookMarkBox(l tokens.LookMetrics, r geom.Rect) geom.Rect {
	m := it.ui.Interface
	room := float32(m.Px(l.SidebarArrowRoom))
	if l.SidebarArrowLast {
		return geom.NewRect(r.Right()-float32(m.Px(l.RowInsetX))-room, r.Y, room, r.Height)
	}
	return geom.NewRect(it.lookSymbolBox(l, r).X-room, r.Y, room, r.Height)
}

// lookGround is the part of the row its ground is drawn in. The rail is too
// narrow for the space the Mac leaves beside it.
func (it *SidebarItem) lookGround(l systemLook, r geom.Rect) geom.Rect {
	ground := l.rowGround(r)
	if side := float32(it.ui.Interface.SpaceSnug()); it.Collapsed && ground.X-r.X > side {
		ground.X, ground.Width = r.X+side, r.Width-2*side
	}
	return ground
}

// ringBox is what a system look's focus ring goes round, inside the row.
func (it *SidebarItem) ringBox() (geom.Rect, bool) {
	l, ok := it.ui.systemLook()
	if !ok {
		return geom.Rect{}, false
	}
	r := it.ContentRect(true)
	return l.rowRing(r, it.lookGround(l, r)), true
}

// drawLook draws the item in a system look, in its content rectangle r.
func (it *SidebarItem) drawLook(p painter, l systemLook, r geom.Rect) {
	t := l.t
	ground := it.lookGround(l, r)
	radius := l.px(l.m.RowRadius)
	var tint tokens.Tint
	switch {
	case it.Selected:
		tint = l.c.SidebarLit
		if it.hovered && !it.pressed && l.c.RowHover.Shown() && !l.c.OnSidebarLit.Shown() {
			tint = l.c.SubtlePressed
		}
	case it.pressed:
		tint = l.c.SubtlePressed
	case it.hovered:
		tint = l.c.RowHover
	}
	if tint.Shown() {
		p.roundTint(ground, radius, tint.Color, float32(tint.Share))
	}
	words, symbol, mark := t.TextPrimary, t.TextPrimary, t.TextSecondary
	switch {
	case it.Selected && l.c.OnSidebarLit.Shown():
		on := l.solid(l.c.OnSidebarLit)
		words, symbol, mark = on, on, on
	case it.Selected && l.look == LookMac:
		symbol = l.solid(l.c.Accent)
	case !it.marked():
	case l.m.ListPillWidth == 0:
		// The Mac has nothing for a closed place that holds the selected
		// one; the mark says where the reader is.
		l.drawMark(p, markAt(ground, float32(it.ui.Interface.SpaceTight()), ground.Height/2))
	case it.sidebar == nil || it.sidebar.from == nil:
		l.drawMark(p, it.lookMark(l, r))
	}
	if it.opens() {
		box := it.lookMarkBox(l.m, r)
		if l.m.SidebarArrowLast {
			// Down while closed and up while open.
			name := "chevron-down"
			if it.Expanded {
				name = "chevron-up"
			}
			if g, ok := icons.Glyph(name); ok {
				drawGlyph(p.gc, it.ui, g, l.px(l.m.SidebarArrow), words, box)
			}
		} else {
			l.rowArrow(p.gc, box, l.m.SidebarArrow, it.Expanded, mark)
		}
	}
	if g, ok := icons.Glyph(it.Symbol); ok && it.lead == nil {
		box := it.symbolBox(r)
		drawGlyph(p.gc, it.ui, g, box.Width, symbol, box)
	}
	if !it.Collapsed {
		it.drawLabel(p.gc, r, text.Regular, words)
	}
}

// marked reports whether the item has the accent mark in a look that gives the
// place shown one: it is that place, or is closed and holds it.
func (it *SidebarItem) marked() bool { return it.Selected || it.holdsSelected() }

// lookMark is where Windows' accent mark is in the item's content rectangle r:
// as far in as the place itself is.
func (it *SidebarItem) lookMark(l systemLook, r geom.Rect) geom.Rect {
	ground := it.lookGround(l, r)
	ground.X += float32(it.depth * it.ui.Interface.Px(l.m.SidebarStep))
	return l.rowMark(ground, false)
}

// Windows slides the accent mark from the place left to the place gone to, over
// the rows between them. So while it moves, the sidebar draws it over its rows
// and the items leave it out.

// followMark sets the mark off when another place has it. It runs before the
// rows are drawn.
func (s *Sidebar) followMark() {
	l, ok := s.ui.systemLook()
	// The high-contrast theme marks the place shown by its ground alone.
	if !ok || l.m.ListPillWidth == 0 || l.c.OnSidebarLit.Shown() {
		s.mark, s.from = nil, nil
		return
	}
	var at *SidebarItem
	for _, it := range s.shown {
		if !it.marked() {
			continue
		}
		if at != nil {
			// Two places with a mark: neither came from the other.
			at = nil
			break
		}
		at = it
	}
	if at == s.mark {
		if s.from != nil && !s.canFollow(l) {
			s.from = nil
		}
		return
	}
	s.mark, s.from = at, s.mark
	s.far.restart()
	s.near.restart()
	if !s.canFollow(l) {
		s.from = nil
	}
}

// canFollow reports whether both places the mark goes between are shown, and
// scrolled to where their marks can be seen. Otherwise the mark is at its
// place at once.
func (s *Sidebar) canFollow(l systemLook) bool {
	for _, it := range []*SidebarItem{s.from, s.mark} {
		if it == nil || !slices.Contains(s.shown, it) {
			return false
		}
		view := s.places.FrameRect()
		if mark := s.markOf(l, it); it.Parent() == s.places && (mark.Y < view.Y || mark.Bottom() > view.Bottom()) {
			return false
		}
	}
	return true
}

// markOf is where an item's mark is in the sidebar.
func (s *Sidebar) markOf(l systemLook, it *SidebarItem) geom.Rect {
	return s.RectFromRoot(it.RectToRoot(it.lookMark(l, it.ContentRect(false))))
}

// drawMoving draws the mark on its way, after the rows.
func (s *Sidebar) drawMoving(gc *unison.Canvas, _ geom.Rect) {
	l, ok := s.ui.systemLook()
	if !ok || s.from == nil {
		return
	}
	p := painterFor(gc, s.ui)
	how, _ := s.ui.lookMotion()
	a, b := s.markOf(l, s.from), s.markOf(l, s.mark)
	down := b.Y > a.Y
	if a.X != b.X {
		// A place further in or out: the mark left shrinks towards the other
		// place, and the one there grows from the side it would come from.
		share := s.far.to(s.ui, s.AsPanel(), 1, how.Swap)
		gone, come := a, b
		gone.Height, come.Height = a.Height*(1-share), b.Height*share
		if down {
			gone.Y = a.Bottom() - gone.Height
		} else {
			come.Y = b.Bottom() - come.Height
		}
		l.drawMark(p, gone)
		l.drawMark(p, come)
		if share >= 1 {
			s.from = nil
		}
		return
	}
	far := s.far.to(s.ui, s.AsPanel(), 1, how.Reach)
	near := s.near.to(s.ui, s.AsPanel(), 1, how.Follow)
	top, bottom := near, far
	if !down {
		top, bottom = far, near
	}
	y := a.Y + (b.Y-a.Y)*top
	end := a.Bottom() + (b.Bottom()-a.Bottom())*bottom
	l.drawMark(p, geom.NewRect(b.X, y, b.Width, end-y))
	if near >= 1 {
		s.from = nil
	}
}

// drawLook draws the heading in a system look: on Windows in the middle of its
// row in the weight of a name, and on the Mac small and near the places it
// names.
func (h *SidebarHeading) drawLook(gc *unison.Canvas, l systemLook, r geom.Rect) {
	role, ink := RoleStrong, l.t.TextSecondary
	if l.look == LookMac {
		role, ink = RoleSmall, l.t.TextMuted
	}
	left := r.X + l.px(l.m.RowStart)
	lay := h.ui.Fonts.Layout([]text.Span{{Text: h.Text, Style: h.ui.Type(role, text.Semibold, ink)}},
		text.Options{MaxWidth: max(0, r.Right()-l.px(l.m.RowEnd)-left), Elide: true})
	_, height := lay.Size()
	y := r.Y + (r.Height-height)/2
	if l.look == LookMac {
		y = r.Bottom() - float32(h.ui.Interface.SpaceSnug()) - height
	}
	lay.Draw(gc, left, y)
}
