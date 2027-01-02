package kvitui

import (
	"strconv"
	"strings"

	"github.com/kvit-s/kvit-ui/kvitui/icons"
	"github.com/kvit-s/kvit-ui/kvitui/text"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/accessibility"
	"github.com/richardwilkes/unison/enums/mod"
	"github.com/richardwilkes/unison/enums/role"
)

// TreeModel is what a Tree shows, for a tree whose size is not known in
// advance, such as the folders of a notes vault: the tree asks only about
// the nodes it shows. A node is named by its path, the index of each node on
// the way down from the top; the empty path is the root above the top level.
type TreeModel interface {
	// Children is how many children the node at path has.
	Children(path []int) int
	// Label names the node at path.
	Label(path []int) string
}

// TreeNode is one node of a tree written out in full, for a tree whose shape
// is fixed: account groups, a category hierarchy, the sections of a settings
// page.
type TreeNode struct {
	Label    string
	Children []TreeNode
}

// TreeNodes is a TreeModel over nodes written out in full.
type TreeNodes []TreeNode

func (n TreeNodes) at(path []int) ([]TreeNode, *TreeNode) {
	level := []TreeNode(n)
	var node *TreeNode
	for _, i := range path {
		if i < 0 || i >= len(level) {
			return nil, nil
		}
		node = &level[i]
		level = node.Children
	}
	return level, node
}

// Children is how many children the node at path has.
func (n TreeNodes) Children(path []int) int {
	level, _ := n.at(path)
	return len(level)
}

// Label names the node at path.
func (n TreeNodes) Label(path []int) string {
	if _, node := n.at(path); node != nil {
		return node.Label
	}
	return ""
}

// Tree is a nested list the reader opens and closes: folders, an outline, a
// hierarchy of accounts. What a shared tree has to get right is the keyboard:
// Right opens a node and then steps into it, Left closes it or steps out to
// its parent, and Home and End go to the ends, so depth is never a wall a
// keyboard user has to arrow through a row at a time. Indentation is a loose
// space a level, so a deep tree stays in proportion at every interface size.
// It draws only the rows in view, and scrolls with the wheel.
type Tree struct {
	unison.Panel
	ui *UI
	// Label names the tree for a screen reader.
	Label string
	// Model is what the tree shows.
	Model TreeModel
	// OnChoose runs when the reader moves to a node.
	OnChoose func(path []int)
	// OnActivate runs when the reader presses Return on a node with no
	// children, or presses one twice.
	OnActivate func(path []int)
	// OnNodeMoved lets the reader put the nodes in order by hand. It runs when
	// the reader has moved a node, with the path it had and the path it is to
	// have once it is moved. What it holds goes with it. The tree moves nothing
	// itself: the model does, as TreeNodes.Moved does for nodes written out in
	// full, and the tree reads the model again afterwards, so a move that is
	// refused leaves the nodes as they were. An app that keeps its branches
	// sorted puts the node where it belongs in its new branch. The reader drags
	// the node, or presses Alt with Up or Down, or Alt and Shift with Right or
	// Left to move it into the node above it or out of the one it is in, or uses
	// the node's context menu (NodeMoveItems).
	OnNodeMoved func(from, to []int)
	// CanMove says whether a node can go into another one, such as only into a
	// folder, and is given an empty path for the top level. Without it, any node
	// can hold any other. It is not asked about the node that holds it now.
	CanMove func(node, into []int) bool

	expanded map[string]bool
	rows     []treeRow // the rows shown, top to bottom
	stale    bool      // the rows have to be worked out again
	current  string    // the key of the node the reader is on
	hovered  int
	look     focusLook  // whether the keyboard brought the focus, for a system look's ring
	jump     typeSelect // jumping to a row by typing its name
	scrollY  float32
	ease     wheelScroll
	moves    rowMoves
	way      func(m tokens.LookMotion) tokens.Motion // how the rows move to their places
	drag     *treeDrag                               // the press on a node, and the drag it becomes
	over     *treeOver                               // a drag of something else over the tree
	opening  *treeOpening                            // the closed node a drag is held over
}

type treeRow struct {
	path     []int
	key      string
	id       string // the labels on the way to it, which stay its own when the order changes
	label    string
	children int
	depth    int
}

// drawnTreeRow is a row as it is drawn, which stays what it was when the row is
// removed.
type drawnTreeRow struct {
	row  treeRow
	open bool
	st   rowState
}

// NewTree returns a tree of nodes written out in full, every node closed.
func NewTree(ui *UI, label string, nodes ...TreeNode) *Tree {
	t := &Tree{ui: ui, Label: label, Model: TreeNodes(nodes), expanded: map[string]bool{}, stale: true, hovered: -1}
	t.Self = t
	t.SetFocusable(true)
	t.ease = wheelScroll{ui: ui,
		at:     func() (x, y float32) { return 0, t.scrollY },
		travel: func() (x, y float32) { return 0, t.travel() },
		moveTo: func(_, y float32) { t.scrollTo(y) }}
	t.SetSizer(func(geom.Size) (geom.Size, geom.Size, geom.Size) {
		m := ui.Interface
		t.visible()
		h := float32(len(t.rows)) * t.rowHeight() // a dragged node keeps the room of what it holds
		return geom.NewSize(float32(m.Px(80)), t.rowHeight()), geom.NewSize(float32(m.SidebarWidth()), h),
			geom.NewSize(unison.DefaultMaxSize, unison.DefaultMaxSize)
	})
	t.DrawCallback = t.draw
	t.KeyDownCallback = t.keyDown
	t.RuneTypedCallback = func(ch rune) bool {
		if !t.jump.typing(ch) {
			return false
		}
		rows := t.visible()
		if i := t.jump.next(ch, t.index(t.current), len(rows), func(i int) string { return rows[i].label }); i >= 0 {
			t.choose(i)
			t.MarkForRedraw()
		}
		return true
	}
	t.MouseDownCallback = t.mouseDown
	t.MouseDragCallback = func(where geom.Point, _ int, _ mod.Modifiers) bool { t.dragTo(where); return true }
	t.MouseUpCallback = func(_ geom.Point, button int, _ mod.Modifiers) bool {
		if button == unison.ButtonLeft {
			t.dropNode()
		}
		return true
	}
	t.MouseMoveCallback = func(where geom.Point, _ mod.Modifiers) bool { t.hover(t.rowAt(where)); return false }
	t.MouseEnterCallback = t.MouseMoveCallback
	t.MouseExitCallback = func() bool { t.hover(-1); return false }
	t.MouseWheelCallback = func(_, delta geom.Point, _ mod.Modifiers) bool { return t.ease.wheel(delta) }
	t.GainedFocusCallback = func() {
		t.look.gained(ui)
		if t.current == "" && len(t.visible()) > 0 {
			t.current = t.visible()[0].key
		}
		t.MarkForRedraw()
	}
	t.LostFocusCallback = t.MarkForRedraw
	t.FrameChangeCallback = func() {
		if w := t.Window(); w != nil {
			ui.watchWindow(w)
		}
	}
	ui.SetContextMenu(t, func(where geom.Point) (string, []MenuItem) {
		path := t.NodeAt(where)
		if path == nil {
			return "", nil
		}
		return t.Model.Label(path), t.NodeMoveItems(path)
	})
	return t
}

func pathKey(path []int) string {
	parts := make([]string, len(path))
	for i, p := range path {
		parts[i] = strconv.Itoa(p)
	}
	return strings.Join(parts, "/")
}

func (t *Tree) rowHeight() float32 {
	if h := t.ui.lookPx(func(l tokens.LookMetrics) int { return l.TreeRow }); h > 0 {
		return h
	}
	return float32(t.ui.Interface.RowHeightSlim())
}

// Refresh works out the rows again after the model changed. The rows whose
// labels stay move to their new places, unless motion is reduced.
func (t *Tree) Refresh() {
	t.refresh(func(m tokens.LookMotion) tokens.Motion { return m.Reorder })
}

func (t *Tree) refresh(way func(m tokens.LookMotion) tokens.Motion) {
	t.stale, t.way = true, way
	t.MarkForLayoutAndRedraw()
}

// visible are the rows shown: each node whose ancestors are all open. While a
// node is dragged, it is in the place it is over, without what it holds.
func (t *Tree) visible() []treeRow {
	if t.stale && t.Model != nil {
		t.read()
		if t.lifting() {
			t.arrange()
		}
	}
	if t.lifting() {
		return t.drag.rows
	}
	return t.rows
}

// read works out the rows from the model.
func (t *Tree) read() {
	t.rows = t.rows[:0]
	var walk func(path []int, id string)
	walk = func(path []int, id string) {
		for i := range t.Model.Children(path) {
			p := append(append([]int(nil), path...), i)
			key := pathKey(p)
			n := t.Model.Children(p)
			label := t.Model.Label(p)
			own := id + "\x00" + label
			t.rows = append(t.rows, treeRow{path: p, key: key, id: own, label: label, children: n, depth: len(path)})
			if n > 0 && t.expanded[key] {
				walk(p, own)
			}
		}
	}
	walk(nil, "")
	t.stale = false
	t.keepPlace()
}

// keepPlace moves the reader to a neighbour when the node they were on is
// gone. A node after it now has its path, so this is for the last one of its
// parent: it goes to the one before, or to the parent. While the model holds
// nothing the place is kept.
func (t *Tree) keepPlace() {
	if t.current == "" || len(t.rows) == 0 {
		return
	}
	at := make(map[string]bool, len(t.rows))
	for _, r := range t.rows {
		at[r.key] = true
	}
	for key := t.current; key != ""; {
		if at[key] {
			t.current = key
			return
		}
		cut := strings.LastIndexByte(key, '/')
		i, err := strconv.Atoi(key[cut+1:])
		switch {
		case err != nil:
			return
		case i > 0:
			key = key[:cut+1] + strconv.Itoa(i-1)
		case cut >= 0:
			key = key[:cut]
		default:
			return
		}
	}
}

// SetExpanded opens or closes the node at path.
func (t *Tree) SetExpanded(path []int, open bool) {
	key := pathKey(path)
	if t.expanded[key] == open {
		return
	}
	if open {
		t.expanded[key] = true
	} else {
		delete(t.expanded, key)
		// A reader inside a node that closes is moved to the node.
		if strings.HasPrefix(t.current, key+"/") {
			t.current = key
		}
	}
	t.refresh(fold(open))
}

// IsExpanded reports whether the node at path is open.
func (t *Tree) IsExpanded(path []int) bool { return t.expanded[pathKey(path)] }

// ExpandTo opens every node shallower than depth: 1 opens the top level.
func (t *Tree) ExpandTo(depth int) {
	var walk func(path []int)
	walk = func(path []int) {
		if len(path) >= depth {
			return
		}
		for i := range t.Model.Children(path) {
			p := append(append([]int(nil), path...), i)
			if t.Model.Children(p) > 0 {
				t.expanded[pathKey(p)] = true
				walk(p)
			}
		}
	}
	walk(nil)
	t.refresh(fold(true))
}

// Current is the path of the node the reader is on, or nil.
func (t *Tree) Current() []int {
	for _, r := range t.visible() {
		if r.key == t.current {
			return r.path
		}
	}
	return nil
}

func (t *Tree) index(key string) int {
	for i, r := range t.visible() {
		if r.key == key {
			return i
		}
	}
	return -1
}

// choose moves the reader to a row, keeping it in view.
func (t *Tree) choose(i int) {
	rows := t.visible()
	if i < 0 || i >= len(rows) {
		return
	}
	if rows[i].key != t.current {
		t.current = rows[i].key
		if t.OnChoose != nil {
			t.OnChoose(rows[i].path)
		}
	}
	t.reveal(i)
	t.MarkForRedraw()
}

// reveal scrolls a row into view.
func (t *Tree) reveal(i int) {
	if i < 0 {
		return
	}
	top := float32(i) * t.rowHeight()
	view := t.ContentRect(false).Height
	switch {
	case top < t.scrollY:
		t.scrollTo(top)
	case top+t.rowHeight() > t.scrollY+view:
		t.scrollTo(top + t.rowHeight() - view)
	}
}

func (t *Tree) travel() float32 {
	return max(0, float32(len(t.visible()))*t.rowHeight()-t.ContentRect(false).Height)
}

func (t *Tree) scrollTo(y float32) {
	y = max(0, min(t.travel(), y))
	if y != t.scrollY {
		t.scrollY = y
		t.MarkForRedraw()
	}
}

func (t *Tree) rowAt(where geom.Point) int {
	r := t.ContentRect(false)
	if !where.In(r) {
		return -1
	}
	i := int((where.Y - r.Y + t.scrollY) / t.rowHeight())
	if i < 0 || i >= len(t.visible()) {
		return -1
	}
	return i
}

func (t *Tree) hover(i int) {
	if i != t.hovered {
		t.hovered = i
		t.MarkForRedraw()
	}
}

// chevron is where a row's open-and-close mark is.
func (t *Tree) chevron(i int, depth int) geom.Rect {
	m := t.ui.Interface
	r := t.ContentRect(false)
	s := float32(m.IconSizeSmall())
	y := r.Y + float32(i)*t.rowHeight() - t.scrollY
	if l, ok := t.ui.lookMetrics(); ok {
		s = float32(m.Px(l.TreeArrow))
		return geom.NewRect(r.X+float32(m.Px(l.TreeArrowStart)+depth*m.Px(l.TreeStep)), y+(t.rowHeight()-s)/2, s, s)
	}
	return geom.NewRect(r.X+float32(m.SpaceSnug()+depth*m.SpaceLoose()), y+(t.rowHeight()-s)/2, s, s)
}

// onChevron reports whether a point is on a row's open-and-close mark. In a
// system look it is on it anywhere between the row's level and its words.
func (t *Tree) onChevron(where geom.Point, i, depth int) bool {
	m := t.ui.Interface
	mark := t.chevron(i, depth)
	if l, ok := t.ui.lookMetrics(); ok {
		end := t.ContentRect(false).X + t.wordsAt(depth)
		return where.X < end && where.X >= end-float32(m.Px(l.TreeText-l.RowInsetX))
	}
	return where.In(mark.Inset(geom.NewUniformInsets(-float32(m.SpaceTight()))))
}

// wordsAt is how far in a node's words start, at a depth.
func (t *Tree) wordsAt(depth int) float32 {
	m := t.ui.Interface
	if l, ok := t.ui.lookMetrics(); ok {
		return float32(m.Px(l.TreeText) + depth*m.Px(l.TreeStep))
	}
	return float32(m.Px(24) + depth*m.SpaceLoose())
}

func (t *Tree) mouseDown(where geom.Point, button, clicks int, _ mod.Modifiers) bool {
	t.look.keyboard = false
	t.ui.FocusPressed(t.AsPanel())
	i := t.rowAt(where)
	if button != unison.ButtonLeft || i < 0 {
		return true
	}
	row := t.visible()[i]
	if row.children > 0 && t.onChevron(where, i, row.depth) {
		t.SetExpanded(row.path, !t.expanded[row.key])
		return true
	}
	t.choose(i)
	if t.OnNodeMoved != nil {
		t.press(i, where)
	}
	if clicks == 2 {
		if row.children > 0 {
			t.SetExpanded(row.path, !t.expanded[row.key])
		} else if t.OnActivate != nil {
			t.OnActivate(row.path)
		}
	}
	return true
}

func (t *Tree) keyDown(key unison.KeyCode, mods mod.Modifiers, _ bool) bool {
	if t.lifting() {
		return true // the node is in the reader's hand
	}
	rows := t.visible()
	if len(rows) == 0 {
		return false
	}
	t.look.keyboard = true
	i := t.index(t.current)
	if i < 0 {
		t.choose(0)
		return true
	}
	row := rows[i]
	if way, ok := stepOf(key, mods); ok && t.OnNodeMoved != nil {
		t.moveStep(row.path, way)
		return true
	}
	switch key {
	case unison.KeyUp:
		t.choose(max(0, i-1))
	case unison.KeyDown:
		t.choose(min(len(rows)-1, i+1))
	case unison.KeyHome:
		t.choose(0)
	case unison.KeyEnd:
		t.choose(len(rows) - 1)
	case unison.KeyRight:
		switch {
		case row.children > 0 && !t.expanded[row.key]:
			t.SetExpanded(row.path, true)
		case row.children > 0:
			t.choose(i + 1)
		}
	case unison.KeyLeft:
		switch {
		case row.children > 0 && t.expanded[row.key]:
			t.SetExpanded(row.path, false)
		case len(row.path) > 1:
			t.choose(t.index(pathKey(row.path[:len(row.path)-1])))
		}
	case unison.KeyReturn, unison.KeyNumPadEnter, unison.KeySpace:
		if row.children > 0 {
			t.SetExpanded(row.path, !t.expanded[row.key])
		} else if t.OnActivate != nil {
			t.OnActivate(row.path)
		}
	default:
		return false
	}
	t.MarkForRedraw()
	return true
}

func (t *Tree) draw(gc *unison.Canvas, _ geom.Rect) {
	ui, tk, m := t.ui, t.ui.Theme.Tokens(), t.ui.Interface
	p := painterFor(gc, ui)
	r := t.ContentRect(false)
	rows := t.visible()
	rowH := t.rowHeight()
	look, inLook := ui.systemLook()
	rowBox := func(i int) geom.Rect { return geom.NewRect(r.X, r.Y+float32(i)*rowH-t.scrollY, r.Width, rowH) }
	drawn := func(i int) drawnTreeRow {
		row := rows[i]
		st := rowState{selected: row.key == t.current, hovered: i == t.hovered, held: t.Focused()}
		if (t.lifting() || t.over != nil) && st.hovered && ui.look == LookMac {
			// The node what is dragged would go into. The Mac does not mark a
			// row under the pointer, so it is marked as a selected one in a
			// list without the keyboard.
			st.selected, st.held = true, false
		}
		return drawnTreeRow{row: row, open: t.expanded[row.key] && !(t.lifting() && i == t.drag.at), st: st}
	}
	draw := func(i int, as drawnTreeRow) {
		box := rowBox(i)
		y := box.Y
		row, st, current := as.row, as.st, as.st.selected
		mark, ink := tk.TextMuted, tk.TextSecondary
		if current {
			ink = tk.TextPrimary
		}
		if inLook {
			look.drawRow(p, look.rowGround(box), st)
			mark, ink = tk.TextPrimary, tk.TextPrimary
			if look.look == LookMac {
				mark = tk.TextSecondary
			}
			if words := look.rowWords(st); words.Shown() {
				mark, ink = look.solid(words), look.solid(words)
			}
		}
		switch {
		case inLook:
		case current:
			p.fill(box, tk.SelectionTint)
		case st.hovered:
			p.fill(box, tk.HoverTint)
		}
		if t.over != nil && st.hovered {
			// The node something else would go into is outlined, which shows
			// on the node the reader is on too.
			at := box
			if inLook {
				at = look.rowGround(box)
			}
			p.outline(at, float32(m.RadiusControl()), float32(m.FocusRingWidth()), tk.Accent)
		}
		depth := row.depth
		if row.children > 0 {
			name := "chevron-right"
			if as.open {
				name = "chevron-down"
			}
			if g, ok := icons.Glyph(name); ok {
				c := t.chevron(i, depth)
				drawGlyph(gc, ui, g, c.Width, mark, c)
			}
		}
		x, end := r.X+t.wordsAt(depth), float32(m.SpaceNear())
		if inLook {
			end = look.px(look.m.RowEnd)
		}
		l := ui.Fonts.Layout([]text.Span{{Text: row.label, Style: ui.Type(RoleBody, text.Regular, ink)}},
			text.Options{MaxWidth: max(1, r.Right()-end-x), Elide: true})
		_, h := l.Size()
		l.Draw(gc, x, y+(rowH-h)/2)
		if inLook && current && t.Focused() && t.look.keyboard {
			look.drawRowRing(p, box, look.rowGround(box), st, true)
		}
	}
	way := t.way
	if way == nil {
		way = fold(true)
	}
	v := t.view()
	v.keep = func(i int) any { return drawn(i) }
	if t.lifting() {
		v.lifted, v.at.y = t.drag.at, v.heldTop(t.heldAt())
		way = func(m tokens.LookMotion) tokens.Motion { return m.Reorder }
	}
	places := t.moves.places(ui, t.AsPanel(), v, way(ui.motion()))
	if places != nil {
		ground := groundUnder(t.AsPanel())
		ui.drawRows(gc, r, places, rowBox, func(box geom.Rect, share float32) { ui.drawUnder(gc, t.AsPanel(), box, ground, share) },
			func(p movingRow) {
				if as, gone := p.gone.(drawnTreeRow); gone {
					draw(p.row, as)
					return
				}
				if p.lifted {
					ui.drawLifted(gc, rowBox(p.row))
				}
				draw(p.row, drawn(p.row))
			})
		return
	}
	for i := int(t.scrollY / rowH); i < len(rows) && rowBox(i).Y < r.Bottom(); i++ {
		draw(i, drawn(i))
	}
}

// ProvideAccessibility describes the tree and the rows in view, each with its
// level and whether it is open, the focus on the reader's node.
func (t *Tree) ProvideAccessibility(b *unison.AccessibilityBuilder) {
	n := b.Node()
	if n.Role == role.Auto {
		n.Role = role.Tree
	}
	n.Name = t.Label
	rows := t.visible()
	n.RowCount = len(rows)
	r := t.ContentRect(false)
	rowH := t.rowHeight()
	for i, row := range rows {
		y := r.Y + float32(i)*rowH - t.scrollY
		if (y+rowH < r.Y || y > r.Bottom()) && row.key != t.current {
			continue
		}
		id := b.AddVirtualChild(row.key, func(v *accessibility.Node) {
			v.Role = role.Row
			v.Name = row.label
			v.Level = row.depth + 1
			v.RowIndex = i
			v.Bounds = geom.NewRect(r.X, y, r.Width, rowH)
			v.Selectable, v.Selected = true, row.key == t.current
			v.Focusable = true
			v.Expandable = row.children > 0
			v.Expanded = t.expanded[row.key]
			v.Actions = v.Actions.With(accessibility.Select, accessibility.Focus, accessibility.ScrollIntoView)
			if row.children > 0 {
				v.Actions = v.Actions.With(accessibility.Expand, accessibility.Collapse)
			}
		})
		if row.key == t.current {
			b.FocusChild(id)
		}
	}
}

// PerformAccessibilityAction moves to, opens or closes a node for a screen
// reader.
func (t *Tree) PerformAccessibilityAction(req accessibility.ActionRequest) bool {
	key, ok := req.Key.(string)
	if !ok {
		return false
	}
	i := t.index(key)
	if i < 0 {
		return false
	}
	row := t.visible()[i]
	switch req.Action {
	case accessibility.Select, accessibility.Focus, accessibility.ScrollIntoView:
		t.choose(i)
	case accessibility.Expand:
		t.SetExpanded(row.path, true)
	case accessibility.Collapse:
		t.SetExpanded(row.path, false)
	default:
		return false
	}
	return true
}
