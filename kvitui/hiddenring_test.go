package kvitui_test

import (
	"bytes"
	"image"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
)

// ringCase is a control a test gives the keyboard and then hides.
type ringCase struct {
	is unison.Paneler
	// around is what the window draws the ring round; nil for a control that
	// draws its ring inside its own box.
	around *unison.Panel
	// part, when set, is a part of the control that is hidden by itself.
	part unison.Paneler
	// keys are pressed after Tab, for a control that needs more than Tab to
	// show its ring.
	keys []unison.KeyCode
}

// hidingTakesTheRing gives a control the keyboard and hides it, then the panel
// it is in, then the panel around that. Each has to leave the window as hiding
// it leaves it with the keyboard elsewhere, and showing it again has to bring
// the ring back.
func hidingTakesTheRing(t *testing.T, look kvitui.Look, build func(ui *kvitui.UI) ringCase) {
	t.Helper()
	var c ringCase
	var line, card *unison.Panel
	s := uitest.Open(t, uitest.Options{Width: 480, Height: 320, Look: look}, func(ui *kvitui.UI) unison.Paneler {
		c = build(ui)
		line = kvitui.Row(ui, kvitui.SizeSpace, kvitui.Width(ui, kvitui.Px(300), c.is)).AsPanel()
		card = kvitui.Column(ui, kvitui.SizeSpace, line).AsPanel()
		// The first control takes the focus the window hands out, which
		// shows no ring.
		return kvitui.Column(ui, kvitui.SizeViewMargin, kvitui.NewButton(ui, "Accept"), card)
	})
	hide := func(p unison.Paneler, away bool) {
		s.Do(func() {
			p.AsPanel().Hidden = away
			p.AsPanel().MarkForRedraw()
		})
	}
	// shown is the part of the window the ring changes: with a ring round the
	// control, only what is outside its box, where no caret blinks.
	var box geom.Rect
	if c.around != nil {
		s.Do(func() { box = c.around.RectToRoot(c.around.ContentRect(true)) })
	}
	shown := func() []byte { return pixelsOutside(s.Capture(), box) }

	type hidden struct {
		name string
		p    unison.Paneler
	}
	hiding := []hidden{{"the control", c.is}, {"the panel it is in", line}, {"the panel around that", card}}
	if c.part != nil {
		hiding = append(hiding, hidden{"a part of the control", c.part})
	}
	var without [][]byte
	for _, h := range hiding {
		hide(h.p, true)
		without = append(without, shown())
		hide(h.p, false)
	}
	plain := shown()
	for _, key := range append([]unison.KeyCode{unison.KeyTab}, c.keys...) {
		s.Screen.KeyPress(key, 0)
	}
	ringed := shown()
	if bytes.Equal(ringed, plain) {
		t.Fatal("the keyboard on it draws no ring")
	}
	var focus *unison.Panel
	s.Do(func() { focus = s.Window.CurrentFocus() })
	for i, h := range hiding {
		hide(h.p, true)
		if !bytes.Equal(shown(), without[i]) {
			t.Errorf("hiding %s leaves its ring on the screen", h.name)
		}
		s.Do(func() {
			if s.Window.CurrentFocus() != focus {
				t.Errorf("hiding %s moved the keyboard, so this says nothing about the ring", h.name)
			}
		})
		hide(h.p, false)
		if !bytes.Equal(shown(), ringed) {
			t.Errorf("showing %s again does not bring its ring back", h.name)
		}
	}
}

// The window draws the focus ring over everything else, so a control hidden
// while it has the keyboard, or hidden with a panel it is in, takes its ring
// with it, and has it back once it is shown again.
func TestAHiddenControlHasNoFocusRing(t *testing.T) {
	field := func(ui *kvitui.UI) ringCase {
		f := kvitui.NewField(ui)
		f.Label = "What to change"
		return ringCase{is: f, around: f.Edit().AsPanel(), part: f.Edit()}
	}
	button := func(ui *kvitui.UI) ringCase {
		b := kvitui.NewButton(ui, "Send")
		return ringCase{is: b, around: b.AsPanel()}
	}
	// Its ring goes round the box, a panel inside the one with the keyboard.
	check := func(ui *kvitui.UI) ringCase {
		c := kvitui.NewCheck(ui, "Remind me")
		return ringCase{is: c, around: c.Children()[0], part: c.Children()[0]}
	}
	for _, c := range []struct {
		name  string
		look  kvitui.Look
		build func(ui *kvitui.UI) ringCase
	}{
		{"field", kvitui.LookKvit, field},
		{"button", kvitui.LookKvit, button},
		{"check box", kvitui.LookKvit, check},
		{"button in the Windows look", kvitui.LookWindows, button},
		{"field in the Mac look", kvitui.LookMac, field},
	} {
		t.Run(c.name, func(t *testing.T) { hidingTakesTheRing(t, c.look, c.build) })
	}
}

// A component that draws the ring inside its own box loses it with the box.
func TestARingInsideAControlIsHiddenWithIt(t *testing.T) {
	for _, c := range []struct {
		name  string
		build func(ui *kvitui.UI) ringCase
	}{
		{"list row", func(ui *kvitui.UI) ringCase {
			r := kvitui.NewListRow(ui, kvitui.NewLabel(ui, "Savings"))
			r.Interactive = true
			return ringCase{is: r}
		}},
		{"slider", func(ui *kvitui.UI) ringCase {
			return ringCase{is: kvitui.NewSlider(ui, "Volume", 0.5)}
		}},
		{"section heading", func(ui *kvitui.UI) ringCase {
			h := kvitui.NewSectionHeading(ui, "Accounts")
			h.Collapsible = true
			return ringCase{is: h}
		}},
		{"table header", func(ui *kvitui.UI) ringCase {
			return ringCase{is: kvitui.Height(ui, kvitui.Px(120), kvitui.NewTable(ui, kvitui.NewBenchmarkTableModel(3)))}
		}},
		{"table rows", func(ui *kvitui.UI) ringCase {
			return ringCase{is: kvitui.Height(ui, kvitui.Px(120), kvitui.NewTable(ui, kvitui.NewBenchmarkTableModel(3))), keys: []unison.KeyCode{unison.KeyTab, unison.KeyDown}}
		}},
	} {
		t.Run(c.name, func(t *testing.T) { hidingTakesTheRing(t, kvitui.LookKvit, c.build) })
	}
	t.Run("tree in the Windows look", func(t *testing.T) {
		hidingTakesTheRing(t, kvitui.LookWindows, func(ui *kvitui.UI) ringCase {
			tree := kvitui.NewTree(ui, "Accounts", kvitui.TreeNode{Label: "Checking"}, kvitui.TreeNode{Label: "Savings"})
			return ringCase{is: kvitui.Height(ui, kvitui.Px(120), tree)}
		})
	})
}

// pixelsOutside is the colour of every pixel of a picture outside a box.
func pixelsOutside(img image.Image, box geom.Rect) []byte {
	inner := image.Rect(int(box.X), int(box.Y), int(box.Right()), int(box.Bottom()))
	b := img.Bounds()
	pixels := make([]byte, 0, 3*b.Dx()*b.Dy())
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if !(image.Point{X: x, Y: y}).In(inner) {
				r, g, b, _ := img.At(x, y).RGBA()
				pixels = append(pixels, byte(r>>8), byte(g>>8), byte(b>>8))
			}
		}
	}
	return pixels
}
