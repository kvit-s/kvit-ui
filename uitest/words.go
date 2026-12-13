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

	kvitui "github.com/kvit-s/kvit-ui"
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
			out = append(out, Word{
				N:         len(out) + 1,
				Text:      text,
				Part:      part,
				Kind:      n.Role.String(),
				Component: facts.component[id],
				Symbol:    facts.symbol[id],
				Within:    places(tree, facts.component, within, text),
				Under:     under,
				State:     stateOf(n),
				Does:      facts.does[id],
				Bounds:    n.Bounds,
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
				under = strings.TrimSpace(n.Name)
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
		before := under
		within = append(within, n)
		for _, c := range n.Children {
			walk(c)
		}
		within = within[:len(within)-1]
		if endsHeadings(n, facts.component[id]) {
			under = before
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
// is a name made of the word itself or of the group's own content.
func places(tree *accessibility.Tree, component map[accessibility.NodeID]string, nodes []*accessibility.Node, word string) []string {
	var out []string
	for _, n := range nodes {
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
			out = append(out, kind+" "+strconv.Quote(shorten(name)))
		case name != "":
			out = append(out, n.Role.String()+" "+strconv.Quote(shorten(name)))
		case kind != "" && n.Role == role.Group:
			out = append(out, kind)
		}
	}
	return out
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
const kvituiPackage = "github.com/kvit-s/kvit-ui"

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
		writeWordRows(&b, words, nil)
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
	for pass := range 3 {
		for i, w := range words {
			if match[i] >= 0 {
				continue
			}
			for _, j := range had[wordKey(w)] {
				if taken[j] || pass == 0 && (w.node == 0 || before[j].node != w.node) ||
					pass == 1 && whereOf(before[j]) != whereOf(w) {
					continue
				}
				match[i], taken[j] = j, true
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
				same := func(o Word) bool {
					return o.Part == w.Part && o.Kind == w.Kind && o.Component == w.Component && whereOf(o) == whereOf(w)
				}
				var now, was []int
				for k, o := range words {
					if match[k] < 0 && changedFrom[k] < 0 && same(o) {
						now = append(now, k)
					}
				}
				for j, o := range before {
					if !taken[j] && same(o) {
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
					pass == 1 && o.Kind == w.Kind && o.Component == w.Component && whereOf(o) == whereOf(w) {
					changedFrom[i], taken[j] = j, true
					break
				}
			}
		}
	}
	var changed, same []Word
	var changes, movedFrom []string
	for i, w := range words {
		if match[i] < 0 {
			changed = append(changed, w)
			if changedFrom[i] >= 0 {
				changes = append(changes, changeOf(before[changedFrom[i]], w))
			} else {
				changes = append(changes, "new")
			}
			continue
		}
		same = append(same, w)
		movedFrom = append(movedFrom, moved(whereOf(before[match[i]]), whereOf(w)))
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
	writeWordRows(&b, changed, changes)
	fmt.Fprintf(&b, "\n## As on %s\n\n| # | Text | Shown | Moved |\n|---|---|---|---|\n", beforeName)
	for i, w := range same {
		fmt.Fprintf(&b, "| %d | %s | %s | %s |\n", w.N, cell(w.Text), shownCell(w), cell(movedFrom[i]))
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
// changed in each since the screen before where changes is not nil.
func writeWordRows(b *strings.Builder, words []Word, changes []string) {
	if changes == nil {
		b.WriteString("| # | Text | Shown | Kind | Where | State | Does | Set at |\n|---|---|---|---|---|---|---|---|\n")
	} else {
		b.WriteString("| # | Text | Shown | Kind | Where | State | Does | Set at | Change |\n|---|---|---|---|---|---|---|---|---|\n")
	}
	for i, w := range words {
		kind := w.Kind
		if w.Component != "" && w.Component != strings.ReplaceAll(w.Kind, " ", "") {
			kind += " (" + w.Component + ")"
		}
		if w.Symbol != "" {
			kind += ", symbol " + strconv.Quote(w.Symbol)
		}
		fmt.Fprintf(b, "| %d | %s | %s | %s | %s | %s | %s | %s |", w.N, cell(w.Text), shownCell(w), cell(kind),
			cell(whereOf(w)), strings.Join(w.State, ", "), cell(w.Does), cell(w.SetAt))
		if changes != nil {
			fmt.Fprintf(b, " %s |", cell(changes[i]))
		}
		b.WriteString("\n")
	}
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
// each thing with words, and its numbers on a tag beside its top left,
// markPad pixels round the digits. The colour is one no theme uses, so a mark is never
// taken for part of the screen.
const (
	markLine = 2
	markPad  = 2
)

var (
	markColour = color.NRGBA{R: 0xd4, G: 0x00, B: 0xc8, A: 0xff}
	markText   = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
)

// markWords is a copy of a window's picture with each thing that has words
// outlined, and its words' numbers on a tag beside it, kept off the lines of
// text the window draws (texts) where there is room.
func markWords(pic image.Image, words []Word, texts []geom.Rect, scale float32) *image.NRGBA {
	out := image.NewNRGBA(pic.Bounds())
	draw.Draw(out, out.Bounds(), pic, pic.Bounds().Min, draw.Src)
	type mark struct {
		r    image.Rectangle
		nums []string
	}
	var marks []*mark
	byPlace := map[image.Rectangle]*mark{}
	for _, w := range words {
		if w.Kind == role.Window.String() {
			continue // the window's title: an outline round the whole picture marks nothing
		}
		r := image.Rect(int(w.Bounds.X*scale), int(w.Bounds.Y*scale),
			int((w.Bounds.X+w.Bounds.Width)*scale), int((w.Bounds.Y+w.Bounds.Height)*scale)).
			Add(pic.Bounds().Min).Inset(-markLine).Intersect(out.Bounds())
		if r.Empty() {
			continue
		}
		m := byPlace[r]
		if m == nil {
			m = &mark{r: r}
			byPlace[r] = m
			marks = append(marks, m)
		}
		m.nums = append(m.nums, strconv.Itoa(w.N))
	}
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
	face := basicfont.Face7x13
	var placed []image.Rectangle
	var lettering []image.Rectangle
	for _, t := range texts {
		lettering = append(lettering, image.Rect(int(t.X*scale), int(t.Y*scale),
			int((t.X+t.Width)*scale), int((t.Y+t.Height)*scale)).Add(pic.Bounds().Min))
	}
	for _, m := range marks {
		label := strings.Join(m.nums, ",")
		size := image.Pt(font.MeasureString(face, label).Ceil()+2*markPad, face.Metrics().Height.Ceil()+2*markPad)
		tag := placeTag(m.r, size, out.Bounds(), placed, lettering)
		placed = append(placed, tag)
		draw.Draw(out, tag.Intersect(out.Bounds()), ink, image.Point{}, draw.Src)
		d := font.Drawer{Dst: out, Src: image.NewUniform(markText), Face: face,
			Dot: fixed.P(tag.Min.X+markPad, tag.Min.Y+markPad+face.Metrics().Ascent.Ceil())}
		d.DrawString(label)
	}
	return out
}

// placeTag is where a mark's tag of a size goes: beside its outline, at the
// first of its usual places around it that stays in the picture and covers
// no tag already placed and no line of text the window draws (lettering);
// failing that, at the free place nearest the outline's top left within
// tagReach of it; and failing that, where it covers no tag and the least
// text, or to the left of the outline, or inside it where the picture's edge
// leaves no room.
func placeTag(r image.Rectangle, size image.Point, bounds image.Rectangle, placed, lettering []image.Rectangle) image.Rectangle {
	at := func(x, y int) image.Rectangle {
		return image.Rectangle{Min: image.Pt(x, y), Max: image.Pt(x+size.X, y+size.Y)}
	}
	usual := []image.Rectangle{
		at(r.Min.X-size.X, r.Min.Y),        // left, at the top
		at(r.Min.X-size.X, r.Min.Y-size.Y), // above, to the left
		at(r.Min.X, r.Min.Y-size.Y),        // above
		at(r.Max.X-size.X, r.Min.Y-size.Y), // above, at the right
		at(r.Max.X, r.Min.Y),               // right
		at(r.Min.X, r.Max.Y),               // below
		at(r.Min.X-size.X, r.Max.Y-size.Y), // left, at the bottom
		at(r.Min.X, r.Min.Y),               // inside, at the top left
	}
	covered := func(c image.Rectangle) int {
		area := 0
		for _, l := range lettering {
			if o := c.Intersect(l); !o.Empty() {
				area += o.Dx() * o.Dy()
			}
		}
		return area
	}
	free := func(c image.Rectangle) bool { return c.In(bounds) && !slices.ContainsFunc(placed, c.Overlaps) }
	for _, c := range usual {
		if free(c) && covered(c) == 0 {
			return c
		}
	}
	// Further out, nearest the outline's top left first.
	var around []image.Rectangle
	for y := r.Min.Y - size.Y - tagReach; y <= r.Max.Y+tagReach; y += tagStep {
		for x := r.Min.X - size.X - tagReach; x <= r.Max.X+tagReach; x += tagStep {
			c := at(x, y)
			if c.Overlaps(r.Inset(markLine)) {
				continue
			}
			around = append(around, c)
		}
	}
	distance := func(c image.Rectangle) int {
		dx := max(r.Min.X-c.Max.X, c.Min.X-r.Min.X, 0)
		dy := max(r.Min.Y-c.Max.Y, c.Min.Y-r.Min.Y, 0)
		return dx*dx + dy*dy
	}
	slices.SortStableFunc(around, func(a, b image.Rectangle) int { return distance(a) - distance(b) })
	for _, c := range around {
		if free(c) && covered(c) == 0 {
			return c
		}
	}
	best, bestCover := -1, 0
	for i, c := range usual {
		if !free(c) {
			continue
		}
		if cover := covered(c); best < 0 || cover < bestCover {
			best, bestCover = i, cover
		}
	}
	if best >= 0 {
		return usual[best]
	}
	if usual[0].In(bounds) {
		return usual[0]
	}
	return usual[len(usual)-1]
}

// tagReach is how far from its outline, in pixels, a tag is put when no
// place beside it is free, and tagStep the steps it is looked for in.
const (
	tagReach = 48
	tagStep  = 4
)
