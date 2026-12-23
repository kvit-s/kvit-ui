package text_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui/text"
	"github.com/richardwilkes/unison"
)

// linesOf are the words on each line of a layout.
func linesOf(l *text.Layout) []string {
	runes := []rune(l.Text())
	var lines []string
	for i := range l.LineCount() {
		start, end, _, _ := l.LineBounds(i)
		lines = append(lines, string(runes[start:end]))
	}
	return lines
}

// Every character that ends a line in some program's text starts a new line,
// at every width and in a grid, and a carriage return with a line feed after
// it starts one. The line wrapper stopped the program at "10%\r20%", as a
// program's progress output copied from a terminal is, and at U+0085 and
// U+2029.
func TestEveryLineBreakStartsALine(t *testing.T) {
	f := sharedFonts(t)
	for _, c := range []struct {
		s     string
		lines []string
	}{
		{"10%\r20%\r100%", []string{"10%", "20%", "100%"}},
		{"one\r\ntwo", []string{"one", "two"}},
		{"one\n\rtwo", []string{"one", "", "two"}},
		{"one\r\r\ntwo", []string{"one", "", "two"}},
		{"one\r", []string{"one", ""}},
		{"\r", []string{"", ""}},
		{"\r\n", []string{"", ""}},
		{"one\u0085two", []string{"one", "two"}},
		{"one\u2028two\u2029three", []string{"one", "two", "three"}},
		{"one\vtwo\fthree", []string{"one", "two", "three"}},
		{"one\x1ctwo\x1dthree\x1efour", []string{"one", "two", "three", "four"}},
	} {
		for _, opt := range []text.Options{{}, {MaxWidth: 400}, {MaxWidth: 60}, {MaxWidth: 60, KeepTrailingSpace: true}, {Grid: 9}, {Pitch: 20}} {
			l := f.Layout(plain(c.s, 14), opt)
			if got := linesOf(l); !slices.Equal(got, c.lines) {
				t.Errorf("%q with %+v is the lines %q, want %q", c.s, opt, got, c.lines)
			}
			// The caret has a place before every character and after the last.
			for i := range l.Len() + 1 {
				l.CaretAt(i)
			}
		}
		// A break in a span of its own, as a code block colours its words.
		var spans []text.Span
		for _, r := range c.s {
			spans = append(spans, plain(string(r), 14)...)
		}
		if got := linesOf(f.Layout(spans, text.Options{MaxWidth: 400})); !slices.Equal(got, c.lines) {
			t.Errorf("%q, a span to a character, is the lines %q, want %q", c.s, got, c.lines)
		}
	}
}

// Kept to one line, a text has a space for each break in it.
func TestALineKeptToOneHasSpacesForItsBreaks(t *testing.T) {
	f := sharedFonts(t)
	for _, s := range []string{"10%\r20%\r100%", "10%\u008520%\u2029100%", "10%\n20%\n100%"} {
		l := f.Layout(plain(s, 14), text.Options{MaxWidth: 400, Elide: true})
		if l.LineCount() != 1 || l.Text() != "10% 20% 100%" {
			t.Errorf("%q is %d lines, %q", s, l.LineCount(), l.Text())
		}
		if short := f.Layout(plain(s, 14), text.Options{MaxWidth: 40, Elide: true}); short.LineCount() != 1 {
			t.Errorf("%q cut short is %d lines", s, short.LineCount())
		}
	}
}

// A text with such breaks draws.
func TestATextWithCarriageReturnsDraws(t *testing.T) {
	f := sharedFonts(t)
	img, err := unison.NewImageFromDrawing(200, 80, 72, func(gc *unison.Canvas) {
		f.Layout(plain("10%\r20%\u0085100%", 14), text.Options{MaxWidth: 180}).Draw(gc, 0, 0)
	})
	if err != nil || img == nil {
		t.Fatal(fmt.Errorf("not drawn: %w", err))
	}
}

// LineFeeds is what an editor keeps of text from outside.
func TestLineFeedsReplacesEveryBreak(t *testing.T) {
	for in, want := range map[string]string{
		"10%\r20%\r\n100%\n": "10%\n20%\n100%\n",
		"a\u0085b\u2028c":    "a\nb\nc",
		"plain\ttext\n":      "plain\ttext\n",
	} {
		if got := text.LineFeeds(in); got != want {
			t.Errorf("LineFeeds(%q) = %q, want %q", in, got, want)
		}
	}
}
