package kvitui_test

import (
	"reflect"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/palette"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
)

// A window's header, sidebar and status bar stand on the look's base and its
// body on the look's content ground. On Windows the body is a layer with a
// round corner beside the sidebar and a faint outline, so the header has no
// line under it; Kvit's own look and the Mac draw that line.
func TestAWindowsPartsStandOnTheLooksGrounds(t *testing.T) {
	for _, theme := range []string{tokens.Light, tokens.Dark} {
		for _, look := range threeLooks {
			t.Run(theme+", "+look.String(), func(t *testing.T) {
				var body *unison.Panel
				s := uitest.Open(t, uitest.Options{Look: look, Theme: theme}, func(ui *kvitui.UI) unison.Paneler {
					body = unison.NewPanel()
					return body
				})
				var header *kvitui.Header
				var sidebar *kvitui.Sidebar
				var status *kvitui.StatusBar
				s.Do(func() {
					header = kvitui.NewHeader(s.UI, "Ledger", nil)
					sidebar, status = kvitui.NewSidebar(s.UI, kvitui.NewSidebarItem(s.UI, "Notes", "note")), kvitui.NewStatusBar(s.UI)
					s.Window.SetHeader(header)
					s.Window.SetSidebar(sidebar)
					s.Window.SetStatusBar(status)
				})
				s.Sync()
				want := themeIn(look, theme)
				var head, side, foot geom.Rect
				s.Do(func() { head, side, foot = rootRect(header), rootRect(sidebar), rootRect(status) })
				img := s.Capture()
				at := func(x, y float32) palette.Color { return pixel(img, int(x), int(y)) }
				for _, part := range []struct {
					name      string
					got, want palette.Color
				}{
					{"header", at(head.CenterX(), head.CenterY()), want.PanelBackground},
					{"sidebar", at(side.CenterX(), foot.Y-20), want.PanelBackground},
					{"status bar", at(foot.CenterX(), foot.CenterY()), want.FooterBackground},
				} {
					if !sameColour(part.got, part.want) {
						t.Errorf("the %s is on %s, want %s", part.name, part.got, part.want)
					}
				}
				if got := at(head.CenterX(), foot.Y-20); !sameColour(got, want.WindowBackground) {
					t.Errorf("the body is on %s, want %s", got, want.WindowBackground)
				}
				// The first pixel of the body, beside the sidebar and under the
				// header, is outside the layer's round corner.
				corner := at(side.Right()+1, head.Bottom())
				if got := sameColour(corner, want.PanelBackground); got != (look == kvitui.LookWindows) {
					t.Errorf("the body's corner is %s, which is the base: %v", corner, got)
				}
				line := at(side.X+4, head.Bottom()-1)
				if got := !sameColour(line, want.PanelBackground); got != (look != kvitui.LookWindows) {
					t.Errorf("over the sidebar the header ends in %s, which is a line: %v", line, got)
				}
			})
		}
	}
}

// Choosing a look draws the theme with its colours, in every theme but the
// high-contrast one, and going back to Kvit's own puts the theme's own back.
func TestLeavingALookPutsTheThemesColoursBack(t *testing.T) {
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler { return kvitui.NewLabel(ui, "Payment") })
	for _, theme := range tokens.BuiltInThemes() {
		s.SetTheme(theme)
		for _, look := range []kvitui.Look{kvitui.LookWindows, kvitui.LookMac, kvitui.LookKvit} {
			s.SetLook(look)
			var got tokens.Tokens
			s.Do(func() { got = s.UI.Theme.Tokens() })
			if !reflect.DeepEqual(got, themeIn(look, theme)) {
				t.Errorf("%s look, %s theme: the theme's colours are not the look's", look, theme)
			}
			own := reflect.DeepEqual(got, tokens.TokensFor(theme))
			if want := look == kvitui.LookKvit || theme == tokens.HighContrast; own != want {
				t.Errorf("%s look, %s theme: the theme's own colours are drawn: %v, want %v", look, theme, own, want)
			}
		}
	}
}

// question is an open dialog with three answers, or with one.
func question(t *testing.T, look kvitui.Look, message bool) (*uitest.Session, *kvitui.Dialog) {
	form := kvitui.FormWindows
	if look == kvitui.LookMac {
		form = kvitui.FormMac
	}
	s := uitest.Open(t, uitest.Options{Look: look, Form: form}, func(ui *kvitui.UI) unison.Paneler { return kvitui.NewLabel(ui, "Payment") })
	var d *kvitui.Dialog
	s.Do(func() {
		if message {
			d = kvitui.NewMessage(s.UI, "Import finished", "212 payments were added.")
		} else {
			d = kvitui.NewDialog(s.UI, "Save changes?")
			d.Detail, d.ConfirmText, d.OtherText = "Your changes are lost if you don't save them.", "Save", "Don't save"
		}
		d.Open(s.Window)
	})
	s.Sync()
	return s, d
}

// buttonBoxes are the boxes of the buttons drawn under a dialog's content, in
// the window, from the left.
func buttonBoxes(s *uitest.Session, d *kvitui.Dialog) []geom.Rect {
	var out []geom.Rect
	s.Do(func() {
		for _, c := range d.Children() {
			if b, ok := c.Self.(*kvitui.Button); ok {
				out = append(out, rootRect(b))
			}
		}
	})
	for i := range out {
		for j := i + 1; j < len(out); j++ {
			if out[j].X < out[i].X {
				out[i], out[j] = out[j], out[i]
			}
		}
	}
	return out
}

// sameWidth reports whether two boxes are as wide as each other, but for the
// rounding of a width divided in three.
func sameWidth(a, b geom.Rect) bool { return max(a.Width, b.Width)-min(a.Width, b.Width) < 0.01 }

// Windows gives a dialog's buttons equal widths across it, on a ground of their
// own below the content, and one button alone the half at the end. The Mac's
// buttons are as wide as their words, on the dialog's one ground.
func TestADialogsButtonsAreLaidOutAsTheLookLaysThem(t *testing.T) {
	for _, look := range []kvitui.Look{kvitui.LookWindows, kvitui.LookMac} {
		t.Run(look.String(), func(t *testing.T) {
			s, d := question(t, look, false)
			var box geom.Rect
			s.Do(func() { box = rootRect(d) })
			c, light := lookColors(look), lightIn(look)
			base := c.Dialog.Over(light.WindowBackground)
			above, below := c.DialogTop.Over(base), base
			img := s.Capture()
			if got := pixel(img, int(box.CenterX()), int(box.Y)+6); !sameColour(got, above) {
				t.Errorf("above its title the dialog is %s, want %s", got, above)
			}
			if got := pixel(img, int(box.CenterX()), int(box.Bottom())-6); !sameColour(got, below) {
				t.Errorf("below its buttons the dialog is %s, want %s", got, below)
			}
			if got, want := !sameColour(above, below), look == kvitui.LookWindows; got != want {
				t.Errorf("the buttons have a ground of their own: %v, want %v", got, want)
			}
			b := buttonBoxes(s, d)
			if len(b) != 3 {
				t.Fatalf("%d buttons, want 3", len(b))
			}
			equal := sameWidth(b[0], b[1]) && sameWidth(b[1], b[2])
			if equal != (look == kvitui.LookWindows) {
				t.Errorf("the buttons are %.1f, %.1f and %.1f wide, equal: %v", b[0].Width, b[1].Width, b[2].Width, equal)
			}
		})
		t.Run(look.String()+", a message", func(t *testing.T) {
			s, d := question(t, look, true)
			var box geom.Rect
			s.Do(func() { box = rootRect(d) })
			one := buttonBoxes(s, d)
			if len(one) != 1 {
				t.Fatalf("a message has %d buttons, want 1", len(one))
			}
			if half := one[0].X >= box.CenterX() && one[0].Width > box.Width/3; half != (look == kvitui.LookWindows) {
				t.Errorf("a message's one button is at %v in %v, which is the end half: %v", one[0], box, half)
			}
		})
	}
}

// Behind a dialog the window is shaded as the look shades it, darker than it
// was, and more so beside the dialog, where its shadow lies on the shade.
func TestADialogShadesTheWindowAndHasAShadow(t *testing.T) {
	for _, look := range []kvitui.Look{kvitui.LookWindows, kvitui.LookMac} {
		t.Run(look.String(), func(t *testing.T) {
			s, d := question(t, look, false)
			var box geom.Rect
			s.Do(func() { box = rootRect(d) })
			img := s.Capture()
			shaded := lookColors(look).Smoke.Over(lightIn(look).WindowBackground)
			if got := pixel(img, 4, 4); !sameColour(got, shaded) {
				t.Errorf("behind the dialog the window is %s, want %s", got, shaded)
			}
			under := pixel(img, int(box.CenterX()), int(box.Bottom())+3)
			if palette.ToOklch(under).L >= palette.ToOklch(shaded).L {
				t.Errorf("under the dialog is %s, no darker than the shade, %s", under, shaded)
			}
		})
	}
}

// In Kvit's own look the shade behind a dialog darkens the window in every
// theme: its ground, unless that is already black, and what is drawn on it.
func TestADialogNeverLightensTheWindow(t *testing.T) {
	for _, theme := range tokens.BuiltInThemes() {
		t.Run(theme, func(t *testing.T) {
			var mark *kvitui.Badge
			s := uitest.Open(t, uitest.Options{Theme: theme}, func(ui *kvitui.UI) unison.Paneler {
				mark = kvitui.NewBadge(ui, 8)
				return kvitui.Left(mark)
			})
			light := func(x, y float32) float64 { return palette.RelativeLuminance(colourAt(s, mark, x, y)) }
			var box geom.Rect
			s.Do(func() { box = mark.ContentRect(true) })
			ground, fill := light(box.Width+20, box.Height+20), light(box.Width/2, 2)
			s.Do(func() {
				d := kvitui.NewDialog(s.UI, "Save changes?")
				d.ConfirmText = "Save"
				d.Open(s.Window)
			})
			if got := light(box.Width+20, box.Height+20); got > ground || got == ground && ground > 0 {
				t.Errorf("behind a dialog the window's ground has the luminance %.3f, and %.3f without one", got, ground)
			}
			if got := light(box.Width/2, 2); got >= fill {
				t.Errorf("behind a dialog a badge has the luminance %.3f, and %.3f without one", got, fill)
			}
		})
	}
}

// A toast has a stripe in its tone down its side in Kvit's own look; in a
// system look its ground is a popover's and only the symbol is in the tone.
func TestAToastHasNoStripeInASystemLook(t *testing.T) {
	for _, look := range threeLooks {
		t.Run(look.String(), func(t *testing.T) {
			var toast *kvitui.Toast
			s := uitest.Open(t, uitest.Options{Look: look}, func(ui *kvitui.UI) unison.Paneler {
				toast = kvitui.NewToast(ui, "Two rows could not be matched")
				toast.Tone = kvitui.ToneWarning
				return kvitui.Left(toast)
			})
			var box geom.Rect
			s.Do(func() { box = toast.ContentRect(false) })
			ground := lightIn(look).PopupBackground
			if got := !sameColour(colourAt(s, toast, 2, box.CenterY()), ground); got != (look == kvitui.LookKvit) {
				t.Errorf("a stripe at the toast's side: %v", got)
			}
			if got := colourAt(s, toast, 8, box.CenterY()); !sameColour(got, ground) {
				t.Errorf("the toast's ground is %s, want %s", got, ground)
			}
		})
	}
}

// A notice's ground says its tone on Windows, as WinUI's InfoBar does; on the
// Mac it is a card's, and the symbol alone says it.
func TestANoticeStandsOnTheLooksGround(t *testing.T) {
	for _, look := range []kvitui.Look{kvitui.LookWindows, kvitui.LookMac} {
		t.Run(look.String(), func(t *testing.T) {
			tones := []kvitui.Tone{kvitui.ToneInfo, kvitui.ToneSuccess, kvitui.ToneWarning, kvitui.ToneDanger}
			notices := make([]unison.Paneler, len(tones))
			s := uitest.Open(t, uitest.Options{Look: look}, func(ui *kvitui.UI) unison.Paneler {
				for i, tone := range tones {
					n := kvitui.NewNotice(ui, "Payment")
					n.Tone = tone
					notices[i] = kvitui.FullWidth(n)
				}
				return kvitui.Width(ui, kvitui.Px(400), kvitui.Column(ui, kvitui.SizeSpace, notices...))
			})
			c, light := lookColors(look), lightIn(look)
			grounds := []tokens.Tint{c.Info, c.Good, c.Wait, c.Stop}
			for i, n := range notices {
				want := light.ListBackground
				if look == kvitui.LookWindows {
					want = grounds[i].Over(light.WindowBackground)
				}
				if got := colourAt(s, n, 200, 5); !sameColour(got, want) {
					t.Errorf("a notice of tone %v is on %s, want %s", tones[i], got, want)
				}
			}
		})
	}
}

// A chosen card is filled with the selection colour in Kvit's own look, and
// outlined in the accent in a system look, on the ground every card has.
func TestAChosenCardIsMarkedAsTheLookMarksIt(t *testing.T) {
	for _, look := range threeLooks {
		t.Run(look.String(), func(t *testing.T) {
			var chosen *kvitui.Card
			s := uitest.Open(t, uitest.Options{Look: look}, func(ui *kvitui.UI) unison.Paneler {
				chosen = kvitui.NewCard(ui, kvitui.NewLabel(ui, "Joint"))
				chosen.Selected = true
				return kvitui.Left(chosen)
			})
			light := lightIn(look)
			var box geom.Rect
			s.Do(func() { box = chosen.ContentRect(true) })
			edge, inside := colourAt(s, chosen, box.X+1.5, box.CenterY()), colourAt(s, chosen, box.X+5, box.CenterY())
			if got := sameColour(edge, lookAccent(look)); got != (look != kvitui.LookKvit) {
				t.Errorf("a chosen card's edge is %s, which is the accent: %v", edge, got)
			}
			want := light.ListBackground
			if look == kvitui.LookKvit {
				want = light.SelectionTint
			}
			if !sameColour(inside, want) {
				t.Errorf("a chosen card's ground is %s, want %s", inside, want)
			}
		})
	}
}
