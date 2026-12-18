package kvitui_test

import (
	"slices"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/accessibility"
	"github.com/richardwilkes/unison/enums/role"
)

// A menu that opens from a control does not draw its title, which only a
// screen reader is told, and the title is often a name the reader gave: it is
// told as the caller wrote it on both forms, whichever way the menu opens
// (WRD-6).
func TestAMenusTitleIsToldAsWritten(t *testing.T) {
	lines := []kvitui.MenuItem{{Text: "Rename account"}, {Text: "Archive account"}}
	var more, row *kvitui.Button
	var connection *kvitui.Select
	screen, ui, w := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		more = kvitui.NewButton(ui, "More")
		row = kvitui.NewButton(ui, "Open account")
		ui.SetContextMenu(row, func(geom.Point) (string, []kvitui.MenuItem) { return "holiday fund", lines })
		connection = kvitui.NewSelect(ui, "Connection for joint savings", kvitui.Option{Value: "1", Label: "my bank"})
		return []unison.Paneler{more, row, connection}
	})
	for _, form := range []kvitui.Form{kvitui.FormWindows, kvitui.FormMac} {
		for _, c := range []struct {
			how, want, line string
			open            func()
		}{
			{"ShowMenu", "joint savings", "Rename account", func() { screen.Do(func() { ui.ShowMenu(more, "joint savings", lines) }) }},
			{"ShowMenuAt", "r&d budget", "Rename account", func() {
				screen.Do(func() { ui.ShowMenuAt(more, geom.NewRect(0, 0, 10, 10), "r&d budget", lines) })
			}},
			{"SetContextMenu", "holiday fund", "Rename account", func() {
				screen.Do(func() { row.RequestFocus() })
				screen.KeyPress(unison.KeyMenu, 0)
			}},
			{"a Select's list", "Connection for joint savings", "my bank", func() {
				screen.Do(func() { connection.RequestFocus() })
				screen.KeyPress(unison.KeySpace, 0)
			}},
		} {
			screen.Do(func() { ui.SetForm(form) })
			screen.Sync()
			c.open()
			screen.Sync()
			if got := nodeNames(nodes(screen, w, role.Menu)); !slices.Equal(got, []string{c.want}) {
				t.Errorf("on the %s form a screen reader is told the menus %q from %s, want %q", form, got, c.how, c.want)
			}
			// The lines are in the form's case still, but for a select's
			// options, which are the reader's own things.
			line := c.line
			if form == kvitui.FormMac && line == "Rename account" {
				line = "Rename Account"
			}
			if got := nodeNames(nodes(screen, w, role.MenuItem)); !slices.Contains(got, line) {
				t.Errorf("on the %s form the lines from %s are %q, want %q among them", form, c.how, got, line)
			}
			screen.KeyPress(unison.KeyEscape, 0)
			screen.Sync()
		}
	}
}

// The titles of a menu bar are the app's words and are drawn, so the macOS
// form has them in title case: in the bar kvit-ui draws, to a screen reader,
// as the name of the menu that opens, and in the system's menu bar. The app
// menu's is the app's name, which stays as it is (WRD-6).
func TestAMenuBarsTitlesAreInTheFormsCase(t *testing.T) {
	var bar *kvitui.MenuBar
	screen, ui, w := windowSession(t, func(*kvitui.UI) []unison.Paneler { return nil })
	screen.Do(func() {
		ui.AppName = "kvit accounts"
		bar = kvitui.NewMenuBar(ui).
			Add(&kvitui.Command{Std: kvitui.StdUndo, Run: func() {}}).
			AddMenu("&Bank statement", kvitui.MenuItem{Text: "Import"})
		w.SetMenuBar(bar)
	})
	for _, c := range []struct {
		form        kvitui.Form
		own         string
		want, leave []string
	}{
		{kvitui.FormWindows, "Bank statement", []string{"Edit", "Bank statement"}, nil},
		{kvitui.FormMac, "Bank Statement", []string{"kvit accounts", "Edit", "Bank Statement"}, []string{"Bank statement"}},
	} {
		screen.Do(func() { ui.SetForm(c.form) })
		screen.Sync()
		drawn := drawnLines(screen, w)
		told := nodeNames(nodes(screen, w, role.MenuItem))
		for _, title := range c.want {
			if !slices.Contains(drawn, title) {
				t.Errorf("on the %s form the bar does not draw %q; the lines drawn are %q", c.form, title, drawn)
			}
			if !slices.Contains(told, title) {
				t.Errorf("on the %s form a screen reader is told the titles %q, want %q among them", c.form, told, title)
			}
		}
		for _, title := range c.leave {
			if slices.Contains(drawn, title) || slices.Contains(told, title) {
				t.Errorf("on the %s form %q is drawn or told: drawn %q, told %q", c.form, title, drawn, told)
			}
		}
		screen.Do(func() { bar.OpenMenu(menuIndex(t, bar, "Bank statement")) })
		screen.Sync()
		if got := nodeNames(nodes(screen, w, role.Menu)); !slices.Equal(got, []string{c.own}) {
			t.Errorf("on the %s form the bar's open menu is called %q, want %q", c.form, got, c.own)
		}
		screen.KeyPress(unison.KeyEscape, 0)
		screen.Sync()
	}
	var system []string
	screen.Do(func() { system = kvitui.NativeBarTitles(bar, w) })
	if want := []string{"Edit", "Bank Statement"}; !slices.Equal(system[:min(2, len(system))], want) {
		t.Errorf("the system's menu bar has the menus %q, want %q first", system, want)
	}
}

// nodeNames are what a screen reader calls each node.
func nodeNames(list []*accessibility.Node) []string {
	var out []string
	for _, n := range list {
		out = append(out, n.Name)
	}
	return out
}
