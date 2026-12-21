package kvitui_test

import (
	"fmt"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/palette"
	"github.com/kvit-s/kvit-ui/kvitui/text"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/paintstyle"
)

// lookColors are the light theme's colours in a system look.
func lookColors(look kvitui.Look) tokens.LookColors {
	light := lightIn(look)
	if look == kvitui.LookWindows {
		return tokens.WindowsColors(tokens.Light, light)
	}
	return tokens.MacColors(tokens.Light, light)
}

// themeIn is a theme's colours as a look draws them: a system look has grounds
// of its own in the light and the dark theme, and an accent of its own.
func themeIn(look kvitui.Look, theme string) tokens.Tokens {
	t := tokens.TokensFor(theme)
	switch look {
	case kvitui.LookWindows:
		t = tokens.WindowsSurfaces(theme, t)
		return t.WithAccentOf(theme, tokens.WindowsColors(theme, t))
	case kvitui.LookMac:
		t = tokens.MacSurfaces(theme, t)
		return t.WithAccentOf(theme, tokens.MacColors(theme, t))
	}
	return t
}

// lightIn is the light theme's colours as a look draws them.
func lightIn(look kvitui.Look) tokens.Tokens { return themeIn(look, tokens.Light) }

// payments is a table's model with as many columns as it is told.
type payments struct{ rows, columns int }

func (p payments) Rows() int { return p.rows }

func (p payments) Columns() []kvitui.TableColumn {
	out := make([]kvitui.TableColumn, p.columns)
	for i := range out {
		out[i] = kvitui.TableColumn{Title: fmt.Sprintf("Title %d", i), Width: 100}
	}
	return out
}

func (p payments) Cell(row, column int) kvitui.CellValue {
	return kvitui.CellValue{Text: fmt.Sprintf("%d.%d", row, column)}
}

// pressable is a row of a list that does something when it is pressed.
func pressable(ui *kvitui.UI, name string) *kvitui.SlimRow {
	r := kvitui.NewSlimRow(ui, name)
	r.Interactive = true
	return r
}

// sameColour reports whether two colours differ by no more than the rounding of a
// colour drawn with a share of itself.
func sameColour(a, b palette.Color) bool { return palette.DeltaE(a, b) < 0.5 }

// colourAt is the colour drawn at a point of a panel, from its top left.
func colourAt(s *uitest.Session, p unison.Paneler, x, y float32) palette.Color {
	s.Sync()
	var where geom.Point
	s.Do(func() { where = p.AsPanel().PointToRoot(geom.NewPoint(x, y)) })
	return pixel(s.Capture(), int(where.X), int(where.Y))
}

// drawn is where each line of text in the window is drawn, by its words.
func drawn(s *uitest.Session) map[string]geom.Rect {
	out := map[string]geom.Rect{}
	s.Do(func() {
		text.RecordLines(func(l text.DrawnLine) { out[l.Words] = l.Where })
		s.Window.MarkForRedraw()
	})
	s.Sync()
	s.Do(func() { text.RecordLines(nil) })
	return out
}

// A row of a list, a table, a tree and the sidebar is as tall as the look
// says, at every interface size, and so is a table's row of column titles.
func TestRowsAreTheLooksOwnHeight(t *testing.T) {
	for _, c := range []struct {
		look                             kvitui.Look
		list, tree, header, table, place float32
	}{{kvitui.LookKvit, 30, 30, 30, 30, 30}, {kvitui.LookWindows, 40, 32, 32, 32, 40}, {kvitui.LookMac, 24, 24, 28, 24, 28}} {
		for _, size := range []int{tokens.DefaultInterfaceSize, 2 * tokens.DefaultInterfaceSize} {
			t.Run(fmt.Sprintf("%s look at %d px", c.look, size), func(t *testing.T) {
				var checking *kvitui.SlimRow
				var place *kvitui.SidebarItem
				var table *kvitui.Table
				s := uitest.Open(t, uitest.Options{Look: c.look, InterfaceSize: size, Width: 2200, Height: 1800}, func(ui *kvitui.UI) unison.Paneler {
					checking = pressable(ui, "Checking")
					accounts := kvitui.NewTree(ui, "Accounts", kvitui.TreeNode{Label: "Everyday"}, kvitui.TreeNode{Label: "Savings"})
					place = kvitui.NewSidebarItem(ui, "Notes", "note")
					table = kvitui.NewTable(ui, payments{rows: 4, columns: 2})
					return kvitui.Column(ui, kvitui.SizeSpace, kvitui.Width(ui, kvitui.Px(300), checking),
						kvitui.Sized(ui, kvitui.Px(300), kvitui.Px(100), accounts), kvitui.Width(ui, kvitui.Px(300), place),
						kvitui.Sized(ui, kvitui.Px(300), kvitui.Px(200), table))
				})
				words := drawn(s)
				apart := func(a, b string) float32 { return words[b].Y - words[a].Y }
				var list, sidebar, header float32
				s.Do(func() {
					list, sidebar = checking.FrameRect().Height, place.FrameRect().Height
					header = table.Children()[1].FrameRect().Y
				})
				scale := float32(size) / tokens.DefaultInterfaceSize
				for _, got := range []struct {
					what      string
					got, want float32
				}{{"a list's row", list, c.list}, {"a tree's row", apart("Everyday", "Savings"), c.tree},
					{"a place in the sidebar", sidebar, c.place}, {"the table's header", header, c.header},
					{"a table's row", apart("0.0", "1.0"), c.table}} {
					if got.got != got.want*scale {
						t.Errorf("%s is %.1f tall, want %.1f", got.what, got.got, got.want*scale)
					}
				}
			})
		}
	}
}

// A selected row is marked as the look marks it. Windows draws a faint ground
// inside the row with a mark in the accent at its start, whether the list
// holds the keyboard or not, and a ground under the pointer, over the row's
// words too. The Mac draws the ground in the accent while the list holds the
// keyboard and in grey while it does not, and nothing under the pointer.
func TestASelectedRowIsMarkedAsTheLookMarksIt(t *testing.T) {
	for _, look := range []kvitui.Look{kvitui.LookWindows, kvitui.LookMac} {
		t.Run(look.String(), func(t *testing.T) {
			ground := lightIn(look).WindowBackground
			var savings, cash *kvitui.SlimRow
			var other *kvitui.Button
			s := uitest.Open(t, uitest.Options{Look: look}, func(ui *kvitui.UI) unison.Paneler {
				savings, cash, other = pressable(ui, "Savings"), pressable(ui, "Cash"), kvitui.NewButton(ui, "Close")
				savings.Selected = true
				return kvitui.Width(ui, kvitui.Px(300), kvitui.Column(ui, kvitui.Px(0), savings, cash, other))
			})
			c := lookColors(look)
			// In the space before the words, and at the row's own edge.
			const inside, edge, top = 13, 1, 5
			s.Do(other.Focus)
			if got, want := colourAt(s, savings, inside, top), c.RowRest.Over(ground); !sameColour(got, want) {
				t.Errorf("away from the keyboard the selected row is %s, want %s", got, want)
			}
			if got := colourAt(s, savings, edge, top); !sameColour(got, ground) {
				t.Errorf("the selected row's ground reaches the row's edge: %s", got)
			}
			s.Do(savings.Focus)
			if got, want := colourAt(s, savings, inside, top+3), c.RowLit.Over(ground); !sameColour(got, want) {
				t.Errorf("holding the keyboard the selected row is %s, want %s", got, want)
			}
			s.Do(other.Focus)
			height := float32(0)
			s.Do(func() { height = savings.FrameRect().Height })
			mark := colourAt(s, savings, float32(4+1), height/2)
			if got, want := sameColour(mark, c.Accent.Over(ground)), look == kvitui.LookWindows; got != want {
				t.Errorf("at the selected row's start is %s, which is the accent mark: %v, want %v", mark, got, want)
			}

			// On the words of the other row.
			words := drawn(s)["Cash"]
			s.Screen.MouseMove(words.Center(), 0)
			if got, want := colourAt(s, cash, inside, top), c.RowHover.Over(ground); !sameColour(got, want) {
				t.Errorf("under the pointer the other row is %s, want %s", got, want)
			}
			s.Screen.MouseMove(s.Screen.PanelCenter(other), 0)
			if got := colourAt(s, cash, inside, top); !sameColour(got, ground) {
				t.Errorf("after the pointer left the other row is %s, want %s", got, ground)
			}
		})
	}
}

// Selected rows that touch are one ground on the Mac, with square corners
// where they meet, and rows with a gap between them keep round ones.
func TestSelectedRowsThatTouchAreOneGroundOnTheMac(t *testing.T) {
	for _, gap := range []int{0, 4} {
		t.Run(fmt.Sprintf("%d px apart", gap), func(t *testing.T) {
			var upper, lower *kvitui.SlimRow
			s := uitest.Open(t, uitest.Options{Look: kvitui.LookMac}, func(ui *kvitui.UI) unison.Paneler {
				upper, lower = pressable(ui, "Savings"), pressable(ui, "Cash")
				upper.Selected, lower.Selected = true, true
				return kvitui.Width(ui, kvitui.Px(300), kvitui.Column(ui, kvitui.Px(gap), upper, lower))
			})
			ground := lightIn(kvitui.LookMac).WindowBackground
			// The pixel at each corner: 10 in from the row's side.
			for _, c := range []struct {
				what   string
				row    *kvitui.SlimRow
				y      float32
				square bool
			}{{"the upper row's top", upper, 0, false}, {"the upper row's bottom", upper, 23, gap == 0},
				{"the lower row's top", lower, 0, gap == 0}, {"the lower row's bottom", lower, 23, false}} {
				if got := colourAt(s, c.row, 10, c.y); sameColour(got, ground) == c.square {
					t.Errorf("%s corner is %s on %s, want it square: %v", c.what, got, ground, c.square)
				}
			}
		})
	}
}

// The ring is drawn round the row the keyboard is on, inside the row on
// Windows. On the Mac the accent says where the keyboard is, so the ring is
// drawn only where the accent does not: on a row that is not selected, among
// several that are, and in the high-contrast theme, whose selected rows are on
// the accent with the keyboard and without.
func TestTheKeyboardsRowIsRingedAsTheLookRingsIt(t *testing.T) {
	for _, c := range []struct {
		look     kvitui.Look
		theme    string
		selected int
		ring     bool
	}{{kvitui.LookWindows, tokens.Light, 0, true}, {kvitui.LookWindows, tokens.Light, 1, true},
		{kvitui.LookMac, tokens.Light, 0, true}, {kvitui.LookMac, tokens.Light, 1, false}, {kvitui.LookMac, tokens.Light, 2, true},
		{kvitui.LookWindows, tokens.HighContrast, 1, true}, {kvitui.LookMac, tokens.HighContrast, 1, true}} {
		t.Run(fmt.Sprintf("%s look, %s theme, %d selected", c.look, c.theme, c.selected), func(t *testing.T) {
			var rows []*kvitui.SlimRow
			other := (*kvitui.Button)(nil)
			s := uitest.Open(t, uitest.Options{Look: c.look, Theme: c.theme}, func(ui *kvitui.UI) unison.Paneler {
				col := kvitui.Column(ui, kvitui.Px(0))
				for i, name := range []string{"Savings", "Cash", "Checking"} {
					r := pressable(ui, name)
					r.Selected = i < c.selected
					rows = append(rows, r)
					col.AddChild(r)
				}
				other = kvitui.NewButton(ui, "Close")
				col.AddChild(other)
				return kvitui.Width(ui, kvitui.Px(300), col)
			})
			// A press gives the row the keyboard without the ring.
			s.Screen.Click(s.Screen.PanelCenter(rows[0]))
			s.Screen.MouseMove(geom.NewPoint(1, 1), 0)
			x := map[kvitui.Look]float32{kvitui.LookWindows: 2, kvitui.LookMac: 12}[c.look]
			before := colourAt(s, rows[0], x, 12)
			s.Do(other.Focus)
			s.Do(rows[0].Focus)
			after := colourAt(s, rows[0], x, 12)
			if got := palette.DeltaE(before, after) > 10; got != c.ring {
				t.Errorf("at the row's side is %s and with the keyboard %s, which is a ring: %v, want %v", before, after, got, c.ring)
			}
		})
	}
}

// A table's rows are marked across the whole row in a system look, between
// the columns and past the last one. The Mac draws every other row of a table
// with three columns or more on a ground of its own, past the last row too.
func TestATableIsMarkedAcrossItsRowsInASystemLook(t *testing.T) {
	for _, c := range []struct {
		look    kvitui.Look
		columns int
		striped bool
		rowH    float32
	}{{kvitui.LookWindows, 3, false, 32}, {kvitui.LookMac, 3, true, 24}, {kvitui.LookMac, 2, false, 24}} {
		t.Run(fmt.Sprintf("%s look, %d columns", c.look, c.columns), func(t *testing.T) {
			var table *kvitui.Table
			s := uitest.Open(t, uitest.Options{Look: c.look}, func(ui *kvitui.UI) unison.Paneler {
				table = kvitui.NewTable(ui, payments{rows: 4, columns: c.columns})
				return kvitui.Sized(ui, kvitui.Px(500), kvitui.Px(300), table)
			})
			colors, ground := lookColors(c.look), lightIn(c.look).WindowBackground
			body := table.Children()[1]
			middle := func(row int) float32 { return (float32(row) + 0.5) * c.rowH }
			for _, r := range []struct{ row, other int }{{1, 0}, {5, 4}} {
				want := ground
				if c.striped {
					want = colors.RowStripe.Over(ground)
				}
				// Past the last column, which ends at 324 at the latest.
				if got := colourAt(s, body, 440, middle(r.row)); !sameColour(got, want) {
					t.Errorf("row %d's ground is %s, want %s", r.row, got, want)
				}
				if got := colourAt(s, body, 440, middle(r.other)); !sameColour(got, ground) {
					t.Errorf("row %d's ground is %s, want %s", r.other, got, ground)
				}
			}
			s.Screen.Click(s.Screen.PanelPoint(body, geom.NewPoint(60, middle(2))))
			s.Screen.MouseMove(geom.NewPoint(1, 1), 0)
			// Between the first two columns' words, and past the last column.
			for _, x := range []float32{100, 440} {
				if got, want := colourAt(s, body, x, middle(2)), colors.RowLit.Over(ground); !sameColour(got, want) {
					t.Errorf("the pressed row at %.0f is %s, want %s", x, got, want)
				}
			}
			s.Do(func() { s.Window.SetFocus(table.Children()[0]) })
			if got, want := colourAt(s, body, 440, middle(2)), colors.RowRest.Over(ground); !sameColour(got, want) {
				t.Errorf("away from the keyboard the selected row is %s, want %s", got, want)
			}
			s.CheckNamed()
		})
	}
}

// The space a system look leaves before a table's first column is part of
// that column, so a press there is a press on it.
func TestThePressBeforeATablesFirstColumnIsOnIt(t *testing.T) {
	for _, look := range []kvitui.Look{kvitui.LookWindows, kvitui.LookMac} {
		t.Run(look.String(), func(t *testing.T) {
			var table *kvitui.Table
			s := uitest.Open(t, uitest.Options{Look: look}, func(ui *kvitui.UI) unison.Paneler {
				table = kvitui.NewTable(ui, payments{rows: 4, columns: 3})
				return kvitui.Sized(ui, kvitui.Px(500), kvitui.Px(300), table)
			})
			s.Screen.Click(s.Screen.PanelPoint(table.Children()[1], geom.NewPoint(2, 40)))
			s.Sync()
			s.Do(func() {
				if got := table.SelectedRows(); len(got) != 1 || got[0] != 1 {
					t.Errorf("a press at the start of the second row selected %v", got)
				}
			})
		})
	}
}

// A tree's node opens and closes when it is pressed anywhere before its words
// in a system look, and is selected when its words are pressed.
func TestATreesMarkIsPressedAnywhereBeforeTheWords(t *testing.T) {
	for _, c := range []struct {
		look         kvitui.Look
		words, stepX float32
	}{{kvitui.LookWindows, 44, 16}, {kvitui.LookMac, 32, 16}} {
		t.Run(c.look.String(), func(t *testing.T) {
			var tree *kvitui.Tree
			s := uitest.Open(t, uitest.Options{Look: c.look}, func(ui *kvitui.UI) unison.Paneler {
				tree = kvitui.NewTree(ui, "Accounts", kvitui.TreeNode{Label: "Savings", Children: []kvitui.TreeNode{
					{Label: "Certificates", Children: []kvitui.TreeNode{{Label: "3 years"}}}}})
				return kvitui.Sized(ui, kvitui.Px(300), kvitui.Px(200), tree)
			})
			press := func(x, y float32) { s.Screen.Click(s.Screen.PanelPoint(tree, geom.NewPoint(x, y))); s.Sync() }
			open := func(path ...int) (is bool) { s.Do(func() { is = tree.IsExpanded(path) }); return is }
			press(c.words-2, 12)
			if !open(0) {
				t.Error("a press just before the words did not open the node")
			}
			words := drawn(s)
			var left float32
			s.Do(func() { left = rootRect(tree).X })
			if got := words["Savings"].X - left; got != c.words {
				t.Errorf("the words start at %.1f, want %.1f", got, c.words)
			}
			if got := words["Certificates"].X - words["Savings"].X; got != c.stepX {
				t.Errorf("a level stands %.1f further in, want %.1f", got, c.stepX)
			}
			press(c.words+4, 12)
			if !open(0) {
				t.Error("a press on the words closed the node")
			}
			s.Do(func() {
				if got := tree.Current(); len(got) != 1 || got[0] != 0 {
					t.Errorf("a press on the words selected %v", got)
				}
			})
			press(11, 12)
			if open(0) {
				t.Error("a press at the row's start did not close the node")
			}
		})
	}
}

// A place in the sidebar that holds others opens and closes from its mark: at
// the end of the row on Windows, and before the symbol on the Mac. The place
// shown is marked as the look marks it, the Mac's ground grey whether the
// sidebar holds the keyboard or not.
func TestASidebarIsDrawnAsTheLookDrawsIt(t *testing.T) {
	for _, look := range []kvitui.Look{kvitui.LookWindows, kvitui.LookMac} {
		t.Run(look.String(), func(t *testing.T) {
			ground := lightIn(look).WindowBackground
			var work, notes *kvitui.SidebarItem
			s := uitest.Open(t, uitest.Options{Look: look}, func(ui *kvitui.UI) unison.Paneler {
				notes, work = kvitui.NewSidebarItem(ui, "Notes", "note"), kvitui.NewSidebarItem(ui, "Work", "folder")
				notes.Selected = true
				work.Add(kvitui.NewSidebarItem(ui, "Clients", "folder"))
				return kvitui.Width(ui, kvitui.Px(240), kvitui.NewSidebar(ui, notes, work))
			})
			c := lookColors(look)
			for _, focused := range []bool{false, true} {
				if focused {
					s.Do(func() { notes.RequestFocus() })
				}
				if got, want := colourAt(s, notes, 200, 6), c.SidebarLit.Over(ground); !sameColour(got, want) {
					t.Errorf("focused %v: the place shown is %s, want %s", focused, got, want)
				}
			}
			mark := colourAt(s, notes, 5, 20)
			if got, want := sameColour(mark, c.Accent.Over(ground)), look == kvitui.LookWindows; got != want {
				t.Errorf("at its start is %s, which is the accent mark: %v, want %v", mark, got, want)
			}
			var width float32
			s.Do(func() { width = work.FrameRect().Width })
			atEnd, atStart := width-24, float32(26)
			opens, not := atEnd, atStart
			if look == kvitui.LookMac {
				opens, not = atStart, atEnd
			}
			press := func(x float32) bool {
				s.Screen.Click(s.Screen.PanelPoint(work, geom.NewPoint(x, 12)))
				s.Sync()
				var open bool
				s.Do(func() { open = work.Expanded })
				return open
			}
			if !press(opens) {
				t.Errorf("a press on the mark at %.0f did not open the place", opens)
			}
			if press(opens) {
				t.Errorf("a second press on the mark at %.0f did not close it", opens)
			}
			if press(not) {
				t.Errorf("a press at %.0f, away from the mark, opened the place", not)
			}
			s.CheckNamed()
		})
	}
}

// A row grows to a control it holds where the look's row is shorter, as the
// Mac's is.
func TestARowIsAsTallAsTheControlInIt(t *testing.T) {
	for _, look := range []kvitui.Look{kvitui.LookWindows, kvitui.LookMac} {
		t.Run(look.String(), func(t *testing.T) {
			var r *kvitui.ListRow
			var choice *kvitui.Select
			s := uitest.Open(t, uitest.Options{Look: look}, func(ui *kvitui.UI) unison.Paneler {
				choice = kvitui.NewSelect(ui, "Currency", kvitui.Option{Value: "gbp", Label: "Pound"})
				r = kvitui.NewListRow(ui, kvitui.Width(ui, kvitui.Px(200), choice))
				return kvitui.Width(ui, kvitui.Px(300), r)
			})
			s.Do(func() {
				in, around := rootRect(choice), rootRect(r)
				if in.Y < around.Y || in.Bottom() > around.Bottom() {
					t.Errorf("the select at %v is cut off by its row at %v", in, around)
				}
			})
		})
	}
}

// A panel an app draws itself gets from WordInk the colour words have where it
// stands: in the Mac look white in a selected row while the list holds the
// keyboard and the grey ground's black while it does not, for a panel in the
// row and for one before a link's words; the ink's own in a row that is not
// selected, inside a button, whose ground is its own, and in every row of a
// look that leaves the words of a selected row as they are.
func TestAPanelCanAskForTheColourOfWordsWhereItStands(t *testing.T) {
	for _, look := range []kvitui.Look{kvitui.LookKvit, kvitui.LookWindows, kvitui.LookMac} {
		t.Run(look.String(), func(t *testing.T) {
			var row *kvitui.ListRow
			var inRow, inLink, inButton, inOther *unison.Panel
			var other *kvitui.Button
			s := uitest.Open(t, uitest.Options{Look: look}, func(ui *kvitui.UI) unison.Paneler {
				logo := func() *unison.Panel {
					p := unison.NewPanel()
					p.DrawCallback = func(gc *unison.Canvas, _ geom.Rect) {
						r := p.ContentRect(false)
						gc.DrawRect(r, kvitui.Color(ui.WordInk(p, kvitui.InkTextMuted)).Paint(gc, r, paintstyle.Fill))
					}
					return p
				}
				sized := func(p *unison.Panel) *unison.Panel { return kvitui.Sized(ui, kvitui.Px(12), kvitui.Px(12), p) }
				inRow, inLink, inButton, inOther = logo(), logo(), logo(), logo()
				link, press := kvitui.NewLink(ui, "Open"), kvitui.NewButton(ui, "Run")
				link.SetLead(sized(inLink))
				press.AddChild(inButton)
				row = kvitui.NewListRow(ui, sized(inRow), link, press)
				row.Label, row.Interactive, row.Selected = "Codex", true, true
				rest := kvitui.NewListRow(ui, sized(inOther))
				rest.Label = "Claude"
				other = kvitui.NewButton(ui, "Close")
				return kvitui.Width(ui, kvitui.Px(300), kvitui.Column(ui, kvitui.Px(0), row, rest, other))
			})
			own := lightIn(look).TextMuted
			held, rest := own, own
			if look == kvitui.LookMac {
				c := lookColors(look)
				held, rest = c.OnRowLit.Color, c.OnRowRest.Color
			}
			for _, state := range []struct {
				name  string
				focus func()
				want  palette.Color
			}{{"holding the keyboard", row.Focus, held}, {"away from the keyboard", other.Focus, rest}} {
				s.Do(state.focus)
				for _, p := range []struct {
					name  string
					panel *unison.Panel
					want  palette.Color
				}{{"in the row", inRow, state.want}, {"before a link's words", inLink, state.want}, {"in another row", inOther, own}} {
					if got := colourAt(s, p.panel, 6, 6); !sameColour(got, p.want) {
						t.Errorf("%s, a panel %s is drawn in %s, want %s", state.name, p.name, got, p.want)
					}
				}
				s.Do(func() {
					if got := s.UI.WordInk(inButton, kvitui.InkTextMuted); got != own {
						t.Errorf("%s, a panel in a button in the row is given %s, want %s", state.name, got, own)
					}
					if got, want := s.UI.WordInk(inOther, nil), s.UI.Theme.Tokens().TextPrimary; got != want {
						t.Errorf("a panel that names no ink is given %s, want %s", got, want)
					}
				})
			}
		})
	}
}

// A symbol button with no ground of its own, a plain select, and the words of a
// check box and of a switch stand on the ground of the row they are in, so in
// the Mac look their symbol and words are white in a selected row while the list
// holds the keyboard, as its words are, and black while it does not: at rest,
// under the pointer and switched on. So is what a switch says after its words,
// even one that is disabled where the app wrote it to be read. A button or a
// check box that cannot be pressed keeps the disabled colour, and in the
// high-contrast theme a part drawn on a solid ground of its own keeps the
// colour that shows on it.
func TestControlsWithNoGroundTakeTheColourOfWordsOnTheirRow(t *testing.T) {
	for _, theme := range []string{tokens.Light, tokens.Dark, tokens.HighContrast} {
		t.Run(theme, func(t *testing.T) {
			var row *kvitui.ListRow
			var quiet, on, off, ordinary *kvitui.IconButton
			var plain *kvitui.Select
			var other *kvitui.Button
			// Wide enough for the row to have room for everything in it.
			s := uitest.Open(t, uitest.Options{Look: kvitui.LookMac, Theme: theme, InterfaceSize: tokens.MaxInterfaceSize, Width: 2600}, func(ui *kvitui.UI) unison.Paneler {
				button := func() *kvitui.IconButton { return kvitui.NewIconButton(ui, "plus", "Add") }
				quiet, on, off, ordinary = button(), button(), button(), button()
				on.Checked, ordinary.Form = true, kvitui.Ordinary
				off.SetEnabled(false)
				plain = kvitui.NewSelect(ui, "Kind", kvitui.Option{Value: "project", Label: "Project"})
				plain.Plain = true
				archived, locked := kvitui.NewCheck(ui, "Archived"), kvitui.NewCheck(ui, "Locked")
				locked.SetEnabled(false)
				offered, bare, needed := kvitui.NewSwitch(ui, "Offered"), kvitui.NewSwitch(ui, ""), kvitui.NewSwitch(ui, "")
				offered.OffText, needed.OffText = "Later", "Needed"
				bare.Name, needed.Name = "Synced", "Kept"
				needed.SetEnabled(false)
				row = kvitui.NewListRow(ui, quiet, on, off, ordinary, plain, archived, locked, offered, bare, needed)
				row.Label, row.Interactive, row.Selected = "Codex", true, true
				other = kvitui.NewButton(ui, "Close")
				return kvitui.Width(ui, kvitui.Px(1100), kvitui.Column(ui, kvitui.Px(0), row, other))
			})
			tk := themeIn(kvitui.LookMac, theme)
			c := tokens.MacColors(theme, tk)
			shows := func(what string, p unison.Paneler, want palette.Color) {
				t.Helper()
				if pixelsOf(s, p, want) == 0 {
					t.Errorf("%s has nothing drawn in %s", what, want)
				}
			}
			// says is shows for the start of a line of words, apart from the
			// box or the track before it and from what a switch says after them.
			says := func(state, words string, want palette.Color) {
				t.Helper()
				at, ok := drawn(s)[words]
				if !ok {
					t.Fatalf("%s, %q is not drawn", state, words)
				}
				img := s.Capture()
				for y := int(at.Y); y < int(at.Bottom()); y++ {
					for x := int(at.X); x < int(at.X+at.Width/3); x++ {
						if sameColour(pixel(img, x, y), want) {
							return
						}
					}
				}
				t.Errorf("%s, %q has nothing drawn in %s", state, words, want)
			}
			for _, state := range []struct {
				name  string
				focus func()
				words palette.Color
			}{{"holding the keyboard", row.Focus, c.OnRowLit.Color}, {"away from the keyboard", other.Focus, c.OnRowRest.Color}} {
				s.Screen.MouseMove(s.Screen.PanelCenter(other), 0)
				s.Do(state.focus)
				shows(state.name+", a quiet button", quiet, state.words)
				shows(state.name+", a button that is on", on, state.words)
				shows(state.name+", a disabled button", off, tk.TextDisabled)
				shows(state.name+", an outlined button", ordinary, tk.TextPrimary)
				shows(state.name+", a plain select", plain, state.words)
				says(state.name, "Archived", state.words)
				says(state.name, "Locked", tk.TextDisabled)
				says(state.name, "Offered  Later", state.words)
				says(state.name, "Off", state.words)
				says(state.name, "Needed", state.words)

				s.Screen.MouseMove(s.Screen.PanelCenter(quiet), 0)
				under := state.words
				if c.SubtleHover.Share == 1 {
					under = tk.TextSecondary
				}
				shows(state.name+", a quiet button under the pointer", quiet, under)
				s.Screen.MouseMove(s.Screen.PanelCenter(plain), 0)
				shows(state.name+", a plain select under the pointer", plain, tk.TextPrimary)
				shows(state.name+", the ground of a plain select under the pointer", plain, tk.HoverTint)
			}
		})
	}
}
