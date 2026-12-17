package kvitui_test

import (
	"fmt"
	"image"
	"testing"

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
	ui, err := kvitui.New(kvitui.Options{IgnoreDesktop: true})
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
	ui, err := kvitui.New(kvitui.Options{IgnoreDesktop: true})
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
			ground := tokens.TokensFor(tokens.Light).WindowBackground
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
			ui, err := kvitui.New(kvitui.Options{IgnoreDesktop: true})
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
			ground := tokens.TokensFor(tokens.Light).WindowBackground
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
			ground := tokens.TokensFor(tokens.Light).WindowBackground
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
