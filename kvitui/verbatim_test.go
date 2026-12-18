package kvitui_test

import (
	"slices"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/text"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/mod"
)

// drawnLines are the lines of text the window draws in one frame.
func drawnLines(screen *unison.HeadlessScreen, w *kvitui.Window) []string {
	var lines []string
	screen.Do(func() {
		text.RecordLines(func(l text.DrawnLine) { lines = append(lines, l.Words) })
		w.MarkForRedraw()
	})
	screen.Sync()
	screen.Do(func() { text.RecordLines(nil) })
	return lines
}

// A Verbatim button draws a name the reader gave as they wrote it, and tells
// a screen reader the same words, on both forms; an ordinary button is in
// title case on the macOS form (WRD-6).
func TestAVerbatimButtonKeepsItsWords(t *testing.T) {
	verbatim := func(ui *kvitui.UI, name string) *kvitui.Button {
		b := kvitui.NewButton(ui, kvitui.PlainMenuText(name))
		b.Verbatim = true
		return b
	}
	var column, ampersand, asks, command, ordinary *kvitui.Button
	screen, ui, w := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		column, ampersand, asks = verbatim(ui, "in review"), verbatim(ui, "r&d notes"), verbatim(ui, "summer trip")
		asks.Asks = true
		command = kvitui.NewCommandButton(ui, &kvitui.Command{Name: "winter trip", Run: func() {}})
		command.Verbatim = true
		ordinary = kvitui.NewButton(ui, "Move card")
		return []unison.Paneler{column, ampersand, asks, command, ordinary}
	})
	for _, c := range []struct {
		form     kvitui.Form
		ordinary string
	}{{kvitui.FormWindows, "Move card"}, {kvitui.FormMac, "Move Card"}} {
		screen.Do(func() { ui.SetForm(c.form) })
		screen.Sync()
		drawn := drawnLines(screen, w)
		for _, b := range []struct {
			button *kvitui.Button
			want   string
		}{{column, "in review"}, {ampersand, "r&d notes"}, {asks, "summer trip…"}, {command, "winter trip"}, {ordinary, c.ordinary}} {
			var words string
			screen.Do(func() { words = b.button.Words() })
			if words != b.want {
				t.Errorf("on the %s form the button's words are %q, want %q", c.form, words, b.want)
			}
			if !slices.Contains(drawn, b.want) {
				t.Errorf("on the %s form %q is not drawn; the lines drawn are %q", c.form, b.want, drawn)
			}
			if n := screen.AccessibilityNodeFor(b.button); n == nil || n.Name != b.want {
				t.Errorf("on the %s form a screen reader is told %+v, want the name %q", c.form, n, b.want)
			}
		}
	}
}

// A Verbatim menu button's menu is called by the button's words as written,
// without the doubled "&" that keeps one from being an access key.
func TestAVerbatimMenuButtonNamesItsMenuAsWritten(t *testing.T) {
	var button *kvitui.MenuButton
	screen, ui, w := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		button = kvitui.NewMenuButton(ui, kvitui.PlainMenuText("r&d notes"),
			kvitui.MenuItem{Text: "Open"}, kvitui.MenuItem{Text: "Rename"}, kvitui.MenuItem{Text: "Archive"})
		return []unison.Paneler{kvitui.Left(button)}
	})
	for _, c := range []struct {
		verbatim bool
		want     string
	}{{true, "r&d notes"}, {false, "R&d Notes"}} {
		var titles []string
		screen.Do(func() {
			ui.SetForm(kvitui.FormMac)
			button.Verbatim = c.verbatim
			button.RequestFocus()
		})
		screen.KeyPress(unison.KeySpace, 0)
		screen.Do(func() {
			for _, m := range w.ShownMenus() {
				titles = append(titles, m.Title)
			}
		})
		screen.KeyPress(unison.KeyEscape, 0)
		if !slices.Equal(titles, []string{c.want}) {
			t.Errorf("with Verbatim %v the menus open are called %q, want %q", c.verbatim, titles, c.want)
		}
	}
}

// A Verbatim button takes no access key of kvit-ui's choosing, so the names a
// reader gave do not change the keys of the app's own buttons; one whose
// letter the app chose has it, and Tab reaches them all (KEY-15).
func TestAVerbatimButtonTakesNoLetterFromTheOthers(t *testing.T) {
	var name, chosen, move, archive *kvitui.Button
	opened := 0
	screen, _, w := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		name = kvitui.NewButton(ui, "maybe")
		chosen = kvitui.NewButton(ui, "&Open "+kvitui.PlainMenuText("r&d"))
		chosen.OnClick = func() { opened++ }
		name.Verbatim, chosen.Verbatim = true, true
		move, archive = kvitui.NewButton(ui, "Move card"), kvitui.NewButton(ui, "Archive")
		return []unison.Paneler{name, chosen, move, archive}
	})
	var keys []kvitui.AccessKey
	screen.Do(func() { keys = w.AccessKeys() })
	got := map[*unison.Panel]rune{}
	for _, k := range keys {
		got[k.Panel] = k.Key
	}
	if k, ok := got[name.AsPanel()]; ok {
		t.Errorf("a button naming the reader's own thing was given the access key %q", k)
	}
	if got[chosen.AsPanel()] != 'o' || got[move.AsPanel()] != 'm' || got[archive.AsPanel()] != 'a' {
		t.Errorf("the access keys are %v", keys)
	}
	screen.KeyPress(unison.KeyO, mod.Option)
	if opened != 1 {
		t.Errorf("Alt and the letter the app chose pressed the button %d times", opened)
	}
	screen.Do(func() { archive.RequestFocus() })
	screen.KeyPress(unison.KeyTab, 0)
	var focused bool
	screen.Do(func() { focused = w.CurrentFocus() == name.AsPanel() })
	if !focused {
		t.Error("Tab does not reach the button naming the reader's own thing")
	}
}

// The name of a Kvit program written in lower case on purpose stays so where
// the macOS form writes title case, as in a choice of programs; the words
// beside it are still in title case (WRD-6).
func TestAProgramsLowerCaseNameIsKeptInAChoice(t *testing.T) {
	var programs *kvitui.Segmented
	screen, ui, w := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		programs = kvitui.NewSegmented(ui, "Rules for", kvitui.Option{Value: "all", Label: "Every agent"},
			kvitui.Option{Value: "kvit-coder", Label: "kvit-coder"})
		programs.Current = "all"
		return []unison.Paneler{programs}
	})
	screen.Do(func() { ui.SetForm(kvitui.FormMac) })
	screen.Sync()
	drawn := drawnLines(screen, w)
	var told []string
	for _, n := range screen.AccessibilityTree(w.Window).Nodes {
		told = append(told, n.Name)
	}
	for _, want := range []string{"Every Agent", "kvit-coder"} {
		if !slices.Contains(drawn, want) {
			t.Errorf("%q is not drawn; the lines drawn are %q", want, drawn)
		}
		if !slices.Contains(told, want) {
			t.Errorf("a screen reader is not told %q; it is told %q", want, told)
		}
	}
}
