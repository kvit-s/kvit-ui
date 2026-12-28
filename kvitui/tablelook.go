package kvitui

import (
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/pathop"
)

// A table in a system look: its rows are marked as a list's are (rowlook.go),
// with one ground across every column rather than one per cell, and its header
// is words on the window's own ground.

// stripedColumns is how many columns a table shows before the Mac draws a
// ground under every other row, which is for wide tables of several columns.
const stripedColumns = 3

// rowState is what a row is marked for.
func (t *Table) rowState(row int) rowState {
	return rowState{selected: t.selected[row], hovered: row == t.hoveredRow, held: t.body.Focused(),
		pressed: row == t.body.pressRow, above: t.selected[row-1], below: t.selected[row+1]}
}

// rowSpan is a row's box across the whole table, in the coordinates of one of
// the panels that draw it, the rows or the strip of marks after them: from the
// start of the first column to the end of the last, or to the table's own end
// where that is further.
func (t *Table) rowSpan(row int, in *unison.Panel) geom.Rect {
	rows := t.body.FrameRect()
	left, right := rows.X-t.scrollX, rows.Right()
	if t.RowsOpen {
		right = t.opens.FrameRect().Right()
	} else {
		right = max(right, left+t.contentWidth())
	}
	return geom.NewRect(left-in.FrameRect().X, t.body.rowTop(row), right-left, t.rowHeight())
}

// drawRowStripes draws the ground under every other row in a look that has one,
// in one of the panels that draw the rows. The stripes stay where they are
// while the rows move to new places.
func (t *Table) drawRowStripes(p painter, l systemLook, in *unison.Panel) {
	if t.RowCount() == 0 || !l.c.RowStripe.Shown() || len(t.places()) < stripedColumns {
		return
	}
	bottom := in.ContentRect(false).Bottom()
	// Past the last row too, as the Mac fills the rest of the table.
	for row := int(t.scrollY / t.rowHeight()); ; row++ {
		box := t.rowSpan(row, in)
		if box.Y >= bottom {
			return
		}
		if row%2 == 1 && !l.rowTint(t.rowState(row)).Shown() {
			p.roundTint(l.rowGround(box), l.px(l.m.RowRadius), l.c.RowStripe.Color, float32(l.c.RowStripe.Share))
		}
	}
}

// drawRowGrounds draws the grounds of the rows in view, in one of the panels
// that draw them, and the ring of the row the keyboard is on.
func (t *Table) drawRowGrounds(p painter, l systemLook, in *unison.Panel) {
	bottom := in.ContentRect(false).Bottom()
	for row := int(t.scrollY / t.rowHeight()); row < t.RowCount(); row++ {
		box := t.rowSpan(row, in)
		if box.Y >= bottom {
			break
		}
		l.drawRow(p, l.rowGround(box), t.stateOf(row, nil))
	}
	t.drawKeyboardRing(p, l, in)
}

// drawRowGround draws one row's ground, and its ring when the keyboard is on
// it.
func (t *Table) drawRowGround(p painter, l systemLook, in *unison.Panel, row int, leaving *drawnTableRow) {
	l.drawRow(p, l.rowGround(t.rowSpan(row, in)), t.stateOf(row, leaving))
	if row == t.curRow && leaving == nil {
		t.drawKeyboardRing(p, l, in)
	}
}

// drawKeyboardRing draws the ring of the row the keyboard is on.
func (t *Table) drawKeyboardRing(p painter, l systemLook, in *unison.Panel) {
	if !t.body.keyboardHeld() || t.curRow < 0 || t.curRow >= t.RowCount() {
		return
	}
	// Around the part of the row in view, which is all of it unless the
	// columns are scrolled.
	box := t.rowSpan(t.curRow, in)
	left, right := t.body.FrameRect().X-in.FrameRect().X, t.body.FrameRect().Right()-in.FrameRect().X
	if t.RowsOpen {
		right = t.opens.FrameRect().Right() - in.FrameRect().X
	}
	box.X, box.Width = left, right-left
	l.drawRowRing(p, box, l.rowGround(box), t.rowState(t.curRow), len(t.selected) == 1)
}

// drawLook draws the rows in a system look.
func (b *tableBody) drawLook(p painter, l systemLook, cols []TableColumn, places []columnPlace) {
	t := b.t
	r := b.ContentRect(false)
	t.drawRowStripes(p, l, b.AsPanel())
	cells := func(row int, leaving *drawnTableRow) {
		for _, pl := range places {
			box := b.cellBox(row, pl)
			if box.Right() <= r.X || box.X >= r.Right() {
				continue
			}
			p.gc.Save()
			p.gc.ClipRect(box, pathop.Intersect, false)
			value, look := t.cell(row, pl.column, leaving)
			t.stamps.draw(p.gc, box, cols[pl.column].Kind, value, look)
			p.gc.Restore()
		}
	}
	if t.moving != nil {
		t.drawMoving(p.gc, b.AsPanel(), func(row int, leaving *drawnTableRow) {
			t.drawRowGround(p, l, b.AsPanel(), row, leaving)
			cells(row, leaving)
		})
		return
	}
	t.drawRowGrounds(p, l, b.AsPanel())
	for row := int(t.scrollY / t.rowHeight()); row < t.RowCount() && b.rowTop(row) < r.Bottom(); row++ {
		cells(row, nil)
	}
}

// drawLookColumn draws the ground of a column's title under the pointer or
// pressed, and the line between it and the next.
func (h *tableHeader) drawLookColumn(p painter, l systemLook, pl columnPlace, b geom.Rect) {
	var ground tokens.Tint
	switch {
	case h.pressCol == pl.column && !h.moved:
		ground = l.c.SubtlePressed
	case h.hovered == pl.column:
		ground = l.c.RowHover
	}
	if ground.Shown() {
		p.fillTint(b, ground.Color, float32(ground.Share))
	}
	places := h.t.places()
	if pl.column == places[len(places)-1].column {
		return
	}
	hair, inset := float32(h.t.ui.Interface.Hairline()), l.px(l.m.HeadRuleInset)
	p.fillTint(geom.NewRect(b.Right()-hair, b.Y+inset, hair, b.Height-2*inset), l.c.Divider.Color, float32(l.c.Divider.Share))
}

// sortArrow is the name of the symbol that says which way the rows are
// ordered: the arrow of the Windows Community Toolkit's DataGrid, or the Mac's
// chevron, up for ascending.
func (s systemLook) sortArrow(ascending bool) string {
	switch {
	case s.look == LookMac && ascending:
		return "chevron-up"
	case s.look == LookMac:
		return "chevron-down"
	case ascending:
		return "arrow-up"
	}
	return "arrow-down"
}
