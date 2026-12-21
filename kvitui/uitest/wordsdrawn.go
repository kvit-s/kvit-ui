package uitest

import (
	"slices"
	"strings"
	"sync"
	"unicode"

	"github.com/kvit-s/kvit-ui/kvitui/text"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison/accessibility"
	"github.com/richardwilkes/unison/enums/role"
)

// How a word is shown, as Word.Shown says it.
const (
	ShownDrawn = "drawn"
	// ShownCutShort is drawn with an ellipsis in place of part of it.
	ShownCutShort = "cut short"
	ShownOnHover  = "on hover"
	// ShownHoverRepeats is a tooltip's line that says again what is drawn
	// on the thing it belongs to.
	ShownHoverRepeats = "on hover, repeats what is drawn"
	// ShownOtherWords is told to a screen reader, while the thing draws it
	// in other words, as "+4 −0" for "4 lines added, 0 removed", or as a
	// mark, as "XL" for "Extra large" at the end of an option's line.
	ShownOtherWords = "drawn in other words"
	ShownReader     = "screen reader only"
	// ShownPartlyDrawn is told to a screen reader, with some of its parts
	// between commas drawn and some not, as a section heading's
	// description "Expanded, 4" is, whose count is drawn.
	ShownPartlyDrawn = "partly drawn"
	ShownNotToldTo   = "drawn, not told to a screen reader"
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
	key   string // plain without spaces and the commas, colons and semicolons between parts
	used  bool   // matched to a word a screen reader is told
	// holder is the smallest node holding the line, and chain the nodes from
	// the root down to it.
	holder *accessibility.Node
	chain  []*accessibility.Node
}

// drawnLines are the lines of text the window draws now, read by drawing it
// again with the text package telling each line, each with the smallest
// node holding it. A symbol font's glyphs, such as a symbol button's, are
// left out.
func (s *Session) drawnLines(tree *accessibility.Tree) []*drawnLine {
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
		if !hasText(d.Words) {
			continue
		}
		where := geom.NewRect(d.Where.X/scale, d.Where.Y/scale, d.Where.Width/scale, d.Where.Height/scale)
		l := &drawnLine{words: d.Words, where: where, plain: plain(d.Words), key: matchKey(d.Words)}
		l.holder, l.chain = smallestHolding(tree, where)
		out = append(out, l)
	}
	return out
}

// hasText reports whether a string has something other than spaces and a
// symbol font's glyphs, which are in Unicode's private use area.
func hasText(s string) bool {
	for _, r := range s {
		if !unicode.IsSpace(r) && !unicode.In(r, unicode.Co) {
			return true
		}
	}
	return false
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

// matchKey is a string as drawn lines are matched against it: lower case,
// without spaces, so a line broken anywhere still matches, and without the
// commas, colons and semicolons a name puts between parts drawn apart.
func matchKey(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || r == ',' || r == ';' || r == ':' {
			return -1
		}
		return unicode.ToLower(r)
	}, s)
}

// matchDrawn says whether a word is drawn within its bounds, whole or cut
// short with an ellipsis, and marks the lines it matched as used. It is ""
// when no line within the bounds holds it. The word must be made of whole
// lines drawn one after the other, as a wrapped paragraph is, so a word is
// not drawn because a longer sentence nearby holds it.
func matchDrawn(w Word, lines []*drawnLine) string {
	want := matchKey(w.Text)
	if want == "" {
		return ""
	}
	near := linesNear(w.Bounds, lines)
	for i := range near {
		joined := ""
		for j := i; j < len(near); j++ {
			joined += near[j].key
			if joined == want {
				for _, l := range near[i : j+1] {
					l.used = true
				}
				return ShownDrawn
			}
			if !strings.HasPrefix(want, joined) {
				break
			}
		}
	}
	// A run of lines ending in one with an ellipsis, whose text on either
	// side of it starts and ends the word, is the word cut to fit.
	for i := range near {
		joined := ""
		for j := i; j < len(near); j++ {
			head, tail, cut := strings.Cut(near[j].key, "…")
			if !cut {
				head, tail, cut = strings.Cut(near[j].key, "...")
			}
			if cut && len([]rune(joined+head+tail)) >= minCutShort && strings.HasPrefix(want, joined+head) &&
				strings.HasSuffix(want, tail) {
				for _, l := range near[i : j+1] {
					l.used = true
				}
				return ShownCutShort
			}
			joined += near[j].key
			if !strings.HasPrefix(want, joined) {
				break
			}
		}
	}
	return ""
}

// matchOtherWords says whether a word told to a screen reader and not drawn
// as it is told is drawn in other words: a line most of whose words are the
// word's, which no word matched and the word's own node holds, or, for a
// control rather than a group, which a thing inside it draws, as a row of
// labels is named in a sentence of its own. It marks that line, and the
// others the node holds that no word matched, as used.
func matchOtherWords(tree *accessibility.Tree, w Word, node accessibility.NodeID, lines []*drawnLine) bool {
	have := map[string]bool{}
	for _, f := range strings.Fields(plain(w.Text)) {
		have[strings.Trim(f, ",.;:()")] = true
	}
	n := tree.Nodes[node]
	if n == nil {
		return false
	}
	inside := n.Role != role.Group && n.Role != role.Window && len(n.Children) > 0
	matched := false
	for _, l := range lines {
		if l.holder == nil || !hasLetterOrDigit(l.words) {
			continue
		}
		if l.holder.ID == node {
			if l.used {
				continue
			}
		} else if !inside || !holds(tree, node, l.holder.ID) {
			continue
		}
		words := strings.Fields(l.plain)
		shared := 0
		for _, f := range words {
			if have[strings.Trim(f, ",.;:()")] {
				shared++
			}
		}
		if 2*shared >= len(words) {
			matched = true
			break
		}
	}
	if !matched {
		return false
	}
	for _, l := range lines {
		if !l.used && l.holder != nil && l.holder.ID == node {
			l.used = true
		}
	}
	return true
}

// matchMarks finds the lines that are a mark drawn in place of words, as "XL"
// at the end of an option's line is for "Extra large": a mark of the panel
// drawing it, inside a node whose description is the words for it. It marks
// those lines as used and gives the nodes.
func matchMarks(marks map[accessibility.NodeID]map[string][]string, lines []*drawnLine) map[accessibility.NodeID]bool {
	marked := map[accessibility.NodeID]bool{}
	for _, l := range lines {
		for _, n := range l.chain {
			if slices.Contains(marks[n.ID][l.words], l.holder.Description) {
				l.used, marked[l.holder.ID] = true, true
			}
		}
	}
	return marked
}

// linesNear are the lines drawn within an area, in the order they were
// drawn.
func linesNear(area geom.Rect, lines []*drawnLine) []*drawnLine {
	area = area.Inset(geom.NewUniformInsets(-wordReach))
	var near []*drawnLine
	for _, l := range lines {
		if l.where.Intersects(area) {
			near = append(near, l)
		}
	}
	return near
}

// keptFrom marks as used the lines a node a screen reader skips draws, its
// words being kept from a screen reader by the app's choice, as a key's
// digit beside the option it presses is.
func keptFrom(n *accessibility.Node, lines []*drawnLine) {
	want := matchKey(n.Name + n.Value)
	if want == "" {
		return
	}
	for _, l := range linesNear(n.Bounds, lines) {
		if l.key != "" && strings.Contains(want, l.key) {
			l.used = true
		}
	}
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
// that holds it. A line of symbols only, such as a separator's dot, is left
// out, and so is one a screen reader is told another way: in the state,
// name, description or value of the node holding it or of the nearest node
// above it with a name, as a badge's number is in its button's description
// and a field's text in its value.
func untold(tree *accessibility.Tree, component map[accessibility.NodeID]string, lines []*drawnLine) []Word {
	var out []Word
	for _, l := range lines {
		if l.used || !hasLetterOrDigit(l.words) || toldAround(l) {
			continue
		}
		where, whereNodes := places(tree, component, l.chain, l.words)
		out = append(out, Word{
			Text:   l.words,
			Kind:   "Text",
			Within: where,
			Shown:  ShownNotToldTo,
			Bounds: l.where,
			within: whereNodes,
		})
	}
	return out
}

// toldAround reports whether a drawn line is told to a screen reader by the
// node holding it or the nearest named node above it.
func toldAround(l *drawnLine) bool {
	for i := len(l.chain) - 1; i >= 0; i-- {
		n := l.chain[i]
		if containsPlain(stateOf(n), l.plain) {
			return true
		}
		for _, said := range []string{n.Name, n.Description, n.Value} {
			if holdsWords(plain(said), l.plain) {
				return true
			}
		}
		if i < len(l.chain)-1 && !n.Ignored && strings.TrimSpace(n.Name) != "" {
			break
		}
	}
	return false
}

// holdsWords reports whether said holds a drawn line as whole words, or
// starts with it, as a monogram's letters start the name they stand for.
func holdsWords(said, line string) bool {
	if line == "" || said == "" {
		return false
	}
	if strings.HasPrefix(strings.ReplaceAll(said, " ", ""), strings.ReplaceAll(line, " ", "")) {
		return true
	}
	for at := 0; ; {
		i := strings.Index(said[at:], line)
		if i < 0 {
			return false
		}
		i += at
		end := i + len(line)
		if (i == 0 || !isWordRune(said[i-1])) && (end == len(said) || !isWordRune(said[end])) {
			return true
		}
		at = i + 1
	}
}

// isWordRune reports whether a byte is a letter or digit of the ASCII range,
// or part of one beyond it, so a match does not end inside a word.
func isWordRune(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' || b >= 0x80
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

// smallestHolding is the node a pointer at the centre of an area would be
// on, the deepest whose bounds and every ancestor's hold it, as unison's hit
// test finds it, and the chain of nodes from the root down to it.
func smallestHolding(tree *accessibility.Tree, area geom.Rect) (*accessibility.Node, []*accessibility.Node) {
	n := tree.Nodes[tree.HitTest(area.Center())]
	if n == nil {
		return nil, nil
	}
	var chain []*accessibility.Node
	for at := n; at != nil; at = tree.Nodes[at.Parent] {
		chain = append(chain, at)
		if at.Parent == 0 {
			break
		}
	}
	slices.Reverse(chain)
	return n, chain
}
