package kvitui_test

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui/uitest"
)

// commands is the folder of the repository's commands, the gallery among
// them, from this package's folder.
const commands = "../cmd"

// The library's rules: outside the packages that define design values, no
// colour is written as a literal and no font size as a number, and no
// wording the interface rules forbid is written in the source. Checked: this
// package (the components), phone and every command. Exempt: the packages
// whose job is to hold or apply design values, and uitest, which holds the
// rules and so spells out what they forbid.
func TestNoColourLiteralsOrNumericFontSizes(t *testing.T) {
	if n := uitest.CheckRules(t, ".", "palette", "tokens", "text", "settings", "platform", "icons", "uitest"); n < 50 {
		t.Errorf("the rule check read only %d files of the library", n)
	}
	if n := uitest.CheckRules(t, commands); n < 10 {
		t.Errorf("the rule check read only %d files of the commands", n)
	}
}

// The third rule: outside the same packages, no position, size, spacing,
// radius or margin is written as a bare number. A table column's width is in
// design pixels, which the table passes through Px, so it is not one.
func TestNoUnnamedGeometryValues(t *testing.T) {
	if n := uitest.CheckGeometry(t, ".", "palette", "tokens", "text", "settings", "platform", "icons"); n < 50 {
		t.Errorf("the geometry check read only %d files of the library", n)
	}
	if n := uitest.CheckGeometry(t, commands); n < 10 {
		t.Errorf("the geometry check read only %d files of the commands", n)
	}
}

// The geometry check catches each kind of number planted here, and passes
// zero, a measure, arithmetic on a measure and a column's design pixels,
// also when the column is written in a list of lists.
func TestTheGeometryCheckCatchesNumbers(t *testing.T) {
	src := `package x
func f() {
	_ = geom.NewRect(4, 0, w, 12.5)
	_ = unison.FlexLayout{HSpacing: 6, VSpacing: m.Space()}
	_ = geom.Insets{Top: -2}
	r.Width = (40)
	_ = geom.NewPoint(0, 0.0)
	_ = geom.NewSize(float32(m.Px(400)), h/2)
	_ = []kvitui.TableColumn{{Title: "Date", Width: 96}}
	_ = TableColumn{Width: 40}
	_ = map[int]*TableColumn{1: {Width: 30}}
	_ = [][]kvitui.TableColumn{{{Title: "Date", Width: 96}}}
	_ = [][]geom.Insets{{{Top: 3}}}
}`
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "x.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got := uitest.GeometryViolations(fset, f); len(got) != 6 {
		t.Errorf("found %d of the 6 planted numbers:\n%s", len(got), strings.Join(got, "\n"))
	}
}

// The check itself works: it catches each kind of literal planted here.
func TestTheRuleCheckCatchesLiterals(t *testing.T) {
	src := `package x
func f() {
	_ = palette.Hex("#ff0000")
	_ = ui.Chrome(12, 400, c)
	_ = text.Style{Size: 14}
	_ = text.Color{R: 1, A: 255}
	_ = unison.RGB(1, 2, 3)
	_ = ui.Chrome(m.Body(), 400, c)
}`
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "x.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got := uitest.Violations(fset, f); len(got) != 5 {
		t.Errorf("found %d of the 5 planted literals:\n%s", len(got), strings.Join(got, "\n"))
	}
}

// The wording check catches each kind of wording planted here, and passes a
// busy button's ellipsis and a key binding written with kvitui.Keys.
func TestTheWordingCheckCatchesWhatIsPlanted(t *testing.T) {
	src := `package x
func f() {
	_ = "Oops, that did not work"
	_ = "Tap to open"
	_ = "To export, click here"
	_ = "Loading..."
	_ = kvitui.NewButton(ui, "Export…")
	_ = kvitui.NewButton(ui, "+ Add account")
	_ = kvitui.MenuItem{Text: "Open…"}
	_ = &kvitui.Command{Name: "Import…"}
	_ = unison.KeyBinding{KeyCode: unison.KeyS, Modifiers: mod.Control}
	b.BusyText = "Importing statement…"
	_ = kvitui.Keys(unison.KeyS, kvitui.ModPrimary)
	_ = kvitui.MenuItem{Text: "Open", Asks: true}
}`
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "x.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got := uitest.WordingViolations(fset, f); len(got) != 9 {
		t.Errorf("found %d of the 9 planted wordings:\n%s", len(got), strings.Join(got, "\n"))
	}
}

// The wording check reads a command's whole words: an ellipsis in the middle
// of them, a shortcut typed into them, and words made by a call or joined
// with +. It passes a line that sets Asks and its key, an arrow's name in
// parentheses, words that are not a command's, and words it cannot read.
func TestTheWordingCheckReadsWholeWords(t *testing.T) {
	src := `package x
func f() {
	_ = []kvitui.MenuItem{{Text: editor.KeyNames("&Quick capture note… (Ctrl+Alt+N)")}}
	_ = kvitui.MenuItem{Text: "Open " + name + "…"}
	_ = &kvitui.Command{Name: fmt.Sprintf("Export %s…", kind)}
	_ = kvitui.NewButton(ui, "Full screen (F11)")
	_ = kvitui.MenuItem{TurnOn: "Show sidebar ⌘B"}
	_ = kvitui.NewIconButton(ui, "caret-down", "Next match (Enter)")
	_ = kvitui.MenuItem{Text: "Align (Left)"}
	_ = kvitui.MenuItem{Text: "Quick capture note", Asks: true, Shortcut: capture}
	_ = kvitui.MenuItem{Text: kvitui.PlainMenuText(name), Verbatim: true}
	_ = "Press Ctrl+S to save"
	_ = kvitui.MenuItem{Text: ui.CommandCase(words)}
}`
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "x.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	got := uitest.WordingViolations(fset, f)
	want := []string{
		`x.go:3:47: an ellipsis typed into a command's words`,
		`x.go:3:47: a shortcut typed into a command's words`,
		`x.go:4:45: an ellipsis typed into a command's words`,
		`x.go:5:40: an ellipsis typed into a command's words`,
		`x.go:6:27: a shortcut typed into a command's words`,
		`x.go:7:30: a shortcut typed into a command's words`,
		`x.go:8:45: a shortcut typed into a command's words`,
	}
	if len(got) != len(want) {
		t.Fatalf("found %d of the %d planted wordings:\n%s", len(got), len(want), strings.Join(got, "\n"))
	}
	for i, w := range want {
		if !strings.HasPrefix(got[i], w) {
			t.Errorf("finding %d is %q, want it to start %q", i, got[i], w)
		}
	}
}

// The wording check reads menu lines, commands and key bindings written
// inside a list, where Go takes their type from the list: a typed "…" on a
// line in []MenuItem{…}, in a line's Items, in a list of lists and in a map,
// on a command in []*Command{{…}}, and a key binding in []KeyBinding{{…}}.
// It still passes lines and commands that set Asks, and words in a list of
// some other type.
func TestTheWordingCheckReadsListElements(t *testing.T) {
	src := `package x
func f() {
	_ = []kvitui.MenuItem{
		{Text: "&Open File…", OnSelect: open},
		{Text: "Save as", Asks: true},
		{Text: "View", Items: []kvitui.MenuItem{
			{Text: "Zoom…"},
			{Text: "Show sidebar", TurnOn: "Show sidebar…"},
		}},
	}
	_ = [][]kvitui.MenuItem{{{Text: "Rename…"}}, {{Text: "Delete", Asks: true}}}
	_ = map[string]kvitui.MenuItem{"export": {Text: "Export…"}}
	_ = []*kvitui.Command{{Name: "Import…"}, {Name: "Labels", Asks: true}}
	_ = []unison.KeyBinding{{KeyCode: unison.KeyN, Modifiers: mod.Command}}
	_ = []kvitui.Choice{{Text: "Later…"}}
}`
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "x.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	got := uitest.WordingViolations(fset, f)
	want := []string{
		`x.go:4:10: an ellipsis typed into a command's words`,
		`x.go:7:11: an ellipsis typed into a command's words`,
		`x.go:8:35: an ellipsis typed into a command's words`,
		`x.go:11:34: an ellipsis typed into a command's words`,
		`x.go:12:50: an ellipsis typed into a command's words`,
		`x.go:13:31: an ellipsis typed into a command's words`,
		`x.go:14:60: a key binding written with mod.Command`,
	}
	if len(got) != len(want) {
		t.Fatalf("found %d of the %d planted wordings:\n%s", len(got), len(want), strings.Join(got, "\n"))
	}
	for i, w := range want {
		if !strings.HasPrefix(got[i], w) {
			t.Errorf("finding %d is %q, want it to start %q", i, got[i], w)
		}
	}
}

// The wording check reads a command's words and an explanation assigned
// after the control is made, where the source says what the value holds: a
// struct field declared in another file of the package, a variable made by
// a constructor, a parameter, an element of a list and a range variable. A
// key in a Field's Label, which is no command's, is reported as typed into
// words a person reads. It passes a name that holds a Button in one closure
// and a Field in another, a value made by a function it cannot read, a key
// written with ShortcutText and an ellipsis in an explanation.
func TestTheWordingCheckReadsWordsSetLater(t *testing.T) {
	decl := `package x
type window struct {
	addButton *kvitui.IconButton
	query     *kvitui.Field
	menus     map[unison.KeyCode]*kvitui.Button
	items     []kvitui.MenuItem
}`
	src := `package x
func (w *window) refreshList(ui *kvitui.UI, key unison.KeyCode) {
	w.addButton.Symbol, w.addButton.Label = "plus", editor.KeyNames("New note (Ctrl+N)")
	w.query.Label = "Find (Ctrl+F)"
	w.menus[key].Text = "Open…"
	w.items[0].Text = "Save (Ctrl+S)"
	b := kvitui.NewButton(ui, "File")
	b.Explanation = "Alt+" + string(rune(key))
	del := kvitui.NewButton(ui, "Delete card")
	del.Explanation = KeyNames("Remove this card (Ctrl+Z undoes it)")
	del.Explanation = "Remove this card (" + ui.ShortcutText(undo) + " undoes it)"
	del.Explanation = "Asks where to put the copy…"
	for _, it := range w.items {
		it.TurnOn = "Show sidebar (Ctrl+B)"
	}
	c := &kvitui.Command{Name: "Link"}
	c.Name = "Link (Ctrl+K)"
	m := menuFor(key)
	m.Text = "Open…"
	_ = kvitui.Link{Text: "Help", Explanation: "Opens the help (F1)"}
	func() { s := kvitui.NewButton(ui, "Save"); s.Text = "Save as…" }()
}
func find(f *kvitui.Field) { f.Label = "Find (Ctrl+F)" }
func close(ui *kvitui.UI) {
	x := kvitui.NewIconButton(ui, "x", "Close")
	x.Label = "Close (Esc)"
}
func both(ui *kvitui.UI) {
	func() { b := kvitui.NewButton(ui, "Save"); b.Text = "Save" }()
	func() { b := kvitui.NewField(ui); b.Text = "Ctrl+S" }()
}`
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "x.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	other, err := parser.ParseFile(fset, "decl.go", decl, 0)
	if err != nil {
		t.Fatal(err)
	}
	got := uitest.WordingViolations(fset, f, other)
	want := []string{
		`x.go:3:66: a shortcut typed into a command's words`,
		`x.go:4:18: a shortcut typed into words a person reads`,
		`x.go:5:22: an ellipsis typed into a command's words`,
		`x.go:6:20: a shortcut typed into a command's words`,
		`x.go:8:18: a shortcut typed into an explanation`,
		`x.go:10:29: a shortcut typed into an explanation`,
		`x.go:14:15: a shortcut typed into a command's words`,
		`x.go:17:11: a shortcut typed into a command's words`,
		`x.go:20:45: a shortcut typed into an explanation`,
		`x.go:21:55: an ellipsis typed into a command's words`,
		`x.go:23:40: a shortcut typed into words a person reads`,
		`x.go:26:12: a shortcut typed into a command's words`,
	}
	if len(got) != len(want) {
		t.Fatalf("found %d of the %d planted wordings:\n%s", len(got), len(want), strings.Join(got, "\n"))
	}
	for i, w := range want {
		if !strings.HasPrefix(got[i], w) {
			t.Errorf("finding %d is %q, want it to start %q", i, got[i], w)
		}
	}
	// Without the file that declares the struct, its fields are not known.
	if got := uitest.WordingViolations(fset, f); len(got) != len(want)-5 {
		t.Errorf("without the declarations found %d, want %d:\n%s", len(got), len(want)-5, strings.Join(got, "\n"))
	}
}

// The wording check reads the other words a person reads for a typed key:
// a constructor's words, a literal's fields and a field assigned later, on
// a label, a check box, a field, a dialog, an empty state and a section
// heading. There it reports a key and passes an ellipsis, which is not a
// command's. A name holding a Button in one closure and a Check in another
// is read the same way, since its words are a command's only on the Button.
// It passes a field's Shortcut, where the keys that reach it are written for
// the Windows form, a tag and a slug, which hold the reader's data, and a
// key written with ShortcutText.
func TestTheWordingCheckReadsShownWords(t *testing.T) {
	src := `package x
func f(ui *kvitui.UI) {
	_ = kvitui.NewLabel(ui, "Press Ctrl+Enter to send")
	_ = kvitui.NewCheck(ui, "Show grid (Ctrl+G)")
	_ = kvitui.NewMessage(ui, "Saved", "Undo with Ctrl+Z")
	_ = kvitui.Dialog{Title: "Delete card?", ConfirmText: "Delete (Del)"}
	_ = kvitui.NewEmptyState(ui, "No notes yet…")
	search := kvitui.NewSearchField(ui)
	search.Placeholder = "Search (Ctrl+E)"
	search.Shortcut = "Ctrl+E"
	e := kvitui.NewEmptyState(ui, "No notes")
	e.Detail = "Press " + ui.ShortcutText(newNote) + " to make one"
	h := kvitui.NewSectionHeading(ui, "Pinned")
	h.Action = "Unpin all (Ctrl+U)"
	_ = kvitui.NewTag(ui, "ctrl+s")
	_ = kvitui.NewSlug(ui, "Ctrl+S")
	func() { b := kvitui.NewButton(ui, "Save"); _ = b }()
	func() { b := kvitui.NewCheck(ui, "Wrap"); b.Text = "Wrap (Alt+Z)"; b.Text = "Wrap…" }()
}`
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "x.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	got := uitest.WordingViolations(fset, f)
	want := []string{
		`x.go:3:26: a shortcut typed into words a person reads`,
		`x.go:4:26: a shortcut typed into words a person reads`,
		`x.go:5:37: a shortcut typed into words a person reads`,
		`x.go:6:56: a shortcut typed into words a person reads`,
		`x.go:9:23: a shortcut typed into words a person reads`,
		`x.go:14:13: a shortcut typed into words a person reads`,
		`x.go:18:54: a shortcut typed into words a person reads`,
	}
	if len(got) != len(want) {
		t.Fatalf("found %d of the %d planted wordings:\n%s", len(got), len(want), strings.Join(got, "\n"))
	}
	for i, w := range want {
		if !strings.HasPrefix(got[i], w) {
			t.Errorf("finding %d is %q, want it to start %q", i, got[i], w)
		}
	}
}

// The wording check finds "X's own" in each kind of words a person reads: a
// field's hint, a choice, a tab's explanation, a button's words and a menu
// line's explanation, with either apostrophe. It passes the phrase in a log
// line and in an error, which the programmer reads, "of its own", which
// names its noun, and a possessive followed by another word that starts
// with "own".
func TestTheWordingCheckFindsPossessiveOwn(t *testing.T) {
	src := `package x
func f(ui *kvitui.UI) {
	model := kvitui.NewField(ui)
	model.Placeholder = "The program's own"
	_ = kvitui.NewSelect(ui, "Interface", kvitui.Option{Label: "Copilot's own"})
	source := kvitui.NewTab(ui, "Source")
	source.Explanation = "The file’s own text."
	_ = kvitui.NewButton(ui, "Use the app's own key")
	_ = kvitui.MenuItem{Text: "Reset colours", Explanation: "Back to the theme's own colours."}
	log.Printf("the app's own settings at %s", path)
	_ = fmt.Errorf("read the file's own header: %w", err)
	_ = kvitui.NewLabel(ui, "Corners of its own")
	_ = kvitui.NewLabel(ui, "Each project's owner")
}`
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "x.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	got := uitest.WordingViolations(fset, f)
	want := []string{
		`x.go:4:22: "X's own" in words a person reads`,
		`x.go:5:61: "X's own" in words a person reads`,
		`x.go:7:23: "X's own" in words a person reads`,
		`x.go:8:27: "X's own" in words a person reads`,
		`x.go:9:58: "X's own" in words a person reads`,
	}
	if len(got) != len(want) {
		t.Fatalf("found %d of the %d planted wordings:\n%s", len(got), len(want), strings.Join(got, "\n"))
	}
	for i, w := range want {
		if !strings.HasPrefix(got[i], w) {
			t.Errorf("finding %d is %q, want it to start %q", i, got[i], w)
		}
	}
}
