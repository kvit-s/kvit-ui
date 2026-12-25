package kvitui_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/accessibility"
	"github.com/richardwilkes/unison/enums/role"
)

// keptIn is an interface whose settings are in a file, as an app's are.
func keptIn(t *testing.T, file string) *kvitui.UI {
	t.Helper()
	ui, err := kvitui.New(kvitui.Options{IgnoreDesktop: true, SettingsPath: file, Fonts: sharedFonts(t)})
	if err != nil {
		t.Fatal(err)
	}
	return ui
}

// saved is what the settings file says once what is waiting is written.
func saved(t *testing.T, ui *kvitui.UI) string {
	t.Helper()
	if err := ui.Settings.Flush(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(ui.Settings.Path())
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return string(data)
}

// The look an app sets is the one drawn until the reader chooses; the
// reader's choice then wins over it, is saved, and is there at the next
// start, before the app has set its own (L-7).
func TestTheLookAReaderChoosesIsKept(t *testing.T) {
	file := filepath.Join(t.TempDir(), "ui.json")
	ui := keptIn(t, file)
	ui.SetLook(kvitui.LookWindows)
	if ui.Look() != kvitui.LookWindows || ui.LookChoice() != kvitui.LookNotChosen {
		t.Fatalf("with nothing chosen the app draws in the %s look, chosen %q", ui.Look(), ui.LookChoice())
	}
	if s := saved(t, ui); strings.Contains(s, "interface.look") {
		t.Errorf("the look the app set was saved as the reader's choice: %s", s)
	}

	ui.SetLookChoice(kvitui.LookChoiceKvit)
	if ui.Look() != kvitui.LookKvit {
		t.Errorf("after choosing Kvit's look the app draws in the %s look", ui.Look())
	}
	ui.SetLook(kvitui.LookMac)
	if ui.Look() != kvitui.LookKvit {
		t.Errorf("the app's own look won over the reader's: %s", ui.Look())
	}
	ui.SetLookChoice("thatched")
	if ui.LookChoice() != kvitui.LookChoiceKvit {
		t.Errorf("a choice that is none was taken: %q", ui.LookChoice())
	}
	if s := saved(t, ui); !strings.Contains(s, `"interface.look": "kvit"`) {
		t.Errorf("the choice is not in the file: %s", s)
	}

	again := keptIn(t, file)
	again.SetLook(kvitui.LookWindows)
	if again.Look() != kvitui.LookKvit {
		t.Errorf("at the next start the app draws in the %s look, not the one chosen", again.Look())
	}
	again.SetLookChoice(kvitui.LookChoiceSystem)
	if err := again.Settings.Flush(); err != nil {
		t.Fatal(err)
	}
	if third := keptIn(t, file); third.Look() != kvitui.LookWindows {
		t.Errorf("a saved choice of the system's look draws in the %s look before the app sets its own", third.Look())
	}

	// Forgotten, the app's own look is drawn again and the file has no choice.
	again.SetLookChoice(kvitui.LookNotChosen)
	if s := saved(t, again); again.Look() != kvitui.LookWindows || strings.Contains(s, "interface.look") {
		t.Errorf("with the choice forgotten the look is %s and the file %s", again.Look(), s)
	}
}

// A value in the file that is no choice counts as none, and is left there
// for the version of the app that wrote it.
func TestAnUnknownSavedLookCountsAsNone(t *testing.T) {
	for _, value := range []string{`"thatched"`, `3`, `null`} {
		file := filepath.Join(t.TempDir(), "ui.json")
		if err := os.WriteFile(file, []byte(`{"interface.look": `+value+`}`), 0o600); err != nil {
			t.Fatal(err)
		}
		ui := keptIn(t, file)
		ui.SetLook(kvitui.LookMac)
		if ui.LookChoice() != kvitui.LookNotChosen || ui.Look() != kvitui.LookMac {
			t.Errorf("with %s saved the choice is %q and the look %s", value, ui.LookChoice(), ui.Look())
		}
		if !ui.Settings.Contains("interface.look") {
			t.Errorf("%s was taken out of the file", value)
		}
	}
}

// Where the system has no look of its own there is nothing to choose: no
// row, and a choice saved on another system changes nothing and stays.
func TestLinuxHasNoLookToChoose(t *testing.T) {
	ui, err := kvitui.New(kvitui.Options{Fonts: sharedFonts(t)})
	if err != nil {
		t.Fatal(err)
	}
	has := kvitui.SystemLook() != kvitui.LookKvit
	if ui.CanChooseLook() != has {
		t.Errorf("CanChooseLook is %v on a system whose look is %s", ui.CanChooseLook(), kvitui.SystemLook())
	}
	if row, ok := kvitui.NewLookSetting(ui); ok != has || (row != nil) != has {
		t.Errorf("NewLookSetting gave %v, %v", row, ok)
	}
	if has {
		return
	}
	ui.SetLook(kvitui.LookWindows)
	ui.SetLookChoice(kvitui.LookChoiceSystem)
	if ui.Look() != kvitui.LookWindows || ui.LookChoice() != kvitui.LookChoiceSystem {
		t.Errorf("a choice with nothing to choose left the look %s and the choice %q", ui.Look(), ui.LookChoice())
	}
}

// The row names Kvit's look and the system's, marks the one drawn whatever
// set it, and draws the windows in the one pressed, for the pointer, the
// keyboard and a screen reader.
func TestTheLookSettingChangesTheLook(t *testing.T) {
	for _, c := range []struct {
		form   kvitui.Form
		system kvitui.Look
		name   string
	}{{kvitui.FormWindows, kvitui.LookWindows, "Windows"}, {kvitui.FormMac, kvitui.LookMac, "macOS"}} {
		t.Run(c.name, func(t *testing.T) {
			s := uitest.Open(t, uitest.Options{Form: c.form}, func(ui *kvitui.UI) unison.Paneler {
				row, ok := kvitui.NewLookSetting(ui)
				if !ok {
					t.Fatal("no row")
				}
				return kvitui.Width(ui, kvitui.Px(520), row)
			})
			marked := func() []string {
				var names []string
				for _, n := range s.Nodes(role.Tab) {
					if n.Selected {
						names = append(names, n.Name)
					}
				}
				return names
			}
			drawn := func(what string, look kvitui.Look, names ...string) {
				t.Helper()
				s.Sync()
				if s.UI.Look() != look || !slices.Equal(marked(), names) {
					t.Errorf("%s: drawn in the %s look with %v marked, want %s and %v", what, s.UI.Look(), marked(), look, names)
				}
			}
			s.CheckNamed()
			s.CheckLabels()
			if n := s.Nodes(role.TabList); len(n) != 1 || n[0].Name != "Look" {
				t.Errorf("the choice is announced as %+v", n)
			}
			drawn("at first", kvitui.LookKvit, "Kvit")
			s.Screen.Click(s.Named(c.name).Bounds.Center().Add(s.Window.ContentRect().Point))
			drawn("after a press on "+c.name, c.system, c.name)
			if s.UI.LookChoice() != kvitui.LookChoiceSystem {
				t.Errorf("the choice is %q", s.UI.LookChoice())
			}
			s.Screen.KeyPress(unison.KeyTab, 0)
			s.Screen.KeyPress(unison.KeyLeft, 0)
			drawn("after Left", kvitui.LookKvit, "Kvit")
			s.Screen.PerformAccessibilityAction(accessibility.ActionRequest{Node: s.Named(c.name).ID, Action: accessibility.Press})
			drawn("after a screen reader's press", c.system, c.name)
			// Set elsewhere, as by the gallery's Look menu.
			s.Do(func() { s.UI.SetLookChoice(kvitui.LookNotChosen) })
			drawn("with the choice forgotten", kvitui.LookKvit, "Kvit")
			other := kvitui.LookMac
			if c.system == kvitui.LookMac {
				other = kvitui.LookWindows
			}
			s.SetLook(other)
			drawn("in another system's look", other)
		})
	}
}

// A Mac's settings window takes the height of its pane, so it takes another
// when a setting made in it changes the sizes: the look, or the interface
// size.
func TestTheSettingsWindowFitsItsPaneAfterASettingChangesTheSizes(t *testing.T) {
	screen, ui, _ := windowSession(t, func(*kvitui.UI) []unison.Paneler { return nil })
	var settings *kvitui.SettingsWindow
	screen.Do(func() {
		ui.SetForm(kvitui.FormMac)
		row, _ := kvitui.NewLookSetting(ui)
		settings = kvitui.NewSettingsWindow(ui, kvitui.SettingsPane{Name: "General", Symbol: "settings",
			Content: kvitui.Column(ui, kvitui.Px(0), kvitui.FullWidth(row),
				kvitui.FullWidth(kvitui.NewSettingRow(ui, "Interface size", "", kvitui.NewInterfaceSizeStepper(ui))))})
		if err := settings.Open(); err != nil {
			t.Fatal(err)
		}
	})
	screen.Sync()
	fits := func(what string) {
		t.Helper()
		screen.Sync()
		screen.Do(func() {
			got := settings.Window().ContentRect().Size
			_, want, _ := settings.Panes.Sizes(geom.NewSize(got.Width, 0))
			_, wide, _ := settings.Panes.Sizes(geom.Size{})
			if got.Height != want.Height || got.Width != wide.Width {
				t.Errorf("%s the window is %v and its pane wants %.0f by %.0f", what, got, wide.Width, want.Height)
			}
		})
	}
	fits("opened,")
	for _, change := range []struct {
		what string
		run  func()
	}{
		{"in the Mac look", func() { ui.SetLookChoice(kvitui.LookChoiceSystem) }},
		{"at 20 pixels", func() { ui.Interface.SetFontSize(20) }},
		{"in Kvit's look", func() { ui.SetLookChoice(kvitui.LookChoiceKvit) }},
		{"at 12 pixels", func() { ui.Interface.SetFontSize(12) }},
	} {
		screen.Do(change.run)
		fits(change.what)
	}
}
