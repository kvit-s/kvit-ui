package kvitui_test

import (
	"image"
	"testing"
	"time"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/palette"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/paintstyle"
)

// A solid colour lets the test locate a moving item in the actual drawing,
// independently of the new frame the panel has for input.
func colouredItem(ui *kvitui.UI, id string, height int, ink kvitui.Ink) *unison.Panel {
	p := kvitui.Height(ui, kvitui.Px(height), unison.NewPanel())
	p.RefKey = id
	p.DrawCallback = func(gc *unison.Canvas, r geom.Rect) {
		gc.DrawRect(r, kvitui.Color(ink.Of(ui)).Paint(gc, r, paintstyle.Fill))
	}
	return p
}

func firstPixelOf(t *testing.T, img image.Image, x int, ink palette.Color) int {
	t.Helper()
	for y := 0; y < img.Bounds().Dy(); y++ {
		if sameColour(pixel(img, x, y), ink) {
			return y
		}
	}
	t.Fatalf("item in %s disappeared", ink)
	return 0
}

// The app rebuilds every panel. The chosen row leaves a nested section and
// becomes a card above it. Its original picture must travel between the two.
func TestTransitionMovesARebuiltRowIntoACard(t *testing.T) {
	for _, look := range []kvitui.Look{kvitui.LookKvit, kvitui.LookWindows, kvitui.LookMac} {
		t.Run(look.String(), func(t *testing.T) {
			var view *kvitui.Transition
			var list, row *unison.Panel
			m := openMovingWith(t, look, true, func(_ *moving, ui *kvitui.UI) unison.Paneler {
				row = colouredItem(ui, "visit", 30, kvitui.InkSuccess)
				list = kvitui.Stack(ui, kvitui.SizeSpace, colouredItem(ui, "map", 140, kvitui.InkDanger),
					kvitui.Stack(ui, nil, row))
				view = kvitui.NewTransition(ui, list)
				return view
			})
			x := int(m.middle(row).X)
			ink := kvitui.InkSuccess.Of(m.UI)
			top := func() int { return firstPixelOf(t, m.Capture(), x, ink) }
			start := top()
			m.Do(func() {
				view.Change(func() {
					list.RemoveAllChildren()
					list.AddChild(colouredItem(m.UI, "visit", 140, kvitui.InkSuccess))
					list.AddChild(colouredItem(m.UI, "map", 30, kvitui.InkDanger))
				})
			})
			m.Sync()
			if y := top(); y != start {
				t.Fatalf("row started at %d instead of %d", y, start)
			}
			m.pass(60 * time.Millisecond)
			during := top()
			m.pass(time.Second)
			end := top()
			if !(start > during && during > end) {
				t.Errorf("row went from %d through %d to %d", start, during, end)
			}
			if !sameColour(pixel(m.Capture(), x, end+100), ink) {
				t.Error("the card did not open to its full height")
			}
		})
	}
}

// The old controls are gone at once, though the old drawing is still
// visible. Undo can replace the animation before it finishes.
func TestTransitionAcceptsUndoWhileTheCardFades(t *testing.T) {
	var view *kvitui.Transition
	var list *unison.Panel
	var done, undo *kvitui.Button
	var changes int
	m := openMovingWith(t, kvitui.LookKvit, true, func(_ *moving, ui *kvitui.UI) unison.Paneler {
		done, undo = kvitui.NewButton(ui, "Done"), kvitui.NewButton(ui, "Undo")
		card := kvitui.NewCard(ui, kvitui.NewLabel(ui, "Check the map"), done)
		card.RefKey, undo.RefKey = "map", "undo"
		list = kvitui.Stack(ui, nil, card)
		view = kvitui.NewTransition(ui, list)
		replace := func(p unison.Paneler) {
			view.Change(func() {
				changes++
				list.RemoveAllChildren()
				list.AddChild(p)
			})
		}
		done.OnClick = func() { replace(undo) }
		undo.OnClick = func() { replace(card) }
		return view
	})
	m.Screen.Click(m.middle(done))
	m.Sync()
	if m.Named("Done") != nil || m.Named("Undo") == nil {
		t.Fatal("the screen reader did not get the new controls immediately")
	}
	before := m.picture()
	m.pass(80 * time.Millisecond)
	if alike(before, m.picture()) {
		t.Error("the dismissed card did not start fading")
	}
	m.Screen.Click(m.middle(undo))
	m.Sync()
	m.pass(time.Second)
	if changes != 2 || m.Named("Done") == nil || m.Named("Undo") != nil {
		t.Errorf("after %d updates the card should be back and Undo gone", changes)
	}
	m.CheckNamed()
}

func TestTransitionClosesTheGapAndRespectsReducedMotion(t *testing.T) {
	for _, mode := range []string{"on", "off", "changed"} {
		t.Run(mode, func(t *testing.T) {
			var view *kvitui.Transition
			var list, card, next *unison.Panel
			m := openMovingWith(t, kvitui.LookKvit, mode != "on", func(_ *moving, ui *kvitui.UI) unison.Paneler {
				card = colouredItem(ui, "map", 120, kvitui.InkDanger)
				next = colouredItem(ui, "visit", 30, kvitui.InkSuccess)
				list = kvitui.Stack(ui, nil, card, next)
				view = kvitui.NewTransition(ui, list)
				return view
			})
			x := int(m.middle(next).X)
			top := func() int { return firstPixelOf(t, m.Capture(), x, kvitui.InkSuccess.Of(m.UI)) }
			height := func() (h int) {
				m.Do(func() { h = int(view.FrameRect().Height) })
				return h
			}
			start, high := top(), height()
			m.Do(func() { view.Change(func() { card.Hidden = true }) })
			m.Sync()
			first := m.picture()
			if mode == "off" {
				// The item removed shrinks before the gap it leaves closes.
				m.pass(80 * time.Millisecond)
				if y := top(); y != start {
					t.Errorf("80 ms after the change the row has moved from %d to %d, want it to wait 90 ms", start, y)
				}
				if sameColour(pixel(m.Capture(), int(m.middle(view).X), 17), kvitui.InkDanger.Of(m.UI)) {
					t.Error("80 ms after the change the item removed is drawn as before")
				}
				m.pass(120 * time.Millisecond)
			} else {
				m.pass(200 * time.Millisecond)
			}
			m.Do(func() { kvitui.Relayout(view, false) })
			m.Sync()
			during, half := top(), height()
			if mode == "changed" {
				m.Do(func() { m.UI.Theme.SetReducedMotion(true) })
				m.Sync()
			}
			second := m.picture()
			m.pass(time.Second)
			m.WaitFor("the list to shrink", func() bool { return view.FrameRect().Height == next.FrameRect().Height })
			last := m.picture()
			if mode == "on" {
				if !alike(first, last) {
					t.Error("with reduced motion the final drawing was delayed")
				}
			} else if !(start > during && during > top() && high > half && half > height()) {
				t.Errorf("row moved from %d through %d to %d, height from %d through %d to %d",
					start, during, top(), high, half, height())
			}
			if mode != "off" && !alike(second, last) {
				t.Error("motion continued after reduced motion was set")
			}
		})
	}
}

// The list is scrolled down when the row is chosen. The app scrolls back
// to the top in the same update. Measure from where the reader saw the row.
func TestTransitionStartsAtTheScrolledRow(t *testing.T) {
	var list, row *unison.Panel
	var view *kvitui.Transition
	var region *kvitui.Region
	m := openMovingWith(t, kvitui.LookKvit, true, func(_ *moving, ui *kvitui.UI) unison.Paneler {
		row = colouredItem(ui, "visit", 30, kvitui.InkSuccess)
		list = kvitui.Stack(ui, nil, colouredItem(ui, "map", 340, kvitui.InkDanger), row,
			kvitui.Height(ui, kvitui.Px(200), unison.NewPanel()))
		region = kvitui.NewRegion(ui, list)
		region.Padding = nil
		view = kvitui.NewTransition(ui, region)
		return kvitui.Height(ui, kvitui.Px(180), view)
	})
	m.Do(func() { region.ScrollTo(220) })
	m.Sync()
	x := int(m.middle(row).X)
	top := func() int { return firstPixelOf(t, m.Capture(), x, kvitui.InkSuccess.Of(m.UI)) }
	start := top()
	m.Do(func() {
		view.Change(func() {
			list.RemoveAllChildren()
			list.AddChild(colouredItem(m.UI, "visit", 280, kvitui.InkSuccess))
			region.ScrollTo(0)
		})
	})
	m.Sync()
	if got := top(); got != start {
		t.Fatalf("the row moved from %d to %d before the animation started", start, got)
	}
	m.pass(180 * time.Millisecond)
	during := top()
	m.pass(time.Second)
	if !(start > during && during > top()) {
		t.Errorf("the row went from %d through %d to %d", start, during, top())
	}
}

// The ring is drawn by the window, outside the button's own frame. It
// belongs above the moving button throughout the change.
func TestTransitionMovesTheKeyboardFocusRing(t *testing.T) {
	var view *kvitui.Transition
	var list, spacer *unison.Panel
	var b *kvitui.Button
	m := openMovingWith(t, kvitui.LookKvit, true, func(_ *moving, ui *kvitui.UI) unison.Paneler {
		spacer = kvitui.Height(ui, kvitui.Px(100), kvitui.NewButton(ui, "Back"))
		b = kvitui.NewButton(ui, "Next")
		b.RefKey = "next"
		list = kvitui.Stack(ui, nil, spacer, b)
		list.SetBorder(kvitui.Padding(ui, kvitui.SizeSpace))
		view = kvitui.NewTransition(ui, list)
		return view
	})
	m.Do(func() { b.Focus() })
	m.Sync()
	x := int(m.middle(b).X)
	ring := func() int { return firstPixelOf(t, m.Capture(), x, kvitui.InkFocusRing.Of(m.UI)) }
	start := ring()
	m.Do(func() { view.Change(func() { list.AddChild(spacer) }) })
	m.Sync()
	m.pass(100 * time.Millisecond)
	during := ring()
	m.pass(time.Second)
	if !(start > during && during > ring()) {
		t.Errorf("focus ring went from %d through %d to %d", start, during, ring())
	}
}
