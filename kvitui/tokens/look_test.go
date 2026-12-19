package tokens_test

import (
	"slices"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui/palette"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
)

// lookSurfaces are the two system looks' grounds, by the look's name.
var lookSurfaces = map[string]func(string, tokens.Tokens) tokens.Tokens{
	"Windows": tokens.WindowsSurfaces,
	"macOS":   tokens.MacSurfaces,
}

// lookAccents are the two system looks' colours, by the look's name.
var lookAccents = map[string]func(string, tokens.Tokens) tokens.LookColors{
	"Windows": tokens.WindowsColors,
	"macOS":   tokens.MacColors,
}

// lookTokens are a theme's colours as a look draws them, in the system's
// default accent.
func lookTokens(look, theme string) tokens.Tokens {
	t := lookSurfaces[look](theme, tokens.TokensFor(theme))
	return t.WithAccentOf(theme, lookAccents[look](theme, t))
}

// On a look's own grounds every pair of colours the theme draws together
// still meets its floor, and the faintest text and the colours that mean
// something can be read on a card too.
func TestEveryTokenPairMeetsItsFloorInALook(t *testing.T) {
	onCard := []tokenPair{
		{"textFaint on a card", func(k tokens.Tokens) palette.Color { return k.TextFaint }, func(k tokens.Tokens) palette.Color { return k.ListBackground }, 4.5},
		{"success on a card", func(k tokens.Tokens) palette.Color { return k.Success }, func(k tokens.Tokens) palette.Color { return k.ListBackground }, 4.5},
		{"warning on a card", func(k tokens.Tokens) palette.Color { return k.Warning }, func(k tokens.Tokens) palette.Color { return k.ListBackground }, 4.5},
		{"danger on a card", func(k tokens.Tokens) palette.Color { return k.Danger }, func(k tokens.Tokens) palette.Color { return k.ListBackground }, 4.5},
		{"borderStrong on a card", func(k tokens.Tokens) palette.Color { return k.BorderStrong }, func(k tokens.Tokens) palette.Color { return k.ListBackground }, 3},
		{"textMuted on panel", func(k tokens.Tokens) palette.Color { return k.TextMuted }, func(k tokens.Tokens) palette.Color { return k.PanelBackground }, 4.5},
		{"textMuted on a popup", func(k tokens.Tokens) palette.Color { return k.TextMuted }, func(k tokens.Tokens) palette.Color { return k.PopupBackground }, 4.5},
	}
	for look := range lookSurfaces {
		for _, id := range []string{tokens.Light, tokens.Dark} {
			tk := lookTokens(look, id)
			pairs := slices.Clone(tokenPairs)
			if look == "macOS" {
				// The Mac's white words on Apple's blue (L-3).
				pairs[0].floor = 3.5
			}
			checkPairs(t, look+" look, "+id, tk, pairs)
			checkPairs(t, look+" look, "+id, tk, onCard)
		}
	}
}

// A look takes over the grounds of the light and the dark theme, where the
// content of a window is told from its furniture, and leaves the sepia and the
// high-contrast theme as they are. With no look the theme draws with its own
// table.
func TestALookDrawsItsOwnGroundsInLightAndDark(t *testing.T) {
	for look, surfaces := range lookSurfaces {
		th := tokens.NewTheme()
		n := counter(th.OnChanged)
		th.SetLook(surfaces)
		if *n != 1 {
			t.Errorf("%s look: taking its grounds notified %d times", look, *n)
		}
		th.SetAccentOverride("#aa3366")
		for _, id := range tokens.BuiltInThemes() {
			th.SetThemeID(id)
			own, got := tokens.TokensFor(id), th.Tokens()
			changed := !got.PanelBackground.Equal(own.PanelBackground)
			if want := id == tokens.Light || id == tokens.Dark; changed != want {
				t.Errorf("%s look, %s theme: the panels' ground is %s, the theme's own %s", look, id, got.PanelBackground, own.PanelBackground)
			}
			if got.WindowBackground.Equal(got.PanelBackground) && id != tokens.HighContrast {
				t.Errorf("%s look, %s theme: the content and the panels are both %s", look, id, got.PanelBackground)
			}
			if got.Accent.Hex() != "#aa3366" {
				t.Errorf("%s look, %s theme: the reader's accent became %s", look, id, got.Accent)
			}
		}
		th.SetLook(nil)
		th.SetThemeID(tokens.Dark)
		if got := th.Tokens().WindowBackground; !got.Equal(tokens.TokensFor(tokens.Dark).WindowBackground) {
			t.Errorf("after the %s look the window's ground is %s, not the theme's own", look, got)
		}
	}
}

// A look puts its accent in place of the theme's, so that what Kvit draws
// itself is in the colour of the controls around it, and the high-contrast
// theme keeps its own. The desktop's accent can be any colour, and whatever it
// is, a mark in it can be seen on every ground, and the words of a link, of a
// badge and of what is selected can be read.
func TestWhateverTheDesktopsAccentIsItCanBeSeen(t *testing.T) {
	desktops := map[string]tokens.Tint{"the system's default": {}}
	for _, hex := range []string{"#C53201", "#FE7E34", "#FFC600", "#F7821B", "#62BA46", "#F74F9E", "#A550A7", "#8C8C8C", "#000000", "#FFFFFF"} {
		desktops[hex] = tokens.Solid(palette.Hex(hex))
	}
	floors := []tokenPair{
		{"onAccent on accent", func(k tokens.Tokens) palette.Color { return k.OnAccent }, func(k tokens.Tokens) palette.Color { return k.Accent }, 3.5},
		{"accent on window", func(k tokens.Tokens) palette.Color { return k.Accent }, func(k tokens.Tokens) palette.Color { return k.WindowBackground }, 3},
		{"accent on panel", func(k tokens.Tokens) palette.Color { return k.Accent }, func(k tokens.Tokens) palette.Color { return k.PanelBackground }, 3},
		{"accent on a card", func(k tokens.Tokens) palette.Color { return k.Accent }, func(k tokens.Tokens) palette.Color { return k.ListBackground }, 3},
		{"accent on an empty bar", func(k tokens.Tokens) palette.Color { return k.Accent }, func(k tokens.Tokens) palette.Color { return k.ChipBackground }, 3},
		{"link on window", func(k tokens.Tokens) palette.Color { return k.Link }, func(k tokens.Tokens) palette.Color { return k.WindowBackground }, 4.5},
		{"link on panel", func(k tokens.Tokens) palette.Color { return k.Link }, func(k tokens.Tokens) palette.Color { return k.PanelBackground }, 4.5},
		{"link on a card", func(k tokens.Tokens) palette.Color { return k.Link }, func(k tokens.Tokens) palette.Color { return k.ListBackground }, 4.5},
		{"link on a popup", func(k tokens.Tokens) palette.Color { return k.Link }, func(k tokens.Tokens) palette.Color { return k.PopupBackground }, 4.5},
		{"focus ring on window", func(k tokens.Tokens) palette.Color { return k.FocusRing }, func(k tokens.Tokens) palette.Color { return k.WindowBackground }, 3},
		{"textPrimary on selection", func(k tokens.Tokens) palette.Color { return k.TextPrimary }, func(k tokens.Tokens) palette.Color { return k.SelectionTint }, 4.5},
		{"textPrimary on active selection", func(k tokens.Tokens) palette.Color { return k.TextPrimary }, func(k tokens.Tokens) palette.Color { return k.SelectionActiveTint }, 4.5},
	}
	for look, colors := range lookAccents {
		for _, theme := range tokens.BuiltInThemes() {
			own := lookSurfaces[look](theme, tokens.TokensFor(theme))
			for name, desktop := range desktops {
				c := colors(theme, own)
				if desktop.Shown() && theme != tokens.HighContrast {
					c = c.WithAccent(tokens.LookAccent{Fill: desktop.Color}, look == "Windows")
				}
				where := look + " look, " + theme + ", accent " + name
				tk := own.WithAccentOf(theme, c)
				if theme == tokens.HighContrast {
					if !tk.Accent.Equal(own.Accent) || !tk.Link.Equal(own.Link) || !tk.FocusRing.Equal(own.FocusRing) {
						t.Errorf("%s: the high-contrast theme's accent became %s", where, tk.Accent)
					}
					continue
				}
				checkPairs(t, where, tk, floors)
				if tk.Accent.Equal(own.Accent) {
					t.Errorf("%s: the accent is still the theme's own %s", where, tk.Accent)
				}
				if !desktop.Shown() && !tk.Accent.Equal(c.Accent.Color) {
					t.Errorf("%s: the accent is %s, want the system's own %s", where, tk.Accent, c.Accent.Color)
				}
				words := tk.TextPrimary
				if c.OnTextLit.Shown() {
					words = c.OnTextLit.Color
				}
				if r := palette.ContrastRatio(words, c.TextLit.Color); r < 4.5 {
					t.Errorf("%s: selected words %s on %s are %.2f:1, want 4.5:1", where, words, c.TextLit.Color, r)
				}
			}
		}
	}
}

// Windows sets selected text in white on every accent. The look does so where
// white can be read on it, as on Windows' own orange, and not on a yellow.
func TestSelectedWordsAreWhiteWhereWhiteCanBeRead(t *testing.T) {
	own := lookSurfaces["Windows"](tokens.Light, tokens.TokensFor(tokens.Light))
	for lit, want := range map[string]string{"#0078D4": "#ffffff", "#DA3B01": "#ffffff", "#FFB900": "#000000"} {
		a := tokens.LookAccent{Fill: palette.Hex("#C53201"), Lit: tokens.Solid(palette.Hex(lit))}
		if got := tokens.WindowsColors(tokens.Light, own).WithAccent(a, true).OnTextLit.Color; !got.Equal(palette.Hex(want)) {
			t.Errorf("the words selected on %s are %s, want %s", lit, got, want)
		}
	}
}

// The words on Windows' accent fill contrast with it by 4.5:1 or more in
// every theme, as Kvit's own words must. The Mac's white words on Apple's
// blue are below that, 4.0:1 on light and 3.7:1 on dark. The test sets a floor
// of 3.5:1 to catch a loss of contrast (L-3 in docs/system-look-plan.md).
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
			tt := lookTokens(l.name, theme)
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
// text field's bottom, the outline of a switch that is off and its knob, the
// outline of a check box or radio button that is not on, the tracks of a
// slider and a progress bar, the handle of a scroll bar, and the fill of a
// progress bar that stands still.
// The Mac's own field outline is fainter than that, and is not held to it.
func TestTheLinesAWindowsControlIsFoundByCanBeSeen(t *testing.T) {
	for _, theme := range tokens.BuiltInThemes() {
		tt := lookTokens("Windows", theme)
		c := tokens.WindowsColors(theme, tt)
		ground := tt.WindowBackground
		paused := c.Caution
		if !paused.Shown() {
			paused = tokens.Solid(tt.Warning) // as the bar itself falls back
		}
		for name, tint := range map[string]tokens.Tint{
			"the field's bottom line": c.StrongStroke,
			"the switch's outline":    c.TrackStroke,
			"the switch's knob":       c.KnobOff,
			"the check box's outline": c.BoxStroke,
			"the slider's track":      c.Groove,
			"a scroll bar's handle":   c.ScrollThumb,
			"the progress bar's line": c.BarTrack,
			"a paused bar's fill":     paused,
			"a stopped bar's fill":    c.Critical,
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
	if got := win.WithAccent(tokens.LookAccent{Fill: win.Accent.Color}, true); got != win {
		t.Error("the Windows look given its own default accent changed")
	}
	orange, yellow := palette.Hex("#C53201"), palette.Hex("#F0C800")
	white, black := palette.Hex("#ffffff"), palette.Hex("#000000")
	c := win.WithAccent(tokens.LookAccent{Fill: orange}, true)
	if !c.Accent.Color.Equal(orange) || c.Accent.Share != 1 || !c.AccentHover.Color.Equal(orange) || c.AccentHover.Share != win.AccentHover.Share {
		t.Errorf("the Windows accent fills are %v and %v, want orange at %.2f and %.2f", c.Accent, c.AccentHover, win.Accent.Share, win.AccentHover.Share)
	}
	if !c.OnAccent.Color.Equal(white) {
		t.Errorf("the words on orange are %s, want white", c.OnAccent.Color)
	}
	c = win.WithAccent(tokens.LookAccent{Fill: yellow}, true)
	if !c.OnAccent.Color.Equal(black) || !c.KnobOn.Color.Equal(black) || !c.OnAccentPressed.Color.Equal(black) {
		t.Errorf("the words and knob on yellow are %s and %s, want black", c.OnAccent.Color, c.KnobOn.Color)
	}
	mac := tokens.MacColors(tokens.Light, tt)
	m := mac.WithAccent(tokens.LookAccent{Fill: orange}, false)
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
			c := win.WithAccent(tokens.LookAccent{Fill: accent}, true)
			if r := palette.ContrastRatio(c.OnAccent.Color, accent); r < 4.5 {
				t.Errorf("words %s on the accent %s are %.2f:1", c.OnAccent.Color, accent, r)
			}
		}
	}
}

// The words of a menu's lit line contrast with its ground as words on the
// accent do, and the ground follows the desktop's accent where it is the
// accent, as on the Mac, and stays as it was where it is not, as on Windows.
func TestWordsOnAMenusLitLineCanBeRead(t *testing.T) {
	for _, theme := range tokens.BuiltInThemes() {
		for _, l := range []struct {
			name   string
			colors func(string, tokens.Tokens) tokens.LookColors
			least  float64
		}{{"Windows", tokens.WindowsColors, 4.5}, {"macOS", tokens.MacColors, 3.5}} {
			tt := lookTokens(l.name, theme)
			c := l.colors(theme, tt)
			lit, words := c.MenuLit.Over(tt.PopupBackground), tt.TextPrimary
			if c.OnMenuLit.Shown() {
				words = c.OnMenuLit.Over(lit)
			}
			if r := palette.ContrastRatio(words, lit); r < l.least {
				t.Errorf("%s look, %s theme: words %s on a lit line %s are %.2f:1, want %.1f:1", l.name, theme, words, lit, r, l.least)
			}
		}
	}
	tt, orange := tokens.TokensFor(tokens.Light), palette.Hex("#C53201")
	if got := tokens.MacColors(tokens.Light, tt).WithAccent(tokens.LookAccent{Fill: orange}, false).MenuLit; !got.Color.Equal(orange) {
		t.Errorf("the Mac's lit line on orange is %s", got.Color)
	}
	win := tokens.WindowsColors(tokens.Light, tt)
	if got := win.WithAccent(tokens.LookAccent{Fill: orange}, true).MenuLit; got != win.MenuLit {
		t.Errorf("Windows' lit line on orange is %v, want %v as before", got, win.MenuLit)
	}
}

// The words of a selected row contrast with its ground by 4.5:1, with the
// keyboard in the list and without, and so do the words of the place shown in
// the sidebar and of a row under the pointer or on the Mac's striped ground.
// The accent ground follows the desktop's accent where it is the accent, as on
// the Mac, and stays as it was where it is not, as on Windows.
func TestWordsOnASelectedRowCanBeRead(t *testing.T) {
	for _, theme := range tokens.BuiltInThemes() {
		for look, colors := range map[string]func(string, tokens.Tokens) tokens.LookColors{"Windows": tokens.WindowsColors, "macOS": tokens.MacColors} {
			tt := lookTokens(look, theme)
			c := colors(theme, tt)
			for _, ground := range []palette.Color{tt.WindowBackground, tt.PanelBackground} {
				for what, r := range map[string]struct{ ground, words tokens.Tint }{
					"a selected row in a list with the keyboard":    {c.RowLit, c.OnRowLit},
					"a selected row in a list without the keyboard": {c.RowRest, c.OnRowRest},
					"the place shown in the sidebar":                {c.SidebarLit, c.OnSidebarLit},
					"a row under the pointer":                       {c.RowHover, tokens.Tint{}},
					"a striped row":                                 {c.RowStripe, tokens.Tint{}},
				} {
					under, words := r.ground.Over(ground), tt.TextPrimary
					if r.words.Shown() {
						words = r.words.Over(under)
					}
					if got := palette.ContrastRatio(words, under); got < 4.5 {
						t.Errorf("%s look, %s theme: %s has words %s on %s, %.2f:1, want 4.5:1", look, theme, what, words, under, got)
					}
				}
			}
		}
	}
	tt, orange := tokens.TokensFor(tokens.Light), palette.Hex("#C53201")
	mac, win := tokens.MacColors(tokens.Light, tt), tokens.WindowsColors(tokens.Light, tt)
	lit := mac.WithAccent(tokens.LookAccent{Fill: orange}, false)
	if lit.RowLit == mac.RowLit {
		t.Errorf("the Mac's selected row stays %s on orange", lit.RowLit.Color)
	}
	if r := palette.ContrastRatio(lit.OnRowLit.Color, lit.RowLit.Color); r < 4.5 {
		t.Errorf("words on the Mac's selected row on orange are %.2f:1, want 4.5:1", r)
	}
	if lit.RowRest != mac.RowRest {
		t.Errorf("the Mac's selected row without the keyboard is %s on orange, want %s as before", lit.RowRest.Color, mac.RowRest.Color)
	}
	if got := win.WithAccent(tokens.LookAccent{Fill: orange}, true).RowLit; got != win.RowLit {
		t.Errorf("Windows' selected row on orange is %v, want %v as before", got, win.RowLit)
	}
}

// The words of a chosen tab and of the settings pane shown, and the symbol of a
// button that is on, contrast with the ground the Mac draws under them by
// 4.5:1, and the words of the others with the ground under the pointer. Windows
// has no such ground, and its high-contrast theme neither.
func TestWordsOnAChosenTabCanBeRead(t *testing.T) {
	for _, theme := range tokens.BuiltInThemes() {
		tt := lookTokens("macOS", theme)
		if lit := tokens.WindowsColors(theme, tt).Lit; lit.Shown() {
			t.Errorf("Windows look, %s theme: a chosen tab has a ground, %v", theme, lit)
		}
		c := tokens.MacColors(theme, tt)
		for _, ground := range []palette.Color{tt.WindowBackground, tt.PanelBackground} {
			under, words := c.Lit.Over(ground), tt.TextPrimary
			if c.OnLit.Shown() {
				words = c.OnLit.Over(under)
			}
			if got := palette.ContrastRatio(words, under); got < 4.5 {
				t.Errorf("macOS look, %s theme: a chosen tab has words %s on %s, %.2f:1, want 4.5:1", theme, words, under, got)
			}
			hover := c.SubtleHover.Over(ground)
			if got := palette.ContrastRatio(tt.TextSecondary, hover); got < 4.5 {
				t.Errorf("macOS look, %s theme: a tab under the pointer has words %s on %s, %.2f:1, want 4.5:1", theme, tt.TextSecondary, hover, got)
			}
		}
	}
}

// Windows' shadows are those WinUI works out for a tooltip, a menu and a
// submenu, in the light theme and the dark, as DropShadowRecipe.h gives them:
// one for a tooltip and for a menu, and for a submenu, which stands higher,
// a second one all round it.
func TestWindowsShadowsAreWinUIsOwn(t *testing.T) {
	near := func(a, b float64) bool { return a-b < 0.0001 && b-a < 0.0001 }
	for _, c := range []struct {
		name      string
		elevation int
		dark      bool
		want      []tokens.Shadow
	}{
		{"tooltip, light", tokens.ElevationTip, false, []tokens.Shadow{{Drop: 4, Blur: 8, Share: 0.14}}},
		{"tooltip, dark", tokens.ElevationTip, true, []tokens.Shadow{{Drop: 4, Blur: 8, Share: 0.26}}},
		{"menu, light", tokens.ElevationPopup, false, []tokens.Shadow{{Drop: 8, Blur: 16, Share: 0.14}}},
		{"submenu, light", tokens.ElevationPopup + tokens.ElevationSubmenu, false,
			[]tokens.Shadow{{Drop: 2, Blur: 20.0 / 3, Share: 0.15}, {Drop: 10, Blur: 20, Share: 0.19}}},
		{"submenu, dark", tokens.ElevationPopup + tokens.ElevationSubmenu, true,
			[]tokens.Shadow{{Drop: 2, Blur: 20.0 / 3, Share: 0.37}, {Drop: 10, Blur: 20, Share: 0.37}}},
		{"dialog, light", tokens.ElevationDialog, false, []tokens.Shadow{{Drop: 2, Blur: 64.0 / 3, Share: 0.15}, {Drop: 32, Blur: 64, Share: 0.19}}},
	} {
		got := tokens.WindowsShadow(c.elevation, c.dark)
		same := len(got) == len(c.want)
		for i := 0; same && i < len(got); i++ {
			same = near(got[i].Drop, c.want[i].Drop) && near(got[i].Blur, c.want[i].Blur) && near(got[i].Share, c.want[i].Share)
		}
		if !same {
			t.Errorf("%s: the shadows are %v, want %v", c.name, got, c.want)
		}
	}
}

// The words and the symbol of a notice can be read on its ground, in the
// Windows look, which gives each kind a ground of its own: the words by 4.5:1
// and the symbol by 3:1.
func TestWordsOnANoticeCanBeRead(t *testing.T) {
	for _, theme := range []string{tokens.Light, tokens.Dark, tokens.Sepia} {
		tt := lookTokens("Windows", theme)
		c := tokens.WindowsColors(theme, tt)
		for what, n := range map[string]struct{ ground, symbol tokens.Tint }{
			"informs": {c.Info, c.Accent}, "says something went well": {c.Good, c.Success},
			"warns": {c.Wait, c.Caution}, "says something is wrong": {c.Stop, c.Critical},
		} {
			ground := n.ground.Over(tt.WindowBackground)
			if r := palette.ContrastRatio(tt.TextPrimary, ground); r < 4.5 {
				t.Errorf("%s theme: the words of a notice that %s are %.2f:1 on %s, want 4.5:1", theme, what, r, ground)
			}
			if r := palette.ContrastRatio(n.symbol.Over(ground), ground); r < 3 {
				t.Errorf("%s theme: the symbol of a notice that %s is %.2f:1 on %s, want 3:1", theme, what, r, ground)
			}
		}
	}
}

// A dialog's words can be read on its ground, above the line over its buttons
// and below it, in every theme.
func TestWordsOnADialogCanBeRead(t *testing.T) {
	for look, colors := range map[string]func(string, tokens.Tokens) tokens.LookColors{"Windows": tokens.WindowsColors, "macOS": tokens.MacColors} {
		for _, theme := range tokens.BuiltInThemes() {
			tt := lookTokens(look, theme)
			c := colors(theme, tt)
			below := c.Dialog.Over(tt.WindowBackground)
			for where, ground := range map[string]palette.Color{"above": c.DialogTop.Over(below), "below": below} {
				for name, ink := range map[string]palette.Color{"TextPrimary": tt.TextPrimary, "TextMuted": tt.TextMuted} {
					if r := palette.ContrastRatio(ink, ground); r < 4.5 {
						t.Errorf("%s look, %s theme: %s on a dialog %s the line is %.2f:1, want 4.5:1", look, theme, name, where, r)
					}
				}
			}
		}
	}
}

// A field's hint text, in the theme's faint text colour, can be read on the
// field in a system look, on each ground a field stands on.
func TestAFieldsHintCanBeRead(t *testing.T) {
	const floor = 3
	for _, theme := range tokens.BuiltInThemes() {
		for look, colors := range map[string]func(string, tokens.Tokens) tokens.LookColors{"Windows": tokens.WindowsColors, "macOS": tokens.MacColors} {
			tt := lookTokens(look, theme)
			c := colors(theme, tt)
			fills := map[string]tokens.Tint{"with the caret": c.FillInput}
			if look == "Windows" {
				fills["at rest"], fills["under the pointer"] = c.Fill, c.FillHover
			}
			for where, ground := range map[string]palette.Color{"window": tt.WindowBackground, "panel": tt.PanelBackground, "card": tt.ListBackground} {
				for state, fill := range fills {
					if r := palette.ContrastRatio(tt.TextFaint, fill.Over(ground)); r < floor {
						t.Errorf("%s look, %s theme: the hint of a field %s on a %s is %.2f:1, want %d:1", look, theme, state, where, r, floor)
					}
				}
			}
		}
	}
}

// Part of the way to another a tint adds to the ground that part of what each
// adds, so one that comes from nothing, as a ground under the pointer does, has
// its own colour from the start and not a darker one.
func TestATintGoesToAnotherThroughWhatEachAdds(t *testing.T) {
	white, red := tokens.Solid(palette.Hex("#FFFFFF")), tokens.Tint{Color: palette.Hex("#FF0000"), Share: 0.5}
	if got := white.Toward(red, 0); got != white {
		t.Errorf("at the start it is %v, want %v", got, white)
	}
	if got := white.Toward(red, 1); got != red {
		t.Errorf("at the end it is %v, want %v", got, red)
	}
	if got := (tokens.Tint{}).Toward(red, 0.5); got.Color.Hex() != red.Color.Hex() || got.Share != 0.25 {
		t.Errorf("half way from nothing it is %s at %v, want %s at 0.25", got.Color, got.Share, red.Color)
	}
	if got := (tokens.Tint{}).Toward(tokens.Tint{}, 0.5); got.Shown() {
		t.Errorf("half way from nothing to nothing it is %v", got)
	}
	ground := palette.Hex("#3070A0")
	a, b, got := white.Over(ground), red.Over(ground), white.Toward(red, 0.5).Over(ground)
	if want := (palette.Color{R: (a.R + b.R) / 2, G: (a.G + b.G) / 2, B: (a.B + b.B) / 2}); palette.DeltaE(got, want) > 0.01 {
		t.Errorf("half way it makes %s of %s, want %s", got, ground, want)
	}
}
