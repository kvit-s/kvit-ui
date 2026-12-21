package uitest_test

import (
	"image/png"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/text"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/accessibility"
	"github.com/richardwilkes/unison/enums/role"
)

// untoldWords is a panel that draws words and tells a screen reader nothing.
func untoldWords(ui *kvitui.UI, words string) *unison.Panel {
	p := unison.NewPanel()
	layout := func() *text.Layout {
		return ui.Fonts.Layout([]text.Span{{Text: words, Style: ui.Mono(ui.Size(kvitui.RoleSmall), ui.Theme.Tokens().TextSecondary)}}, text.Options{})
	}
	p.SetSizer(func(geom.Size) (geom.Size, geom.Size, geom.Size) {
		w, h := layout().Size()
		return geom.NewSize(w, h), geom.NewSize(w, h), geom.NewSize(w, h)
	})
	p.DrawCallback = func(gc *unison.Canvas, _ geom.Rect) { layout().Draw(gc, 0, 0) }
	return p
}

// The words of a screen are listed each with what a reviewer needs to judge
// it: how it is shown, its kind, the heading it sits under, its state and
// what pressing it does. Text a person typed is theirs and is left out, and
// text drawn without telling a screen reader is listed after the rest.
func TestWordsListEachStringWithItsContext(t *testing.T) {
	var field *kvitui.Field
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		field = kvitui.NewField(ui)
		field.Placeholder = "Search statements"
		importer := kvitui.NewButton(ui, "Import")
		importer.OnClick = func() {}
		export := kvitui.NewButton(ui, "Export")
		export.Explanation = "Nothing to export yet."
		export.SetEnabled(false)
		refresh := kvitui.NewButton(ui, "")
		refresh.Command = &kvitui.Command{Name: "Refresh", Run: func() {}}
		closer := kvitui.NewIconButton(ui, "x", "Close statements")
		closer.OnClick = func() {}
		silent := untoldWords(ui, "Drawn without a name")
		return kvitui.Column(ui, kvitui.SizeSpace, kvitui.NewSectionHeading(ui, "Statements"), field,
			kvitui.Left(importer), kvitui.Left(export), kvitui.Left(refresh), kvitui.Left(closer), kvitui.Left(silent))
	})
	s.Do(func() { field.SetText("typed by a person") })
	s.Sync()
	words := s.Words()
	find := func(text, part string) uitest.Word {
		t.Helper()
		for _, w := range words {
			if w.Text == text && w.Part == part {
				return w
			}
		}
		t.Fatalf("no word %q (part %q) among %+v", text, part, words)
		return uitest.Word{}
	}
	importer := find("Import", "")
	if importer.Kind != "Button" || importer.Under != "Statements" || importer.Shown != uitest.ShownDrawn {
		t.Errorf("Import is a %q under %q, %s", importer.Kind, importer.Under, importer.Shown)
	}
	if !strings.Contains(importer.Does, "uitest/words_test.go:") {
		t.Errorf("Import does %q, which does not say where its handler is", importer.Does)
	}
	export := find("Export", "")
	if !slices.Contains(export.State, "disabled") || export.Does != "" {
		t.Errorf("Export is %v and does %q", export.State, export.Does)
	}
	if tip := find("Nothing to export yet.", "hover"); tip.Shown != uitest.ShownOnHover {
		t.Errorf("the explanation is %s", tip.Shown)
	}
	if c := find("Close statements", ""); c.Shown != uitest.ShownOnHover || c.Symbol != "x" {
		t.Errorf("the symbol button's name is %s, on a button drawing %q", c.Shown, c.Symbol)
	}
	if p := find("Search statements", "placeholder"); p.Shown != uitest.ShownReader {
		t.Errorf("the placeholder of a field holding typed text is %s", p.Shown)
	}
	if d := find("Drawn without a name", ""); d.Shown != uitest.ShownNotToldTo || d.N != len(words) {
		t.Errorf("the drawn text a screen reader is not told is %s, word %d of %d", d.Shown, d.N, len(words))
	}
	if refresh := find("Refresh", ""); !strings.HasPrefix(refresh.Does, `runs the command "Refresh", kvitui/uitest/words_test.go:`) {
		t.Errorf("Refresh does %q", refresh.Does)
	}
	for i, w := range words {
		if w.N != i+1 {
			t.Fatalf("word %d is numbered %d", i+1, w.N)
		}
		if strings.Contains(w.Text, "typed by a person") {
			t.Errorf("the typed text is listed as word %d", w.N)
		}
	}

	dir := t.TempDir()
	s.WriteWords(dir, "statements")
	table, err := os.ReadFile(filepath.Join(dir, "statements.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(table), `| Import | drawn | Button | under "Statements" |  | runs kvitui/uitest/words_test.go:`) {
		t.Errorf("the table does not list Import with its context:\n%s", table)
	}
	f, err := os.Open(filepath.Join(dir, "statements.png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	pic, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	if pic.Bounds() != s.Capture().Bounds() {
		t.Errorf("the marked picture is %v and the window %v", pic.Bounds(), s.Capture().Bounds())
	}

	// The next screen's list puts first what changed since this one.
	s.Do(func() { field.SetText("") })
	s.Sync()
	s.WriteWords(dir, "statements-emptied")
	next, err := os.ReadFile(filepath.Join(dir, "statements-emptied.md"))
	if err != nil {
		t.Fatal(err)
	}
	changed, _, _ := strings.Cut(string(next), "## As on statements")
	if !strings.Contains(changed, "## New or changed since statements") || !strings.Contains(changed, "| Search statements | placeholder, drawn |") ||
		strings.Contains(changed, "| Import |") {
		t.Errorf("the second screen's list does not put the changed placeholder first, and Import with what stayed:\n%s", next)
	}
}

// Attach gives a Session over a window the app made itself, so that its
// words are read as a window uitest opened would be.
func TestAttachReadsTheWordsOfAnAppsOwnWindow(t *testing.T) {
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		b := kvitui.NewIconButton(ui, "x", "Dismiss question")
		b.OnClick = func() {}
		return kvitui.Left(b)
	})
	attached := uitest.Attach(t, s.Screen, s.UI, s.Window)
	for _, w := range attached.Words() {
		if w.Text == "Dismiss question" {
			if w.Component != "IconButton" || w.Symbol != "x" {
				t.Errorf("the symbol button is a %q drawing %q", w.Component, w.Symbol)
			}
			return
		}
	}
	t.Fatalf("the attached session did not read the symbol button: %+v", attached.Words())
}

// group is a panel a screen reader reads as a group with a name, holding
// children laid out in a column.
func group(ui *kvitui.UI, r role.Enum, name string, children ...unison.Paneler) *unison.Panel {
	g := kvitui.Column(ui, kvitui.SizeSpace, children...)
	g.Accessibility.Role, g.Accessibility.Name = r, name
	return g
}

// The table leaves out what a screen reader skips, reads every tooltip,
// shows a tooltip that only repeats a label, says a word is drawn only where
// whole lines make it up, and finds a word drawn in other words; drawn text
// a screen reader is told another way is not listed as untold.
func TestWordsMarkHowEachStringIsShown(t *testing.T) {
	var heading *unison.Panel
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		pull := kvitui.NewButton(ui, "Pull")
		pull.OnClick = func() {}
		kvitui.AddTooltip(ui, pull, func() string { return "Pull" })
		count := kvitui.NewLabel(ui, "3")
		kvitui.AddTooltip(ui, count, func() string { return "Three files changed" })
		key := kvitui.NewLabel(ui, "7")
		key.Ignored = true
		sentence := kvitui.NewLabel(ui, "A digit picks an option while the message box is empty.")
		message := group(ui, role.Group, "Message", sentence)
		summary := group(ui, role.ListItem, "Edited 2 files, 4 lines added, 0 removed",
			kvitui.NewLabel(ui, "Edited 2 files"), kvitui.NewLabel(ui, "+4 −0"))
		agents := kvitui.NewSectionHeading(ui, "Agents")
		agents.CountText = "2"
		twins := group(ui, role.Group, "Blocks", kvitui.NewLabel(ui, "Paragraph block"), kvitui.NewLabel(ui, "Paragraph block"))
		inner := kvitui.NewLabel(ui, "Inner heading")
		inner.Heading = true
		heading = group(ui, role.Group, "Inner", inner)
		after := kvitui.NewButton(ui, "After")
		after.OnClick = func() {}
		return kvitui.Column(ui, kvitui.SizeSpace, kvitui.NewSectionHeading(ui, "Statements"), heading, kvitui.Left(after),
			kvitui.Left(pull), kvitui.Left(count), kvitui.Left(key), message, summary, agents, twins)
	})
	words := s.Words()
	shown := func(text string) []string {
		var out []string
		for _, w := range words {
			if w.Text == text {
				out = append(out, w.Shown)
			}
		}
		return out
	}
	for _, c := range []struct {
		text string
		want []string
	}{
		{"Pull", []string{uitest.ShownDrawn, uitest.ShownHoverRepeats}},
		{"Three files changed", []string{uitest.ShownOnHover}},
		{"7", nil},
		{"Message", []string{uitest.ShownReader}},
		{"Edited 2 files, 4 lines added, 0 removed", []string{uitest.ShownOtherWords}},
		{"+4 −0", []string{uitest.ShownDrawn}},
		{"2", []string{uitest.ShownDrawn}},
		{"Paragraph block", []string{uitest.ShownDrawn, uitest.ShownDrawn}},
	} {
		if got := shown(c.text); !slices.Equal(got, c.want) {
			t.Errorf("%q is listed as %q, want %q", c.text, got, c.want)
		}
	}
	for _, w := range words {
		if w.Text == "After" && w.Under != "Statements" {
			t.Errorf("After, which follows the named group holding Inner heading, is under %q", w.Under)
		}
		if w.Shown == uitest.ShownNotToldTo {
			t.Errorf("%q is listed as drawn and not told to a screen reader", w.Text)
		}
	}
}

// The mark at the end of an option's line is drawn in place of the words a
// screen reader is told for it, so those words are listed as drawn in other
// words, whether or not they start with the mark. A mark that is told as it is
// drawn is listed as drawn. The same letters drawn elsewhere, where a screen
// reader is told nothing of them, are still listed as a fault.
func TestWordsKnowAnOptionsMark(t *testing.T) {
	var sel *kvitui.Select
	s := uitest.Open(t, uitest.Options{Width: 700, Height: 500}, func(ui *kvitui.UI) unison.Paneler {
		sel = kvitui.NewSelect(ui, "Size",
			kvitui.Option{Value: "l", Label: "Orbit", Mark: "L", MarkWords: "Large agent"},
			kvitui.Option{Value: "xl", Label: "Nova", Mark: "XL", MarkWords: "Extra large"},
			kvitui.Option{Value: "xs", Label: "Quasar", Mark: "XS", MarkWords: "Tiny agent"},
			kvitui.Option{Value: "s", Label: "Comet", Mark: "S"},
			kvitui.Option{Value: "ask", Label: "Ask each time"})
		return kvitui.Row(ui, kvitui.SizeSpaceWide, kvitui.Width(ui, kvitui.Px(260), sel), kvitui.Left(untoldWords(ui, "XL")))
	})
	list := func(when string, want map[string][]string) {
		t.Helper()
		got := map[string][]string{}
		for _, w := range s.Words() {
			if w.Kind == "Menu Item" || w.Shown == uitest.ShownNotToldTo {
				got[w.Text] = append(got[w.Text], w.Shown)
			}
		}
		if !maps.EqualFunc(got, want, slices.Equal) {
			t.Errorf("%s the words are listed as %q, want %q", when, got, want)
		}
	}
	list("with the list closed", map[string][]string{"XL": {uitest.ShownNotToldTo}})
	s.Do(sel.Focus)
	s.Screen.KeyPress(unison.KeySpace, 0)
	s.WaitFor("the list", func() bool { return len(s.Nodes(role.MenuItem)) == 5 })
	drawn, otherwise := []string{uitest.ShownDrawn}, []string{uitest.ShownOtherWords}
	list("with the list open", map[string][]string{
		"Orbit": drawn, "Nova": drawn, "Quasar": drawn, "Comet": drawn, "Ask each time": drawn, "S": drawn,
		"Large agent": otherwise, "Extra large": otherwise, "Tiny agent": otherwise, "XL": {uitest.ShownNotToldTo},
	})
}

// A group renamed between two screens is one changed row saying its old
// name, and the words inside it are as they were, not moved; so are the
// words under a renamed heading. A word that did move into another group is
// listed once in short with where it moved, rather than in full and again
// as gone.
func TestWordsTableTellsARenamedGroupFromAMove(t *testing.T) {
	var running *unison.Panel
	var keep *kvitui.Button
	var heading *kvitui.SectionHeading
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		stop := kvitui.NewButton(ui, "Stop")
		stop.OnClick = func() {}
		keep = kvitui.NewButton(ui, "Keep")
		keep.OnClick = func() {}
		running = group(ui, role.Group, "The agent's turn, running", kvitui.Left(stop))
		heading = kvitui.NewSectionHeading(ui, "Agents")
		return kvitui.Column(ui, kvitui.SizeSpace, running, group(ui, role.Group, "Earlier turns", kvitui.Left(keep)),
			heading, kvitui.Left(kvitui.NewLabel(ui, "Two agents are running")))
	})
	dir := t.TempDir()
	s.WriteWords(dir, "running")
	s.Do(func() {
		running.Accessibility.Name = "Agent, turn 2"
		keep.RemoveFromParent()
		running.AddChild(keep)
		running.MarkForLayoutRecursivelyUpward()
		heading.Text = "Agents and helpers"
	})
	s.Sync()
	s.WriteWords(dir, "renamed")
	table, err := os.ReadFile(filepath.Join(dir, "renamed.md"))
	if err != nil {
		t.Fatal(err)
	}
	changed, rest, _ := strings.Cut(string(table), "## As on running")
	for _, want := range []string{
		`| Agent, turn 2 | screen reader only | Group |  |  |  |  | was "The agent's turn, running" |`,
		`| Agents and helpers |`,
		`| was "Agents" |`,
	} {
		if !strings.Contains(changed, want) {
			t.Errorf("the changed words do not say %q:\n%s", want, table)
		}
	}
	for _, unchanged := range []string{"| Stop |", "| Two agents are running |", "| Keep |"} {
		if strings.Contains(changed, unchanged) {
			t.Errorf("%s is listed as new or changed:\n%s", unchanged, table)
		}
	}
	for _, want := range []string{
		"| Stop | drawn |  |",
		"| Two agents are running | drawn |  |",
		`| Keep | drawn | was Group "Earlier turns", now Group "Agent, turn 2" |`,
	} {
		if !strings.Contains(rest, want) {
			t.Errorf("the words as they were do not list %q:\n%s", want, table)
		}
	}
	if strings.Contains(rest, "## Gone") {
		t.Errorf("a word that stayed is listed as gone:\n%s", table)
	}
}

// Rows of the words as they were that have the same words, shown the same
// way, as one question shown on hover by three things, each say which thing
// they belong to: its kind, its name where the row is its hover, and the
// nearest named thing it sits in. In the full table, rows alike in every
// column name the control whose hover each is.
func TestWordsTableTellsAlikeRowsApart(t *testing.T) {
	const question = "Which branch should the fix go on?"
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		dot := func() *kvitui.Label {
			d := kvitui.NewLabel(ui, "•")
			d.Ignored = true
			kvitui.AddTooltip(ui, d, func() string { return question })
			return d
		}
		badge := kvitui.NewLabel(ui, "1 waits for you")
		kvitui.AddTooltip(ui, badge, func() string { return question })
		return kvitui.Column(ui, kvitui.SizeSpace,
			group(ui, role.Group, "atlas", kvitui.Left(dot()), kvitui.Left(badge)),
			group(ui, role.Group, "Question keys", kvitui.Left(dot())))
	})
	dir := t.TempDir()
	s.WriteWords(dir, "first")
	first, err := os.ReadFile(filepath.Join(dir, "first.md"))
	if err != nil {
		t.Fatal(err)
	}
	// In the full table, the two hovers alike in every column are told
	// apart by the name of the control whose hover each is.
	for _, want := range []string{
		"| " + question + ` | on hover | Label "1 waits for you" | Group "atlas" |`,
		"| " + question + ` | on hover | Label | Group "atlas" |`,
		"| " + question + ` | on hover | Label | Group "Question keys" |`,
	} {
		if !strings.Contains(string(first), want) {
			t.Errorf("the first screen's table does not have %q:\n%s", want, first)
		}
	}
	s.WriteWords(dir, "again")
	table, err := os.ReadFile(filepath.Join(dir, "again.md"))
	if err != nil {
		t.Fatal(err)
	}
	_, rest, _ := strings.Cut(string(table), "## As on first")
	for _, want := range []string{
		"| # | Text | Shown | Which | Moved |",
		"| " + question + ` | on hover | Label, in Group "atlas" |  |`,
		"| " + question + ` | on hover | Label "1 waits for you", in Group "atlas" |  |`,
		"| " + question + ` | on hover | Label, in Group "Question keys" |  |`,
	} {
		if !strings.Contains(rest, want) {
			t.Errorf("the words as they were do not have %q:\n%s", want, table)
		}
	}
	if !strings.Contains(rest, "| 1 waits for you | drawn |  |  |") {
		t.Errorf("a row no other is like says which it is:\n%s", table)
	}
}

// A part of the window made again is the same part: the words made again
// inside it, as the agent's report is when its turn ends, are as they were.
// The same words in a part made differently are another thing: a paragraph
// of an editor that went is gone, and one of an editor that came is new,
// rather than one paragraph that moved.
func TestWordsTableMatchesAWordMadeAgainOnlyWhereItSitsAlike(t *testing.T) {
	var ui *kvitui.UI
	var content *unison.Panel
	turn := func(name string) *unison.Panel {
		return group(ui, role.Group, name, kvitui.Left(kvitui.NewLabel(ui, "Worked for 1s")))
	}
	s := uitest.Open(t, uitest.Options{}, func(u *kvitui.UI) unison.Paneler {
		ui = u
		content = kvitui.Column(ui, kvitui.SizeSpace, turn("The agent's turn, running"),
			group(ui, role.Document, "Question", group(ui, role.Group, "Answer box", kvitui.Left(kvitui.NewLabel(ui, "Paragraph block")))))
		return content
	})
	dir := t.TempDir()
	s.WriteWords(dir, "running")
	s.Do(func() {
		content.RemoveAllChildren()
		content.AddChild(turn("Agent, turn 2"))
		content.AddChild(group(ui, role.Document, "Message box", kvitui.Left(kvitui.NewLabel(ui, "Paragraph block"))))
		content.MarkForLayoutRecursivelyUpward()
	})
	s.Sync()
	s.WriteWords(dir, "ended")
	table, err := os.ReadFile(filepath.Join(dir, "ended.md"))
	if err != nil {
		t.Fatal(err)
	}
	changed, rest, _ := strings.Cut(string(table), "## As on running")
	_, gone, _ := strings.Cut(rest, "## Gone since running")
	if !strings.Contains(changed, `| was "The agent's turn, running" |`) || !strings.Contains(rest, "| Worked for 1s | drawn |  |") {
		t.Errorf("the turn made again is not one renamed turn with its words as they were:\n%s", table)
	}
	if !strings.Contains(changed, `| Paragraph block | drawn | Label | Document "Message box" |`) || !strings.Contains(changed, "| new |") ||
		!strings.Contains(gone, `- "Paragraph block" (Label), in Document "Question" › Group "Answer box"`) {
		t.Errorf("the paragraph of the editor that came is not new, or that of the one that went not gone:\n%s", table)
	}
	if strings.Contains(string(table), ", now ") {
		t.Errorf("a word is listed as moved:\n%s", table)
	}
}

// wordsOf are the words with a text, in order.
func wordsOf(words []uitest.Word, text string) []uitest.Word {
	var out []uitest.Word
	for _, w := range words {
		if w.Text == text {
			out = append(out, w)
		}
	}
	return out
}

// A tooltip is listed under every control that shows it, even when another
// shows the same words, and under a thing a screen reader is told nothing
// about, such as a state's dot beside a row.
func TestWordsListAHoverUnderEachControlThatShowsIt(t *testing.T) {
	const question = "Which branch should the fix go on?"
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		badge := kvitui.NewLabel(ui, "1 waits for you")
		kvitui.AddTooltip(ui, badge, func() string { return question })
		row := kvitui.NewLabel(ui, "Question keys waits for you")
		kvitui.AddTooltip(ui, row, func() string { return question })
		dot := kvitui.NewLabel(ui, "•")
		dot.Ignored = true
		kvitui.AddTooltip(ui, dot, func() string { return question })
		return kvitui.Column(ui, kvitui.SizeSpace, kvitui.Left(badge), kvitui.Left(row), kvitui.Left(dot))
	})
	got := wordsOf(s.Words(), question)
	if len(got) != 3 {
		t.Fatalf("the question shown on hover by three things is listed %d times: %+v", len(got), got)
	}
	for _, w := range got {
		if w.Shown != uitest.ShownOnHover {
			t.Errorf("the question is listed as %q", w.Shown)
		}
	}
}

// One thing is one row: a symbol button's name and the tooltip that starts
// with it, an editor and its one paragraph saying the same words; and a
// disabled button's tooltip, its label over the reason, is not listed as
// repeating the label.
func TestWordsJoinWhatSaysTheSameThing(t *testing.T) {
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		settings := kvitui.NewIconButton(ui, "settings", "Settings")
		settings.Command = &kvitui.Command{Name: "Settings", Symbol: "settings",
			Shortcut: kvitui.Keys(unison.KeyComma, kvitui.ModPrimary), Run: func() {}}
		commit := kvitui.NewCommandButton(ui, &kvitui.Command{Name: "Commit", Asks: true, Explanation: "Nothing to commit",
			Enabled: func() bool { return false }, Run: func() {}})
		paragraph := unison.NewPanel()
		paragraph.Accessibility.Role = role.TextArea
		paragraph.Accessibility.Callback = func(n *accessibility.Node) { n.Placeholder = "Reply…" }
		paragraph.SetSizer(func(geom.Size) (geom.Size, geom.Size, geom.Size) {
			sz := geom.NewSize(120, 20)
			return sz, sz, sz
		})
		editor := group(ui, role.Group, "Reply…", paragraph)
		return kvitui.Column(ui, kvitui.SizeSpace, kvitui.Left(settings), kvitui.Left(commit), editor)
	})
	words := s.Words()
	if got := wordsOf(words, "Settings"); len(got) != 0 {
		t.Errorf("the symbol button's name is a row of its own beside its tooltip: %+v", got)
	}
	if got := wordsOf(words, "Settings (Ctrl+,)"); len(got) != 1 || got[0].Shown != uitest.ShownOnHover || got[0].Part != "" {
		t.Errorf("the symbol button and its tooltip are not one row: %+v", got)
	}
	for _, w := range wordsOf(words, "Commit…") {
		if w.Shown == uitest.ShownHoverRepeats {
			t.Errorf("the disabled button's label over its reason is listed as repeating the label")
		}
	}
	if got := wordsOf(words, "Nothing to commit"); len(got) != 1 || got[0].Shown != uitest.ShownOnHover {
		t.Errorf("the disabled button's reason is listed as %+v", got)
	}
	if got := wordsOf(words, "Reply…"); len(got) != 1 || got[0].Kind != "Text Area" {
		t.Errorf("the editor and its one paragraph are not one row: %+v", got)
	}
}

// A section heading's description whose count is drawn is partly drawn,
// and its action's button says what the app gave the heading to run.
func TestWordsMarkAHeadingsCountAndFollowItsAction(t *testing.T) {
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		h := kvitui.NewSectionHeading(ui, "Agents")
		h.Collapsible = true
		h.CountText = "2"
		h.Action, h.ActionSymbol = "New agent", "plus"
		h.OnAction = func() {}
		return kvitui.Column(ui, kvitui.SizeSpace, h)
	})
	words := s.Words()
	if got := wordsOf(words, "Expanded, 2"); len(got) != 1 || got[0].Shown != uitest.ShownPartlyDrawn {
		t.Errorf("the heading's description with its drawn count is %+v", got)
	}
	got := wordsOf(words, "New agent")
	if len(got) == 0 {
		t.Fatalf("no word New agent among %+v", words)
	}
	if d := got[0].Does; !strings.Contains(d, "uitest/words_test.go:") || !strings.Contains(d, "the action given to kvit-ui's SectionHeading") {
		t.Errorf("the heading's action does %q, not the function the test gave it", d)
	}
}

// From one screen to the next, a word whose state, way of being shown or
// text changed on the same thing is one changed row saying what it was, not
// a new word and a gone one; a gone word that shares its text and kind with
// another is told apart by where it was.
func TestWordsTableSaysWhatChangedInAWord(t *testing.T) {
	var pull *kvitui.Button
	var branch *kvitui.Label
	var options *unison.Panel
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		pull = kvitui.NewButton(ui, "Pull")
		pull.OnClick = func() {}
		branch = kvitui.NewLabel(ui, "main")
		card := kvitui.NewButton(ui, "Review")
		card.OnClick = func() {}
		option := kvitui.NewButton(ui, "Review")
		option.OnClick = func() {}
		options = group(ui, role.Group, "Options", kvitui.Left(option))
		return kvitui.Column(ui, kvitui.SizeSpace, kvitui.Left(pull), kvitui.Left(branch),
			group(ui, role.Group, "Track", kvitui.Left(card)), options)
	})
	dir := t.TempDir()
	s.WriteWords(dir, "before")
	s.Do(func() {
		pull.SetEnabled(false)
		branch.Text = "Question keys"
		options.RemoveFromParent()
	})
	s.Sync()
	s.WriteWords(dir, "after")
	table, err := os.ReadFile(filepath.Join(dir, "after.md"))
	if err != nil {
		t.Fatal(err)
	}
	changed, rest, _ := strings.Cut(string(table), "## As on before")
	_, gone, _ := strings.Cut(rest, "## Gone since before")
	for _, want := range []string{"| now disabled |", `| was "main" |`} {
		if !strings.Contains(changed, want) {
			t.Errorf("the changed words do not say %q:\n%s", want, table)
		}
	}
	if strings.Contains(gone, `"Pull"`) || strings.Contains(gone, `"main"`) {
		t.Errorf("a word that only changed is listed as gone:\n%s", gone)
	}
	if !strings.Contains(gone, `- "Review" (Button), in Group "Options"`) {
		t.Errorf("the gone Review, whose text and kind the card's Review shares, does not say where it was:\n%s", gone)
	}
}

// A word the test names as its own data gets no place, though the source
// spells it the same way, while a word holding it among the source's own
// words keeps its place: here a test's item named "Expanded", beside the
// description "Expanded, 2" a section heading builds.
func TestWordsGiveTheTestsDataNoPlace(t *testing.T) {
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		h := kvitui.NewSectionHeading(ui, "Agents")
		h.Collapsible, h.CountText = true, "2"
		return kvitui.Column(ui, kvitui.SizeSpace, kvitui.NewLabel(ui, "Expanded"), h)
	})
	placed := func(text string) string {
		for _, w := range s.Words() {
			if w.Text == text {
				return w.SetAt
			}
		}
		t.Fatalf("%q is not listed", text)
		return ""
	}
	if placed("Expanded") == "" {
		t.Fatal("the item is not placed at the source's literal before it is named as the test's data")
	}
	s.TestData("Expanded")
	if got := placed("Expanded"); got != "" {
		t.Errorf("the test's data is set at %q", got)
	}
	if got := placed("Expanded, 2"); !strings.HasPrefix(got, "kvitui/sectionheading.go:") {
		t.Errorf("the heading's description is set at %q", got)
	}
}

func TestWordsPreferTheButtonsSymbolAndTheCommandsAction(t *testing.T) {
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		button := kvitui.NewIconButton(ui, "x", "Close statements")
		button.Command = &kvitui.Command{Name: "Close", Symbol: "check"}
		button.OnClick = func() {}
		save := kvitui.NewCommandIconButton(ui, &kvitui.Command{Name: "Save", Symbol: "check", Run: func() {}})
		return kvitui.Column(ui, kvitui.SizeSpace, button, save)
	})
	var closeWord, saveWord uitest.Word
	for _, w := range s.Words() {
		switch w.Text {
		case "Close statements":
			closeWord = w
		case "Save":
			saveWord = w
		}
	}
	if closeWord.Symbol != "x" || closeWord.Does != `runs the command "Close"` {
		t.Errorf("explicit symbol and command without a handler: %+v", closeWord)
	}
	if saveWord.Symbol != "check" || !strings.HasPrefix(saveWord.Does, `runs the command "Save", kvitui/uitest/words_test.go:`) {
		t.Errorf("command symbol and handler: %+v", saveWord)
	}
}
