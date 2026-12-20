package kvitui_test

import (
	"image"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/palette"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/check"
)

// darkest is the darkest colour drawn in a box of a picture.
func darkest(img image.Image, r geom.Rect) palette.Color {
	out, least := palette.Color{}, 2.0
	for y := int(r.Y); y < int(r.Bottom()); y++ {
		for x := int(r.X); x < int(r.Right()); x++ {
			if c := pixel(img, x, y); palette.RelativeLuminance(c) < least {
				out, least = c, palette.RelativeLuminance(c)
			}
		}
	}
	return out
}

// A switch says the app's words in place of On or Off: on the Windows form
// in Kvit's own look and in Windows', and on the macOS form after the
// checkbox it draws a switch of small scope as, where it says no On or Off.
// While the switch is disabled the words keep the muted colour, so they can
// be read, where a disabled switch's On is in the disabled colour; the switch
// is as wide as its words; and a screen reader is told them as its
// description.
func TestASwitchSaysTheAppsWordsInPlaceOfOnOrOff(t *testing.T) {
	for _, c := range []struct {
		form  kvitui.Form
		look  kvitui.Look
		plain string // what a switch without the app's words says
	}{
		{kvitui.FormWindows, kvitui.LookKvit, "On"},
		{kvitui.FormWindows, kvitui.LookWindows, "On"},
		{kvitui.FormMac, kvitui.LookMac, ""},
	} {
		t.Run(c.form.String()+" "+c.look.String(), func(t *testing.T) {
			var needed, plain *kvitui.Switch
			s := uitest.Open(t, uitest.Options{Form: c.form, Look: c.look}, func(ui *kvitui.UI) unison.Paneler {
				switchOf := func(name string) *kvitui.Switch {
					sw := kvitui.NewSwitch(ui, "")
					sw.Name, sw.SmallScope, sw.Checked = name, true, true
					sw.SetEnabled(false)
					return sw
				}
				needed, plain = switchOf("Enable Atlas"), switchOf("Enable Borealis")
				needed.OnText = "Needed for Ask"
				return kvitui.Column(ui, kvitui.SizeSpace, kvitui.Left(needed), kvitui.Left(plain))
			})
			lines := drawn(s)
			words, ok := lines["Needed for Ask"]
			if !ok {
				t.Fatalf("the app's words are not drawn; the lines drawn are %v", lines)
			}
			var box geom.Rect
			s.Do(func() { box = rootRect(needed) })
			if !box.Contains(words) {
				t.Errorf("the app's words are drawn at %v, outside the switch at %v", words, box)
			}
			if _, says := lines["On"]; says != (c.plain != "") {
				t.Errorf("a switch without the app's words says On: %v, want %v", says, c.plain != "")
			}
			var wide, narrow float32
			s.Do(func() {
				_, size, _ := needed.AsPanel().Sizes(geom.Size{})
				wide = size.Width
				_, size, _ = plain.AsPanel().Sizes(geom.Size{})
				narrow = size.Width
			})
			if wide-narrow < words.Width-lines["On"].Width-1 {
				t.Errorf("the switch with the app's words is %v wide and one saying %q %v", wide, c.plain, narrow)
			}

			k, img := lightIn(c.look), s.Capture()
			if got := darkest(img, words); palette.RelativeLuminance(got) >= palette.RelativeLuminance(k.TextDisabled) {
				t.Errorf("the words of a disabled switch are at darkest %s, as faint as the disabled colour %s; want the muted %s",
					got, k.TextDisabled, k.TextMuted)
			}
			if on, ok := lines["On"]; ok {
				if got := darkest(img, on); palette.RelativeLuminance(got) < palette.RelativeLuminance(k.TextDisabled) {
					t.Errorf("a disabled switch's On is at darkest %s, darker than the disabled colour %s", got, k.TextDisabled)
				}
			}

			if n := s.Node(needed); n == nil || n.Name != "Enable Atlas" || n.Description != "Needed for Ask" || n.Checked != check.On {
				t.Errorf("the switch with the app's words is told as %+v", n)
			}
			if n := s.Node(plain); n == nil || n.Description != "" {
				t.Errorf("a switch without the app's words is told as %+v", n)
			}
		})
	}
}

// OnText and OffText follow the switch: a press that turns it off has it
// say OffText, and where only one is given the other state keeps On or Off
// on the Windows form.
func TestASwitchsOwnWordsFollowItsState(t *testing.T) {
	var images, sidebar *kvitui.Switch
	s := uitest.Open(t, uitest.Options{Form: kvitui.FormWindows}, func(ui *kvitui.UI) unison.Paneler {
		images = kvitui.NewSwitch(ui, "Images")
		images.Checked, images.OnText, images.OffText = true, "Shown", "Hidden"
		sidebar = kvitui.NewSwitch(ui, "Sidebar")
		sidebar.Checked, sidebar.OnText = true, "Needed for the menu"
		return kvitui.Column(ui, kvitui.SizeSpace, kvitui.Left(images), kvitui.Left(sidebar))
	})
	saying := func(want ...string) {
		t.Helper()
		lines := drawn(s)
		for _, w := range want {
			if _, ok := lines[w]; !ok {
				t.Errorf("%q is not drawn; the lines drawn are %v", w, lines)
			}
		}
	}
	saying("Images  Shown", "Sidebar  Needed for the menu")
	s.Screen.Click(s.Screen.PanelCenter(images))
	s.Screen.Click(s.Screen.PanelCenter(sidebar))
	saying("Images  Hidden", "Sidebar  Off")
	if n := s.Node(images); n == nil || n.Description != "Hidden" || n.Checked != check.Off {
		t.Errorf("the switch turned off is told as %+v", n)
	}
	if n := s.Node(sidebar); n == nil || n.Description != "" {
		t.Errorf("a switch saying Off is told as %+v", n)
	}
}

// In the Windows look the focus ring goes round the app's words as it goes
// round On: past their end, and not across the row the switch fills.
func TestTheRingGoesRoundASwitchsOwnWords(t *testing.T) {
	var sw *kvitui.Switch
	s := uitest.Open(t, uitest.Options{Look: kvitui.LookWindows, Form: kvitui.FormWindows}, func(ui *kvitui.UI) unison.Paneler {
		first := kvitui.NewCheck(ui, "Include archived")
		sw = kvitui.NewSwitch(ui, "")
		sw.Name, sw.SmallScope, sw.Checked, sw.OnText = "Enable Atlas", true, true, "Needed for Ask"
		return kvitui.Column(ui, kvitui.SizeSpace, kvitui.Left(first), kvitui.Width(ui, kvitui.Px(400), sw))
	})
	words := drawn(s)["Needed for Ask"]
	before := s.Capture()
	s.Do(sw.Focus)
	s.Sync()
	after := s.Capture()
	var row geom.Rect
	s.Do(func() { row = rootRect(sw) })
	mid := int(row.Y + row.Height/2)
	ringed := false
	for x := int(words.Right()) + 1; x < int(words.Right())+12; x++ {
		ringed = ringed || !samePixel(before.At(x, mid), after.At(x, mid))
	}
	if !ringed {
		t.Error("no ring within 12 pixels after the app's words")
	}
	if far := pixel(after, int(row.Right())+2, mid); !far.Equal(lightIn(kvitui.LookWindows).WindowBackground) {
		t.Errorf("past the row's end is %s, a ring across the whole row", far)
	}
}
