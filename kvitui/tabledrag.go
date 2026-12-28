package kvitui

import (
	"maps"
	"slices"
	"sort"
	"strconv"

	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
)

// Putting a table's rows in order by hand, for a table with OnRowsMoved: by
// dragging them, with Alt and an arrow key, from the row's context menu, or by
// the app's own command.

// tableDrag is a press on a row, and the drag it becomes. Its points are in the
// coordinates of the rows' panel. When the row is one of several that are
// selected, they are gathered under it while it is dragged, and stand together
// where it is let go.
type tableDrag struct {
	from, to int   // the row's place in the model, and the one it is over
	moved    []int // the rows that move, in order, while it is lifted
	rows     int   // how many rows the model had, and key the row's
	key      string
	pressed  geom.Point
	pointer  geom.Point
	grab     float32 // how far down the row it was pressed
	scroll   float32 // how far the rows were scrolled
	only     bool    // the row is the only one selected if it is not dragged
	lifted   bool
	out      bool // the rows are over DropTree, or cannot be put in order
	rolling  bool // the rows are scrolling under it
}

// CanMoveRows reports whether the reader can put the rows in order: the app
// takes the moves, and the rows are not sorted by a column, which has the say
// over the order then.
func (t *Table) CanMoveRows() bool { return t.OnRowsMoved != nil && t.SortColumn < 0 }

// MoveRows asks the app to move rows so that they stand together, the first of
// them at a place, as a reader who drags them does, and reports whether they
// were moved. The selection and the keyboard go with the rows.
func (t *Table) MoveRows(rows []int, to int) bool {
	rows = slices.Compact(slices.Sorted(slices.Values(rows)))
	count := t.RowCount()
	if !t.CanMoveRows() || !movesRows(rows, to, count) {
		return false
	}
	t.abandonDrag()
	key := t.keyOf(rows[0])
	selected, current, anchor := maps.Clone(t.selected), t.curRow, t.anchor
	t.OnRowsMoved(slices.Clone(rows), to)
	if t.RowCount() != count || t.keyOf(to) != key {
		t.Refresh() // the app did something else
		return false
	}
	now := func(row int) int {
		if row < 0 {
			return row
		}
		before, moved := slices.BinarySearch(rows, row)
		switch {
		case moved:
			return to + before
		case row-before < to:
			return row - before
		}
		return row - before + len(rows)
	}
	clear(t.selected)
	for row := range selected {
		t.selected[now(row)] = true
	}
	t.curRow, t.anchor = now(current), now(anchor)
	t.Refresh()
	t.sayRows(to, len(rows))
	return true
}

// sayRows tells a screen reader where rows that stand together are.
func (t *Table) sayRows(first, many int) {
	what := t.ui.CountPhrase(many, "row", "")
	if many == 1 {
		what = t.rowName(first)
	}
	t.ui.sayPlace(what, first, many, t.RowCount(), "")
}

// movesRows reports whether rows, in order, would be in other places if they
// stood together with the first of them at a place.
func movesRows(rows []int, to, count int) bool {
	n := len(rows)
	if n == 0 || rows[0] < 0 || rows[n-1] >= count || to < 0 || to+n > count {
		return false
	}
	return rows[0] != to || rows[n-1] != to+n-1
}

// MovedRows is a list after a move that OnRowsMoved is told of: the items at
// rows, which are in order, taken out and put back together, the first of them
// at a place. The list it is given stays as it was.
func MovedRows[T any](list []T, rows []int, to int) []T {
	rest, moved := make([]T, 0, len(list)), make([]T, 0, len(rows))
	for i, item := range list {
		if _, ok := slices.BinarySearch(rows, i); ok {
			moved = append(moved, item)
		} else {
			rest = append(rest, item)
		}
	}
	return slices.Insert(rest, to, moved...)
}

// MoveRowBy asks the app to move a row a number of places down, or up for a
// negative number, for an app's own command, and reports whether it was moved.
// When the row is one of several that are selected, they all move, and stand
// together from then on.
func (t *Table) MoveRowBy(row, by int) bool {
	rows, to := t.stepped(row, by)
	return t.MoveRows(rows, to)
}

// stepped are the rows that move with a row, and the place of the first of them
// after going a number of places down.
func (t *Table) stepped(row, by int) (rows []int, to int) {
	rows = t.movedWith(row)
	n := len(rows)
	if by < 0 {
		return rows, max(0, rows[0]+by)
	}
	return rows, min(t.RowCount()-n, rows[n-1]-n+1+by)
}

// movedWith are the rows that move with a row: all those selected when it is
// one of them.
func (t *Table) movedWith(row int) []int {
	if t.selected[row] && len(t.selected) > 1 {
		return t.SelectedRows()
	}
	return []int{row}
}

// RowMoveItems are the lines of a context menu that move a row up and down, and
// with it all that are selected when it is one of them. A table whose rows can
// be moved opens a menu of these by itself, unless the app gives it one with
// UI.SetContextMenu, which can have them among its own.
func (t *Table) RowMoveItems(row int) []MenuItem {
	if !t.CanMoveRows() || row < 0 || row >= t.RowCount() {
		return nil
	}
	item := func(words, symbol string, key unison.KeyCode, by int) MenuItem {
		rows, to := t.stepped(row, by)
		return MenuItem{Text: words, Symbol: symbol, Shortcut: Keys(key, ModAlt), Disabled: !movesRows(rows, to, t.RowCount()),
			OnSelect: func() { t.MoveRowBy(row, by) }}
	}
	return []MenuItem{item("Move up", "arrow-up", unison.KeyUp, -1), item("Move down", "arrow-down", unison.KeyDown, 1)}
}

// RowAt is the row at a point of the table, as a context menu is given one, or
// -1.
func (t *Table) RowAt(where geom.Point) int {
	row, _ := t.body.cellAt(t.PointTo(where, t.body.AsPanel()))
	return row
}

// ContextMenuAnchor is where the rows' context menu opens from the keyboard: on
// the row the keyboard is on.
func (b *tableBody) ContextMenuAnchor() geom.Point {
	r := b.ContentRect(false)
	if row := b.t.curRow; row >= 0 {
		if at := b.rowTop(row) + b.t.rowHeight()/2; at >= r.Y && at < r.Bottom() {
			return geom.NewPoint(r.X+float32(b.t.ui.Interface.SpaceNear()), at)
		}
	}
	return geom.NewPoint(0, b.ContentRect(true).Height)
}

// dragging reports whether rows are in the reader's hand, and lifting whether
// they are so among the others, which make room for them.
func (t *Table) dragging() bool { return t.drag != nil && t.drag.lifted }
func (t *Table) lifting() bool  { return t.dragging() && !t.drag.out }

// inHand is the model's row that is shown in a place while rows are dragged.
func (t *Table) inHand(place int) int {
	if !t.lifting() {
		return place
	}
	g := t.drag
	switch {
	case place == g.to:
		return g.from
	case place > g.to:
		place--
	}
	// The place is counted without the rows that move.
	return place + sort.Search(len(g.moved), func(i int) bool { return g.moved[i]-i > place })
}

// shownRows is how many rows there are to scroll through: while several are
// dragged, they take the room of one.
func (t *Table) shownRows() int {
	if t.lifting() {
		return t.RowCount() - len(t.drag.moved) + 1
	}
	return t.RowCount()
}

// view is the rows as they stand now.
func (t *Table) view() rowView {
	v := rowView{height: t.body.ContentRect(false).Height, scroll: t.scrollY, rowH: t.rowHeight(), count: t.shownRows(), lifted: -1}
	// While a row is dragged the model's order stays, so that its number does
	// for a model without keys.
	key := strconv.Itoa
	if keyer, ok := t.Model.(TableRowKeyer); ok {
		key = keyer.RowKey
	}
	v.key = func(place int) string { return key(t.inHand(place)) }
	return v
}

// keyOf is a row's key, or "" for a model without them.
func (t *Table) keyOf(row int) string {
	if keyer, ok := t.Model.(TableRowKeyer); ok {
		return keyer.RowKey(row)
	}
	return ""
}

// stands reports whether the row being dragged is still where it was pressed,
// which it is not once the app has changed the rows.
func (g *tableDrag) stands(t *Table) bool { return t.RowCount() == g.rows && t.keyOf(g.from) == g.key }

// press notes a press on a row, which a drag may follow.
func (b *tableBody) press(row int, where geom.Point, only bool) {
	t := b.t
	this := &tableDrag{from: row, to: row, rows: t.RowCount(), key: t.keyOf(row), pressed: where, pointer: where,
		grab: where.Y - b.rowTop(row), scroll: t.scrollY, only: only}
	t.drag = this
	if w := t.ui.windowOf(b); w != nil {
		w.watchRelease(func() {
			// The release went to another panel, as it does after a second
			// button was pressed on one.
			if t.drag == this {
				b.pressRow = -1
				t.dropRow()
			}
		})
	}
}

// dragTo follows the pointer to where.
func (b *tableBody) dragTo(where geom.Point) {
	t := b.t
	g := t.drag
	g.pointer = where
	if !g.lifted {
		if !t.ui.dragBegins(g.pressed, where) {
			return
		}
		t.lift()
		b.pressRow = -1
		if w := t.ui.windowOf(b); w != nil {
			w.startDrag(t.abandonDrag)
			w.dragPicture = func(gc *unison.Canvas) { t.drawCarried(gc, w.Content()) }
		}
	}
	at, over := t.treeUnder(where)
	if over {
		t.DropTree.dragOver(at, func(into []int) bool { return t.takesRows(g.moved, into) })
	} else if t.DropTree != nil {
		t.DropTree.dragLeft()
	}
	t.carry(over || !t.CanMoveRows())
	if g.out {
		t.MarkForRedraw()
		return
	}
	t.followDrag()
	t.rollDrag()
}

// lift takes the pressed row into the reader's hand, and those that move with
// it.
func (t *Table) lift() {
	g := t.drag
	g.lifted, g.only, g.moved, g.out = true, false, t.movedWith(g.from), !t.CanMoveRows()
	if !g.out {
		t.gather()
	}
}

// gather has the rows below those that move come up, and the view scroll with
// the pressed one, so that it stays under the pointer.
func (t *Table) gather() {
	g := t.drag
	above, _ := slices.BinarySearch(g.moved, g.from)
	g.to = g.from - above
	t.ScrollTo(t.scrollX, t.scrollY-float32(above)*t.rowHeight())
	t.syncBars()
}

// heldAt is where the pointer has the top of the lifted row, from the top of
// the view.
func (t *Table) heldAt() float32 {
	return t.drag.pointer.Y - t.drag.grab - t.body.ContentRect(false).Y
}

// followDrag gives the lifted row the place it is over.
func (t *Table) followDrag() {
	v := t.view()
	t.drag.to = v.placeAt(v.heldTop(t.heldAt()))
	t.MarkForRedraw()
}

// rollDrag scrolls the rows for as long as the lifted one is held at their top
// or their bottom.
func (t *Table) rollDrag() {
	g := t.drag
	if !t.lifting() || g.rolling || t.view().roll(t.heldAt()) == 0 {
		return
	}
	g.rolling = true
	Later(t, frameTime, func(t *Table) {
		g.rolling = false
		if t.drag != g || g.out || t.Window() == nil {
			return
		}
		t.ScrollTo(t.scrollX, t.scrollY+t.view().roll(t.heldAt()))
		t.followDrag()
		t.rollDrag()
	})
}

// dropRow lets the row go where it is, and asks the app to move it, and those
// that move with it, when that is another place.
func (t *Table) dropRow() {
	g := t.drag
	if g == nil {
		return
	}
	if !g.lifted {
		t.drag = nil
		if g.only && g.stands(t) {
			t.selectOnly(g.from)
			t.body.MarkForRedraw()
		}
		return
	}
	if g.out {
		var into []int
		if t.DropTree != nil {
			into = t.DropTree.dragLeft()
		}
		t.letGo()
		if into != nil && g.stands(t) {
			t.DropRows(g.moved, into)
		}
		return
	}
	t.letGo()
	if !g.stands(t) || !t.MoveRows(g.moved, g.to) {
		t.ScrollTo(t.scrollX, g.scroll)
		return
	}
	// The row that was pressed may stand below others that came with it.
	t.reveal(t.curRow, -1)
}

// abandonDrag puts the lifted rows back where they were.
func (t *Table) abandonDrag() {
	if g := t.drag; g != nil {
		t.letGo()
		if g.lifted {
			t.ScrollTo(t.scrollX, g.scroll)
		}
	}
}

// letGo ends the drag, and has the row go from where it was drawn to its place.
// A model without keys does not say which row is which once the order changes,
// so its rows are in their places at once.
func (t *Table) letGo() {
	g := t.drag
	t.drag = nil
	if !g.lifted {
		return
	}
	t.moves.again = true
	if _, keyed := t.Model.(TableRowKeyer); !keyed {
		t.moves = rowMoves{waiting: t.moves.waiting}
	}
	if t.DropTree != nil {
		t.DropTree.dragLeft()
	}
	if w := t.ui.windowOf(t); w != nil {
		w.endDrag()
	}
	// The window tells a panel where the pointer is only once it moves again.
	b := t.body
	b.pointer, b.pointed = g.pointer, g.pointer.In(b.ContentRect(false))
	t.hoveredRow, _ = b.cellAt(b.pointer)
	t.syncBars()
	t.MarkForRedraw()
}
