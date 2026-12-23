package text_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/kvit-s/kvit-ui/kvitui/text"
)

// codeSpans is lines of code as an editor colours them: each word and mark a
// span of its own, with the line feed in a span of its own on some lines, at
// the end of the last word on others, and now and then a span of nothing or
// one that reaches over several lines.
func codeSpans(lines int) []text.Span {
	word := func(s string, st text.Style) text.Span {
		st.Size = 13
		return text.Span{Text: s, Style: st}
	}
	var out []text.Span
	for i := range lines {
		out = append(out, word("\t", text.Style{}), word("if", text.Style{Weight: text.Bold}), word(" err := ", text.Style{}),
			word("store", text.Style{Color: text.Color{R: 200, A: 255}}), word(".Open(", text.Style{}),
			word(fmt.Sprintf("path%d", i), text.Style{Italic: true}), word("); err != ", text.Style{}),
			word("nil", text.Style{Weight: text.Bold}), word(" {", text.Style{}))
		switch i % 5 {
		case 0:
			out = append(out, word("\n", text.Style{}))
		case 1:
			out = append(out, word("", text.Style{Weight: text.Bold}), word(" // gęś 🙂\n", text.Style{}), word("", text.Style{}))
		case 2:
			out = append(out, word(" /* one\n\ntwo\r\nthree */\n", text.Style{Italic: true}))
		case 3:
			out = append(out, word("", text.Style{Box: text.Box{Width: 30, Ascent: 9, Descent: 3}}), word("\n\n", text.Style{}))
		default:
			out = append(out, word("x", text.Style{Box: text.Box{Width: 30, Ascent: 9, Descent: 3}}), word("\n", text.Style{Weight: text.Bold}))
		}
	}
	return out
}

// Each line of a text in many spans is laid out as it is by itself, given
// the parts of the spans it has.
func TestALineOfManySpansIsLaidOutAsItIsAlone(t *testing.T) {
	f := sharedFonts(t)
	spans := codeSpans(40)
	whole := f.LayoutFresh(spans, text.Options{})
	for i := range whole.LineCount() {
		start, end, _, height := whole.LineBounds(i)
		var own []text.Span
		at := 0
		for _, sp := range spans {
			runes := []rune(sp.Text)
			from, to := max(start-at, 0), min(end-at, len(runes))
			if from < to {
				own = append(own, text.Span{Text: string(runes[from:to]), Style: sp.Style})
			}
			at += len(runes)
		}
		if len(own) == 0 {
			continue // An empty line, as tall as the span its line feed is in.
		}
		alone := f.LayoutFresh(own, text.Options{})
		if _, _, _, h := alone.LineBounds(0); h != height || !slices.Equal(alone.LineStops(0), whole.LineStops(i)) {
			t.Errorf("line %d, %q, is %.2f tall with caret stops at %v in the text, and %.2f and %v alone", i,
				string([]rune(whole.Text())[start:end]), height, whole.LineStops(i), h, alone.LineStops(0))
		}
	}
}

// A long text in many spans takes no longer to lay out than its parts do one
// after another. Each line used to look through the spans of the whole text,
// which made this text take four times as long as its parts.
func TestALongTextOfManySpansTakesAsLongAsItsParts(t *testing.T) {
	f := sharedFonts(t)
	const parts, lines = 20, 200
	part, whole := codeSpans(lines), codeSpans(parts*lines)
	fastest := func(lay func()) time.Duration {
		best := time.Hour
		for range 3 {
			began := time.Now()
			lay()
			best = min(best, time.Since(began))
		}
		return best
	}
	f.LayoutFresh(part, text.Options{})
	inParts := fastest(func() {
		for range parts {
			f.LayoutFresh(part, text.Options{})
		}
	})
	atOnce := fastest(func() { f.LayoutFresh(whole, text.Options{}) })
	t.Logf("%d lines: %v in parts, %v at once", parts*lines, inParts, atOnce)
	if atOnce > 2*inParts {
		t.Errorf("%d lines took %v to lay out at once and %v in %d parts", parts*lines, atOnce, inParts, parts)
	}
}
