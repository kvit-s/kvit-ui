package kvitui_test

import (
	"image"
	"math"
	"testing"
	"time"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/palette"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/paintstyle"
)

// openPages is a window whose body shows pages, a page being a bar of a colour
// down its middle, with a button under it.
func openPages(t *testing.T, look kvitui.Look, motion bool) (m *moving, v *kvitui.Pages, page func(ink kvitui.Ink, name string) *unison.Panel) {
	var u *kvitui.UI
	page = func(ink kvitui.Ink, name string) *unison.Panel {
		bar := kvitui.Height(u, kvitui.Px(100), unison.NewPanel())
		bar.DrawCallback = func(gc *unison.Canvas, r geom.Rect) {
			r = bar.ContentRect(true)
			r.X, r.Width = r.X+200, 40
			gc.DrawRect(r, kvitui.Color(ink.Of(u)).Paint(gc, r, paintstyle.Fill))
		}
		return kvitui.Stack(u, kvitui.SizeSpaceLoose, bar, kvitui.OwnWidth(kvitui.NewButton(u, name)))
	}
	m = openMovingWith(t, look, motion, func(_ *moving, ui *kvitui.UI) unison.Paneler {
		u = ui
		v = kvitui.NewPages(ui, page(kvitui.InkDanger, "Lisbon"))
		return v
	})
	return m, v, page
}

// leftmost is where something in a colour is drawn first from the left, or -1.
// A page on its way is paler, so any mix of the ink and the ground counts.
func leftmost(img image.Image, y int, ink, ground palette.Color) int {
	from := func(c palette.Color) (r, g, b, size float64) {
		r, g, b = c.R-ground.R, c.G-ground.G, c.B-ground.B
		return r, g, b, math.Sqrt(r*r + g*g + b*b)
	}
	ir, ig, ib, is := from(ink)
	const visible, sameWay = 0.03, 0.98
	for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
		if r, g, b, size := from(pixel(img, x, y)); size > visible && (r*ir+g*ig+b*ib)/(size*is) > sameWay {
			return x
		}
	}
	return -1
}

// A page further in comes from the right and one gone back to from the left,
// each less than its travel from its place while the other leaves, and then it
// is drawn as it is with motion reduced. Its controls answer from the start.
func TestAPageComesFromTheSideTheReaderWentTo(t *testing.T) {
	for _, look := range []kvitui.Look{kvitui.LookKvit, kvitui.LookWindows, kvitui.LookMac} {
		t.Run(look.String(), func(t *testing.T) {
			var want *image.RGBA
			t.Run("motion reduced", func(t *testing.T) {
				m, v, page := openPages(t, look, false)
				m.Do(func() { v.Deeper(page(kvitui.InkSuccess, "Oslo")) })
				m.Sync()
				want = m.picture()
			})
			m, v, page := openPages(t, look, true)
			ground := kvitui.InkWindowBackground.Of(m.UI)
			at := func(ink kvitui.Ink) int { return leftmost(m.Capture(), 60, ink.Of(m.UI), ground) }
			rest := at(kvitui.InkDanger)

			m.Do(func() { v.Deeper(page(kvitui.InkSuccess, "Oslo")) })
			m.Sync()
			if m.Named("Oslo") == nil || m.Named("Lisbon") != nil {
				t.Error("a screen reader is not told of the new page at once")
			}
			if x := at(kvitui.InkDanger); x != rest {
				t.Errorf("as the page changes the old one is drawn at %d, want its place, %d", x, rest)
			}
			m.pass(40 * time.Millisecond)
			if x := at(kvitui.InkDanger); x >= rest || x < 0 {
				t.Errorf("40 ms later the page that leaves is at %d, want it left of %d", x, rest)
			}
			// Far enough on that the page that leaves is gone.
			m.pass(130 * time.Millisecond)
			if x := at(kvitui.InkSuccess); x < rest {
				t.Errorf("170 ms later the page that comes is at %d, want it at %d or right of it", x, rest)
			}
			m.pass(time.Second)
			if !alike(m.picture(), want) {
				t.Error("once it is over the page is not drawn as it is with motion reduced")
			}

			m.Do(func() { v.Back(page(kvitui.InkDanger, "Lisbon")) })
			m.Sync()
			m.pass(40 * time.Millisecond)
			if x := at(kvitui.InkSuccess); x <= rest {
				t.Errorf("40 ms after going back the page that leaves is at %d, want it right of %d", x, rest)
			}
			m.pass(time.Second)
			if x := at(kvitui.InkDanger); x != rest {
				t.Errorf("the page gone back to is at %d, want %d", x, rest)
			}
		})
	}
}

// A page put in place of another is there at once, also while a change is on
// its way, and a change on the way of another goes on from what is drawn.
func TestAPageChangedOnTheWayOfAnother(t *testing.T) {
	m, v, page := openPages(t, kvitui.LookKvit, true)
	m.Do(func() { v.Deeper(page(kvitui.InkSuccess, "Oslo")) })
	m.Sync()
	m.pass(80 * time.Millisecond)
	before := m.picture()
	m.Do(func() { v.Back(page(kvitui.InkDanger, "Lisbon")) })
	m.Sync()
	// The picture is drawn on nothing first and on the window's ground after
	// that, which rounds a colour twice.
	const rounding = 1
	if far := farthest(m.picture(), before); far > rounding {
		t.Errorf("a second change does not start from what was drawn: a colour is off by %d of 255", far)
	}
	m.pass(80 * time.Millisecond)
	m.Do(func() { v.Replace(page(kvitui.InkSuccess, "Oslo")) })
	m.Sync()
	there := m.picture()
	m.pass(time.Second)
	if !alike(m.picture(), there) {
		t.Error("a page put in place of another moves")
	}
	if n := len(v.Children()); n != 1 {
		t.Errorf("%d pages are in the window, want one", n)
	}
	m.CheckNamed()
}

// farthest is the greatest difference between two pictures in any channel.
func farthest(a, b *image.RGBA) (most int) {
	for i := range a.Pix {
		d := int(a.Pix[i]) - int(b.Pix[i])
		most = max(most, d, -d)
	}
	return most
}

// The ring of a control the keyboard is on goes with its page.
func TestAPagesFocusRingGoesWithIt(t *testing.T) {
	var next *kvitui.Button
	m := openMovingWith(t, kvitui.LookKvit, true, func(m *moving, ui *kvitui.UI) unison.Paneler {
		next = kvitui.NewButton(ui, "Next")
		return kvitui.NewPages(ui, kvitui.Left(kvitui.NewButton(ui, "First")))
	})
	var v *kvitui.Pages
	m.Do(func() {
		for p := m.Window.Focus(); p != nil && v == nil; p = p.Parent() {
			v, _ = p.Self.(*kvitui.Pages)
		}
	})
	if v == nil {
		t.Fatal("the first page's button does not have the focus")
	}
	m.Do(func() { v.Deeper(kvitui.Left(next)); next.Focus() })
	m.Sync()
	y, ink, ground := int(m.middle(next).Y), kvitui.InkFocusRing.Of(m.UI), kvitui.InkWindowBackground.Of(m.UI)
	ring := func() int { return leftmost(m.Capture(), y, ink, ground) }
	m.picture()
	m.pass(170 * time.Millisecond)
	during := ring()
	m.pass(time.Second)
	if end := ring(); during < end || end < 0 {
		t.Errorf("the ring went from %d to %d, want it to come from the right with its page", during, end)
	}
}

// Where the pages are as tall as the page shown, as in a dialog, a shorter page
// does not cut off the one that leaves: the height closes up once that is gone.
func TestAShorterPageDoesNotCutOffTheOneThatLeaves(t *testing.T) {
	var v *kvitui.Pages
	var short *unison.Panel
	m := openMovingWith(t, kvitui.LookKvit, true, func(_ *moving, ui *kvitui.UI) unison.Paneler {
		v = kvitui.NewPages(ui, colouredItem(ui, "", 200, kvitui.InkDanger))
		short = colouredItem(ui, "", 50, kvitui.InkSuccess)
		return kvitui.Stack(ui, nil, v)
	})
	heights := func() (pages, page int) {
		m.Sync()
		m.Do(func() { pages, page = int(v.FrameRect().Height), int(v.Page().AsPanel().FrameRect().Height) })
		return pages, page
	}
	m.Do(func() { v.Deeper(short) })
	m.picture()
	m.pass(80 * time.Millisecond)
	m.Do(func() { kvitui.Relayout(v, false) })
	if pages, page := heights(); pages != 200 || page != 50 {
		t.Errorf("80 ms after the change the pages are %d tall and the new page %d, want 200 and 50", pages, page)
	}
	m.pass(120 * time.Millisecond)
	m.Do(func() { kvitui.Relayout(v, false) })
	if pages, _ := heights(); pages <= 50 || pages >= 200 {
		t.Errorf("200 ms after the change the pages are %d tall, want them on their way from 200 to 50", pages)
	}
	m.pass(time.Second)
	m.WaitFor("the pages to close up", func() bool { return v.FrameRect().Height == 50 })
}
