package kvitui_test

import (
	"fmt"
	"image"
	"testing"
	"time"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/palette"
	"github.com/kvit-s/kvit-ui/kvitui/platform"
	"github.com/kvit-s/kvit-ui/kvitui/text"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
)

// An app that does not choose a look draws in Kvit's own, on every system.
func TestAnAppThatDoesNotChooseDrawsInKvitsOwnLook(t *testing.T) {
	ui, err := kvitui.New(kvitui.Options{IgnoreDesktop: true, Fonts: sharedFonts(t)})
	if err != nil {
		t.Fatal(err)
	}
	if ui.Look() != kvitui.LookKvit {
		t.Errorf("a new UI draws in the %s look", ui.Look())
	}
}

// Choosing a look tells what follows the design values, once for each
// change, as a change of theme or size does.
func TestChoosingALookTellsWhatFollowsTheDesignValues(t *testing.T) {
	ui, err := kvitui.New(kvitui.Options{IgnoreDesktop: true, Fonts: sharedFonts(t)})
	if err != nil {
		t.Fatal(err)
	}
	told := 0
	ui.OnChanged(func() { told++ })
	ui.SetLook(kvitui.LookWindows)
	ui.SetLook(kvitui.LookWindows)
	if told != 1 || ui.Look() != kvitui.LookWindows {
		t.Errorf("choosing the Windows look twice told %d times and left the %s look", told, ui.Look())
	}
	ui.SetLook(kvitui.LookKvit)
	if told != 2 {
		t.Errorf("going back to Kvit's own look told %d times in all, want 2", told)
	}
}

// Each look draws a button, a text field and a switch at the system's own
// height at the default interface size, and in proportion at twice it:
// Kvit's 28 pixels, Windows' 32, the Mac's 22.
func TestEachLookDrawsItsOwnSizes(t *testing.T) {
	for _, c := range []struct {
		look   kvitui.Look
		height float32
	}{{kvitui.LookKvit, 28}, {kvitui.LookWindows, 32}, {kvitui.LookMac, 22}} {
		for _, size := range []int{tokens.DefaultInterfaceSize, 2 * tokens.DefaultInterfaceSize} {
			t.Run(fmt.Sprintf("%s look at %d px", c.look, size), func(t *testing.T) {
				var b *kvitui.Button
				var f *kvitui.Field
				var sw *kvitui.Switch
				s := uitest.Open(t, uitest.Options{Look: c.look, InterfaceSize: size}, func(ui *kvitui.UI) unison.Paneler {
					b = kvitui.NewButton(ui, "Save")
					f = kvitui.NewField(ui)
					f.Label = "Payee"
					sw = kvitui.NewSwitch(ui, "Reduce motion")
					return kvitui.Column(ui, kvitui.SizeSpace, kvitui.Left(b), kvitui.Width(ui, kvitui.Px(200), f), kvitui.Left(sw))
				})
				want := c.height * float32(size) / tokens.DefaultInterfaceSize
				s.Do(func() {
					for name, got := range map[string]float32{
						"button": b.FrameRect().Height, "text field": f.Edit().FrameRect().Height, "switch": sw.FrameRect().Height,
					} {
						if got != want {
							t.Errorf("%s look at %d px: the %s is %.1f tall, want %.1f", c.look, size, name, got, want)
						}
					}
				})
				s.CheckNamed()
			})
		}
	}
}

// A text field holding the caret is marked as the look marks it: Kvit's own
// look and the Mac's draw the focus ring round it, and Windows draws none
// and an accent line two pixels thick along its bottom instead.
func TestAFieldHoldingTheCaretIsMarkedAsTheLookMarksIt(t *testing.T) {
	for _, c := range []struct {
		look       kvitui.Look
		ring, line bool
	}{{kvitui.LookKvit, true, false}, {kvitui.LookWindows, false, true}, {kvitui.LookMac, true, false}} {
		t.Run(c.look.String(), func(t *testing.T) {
			var f *kvitui.Field
			s := uitest.Open(t, uitest.Options{Look: c.look}, func(ui *kvitui.UI) unison.Paneler {
				f = kvitui.NewField(ui)
				f.Label = "Payee"
				return kvitui.Width(ui, kvitui.Px(200), f)
			})
			s.Do(f.Focus)
			s.Sync()
			var box geom.Rect
			s.Do(func() {
				e := f.Edit()
				box = e.RectToRoot(e.ContentRect(true))
			})
			img := s.Capture()
			ground := lightIn(c.look).WindowBackground
			// Two pixels out from the field's left edge, half way down, is where
			// a ring is in Kvit's look (two pixels wide) and the Mac's (three).
			outside := pixel(img, int(box.X)-2, int(box.Y+box.Height/2))
			if ringed := !outside.Equal(ground); ringed != c.ring {
				t.Errorf("%s look: beside the field is %s, which is a ring: %v, want %v", c.look, outside, ringed, c.ring)
			}
			// The field's last row of pixels, half way along.
			bottom := pixel(img, int(box.X+box.Width/2), int(box.Bottom())-1)
			accent := tokens.WindowsColors(tokens.Light, tokens.TokensFor(tokens.Light)).Accent.Color
			if lined := bottom.Equal(accent); lined != c.line {
				t.Errorf("%s look: the field's bottom is %s, which is the accent line: %v, want %v", c.look, bottom, lined, c.line)
			}
		})
	}
}

// pixel is the colour of one pixel of a captured window.
func pixel(img image.Image, x, y int) palette.Color {
	r, g, b, _ := img.At(x, y).RGBA()
	return palette.RGB8(uint8(r>>8), uint8(g>>8), uint8(b>>8))
}

// Each look sets the interface's text in its own type ramp: Kvit's sizes in
// Kvit's own look, Microsoft's type ramp in the Windows look and Apple's
// text styles in the Mac look, each in proportion at twice the default
// interface size, in the system's font unless the reader chose one. The
// strong role, which both systems set at the body's size, is told from the
// body by its weight, and the Windows look draws nothing heavier than
// semibold.
func TestEachLookSetsTextInItsOwnTypeRamp(t *testing.T) {
	for _, c := range []struct {
		look                   kvitui.Look
		caption, body, display float32
		strong, bold           int
		family                 string
	}{
		{kvitui.LookKvit, 10, 12, 20, text.Regular, text.Bold, ""},
		{kvitui.LookWindows, 12, 14, 28, text.Semibold, text.Semibold, tokens.WindowsMetrics().Family},
		{kvitui.LookMac, 10, 13, 22, text.Bold, text.Bold, tokens.MacMetrics().Family},
	} {
		for _, size := range []int{tokens.DefaultInterfaceSize, 2 * tokens.DefaultInterfaceSize} {
			ui, err := kvitui.New(kvitui.Options{IgnoreDesktop: true, Fonts: sharedFonts(t)})
			if err != nil {
				t.Fatal(err)
			}
			ui.SetLook(c.look)
			ui.Interface.SetFontSize(size)
			scale := float32(size) / tokens.DefaultInterfaceSize
			ink := ui.Theme.Tokens().TextPrimary
			for name, got := range map[string]float32{
				"caption": ui.Type(kvitui.RoleCaption, text.Regular, ink).Size,
				"body":    ui.Type(kvitui.RoleBody, text.Regular, ink).Size,
				"display": ui.Type(kvitui.RoleDisplay, text.Regular, ink).Size,
			} {
				want := map[string]float32{"caption": c.caption, "body": c.body, "display": c.display}[name] * scale
				if got != want {
					t.Errorf("%s look at %d px: the %s role is %.0f px, want %.0f", c.look, size, name, got, want)
				}
			}
			if got := ui.Size(kvitui.RoleBody); float32(got) != c.body*scale {
				t.Errorf("%s look at %d px: Size says the body is %d px, want %.0f", c.look, size, got, c.body*scale)
			}
			if got := ui.Type(kvitui.RoleStrong, text.Regular, ink).Weight; got != c.strong {
				t.Errorf("%s look: the strong role is weight %d, want %d", c.look, got, c.strong)
			}
			if got := ui.Type(kvitui.RoleBody, text.Bold, ink).Weight; got != c.bold {
				t.Errorf("%s look: bold body text is weight %d, want %d", c.look, got, c.bold)
			}
			if got := ui.Type(kvitui.RoleBody, text.Regular, ink).Family; got != c.family {
				t.Errorf("%s look: text is set in %q, want %q", c.look, got, c.family)
			}
			// Segoe UI Variable is drawn only at its regular weight, so the
			// Windows look sets heavier text in Segoe UI.
			heavy := c.family
			if c.look == kvitui.LookWindows {
				heavy = "Segoe UI"
			}
			if got := ui.Type(kvitui.RoleStrong, text.Regular, ink).Family; got != heavy {
				t.Errorf("%s look: the strong role is set in %q, want %q", c.look, got, heavy)
			}
			// Text at a size of its own, outside the roles, the same way.
			if got := ui.Chrome(ui.Interface.Px(18), text.Bold, ink).Family; got != heavy {
				t.Errorf("%s look: bold text at a size of its own is set in %q, want %q", c.look, got, heavy)
			}
			ui.Interface.SetFontFamily("Inter")
			if got := ui.Type(kvitui.RoleBody, text.Regular, ink).Family; got != "Inter" {
				t.Errorf("%s look: with Inter chosen, text is set in %q", c.look, got)
			}
		}
	}
}

// The interface size is shown in pixels in Kvit's own look, where it is the
// body text's size, and as a percentage of the system's own sizes in a
// system look; the stepper made for it says the same to a screen reader.
func TestTheInterfaceSizeIsShownAsTheLookShowsIt(t *testing.T) {
	for _, c := range []struct {
		look            kvitui.Look
		size            int
		number, unit    string
		readerHearsSize string
	}{
		{kvitui.LookKvit, 12, "12", "px", "12 px"},
		{kvitui.LookKvit, 24, "24", "px", "24 px"},
		{kvitui.LookWindows, 12, "100", "%", "100 %"},
		{kvitui.LookWindows, 10, "83", "%", "83 %"},
		{kvitui.LookMac, 24, "200", "%", "200 %"},
	} {
		t.Run(fmt.Sprintf("%s look at %d", c.look, c.size), func(t *testing.T) {
			var stepper *kvitui.Stepper
			var shown [2]string
			s := uitest.Open(t, uitest.Options{Look: c.look, InterfaceSize: c.size}, func(ui *kvitui.UI) unison.Paneler {
				shown[0], shown[1] = ui.InterfaceSizeShown(c.size)
				stepper = kvitui.NewInterfaceSizeStepper(ui)
				return kvitui.Left(stepper)
			})
			if shown[0] != c.number || shown[1] != c.unit {
				t.Errorf("shown as %q %q, want %q %q", shown[0], shown[1], c.number, c.unit)
			}
			if got := s.Node(stepper).Value; got != c.readerHearsSize {
				t.Errorf("a screen reader hears %q, want %q", got, c.readerHearsSize)
			}
			s.CheckNamed()
		})
	}
}

// A check box and a radio button are the system's own size in a system
// look, as tall as its button, and in proportion at twice the default
// interface size: Kvit's 16-pixel box and circle, Windows' 20 and the Mac's
// 14.
func TestACheckBoxAndARadioButtonAreTheLooksOwnSize(t *testing.T) {
	for _, c := range []struct {
		look        kvitui.Look
		box, height float32
	}{{kvitui.LookKvit, 16, 28}, {kvitui.LookWindows, 20, 32}, {kvitui.LookMac, 14, 22}} {
		for _, size := range []int{tokens.DefaultInterfaceSize, 2 * tokens.DefaultInterfaceSize} {
			t.Run(fmt.Sprintf("%s look at %d px", c.look, size), func(t *testing.T) {
				var check *kvitui.Check
				var radio *kvitui.RadioGroup
				s := uitest.Open(t, uitest.Options{Look: c.look, InterfaceSize: size}, func(ui *kvitui.UI) unison.Paneler {
					check = kvitui.NewCheck(ui, "Include drafts")
					radio = kvitui.NewRadioGroup(ui, "Appearance",
						kvitui.RadioOption{Value: "light", Label: "Always light"}, kvitui.RadioOption{Value: "dark", Label: "Always dark"})
					radio.Current = "dark"
					return kvitui.Column(ui, kvitui.SizeSpace, kvitui.Left(check), kvitui.Width(ui, kvitui.Px(200), radio))
				})
				scale := float32(size) / tokens.DefaultInterfaceSize
				s.Do(func() {
					box := check.AsPanel().Children()[0].FrameRect()
					circle := radio.AsPanel().Children()[0].Children()[0].FrameRect()
					for name, got := range map[string]float32{
						"check box's box":   box.Width,
						"radio's circle":    circle.Width,
						"check box's line":  check.FrameRect().Height,
						"radio's circle up": circle.Height,
					} {
						want := c.box * scale
						if name == "check box's line" {
							want = c.height * scale
						}
						if got != want {
							t.Errorf("%s look at %d px: the %s is %.1f, want %.1f", c.look, size, name, got, want)
						}
					}
				})
				s.CheckNamed()
			})
		}
	}
}

// The focus ring goes round a check box's box in Kvit's own look and the
// Mac's, and round its box and words together in the Windows look, as
// Windows draws it: there the ring's outer stroke is six pixels before the
// box, where the other looks leave the window's ground.
func TestTheFocusRingGoesRoundACheckBoxAsTheLookDrawsIt(t *testing.T) {
	for _, c := range []struct {
		look     kvitui.Look
		farRing  bool
		ringNear bool
	}{{kvitui.LookKvit, false, true}, {kvitui.LookWindows, true, false}, {kvitui.LookMac, false, true}} {
		t.Run(c.look.String(), func(t *testing.T) {
			var check *kvitui.Check
			s := uitest.Open(t, uitest.Options{Look: c.look}, func(ui *kvitui.UI) unison.Paneler {
				// Another control first, so the focus Focus asks for moves to
				// the box rather than being where the window put it, and a
				// margin, so a ring before the box is inside the window.
				archived := kvitui.NewCheck(ui, "Include archived")
				check = kvitui.NewCheck(ui, "Include drafts")
				col := kvitui.Column(ui, kvitui.SizeSpace, kvitui.Left(archived), kvitui.Left(check))
				col.SetBorder(kvitui.Padding(ui, kvitui.SizeViewMargin))
				return col
			})
			s.Do(check.Focus)
			s.Sync()
			var box geom.Rect
			s.Do(func() {
				b := check.AsPanel().Children()[0]
				box = b.RectToRoot(b.ContentRect(false))
			})
			img := s.Capture()
			ground := lightIn(c.look).WindowBackground
			mid := int(box.Y + box.Height/2)
			if far := !pixel(img, int(box.X)-6, mid).Equal(ground); far != c.farRing {
				t.Errorf("%s look: six pixels before the box is a ring: %v, want %v", c.look, far, c.farRing)
			}
			if near := !pixel(img, int(box.X)-2, mid).Equal(ground); near != c.ringNear {
				t.Errorf("%s look: two pixels before the box is a ring: %v, want %v", c.look, near, c.ringNear)
			}
		})
	}
}

// A text field under the pointer is drawn as the look draws it: Windows
// gives it its pointer-over ground, while Kvit's own look and the Mac's
// leave it as it was.
func TestAFieldUnderThePointerIsDrawnAsTheLookDrawsIt(t *testing.T) {
	for _, c := range []struct {
		look    kvitui.Look
		changes bool
	}{{kvitui.LookKvit, false}, {kvitui.LookWindows, true}, {kvitui.LookMac, false}} {
		t.Run(c.look.String(), func(t *testing.T) {
			var f *kvitui.Field
			s := uitest.Open(t, uitest.Options{Look: c.look}, func(ui *kvitui.UI) unison.Paneler {
				// A control first, which the window gives the focus, so the
				// field is drawn without the caret.
				first := kvitui.NewCheck(ui, "Include archived")
				f = kvitui.NewField(ui)
				f.Label = "Payee"
				col := kvitui.Column(ui, kvitui.SizeSpace, kvitui.Left(first), kvitui.Width(ui, kvitui.Px(200), f))
				col.SetBorder(kvitui.Padding(ui, kvitui.SizeViewMargin))
				return col
			})
			var box geom.Rect
			s.Do(func() {
				e := f.Edit()
				box = e.RectToRoot(e.ContentRect(true))
			})
			at := func() palette.Color { return pixel(s.Capture(), int(box.X)+4, int(box.Y+box.Height/2)) }
			rest := at()
			s.Screen.MouseMove(geom.NewPoint(box.X+box.Width/2, box.Y+box.Height/2), 0)
			s.Sync()
			if over := at(); !over.Equal(rest) != c.changes {
				t.Errorf("%s look: the field is %s at rest and %s under the pointer, want a change: %v", c.look, rest, over, c.changes)
			}
		})
	}
}

// A search field's magnifier is at its start in Kvit's own look and the
// Mac's, and at its end in the Windows look, as Windows draws a search box.
func TestASearchFieldsMagnifierIsWhereTheLookPutsIt(t *testing.T) {
	for _, c := range []struct {
		look  kvitui.Look
		atEnd bool
	}{{kvitui.LookKvit, false}, {kvitui.LookWindows, true}, {kvitui.LookMac, false}} {
		t.Run(c.look.String(), func(t *testing.T) {
			var f *kvitui.SearchField
			s := uitest.Open(t, uitest.Options{Look: c.look}, func(ui *kvitui.UI) unison.Paneler {
				first := kvitui.NewCheck(ui, "Include archived")
				f = kvitui.NewSearchField(ui)
				f.Label, f.Placeholder = "Filter payees", ""
				col := kvitui.Column(ui, kvitui.SizeSpace, kvitui.Left(first), kvitui.Width(ui, kvitui.Px(200), f))
				col.SetBorder(kvitui.Padding(ui, kvitui.SizeViewMargin))
				return col
			})
			var box geom.Rect
			s.Do(func() {
				e := f.Edit()
				box = e.RectToRoot(e.ContentRect(true))
			})
			img := s.Capture()
			// How many pixels of a strip inside one end of the field differ
			// from the field's own ground, sampled at the field's middle.
			marks := func(x0, x1 int) int {
				ground := pixel(img, int(box.X+box.Width/2), int(box.Y+box.Height/2))
				n := 0
				for y := int(box.Y) + 4; y < int(box.Bottom())-4; y++ {
					for x := x0; x < x1; x++ {
						if !pixel(img, x, y).Equal(ground) {
							n++
						}
					}
				}
				return n
			}
			start := marks(int(box.X)+3, int(box.X)+26)
			end := marks(int(box.Right())-26, int(box.Right())-3)
			if atEnd := end > start; atEnd != c.atEnd || min(start, end) > 0 {
				t.Errorf("%s look: %d marked pixels at the start and %d at the end, want the magnifier at the end: %v", c.look, start, end, c.atEnd)
			}
		})
	}
}

// A system look fills its controls with the accent colour the desktop is
// set to: a primary button in the Windows look on light is drawn in the
// shade Windows fills controls with. Kvit's own look keeps the theme's
// accent, and so does the high-contrast theme in a system look.
func TestASystemLookTakesTheDesktopsAccent(t *testing.T) {
	orange := platform.Accent{Light: platform.RGB{R: 0xC5, G: 0x32, B: 0x01}, Dark: platform.RGB{R: 0xFE, G: 0x7E, B: 0x34}, Known: true}
	for _, c := range []struct {
		look   kvitui.Look
		theme  string
		orange bool
	}{
		{kvitui.LookWindows, tokens.Light, true},
		{kvitui.LookWindows, tokens.Dark, true},
		{kvitui.LookKvit, tokens.Light, false},
		{kvitui.LookWindows, tokens.HighContrast, false},
	} {
		t.Run(fmt.Sprintf("%s look, %s", c.look, c.theme), func(t *testing.T) {
			var ui *kvitui.UI
			var save *kvitui.Button
			s := uitest.Open(t, uitest.Options{Look: c.look, Theme: c.theme}, func(u *kvitui.UI) unison.Paneler {
				ui = u
				save = kvitui.NewButton(u, "Save")
				save.Form = kvitui.ButtonPrimary
				col := kvitui.Column(u, kvitui.SizeSpace, kvitui.Left(save))
				col.SetBorder(kvitui.Padding(u, kvitui.SizeViewMargin))
				return col
			})
			s.Do(func() { ui.Appearance.SetAccent(orange) })
			s.Sync()
			var box geom.Rect
			s.Do(func() { box = save.RectToRoot(save.ContentRect(false)) })
			got := pixel(s.Capture(), int(box.X)+3, int(box.Y+box.Height/2))
			want := palette.RGB8(orange.Light.R, orange.Light.G, orange.Light.B)
			if c.theme == tokens.Dark {
				want = palette.RGB8(orange.Dark.R, orange.Dark.G, orange.Dark.B)
			}
			if isOrange := got.Equal(want); isOrange != c.orange {
				t.Errorf("%s look, %s: the button's fill is %s, which is the desktop's accent: %v, want %v", c.look, c.theme, got, isOrange, c.orange)
			}
		})
	}
}

// A count badge is as tall as the caption role's digits in the look, with a
// snug space: 14 px in Kvit's own look and the Mac's, whose caption is 10
// px, and 16 in the Windows look, whose caption is 12.
func TestACountBadgeFollowsTheLooksCaption(t *testing.T) {
	for _, c := range []struct {
		look   kvitui.Look
		height float32
	}{{kvitui.LookKvit, 14}, {kvitui.LookWindows, 16}, {kvitui.LookMac, 14}} {
		t.Run(c.look.String(), func(t *testing.T) {
			var signal *kvitui.Signal
			s := uitest.Open(t, uitest.Options{Look: c.look}, func(ui *kvitui.UI) unison.Paneler {
				signal = kvitui.NewSignal(ui, "Unread")
				signal.Count = 3
				return kvitui.Column(ui, kvitui.SizeSpace, kvitui.Left(signal))
			})
			s.Do(func() {
				if got := signal.FrameRect().Height; got != c.height {
					t.Errorf("%s look: the badge is %.1f tall, want %.1f", c.look, got, c.height)
				}
			})
		})
	}
}

// In the Windows look a switch that fills its row is ringed round its track
// or box and its words, as a check box is, rather than across the row: the
// ring is six pixels before the mark, and the row's far end is left alone.
// The same holds for a switch of small scope, which the Mac form draws as a
// check box.
func TestASwitchFillingItsRowIsRingedRoundItsWords(t *testing.T) {
	for _, form := range []kvitui.Form{kvitui.FormWindows, kvitui.FormMac} {
		t.Run(form.String(), func(t *testing.T) {
			var sw *kvitui.Switch
			s := uitest.Open(t, uitest.Options{Look: kvitui.LookWindows, Form: form}, func(ui *kvitui.UI) unison.Paneler {
				first := kvitui.NewCheck(ui, "Include archived")
				sw = kvitui.NewSwitch(ui, "Show in the menu bar")
				sw.SmallScope = true
				col := kvitui.Column(ui, kvitui.SizeSpace, kvitui.Left(first), kvitui.Width(ui, kvitui.Px(400), sw))
				col.SetBorder(kvitui.Padding(ui, kvitui.SizeViewMargin))
				return col
			})
			s.Do(sw.Focus)
			s.Sync()
			var row, mark geom.Rect
			s.Do(func() {
				row = sw.RectToRoot(sw.ContentRect(false))
				tr := sw.AsPanel().Children()[0]
				mark = tr.RectToRoot(tr.ContentRect(false))
			})
			img := s.Capture()
			ground := lightIn(kvitui.LookWindows).WindowBackground
			mid := int(mark.Y + mark.Height/2)
			if pixel(img, int(mark.X)-6, mid).Equal(ground) {
				t.Errorf("%s form: no ring six pixels before the mark", form)
			}
			if far := pixel(img, int(row.Right())+2, mid); !far.Equal(ground) {
				t.Errorf("%s form: past the row's end is %s, a ring across the whole row", form, far)
			}
		})
	}
}

// The Windows look shades a radio button's circle while the pointer is on its
// option, and does so with the pointer on the circle, which is a panel of its
// own, as well as on the words.
func TestARadioButtonsCircleIsShadedUnderThePointer(t *testing.T) {
	var g *kvitui.RadioGroup
	s := uitest.Open(t, uitest.Options{Look: kvitui.LookWindows}, func(ui *kvitui.UI) unison.Paneler {
		g = kvitui.NewRadioGroup(ui, "Page size",
			kvitui.RadioOption{Value: "small", Label: "Small"}, kvitui.RadioOption{Value: "large", Label: "Large"})
		g.Current = "small"
		return kvitui.Left(g)
	})
	var circle *unison.Panel
	s.Do(func() { circle = g.Children()[1].Children()[0] })
	at := s.Screen.PanelCenter(circle)
	// shade is the middle of the circle with the pointer at a point.
	shade := func(pointer geom.Point) palette.Color {
		s.Screen.MouseMove(pointer, 0)
		s.Sync()
		return pixel(s.Capture(), int(at.X), int(at.Y))
	}
	away := shade(geom.NewPoint(900, 700))
	words := shade(geom.NewPoint(at.X+25, at.Y))
	if words.Equal(away) {
		t.Fatalf("the pointer on the words leaves the circle %s, as it is with the pointer away", away)
	}
	if mark := shade(at); !mark.Equal(words) {
		t.Errorf("the pointer on the circle draws it %s, want %s as with the pointer on the words", mark, words)
	}
}

// A select and a segmented control are the look's control height: 28 px
// (a tab's 30 for the segmented strip) in Kvit's own look, 32 in Windows'
// and 22 in the Mac's. The Mac draws a select's arrows in a box of the
// accent at its end, and Windows marks the chosen segment with an accent
// pill under its words.
func TestASelectAndASegmentedControlAreDrawnAsTheLookDrawsThem(t *testing.T) {
	for _, c := range []struct {
		look         kvitui.Look
		field, strip float32
		box, pill    bool
	}{{kvitui.LookKvit, 28, 30, false, false}, {kvitui.LookWindows, 32, 32, false, true}, {kvitui.LookMac, 22, 22, true, false}} {
		t.Run(c.look.String(), func(t *testing.T) {
			var sel *kvitui.Select
			var seg *kvitui.Segmented
			s := uitest.Open(t, uitest.Options{Look: c.look}, func(ui *kvitui.UI) unison.Paneler {
				sel = kvitui.NewSelect(ui, "Currency", kvitui.Option{Value: "gbp", Label: "Pound sterling"})
				seg = kvitui.NewSegmented(ui, "Period", kvitui.Option{Value: "week", Label: "Week"}, kvitui.Option{Value: "month", Label: "Month"})
				col := kvitui.Column(ui, kvitui.SizeSpace, kvitui.Width(ui, kvitui.Px(220), sel), kvitui.Left(seg))
				col.SetBorder(kvitui.Padding(ui, kvitui.SizeViewMargin))
				return col
			})
			var box, chosen geom.Rect
			s.Do(func() {
				if got := sel.FrameRect().Height; got != c.field {
					t.Errorf("%s look: the select is %.1f tall, want %.1f", c.look, got, c.field)
				}
				if got := seg.FrameRect().Height; got != c.strip {
					t.Errorf("%s look: the segmented strip is %.1f tall, want %.1f", c.look, got, c.strip)
				}
				box = sel.RectToRoot(sel.ContentRect(false))
				first := seg.AsPanel().Children()[0]
				chosen = first.RectToRoot(first.ContentRect(false))
			})
			img := s.Capture()
			light := tokens.TokensFor(tokens.Light)
			accent := light.Accent
			switch c.look {
			case kvitui.LookWindows:
				accent = tokens.WindowsColors(tokens.Light, light).Accent.Color
			case kvitui.LookMac:
				accent = tokens.MacColors(tokens.Light, light).Accent.Color
			}
			// Four pixels in from the select's end, half way down: inside the
			// Mac's accent box, and beside the arrow elsewhere.
			end := pixel(img, int(box.Right())-4, int(box.Y+box.Height/2))
			if inBox := end.Equal(accent); inBox != c.box {
				t.Errorf("%s look: the select's end is %s, which is the accent box: %v, want %v", c.look, end, inBox, c.box)
			}
			// The chosen segment's bottom row, half way along, in the bezel.
			bottom := pixel(img, int(chosen.X+chosen.Width/2), int(chosen.Bottom())-1)
			if c.look == kvitui.LookWindows {
				if isPill := bottom.Equal(accent); isPill != c.pill {
					t.Errorf("%s look: under the chosen segment's words is %s, which is the accent pill: %v, want %v", c.look, bottom, isPill, c.pill)
				}
			}
			s.CheckNamed()
		})
	}
}

// The arrow part of a split button is the system's width in a system look:
// 35 px on Windows, as WinUI's split button has it.
func TestASplitButtonsArrowPartIsTheLooksWidth(t *testing.T) {
	var split *kvitui.SplitButton
	s := uitest.Open(t, uitest.Options{Look: kvitui.LookWindows}, func(ui *kvitui.UI) unison.Paneler {
		split = kvitui.NewSplitButton(ui, &kvitui.Command{Name: "Export as CSV", Run: func() {}},
			&kvitui.Command{Name: "Export as PDF", Run: func() {}})
		return kvitui.Column(ui, kvitui.SizeSpace, kvitui.Left(split))
	})
	s.Do(func() {
		parts := split.AsPanel().Children()
		if got := parts[len(parts)-1].FrameRect().Width; got != 35 {
			t.Errorf("the arrow part is %.1f wide, want 35", got)
		}
	})
}

// A slider and a stepper are as tall as the look's button, and a slider's
// handle takes the system's own width along the track: 14 px in Kvit's own
// look, 18 in Windows' and 20 in the Mac's, so a press half a handle in from
// the track's start is the lowest value. A progress bar's fill is the look's
// thickness, in the look's accent.
func TestASliderAStepperAndAProgressBarAreTheLooksOwnSize(t *testing.T) {
	for _, c := range []struct {
		look                      kvitui.Look
		slider, stepper, bar, pad float32
	}{{kvitui.LookKvit, 28, 22, 7, 7}, {kvitui.LookWindows, 32, 32, 3, 9}, {kvitui.LookMac, 22, 22, 6, 10}} {
		for _, size := range []int{tokens.DefaultInterfaceSize, 2 * tokens.DefaultInterfaceSize} {
			t.Run(fmt.Sprintf("%s look at %d px", c.look, size), func(t *testing.T) {
				var opacity *kvitui.Slider
				var share *kvitui.Stepper
				var bar *kvitui.Progress
				s := uitest.Open(t, uitest.Options{Look: c.look, InterfaceSize: size}, func(ui *kvitui.UI) unison.Paneler {
					opacity = kvitui.NewSlider(ui, "Opacity", 0.5)
					share = kvitui.NewStepper(ui, "Share", 1, 90)
					share.Value, share.Unit = 30, "%"
					bar = kvitui.NewProgress(ui, "Importing statement", 0.5)
					col := kvitui.Column(ui, kvitui.SizeSpace, kvitui.Width(ui, kvitui.Px(200), opacity), kvitui.Left(share),
						kvitui.Width(ui, kvitui.Px(200), bar))
					col.SetBorder(kvitui.Padding(ui, kvitui.SizeViewMargin))
					return col
				})
				scale := float32(size) / tokens.DefaultInterfaceSize
				var track, box geom.Rect
				s.Do(func() {
					if got, want := opacity.FrameRect().Height, c.slider*scale; got != want {
						t.Errorf("the slider is %.1f tall, want %.1f", got, want)
					}
					if got, want := share.FrameRect().Height, c.stepper*scale; got != want {
						t.Errorf("the stepper is %.1f tall, want %.1f", got, want)
					}
					track, box = rootRect(opacity), rootRect(bar)
				})
				img := s.Capture()
				accent := lookAccent(c.look)
				thick := 0
				for y := int(box.Y); y < int(box.Bottom()); y++ {
					if pixel(img, int(box.X+box.Width/4), y).Equal(accent) {
						thick++
					}
				}
				if want := int(c.bar * scale); thick != want {
					t.Errorf("the bar's fill is %d px thick, want %d", thick, want)
				}
				mid := track.Y + track.Height/2
				s.Screen.Click(geom.NewPoint(track.X+(c.pad+2)*scale, mid))
				s.Do(func() {
					if opacity.Value <= 0 || opacity.Value > 0.05 {
						t.Errorf("a press just past half a handle in set %v, want a little over the lowest value", opacity.Value)
					}
				})
				s.Screen.Click(geom.NewPoint(track.X+c.pad*scale, mid))
				s.Do(func() {
					if opacity.Value != 0 {
						t.Errorf("a press half a handle in set %v, want the lowest value", opacity.Value)
					}
				})
				s.CheckNamed()
			})
		}
	}
}

// lookAccent is the accent a look fills its controls with in the light theme,
// where the desktop has none of its own.
func lookAccent(look kvitui.Look) palette.Color {
	light := tokens.TokensFor(tokens.Light)
	switch look {
	case kvitui.LookWindows:
		return tokens.WindowsColors(tokens.Light, light).Accent.Color
	case kvitui.LookMac:
		return tokens.MacColors(tokens.Light, light).Accent.Color
	}
	return light.Accent
}

// The focus ring goes round a slider's thumb in Kvit's own look and the
// Mac's, and round the whole slider in Windows', whose outer stroke is then
// beside the track's start while the thumb is at its end. The slider's value
// stays clear of it.
func TestTheFocusRingGoesRoundASliderAsTheLookDrawsIt(t *testing.T) {
	for _, c := range []struct {
		look  kvitui.Look
		whole bool
	}{{kvitui.LookKvit, false}, {kvitui.LookWindows, true}, {kvitui.LookMac, false}} {
		t.Run(c.look.String(), func(t *testing.T) {
			var opacity *kvitui.Slider
			var lines []text.DrawnLine
			s := uitest.Open(t, uitest.Options{Look: c.look}, func(ui *kvitui.UI) unison.Paneler {
				first := kvitui.NewCheck(ui, "Include archived")
				opacity = kvitui.NewSlider(ui, "Opacity", 1)
				col := kvitui.Column(ui, kvitui.SizeSpace, kvitui.Left(first), kvitui.Width(ui, kvitui.Px(200), opacity))
				col.SetBorder(kvitui.Padding(ui, kvitui.SizeViewMargin))
				return col
			})
			var track geom.Rect
			s.Do(func() { track = rootRect(opacity) })
			mid := int(track.Y + track.Height/2)
			before := s.Capture()
			s.Do(func() {
				text.RecordLines(func(l text.DrawnLine) { lines = append(lines, l) })
				opacity.Focus()
			})
			s.Sync()
			s.Do(func() { text.RecordLines(nil) })
			after := s.Capture()
			changed := func(x int) bool { return !samePixel(before.At(x, mid), after.At(x, mid)) }
			if got := changed(int(track.X) - 6); got != c.whole {
				t.Errorf("six pixels before the track is a ring: %v, want %v", got, c.whole)
			}
			thumb := false
			for x := int(track.Right()) - 26; x < int(track.Right())+3; x++ {
				thumb = thumb || changed(x)
			}
			if thumb == c.whole {
				t.Errorf("the thumb has a ring of its own: %v, want %v", thumb, !c.whole)
			}
			if !c.whole {
				return
			}
			for _, l := range lines {
				if l.Words == "1" && changed(int(track.Right())+9) {
					t.Error("the ring reaches the slider's value")
				}
			}
		})
	}
}

// In the Windows look the dot in a slider's thumb grows with the pointer on
// the thumb and not on the rest of the track, and shrinks while the thumb is
// dragged.
func TestASlidersDotFollowsThePointerInTheWindowsLook(t *testing.T) {
	var opacity *kvitui.Slider
	s := uitest.Open(t, uitest.Options{Look: kvitui.LookWindows}, func(ui *kvitui.UI) unison.Paneler {
		opacity = kvitui.NewSlider(ui, "Opacity", 0.5)
		col := kvitui.Column(ui, kvitui.SizeSpace, kvitui.Width(ui, kvitui.Px(200), opacity))
		col.SetBorder(kvitui.Padding(ui, kvitui.SizeViewMargin))
		return col
	})
	var track geom.Rect
	s.Do(func() { track = rootRect(opacity) })
	middle := geom.NewPoint(track.X+track.Width/2, track.Y+track.Height/2)
	// How many rows of the thumb's middle column are nearer the accent than
	// the white of its disc: the accent has no red in it.
	dot := func() int {
		img, n := s.Capture(), 0
		for y := int(middle.Y) - 9; y < int(middle.Y)+9; y++ {
			if pixel(img, int(middle.X), y).R < 0.5 {
				n++
			}
		}
		return n
	}
	rest := dot()
	s.Screen.MouseMove(geom.NewPoint(track.X+20, middle.Y), 0)
	s.Sync()
	onTrack := dot()
	s.Screen.MouseMove(middle, 0)
	s.Sync()
	onThumb := dot()
	s.Screen.MouseDown(middle, unison.ButtonLeft, 0)
	s.Sync()
	dragged := dot()
	s.Screen.MouseUp(middle, unison.ButtonLeft, 0)
	if rest != 10 || onTrack != 10 || onThumb != 14 || dragged >= rest {
		t.Errorf("the dot is %d px at rest, %d with the pointer on the track, %d on the thumb and %d dragged, want 10, 10, 14 and less than 10",
			rest, onTrack, onThumb, dragged)
	}
}

// In Kvit's own look the number's room is the same for a short number on every
// stepper, and wider on one whose widest number and unit need more, so that
// none is cut. It is the same for every number of the range, so a press leaves
// the buttons where they are.
func TestAStepperHasRoomForItsWidestNumber(t *testing.T) {
	for _, size := range []int{tokens.MinInterfaceSize, tokens.DefaultInterfaceSize, tokens.MaxInterfaceSize} {
		t.Run(fmt.Sprintf("%d px", size), func(t *testing.T) {
			var copies, keep *kvitui.Stepper
			s := uitest.Open(t, uitest.Options{InterfaceSize: size}, func(ui *kvitui.UI) unison.Paneler {
				copies, keep = kvitui.NewStepper(ui, "Copies", 1, 5), kvitui.NewStepper(ui, "Days to keep", 1, 900)
				keep.Value, keep.Unit = 9, "days"
				return kvitui.Column(ui, kvitui.SizeSpace, kvitui.Left(copies), kvitui.Left(keep))
			})
			s.Do(func() {
				if got, want := copies.Children()[1].FrameRect().Width, float32(s.UI.Interface.Px(34)); got != want {
					t.Errorf("a short number has %.1f px, want %.1f", got, want)
				}
			})
			place := func() (plus geom.Rect) {
				s.Sync()
				s.Do(func() {
					number, figure := keep.Children()[1].FrameRect(), keep.Children()[1].Children()[0]
					if _, need, _ := figure.Sizes(geom.Size{}); number.Width < need.Width {
						t.Errorf("%d days has %.1f px, and needs %.1f", keep.Value, number.Width, need.Width)
					}
					plus = rootRect(keep.Children()[2])
				})
				return plus
			}
			before := place()
			s.Screen.Click(before.Center())
			if after := place(); keep.Value != 10 || after != before {
				t.Errorf("after a press the number is %d and the plus is at %v, and was at %v", keep.Value, after, before)
			}
			s.Do(func() { keep.Value = 900; keep.MarkForLayoutAndRedraw() })
			if after := place(); after != before {
				t.Errorf("at the end of the range the plus is at %v, and was at %v", after, before)
			}
		})
	}
}

// In Kvit's own look a stepper's number stands in the middle between the minus
// and the plus, however many digits it has, and with its unit when it has one.
func TestAStepperNumberIsInTheMiddle(t *testing.T) {
	for _, size := range []int{tokens.MinInterfaceSize, tokens.DefaultInterfaceSize, tokens.MaxInterfaceSize} {
		t.Run(fmt.Sprintf("%d px", size), func(t *testing.T) {
			var weight, days, shown *kvitui.Stepper
			s := uitest.Open(t, uitest.Options{InterfaceSize: size}, func(ui *kvitui.UI) unison.Paneler {
				weight = kvitui.NewStepper(ui, "Weight", 0, 10)
				days = kvitui.NewStepper(ui, "Days to keep", 1, 900)
				days.Value, days.Unit = 30, "days"
				shown = kvitui.NewStepper(ui, "Text size", 1, 40)
				shown.Shown = func(v int) (number, unit string) { return fmt.Sprint(v), "px" }
				col := kvitui.Column(ui, kvitui.SizeSpace, kvitui.Left(weight), kvitui.Left(days), kvitui.Left(shown))
				col.SetBorder(kvitui.Padding(ui, kvitui.SizeViewMargin))
				return col
			})
			for _, c := range []struct {
				stepper *kvitui.Stepper
				value   int
			}{{weight, 0}, {weight, 1}, {weight, 10}, {days, 1}, {days, 30}, {days, 900}, {shown, 1}, {shown, 14}} {
				var minus, plus geom.Rect
				var lines []text.DrawnLine
				s.Do(func() {
					c.stepper.Value = c.value
					c.stepper.MarkForLayoutAndRedraw()
				})
				s.Sync()
				s.Do(func() {
					kids := c.stepper.Children()
					minus, plus = rootRect(kids[0]), rootRect(kids[2])
					text.RecordLines(func(l text.DrawnLine) { lines = append(lines, l) })
					c.stepper.MarkForRedraw()
				})
				s.Capture()
				s.Do(func() { text.RecordLines(nil) })
				from, to := plus.X, minus.Right()
				for _, l := range lines {
					if l.Where.X >= minus.Right() && l.Where.Right() <= plus.X && l.Where.Y >= minus.Y-1 && l.Where.Bottom() <= minus.Bottom()+1 {
						from, to = min(from, l.Where.X), max(to, l.Where.Right())
					}
				}
				before, after := from-minus.Right(), plus.X-to
				if from >= to || max(before-after, after-before) > 1 {
					t.Errorf("%s at %d is drawn %.1f px after the minus and %.1f px before the plus", c.stepper.Label, c.value, before, after)
				}
			}
		})
	}
}

// A stepper's buttons are where the system puts them: the minus and the plus
// on each side of the number in Kvit's own look; after it in a system look,
// the up button first, beside the down one on Windows and above it on the
// Mac. Each does what it did, the number has room for its unit in a system
// look, and Kvit's own order comes back with its look.
func TestAStepperIsLaidOutAsTheLookLaysItOut(t *testing.T) {
	for _, look := range []kvitui.Look{kvitui.LookWindows, kvitui.LookMac} {
		t.Run(look.String(), func(t *testing.T) {
			var keep *kvitui.Stepper
			s := uitest.Open(t, uitest.Options{Look: look}, func(ui *kvitui.UI) unison.Paneler {
				keep = kvitui.NewStepper(ui, "Days to keep", 1, 90)
				keep.Value, keep.Unit = 30, "days"
				return kvitui.Left(keep)
			})
			var up, down geom.Rect
			s.Do(func() {
				kids := keep.Children()
				number, figure := kids[0].FrameRect(), kids[0].Children()[0]
				if _, need, _ := figure.Sizes(geom.Size{}); number.Width < need.Width {
					t.Errorf("the number has %.1f px, and needs %.1f", number.Width, need.Width)
				}
				up, down = rootRect(kids[1]), rootRect(kids[2])
				if f := kids[1].FrameRect(); f.X < number.Right() {
					t.Errorf("the up button starts at %.1f, before the number's end at %.1f", f.X, number.Right())
				}
			})
			if beside := down.X >= up.Right() && down.Y == up.Y; beside != (look == kvitui.LookWindows) {
				t.Errorf("the down button %v is beside the up one %v: %v", down, up, beside)
			}
			if below := down.Y >= up.Bottom() && down.X == up.X; below != (look == kvitui.LookMac) {
				t.Errorf("the down button %v is below the up one %v: %v", down, up, below)
			}
			middle := func(r geom.Rect) geom.Point { return geom.NewPoint(r.X+r.Width/2, r.Y+r.Height/2) }
			s.Screen.Click(middle(up))
			s.Screen.Click(middle(up))
			s.Screen.Click(middle(down))
			s.Do(func() {
				if keep.Value != 31 {
					t.Errorf("two presses up and one down from 30 left %d", keep.Value)
				}
			})
			s.SetLook(kvitui.LookKvit)
			s.Do(func() {
				kids := keep.Children()
				if minus, plus := kids[0].Self.(*kvitui.IconButton), kids[2].Self.(*kvitui.IconButton); minus.Symbol != "minus" || plus.Symbol != "plus" {
					t.Errorf("back in Kvit's own look the buttons are %q and %q", minus.Symbol, plus.Symbol)
				}
			})
		})
	}
}

// A paused bar and one held up by a problem take the system's own colours in
// the Windows look, and the theme's warning colour where the Mac has none.
func TestAStoppedBarTakesTheLooksColours(t *testing.T) {
	light := tokens.TokensFor(tokens.Light)
	windows, mac := lookColors(kvitui.LookWindows), lookColors(kvitui.LookMac)
	for _, c := range []struct {
		look            kvitui.Look
		paused, blocked palette.Color
	}{
		{kvitui.LookKvit, light.Warning, light.Danger},
		{kvitui.LookWindows, windows.Caution.Color, windows.Critical.Color},
		{kvitui.LookMac, lightIn(kvitui.LookMac).Warning, mac.Critical.Color},
	} {
		t.Run(c.look.String(), func(t *testing.T) {
			var paused, blocked *kvitui.Progress
			s := uitest.Open(t, uitest.Options{Look: c.look}, func(ui *kvitui.UI) unison.Paneler {
				paused = kvitui.NewProgress(ui, "Importing statement", 0.5)
				paused.Paused = true
				blocked = kvitui.NewProgress(ui, "Syncing accounts", 0.5)
				blocked.Problem = "Can't reach the bank"
				return kvitui.Width(ui, kvitui.Px(300), kvitui.Column(ui, kvitui.SizeSpace, kvitui.FullWidth(paused), kvitui.FullWidth(blocked)))
			})
			img := s.Capture()
			for p, want := range map[*kvitui.Progress]palette.Color{paused: c.paused, blocked: c.blocked} {
				var r geom.Rect
				s.Do(func() { r = rootRect(p) })
				if got := pixel(img, int(r.X)+20, int(r.Bottom())-2); !got.Equal(want) {
					t.Errorf("%q is filled with %s, want %s", p.Label, got, want)
				}
			}
		})
	}
}

// A progress ring is never smaller than 20 design pixels in a system look,
// and is the size it was given when that is larger. It is drawn in the
// look's accent, and moves from one step to the next.
func TestAProgressRingIsAtLeastTheLooksSize(t *testing.T) {
	for _, c := range []struct {
		look  kvitui.Look
		least float32
	}{{kvitui.LookKvit, 14}, {kvitui.LookWindows, 20}, {kvitui.LookMac, 20}} {
		for _, size := range []int{tokens.DefaultInterfaceSize, 2 * tokens.DefaultInterfaceSize} {
			t.Run(fmt.Sprintf("%s look at %d px", c.look, size), func(t *testing.T) {
				at := 550 * time.Millisecond
				ringClock(t, &at)
				var small, large *kvitui.ProgressRing
				s := uitest.Open(t, uitest.Options{Look: c.look, InterfaceSize: size, Motion: true}, func(ui *kvitui.UI) unison.Paneler {
					small = kvitui.NewProgressRing(ui, "Reading the statement")
					large = kvitui.NewProgressRing(ui, "Fetching the accounts")
					large.Diameter = kvitui.Px(48)
					return kvitui.Column(ui, kvitui.SizeSpace, kvitui.Left(small), kvitui.Left(large))
				})
				scale := float32(size) / tokens.DefaultInterfaceSize
				var box geom.Rect
				s.Do(func() {
					if got, want := small.FrameRect().Size, c.least*scale; got.Width != want || got.Height != want {
						t.Errorf("a ring is %v, want %v square", got, want)
					}
					if got, want := large.FrameRect().Size, 48*scale; got.Width != want || got.Height != want {
						t.Errorf("a ring told to be 48 is %v, want %v square", got, want)
					}
					box = rootRect(large)
				})
				first := s.Capture()
				if n := ringQuadrants(first, box, lookAccent(c.look)); n == [4]int{} {
					t.Error("the ring has none of the look's accent")
				}
				at += 100 * time.Millisecond
				s.Do(s.Window.MarkForRedraw)
				s.Sync()
				if sameIn(first, s.Capture(), box) {
					t.Error("a step later the ring is drawn as it was")
				}
			})
		}
	}
}

// popupBox is the box of the topmost popup in the window's content.
func popupBox(s *uitest.Session, fromTop int) geom.Rect {
	var r geom.Rect
	s.Do(func() {
		shown := s.Window.Popups()
		r = shown[len(shown)-1-fromTop].Panel.AsPanel().FrameRect()
	})
	return r
}

// A menu is as tall as the system's in a system look: 32 pixels to a line
// and 3 to a separator on Windows, 22 and 11 on the Mac, where Kvit's own are
// 28 and a hairline, in proportion at twice the interface size. Its words
// start at the menu's edge unless a line has a symbol or can have a tick.
func TestAMenuIsTheLooksOwnSize(t *testing.T) {
	for _, c := range []struct {
		look         kvitui.Look
		height, mark float32
	}{{kvitui.LookWindows, 1 + 2 + 2*32 + 3 + 2 + 1, 28}, {kvitui.LookMac, 1 + 4 + 2*22 + 11 + 4 + 1, 18}} {
		for _, size := range []int{tokens.DefaultInterfaceSize, 2 * tokens.DefaultInterfaceSize} {
			t.Run(fmt.Sprintf("%s look at %d px", c.look, size), func(t *testing.T) {
				var b *kvitui.Button
				s := uitest.Open(t, uitest.Options{Look: c.look, InterfaceSize: size}, func(ui *kvitui.UI) unison.Paneler {
					b = kvitui.NewButton(ui, "Account")
					return kvitui.Left(b)
				})
				open := func(symbol string) geom.Rect {
					var hide func()
					s.Do(func() {
						hide = s.UI.ShowMenu(b, "Account", []kvitui.MenuItem{
							{Text: "Open the statement", Symbol: symbol}, {Separator: true}, {Text: "Close"}})
					})
					s.Sync()
					r := popupBox(s, 0)
					s.Do(hide)
					s.Sync()
					return r
				}
				scale := float32(size) / tokens.DefaultInterfaceSize
				plain, marked := open(""), open("file")
				if plain.Height != c.height*scale {
					t.Errorf("the menu is %.1f tall, want %.1f", plain.Height, c.height*scale)
				}
				if got := marked.Width - plain.Width; got != c.mark*scale {
					t.Errorf("a symbol on a line makes the menu %.1f wider, want %.1f", got, c.mark*scale)
				}
			})
		}
	}
}

// A menu, a popover and a tooltip have a shadow in a system look, drawn
// below them on the window. Kvit's own look draws none, and neither does a
// system look in the high-contrast theme, where the outline marks them.
func TestWhatStandsAboveTheWindowHasAShadowInASystemLook(t *testing.T) {
	for _, c := range []struct {
		look   kvitui.Look
		theme  string
		shadow bool
	}{
		{kvitui.LookKvit, tokens.Light, false}, {kvitui.LookWindows, tokens.Light, true}, {kvitui.LookMac, tokens.Light, true},
		{kvitui.LookWindows, tokens.Dark, true}, {kvitui.LookMac, tokens.Dark, true},
		{kvitui.LookWindows, tokens.HighContrast, false}, {kvitui.LookMac, tokens.HighContrast, false},
	} {
		t.Run(fmt.Sprintf("%s look, %s", c.look, c.theme), func(t *testing.T) {
			var b *kvitui.Button
			s := uitest.Open(t, uitest.Options{Look: c.look, Theme: c.theme}, func(ui *kvitui.UI) unison.Paneler {
				b = kvitui.NewButton(ui, "Filter")
				return kvitui.Left(b)
			})
			ground := themeIn(c.look, c.theme).WindowBackground
			for name, show := range map[string]func() func(){
				"menu": func() func() { return s.UI.ShowMenu(b, "Filter", []kvitui.MenuItem{{Text: "All"}, {Text: "Settled"}}) },
				"popover": func() func() {
					p := kvitui.NewPopover(s.UI, "Filter", kvitui.NewCheck(s.UI, "Settled"))
					p.Open(b, kvitui.PlaceBelow(s.UI, b))
					return p.Close
				},
				"tooltip": func() func() { return s.UI.ShowTooltip(b, "Show some of the lines") },
			} {
				var hide func()
				s.Do(func() { hide = show() })
				s.Sync()
				r := popupBox(s, 0)
				under := pixel(s.Capture(), int(r.X+r.Width/2), int(r.Bottom())+1)
				darker := palette.ToOklch(under).L < palette.ToOklch(ground).L
				if darker != c.shadow || !c.shadow && !under.Equal(ground) {
					t.Errorf("under the %s is %s on a window of %s, which is a shadow: %v, want %v", name, under, ground, darker, c.shadow)
				}
				s.Do(hide)
				s.Sync()
			}
		})
	}
}

// A shadow is only drawn: a press on it reaches the control it lies on, and
// the menu above another popup has none of that popup's shadow on it.
func TestAShadowTakesNoPressAndLiesOnNothingAboveIt(t *testing.T) {
	for _, look := range []kvitui.Look{kvitui.LookWindows, kvitui.LookMac} {
		t.Run(look.String(), func(t *testing.T) {
			var name *kvitui.Label
			var b *kvitui.Button
			pressed := 0
			s := uitest.Open(t, uitest.Options{Look: look}, func(ui *kvitui.UI) unison.Paneler {
				name = kvitui.NewLabel(ui, "Payment")
				b = kvitui.NewButton(ui, "Reconcile")
				b.OnClick = func() { pressed++ }
				return kvitui.Column(ui, kvitui.SizeSpace, name, kvitui.Left(b))
			})
			s.Do(func() {
				card := kvitui.NewHoverCard(s.UI, kvitui.NewLabel(s.UI, "Payment to Harlow depot"))
				s.Window.Show(&kvitui.Popup{Panel: card, Anchor: b, Passive: true,
					Place: func(_ geom.Rect, size geom.Size) geom.Rect {
						at := b.RectToRoot(b.ContentRect(true))
						// Its bottom a third of the way down the button.
						return geom.NewRect(at.X, at.Y+at.Height/3-size.Height, size.Width, size.Height)
					}})
			})
			s.Sync()
			card := popupBox(s, 0)
			s.Screen.Click(geom.NewPoint(card.X+10, card.Bottom()+3))
			s.Sync()
			if pressed != 1 {
				t.Errorf("a press on the card's shadow pressed the button under it %d times, want once", pressed)
			}
			s.Do(func() {
				s.UI.ShowMenuAt(b, geom.Rect{}, "Payment", []kvitui.MenuItem{{Text: "Open the statement"}, {Text: "Close"}})
			})
			s.Sync()
			menu := popupBox(s, 0)
			if at := card.Bottom() + 2; at > menu.Bottom() || at < menu.Y {
				t.Fatalf("the menu at %v does not cover the card's shadow under %v", menu, card)
			}
			// Just below the card, in the menu's padding beside the words.
			got := pixel(s.Capture(), int(menu.X)+3, int(card.Bottom())+2)
			if want := lightIn(look).PopupBackground; !got.Equal(want) {
				t.Errorf("the menu over the card's shadow is %s, want its own ground %s", got, want)
			}
		})
	}
}

// Windows draws its focus ring round the line of a menu a key lit, and not
// round one the pointer lit, nor round the line whose submenu the keys have
// gone on to; the Mac and Kvit's own look draw no ring in a menu.
func TestWindowsRingsTheMenuLineAKeyLit(t *testing.T) {
	for _, look := range []kvitui.Look{kvitui.LookKvit, kvitui.LookWindows, kvitui.LookMac} {
		t.Run(look.String(), func(t *testing.T) {
			var b *kvitui.Button
			s := uitest.Open(t, uitest.Options{Look: look}, func(ui *kvitui.UI) unison.Paneler {
				b = kvitui.NewButton(ui, "Sort")
				return kvitui.Left(b)
			})
			s.Do(func() {
				s.UI.ShowMenu(b, "Sort", []kvitui.MenuItem{
					{Text: "Sort by", Items: []kvitui.MenuItem{{Text: "Date"}, {Text: "Amount"}}}, {Text: "Group by month"}})
			})
			s.Sync()
			ring := lookColors(kvitui.LookWindows).FocusOuter.Over(lightIn(look).PopupBackground)
			ringed := func(fromTop int) bool {
				// Two pixels in from the outline, a third of the way down the
				// first line.
				r := popupBox(s, fromTop)
				return sameColour(pixel(s.Capture(), int(r.X)+2, int(r.Y)+12), ring)
			}
			s.Screen.MouseMove(popupBox(s, 0).Point.Add(geom.NewPoint(30, 14)), 0)
			s.Sync()
			if ringed(0) {
				t.Error("the line the pointer lit is ringed")
			}
			s.Screen.KeyPress(unison.KeyDown, 0)
			s.Screen.KeyPress(unison.KeyUp, 0)
			s.Sync()
			if got, want := ringed(0), look == kvitui.LookWindows; got != want {
				t.Errorf("the line a key lit is ringed: %v, want %v", got, want)
			}
			s.Screen.KeyPress(unison.KeyRight, 0)
			s.Sync()
			if got, want := ringed(0), look == kvitui.LookWindows; got != want {
				t.Errorf("the first line of the submenu a key opened is ringed: %v, want %v", got, want)
			}
			if ringed(1) {
				t.Error("the line whose submenu has the keyboard is ringed too")
			}
			// WinUI lays a submenu 4 pixels over the menu it opened from.
			if got, want := popupBox(s, 1).Right()-popupBox(s, 0).X, map[kvitui.Look]float32{kvitui.LookWindows: 4}[look]; got != want {
				t.Errorf("the submenu lies %.1f over its menu, want %.1f", got, want)
			}
		})
	}
}

// A select's list is at least as wide as the select, and marks the chosen
// option as the look marks it: Windows with an accent bar at its start and
// its words where the other options' are, the Mac with a tick.
func TestASelectsListMarksItsChoiceAsTheLookDoes(t *testing.T) {
	for _, look := range []kvitui.Look{kvitui.LookWindows, kvitui.LookMac} {
		t.Run(look.String(), func(t *testing.T) {
			var sel *kvitui.Select
			s := uitest.Open(t, uitest.Options{Look: look}, func(ui *kvitui.UI) unison.Paneler {
				sel = kvitui.NewSelect(ui, "Currency", kvitui.Option{Value: "gbp", Label: "Pound"}, kvitui.Option{Value: "eur", Label: "Euro"})
				return kvitui.Width(ui, kvitui.Px(260), sel)
			})
			s.Do(sel.Focus)
			s.Screen.KeyPress(unison.KeySpace, 0)
			s.Sync()
			r := popupBox(s, 0)
			if r.Width != 260 {
				t.Errorf("the list is %.1f wide, want the select's 260", r.Width)
			}
			// The pointer on the other option, so the chosen one is unlit.
			s.Screen.MouseMove(geom.NewPoint(r.X+60, r.Bottom()-14), 0)
			s.Sync()
			light := tokens.TokensFor(tokens.Light)
			line := map[kvitui.Look]float32{kvitui.LookWindows: 35, kvitui.LookMac: 22}[look]
			if got, want := r.Height, 2*line+2*(1+4); got != want {
				t.Errorf("the list is %.1f tall, want %.1f", got, want)
			}
			// Where the bar is: at the side, half way down the first line.
			mark := pixel(s.Capture(), int(r.X)+1+5+1, int(r.Y+1+4+line/2))
			accent := tokens.WindowsColors(tokens.Light, light).Accent.Color
			if got, want := mark.Equal(accent), look == kvitui.LookWindows; got != want {
				t.Errorf("at the chosen option's start is %s, which is the accent bar: %v, want %v", mark, got, want)
			}
		})
	}
}

// The words of a select's list can be read, on the chosen line and on the one
// under the pointer, in every look and theme, and a picture in one ink has their
// colour. In the Windows look's high-contrast theme both
// lines are on the accent, and there the bar at the chosen one's start, in the
// colour of the words, tells it from the other.
func TestASelectsChosenLineCanBeReadAndToldFromTheLitOne(t *testing.T) {
	var sel *kvitui.Select
	chosenLogo, litLogo := &recordedPicture{natural: geom.NewSize(16, 16)}, &recordedPicture{natural: geom.NewSize(16, 16)}
	s := uitest.Open(t, uitest.Options{InterfaceSize: tokens.MaxInterfaceSize, Width: 1000, Height: 500}, func(ui *kvitui.UI) unison.Paneler {
		// Straight strokes, which cover whole pixels at this size.
		sel = kvitui.NewSelect(ui, "Agent",
			kvitui.Option{Value: "lit", Label: "HHH", Picture: kvitui.InkPicture(litLogo, nil)},
			kvitui.Option{Value: "chosen", Label: "HHHH", Picture: kvitui.InkPicture(chosenLogo, nil)})
		sel.Current = "chosen"
		return kvitui.Width(ui, kvitui.Px(260), sel)
	})
	for _, look := range threeLooks {
		s.SetLook(look)
		for _, theme := range tokens.BuiltInThemes() {
			s.SetTheme(theme)
			s.Sync()
			lines, _, _ := openList(s, sel)
			s.Screen.MouseMove(lines[0].Bounds.Center(), 0)
			drawn, img := drawnNow(s)
			where, list := look.String()+" look, "+theme, popupBox(s, 0).Point
			var starts [2]palette.Color
			for i, line := range []struct {
				name, words string
				logo        *recordedPicture
			}{{"the line under the pointer", "HHH", litLogo}, {"the chosen line", "HHHH", chosenLogo}} {
				box, ok := wordsOn(lines[i], drawn, line.words)
				if !ok {
					t.Fatalf("%s: %s does not draw its words", where, line.name)
				}
				ink, ground := inkOn(img, box)
				least := 4.45
				if i == 0 && look == kvitui.LookMac {
					least = 3.5 // the Mac's own white on its blue (decision L-3)
				}
				if got := palette.ContrastRatio(ink, ground); got < least {
					t.Errorf("%s: the words of %s, %s on %s, are %.2f:1, want %.1f:1", where, line.name, ink, ground, got, least)
				}
				// A chosen line that keeps its picture, as in the Windows look.
				if i == 0 || look == kvitui.LookWindows {
					at := line.logo.at[len(line.logo.at)-1].Center().Add(list)
					if got := pixel(img, int(at.X), int(at.Y)); !sameColour(got, ink) {
						t.Errorf("%s: the picture on %s is %s and its words %s", where, line.name, got, ink)
					}
				}
				// Just inside the line's ground, where the Windows look has its bar.
				m := s.UI.Interface
				starts[i] = pixel(img, int(lines[i].Bounds.X)+m.Px(5)+m.Px(3)/2, int(lines[i].Bounds.CenterY()))
			}
			if look == kvitui.LookWindows {
				if got := palette.ContrastRatio(starts[0], starts[1]); got < 3 {
					t.Errorf("%s: the chosen line's bar, %s on %s, is %.2f:1, want 3:1", where, starts[1], starts[0], got)
				}
			}
			closeList(s)
		}
	}
}

// A type-ahead's list hangs from its field in a system look, so its corners
// there are square and the others round: below the field the bottom ones are
// round, and above it, where there is no room below, the top ones.
func TestATypeAheadsListIsSquareWhereItMeetsItsField(t *testing.T) {
	for _, look := range []kvitui.Look{kvitui.LookWindows, kvitui.LookMac} {
		for _, above := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s look, above %v", look, above), func(t *testing.T) {
				var a *kvitui.TypeAhead
				s := uitest.Open(t, uitest.Options{Look: look, Theme: tokens.HighContrast}, func(ui *kvitui.UI) unison.Paneler {
					a = kvitui.NewTypeAhead(ui, "Category", false, kvitui.Suggestion{Label: "Groceries"}, kvitui.Suggestion{Label: "Garden"})
					room := 0
					if above {
						room = 760
					}
					return kvitui.Column(ui, kvitui.Px(0), kvitui.Height(ui, kvitui.Px(room), unison.NewPanel()), kvitui.Width(ui, kvitui.Px(220), a))
				})
				if above {
					s.Do(func() {
						at := a.RectToRoot(a.ContentRect(true))
						r := s.Window.ContentRect()
						r.Height = at.Bottom() + 20
						s.Window.SetContentRect(r)
					})
				}
				s.Do(a.Focus)
				s.Screen.Type("g")
				s.Sync()
				r := popupBox(s, 0)
				var field geom.Rect
				s.Do(func() { field = a.RectToRoot(a.ContentRect(true)) })
				if got := r.Y < field.Y; got != above {
					t.Fatalf("the list at %v is above the field at %v: %v, want %v", r, field, got, above)
				}
				// The outline reaches the corner's own pixel only where the
				// corner is square.
				img, ground := s.Capture(), tokens.TokensFor(tokens.HighContrast).WindowBackground
				right := int(r.Right()) - 1
				top, bottom := !pixel(img, right, int(r.Y)).Equal(ground), !pixel(img, right, int(r.Bottom())-1).Equal(ground)
				if top == above || bottom != above {
					t.Errorf("the top corner is square: %v, and the bottom one: %v, with the list above its field: %v", top, bottom, above)
				}
			})
		}
	}
}

// A window's menu bar is the system's height in a system look, 40 pixels on
// Windows and 24 on the Mac, and a tooltip and a popover keep the system's
// space round what they hold.
func TestAMenuBarATooltipAndAPopoverAreTheLooksOwnSize(t *testing.T) {
	for _, c := range []struct {
		look         kvitui.Look
		bar          float32
		tip, popover float32 // the space above and below the words together
	}{{kvitui.LookKvit, 24, 12, 24}, {kvitui.LookWindows, 40, 16, 34}, {kvitui.LookMac, 24, 8, 32}} {
		for _, size := range []int{tokens.DefaultInterfaceSize, 2 * tokens.DefaultInterfaceSize} {
			t.Run(fmt.Sprintf("%s look at %d px", c.look, size), func(t *testing.T) {
				var bar *kvitui.MenuBar
				var words *kvitui.Label
				s := uitest.Open(t, uitest.Options{Look: c.look, InterfaceSize: size, Width: 2000, Height: 1400}, func(ui *kvitui.UI) unison.Paneler {
					bar = kvitui.NewMenuBar(ui).AddMenu("&Statement", kvitui.MenuItem{Text: "Import"})
					words = kvitui.NewLabel(ui, "Match")
					words.Role = kvitui.RoleSmall
					return kvitui.Column(ui, kvitui.SizeSpace, kvitui.FullWidth(bar), kvitui.Left(words))
				})
				scale := float32(size) / tokens.DefaultInterfaceSize
				s.Do(func() {
					if got := bar.FrameRect().Height; got != c.bar*scale {
						t.Errorf("the menu bar is %.1f tall, want %.1f", got, c.bar*scale)
					}
					s.UI.ShowTooltip(words, "Match")
				})
				s.Sync()
				tip, line := popupBox(s, 0), float32(0)
				s.Do(func() { line = words.FrameRect().Height })
				if got := tip.Height - line; got < c.tip*scale-1 || got > c.tip*scale+1 {
					t.Errorf("the tooltip is %.1f taller than its words, want %.1f", got, c.tip*scale)
				}
				s.Do(func() {
					l := kvitui.NewLabel(s.UI, "Match")
					l.Role = kvitui.RoleSmall
					p := kvitui.NewPopover(s.UI, "Match", l)
					p.Open(words, kvitui.PlaceBelow(s.UI, words))
				})
				s.Sync()
				if got := popupBox(s, 0).Height - line; got < c.popover*scale-1 || got > c.popover*scale+1 {
					t.Errorf("the popover is %.1f taller than its words, want %.1f", got, c.popover*scale)
				}
			})
		}
	}
}
