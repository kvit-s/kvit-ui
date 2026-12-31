package kvitui_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/mod"
	"github.com/richardwilkes/unison/enums/role"
)

// A field takes back what was typed a word at a time, and does it again, with
// nothing set up by the application, which is told of each change.
func TestAFieldUndoesWhatWasTyped(t *testing.T) {
	var field *kvitui.Field
	var told []string
	screen, ui, _ := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		field = kvitui.NewField(ui)
		field.Label = "Payee"
		return []unison.Paneler{kvitui.Left(field)}
	})
	screen.Do(func() {
		field.SetText("Acme")
		field.OnChange = func(s string) { told = append(told, s) }
	})
	screen.Click(screen.PanelCenter(field.Edit()))
	screen.KeyPress(unison.KeyEnd, 0)
	is := func(what, want string) {
		t.Helper()
		if got := field.Text(); got != want {
			t.Errorf("%s left %q, want %q", what, got, want)
		}
	}
	screen.Type(" office supplies")
	told = nil
	screen.KeyPress(unison.KeyZ, mod.Control)
	is("Ctrl+Z", "Acme office ")
	screen.KeyPress(unison.KeyZ, mod.Control)
	is("a second Ctrl+Z", "Acme ")
	screen.KeyPress(unison.KeyY, mod.Control)
	is("Ctrl+Y", "Acme office ")
	screen.KeyPress(unison.KeyZ, mod.Control|mod.Shift)
	is("Ctrl+Shift+Z", "Acme office supplies")
	if want := []string{"Acme office ", "Acme ", "Acme office ", "Acme office supplies"}; !slices.Equal(told, want) {
		t.Errorf("the application was told of %q, want %q", told, want)
	}
	for range 4 {
		screen.KeyPress(unison.KeyBackspace, 0)
	}
	is("four Backspaces", "Acme office supp")
	screen.KeyPress(unison.KeyZ, mod.Control)
	is("Ctrl+Z after them", "Acme office supplies")
	for range 5 {
		screen.KeyPress(unison.KeyZ, mod.Control)
	}
	is("Ctrl+Z to the end", "Acme")
	screen.Do(func() { ui.SetForm(kvitui.FormMac) })
	screen.KeyPress(unison.KeyZ, mod.Command|mod.Shift)
	is("Shift-Cmd-Z on the macOS form", "Acme ")
	screen.KeyPress(unison.KeyZ, mod.Command)
	is("Cmd-Z on the macOS form", "Acme")
}

// The context menu offers Undo once there is something to take back.
func TestAFieldsContextMenuOffersUndo(t *testing.T) {
	var field *kvitui.Field
	screen, _, w := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		field = kvitui.NewField(ui)
		return []unison.Paneler{kvitui.Left(field)}
	})
	lines := func() (out []string) {
		screen.KeyPress(unison.KeyMenu, 0)
		for _, n := range nodes(screen, w, role.MenuItem) {
			out = append(out, n.Name)
		}
		return out
	}
	screen.Click(screen.PanelCenter(field.Edit()))
	if got := lines(); slices.Contains(got, "Undo") {
		t.Errorf("an untouched field's menu is %v", got)
	}
	screen.KeyPress(unison.KeyEscape, 0)
	screen.Type("Rent")
	if got := lines(); len(got) == 0 || got[0] != "Undo" || slices.Contains(got, "Redo") {
		t.Fatalf("after typing the menu is %v", got)
	}
	screen.KeyPress(unison.KeyDown, 0)
	screen.KeyPress(unison.KeyReturn, 0)
	if got := field.Text(); got != "" {
		t.Errorf("the menu's Undo left %q", got)
	}
}

// Text set by the application is not something the reader typed, so Undo does
// not go back past it. Text the application puts in place of what was just
// typed is one step with it, and so is a press on a clear button.
func TestAFieldForgetsUndoWhenTheApplicationFillsIt(t *testing.T) {
	var field *kvitui.Field
	var search *kvitui.SearchField
	screen, _, _ := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		field = kvitui.NewField(ui)
		search = kvitui.NewSearchField(ui)
		return []unison.Paneler{kvitui.Left(field), kvitui.Left(search)}
	})
	screen.Click(screen.PanelCenter(field.Edit()))
	screen.Type("rent")
	screen.Do(func() { field.SetText("rent") })
	screen.KeyPress(unison.KeyZ, mod.Control)
	if got := field.Text(); got != "" {
		t.Errorf("after the application set the same words, Ctrl+Z left %q", got)
	}
	screen.Type("rent")
	screen.Do(func() { field.SetText("Groceries") })
	screen.KeyPress(unison.KeyZ, mod.Control)
	screen.KeyPress(unison.KeyY, mod.Control)
	if got := field.Text(); got != "Groceries" {
		t.Errorf("Ctrl+Z and Ctrl+Y changed the application's words to %q", got)
	}
	screen.Do(func() {
		field.SetText("")
		field.OnChange = func(s string) { field.SetText(strings.ToUpper(s)) }
	})
	screen.Type("gbp")
	if got := field.Text(); got != "GBP" {
		t.Fatalf("the application's capitals are %q", got)
	}
	screen.KeyPress(unison.KeyZ, mod.Control)
	if got := field.Text(); got != "" {
		t.Errorf("Ctrl+Z on words put in capitals left %q", got)
	}
	screen.KeyPress(unison.KeyY, mod.Control)
	if got := field.Text(); got != "GBP" {
		t.Errorf("Ctrl+Y brought back %q", got)
	}

	screen.Click(screen.PanelCenter(search.Edit()))
	screen.Type("coffee")
	screen.KeyPress(unison.KeyEscape, 0)
	if got := search.Text(); got != "" {
		t.Fatalf("Escape left %q in the search field", got)
	}
	screen.KeyPress(unison.KeyZ, mod.Control)
	if got := search.Text(); got != "coffee" {
		t.Errorf("Ctrl+Z after clearing brought back %q", got)
	}
}

// A masked field keeps nothing to go back to, and a read-only one cannot be
// changed by Undo.
func TestAMaskedOrReadOnlyFieldHasNoUndo(t *testing.T) {
	var secret, fixed *kvitui.Field
	screen, _, _ := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		secret, fixed = kvitui.NewField(ui), kvitui.NewField(ui)
		secret.Masked = true
		return []unison.Paneler{kvitui.Left(secret), kvitui.Left(fixed)}
	})
	screen.Click(screen.PanelCenter(secret.Edit()))
	screen.Type("open sesame")
	screen.Do(func() { secret.Masked = false })
	screen.KeyPress(unison.KeyZ, mod.Control)
	if got := secret.Text(); got != "open sesame" {
		t.Errorf("Ctrl+Z took a secret back to %q", got)
	}
	screen.Click(screen.PanelCenter(fixed.Edit()))
	screen.Type("paid")
	screen.Do(func() { fixed.ReadOnly = true })
	screen.KeyPress(unison.KeyZ, mod.Control)
	if got := fixed.Text(); got != "paid" {
		t.Errorf("Ctrl+Z changed a read-only field to %q", got)
	}
}

// managed is a panel with an undo manager of the application's.
type managed struct {
	unison.Panel
	manager *unison.UndoManager
}

func (m *managed) UndoManager() *unison.UndoManager { return m.manager }

// Where a panel around the field has an undo manager, that one is used and the
// field adds nothing to it. The app's own Undo runs once the field has no more
// to take back.
func TestAFieldLeavesUndoToTheApplications(t *testing.T) {
	var inside, plain *kvitui.Field
	around := &managed{manager: unison.NewUndoManager(100, nil)}
	around.Self = around
	undone := 0
	screen, _, w := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		inside, plain = kvitui.NewField(ui), kvitui.NewField(ui)
		around.SetLayout(&unison.FlexLayout{Columns: 1})
		around.AddChild(inside)
		return []unison.Paneler{around, kvitui.Left(plain)}
	})
	screen.Do(func() {
		if err := w.AddCommands(&kvitui.Command{Std: kvitui.StdUndo, Run: func() { undone++ }}); err != nil {
			t.Error(err)
		}
	})
	screen.Click(screen.PanelCenter(inside.Edit()))
	screen.Type("rent")
	if around.manager.CanUndo() || unison.UndoManagerFor(inside.Edit()) != around.manager {
		t.Error("the field did not leave undo to the panel around it")
	}
	screen.Click(screen.PanelCenter(plain.Edit()))
	screen.Type("rent")
	screen.KeyPress(unison.KeyZ, mod.Control)
	if plain.Text() != "" || undone != 0 {
		t.Errorf("the first Ctrl+Z left %q and ran the app's Undo %d times", plain.Text(), undone)
	}
	screen.KeyPress(unison.KeyZ, mod.Control)
	if undone != 1 {
		t.Errorf("the second Ctrl+Z ran the app's Undo %d times", undone)
	}
}
