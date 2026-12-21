package kvitui_test

import (
	"image"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/palette"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/paintstyle"
)

var chipTones = map[string]kvitui.Tone{
	"neutral": kvitui.ToneNeutral, "accent": kvitui.ToneAccent, "success": kvitui.ToneSuccess,
	"warning": kvitui.ToneWarning, "danger": kvitui.ToneDanger, "info": kvitui.ToneInfo,
}

// chipPair is a chip and a chip button of the same word, tone and strength.
type chipPair struct {
	name   string
	chip   *kvitui.Chip
	button *kvitui.ChipButton
}

func chipPairs(ui *kvitui.UI) []chipPair {
	var pairs []chipPair
	for name, tone := range chipTones {
		for _, strong := range []bool{false, true} {
			p := chipPair{name, kvitui.NewChip(ui, "HHHH"), kvitui.NewChipButton(ui, "HHHH")}
			if strong {
				p.name += ", strong"
			}
			p.chip.Tone, p.chip.Strong = tone, strong
			p.button.Tone, p.button.Strong = tone, strong
			pairs = append(pairs, p)
		}
	}
	return pairs
}

// edgeLine is how far a panel's outline stands out from the ground inside it,
// as a contrast ratio, which is of lightness alone and knows no hue: 1 for a
// panel without an outline. It is read down the middle of the panel's top
// edge, from the first pixel to the last one above the words.
func edgeLine(img image.Image, r geom.Rect) float64 {
	x, top := int(r.CenterX()), int(r.Y)
	inside, most := pixel(img, x, top+3), 1.0
	for y := top; y < top+3; y++ {
		most = max(most, palette.ContrastRatio(pixel(img, x, y), inside))
	}
	return most
}

// A chip does nothing and a chip button opens something, and which is which can
// be seen before the pointer or the keyboard is on either, without telling
// colours apart: the button has an outline and the chip has none. That holds in
// every tone, tinted and filled, in every theme and in every look. They are the
// same size.
func TestAChipCanBeToldFromAChipButtonAtRest(t *testing.T) {
	// A line this much lighter or darker than its ground is seen in greys. The
	// faint border the neutral chip button once had is 1.2 from its own.
	const seen = 2
	var pairs []chipPair
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		pairs = chipPairs(ui)
		var rows []unison.Paneler
		for _, p := range pairs {
			rows = append(rows, kvitui.Left(kvitui.Row(ui, kvitui.SizeSpace, p.chip, p.button)))
		}
		return kvitui.Column(ui, kvitui.SizeSpace, rows...)
	})
	for _, look := range threeLooks {
		s.SetLook(look)
		for _, theme := range tokens.BuiltInThemes() {
			s.SetTheme(theme)
			s.Sync()
			img := s.Capture()
			for _, p := range pairs {
				var chip, button geom.Rect
				s.Do(func() { chip, button = rootRect(p.chip), rootRect(p.button) })
				where := look.String() + " look, " + theme + ", " + p.name
				if chip.Size != button.Size {
					t.Errorf("%s: the chip is %v and the chip button %v", where, chip.Size, button.Size)
				}
				if got := edgeLine(img, chip); got > 1.01 {
					t.Errorf("%s: the chip, which does nothing, has an outline %.2f:1 from its ground", where, got)
				}
				if got := edgeLine(img, button); got < seen {
					t.Errorf("%s: the chip button's outline is %.2f:1 from its ground, want %d:1", where, got, seen)
				}
			}
		}
	}
}

// chipGrounds are the surfaces of a window a chip may be on.
var chipGrounds = map[string]kvitui.Ink{
	"the window": kvitui.InkWindowBackground, "a panel": kvitui.InkPanelBackground,
	"a card": kvitui.InkListBackground, "a popup": kvitui.InkPopupBackground,
}

// surface is a panel filled with one of a window's grounds, with room round
// what is on it.
func surface(ui *kvitui.UI, ground kvitui.Ink, content unison.Paneler) unison.Paneler {
	p := kvitui.Column(ui, kvitui.SizeSpace, content)
	p.SetBorder(kvitui.Padding(ui, kvitui.SizeSpace))
	p.DrawCallback = func(gc *unison.Canvas, _ geom.Rect) {
		r := p.ContentRect(true)
		gc.DrawRect(r, kvitui.Color(ground.Of(ui)).Paint(gc, r, paintstyle.Fill))
	}
	return p
}

// tags is a tag without a colour and one in each colour a reader can choose.
func tags(ui *kvitui.UI) map[string]*kvitui.Tag {
	all := map[string]*kvitui.Tag{"untinted": kvitui.NewTag(ui, "HHHH")}
	for i, c := range tokens.ColorPalette() {
		t := kvitui.NewTag(ui, "HHHH")
		t.SetTint(c)
		all[tokens.ColorPaletteNames()[i]] = t
	}
	return all
}

// A tag does nothing when pressed either, so it has no outline, in any colour,
// theme or look.
func TestATagHasNoOutline(t *testing.T) {
	var all map[string]*kvitui.Tag
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		all = tags(ui)
		var row []unison.Paneler
		for _, tag := range all {
			row = append(row, tag)
		}
		return kvitui.Left(kvitui.Row(ui, kvitui.SizeSpace, row...))
	})
	for _, look := range threeLooks {
		s.SetLook(look)
		for _, theme := range tokens.BuiltInThemes() {
			s.SetTheme(theme)
			s.Sync()
			img := s.Capture()
			for name, tag := range all {
				var r geom.Rect
				s.Do(func() { r = rootRect(tag) })
				if got := edgeLine(img, r); got > 1.01 {
					t.Errorf("%s look, %s: the %s tag has an outline %.2f:1 from its ground", look, theme, name, got)
				}
			}
		}
	}
}

// A chip and a tag have no outline to be seen by, so their ground can be told
// from every surface of a window. ChipBackground, 0.7 from a panel's ground in
// the light theme, cannot. In the high-contrast theme, whose surfaces are black
// or nearly so, it is told by its lightness as well.
func TestAChipsGroundCanBeSeenOnEverySurface(t *testing.T) {
	type placed struct {
		where string
		under unison.Paneler
		marks map[string]unison.Paneler
	}
	var all []placed
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		var rows []unison.Paneler
		for name, ink := range chipGrounds {
			p := placed{where: name, marks: map[string]unison.Paneler{}}
			var row []unison.Paneler
			for _, c := range chipPairs(ui) {
				p.marks["the chip, "+c.name] = c.chip
				row = append(row, c.chip)
			}
			for name, tag := range tags(ui) {
				p.marks["the tag, "+name] = tag
				row = append(row, tag)
			}
			p.under = surface(ui, ink, kvitui.Left(kvitui.Row(ui, kvitui.SizeSpace, row...)))
			all, rows = append(all, p), append(rows, p.under)
		}
		return kvitui.Column(ui, kvitui.SizeSpace, rows...)
	})
	for _, look := range threeLooks {
		s.SetLook(look)
		for _, theme := range tokens.BuiltInThemes() {
			s.SetTheme(theme)
			s.Sync()
			img := s.Capture()
			for _, p := range all {
				var under geom.Rect
				s.Do(func() { under = rootRect(p.under) })
				ground := pixel(img, int(under.X)+2, int(under.Y)+2)
				for name, m := range p.marks {
					var r geom.Rect
					s.Do(func() { r = rootRect(m) })
					got := pixel(img, int(r.CenterX()), int(r.Y)+2)
					where := look.String() + " look, " + theme + ", " + name + " on " + p.where
					if d := palette.DeltaE(got, ground); d < 5 {
						t.Errorf("%s: its ground %s is %.1f from %s, want 5", where, got, d, ground)
					}
					if ratio := palette.ContrastRatio(got, ground); theme == tokens.HighContrast && ratio < 1.3 {
						t.Errorf("%s: its ground %s is %.2f:1 from %s, want 1.3:1", where, got, ratio, ground)
					}
				}
			}
		}
	}
}

// The words on a tag can be read as small text can, in the colours a reader is
// offered and in ones an app may add, however pale or dark: a tag has less of a
// colour that its words would not show on. That holds on every surface of a
// window and on a selected row.
func TestATagsWordsCanBeRead(t *testing.T) {
	marks := map[*kvitui.Tag]string{}
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		row := func(where string) []unison.Paneler {
			all := tags(ui)
			delete(all, "untinted")
			for name, c := range map[string]string{"white": "#ffffff", "black": "#000000", "pale yellow": "#fdf3a9"} {
				all[name] = kvitui.NewTag(ui, "HHHH")
				all[name].SetTint(palette.Hex(c))
			}
			var row []unison.Paneler
			for name, tag := range all {
				marks[tag] = "the " + name + " tag on " + where
				row = append(row, tag)
			}
			return row
		}
		var rows []unison.Paneler
		for name, ink := range chipGrounds {
			selected := kvitui.NewListRow(ui, row("a selected row on "+name)...)
			selected.Selected, selected.Interactive = true, true
			rows = append(rows, surface(ui, ink, kvitui.Column(ui, kvitui.SizeSpace,
				kvitui.Left(kvitui.Row(ui, kvitui.SizeSpace, row(name)...)), selected)))
		}
		held := kvitui.NewListRow(ui, row("the row the keyboard is on")...)
		held.Selected, held.Interactive = true, true
		held.Focus()
		return kvitui.Column(ui, kvitui.SizeSpace, append(rows, kvitui.Column(ui, kvitui.SizeSpace, held))...)
	})
	for _, look := range threeLooks {
		s.SetLook(look)
		for _, theme := range tokens.BuiltInThemes() {
			s.SetTheme(theme)
			s.Sync()
			img := s.Capture()
			for tag, name := range marks {
				var r geom.Rect
				s.Do(func() { r = rootRect(tag) })
				words, ground := s.UI.Theme.Tokens().TextPrimary, pixel(img, int(r.CenterX()), int(r.Y)+2)
				if got := palette.ContrastRatio(words, ground); got < 4.5 {
					t.Errorf("%s look, %s: the words of %s, %s on %s, are %.2f:1, want 4.5:1", look, theme, name, words, ground, got)
				}
			}
		}
	}
}

// inkOn is the colour a chip's words are drawn in: the one furthest from its
// ground of the pixels inside its edge. The words are of straight strokes, one
// of which covers a whole pixel at the largest interface size.
func inkOn(img image.Image, r geom.Rect) (ink, ground palette.Color) {
	ground = pixel(img, int(r.CenterX()), int(r.Y)+2)
	ink, most := ground, 1.0
	seen := map[palette.Color]bool{}
	for y := int(r.Y) + 3; y < int(r.Bottom())-3; y++ {
		for x := int(r.X) + 3; x < int(r.Right())-3; x++ {
			c := pixel(img, x, y)
			if seen[c] {
				continue
			}
			seen[c] = true
			if ratio := palette.ContrastRatio(c, ground); ratio > most {
				ink, most = c, ratio
			}
		}
	}
	return ink, ground
}

// The words of a chip and a chip button can be read as small text can, in every
// tone: on every surface of a window, on a selected row, on the row the keyboard
// is on, whose ground is the accent on the Mac, and on the button with the
// pointer on it, whatever the accent. A tone's own colour cannot, on its own
// tint: in the light theme the accent is 2.6:1 there on a panel, and the warning
// tone 3.4:1.
func TestTheWordsOfAChipCanBeRead(t *testing.T) {
	marks := map[string]unison.Paneler{}
	buttons := map[string]unison.Paneler{}
	s := uitest.Open(t, uitest.Options{Width: 2400, Height: 1200}, func(ui *kvitui.UI) unison.Paneler {
		row := func(where string) []unison.Paneler {
			var row []unison.Paneler
			for name, tone := range chipTones {
				chip, button := kvitui.NewChip(ui, "HHH"), kvitui.NewChipButton(ui, "HHH")
				chip.Tone, button.Tone = tone, tone
				at := name + " tone on " + where
				marks["the chip in the "+at], marks["the chip button in the "+at] = chip, button
				if where == "a panel" || where == "a selected row on a panel" {
					buttons["the chip button in the "+at] = button
				}
				row = append(row, chip, button)
			}
			return row
		}
		var rows []unison.Paneler
		for name, ink := range chipGrounds {
			selected := kvitui.NewListRow(ui, row("a selected row on "+name)...)
			selected.Selected, selected.Interactive = true, true
			rows = append(rows, surface(ui, ink, kvitui.Column(ui, kvitui.SizeSpace,
				kvitui.Left(kvitui.Row(ui, kvitui.SizeSpace, row(name)...)), selected)))
		}
		held := kvitui.NewListRow(ui, row("the row the keyboard is on")...)
		held.Selected, held.Interactive = true, true
		held.Focus()
		return kvitui.Column(ui, kvitui.SizeSpace, append(rows, kvitui.Column(ui, kvitui.SizeSpace, held))...)
	})
	s.SetInterfaceSize(tokens.MaxInterfaceSize)
	check := func(img image.Image, where, name string, m unison.Paneler) {
		t.Helper()
		var r geom.Rect
		s.Do(func() { r = rootRect(m) })
		ink, ground := inkOn(img, r)
		// The screen rounds a mixed colour to one of 256 levels, which can
		// take a few hundredths off.
		if got := palette.ContrastRatio(ink, ground); got < 4.45 {
			t.Errorf("%s: the words of %s, %s on %s, are %.2f:1, want 4.5:1", where, name, ink, ground, got)
		}
	}
	for _, accent := range []string{"", "#ffe9a0", "#101040"} {
		s.Do(func() { s.UI.Theme.SetAccentOverride(accent) })
		for _, look := range threeLooks {
			if accent != "" && look != kvitui.LookKvit {
				continue // a system look's accent is the system's
			}
			s.SetLook(look)
			for _, theme := range tokens.BuiltInThemes() {
				s.SetTheme(theme)
				where := look.String() + " look, " + theme
				if accent != "" {
					where += ", the accent " + accent
				}
				s.Screen.MouseMove(geom.NewPoint(0, 0), 0)
				s.Sync()
				img := s.Capture()
				for name, m := range marks {
					check(img, where, name, m)
				}
				for name, m := range buttons {
					s.Screen.MouseMove(s.Screen.PanelCenter(m), 0)
					s.Sync()
					check(s.Capture(), where+", under the pointer", name, m)
				}
			}
		}
	}
}
