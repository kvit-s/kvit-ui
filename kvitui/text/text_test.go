package text_test

import (
	"fmt"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui/icons"
	"github.com/kvit-s/kvit-ui/kvitui/text"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/align"
	"github.com/richardwilkes/unison/enums/paintstyle"
)

var (
	fontsOnce sync.Once
	fonts     *text.Fonts
	fontsErr  error
)

func sharedFonts(t *testing.T) *text.Fonts {
	t.Helper()
	fontsOnce.Do(func() {
		fonts, fontsErr = text.NewFonts("")
		if fontsErr == nil {
			fontsErr = fonts.AddFont(icons.Font, icons.FontFamily)
		}
	})
	if fontsErr != nil {
		t.Fatal(fontsErr)
	}
	return fonts
}

var black = text.Color{R: 0x1a, G: 0x1a, B: 0x1a, A: 255}

func plain(s string, size float32) []text.Span {
	return []text.Span{{Text: s, Style: text.Style{Size: size, Color: black}}}
}

func TestKerningNarrowsAPair(t *testing.T) {
	f := sharedFonts(t)
	w := func(s string) float32 { w, _ := f.Layout(plain(s, 40), text.Options{}).Size(); return w }
	// With kerning, "AV" is narrower than "A" and "V" set apart.
	if av, a, v := w("AV"), w("A"), w("V"); av >= a+v-0.5 {
		t.Errorf("AV is %.1f wide, A and V %.1f and %.1f: no kerning applied", av, a, v)
	}
}

func TestEmojiSequencesShapeToOneGlyph(t *testing.T) {
	f := sharedFonts(t)
	for _, s := range []string{"👍🏽", "🇺🇸", "👨‍👩‍👧", "1️⃣"} {
		l := f.Layout(plain(s, 24), text.Options{})
		w, _ := l.Size()
		single, _ := f.Layout(plain("😀", 24), text.Options{}).Size()
		// One emoji wide, give or take, rather than two or three.
		if w > single*1.5 {
			t.Errorf("%q is %.1f wide against %.1f for one emoji: it was not joined", s, w, single)
		}
	}
}

// A space beside an emoji is the text's own, as wide as a space between
// letters. go-text leaves a space with the font of the character before it,
// and the space of Noto Color Emoji is as wide as an emoji, so "🎉 done" had a
// gap as wide as the 🎉.
func TestASpaceBesideAnEmojiIsTheTextsOwn(t *testing.T) {
	f := sharedFonts(t)
	if font := f.Layout(plain("🎉", 14), text.Options{}).RunFonts()[0]; !strings.Contains(font, "emoji") {
		t.Skipf("no emoji font is installed: an emoji is drawn with %q", font)
	}
	for _, family := range []string{text.SansSerif, text.Monospace} {
		for _, weight := range []int{text.Regular, text.Bold} {
			st := text.Style{Family: family, Size: 14, Weight: weight, Color: black}
			lay := func(s string) *text.Layout { return f.Layout([]text.Span{{Text: s, Style: st}}, text.Options{}) }
			// width is how much room the runes [from, to) of s take.
			width := func(s string, from, to int) float32 {
				l := lay(s)
				a, _, _ := l.CaretAt(from)
				b, _, _ := l.CaretAt(to)
				return b - a
			}
			one, two := width("a b", 1, 2), width("a  b", 1, 3)
			for _, c := range []struct {
				text     string
				from, to int
				want     float32
			}{
				{"🎉 b", 1, 2, one},
				{"🎉  b", 1, 3, two},
				{"🎉 🎉", 1, 2, one},
				{" 🎉", 0, 1, one},
				{"❤️ b", 2, 3, one},
			} {
				if got := width(c.text, c.from, c.to); got < c.want-0.05 || got > c.want+0.05 {
					t.Errorf("%s, weight %d: the space in %q is %.2f wide, want %.2f, as between letters",
						family, weight, c.text, got, c.want)
				}
			}
			// The other spaces: no-break, narrow no-break (French sets it before
			// "!"), thin, en, em and ideographic.
			for _, space := range "\u00a0\u202f\u2009\u2002\u2003\u3000" {
				got, want := width("🎉"+string(space)+"b", 1, 2), width("a"+string(space)+"b", 1, 2)
				if got < want-0.05 || got > want+0.05 {
					t.Errorf("%s, weight %d: the space %U after an emoji is %.2f wide, want %.2f, as between letters",
						family, weight, space, got, want)
				}
			}
			// The space, or the tab, is drawn with the text's font, rather than
			// only being as wide: a blank of the emoji font shows as a speck in a
			// PDF.
			letter := lay("a").RunFonts()[0]
			for _, s := range []string{"🎉 🎉", "🎉\t🎉"} {
				if got := lay(s).RunFonts(); len(got) != 3 || got[1] != letter {
					t.Errorf("%s, weight %d: %q is drawn with the fonts %v, want what is between the emojis drawn with %s",
						family, weight, s, got, letter)
				}
			}
		}
	}
}

// Text of another script keeps the spaces of the font it falls back to, in one
// run with its letters.
func TestAFallbackFontKeepsItsSpaces(t *testing.T) {
	f := sharedFonts(t)
	for _, s := range []string{"中 文", "س س"} {
		if got := f.Layout(plain(s, 14), text.Options{}).RunFonts(); len(got) != 1 {
			t.Errorf("%q is drawn in %d runs, with the fonts %v, want one", s, len(got), got)
		}
	}
}

func TestWrapsAtTheWidthAndAtLineBreaks(t *testing.T) {
	f := sharedFonts(t)
	long := "The quick brown fox jumps over the lazy dog, and then it does it again."
	l := f.Layout(plain(long, 16), text.Options{MaxWidth: 200})
	if l.LineCount() < 2 {
		t.Errorf("a long sentence at 200 px made %d line", l.LineCount())
	}
	if w, _ := l.Size(); w > 200 {
		t.Errorf("a wrapped line is %.1f wide, over 200", w)
	}
	if n := f.Layout(plain("one\ntwo\nthree", 16), text.Options{}).LineCount(); n != 3 {
		t.Errorf("three lines separated by line breaks made %d lines", n)
	}
	// Chinese has no spaces; it must still wrap between characters.
	cjk := "这是一个没有空格的很长的中文句子它必须在字符之间换行才能放进窄的列里"
	if n := f.Layout(plain(cjk, 16), text.Options{MaxWidth: 120}).LineCount(); n < 3 {
		t.Errorf("a long Chinese sentence at 120 px made %d lines", n)
	}
}

func TestLineHeightMultiplies(t *testing.T) {
	f := sharedFonts(t)
	_, h1 := f.Layout(plain("x", 20), text.Options{}).Size()
	_, h2 := f.Layout(plain("x", 20), text.Options{LineHeight: 1.5}).Size()
	// Heights are whole pixels, so the product is rounded up to one.
	if d := h2 - h1*1.5; d >= 1 || d < 0 {
		t.Errorf("line height 1.5 gave %.2f against %.2f natural", h2, h1)
	}
	if h1 != float32(math.Trunc(float64(h1))) {
		t.Errorf("a line is %.2f tall, not a whole number of pixels", h1)
	}
	if _, h := f.Layout(nil, text.Options{}).Size(); h <= 0 {
		t.Error("empty text must still take a line")
	}
}

func TestCaretAndHitTestAgree(t *testing.T) {
	f := sharedFonts(t)
	s := "office hello"
	l := f.Layout(plain(s, 20), text.Options{})
	prev := float32(-1)
	for i := 0; i <= l.Len(); i++ {
		x, _, _ := l.CaretAt(i)
		if x < prev {
			t.Errorf("the caret moves left from index %d to %d", i-1, i)
		}
		prev = x
		if got := l.IndexAt(x, 1); got != i {
			t.Errorf("the caret at index %d is at x %.1f, which hits index %d", i, x, got)
		}
	}
	// A point past the end lands at the end.
	if got := l.IndexAt(10000, 1); got != l.Len() {
		t.Errorf("past the end hits %d, want %d", got, l.Len())
	}
}

func TestStylesKeepTheirOwnSize(t *testing.T) {
	f := sharedFonts(t)
	l := f.Layout([]text.Span{
		{Text: "Big ", Style: text.Style{Size: 32, Weight: text.Bold, Color: black}},
		{Text: "small", Style: text.Style{Size: 12, Italic: true, Color: black}},
	}, text.Options{})
	_, h := l.Size()
	_, hSmall := f.Layout(plain("small", 12), text.Options{}).Size()
	if h <= hSmall*1.5 {
		t.Errorf("a line mixing 32 px and 12 px is only %.1f tall", h)
	}
}

func TestResolveFamilyNamesAFace(t *testing.T) {
	f := sharedFonts(t)
	for _, fam := range []string{"", text.SansSerif, text.Monospace} {
		if got := f.ResolveFamily(fam); got == "" {
			t.Errorf("%q resolved to nothing", fam)
		}
	}
}

// A list of families is tried in order: a family that is not installed is
// passed over, and the first one that is wins over those after it.
func TestAListOfFamiliesIsTriedInOrder(t *testing.T) {
	f := sharedFonts(t)
	sans, mono := f.ResolveFamily(""), f.ResolveFamily(text.Monospace)
	if sans == mono {
		t.Skipf("the desktop's proportional and fixed-pitch faces are both %q", sans)
	}
	if got := f.ResolveFamily("No Such Family, " + mono); got != mono {
		t.Errorf("a missing family then %q resolved to %q", mono, got)
	}
	if got := f.ResolveFamily(mono + ", " + sans); got != mono {
		t.Errorf("%q then %q resolved to %q", mono, sans, got)
	}
	if got := f.ResolveFamily("No Such Family, Nor This One"); got != sans {
		t.Errorf("two missing families resolved to %q, not the desktop's own %q", got, sans)
	}
}

// TestDrawSample draws the kinds of text the checks above cover and saves the
// picture next to the test's output, to look at.
func TestDrawSample(t *testing.T) {
	f := sharedFonts(t)
	lines := [][]text.Span{
		plain("Kerning: AVATAR To Wa Ty — office ﬁ", 22),
		plain("Emoji: 👍 👍🏽 🇺🇸 🇩🇪 👨‍👩‍👧 1️⃣", 22),
		{
			{Text: "Styled: ", Style: text.Style{Size: 18, Color: black}},
			{Text: "bold", Style: text.Style{Size: 18, Weight: text.Bold, Color: black}},
			{Text: ", ", Style: text.Style{Size: 18, Color: black}},
			{Text: "italic", Style: text.Style{Size: 18, Italic: true, Color: black}},
			{Text: ", ", Style: text.Style{Size: 18, Color: black}},
			{Text: "code", Style: text.Style{Size: 16, Family: text.Monospace, Color: black, Background: text.Color{0xf0, 0xf0, 0xee, 255}}},
			{Text: ", ", Style: text.Style{Size: 18, Color: black}},
			{Text: "link", Style: text.Style{Size: 18, Color: text.Color{0x29, 0x70, 0xc8, 255}, Underline: true}},
			{Text: ", ", Style: text.Style{Size: 18, Color: black}},
			{Text: "struck", Style: text.Style{Size: 18, Color: black, Strike: true}},
		},
		plain("Scripts: Ελληνικά, Русский, العربية, עברית, हिन्दी, 中文, 日本語", 20),
		{{Text: string([]rune{mustGlyph(t, "search"), ' ', mustGlyph(t, "settings"), ' ', mustGlyph(t, "trend-up"), ' ', mustGlyph(t, "folder")}),
			Style: text.Style{Family: icons.FontFamily, Size: 26, Color: black}}},
	}
	var layouts []*text.Layout
	for _, l := range lines {
		layouts = append(layouts, f.Layout(l, text.Options{MaxWidth: 760}))
	}
	screen, err := unison.StartHeadless(unison.HeadlessConfig{Width: 800, Height: 300},
		unison.StartupFinishedCallback(func() {
			wnd, err := unison.NewWindow("text")
			if err != nil {
				t.Error(err)
				return
			}
			p := unison.NewPanel()
			p.DrawCallback = func(gc *unison.Canvas, r geom.Rect) {
				gc.DrawRect(r, unison.White.Paint(gc, r, paintstyle.Fill))
				y := float32(12)
				for _, l := range layouts {
					l.Draw(gc, 12, y)
					_, h := l.Size()
					y += h + 8
				}
			}
			p.SetLayoutData(&unison.FlexLayoutData{HAlign: align.Fill, VAlign: align.Fill, HGrab: true, VGrab: true})
			wnd.Content().SetLayout(&unison.FlexLayout{Columns: 1})
			wnd.Content().AddChild(p)
			wnd.SetContentRect(geom.NewRect(0, 0, 800, 300))
			wnd.ToFront()
		}))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(screen.Stop)
	screen.Sync()
	dir := os.Getenv("KVIT_SHOTS")
	if dir == "" {
		dir = t.TempDir()
	}
	out, err := os.Create(filepath.Join(dir, "text-sample.png"))
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	if err := png.Encode(out, screen.Capture()); err != nil {
		t.Fatal(err)
	}
	for _, e := range screen.Errors() {
		t.Error(e)
	}
}

func mustGlyph(t *testing.T, name string) rune {
	r, ok := icons.Glyph(name)
	if !ok {
		t.Fatalf("no icon %q", name)
	}
	return r
}

// The last glyph of a line keeps its width. go-text's wrapper decides what
// is a trailing space by ink width, and shaping faces carry no ink (see
// markInk), so a line of several runs, or a wrapped line, lost its final
// glyph's width before markInk.
func TestTheLastGlyphOfALineKeepsItsWidth(t *testing.T) {
	f := sharedFonts(t)
	bold := text.Style{Size: 20, Weight: text.Bold, Color: black}
	two := f.Layout([]text.Span{{Text: "link, ", Style: bold}, {Text: "struck", Style: text.Style{Size: 20, Color: black}}}, text.Options{})
	w, _ := two.Size()
	a, _ := f.Layout([]text.Span{{Text: "link, ", Style: bold}}, text.Options{KeepTrailingSpace: true}).Size()
	b, _ := f.Layout(plain("struck", 20), text.Options{}).Size()
	if d := w - (a + b); d < -0.5 || d > 0.5 {
		t.Errorf("two runs are %.2f wide, their parts %.2f: the last glyph lost its width", w, a+b)
	}
	if x, _, _ := two.CaretAt(two.Len()); x < w-0.5 {
		t.Errorf("the caret after the last letter is at %.2f, inside the %.2f wide line", x, w)
	}
	// Each line of a wrapped paragraph is as wide as its own text alone.
	long := "abcdefghij klmnopqrst uvwxyzabcd efghijklmn opqrstuvwx"
	rs := []rune(long)
	for _, width := range []float32{90, 140, 200} {
		l := f.Layout(plain(long, 20), text.Options{MaxWidth: width})
		for i := 0; i < l.LineCount(); i++ {
			start, end, _, _ := l.LineBounds(i)
			for end > start && rs[end-1] == ' ' {
				end--
			}
			alone, _ := f.Layout(plain(string(rs[start:end]), 20), text.Options{}).Size()
			x0, _, _ := l.CaretAt(start)
			x1, _, _ := l.CaretAt(end)
			if i < l.LineCount()-1 {
				// the caret at a wrapped line's end is placed on the next line
				last := []rune{rs[end-1]}
				lw, _ := f.Layout(plain(string(last), 20), text.Options{}).Size()
				xl, _, _ := l.CaretAt(end - 1)
				x1 = xl + lw
			}
			if d := (x1 - x0) - alone; d < -0.5 || d > 0.5 {
				t.Errorf("at width %.0f line %d is %.2f wide, its text alone %.2f", width, i, x1-x0, alone)
			}
		}
	}
}

func TestElideCutsToTheWidthWithAnEllipsis(t *testing.T) {
	f := sharedFonts(t)
	long := "A destination whose full name does not fit here"
	l := f.Layout(plain(long, 16), text.Options{MaxWidth: 120, Elide: true})
	if w, _ := l.Size(); w > 120 {
		t.Errorf("the elided text is %.1f wide, over 120", w)
	}
	if l.LineCount() != 1 {
		t.Errorf("elided text took %d lines", l.LineCount())
	}
	short := f.Layout(plain("Fits", 16), text.Options{MaxWidth: 120, Elide: true})
	if short.Len() != 4 {
		t.Errorf("text that fits was changed to %d runes", short.Len())
	}
	if n := l.Len(); n >= len([]rune(long)) || n < 3 {
		t.Errorf("the elided text has %d runes of %d", n, len([]rune(long)))
	}
}

// The caret after A in AV includes the pair's kerning. In Hebrew the
// caret after the last letter is at the start of the line.
func TestElideFitsTheLettersAsDrawnWithTheEllipsis(t *testing.T) {
	f := sharedFonts(t)
	dots, _ := f.Layout(plain("…", 20), text.Options{}).Size()
	for _, word := range []string{"AVATAR", "שלום לכולם"} {
		spans := plain(word, 20)
		full := f.Layout(spans, text.Options{})
		width, _ := full.Size()
		for _, x := range full.LineStops(0) {
			room := x + dots
			if room >= width {
				continue
			}
			cut := f.Layout(spans, text.Options{MaxWidth: room, Elide: true})
			if w, _ := cut.Size(); w > room || !strings.HasSuffix(cut.Text(), "…") {
				t.Errorf("%q in %.2f reads %q, %.2f wide", word, room, cut.Text(), w)
			}
		}
	}
}

func TestTabularDigitsAreOneWidth(t *testing.T) {
	f := sharedFonts(t)
	st := text.Style{Size: 20, Color: black, Tabular: true}
	w := func(s string) float32 {
		w, _ := f.Layout([]text.Span{{Text: s, Style: st}}, text.Options{}).Size()
		return w
	}
	if a, b := w("1111"), w("8888"); a != b {
		t.Errorf("tabular 1111 is %.2f wide and 8888 %.2f", a, b)
	}
}

func TestLinesAlignAcrossTheWidth(t *testing.T) {
	f := sharedFonts(t)
	start := f.Layout(plain("centred", 14), text.Options{MaxWidth: 200})
	w, _ := start.Size()
	mid := f.Layout(plain("centred", 14), text.Options{MaxWidth: 200, Align: text.AlignMiddle})
	end := f.Layout(plain("centred", 14), text.Options{MaxWidth: 200, Align: text.AlignEnd})
	if x, _, _ := mid.CaretAt(0); math.Abs(float64(x-(200-w)/2)) > 0.01 {
		t.Errorf("a centred line starts at %.2f, want %.2f", x, (200-w)/2)
	}
	if x, _, _ := end.CaretAt(0); math.Abs(float64(x-(200-w))) > 0.01 {
		t.Errorf("an end-aligned line starts at %.2f, want %.2f", x, 200-w)
	}
}

// A short text in two columns of different widths is unbroken, or cut short at
// the same place, in both, so both are laid out from the same kept layout.
// Each is to have its own place in its own width, whichever was made last,
// and the kept layouts they came from are to stay at the start.
func TestAlignedTextKeepsItsPlaceWhenAnotherWidthIsLaidOut(t *testing.T) {
	f := sharedFonts(t)
	cases := []struct {
		name, words, reads string
		more               float32 // how much wider than what is read the second width is
		middle             bool
	}{
		{name: "fits", words: "$0", reads: "$0", more: 40},
		{name: "cut at its end", words: "WWWWWWWW", reads: "WWW…", more: 2},
		{name: "cut to the ellipsis", words: "WWWWWWWW", reads: "…", more: 2},
		{name: "cut in the middle", words: "WWWWWWWW", reads: "WW…W", more: 2, middle: true},
	}
	for _, c := range cases {
		spans := plain(c.reads, 14)
		if start, cut := strings.CutSuffix(c.reads, "…"); cut && start != "" {
			spans = append(plain(start, 14), plain("…", 14)...)
		}
		w, _ := f.LayoutFresh(spans, text.Options{}).Size()
		first, second := w+1, w+c.more
		// The same text asked for with no alignment, before and after.
		before := f.Layout(plain(c.words, 14), text.Options{})
		starts := before.LineStops(0)
		for name, align := range map[string]text.Alignment{"middle": text.AlignMiddle, "end": text.AlignEnd} {
			lay := func(width float32) *text.Layout {
				return f.Layout(plain(c.words, 14), text.Options{MaxWidth: width, Elide: true, ElideMiddle: c.middle, Align: align})
			}
			check := func(when string, l *text.Layout, width float32) {
				t.Helper()
				if l.Text() != c.reads {
					t.Fatalf("%s, %s, in %.2f: reads %q, want %q", c.name, name, width, l.Text(), c.reads)
				}
				alone := f.LayoutFresh(spans, text.Options{MaxWidth: width, Align: align})
				if differ := text.Differ(l, alone); differ != "" {
					t.Errorf("%s, %s, in %.2f, %s: %s", c.name, name, width, when, differ)
				}
			}
			narrow := lay(first)
			check("laid out first", narrow, first)
			check("laid out second", lay(second), second)
			check("the first after the second", narrow, first)
		}
		if after := before.LineStops(0); !slices.Equal(after, starts) {
			t.Errorf("%s: the text with no alignment moved from %v to %v", c.name, starts, after)
		}
	}
}

func TestAnIdentifierIsCutInTheMiddle(t *testing.T) {
	f := sharedFonts(t)
	id := "a1b2c3d4e5f6a7b8c9d0e1f2"
	l := f.Layout(plain(id, 12), text.Options{MaxWidth: 90, Elide: true, ElideMiddle: true})
	w, _ := l.Size()
	if w > 90 || l.Len() >= len(id) {
		t.Fatalf("cut to %d runes, %.1f wide", l.Len(), w)
	}
	// Its start and its end survive, with the ellipsis between.
	got := l.Text()
	if !strings.HasPrefix(got, "a1b") || !strings.HasSuffix(got, "1f2") || !strings.Contains(got, "…") {
		t.Errorf("cut to %q", got)
	}
}

// A gridded layout puts each character at a multiple of the grid, as a
// terminal places text, whatever the font's own advances: in a proportional
// font an i and an M are far apart in width, and on the grid they take a
// cell each. The terminal draws with it.
func TestGridPlacesEveryCharacterOnItsCell(t *testing.T) {
	f := sharedFonts(t)
	for _, family := range []string{text.SansSerif, text.Monospace} {
		st := text.Style{Family: family, Size: 14, Color: black}
		l := f.Layout([]text.Span{{Text: "iMi Mw", Style: st}}, text.Options{Grid: 9})
		for i := 0; i <= 6; i++ {
			if x, _, _ := l.CaretAt(i); x != float32(9*i) {
				t.Errorf("%s: character %d starts at %.2f, not %d", family, i, x, 9*i)
			}
		}
		if w, _ := l.Size(); w != 54 {
			t.Errorf("%s: the line is %.2f wide, not six cells", family, w)
		}
	}
}

// A gridded line wraps where its cells reach the width, whatever the font's own
// advances: on a grid wider than the font's characters it had run past the
// width, and on a narrower one it had wrapped before reaching it.
func TestGridWrapsWhereItsCellsReachTheWidth(t *testing.T) {
	f := sharedFonts(t)
	const room = 400
	for _, family := range []string{text.SansSerif, text.Monospace} {
		st := text.Style{Family: family, Size: 14, Color: black}
		for _, grid := range []float32{6, 9, 12} {
			cells := int(room / grid)
			for _, s := range []string{strings.Repeat("i", 200), strings.Repeat("M", 200)} {
				l := f.Layout([]text.Span{{Text: s, Style: st}}, text.Options{MaxWidth: room, Grid: grid})
				if start, end, _, _ := l.LineBounds(0); end-start != cells {
					t.Errorf("%s: the first line of %.3q on a grid of %v has %d characters, want %d", family, s, grid, end-start, cells)
				}
			}
			for _, s := range []string{strings.Repeat("a b c d ", 40), "\t\t" + strings.Repeat("illi MW ", 40)} {
				l := f.Layout([]text.Span{{Text: s, Style: st}}, text.Options{MaxWidth: room, Grid: grid})
				for i := range l.LineCount() {
					if right := drawnEnd(l, i); right > room {
						t.Errorf("%s: line %d of %.8q on a grid of %v ends at %.1f, past %d", family, i, s, grid, right, room)
					}
				}
			}
		}
	}
}

// A box is laid out as room of its width, one caret stop at each side, and
// a line of a fixed pitch grows by what a box needs beyond the pitch.
func TestBoxKeepsRoomInTheLine(t *testing.T) {
	f := sharedFonts(t)
	st := text.Style{Size: 15, Color: black}
	boxed := func(b text.Box) *text.Layout {
		bs := st
		bs.Box = b
		return f.Layout([]text.Span{{Text: "a ", Style: st}, {Text: "￼", Style: bs}, {Text: " b", Style: st}},
			text.Options{Pitch: 20})
	}
	plainW, _ := f.Layout([]text.Span{{Text: "a  b", Style: st}}, text.Options{Pitch: 20}).Size()

	small := boxed(text.Box{Width: 30, Ascent: 5, Descent: 2})
	w, h := small.Size()
	if math.Abs(float64(w-(plainW+30))) > 0.1 {
		t.Errorf("width %.2f, want the text's %.2f and the box's 30", w, plainW)
	}
	if h != 20 {
		t.Errorf("a box inside the pitch made the line %.2f tall", h)
	}
	x2, _, _ := small.CaretAt(2)
	x3, _, _ := small.CaretAt(3)
	if math.Abs(float64(x3-x2-30)) > 0.1 {
		t.Errorf("the box runs from %.2f to %.2f", x2, x3)
	}
	base := small.LineBaseline(0)

	tall := boxed(text.Box{Width: 30, Ascent: 40, Descent: 12})
	_, th := tall.Size()
	tb := tall.LineBaseline(0)
	if tb < 40 || tb != float32(math.Ceil(float64(tb))) {
		t.Errorf("baseline %.2f is not a whole pixel under the box's ascent of 40", tb)
	}
	if want := tb + max(20-base, 12); th != want {
		t.Errorf("line %.2f tall, want %.2f", th, want)
	}
	// The box's own runes are not drawn, and drawing it is safe.
	if _, err := unison.NewImageFromDrawing(200, 80, 72, func(gc *unison.Canvas) { tall.Draw(gc, 0, 0) }); err != nil {
		t.Fatal(err)
	}
}

// LayoutFresh lays text out without the store behind Layout keeping it: a
// log that lays each of its lines out once through it leaves the store as it
// found it, and the layouts are the ones Layout makes.
func TestLayoutFreshIsNotKept(t *testing.T) {
	f := sharedFonts(t)
	line := func(i int) []text.Span {
		return plain(fmt.Sprintf("%5d  step %d of the batch wrote %d bytes to out-%d.log", i, i%25, i*937, i), 13)
	}
	before := f.KeptLayouts()
	var fresh []*text.Layout
	for i := range 300 {
		fresh = append(fresh, f.LayoutFresh(line(i), text.Options{MaxWidth: 400}))
	}
	if after := f.KeptLayouts(); after != before {
		t.Errorf("the store held %d layouts before 300 fresh ones and %d after", before, after)
	}

	for _, i := range []int{0, 299} {
		kept := f.Layout(line(i), text.Options{MaxWidth: 400})
		if kept == fresh[i] {
			t.Errorf("line %d: Layout handed out the fresh layout, so it had been kept", i)
		}
		if f.Layout(line(i), text.Options{MaxWidth: 400}) != kept {
			t.Errorf("line %d: Layout did not keep its own layout", i)
		}
		if f.LayoutFresh(line(i), text.Options{MaxWidth: 400}) == kept {
			t.Errorf("line %d: LayoutFresh handed out the kept layout", i)
		}
		fw, fh := fresh[i].Size()
		kw, kh := kept.Size()
		if fw != kw || fh != kh || fresh[i].LineCount() != kept.LineCount() {
			t.Errorf("line %d: fresh layout %.2f × %.2f in %d lines, kept one %.2f × %.2f in %d",
				i, fw, fh, fresh[i].LineCount(), kw, kh, kept.LineCount())
		}
	}
}

// Keeping a text to one line lays it out more than once, whole and cut short,
// and LayoutFresh keeps none of those either.
func TestLayoutFreshKeepsNothingOfTextOnOneLine(t *testing.T) {
	f := sharedFonts(t)
	for name, opt := range map[string]text.Options{
		"fits":                {MaxWidth: 400, Elide: true},
		"cut at its end":      {MaxWidth: 60, Elide: true},
		"cut to the ellipsis": {MaxWidth: 1, Elide: true},
		"cut in the middle":   {MaxWidth: 60, Elide: true, ElideMiddle: true},
		"cut, at the end":     {MaxWidth: 60, Elide: true, Align: text.AlignEnd},
	} {
		// A size no other test uses, so that nothing of it is kept yet.
		spans := plain("fresh on one line", 14.25)
		before := f.KeptLayouts()
		fresh := f.LayoutFresh(spans, opt)
		if n := f.KeptLayouts() - before; n != 0 {
			t.Errorf("%s: LayoutFresh kept %d layouts", name, n)
		}
		if f.LayoutFresh(spans, opt) == fresh {
			t.Errorf("%s: LayoutFresh handed out the same layout twice", name)
		}
		if differ := text.Differ(fresh, f.Layout(spans, opt)); differ != "" {
			t.Errorf("%s: LayoutFresh and Layout differ: %s", name, differ)
		}
		// Layout has kept its own by now, which LayoutFresh is not to use.
		whole := f.Layout(spans, text.Options{})
		if f.LayoutFresh(spans, opt) == whole {
			t.Errorf("%s: LayoutFresh handed out a kept layout", name)
		}
	}
}
