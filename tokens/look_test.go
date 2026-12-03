package tokens_test

import (
	"testing"

	"github.com/kvit-s/kvit-ui/palette"
	"github.com/kvit-s/kvit-ui/tokens"
)

// The words on Windows' accent fill contrast with it by 4.5:1 or more in
// every theme, as Kvit's own words must. The Mac's white words on Apple's
// blue are below that, 4.0:1 on light and 3.7:1 on dark; the check holds
// them to 3.5:1 so that a change making them worse is caught, and
// docs/system-look-plan.md asks whether the Mac look keeps Apple's blue.
func TestWordsOnTheAccentCanBeRead(t *testing.T) {
	looks := []struct {
		name   string
		colors func(string, tokens.Tokens) tokens.LookColors
		least  float64
	}{
		{"Windows", tokens.WindowsColors, 4.5},
		{"macOS", tokens.MacColors, 3.5},
	}
	for _, l := range looks {
		for _, theme := range tokens.BuiltInThemes() {
			tt := tokens.TokensFor(theme)
			c := l.colors(theme, tt)
			fill := c.Accent.Over(tt.WindowBackground)
			words := c.OnAccent.Over(fill)
			if r := palette.ContrastRatio(words, fill); r < l.least {
				t.Errorf("%s look, %s theme: words %s on the accent %s are %.2f:1, want %.1f:1", l.name, theme, words, fill, r, l.least)
			}
		}
	}
}

// What a reader finds a Windows control by stands out from the window's
// ground by 3:1, the contrast a control's boundary needs: the line along a
// text field's bottom, the outline of a switch that is off and its knob.
// The Mac's own field outline is fainter than that, and is not held to it.
func TestTheLinesAWindowsControlIsFoundByCanBeSeen(t *testing.T) {
	for _, theme := range tokens.BuiltInThemes() {
		tt := tokens.TokensFor(theme)
		c := tokens.WindowsColors(theme, tt)
		ground := tt.WindowBackground
		for name, tint := range map[string]tokens.Tint{
			"the field's bottom line": c.StrongStroke,
			"the switch's outline":    c.TrackStroke,
			"the switch's knob":       c.KnobOff,
		} {
			if r := palette.ContrastRatio(tint.Over(ground), ground); r < 3 {
				t.Errorf("%s theme: %s is %.2f:1 against the window, want 3:1", theme, name, r)
			}
		}
	}
}

// In the high-contrast theme a system look draws with the theme's own
// colours, so the contrasts the theme is held to hold in the look too.
func TestTheHighContrastThemeKeepsItsOwnColoursInALook(t *testing.T) {
	tt := tokens.TokensFor(tokens.HighContrast)
	for name, c := range map[string]tokens.LookColors{
		"Windows": tokens.WindowsColors(tokens.HighContrast, tt),
		"macOS":   tokens.MacColors(tokens.HighContrast, tt),
	} {
		if !c.Accent.Color.Equal(tt.Accent) || c.Accent.Share != 1 {
			t.Errorf("%s look: the accent is %v, not the theme's %s", name, c.Accent, tt.Accent)
		}
		if !c.StrongStroke.Color.Equal(tt.BorderStrong) || !c.FocusOuter.Color.Equal(tt.FocusRing) {
			t.Errorf("%s look: the outline or the focus ring is not the theme's", name)
		}
	}
}

// A tint mixes with its ground as the screen mixes it: half of black over
// white is mid-grey, a full tint is its own colour and none is the ground.
func TestATintMixesWithItsGround(t *testing.T) {
	white, black := palette.Hex("#ffffff"), palette.Hex("#000000")
	if got := (tokens.Tint{Color: black, Share: 0.5}).Over(white); got.Hex() != "#808080" {
		t.Errorf("half of black over white is %s", got)
	}
	if got := tokens.Solid(black).Over(white); !got.Equal(black) {
		t.Errorf("all of black over white is %s", got)
	}
	if got := (tokens.Tint{Color: black}).Over(white); !got.Equal(white) || (tokens.Tint{}).Shown() {
		t.Errorf("none of black over white is %s", got)
	}
}
