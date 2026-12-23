package text_test

import (
	"fmt"
	"math/rand/v2"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
	"weak"

	"github.com/kvit-s/kvit-ui/kvitui/text"
)

// edited changes one thing in a text, as an editor does: a few characters
// typed or deleted, lines added or taken out, a span split in two, or the
// style of some spans.
func edited(r *rand.Rand, spans []text.Span) []text.Span {
	out := slices.Clone(spans)
	at := r.IntN(len(out))
	runes := []rune(out[at].Text)
	cut := r.IntN(len(runes) + 1)
	put := func(s string) { out[at].Text = string(runes[:cut]) + s + string(runes[cut:]) }
	switch r.IntN(9) {
	case 0:
		put("x")
	case 1:
		put("ż🙂\t")
	case 2:
		put([]string{"\n", "\r\n", "\r", "\n\n\n", "\u2028"}[r.IntN(5)])
	case 3:
		put("one\ntwo words\n\nthree")
	case 4:
		out[at].Text = string(runes[:cut])
	case 5:
		out = slices.Delete(out, at, min(len(out), at+1+r.IntN(12)))
	case 6:
		first, second := out[at], out[at]
		first.Text, second.Text = string(runes[:cut]), string(runes[cut:])
		second.Style.Weight = text.Bold
		out = slices.Replace(out, at, at+1, first, second)
	case 7:
		// Painted another way, a line stays where it is.
		for i := at; i < min(len(out), at+20); i++ {
			out[i].Style.Color, out[i].Style.Underline, out[i].Style.Rise = text.Color{B: uint8(r.IntN(256)), A: 255}, true, 2
		}
	case 8:
		for i := at; i < min(len(out), at+3); i++ {
			out[i].Style.Size = 13 + float32(r.IntN(3))
		}
	}
	if len(out) == 0 {
		return spans
	}
	return out
}

// A text laid out again after a change to it is the layout it would be from
// the start, whatever was changed and however its lines are placed.
func TestALayoutTakenFromTheOneBeforeIsTheSame(t *testing.T) {
	f := sharedFonts(t)
	for name, opt := range map[string]text.Options{
		"not wrapped":    {},
		"wrapped":        {MaxWidth: 150, KeepTrailingSpace: true},
		"a line height":  {LineHeight: 1.3},
		"a pitch":        {Pitch: 17.3, MaxWidth: 300},
		"a small pitch":  {Pitch: 4.7},
		"a grid":         {Grid: 9},
		"in the middle":  {Align: text.AlignMiddle, MaxWidth: 400},
		"cut to one row": {Elide: true, MaxWidth: 200},
	} {
		r := rand.New(rand.NewPCG(1, 2))
		spans := codeSpans(30)
		before := f.Layout(spans, opt)
		taken, lines := 0, 0
		for i := range 60 {
			spans = edited(r, spans)
			now := f.Layout(spans, opt)
			if differ := text.Differ(now, f.LayoutFresh(spans, opt)); differ != "" {
				t.Fatalf("%s, change %d: laid out again and from the start, the text has %.1500s", name, i, differ)
			}
			taken += now.Taken(before)
			lines += now.LineCount()
			before = now
		}
		alone := opt.Align != text.AlignStart || opt.Elide
		if alone != (taken == 0) || !alone && taken < lines*2/3 {
			t.Errorf("%s: %d of %d lines were taken from the layout before", name, taken, lines)
		}
	}
}

// Typing in one of several long texts takes the lines of that text, and a
// change of colour alone lays no line out again.
func TestALongTextKeepsTheLinesThatDoNotChange(t *testing.T) {
	f := sharedFonts(t)
	var texts [][]text.Span
	var before []*text.Layout
	for i := range 4 {
		spans := codeSpans(40)
		for j := range spans {
			if spans[j].Text == "store" {
				spans[j].Text = fmt.Sprintf("store%d", i)
			}
		}
		texts = append(texts, spans)
		before = append(before, f.Layout(spans, text.Options{}))
	}
	for i, spans := range texts {
		spans = slices.Clone(spans)
		spans[90].Text += "x"
		now := f.Layout(spans, text.Options{})
		if got, all := now.Taken(before[i]), now.LineCount(); got != all-1 {
			t.Errorf("text %d: %d of %d lines were taken after a key in one of them", i, got, all)
		}
		for j := range spans {
			spans[j].Style.Color = text.Color{G: 90, A: 255}
		}
		if got, all := f.Layout(spans, text.Options{}).Taken(now), now.LineCount(); got != all {
			t.Errorf("text %d: %d of %d lines were taken after a change of colour", i, got, all)
		}
	}
	runtime.KeepAlive(before)
}

// The layout of a long text in many styles is let go of with the last use of
// it, and those of a long text in one style take no more room the more is
// typed in it.
func TestLayoutsOfLongTextsAreLetGoOf(t *testing.T) {
	f := sharedFonts(t)
	held := weak.Make(f.Layout(codeSpans(40), text.Options{}))
	for i := 0; held.Value() != nil; i++ {
		if i == 20 {
			t.Fatal("the layout is still held")
		}
		runtime.GC()
	}

	kept := f.KeptLayouts()
	const size = 200_000
	body := strings.Repeat("a line of a long text\n", size/22)
	var last *text.Layout
	for i := range 40 {
		last = f.Layout([]text.Span{{Text: strings.Repeat("x", i) + body, Style: text.Style{Size: 13}}}, text.Options{})
	}
	if again := f.Layout([]text.Span{{Text: strings.Repeat("x", 39) + body, Style: text.Style{Size: 13}}}, text.Options{}); again != last {
		t.Error("the same long text is laid out again")
	}
	if more := f.KeptLayouts() - kept; more > 12 {
		t.Errorf("%d layouts of a text of %d characters are kept", more, size)
	}
	// Short texts as well are kept up to so much text.
	for i := range 1000 {
		f.Layout([]text.Span{{Text: strings.Repeat("x", i) + body[:3000], Style: text.Style{Size: 13}}}, text.Options{Grid: 9})
	}
	if more := f.KeptLayouts() - kept; more > 400 {
		t.Errorf("%d layouts of texts of 3,000 characters are kept", more)
	}
}

// A key typed in a long text costs a small part of laying the text out.
func TestAKeyInALongTextLaysOutItsLine(t *testing.T) {
	f := sharedFonts(t)
	spans := codeSpans(2000)
	began := time.Now()
	before := f.Layout(spans, text.Options{})
	whole := time.Since(began)
	key := time.Hour
	for range 5 {
		spans[9000].Text += "x"
		began = time.Now()
		before = f.Layout(spans, text.Options{})
		key = min(key, time.Since(began))
	}
	runtime.KeepAlive(before)
	t.Logf("%d lines: %v whole, %v after a key", before.LineCount(), whole, key)
	if key > whole/4 {
		t.Errorf("a key took %v to lay out, and the whole text %v", key, whole)
	}
}
