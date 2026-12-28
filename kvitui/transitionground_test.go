package kvitui_test

import (
	"fmt"
	"image"
	"slices"
	"testing"
	"time"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/palette"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/paintstyle"
)

// taskList is a list of rows a test changes, each built anew every time. A
// name with a "+" in front is shown as a card, which is taller than a row.
type taskList struct {
	ui   *kvitui.UI
	rows *unison.Panel
	view *kvitui.Transition
}

func newTaskList(ui *kvitui.UI, names ...string) *taskList {
	l := &taskList{ui: ui, rows: kvitui.Stack(ui, nil)}
	l.fill(names)
	l.view = kvitui.NewTransition(ui, l.rows)
	return l
}

func (l *taskList) fill(names []string) {
	l.rows.RemoveAllChildren()
	for _, name := range names {
		if name[0] == '+' {
			card := kvitui.NewCard(l.ui, kvitui.NewLabel(l.ui, name[1:]), kvitui.NewLabel(l.ui, "Ask at the desk"))
			item := kvitui.Stack(l.ui, nil, card)
			item.SetBorder(kvitui.Padding(l.ui, kvitui.SizeSpace))
			item.RefKey = name[1:]
			l.rows.AddChild(item)
			continue
		}
		row := kvitui.NewSlimRow(l.ui, name)
		// The line under a row would cross the edges the test looks at.
		row.RefKey, row.Interactive, row.Rule = name, true, false
		l.rows.AddChild(row)
	}
}

func (l *taskList) change(names ...string) { l.view.Change(func() { l.fill(names) }) }

var looks = []kvitui.Look{kvitui.LookKvit, kvitui.LookWindows, kvitui.LookMac}

// Lists in the window's body, its sidebar and a pane, none of them told what
// it stands on. The body's list reaches the line beside the sidebar and the
// round corner that Windows gives it.
func TestATransitionShowsNoGroundWhereNothingPasses(t *testing.T) {
	for _, look := range looks {
		for _, theme := range tokens.BuiltInThemes() {
			t.Run(fmt.Sprint(look, " ", theme), func(t *testing.T) {
				var lists []*taskList
				var body *unison.Panel
				m := openMovingWith(t, look, true, func(_ *moving, ui *kvitui.UI) unison.Paneler {
					for range 3 {
						lists = append(lists, newTaskList(ui, "Map", "Tent", "Lamp", "Rope"))
					}
					return unison.NewPanel()
				})
				m.SetTheme(theme)
				m.Do(func() {
					pane := kvitui.NewPane(m.UI, "Packing", lists[2].view)
					body = kvitui.Line(m.UI, nil, kvitui.Grow(lists[0].view),
						kvitui.FixedWidth(kvitui.Height(m.UI, kvitui.Px(400), pane), kvitui.Px(200)))
					body.Layout().(*kvitui.LineLayout).AlignTop = true
					m.Window.SetSidebar(lists[1].view)
					m.Window.SetBody(body)
				})
				m.Sync()
				change := func(names ...string) {
					m.Do(func() {
						for _, l := range lists {
							l.change(names...)
						}
					})
					m.Sync()
				}
				rest := m.picture()
				change("Map", "Tent", "Lamp", "Rope")
				if !alike(rest, m.picture()) {
					t.Error("a change that moves nothing changed the picture")
				}
				// A row passes the others, one opens as a card, one leaves and
				// one arrives. Until time goes by each is where it was.
				change("Tent", "+Lamp", "Map", "Stove")
				if d := difference(rest, m.picture()); d != "" {
					t.Error("before anything moved,", d)
				}
				var edge int
				m.Do(func() { edge = int(body.RectToRoot(body.ContentRect(true)).X) })
				var middle *image.RGBA
				for range 5 {
					m.pass(40 * time.Millisecond)
					middle = m.picture()
					for y := range middle.Rect.Dy() {
						if look == kvitui.LookWindows && !sameColour(pixel(rest, edge, y), pixel(middle, edge, y)) {
							t.Fatalf("the line beside the sidebar changed at %d, %d", edge, y)
						}
					}
				}
				m.pass(time.Second)
				last := m.picture()
				if alike(middle, last) {
					t.Error("nothing moved")
				}
				m.Do(func() { m.UI.Theme.SetReducedMotion(true) })
				change("Tent", "+Lamp", "Map", "Stove")
				if !alike(last, m.picture()) {
					t.Error("something of the movement stayed behind")
				}
			})
		}
	}
}

// difference says how many pixels of two pictures differ, and where the first
// is, or "" for none. It passes over the rounding of words drawn into a picture
// first, which is at most two of a channel's 255 steps.
func difference(a, b *image.RGBA) string {
	count, first := 0, ""
	for y := range a.Rect.Dy() {
		for x := range a.Rect.Dx() {
			p, q := a.RGBAAt(x, y), b.RGBAAt(x, y)
			if steps(p.R, q.R) > 2 || steps(p.G, q.G) > 2 || steps(p.B, q.B) > 2 {
				if count++; count == 1 {
					first = fmt.Sprintf("%v became %v at %d, %d", p, q, x, y)
				}
			}
		}
	}
	if count == 0 {
		return ""
	}
	return fmt.Sprintf("%d pixels changed, the first %s", count, first)
}

func steps(a, b uint8) int { return max(int(a), int(b)) - min(int(a), int(b)) }

// striped is an item with one upright stripe, at a place across it of its own.
// All the rest of it is empty, as between the words of a row.
func striped(ui *kvitui.UI, id string, height int, x float32, ink kvitui.Ink) *unison.Panel {
	p := kvitui.Height(ui, kvitui.Px(height), unison.NewPanel())
	p.RefKey = id
	p.DrawCallback = func(gc *unison.Canvas, _ geom.Rect) {
		r := geom.NewRect(x, 0, 10, p.ContentRect(true).Height)
		gc.DrawRect(r, kvitui.Color(ink.Of(ui)).Paint(gc, r, paintstyle.Fill))
	}
	return p
}

// stripes opens a window with a transition over items, and returns a function
// that says how many pixels down a stripe show its colour.
func stripes(t *testing.T, look kvitui.Look, ground kvitui.Ink, items func(ui *kvitui.UI) []unison.Paneler) (*moving, *kvitui.Transition, *unison.Panel, func(x float32, ink kvitui.Ink) int) {
	t.Helper()
	var view *kvitui.Transition
	var list *unison.Panel
	m := openMovingWith(t, look, true, func(_ *moving, ui *kvitui.UI) unison.Paneler {
		list = kvitui.Stack(ui, nil, items(ui)...)
		view = kvitui.NewTransition(ui, list)
		view.Ground = ground
		return view
	})
	return m, view, list, func(x float32, ink kvitui.Ink) int {
		var left float32
		m.Do(func() { left = view.RectToRoot(view.ContentRect(true)).X })
		return count(m.picture(), int(left+x), ink.Of(m.UI))
	}
}

func count(img image.Image, x int, c palette.Color) int {
	n := 0
	for y := range img.Bounds().Dy() {
		if sameColour(pixel(img, x, y), c) {
			n++
		}
	}
	return n
}

// The row that goes down passes one that goes up. The new list's first row is
// drawn over the other, whose stripe is not seen through it.
func TestARowOnItsWayHidesTheRowItPasses(t *testing.T) {
	for _, look := range looks {
		t.Run(look.String(), func(t *testing.T) {
			build := func(ui *kvitui.UI) []unison.Paneler {
				return []unison.Paneler{striped(ui, "a", 40, 20, kvitui.InkDanger), striped(ui, "b", 40, 60, kvitui.InkSuccess)}
			}
			m, view, list, shown := stripes(t, look, nil, build)
			change := func(first, second int) {
				m.Do(func() {
					view.Change(func() {
						items := build(m.UI)
						list.RemoveAllChildren()
						list.AddChild(items[first])
						list.AddChild(items[second])
					})
				})
				m.Sync()
			}
			change(1, 0)
			least := 40
			for range 20 {
				m.pass(10 * time.Millisecond)
				if n := shown(65, kvitui.InkSuccess); n < 39 {
					t.Fatalf("only %d of the 40 pixels of the row in front are drawn", n)
				}
				least = min(least, shown(25, kvitui.InkDanger))
			}
			if least > 20 {
				t.Errorf("%d of the 40 pixels of the row behind show at the least, through the row in front", least)
			}
			// Another change before the first is over, with new panels again.
			change(0, 1)
			change(1, 0)
			m.pass(60 * time.Millisecond)
			change(0, 1)
			m.pass(60 * time.Millisecond)
			m.pass(time.Second)
			if a, b := shown(25, kvitui.InkDanger), shown(65, kvitui.InkSuccess); a != 40 || b != 40 {
				t.Errorf("at rest %d and %d pixels of the rows show, want 40 of each", a, b)
			}
		})
	}
}

// The row that goes to the end passes in front of the others, though it is the
// last of the new list, so the reader sees it all the way.
func TestTheRowThatGoesFurthestIsInFront(t *testing.T) {
	m, view, list, shown := stripes(t, kvitui.LookKvit, nil, func(ui *kvitui.UI) []unison.Paneler {
		return []unison.Paneler{striped(ui, "a", 40, 20, kvitui.InkDanger), striped(ui, "b", 40, 60, kvitui.InkSuccess),
			striped(ui, "c", 40, 60, kvitui.InkSuccess)}
	})
	m.Do(func() { view.Change(func() { list.AddChild(list.Children()[0]) }) })
	m.Sync()
	least := 80
	for range 15 {
		m.pass(20 * time.Millisecond)
		if n := shown(25, kvitui.InkDanger); n < 39 {
			t.Fatalf("only %d of the 40 pixels of the row on its way are drawn", n)
		}
		least = min(least, shown(65, kvitui.InkSuccess))
	}
	if least > 45 {
		t.Errorf("%d of the 80 pixels of the others show at the least, through the row in front", least)
	}
}

// In a scrolled list, one end of an item's way is partly out of view. All of
// the item is drawn on the way, where there is room for it, and none of it past
// the edge of the list. The item is a row, or a row that grows on the way.
func TestAnItemIsWholeOnItsWayToOrFromTheEdgeOfAScrolledList(t *testing.T) {
	for _, c := range []struct {
		name       string
		scrolledTo float32 // where the list is scrolled to
		up         bool    // the item goes from the bottom edge to the top
		grown      int     // its height after the change
	}{{"down past the edge", 0, false, 40}, {"up from the edge", 0, true, 40}, {"up from the edge and growing", 0, true, 60},
		{"down from the top edge", 20, false, 40}} {
		for _, inside := range []bool{false, true} { // the transition inside the region, or around it
			t.Run(fmt.Sprintf("%s inside %v", c.name, inside), func(t *testing.T) {
				var view *kvitui.Transition
				var region *kvitui.Region
				var box *unison.Panel
				fill := func(ui *kvitui.UI, up bool, height int) []unison.Paneler {
					item := striped(ui, "item", height, 20, kvitui.InkDanger)
					out := []unison.Paneler{item}
					for i := range 6 {
						out = append(out, striped(ui, fmt.Sprint(i), 40, 60, kvitui.InkSuccess))
					}
					if !up { // the fourth of the rows, half in view
						out = append(out[1:4], append([]unison.Paneler{item}, out[4:]...)...)
					}
					return out
				}
				var list *unison.Panel
				m := openMovingWith(t, kvitui.LookKvit, true, func(_ *moving, ui *kvitui.UI) unison.Paneler {
					list = kvitui.Stack(ui, nil, fill(ui, !c.up, 40)...)
					var held unison.Paneler = list
					if inside {
						view = kvitui.NewTransition(ui, list)
						held = view
					}
					region = kvitui.NewRegion(ui, held)
					region.Padding = nil
					box = region.AsPanel()
					if !inside {
						view = kvitui.NewTransition(ui, region)
						box = view.AsPanel()
					}
					return kvitui.Height(ui, kvitui.Px(140), box)
				})
				m.Do(func() { region.ScrollTo(c.scrolledTo) })
				m.Sync()
				var edge geom.Rect
				m.Do(func() { edge = box.RectToRoot(box.ContentRect(true)) })
				before := m.picture()
				m.Do(func() {
					view.Change(func() {
						list.RemoveAllChildren()
						for _, p := range fill(m.UI, c.up, c.grown) {
							list.AddChild(p)
						}
					})
				})
				m.Sync()
				// The scroll bar is left out, since a longer list changes it.
				rows := image.Rect(0, 0, int(edge.Right())-20, before.Rect.Dy())
				if d := difference(before.SubImage(rows).(*image.RGBA), m.picture()); d != "" {
					t.Error("before anything moved,", d)
				}
				most := 0
				for range 15 {
					m.pass(20 * time.Millisecond)
					img, danger := m.picture(), kvitui.InkDanger.Of(m.UI)
					x, n := int(edge.X)+25, 0
					for y := range img.Rect.Dy() {
						if !sameColour(pixel(img, x, y), danger) {
							continue
						}
						if n++; y < int(edge.Y) || y >= int(edge.Bottom()) {
							t.Fatalf("the item is drawn outside the list, at %d", y)
						}
					}
					most = max(most, n)
				}
				if most < 39 { // one is shared when it stands between two
					t.Errorf("at the most %d of the item's 40 pixels were drawn on the way", most)
				}
			})
		}
	}
}

// A row whose new place is scrolled out of view goes there, past the edge of
// the list on that side, however far away the place is. It does not fade.
func TestARowThatLeavesTheViewSlidesPastTheEdge(t *testing.T) {
	for _, inside := range []bool{false, true} { // the transition inside the region, or around it
		for _, up := range []bool{false, true} {
			for _, others := range []int{12, 400} {
				t.Run(fmt.Sprintf("inside %v up %v past %d rows", inside, up, others), func(t *testing.T) {
					var view *kvitui.Transition
					var region *kvitui.Region
					var list, item *unison.Panel
					m := openMovingWith(t, kvitui.LookKvit, true, func(_ *moving, ui *kvitui.UI) unison.Paneler {
						item = striped(ui, "item", 40, 20, kvitui.InkDanger)
						list = kvitui.Stack(ui, nil)
						for i := range others {
							list.AddChild(striped(ui, fmt.Sprint(i), 40, 60, kvitui.InkSuccess))
						}
						if up {
							list.AddChildAtIndex(item, others-2)
						} else {
							list.AddChildAtIndex(item, 2)
						}
						if inside {
							view = kvitui.NewTransition(ui, list)
							region = kvitui.NewRegion(ui, view)
							region.Padding = nil
							return kvitui.Height(ui, kvitui.Px(200), region)
						}
						region = kvitui.NewRegion(ui, list)
						region.Padding = nil
						view = kvitui.NewTransition(ui, region)
						return kvitui.Height(ui, kvitui.Px(200), view)
					})
					if up {
						m.Do(func() { region.ScrollTo(float32(40 * others)) })
						m.Sync()
					}
					var edge geom.Rect
					m.Do(func() { edge = region.RectToRoot(region.ContentRect(true)) })
					danger := kvitui.InkDanger.Of(m.UI)
					// from and to are the first and the last pixel of the row
					// down the window, -1 when none of it is seen.
					where := func() (from, to int) {
						from, to = -1, -1
						img, x := m.picture(), int(edge.X)+25
						for y := range img.Rect.Dy() {
							if c := pixel(img, x, y); sameColour(c, danger) {
								if to = y; from < 0 {
									from = y
								}
							}
						}
						return from, to
					}
					before := m.picture()
					start, _ := where()
					m.Do(func() {
						view.Change(func() {
							if up {
								list.AddChildAtIndex(item, 0)
							} else {
								list.AddChild(item)
							}
						})
					})
					m.Sync()
					if d := difference(before, m.picture()); d != "" {
						t.Error("before anything moved,", d)
					}
					seen, last := 0, start
					for range 16 {
						m.pass(20 * time.Millisecond)
						from, to := where()
						if from < 0 {
							continue
						}
						if from < int(edge.Y) || to >= int(edge.Bottom()) {
							t.Fatalf("the row is drawn at %d to %d, outside the list", from, to)
						}
						// Whole, except where the edge cuts it.
						if to-from < 38 && from > int(edge.Y)+1 && to < int(edge.Bottom())-2 {
							t.Errorf("the row is drawn only from %d to %d", from, to)
						}
						if up && from > last || !up && from < last {
							t.Errorf("the row went from %d back to %d", last, from)
						}
						if from != last {
							seen++
						}
						last = from
					}
					if seen < 4 {
						t.Errorf("the row was seen at only %d places on its way", seen)
					}
					if from, _ := where(); from >= 0 {
						t.Errorf("the row is still seen at %d", from)
					}
				})
			}
		}
	}
}

// A row that was scrolled out of view comes in from the edge of the list on
// that side, solid from the start, also when it has grown out there. The first
// drawing after the change is the one before it.
func TestARowThatEntersTheViewSlidesInFromTheEdge(t *testing.T) {
	for _, inside := range []bool{false, true} { // the transition inside the region, or around it
		for _, above := range []bool{false, true} { // where the row comes from
			for _, others := range []int{12, 400} {
				for _, height := range []int{40, 60} {
					t.Run(fmt.Sprintf("inside %v from above %v past %d rows height %d", inside, above, others, height), func(t *testing.T) {
						var view *kvitui.Transition
						var region *kvitui.Region
						var list *unison.Panel
						fill := func(ui *kvitui.UI, at, height int) {
							list.RemoveAllChildren()
							for i := range others {
								list.AddChild(striped(ui, fmt.Sprint(i), 40, 60, kvitui.InkSuccess))
							}
							list.AddChildAtIndex(striped(ui, "item", height, 20, kvitui.InkDanger), at)
						}
						first, then := others, 1
						if above {
							first, then = 0, others-1
						}
						m := openMovingWith(t, kvitui.LookKvit, true, func(_ *moving, ui *kvitui.UI) unison.Paneler {
							list = kvitui.Stack(ui, nil)
							fill(ui, first, 40)
							var held unison.Paneler = list
							if inside {
								view = kvitui.NewTransition(ui, list)
								held = view
							}
							region = kvitui.NewRegion(ui, held)
							region.Padding = nil
							if inside {
								return kvitui.Height(ui, kvitui.Px(200), region)
							}
							view = kvitui.NewTransition(ui, region)
							return kvitui.Height(ui, kvitui.Px(200), view)
						})
						if above {
							m.Do(func() { region.ScrollTo(float32(40 * others)) })
							m.Sync()
						}
						var edge geom.Rect
						m.Do(func() { edge = region.RectToRoot(region.ContentRect(true)) })
						rows := image.Rect(0, 0, int(edge.Right())-20, int(edge.Bottom())+40) // without the scroll bar
						before := m.picture()
						m.Do(func() { view.Change(func() { fill(m.UI, then, height) }) })
						m.Sync()
						if d := difference(before.SubImage(rows).(*image.RGBA), m.picture()); d != "" {
							t.Error("before anything moved,", d)
						}
						var tops []int
						for range 17 {
							m.pass(20 * time.Millisecond)
							img, x := m.picture(), int(edge.X)+25
							from, n := -1, 0
							for y := range img.Rect.Dy() {
								if sameColour(pixel(img, x, y), kvitui.InkDanger.Of(m.UI)) {
									if n++; from < 0 {
										from = y
									}
								}
							}
							if from < 0 {
								continue
							}
							if cut := from <= int(edge.Y)+1 || from+n >= int(edge.Bottom())-1; n < height-1 && !cut {
								t.Errorf("only %d of the row's %d pixels are drawn at %d", n, height, from)
							}
							if from < int(edge.Y) || from+n > int(edge.Bottom()) {
								t.Errorf("the row is drawn at %d to %d, outside the list", from, from+n)
							}
							tops = append(tops, from)
						}
						if !slices.IsSortedFunc(tops, func(a, b int) int {
							if above {
								return a - b
							}
							return b - a
						}) {
							t.Errorf("the row went back and forth: %v", tops)
						}
						if n := len(slices.Compact(slices.Clone(tops))); n < 4 {
							t.Errorf("the row was seen at only %d places on its way: %v", n, tops)
						}
					})
				}
			}
		}
	}
}

// When the update scrolls a long list to its top, the rows that leave and the
// rows that come keep their distance from each other.
func TestRowsThatScrollTogetherStayApart(t *testing.T) {
	var view *kvitui.Transition
	var region *kvitui.Region
	m := openMovingWith(t, kvitui.LookKvit, true, func(_ *moving, ui *kvitui.UI) unison.Paneler {
		list := kvitui.Stack(ui, nil)
		for i := range 400 {
			row := kvitui.Height(ui, kvitui.Px(40), unison.NewPanel())
			row.RefKey = fmt.Sprint(i)
			row.DrawCallback = func(gc *unison.Canvas, _ geom.Rect) {
				r := geom.NewRect(20, 10, 10, 20)
				gc.DrawRect(r, kvitui.Color(kvitui.InkDanger.Of(ui)).Paint(gc, r, paintstyle.Fill))
			}
			list.AddChild(row)
		}
		region = kvitui.NewRegion(ui, list)
		region.Padding = nil
		view = kvitui.NewTransition(ui, region)
		return kvitui.Height(ui, kvitui.Px(200), view)
	})
	m.Do(func() { region.ScrollTo(8000) })
	m.Sync()
	var x int
	m.Do(func() { x = int(region.RectToRoot(region.ContentRect(true)).X) + 25 })
	m.Do(func() { view.Change(func() { region.ScrollTo(0) }) })
	m.Sync()
	ground := kvitui.InkWindowBackground.Of(m.UI)
	for step := range 16 {
		img, last, marks := m.picture(), -1, 0
		for y := range img.Rect.Dy() {
			if sameColour(pixel(img, x, y), ground) {
				continue
			}
			if marks++; last >= 0 && y-last > 1 && y-last < 19 {
				t.Fatalf("after %d steps two rows are %d pixels apart at %d, want 20", step, y-last-1, y)
			}
			last = y
		}
		if step == 0 && marks != 100 {
			t.Fatalf("%d pixels of the rows show at the start, want 100", marks)
		}
		m.pass(20 * time.Millisecond)
	}
}

// The panes of an app's settings have a ground of their own in a system look.
func TestATransitionInSettingsStandsOnTheirGround(t *testing.T) {
	for _, look := range looks {
		t.Run(look.String(), func(t *testing.T) {
			var list *taskList
			m := openMovingWith(t, look, true, func(_ *moving, ui *kvitui.UI) unison.Paneler {
				list = newTaskList(ui, "Map", "Tent", "Lamp")
				return kvitui.NewSettingsPanes(ui, kvitui.SettingsPane{Name: "General", Symbol: "settings", Content: list.view})
			})
			before := m.picture()
			m.Do(func() { list.change("Tent", "Lamp", "Map") })
			m.Sync()
			if d := difference(before, m.picture()); d != "" {
				t.Error("before anything moved,", d)
			}
		})
	}
}

// With a ground that can be told from the page, a row that arrives or leaves
// has as much of it as of its own stripe at every moment.
func TestTheGroundFadesWithItsItem(t *testing.T) {
	for _, arrives := range []bool{true, false} {
		t.Run(fmt.Sprintf("arrives %v", arrives), func(t *testing.T) {
			m, view, list, _ := stripes(t, kvitui.LookKvit, kvitui.InkDanger, func(ui *kvitui.UI) []unison.Paneler {
				if arrives {
					return []unison.Paneler{striped(ui, "stays", 40, 20, kvitui.InkSuccess)}
				}
				return []unison.Paneler{striped(ui, "stays", 40, 20, kvitui.InkSuccess), striped(ui, "other", 40, 60, kvitui.InkTextPrimary)}
			})
			var root geom.Rect
			m.Do(func() { root = view.RectToRoot(view.ContentRect(true)) })
			m.Do(func() {
				view.Change(func() {
					if arrives {
						list.AddChild(striped(m.UI, "other", 40, 60, kvitui.InkTextPrimary))
					} else {
						list.Children()[1].RemoveFromParent()
					}
				})
			})
			m.Sync()
			page := kvitui.InkWindowBackground.Of(m.UI)
			var shares []float64
			for range 15 {
				m.pass(20 * time.Millisecond)
				img := m.picture()
				// The first row has not changed place and shows no ground.
				if got := pixel(img, int(root.X)+45, int(root.Y)+10); !sameColour(got, page) {
					t.Fatalf("a row that stayed where it was has a ground, %s", got)
				}
				y := int(root.Y) + 50
				ground := share(pixel(img, int(root.X)+45, y), page, kvitui.InkDanger.Of(m.UI))
				// Near the stripe's far edge, since a row that leaves shrinks and
				// brings its stripe a few pixels in.
				stripe := share(pixel(img, int(root.X)+68, y), page, kvitui.InkTextPrimary.Of(m.UI))
				if d := ground - stripe; d > 0.02 || d < -0.02 {
					t.Errorf("the ground shows at %.2f of its strength and the stripe at %.2f", ground, stripe)
				}
				shares = append(shares, ground)
			}
			slices.Sort(shares)
			if part := slices.IndexFunc(shares, func(s float64) bool { return s > 0.1 && s < 0.9 }); part < 0 {
				t.Errorf("the ground was never partly there: %.2f", shares)
			}
		})
	}
}

// share is how much of ink is laid over ground to give c, by the channel in
// which the two differ most.
func share(c, ground, ink palette.Color) float64 {
	best, out := 0.0, 0.0
	cr, cg, cb := c.RGBA8()
	gr, gg, gb := ground.RGBA8()
	ir, ig, ib := ink.RGBA8()
	for _, v := range [][3]uint8{{cr, gr, ir}, {cg, gg, ig}, {cb, gb, ib}} {
		if d := float64(v[2]) - float64(v[1]); d*d > best*best {
			best, out = d, (float64(v[0])-float64(v[1]))/d
		}
	}
	return out
}

// A scroll bar that lies over the items stays in view while they move.
func TestTheGroundLeavesAScrollBarOverTheItems(t *testing.T) {
	for _, look := range looks {
		t.Run(look.String(), func(t *testing.T) {
			var view *kvitui.Transition
			var list *unison.Panel
			m := openMovingWith(t, look, true, func(_ *moving, ui *kvitui.UI) unison.Paneler {
				list = kvitui.Stack(ui, nil, striped(ui, "a", 40, 20, kvitui.InkDanger), striped(ui, "b", 40, 60, kvitui.InkSuccess),
					striped(ui, "c", 220, 20, kvitui.InkDanger))
				region := kvitui.NewRegion(ui, list)
				region.Padding, region.BarOverContent = nil, true
				view = kvitui.NewTransition(ui, region)
				return kvitui.Height(ui, kvitui.Px(180), view)
			})
			before := m.picture()
			m.Do(func() { view.Change(func() { list.AddChildAtIndex(list.Children()[1], 0) }) })
			m.Sync()
			if d := difference(before, m.picture()); d != "" {
				t.Error("before anything moved,", d)
			}
		})
	}
}
