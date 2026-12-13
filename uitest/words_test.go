package uitest_test

import (
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	kvitui "github.com/kvit-s/kvit-ui"
	"github.com/kvit-s/kvit-ui/text"
	"github.com/kvit-s/kvit-ui/uitest"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/role"
)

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
		silent := unison.NewPanel()
		layout := func() *text.Layout {
			return ui.Fonts.Layout([]text.Span{{Text: "Drawn without a name", Style: ui.Mono(ui.Size(kvitui.RoleSmall), ui.Theme.Tokens().TextSecondary)}}, text.Options{})
		}
		silent.SetSizer(func(geom.Size) (geom.Size, geom.Size, geom.Size) {
			w, h := layout().Size()
			return geom.NewSize(w, h), geom.NewSize(w, h), geom.NewSize(w, h)
		})
		silent.DrawCallback = func(gc *unison.Canvas, _ geom.Rect) { layout().Draw(gc, 0, 0) }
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
	if refresh := find("Refresh", ""); !strings.HasPrefix(refresh.Does, `runs the command "Refresh", uitest/words_test.go:`) {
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
	if !strings.Contains(string(table), `| Import | drawn | Button | under "Statements" |  | runs uitest/words_test.go:`) {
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

// A word that only moves, as when the group around it is renamed, is listed
// once in short with where it moved, rather than in full and again as gone.
func TestWordsTableListsAWordThatMovedInShort(t *testing.T) {
	var running *unison.Panel
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		stop := kvitui.NewButton(ui, "Stop")
		stop.OnClick = func() {}
		running = group(ui, role.Group, "The agent's turn, running", kvitui.Left(stop))
		return running
	})
	dir := t.TempDir()
	s.WriteWords(dir, "running")
	s.Do(func() { running.Accessibility.Name = "Agent, turn 2" })
	s.Sync()
	s.WriteWords(dir, "renamed")
	table, err := os.ReadFile(filepath.Join(dir, "renamed.md"))
	if err != nil {
		t.Fatal(err)
	}
	changed, rest, _ := strings.Cut(string(table), "## As on running")
	if strings.Contains(changed, "| Stop |") || strings.Contains(string(table), `"Stop" (Button)`) {
		t.Errorf("the button that only moved is listed in full or as gone:\n%s", table)
	}
	if !strings.Contains(rest, `| Stop | drawn | was Group "The agent's turn, running", now Group "Agent, turn 2" |`) {
		t.Errorf("the button that moved is not listed in short with where it moved:\n%s", table)
	}
}
