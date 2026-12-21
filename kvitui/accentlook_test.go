package kvitui_test

import (
	"image"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/palette"
	"github.com/kvit-s/kvit-ui/kvitui/platform"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
)

// pixelsOf is how many pixels of a panel are in a colour.
func pixelsOf(s *uitest.Session, p unison.Paneler, c palette.Color) int {
	s.Sync()
	var r geom.Rect
	s.Do(func() { r = rootRect(p) })
	img, count := s.Capture(), 0
	for y := int(r.Y); y < int(r.Bottom()); y++ {
		for x := int(r.X); x < int(r.Right()); x++ {
			if sameColour(pixel(img, x, y), c) {
				count++
			}
		}
	}
	return count
}

// What Kvit draws of its own in the accent, which neither system has, is in
// the look's accent in every theme, and in the theme's own in Kvit's look. An
// accent the reader set in the app is drawn in Kvit's own look and gives way to
// the desktop's in a system look, except in the high-contrast theme, which
// keeps its own colours. An accent the desktop changes to is followed.
func TestWhatKvitDrawsOfItsOwnTakesTheLooksAccent(t *testing.T) {
	marks := map[string]unison.Paneler{}
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		chip := kvitui.NewChip(ui, "new")
		chip.Tone, chip.Strong = kvitui.ToneAccent, true
		chosen := kvitui.NewChipButton(ui, "Month")
		chosen.Selectable, chosen.Selected = true, true
		marks = map[string]unison.Paneler{
			"a chip": chip, "a chosen chip": chosen, "a badge": kvitui.NewBadge(ui, 3), "a signal": kvitui.NewSignal(ui, "1 needs you"),
			"a pip": kvitui.NewPip(ui, 5, 5), "a bar": kvitui.Width(ui, kvitui.Px(120), kvitui.NewBar(ui, 60, 100)),
			"a spark": kvitui.Width(ui, kvitui.Px(120), kvitui.NewSpark(ui, 3, 5, 8)),
		}
		var rows []unison.Paneler
		for _, m := range marks {
			rows = append(rows, kvitui.Left(m))
		}
		return kvitui.Column(ui, kvitui.SizeSpace, rows...)
	})
	check := func(where string, want palette.Color) {
		t.Helper()
		if got := s.UI.Theme.Tokens().Accent; !got.Equal(want) {
			t.Errorf("%s: the accent is %s, want %s", where, got, want)
		}
		for name, m := range marks {
			if pixelsOf(s, m, want) == 0 {
				t.Errorf("%s: nothing of %s is in the accent %s", where, name, want)
			}
		}
	}
	for _, theme := range tokens.BuiltInThemes() {
		s.SetTheme(theme)
		for _, look := range threeLooks {
			s.SetLook(look)
			check(look.String()+" look, "+theme, themeIn(look, theme).Accent)
		}
	}
	s.SetTheme(tokens.Light)
	own := palette.Hex("#aa3366")
	s.Do(func() { s.UI.Theme.SetAccentOverride(own.Hex()) })
	s.SetLook(kvitui.LookKvit)
	check("Kvit's look, the reader's accent", own)
	s.SetLook(kvitui.LookWindows)
	check("Windows look, the reader's accent", lightIn(kvitui.LookWindows).Accent)
	s.SetTheme(tokens.HighContrast)
	check("Windows look, high contrast, the reader's accent", own)
	s.SetTheme(tokens.Light)
	s.Do(func() {
		s.UI.Appearance.SetAccent(platform.Accent{Light: platform.RGB{R: 0xC5, G: 0x32, B: 0x01}, Dark: platform.RGB{R: 0xFE, G: 0x7E, B: 0x34}, Known: true})
	})
	check("Windows look, an orange desktop", palette.Hex("#c53201"))
}

// The words on Kvit's own marks are the look's on its accent, which the Mac
// keeps white, so that a badge reads as the buttons beside it do; and words in
// the accent are in the colour of the look's links. On a chip that colour can
// be read in the Windows look, and in the Mac's the words are a darker shade of
// it (TestTheWordsOfAChipCanBeRead).
func TestWordsInAndOnTheAccentAreTheLooks(t *testing.T) {
	for _, look := range []kvitui.Look{kvitui.LookWindows, kvitui.LookMac} {
		t.Run(look.String(), func(t *testing.T) {
			var badge, tinted, link unison.Paneler
			s := uitest.Open(t, uitest.Options{Look: look}, func(ui *kvitui.UI) unison.Paneler {
				chip := kvitui.NewChip(ui, "HHHHHH")
				chip.Tone = kvitui.ToneAccent
				badge, tinted, link = kvitui.NewBadge(ui, 88), chip, kvitui.NewLink(ui, "HHHHHH")
				return kvitui.Column(ui, kvitui.SizeSpace, kvitui.Left(badge), kvitui.Left(tinted), kvitui.Left(link))
			})
			s.SetInterfaceSize(tokens.MaxInterfaceSize) // strokes wide enough to show the words' own colour
			light := lightIn(look)
			if !light.OnAccent.Equal(palette.Hex("#ffffff")) {
				t.Errorf("the words on the accent are %s, want white", light.OnAccent)
			}
			if pixelsOf(s, badge, light.OnAccent) == 0 {
				t.Errorf("no word on the badge is in %s", light.OnAccent)
			}
			linked := map[string]unison.Paneler{"a link": link}
			if look == kvitui.LookWindows {
				linked["a chip in the accent"] = tinted
			}
			for name, p := range linked {
				if pixelsOf(s, p, light.Link) == 0 {
					t.Errorf("no word of %s is in the look's link colour %s", name, light.Link)
				}
			}
		})
	}
}

// A chart that draws one series in the accent and another in a chart colour
// takes one that can be told from the accent, whatever the desktop's is. With
// the systems' own blues, and always in Kvit's own look, that is the second.
func TestASeriesBesideTheAccentCanBeToldFromIt(t *testing.T) {
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler { return kvitui.NewLabel(ui, "") })
	orange := platform.Accent{Light: platform.RGB{R: 0xC5, G: 0x32, B: 0x01}, Dark: platform.RGB{R: 0xFE, G: 0x7E, B: 0x34}, Known: true}
	for _, accent := range []platform.Accent{{}, orange} {
		s.Do(func() { s.UI.Appearance.SetAccent(accent) })
		for _, theme := range tokens.BuiltInThemes() {
			s.SetTheme(theme)
			for _, look := range threeLooks {
				s.SetLook(look)
				var got palette.Color
				s.Do(func() { got = s.UI.InkBesideAccent().Of(s.UI) })
				tk := s.UI.Theme.Tokens()
				second := tk.Categorical(1)
				if moved := !got.Equal(second); moved && (look == kvitui.LookKvit || !accent.Known) {
					t.Errorf("%s look, %s: the series is %s, want the second chart colour %s", look, theme, got, second)
				}
				if d := palette.DeltaE(got, tk.Accent); look != kvitui.LookKvit && theme != tokens.HighContrast && d < 20 {
					t.Errorf("%s look, %s: the series %s is %.0f from the accent %s", look, theme, got, d, tk.Accent)
				}
			}
		}
	}
	s.SetTheme(tokens.Light)
	s.SetLook(kvitui.LookWindows)
	s.Do(func() {
		if second := s.UI.Theme.Tokens().Categorical(1); s.UI.InkBesideAccent().Of(s.UI).Equal(second) {
			t.Errorf("beside an orange accent the series is the orange %s", second)
		}
	})
}

// Selected text stands on the look's ground for it: Windows sets its words in
// white on the accent, and the Mac leaves them as they are on a tint. Kvit's
// own look has the theme's tint. A label whose text can be selected is the same.
func TestSelectedTextIsDrawnAsTheLookDrawsIt(t *testing.T) {
	for _, look := range threeLooks {
		t.Run(look.String(), func(t *testing.T) {
			var f *kvitui.Field
			var l *kvitui.Label
			s := uitest.Open(t, uitest.Options{Look: look}, func(ui *kvitui.UI) unison.Paneler {
				f, l = kvitui.NewField(ui), kvitui.NewLabel(ui, "HHHHHHHH")
				f.SetText("HHHHHHHH")
				l.Selectable = true
				return kvitui.Column(ui, kvitui.SizeSpace, kvitui.Width(ui, kvitui.Px(160), f), kvitui.Left(l))
			})
			s.SetInterfaceSize(tokens.MaxInterfaceSize)
			light := lightIn(look)
			ground, words := light.SelectionActiveTint, light.TextPrimary
			if look != kvitui.LookKvit {
				ground = lookColors(look).TextLit.Color
			}
			if look == kvitui.LookWindows {
				words = palette.Hex("#ffffff")
			}
			s.Do(func() { f.Focus(); f.Edit().SelectAll() })
			if pixelsOf(s, f, ground) == 0 || pixelsOf(s, f, words) == 0 {
				t.Errorf("the field's selected text is not in %s on %s", words, ground)
			}
			s.Do(func() { l.SetFocusable(true); l.RequestFocus() })
			if pixelsOf(s, l, ground) == 0 || pixelsOf(s, l, words) == 0 {
				t.Errorf("the label's selected text is not in %s on %s", words, ground)
			}
		})
	}
}

// The empty part of a bar of data has an outline in a system look, since its
// ground can hardly be told from a light card, and none in Kvit's own.
func TestAnEmptyBarCanBeSeenInASystemLook(t *testing.T) {
	for _, look := range threeLooks {
		t.Run(look.String(), func(t *testing.T) {
			bars := map[string]unison.Paneler{}
			s := uitest.Open(t, uitest.Options{Look: look}, func(ui *kvitui.UI) unison.Paneler {
				bars = map[string]unison.Paneler{"a bar": kvitui.NewBar(ui, 10, 100), "a stacked bar": kvitui.NewStackedBar(ui), "a gauge": kvitui.NewGauge(ui, 10, 100)}
				var rows []unison.Paneler
				for _, b := range bars {
					rows = append(rows, kvitui.Width(ui, kvitui.Px(120), b))
				}
				return kvitui.Column(ui, kvitui.SizeSpace, rows...)
			})
			s.Sync()
			var img image.Image = s.Capture()
			for name, b := range bars {
				var r geom.Rect
				s.Do(func() { r = rootRect(b) })
				edge := pixel(img, int(r.X+r.Width*0.8), int(r.Y))
				if got := sameColour(edge, lightIn(look).Border); got != (look != kvitui.LookKvit) {
					t.Errorf("the top of %s is %s, which is an outline: %v", name, edge, got)
				}
			}
		})
	}
}
