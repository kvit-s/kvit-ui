package text

import (
	"slices"
	"weak"
)

// Laying a long text out again after a change to one line of it, as an
// editor does for a block of code at every key, takes the other lines from
// the layout before. Shaping is nearly all of the work of a layout, and a
// paragraph, the text between two line breaks, is shaped and wrapped by
// itself, so a paragraph with the same characters in the same styles has the
// same lines wherever in the text it has moved to.

// paragraph is a paragraph of a layout: its runes, the spans it has parts
// of, and the lines it was broken into.
type paragraph struct {
	start, end  int // runes, the line break that ends it left out
	span, spans int // the first of its spans, and how many
	line, lines int // the first of its lines, and how many
}

const (
	// reuseFrom is how many paragraphs a text has before its layout is one
	// to take paragraphs from.
	reuseFrom = 16
	// earlierKept is how many layouts a new one is compared with, so that
	// typing in one long text after another finds the one it had.
	earlierKept = 8
)

// paragraphs splits the layout's text at its line breaks.
func (l *Layout) paragraphs() []paragraph {
	var out []paragraph
	span := 0
	for ps := 0; ; {
		pe := ps
		for pe < len(l.runes) && !IsLineBreak(l.runes[pe]) {
			pe++
		}
		for span+1 < len(l.starts) && l.starts[span+1] <= ps {
			span++
		}
		p := paragraph{start: ps, end: pe, span: span, spans: 1}
		for span+p.spans < len(l.starts) && l.starts[span+p.spans] < pe {
			p.spans++
		}
		out = append(out, p)
		if pe >= len(l.runes) {
			return out
		}
		ps = pe + 1
		if l.runes[pe] == '\r' && ps < len(l.runes) && l.runes[ps] == '\n' {
			ps++
		}
	}
}

// earlier is the layout kept before that is most like l, nil for none. The
// layouts are held weakly: one that nothing else uses any more is let go of,
// and an editor still has the layout it is about to replace.
func (f *Fonts) earlier(l *Layout) *Layout {
	var best *Layout
	most := 0
	for _, held := range f.recent {
		old := held.Value()
		if old == nil || old.opt != l.opt {
			continue
		}
		if n := alike(l.runes, old.runes); n > most {
			best, most = old, n
		}
	}
	return best
}

// remember keeps l to be taken from by a later layout.
func (f *Fonts) remember(l *Layout) {
	recent := []weak.Pointer[Layout]{weak.Make(l)}
	for _, held := range f.recent {
		if held.Value() != nil && len(recent) < earlierKept {
			recent = append(recent, held)
		}
	}
	f.recent = recent
}

// alike is how many runes two texts have in common at their starts and ends.
func alike(a, b []rune) int {
	n := min(len(a), len(b))
	front := 0
	for front < n && a[front] == b[front] {
		front++
	}
	back := 0
	for back < n-front && a[len(a)-1-back] == b[len(b)-1-back] {
		back++
	}
	return front + back
}

// sameParagraph reports whether a paragraph of l is laid out as one of old
// is: the same characters, parted into spans at the same places, in styles
// that differ in no more than how they are painted.
func (l *Layout) sameParagraph(p paragraph, old *Layout, q paragraph) bool {
	if p.spans != q.spans || !slices.Equal(l.runes[p.start:p.end], old.runes[q.start:q.end]) {
		return false
	}
	for i := range p.spans {
		if i > 0 && l.starts[p.span+i]-p.start != old.starts[q.span+i]-q.start {
			return false
		}
		if a, b := l.styles[p.span+i], old.styles[q.span+i]; a != b && a.shape() != b.shape() {
			return false
		}
	}
	return true
}

// shape is the style without what only drawing reads, from the layout's own
// styles. A field of Style that is not named here counts as changing where
// the text goes.
func (s Style) shape() Style {
	s.Color, s.Background, s.Underline, s.Strike, s.Rise = Color{}, Color{}, false, false, 0
	return s
}

// take adds the lines of a paragraph of old, moved to where p is, from y
// down, and returns the y below them. The two layouts then share the lines'
// glyphs and caret stops, which neither changes.
func (l *Layout) take(p paragraph, old *Layout, q paragraph, lineMult, y float32) float32 {
	for _, ln := range old.lines[q.line : q.line+q.lines] {
		ln.start += p.start - ln.base
		ln.end += p.start - ln.base
		ln.base, ln.span = p.start, p.span
		y = l.add(ln, lineMult, y)
	}
	return y
}
