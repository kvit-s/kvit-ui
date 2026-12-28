package kvitui_test

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/text"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/accessibility"
	"github.com/richardwilkes/unison/enums/mod"
	"github.com/richardwilkes/unison/enums/role"
)

// parcels is a table's model whose rows an app can put in another order.
type parcels struct{ names []string }

func (p *parcels) Rows() int { return len(p.names) }
func (p *parcels) Columns() []kvitui.TableColumn {
	return []kvitui.TableColumn{{Title: "Name", Width: 200}, {Title: "Place", Width: 100}, {Title: "Sent", Width: 100}}
}

func (p *parcels) Cell(row, column int) kvitui.CellValue {
	if column == 0 {
		return kvitui.CellValue{Text: p.names[row]}
	}
	return kvitui.CellValue{Text: "Depot"}
}

// keyedParcels is parcels that a table can tell apart.
type keyedParcels struct{ parcels }

func (p *keyedParcels) RowKey(row int) string { return p.names[row] }

// heights draws the window and returns how far down each of the words was
// drawn, the last time they were.
func (m *moving) heights(words ...string) map[string]float32 {
	m.t.Helper()
	out := map[string]float32{}
	m.Do(func() {
		text.RecordLines(func(l text.DrawnLine) {
			if slices.Contains(words, l.Words) {
				out[l.Words] = l.Where.Y
			}
		})
		m.Window.MarkForRedraw()
	})
	m.Sync()
	m.Do(func() { text.RecordLines(nil) })
	return out
}

var fourParcels = []string{"Lamp", "Chair", "Mirror", "Basket"}

func numbered(n int) []string {
	var out []string
	for i := range n {
		out = append(out, "Parcel "+strings.Repeat("i", i%7)+string(rune('A'+i%26))+string(rune('a'+i/26)))
	}
	return out
}

// Rows an app has put in another order go from where they were to their new
// places, in every look, and stand there as they would had they never moved.
func TestATablesRowsMoveToTheirNewPlaces(t *testing.T) {
	for _, look := range threeLooks {
		t.Run(look.String(), func(t *testing.T) {
			model := &keyedParcels{parcels{slices.Clone(fourParcels)}}
			var table *kvitui.Table
			m := openMovingWith(t, look, true, func(_ *moving, ui *kvitui.UI) unison.Paneler {
				table = kvitui.NewTable(ui, model)
				table.RowsOpen = true
				return kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(260), table))
			})
			before := m.heights(fourParcels...)
			m.Do(func() { slices.Reverse(model.names); table.Refresh() })
			if got := m.heights(fourParcels...); got["Lamp"] != before["Lamp"] || got["Basket"] != before["Basket"] {
				t.Errorf("as they set out the rows are at %v, want where they were, %v", got, before)
			}
			m.pass(120 * time.Millisecond)
			half := m.heights(fourParcels...)
			if y := half["Lamp"]; y <= before["Lamp"] || y >= before["Basket"] {
				t.Errorf("on its way down the first row is at %v, want between %v and %v", y, before["Lamp"], before["Basket"])
			}
			if y := half["Basket"]; y <= before["Lamp"] || y >= before["Basket"] {
				t.Errorf("on its way up the last row is at %v, want between %v and %v", y, before["Lamp"], before["Basket"])
			}
			m.pass(time.Second)
			after := m.heights(fourParcels...)
			if after["Lamp"] != before["Basket"] || after["Basket"] != before["Lamp"] {
				t.Errorf("in their places the rows are at %v, want %v turned round", after, before)
			}
			got := m.picture()
			m.Do(func() { m.UI.Theme.SetReducedMotion(true) })
			m.pass(0)
			if !alike(got, m.picture()) {
				t.Error("the rows are not drawn in their places as rows that never moved are")
			}
		})
	}
}

// What a filter leaves closes up, and what comes back fades in where it
// belongs while the others make room.
func TestATablesRowsCloseUpUnderAFilter(t *testing.T) {
	model := &keyedParcels{parcels{slices.Clone(fourParcels)}}
	var table *kvitui.Table
	m := openMovingWith(t, kvitui.LookKvit, true, func(_ *moving, ui *kvitui.UI) unison.Paneler {
		table = kvitui.NewTable(ui, model)
		return kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(260), table))
	})
	before := m.heights(fourParcels...)
	m.Do(func() { model.names = []string{"Lamp", "Basket"}; table.Reset() })
	if got := m.heights(fourParcels...); got["Chair"] != before["Chair"] || got["Basket"] != before["Basket"] {
		t.Errorf("as the filter comes on the rows are at %v, want those it removes still at %v", got, before)
	}
	full := m.picture()
	m.pass(80 * time.Millisecond)
	if got := m.heights("Chair", "Basket"); got["Chair"] == 0 || got["Basket"] != before["Basket"] || alike(full, m.picture()) {
		t.Errorf("after 80 ms the rows are at %v, want the removed ones fading and the others where they were", got)
	}
	m.pass(110 * time.Millisecond)
	if _, there := m.heights("Chair")["Chair"]; there {
		t.Error("a removed row is drawn after it has faded")
	}
	if y := m.heights("Basket")["Basket"]; y <= before["Chair"] || y >= before["Basket"] {
		t.Errorf("the last row is at %v, want on its way from %v to %v", y, before["Basket"], before["Chair"])
	}
	m.pass(time.Second)
	m.heights()
	m.Do(func() { model.names = slices.Clone(fourParcels); table.Reset() })
	first := m.picture()
	m.pass(time.Second)
	if alike(first, m.picture()) {
		t.Error("the rows that came back are there in full at once")
	}
	if got := m.heights(fourParcels...); got["Basket"] != before["Basket"] || got["Chair"] != before["Chair"] {
		t.Errorf("with the filter off the rows are at %v, want %v", got, before)
	}
}

// A table that cannot tell its rows apart, and every table with motion
// reduced, shows them in their new places at once.
func TestATablesRowsChangeAtOnce(t *testing.T) {
	plain, keyed := &parcels{slices.Clone(fourParcels)}, &keyedParcels{parcels{slices.Clone(fourParcels)}}
	for _, c := range []struct {
		name   string
		model  kvitui.TableModel
		motion bool
		turn   func()
	}{
		{"no keys", plain, true, func() { slices.Reverse(plain.names) }},
		{"reduced motion", keyed, false, func() { slices.Reverse(keyed.names) }},
	} {
		t.Run(c.name, func(t *testing.T) {
			var table *kvitui.Table
			m := openMovingWith(t, kvitui.LookKvit, c.motion, func(_ *moving, ui *kvitui.UI) unison.Paneler {
				table = kvitui.NewTable(ui, c.model)
				return kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(260), table))
			})
			before := m.heights(fourParcels...)
			m.Do(func() { c.turn(); table.Refresh() })
			if got := m.heights(fourParcels...); got["Lamp"] != before["Basket"] {
				t.Errorf("the first row is at %v, want %v at once", got["Lamp"], before["Basket"])
			}
		})
	}
}

// Scrolling moves the rows with the view and sets none of them on its way, and
// a long table asks for the keys of few rows.
func TestScrollingATableSetsNoRowMoving(t *testing.T) {
	model := &countedKeys{keyedParcels{parcels{numbered(600)}}, 0}
	var table *kvitui.Table
	m := openMovingWith(t, kvitui.LookKvit, true, func(_ *moving, ui *kvitui.UI) unison.Paneler {
		table = kvitui.NewTable(ui, model)
		return kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(260), table))
	})
	for _, y := range []float32{40, 300, 9000, 0} {
		m.Do(func() { model.asked = 0; table.ScrollTo(0, y) })
		first := m.picture()
		m.Do(func() {
			if model.asked == 0 || model.asked > 120 {
				t.Errorf("scrolled to %v the table asked for %d keys", y, model.asked)
			}
		})
		m.pass(150 * time.Millisecond)
		if !alike(first, m.picture()) {
			t.Errorf("scrolled to %v the rows are still on their way", y)
		}
	}
}

type countedKeys struct {
	keyedParcels
	asked int
}

func (c *countedKeys) RowKey(row int) string { c.asked++; return c.keyedParcels.RowKey(row) }

// The rows under a node of a tree make room for what it holds, and close up
// when it closes. When the app changes the order they go to their new places.
func TestATreesRowsMoveToTheirNewPlaces(t *testing.T) {
	model := kvitui.TreeNodes{{Label: "Rooms", Children: []kvitui.TreeNode{{Label: "Hall"}, {Label: "Kitchen"}}}, {Label: "Garden"}}
	var tree *kvitui.Tree
	m := openMovingWith(t, kvitui.LookKvit, true, func(_ *moving, ui *kvitui.UI) unison.Paneler {
		tree = kvitui.NewTree(ui, "Places", model...)
		return kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(200), tree))
	})
	at := func() float32 { return m.heights("Garden")["Garden"] }
	travels := func(what string, wait time.Duration, change func()) {
		t.Helper()
		from := at()
		m.Do(change)
		if y := at(); y != from {
			t.Errorf("%s: the row sets out from %v, want %v", what, y, from)
		}
		m.pass(wait)
		half := at()
		m.pass(time.Second)
		if to := at(); to == from || half <= min(from, to) || half >= max(from, to) {
			t.Errorf("%s: the row is at %v on its way from %v to %v", what, half, from, to)
		}
	}
	travels("opening", 50*time.Millisecond, func() { tree.SetExpanded([]int{0}, true) })
	travels("closing", 120*time.Millisecond, func() { tree.SetExpanded([]int{0}, false) })
	travels("another order", 100*time.Millisecond, func() {
		tree.Model = kvitui.TreeNodes{model[1], model[0]}
		tree.Refresh()
	})
}

func options(names ...string) []kvitui.Option {
	var out []kvitui.Option
	for _, n := range names {
		out = append(out, kvitui.Option{Value: n, Label: n})
	}
	return out
}

func named(o []kvitui.Option) string {
	var out []string
	for _, x := range o {
		out = append(out, x.Label)
	}
	return strings.Join(out, " ")
}

// twoLists is a DualList in a window whose clock the test turns, and how often
// it said that it changed.
type twoLists struct {
	*moving
	list    *kvitui.DualList
	changes int
}

func openTwoLists(t *testing.T, look kvitui.Look, motion bool, chosen ...string) *twoLists {
	t.Helper()
	d := &twoLists{}
	d.moving = openMovingWith(t, look, motion, func(_ *moving, ui *kvitui.UI) unison.Paneler {
		d.list = kvitui.NewDualList(ui, options("Payee"), options(chosen...))
		d.list.OnChange = func(_, _ []kvitui.Option) { d.changes++ }
		return kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(220), d.list))
	})
	return d
}

// on is a point on a chosen item, in the window.
func (d *twoLists) on(name string) geom.Point {
	d.t.Helper()
	for _, n := range d.Screen.AccessibilityTree(d.Window.Window).Nodes {
		if n.Name == name {
			return n.Bounds.Center()
		}
	}
	d.t.Fatalf("nothing is named %q", name)
	return geom.Point{}
}

func (d *twoLists) chosen() (order string, changes int) {
	d.Do(func() { order, changes = named(d.list.Chosen), d.changes })
	return order, changes
}

func TestAChosenItemIsDraggedToItsPlace(t *testing.T) {
	names := []string{"Date", "Amount", "Balance", "Note"}
	for _, look := range threeLooks {
		for _, motion := range []bool{true, false} {
			t.Run(look.String()+map[bool]string{true: "", false: " still"}[motion], func(t *testing.T) {
				d := openTwoLists(t, look, motion, names...)
				before := d.heights(names...)
				from, to := d.on("Date"), d.on("Balance")
				d.Screen.MouseDown(from, unison.ButtonLeft, mod.None)
				d.Screen.MouseMove(from.Add(geom.NewPoint(0, 3)), mod.None)
				if got := d.heights("Date"); got["Date"] != before["Date"] {
					t.Error("the item is lifted before the pointer has moved far enough")
				}
				d.Screen.MouseMove(to.Add(geom.NewPoint(0, -4)), mod.None)
				got := d.heights(names...)
				if off := got["Date"] - before["Balance"]; math.Abs(float64(off+4)) > 1 {
					t.Errorf("the item is %v from the place under the pointer, want 4 above it", off)
				}
				d.pass(time.Second)
				if got = d.heights(names...); got["Amount"] != before["Date"] || got["Balance"] != before["Amount"] {
					t.Errorf("the others are at %v, want one place up from %v", got, before)
				}
				if order, changes := d.chosen(); order != "Date Amount Balance Note" || changes != 0 {
					t.Errorf("before it is let go the app has %q, told %d times", order, changes)
				}
				d.Screen.MouseUp(to.Add(geom.NewPoint(0, -4)), unison.ButtonLeft, mod.None)
				d.pass(time.Second)
				if order, changes := d.chosen(); order != "Amount Balance Date Note" || changes != 1 {
					t.Errorf("let go, the app has %q, told %d times", order, changes)
				}
				if got = d.heights(names...); got["Date"] != before["Balance"] {
					t.Errorf("let go, the item is at %v, want %v", got["Date"], before["Balance"])
				}
			})
		}
	}
}

// Escape puts a lifted item back, a press alone moves nothing, and an item let
// go where it was tells the app nothing.
func TestADragThatChangesNothing(t *testing.T) {
	d := openTwoLists(t, kvitui.LookKvit, true, "Date", "Amount", "Balance")
	from, to := d.on("Date"), d.on("Balance")
	want := func(what string) {
		t.Helper()
		d.pass(time.Second)
		if order, changes := d.chosen(); order != "Date Amount Balance" || changes != 0 {
			t.Errorf("%s: the app has %q, told %d times", what, order, changes)
		}
		if a, b := d.heights("Date")["Date"], d.heights("Amount")["Amount"]; a >= b {
			t.Errorf("%s: the first item is drawn at %v, under the second at %v", what, a, b)
		}
	}
	d.Screen.Click(from)
	want("a press")
	d.Screen.MouseDown(from, unison.ButtonLeft, mod.None)
	d.Screen.MouseMove(to, mod.None)
	d.Screen.KeyPress(unison.KeyEscape, mod.None)
	d.Screen.MouseMove(to.Add(geom.NewPoint(0, 2)), mod.None)
	d.Screen.MouseUp(to, unison.ButtonLeft, mod.None)
	want("Escape")
	d.Screen.MouseDown(from, unison.ButtonLeft, mod.None)
	d.Screen.MouseMove(to, mod.None)
	d.Screen.MouseMove(from, mod.None)
	d.Screen.MouseUp(from, unison.ButtonLeft, mod.None)
	want("there and back")
}

// Held at the bottom of a list longer than its view, an item goes on to the
// end of the list.
func TestALiftedItemScrollsTheList(t *testing.T) {
	names := numbered(30)
	d := openTwoLists(t, kvitui.LookKvit, false, names...)
	from := d.on(names[0])
	d.Screen.MouseDown(from, unison.ButtonLeft, mod.None)
	d.Screen.MouseMove(from.Add(geom.NewPoint(0, 400)), mod.None)
	last := func() bool {
		n := focusedNode(d.Screen, d.Window)
		return n != nil && n.Name == names[0] && n.RowIndex == len(names)-1
	}
	d.Do(func() { d.list.Children()[2].Children()[1].RequestFocus() })
	d.WaitFor("the item to reach the end", last)
	d.Screen.MouseUp(from.Add(geom.NewPoint(0, 400)), unison.ButtonLeft, mod.None)
	if order, changes := d.chosen(); !strings.HasSuffix(order, " "+names[0]) || changes != 1 {
		t.Errorf("the item is not the last: %q, told %d times", order, changes)
	}
}

// The buttons and a screen reader still order and move the items, and what
// they do is drawn on its way too.
func TestAButtonMovesAChosenItemOnItsWay(t *testing.T) {
	d := openTwoLists(t, kvitui.LookKvit, true, "Date", "Amount")
	before := d.heights("Date", "Amount")
	d.Screen.Click(d.on("Date"))
	d.Screen.PerformAccessibilityAction(accessibility.ActionRequest{Node: d.node("Move down"), Action: accessibility.Press})
	d.heights()
	d.pass(120 * time.Millisecond)
	if y := d.heights("Date")["Date"]; y <= before["Date"] || y >= before["Amount"] {
		t.Errorf("the item is at %v, want between %v and %v", y, before["Date"], before["Amount"])
	}
	d.pass(time.Second)
	if order, _ := d.chosen(); order != "Amount Date" {
		t.Errorf("the button left %q", order)
	}
}

func (d *twoLists) node(name string) accessibility.NodeID {
	for id, n := range d.Screen.AccessibilityTree(d.Window.Window).Nodes {
		if n.Name == name {
			return id
		}
	}
	return 0
}

// Every look moves rows, in a time a reader can follow and need not wait for.
func TestEveryLookMovesRows(t *testing.T) {
	for name, m := range map[string]tokens.LookMotion{"Kvit": tokens.KvitMotion(), "Windows": tokens.WindowsMotion(), "Mac": tokens.MacMotion()} {
		for way, long := range map[string]time.Duration{"Reorder": m.Reorder.End(), "Unfold": m.Unfold.End(), "Fold": m.Fold.End()} {
			if long < 100*time.Millisecond || long > 400*time.Millisecond {
				t.Errorf("%s of the %s look takes %v", way, name, long)
			}
		}
	}
}

// What a closed node held fades where it was, in every look.
func TestWhatAClosedNodeHeldFades(t *testing.T) {
	for _, look := range threeLooks {
		t.Run(look.String(), func(t *testing.T) {
			var tree *kvitui.Tree
			m := openMovingWith(t, look, true, func(_ *moving, ui *kvitui.UI) unison.Paneler {
				tree = kvitui.NewTree(ui, "Places", kvitui.TreeNode{Label: "Rooms", Children: []kvitui.TreeNode{{Label: "Hall"}, {Label: "Kitchen"}}})
				tree.SetExpanded([]int{0}, true)
				return kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(200), tree))
			})
			before := m.heights("Hall")["Hall"]
			m.Do(func() { tree.SetExpanded([]int{0}, false) })
			if y := m.heights("Hall")["Hall"]; y != before {
				t.Errorf("as the node closes its first child is at %v, want %v", y, before)
			}
			m.pass(time.Second)
			if _, there := m.heights("Hall")["Hall"]; there {
				t.Error("the child of a closed node is still drawn")
			}
		})
	}
}

// movable is a table whose model an app puts in the order the reader asks for.
type movable struct {
	*moving
	table *kvitui.Table
	names *[]string
	moves []string
	opens int
}

func openMovable(t *testing.T, look kvitui.Look, motion, keyed bool, names ...string) *movable {
	t.Helper()
	d := &movable{}
	d.moving = openMovingWith(t, look, motion, func(_ *moving, ui *kvitui.UI) unison.Paneler {
		var model kvitui.TableModel
		if keyed {
			m := &keyedParcels{parcels{slices.Clone(names)}}
			model, d.names = m, &m.names
		} else {
			m := &parcels{slices.Clone(names)}
			model, d.names = m, &m.names
		}
		d.table = kvitui.NewTable(ui, model)
		d.table.RowsOpen = true
		d.table.OnRowPressed = func(int) { d.opens++ }
		d.table.OnRowsMoved = func(rows []int, to int) {
			d.moves = append(d.moves, fmt.Sprint(rows, " to ", to))
			*d.names = kvitui.MovedRows(*d.names, rows, to)
		}
		return kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(260), d.table))
	})
	return d
}

func (d *movable) on(row int) geom.Point {
	d.t.Helper()
	for _, n := range d.Screen.AccessibilityTree(d.Window.Window).Nodes {
		if n.Role == role.Row && n.RowIndex == row {
			return geom.NewPoint(n.Bounds.X+60, n.Bounds.CenterY())
		}
	}
	d.t.Fatalf("no row %d", row)
	return geom.Point{}
}

// state is the rows in order, the moves asked for, the selected rows and the
// keyboard's.
func (d *movable) state() (s string) {
	d.Do(func() { s = fmt.Sprint(*d.names, d.moves, d.table.SelectedRows(), d.table.CurrentRow()) })
	return s
}

func TestATableRowIsDraggedToItsPlace(t *testing.T) {
	for _, look := range threeLooks {
		for _, c := range []struct {
			name          string
			motion, keyed bool
		}{{"moving", true, true}, {"no keys", true, false}, {"reduced motion", false, true}} {
			t.Run(look.String()+" "+c.name, func(t *testing.T) {
				d := openMovable(t, look, c.motion, c.keyed, fourParcels...)
				before := d.heights(fourParcels...)
				from, to := d.on(0), d.on(2)
				d.Screen.MouseDown(from, unison.ButtonLeft, mod.None)
				d.Screen.MouseMove(to.Add(geom.NewPoint(0, -4)), mod.None)
				got := d.heights(fourParcels...)
				if off := got["Lamp"] - before["Mirror"]; math.Abs(float64(off+4)) > 1 {
					t.Errorf("the row is %v from the place under the pointer, want 4 above it", off)
				}
				d.pass(time.Second)
				if got = d.heights(fourParcels...); got["Chair"] != before["Lamp"] || got["Mirror"] != before["Chair"] || got["Basket"] != before["Basket"] {
					t.Errorf("the others are at %v, want them to make room, from %v", got, before)
				}
				if s := d.state(); s != "[Lamp Chair Mirror Basket] [] [0] 0" {
					t.Errorf("before it is let go: %s", s)
				}
				d.Screen.MouseUp(to.Add(geom.NewPoint(0, -4)), unison.ButtonLeft, mod.None)
				d.pass(time.Second)
				if s := d.state(); s != "[Chair Mirror Lamp Basket] [[0] to 2] [2] 2" || d.opens != 0 {
					t.Errorf("let go: %s, opened %d times", s, d.opens)
				}
				if got = d.heights(fourParcels...); got["Lamp"] != before["Mirror"] || got["Chair"] != before["Lamp"] {
					t.Errorf("let go, the rows are at %v, from %v", got, before)
				}
				// Nothing is marked where the drag began: the picture is the one
				// after the pointer has moved again.
				still := d.picture()
				d.Screen.MouseMove(to.Add(geom.NewPoint(1, -4)), mod.None)
				d.pass(time.Second)
				if !alike(still, d.picture()) {
					t.Error("let go, the row under the pointer is marked only once it moves")
				}
			})
		}
	}
}

func TestATableRowIsMovedWithoutThePointer(t *testing.T) {
	d := openMovable(t, kvitui.LookKvit, false, true, fourParcels...)
	d.Do(func() { d.table.FocusRow(1) })
	d.Screen.KeyPress(unison.KeyDown, mod.Option)
	if s := d.state(); s != "[Lamp Mirror Chair Basket] [[1] to 2] [] 2" {
		t.Errorf("Alt+Down: %s", s)
	}
	d.Screen.KeyPress(unison.KeyUp, mod.Option)
	d.Screen.KeyPress(unison.KeyUp, mod.Option)
	d.Screen.KeyPress(unison.KeyUp, mod.Option)
	if s := d.state(); s != "[Chair Lamp Mirror Basket] [[1] to 2 [2] to 1 [1] to 0] [] 0" {
		t.Errorf("Alt+Up past the top: %s", s)
	}
	// The row's menu, from the keyboard and under the pointer.
	d.Screen.KeyPress(unison.KeyMenu, mod.None)
	d.Do(func() {
		if n := len(d.Window.Popups()); n != 1 {
			t.Fatalf("the Menu key opened %d menus", n)
		}
	})
	d.Screen.KeyPress(unison.KeyEscape, mod.None)
	d.Screen.ClickWith(d.on(3), unison.ButtonRight, mod.None)
	d.Screen.KeyPress(unison.KeyDown, mod.None)
	d.Screen.KeyPress(unison.KeyReturn, mod.None)
	if s := d.state(); !strings.HasPrefix(s, "[Chair Lamp Basket Mirror]") {
		t.Errorf("Move up in the menu of the last row: %s", s)
	}
}

// Dragging one of several selected rows gathers them all under it, and they
// stand together where it is let go. Escape puts them back, and a press that
// does not become a drag selects the one row.
func TestSeveralTableRowsAreDraggedTogether(t *testing.T) {
	const still = "[Lamp Chair Mirror Basket Desk Stool] [] "
	for _, look := range threeLooks {
		for _, c := range []struct {
			name          string
			motion, keyed bool
		}{{"moving", true, true}, {"no keys", true, false}, {"reduced motion", false, true}} {
			t.Run(look.String()+" "+c.name, func(t *testing.T) {
				d := openMovable(t, look, c.motion, c.keyed, "Lamp", "Chair", "Mirror", "Basket", "Desk", "Stool")
				before := d.heights("Lamp", "Chair", "Mirror", "Basket", "Desk", "Stool")
				toggle := mod.Control
				if look == kvitui.LookMac {
					toggle = mod.Command
				}
				choose := func() {
					d.Screen.Click(d.on(0))
					d.Screen.ClickWith(d.on(2), unison.ButtonLeft, toggle)
				}
				choose()
				from, to := d.on(2), d.on(3)
				d.Screen.MouseDown(from, unison.ButtonLeft, mod.None)
				if s := d.state(); s != still+"[0 2] 2" {
					t.Fatalf("pressed: %s", s)
				}
				d.Screen.MouseMove(to, mod.None)
				d.pass(time.Second)
				// Lamp is with Mirror, so Mirror is the third of five now.
				got := d.heights("Lamp", "Chair", "Mirror", "Basket", "Desk", "Stool")
				if _, there := got["Lamp"]; there || got["Chair"] != before["Lamp"] || got["Basket"] != before["Chair"] ||
					got["Desk"] != before["Mirror"] || got["Mirror"] != before["Basket"] || got["Stool"] != before["Desk"] {
					t.Errorf("dragged, the rows are at %v, from %v", got, before)
				}
				if n := d.heights("2"); len(n) != 1 {
					t.Error("the dragged row does not say how many go with it")
				}
				d.Screen.KeyPress(unison.KeyEscape, mod.None)
				d.Screen.MouseUp(to, unison.ButtonLeft, mod.None)
				d.pass(time.Second)
				if s, got := d.state(), d.heights("Lamp", "Stool"); s != still+"[0 2] 2" || got["Lamp"] != before["Lamp"] || got["Stool"] != before["Stool"] {
					t.Errorf("Escape: %s, at %v", s, got)
				}
				d.Screen.MouseDown(from, unison.ButtonLeft, mod.None)
				d.Screen.MouseMove(to, mod.None)
				d.Screen.MouseUp(to, unison.ButtonLeft, mod.None)
				d.pass(time.Second)
				if s := d.state(); s != "[Chair Basket Desk Lamp Mirror Stool] [[0 2] to 3] [3 4] 4" {
					t.Errorf("let go: %s", s)
				}
				if got := d.heights("Lamp", "Mirror"); got["Lamp"] != before["Basket"] || got["Mirror"] != before["Desk"] {
					t.Errorf("let go, the rows are at %v, from %v", got, before)
				}
				d.Screen.Click(d.on(3))
				if s := d.state(); !strings.HasSuffix(s, " [3] 3") {
					t.Errorf("a press on one of them: %s", s)
				}
			})
		}
	}
}

// Alt and an arrow key gather the selected rows and then move them a place at a
// time, up to the end.
func TestSeveralTableRowsMoveWithoutThePointer(t *testing.T) {
	d := openMovable(t, kvitui.LookKvit, false, true, "Lamp", "Chair", "Mirror", "Basket", "Desk")
	d.Screen.Click(d.on(1))
	d.Screen.ClickWith(d.on(3), unison.ButtonLeft, mod.Control)
	for _, want := range []string{
		"[Lamp Mirror Desk Chair Basket] [[1 3] to 3] [3 4] 4",
		"[Lamp Mirror Desk Chair Basket] [[1 3] to 3] [3 4] 4",
	} {
		d.Screen.KeyPress(unison.KeyDown, mod.Option)
		if s := d.state(); s != want {
			t.Errorf("Alt+Down: %s, want %s", s, want)
		}
	}
	d.Screen.KeyPress(unison.KeyUp, mod.Option)
	if s := d.state(); s != "[Lamp Mirror Chair Basket Desk] [[1 3] to 3 [3 4] to 2] [2 3] 3" {
		t.Errorf("Alt+Up: %s", s)
	}
}

// A long table that is scrolled keeps the pressed row under the pointer while
// the selected rows above it are gathered.
func TestRowsGatheredFromAboveTheView(t *testing.T) {
	d := openMovable(t, kvitui.LookKvit, false, true, numbered(200)...)
	d.Screen.Click(d.on(0))
	d.Screen.ClickWith(d.on(5), unison.ButtonLeft, mod.Shift)
	rowH := d.on(1).Y - d.on(0).Y
	var was float32
	d.Do(func() {
		d.table.ScrollTo(0, 95*rowH)
		_, was = d.table.Position()
	})
	d.Sync()
	d.Screen.ClickWith(d.on(98), unison.ButtonLeft, mod.Control)
	from, name := d.on(98), (*d.names)[98]
	at := d.heights(name)[name]
	d.Screen.MouseDown(from, unison.ButtonLeft, mod.None)
	d.Screen.MouseMove(from.Add(geom.NewPoint(10, 0)), mod.None)
	if got := d.heights(name)[name]; got != at {
		t.Errorf("the pressed row went from %v to %v", at, got)
	}
	d.Screen.KeyPress(unison.KeyEscape, mod.None)
	d.Screen.MouseUp(from, unison.ButtonLeft, mod.None)
	defer func() {
		// Let go, the pressed row is in view though it is the last of them.
		d.Screen.MouseDown(from, unison.ButtonLeft, mod.None)
		d.Screen.MouseMove(from.Add(geom.NewPoint(0, 2*rowH)), mod.None)
		d.Screen.MouseUp(from.Add(geom.NewPoint(0, 2*rowH)), unison.ButtonLeft, mod.None)
		if _, there := d.heights(name)[name]; !there {
			t.Error("the row that was dragged is out of view")
		}
	}()
	d.Do(func() {
		if _, y := d.table.Position(); y != was {
			t.Errorf("Escape leaves the table scrolled to %v, want %v", y, was)
		}
	})
	if got := d.heights(name)[name]; got != at {
		t.Errorf("after Escape the row is at %v, want %v", got, at)
	}
}

// Rows in an order a column gives cannot be moved, nor can those of a table
// that takes no moves, where a drag selects as it always has. A move the app
// refuses, Escape, a press, and a model that changes during the drag leave the
// rows as they are.
func TestATableRowThatDoesNotMove(t *testing.T) {
	const still = "[Lamp Chair Mirror Basket] "
	drag := func(d *movable, during func()) {
		from, to := d.on(0), d.on(2)
		d.Screen.MouseDown(from, unison.ButtonLeft, mod.None)
		d.Screen.MouseMove(to, mod.None)
		if during != nil {
			during()
		}
		d.Screen.MouseUp(to, unison.ButtonLeft, mod.None)
		d.pass(time.Second)
	}
	for _, c := range []struct {
		name   string
		set    func(d *movable)
		during func(d *movable)
		want   string
	}{
		{"sorted", func(d *movable) { d.table.SortColumn = 0 }, nil, still + "[] [0 1 2] 2"},
		{"no moves taken", func(d *movable) { d.table.OnRowsMoved = nil }, nil, still + "[] [0 1 2] 2"},
		{"refused", func(d *movable) { d.table.OnRowsMoved = func([]int, int) {} }, nil, still + "[] [0] 0"},
		{"Escape", nil, func(d *movable) { d.Screen.KeyPress(unison.KeyEscape, mod.None) }, still + "[] [0] 0"},
		{"changed", nil, func(d *movable) {
			d.Do(func() { *d.names = []string{"Chair", "Basket"}; d.table.Refresh() })
		}, "[Chair Basket] [] [0] 0"},
	} {
		t.Run(c.name, func(t *testing.T) {
			d := openMovable(t, kvitui.LookKvit, true, true, fourParcels...)
			if c.set != nil {
				d.Do(func() { c.set(d) })
			}
			var during func()
			if c.during != nil {
				during = func() { c.during(d) }
			}
			drag(d, during)
			if got := d.state(); got != c.want {
				t.Errorf("got %s, want %s", got, c.want)
			}
		})
	}
	d := openMovable(t, kvitui.LookKvit, true, true, fourParcels...)
	d.Screen.Click(d.on(1))
	if got := d.state(); got != still+"[] [1] 1" || d.opens != 1 {
		t.Errorf("a press: %s, opened %d times", got, d.opens)
	}
}

// An item goes from either list to a place among the chosen ones, and back to
// the end of the available ones, drawn over both lists on its way.
func TestAnItemIsDraggedBetweenTheLists(t *testing.T) {
	for _, look := range threeLooks {
		t.Run(look.String(), func(t *testing.T) {
			d := openTwoLists(t, look, true, "Date", "Amount", "Balance")
			both := func(want string, changes int) {
				t.Helper()
				d.pass(time.Second)
				var got string
				d.Do(func() { got = named(d.list.Available) + " | " + named(d.list.Chosen) })
				if got != want || d.changes != changes {
					t.Errorf("the lists are %q, told %d times, want %q and %d", got, d.changes, want, changes)
				}
			}
			before := d.heights("Payee", "Date", "Amount", "Balance")
			from, to := d.on("Payee"), d.on("Amount")
			d.Screen.MouseDown(from, unison.ButtonLeft, mod.None)
			both("Payee | Date Amount Balance", 0)
			d.Screen.MouseMove(to, mod.None)
			d.pass(time.Second)
			if got := d.heights("Payee", "Date", "Amount"); got["Payee"] != before["Amount"] || got["Date"] != before["Date"] || got["Amount"] != before["Balance"] {
				t.Errorf("over the second place the items are at %v, from %v", got, before)
			}
			both("Payee | Date Amount Balance", 0)
			d.Screen.KeyPress(unison.KeyEscape, mod.None)
			d.Screen.MouseUp(to, unison.ButtonLeft, mod.None)
			both("Payee | Date Amount Balance", 0)
			d.Screen.MouseDown(from, unison.ButtonLeft, mod.None)
			d.Screen.MouseMove(to, mod.None)
			d.Screen.MouseUp(to, unison.ButtonLeft, mod.None)
			both(" | Date Payee Amount Balance", 1)
			still := d.picture()
			d.Screen.MouseMove(to.Add(geom.NewPoint(1, 0)), mod.None)
			d.pass(time.Second)
			if !alike(still, d.picture()) {
				t.Error("let go, the item under the pointer is marked only once it moves")
			}
			back := d.on("Balance")
			d.Screen.MouseDown(back, unison.ButtonLeft, mod.None)
			d.Screen.MouseMove(from, mod.None)
			d.Screen.MouseUp(from, unison.ButtonLeft, mod.None)
			both("Balance | Date Payee Amount", 2)
			// A press alone still moves an available item to the end.
			d.Screen.Click(d.on("Balance"))
			both(" | Date Payee Amount Balance", 3)
		})
	}
}

func TestAltAndAnArrowMoveAChosenItem(t *testing.T) {
	d := openTwoLists(t, kvitui.LookKvit, false, "Date", "Amount", "Balance")
	d.Screen.Click(d.on("Date"))
	d.Screen.KeyPress(unison.KeyDown, mod.Option)
	d.Screen.KeyPress(unison.KeyDown, mod.Option)
	d.Screen.KeyPress(unison.KeyDown, mod.Option)
	if order, changes := d.chosen(); order != "Amount Balance Date" || changes != 2 {
		t.Errorf("Alt+Down three times left %q, told %d times", order, changes)
	}
}

// movableTree is a tree whose nodes an app moves as the reader asks.
type movableTree struct {
	*moving
	tree  *kvitui.Tree
	moves []string
}

func openMovableTree(t *testing.T, look kvitui.Look, motion bool) *movableTree {
	t.Helper()
	d := &movableTree{}
	leaf := func(names ...string) (out []kvitui.TreeNode) {
		for _, n := range names {
			out = append(out, kvitui.TreeNode{Label: n})
		}
		return out
	}
	d.moving = openMovingWith(t, look, motion, func(_ *moving, ui *kvitui.UI) unison.Paneler {
		d.tree = kvitui.NewTree(ui, "Places",
			kvitui.TreeNode{Label: "Rooms", Children: leaf("Hall", "Kitchen")},
			kvitui.TreeNode{Label: "Garden", Children: leaf("Shed", "Pond")},
			kvitui.TreeNode{Label: "Cellar"})
		d.tree.SetExpanded([]int{0}, true)
		d.tree.OnNodeMoved = func(from, to []int) {
			d.moves = append(d.moves, fmt.Sprint(from, " to ", to))
			d.tree.Model = d.tree.Model.(kvitui.TreeNodes).Moved(from, to)
		}
		return kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(300), d.tree))
	})
	return d
}

func (d *movableTree) on(name string) geom.Point {
	d.t.Helper()
	for _, n := range d.Screen.AccessibilityTree(d.Window.Window).Nodes {
		if n.Role == role.Row && n.Name == name {
			return geom.NewPoint(n.Bounds.X+80, n.Bounds.CenterY())
		}
	}
	d.t.Fatalf("no node %q", name)
	return geom.Point{}
}

// outline is the nodes as written, with those shown closed marked, and where
// the reader is.
func (d *movableTree) outline() string {
	var out []string
	d.Do(func() {
		var walk func(path []int)
		walk = func(path []int) {
			for i := range d.tree.Model.Children(path) {
				p := append(slices.Clone(path), i)
				mark := ""
				if d.tree.Model.Children(p) > 0 && !d.tree.IsExpanded(p) {
					mark = "+"
				}
				out = append(out, strings.Repeat(">", len(path))+d.tree.Model.Label(p)+mark)
				walk(p)
			}
		}
		walk(nil)
		if at := d.tree.Current(); at != nil {
			out = append(out, "| "+d.tree.Model.Label(at))
		}
	})
	return strings.Join(out, " ")
}

func (d *movableTree) drag(from, to geom.Point, during func()) {
	d.Screen.MouseDown(from, unison.ButtonLeft, mod.None)
	d.Screen.MouseMove(to, mod.None)
	if during != nil {
		d.pass(100 * time.Millisecond)
		during()
	}
	d.Screen.MouseUp(to, unison.ButtonLeft, mod.None)
	d.pass(time.Second)
}

// A node goes between the rows it is over, as deep as the pointer has gone to
// the right or the left, with what it holds.
func TestATreeNodeIsDragged(t *testing.T) {
	for _, look := range threeLooks {
		for _, motion := range []bool{true, false} {
			for _, c := range []struct {
				name, node, over string
				right, down      float32
				want             string
			}{
				{"among those beside it", "Hall", "Kitchen", 0, 0, ">Kitchen >Hall Garden+ >Shed >Pond Cellar | Hall [[0 0] to [0 1]]"},
				{"out of its branch", "Hall", "Kitchen", -60, 0, ">Kitchen Hall Garden+ >Shed >Pond Cellar | Hall [[0 0] to [1]]"},
				{"into an open branch", "Cellar", "Kitchen", 0, 0, ">Hall >Cellar >Kitchen Garden+ >Shed >Pond | Cellar [[2] to [0 1]]"},
				{"into a closed one", "Cellar", "Cellar", 40, 0, ">Hall >Kitchen Garden >Cellar >Shed >Pond | Cellar [[2] to [1 0]]"},
				{"into a node that holds nothing", "Kitchen", "Kitchen", 40, 0, ">Hall >>Kitchen Garden+ >Shed >Pond Cellar | Kitchen [[0 1] to [0 0 0]]"},
				{"with what it holds", "Rooms", "Cellar", 0, 60, "Garden+ >Shed >Pond Cellar Rooms >Hall >Kitchen | Rooms [[0] to [2]]"},
				{"to where it was", "Hall", "Hall", 10, 0, ">Hall >Kitchen Garden+ >Shed >Pond Cellar | Hall []"},
			} {
				t.Run(fmt.Sprint(look, " ", c.name, " ", motion), func(t *testing.T) {
					d := openMovableTree(t, look, motion)
					before, _, _ := strings.Cut(d.outline(), "|")
					from, to := d.on(c.node), d.on(c.over).Add(geom.NewPoint(c.right, c.down))
					d.drag(from, to, func() {
						if got := d.outline(); !strings.HasPrefix(got, before) || len(d.moves) > 0 {
							t.Errorf("before it is let go: %s, told %v", got, d.moves)
						}
					})
					want := c.want
					if !strings.HasPrefix(want, "Garden") {
						want = "Rooms " + want
					}
					if got := d.outline() + " " + fmt.Sprint(d.moves); got != want {
						t.Errorf("got  %s\nwant %s", got, want)
					}
				})
			}
		}
	}
}

// Escape, a move the app does not take, a place it does not allow and nodes
// that change during the drag leave the nodes as the app has them.
func TestATreeNodeThatIsNotMovedAsAsked(t *testing.T) {
	const still = "Rooms >Hall >Kitchen Garden+ >Shed >Pond Cellar | "
	d := openMovableTree(t, kvitui.LookKvit, true)
	from, to := d.on("Hall"), d.on("Garden")
	d.drag(from, to, func() { d.Screen.KeyPress(unison.KeyEscape, mod.None) })
	if got := d.outline(); got != still+"Hall" || len(d.moves) > 0 {
		t.Errorf("Escape: %s, told %v", got, d.moves)
	}
	took := d.tree.OnNodeMoved
	d.Do(func() { d.tree.OnNodeMoved = func(_, _ []int) {} })
	d.drag(from, to, nil)
	if got := d.outline(); got != still+"Hall" {
		t.Errorf("refused: %s", got)
	}
	d.Do(func() {
		d.tree.OnNodeMoved = took
		d.tree.CanMove = func(_, into []int) bool { return len(into) == 1 && into[0] < 2 }
	})
	d.drag(d.on("Kitchen"), d.on("Cellar").Add(geom.NewPoint(-60, 0)), nil)
	if got := d.outline(); got != still+"Kitchen" || len(d.moves) > 0 {
		t.Errorf("to the top level, which takes nothing: %s, told %v", got, d.moves)
	}
	d.drag(d.on("Hall"), d.on("Cellar"), func() {
		d.Do(func() { d.tree.Model = kvitui.TreeNodes{{Label: "Attic"}}; d.tree.Refresh() })
		d.Sync()
	})
	if got := d.outline(); !strings.HasPrefix(got, "Attic") || len(d.moves) > 0 {
		t.Errorf("changed during the drag: %s, told %v", got, d.moves)
	}
}

// An app that sorts its branches has the reader where the node went.
func TestATreeNodeGoesWhereTheAppSortsIt(t *testing.T) {
	d := openMovableTree(t, kvitui.LookKvit, true)
	d.Do(func() {
		d.tree.OnNodeMoved = func(from, to []int) {
			moved := d.tree.Model.(kvitui.TreeNodes).Moved(from, to)
			slices.SortFunc(moved[0].Children, func(a, b kvitui.TreeNode) int { return strings.Compare(a.Label, b.Label) })
			d.tree.Model = moved
		}
	})
	d.drag(d.on("Cellar"), d.on("Kitchen"), nil)
	if got := d.outline(); got != "Rooms >Cellar >Hall >Kitchen Garden+ >Shed >Pond | Cellar" {
		t.Errorf("sorted by the app: %s", got)
	}
}

// An app that reads the tree again as it moves a node, when the node's old
// place is gone, has the reader on the node and not on its neighbour.
func TestATreeNodeIsFollowedWhenTheAppReadsTheTree(t *testing.T) {
	d := openMovableTree(t, kvitui.LookKvit, false)
	took := d.tree.OnNodeMoved
	d.Do(func() {
		d.tree.OnNodeMoved = func(from, to []int) {
			took(from, to)
			d.tree.Refresh()
			d.tree.Current()
		}
	})
	d.Screen.Click(d.on("Kitchen"))
	d.Screen.KeyPress(unison.KeyLeft, mod.Option|mod.Shift)
	if got := d.outline(); got != "Rooms >Hall Kitchen Garden+ >Shed >Pond Cellar | Kitchen" {
		t.Errorf("moved out: %s", got)
	}
}

// A closed node opens once another is held over it, so that it can go to a
// place inside.
func TestAClosedNodeOpensUnderADrag(t *testing.T) {
	d := openMovableTree(t, kvitui.LookKvit, true)
	from := d.on("Cellar")
	d.Screen.MouseDown(from, unison.ButtonLeft, mod.None)
	d.Screen.MouseMove(from.Add(geom.NewPoint(40, 0)), mod.None)
	if got := d.outline(); !strings.Contains(got, "Garden+") {
		t.Errorf("it opened at once: %s", got)
	}
	d.WaitFor("the closed node to open", func() bool { return d.tree.IsExpanded([]int{1}) })
	d.pass(time.Second)
	to := d.on("Pond").Add(geom.NewPoint(24, 0))
	d.Screen.MouseMove(to, mod.None)
	d.pass(time.Second)
	d.Screen.MouseUp(to, unison.ButtonLeft, mod.None)
	if got := d.outline(); got != "Rooms >Hall >Kitchen Garden >Shed >Pond >Cellar | Cellar" {
		t.Errorf("let go inside: %s", got)
	}
}

// The keyboard and the node's menu move a node the same ways, and Alt with Left
// alone stays the window's.
func TestATreeNodeIsMovedWithoutThePointer(t *testing.T) {
	d := openMovableTree(t, kvitui.LookKvit, false)
	d.Screen.Click(d.on("Hall"))
	for _, c := range []struct {
		key  unison.KeyCode
		mods mod.Modifiers
		want string
	}{
		{unison.KeyDown, mod.Option, "Rooms >Kitchen >Hall Garden+ >Shed >Pond Cellar | Hall"},
		{unison.KeyDown, mod.Option, "Rooms >Kitchen >Hall Garden+ >Shed >Pond Cellar | Hall"},
		{unison.KeyRight, mod.Option | mod.Shift, "Rooms >Kitchen >>Hall Garden+ >Shed >Pond Cellar | Hall"},
		{unison.KeyLeft, mod.Option | mod.Shift, "Rooms >Kitchen >Hall Garden+ >Shed >Pond Cellar | Hall"},
		{unison.KeyLeft, mod.Option | mod.Shift, "Rooms >Kitchen Hall Garden+ >Shed >Pond Cellar | Hall"},
		{unison.KeyDown, mod.Option, "Rooms >Kitchen Garden+ >Shed >Pond Hall Cellar | Hall"},
		{unison.KeyRight, mod.Option | mod.Shift, "Rooms >Kitchen Garden >Shed >Pond >Hall Cellar | Hall"},
		{unison.KeyUp, mod.Option, "Rooms >Kitchen Garden >Shed >Hall >Pond Cellar | Hall"},
	} {
		d.Screen.KeyPress(c.key, c.mods)
		if got := d.outline(); got != c.want {
			t.Fatalf("key %v %v: got  %s\nwant %s", c.key, c.mods, got, c.want)
		}
	}
	d.Screen.KeyPress(unison.KeyMenu, mod.None)
	d.Screen.KeyPress(unison.KeyDown, mod.None)
	d.Screen.KeyPress(unison.KeyReturn, mod.None)
	if got := d.outline(); got != "Rooms >Kitchen Garden >Hall >Shed >Pond Cellar | Hall" {
		t.Errorf("Move up in the menu: %s", got)
	}
}

// A screen reader is told where something that was moved is, also when it is at
// the end already, and nothing when it was not moved.
func TestAScreenReaderIsToldWhereAThingWent(t *testing.T) {
	alt, altShift := mod.Option, mod.Option|mod.Shift
	t.Run("table", func(t *testing.T) {
		d := openMovable(t, kvitui.LookKvit, false, true, "Lamp", "Chair", "Mirror", "Basket")
		check := func(want ...string) {
			t.Helper()
			if got := d.Screen.Announcements(); !slices.Equal(got, want) {
				t.Errorf("told %q, want %q", got, want)
			}
		}
		d.Screen.Click(d.on(2))
		d.Screen.Announcements()
		d.Screen.KeyPress(unison.KeyDown, alt)
		check("Mirror, Depot, Depot, 4 of 4")
		d.Screen.KeyPress(unison.KeyDown, alt)
		check("Mirror, Depot, Depot, 4 of 4")
		d.Screen.Click(d.on(0))
		d.Screen.ClickWith(d.on(2), unison.ButtonLeft, mod.Control)
		d.Screen.Announcements()
		start, end := d.on(0), d.on(3)
		d.Screen.MouseDown(start, unison.ButtonLeft, mod.None)
		d.Screen.MouseMove(end, mod.None)
		check()
		d.Screen.KeyPress(unison.KeyEscape, mod.None)
		d.Screen.MouseUp(end, unison.ButtonLeft, mod.None)
		check()
		d.Screen.MouseDown(start, unison.ButtonLeft, mod.None)
		d.Screen.MouseMove(end, mod.None)
		d.Screen.MouseUp(end, unison.ButtonLeft, mod.None)
		check("2 rows, 3 to 4 of 4")
	})
	t.Run("tree", func(t *testing.T) {
		d := openMovableTree(t, kvitui.LookKvit, false)
		d.Screen.Click(d.on("Hall"))
		d.Screen.Announcements()
		for _, c := range []struct {
			key  unison.KeyCode
			mods mod.Modifiers
			want string
		}{
			{unison.KeyDown, alt, "Hall, 2 of 2 in Rooms"},
			{unison.KeyDown, alt, "Hall, 2 of 2 in Rooms"},
			{unison.KeyLeft, altShift, "Hall, 2 of 4"},
			{unison.KeyLeft, altShift, "Hall, 2 of 4"},
		} {
			d.Screen.KeyPress(c.key, c.mods)
			if got := d.Screen.Announcements(); !slices.Equal(got, []string{c.want}) {
				t.Errorf("told %q, want %q", got, c.want)
			}
		}
	})
	t.Run("two lists", func(t *testing.T) {
		d := openTwoLists(t, kvitui.LookKvit, false, "Date", "Amount")
		check := func(want string) {
			t.Helper()
			if got := d.Screen.Announcements(); !slices.Equal(got, []string{want}) {
				t.Errorf("told %q, want %q", got, want)
			}
		}
		d.Screen.Click(d.on("Date"))
		d.Screen.Announcements()
		d.Screen.KeyPress(unison.KeyDown, alt)
		check("Date, 2 of 2")
		d.Screen.KeyPress(unison.KeyDown, alt)
		check("Date, 2 of 2")
		d.Screen.KeyPress(unison.KeyReturn, mod.None)
		check("Date, 2 of 2 in Available")
		start, end := d.on("Payee"), d.on("Amount")
		d.Screen.MouseDown(start, unison.ButtonLeft, mod.None)
		d.Screen.MouseMove(end, mod.None)
		d.Screen.MouseUp(end, unison.ButtonLeft, mod.None)
		check("Payee, 1 of 2 in Shown, in order")
	})
}

// filing is a table of notes beside a tree of folders they can go into.
type filing struct {
	*movable
	tree *kvitui.Tree
	went []string
}

func openFiling(t *testing.T, look kvitui.Look, motion, ordered bool) *filing {
	t.Helper()
	names := &keyedParcels{parcels{[]string{"Lamp", "Chair", "Mirror", "Basket"}}}
	d := &filing{movable: &movable{names: &names.names}}
	d.moving = openMovingWith(t, look, motion, func(_ *moving, ui *kvitui.UI) unison.Paneler {
		d.tree = kvitui.NewTree(ui, "Places",
			kvitui.TreeNode{Label: "Rooms", Children: []kvitui.TreeNode{{Label: "Hall"}, {Label: "Kitchen"}}},
			kvitui.TreeNode{Label: "Garden"})
		d.table = kvitui.NewTable(ui, names)
		d.table.DropTree = d.tree
		d.table.CanDropRows = func(_, into []int) bool { return into[0] == 0 }
		d.table.OnRowsDropped = func(rows, into []int) {
			d.went = append(d.went, fmt.Sprint(rows, " into ", d.tree.Model.Label(into)))
			for _, row := range slices.Backward(rows) {
				names.names = slices.Delete(names.names, row, row+1)
			}
		}
		if ordered {
			d.table.OnRowsMoved = func(rows []int, to int) { names.names = kvitui.MovedRows(names.names, rows, to) }
		}
		return kvitui.FullWidth(kvitui.Column(ui, kvitui.SizeSpaceLoose,
			kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(200), d.tree)), kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(220), d.table))))
	})
	return d
}

func (d *filing) node(name string) geom.Point { return (&movableTree{moving: d.moving}).on(name) }

func (d *filing) row(name string) geom.Point { return d.node(name + ", Depot, Depot") }

func (d *filing) check(went, rows string) {
	d.t.Helper()
	d.pass(time.Second)
	var got string
	d.Do(func() { got = fmt.Sprint(*d.names) })
	if got != rows || fmt.Sprint(d.went) != went {
		d.t.Errorf("the rows are %s, told %v, want %s and %s", got, d.went, rows, went)
	}
}

// Rows go into a node of the tree they are dragged to, whether or not they can
// be put in order, and nowhere when it does not take them or on Escape.
func TestTableRowsAreDraggedIntoATree(t *testing.T) {
	const all = "[Lamp Chair Mirror Basket]"
	for _, look := range threeLooks {
		for _, ordered := range []bool{true, false} {
			t.Run(fmt.Sprint(look, " ordered ", ordered), func(t *testing.T) {
				d := openFiling(t, look, true, ordered)
				toggle := mod.Control
				if look == kvitui.LookMac {
					toggle = mod.Command
				}
				drag := func(name string, to geom.Point, during func()) {
					from := d.row(name)
					d.Screen.MouseDown(from, unison.ButtonLeft, mod.None)
					d.Screen.MouseMove(from.Add(geom.NewPoint(0, -10)), mod.None)
					d.Screen.MouseMove(to, mod.None)
					if during != nil {
						d.pass(time.Second)
						during()
					}
					d.Screen.MouseUp(to, unison.ButtonLeft, mod.None)
				}
				before := d.heights("Lamp", "Chair", "Mirror", "Basket")
				drag("Chair", d.node("Garden"), func() {
					// Over the tree the rows are in their places. The dragged one
					// is drawn beside the pointer too, after them.
					got := d.heights("Lamp", "Mirror", "Basket", "Chair")
					if got["Lamp"] != before["Lamp"] || got["Mirror"] != before["Mirror"] || got["Basket"] != before["Basket"] {
						t.Errorf("over the tree the rows are at %v, from %v", got, before)
					}
					if y := d.node("Garden").Y; got["Chair"] < y || got["Chair"] > y+40 {
						t.Errorf("the dragged row's name is at %v, want it by the pointer at %v", got["Chair"], y)
					}
				})
				d.check("[]", all)
				drag("Chair", d.node("Rooms"), func() { d.Screen.KeyPress(unison.KeyEscape, mod.None) })
				d.check("[]", all)
				d.Screen.Click(d.row("Lamp"))
				d.Screen.ClickWith(d.row("Mirror"), unison.ButtonLeft, toggle)
				d.Screen.Announcements()
				drag("Mirror", d.node("Rooms"), nil)
				d.check("[[0 2] into Rooms]", "[Chair Basket]")
				if got := d.Screen.Announcements(); !slices.Equal(got, []string{"Moved 2 rows to Rooms"}) {
					t.Errorf("a screen reader was told %q", got)
				}
				d.Do(func() {
					if row, chosen := d.table.CurrentRow(), d.table.SelectedRows(); row != 0 || len(chosen) != 0 {
						t.Errorf("the keyboard is on row %d and %v are selected", row, chosen)
					}
				})
			})
		}
	}
}

// A closed node opens under dragged rows, so that they can go into one inside.
func TestAClosedNodeOpensUnderTableRows(t *testing.T) {
	d := openFiling(t, kvitui.LookKvit, true, true)
	d.Screen.MouseDown(d.row("Chair"), unison.ButtonLeft, mod.None)
	d.Screen.MouseMove(d.node("Rooms"), mod.None)
	d.WaitFor("the closed node to open", func() bool { return d.tree.IsExpanded([]int{0}) })
	d.pass(time.Second)
	d.Screen.MouseMove(d.node("Kitchen"), mod.None)
	d.Screen.MouseUp(d.node("Kitchen"), unison.ButtonLeft, mod.None)
	d.check("[[1] into Kitchen]", "[Lamp Mirror Basket]")
}

// Rows that were over the tree can still be put in order, and a row's menu moves
// it into a node without the pointer.
func TestTableRowsComeBackFromTheTree(t *testing.T) {
	d := openFiling(t, kvitui.LookKvit, true, true)
	to := d.row("Mirror")
	d.Screen.MouseDown(d.row("Lamp"), unison.ButtonLeft, mod.None)
	d.Screen.MouseMove(d.node("Rooms"), mod.None)
	d.pass(100 * time.Millisecond)
	d.Screen.MouseMove(to, mod.None)
	d.Screen.MouseUp(to, unison.ButtonLeft, mod.None)
	d.check("[]", "[Chair Mirror Lamp Basket]")
	d.Do(func() {
		var into []string
		items := d.table.RowDropItems(1)
		if len(items) == 1 {
			for _, item := range items[0].Items {
				into = append(into, item.Text)
			}
			items[0].Items[0].OnSelect()
		}
		if !slices.Equal(into, []string{"Rooms"}) {
			t.Errorf("the menu offers %q", into)
		}
		d.tree.SetExpanded([]int{0}, true)
		if items = d.table.RowDropItems(0); len(items) != 1 || len(items[0].Items) != 3 || items[0].Items[2].Text != "Rooms / Kitchen" {
			t.Errorf("with the node open the menu offers %+v", items)
		}
	})
	d.check("[[1] into Rooms]", "[Chair Lamp Basket]")
}
