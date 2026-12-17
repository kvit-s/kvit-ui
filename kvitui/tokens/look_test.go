package tokens_test

import (
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui/palette"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
)

// The words on Windows' accent fill contrast with it by 4.5:1 or more in
// every theme, as Kvit's own words must. The Mac's white words on Apple's
// blue are below that, 4.0:1 on light and 3.7:1 on dark, and stay so by the
// owner's decision that the Mac look keeps Apple's blue (L-3 in
// docs/system-look-plan.md); the check holds them to 3.5:1 so that a change
// making them worse is caught.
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
// text field's bottom, the outline of a switch that is off and its knob,
// and the outline of a check box or radio button that is not on.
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
			"the check box's outline": c.BoxStroke,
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
		if !c.StrongStroke.Color.Equal(tt.BorderStrong) || !c.BoxStroke.Color.Equal(tt.BorderStrong) || !c.FocusOuter.Color.Equal(tt.FocusRing) {
			t.Errorf("%s look: an outline or the focus ring is not the theme's", name)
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

// A look given the desktop's accent fills its controls with it at the
// strengths the system's default had, and leaves its colours as they were
// when given the default. On Windows the words on the accent are white or
// black, whichever reads better: white on an orange #C53201, black on a
// light yellow. The Mac keeps its white words, and its focus ring and
// pressed shade follow the accent.
func TestALookTakesTheDesktopsAccent(t *testing.T) {
	tt := tokens.TokensFor(tokens.Light)
	win := tokens.WindowsColors(tokens.Light, tt)
	if got := win.WithAccent(win.Accent.Color, true); got != win {
		t.Error("the Windows look given its own default accent changed")
	}
	orange, yellow := palette.Hex("#C53201"), palette.Hex("#F0C800")
	white, black := palette.Hex("#ffffff"), palette.Hex("#000000")
	c := win.WithAccent(orange, true)
	if !c.Accent.Color.Equal(orange) || c.Accent.Share != 1 || !c.AccentHover.Color.Equal(orange) || c.AccentHover.Share != win.AccentHover.Share {
		t.Errorf("the Windows accent fills are %v and %v, want orange at %.2f and %.2f", c.Accent, c.AccentHover, win.Accent.Share, win.AccentHover.Share)
	}
	if !c.OnAccent.Color.Equal(white) {
		t.Errorf("the words on orange are %s, want white", c.OnAccent.Color)
	}
	c = win.WithAccent(yellow, true)
	if !c.OnAccent.Color.Equal(black) || !c.KnobOn.Color.Equal(black) || !c.OnAccentPressed.Color.Equal(black) {
		t.Errorf("the words and knob on yellow are %s and %s, want black", c.OnAccent.Color, c.KnobOn.Color)
	}
	mac := tokens.MacColors(tokens.Light, tt)
	m := mac.WithAccent(orange, false)
	if !m.OnAccent.Color.Equal(mac.OnAccent.Color) || !m.FocusOuter.Color.Equal(orange) || m.FocusOuter.Share != mac.FocusOuter.Share {
		t.Errorf("the Mac look on orange has words %s and focus ring %v", m.OnAccent.Color, m.FocusOuter)
	}
	if palette.ToOklch(m.AccentPressed.Color).L >= palette.ToOklch(orange).L {
		t.Errorf("the Mac's pressed orange %s is not darker than orange", m.AccentPressed.Color)
	}
}

// Whatever accent the reader chose, the words on the Windows look's accent
// reach 4.5:1: one of white and black always does.
func TestWordsOnAnyWindowsAccentCanBeRead(t *testing.T) {
	win := tokens.WindowsColors(tokens.Light, tokens.TokensFor(tokens.Light))
	for hue := 0.0; hue < 360; hue += 15 {
		for _, l := range []float64{0.35, 0.5, 0.62, 0.7, 0.85} {
			accent := palette.FromOklch(palette.Oklch{L: l, C: 0.15, H: hue})
			c := win.WithAccent(accent, true)
			if r := palette.ContrastRatio(c.OnAccent.Color, accent); r < 4.5 {
				t.Errorf("words %s on the accent %s are %.2f:1", c.OnAccent.Color, accent, r)
			}
		}
	}
}
