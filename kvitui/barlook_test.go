package kvitui_test

import (
	"testing"
	"time"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/palette"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
)

var threeLooks = []kvitui.Look{kvitui.LookKvit, kvitui.LookWindows, kvitui.LookMac}

// tabRow is three tabs that touch, the first one chosen.
func tabRow(ui *kvitui.UI) []*kvitui.Tab {
	tabs := []*kvitui.Tab{kvitui.NewTab(ui, "Overview"), kvitui.NewTab(ui, "Payments"), kvitui.NewTab(ui, "Rules")}
	tabs[0].Selected = true
	return tabs
}

// A tab, a symbol button, a toolbar, a header, a status bar and the strip of a
// scroll bar have the look's sizes, at every interface size.
func TestTheBarsOfAWindowAreTheLooksOwnSize(t *testing.T) {
	for _, c := range []struct {
		look                                      kvitui.Look
		tab, button, toolbar, header, status, bar float32
	}{{kvitui.LookKvit, 30, 28, 28, 52, 22, 10}, {kvitui.LookWindows, 40, 32, 48, 48, 24, 12}, {kvitui.LookMac, 24, 28, 38, 52, 22, 15}} {
		for _, size := range []int{tokens.DefaultInterfaceSize, 2 * tokens.DefaultInterfaceSize} {
			t.Run(c.look.String(), func(t *testing.T) {
				times := float32(size) / tokens.DefaultInterfaceSize
				var tabs []*kvitui.Tab
				var button *kvitui.IconButton
				var tools *kvitui.Toolbar
				var header *kvitui.Header
				var status *kvitui.StatusBar
				var list *kvitui.Region
				s := uitest.Open(t, uitest.Options{Look: c.look, InterfaceSize: size, Width: 1400, Height: 1000}, func(ui *kvitui.UI) unison.Paneler {
					tabs = tabRow(ui)
					button = kvitui.NewIconButton(ui, "search", "Find")
					run := func() {}
					tools = kvitui.NewToolbar(ui, "Statement").Add(kvitui.ToolLeading, &kvitui.Command{Name: "Import", Symbol: "arrow-down", Run: run})
					header = kvitui.NewHeader(ui, "Ledger", kvitui.Row(ui, kvitui.Px(0), tabs[0], tabs[1], tabs[2]), button)
					status = kvitui.NewStatusBar(ui)
					status.Facts = []string{"26 payments"}
					list = kvitui.NewRegion(ui, kvitui.Height(ui, kvitui.Px(900), unison.NewPanel()))
					return kvitui.Column(ui, kvitui.SizeSpace, kvitui.FullWidth(header), kvitui.FullWidth(tools), kvitui.FullWidth(status),
						kvitui.Sized(ui, kvitui.Px(300), kvitui.Px(120), list))
				})
				s.Do(func() {
					for _, m := range []struct {
						what      string
						got, want float32
					}{
						{"a tab's height", tabs[0].FrameRect().Height, c.tab},
						{"a symbol button's width", button.FrameRect().Width, c.button},
						{"a symbol button's height", button.FrameRect().Height, c.button},
						{"a toolbar's height", tools.FrameRect().Height, c.toolbar},
						{"a header's height", header.FrameRect().Height, c.header},
						{"a status bar's height", status.FrameRect().Height, c.status},
						{"a scroll bar's width", list.Children()[1].FrameRect().Width, c.bar},
					} {
						if m.got != m.want*times {
							t.Errorf("at %d %s is %.0f, want %.0f", size, m.what, m.got, m.want*times)
						}
					}
				})
				s.CheckNamed()
				// The window gives its header the same height.
				var across *kvitui.Header
				s.Do(func() {
					across = kvitui.NewHeader(s.UI, "Ledger", nil)
					s.Window.SetHeader(across)
				})
				s.Sync()
				s.Do(func() {
					if got := across.FrameRect().Height; got != c.header*times {
						t.Errorf("at %d the window's header is %.0f tall, want %.0f", size, got, c.header*times)
					}
				})
			})
		}
	}
}

// The chosen tab is marked by a line across its foot in Kvit's own look, by a
// short pill under its words on Windows and by a grey ground on the Mac. Windows
// draws no ground under a tab the pointer is on.
func TestAChosenTabIsMarkedAsTheLookMarksIt(t *testing.T) {
	for _, look := range threeLooks {
		t.Run(look.String(), func(t *testing.T) {
			light := lightIn(look)
			ground := light.WindowBackground
			var tabs []*kvitui.Tab
			s := uitest.Open(t, uitest.Options{Look: look}, func(ui *kvitui.UI) unison.Paneler {
				tabs = tabRow(ui)
				return kvitui.Row(ui, kvitui.Px(0), tabs[0], tabs[1], tabs[2])
			})
			s.Do(func() { s.Window.SetFocus(nil) })
			var box geom.Rect
			s.Do(func() { box = tabs[0].ContentRect(false) })
			foot, side := box.Height-1.5, float32(4)
			middle := colourAt(s, tabs[0], box.CenterX(), foot)
			edge := colourAt(s, tabs[0], side, foot)
			body := colourAt(s, tabs[0], side, box.CenterY())
			if look != kvitui.LookKvit {
				c := lookColors(look)
				accent := c.Accent.Over(ground)
				lit := c.Lit.Over(ground)
				if got := sameColour(middle, accent); got != (look == kvitui.LookWindows) {
					t.Errorf("under the words is %s, the accent: %v", middle, got)
				}
				if !sameColour(body, lit) || (look == kvitui.LookWindows && !sameColour(edge, ground)) {
					t.Errorf("the ground is %s and %s at its foot, want %s", body, edge, lit)
				}
			} else if !sameColour(middle, light.Accent) || !sameColour(edge, light.Accent) {
				t.Errorf("the foot of the chosen tab is %s and %s, want the accent %s", middle, edge, light.Accent)
			}
			s.Screen.MouseMove(s.Screen.PanelPoint(tabs[1], geom.NewPoint(side, side)), 0)
			under := colourAt(s, tabs[1], side, box.CenterY())
			want := ground
			switch look {
			case kvitui.LookKvit:
				want = light.HoverTint
			case kvitui.LookMac:
				want = lookColors(look).SubtleHover.Over(ground)
			}
			if !sameColour(under, want) {
				t.Errorf("the tab under the pointer is %s, want %s", under, want)
			}
		})
	}
}

// A symbol button that is on is filled with the accent on Windows and has a
// grey ground on the Mac, and so has a toolbar's button.
func TestASymbolButtonThatIsOnIsMarkedAsTheLookMarksIt(t *testing.T) {
	for _, look := range []kvitui.Look{kvitui.LookWindows, kvitui.LookMac} {
		t.Run(look.String(), func(t *testing.T) {
			ground := lightIn(look).WindowBackground
			var on *kvitui.IconButton
			var tools *kvitui.Toolbar
			s := uitest.Open(t, uitest.Options{Look: look}, func(ui *kvitui.UI) unison.Paneler {
				on = kvitui.NewIconButton(ui, "star", "Starred")
				on.Checkable, on.Checked = true, true
				always := func() bool { return true }
				tools = kvitui.NewToolbar(ui, "Statement").Add(kvitui.ToolLeading,
					&kvitui.Command{Name: "Filter", Symbol: "filter", Run: func() {}, Checked: always},
					&kvitui.Command{Name: "Grouped", Run: func() {}, Checked: always})
				return kvitui.Column(ui, kvitui.SizeSpace, on, kvitui.Width(ui, kvitui.Px(300), tools))
			})
			s.Do(func() { s.Window.SetFocus(nil) })
			c := lookColors(look)
			want := c.Accent.Over(ground)
			if look == kvitui.LookMac {
				want = c.Lit.Over(ground)
			}
			if got := colourAt(s, on, 4, 10); !sameColour(got, want) {
				t.Errorf("a symbol button that is on is %s, want %s", got, want)
			}
			var shown []*unison.Panel
			s.Do(func() {
				for _, b := range tools.Children() {
					if !b.Hidden {
						shown = append(shown, b)
					}
				}
			})
			if len(shown) != 2 {
				t.Fatalf("the toolbar shows %d buttons, want 2", len(shown))
			}
			for _, b := range shown {
				if got := colourAt(s, b, 4, 14); !sameColour(got, want) {
					t.Errorf("a toolbar's button that is on is %s, want %s", got, want)
				}
			}
		})
	}
}

// across counts the pixels of a colour in a row of pixels across a panel.
func across(s *uitest.Session, p unison.Paneler, y float32, c palette.Color) int {
	s.Sync()
	var from geom.Point
	var width float32
	s.Do(func() { from, width = p.AsPanel().PointToRoot(geom.NewPoint(0, y)), p.AsPanel().FrameRect().Width })
	img := s.Capture()
	count := 0
	for x := range int(width) {
		if sameColour(pixel(img, int(from.X)+x, int(from.Y)), c) {
			count++
		}
	}
	return count
}

// column is a region that scrolls, and its scroll bar.
func column(ui *kvitui.UI) (*kvitui.Region, *unison.ScrollBar) {
	r := kvitui.NewRegion(ui, kvitui.Height(ui, kvitui.Px(1200), unison.NewPanel()))
	return r, r.Children()[1].Self.(*unison.ScrollBar)
}

// The handle of a Windows scroll bar is a thin line that widens when the
// pointer is on the bar, over a track with an arrow at each end. The Mac's keeps
// its width and turns darker when the pointer is on it.
func TestAScrollBarFollowsThePointerAsTheLookDrawsIt(t *testing.T) {
	for _, look := range []kvitui.Look{kvitui.LookWindows, kvitui.LookMac} {
		t.Run(look.String(), func(t *testing.T) {
			light := lightIn(look)
			var region *kvitui.Region
			var bar *unison.ScrollBar
			s := uitest.Open(t, uitest.Options{Look: look}, func(ui *kvitui.UI) unison.Paneler {
				region, bar = column(ui)
				return kvitui.Sized(ui, kvitui.Px(200), kvitui.Px(300), region)
			})
			c := lookColors(look)
			under := c.ScrollTrack.Over(light.WindowBackground)
			thin, wide := 2, 6
			if look == kvitui.LookMac {
				thin, wide = 8, 8
			}
			if got := across(s, bar, 40, c.ScrollThumb.Over(under)); got != thin {
				t.Errorf("the handle is %d wide with the pointer away, want %d", got, thin)
			}
			s.Screen.MouseMove(s.Screen.PanelPoint(bar, geom.NewPoint(6, 40)), 0)
			if look == kvitui.LookWindows {
				under = light.PopupBackground
			}
			if got := across(s, bar, 40, c.ScrollThumbHeld.Over(under)); got != wide {
				t.Errorf("the handle is %d wide with the pointer on the bar, want %d", got, wide)
			}
			s.Screen.MouseMove(s.Screen.PanelPoint(region, geom.NewPoint(20, 40)), 0)
			if got := across(s, bar, 40, c.ScrollThumb.Over(c.ScrollTrack.Over(light.WindowBackground))); got != thin {
				t.Errorf("the handle is %d wide once the pointer has left, want %d", got, thin)
			}
		})
	}
}

// The handle of a scroll bar is dragged from anywhere across the strip in a
// system look, and the arrows at the ends of a Windows one scroll by a step, on
// and on while one is held.
func TestAScrollBarIsWorkedWithThePointer(t *testing.T) {
	for _, look := range []kvitui.Look{kvitui.LookWindows, kvitui.LookMac} {
		t.Run(look.String(), func(t *testing.T) {
			var region *kvitui.Region
			var bar *unison.ScrollBar
			s := uitest.Open(t, uitest.Options{Look: look}, func(ui *kvitui.UI) unison.Paneler {
				region, bar = column(ui)
				return kvitui.Sized(ui, kvitui.Px(200), kvitui.Px(300), region)
			})
			at := func() (y float32) { s.Do(func() { _, y = region.Position() }); return y }
			point := func(x, y float32) (p geom.Point) {
				s.Do(func() { p = bar.PointToRoot(geom.NewPoint(x, y)) })
				return p
			}
			s.Screen.MouseDown(point(1, 30), unison.ButtonLeft, 0)
			s.Sync()
			if got := at(); got != 0 {
				t.Errorf("a press at the edge of the handle scrolled to %.0f", got)
			}
			s.Screen.MouseMove(point(1, 50), 0)
			s.Screen.MouseUp(point(1, 50), unison.ButtonLeft, 0)
			s.Sync()
			if got := at(); got <= 0 {
				t.Error("dragging the handle by its edge did not scroll")
			}
			if look != kvitui.LookWindows {
				return
			}
			s.Do(func() { region.ScrollTo(0) })
			s.Screen.Click(point(6, 295))
			s.Sync()
			step := at()
			if step != 30 {
				t.Errorf("a press on the arrow at the foot scrolled by %.0f, want a tenth of the view, 30", step)
			}
			s.Screen.Click(point(6, 5))
			s.Sync()
			if got := at(); got != 0 {
				t.Errorf("a press on the arrow at the top left the view at %.0f", got)
			}
			s.Screen.MouseDown(point(6, 295), unison.ButtonLeft, 0)
			s.WaitFor("the held arrow to scroll on", func() bool { return at() >= 3*step })
			s.Screen.MouseUp(point(6, 295), unison.ButtonLeft, 0)
			s.Sync()
			left := at()
			time.Sleep(150 * time.Millisecond)
			if got := at(); got != left {
				t.Errorf("the view went on from %.0f to %.0f after the arrow was let go", left, got)
			}
		})
	}
}

// The places of a breadcrumb are plain words in a system look, with the look's
// ring round the one the keyboard is on, and links in Kvit's own look.
func TestABreadcrumbsPlacesAreWordsInASystemLook(t *testing.T) {
	for _, look := range threeLooks {
		t.Run(look.String(), func(t *testing.T) {
			light := lightIn(look)
			var trail *kvitui.Breadcrumb
			s := uitest.Open(t, uitest.Options{Look: look}, func(ui *kvitui.UI) unison.Paneler {
				trail = kvitui.NewBreadcrumb(ui, kvitui.Crumb{Label: "IIIIII", ID: "a"}, kvitui.Crumb{Label: "Checking", ID: "b"})
				around := kvitui.Column(ui, kvitui.Px(0), trail)
				around.SetBorder(kvitui.Padding(ui, kvitui.SizeViewMargin))
				return around
			})
			s.Do(func() { s.Window.SetFocus(nil) })
			link := trail.Children()[0]
			want := map[kvitui.Look]palette.Color{kvitui.LookWindows: light.TextPrimary, kvitui.LookMac: light.TextSecondary}
			if ink, ok := want[look]; ok && across(s, link, 8, ink) == 0 {
				t.Errorf("no pixel of a place is in %s", ink)
			}
			before := beside(s, link)
			s.Do(func() { link.Self.(*kvitui.Link).Focus() })
			if got := !sameColour(beside(s, link), before); got != (look != kvitui.LookKvit) {
				t.Errorf("a ring round the place the keyboard is on: %v", got)
			}
		})
	}
}

// beside is the colour just before a panel, where a focus ring is drawn.
func beside(s *uitest.Session, p unison.Paneler) palette.Color {
	return colourAt(s, p, -1.5, 8)
}

// The pane a settings window shows is marked with the accent pill on Windows
// and with a grey ground on the Mac.
func TestTheSettingsPaneShownIsMarkedAsTheLookMarksIt(t *testing.T) {
	for _, look := range []kvitui.Look{kvitui.LookWindows, kvitui.LookMac} {
		t.Run(look.String(), func(t *testing.T) {
			ground := lightIn(look).PanelBackground
			var panes *kvitui.SettingsPanes
			s := uitest.Open(t, uitest.Options{Look: look}, func(ui *kvitui.UI) unison.Paneler {
				panes = kvitui.NewSettingsPanes(ui, kvitui.SettingsPane{Name: "General", Symbol: "settings"},
					kvitui.SettingsPane{Name: "Accounts", Symbol: "bank"})
				return panes
			})
			s.Do(func() { s.Window.SetFocus(nil) })
			shown := panes.Children()[0].Children()[0]
			var box geom.Rect
			s.Do(func() { box = shown.ContentRect(false) })
			c := lookColors(look)
			if got := sameColour(colourAt(s, shown, box.CenterX(), box.Height-1.5), c.Accent.Over(ground)); got != (look == kvitui.LookWindows) {
				t.Errorf("the accent under the pane's name: %v", got)
			}
			if got, want := colourAt(s, shown, 4, box.CenterY()), c.Lit.Over(ground); !sameColour(got, want) {
				t.Errorf("the ground of the pane shown is %s, want %s", got, want)
			}
		})
	}
}
