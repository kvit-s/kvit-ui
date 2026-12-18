package uitest_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/unison"
)

// fileMode is an app's own type holding a tab's words, as Kvit Works' is.
type fileMode struct{ name, hint string }

// smallLabel is an app's own function making a label, as Kvit Works' is.
func smallLabel(ui *kvitui.UI, words string) *kvitui.Label {
	l := kvitui.NewLabel(ui, words)
	l.Role = kvitui.RoleCaption
	return l
}

// keyButton is an app's own component made from one of kvit-ui's.
type keyButton struct{ *kvitui.Button }

// ownTable is a table with the phrase in a column's title and in a cell.
type ownTable struct{}

func (ownTable) Rows() int { return 1 }
func (ownTable) Columns() []kvitui.TableColumn {
	return []kvitui.TableColumn{{Title: "Bank's own name"}}
}
func (ownTable) Cell(int, int) kvitui.CellValue { return kvitui.CellValue{Text: "Sam's own account"} }

// ownWords are the problems about "X's own" on a screen, by where each is.
func ownWords(problems []uitest.Problem) []string {
	var out []string
	for _, p := range problems {
		if p.Rule == "WRD-15" {
			out = append(out, p.Where)
		}
	}
	return out
}

// appSource runs the test as a test of an app whose source is src, since the
// check reports only words the app's source writes.
func appSource(t *testing.T, src string) {
	t.Helper()
	root := t.TempDir()
	for name, text := range map[string]string{"go.mod": "module example.com/app\n", "app.go": src} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(root)
}

// The label check finds "X's own" on the screen however the words reached
// the component: through an app's function or type, which the check on the
// source does not follow, or in a choice, a menu line, a command or a
// column the component holds. Words drawn by a component inside another are
// one problem. It passes a menu line marked as the reader's words, a tag, a
// hidden label, "of its own" and a person's data, which the source does not
// write, and quotes a long text only around the phrase.
func TestTheLabelChecksFindPossessiveOwn(t *testing.T) {
	appSource(t, `package app

var words = []string{
	"The file’s own text.",
	"The agent's own log is copied into the session folder when a turn ends, so what is below is this side of the exchange until then.",
	"The program's own", "Copilot's own", "Kvit's own", "Type's own color", "Sam's own note", "Page's own color",
	"Back to the theme's own colours.", "This uses the app's own key", "The hidden label's own words", "sam's own",
}

func account(name string) string { return fmt.Sprintf("Sign in with %s's own account", name) }
`)
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		mode := fileMode{"Source", "The file’s own text."}
		tab := kvitui.NewTab(ui, mode.name)
		tab.Explanation = mode.hint
		log := smallLabel(ui, "The agent's own log is copied into the session folder when a turn ends, so what is below is this side of the exchange until then.")
		model := kvitui.NewField(ui)
		model.Label, model.Placeholder = "Model", "The program's own"
		talk := kvitui.NewSelect(ui, "Interface", kvitui.Option{Value: "sdk", Label: "Copilot's own"}, kvitui.Option{Value: "acp", Label: "ACP"})
		view := kvitui.NewSegmented(ui, "View", kvitui.Option{Value: "a", Label: "Kvit's own"}, kvitui.Option{Value: "b", Label: "System"})
		colour := kvitui.NewMenuButton(ui, "Change colour",
			kvitui.MenuItem{Text: "Type's own color"}, kvitui.MenuItem{Text: "Sam's own note", Verbatim: true},
			kvitui.MenuItem{Text: "Show more", Items: []kvitui.MenuItem{{Text: "Page's own color"}}})
		reset := kvitui.NewButton(ui, "")
		reset.Command = &kvitui.Command{Name: "Reset", Explanation: "Back to the theme's own colours.", Run: func() {}}
		notice := kvitui.NewNotice(ui, "This uses the app's own key")
		hidden := kvitui.NewLabel(ui, "The hidden label's own words")
		hidden.Hidden = true
		return kvitui.Column(ui, kvitui.SizeSpace, tab, log, model, talk, view, colour, reset, notice, hidden,
			kvitui.NewTag(ui, "sam's own"), kvitui.NewLabel(ui, "Corners of its own"), kvitui.NewLabel(ui, "Each project's owner"),
			kvitui.NewLabel(ui, "Sign in with Codex's own account"), kvitui.NewLabel(ui, "Read the CLI's own session log"))
	})
	var problems []uitest.Problem
	s.Do(func() { problems = uitest.Labels(s.Window) })
	got := ownWords(problems)
	want := []string{
		`Tab Explanation "The file’s own text."`,
		`Label Text "The agent's own log is copied into the…"`,
		`Field Placeholder "The program's own"`,
		`Option Label "Copilot's own"`,
		`Option Label "Kvit's own"`,
		`MenuItem Text "Type's own color"`,
		`MenuItem Text "Page's own color"`,
		`Command Explanation "Back to the theme's own colours."`,
		`Notice Text "This uses the app's own key"`,
		`Label Text "Sign in with Codex's own account"`,
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("found:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	for _, p := range problems {
		if p.Where == `Tab Explanation "The file’s own text."` && !strings.HasSuffix(p.What, "; written at app.go:4") {
			t.Errorf("the problem does not say where the words are written: %s", p)
		}
	}
}

// A table's column titles are read, and its cells, which are the reader's
// data, are not; a component of an app's own made from kvit-ui's is read as
// the one it is made from; and a menu's lines are read.
func TestTheLabelChecksReadOwnInTablesAndMenus(t *testing.T) {
	appSource(t, `package app

var words = []string{"Bank's own name", "Sam's own account", "Use the app's own key", "Use the bank's own name"}
`)
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		table := kvitui.NewTable(ui, ownTable{})
		table.Label = "Accounts"
		b := &keyButton{kvitui.NewButton(ui, "Use the app's own key")}
		b.Self = b
		return kvitui.Column(ui, kvitui.SizeSpace, table, b)
	})
	s.Do(func() {
		s.Window.SetMenuBar(kvitui.NewMenuBar(s.UI).AddMenu("&Account", kvitui.MenuItem{Text: "Use the bank's own name"}))
	})
	s.Sync()
	var problems []uitest.Problem
	s.Do(func() { problems = uitest.Labels(s.Window) })
	got := strings.Join(ownWords(problems), "\n")
	for _, want := range []string{`TableColumn Title "Bank's own name"`, `Button Text "Use the app's own key"`, `MenuItem Text "Use the bank's own name"`} {
		if strings.Count(got, want) != 1 {
			t.Errorf("want %s once, found:\n%s", want, got)
		}
	}
	if strings.Contains(got, "Sam") {
		t.Errorf("a cell's words, which are the reader's, were reported:\n%s", got)
	}
}
