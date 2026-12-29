package kvitui_test

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/palette"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/mod"
)

// moving is a window whose movements go by a clock the test turns.
type moving struct {
	*uitest.Session
	t     *testing.T
	start time.Time
	at    atomic.Int64

	button *kvitui.Button
	choice *kvitui.Select
	turn   *kvitui.Switch
	slider *kvitui.Slider
	tabs   []*kvitui.Tab
	saved  int // how many times the dialog's Save was pressed
	away   func()
}

func openMoving(t *testing.T, look kvitui.Look, motion bool) *moving {
	t.Helper()
	return openMovingWith(t, look, motion, func(m *moving, ui *kvitui.UI) unison.Paneler {
		m.button = kvitui.NewButton(ui, "Share")
		m.choice = kvitui.NewSelect(ui, "Size", kvitui.Option{Value: "s", Label: "Small"},
			kvitui.Option{Value: "m", Label: "Medium"}, kvitui.Option{Value: "l", Label: "Large"})
		m.choice.Choose("m")
		m.turn = kvitui.NewSwitch(ui, "Send by email")
		m.slider = kvitui.NewSlider(ui, "Volume", 0.5)
		m.tabs = []*kvitui.Tab{kvitui.NewTab(ui, "Notes"), kvitui.NewTab(ui, "Projects")}
		m.tabs[0].Selected = true
		return kvitui.Column(ui, kvitui.SizeSpaceLoose, kvitui.Left(m.button), kvitui.Left(m.choice), kvitui.Left(m.turn),
			kvitui.Left(m.slider), kvitui.Row(ui, kvitui.SizeSpace, m.tabs[0], m.tabs[1]))
	})
}

// openMovingWith is openMoving with the window's content built by the test.
func openMovingWith(t *testing.T, look kvitui.Look, motion bool, build func(m *moving, ui *kvitui.UI) unison.Paneler) *moving {
	t.Helper()
	m := &moving{t: t, start: time.Now()}
	m.Session = uitest.Open(t, uitest.Options{Look: look, Motion: motion, Width: 640, Height: 480},
		func(ui *kvitui.UI) unison.Paneler { return build(m, ui) })
	m.Do(func() { kvitui.SetClock(m.UI, func() time.Time { return m.start.Add(time.Duration(m.at.Load())) }) })
	return m
}

// pass lets time go by and draws the window again.
func (m *moving) pass(d time.Duration) {
	m.at.Add(int64(d))
	m.Do(func() { m.Window.MarkForRedraw() })
	m.Sync()
}

// settled waits for the window to be done with the popups that moved.
func (m *moving) settled() {
	m.WaitFor("the popups to be in their place or gone", func() bool { return kvitui.Passing(m.Window) == 0 })
	m.Sync()
}

// picture is the window as it is drawn now.
func (m *moving) picture() *image.RGBA {
	m.t.Helper()
	c := m.Capture()
	out := image.NewRGBA(image.Rect(0, 0, c.Bounds().Dx(), c.Bounds().Dy()))
	draw.Draw(out, out.Rect, c, c.Bounds().Min, draw.Src)
	return out
}

// middle is the middle of a panel in the window.
func (m *moving) middle(p unison.Paneler) geom.Point {
	var at geom.Point
	m.Do(func() { at = p.AsPanel().RectToRoot(p.AsPanel().ContentRect(true)).Center() })
	return at
}

// The surfaces that move, each shown from the window's own controls.
var surfacesThatMove = []string{"dialog", "menu", "submenu", "select", "popover", "hover card", "toast", "tip"}

// show opens one of the surfaces and notes what takes it away.
func (m *moving) show(what string) {
	m.t.Helper()
	passive := func(p unison.Paneler) {
		m.Do(func() {
			m.away = m.Window.Show(&kvitui.Popup{Panel: p, Place: kvitui.PlaceBelow(m.UI, m.button), Anchor: m.button, Passive: true})
		})
	}
	switch what {
	case "dialog":
		m.Do(func() {
			d := kvitui.NewDialog(m.UI, "Save changes?")
			d.Detail, d.ConfirmText = "Your changes will be lost if you do not save them.", "Save"
			d.OnAccept = func() { m.saved++ }
			d.Open(m.Window)
			m.away = d.Close
		})
	case "menu", "submenu":
		m.Do(func() {
			m.away = m.UI.ShowMenu(m.button, "Share", []kvitui.MenuItem{{Text: "Copy link"}, {Text: "Export",
				Items: []kvitui.MenuItem{{Text: "As a picture"}, {Text: "As a document"}}}})
		})
		m.Sync()
		if what == "submenu" {
			m.Screen.KeyPress(unison.KeyDown, mod.None)
			m.Screen.KeyPress(unison.KeyDown, mod.None)
			m.Screen.KeyPress(unison.KeyRight, mod.None)
			m.Do(func() {
				if n := len(m.Window.Popups()); n != 2 {
					m.t.Fatalf("%d menus are open, want a menu and its submenu", n)
				}
				m.away = m.Window.Popups()[1].OnEscape
			})
		}
	case "select":
		m.Screen.Click(m.middle(m.choice))
		m.Do(func() { m.away = m.Window.Popups()[0].OnEscape })
	case "popover":
		m.Do(func() {
			p := kvitui.NewPopover(m.UI, "Sharing", kvitui.NewButton(m.UI, "Done"))
			p.Open(m.button, kvitui.PlaceBelow(m.UI, m.button))
			m.away = p.Close
		})
	case "hover card":
		passive(kvitui.NewHoverCard(m.UI, kvitui.NewLabel(m.UI, "Shared with three people")))
	case "toast":
		passive(kvitui.NewToast(m.UI, "The link was copied"))
	case "tip":
		m.Do(func() {
			p := kvitui.NewTip(m.UI, "share", "New here", "Press Share to send a copy to someone else.")
			p.ShowBeside(m.button)
			m.away = m.Window.Popups()[0].Panel.AsPanel().Self.(*kvitui.Tip).CloseForTest
		})
	}
	m.Sync()
}

func alike(a, b *image.RGBA) bool { return bytes.Equal(a.Pix, b.Pix) }

// A surface on its way into the window is drawn otherwise than in its place,
// and once it is there it is drawn exactly as it is with motion reduced, which
// shows it there at once.
func TestASurfaceComesInAsItsLookMovesIt(t *testing.T) {
	atOnce := map[string]bool{ // the Mac opens its menus at once, and a message over the window
		"macOS menu": true, "macOS submenu": true, "macOS select": true, "macOS hover card": true, "macOS toast": true,
	}
	for _, look := range []kvitui.Look{kvitui.LookKvit, kvitui.LookWindows, kvitui.LookMac} {
		for _, what := range surfacesThatMove {
			name := fmt.Sprintf("%s %s", look, what)
			var still, first, partly, after *image.RGBA
			t.Run(name+", motion reduced", func(t *testing.T) {
				m := openMoving(t, look, false)
				m.show(what)
				still = m.picture()
			})
			t.Run(name, func(t *testing.T) {
				m := openMoving(t, look, true)
				m.show(what)
				first = m.picture()
				m.pass(40 * time.Millisecond)
				partly = m.picture()
				m.pass(time.Second)
				m.settled()
				after = m.picture()
				moves := !atOnce[name]
				if alike(first, still) == moves {
					t.Errorf("as it is shown, it is drawn in its place: %v, want %v", alike(first, still), !moves)
				}
				if alike(partly, still) == moves && what != "popover" {
					t.Errorf("40 ms later it is drawn in its place: %v, want %v", alike(partly, still), !moves)
				}
				if !alike(after, still) {
					t.Error("once it is in its place it is not drawn as it is with motion reduced")
				}
			})
		}
	}
}

// A surface taken away is gone from the window at once, for the pointer, the
// keys and a screen reader, while it is still drawn on its way out; then the
// window is as it was.
func TestASurfaceTakenAwayIsGoneAtOnceAndFades(t *testing.T) {
	for _, look := range []kvitui.Look{kvitui.LookKvit, kvitui.LookWindows, kvitui.LookMac} {
		for _, what := range surfacesThatMove {
			name := fmt.Sprintf("%s %s", look, what)
			var gone *image.RGBA
			t.Run(name+", motion reduced", func(t *testing.T) {
				m := openMoving(t, look, false)
				m.show(what)
				m.Do(func() { m.away() })
				m.Sync()
				gone = m.picture()
			})
			t.Run(name, func(t *testing.T) {
				m := openMoving(t, look, true)
				m.show(what)
				m.pass(time.Second)
				m.settled()
				var open int
				m.Do(func() {
					open = len(m.Window.Popups())
					m.away()
					if n := len(m.Window.Popups()); n != open-1 {
						t.Errorf("%d popups are still in the window, want %d", n, open-1)
					}
				})
				m.Sync()
				m.pass(40 * time.Millisecond)
				if alike(m.picture(), gone) {
					t.Error("40 ms after it was taken away, it is not drawn any more")
				}
				m.pass(time.Second)
				m.settled()
				if !alike(m.picture(), gone) {
					t.Error("once it is gone the window is not drawn as it is with motion reduced")
				}
			})
		}
	}
}

// A dialog takes a press on one of its buttons from the moment it is shown,
// wherever its drawing has got to (FDB-6).
func TestADialogTakesAPressWhileItComesIn(t *testing.T) {
	for _, look := range []kvitui.Look{kvitui.LookKvit, kvitui.LookWindows, kvitui.LookMac} {
		t.Run(look.String(), func(t *testing.T) {
			m := openMoving(t, look, true)
			m.show("dialog")
			var save *kvitui.Button
			m.Do(func() { save = m.Window.Popups()[0].Panel.AsPanel().Self.(*kvitui.Dialog).ConfirmButton() })
			m.Screen.Click(m.middle(save))
			if m.saved != 1 {
				t.Errorf("a press on Save as the dialog came in ran it %d times, want once", m.saved)
			}
		})
	}
}

// In Kvit's own look a popup grows out of what it opened from: as wide as that
// at first and beside it, from the point pressed for a context menu, and from
// the line it belongs to for a submenu.
func TestAPopupGrowsOutOfWhatOpenedIt(t *testing.T) {
	box := func(x, y, w, h float32) geom.Rect { return geom.NewRect(x, y, w, h) }
	for _, c := range []struct {
		what         string
		popup, from  geom.Rect
		first, later geom.Rect // as it starts, and halfway
	}{
		{"a menu under its button", box(100, 60, 200, 300), box(100, 32, 80, 28), box(100, 60, 80, 28), box(100, 60, 140, 164)},
		{"a menu above its button", box(100, 60, 200, 300), box(100, 360, 80, 28), box(100, 332, 80, 28), box(100, 196, 140, 164)},
		{"a menu that ends where its button does", box(100, 60, 200, 300), box(220, 32, 80, 28), box(220, 60, 80, 28), box(160, 60, 140, 164)},
		{"a select's list", box(100, 60, 200, 300), box(100, 32, 200, 28), box(100, 60, 200, 28), box(100, 60, 200, 164)},
		{"a context menu", box(100, 60, 200, 300), box(100, 60, 0, 0), box(100, 60, 0, 0), box(100, 60, 100, 150)},
		{"a context menu moved in from the window's edge", box(100, 60, 200, 300), box(250, 60, 0, 0), box(250, 60, 0, 0), box(175, 60, 100, 150)},
		{"a submenu", box(300, 60, 200, 300), box(100, 80, 200, 24), box(300, 80, 24, 24), box(300, 70, 112, 162)},
		{"a popover far from its button", box(100, 60, 200, 300), box(500, 400, 80, 28), box(100, 60, 200, 300), box(100, 60, 200, 300)},
		{"a popover over the page it belongs to", box(100, 60, 200, 300), box(0, 0, 640, 480), box(100, 60, 200, 300), box(100, 60, 200, 300)},
	} {
		near := func(a, b geom.Rect) bool {
			const most = 0.01
			for _, d := range []float32{a.X - b.X, a.Y - b.Y, a.Width - b.Width, a.Height - b.Height} {
				if d > most || d < -most {
					return false
				}
			}
			return true
		}
		for _, at := range []struct {
			share float32
			want  geom.Rect
		}{{0, c.first}, {0.5, c.later}, {1, c.popup}} {
			if got := kvitui.GrownFrame(c.popup, c.from, at.share); !near(got, at.want) {
				t.Errorf("%s is drawn in %v when it has grown %v of the way, want %v", c.what, got, at.share, at.want)
			}
		}
	}
}

// A context menu is drawn at the point pressed first and spreads from there,
// in the window as well.
func TestAContextMenuSpreadsFromThePointPressed(t *testing.T) {
	var target *unison.Panel
	m := openMovingWith(t, kvitui.LookKvit, true, func(_ *moving, ui *kvitui.UI) unison.Paneler {
		target = unison.NewPanel()
		target.SetSizer(func(geom.Size) (geom.Size, geom.Size, geom.Size) {
			size := geom.NewSize(500, 400)
			return size, size, size
		})
		ui.SetContextMenu(target, func(geom.Point) (string, []kvitui.MenuItem) {
			return "Draft", []kvitui.MenuItem{{Text: "Copy link"}, {Text: "Rename…"}, {Text: "Move to another folder"}}
		})
		return target
	})
	before := m.picture()
	at := m.middle(target)
	m.Screen.MouseDown(at, unison.ButtonRight, mod.None)
	m.Screen.MouseUp(at, unison.ButtonRight, mod.None)
	m.Sync()
	m.picture() // the first frame, from which its time counts
	var last image.Rectangle
	for _, since := range []time.Duration{40, 40, 200} {
		m.pass(since * time.Millisecond)
		now := changed(before, m.picture())
		// Its corner may be a pixel off while it is drawn smaller.
		moved := now.Min.Sub(last.Min)
		stays := last.Empty() || max(moved.X, -moved.X, moved.Y, -moved.Y) <= 1
		if now.Empty() || !stays || now.Dx() <= last.Dx() || now.Dy() <= last.Dy() {
			t.Errorf("%v ms later the menu is drawn in %v, after %v: want it to spread from its corner", int(since), now, last)
		}
		last = now
	}
}

// changed is the part of a picture that differs from another.
func changed(a, b *image.RGBA) (r image.Rectangle) {
	for y := a.Rect.Min.Y; y < a.Rect.Max.Y; y++ {
		for x := a.Rect.Min.X; x < a.Rect.Max.X; x++ {
			if a.RGBAAt(x, y) != b.RGBAAt(x, y) {
				r = r.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return r
}

// What moves in a control moves in its look's time: the knob of a switch goes
// to the other end of its track, and back from where it is when the switch is
// pressed again on the way; with motion reduced it is there at once.
func TestASwitchsKnobMovesInALooksTime(t *testing.T) {
	for _, look := range []kvitui.Look{kvitui.LookWindows, kvitui.LookMac} {
		var off, on *image.RGBA
		t.Run(look.String()+", motion reduced", func(t *testing.T) {
			m := openMoving(t, look, false)
			off = m.picture()
			m.Do(func() { m.turn.Checked = true; m.turn.MarkForRedraw() })
			on = m.picture()
		})
		t.Run(look.String(), func(t *testing.T) {
			m := openMoving(t, look, true)
			if !alike(m.picture(), off) {
				t.Fatal("at rest the switch is not drawn as it is with motion reduced")
			}
			m.Do(func() { m.turn.Checked = true; m.turn.MarkForRedraw() })
			m.Sync()
			m.pass(30 * time.Millisecond)
			if alike(m.picture(), on) {
				t.Error("30 ms after the switch was turned on its knob is at the end of the track")
			}
			m.Do(func() { m.turn.Checked = false; m.turn.MarkForRedraw() })
			m.Sync()
			if alike(m.picture(), off) {
				t.Error("turned off again on the way, its knob went back at once")
			}
			m.pass(time.Second)
			if !alike(m.picture(), off) {
				t.Error("a second later the switch is not drawn off")
			}
			m.Do(func() { m.turn.Checked = true; m.turn.MarkForRedraw() })
			m.Sync()
			m.pass(time.Second)
			if !alike(m.picture(), on) {
				t.Error("a second after it was turned on the switch is not drawn on")
			}
		})
	}
}

// The mark under the chosen tab grows in Windows' look, from a quarter of its
// width.
func TestTheMarkUnderAChosenTabGrows(t *testing.T) {
	choose := func(m *moving) {
		m.Do(func() {
			m.tabs[0].Selected, m.tabs[1].Selected = false, true
			m.Window.MarkForRedraw()
		})
		m.Sync()
	}
	var still *image.RGBA
	t.Run("motion reduced", func(t *testing.T) {
		m := openMoving(t, kvitui.LookWindows, false)
		choose(m)
		still = m.picture()
	})
	t.Run("moving", func(t *testing.T) {
		m := openMoving(t, kvitui.LookWindows, true)
		m.Sync()
		choose(m)
		if alike(m.picture(), still) {
			t.Error("the mark is as wide as it will be as soon as the tab is chosen")
		}
		m.pass(time.Second)
		if !alike(m.picture(), still) {
			t.Error("a second later the tab is not drawn as it is with motion reduced")
		}
	})
}

// The scroll bar of Windows' look widens only when the pointer has stayed on it
// a moment, so the pointer can cross it on its way elsewhere, and narrows again
// a moment after the pointer left.
func TestAWindowsScrollBarWaitsBeforeItWidens(t *testing.T) {
	var at atomic.Int64
	start := time.Now()
	var bar *unison.ScrollBar
	s := uitest.Open(t, uitest.Options{Look: kvitui.LookWindows, Motion: true, Width: 400, Height: 300}, func(ui *kvitui.UI) unison.Paneler {
		kvitui.SetClock(ui, func() time.Time { return start.Add(time.Duration(at.Load())) })
		region, b := column(ui)
		bar = b
		return kvitui.Sized(ui, kvitui.Px(200), kvitui.Px(300), region)
	})
	s.Sync()
	var strip geom.Rect
	s.Do(func() { strip = bar.RectToRoot(bar.ContentRect(true)) })
	// wide is how many pixels across the strip differ from its ground on a
	// row through the handle.
	wide := func(after time.Duration) int {
		at.Add(int64(after))
		s.Do(func() { s.Window.MarkForRedraw() })
		c := s.Capture()
		y := int(strip.Y) + 40
		ground, n := c.At(int(strip.X)-4, y), 0
		for x := int(strip.X); x < int(strip.Right()); x++ {
			if c.At(x, y) != ground {
				n++
			}
		}
		return n
	}
	thin := wide(0)
	s.Screen.MouseMove(strip.Center(), mod.None)
	if got := wide(0); got != thin {
		t.Errorf("as the pointer comes onto the bar it is drawn on %d pixels, want the %d at rest", got, thin)
	}
	if got := wide(390 * time.Millisecond); got != thin {
		t.Errorf("390 ms later it is drawn on %d pixels, want the %d at rest", got, thin)
	}
	full := wide(200 * time.Millisecond)
	if full <= thin {
		t.Errorf("590 ms after the pointer came it is drawn on %d pixels, no more than the %d at rest", full, thin)
	}
	s.Screen.MouseMove(geom.NewPoint(strip.X-100, strip.CenterY()), mod.None)
	if got := wide(490 * time.Millisecond); got != full {
		t.Errorf("490 ms after the pointer left it is drawn on %d pixels, want the %d it had", got, full)
	}
	if got := wide(200 * time.Millisecond); got != thin {
		t.Errorf("690 ms after the pointer left it is drawn on %d pixels, want the %d at rest", got, thin)
	}
}

// A section takes as long to open and to close as its look gives it: in
// Windows' look longer to open than to close, and in Kvit's own look 140 ms
// either way.
func TestASectionOpensInItsLooksTime(t *testing.T) {
	for _, c := range []struct {
		look        kvitui.Look
		opens, shut time.Duration
	}{
		{kvitui.LookKvit, 140 * time.Millisecond, 140 * time.Millisecond},
		{kvitui.LookWindows, 333 * time.Millisecond, 167 * time.Millisecond},
		{kvitui.LookMac, 250 * time.Millisecond, 250 * time.Millisecond},
	} {
		t.Run(c.look.String(), func(t *testing.T) {
			var at atomic.Int64
			start := time.Now()
			var d *kvitui.Disclosure
			s := uitest.Open(t, uitest.Options{Look: c.look, Motion: true, Width: 400, Height: 300}, func(ui *kvitui.UI) unison.Paneler {
				kvitui.SetClock(ui, func() time.Time { return start.Add(time.Duration(at.Load())) })
				d = kvitui.NewDisclosure(ui, "Details", kvitui.NewLabel(ui, "What it holds"))
				return kvitui.Column(ui, kvitui.SizeSpace, d)
			})
			height := func() (h float32) {
				s.Do(func() { h = d.FrameRect().Height })
				return h
			}
			// reaches waits for the height to come to one, which it does only
			// once its time has gone by.
			reaches := func(what string, open bool, takes time.Duration) {
				from := height()
				s.Do(func() { d.SetExpanded(open) })
				at.Add(int64(takes - 20*time.Millisecond))
				s.WaitFor(what+" to have started", func() bool { return d.FrameRect().Height != from })
				near := height()
				at.Add(int64(40 * time.Millisecond))
				s.WaitFor(what+" to be over", func() bool { return !kvitui.Moving(d) })
				if end := height(); end == near {
					t.Errorf("%s is over 20 ms before its time", what)
				}
			}
			reaches("opening", true, c.opens)
			reaches("closing", false, c.shut)
		})
	}
}

func TestDisclosureMarkTurnsAndReverses(t *testing.T) {
	var mark *kvitui.DisclosureMark
	m := openMovingWith(t, kvitui.LookKvit, true, func(_ *moving, ui *kvitui.UI) unison.Paneler {
		mark = kvitui.NewDisclosureMark(ui)
		return kvitui.Left(mark)
	})
	closed := m.picture()
	m.Do(func() { mark.SetExpanded(true) })
	m.pass(30 * time.Millisecond)
	m.WaitFor("the chevron to turn", func() bool { return mark.TurnForTest() > 0 })
	turning := m.picture()
	var from float32
	m.Do(func() {
		from = mark.TurnForTest()
		mark.SetExpanded(false)
	})
	if from >= 1 || alike(closed, turning) || !alike(turning, m.picture()) {
		t.Fatalf("the chevron skipped part of the turn or jumped on reversal at %f", from)
	}
	m.pass(30 * time.Millisecond)
	m.WaitFor("the chevron to turn back", func() bool { return mark.TurnForTest() < from })
	m.pass(110 * time.Millisecond)
	m.WaitFor("the chevron to close", func() bool { return mark.TurnForTest() == 0 })
	if !alike(closed, m.picture()) {
		t.Fatal("the chevron didn't return to its original position")
	}
	m.Do(func() {
		m.UI.Theme.SetReducedMotion(true)
		mark.SetExpanded(true)
		if mark.TurnForTest() != 1 {
			t.Error("reduced motion left the chevron partway open")
		}
	})
	m.Sync()
	if open := m.picture(); alike(open, closed) || alike(open, turning) {
		t.Fatal("the open chevron needs to differ from both earlier frames")
	}
}

// The ground of a button changes its colour when the pointer comes, goes or
// presses over 120 ms in Kvit's own look, and over 83 ms in Windows', as
// WinUI's BrushTransition has it. What WinUI gives no transition changes at
// once in Windows' look, and so does a button in the Mac's.
func TestAButtonsGroundFades(t *testing.T) {
	controls := []struct {
		name  string
		build func(ui *kvitui.UI) (shown, pointed unison.Paneler)
		fades bool // in Windows' look
	}{
		{"button", func(ui *kvitui.UI) (unison.Paneler, unison.Paneler) {
			b := kvitui.NewButton(ui, "Share")
			return b, b
		}, true},
		{"accent button", func(ui *kvitui.UI) (unison.Paneler, unison.Paneler) {
			b := kvitui.NewButton(ui, "Share")
			b.Form = kvitui.ButtonPrimary
			return b, b
		}, true},
		{"symbol button", func(ui *kvitui.UI) (unison.Paneler, unison.Paneler) {
			b := kvitui.NewIconButton(ui, "gear", "Settings")
			return b, b
		}, true},
		{"stepper's button", func(ui *kvitui.UI) (unison.Paneler, unison.Paneler) {
			s := kvitui.NewStepper(ui, "Copies", 1, 9)
			return s, s.Children()[2]
		}, true},
		{"split button", func(ui *kvitui.UI) (unison.Paneler, unison.Paneler) {
			b := kvitui.NewSplitButton(ui, &kvitui.Command{Name: "Save", Run: func() {}},
				&kvitui.Command{Name: "Save a copy", Run: func() {}})
			return b, b.Children()[0]
		}, false},
		{"select", func(ui *kvitui.UI) (unison.Paneler, unison.Paneler) {
			c := kvitui.NewSelect(ui, "Size", kvitui.Option{Value: "s", Label: "Small"})
			return c, c
		}, false},
		{"chip", func(ui *kvitui.UI) (unison.Paneler, unison.Paneler) {
			c := kvitui.NewChipButton(ui, "3 drafts")
			return c, c
		}, true},
		{"tab", func(ui *kvitui.UI) (unison.Paneler, unison.Paneler) {
			c := kvitui.NewTab(ui, "Drafts")
			return c, c
		}, false},
		{"compact select", func(ui *kvitui.UI) (unison.Paneler, unison.Paneler) {
			c := kvitui.NewSelect(ui, "Size", kvitui.Option{Value: "s", Label: "Small"})
			c.Compact = true
			return c, c
		}, true},
	}
	// How long a ground takes in Kvit's own look, and in Windows'.
	lengths := map[kvitui.Look]time.Duration{kvitui.LookKvit: 120 * time.Millisecond, kvitui.LookWindows: 83 * time.Millisecond}
	for _, look := range []kvitui.Look{kvitui.LookKvit, kvitui.LookWindows, kvitui.LookMac} {
		for _, c := range controls {
			t.Run(fmt.Sprintf("%s look, %s", look, c.name), func(t *testing.T) {
				open := func(t *testing.T, motion bool) (*moving, geom.Point) {
					var pointed unison.Paneler
					m := openMovingWith(t, look, motion, func(_ *moving, ui *kvitui.UI) unison.Paneler {
						var shown unison.Paneler
						shown, pointed = c.build(ui)
						return kvitui.Left(shown)
					})
					return m, m.middle(pointed)
				}
				// What is done to the button, one after the other.
				steps := []struct {
					what string
					do   func(m *moving, at geom.Point)
				}{
					{"the pointer came", func(m *moving, at geom.Point) { m.Screen.MouseMove(at, mod.None) }},
					{"it was pressed", func(m *moving, at geom.Point) { m.Screen.MouseDown(at, unison.ButtonLeft, mod.None) }},
					{"the pointer was let go of beside it", func(m *moving, _ geom.Point) {
						m.Screen.MouseMove(geom.NewPoint(away, away), mod.None)
						m.Screen.MouseUp(geom.NewPoint(away, away), unison.ButtonLeft, mod.None)
					}},
				}
				var want []*image.RGBA
				t.Run("motion reduced", func(t *testing.T) {
					m, at := open(t, false)
					want = append(want, m.picture())
					for _, step := range steps {
						step.do(m, at)
						want = append(want, m.picture())
					}
				})
				m, at := open(t, true)
				if !alike(m.picture(), want[0]) {
					t.Fatal("at rest it is not drawn as it is with motion reduced")
				}
				// Each of these fades in Kvit's look, but for the field a select
				// is, whose ground does not answer the pointer there.
				fades := look == kvitui.LookKvit && c.name != "select" || c.fades && look == kvitui.LookWindows
				for i, step := range steps {
					step.do(m, at)
					m.Sync()
					m.pass(40 * time.Millisecond)
					// A press leaves some of them as they are under the pointer.
					changes := !alike(want[i], want[i+1])
					if there := alike(m.picture(), want[i+1]); there && fades && changes {
						t.Errorf("40 ms after %s the button is drawn as it will stay", step.what)
					} else if !there && !fades {
						t.Errorf("40 ms after %s the button is not drawn as it is with motion reduced", step.what)
					}
					m.pass(max(0, lengths[look]-30*time.Millisecond))
					if !alike(m.picture(), want[i+1]) {
						t.Errorf("once %s and its time is over the button is not drawn as it is with motion reduced", step.what)
					}
				}
			})
		}
	}
}

// away is how far from the window's top left corner, both ways, the pointer is
// on nothing.
const away = 2

// Between its two colours a button's ground is a colour of each in part, and a
// pointer that leaves on the way sends it back from the colour it had come to.
func TestAFadingGroundGoesBackFromWhereItIs(t *testing.T) {
	m := openMoving(t, kvitui.LookWindows, true)
	ground := func() palette.Color { return colourAt(m.Session, m.button, 5, 16) }
	at := m.middle(m.button)
	rest := ground()
	m.Screen.MouseMove(at, mod.None)
	m.Sync()
	m.pass(60 * time.Millisecond)
	part := ground()
	m.Screen.MouseMove(geom.NewPoint(away, away), mod.None)
	m.Sync()
	if got := ground(); got != part {
		t.Errorf("as the pointer leaves the ground goes from %s to %s at once", part, got)
	}
	m.pass(90 * time.Millisecond)
	if got := ground(); got != rest {
		t.Errorf("90 ms later the ground is %s, want %s", got, rest)
	}
	m.Screen.MouseMove(at, mod.None)
	m.Sync()
	m.pass(90 * time.Millisecond)
	if full := ground(); !(full.B < part.B && part.B < rest.B) {
		t.Errorf("60 ms after the pointer came the ground was %s, want a colour between %s and %s", part, rest, full)
	}
}

// A button takes another theme's colours at once, its ground with its words.
func TestAButtonTakesAThemeAtOnce(t *testing.T) {
	var dark *image.RGBA
	turn := func(m *moving) {
		m.Do(func() { m.UI.Theme.SetThemeID(tokens.Dark) })
		m.Sync()
	}
	t.Run("motion reduced", func(t *testing.T) {
		m := openMoving(t, kvitui.LookWindows, false)
		turn(m)
		dark = m.picture()
	})
	m := openMoving(t, kvitui.LookWindows, true)
	m.picture()
	turn(m)
	if !alike(m.picture(), dark) {
		t.Error("as the theme changes the window is not drawn as it will stay")
	}
}

// places is a window with a sidebar whose second place holds another.
type places struct {
	*moving
	side                     *kvitui.Sidebar
	first, second, in, third *kvitui.SidebarItem
}

func openPlaces(t *testing.T, look kvitui.Look, motion bool, height int) *places {
	t.Helper()
	p := &places{}
	p.moving = openMovingWith(t, look, motion, func(_ *moving, ui *kvitui.UI) unison.Paneler {
		p.first, p.second = kvitui.NewSidebarItem(ui, "Overview", "house"), kvitui.NewSidebarItem(ui, "Projects", "folder")
		p.in, p.third = kvitui.NewSidebarItem(ui, "Garden", "note"), kvitui.NewSidebarItem(ui, "Reports", "chart-bar")
		p.second.Add(p.in)
		p.second.SetExpanded(true)
		p.first.Selected = true
		p.side = kvitui.NewSidebar(ui, p.first, p.second, p.third)
		return kvitui.Sized(ui, kvitui.Px(240), kvitui.Px(height), p.side)
	})
	return p
}

// choose moves the selection to a place, without the pointer on it.
func (p *places) choose(it *kvitui.SidebarItem) {
	p.Do(func() {
		for _, other := range []*kvitui.SidebarItem{p.first, p.second, p.in, p.third} {
			other.Selected = other == it
		}
		p.side.MarkForRedraw()
	})
	p.Sync()
}

// markTall is how many pixels of the mark at rest are in the accent in full: its
// 16 but for the first and the last, which its round ends take part of.
const markTall = 14

// mark is where the accent mark is drawn at a depth, from the sidebar's top, in
// the pixels it fills, and 0, 0 where none is.
func (p *places) mark(depth int) (top, bottom int) {
	var side geom.Rect
	var accent palette.Color
	p.Do(func() {
		side = rootRect(p.side)
		accent = p.UI.Theme.Tokens().Accent
	})
	c := p.Capture()
	x := int(side.X) + 5 + 31*depth // the middle of the 3 pixel mark, 4 in
	for y := int(side.Y); y < int(side.Bottom()); y++ {
		if !sameColour(pixel(c, x, y), accent) {
			continue
		}
		if bottom == 0 {
			top = y - int(side.Y)
		}
		bottom = y - int(side.Y) + 1
	}
	return top, bottom
}

// The mark of the place shown goes to another place in Windows' look as
// WinUI's does: it stretches to the place gone to, and then draws in after it,
// in 600 ms.
func TestTheSidebarsMarkGoesToThePlaceChosen(t *testing.T) {
	var rest []*image.RGBA
	t.Run("motion reduced", func(t *testing.T) {
		p := openPlaces(t, kvitui.LookWindows, false, 300)
		for _, it := range []*kvitui.SidebarItem{p.first, p.second, p.in, p.third} {
			p.choose(it)
			rest = append(rest, p.picture())
		}
	})
	m := openPlaces(t, kvitui.LookWindows, true, 300)
	if !alike(m.picture(), rest[0]) {
		t.Fatal("at rest the sidebar is not drawn as it is with motion reduced")
	}
	type span struct{ top, bottom int }
	mark := func(depth int) span { a, b := m.mark(depth); return span{a, b} }
	first := mark(0)
	if first.bottom-first.top != markTall {
		t.Fatalf("at rest the mark is drawn from %d to %d, want %d pixels", first.top, first.bottom, markTall)
	}
	// Four rows of 40 pixels: the last place is three below the first.
	last := span{first.top + 120, first.bottom + 120}

	m.choose(m.third)
	if got := mark(0); got != first {
		t.Errorf("as the last place is chosen the mark is at %v, want %v", got, first)
	}
	m.pass(120 * time.Millisecond)
	if got := mark(0); got.top != first.top || got.bottom <= first.bottom || got.bottom >= last.bottom {
		t.Errorf("120 ms later the mark is at %v, want it to reach down from %v", got, first)
	}
	m.pass(80 * time.Millisecond)
	if got := mark(0); got != (span{first.top, last.bottom}) {
		t.Errorf("after 200 ms the mark is at %v, want it from %d to %d", got, first.top, last.bottom)
	}
	m.pass(60 * time.Millisecond)
	if got := mark(0); got.bottom != last.bottom || got.top <= first.top || got.top >= last.top {
		t.Errorf("after 260 ms the mark is at %v, want it to draw in to %v", got, last)
	}
	m.pass(400 * time.Millisecond)
	if !alike(m.picture(), rest[3]) {
		t.Error("after 660 ms the sidebar is not drawn as it is with motion reduced")
	}

	// Up again, and on from the latest place when another is chosen on the way.
	m.choose(m.first)
	m.pass(200 * time.Millisecond)
	if got := mark(0); got != (span{first.top, last.bottom}) {
		t.Errorf("200 ms after the first place is chosen the mark is at %v, want it from %d to %d", got, first.top, last.bottom)
	}
	m.choose(m.second)
	if got := mark(0); got != first {
		t.Errorf("as the second place is chosen on the way the mark is at %v, want %v", got, first)
	}
	m.pass(time.Second)
	if !alike(m.picture(), rest[1]) {
		t.Error("a second later the sidebar is not drawn as it is with motion reduced")
	}

	// Into the second place: its mark shrinks downwards, and one that is as
	// far in as the place is grows from its top.
	out := mark(0)
	m.choose(m.in)
	m.pass(300 * time.Millisecond)
	gone, come := mark(0), mark(1)
	if gone.bottom != out.bottom || gone.top <= out.top {
		t.Errorf("half way into the second place its mark is at %v, want the lower part of %v", gone, out)
	}
	if h := come.bottom - come.top; h <= 0 || h >= markTall {
		t.Errorf("half way into the second place the other mark is at %v, want part of %d pixels", come, markTall)
	}
	m.pass(300 * time.Millisecond)
	if !alike(m.picture(), rest[2]) {
		t.Error("after 600 ms the place inside is not drawn as it is with motion reduced")
	}
	if got := mark(1); got.bottom-got.top != markTall || mark(0) != (span{}) {
		t.Errorf("the mark of the place inside is at %v, and at %v of the places around it", got, mark(0))
	}
}

// The mark is at its place at once when the place left isn't there to come from,
// or is scrolled out of sight, and in the looks that have no such mark.
func TestTheSidebarsMarkIsAtItsPlaceAtOnce(t *testing.T) {
	for _, c := range []struct {
		name   string
		look   kvitui.Look
		height int
		// from and to are what is done before and what is seen at once.
		from, to func(p *places)
	}{
		{"its place closed over it", kvitui.LookWindows, 300, func(p *places) { p.choose(p.in) },
			func(p *places) { p.Do(func() { p.second.SetExpanded(false) }) }},
		{"the place left out of sight", kvitui.LookWindows, 90, func(*places) {},
			func(p *places) { p.choose(p.third); p.Do(func() { p.side.ScrollTo(200) }) }},
		{"the Mac's look", kvitui.LookMac, 300, func(*places) {}, func(p *places) { p.choose(p.third) }},
		{"Kvit's look", kvitui.LookKvit, 300, func(*places) {}, func(p *places) { p.choose(p.third) }},
		{"high contrast", kvitui.LookWindows, 300, func(p *places) { p.Do(func() { p.UI.Theme.SetThemeID(tokens.HighContrast) }) },
			func(p *places) { p.choose(p.third) }},
	} {
		t.Run(c.name, func(t *testing.T) {
			var want *image.RGBA
			t.Run("motion reduced", func(t *testing.T) {
				p := openPlaces(t, c.look, false, c.height)
				c.from(p)
				c.to(p)
				want = p.picture()
			})
			p := openPlaces(t, c.look, true, c.height)
			c.from(p)
			p.pass(time.Second)
			p.picture()
			c.to(p)
			if !alike(p.picture(), want) {
				t.Error("the sidebar is not drawn at once as it is with motion reduced")
			}
		})
	}
}
