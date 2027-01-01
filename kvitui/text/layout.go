package text

import (
	"math"
	"slices"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/go-text/typesetting/di"
	gfont "github.com/go-text/typesetting/font"
	ot "github.com/go-text/typesetting/font/opentype"
	"github.com/go-text/typesetting/language"
	"github.com/go-text/typesetting/shaping"
	"github.com/kvit-s/kvit-ui/kvitui/text/internal/fontscan"
	"golang.org/x/image/math/fixed"
)

// Weights, on the usual 100–900 scale.
const (
	Regular  = 400
	Medium   = 500
	Semibold = 600
	Bold     = 700
)

// Color is a colour as 8-bit red, green, blue and alpha. A zero Color is
// transparent, which is how an optional colour says "none".
type Color struct{ R, G, B, A uint8 }

// Style is how a span of text is drawn.
type Style struct {
	Family     string  // "" and SansSerif are the desktop's face, Monospace its fixed-pitch one
	Size       float32 // em size in pixels
	Weight     int     // 100–900; 0 means Regular
	Italic     bool
	Color      Color
	Background Color // drawn behind the span's glyphs on its line; zero for none
	Underline  bool
	Strike     bool
	// Tabular draws every digit the same width, so a column of figures lines
	// up and a changing value does not shift the text beside it.
	Tabular bool
	// Rise draws the span's glyphs this many pixels above the line's
	// baseline, or below it when negative, for superscript and subscript. It
	// does not change the line's height.
	Rise float32
	// Box, when its Width is above zero, lays the span out as room for
	// something drawn over the text (see Box).
	Box Box
}

// Span is text in one style.
type Span struct {
	Text  string
	Style Style
}

// Options shape a whole layout.
type Options struct {
	// MaxWidth wraps lines at this width; 0 never wraps, though line breaks in
	// the text (IsLineBreak) still start new lines.
	MaxWidth float32
	// LineHeight multiplies each line's natural height; 0 means 1. The extra
	// space is shared above and below the text.
	LineHeight float32
	// KeepTrailingSpace keeps the width of spaces at the end of a wrapped
	// line, which an editor wants so the caret can sit after them.
	KeepTrailingSpace bool
	// Elide keeps the text to one line no wider than MaxWidth, cutting it
	// short with "…" when it does not fit. A label that grows past its column
	// pushes whatever is beside it off the screen; one cut short is legible.
	Elide bool
	// ElideMiddle, with Elide, cuts one-style text short in the middle rather
	// than at the end, keeping its start and its end: the end of an
	// identifier is what tells it from its neighbours.
	ElideMiddle bool
	// Align places each line in the width: at its start (the default), in
	// its middle, or at its end. The width is MaxWidth, or the widest line
	// when there is none.
	Align Alignment
	// Pitch, when above zero, makes every line exactly this tall, with its
	// baseline the font's ascent below the line's top and the rest of the
	// height under the text, and LineHeight is ignored. It is for a paragraph
	// set to a proportional line height, which Kvit's editor gives its
	// blocks: the lines are the line height times the font's own line height
	// apart, 1.3 × 17 = 22.1 px at 14 px DejaVu Sans, not rounded up, where
	// LineHeight's rule rounds that up to 23 and centres the text in it.
	Pitch float32
	// Grid, when above zero, puts each character at a multiple of this
	// width from the start of its line, one cell per character, as a
	// terminal places text: the font's own advances decide nothing, and
	// ligatures, which would put two characters in one glyph, are not
	// formed. A character is one rune here, so a caller keeps a character
	// that takes two cells, or one with combining marks, out of a gridded
	// layout and places it itself.
	Grid float32
}

// Alignment is where a line sits across the width of its layout.
type Alignment int

// The three alignments.
const (
	AlignStart Alignment = iota
	AlignMiddle
	AlignEnd
)

// Layout is text shaped and broken into lines, ready to draw and to answer
// caret and hit-test questions. Offsets are rune indexes into the text.
type Layout struct {
	runes  []rune
	starts []int // rune offset where each span starts
	styles []Style
	lines  []line
	width  float32
	height float32
	fonts  *Fonts
	// opt and paragraphs are kept for a later layout to take lines from
	// (reuse.go); paragraphs is nil for a text too short for it.
	opt   Options
	paras []paragraph
}

type line struct {
	runs          []placedRun // in visual order
	start, end    int         // rune range, end exclusive
	hardEnd       bool        // a line break or the end of the text ends the line, not wrapping
	top, baseline float32
	height        float32
	width         float32
	stops         []stop // caret positions, one per rune boundary in the line
	base          int    // the paragraph's first rune in the whole text
	span          int    // the paragraph's first span
	// ascent and descent are what the line's text needs above and below its
	// baseline, and boxAscent and boxDescent what its boxes do.
	ascent, descent, boxAscent, boxDescent float32
}

type placedRun struct {
	out   shaping.Output // offsets relative to its paragraph
	x     float32
	width float32
	style int // which of its paragraph's spans it is in, 0 the first
}

type stop struct {
	index int // relative to its paragraph
	x     float32
}

func toF(v fixed.Int26_6) float32 { return float32(v) / 64 }

func aspectOf(s Style) gfont.Aspect {
	a := gfont.Aspect{Weight: gfont.Weight(s.Weight)}
	if s.Weight == 0 {
		a.Weight = gfont.WeightNormal
	}
	if s.Italic {
		a.Style = gfont.StyleItalic
	} else {
		a.Style = gfont.StyleNormal
	}
	return a
}

// layoutKey names a layout of one span, which is what nearly every label
// and control lays out, and lays out again every time a layout asks its
// size.
type layoutKey struct {
	span Span
	opt  Options
}

const (
	// cacheLimit is how many layouts are kept before the cache starts again,
	// and cacheText how many bytes of text they are of. A layout takes over a
	// hundred bytes for each character, and a text being typed in is another
	// text at every key.
	cacheLimit = 4096
	cacheText  = 1 << 20
	// longText is how many bytes make a text a long one. The layouts of long
	// texts are kept apart, those of longKept bytes of text and always the
	// last one, and the one asked for longest ago is let go of first, so that
	// typing in a long text does not push out those of the labels around it.
	longText = 4096
	longKept = 2 << 20
)

// longLayout is a layout kept of a long text.
type longLayout struct {
	key    layoutKey
	layout *Layout
}

// Layout shapes the spans and breaks them into lines. A layout is not changed
// once made, so a layout of one span is kept and handed out again for the
// same text, style and options. A caller that keeps its layouts itself and
// does not ask for the same text again uses LayoutFresh.
func (f *Fonts) Layout(spans []Span, opt Options) *Layout {
	if len(spans) != 1 {
		return f.lay(spans, opt, true)
	}
	key := layoutKey{spans[0], opt}
	if l := f.kept(key); l != nil {
		return l
	}
	l := f.lay(spans, opt, true)
	f.keep(key, l)
	return l
}

// kept is the layout kept for key, nil for none.
func (f *Fonts) kept(key layoutKey) *Layout {
	f.cacheMu.Lock()
	defer f.cacheMu.Unlock()
	if len(key.span.Text) <= longText {
		return f.cache[key]
	}
	for i, long := range f.long {
		if long.key == key {
			// The one asked for last is let go of last.
			f.long = append(slices.Delete(f.long, i, i+1), long)
			return long.layout
		}
	}
	return nil
}

func (f *Fonts) keep(key layoutKey, l *Layout) {
	f.cacheMu.Lock()
	defer f.cacheMu.Unlock()
	if len(key.span.Text) > longText {
		f.long = append(f.long, longLayout{key, l})
		size, from := 0, len(f.long)-1
		for i := from; i >= 0; i-- {
			if size += len(f.long[i].key.span.Text); size > longKept {
				break
			}
			from = i
		}
		f.long = slices.Delete(f.long, 0, from)
		return
	}
	if f.cache == nil || len(f.cache) >= cacheLimit || f.cached+len(key.span.Text) > cacheText {
		f.cache, f.cached = map[layoutKey]*Layout{}, 0
	}
	f.cache[key] = l
	f.cached += len(key.span.Text)
}

// LayoutFresh shapes the spans and breaks them into lines, as Layout does,
// without keeping the layout for a later call and without handing out one
// kept earlier. It is for a caller that keeps its layouts itself and does not
// ask for the same text again, such as a log or a terminal that lays each
// line out once: through Layout, every such line would stay in the store
// after the caller let go of it, and would push out the layouts that labels
// and controls ask for again at every size request.
func (f *Fonts) LayoutFresh(spans []Span, opt Options) *Layout {
	return f.lay(spans, opt, false)
}

// lay lays out text that is not in the store; again is whether the text may be
// asked for again, as it is or with a change in it, so that the layouts it is
// made from may be kept, and lines taken from the layout before it, and from
// it.
func (f *Fonts) lay(spans []Span, opt Options, again bool) *Layout {
	var l *Layout
	if opt.Elide && opt.MaxWidth > 0 {
		l = f.elided(spans, opt, again)
		if opt.Align != AlignStart {
			// It may be a layout kept for other callers too.
			l = l.movable()
		}
	} else {
		l = f.layout(spans, opt, again && opt.Align == AlignStart)
	}
	l.align(opt)
	return l
}

// movable is a copy of the layout whose lines can be moved across without
// moving the layout's own: it has its own runs and caret stops, and shares the
// glyphs.
func (l *Layout) movable() *Layout {
	own := *l
	own.lines = slices.Clone(l.lines)
	for i := range own.lines {
		ln := &own.lines[i]
		ln.runs, ln.stops = slices.Clone(ln.runs), slices.Clone(ln.stops)
	}
	return &own
}

// align moves each line across the layout's width, carrying its caret stops
// with it so hit tests agree with what is drawn. It changes the layout in
// place, so it is only for one that nothing else has yet.
func (l *Layout) align(opt Options) {
	if opt.Align == AlignStart {
		return
	}
	box := opt.MaxWidth
	if box <= 0 {
		box = l.width
	}
	for i := range l.lines {
		ln := &l.lines[i]
		off := box - ln.width
		if opt.Align == AlignMiddle {
			off /= 2
		}
		if off <= 0 {
			continue
		}
		for j := range ln.runs {
			ln.runs[j].x += off
		}
		for j := range ln.stops {
			ln.stops[j].x += off
		}
	}
}

func (f *Fonts) layout(spans []Span, opt Options, again bool) *Layout {
	f.mu.Lock()
	defer f.mu.Unlock()
	size := 0
	for _, sp := range spans {
		size += utf8.RuneCountInString(sp.Text)
	}
	l := &Layout{fonts: f, opt: opt, runes: make([]rune, 0, size),
		starts: make([]int, 0, len(spans)), styles: make([]Style, 0, len(spans))}
	for _, sp := range spans {
		l.starts = append(l.starts, len(l.runes))
		l.styles = append(l.styles, sp.Style)
		for _, r := range sp.Text {
			l.runes = append(l.runes, r)
		}
	}
	if len(spans) == 0 {
		l.starts, l.styles = []int{0}, []Style{{Size: 14}}
	}
	lineMult := opt.LineHeight
	if lineMult <= 0 {
		lineMult = 1
	}

	// Each paragraph, the text between line breaks, is shaped and wrapped on
	// its own, as go-text's wrapper expects; offsets are shifted back to
	// positions in the whole text afterwards.
	paras := l.paragraphs()
	l.lines = make([]line, 0, len(paras))
	var old *Layout
	if again = again && len(paras) >= reuseFrom; again {
		old = f.earlier(l)
	}
	y := float32(0)
	for i := range paras {
		p := &paras[i]
		p.line = len(l.lines)
		y = l.addParagraph(i, *p, old, len(paras), lineMult, y)
		p.lines = len(l.lines) - p.line
	}
	l.height = y
	if again {
		l.paras = paras
		f.remember(l)
	}
	return l
}

// addParagraph adds the ith paragraph of n, taking its lines from old where
// they are the same: from the paragraph as far from the start of old, for one
// above a change, or as far from its end, for one below.
func (l *Layout) addParagraph(i int, p paragraph, old *Layout, n int, lineMult, y float32) float32 {
	if old != nil {
		for _, j := range [...]int{i, i + len(old.paras) - n} {
			if j >= 0 && j < len(old.paras) && l.sameParagraph(p, old, old.paras[j]) {
				return l.take(p, old, old.paras[j], lineMult, y)
			}
		}
	}
	return l.layoutParagraph(p, lineMult, y)
}

// add puts a line below the ones before it, its top at y, and returns the y
// below it.
func (l *Layout) add(ln line, lineMult, y float32) float32 {
	var baseline float32
	if len(ln.runs) == 0 {
		ln.height, baseline = l.lineBox(ln.ascent, ln.descent, lineMult, y, l.opt)
	} else {
		ln.height, baseline = l.boxedLineBox(ln.ascent, ln.descent, ln.boxAscent, ln.boxDescent, lineMult, y, l.opt)
	}
	ln.top = y
	ln.baseline = y + baseline
	l.lines = append(l.lines, ln)
	l.width = max(l.width, ln.width)
	return y + ln.height
}

// IsLineBreak reports whether a layout starts a new line after r: the line
// feed, the carriage return, which with a line feed right after it is one
// break, and the other characters Unicode ends a line or a paragraph at: the
// vertical tab, the form feed, U+001C to U+001E, U+0085, U+2028 and U+2029.
// go-text shapes a paragraph no further than the first of these that ends
// one, and its line wrapper then stops the program over the rest, so none of
// them may reach it.
func IsLineBreak(r rune) bool {
	switch r {
	case '\n', '\r', '\v', '\f', 0x1c, 0x1d, 0x1e, 0x85, 0x2028, 0x2029:
		return true
	}
	return false
}

// LineFeeds is s with every line break in it (IsLineBreak) a line feed, a
// carriage return and the line feed after it one of them: what an editor
// keeps of text that comes from outside, such as a program's progress output
// ("10%\r20%") pasted into it.
func LineFeeds(s string) string {
	if !strings.ContainsFunc(s, func(r rune) bool { return r != '\n' && IsLineBreak(r) }) {
		return s
	}
	return strings.Map(func(r rune) rune {
		if IsLineBreak(r) {
			return '\n'
		}
		return r
	}, strings.ReplaceAll(s, "\r\n", "\n"))
}

// lineBox is a line's height and the distance from its top to its baseline.
// The natural height is rounded up to a whole pixel before the multiplier,
// and the baseline to the nearest, so lines stack at whole pixels.
func lineBox(ascent, descent, lineMult float32) (height, baseline float32) {
	natural := ascent + descent
	height = float32(math.Ceil(math.Ceil(float64(natural)) * float64(lineMult)))
	baseline = float32(math.Round(float64((height-natural)/2 + ascent)))
	return height, baseline
}

// lineBox is lineBox for a line whose top is at y, or the fixed pitch when
// opt asks for one, with the baseline on a whole pixel either way.
func (l *Layout) lineBox(ascent, descent, lineMult, y float32, opt Options) (height, baseline float32) {
	if opt.Pitch > 0 {
		return opt.Pitch, float32(math.Round(float64(y+ascent))) - y
	}
	return lineBox(ascent, descent, lineMult)
}

// layoutParagraph shapes and wraps a paragraph, adds its lines from y down,
// and returns the y below them.
func (l *Layout) layoutParagraph(p paragraph, lineMult, y float32) float32 {
	f, opt, ps, pe := l.fonts, l.opt, p.start, p.end
	para := l.runes[ps:pe]
	// Shape each span's part of the paragraph with the span's font query; the
	// segmenter splits it further by direction, script and whichever font
	// covers each character.
	var outs []shaping.Output
	var seg shaping.Segmenter
	shaper := &l.fonts.shaper
	// tabUnits holds, for each tab of the paragraph, the width of a space in
	// its span's font: the tab's own run may be shaped in another font, one
	// that has a glyph for U+0009, when it stands alone in its span (an
	// indent before a keyword coloured apart from it).
	var tabUnits []fixed.Int26_6
	// The paragraph's own spans: going through all of them for every
	// paragraph would take a long text in many colours, such as a file of
	// code, the square of its length to lay out.
	for i := p.span; i < p.span+p.spans; i++ {
		st, start, end := l.styles[i], l.starts[i], len(l.runes)
		if i+1 < len(l.starts) {
			end = l.starts[i+1]
		}
		start, end = max(start, ps), min(end, pe)
		if end <= start {
			continue
		}
		if st.Box.on() {
			outs = append(outs, boxOutput(st.Box, st.Size, start-ps, end-start))
			continue
		}
		// A character followed by an emoji presentation mark (U+FE0F, or the
		// keycap U+20E3) belongs to the emoji font with its marks, even when the
		// span's font has the character itself: "1️⃣" and "❤️" split across two
		// fonts would not join.
		for a := start; a < end; {
			emoji := emojiContext(l.runes, a)
			b := a + 1
			for b < end && emojiContext(l.runes, b) == emoji {
				b++
			}
			families := queryFamilies(st.Family)
			if emoji {
				families = emojiFamilies
			}
			f.fm.SetQuery(fontscan.Query{Families: families, Aspect: aspectOf(st)})
			in := shaping.Input{
				Text:      para,
				RunStart:  a - ps,
				RunEnd:    b - ps,
				Direction: di.DirectionLTR,
				Size:      fixed.Int26_6(st.Size * 64),
				Language:  language.NewLanguage("en"),
			}
			if st.Tabular {
				in.FontFeatures = []shaping.FontFeature{{Tag: tnum, Value: 1}}
			}
			if opt.Grid > 0 {
				in.FontFeatures = append(in.FontFeatures, noLigatures...)
			}
			for k := a; k < b && opt.Grid == 0; k++ {
				if l.runes[k] != '\t' {
					continue
				}
				if tabUnits == nil {
					tabUnits = make([]fixed.Int26_6, len(para))
				}
				tabUnits[k-ps] = spaceAdvance(scriptFontmap{f.fm}.ResolveFace(' '), in.Size)
			}
			for _, part := range f.ownSpaces(seg.Split(in, scriptFontmap{f.fm}), st) {
				out := shaper.Shape(part)
				markInk(&out, para)
				if opt.Grid > 0 {
					onGrid(&out, opt.Grid)
				}
				outs = append(outs, out)
			}
			a = b
		}
	}
	if tabUnits != nil {
		tabStops(outs, para, tabUnits)
	}
	if len(outs) == 0 {
		// An empty paragraph still takes a line, at the metrics of the style in
		// force there, so a caret has somewhere to be.
		ascent, descent := l.emptyMetrics(l.styles[p.span])
		return l.add(line{start: ps, end: ps, hardEnd: true, stops: []stop{{0, 0}}, base: ps, span: p.span,
			ascent: ascent, descent: descent}, lineMult, y)
	}
	maxWidth := math.MaxInt32 >> 7
	if opt.MaxWidth > 0 {
		maxWidth = int(math.Floor(float64(opt.MaxWidth)))
	}
	var wrapper shaping.LineWrapper
	wrapped, _ := wrapper.WrapParagraph(shaping.WrapConfig{
		Direction:                     di.DirectionLTR,
		DisableTrailingWhitespaceTrim: opt.KeepTrailingSpace,
	}, maxWidth, para, shaping.NewSliceIterator(outs))
	for n, wl := range wrapped {
		ln := line{start: math.MaxInt, end: 0, hardEnd: n == len(wrapped)-1, base: ps, span: p.span}
		texts := 0
		for _, o := range wl {
			if st := l.styles[l.styleAt(ps+o.Runes.Offset)]; st.Box.on() {
				ln.boxAscent = max(ln.boxAscent, st.Box.Ascent)
				ln.boxDescent = max(ln.boxDescent, st.Box.Descent)
			} else {
				ln.ascent = max(ln.ascent, toF(o.LineBounds.Ascent))
				ln.descent = max(ln.descent, -toF(o.LineBounds.Descent))
				texts++
			}
			ln.start = min(ln.start, ps+o.Runes.Offset)
			ln.end = max(ln.end, ps+o.Runes.Offset+o.Runes.Count)
		}
		if texts == 0 {
			// A line of boxes alone stands on the font of the first one's
			// style, as an empty line does.
			ln.ascent, ln.descent = l.emptyMetrics(l.styles[l.styleAt(ln.start)])
		}
		runs := append(shaping.Line(nil), wl...)
		sort.SliceStable(runs, func(a, b int) bool { return runs[a].VisualIndex < runs[b].VisualIndex })
		for _, o := range runs {
			w := toF(o.Advance)
			ln.runs = append(ln.runs, placedRun{out: o, x: ln.width, width: w, style: l.styleAt(ps+o.Runes.Offset) - p.span})
			ln.width += w
		}
		ln.stops = l.stopsFor(&ln)
		y = l.add(ln, lineMult, y)
	}
	return y
}

// markInk gives every glyph that is not whitespace a nominal ink width.
// Shaping faces are parsed without their outlines (see strippedFace), so
// every glyph reports zero ink width, and go-text's line wrapper treats a
// glyph with zero ink width at the end of a line as a space: it drops its
// advance and lets it hang past the wrap width. The text package reads no
// ink sizes itself, so the width only has to be non-zero for real glyphs.
func markInk(out *shaping.Output, text []rune) {
	for i := range out.Glyphs {
		g := &out.Glyphs[i]
		if g.Width != 0 || g.ClusterIndex >= len(text) || unicode.IsSpace(text[g.ClusterIndex]) {
			continue
		}
		g.Width = g.XAdvance
	}
}

// tabSpaces is how many of its font's spaces apart the tab stops are.
const tabSpaces = 4

// tabStops makes each tab in a paragraph's shaped runs blank space reaching
// to the next tab stop: the stops are tabSpaces spaces of the tab's span's
// font apart (units, by the tab's place in the paragraph), counted from the
// paragraph's start, and the tab takes its run's space glyph. Shaped as it
// comes, a tab is the font's glyph for U+0009, which most fonts lack, so it
// drew as the empty box of a missing character, as wide as that box: two
// tabs indenting a line of code read "▯▯s.toEnd()". The stops are counted
// along the paragraph rather than its line, since the tabs are given their
// widths before the paragraph is wrapped. The two are the same on a
// paragraph's first line, where code has its indent; a tab on a later line is
// as wide as it would be if the paragraph did not wrap. A terminal's grid
// places its own tabs, so a gridded layout has no units and is not changed.
//
// A tab's width goes into both of its glyph's advances: this package draws
// and places carets by XAdvance, and go-text's line wrapper measures a run it
// cuts by Advance.
func tabStops(outs []shaping.Output, text []rune, units []fixed.Int26_6) {
	var x fixed.Int26_6
	for o := range outs {
		out := &outs[o]
		if out.Face == nil {
			x += out.Advance
			continue
		}
		var at, grew fixed.Int26_6
		for i := range out.Glyphs {
			g := &out.Glyphs[i]
			if c := g.ClusterIndex; c < len(text) && text[c] == '\t' {
				unit := units[c]
				if unit <= 0 {
					unit = spaceAdvance(out.Face, out.Size)
				}
				stop := max(1, unit*tabSpaces)
				advance := stop - (x+at)%stop
				if space, ok := out.Face.NominalGlyph(' '); ok {
					g.GlyphID = space
				}
				g.XOffset, g.YOffset, g.Width = 0, 0, 0
				grew += advance - g.XAdvance
				g.XAdvance, g.Advance = advance, advance
			}
			at += g.XAdvance
		}
		out.Advance += grew
		x += out.Advance
	}
}

// spaceAdvance is the width of a face's space at a size, 0 for no face.
func spaceAdvance(face *gfont.Face, size fixed.Int26_6) fixed.Int26_6 {
	if face == nil {
		return 0
	}
	space, ok := face.NominalGlyph(' ')
	if !ok {
		return 0
	}
	return fixed.Int26_6(math.Round(float64(face.HorizontalAdvance(space)) * float64(size) / float64(face.Upem())))
}

var tnum = ot.MustNewTag("tnum")

// noLigatures turns off the features that join characters into one glyph.
var noLigatures = []shaping.FontFeature{
	{Tag: ot.MustNewTag("liga"), Value: 0},
	{Tag: ot.MustNewTag("clig"), Value: 0},
	{Tag: ot.MustNewTag("calt"), Value: 0},
}

// onGrid makes every cluster advance by grid for each character in it, so
// characters land on a terminal's cells whatever the font's own advances
// are. The glyphs of a cluster keep their places relative to each other;
// the last one takes up the difference, in both of its advances, as a tab's
// glyph does (see tabStops).
func onGrid(out *shaping.Output, grid float32) {
	cell := fixed.Int26_6(grid * 64)
	gs := out.Glyphs
	var total fixed.Int26_6
	for i := 0; i < len(gs); {
		end := min(i+max(1, gs[i].GlyphCount), len(gs))
		var natural fixed.Int26_6
		for k := i; k < end; k++ {
			natural += gs[k].XAdvance
		}
		want := cell * fixed.Int26_6(max(1, gs[i].RuneCount))
		gs[end-1].XAdvance += want - natural
		gs[end-1].Advance = gs[end-1].XAdvance
		total += want
		i = end
	}
	out.Advance = total
}

// elided lays the spans out on one line no wider than opt.MaxWidth: as they
// are when they fit, otherwise the longest start that fits with "…" after it,
// the ellipsis in the style of the last character kept. The line is at the
// start, whatever opt.Align is, and the layout may be one that Layout keeps, so
// the caller copies it before changing it. Without again, none of the layouts
// it is found with is kept or was kept earlier.
func (f *Fonts) elided(spans []Span, opt Options, again bool) *Layout {
	lay := f.Layout
	if !again {
		lay = f.LayoutFresh
	}
	one := opt
	one.Elide, one.MaxWidth, one.Align = false, 0, AlignStart
	var flat []Span
	for _, sp := range spans {
		// One line: line breaks become spaces, one for one, so that the
		// offsets into the text stay as they are.
		one := strings.Map(func(r rune) rune {
			if IsLineBreak(r) {
				return ' '
			}
			return r
		}, sp.Text)
		flat = append(flat, Span{Text: one, Style: sp.Style})
	}
	full := lay(flat, one)
	if full.width <= opt.MaxWidth || full.Len() == 0 {
		return full
	}
	// The longest prefix whose width plus the ellipsis's fits.
	lastStyle := func(n int) Style { return full.styles[full.styleAt(max(0, n-1))] }
	// Asked for at every caret stop, so it is measured once for each style.
	ellipses := map[Style]float32{}
	ellipsisWidth := func(st Style) float32 {
		w, ok := ellipses[st]
		if !ok {
			w, _ = lay([]Span{{Text: "…", Style: st}}, one).Size()
			ellipses[st] = w
		}
		return w
	}
	if opt.ElideMiddle && len(flat) == 1 {
		// The most runes whose first half, the ellipsis and last half fit.
		rs, st := full.runes, flat[0].Style
		ew := ellipsisWidth(st)
		xAt := func(i int) float32 { x, _, _ := full.CaretAt(i); return x }
		keep := 0
		for n := len(rs) - 1; n > 0; n-- {
			head := (n + 1) / 2
			if xAt(head)+ew+(full.width-xAt(len(rs)-(n-head))) <= opt.MaxWidth {
				keep = n
				break
			}
		}
		head := (keep + 1) / 2
		return lay([]Span{{Text: string(rs[:head]) + "…" + string(rs[len(rs)-(keep-head):]), Style: st}}, one)
	}
	keep := 0
	for _, s := range full.lines[0].stops {
		if s.index > keep && s.x+ellipsisWidth(lastStyle(s.index)) <= opt.MaxWidth {
			keep = s.index
		}
	}
	prefix := func(n int) *Layout {
		// Do not end on a space before the ellipsis.
		for n > 0 && unicode.IsSpace(full.runes[n-1]) {
			n--
		}
		var out []Span
		for i, sp := range flat {
			start := full.starts[i]
			if start >= n {
				break
			}
			if i+1 == len(flat) || full.starts[i+1] > n {
				sp.Text = string(full.runes[start:n])
			}
			out = append(out, sp)
		}
		out = append(out, Span{Text: "…", Style: lastStyle(n)})
		return lay(out, one)
	}
	// A letter can widen when it loses its neighbour. In right-to-left
	// text the caret at the end can even be at the left edge. If the
	// estimate was too wide, measure shorter prefixes with the ellipsis.
	if cut := prefix(keep); cut.width <= opt.MaxWidth || keep == 0 {
		return cut
	}
	fit := prefix(0)
	for lo, hi := 0, keep; lo+1 < hi; {
		mid := lo + (hi-lo)/2
		if cut := prefix(mid); cut.width <= opt.MaxWidth {
			lo, fit = mid, cut
		} else {
			hi = mid
		}
	}
	return fit
}

// emojiFamilies are the colour emoji fonts of the three platforms.
var emojiFamilies = []string{"Noto Color Emoji", "Apple Color Emoji", "Segoe UI Emoji", "emoji"}

// isEmojiFont reports whether a face is of an emoji font: one with "emoji" in
// the name of its family, as every family of emojiFamilies has.
func (f *Fonts) isEmojiFont(face *gfont.Face) bool {
	family, _ := f.fm.FontMetadata(face.Font)
	return strings.Contains(strings.ToLower(family), "emoji")
}

// ownSpaces gives the spaces and tabs in a run of the emoji font to the font of
// the text around it, st's. go-text leaves a space with the font of the character
// before it, and the space of Noto Color Emoji is as wide as an emoji. The
// runs of other fonts are left whole, since splitting text of another script
// at its spaces could change how it is shaped. It may leave the font map
// asking for st's own families.
func (f *Fonts) ownSpaces(parts []shaping.Input, st Style) []shaping.Input {
	toSplit := func(in shaping.Input) bool {
		return slices.ContainsFunc(in.Text[in.RunStart:in.RunEnd], isSpace) && f.isEmojiFont(in.Face)
	}
	if !slices.ContainsFunc(parts, toSplit) {
		return parts
	}
	f.fm.SetQuery(fontscan.Query{Families: familiesFor(st.Family), Aspect: aspectOf(st)})
	own := scriptFontmap{f.fm}.ResolveFace(' ')
	if own == nil {
		return parts
	}
	var out []shaping.Input
	for _, part := range parts {
		if !toSplit(part) {
			out = append(out, part)
			continue
		}
		for a := part.RunStart; a < part.RunEnd; {
			space := isSpace(part.Text[a])
			b := a + 1
			for b < part.RunEnd && isSpace(part.Text[b]) == space {
				b++
			}
			piece := part
			piece.RunStart, piece.RunEnd = a, b
			if space {
				piece.Face = own
			}
			out = append(out, piece)
			a = b
		}
	}
	return out
}

// isSpace reports whether r is a space of any width, such as the plain one, the
// no-break one and the narrow no-break one, or a tab, which tabStops gives its
// width and draws as a space of its run's font.
func isSpace(r rune) bool { return r == '\t' || unicode.Is(unicode.Zs, r) }

// emojiContext reports whether rune i is an emoji presentation mark or is
// followed by one.
func emojiContext(rs []rune, i int) bool {
	isMark := func(r rune) bool { return r == 0xFE0F || r == 0x20E3 }
	if isMark(rs[i]) {
		return true
	}
	return i+1 < len(rs) && isMark(rs[i+1])
}

// emptyMetrics is the ascent and descent a style's font gives an empty line.
func (l *Layout) emptyMetrics(st Style) (ascent, descent float32) {
	f := l.fonts
	f.fm.SetQuery(fontscan.Query{Families: familiesFor(st.Family), Aspect: aspectOf(st)})
	ascent, descent = st.Size*0.8, st.Size*0.2
	if face := f.fm.ResolveFace(' '); face != nil {
		if ext, ok := face.FontHExtents(); ok {
			scale := st.Size / float32(face.Upem())
			ascent, descent = ext.Ascender*scale, -ext.Descender*scale
		}
	}
	return ascent, descent
}

func (l *Layout) styleAt(offset int) int {
	i := sort.Search(len(l.starts), func(i int) bool { return l.starts[i] > offset })
	return max(0, i-1)
}

// stopsFor lists the caret position of every rune boundary on a line. A
// cluster covering several runes (a ligature) has its width shared evenly; a
// right-to-left run places its boundaries from the right.
func (l *Layout) stopsFor(ln *line) []stop {
	pos := map[int]float32{}
	for _, r := range ln.runs {
		rtl := r.out.Direction.Progression() == di.TowardTopLeft
		x := r.x
		gs := r.out.Glyphs
		for i := 0; i < len(gs); {
			g := gs[i]
			n := max(1, g.GlyphCount)
			var w float32
			for k := i; k < i+n && k < len(gs); k++ {
				w += toF(gs[k].XAdvance)
			}
			runes := max(1, g.RuneCount)
			for k := 0; k <= runes; k++ {
				frac := w * float32(k) / float32(runes)
				idx := g.ClusterIndex + k
				if rtl {
					pos[idx] = x + w - frac
				} else {
					pos[idx] = x + frac
				}
			}
			x += w
			i += n
		}
	}
	out := make([]stop, 0, len(pos))
	for i, x := range pos {
		if i >= ln.start-ln.base && i <= ln.end-ln.base {
			out = append(out, stop{i, x})
		}
	}
	sort.Slice(out, func(a, b int) bool { return out[a].index < out[b].index })
	if len(out) == 0 {
		out = []stop{{ln.start - ln.base, 0}}
	}
	return out
}

// Size is the layout's width (its widest line) and height.
func (l *Layout) Size() (width, height float32) { return l.width, l.height }

// LineCount is the number of lines.
func (l *Layout) LineCount() int { return len(l.lines) }

// Len is the number of runes laid out.
func (l *Layout) Len() int { return len(l.runes) }

// Text is the text as laid out, including any "…" eliding put in.
func (l *Layout) Text() string { return string(l.runes) }

// Baseline is the first line's baseline, from the top.
func (l *Layout) Baseline() float32 { return l.lines[0].baseline }

// LineBounds returns line i's rune range and its top and height.
func (l *Layout) LineBounds(i int) (start, end int, top, height float32) {
	ln := l.lines[i]
	return ln.start, ln.end, ln.top, ln.height
}

// LineStops is the x of every rune boundary on line i, from its first rune
// to just past its last, measured from the layout's left edge: what a
// screen reader is told about where each character of the line was drawn.
func (l *Layout) LineStops(i int) []float32 {
	ln := l.lines[i]
	out := make([]float32, ln.end-ln.start+1)
	k := 0
	x := float32(0)
	for j := range out {
		for k < len(ln.stops) && ln.base+ln.stops[k].index <= ln.start+j {
			x = ln.stops[k].x
			k++
		}
		out[j] = x
	}
	return out
}

func (l *Layout) lineFor(index int) int {
	return sort.Search(len(l.lines)-1, func(i int) bool {
		ln := &l.lines[i]
		return index < ln.end || (index == ln.end && ln.hardEnd)
	})
}

// CaretAt is where a caret before rune index goes: its x, and the top and
// height of its line.
func (l *Layout) CaretAt(index int) (x, top, height float32) {
	index = min(max(index, 0), len(l.runes))
	ln := l.lines[l.lineFor(index)]
	x = ln.width
	for _, s := range ln.stops {
		if ln.base+s.index >= index {
			x = s.x
			break
		}
	}
	return x, ln.top, ln.height
}

// IndexAt is the rune boundary nearest to a point, for placing a caret or
// starting a selection where the pointer is.
func (l *Layout) IndexAt(x, y float32) int {
	li := len(l.lines) - 1
	for i, ln := range l.lines {
		if y < ln.top+ln.height {
			li = i
			break
		}
	}
	ln := l.lines[li]
	best, bestD := ln.start, float32(math.MaxFloat32)
	for _, s := range ln.stops {
		// A wrapped line's end belongs to the next line.
		if ln.base+s.index == ln.end && !ln.hardEnd {
			continue
		}
		if d := abs(s.x - x); d < bestD {
			best, bestD = ln.base+s.index, d
		}
	}
	return best
}

func abs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}
