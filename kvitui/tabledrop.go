package kvitui

import (
	"slices"

	"github.com/kvit-s/kvit-ui/kvitui/text"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
)

// Moving a table's rows into a node of a tree beside it, as notes into a
// folder, for a table with DropTree: by dragging them there, from the row's
// context menu, or by the app's own command.
//
// Over the tree the rows are back in their places, and what the reader drags is
// the name of the row that was pressed, beside the pointer, with how many there
// are.

// dropOffset is how far beside and below the pointer the name of what is
// dragged stands, and dropWidth the widest it is, in design pixels.
const dropOffset, dropWidth = 12, 240

// canDrop reports whether the rows can go into a tree.
func (t *Table) canDrop() bool {
	return t.DropTree != nil && t.DropTree.Model != nil && t.OnRowsDropped != nil
}

// canDrag reports whether a press on a row may be the start of a drag of it.
func (t *Table) canDrag() bool { return t.CanMoveRows() || t.canDrop() }

func (t *Table) takesRows(rows, into []int) bool {
	return len(into) > 0 && (t.CanDropRows == nil || t.CanDropRows(rows, into))
}

// DropRows asks the app to move rows into the node of DropTree at a path, as a
// reader who drags them there does, and reports whether it asked. The table and
// the tree are read again afterwards. When there are fewer rows then, none is
// selected, and the keyboard is on the one that came after them.
func (t *Table) DropRows(rows, into []int) bool {
	rows = slices.Compact(slices.Sorted(slices.Values(rows)))
	count := t.RowCount()
	if !t.canDrop() || len(rows) == 0 || rows[0] < 0 || rows[len(rows)-1] >= count || !t.takesRows(rows, into) {
		return false
	}
	t.abandonDrag()
	what, where := t.ui.CountPhrase(len(rows), "row", ""), t.DropTree.Model.Label(into)
	if len(rows) == 1 {
		what = t.rowName(rows[0])
	}
	t.OnRowsDropped(slices.Clone(rows), slices.Clone(into))
	if now := t.RowCount(); now < count {
		t.Reset()
		t.curRow = min(rows[0], now-1)
		t.anchor = t.curRow
	} else {
		t.Refresh()
	}
	t.DropTree.Refresh()
	unison.AnnounceForAccessibility("Moved " + what + " to " + where)
	return true
}

// RowDropItems is the line of a context menu that moves a row into a node of
// DropTree, and with it all that are selected when it is one of them. It opens a
// submenu of the nodes that take them, out of those the tree shows. A table
// opens a menu with it by itself, unless the app gives it one with
// UI.SetContextMenu, which can have it among its own.
func (t *Table) RowDropItems(row int) []MenuItem {
	if !t.canDrop() || row < 0 || row >= t.RowCount() {
		return nil
	}
	rows := t.movedWith(row)
	var into []MenuItem
	for _, node := range t.DropTree.visible() {
		if !t.takesRows(rows, node.path) {
			continue
		}
		words := node.label
		for up := len(node.path) - 1; up > 0; up-- {
			words = t.DropTree.Model.Label(node.path[:up]) + " / " + words
		}
		into = append(into, MenuItem{Text: PlainMenuText(words), Verbatim: true, OnSelect: func() { t.DropRows(rows, node.path) }})
	}
	if len(into) == 0 {
		return nil
	}
	return []MenuItem{{Text: "Move to", Symbol: "folder", Items: into}}
}

// treeUnder reports whether the pointer is over the part of DropTree that shows,
// and where in it.
func (t *Table) treeUnder(where geom.Point) (geom.Point, bool) {
	w := t.ui.windowOf(t)
	if !t.canDrop() || w == nil || t.ui.windowOf(t.DropTree) != w {
		return geom.Point{}, false
	}
	tree := t.DropTree.AsPanel()
	root := t.body.PointToRoot(where)
	return tree.PointFromRoot(root), within(w.Content().PanelAt(w.Content().PointFromRoot(root)), tree)
}

// carry takes the rows out of the table's order while they are over the tree,
// where their places in the table say nothing, or back into it.
func (t *Table) carry(out bool) {
	g := t.drag
	if g.out == out {
		return
	}
	g.out = out
	t.moves.again = true
	if out {
		t.ScrollTo(t.scrollX, g.scroll)
	} else {
		t.gather()
	}
	t.syncBars()
	t.MarkForRedraw()
}

// drawCarried draws the name of what is dragged beside the pointer, in the
// coordinates of the window's content.
func (t *Table) drawCarried(gc *unison.Canvas, content *unison.Panel) {
	g := t.drag
	if g == nil || !g.lifted || !g.out || g.from >= t.RowCount() {
		return
	}
	ui, m := t.ui, t.ui.Interface
	at := content.PointFromRoot(t.body.PointToRoot(g.pointer)).Add(geom.NewPoint(float32(m.Px(dropOffset)), float32(m.Px(dropOffset))))
	words := ui.Fonts.Layout([]text.Span{{Text: t.rowTitle(g.from), Style: ui.Type(RoleBody, text.Regular, ui.Theme.Tokens().TextPrimary)}},
		text.Options{MaxWidth: float32(m.Px(dropWidth)), Elide: true})
	width, height := words.Size()
	near := float32(m.SpaceNear())
	box := geom.NewRect(at.X, at.Y, width+2*near, t.rowHeight())
	var count *Badge
	var size geom.Size
	if len(g.moved) > 1 {
		count = movedBadge(ui, len(g.moved))
		size = preferred(count)
		box.Width += size.Width + near
	}
	room := content.ContentRect(false)
	box.X = max(room.X, min(room.Right()-box.Width, box.X))
	box.Y = max(room.Y, min(room.Bottom()-box.Height, box.Y))
	ground := box
	if l, ok := ui.lookMetrics(); ok {
		// drawLifted leaves the space a row has around its ground.
		ground = box.Inset(geom.NewSymmetricInsets(-float32(m.Px(l.RowInsetX)), -float32(m.Px(l.RowInsetY))))
	}
	ui.drawLifted(gc, ground)
	words.Draw(gc, box.X+near, box.Y+(box.Height-height)/2)
	if count != nil {
		stampAt(gc, count, geom.NewRect(box.Right()-near-size.Width, box.Y+(box.Height-size.Height)/2, size.Width, size.Height))
	}
}

// movedBadge says how many rows are dragged.
func movedBadge(ui *UI, rows int) *Badge {
	const most = 999
	b := NewBadge(ui, rows)
	b.Max = most
	return b
}

// rowTitle is what names a row for the eye: its first cell that has words.
func (t *Table) rowTitle(row int) string {
	cols := t.columns()
	for _, p := range t.places() {
		if kind := cols[p.column].Kind; kind != CellMarks && kind != CellCheck {
			if words := t.Model.Cell(row, p.column).shown(); words != "" {
				return words
			}
		}
	}
	return t.rowName(row)
}

// treeOver is a drag of something else over a tree, which can let it go into a
// node.
type treeOver struct {
	at      geom.Point // the pointer, in the tree's coordinates
	takes   func(into []int) bool
	into    []int // the node it would go into, or nil
	rolling bool  // the rows are scrolling under it
}

// dragOver follows the pointer with something else over the tree, and marks the
// node it would go into.
func (t *Tree) dragOver(at geom.Point, takes func(into []int) bool) {
	if t.over == nil {
		t.over = &treeOver{}
	}
	t.over.at, t.over.takes = at, takes
	t.pointOver()
	t.rollOver()
}

func (t *Tree) pointOver() {
	o := t.over
	o.into, t.hovered = nil, -1
	var under []int
	if i := t.rowAt(o.at); i >= 0 {
		under = t.visible()[i].path
		if o.takes(under) {
			o.into, t.hovered = under, i
		}
	}
	t.openUnder(under)
	t.MarkForRedraw()
}

// rollOver scrolls the rows for as long as the pointer is in the upper half of
// the first one in view, or the lower half of the last.
func (t *Tree) rollOver() {
	by := func(t *Tree) float32 {
		return t.view().roll(t.over.at.Y - t.ContentRect(false).Y - t.rowHeight()/2)
	}
	o := t.over
	if o == nil || o.rolling || by(t) == 0 {
		return
	}
	o.rolling = true
	Later(t, frameTime, func(t *Tree) {
		o.rolling = false
		if t.over != o || t.Window() == nil {
			return
		}
		t.scrollTo(t.scrollY + by(t))
		t.pointOver()
		t.rollOver()
	})
}

// dragLeft says that what was dragged over the tree has left it, or was let go,
// and returns the node it would have gone into.
func (t *Tree) dragLeft() []int {
	o := t.over
	if o == nil {
		return nil
	}
	t.over, t.opening = nil, nil
	t.hover(-1)
	return o.into
}
