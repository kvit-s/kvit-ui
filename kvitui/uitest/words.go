package uitest

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/accessibility"
	"github.com/richardwilkes/unison/enums/check"
	"github.com/richardwilkes/unison/enums/role"
	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

// Word is one piece of text a window shows, with what a reviewer needs to
// judge it: what kind of text it is, where it sits, the state it describes
// and, for a control, what pressing it does. A word is judged on its screen,
// never alone: "Close" is right on a button that closes and wrong on one
// that archives, and a heading is wrong when the items under it say
// otherwise. The kvit-ui skill's wording.md says how the words are reviewed.
type Word struct {
	// N is the word's number, which WriteWords draws beside its place on
	// the picture.
	N int
	// Text is the words themselves.
	Text string
	// Part says which of its thing's texts it is: "" for its name, "hover"
	// for the tooltip a pointer resting on it shows, "description" for a
	// description only a screen reader is told, "placeholder", or "value".
	Part string
	// Shown says how a person meets the words: ShownDrawn, ShownCutShort
	// (drawn with an ellipsis in place of part of them), ShownOnHover,
	// ShownHoverRepeats (a tooltip's line saying again what is drawn),
	// ShownOtherWords (told to a screen reader and drawn differently),
	// ShownReader (a screen reader is told them and nothing draws them),
	// ShownNotToldTo (drawn, and a screen reader is not told them), or
	// ShownTitleBar (a window's title).
	Shown string
	// SetAt is where in the source the words are written, as file:line from
	// the module's root (another module's, such as kvit-ui's, as
	// kvit-ui/file:line), with "(formatted)" when they come from a format
	// string or a string built with + or +=; "" when no literal holds them,
	// for a word of digits only or under three characters, and for a word
	// of the test's own data (Session.TestData). Where several literals hold
	// them, the file of the word's own component comes first, then the
	// files where the other words of its node and the nodes around it are
	// set, then the files of the components the word sits in and of their
	// handlers, nearest first, then the folders named in
	// SourceBuildingWords, then the rest of those components' and handlers'
	// folders, then kvit-ui's and those of the window's other components.
	// "(a guess)" follows a first place outside all of those.
	SetAt string
	// Kind is what a screen reader calls the thing the text belongs to:
	// Button, Heading, Label, Menu Item, Cell and so on.
	Kind string
	// Component is the type of the component the text belongs to, such as
	// IconButton or SettingRow, "" for one of unison's own panels.
	Component string
	// Symbol is the name of the symbol a control draws, such as "x" for a
	// symbol button, "" for none. Two controls that look alike and do
	// different things show here as well as on the picture.
	Symbol string
	// Within are the named things it sits in, outermost first, such as
	// `Dialog "Push"` and `List "Tracks"`.
	Within []string
	// Under is the nearest heading before it in reading order, "" for none.
	Under string
	// State is what a screen reader is told about the state of the thing it
	// belongs to: "disabled", "selected", "checked", "mixed", "off" (a
	// check box or switch that is not on), "pressed", "busy" or "out of
	// view".
	State []string
	// Does is what pressing the thing does, "" for something that is not
	// pressed: the command it runs, or where its handler is in the source.
	Does string
	// Bounds is where the thing is, in the window's logical units.
	Bounds geom.Rect
	// node is the screen reader's node the word belongs to, which a word on
	// the next screen is compared by.
	node accessibility.NodeID
	// within are the nodes Within names, in its order, and underNode the
	// heading Under names, by which a thing renamed between two screens is
	// told from a word that moved.
	within    []withinPlace
	underNode accessibility.NodeID
}

// withinPlace is one of the things Within names: its screen-reader node,
// and its kind as Within writes it without its name.
type withinPlace struct {
	node accessibility.NodeID
	kind string
}

// Words lists every piece of text the window shows now, in the order a
// screen reader reads it, each with its context, and then the text the
// window draws that a screen reader is not told, which is a fault of its
// own. Text a person typed into a field is left out, since it is theirs
// rather than the app's, and so is a node a screen reader skips, whose
// drawn words the app keeps from it by choice. Each word says whether it is
// drawn, shown on hover or only told to a screen reader, from drawing the
// window again with the text package telling each line it draws. A word a
// group repeats from what is inside it is listed once, where it is drawn,
// as is a control's name taken from the label beside it or inside it, whose
// kind, state and action then join the label's.
func (s *Session) Words() []Word {
	s.t.Helper()
	words, _ := s.words()
	return words
}

// words is Words, with where the window draws its lines of text, in the
// window's logical units.
func (s *Session) words() ([]Word, []geom.Rect) {
	s.t.Helper()
	tree := s.Tree()
	if tree == nil {
		s.t.Fatal("uitest: the window has no screen-reader tree to read its words from")
		return nil, nil
	}
	facts := s.panelFacts()
	var out []Word
	var nodeOf []accessibility.NodeID          // the node of each word
	nameWord := map[accessibility.NodeID]int{} // the word of each node's name
	var kept []*accessibility.Node             // the nodes a screen reader skips
	var within []*accessibility.Node
	under := ""
	var underNode accessibility.NodeID
	var walk func(id accessibility.NodeID)
	walk = func(id accessibility.NodeID) {
		n := tree.Nodes[id]
		if n == nil {
			return
		}
		add := func(text, part string) {
			text = strings.TrimSpace(text)
			if text == "" {
				return
			}
			if part == "" {
				// A control named by the label beside it, as a setting's
				// check box is, or by the label inside it, as an option's
				// button is, repeats the label's words: they are one word on
				// the screen, so the control's kind, state and action join
				// the label's.
				if j, inside, ok := sameControl(tree, out, nodeOf, nameWord, within, n, text); ok {
					w := &out[j]
					if !inside && w.Kind != n.Role.String() {
						w.Kind += ", " + n.Role.String()
					}
					for _, st := range stateOf(n) {
						if !slices.Contains(w.State, st) {
							w.State = append(w.State, st)
						}
					}
					if w.Does == "" {
						w.Does = facts.does[id]
					}
					if w.Symbol == "" {
						w.Symbol = facts.symbol[id]
					}
					w.Bounds = w.Bounds.Union(n.Bounds)
					nameWord[id] = j
					return
				}
				nameWord[id] = len(out)
			}
			nodeOf = append(nodeOf, id)
			where, whereNodes := places(tree, facts.component, within, text)
			out = append(out, Word{
				N:         len(out) + 1,
				Text:      text,
				Part:      part,
				Kind:      n.Role.String(),
				Component: facts.component[id],
				Symbol:    facts.symbol[id],
				Within:    where,
				Under:     under,
				State:     stateOf(n),
				Does:      facts.does[id],
				Bounds:    n.Bounds,
				within:    whereNodes,
				underNode: underNode,
			})
		}
		had := len(out)
		if n.Ignored {
			if strings.TrimSpace(n.Name+n.Value) != "" {
				kept = append(kept, n)
			}
		} else {
			if !labelledByItsOwnName(tree, n) && !groupNamedByContent(tree, n) {
				add(n.Name, "")
			}
			if n.Description != n.Name {
				add(n.Description, "description")
			}
			add(n.Placeholder, "placeholder")
			if n.Value != n.Name && !typedIn(n) {
				add(n.Value, "value")
			}
			if n.Role == role.Heading && strings.TrimSpace(n.Name) != "" {
				under, underNode = strings.TrimSpace(n.Name), id
			}
		}
		// A thing a screen reader is told nothing about, or skips, may still
		// show words on hover, as a state's dot beside a row does; they are
		// listed as its own.
		if len(out) == had && facts.hover[id] != "" {
			for line := range strings.SplitSeq(facts.hover[id], "\n") {
				if add(line, "hover"); len(out) > had && out[len(out)-1].Shown == "" {
					out[len(out)-1].Shown = ShownOnHover
				}
			}
		}
		// A heading inside a part of the window with a name of its own, a
		// scrolling region, a dialog, a menu or the status bar is not the
		// heading of what follows that part.
		before, beforeNode := under, underNode
		within = append(within, n)
		for _, c := range n.Children {
			walk(c)
		}
		within = within[:len(within)-1]
		if endsHeadings(n, facts.component[id]) {
			under, underNode = before, beforeNode
		}
	}
	walk(tree.Root)
	lines := s.drawnLines(tree)
	for _, n := range kept {
		keptFrom(n, lines)
	}
	out, nodeOf, inTip := withHovers(tree, out, nodeOf, facts.hover)
	for i := range out {
		showing(&out[i], inTip[i], lines)
	}
	// What is not drawn as it is told may be drawn in other words, once
	// every word drawn as told has taken its lines.
	for i := range out {
		if w := &out[i]; w.Shown == ShownReader && w.Part == "" && matchOtherWords(tree, *w, nodeOf[i], lines) {
			w.Shown = ShownOtherWords
		}
	}
	out, nodeOf = joinNamesToHovers(out, nodeOf)
	out, nodeOf = withRepeats(tree, out, nodeOf, facts.hover)
	for _, w := range untold(tree, facts.component, lines) {
		out = append(out, w)
		_, chain := smallestHolding(tree, w.Bounds)
		var id accessibility.NodeID
		if len(chain) > 0 {
			id = chain[len(chain)-1].ID
		}
		nodeOf = append(nodeOf, id)
	}
	ix := indexFor(moduleRoot())
	ix.readPackages(facts.otherDirs)
	shown := shownOnScreen(out)
	for w := range s.testData {
		shown[w]++ // a word of the test's data is a known value in a pattern
	}
	places := make([]wordPlaces, len(out))
	for i := range out {
		out[i].N = i + 1
		out[i].node = nodeOf[i]
		near := facts.near(tree, nodeOf[i], ix, shown)
		if s.testData[plain(out[i].Text)] {
			places[i] = wordPlaces{near: near}
			continue
		}
		places[i] = ix.placesOf(out[i].Text, near)
	}
	placeWords(out, places, relatedWords(tree, nodeOf))
	texts := make([]geom.Rect, 0, len(lines))
	for _, l := range lines {
		texts = append(texts, l.where)
	}
	return out, texts
}

// TestData names words the test put into the app's data, such as an
// agent's question and its options, a project's or a branch's name, which
// the app shows as they are. Such a word gets no "Set at" place, since a
// literal of the app that happens to spell it the same way is not where it
// was set; a word that holds one among the app's own words, as "Question
// keys failed" holds a track's title, is still placed, and the more surely
// for it.
func (s *Session) TestData(words ...string) {
	if s.testData == nil {
		s.testData = map[string]bool{}
	}
	for _, w := range words {
		s.testData[plain(w)] = true
	}
}

// relatedWords are, for each word, the words of its node, of the node
// above it and of the nodes inside it, and the words of the nodes beside it
// (related), which rank its places in the source.
func relatedWords(tree *accessibility.Tree, nodeOf []accessibility.NodeID) related {
	parent := func(id accessibility.NodeID) accessibility.NodeID {
		if n := tree.Nodes[id]; n != nil {
			return n.Parent
		}
		return 0
	}
	inside := func(id, of accessibility.NodeID) bool {
		for id = parent(id); id != 0; id = parent(id) {
			if id == of {
				return true
			}
		}
		return false
	}
	rel := related{close: make([][]int, len(nodeOf)), beside: make([][]int, len(nodeOf))}
	for i, a := range nodeOf {
		for j, b := range nodeOf {
			switch {
			case i == j || a == 0 || b == 0:
			case a == b || b == parent(a) || inside(b, a):
				rel.close[i] = append(rel.close[i], j)
			case parent(a) != 0 && parent(a) == parent(b):
				rel.beside[i] = append(rel.beside[i], j)
			}
		}
	}
	return rel
}

// sameControl is the word a node's name joins, when the node and that
// word's node are one control and its label: one of the two is a label, and
// it sits beside the other, with the same parent, or inside it, which inside
// says.
func sameControl(tree *accessibility.Tree, out []Word, nodeOf []accessibility.NodeID, nameWord map[accessibility.NodeID]int,
	within []*accessibility.Node, n *accessibility.Node, text string) (j int, inside, ok bool) {
	for j := len(out) - 1; j >= 0; j-- {
		w := out[j]
		if w.Part != "" || w.Text != text {
			continue
		}
		o := tree.Nodes[nodeOf[j]]
		if o != nil && o.Parent == n.Parent && (o.Role == role.Label) != (n.Role == role.Label) {
			return j, false, true
		}
	}
	if n.Role != role.Label {
		return 0, false, false
	}
	for i := len(within) - 1; i >= 0; i-- {
		j, ok := nameWord[within[i].ID]
		if !ok {
			continue
		}
		return j, true, out[j].Text == text
	}
	return 0, false, false
}

// endsHeadings reports whether a node is a part of the window that a heading
// inside it does not reach out of: one with a name of its own or a role
// that sets it apart, kvit-ui's scrolling Region, or its StatusBar.
func endsHeadings(n *accessibility.Node, component string) bool {
	if len(n.Children) == 0 || n.Role == role.Heading {
		return false
	}
	switch n.Role {
	case role.Window, role.Dialog, role.Menu, role.MenuBar, role.Toolbar, role.TabPanel, role.List, role.Table, role.Tree:
		return true
	}
	return strings.TrimSpace(n.Name) != "" || component == "Region" || component == "StatusBar"
}

// withHovers marks each description its control's tooltip shows as the
// word's hover, the line of the tooltip that holds it becoming its text, and
// adds the lines of a tooltip that no word of its control, or of a thing
// inside it, says as hover words of their own, after that control's last
// word. inTip says, for each
// word, whether its control's tooltip holds it.
func withHovers(tree *accessibility.Tree, words []Word, nodeOf []accessibility.NodeID,
	hover map[accessibility.NodeID]string) (out []Word, outNodes []accessibility.NodeID, inTip []bool) {
	for i, w := range words {
		id := nodeOf[i]
		tip := plain(hover[id])
		held := tip != "" && strings.Contains(tip, plain(w.Text))
		if w.Part == "description" && held {
			w.Part, w.Shown = "hover", ShownOnHover
			for line := range strings.SplitSeq(hover[id], "\n") {
				if strings.Contains(plain(line), plain(w.Text)) {
					w.Text = strings.TrimSpace(line)
					break
				}
			}
		}
		out, outNodes, inTip = append(out, w), append(outNodes, id), append(inTip, held)
		if tip == "" || i+1 < len(words) && nodeOf[i+1] == id {
			continue
		}
		for line := range strings.SplitSeq(hover[id], "\n") {
			p := plain(line)
			said := false
			for k, o := range words {
				if plain(o.Text) == p && holds(tree, id, nodeOf[k]) {
					said = true
					break
				}
			}
			// A line another control shows too is listed under each, since
			// a reviewer judges it on each; this control's own is listed once.
			if p == "" || said || hoverOf(out, outNodes, id, p) {
				continue
			}
			extra := w
			extra.Text, extra.Part, extra.Shown = strings.TrimSpace(line), "hover", ShownOnHover
			out, outNodes, inTip = append(out, extra), append(outNodes, id), append(inTip, true)
		}
	}
	return out, outNodes, inTip
}

// hoverOf reports whether a node already has a hover word saying a line,
// compared plainly.
func hoverOf(words []Word, nodes []accessibility.NodeID, id accessibility.NodeID, line string) bool {
	for k, o := range words {
		if nodes[k] == id && o.Part == "hover" && plain(o.Text) == line {
			return true
		}
	}
	return false
}

// withRepeats adds, after a control's last word, each line of a tooltip
// that only says again what the control or a thing inside it draws whole,
// which a reviewer needs to see: a tooltip that repeats a label adds
// nothing. A tooltip that has a line of its own as well, as a disabled
// button's label over the reason it cannot act, is kvit-ui's form for that
// and is not listed as repeating.
func withRepeats(tree *accessibility.Tree, words []Word, nodeOf []accessibility.NodeID,
	hover map[accessibility.NodeID]string) (out []Word, outNodes []accessibility.NodeID) {
	for i, w := range words {
		id := nodeOf[i]
		out, outNodes = append(out, w), append(outNodes, id)
		if hover[id] == "" || i+1 < len(words) && nodeOf[i+1] == id {
			continue
		}
		var repeats []string
		only := true
		for line := range strings.SplitSeq(hover[id], "\n") {
			p := plain(line)
			if p == "" {
				continue
			}
			drawn := false
			for j, o := range words {
				if o.Shown == ShownDrawn && o.Part == "" && plain(o.Text) == p && holds(tree, id, nodeOf[j]) {
					drawn = true
					break
				}
			}
			if !drawn {
				only = false
				break
			}
			repeats = append(repeats, strings.TrimSpace(line))
		}
		if !only {
			continue
		}
		for _, line := range repeats {
			extra := w
			extra.Text, extra.Part, extra.Shown = line, "hover", ShownHoverRepeats
			out, outNodes = append(out, extra), append(outNodes, id)
		}
	}
	return out, outNodes
}

// holds reports whether a node is another or has it inside.
func holds(tree *accessibility.Tree, outer, inner accessibility.NodeID) bool {
	for id := inner; id != 0; {
		if id == outer {
			return true
		}
		n := tree.Nodes[id]
		if n == nil {
			return false
		}
		id = n.Parent
	}
	return false
}

// showing says how a person meets a word that is not a hover: drawn, cut
// short, on hover (a symbol button's name, which its tooltip shows, inTip)
// or only told to a screen reader. A description is drawn where it is drawn
// whole, as a heading's written count is.
func showing(w *Word, inTip bool, lines []*drawnLine) {
	if w.Shown != "" {
		return
	}
	if w.Kind == role.Window.String() {
		w.Shown = ShownTitleBar
		return
	}
	if w.Part == "description" {
		if w.Shown = matchDrawn(*w, lines); w.Shown == "" {
			w.Shown = ShownReader
			if partlyDrawn(*w, lines) {
				w.Shown = ShownPartlyDrawn
			}
		}
		return
	}
	switch w.Shown = matchDrawn(*w, lines); {
	case w.Shown != "":
	case inTip:
		w.Shown = ShownOnHover
	default:
		w.Shown = ShownReader
	}
}

// partlyDrawn reports whether some of a word's parts between ", " are drawn
// within its bounds and some are not, as a section heading's description
// "Expanded, 4" is, whose count is drawn, and marks the lines of the drawn
// parts as used.
func partlyDrawn(w Word, lines []*drawnLine) bool {
	parts := strings.Split(w.Text, ", ")
	if len(parts) < 2 {
		return false
	}
	drawn := 0
	for _, p := range parts {
		if hasLetterOrDigit(p) && matchDrawn(Word{Text: p, Bounds: w.Bounds}, lines) != "" {
			drawn++
		}
	}
	return drawn > 0 && drawn < len(parts)
}

// joinNamesToHovers joins a word a screen reader is told and that is shown
// only on hover, as a symbol button's name is, with the line of its tooltip
// that starts with it, as "Settings (Ctrl+,)" starts with "Settings": one
// row, with the words the tooltip shows.
func joinNamesToHovers(words []Word, nodeOf []accessibility.NodeID) ([]Word, []accessibility.NodeID) {
	drop := map[int]bool{}
	for i, w := range words {
		if w.Part != "" || w.Shown != ShownOnHover {
			continue
		}
		name := plain(w.Text)
		for j := i + 1; j < len(words) && nodeOf[j] == nodeOf[i]; j++ {
			h := words[j]
			if h.Part == "hover" && h.Shown == ShownOnHover && !drop[j] && strings.HasPrefix(plain(h.Text), name) &&
				plain(h.Text) != name {
				words[i].Text = h.Text
				drop[j] = true
				break
			}
		}
	}
	var out []Word
	var nodes []accessibility.NodeID
	for i, w := range words {
		if !drop[i] {
			out, nodes = append(out, w), append(nodes, nodeOf[i])
		}
	}
	return out, nodes
}

// labelledByItsOwnName reports whether a node's name is the text of a label
// that names it, so the words are listed once, at the label.
func labelledByItsOwnName(tree *accessibility.Tree, n *accessibility.Node) bool {
	for _, id := range n.LabeledBy {
		if l := tree.Nodes[id]; l != nil && l.Name == n.Name {
			return true
		}
	}
	return false
}

// groupNamedByContent reports whether a node is a group whose name is made
// of the words of what is inside it, as a setting's row is named by its
// label, a notice by its title and sentence, and an editor by its one
// paragraph's text or placeholder, so the words are listed once, where they
// are drawn.
func groupNamedByContent(tree *accessibility.Tree, n *accessibility.Node) bool {
	if n.Role != role.Group || strings.TrimSpace(n.Name) == "" {
		return false
	}
	rest := n.Name
	var take func(id accessibility.NodeID)
	take = func(id accessibility.NodeID) {
		c := tree.Nodes[id]
		if c == nil {
			return
		}
		for _, said := range []string{c.Name, c.Value, c.Placeholder} {
			if said = strings.TrimSpace(said); said != "" {
				rest = strings.Replace(rest, said, "", 1)
			}
		}
		for _, k := range c.Children {
			take(k)
		}
	}
	for _, c := range n.Children {
		take(c)
	}
	return strings.Trim(rest, " .,;:·–—-") == ""
}

// typedIn reports whether a node's value is text a person types, which is
// theirs rather than the app's words.
func typedIn(n *accessibility.Node) bool {
	switch n.Role {
	case role.TextField, role.TextArea, role.Document, role.SpinButton, role.ComboBox:
		return !n.ReadOnly
	}
	return false
}

// places are the things a node sits in, outermost first: each named one,
// by its component's type where it is one, such as `Dialog "Push"`, and each
// unnamed group that is a component, such as Notice. The window is left
// out, since its title is a word of its own and every word is in it, and so
// is a name made of the word itself or of the group's own content. nodes are
// the same things, each with its node and its kind without its name.
func places(tree *accessibility.Tree, component map[accessibility.NodeID]string, chain []*accessibility.Node,
	word string) (out []string, nodes []withinPlace) {
	for _, n := range chain {
		if n.Role == role.Window {
			continue
		}
		kind := component[n.ID]
		name := strings.TrimSpace(n.Name)
		if name == word || groupNamedByContent(tree, n) {
			name = ""
		}
		switch {
		case name != "" && kind != "":
		case name != "":
			kind = n.Role.String()
		case kind != "" && n.Role == role.Group:
			out, nodes = append(out, kind), append(nodes, withinPlace{node: n.ID, kind: kind})
			continue
		default:
			continue
		}
		out, nodes = append(out, kind+" "+strconv.Quote(shorten(name))), append(nodes, withinPlace{node: n.ID, kind: kind})
	}
	return out, nodes
}

// shortenAt is how many characters of a place's name are kept.
const shortenAt = 40

// shorten cuts a long name to its first shortenAt characters.
func shorten(s string) string {
	r := []rune(s)
	if len(r) <= shortenAt {
		return s
	}
	return string(r[:shortenAt]) + "…"
}

// stateOf is what a screen reader is told about a node's state.
func stateOf(n *accessibility.Node) []string {
	var out []string
	if n.Disabled {
		out = append(out, "disabled")
	}
	if n.Selected {
		out = append(out, "selected")
	}
	switch n.Checked {
	case check.On:
		out = append(out, "checked")
	case check.Mixed:
		out = append(out, "mixed")
	default:
		if n.Role == role.CheckBox || n.Role == role.ToggleButton {
			out = append(out, "off")
		}
	}
	if n.Pressed {
		out = append(out, "pressed")
	}
	if n.Busy {
		out = append(out, "busy")
	}
	if n.Offscreen {
		out = append(out, "out of view")
	}
	return out
}

// panelFacts is what the window's panels say that a screen reader is not
// told, by node.
type panelFacts struct {
	// does is what pressing the node's panel does; component the type of a
	// panel that is a component, such as Notice or SettingRow; symbol the
	// name of the symbol it draws; and hover the words of its tooltip.
	does, component, symbol, hover map[accessibility.NodeID]string
	// nearOf is where in the source the node's panel and what it sits in
	// are, which its words' places are ranked by.
	nearOf map[accessibility.NodeID]panelNear
	// onScreen are the source folders of every component the window shows.
	onScreen map[string]bool
	// otherDirs are the folders of the packages of components from another
	// module than the app's and kvit-ui, such as another Kvit module's
	// editor, whose literals are read for "Set at".
	otherDirs []string
	// lib is the folder of kvit-ui's components, which a word's places rank
	// after the app's own: an app's words are its own, and seldom kvit-ui's.
	lib string
}

// panelNear is where in the source a panel and what it sits in are.
type panelNear struct {
	// own is the panel's component's type, as a folder and a name, which
	// the file declaring it is found by; "" for one of unison's.
	ownFolder, ownType string
	// folders are the folders of the app's components the panel sits in,
	// nearest first, then those of the handlers of the panel and of what it
	// sits in.
	folders []string
	// files are those components' types, as folder.Name, and the files of
	// their handlers, nearest first.
	files []string
	// closest are the folders of the nearest app component and of the
	// nearest handler.
	closest []string
	// appType is the nearest of the app's component types, as folder and
	// name.
	appType string
}

// near is what a word of a node ranks its places in the source by: what
// the node's panel says, or the nearest node above it that has a panel, with
// the files of its components' types read from the index and the words the
// screen shows.
func (f panelFacts) near(tree *accessibility.Tree, id accessibility.NodeID, ix *sourceIndex, shown map[string]int) placeNear {
	out := placeNear{lib: f.lib, onScreen: f.onScreen, shown: shown}
	for id != 0 {
		if pn, ok := f.nearOf[id]; ok {
			out.folders, out.closest = pn.folders, pn.closest
			if pn.ownType != "" {
				out.own = ix.typeFile(pn.ownFolder, pn.ownType)
			}
			for _, file := range pn.files {
				if folder, name, ok := strings.Cut(file, "\x00"); ok {
					file = ix.typeFile(folder, name)
				}
				if file != "" && !slices.Contains(out.files, file) {
					out.files = append(out.files, file)
				}
			}
			// The file of the nearest of the app's components comes right
			// after the word's own, before the handlers: a control is named
			// where the component holding it makes it, while its handler
			// may be given from further out.
			if pn.appType != "" {
				if folder, name, ok := strings.Cut(pn.appType, "\x00"); ok {
					if file := ix.typeFile(folder, name); file != "" {
						rest := slices.DeleteFunc(out.files, func(f string) bool { return f == file })
						at := 0
						if len(rest) > 0 && rest[0] == out.own {
							at = 1
						}
						out.files = slices.Insert(rest, at, file)
					}
				}
			}
			return out
		}
		n := tree.Nodes[id]
		if n == nil {
			break
		}
		id = n.Parent
	}
	return out
}

// panelFacts reads what the window's panels say that a screen reader is not
// told: for each node whose panel does something when pressed, what it
// does; for each node whose panel is a component, the component's type,
// such as Notice or SettingRow; for each node whose panel draws a symbol,
// the symbol's name; for each node whose panel shows a tooltip of kvit-ui's,
// its words; and where in the source the components it sits in and their
// handlers are.
func (s *Session) panelFacts() panelFacts {
	type fact struct {
		panel                          *unison.Panel
		does, component, symbol, hover string
		near                           panelNear
	}
	var found []fact
	onScreen := map[string]bool{}
	var otherDirs []string
	root := moduleRoot()
	lib := kvituiDir()
	libFolder := ""
	if lib != "" {
		libFolder = path.Dir(sourcePlace(filepath.Join(lib, "kvitui.go")))
	}
	s.Do(func() {
		// folders are the folders of the components a panel sits in,
		// nearest first; handlers those of the handlers of what it sits in,
		// nearest first; and files the types and handler files of both.
		var walk func(p *unison.Panel, folders, handlers, files []string, appType string)
		walk = func(p *unison.Panel, folders, handlers, files []string, appType string) {
			if p.Hidden {
				return
			}
			var pn panelNear
			own := componentOf(p.Self)
			folder, dir := sourceFolder(p.Self)
			if folder != "" {
				onScreen[folder] = true
				if dir != "" && dir != lib && (root == "" || !strings.HasPrefix(dir, root)) && !slices.Contains(otherDirs, dir) {
					otherDirs = append(otherDirs, dir)
				}
				if folder != libFolder && (len(folders) == 0 || folders[0] != folder) {
					folders = append([]string{folder}, slices.DeleteFunc(slices.Clone(folders), func(f string) bool { return f == folder })...)
				}
				if own != "" {
					pn.ownFolder, pn.ownType = folder, own
				}
			}
			var mine []string // the files of this panel's type and handlers
			if pn.ownType != "" {
				mine = append(mine, pn.ownFolder+"\x00"+pn.ownType)
			}
			var mineFolders []string
			for _, fn := range appFuncs(p.Self) {
				if place, _ := handlerSource(fn); place != "" {
					mine = append(mine, place)
					if hf := path.Dir(place); hf != libFolder {
						mineFolders = append(mineFolders, hf)
					}
				}
			}
			handlers = dedupe(append(mineFolders, handlers...))
			files = dedupe(append(mine, files...))
			pn.folders = dedupe(append(slices.Clone(folders), handlers...))
			pn.files = files
			if len(folders) > 0 {
				pn.closest = append(pn.closest, folders[0])
			}
			if folder != "" && folder != libFolder && own != "" {
				appType = folder + "\x00" + own
			}
			pn.appType = appType
			if len(handlers) > 0 {
				pn.closest = append(pn.closest, handlers[0])
			}
			f := fact{panel: p, does: whatItDoes(s.UI, p), component: own, symbol: symbolOf(p.Self),
				hover: kvitui.TooltipWordsOf(p), near: pn}
			found = append(found, f)
			for _, c := range p.Children() {
				walk(c, folders, handlers, files, appType)
			}
		}
		walk(s.Window.Content(), nil, nil, nil, "")
	})
	facts := panelFacts{
		does: map[accessibility.NodeID]string{}, component: map[accessibility.NodeID]string{},
		symbol: map[accessibility.NodeID]string{}, hover: map[accessibility.NodeID]string{},
		nearOf: map[accessibility.NodeID]panelNear{}, onScreen: onScreen, otherDirs: otherDirs, lib: libFolder,
	}
	for _, f := range found {
		n := s.Node(f.panel)
		if n == nil {
			continue
		}
		if had, ok := facts.nearOf[n.ID]; !ok || len(f.near.folders)+len(f.near.files) >= len(had.folders)+len(had.files) {
			facts.nearOf[n.ID] = f.near
		}
		if f.does != "" {
			facts.does[n.ID] = f.does
		}
		if f.component != "" {
			facts.component[n.ID] = f.component
		}
		if f.symbol != "" {
			facts.symbol[n.ID] = f.symbol
		}
		if f.hover != "" {
			facts.hover[n.ID] = f.hover
		}
	}
	return facts
}

// dedupe is a list with each string once, where it first is.
func dedupe(list []string) []string {
	var out []string
	for _, s := range list {
		if s != "" && !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	return out
}

// appFuncs are the functions an app gave a panel: its command's, those in
// its fields named On…, and, for kvit-ui's menu bar, those of its menus'
// lines; kvit-ui's own are left out.
func appFuncs(self any) []reflect.Value {
	var out []reflect.Value
	add := func(fn reflect.Value) {
		if fn.IsValid() && fn.Kind() == reflect.Func && !fn.IsNil() && !kvituiFunc(fn) {
			out = append(out, fn)
		}
	}
	if bar, ok := self.(*kvitui.MenuBar); ok {
		var lines func(items []kvitui.MenuItem)
		lines = func(items []kvitui.MenuItem) {
			for _, it := range items {
				if it.Command != nil && it.Command.Run != nil {
					add(reflect.ValueOf(it.Command.Run))
				}
				if it.OnSelect != nil {
					add(reflect.ValueOf(it.OnSelect))
				}
				lines(it.Items)
			}
		}
		for _, m := range bar.Menus() {
			lines(m.Items)
		}
		return out
	}
	v := reflect.ValueOf(self)
	if v.Kind() != reflect.Pointer || v.IsNil() || v.Elem().Kind() != reflect.Struct {
		return nil
	}
	v = v.Elem()
	if f := v.FieldByName("Command"); f.IsValid() && f.CanInterface() {
		if c, ok := f.Interface().(*kvitui.Command); ok && c != nil && c.Run != nil {
			add(reflect.ValueOf(c.Run))
		}
	}
	t := v.Type()
	for i := range t.NumField() {
		if sf := t.Field(i); sf.IsExported() && strings.HasPrefix(sf.Name, "On") && sf.Type.Kind() == reflect.Func {
			add(v.Field(i))
		}
	}
	return out
}

// kvituiFunc reports whether a function is kvit-ui's own.
func kvituiFunc(fn reflect.Value) bool {
	f := runtime.FuncForPC(fn.Pointer())
	return f != nil && strings.HasPrefix(f.Name(), kvituiPackage+".")
}

// sourceFolder is the folder, as sourcePlace names it, of the package that
// declares a panel's type, and the folder on this machine, "" for one of
// unison's and for a type it cannot find, read from where its own methods
// are.
func sourceFolder(self any) (folder, dir string) {
	t := reflect.TypeOf(self)
	if t == nil || t.Kind() != reflect.Pointer || t.Elem().Kind() != reflect.Struct {
		return "", ""
	}
	pkg := t.Elem().PkgPath()
	if pkg == "" || strings.HasPrefix(pkg, "github.com/richardwilkes/") {
		return "", ""
	}
	sourceFoldersMu.Lock()
	defer sourceFoldersMu.Unlock()
	if d, ok := sourceFolders[pkg]; ok {
		return d[0], d[1]
	}
	for i := range t.NumMethod() {
		f := runtime.FuncForPC(t.Method(i).Func.Pointer())
		if f == nil || !strings.HasPrefix(f.Name(), pkg+".") {
			continue
		}
		file, _ := f.FileLine(f.Entry())
		if file == "" || strings.HasPrefix(file, "<") {
			continue
		}
		dir = filepath.Dir(file)
		folder = path.Dir(sourcePlace(file))
		break
	}
	sourceFolders[pkg] = [2]string{folder, dir}
	return folder, dir
}

// The folder of each package sourceFolder has found, and the folder on this
// machine.
var (
	sourceFolders   = map[string][2]string{}
	sourceFoldersMu sync.Mutex
)

// symbolOf is the name of the symbol a component draws, from its Symbol
// field, or its command's, "" for none.
func symbolOf(self any) string {
	v := reflect.ValueOf(self)
	if v.Kind() != reflect.Pointer || v.IsNil() || v.Elem().Kind() != reflect.Struct {
		return ""
	}
	v = v.Elem()
	if f := v.FieldByName("Symbol"); f.IsValid() && f.Kind() == reflect.String && f.String() != "" {
		return f.String()
	}
	if f := v.FieldByName("Command"); f.IsValid() && f.CanInterface() {
		if c, ok := f.Interface().(*kvitui.Command); ok && c != nil {
			return c.SymbolName()
		}
	}
	return ""
}

// componentOf is the type of a panel that is a component of kvit-ui's or of
// the app's own, "" for one of unison's.
func componentOf(self any) string {
	t := reflect.TypeOf(self)
	if t == nil || t.Kind() != reflect.Pointer || t.Elem().Kind() != reflect.Struct {
		return ""
	}
	t = t.Elem()
	if strings.HasPrefix(t.PkgPath(), "github.com/richardwilkes/unison") {
		return ""
	}
	return t.Name()
}

// whatItDoes says what pressing a panel does: the command it runs, or where
// its handler is in the source, read from the fields the components name
// them by. A handler of kvit-ui's own that calls the action an app gave the
// kvit-ui component holding the panel, as a section heading's action button
// does, is followed to that action. It is "" for a panel with neither.
func whatItDoes(ui *kvitui.UI, p *unison.Panel) string {
	v := reflect.ValueOf(p.Self)
	if v.Kind() != reflect.Pointer || v.IsNil() || v.Elem().Kind() != reflect.Struct {
		return ""
	}
	v = v.Elem()
	if f := v.FieldByName("Command"); f.IsValid() && f.CanInterface() {
		if c, ok := f.Interface().(*kvitui.Command); ok && c != nil {
			d := "runs the command " + strconv.Quote(c.Label(ui))
			if c.Run != nil {
				d += ", " + handlerPlace(reflect.ValueOf(c.Run))
			}
			return d
		}
	}
	fn := handlerOf(p.Self)
	if !fn.IsValid() {
		return ""
	}
	if kvituiFunc(fn) {
		if action, holder := givenAction(p); action.IsValid() {
			return "runs " + handlerPlace(action) + ", the action given to kvit-ui's " + holder
		}
	}
	return "runs " + handlerPlace(fn)
}

// givenAction is the action an app gave the kvit-ui component a panel is
// part of, as a section heading's or an empty state's OnAction, and the
// component's type; not valid for none.
func givenAction(p *unison.Panel) (reflect.Value, string) {
	for up, i := p.Parent(), 0; up != nil && i < 2; up, i = up.Parent(), i+1 {
		v := reflect.ValueOf(up.Self)
		if v.Kind() != reflect.Pointer || v.IsNil() || v.Elem().Kind() != reflect.Struct ||
			v.Elem().Type().PkgPath() != kvituiPackage {
			continue
		}
		if f := v.Elem().FieldByName("OnAction"); f.IsValid() && f.Kind() == reflect.Func && !f.IsNil() && !kvituiFunc(f) {
			return f, v.Elem().Type().Name()
		}
	}
	return reflect.Value{}, ""
}

// handlerOf is the function pressing a panel runs: its command's, or the
// one in the field the components name it by; not valid for none.
func handlerOf(self any) reflect.Value {
	v := reflect.ValueOf(self)
	if v.Kind() != reflect.Pointer || v.IsNil() || v.Elem().Kind() != reflect.Struct {
		return reflect.Value{}
	}
	v = v.Elem()
	if f := v.FieldByName("Command"); f.IsValid() && f.CanInterface() {
		if c, ok := f.Interface().(*kvitui.Command); ok && c != nil && c.Run != nil {
			return reflect.ValueOf(c.Run)
		}
	}
	for _, name := range []string{"OnClick", "OnActivate", "OnPress"} {
		if f := v.FieldByName(name); f.IsValid() && f.Kind() == reflect.Func && !f.IsNil() {
			return f
		}
	}
	return reflect.Value{}
}

// handlerSource is the file, named by sourcePlace, and the line a function
// is at, "" when it cannot be found. A method value, such as s.toggle given
// as a handler, runs a wrapper Go writes without a file, so its method is
// looked up in the index by name.
func handlerSource(fn reflect.Value) (string, int) {
	f := runtime.FuncForPC(fn.Pointer())
	if f == nil {
		return "", 0
	}
	file, line := f.FileLine(fn.Pointer())
	if !strings.HasPrefix(file, "<") {
		return sourcePlace(file), line
	}
	if at, ok := indexFor(moduleRoot()).funcNamed(f.Name()); ok {
		return at.file, at.line
	}
	return "", 0
}

// handlerPlace is where a function is in the source, as sourcePlace names
// its file, and its name.
func handlerPlace(fn reflect.Value) string {
	f := runtime.FuncForPC(fn.Pointer())
	if f == nil {
		return "a handler"
	}
	name := f.Name()
	// A handler in kvit-ui's own package is a component's, which may call a
	// function the app gave the component; this cannot follow it there.
	own := strings.HasPrefix(name, kvituiPackage+".")
	if i := strings.LastIndex(name, "/"); i >= 0 {
		name = name[i+1:]
	}
	name = strings.TrimSuffix(name, "-fm")
	file, line := handlerSource(fn)
	if file == "" {
		return name
	}
	place := fmt.Sprintf("%s:%d (%s)", file, line, name)
	if own {
		return "kvit-ui's own handler, " + place + "; read it for what it does, which may be to call a function the app gave the component"
	}
	return place
}

// kvituiPackage is the import path of kvit-ui's components.
const kvituiPackage = "github.com/kvit-s/kvit-ui/kvitui"

// moduleRoot is the folder of the go.mod above the test's folder, "" when
// there is none.
func moduleRoot() string {
	dir, err := os.Getwd()
	if err != nil {
		return ""
	}
	moduleRootsMu.Lock()
	defer moduleRootsMu.Unlock()
	if root, ok := moduleRoots[dir]; ok {
		return root
	}
	root := ""
	for d := dir; ; {
		if _, err := os.Stat(filepath.Join(d, "go.mod")); err == nil {
			root = d
			break
		}
		up := filepath.Dir(d)
		if up == d {
			break
		}
		d = up
	}
	moduleRoots[dir] = root
	return root
}

// The module root of each folder a test has run in.
var (
	moduleRoots   = map[string]string{}
	moduleRootsMu sync.Mutex
)

// WriteWords writes the window's words for a reviewer: dir/name.png is the
// window's picture with each thing that has words outlined and numbered, and
// dir/name.md lists the words by those numbers, each with how it is shown,
// its kind, where it sits, its state, what it does and where the source
// sets it. From the second call on, the list puts first the words that are
// new or changed since the screen the Session wrote before, and says which
// words have gone. It fails the test when it cannot write them, and when the
// window is drawn below full size (see Capture).
func (s *Session) WriteWords(dir, name string) {
	s.t.Helper()
	words, texts := s.words()
	pic := s.Capture()
	if pic == nil {
		s.t.Fatal("uitest: there is no picture of the window to mark its words on")
		return
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		s.t.Fatal(err)
		return
	}
	marked := markWords(pic, words, texts, s.Screen.Scale())
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		s.t.Fatal(err)
		return
	}
	if err = png.Encode(f, marked); err != nil {
		f.Close()
		s.t.Fatal(err)
		return
	}
	if err = f.Close(); err != nil {
		s.t.Fatal(err)
		return
	}
	table := WordsTableSince(name, words, s.lastWordsName, s.lastWords)
	if err = os.WriteFile(filepath.Join(dir, name+".md"), []byte(table), 0o644); err != nil {
		s.t.Fatal(err)
	}
	s.lastWordsName, s.lastWords = name, words
}

// WordsTable is the words of one screen as a Markdown table, numbered as
// WriteWords marks them on the screen's picture, name.png.
func WordsTable(name string, words []Word) string {
	return WordsTableSince(name, words, "", nil)
}

// WordsTableSince is WordsTable for a screen reached after the screen
// before, whose words were before: the words that are new or changed come
// first with all they need to be judged, each saying what changed, the
// words as they were follow in short, with where a word now sits when only
// that changed, and the words that have gone are listed last. A word is the
// same word on both screens when it belongs to the same thing a screen
// reader is told about, or, where that thing was made again, when its text,
// kind and place are the same; its state, how it is shown and what it does
// may change.
func WordsTableSince(name string, words []Word, beforeName string, before []Word) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Words on %s\n\n", name)
	fmt.Fprintf(&b, "Every piece of text the screen shows, in the order a screen reader reads it, then what it ")
	fmt.Fprintf(&b, "draws without telling a screen reader. Each number is outlined in `%s.png`. Judge each word ", name)
	fmt.Fprintf(&b, "on its screen, with how it is shown, its kind, where it sits, its state and what it does, ")
	fmt.Fprintf(&b, "against the kvit-ui skill's `wording.md`.\n\n")
	if before == nil {
		writeWordRows(&b, words, nil, words)
		return b.String()
	}
	// A word is the same as one before when everything but where it sits is;
	// one of the same node is taken first, then one in the same place, so
	// that of several words alike each is matched with its own, and a word
	// that moved is matched only with what is left.
	had := map[string][]int{}
	for i, w := range before {
		had[wordKey(w)] = append(had[wordKey(w)], i)
	}
	match := make([]int, len(words))
	taken := make([]bool, len(before))
	for i := range match {
		match[i] = -1
	}
	// Two nodes are one thing on both screens when they are the same node or
	// when a word of one was matched with a word of the other, as a part of
	// the window made again is: a word inside a thing that was only renamed
	// has not moved, and the thing's own word says it was renamed.
	pairs := map[[2]accessibility.NodeID]bool{}
	pair := func(was, now Word) {
		if was.node != 0 && now.node != 0 {
			pairs[[2]accessibility.NodeID{was.node, now.node}] = true
		}
	}
	oneThing := func(a, b accessibility.NodeID) bool {
		return a != 0 && (a == b || pairs[[2]accessibility.NodeID{a, b}])
	}
	// Where a word was is read with the names that the same nodes have now,
	// so that a word inside a thing that was renamed has not moved.
	sameNode := func(a, b accessibility.NodeID) bool { return a != 0 && a == b }
	wasWhere := func(was, now Word) string { return whereOf(namedAsNow(was, now, sameNode)) }
	for pass := range 3 {
		for i, w := range words {
			if match[i] >= 0 {
				continue
			}
			for _, j := range had[wordKey(w)] {
				if taken[j] || pass == 0 && (w.node == 0 || before[j].node != w.node) ||
					pass == 1 && wasWhere(before[j], w) != whereOf(w) ||
					pass == 2 && !sameShape(before[j], w, oneThing) {
					continue
				}
				match[i], taken[j] = j, true
				pair(before[j], w)
				break
			}
		}
	}
	// What is left is matched as changed: the same node's word with the same
	// text, or its name, description, placeholder or value, which a node has
	// one of, in other words; then a word of the same text, kind and place;
	// then the one word left of a kind and place with the one left before,
	// as a label made again with other words.
	changedFrom := make([]int, len(words))
	for i := range changedFrom {
		changedFrom[i] = -1
	}
	for pass := range 3 {
		if pass == 2 {
			for i, w := range words {
				if match[i] >= 0 || changedFrom[i] >= 0 || w.Part == "hover" {
					continue
				}
				same := func(o Word, where string) bool {
					return o.Part == w.Part && o.Kind == w.Kind && o.Component == w.Component && where == whereOf(w)
				}
				var now, was []int
				for k, o := range words {
					if match[k] < 0 && changedFrom[k] < 0 && same(o, whereOf(o)) {
						now = append(now, k)
					}
				}
				for j, o := range before {
					if !taken[j] && same(o, wasWhere(o, w)) {
						was = append(was, j)
					}
				}
				if len(now) == 1 && len(was) == 1 {
					changedFrom[i], taken[was[0]] = was[0], true
				}
			}
			break
		}
		for i, w := range words {
			if match[i] >= 0 || changedFrom[i] >= 0 {
				continue
			}
			for j, o := range before {
				if taken[j] || o.Part != w.Part || o.Text != w.Text && (pass == 1 || w.Part == "hover") {
					continue
				}
				if pass == 0 && o.node != 0 && o.node == w.node ||
					pass == 1 && o.Kind == w.Kind && o.Component == w.Component && wasWhere(o, w) == whereOf(w) {
					changedFrom[i], taken[j] = j, true
					break
				}
			}
		}
	}
	for i, w := range words {
		if j := changedFrom[i]; j >= 0 {
			pair(before[j], w)
		}
	}
	var changed, same []Word
	var changes, movedFrom []string
	for i, w := range words {
		if match[i] < 0 {
			changed = append(changed, w)
			if changedFrom[i] >= 0 {
				changes = append(changes, changeOf(namedAsNow(before[changedFrom[i]], w, oneThing), w))
			} else {
				changes = append(changes, "new")
			}
			continue
		}
		same = append(same, w)
		movedFrom = append(movedFrom, moved(whereOf(namedAsNow(before[match[i]], w, oneThing)), whereOf(w)))
	}
	var gone []Word
	for j, w := range before {
		if !taken[j] {
			gone = append(gone, w)
		}
	}
	// A gone word whose text and kind another word shares, on either
	// screen, is told apart by where it was.
	twin := func(w Word) bool {
		n := 0
		for _, o := range slices.Concat(before, words) {
			if o.Text == w.Text && o.Kind == w.Kind {
				n++
			}
		}
		return n > 1
	}
	fmt.Fprintf(&b, "%d words: %d new or changed since `%s`, %d as they were, and %d gone.\n\n",
		len(words), len(changed), beforeName, len(same), len(gone))
	fmt.Fprintf(&b, "## New or changed since %s\n\n", beforeName)
	writeWordRows(&b, changed, changes, words)
	fmt.Fprintf(&b, "\n## As on %s\n\n", beforeName)
	if which := whichOf(same, words); slices.ContainsFunc(which, func(s string) bool { return s != "" }) {
		b.WriteString("Which tells apart the rows that have the same words, shown the same way.\n\n")
		b.WriteString("| # | Text | Shown | Which | Moved |\n|---|---|---|---|---|\n")
		for i, w := range same {
			fmt.Fprintf(&b, "| %d | %s | %s | %s | %s |\n", w.N, cell(w.Text), shownCell(w), cell(which[i]), cell(movedFrom[i]))
		}
	} else {
		b.WriteString("| # | Text | Shown | Moved |\n|---|---|---|---|\n")
		for i, w := range same {
			fmt.Fprintf(&b, "| %d | %s | %s | %s |\n", w.N, cell(w.Text), shownCell(w), cell(movedFrom[i]))
		}
	}
	if len(gone) > 0 {
		fmt.Fprintf(&b, "\n## Gone since %s\n\n", beforeName)
		for _, w := range gone {
			if where := whereOf(w); twin(w) && where != "" {
				fmt.Fprintf(&b, "- %s (%s), in %s\n", strconv.Quote(w.Text), w.Kind, where)
				continue
			}
			fmt.Fprintf(&b, "- %s (%s)\n", strconv.Quote(w.Text), w.Kind)
		}
	}
	return b.String()
}

// wordKey is what makes a word the same on two screens: its words, how it is
// shown, what it is, its state and what it does. Where it sits is left out,
// since a change of one name around it would otherwise change every word
// under that name.
func wordKey(w Word) string {
	return strings.Join([]string{w.Text, w.Part, w.Shown, w.Kind, w.Component, w.Symbol,
		strings.Join(w.State, ","), w.Does}, "\x00")
}

// sameShape reports whether a word on the screen before and one now, made
// again as another node, sit alike in the nearest thing both sit in, by
// oneThing: below it, the things around each are of the same kinds, one
// inside the other in the same order. A word in a part of the window that
// was made again, or that moved, is then one word on both screens, while a
// word of one editor that went and the same word of another editor that
// came are two.
func sameShape(was, now Word, oneThing func(was, now accessibility.NodeID) bool) bool {
	if len(was.within) != len(was.Within) || len(now.within) != len(now.Within) {
		return true // where they sit is not known
	}
	a, b := 0, 0
	for i := len(was.within) - 1; i >= 0 && a == 0; i-- {
		for k := len(now.within) - 1; k >= 0; k-- {
			if oneThing(was.within[i].node, now.within[k].node) {
				a, b = i+1, k+1
				break
			}
		}
	}
	return slices.EqualFunc(was.within[a:], now.within[b:], func(p, q withinPlace) bool { return p.kind == q.kind })
}

// namedAsNow is a word as it was, with each thing it sat in that is one
// thing with a thing the word sits in now, by oneThing and its kind, and the
// heading it was under when that is one thing with the heading it is under
// now, named as they are now: a renamed thing is not a move of the words
// inside it.
func namedAsNow(was, now Word, oneThing func(was, now accessibility.NodeID) bool) Word {
	if len(was.within) == len(was.Within) && len(now.within) == len(now.Within) {
		var within []string
		for k, p := range was.within {
			m := slices.IndexFunc(now.within, func(q withinPlace) bool { return q.kind == p.kind && oneThing(p.node, q.node) })
			if m >= 0 && was.Within[k] != now.Within[m] {
				if within == nil {
					within = slices.Clone(was.Within)
				}
				within[k] = now.Within[m]
			}
		}
		if within != nil {
			was.Within = within
		}
	}
	if was.Under != now.Under && was.underNode != 0 && oneThing(was.underNode, now.underNode) {
		was.Under = now.Under
	}
	return was
}

// whereOf is where a word sits, as the table's Where column says it.
func whereOf(w Word) string {
	where := strings.Join(w.Within, " › ")
	if w.Under != "" && w.Under != w.Text {
		if where != "" {
			where += " › "
		}
		where += "under " + strconv.Quote(w.Under)
	}
	return where
}

// moved says what changed in where a word sits, "" for nothing: the part of
// the old place that differs and the part of the new one, the parts both
// share at either end left out.
func moved(was, now string) string {
	if was == now {
		return ""
	}
	a, b := strings.Split(was, " › "), strings.Split(now, " › ")
	if was == "" {
		a = nil
	}
	if now == "" {
		b = nil
	}
	for len(a) > 0 && len(b) > 0 && a[0] == b[0] {
		a, b = a[1:], b[1:]
	}
	for len(a) > 0 && len(b) > 0 && a[len(a)-1] == b[len(b)-1] {
		a, b = a[:len(a)-1], b[:len(b)-1]
	}
	part := func(p []string) string {
		if len(p) == 0 {
			return "nothing"
		}
		return strings.Join(p, " › ")
	}
	return "was " + part(a) + ", now " + part(b)
}

// writeWordRows writes words as the rows of the full table, with what
// changed in each since the screen before where changes is not nil. all are
// the screen's words, which the names of the controls are read from.
func writeWordRows(b *strings.Builder, words []Word, changes []string, all []Word) {
	kinds := kindsApart(words, all)
	if changes == nil {
		b.WriteString("| # | Text | Shown | Kind | Where | State | Does | Set at |\n|---|---|---|---|---|---|---|---|\n")
	} else {
		b.WriteString("| # | Text | Shown | Kind | Where | State | Does | Set at | Change |\n|---|---|---|---|---|---|---|---|---|\n")
	}
	for i, w := range words {
		fmt.Fprintf(b, "| %d | %s | %s | %s | %s | %s | %s | %s |", w.N, cell(w.Text), shownCell(w), cell(kinds[i]),
			cell(whereOf(w)), strings.Join(w.State, ", "), cell(w.Does), cell(w.SetAt))
		if changes != nil {
			fmt.Fprintf(b, " %s |", cell(changes[i]))
		}
		b.WriteString("\n")
	}
}

// kindOf is a word's kind as the table's Kind column says it: what a screen
// reader calls it, its component's type and the symbol it draws.
func kindOf(w Word) string {
	kind := w.Kind
	if w.Component != "" && w.Component != strings.ReplaceAll(w.Kind, " ", "") {
		kind += " (" + w.Component + ")"
	}
	if w.Symbol != "" {
		kind += ", symbol " + strconv.Quote(w.Symbol)
	}
	return kind
}

// kindsApart are the rows' kinds as the Kind column says them, each with
// the name of its control where the row is another of the control's texts,
// such as its hover, and another row has the same words, way of being shown,
// kind and place: two hovers saying one failure in one tile, one of its
// "1 failed" and one of its dot, are then told apart.
func kindsApart(rows, all []Word) []string {
	key := func(w Word) string {
		return strings.Join([]string{plain(w.Text), shownCell(w), kindOf(w), whereOf(w)}, "\x00")
	}
	alike := map[string]int{}
	out := make([]string, len(rows))
	for i, w := range rows {
		out[i] = kindOf(w)
		alike[key(w)]++
	}
	for i, w := range rows {
		if name := controlName(w, all); alike[key(w)] > 1 && name != "" {
			out[i] += " " + strconv.Quote(shorten(name))
		}
	}
	return out
}

// controlName is the name of the control a word is another text of, such as
// its hover or its description, "" for a word that is a name itself or whose
// control has none.
func controlName(w Word, all []Word) string {
	if w.Part == "" || w.node == 0 {
		return ""
	}
	for _, o := range all {
		if o.node == w.node && o.Part == "" && o.Text != w.Text {
			return o.Text
		}
	}
	return ""
}

// whichOf tells apart the rows that have the same words and are shown the
// same way, as one question shown on hover by three controls, "" for a row
// that no other is like: each says its kind, the name of its control where
// the row is another of the control's texts, such as its hover, and the
// nearest thing it sits in; or, where two of them are alike in that too,
// its kind and where it sits from the first thing they do not all sit in;
// or nothing, where that is alike too. all are the screen's words, which
// the names of the controls are read from.
func whichOf(rows, all []Word) []string {
	out := make([]string, len(rows))
	alike := map[string][]int{}
	for i, w := range rows {
		k := plain(w.Text) + "\x00" + shownCell(w)
		alike[k] = append(alike[k], i)
	}
	for _, group := range alike {
		if len(group) < 2 {
			continue
		}
		seen := map[string]int{}
		for _, i := range group {
			w := rows[i]
			which := kindOf(w)
			if name := controlName(w, all); name != "" {
				which += " " + strconv.Quote(shorten(name))
			}
			switch {
			case len(w.Within) > 0:
				which += ", in " + w.Within[len(w.Within)-1]
			case w.Under != "":
				which += ", under " + strconv.Quote(w.Under)
			}
			out[i] = which
			seen[which]++
		}
		// Of the rows still alike, each says where it sits from the first
		// thing they do not all sit in.
		var still []int
		for _, i := range group {
			if seen[out[i]] > 1 {
				still = append(still, i)
			}
		}
		shared := 0
		for len(still) > 0 && shared < len(rows[still[0]].Within) {
			p := rows[still[0]].Within[shared]
			if slices.ContainsFunc(still, func(i int) bool {
				return shared >= len(rows[i].Within) || rows[i].Within[shared] != p
			}) {
				break
			}
			shared++
		}
		whole := map[int]string{}
		wholeSeen := map[string]int{}
		for _, i := range still {
			w := rows[i]
			var where []string
			if shared < len(w.Within) {
				where = append(where, w.Within[shared])
				if last := len(w.Within) - 1; last > shared+1 {
					where = append(where, "…", w.Within[last])
				} else if last == shared+1 {
					where = append(where, w.Within[last])
				}
			}
			under := ""
			if w.Under != "" && w.Under != w.Text {
				under = "under " + strconv.Quote(w.Under)
			}
			switch {
			case len(where) > 0 && under != "":
				whole[i] = kindOf(w) + ", in " + strings.Join(where, " › ") + " › " + under
			case len(where) > 0:
				whole[i] = kindOf(w) + ", in " + strings.Join(where, " › ")
			case under != "":
				whole[i] = kindOf(w) + ", " + under
			}
			wholeSeen[whole[i]]++
		}
		// Rows alike in all of where they sit too are told apart only by
		// their numbers on the picture, so Which says nothing for them.
		for _, i := range still {
			out[i] = ""
			if w := whole[i]; w != "" && wholeSeen[w] == 1 {
				out[i] = w
			}
		}
	}
	return out
}

// changeOf says what changed in a word since the screen before: its words,
// how it is shown, its state, its kind, what it does and where it sits.
func changeOf(was, now Word) string {
	var out []string
	if was.Text != now.Text {
		out = append(out, "was "+strconv.Quote(was.Text))
	}
	if shownCell(was) != shownCell(now) {
		out = append(out, "was "+shownCell(was))
	}
	for _, st := range was.State {
		if !slices.Contains(now.State, st) {
			out = append(out, "was "+st)
		}
	}
	for _, st := range now.State {
		if !slices.Contains(was.State, st) {
			out = append(out, "now "+st)
		}
	}
	if was.Kind != now.Kind || was.Component != now.Component || was.Symbol != now.Symbol {
		kind := was.Kind
		if was.Component != "" {
			kind += " (" + was.Component + ")"
		}
		if was.Symbol != "" {
			kind += ", symbol " + strconv.Quote(was.Symbol)
		}
		out = append(out, "was a "+kind)
	}
	if was.Does != now.Does {
		if was.Does == "" {
			out = append(out, "did nothing when pressed")
		} else {
			out = append(out, "did: "+was.Does)
		}
	}
	if m := moved(whereOf(was), whereOf(now)); m != "" {
		out = append(out, m)
	}
	if len(out) == 0 {
		return "changed"
	}
	return strings.Join(out, "; ")
}

// shownCell is how a word is shown, after which of its thing's texts it is
// when it is not the name.
func shownCell(w Word) string {
	switch {
	case w.Part == "" || w.Part == "hover":
		return w.Shown
	case w.Shown == "":
		return w.Part
	}
	return w.Part + ", " + w.Shown
}

// cell makes text safe for one cell of a Markdown table.
func cell(s string) string {
	s = strings.ReplaceAll(s, "|", `\|`)
	return strings.Join(strings.Fields(s), " ")
}

// The marks WriteWords draws: an outline of markLine pixels just outside
// each thing with words, and its numbers on a tag beside it, markPadX pixels
// left and right of the digits and markPad above and below. The colour is
// one no theme uses, so a mark is never taken for part of the screen.
const (
	markLine = 2
	markPad  = 2
	markPadX = 1
)

// markNear is how near, in pixels, a tag may come to another thing's words
// before it reads as that thing's number, and markBeside how near to the
// left or right end of another thing's box at the same height.
const (
	markNear   = 4
	markBeside = 4
)

var (
	markColour = color.NRGBA{R: 0xd4, G: 0x00, B: 0xc8, A: 0xff}
	markText   = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
)

// markBox is one thing marked on the picture, in the picture's pixels.
type markBox struct {
	// box is where the thing is, and r its outline: the box with markLine
	// round it, within the picture.
	box, r image.Rectangle
	// nums are the numbers of its words, nodes their screen-reader nodes and
	// ups the nodes those sit in, which tell what holds what where the boxes
	// do not nest.
	nums       []string
	nodes, ups []accessibility.NodeID
	// shows is where it shows itself, which another thing's tag keeps off:
	// its own lines of text with markNear round them, or its whole box when
	// it holds no text and nothing else marked, as a symbol button or a
	// state's dot.
	shows []image.Rectangle
}

// markWords is a copy of a window's picture with each thing that has words
// outlined, and its words' numbers on a tag placed by placeTag, kept off the
// lines of text the window draws (texts) and the other things marked.
func markWords(pic image.Image, words []Word, texts []geom.Rect, scale float32) *image.NRGBA {
	out := image.NewNRGBA(pic.Bounds())
	draw.Draw(out, out.Bounds(), pic, pic.Bounds().Min, draw.Src)
	var marks []*markBox
	byPlace := map[image.Rectangle]*markBox{}
	for _, w := range words {
		if w.Kind == role.Window.String() {
			continue // the window's title: an outline round the whole picture marks nothing
		}
		box := image.Rect(int(w.Bounds.X*scale), int(w.Bounds.Y*scale),
			int((w.Bounds.X+w.Bounds.Width)*scale), int((w.Bounds.Y+w.Bounds.Height)*scale)).Add(pic.Bounds().Min)
		r := box.Inset(-markLine).Intersect(out.Bounds())
		if r.Empty() {
			continue
		}
		m := byPlace[r]
		if m == nil {
			m = &markBox{box: box.Intersect(out.Bounds()), r: r}
			byPlace[r] = m
			marks = append(marks, m)
		}
		m.nums = append(m.nums, strconv.Itoa(w.N))
		if w.node != 0 {
			m.nodes = append(m.nodes, w.node)
		}
		for _, p := range w.within {
			m.ups = append(m.ups, p.node)
		}
	}
	var lettering []image.Rectangle
	for _, t := range texts {
		lettering = append(lettering, image.Rect(int(t.X*scale), int(t.Y*scale),
			int((t.X+t.Width)*scale), int((t.Y+t.Height)*scale)).Add(pic.Bounds().Min))
	}
	showsOf(marks, lettering)
	ink := image.NewUniform(markColour)
	for _, m := range marks {
		r := m.r
		for _, edge := range []image.Rectangle{
			image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+markLine),
			image.Rect(r.Min.X, r.Max.Y-markLine, r.Max.X, r.Max.Y),
			image.Rect(r.Min.X, r.Min.Y, r.Min.X+markLine, r.Max.Y),
			image.Rect(r.Max.X-markLine, r.Min.Y, r.Max.X, r.Max.Y),
		} {
			draw.Draw(out, edge.Intersect(out.Bounds()), ink, image.Point{}, draw.Src)
		}
	}
	tags, ties := placeTags(marks, out.Bounds(), lettering)
	for i, m := range marks {
		if ties[i] {
			drawTie(out, tags[i], m.r, ink)
		}
	}
	face := basicfont.Face7x13
	for i, m := range marks {
		tag := tags[i]
		draw.Draw(out, tag.Intersect(out.Bounds()), ink, image.Point{}, draw.Src)
		d := font.Drawer{Dst: out, Src: image.NewUniform(markText), Face: face,
			Dot: fixed.P(tag.Min.X+markPadX, tag.Min.Y+markPad+face.Metrics().Ascent.Ceil())}
		d.DrawString(strings.Join(m.nums, ","))
	}
	return out
}

// placeTags places each mark's tag in turn, sized for its numbers, as
// placeTag says, and says which must be tied to their outlines by a line.
func placeTags(marks []*markBox, bounds image.Rectangle, lettering []image.Rectangle) (tags []image.Rectangle, ties []bool) {
	face := basicfont.Face7x13
	for _, m := range marks {
		label := strings.Join(m.nums, ",")
		size := image.Pt(font.MeasureString(face, label).Ceil()+2*markPadX, face.Metrics().Height.Ceil()+2*markPad)
		tag, tie := placeTag(m, marks, size, bounds, tags, lettering)
		tags, ties = append(tags, tag), append(ties, tie)
	}
	return tags, ties
}

// showsOf finds where each thing marked shows itself: each line of text is
// the own of the smallest thing whose outline holds it, and a thing with no
// text and nothing else marked inside it shows its whole box.
func showsOf(marks []*markBox, lettering []image.Rectangle) {
	for _, l := range lettering {
		var owner *markBox
		for _, m := range marks {
			if l.In(m.r) && (owner == nil || area(m.box) < area(owner.box)) {
				owner = m
			}
		}
		if owner != nil {
			owner.shows = append(owner.shows, l.Inset(-markNear))
		}
	}
	for _, m := range marks {
		if len(m.shows) > 0 {
			continue
		}
		holds := false
		for _, o := range marks {
			if o != m && m.holds(o) {
				holds = true
				break
			}
		}
		if !holds {
			m.shows = []image.Rectangle{m.box}
		}
	}
}

// holds reports whether another thing marked is inside this one: in its box,
// or in its node in the screen reader's tree.
func (m *markBox) holds(o *markBox) bool {
	if o.box.In(m.box) && o.box != m.box {
		return true
	}
	for _, n := range m.nodes {
		if slices.Contains(o.ups, n) {
			return true
		}
	}
	return false
}

// area is how many pixels a rectangle covers.
func area(r image.Rectangle) int { return r.Dx() * r.Dy() }

// placeTag is where a mark's tag of a size goes, and whether a line must tie
// it to its outline. A place reads as the mark's own when it touches the
// mark's outline, stays in the picture, and covers no tag already placed,
// no line of text the window draws (lettering) and nothing that reads as
// another thing's: another thing's text or, where it has none, its symbol
// (markBox.shows), a thing inside the mark, or the left or right end of
// another thing's box at the same height, as the row above or beside. The
// tag goes at the first such place of these: beside the outline, at its
// usual places around it, off every other thing's box; inside the outline
// over its empty space, from the right end, as at the end of a list row;
// along the outline's sides, nearest its top left, off every other thing's
// box; and beside the outline or along its sides on another thing's box.
// Failing those, it goes at the nearest such place within tagReach of the
// outline, tied to it by a line that crosses as little as can be; then at
// the nearest place there covering no tag and no text, tied the same way;
// and last where it covers no tag and the least text.
func placeTag(m *markBox, marks []*markBox, size image.Point, bounds image.Rectangle, placed,
	lettering []image.Rectangle) (tag image.Rectangle, tie bool) {
	r := m.r
	at := func(x, y int) image.Rectangle {
		return image.Rectangle{Min: image.Pt(x, y), Max: image.Pt(x+size.X, y+size.Y)}
	}
	covered := func(c image.Rectangle) int {
		n := 0
		for _, l := range lettering {
			n += area(c.Intersect(l))
		}
		return n
	}
	free := func(c image.Rectangle) bool {
		return c.In(bounds) && !slices.ContainsFunc(placed, c.Inset(-tagApart).Overlaps) && covered(c) == 0
	}
	// apart says whether a place keeps off the boxes of all the things
	// that neither hold the mark nor are inside it, rather than only off
	// their rows.
	fits := func(c image.Rectangle, apart bool) bool {
		if !free(c) {
			return false
		}
		for _, o := range marks {
			if o == m {
				continue
			}
			if slices.ContainsFunc(o.shows, c.Overlaps) {
				return false
			}
			switch {
			case o.holds(m) || m.box.In(o.box): // the tag may sit anywhere in what holds the mark
			case m.holds(o):
				if c.Overlaps(o.box) || besideRow(c, o.box) {
					return false
				}
			case apart && c.Overlaps(o.box) || besideRow(c, o.box):
				return false
			}
		}
		return true
	}
	own := func(c image.Rectangle) bool { return fits(c, false) }
	apart := func(c image.Rectangle) bool { return fits(c, true) }
	usual := []image.Rectangle{
		at(r.Min.X-size.X, r.Min.Y),        // left, at the top
		at(r.Min.X-size.X, r.Min.Y-size.Y), // above, to the left
		at(r.Min.X, r.Min.Y-size.Y),        // above
		at(r.Max.X-size.X, r.Min.Y-size.Y), // above, at the right
		at(r.Max.X, r.Min.Y),               // right
		at(r.Min.X, r.Max.Y),               // below
		at(r.Min.X-size.X, r.Max.Y-size.Y), // left, at the bottom
	}
	for _, c := range usual {
		if apart(c) {
			return c, false
		}
	}
	// Inside, from the right end, at the top and then at the bottom; where
	// the tag is a little wider than the outline, at its left end, mostly
	// inside it.
	for _, y := range []int{r.Min.Y, r.Max.Y - size.Y} {
		for x := r.Max.X - size.X; ; x -= insideStep {
			x = max(x, r.Min.X)
			if c := at(x, y); area(c.Intersect(r))*4 >= area(c)*3 && own(c) {
				return c, false
			}
			if x == r.Min.X {
				break
			}
		}
	}
	// Along the outline's sides, nearest its top left first.
	var sides []image.Rectangle
	for x := r.Min.X - size.X; x <= r.Max.X; x += tagStep {
		sides = append(sides, at(x, r.Min.Y-size.Y), at(x, r.Max.Y))
	}
	for y := r.Min.Y - size.Y; y <= r.Max.Y; y += tagStep {
		sides = append(sides, at(r.Min.X-size.X, y), at(r.Max.X, y))
	}
	fromCorner := func(c image.Rectangle) int {
		dx, dy := c.Min.X-r.Min.X, c.Min.Y-r.Min.Y
		return dx*dx + dy*dy
	}
	slices.SortStableFunc(sides, func(a, b image.Rectangle) int { return fromCorner(a) - fromCorner(b) })
	for _, c := range sides {
		if apart(c) {
			return c, false
		}
	}
	// Beside the outline on another thing's box, though not at its height
	// nor on its words, as under a menu's title over the top of a heading.
	for _, c := range slices.Concat(usual, sides) {
		if own(c) {
			return c, false
		}
	}
	// Further out, nearest the outline first.
	var around []image.Rectangle
	for y := r.Min.Y - size.Y - tagReach; y <= r.Max.Y+tagReach; y += tagStep {
		for x := r.Min.X - size.X - tagReach; x <= r.Max.X+tagReach; x += tagStep {
			if c := at(x, y); !c.Overlaps(r) {
				around = append(around, c)
			}
		}
	}
	slices.SortStableFunc(around, func(a, b image.Rectangle) int {
		if d := gap(a, r) - gap(b, r); d != 0 {
			return d
		}
		return fromCorner(a) - fromCorner(b)
	})
	// A line to the outline that crosses no text, no tag and no other
	// thing's words or symbol is better than one that does, and one that
	// crosses fewer of them better than one that crosses more.
	crossed := func(c image.Rectangle) int {
		n := 0
		if gap(c, r) == 0 {
			return 0
		}
		for _, p := range tieDots(c, r) {
			if slices.ContainsFunc(lettering, p.Overlaps) || slices.ContainsFunc(placed, p.Overlaps) {
				n++
				continue
			}
			for _, o := range marks {
				if o != m && slices.ContainsFunc(o.shows, p.Overlaps) {
					n++
					break
				}
			}
		}
		return n
	}
	for _, ok := range []func(image.Rectangle) bool{own, free} {
		best, fewest := -1, 0
		for i, c := range around {
			if !ok(c) {
				continue
			}
			if n := crossed(c); best < 0 || n < fewest {
				best, fewest = i, n
				if n == 0 {
					break
				}
			}
		}
		if best >= 0 {
			return around[best], gap(around[best], r) > 0
		}
	}
	best, bestCover := -1, 0
	for i, c := range usual {
		if !c.In(bounds) || slices.ContainsFunc(placed, c.Overlaps) {
			continue
		}
		if cover := covered(c); best < 0 || cover < bestCover {
			best, bestCover = i, cover
		}
	}
	if best >= 0 {
		return usual[best], false
	}
	if usual[0].In(bounds) {
		return usual[0], false
	}
	return at(r.Min.X, r.Min.Y), false
}

// besideRow reports whether a tag sits at the height of a thing's box, half
// of it or more within the box's height, and on the box or within markBeside
// of its left or right end, where it reads as that thing's, as a number at
// the start of a list's row does.
func besideRow(c, box image.Rectangle) bool {
	tall := min(c.Max.Y, box.Max.Y) - max(c.Min.Y, box.Min.Y)
	return tall*2 >= min(c.Dy(), box.Dy()) &&
		c.Overlaps(image.Rect(box.Min.X-markBeside, box.Min.Y, box.Max.X+markBeside, box.Max.Y))
}

// gap is the distance, in pixels, between two rectangles, 0 where they
// touch or overlap.
func gap(a, b image.Rectangle) int {
	dx := max(b.Min.X-a.Max.X, a.Min.X-b.Max.X, 0)
	dy := max(b.Min.Y-a.Max.Y, a.Min.Y-b.Max.Y, 0)
	return max(dx, dy)
}

// drawTie draws a line of markLine pixels from a tag to the nearest point of
// its outline, so a tag placed away from its outline is read as its.
func drawTie(out *image.NRGBA, tag, r image.Rectangle, ink image.Image) {
	for _, dot := range tieDots(tag, r) {
		draw.Draw(out, dot.Intersect(out.Bounds()), ink, image.Point{}, draw.Src)
	}
}

// tieDots are the squares a line from a tag to the nearest point of its
// outline is drawn with, the line's ends left out.
func tieDots(tag, r image.Rectangle) []image.Rectangle {
	near := func(lo, hi, rlo, rhi int) (int, int) {
		switch {
		case hi <= rlo:
			return hi - 1, rlo
		case lo >= rhi:
			return lo, rhi - 1
		}
		mid := (max(lo, rlo) + min(hi, rhi)) / 2
		return mid, mid
	}
	x0, x1 := near(tag.Min.X, tag.Max.X, r.Min.X, r.Max.X)
	y0, y1 := near(tag.Min.Y, tag.Max.Y, r.Min.Y, r.Max.Y)
	steps := max(abs(x1-x0), abs(y1-y0), 1)
	var out []image.Rectangle
	for i := 1; i < steps; i++ {
		x := x0 + (x1-x0)*i/steps - markLine/2
		y := y0 + (y1-y0)*i/steps - markLine/2
		out = append(out, image.Rect(x, y, x+markLine, y+markLine))
	}
	return out
}

// abs is the size of a number without its sign.
func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// tagReach is how far from its outline, in pixels, a tag is put when no
// place beside it is free, and tagStep the steps it is looked for in;
// insideStep is the steps it is looked for in inside the outline, finer
// since a box's empty end is often only a little wider than the tag; and
// tagApart is the room kept between two tags, so that two numbers side by
// side are not read as one tag's.
const (
	tagReach   = 48
	tagStep    = 4
	insideStep = 2
	tagApart   = 2
)
