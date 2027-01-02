package kvitui_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui"

	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
)

// openedMenus records the menus a Mac would be asked to open while the test
// runs, and returns what takes the one menu opened since it was last asked.
func openedMenus(t *testing.T) (last func(what string) kvitui.SystemMenu) {
	t.Helper()
	var opened []kvitui.SystemMenu
	t.Cleanup(kvitui.SetSystemMenus(func(m kvitui.SystemMenu) { opened = append(opened, m) }))
	return func(what string) kvitui.SystemMenu {
		t.Helper()
		got := opened
		opened = nil
		if len(got) != 1 {
			t.Fatalf("%s asked for %d menus, want 1", what, len(got))
		}
		if m := got[0]; m.Line < 0 || m.Line >= len(m.Lines) {
			t.Errorf("%s asked for line %d of %q: a Mac opens a menu only at a line it has", what, m.Line, m.Lines)
		}
		return got[0]
	}
}

// On a Mac a menu opens only when it is given the index of a line it has, so
// every menu a control opens names one.
func TestEveryMenuOnAMacOpensAtALineItHas(t *testing.T) {
	last := openedMenus(t)
	var button *kvitui.Button
	var menuButton *kvitui.MenuButton
	var chosen, plain, unchosen, commands *kvitui.Select
	var status *kvitui.Label
	var table *kvitui.Table
	options := []kvitui.Option{{Value: "a", Label: "Checking"}, {Value: "b", Label: "Savings"}, {Value: "c", Label: "Travel"}}
	screen, ui, w := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		button = kvitui.NewButton(ui, "Add")
		menuButton = kvitui.NewMenuButton(ui, "Export", kvitui.MenuItem{Text: "Statement"}, kvitui.MenuItem{Text: "Table"})
		chosen = kvitui.NewSelect(ui, "Account", options...)
		chosen.Current = "c"
		plain = kvitui.NewSelect(ui, "Row account", options...)
		plain.Plain, plain.Current = true, "b"
		unchosen = kvitui.NewSelect(ui, "Other account", options...)
		unchosen.Current = ""
		commands = kvitui.NewSelect(ui, "No account")
		commands.Commands = []kvitui.MenuItem{{Text: "Add account", Asks: true}}
		status = kvitui.NewLabel(ui, "Balance")
		ui.SetContextMenu(status, func(geom.Point) (string, []kvitui.MenuItem) {
			return "Balance", []kvitui.MenuItem{{Text: "Show details"}, {Text: "Hide"}}
		})
		table = kvitui.NewTable(ui, kvitui.NewBenchmarkTableModel(4))
		return []unison.Paneler{kvitui.Left(button), kvitui.Left(menuButton), chosen, plain, unchosen, commands, status,
			kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(200), table))}
	})
	root := func(p unison.Paneler) (r geom.Rect) {
		screen.Do(func() { r = p.AsPanel().RectToRoot(p.AsPanel().ContentRect(true)) })
		return r
	}
	// below checks that a menu opens at its first line, clear of what opened it.
	below := func(what string, m kvitui.SystemMenu, bottom float32) {
		t.Helper()
		if m.Line != 0 || m.Where.Y < bottom {
			t.Errorf("%s opens at line %d, %v, want the first line, below %v", what, m.Line, m.Where, bottom)
		}
	}

	screen.Do(func() {
		ui.ShowMenu(button, "Add", []kvitui.MenuItem{{Text: "New project"}, {Text: "Add folder"}})
	})
	below("a plain menu", last("a plain menu"), root(button).Bottom())

	screen.Do(func() {
		ui.ShowMenu(button, "Move", []kvitui.MenuItem{
			{Text: "Accounts", Items: []kvitui.MenuItem{{Text: "Checking"}}},
			{Text: "Projects", Items: []kvitui.MenuItem{{Text: "Garden"}, {Text: "Kitchen"}}},
		})
	})
	below("a menu of submenus", last("a menu of submenus"), root(button).Bottom())

	// A ticked line is where a select's list opens, and no other menu.
	screen.Do(func() {
		ui.ShowMenu(button, "Sort", []kvitui.MenuItem{{Text: "By name"}, {Text: "By date", Radio: true, Checked: true}})
	})
	below("a menu with a ticked line", last("a menu with a ticked line"), root(button).Bottom())

	screen.Click(screen.PanelCenter(menuButton))
	below("a menu button", last("a menu button"), root(menuButton).Bottom())

	at := screen.PanelPoint(status, geom.NewPoint(5, 5))
	screen.ClickWith(at, unison.ButtonRight, 0)
	below("a context menu", last("a context menu"), root(status).Y+5)

	at = screen.PanelPoint(table, geom.NewPoint(20, 10))
	screen.ClickWith(at, unison.ButtonRight, 0)
	m := last("a table header's menu")
	below("a table header's menu", m, at.Y)
	if !slices.Contains(m.Lines, "Hide column") {
		t.Errorf("a right-click on the header opened %q", m.Lines)
	}

	for _, c := range []struct {
		what string
		sel  *kvitui.Select
		line int
	}{
		{"a select with a choice", chosen, 2},
		{"a plain select with a choice", plain, 1},
		{"a select without a choice", unchosen, 0},
		{"a select with only a command", commands, 0},
	} {
		screen.Click(screen.PanelCenter(c.sel))
		m := last(c.what)
		if want := root(c.sel); m.Line != c.line || m.Where != want {
			t.Errorf("%s opens at line %d of %q, over %v, want line %d over %v", c.what, m.Line, m.Lines, m.Where, c.line, want)
		}
	}
	if n := len(w.Popups()); n != 0 {
		t.Errorf("kvit-ui drew %d menus of its own as well", n)
	}
}

// A menu with nothing in it opens nothing on a Mac.
func TestAnEmptyMenuOpensNothingOnAMac(t *testing.T) {
	opened := 0
	t.Cleanup(kvitui.SetSystemMenus(func(kvitui.SystemMenu) { opened++ }))
	var button *kvitui.Button
	screen, ui, _ := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		button = kvitui.NewButton(ui, "Add")
		return []unison.Paneler{kvitui.Left(button)}
	})
	screen.Do(func() { ui.ShowMenu(button, "Add", nil)() })
	if opened != 0 {
		t.Errorf("an empty menu was opened %d times", opened)
	}
}

// A button near the foot of a Mac's screen opens its menu above it, where the
// whole menu has room, and a menu with room on neither side is moved up.
func TestAMenuOnAMacKeepsToTheScreen(t *testing.T) {
	last := openedMenus(t)
	var button *kvitui.Button
	screen, ui, w := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		button = kvitui.NewButton(ui, "Add")
		return []unison.Paneler{kvitui.Left(button)}
	})
	var usable, at geom.Rect
	// place moves the window so that the button's top is y down the screen.
	place := func(y float32) {
		screen.Do(func() {
			usable = unison.PrimaryDisplay().Usable
			at = button.RectToRoot(button.ContentRect(true))
			r := w.Window.ContentRect()
			w.Window.SetContentRect(geom.NewRect(r.X, y-at.Y, r.Width, r.Height))
		})
		screen.Sync()
		screen.Do(func() { usable.Point = usable.Point.Sub(w.Window.ContentRect().Point) })
	}
	show := func(lines int) kvitui.SystemMenu {
		screen.Do(func() { ui.ShowMenu(button, "Projects", longMenuItems(lines)) })
		return last(fmt.Sprintf("a menu of %d lines", lines))
	}

	place(960)
	if m := show(3); m.Line != 2 || m.Where.Bottom() > at.Y {
		t.Errorf("at the foot of the screen the menu opens at line %d, %v, want its last line above %v", m.Line, m.Where, at)
	}
	// The line over the rectangle is as tall as it, and the others follow.
	foot := func(m kvitui.SystemMenu) float32 { return m.Where.Y + float32(len(m.Lines))*m.Where.Height }
	place(500)
	m := show(30)
	if m.Line != 0 || foot(m) > usable.Bottom() || m.Where.Y < usable.Y {
		t.Errorf("a menu with room on neither side opens at line %d, %v, and ends at %v of %v", m.Line, m.Where, foot(m), usable)
	}
	// Taller than the screen, it starts at the top and the system scrolls it.
	if m = show(80); m.Line != 0 || m.Where.Y < usable.Y || m.Where.Y > usable.Y+m.Where.Height {
		t.Errorf("a menu taller than the screen opens at line %d, %v, want the top of %v", m.Line, m.Where, usable)
	}
	if want := []string{"Project 01", "Project 02"}; !slices.Equal(m.Lines[:2], want) {
		t.Errorf("the menu's first lines are %q, want %q", m.Lines[:2], want)
	}
}
