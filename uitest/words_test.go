package uitest_test

import (
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	kvitui "github.com/kvit-s/kvit-ui"
	"github.com/kvit-s/kvit-ui/uitest"
	"github.com/richardwilkes/unison"
)

// The words of a screen are listed each with what a reviewer needs to judge
// it: its kind, the heading it sits under, its state and what pressing it
// does. Text a person typed is theirs and is left out.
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
		return kvitui.Column(ui, kvitui.SizeSpace, kvitui.NewSectionHeading(ui, "Statements"), field,
			kvitui.Left(importer), kvitui.Left(export), kvitui.Left(refresh))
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
	if importer.Kind != "Button" || importer.Under != "Statements" {
		t.Errorf("Import is a %q under %q", importer.Kind, importer.Under)
	}
	if !strings.Contains(importer.Does, "uitest/words_test.go:") {
		t.Errorf("Import does %q, which does not say where its handler is", importer.Does)
	}
	export := find("Export", "")
	if !slices.Contains(export.State, "disabled") || export.Does != "" {
		t.Errorf("Export is %v and does %q", export.State, export.Does)
	}
	find("Nothing to export yet.", "tooltip")
	find("Search statements", "placeholder")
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
	if !strings.Contains(string(table), `| Import |  | Button | under "Statements" |  | runs uitest/words_test.go:`) {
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
}
