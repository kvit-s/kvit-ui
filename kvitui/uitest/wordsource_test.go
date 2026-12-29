package uitest

import (
	"image"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/accessibility"
)

// "Set at" finds where an app writes a word: case and all, with what a
// kvit-ui component adds taken off, through + as well as format strings,
// nearest the word's component first, never in a file the app says holds no
// screen's words, and not at all for a digit or a monogram.
func TestSetAtFindsWhereTheAppWritesAWord(t *testing.T) {
	root := t.TempDir()
	write := func(name, body string) {
		t.Helper()
		file := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module example.com/app\n")
	write("ui/card/card.go", `package card

import "strconv"

var push = "Push and archive"

func turn(n int) string { return "Your message, turn " + strconv.Itoa(n) }

func running(title string) string { return title + " is running" }

var menu = "&File"

var commit = "Commit"

const ledger = "ledger"

var key = "1"

var monogram = "AT"
`)
	write("ui/mail/mail.go", `package mail

var push = "Push and archive"
`)
	write("cmd/shots.go", `package main

var push = "Push and archive"
`)
	old := SourceWithoutWords
	SourceWithoutWords = []string{"cmd/shots.go"}
	t.Cleanup(func() { SourceWithoutWords = old })
	t.Chdir(filepath.Join(root, "ui", "card")) // as the app's own test runs
	ix := indexFor(moduleRoot())
	near := placeNear{folders: []string{"ui/card"}, closest: []string{"ui/card"}}
	for _, c := range []struct{ word, want string }{
		{"Push and archive", "ui/card/card.go:5, ui/mail/mail.go:3"},
		{"Push and archive (Ctrl+Shift+P)", "ui/card/card.go:5, ui/mail/mail.go:3"},
		{"Your message, turn 3", "ui/card/card.go:7 (formatted)"},
		{"atlas is running", "ui/card/card.go:9 (formatted)"},
		{"File", "ui/card/card.go:11, kvit-ui/kvitui/menubaritems.go:"}, // kvit-ui's own menu title comes second
		{"Commit…", "ui/card/card.go:13"},
		{"Ledger", ""},
		{"1", ""},
		{"AT", ""},
	} {
		got := ix.setAt(c.word, near)
		if strings.HasSuffix(c.want, ":") && strings.HasPrefix(got, c.want) {
			continue
		}
		if got != c.want {
			t.Errorf("%q is set at %q, want %q", c.word, got, c.want)
		}
	}
	if got := ix.setAt("Push and archive", placeNear{folders: []string{"ui/mail"}, closest: []string{"ui/mail"}}); !strings.HasPrefix(got, "ui/mail/mail.go:3") {
		t.Errorf("for a word in the mail package, Push and archive is set at %q, with the card's place first", got)
	}
}

// writeModule writes a module's files under a new folder and makes it the
// test's folder, as an app's own test runs in its module, and gives the
// index of its literals.
func writeModule(t *testing.T, files map[string]string) *sourceIndex {
	t.Helper()
	root := t.TempDir()
	if files["go.mod"] == "" {
		files["go.mod"] = "module example.com/app\n"
	}
	for name, body := range files {
		file := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(root)
	return indexFor(moduleRoot())
}

// A folder that the module's go.mod ignores is no part of the app, so no word
// is said to be set there: one written with ./ from the module's root only, and
// one without at any depth, on a line of its own or in a block.
func TestSetAtLeavesOutTheFoldersGoModIgnores(t *testing.T) {
	const label = "package some\n\nvar label = \"Closing balance of the ledger\"\n"
	for _, c := range []struct{ name, mod, want string }{
		{"no ignore line", "",
			"drafts/old/a.go:3, private/a.go:3, ui/drafts/old/a.go:3, ui/ledger.go:3, ui/private/a.go:3"},
		{"from the root", "ignore ./private // not published\n",
			"drafts/old/a.go:3, ui/drafts/old/a.go:3, ui/ledger.go:3, ui/private/a.go:3"},
		{"at any depth", "ignore drafts/old\n",
			"private/a.go:3, ui/ledger.go:3, ui/private/a.go:3"},
		{"a block", "ignore (\n\t// not published\n\t./private\n\t\"drafts\"\n)\n\ngodebug default=go1.27\n",
			"ui/ledger.go:3, ui/private/a.go:3"},
	} {
		t.Run(c.name, func(t *testing.T) {
			ix := writeModule(t, map[string]string{
				"go.mod":                "module example.com/app\n\ngo 1.27\n\n" + c.mod,
				"ui/ledger.go":          label,
				"ui/private/a.go":       label,
				"ui/drafts/old/a.go":    label,
				"private/a.go":          label,
				"private/broken/b.go":   "package broken\n\nfunc oops( {\n",
				"drafts/old/a.go":       label,
				"private/notes/plan.md": "# Closing balance of the ledger\n",
			})
			var places []string
			for _, lit := range ix.exact["Closing balance of the ledger"] {
				places = append(places, lit.where)
			}
			slices.Sort(places)
			if got := strings.Join(places, ", "); got != c.want {
				t.Errorf("the index has it at %q, want %q", got, c.want)
			}
		})
	}
}

// "Set at" ranks first the file of the word's own component, then the files
// of the components it sits in and of their handlers, then the folders the
// app says build words, then the rest of the components' folders; a place
// far from all of them is marked as a guess.
func TestSetAtRanksTheFilesOfTheWordsComponentsFirst(t *testing.T) {
	ix := writeModule(t, map[string]string{
		"ui/shell/inbox.go":    "package shell\n\nfunc inboxMark(title string) string { return title + \" is running\" }\n",
		"ui/shell/rail.go":     "package shell\n\ntype railTile struct{}\n\nfunc railMark(title string) string { return title + \" is running\" }\n",
		"ui/shell/tree.go":     "package shell\n\nvar state = \"Expanded\"\n",
		"lib/heading.go":       "package lib\n\nvar description = \"Expanded\"\n",
		"views/ui/sections.go": "package ui\n\nvar agents = \"Agents\"\n",
		"ui/dialogs/ask.go":    "package dialogs\n\nvar agents = \"Agents\"\n",
	})
	if got := ix.typeFile("ui/shell", "railTile"); got != "ui/shell/rail.go" {
		t.Errorf("railTile is declared in %q", got)
	}
	rail := placeNear{folders: []string{"ui/shell"}, files: []string{"ui/shell/rail.go"}, closest: []string{"ui/shell"}}
	if got := ix.setAt("atlas is running", rail); got != "ui/shell/rail.go:5, ui/shell/inbox.go:3 (formatted)" {
		t.Errorf("the rail tile's mark is set at %q, not first in the file of the rail's tile", got)
	}
	heading := placeNear{own: "lib/heading.go", folders: []string{"ui/shell"}, closest: []string{"ui/shell"}, lib: "lib"}
	// kvit-ui's own literals are read too, so more places follow.
	if got := ix.setAt("Expanded", heading); !strings.HasPrefix(got, "lib/heading.go:3, ui/shell/tree.go:3") {
		t.Errorf("the words a heading writes itself are set at %q, not first in the heading's own file", got)
	}
	old := SourceBuildingWords
	t.Cleanup(func() { SourceBuildingWords = old })
	SourceBuildingWords = nil
	if got := ix.setAt("Agents", rail); got != "ui/dialogs/ask.go:3, views/ui/sections.go:3 (a guess)" {
		t.Errorf("with no folders that build words, Agents is set at %q", got)
	}
	SourceBuildingWords = []string{"views/ui"}
	if got := ix.setAt("Agents", rail); got != "views/ui/sections.go:3, ui/dialogs/ask.go:3" {
		t.Errorf("with views/ui building words, Agents is set at %q", got)
	}
}

// A string built over several statements is read as one: a variable set
// in a switch and added to a count, a value grown with +=, and a field set
// in one function and drawn in another. A pattern whose values are words the
// screen shows elsewhere, or a literal of its own folder, places a long
// word; one that writes a number there is taken over one that writes
// anything; a literal only compared places nothing; a space in a pattern is
// a word's edge; and a label too short to look up is found by its access
// key.
func TestSetAtReadsStringsTheSourceBuilds(t *testing.T) {
	ix := writeModule(t, map[string]string{
		"ui/tokens/tokens.go": `package tokens

import "strconv"

func signal(kind string, count int) string {
	noun := "running"
	switch kind {
	case "needs":
		noun = "needs you"
	}
	return strconv.Itoa(count) + " " + noun
}
`,
		"ui/tokens/mark.go": `package tokens

func needs(title string) string { return title + " needs you" }
`,
		"ui/card/heading.go": `package card

func describe(expanded bool, words string) string {
	d := "Collapsed"
	if expanded {
		d = "Expanded"
	}
	if words != "" {
		d += ", "
		d += words
	}
	return d
}
`,
		"ui/card/activity.go": `package card

type line struct{ text string }

func (l *line) set(activity string) { l.text = "⟲ " + activity }

func (l *line) draw(age string) string {
	t := l.text
	t += " · " + age
	return t
}
`,
		"ui/card/row.go": `package card

func failed(title string) string { return title + " failed" }

func onMain(branch string) string {
	if branch == "main" {
		return ""
	}
	return "Commit " + branch
}

var menu = "&Go"
`,
		"editor/model.go":  "package editor\n\nvar kinds = []string{\"Bulleted list\"}\n",
		"editor/access.go": "package editor\n\nfunc name(kind string) string { return kind + \" block\" }\n",
	})
	near := placeNear{folders: []string{"ui/card"}, closest: []string{"ui/card"}}
	near.shown = shownOnScreen([]Word{{Text: "Question keys pick the wrong option"}, {Text: "Commit the change · running"}})
	for _, c := range []struct{ word, want string }{
		{"1 needs you", "ui/tokens/tokens.go:11 (formatted, a guess)"},
		{"Expanded, 1", "ui/card/heading.go:10, kvit-ui/kvitui/disclosure.go:"}, // Disclosure and SectionHeading both say this.
		{"⟲ Commit the change · 0s", "ui/card/activity.go:9 (formatted)"},
		{"Question keys pick the wrong option failed", "ui/card/row.go:3 (formatted)"},
		{"Number keys pick the wrong option failed", ""},
		{"Bulleted list block", "editor/access.go:3 (formatted, a guess)"},
		{"main", ""},
		{"Commit 3 files", "ui/card/row.go:9 (formatted)"},
		{"Committing.", ""},
		{"Go", "ui/card/row.go:12"},
	} {
		got := ix.setAt(c.word, near)
		if strings.HasSuffix(c.want, ":") && strings.HasPrefix(got, c.want) {
			continue
		}
		if got != c.want {
			t.Errorf("%q is set at %q, want %q", c.word, got, c.want)
		}
	}
	if at, ok := ix.funcNamed("example.com/app/ui/card.(*line).draw-fm"); !ok || at.file != "ui/card/activity.go" || at.line != 7 {
		t.Errorf("the method value of draw is found at %+v, %v", at, ok)
	}
}

// A mark's number is put beside its outline where it covers no text the
// window draws, even when that is not its first place.
func TestPlaceTagKeepsOffText(t *testing.T) {
	bounds := image.Rect(0, 0, 400, 200)
	outline := image.Rect(100, 0, 140, 20)
	size := image.Pt(20, 17)
	word := image.Rect(60, 2, 98, 18) // the word drawn to the outline's left
	m := &markBox{box: outline.Inset(markLine), r: outline}
	tag, _ := placeTag(m, []*markBox{m}, size, bounds, nil, []image.Rectangle{word})
	if tag.Overlaps(word) || !tag.In(bounds) {
		t.Errorf("the tag at %v covers the word at %v or leaves the picture", tag, word)
	}
	if free, _ := placeTag(m, []*markBox{m}, size, bounds, nil, nil); free != image.Rect(80, 0, 100, 17) {
		t.Errorf("with nothing drawn around, the tag is at %v, not to the outline's left", free)
	}
}

// A file outside the test's module, such as one of unison's in Go's module
// cache, is named from its own module's root, the same on every machine.
func TestSourcePlaceNamesAnotherModulesFileFromItsRoot(t *testing.T) {
	f := runtime.FuncForPC(reflect.ValueOf(unison.NewPanel).Pointer())
	file, _ := f.FileLine(f.Entry())
	if got := sourcePlace(file); got != "unison/panel.go" {
		t.Errorf("unison's NewPanel is in %q, named %q", file, got)
	}
}

// A word's places rank first in the file where the other words of its
// node, of the node above it and of the nodes inside it are set, and within
// one file nearest to where those words are set: a heading's title is
// found beside its action, and the action beside the title, even when
// another file spells them the same way.
func TestSetAtRanksByTheWordsSetWithIt(t *testing.T) {
	old := SourceBuildingWords
	t.Cleanup(func() { SourceBuildingWords = old })
	SourceBuildingWords = []string{"views/ui"}
	ix := writeModule(t, map[string]string{
		"views/ui/details.go": "package ui\n\nvar diff = \"Changes\"\n",
		"views/ui/sections.go": `package ui

func rowTitle(t string) string {
	if t == "" {
		t = "Terminal"
	}
	return t
}

var changes, review = "Changes", "Review all"

var terminal, open = "Terminal", "Open terminal"

var agents, newAgent = "Agents", "New agent"
`,
		"ui/shell/overview.go": "package shell\n\ntype overview struct{}\n\nvar menu = \"New agent\"\n",
	})
	near := placeNear{folders: []string{"ui/shell"}, files: []string{"ui/shell/overview.go"}, closest: []string{"ui/shell"}}
	// Each heading holds its action, and the headings sit side by side,
	// while the table lists them more than placeAround words apart, with
	// words of no place between.
	tree := &accessibility.Tree{Nodes: map[accessibility.NodeID]*accessibility.Node{1: {}}}
	var words []Word
	var nodeOf []accessibility.NodeID
	var places []wordPlaces
	add := func(text string, id, parent accessibility.NodeID) {
		words = append(words, Word{Text: text})
		nodeOf = append(nodeOf, id)
		places = append(places, ix.placesOf(text, near))
		if id != 0 {
			tree.Nodes[id] = &accessibility.Node{Parent: parent}
		}
	}
	for i, pair := range [][2]string{{"Changes", "Review all"}, {"Terminal", "Open terminal"}, {"Agents", "New agent"}} {
		heading := accessibility.NodeID(10 * (i + 1))
		add(pair[0], heading, 1)
		for range placeAround {
			add("3s", 0, 0)
		}
		add(pair[1], heading+1, heading)
		for range placeAround {
			add("3s", 0, 0)
		}
	}
	placeWords(words, places, relatedWords(tree, nodeOf))
	want := map[string]string{
		"Changes":   "views/ui/sections.go:10, views/ui/details.go:3",
		"Terminal":  "views/ui/sections.go:12, :5",
		"New agent": "views/ui/sections.go:14, ui/shell/overview.go:5",
	}
	for _, w := range words {
		if place, ok := want[w.Text]; ok && w.SetAt != place {
			t.Errorf("%q is set at %q, not %q", w.Text, w.SetAt, place)
		}
	}
}
