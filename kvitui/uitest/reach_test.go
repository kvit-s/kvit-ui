package uitest_test

import (
	"strconv"
	"strings"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/behavior"
	"github.com/richardwilkes/unison/enums/paintstyle"
)

// buttons is a column of n buttons, "Item 1" to "Item n".
func buttons(ui *kvitui.UI, n int) *unison.Panel {
	var items []unison.Paneler
	for i := range n {
		items = append(items, kvitui.Left(kvitui.NewButton(ui, "Item "+strconv.Itoa(i+1))))
	}
	return kvitui.Column(ui, kvitui.SizeSpace, items...)
}

// atFloor gives a session's window the smallest size it allows.
func atFloor(s *uitest.Session) {
	s.Do(func() {
		m := s.UI.Interface
		was := s.Window.ContentRect()
		s.Window.SetContentRect(geom.NewRect(was.X, was.Y, float32(m.WidthFloor()), float32(m.HeightFloor())))
	})
	s.Sync()
}

// problemFor is the problem reported for what is named, or "".
func problemFor(problems []uitest.Problem, name string) string {
	for _, p := range problems {
		if strings.Contains(p.Where, quoteName(name)) {
			return p.String()
		}
	}
	return ""
}

func quoteName(s string) string { return `"` + s + `"` }

// A page taller than the window, with nothing to scroll it, leaves its last
// buttons out of reach, and the check names them: the first one cut across,
// and the ones wholly below the window's edge.
func TestTheReachCheckFindsButtonsBelowTheWindowsEdge(t *testing.T) {
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler { return buttons(ui, 40) })
	atFloor(s)
	var problems []uitest.Problem
	s.Do(func() { problems = uitest.Reach(s.Window) })
	if p := problemFor(problems, "Item 1"); p != "" {
		t.Errorf("the first button is in sight, but: %s", p)
	}
	last := problemFor(problems, "Item 40")
	if !strings.HasPrefix(last, "LAY-3") || !strings.Contains(last, "out of sight") {
		t.Errorf("the last button is below the window, and the check says %q", last)
	}
	cut := 0
	for _, p := range problems {
		if strings.Contains(p.What, "its bottom") {
			cut++
		}
	}
	if cut != 1 {
		t.Errorf("%d buttons are reported cut across, want the one at the window's edge: %v", cut, problems)
	}
}

// The same buttons in a region, which scrolls, are all within reach, and so
// are the places of a sidebar that scrolls them under its foot.
func TestTheReachCheckLetsAScrollViewHoldMoreThanItShows(t *testing.T) {
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler { return kvitui.NewLabel(ui, "Body") })
	s.Do(func() {
		var places []unison.Paneler
		for i := range 40 {
			places = append(places, kvitui.NewSidebarItem(s.UI, "Folder "+strconv.Itoa(i+1), "folder"))
		}
		side := kvitui.NewSidebar(s.UI, places...)
		side.AddFooter(kvitui.NewSidebarItem(s.UI, "Trash", "trash"))
		s.Window.SetSidebar(side)
		s.Window.SetBody(kvitui.NewRegion(s.UI, buttons(s.UI, 40)))
	})
	s.Sync()
	s.CheckReach()
}

// CheckReach shrinks the window to its floor and gives it its size back,
// and a known problem keeps a screen that has one passing.
func TestCheckReachRestoresTheWindowAndTakesKnownProblems(t *testing.T) {
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler { return buttons(ui, 40) })
	var before, after geom.Rect
	s.Do(func() { before = s.Window.ContentRect() })
	s.CheckReach("LAY-3")
	s.Do(func() { after = s.Window.ContentRect() })
	if after != before {
		t.Errorf("the window is %v after the check, and was %v", after, before)
	}
}

// An action that changes what is shown passes the response check, and one
// that changes nothing gives no response, even though the press moves the
// pointer onto the button and the keyboard focus to it.
func TestTheResponseCheckTellsAnActionFromNothing(t *testing.T) {
	var copyButton, idle *kvitui.Button
	var state *kvitui.Label
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		state = kvitui.NewLabel(ui, "Not copied yet")
		copyButton = kvitui.NewButton(ui, "Copy")
		copyButton.OnClick = func() {
			state.Text = "Copied"
			state.MarkForLayoutAndRedraw()
		}
		idle = kvitui.NewButton(ui, "Send")
		return kvitui.Column(ui, kvitui.SizeSpace, state, kvitui.Left(copyButton), kvitui.Left(idle))
	})
	s.CheckResponds("pressing Copy", func() { s.Screen.Click(s.Screen.PanelCenter(copyButton)) })
	if got := s.Named("Copied"); got == nil {
		t.Fatal("pressing Copy did not change the label")
	}
	before := s.Tree()
	s.Screen.Click(s.Screen.PanelCenter(idle))
	s.Sync()
	if got := uitest.Responses(before, s.Tree()); len(got) != 0 {
		t.Errorf("a press that does nothing gave %d responses: %+v", len(got), got)
	}
}

// A popup placed past the window's edge is out of reach, while a menu
// hanging from a button that a region has scrolled out of sight is not: it
// comes into view with the button as the region is scrolled to it.
func TestTheReachCheckReadsPopupsByWhereTheyHang(t *testing.T) {
	var last *kvitui.Button
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler { return kvitui.NewLabel(ui, "Body") })
	s.Do(func() {
		column := buttons(s.UI, 40)
		s.Window.SetBody(kvitui.NewRegion(s.UI, column))
		kids := column.Children()
		last = kids[len(kids)-1].Children()[0].Self.(*kvitui.Button)
	})
	atFloor(s)
	s.Do(func() {
		if last.Words() != "Item 40" || last.RectToRoot(last.ContentRect(true)).Y < s.Window.Content().FrameRect().Bottom() {
			t.Errorf("the menu should hang from Item 40, below the window; it hangs from %q at %v", last.Words(), last.RectToRoot(last.ContentRect(true)))
		}
		s.UI.ShowMenuAt(last, geom.Rect{}, "Projects", []kvitui.MenuItem{{Text: "Open"}, {Text: "Archive"}})
	})
	s.Sync()
	var problems []uitest.Problem
	s.Do(func() { problems = uitest.Reach(s.Window) })
	if len(problems) != 0 {
		t.Errorf("a menu beside a button scrolled out of sight was reported: %v", problems)
	}
	s.Do(func() {
		tall := kvitui.NewButton(s.UI, "Tall")
		s.Window.Show(&kvitui.Popup{Panel: tall, Place: func(bounds geom.Rect, size geom.Size) geom.Rect {
			return geom.NewRect(bounds.X, bounds.Bottom()-size.Height/2, size.Width, size.Height)
		}})
	})
	s.Sync()
	s.Do(func() { problems = uitest.Reach(s.Window) })
	if p := problemFor(problems, "Tall"); !strings.Contains(p, "its bottom") || !strings.Contains(p, "the window's edge") {
		t.Errorf("a popup half past the window's bottom edge gave %v", problems)
	}
}

// markPanel is a panel with a mark drawn over the box where says, in its own
// coordinates.
func markPanel(width, height float32, where geom.Rect) *unison.Panel {
	p := unison.NewPanel()
	p.SetFocusable(true)
	p.SetLayout(&unison.FlexLayout{Columns: 1})
	p.SetSizer(func(geom.Size) (minSize, prefSize, maxSize geom.Size) {
		s := geom.NewSize(width, height)
		return s, s, s
	})
	p.SetFrameRect(geom.NewRect(0, 0, width, height))
	p.DrawCallback = func(gc *unison.Canvas, _ geom.Rect) {
		gc.DrawRect(where, unison.Black.Paint(gc, where, paintstyle.Fill))
	}
	return p
}

// fixedIn puts a panel into a box of its own size at a place in it, past the
// box's edges where the place says so.
func fixedIn(box geom.Size, child *unison.Panel, at geom.Point) *unison.Panel {
	p := unison.NewPanel()
	p.SetLayout(fixedPlace{size: box, at: at})
	p.AddChild(child)
	return p
}

type fixedPlace struct {
	size geom.Size
	at   geom.Point
}

func (l fixedPlace) LayoutSizes(*unison.Panel, geom.Size) (minSize, prefSize, maxSize geom.Size) {
	return l.size, l.size, l.size
}

func (l fixedPlace) PerformLayout(target *unison.Panel) {
	c := target.Children()[0]
	c.SetFrameRect(geom.Rect{Point: l.at, Size: c.FrameRect().Size})
}

// A control whose cut-off part is blank is all there to be read and pressed,
// as a tile is whose row is wider than the strip it is in, so it is not
// reported. One that draws there is, and so is one that draws nothing at all
// now, a scroll view, whose content may come to be there, and one that text is
// typed into, which may fill its blank end.
func TestTheReachCheckLeavesOutAControlWhoseCutPartIsBlank(t *testing.T) {
	drawn := geom.NewRect(4, 4, 30, 30)
	for _, c := range []struct {
		name  string
		child func() *unison.Panel
		at    geom.Point
		want  bool
	}{
		{"blank on the right", func() *unison.Panel { return markPanel(52, 40, drawn) }, geom.Point{}, false},
		{"blank on the left", func() *unison.Panel { return markPanel(52, 40, geom.NewRect(20, 4, 28, 30)) }, geom.NewPoint(-10, 0), false},
		{"drawn on the right", func() *unison.Panel { return markPanel(52, 40, geom.NewRect(4, 4, 46, 30)) }, geom.Point{}, true},
		{"drawn at the bottom", func() *unison.Panel { return markPanel(40, 60, geom.NewRect(4, 4, 30, 50)) }, geom.Point{}, true},
		{"nothing drawn", func() *unison.Panel { return markPanel(52, 40, geom.Rect{}) }, geom.Point{}, true},
		{"out of sight", func() *unison.Panel { return markPanel(52, 40, drawn) }, geom.NewPoint(60, 0), true},
		{"typed into, blank before the text", func() *unison.Panel {
			p := markPanel(52, 40, geom.NewRect(20, 4, 28, 30))
			p.RuneTypedCallback = func(rune) bool { return true }
			return p
		}, geom.NewPoint(-10, 0), false},
		{"typed into, blank after the text", func() *unison.Panel {
			p := markPanel(52, 40, drawn)
			p.RuneTypedCallback = func(rune) bool { return true }
			return p
		}, geom.Point{}, true},
		{"a scroll view", func() *unison.Panel {
			s := unison.NewScrollPanel()
			s.SetContent(markPanel(30, 30, drawn), behavior.Unmodified, behavior.Unmodified)
			s.SetFrameRect(geom.NewRect(0, 0, 52, 40))
			return s.AsPanel()
		}, geom.Point{}, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := uitest.Open(t, uitest.Options{}, func(*kvitui.UI) unison.Paneler {
				return kvitui.Left(fixedIn(geom.NewSize(42, 40), c.child(), c.at))
			})
			var problems []uitest.Problem
			s.Do(func() { problems = uitest.Reach(s.Window) })
			if got := len(problems) > 0; got != c.want {
				t.Errorf("reported is %v, want %v: %v", got, c.want, problems)
			}
			s.Screen.Stop()
		})
	}
}
