package kvitui

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/mod"
)

// Putting a tree's nodes in order by hand, for a Tree with OnNodeMoved: by
// dragging one, with Alt and an arrow key, from the node's context menu, or by
// the app's own command. A node takes along what it holds.
//
// A dragged node goes between the two rows it is over. How deep it goes there
// is up to how far the pointer has gone to the right or to the left: beside the
// row above it, into that row, or out of the branch that ends with it.

// openWait is how long a node is held over a closed one before that opens.
const openWait = 700 * time.Millisecond

// levelTravel is the least the pointer goes sideways for each level a dragged
// node goes in or out, in design pixels. A look whose levels are closer together
// would otherwise change the level of a node that is dragged straight down by a
// hand that drifts.
const levelTravel = 24

// treeDrag is a press on a node, and the drag it becomes. Its points are in the
// tree's coordinates.
type treeDrag struct {
	row     treeRow   // the node as it was pressed
	rows    []treeRow // the rows shown while it is lifted
	at      int       // its place among them
	to      []int     // the path it would have
	pressed geom.Point
	pointer geom.Point
	grab    float32 // how far down the row it was pressed
	scroll  float32 // how far the rows were scrolled
	lifted  bool
	rolling bool // the rows are scrolling under it
}

// The lines of a node's context menu, and the keys that do the same.
type treeStep int

const (
	stepUp treeStep = iota
	stepDown
	stepIn
	stepOut
)

// MoveNode asks the app to move a node, with what it holds, from its path to
// the path it is to have, as a reader who drags it does, and reports whether it
// was moved. The node it goes into opens, and those that were open stay so.
func (t *Tree) MoveNode(from, to []int) bool {
	if t.OnNodeMoved == nil || t.Model == nil || len(from) == 0 || len(to) == 0 || slices.Equal(from, to) {
		return false
	}
	last := len(to) - 1
	into := pathBefore(to[:last], from)
	room := t.Model.Children(into)
	inside := slices.Equal(into, from[:len(from)-1])
	if inside {
		room--
	}
	if to[last] < 0 || to[last] > room || !inside && !t.takes(from, into) {
		return false
	}
	t.abandonDrag()
	label, id := t.Model.Label(from), t.idOf(from)
	current := t.current // which goes to a neighbour if the app reads the tree again
	t.OnNodeMoved(slices.Clone(from), slices.Clone(to))
	// An app that keeps a branch sorted puts the node where it belongs in it.
	is := func(i int) bool { return t.Model.Label(append(slices.Clone(to[:last]), i)) == label }
	count, at := t.Model.Children(to[:last]), to[last]
	if at >= count || !is(at) {
		for at = 0; at < count && !is(at); at++ {
		}
		if at == count {
			t.Refresh() // the app refused
			return false
		}
	}
	to = append(slices.Clone(to[:last]), at)
	open := make(map[string]bool, len(t.expanded))
	for key := range t.expanded {
		open[pathKey(pathAfter(keyPath(key), from, to))] = true
	}
	if last > 0 {
		open[pathKey(to[:last])] = true
	}
	t.expanded = open
	if current != "" {
		t.current = pathKey(pathAfter(keyPath(current), from, to))
	}
	t.moves.rename(id, t.idOf(to))
	t.Refresh()
	t.sayNode(to)
	return true
}

// sayNode tells a screen reader where a node is.
func (t *Tree) sayNode(path []int) {
	last := len(path) - 1
	in := ""
	if last > 0 {
		in = t.Model.Label(path[:last])
	}
	t.ui.sayPlace(t.Model.Label(path), path[last], 1, t.Model.Children(path[:last]), in)
}

// takes reports whether the app lets a node go into another one, or to the top
// level for an empty path.
func (t *Tree) takes(node, into []int) bool { return t.CanMove == nil || t.CanMove(node, into) }

// idOf is what treeRow.id is for the node at a path.
func (t *Tree) idOf(path []int) string {
	id := ""
	for i := range path {
		id += "\x00" + t.Model.Label(path[:i+1])
	}
	return id
}

func keyPath(key string) []int {
	var out []int
	for _, part := range strings.Split(key, "/") {
		i, _ := strconv.Atoi(part)
		out = append(out, i)
	}
	return out
}

// sameBranch reports whether the way down to path goes through the branch the
// node at from is in: through one of the nodes beside it, or through it.
func sameBranch(path, from []int) bool {
	last := len(from) - 1
	return len(path) > last && slices.Equal(path[:last], from[:last])
}

// pathWithout is the path a node has once the one at from is taken out.
func pathWithout(path, from []int) []int {
	path = slices.Clone(path)
	if last := len(from) - 1; sameBranch(path, from) && path[last] > from[last] {
		path[last]--
	}
	return path
}

// pathBefore is the path a node had before the one at from was taken out.
func pathBefore(path, from []int) []int {
	path = slices.Clone(path)
	if last := len(from) - 1; sameBranch(path, from) && path[last] >= from[last] {
		path[last]++
	}
	return path
}

// pathAfter is the path a node has after the one at from went to another.
func pathAfter(path, from, to []int) []int {
	if len(path) >= len(from) && slices.Equal(path[:len(from)], from) {
		return append(slices.Clone(to), path[len(from):]...)
	}
	return pathBefore(pathWithout(path, from), to)
}

// Moved are the nodes after the move OnNodeMoved is told of. The ones it is
// called on stay as they were.
func (n TreeNodes) Moved(from, to []int) TreeNodes {
	_, node := n.at(from)
	if node == nil {
		return n
	}
	moved := *node
	rest := inBranch(n, from, func(level []TreeNode, i int) []TreeNode { return slices.Delete(level, i, i+1) })
	return inBranch(rest, to, func(level []TreeNode, i int) []TreeNode { return slices.Insert(level, min(i, len(level)), moved) })
}

// inBranch copies the nodes on the way to a path, and changes the level that
// path is in.
func inBranch(nodes []TreeNode, path []int, change func(level []TreeNode, i int) []TreeNode) []TreeNode {
	nodes = slices.Clone(nodes)
	if len(path) == 1 {
		return change(nodes, path[0])
	}
	if path[0] < len(nodes) {
		nodes[path[0]].Children = inBranch(nodes[path[0]].Children, path[1:], change)
	}
	return nodes
}

// step is the path a node has after going up or down among those beside it, to
// the end of the one before it, or out to after the one it is in.
func (t *Tree) step(path []int, way treeStep) (to []int, ok bool) {
	last := len(path) - 1
	if t.OnNodeMoved == nil || t.Model == nil || last < 0 {
		return nil, false
	}
	to = slices.Clone(path)
	switch way {
	case stepUp:
		to[last]--
		return to, to[last] >= 0
	case stepDown:
		to[last]++
		return to, to[last] < t.Model.Children(path[:last])
	case stepIn:
		to[last]--
		if to[last] < 0 {
			return nil, false
		}
		return append(to, t.Model.Children(to)), t.takes(path, to)
	default:
		if last == 0 {
			return nil, false
		}
		to = to[:last]
		to[last-1]++
		return to, t.takes(path, path[:last-1])
	}
}

// moveStep moves a node a step, and keeps it in view. A screen reader is told
// where the node is when it cannot go that way too.
func (t *Tree) moveStep(path []int, way treeStep) {
	if to, ok := t.step(path, way); ok && t.MoveNode(path, to) {
		t.reveal(t.index(t.current))
		return
	}
	t.sayNode(path)
}

// NodeMoveItems are the lines of a context menu that move a node. A tree whose
// nodes can be moved opens a menu of these by itself, unless the app gives it
// one with UI.SetContextMenu, which can have them among its own.
func (t *Tree) NodeMoveItems(path []int) []MenuItem {
	if t.OnNodeMoved == nil || len(path) == 0 {
		return nil
	}
	item := func(words, symbol string, keys Shortcut, way treeStep) MenuItem {
		_, ok := t.step(path, way)
		return MenuItem{Text: words, Symbol: symbol, Shortcut: keys, Disabled: !ok, OnSelect: func() { t.moveStep(path, way) }}
	}
	return []MenuItem{
		item("Move up", "arrow-up", Keys(unison.KeyUp, ModAlt), stepUp),
		item("Move down", "arrow-down", Keys(unison.KeyDown, ModAlt), stepDown),
		item("Move into the one above", "arrow-right", Keys(unison.KeyRight, ModAlt|ModShift), stepIn),
		item("Move out one level", "arrow-left", Keys(unison.KeyLeft, ModAlt|ModShift), stepOut),
	}
}

// stepOf is where a key moves a node.
func stepOf(key unison.KeyCode, mods mod.Modifiers) (treeStep, bool) {
	switch by := rowStep(key, mods); {
	case by < 0:
		return stepUp, true
	case by > 0:
		return stepDown, true
	case mods&mod.NonSticky != mod.Option|mod.Shift:
	case key == unison.KeyRight:
		return stepIn, true
	case key == unison.KeyLeft:
		return stepOut, true
	}
	return 0, false
}

// NodeAt is the path of the node at a point of the tree, as a context menu is
// given one, or nil.
func (t *Tree) NodeAt(where geom.Point) []int {
	if i := t.rowAt(where); i >= 0 {
		return slices.Clone(t.visible()[i].path)
	}
	return nil
}

// ContextMenuAnchor is where the tree's context menu opens from the keyboard: on
// the node the reader is on.
func (t *Tree) ContextMenuAnchor() geom.Point {
	r := t.ContentRect(false)
	if i := t.index(t.current); i >= 0 {
		if at := r.Y + (float32(i)+0.5)*t.rowHeight() - t.scrollY; at >= r.Y && at < r.Bottom() {
			return geom.NewPoint(r.X+float32(t.ui.Interface.SpaceNear()), at)
		}
	}
	return geom.NewPoint(0, t.ContentRect(true).Height)
}

// lifting reports whether a node is in the reader's hand.
func (t *Tree) lifting() bool { return t.drag != nil && t.drag.lifted }

// press notes a press on a row, which a drag may follow.
func (t *Tree) press(i int, where geom.Point) {
	this := &treeDrag{row: t.visible()[i], pressed: where, pointer: where, scroll: t.scrollY,
		grab: where.Y - t.ContentRect(false).Y - float32(i)*t.rowHeight() + t.scrollY}
	t.drag = this
	if w := t.ui.windowOf(t); w != nil {
		w.watchRelease(func() {
			// The release went to another panel, as it does after a second
			// button was pressed on one.
			if t.drag == this {
				t.dropNode()
			}
		})
	}
}

// dragTo follows the pointer to where.
func (t *Tree) dragTo(where geom.Point) {
	g := t.drag
	if g == nil {
		return
	}
	g.pointer = where
	if !g.lifted {
		if !t.ui.dragBegins(g.pressed, where) {
			return
		}
		g.lifted = true
		if w := t.ui.windowOf(t); w != nil {
			w.startDrag(t.abandonDrag)
		}
	}
	t.arrange()
	t.rollDrag()
}

// heldAt is where the pointer has the top of the lifted row, from the top of
// the view.
func (t *Tree) heldAt() float32 { return t.drag.pointer.Y - t.drag.grab - t.ContentRect(false).Y }

// view is the rows as they stand now.
func (t *Tree) view() rowView {
	rows := t.visible()
	return rowView{height: t.ContentRect(false).Height, scroll: t.scrollY, rowH: t.rowHeight(), count: len(rows), lifted: -1,
		key: func(i int) string { return rows[i].id }}
}

// arrange gives the lifted node the place it is over, among the rows without it
// and without what it holds.
func (t *Tree) arrange() {
	g := t.drag
	if t.stale {
		t.read()
	}
	was := slices.IndexFunc(t.rows, func(r treeRow) bool { return r.key == g.row.key && r.id == g.row.id })
	if was < 0 {
		t.abandonDrag() // the app changed the nodes
		return
	}
	rest := make([]treeRow, 0, len(t.rows))
	for _, r := range t.rows {
		if r.key != g.row.key && !strings.HasPrefix(r.key, g.row.key+"/") {
			rest = append(rest, r)
		}
	}
	v := rowView{height: t.ContentRect(false).Height, scroll: t.scrollY, rowH: t.rowHeight(), count: len(rest) + 1}
	at := v.placeAt(v.heldTop(t.heldAt()))
	// The depths there are between the two rows, the one nearest to where the
	// pointer has the node first.
	low, high := 0, 0
	if at < len(rest) {
		low = rest[at].depth
	}
	if at > 0 {
		high = rest[at-1].depth + 1
	}
	level := max(t.wordsAt(1)-t.wordsAt(0), float32(t.ui.Interface.Px(levelTravel)))
	want := g.row.depth + int(math.Round(float64((g.pointer.X-g.pressed.X)/level)))
	from := g.row.path
	home := from[:len(from)-1]
	held, into := g.row, home
	g.at, g.to = was, from // where nothing there takes it, it goes back
	for off := 0; off <= max(high-want, want-low, 0); off++ {
		found := false
		for _, depth := range []int{want - off, want + off} {
			if depth < low || depth > high {
				continue
			}
			var parent []int
			if depth > 0 {
				parent = rest[at-1].path[:depth]
			}
			if !slices.Equal(parent, home) && !t.takes(from, parent) {
				continue
			}
			found, into, held.depth, g.at = true, parent, depth, at
			switch {
			case at == 0:
				g.to = []int{0}
			case depth == high:
				g.to = append(pathWithout(parent, from), 0)
			default:
				g.to = pathWithout(rest[at-1].path[:depth+1], from)
				g.to[depth]++
			}
			break
		}
		if found {
			break
		}
	}
	g.rows = slices.Insert(rest, g.at, held)
	// The node it would go into is marked as one under the pointer is.
	t.hovered = -1
	if len(into) > 0 {
		t.hovered = slices.IndexFunc(g.rows, func(r treeRow) bool { return r.key == pathKey(into) })
	}
	t.openUnder(into)
	t.MarkForRedraw()
}

// openUnder opens a closed node once another has been held over it for a while.
func (t *Tree) openUnder(into []int) {
	key := pathKey(into)
	if len(into) == 0 || t.expanded[key] || t.Model.Children(into) == 0 {
		t.opening = nil
		return
	}
	if t.opening != nil && t.opening.key == key {
		return
	}
	this := &treeOpening{key}
	t.opening = this
	Later(t, openWait, func(t *Tree) {
		if t.opening == this {
			t.opening = nil
			t.SetExpanded(into, true)
		}
	})
}

// treeOpening is a closed node, by its key, that something is held over.
type treeOpening struct{ key string }

// rollDrag scrolls the rows for as long as the lifted one is held at their top
// or their bottom.
func (t *Tree) rollDrag() {
	g := t.drag
	if g == nil || !g.lifted || g.rolling || t.view().roll(t.heldAt()) == 0 {
		return
	}
	g.rolling = true
	Later(t, frameTime, func(t *Tree) {
		g.rolling = false
		if t.drag != g || t.Window() == nil {
			return
		}
		t.scrollTo(t.scrollY + t.view().roll(t.heldAt()))
		t.arrange()
		t.rollDrag()
	})
}

// dropNode lets the node go where it is, and asks the app to move it when that
// is another place.
func (t *Tree) dropNode() {
	g := t.drag
	if g == nil {
		return
	}
	t.letGo()
	if g.lifted {
		t.MoveNode(g.row.path, g.to)
		t.scrollTo(t.scrollY)
		t.hover(t.rowAt(g.pointer))
	}
}

// abandonDrag puts a lifted node back where it was.
func (t *Tree) abandonDrag() {
	if g := t.drag; g != nil {
		t.letGo()
		if g.lifted {
			t.scrollTo(g.scroll)
			// The window tells a panel where the pointer is only once it moves
			// again.
			t.hover(t.rowAt(g.pointer))
		}
	}
}

// letGo ends the drag, and has the node go from where it was drawn to its
// place.
func (t *Tree) letGo() {
	lifted := t.lifting()
	t.drag, t.opening = nil, nil
	if !lifted {
		return
	}
	t.moves.again = true
	t.way = func(m tokens.LookMotion) tokens.Motion { return m.Reorder }
	if w := t.ui.windowOf(t); w != nil {
		w.endDrag()
	}
	t.MarkForRedraw()
}
