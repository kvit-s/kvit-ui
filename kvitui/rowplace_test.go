package kvitui_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/unison"
)

// chores is a page with a button over a list of rows, each with a button of
// its own, in one or more groups.
type chores struct {
	*uitest.Session
	t      *testing.T
	add    *kvitui.Button
	groups []*unison.Panel
	rows   map[string]*kvitui.ListRow
	done   map[string]*kvitui.Button
}

// remove takes a row out of its list, as an application does.
func remove(row *kvitui.ListRow) {
	group := row.Parent()
	row.RemoveFromParent()
	group.MarkForLayoutRecursivelyUpward()
	group.MarkForRedraw()
}

func (c *chores) row(ui *kvitui.UI, name string) *kvitui.ListRow {
	done := kvitui.NewButton(ui, "Archive")
	row := kvitui.NewListRow(ui, kvitui.NewLabel(ui, name), done)
	row.Label, row.Interactive, row.OnActivate = name, true, func() {}
	done.OnClick = func() { remove(row) }
	c.rows[name], c.done[name] = row, done
	return row
}

func openChores(t *testing.T, groups ...[]string) *chores {
	t.Helper()
	c := &chores{t: t, rows: map[string]*kvitui.ListRow{}, done: map[string]*kvitui.Button{}}
	c.Session = uitest.Open(t, uitest.Options{Width: 900, Height: 700}, func(ui *kvitui.UI) unison.Paneler {
		c.add = kvitui.NewButton(ui, "Add chore")
		var held []unison.Paneler
		for _, names := range groups {
			var rows []unison.Paneler
			for _, name := range names {
				rows = append(rows, c.row(ui, name))
			}
			group := kvitui.Column(ui, kvitui.SizeSpace, rows...).AsPanel()
			c.groups = append(c.groups, group)
			held = append(held, group)
		}
		list := kvitui.NewRegion(ui, kvitui.Column(ui, kvitui.SizeSpace, held...))
		return kvitui.Column(ui, kvitui.SizeSpace, c.add, kvitui.Height(ui, kvitui.Px(400), list))
	})
	return c
}

// on is what has the keyboard, "" for nothing.
func (c *chores) on() string {
	c.Sync()
	at := ""
	c.Do(func() {
		f := c.Window.CurrentFocus()
		if f == nil {
			return
		}
		at = "something else"
		for name, row := range c.rows {
			if f.Is(row) {
				at = name
			}
			if f.Is(c.done[name]) {
				at = "Archive " + name
			}
		}
		if f.Is(c.add) {
			at = "Add chore"
		}
	})
	return at
}

func (c *chores) want(what, at string) {
	c.t.Helper()
	if got := c.on(); got != at {
		c.t.Errorf("%s: the keyboard is on %q, want %q", what, got, at)
	}
}

// When the row with the keyboard is taken out, the keyboard goes to the row
// after it, or else to the one before, first in its group and then in the
// others, with the ring it had (KEY-8).
func TestTheKeyboardGoesToANeighbourOfARemovedRow(t *testing.T) {
	c := openChores(t, []string{"Dust", "Mop", "Sweep"}, []string{"Weed"})
	c.Do(func() { c.rows["Mop"].Focus() })
	c.want("at first", "Mop")
	for _, step := range []struct{ gone, at string }{{"Mop", "Sweep"}, {"Sweep", "Dust"}, {"Dust", "Weed"}} {
		c.Do(func() { remove(c.rows[step.gone]) })
		c.want("without "+step.gone, step.at)
		c.Do(func() {
			if !c.rows[step.at].KeyboardFocus() {
				t.Errorf("%s has the keyboard without its ring", step.at)
			}
		})
	}
	c.Do(func() { remove(c.rows["Weed"]) })
	c.want("with no row left", "")
}

// A press on a button in the row that removes the row leaves the keyboard on
// the same button of the next, without a ring after a click and with one after
// a key.
func TestTheKeyboardStaysOnTheSameButtonOfTheNextRow(t *testing.T) {
	c := openChores(t, []string{"Dust", "Mop", "Sweep"})
	c.Screen.Click(c.Screen.PanelCenter(c.done["Dust"]))
	c.want("after a click", "Archive Mop")
	c.Do(func() {
		if c.done["Mop"].KeyboardFocus() {
			t.Error("a click put the keyboard's ring on the next button")
		}
		c.add.Focus()
		c.done["Mop"].Focus()
	})
	c.Screen.KeyPress(unison.KeySpace, 0)
	c.want("after Space", "Archive Sweep")
	c.Do(func() {
		if !c.done["Sweep"].KeyboardFocus() {
			t.Error("after a key the next button has no ring")
		}
	})
}

// A list built anew finds the neighbour by its RefKey, and without one by its
// place.
func TestTheKeyboardFindsItsPlaceInAListBuiltAnew(t *testing.T) {
	for _, keyed := range []bool{true, false} {
		t.Run(fmt.Sprintf("keyed %v", keyed), func(t *testing.T) {
			c := openChores(t, []string{"Dust", "Mop", "Sweep"})
			build := func(names ...string) {
				c.Do(func() {
					g := c.groups[0]
					g.RemoveAllChildren()
					for _, name := range names {
						row := c.row(c.UI, name)
						if keyed {
							row.RefKey = name
						}
						g.AddChild(row)
					}
					g.MarkForLayoutRecursivelyUpward()
					g.MarkForRedraw()
				})
				c.Sync()
			}
			build("Dust", "Mop", "Sweep")
			c.Do(func() { c.rows["Mop"].Focus() })
			c.Sync()
			build("Dust", "Mop", "Sweep")
			c.want("the same rows", "Mop")
			build("Dust", "Sweep")
			c.want("without Mop", "Sweep")
			build("Air", "Bake", "Dust", "Sweep")
			if keyed {
				c.want("with rows before it", "Sweep")
			} else {
				c.want("with rows before it", "Bake")
			}
		})
	}
}

// A row built anew under its RefKey in another group keeps the keyboard, as an
// item does that goes from the open ones to the closed.
func TestTheKeyboardGoesWithARowToAnotherGroup(t *testing.T) {
	c := openChores(t, []string{"Dust", "Mop", "Sweep"}, []string{"Weed"})
	c.Do(func() {
		c.rows["Mop"].RefKey = "mop"
		c.done["Mop"].Focus()
	})
	c.Sync()
	c.Do(func() {
		remove(c.rows["Mop"])
		moved := c.row(c.UI, "Mop")
		moved.RefKey = "mop"
		c.groups[1].AddChild(moved)
		c.groups[1].MarkForLayoutRecursivelyUpward()
	})
	c.want("in the other group", "Archive Mop")
}

// The window leaves the keyboard alone where the application moved it, or took
// it away from a row that is still there.
func TestTheApplicationsOwnFocusStands(t *testing.T) {
	c := openChores(t, []string{"Dust", "Mop", "Sweep"})
	c.Do(func() { c.rows["Mop"].Focus() })
	c.Sync()
	c.Do(func() {
		remove(c.rows["Mop"])
		c.add.Focus()
	})
	c.want("the application chose", "Add chore")
	c.Do(func() { c.rows["Dust"].Focus() })
	c.Sync()
	c.Do(func() { c.Window.SetFocus(nil) })
	c.want("the application took it away", "")
}

// A dialog that asks first gives the keyboard back to the row it then removes.
func TestTheKeyboardGoesToANeighbourAfterADialog(t *testing.T) {
	for _, keepsOpen := range []bool{false, true} {
		t.Run(fmt.Sprintf("keeps open %v", keepsOpen), func(t *testing.T) {
			c := openChores(t, []string{"Dust", "Mop", "Sweep"})
			var d *kvitui.Dialog
			c.Do(func() { c.rows["Mop"].Focus() })
			c.Sync()
			c.Do(func() {
				d = kvitui.NewDialog(c.UI, "Delete Mop?")
				d.ConfirmText, d.ConfirmKeepsOpen = "Delete", keepsOpen
				d.OnAccept = func() { remove(c.rows["Mop"]) }
				d.Open(c.Window)
			})
			c.Sync()
			c.Screen.Click(c.Screen.PanelCenter(d.ConfirmButton()))
			if keepsOpen {
				c.want("with the dialog open", "something else")
				c.Screen.Click(c.Screen.PanelCenter(d.CancelButton()))
			}
			c.want("after the dialog", "Sweep")
		})
	}
}

// plants is a table model whose rows can be taken out.
type plants struct{ names []string }

func (p *plants) Rows() int                        { return len(p.names) }
func (p *plants) Columns() []kvitui.TableColumn    { return []kvitui.TableColumn{{Title: "Plant"}} }
func (p *plants) Cell(row, _ int) kvitui.CellValue { return kvitui.CellValue{Text: p.names[row]} }
func (p *plants) remove(row int)                   { p.names = slices.Delete(p.names, row, row+1) }
func openPlants(t *testing.T) (*uitest.Session, *plants, *kvitui.Table, *kvitui.SearchField) {
	t.Helper()
	p := &plants{}
	for i := range 60 {
		p.names = append(p.names, fmt.Sprintf("Plant %d", i))
	}
	var table *kvitui.Table
	var search *kvitui.SearchField
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		table, search = kvitui.NewTable(ui, p), kvitui.NewSearchField(ui)
		return kvitui.Column(ui, kvitui.SizeSpace, search, kvitui.Height(ui, kvitui.Px(300), table))
	})
	return s, p, table, search
}

// Reset leaves the keyboard at its place in the table while the rows have it,
// on the last row when the one it was on was the last, and selects nothing.
func TestATableKeepsTheKeyboardsPlaceOverAReset(t *testing.T) {
	s, p, table, search := openPlants(t)
	at := func(what string, row int) {
		t.Helper()
		s.Sync()
		s.Do(func() {
			if got := table.CurrentRow(); got != row {
				t.Errorf("%s: the keyboard is on row %d, want %d", what, got, row)
			}
		})
	}
	drop := func(row int) { s.Do(func() { p.remove(row); table.Reset() }) }

	s.Do(func() { table.FocusRow(40) })
	drop(40)
	at("without row 40", 40)
	if n := s.Focused(); n == nil || n.Name != "Plant 41" {
		t.Errorf("a screen reader is told the keyboard is on %+v, want Plant 41", n)
	}
	s.Do(func() {
		if got := table.SelectedRows(); len(got) != 0 {
			t.Errorf("Reset left rows %v selected", got)
		}
	})
	s.Screen.KeyPress(unison.KeyDown, 0)
	at("Down after it", 41)
	s.Do(func() { table.FocusRow(58) })
	drop(58)
	at("without the last row", 57)

	// A click shows no ring, so no row has the keyboard unseen, and the arrow
	// keys go on from the gap.
	for _, c := range []struct {
		key  unison.KeyCode
		down bool
	}{{unison.KeyDown, true}, {unison.KeyUp, false}} {
		s.Do(func() { table.ScrollTo(0, 0) })
		s.Sync()
		cell := s.Screen.PanelCenter(table)
		s.Do(func() { cell.X -= table.FrameRect().Width/2 - 20 }) // on the one column
		s.Screen.Click(cell)
		var clicked int
		s.Do(func() { clicked = table.CurrentRow() })
		if clicked < 1 {
			t.Fatalf("the click is on row %d", clicked)
		}
		drop(clicked)
		at("after a click", -1)
		s.Screen.KeyPress(c.key, 0)
		if c.down {
			at("Down after a click", clicked)
		} else {
			at("Up after a click", clicked-1)
		}
	}

	// From the search field a Reset is a filter, and the table starts over.
	s.Do(func() { table.FocusRow(20); search.Focus() })
	s.Do(table.Reset)
	at("filtered from the search field", -1)
	s.Do(func() { table.FocusRow(0); p.names = nil; table.Reset() })
	at("with no row left", -1)
}

// The place is kept while a dialog the table opened is still there.
func TestATableKeepsItsPlaceBehindADialog(t *testing.T) {
	s, p, table, _ := openPlants(t)
	var d *kvitui.Dialog
	s.Do(func() { table.FocusRow(40) })
	s.Do(func() {
		d = kvitui.NewDialog(s.UI, "Delete Plant 40?")
		d.ConfirmText, d.ConfirmKeepsOpen = "Delete", true
		d.OnAccept = func() { p.remove(40); table.Reset() }
		d.Open(s.Window)
	})
	s.Sync()
	s.Screen.Click(s.Screen.PanelCenter(d.ConfirmButton()))
	s.Screen.Click(s.Screen.PanelCenter(d.CancelButton()))
	s.Sync()
	s.Screen.KeyPress(unison.KeyDown, 0)
	s.Do(func() {
		if got := table.CurrentRow(); got != 40 {
			t.Errorf("Down after the dialog is on row %d, want 40", got)
		}
	})
}

// A tree goes to the node before the last one of its parent when that is
// gone, and to the parent when it was the only one.
func TestATreeKeepsTheKeyboardsPlace(t *testing.T) {
	leaf := func(names ...string) (out []kvitui.TreeNode) {
		for _, n := range names {
			out = append(out, kvitui.TreeNode{Label: n})
		}
		return out
	}
	var tree *kvitui.Tree
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		tree = kvitui.NewTree(ui, "Garden")
		return kvitui.Height(ui, kvitui.Px(300), tree)
	})
	show := func(beds ...kvitui.TreeNode) {
		s.Do(func() { tree.Model = kvitui.TreeNodes(beds); tree.Refresh() })
		s.Sync()
	}
	want := func(what string, path ...int) {
		t.Helper()
		s.Do(func() {
			if got := tree.Current(); !slices.Equal(got, path) {
				t.Errorf("%s: the keyboard is on %v, want %v", what, got, path)
			}
		})
	}
	bed := func(names ...string) kvitui.TreeNode { return kvitui.TreeNode{Label: "Bed", Children: leaf(names...)} }
	show(bed("Leek"), bed("Bean", "Pea", "Kale"))
	s.Do(func() { tree.ExpandTo(1); tree.RequestFocus() })
	s.Sync()
	s.Screen.KeyPress(unison.KeyHome, 0)
	s.Screen.KeyPress(unison.KeyEnd, 0)
	want("at the end", 1, 2)
	show(bed("Leek"), bed("Bean", "Pea"))
	want("without the last", 1, 1)
	show(bed("Leek"), bed("Pea"))
	want("without two", 1, 0)
	show()
	show(bed("Leek"), bed("Pea"))
	want("after a moment with nothing", 1, 0)
	show(bed("Leek"), bed())
	want("without the only one", 1)
	show(bed("Leek"))
	want("without the bed", 0)
}

// garden is a page with a button over what a test puts there, and what in it
// has the keyboard.
type garden struct {
	*uitest.Session
	t     *testing.T
	above *kvitui.Button
}

func openGarden(t *testing.T, build func(ui *kvitui.UI) unison.Paneler) *garden {
	t.Helper()
	g := &garden{t: t}
	g.Session = uitest.Open(t, uitest.Options{Width: 900, Height: 700}, func(ui *kvitui.UI) unison.Paneler {
		g.above = kvitui.NewButton(ui, "Above")
		return kvitui.Column(ui, kvitui.SizeSpace, g.above, build(ui))
	})
	return g
}

// want checks which control has the keyboard, and that it shows its ring.
func (g *garden) want(what string, p unison.Paneler) {
	g.t.Helper()
	g.Sync()
	g.Do(func() {
		f := g.Window.CurrentFocus()
		if p == nil {
			if f != nil {
				g.t.Errorf("%s: the keyboard is on %T, want nothing", what, f.Self)
			}
			return
		}
		if f == nil || !f.Is(p) {
			g.t.Errorf("%s: the keyboard is elsewhere: %v", what, f)
			return
		}
		if c, ok := p.AsPanel().Self.(interface{ KeyboardFocus() bool }); !ok || !c.KeyboardFocus() {
			g.t.Errorf("%s: the control has the keyboard without its ring", what)
		}
	})
}

// A place taken out of the sidebar gives the keyboard to a neighbour: the
// place after it, or before it, first among those inside the same item, and
// then to that item. Nothing is opened, and the sidebar stays one stop.
func TestTheKeyboardGoesToANeighbourOfARemovedPlace(t *testing.T) {
	var beds *kvitui.SidebarItem
	places := map[string]*kvitui.SidebarItem{}
	opened := 0
	g := openGarden(t, func(ui *kvitui.UI) unison.Paneler {
		place := func(name string) *kvitui.SidebarItem {
			it := kvitui.NewSidebarItem(ui, name, "folder")
			it.OnClick = func() { opened++ }
			places[name] = it
			return it
		}
		beds = place("Beds")
		beds.Expanded = true
		beds.Add(place("Bean"), place("Leek"), place("Pea"))
		side := kvitui.NewSidebar(ui, place("Today"), beds, place("Shed"))
		side.AddFooter(place("Settings"))
		return kvitui.Width(ui, kvitui.Px(220), kvitui.Height(ui, kvitui.Px(400), side))
	})
	keep := func(names ...string) {
		g.Do(func() {
			beds.Clear()
			for _, n := range names {
				beds.Add(places[n])
			}
		})
	}
	g.Do(func() { places["Leek"].Focus() })
	g.Sync()
	keep("Bean", "Pea")
	g.want("without Leek", places["Pea"])
	keep("Bean")
	g.want("without Pea", places["Bean"])
	keep()
	g.want("without any bed", beds)
	keep("Bean")
	g.Do(func() { places["Bean"].Focus() })
	g.Sync()
	g.Do(func() { beds.Hidden = true; beds.MarkForLayoutRecursivelyUpward(); beds.MarkForRedraw() })
	g.want("with Beds hidden", places["Shed"])
	if opened != 0 {
		t.Errorf("moving the keyboard opened %d places", opened)
	}
	g.Screen.KeyPress(unison.KeyTab, 0)
	g.want("Tab leaves the sidebar", g.above)
}

// A tab taken out gives the keyboard to the tab the application selected, or
// to a neighbour where it selected none, and presses neither. Tabs elsewhere
// on the page are another row.
func TestTheKeyboardGoesToTheSelectedTabWhenATabIsGone(t *testing.T) {
	for _, c := range []struct{ selects, at string }{{"Bean", "Bean"}, {"", "Pea"}} {
		t.Run("selecting "+c.selects, func(t *testing.T) {
			tabs := map[string]*kvitui.Tab{}
			var row *unison.Panel
			pressed := 0
			g := openGarden(t, func(ui *kvitui.UI) unison.Paneler {
				tab := func(name string) *kvitui.Tab {
					tabs[name] = kvitui.NewTab(ui, name)
					tabs[name].OnClick = func() { pressed++ }
					return tabs[name]
				}
				row = kvitui.Row(ui, kvitui.Px(0), tab("Bean"), tab("Kale"), tab("Leek"), tab("Pea")).AsPanel()
				other := kvitui.Row(ui, kvitui.Px(0), tab("Notes"), tab("Photos"))
				return kvitui.Column(ui, kvitui.SizeSpace, row, other)
			})
			take := func(names ...string) {
				for _, n := range names {
					tabs[n].RemoveFromParent()
				}
				row.MarkForLayoutRecursivelyUpward()
				row.MarkForRedraw()
			}
			g.Do(func() { tabs["Leek"].Selected = true; tabs["Leek"].Focus() })
			g.Sync()
			g.Do(func() {
				if c.selects != "" {
					tabs[c.selects].Selected = true
				}
				take("Leek")
			})
			g.want("without Leek", tabs[c.at])
			g.Do(func() {
				for _, n := range []string{"Bean", "Kale", "Pea"} {
					tabs[n].Selected = false
				}
				take("Bean", "Kale", "Pea")
			})
			g.want("with the row empty", nil)
			if pressed != 0 {
				t.Errorf("moving the keyboard pressed %d tabs", pressed)
			}
		})
	}
}

// Tabs and places built anew are found again by their RefKey.
func TestTheKeyboardFindsATabAndAPlaceBuiltAnew(t *testing.T) {
	for _, kind := range []string{"tab", "place"} {
		t.Run(kind, func(t *testing.T) {
			var holder *unison.Panel
			var leek unison.Paneler
			fill := func(ui *kvitui.UI) {
				holder.RemoveAllChildren()
				for _, name := range []string{"Bean", "Leek", "Pea"} {
					var p unison.Paneler
					if kind == "tab" {
						tab := kvitui.NewTab(ui, name)
						tab.Selected = name == "Bean"
						p = tab
					} else {
						p = kvitui.NewSidebarItem(ui, name, "folder")
					}
					p.AsPanel().RefKey = name
					if name == "Leek" {
						leek = p
					}
					holder.AddChild(p)
				}
				holder.MarkForLayoutRecursivelyUpward()
				holder.MarkForRedraw()
			}
			g := openGarden(t, func(ui *kvitui.UI) unison.Paneler {
				holder = kvitui.Row(ui, kvitui.Px(0)).AsPanel()
				fill(ui)
				return holder
			})
			g.Do(func() { leek.(interface{ Focus() }).Focus() })
			g.Sync()
			g.Do(func() { fill(g.UI) })
			g.want("built anew", leek)
		})
	}
}
