package kvitui_test

import (
	"slices"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/mod"
)

// groupsOfThree are the groups that are one stop in the Tab order, each of
// three members named One, Two and Three with One chosen. build is given where
// to write the number of the member chosen.
var groupsOfThree = []struct {
	name string
	// along is the key that goes to the next member; chooses says the key
	// chooses that member too.
	along   unison.KeyCode
	chooses bool
	build   func(ui *kvitui.UI, chosen *int) unison.Paneler
}{
	{"segmented control", unison.KeyRight, true, func(ui *kvitui.UI, chosen *int) unison.Paneler {
		names := []string{"One", "Two", "Three"}
		s := kvitui.NewSegmented(ui, "Period", kvitui.Option{Value: "One", Label: "One"},
			kvitui.Option{Value: "Two", Label: "Two"}, kvitui.Option{Value: "Three", Label: "Three"})
		s.OnChoose = func(v string) { *chosen = slices.Index(names, v) }
		return s
	}},
	{"radio group", unison.KeyDown, true, func(ui *kvitui.UI, chosen *int) unison.Paneler {
		names := []string{"One", "Two", "Three"}
		g := kvitui.NewRadioGroup(ui, "Period", kvitui.RadioOption{Value: "One", Label: "One"},
			kvitui.RadioOption{Value: "Two", Label: "Two"}, kvitui.RadioOption{Value: "Three", Label: "Three"})
		g.Current = "One"
		g.OnChoose = func(v string) { *chosen = slices.Index(names, v) }
		return g
	}},
	{"row of tabs", unison.KeyRight, true, func(ui *kvitui.UI, chosen *int) unison.Paneler {
		var tabs []*kvitui.Tab
		var row []unison.Paneler
		for i, name := range []string{"One", "Two", "Three"} {
			tab := kvitui.NewTab(ui, name)
			tab.Selected = i == 0
			tab.OnClick = func() {
				*chosen = i
				for j, o := range tabs {
					o.Selected = j == i
					o.MarkForRedraw()
				}
			}
			tabs, row = append(tabs, tab), append(row, tab)
		}
		return kvitui.Row(ui, kvitui.Px(0), row...)
	}},
	{"settings panes", unison.KeyRight, true, func(ui *kvitui.UI, chosen *int) unison.Paneler {
		pane := func(name, symbol string) kvitui.SettingsPane {
			return kvitui.SettingsPane{Name: name, Symbol: symbol, Content: kvitui.NewLabel(ui, "What "+name+" holds")}
		}
		p := kvitui.NewSettingsPanes(ui, pane("One", "settings"), pane("Two", "bank"), pane("Three", "lock"))
		p.OnShow = func(i int) { *chosen = i }
		return p
	}},
	{"sidebar", unison.KeyDown, false, func(ui *kvitui.UI, chosen *int) unison.Paneler {
		var places []*kvitui.SidebarItem
		var column []unison.Paneler
		for i, name := range []string{"One", "Two", "Three"} {
			it := kvitui.NewSidebarItem(ui, name, "bank")
			it.Selected = i == 0
			it.OnClick = func() {
				*chosen = i
				for j, o := range places {
					o.Selected = j == i
					o.MarkForRedraw()
				}
			}
			places, column = append(places, it), append(column, it)
		}
		return kvitui.Width(ui, kvitui.Px(200), kvitui.Height(ui, kvitui.Px(300), kvitui.NewSidebar(ui, column...)))
	}},
}

// A press on any member of a group gives it the keyboard, so the arrows go on
// from there, and wherever the keyboard is in the group Tab and Shift+Tab
// leave it, past the other members, the one chosen before among them (KEY-9).
func TestAPressInAGroupTakesTheKeyboardThere(t *testing.T) {
	for _, g := range groupsOfThree {
		for _, form := range []kvitui.Form{kvitui.FormWindows, kvitui.FormMac} {
			t.Run(g.name+" in the "+form.String()+" form", func(t *testing.T) {
				chosen := 0
				s := uitest.Open(t, uitest.Options{Form: form}, func(ui *kvitui.UI) unison.Paneler {
					return kvitui.Column(ui, kvitui.SizeSpace, kvitui.NewButton(ui, "Before"), g.build(ui, &chosen), kvitui.NewButton(ui, "After"))
				})
				at := func(what, name string, choice int) {
					t.Helper()
					s.Sync()
					got := "nothing"
					if n := s.Focused(); n != nil {
						got = n.Name
					}
					if got != name || chosen != choice {
						t.Errorf("%s: the keyboard is on %s with member %d chosen, want %s and %d", what, got, chosen, name, choice)
					}
				}
				press := func(name string) {
					s.Screen.Click(s.Named(name).Bounds.Center().Add(s.Window.ContentRect().Point))
				}
				key := func(k unison.KeyCode, m mod.Modifiers) {
					s.Screen.KeyPress(k, m)
					s.Sync()
				}
				press("Three")
				at("after a press on Three", "Three", 2)
				key(unison.KeyTab, mod.Shift)
				at("Shift+Tab from there", "Before", 2)
				key(unison.KeyTab, 0)
				at("Tab back into the group", "Three", 2)
				press("One")
				at("after a press on One", "One", 0)
				key(g.along, 0)
				two := 1
				if !g.chooses {
					two = 0
				}
				at("an arrow from there", "Two", two)
				key(unison.KeyTab, mod.Shift)
				at("Shift+Tab after the arrow", "Before", two)
				key(unison.KeyTab, 0)
				if g.chooses {
					at("Tab back to the chosen member", "Two", 1)
				} else {
					at("Tab back to the chosen member", "One", 0)
				}
				key(unison.KeyTab, 0)
				at("Tab on from there", "After", two)
			})
		}
	}
}
