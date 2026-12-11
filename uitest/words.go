package uitest

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strconv"
	"strings"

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
	// Part says which of its thing's texts it is: "" for its name,
	// "tooltip" for the description a tooltip or an explanation gives,
	// "placeholder", or "value".
	Part string
	// Kind is what a screen reader calls the thing the text belongs to:
	// Button, Heading, Label, Menu Item, Cell and so on.
	Kind string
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
}

// Words lists every piece of text the window shows now, in the order a
// screen reader reads it, each with its context. Text a person typed into a
// field is left out, since it is theirs rather than the app's. The words are
// read from what a screen reader is told, so text drawn without telling it,
// or folded into another node's name, is not listed: that is a fault of its
// own, which CheckNamed and the reviewer's look at the picture find. A word a
// group repeats from what is inside it is listed once, where it is drawn, as
// is a control's name taken from the label beside it, whose kind, state and
// action then join the label's.
func (s *Session) Words() []Word {
	s.t.Helper()
	tree := s.Tree()
	if tree == nil {
		s.t.Fatal("uitest: the window has no screen-reader tree to read its words from")
		return nil
	}
	does, component := s.panelFacts()
	var out []Word
	var within []*accessibility.Node
	var parents []accessibility.NodeID // the parent of each word's node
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
			// A control named by the label beside it, as a setting's check
			// box is, repeats the label's words: they are one word on the
			// screen, so the control's kind, state and action join the
			// label's.
			if j := slices.IndexFunc(out, func(w Word) bool {
				return part == "" && w.Part == "" && w.Text == text && parents[w.N-1] == n.Parent
			}); j >= 0 {
				w := &out[j]
				w.Kind += ", " + n.Role.String()
				for _, st := range stateOf(n) {
					if !slices.Contains(w.State, st) {
						w.State = append(w.State, st)
					}
				}
				if w.Does == "" {
					w.Does = does[id]
				}
				w.Bounds = w.Bounds.Union(n.Bounds)
				return
			}
			parents = append(parents, n.Parent)
			out = append(out, Word{
				N:      len(out) + 1,
				Text:   text,
				Part:   part,
				Kind:   n.Role.String(),
				Within: places(tree, component, within, text),
				Under:  under,
				State:  stateOf(n),
				Does:   does[id],
				Bounds: n.Bounds,
			})
		}
		if !labelledByItsOwnName(tree, n) && !groupNamedByContent(tree, n) {
			add(n.Name, "")
		}
		if n.Description != n.Name {
			add(n.Description, "tooltip")
		}
		add(n.Placeholder, "placeholder")
		if n.Value != n.Name && !typedIn(n) {
			add(n.Value, "value")
		}
		if n.Role == role.Heading && strings.TrimSpace(n.Name) != "" {
			under = strings.TrimSpace(n.Name)
		}
		within = append(within, n)
		for _, c := range n.Children {
			walk(c)
		}
		within = within[:len(within)-1]
	}
	walk(tree.Root)
	return out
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
// label and a notice by its title and sentence, so the words are listed
// once, where they are drawn.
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
		if name := strings.TrimSpace(c.Name); name != "" {
			rest = strings.Replace(rest, name, "", 1)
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

// panelFacts reads what the window's panels say that a screen reader is not
// told: for each node whose panel does something when pressed, what it
// does, and for each node whose panel is a component, the component's type,
// such as Notice or SettingRow.
func (s *Session) panelFacts() (does, component map[accessibility.NodeID]string) {
	type fact struct {
		panel           *unison.Panel
		does, component string
	}
	var found []fact
	root := moduleRoot()
	s.Do(func() {
		var walk func(p *unison.Panel)
		walk = func(p *unison.Panel) {
			if p.Hidden {
				return
			}
			f := fact{panel: p, does: whatItDoes(s.UI, p.Self, root), component: componentOf(p.Self)}
			if f.does != "" || f.component != "" {
				found = append(found, f)
			}
			for _, c := range p.Children() {
				walk(c)
			}
		}
		walk(s.Window.Content())
	})
	does = map[accessibility.NodeID]string{}
	component = map[accessibility.NodeID]string{}
	for _, f := range found {
		n := s.Node(f.panel)
		if n == nil {
			continue
		}
		if f.does != "" {
			does[n.ID] = f.does
		}
		if f.component != "" {
			component[n.ID] = f.component
		}
	}
	return does, component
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
// them by. It is "" for a panel with neither.
func whatItDoes(ui *kvitui.UI, self any, root string) string {
	v := reflect.ValueOf(self)
	if v.Kind() != reflect.Pointer || v.IsNil() || v.Elem().Kind() != reflect.Struct {
		return ""
	}
	v = v.Elem()
	if f := v.FieldByName("Command"); f.IsValid() && f.CanInterface() {
		if c, ok := f.Interface().(*kvitui.Command); ok && c != nil {
			d := "runs the command " + strconv.Quote(c.Label(ui))
			if c.Run != nil {
				d += ", " + handlerPlace(reflect.ValueOf(c.Run), root)
			}
			return d
		}
	}
	for _, name := range []string{"OnClick", "OnActivate", "OnPress"} {
		if f := v.FieldByName(name); f.IsValid() && f.Kind() == reflect.Func && !f.IsNil() {
			return "runs " + handlerPlace(f, root)
		}
	}
	return ""
}

// handlerPlace is where a function is in the source, from the module's root
// where it is in the module, and its name.
func handlerPlace(fn reflect.Value, root string) string {
	pc := fn.Pointer()
	f := runtime.FuncForPC(pc)
	if f == nil {
		return "a handler"
	}
	name := f.Name()
	// A handler in kvit-ui's own package is a component's, which calls what
	// the app gave the component; this cannot follow it there.
	own := strings.HasPrefix(name, kvituiPackage+".")
	if i := strings.LastIndex(name, "/"); i >= 0 {
		name = name[i+1:]
	}
	name = strings.TrimSuffix(name, "-fm")
	file, line := f.FileLine(pc)
	if file == "" || strings.HasPrefix(file, "<") {
		return name
	}
	if root != "" {
		if rel, err := filepath.Rel(root, file); err == nil && !strings.HasPrefix(rel, "..") {
			file = rel
		}
	}
	place := fmt.Sprintf("%s:%d (%s)", filepath.ToSlash(file), line, name)
	if own {
		return "kvit-ui's own handler, " + place + ", which calls what the app gave the component"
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
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		up := filepath.Dir(dir)
		if up == dir {
			return ""
		}
		dir = up
	}
}

// WriteWords writes the window's words for a reviewer: dir/name.png is the
// window's picture with each thing that has words outlined and numbered, and
// dir/name.md lists the words by those numbers, each with its kind, where it
// sits, its state and what it does. It fails the test when it cannot write
// them, and when the window is drawn below full size (see Capture).
func (s *Session) WriteWords(dir, name string) {
	s.t.Helper()
	words := s.Words()
	pic := s.Capture()
	if pic == nil {
		s.t.Fatal("uitest: there is no picture of the window to mark its words on")
		return
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		s.t.Fatal(err)
		return
	}
	marked := markWords(pic, words, s.Screen.Scale())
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
	if err = os.WriteFile(filepath.Join(dir, name+".md"), []byte(WordsTable(name, words)), 0o644); err != nil {
		s.t.Fatal(err)
	}
}

// WordsTable is the words of one screen as a Markdown table, numbered as
// WriteWords marks them on the screen's picture, name.png.
func WordsTable(name string, words []Word) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Words on %s\n\n", name)
	fmt.Fprintf(&b, "Every piece of text the screen shows, in the order a screen reader reads it. ")
	fmt.Fprintf(&b, "Each number is outlined in `%s.png`. Judge each word on its screen, with its kind, ", name)
	fmt.Fprintf(&b, "where it sits, its state and what it does, against the kvit-ui skill's `wording.md`.\n\n")
	b.WriteString("| # | Text | Part | Kind | Where | State | Does |\n|---|---|---|---|---|---|---|\n")
	for _, w := range words {
		where := strings.Join(w.Within, " › ")
		if w.Under != "" && w.Under != w.Text {
			if where != "" {
				where += " › "
			}
			where += "under " + strconv.Quote(w.Under)
		}
		fmt.Fprintf(&b, "| %d | %s | %s | %s | %s | %s | %s |\n", w.N, cell(w.Text), w.Part, w.Kind,
			cell(where), strings.Join(w.State, ", "), cell(w.Does))
	}
	return b.String()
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
// outlined, and its words' numbers on a tag at its top left.
func markWords(pic image.Image, words []Word, scale float32) *image.NRGBA {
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
	for _, m := range marks {
		label := strings.Join(m.nums, ",")
		width := font.MeasureString(face, label).Ceil()
		height := face.Metrics().Height.Ceil()
		// The tag goes to the left of the outline, where it covers no
		// letter of the words, and inside it where the window's edge
		// leaves no room.
		tagWidth := width + 2*markPad
		x := m.r.Min.X - tagWidth
		if x < out.Bounds().Min.X {
			x = m.r.Min.X
		}
		tag := image.Rect(x, m.r.Min.Y, x+tagWidth, m.r.Min.Y+height+2*markPad)
		draw.Draw(out, tag.Intersect(out.Bounds()), ink, image.Point{}, draw.Src)
		d := font.Drawer{Dst: out, Src: image.NewUniform(markText), Face: face,
			Dot: fixed.P(tag.Min.X+markPad, tag.Min.Y+markPad+face.Metrics().Ascent.Ceil())}
		d.DrawString(label)
	}
	return out
}
