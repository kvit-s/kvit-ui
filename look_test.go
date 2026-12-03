package kvitui_test

import (
	"fmt"
	"image"
	"testing"

	kvitui "github.com/kvit-s/kvit-ui"
	"github.com/kvit-s/kvit-ui/palette"
	"github.com/kvit-s/kvit-ui/tokens"
	"github.com/kvit-s/kvit-ui/uitest"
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
