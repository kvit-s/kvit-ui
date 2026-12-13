package uitest

import (
	"strings"
	"sync"
	"unicode"

	"github.com/kvit-s/kvit-ui/text"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison/accessibility"
)

// How a word is shown, as Word.Shown says it.
const (
	ShownDrawn     = "drawn"
	ShownCutShort  = "cut short"
	ShownOnHover   = "on hover"
	ShownReader    = "screen reader only"
	ShownNotToldTo = "drawn, not told to a screen reader"
	// ShownTitleBar is a window's title, which the system draws in the
	// window's title bar, outside what a test's picture holds.
	ShownTitleBar = "title bar"
)

// drawnLine is a line of text the window drew, in the window's logical
// units, with its words made comparable.
type drawnLine struct {
	words string
	where geom.Rect
	plain string // the words lower case, with single spaces
	used  bool   // matched to a word a screen reader is told
}

// drawnLines are the lines of text the window draws now, read by drawing it
// again with the text package telling each line. Lines of symbols only, such
// as a symbol button's glyph, are left out.
func (s *Session) drawnLines() []*drawnLine {
	var mu sync.Mutex
	var got []text.DrawnLine
	text.RecordLines(func(d text.DrawnLine) {
		mu.Lock()
		got = append(got, d)
		mu.Unlock()
	})
	s.Do(func() { s.Window.MarkForRedraw() })
	s.Sync()
	text.RecordLines(nil)
	scale := s.Screen.Scale()
	if scale <= 0 {
		scale = 1
	}
	var out []*drawnLine
	for _, d := range got {
		if !hasLetterOrDigit(d.Words) {
			continue
		}
		where := geom.NewRect(d.Where.X/scale, d.Where.Y/scale, d.Where.Width/scale, d.Where.Height/scale)
		out = append(out, &drawnLine{words: d.Words, where: where, plain: plain(d.Words)})
	}
	return out
}

// hasLetterOrDigit reports whether a string has a letter or a digit, rather
// than only symbols, as a symbol font's glyphs are.
func hasLetterOrDigit(s string) bool {
	for _, r := range s {
		if unicode.IsLetter(r) && !unicode.In(r, unicode.Co) || unicode.IsDigit(r) {
			return true
		}
	}
	return false
}

// plain is a string lower case with single spaces, so words are compared
// whatever their case and wrapping.
func plain(s string) string {
	return strings.ToLower(strings.Join(strings.Fields(s), " "))
}

// matchDrawn says whether a word is drawn within its bounds, whole or cut
// short with an ellipsis, and marks the lines it matched as used. It is ""
// when no line within the bounds holds the word.
func matchDrawn(w Word, lines []*drawnLine) string {
	want := plain(w.Text)
	if want == "" {
		return ""
	}
	area := w.Bounds.Inset(geom.NewUniformInsets(-wordReach))
	var near []*drawnLine
	var joined []string
	for _, l := range lines {
		if l.where.Intersects(area) {
			near = append(near, l)
			joined = append(joined, l.plain)
		}
	}
	if strings.Contains(strings.Join(joined, " "), want) {
		for _, l := range near {
			if strings.Contains(want, l.plain) || strings.Contains(l.plain, want) {
				l.used = true
			}
		}
		return ShownDrawn
	}
	// A line that is the start of the word, with or without an ellipsis, is
	// the word cut to fit, as a table cuts a long value.
	for _, l := range near {
		cut, _ := strings.CutSuffix(l.plain, "…")
		if cut = strings.TrimSpace(cut); len(cut) >= minCutShort && strings.HasPrefix(want, cut) {
			l.used = true
			return ShownCutShort
		}
	}
	return ""
}

// wordReach is how far outside a word's bounds, in logical units, a drawn
// line may reach and still be taken for the word's, as a label's text may
// by a fraction of a unit.
const wordReach = 1

// minCutShort is how many characters a drawn line must have before it is
// taken for a word cut short, so a lone letter is not.
const minCutShort = 3

// untold are the lines the window draws that no word a screen reader is
// told matched, as words of their own, each placed in the smallest node
// that holds it. A line that only spells out the state of the node it is
// in, as a switch's "Off" does, is told already and left out.
func untold(tree *accessibility.Tree, component map[accessibility.NodeID]string, lines []*drawnLine) []Word {
	var out []Word
	for _, l := range lines {
		if l.used {
			continue
		}
		holder, chain := smallestHolding(tree, l.where)
		if holder != nil && containsPlain(stateOf(holder), l.plain) {
			continue
		}
		out = append(out, Word{
			Text:   l.words,
			Kind:   "Text",
			Within: places(tree, component, chain, l.words),
			Shown:  ShownNotToldTo,
			Bounds: l.where,
		})
	}
	return out
}

// containsPlain reports whether a list holds a string, compared plainly.
func containsPlain(list []string, s string) bool {
	for _, x := range list {
		if plain(x) == s {
			return true
		}
	}
	return false
}

// smallestHolding is the smallest node whose bounds hold the centre of an
// area, and the chain of nodes from the root down to it.
func smallestHolding(tree *accessibility.Tree, area geom.Rect) (*accessibility.Node, []*accessibility.Node) {
	centre := area.Center()
	var best *accessibility.Node
	var bestChain []*accessibility.Node
	var chain []*accessibility.Node
	var walk func(id accessibility.NodeID)
	walk = func(id accessibility.NodeID) {
		n := tree.Nodes[id]
		if n == nil || !centre.In(n.Bounds) {
			return
		}
		chain = append(chain, n)
		if best == nil || n.Bounds.Width*n.Bounds.Height <= best.Bounds.Width*best.Bounds.Height {
			best = n
			bestChain = append([]*accessibility.Node(nil), chain...)
		}
		for _, c := range n.Children {
			walk(c)
		}
		chain = chain[:len(chain)-1]
	}
	walk(tree.Root)
	return best, bestChain
}
