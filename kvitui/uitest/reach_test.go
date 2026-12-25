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

// So are the buttons of a card in a region with its bar over the card's
// padding, squeezed to its least height: all but the first are scrolled out of
// sight.
func TestTheReachCheckLetsARegionAroundACardHoldMoreThanItShows(t *testing.T) {
	var region *kvitui.Region
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		region = kvitui.NewRegion(ui, kvitui.NewCard(ui, buttons(ui, 40)))
		region.Padding, region.BarOverContent, region.FitContent, region.LeastHeight = kvitui.Px(0), true, true, kvitui.Px(96)
		return kvitui.Sized(ui, kvitui.Px(300), kvitui.Px(96), region)
	})
	s.Do(func() {
		if !region.Scrolls() {
			t.Error("forty buttons in 96 px do not scroll")
		}
	})
	s.CheckReach()
}

// ownScroller is a panel of an app's own that scrolls its card itself: it has
// the size given, and the card lies in it at the card's own height, moved up
// by offset. The bar is a second child, at the place given.
type ownScroller struct {
	unison.Panel
	size   geom.Size
	card   *unison.Panel
	offset float32
	bar    *unison.Panel
	barAt  geom.Rect
	// silent has the panel name no child, as one that scrolls none does.
	silent bool
}

func newOwnScroller(size geom.Size, card *unison.Panel) *ownScroller {
	o := &ownScroller{size: size, card: card}
	o.Self = o
	o.AddChild(card)
	o.SetLayout(ownScrollerLayout{o})
	return o
}

func (o *ownScroller) ScrolledChild() *unison.Panel {
	if o.silent {
		return nil
	}
	return o.card
}

var _ kvitui.Scroller = (*ownScroller)(nil)

type ownScrollerLayout struct{ o *ownScroller }

func (l ownScrollerLayout) LayoutSizes(*unison.Panel, geom.Size) (minSize, prefSize, maxSize geom.Size) {
	return l.o.size, l.o.size, l.o.size
}

func (l ownScrollerLayout) PerformLayout(*unison.Panel) {
	_, p, _ := l.o.card.Sizes(geom.NewSize(l.o.size.Width, 0))
	l.o.card.SetFrameRect(geom.NewRect(0, -l.o.offset, l.o.size.Width, p.Height))
	if l.o.bar != nil {
		l.o.bar.SetFrameRect(l.o.barAt)
	}
}

// A panel that scrolls one of its children itself, and names it as a
// kvitui.Scroller does, is read as a scroll view: what is scrolled out of
// sight in that child is within reach, above the panel and below it, and what
// the child's own parts cut off is not. The panel itself, and its other
// children, are read as everywhere else.
func TestTheReachCheckLetsAPanelNameTheChildItScrolls(t *testing.T) {
	small := geom.NewSize(200, 120)
	drawn := geom.NewRect(4, 4, 46, 30)
	for _, c := range []struct {
		name  string
		build func(ui *kvitui.UI) unison.Paneler
		want  []string // what each problem says, in order
	}{
		{"scrolled out of sight", func(ui *kvitui.UI) unison.Paneler {
			o := newOwnScroller(small, buttons(ui, 20))
			o.offset = 200
			return o
		}, nil},
		{"the child itself takes the keyboard", func(ui *kvitui.UI) unison.Paneler {
			o := newOwnScroller(small, buttons(ui, 20))
			o.card.SetFocusable(true)
			o.offset = 200
			return o
		}, nil},
		{"cut off by its own parent in the child", func(ui *kvitui.UI) unison.Paneler {
			narrow := fixedIn(geom.NewSize(42, 40), markPanel(52, 40, drawn), geom.Point{})
			return newOwnScroller(small, kvitui.Column(ui, kvitui.SizeSpace, buttons(ui, 20), kvitui.Left(narrow)))
		}, []string{"its right 10 px cut off by"}},
		{"the panel cut off by the window", func(ui *kvitui.UI) unison.Paneler {
			return newOwnScroller(geom.NewSize(200, 4000), buttons(ui, 20))
		}, []string{"*uitest_test.ownScroller: its bottom"}},
		{"another child cut off", func(ui *kvitui.UI) unison.Paneler {
			o := newOwnScroller(small, buttons(ui, 20))
			o.bar = markPanel(52, 40, drawn)
			o.barAt = geom.NewRect(158, 0, 52, 40)
			o.AddChild(o.bar)
			return o
		}, []string{"its right 10 px cut off by"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler { return kvitui.Left(c.build(ui)) })
			defer s.Screen.Stop()
			var problems []uitest.Problem
			s.Do(func() { problems = uitest.Reach(s.Window) })
			if len(problems) != len(c.want) {
				t.Fatalf("%d problems, want %d: %v", len(problems), len(c.want), problems)
			}
			for i, want := range c.want {
				if got := problems[i].Where + ": " + problems[i].What; !strings.Contains(got, want) {
					t.Errorf("the problem is %q, want one saying %q", got, want)
				}
			}
		})
	}
}

// While such a panel names no child, it is read as any other panel is: the
// buttons past its edge are out of reach, and where the window cuts it off,
// they are reported and the panel is not.
func TestTheReachCheckReadsAPanelThatScrollsNoChildAsAnyOther(t *testing.T) {
	for _, height := range []float32{120, 4000} {
		s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
			o := newOwnScroller(geom.NewSize(200, height), buttons(ui, 40))
			o.silent = true
			return kvitui.Left(o)
		})
		var problems []uitest.Problem
		s.Do(func() { problems = uitest.Reach(s.Window) })
		if p := problemFor(problems, "Item 1"); p != "" {
			t.Errorf("%.0f px high: the first button is in sight, but: %s", height, p)
		}
		if p := problemFor(problems, "Item 40"); !strings.Contains(p, "out of sight") {
			t.Errorf("%.0f px high: the last button is past the edge, and the check says %q", height, p)
		}
		for _, p := range problems {
			if strings.Contains(p.Where, "ownScroller") {
				t.Errorf("%.0f px high: the panel is reported as a scroll view is: %s", height, p)
			}
		}
		s.Screen.Stop()
	}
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

// A menu hanging from a button that a panel scrolling its own child has out
// of sight moves with the button, as one in a region does. Once the panel
// names no child, nothing brings the button or its menu into view, and the
// menu is reported with it.
func TestTheReachCheckLetsAPopupMoveWithAChildAPanelScrolls(t *testing.T) {
	var own *ownScroller
	var last *kvitui.Button
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		column := buttons(ui, 40)
		kids := column.Children()
		last = kids[len(kids)-1].Self.(*kvitui.Button)
		own = newOwnScroller(geom.NewSize(200, 120), column)
		return kvitui.Left(own)
	})
	s.Do(func() {
		if at := last.RectToRoot(last.ContentRect(true)); at.Y < s.Window.Content().FrameRect().Bottom() {
			t.Errorf("the last button should be below the window, and is at %v", at)
		}
		s.Window.Show(&kvitui.Popup{Anchor: last, Panel: kvitui.NewButton(s.UI, "Hanging"),
			Place: func(bounds geom.Rect, size geom.Size) geom.Rect {
				return geom.NewRect(bounds.X, bounds.Bottom()-size.Height/2, size.Width, size.Height)
			}})
	})
	s.Sync()
	var named, silent []uitest.Problem
	s.Do(func() {
		named = uitest.Reach(s.Window)
		own.silent = true
		silent = uitest.Reach(s.Window)
	})
	if len(named) != 0 {
		t.Errorf("a popup beside a button scrolled out of sight was reported: %v", named)
	}
	if p := problemFor(silent, "Hanging"); !strings.Contains(p, "the window's edge") {
		t.Errorf("a popup past the window's edge, hanging from a button nothing scrolls to, gave %v", silent)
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

// drawnAt has a panel drawn larger or smaller than its own coordinates say.
func drawnAt(scale float32, p *unison.Panel) *unison.Panel {
	p.SetScale(geom.NewPoint(scale, scale))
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
// now, a scroll view, whose content may come to be there, one that text is
// typed into, which may fill its blank end, and one that a panel around it
// draws at another size. Where the control stands makes no difference: off a
// whole pixel, its box in the window has a rounding error in its size.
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
		{"blank on the left, off a whole pixel", func() *unison.Panel {
			return markPanel(52, 19, geom.NewRect(20, 4, 28, 10))
		}, geom.NewPoint(-9.7, 0.1), false},
		{"drawn on the left, off a whole pixel", func() *unison.Panel {
			return markPanel(52, 19, geom.NewRect(4, 4, 44, 10))
		}, geom.NewPoint(-9.7, 0.1), true},
		{"blank on the left, off a whole pixel far down a scroll view", func() *unison.Panel {
			row := fixedIn(geom.NewSize(42, 40), markPanel(52, 19.3, geom.NewRect(20, 4, 28, 10)), geom.NewPoint(-9.7, 0.1))
			row.SetFrameRect(geom.NewRect(0, 0, 42, 40))
			s := unison.NewScrollPanel()
			s.SetContent(fixedIn(geom.NewSize(42, 300000), row, geom.NewPoint(0, 200000.3)), behavior.Unmodified, behavior.Unmodified)
			s.SetFrameRect(geom.NewRect(0, 0, 42, 40))
			return s.AsPanel()
		}, geom.Point{}, false},
		{"blank on the left, in a panel drawn larger", func() *unison.Panel {
			p := fixedIn(geom.NewSize(42, 40), markPanel(52, 19, geom.NewRect(20, 4, 28, 10)), geom.NewPoint(-10, 0))
			p.SetScale(geom.NewPoint(1.5, 1.5))
			p.SetFrameRect(geom.NewRect(0, 0, 42, 40))
			return p
		}, geom.Point{}, true},
		{"drawn on the right, itself drawn smaller", func() *unison.Panel {
			return drawnAt(0.5, markPanel(104, 80, geom.NewRect(8, 8, 92, 60)))
		}, geom.Point{}, true},
		{"blank on the right, itself drawn smaller", func() *unison.Panel {
			return drawnAt(0.5, markPanel(104, 80, geom.NewRect(8, 8, 60, 60)))
		}, geom.Point{}, false},
		{"drawn on the right, itself drawn larger", func() *unison.Panel {
			return drawnAt(2, markPanel(26, 20, geom.NewRect(2, 2, 23, 15)))
		}, geom.Point{}, true},
		{"blank on the right, itself drawn larger", func() *unison.Panel {
			return drawnAt(2, markPanel(26, 20, geom.NewRect(2, 2, 15, 15)))
		}, geom.Point{}, false},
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
