package kvitui_test

import (
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/mod"
)

// halfHidden is a window with one thing in a region between two tall blocks,
// for tests of a press on the part of it that shows.
type halfHidden struct {
	*uitest.Session
	t      *testing.T
	region *kvitui.Region
}

func openHalfHidden(t *testing.T, build func(ui *kvitui.UI) unison.Paneler) *halfHidden {
	h := &halfHidden{t: t}
	h.Session = uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		block := func() unison.Paneler {
			return kvitui.Height(ui, kvitui.Px(3000), kvitui.NewLabel(ui, "A long part"))
		}
		h.region = kvitui.NewRegion(ui, kvitui.Column(ui, kvitui.Px(20), block(), build(ui), block()))
		// The window gives its first control the focus as it opens, and a press
		// on what has the focus already moves nothing.
		return kvitui.Column(ui, kvitui.Px(20), kvitui.NewButton(ui, "First"), kvitui.Height(ui, kvitui.Px(500), h.region))
	})
	return h
}

func (h *halfHidden) position() (y float32) {
	h.Do(func() { _, y = h.region.Position() })
	return y
}

// cut scrolls the region so that its upper or lower edge cuts through the
// middle of p, and returns a point of p that shows, 4 px inside the edge.
func (h *halfHidden) cut(p unison.Paneler, upper bool) geom.Point {
	h.t.Helper()
	var at geom.Point
	h.Do(func() {
		view := h.region.RectToRoot(h.region.ContentRect(false))
		_, y := h.region.Position()
		box := p.AsPanel().RectToRoot(p.AsPanel().ContentRect(true))
		middle := box.Y + box.Height/2
		at.X = box.X + min(box.Width/2, 12)
		if upper {
			h.region.ScrollTo(y + middle - view.Y)
			at.Y = view.Y + 4
		} else {
			h.region.ScrollTo(y + middle - view.Bottom())
			at.Y = view.Bottom() - 4
		}
	})
	h.Sync()
	var box geom.Rect
	h.Do(func() { box = p.AsPanel().RectToRoot(p.AsPanel().ContentRect(true)) })
	if !at.In(box) {
		h.t.Fatalf("the edge does not cut through the control: %v is outside it, at %v", at, box)
	}
	return at
}

// eachEdge runs a test at the region's upper and lower edge.
func eachEdge(t *testing.T, test func(t *testing.T, upper bool)) {
	t.Run("upper edge", func(t *testing.T) { test(t, true) })
	t.Run("lower edge", func(t *testing.T) { test(t, false) })
}

func radioOptions(p unison.Paneler) []*unison.Panel { return p.AsPanel().Children() }

// One click on the part that shows of an option the region's edge cuts
// through chooses it, and the content stays where it is.
func TestAClickChoosesAHalfHiddenOption(t *testing.T) {
	eachEdge(t, func(t *testing.T, upper bool) {
		var group *kvitui.RadioGroup
		h := openHalfHidden(t, func(ui *kvitui.UI) unison.Paneler {
			group = kvitui.NewRadioGroup(ui, "Delivery", kvitui.RadioOption{Value: "post", Label: "By post"},
				kvitui.RadioOption{Value: "van", Label: "By van"}, kvitui.RadioOption{Value: "shop", Label: "From the shop"})
			return group
		})
		at := h.cut(radioOptions(group)[1], upper)
		was := h.position()
		h.Screen.MouseDown(at, unison.ButtonLeft, 0)
		h.Sync()
		if y := h.position(); y != was {
			t.Errorf("the press scrolled the content from %v to %v", was, y)
		}
		h.Screen.MouseUp(at, unison.ButtonLeft, 0)
		h.Sync()
		if group.Current != "van" {
			t.Errorf("one click chose %q, want van", group.Current)
		}
		if y := h.position(); y != was {
			t.Errorf("the click scrolled the content from %v to %v", was, y)
		}
	})
}

// The same for everything else that acts when the button is let go.
func TestAClickPressesAHalfHiddenControl(t *testing.T) {
	for _, c := range []struct {
		name  string
		build func(ui *kvitui.UI, did func()) (shown, pressed unison.Paneler)
	}{
		{"button", func(ui *kvitui.UI, did func()) (shown, pressed unison.Paneler) {
			b := kvitui.NewButton(ui, "Send")
			b.OnClick = did
			return b, b
		}},
		{"icon button", func(ui *kvitui.UI, did func()) (shown, pressed unison.Paneler) {
			b := kvitui.NewIconButton(ui, "pencil", "Edit")
			b.OnClick = did
			return b, b
		}},
		{"check", func(ui *kvitui.UI, did func()) (shown, pressed unison.Paneler) {
			b := kvitui.NewCheck(ui, "Gift wrap")
			b.OnChange = func(bool) { did() }
			return b, b
		}},
		{"switch", func(ui *kvitui.UI, did func()) (shown, pressed unison.Paneler) {
			b := kvitui.NewSwitch(ui, "Gift wrap")
			b.OnChange = func(bool) { did() }
			return b, b
		}},
		{"link", func(ui *kvitui.UI, did func()) (shown, pressed unison.Paneler) {
			l := kvitui.NewLink(ui, "Terms")
			l.OnActivate = did
			return l, l
		}},
		{"list row", func(ui *kvitui.UI, did func()) (shown, pressed unison.Paneler) {
			r := kvitui.NewListRow(ui, kvitui.NewLabel(ui, "Groceries"))
			r.Interactive, r.Label, r.OnActivate = true, "Groceries", did
			return r, r
		}},
		{"card", func(ui *kvitui.UI, did func()) (shown, pressed unison.Paneler) {
			c := kvitui.NewCard(ui, kvitui.NewLabel(ui, "Groceries"))
			c.Interactive, c.Label, c.OnActivate = true, "Groceries", did
			return c, c
		}},
		{"segment", func(ui *kvitui.UI, did func()) (shown, pressed unison.Paneler) {
			s := kvitui.NewSegmented(ui, "Range", kvitui.Option{Value: "day", Label: "Day"}, kvitui.Option{Value: "week", Label: "Week"})
			s.OnChoose = func(string) { did() }
			return s, s.Children()[1]
		}},
		{"chip button", func(ui *kvitui.UI, did func()) (shown, pressed unison.Paneler) {
			c := kvitui.NewChipButton(ui, "Unread")
			c.OnActivate = did
			return c, c
		}},
		{"disclosure", func(ui *kvitui.UI, did func()) (shown, pressed unison.Paneler) {
			d := kvitui.NewDisclosure(ui, "Details", kvitui.NewLabel(ui, "More"))
			d.OnToggle = func(bool) { did() }
			return d, d.Children()[0]
		}},
		{"table row", func(ui *kvitui.UI, did func()) (shown, pressed unison.Paneler) {
			table := kvitui.NewTable(ui, payments{rows: 20, columns: 2})
			table.OnRowPressed = func(int) { did() }
			return kvitui.Height(ui, kvitui.Px(200), table), table
		}},
		{"two-list chooser", func(ui *kvitui.UI, did func()) (shown, pressed unison.Paneler) {
			var items []kvitui.Option
			for i := range 20 {
				items = append(items, kvitui.Option{Value: strconv.Itoa(i), Label: "Column " + strconv.Itoa(i)})
			}
			d := kvitui.NewDualList(ui, items, nil)
			d.OnChange = func(_, _ []kvitui.Option) { did() }
			return d, d
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			eachEdge(t, func(t *testing.T, upper bool) {
				did := 0
				var pressed unison.Paneler
				h := openHalfHidden(t, func(ui *kvitui.UI) unison.Paneler {
					shown, p := c.build(ui, func() { did++ })
					pressed = p
					return shown
				})
				at := h.cut(pressed, upper)
				was := h.position()
				// A hand moves the mouse a little as it clicks.
				near := geom.NewPoint(at.X+1, at.Y)
				h.Screen.MouseDown(at, unison.ButtonLeft, 0)
				h.Screen.MouseMove(near, 0)
				h.Screen.MouseUp(near, unison.ButtonLeft, 0)
				h.Sync()
				if did != 1 {
					t.Errorf("one click acted %d times", did)
				}
				if y := h.position(); y != was {
					t.Errorf("the click scrolled the content from %v to %v", was, y)
				}
			})
		})
	}
}

// A press dragged off the control and let go there does nothing, as anywhere.
func TestAPressDraggedOffAHalfHiddenControlDoesNothing(t *testing.T) {
	eachEdge(t, func(t *testing.T, upper bool) {
		pressed := 0
		var b *kvitui.Button
		h := openHalfHidden(t, func(ui *kvitui.UI) unison.Paneler {
			b = kvitui.NewButton(ui, "Send")
			b.OnClick = func() { pressed++ }
			return b
		})
		at := h.cut(b, upper)
		off := geom.NewPoint(at.X, at.Y+100)
		if !upper {
			off.Y = at.Y - 100
		}
		h.Screen.Drag(at, off, 4)
		h.Sync()
		if pressed != 0 {
			t.Errorf("a press let go beside the button pressed it %d times", pressed)
		}
	})
}

// The keyboard still brings what it reaches into view at once: a control given
// the focus with Focus, the option an arrow goes to, and a Tab, also after a
// click that left the control half hidden.
func TestTheKeyboardBringsAHalfHiddenControlIntoView(t *testing.T) {
	eachEdge(t, func(t *testing.T, upper bool) {
		var group *kvitui.RadioGroup
		var before, after *kvitui.Button
		h := openHalfHidden(t, func(ui *kvitui.UI) unison.Paneler {
			before, after = kvitui.NewButton(ui, "Back"), kvitui.NewButton(ui, "Next")
			group = kvitui.NewRadioGroup(ui, "Delivery", kvitui.RadioOption{Value: "post", Label: "By post"},
				kvitui.RadioOption{Value: "van", Label: "By van"}, kvitui.RadioOption{Value: "shop", Label: "From the shop"})
			return kvitui.Column(ui, kvitui.Px(20), before, group, after)
		})
		inView := func(what string, p unison.Paneler) {
			t.Helper()
			h.Sync()
			h.Do(func() {
				view := h.region.RectToRoot(h.region.ContentRect(false))
				box := p.AsPanel().RectToRoot(p.AsPanel().ContentRect(true))
				if !p.AsPanel().Focused() {
					t.Errorf("%s: the control does not have the keyboard", what)
				}
				if box.Y < view.Y || box.Bottom() > view.Bottom() {
					t.Errorf("%s: the control is at %v to %v, outside the view at %v to %v", what, box.Y, box.Bottom(), view.Y, view.Bottom())
				}
			})
		}
		options := radioOptions(group)

		h.cut(before, upper)
		h.Do(before.Focus)
		inView("Focus", before)

		// From the option that was clicked, to the one past the edge.
		h.Screen.Click(h.cut(options[1], upper))
		arrow, next := unison.KeyDown, options[2]
		if upper {
			arrow, next = unison.KeyUp, options[0]
		}
		h.Screen.KeyPress(arrow, 0)
		inView("an arrow", next)

		h.Screen.Click(h.cut(options[1], upper))
		tab, mods := unison.Paneler(after), mod.None
		if upper {
			tab, mods = before, mod.Shift
		}
		h.Screen.KeyPress(unison.KeyTab, mods)
		inView("Tab", tab)
	})
}

// A double press on a tree the region's edge cuts through opens the node under
// the pointer, and a press with a small movement does not lift one.
func TestADoublePressOpensANodeOfAHalfHiddenTree(t *testing.T) {
	eachEdge(t, func(t *testing.T, upper bool) {
		var tree *kvitui.Tree
		var chosen, opened []int
		moved := 0
		h := openHalfHidden(t, func(ui *kvitui.UI) unison.Paneler {
			var nodes []kvitui.TreeNode
			for range 6 {
				nodes = append(nodes, kvitui.TreeNode{Label: "Folder"})
			}
			tree = kvitui.NewTree(ui, "Folders", nodes...)
			tree.OnChoose = func(path []int) { chosen = path }
			tree.OnActivate = func(path []int) { opened = path }
			tree.OnNodeMoved = func(_, _ []int) { moved++ }
			return tree
		})
		at := h.cut(tree, upper)
		was := h.position()
		h.Screen.MouseDown(at, unison.ButtonLeft, 0)
		h.Screen.MouseMove(geom.NewPoint(at.X+1, at.Y), 0)
		h.Screen.MouseUp(geom.NewPoint(at.X+1, at.Y), unison.ButtonLeft, 0)
		h.Sync()
		first := slices.Clone(chosen)
		if moved != 0 {
			t.Error("a press that moved by 1 px moved a node")
		}
		h.Screen.DoubleClick(at)
		h.Sync()
		if len(first) == 0 || !slices.Equal(first, opened) {
			t.Errorf("the press chose %v and the double press opened %v", first, opened)
		}
		if y := h.position(); y != was {
			t.Errorf("the presses scrolled the content from %v to %v", was, y)
		}
	})
}

// A right-click opens the menu of the row under the pointer.
func TestARightClickOnAHalfHiddenTreeIsForTheNodeUnderThePointer(t *testing.T) {
	eachEdge(t, func(t *testing.T, upper bool) {
		var tree *kvitui.Tree
		var asked geom.Point
		h := openHalfHidden(t, func(ui *kvitui.UI) unison.Paneler {
			tree = kvitui.NewTree(ui, "Folders", make([]kvitui.TreeNode, 6)...)
			ui.SetContextMenu(tree, func(where geom.Point) (string, []kvitui.MenuItem) {
				asked = where
				return "", nil
			})
			return tree
		})
		at := h.cut(tree, upper)
		var want geom.Point
		h.Do(func() { want = tree.PointFromRoot(at) })
		h.Screen.ClickWith(at, unison.ButtonRight, 0)
		h.Sync()
		if asked != want {
			t.Errorf("the menu was asked for at %v of the tree, want %v", asked, want)
		}
	})
}

// A place of the sidebar that the sidebar's edge cuts through opens at the
// first click too.
func TestAClickOpensAHalfHiddenPlace(t *testing.T) {
	eachEdge(t, func(t *testing.T, upper bool) {
		opened := -1
		var side *kvitui.Sidebar
		s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
			var items []unison.Paneler
			for i := range 60 {
				it := kvitui.NewSidebarItem(ui, "Place "+strconv.Itoa(i), "folder")
				it.OnClick = func() { opened = i }
				items = append(items, it)
			}
			side = kvitui.NewSidebar(ui, items...)
			return kvitui.Height(ui, kvitui.Px(500), side)
		})
		// Half a row down, so that both edges cut through a place.
		var at geom.Point
		var place *unison.Panel
		s.Do(func() {
			rows := side.Rows()
			side.ScrollTo(rows[0].FrameRect().Height * 2.5)
			side.ValidateLayout()
			view := side.RectToRoot(side.ContentRect(false))
			for _, row := range rows {
				box := row.RectToRoot(row.ContentRect(true))
				switch {
				case upper && box.Y < view.Y && box.Bottom() > view.Y+4:
					place, at = row, geom.NewPoint(box.X+40, (box.Bottom()+view.Y)/2)
				case !upper && box.Y < view.Bottom()-4 && box.Bottom() > view.Bottom():
					place, at = row, geom.NewPoint(box.X+40, (box.Y+view.Bottom())/2)
				}
			}
		})
		s.Sync()
		if place == nil {
			t.Fatal("no place is half hidden")
		}
		var was, is geom.Rect
		s.Do(func() { was = place.FrameRect() })
		s.Screen.Click(at)
		s.Sync()
		s.Do(func() { is = place.FrameRect() })
		if opened < 0 {
			t.Error("one click opened nothing")
		}
		if was != is {
			t.Errorf("the click moved the place from %v to %v", was, is)
		}
	})
}

// A press on a half-hidden field moves nothing while the button is held, so a
// small movement of the mouse selects no lines. The field comes into view once
// the click is over.
func TestAPressedHalfHiddenFieldComesIntoViewAfterTheClick(t *testing.T) {
	type texts struct {
		panel unison.Paneler
		edit  *unison.Field
	}
	for _, c := range []struct {
		name  string
		build func(ui *kvitui.UI) texts
	}{
		{"field", func(ui *kvitui.UI) texts {
			f := kvitui.NewField(ui)
			f.SetText("some words")
			return texts{f, f.Edit()}
		}},
		{"search field", func(ui *kvitui.UI) texts {
			f := kvitui.NewSearchField(ui)
			f.SetText("some words")
			return texts{f, f.Edit()}
		}},
		{"text area", func(ui *kvitui.UI) texts {
			a := kvitui.NewTextArea(ui)
			a.SetText(strings.Repeat("some words\n", 8))
			return texts{a, a.Edit()}
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			eachEdge(t, func(t *testing.T, upper bool) {
				var made texts
				h := openHalfHidden(t, func(ui *kvitui.UI) unison.Paneler {
					made = c.build(ui)
					return made.panel
				})
				at := h.cut(made.edit, upper)
				near := geom.NewPoint(at.X+1, at.Y)
				was := h.position()
				still := func(when string) {
					t.Helper()
					h.Sync()
					if y := h.position(); y != was {
						t.Errorf("%s scrolled the content from %v to %v", when, was, y)
					}
				}
				h.Screen.MouseDown(at, unison.ButtonLeft, 0)
				still("the press")
				h.Screen.MouseMove(near, 0)
				still("a movement of 1 px")
				var selected string
				h.Do(func() { selected = made.edit.SelectedText() })
				if len(selected) > 1 {
					t.Errorf("a click that moved by 1 px selected %q", selected)
				}
				h.Screen.MouseUp(near, unison.ButtonLeft, 0)
				still("the release")
				// The second click of a double click finds the same word.
				h.Screen.MouseDown(near, unison.ButtonLeft, 0)
				h.Screen.MouseUp(near, unison.ButtonLeft, 0)
				still("the second click")
				h.Do(func() { selected = made.edit.SelectedText() })
				if selected != "some" {
					t.Errorf("a double click selected %q, want some", selected)
				}
				h.WaitFor("the field to come into view", func() bool {
					view := h.region.RectToRoot(h.region.ContentRect(false))
					box := made.edit.RectToRoot(made.edit.ContentRect(true))
					return box.Y >= view.Y && box.Bottom() <= view.Bottom()
				})
			})
		})
	}
}

// A reader who scrolls on right after the click is not taken back to the field.
func TestAClickedFieldDoesNotUndoTheReadersScrolling(t *testing.T) {
	var f *kvitui.Field
	h := openHalfHidden(t, func(ui *kvitui.UI) unison.Paneler {
		f = kvitui.NewField(ui)
		return f
	})
	h.Screen.Click(h.cut(f.Edit(), false))
	h.Do(func() { h.region.ScrollTo(1000) })
	wait, _ := unison.DoubleClickParameters()
	time.Sleep(wait + 200*time.Millisecond)
	h.Sync()
	if y := h.position(); y != 1000 {
		t.Errorf("the content went from 1000 to %v", y)
	}
}

// A panel of an application's own stays where it is when its press gives it the
// focus with FocusPressed, and is brought into view for RequestFocus.
func TestAnAppsOwnPanelStaysWhenPressed(t *testing.T) {
	eachEdge(t, func(t *testing.T, upper bool) {
		var own *unison.Panel
		released := false
		h := openHalfHidden(t, func(ui *kvitui.UI) unison.Paneler {
			own = unison.NewPanel()
			own.SetFocusable(true)
			own.SetSizer(func(geom.Size) (minSize, prefSize, maxSize geom.Size) {
				s := geom.NewSize(200, 40)
				return s, s, s
			})
			own.MouseDownCallback = func(geom.Point, int, int, mod.Modifiers) bool {
				ui.FocusPressed(own)
				return true
			}
			own.MouseUpCallback = func(where geom.Point, _ int, _ mod.Modifiers) bool {
				released = where.In(own.ContentRect(true))
				return true
			}
			return own
		})
		at := h.cut(own, upper)
		was := h.position()
		h.Screen.Click(at)
		h.Sync()
		if !released {
			t.Error("the release missed the panel")
		}
		if y := h.position(); y != was {
			t.Errorf("the click scrolled the content from %v to %v", was, y)
		}
		h.Do(func() {
			h.Window.Window.SetFocus(nil)
			own.RequestFocus()
		})
		h.Sync()
		if h.position() == was {
			t.Error("RequestFocus left the panel half hidden")
		}
	})
}

// A label whose text can be copied takes the focus when it is pressed, and
// stays where it is too.
func TestAPressedHalfHiddenLabelStays(t *testing.T) {
	eachEdge(t, func(t *testing.T, upper bool) {
		var l *kvitui.Label
		h := openHalfHidden(t, func(ui *kvitui.UI) unison.Paneler {
			l = kvitui.NewLabel(ui, "Order 1042")
			l.Selectable = true
			return l
		})
		at := h.cut(l, upper)
		was := h.position()
		h.Screen.Click(at)
		h.Sync()
		focused := false
		h.Do(func() { focused = l.Focused() })
		if !focused {
			t.Error("the click did not select the label")
		}
		if y := h.position(); y != was {
			t.Errorf("the click scrolled the content from %v to %v", was, y)
		}
	})
}
