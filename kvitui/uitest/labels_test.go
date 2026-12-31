package uitest_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/role"
)

// found reports whether a problem of a rule mentioning a word was found.
func found(problems []uitest.Problem, rule, word string) bool {
	for _, p := range problems {
		if p.Rule == rule && strings.Contains(p.String(), word) {
			return true
		}
	}
	return false
}

// The label checks find each kind of problem planted on a screen, in the
// form it belongs to, and pass a screen written by the rules.
func TestTheLabelChecksFindWhatIsPlanted(t *testing.T) {
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		article := kvitui.NewButton(ui, "Delete the file")
		letter := kvitui.NewButton(ui, "B")
		colon := kvitui.NewButton(ui, "Export:")
		titled := kvitui.NewButton(ui, "Show All Columns")
		disabled := kvitui.NewButton(ui, "Archive")
		disabled.SetEnabled(false)
		busy := kvitui.NewButton(ui, "Save")
		busy.Busy, busy.BusyText = true, "Working…"
		search := kvitui.NewSearchField(ui)
		good := kvitui.NewButton(ui, "Export statement")
		return kvitui.Column(ui, kvitui.SizeSpace, article, letter, colon, titled, disabled, busy, search, good)
	})
	var problems []uitest.Problem
	s.Do(func() {
		d := kvitui.NewDialog(s.UI, "Error")
		d.ConfirmText = "Confirm"
		d.Open(s.Window)
	})
	s.Sync()
	s.Do(func() { problems = uitest.Labels(s.Window) })
	for _, want := range [][2]string{
		{"WRD-3", "Delete the file"}, {"CMD-22", `"B"`}, {"WRD-19", "Export:"}, {"WRD-6", "Show All Columns"},
		{"CTL-8", "Archive"}, {"WRD-25", "Working"}, {"CTL-15", "search field"}, {"WRD-7", "Confirm"}, {"MSG-4", "Error"},
	} {
		if !found(problems, want[0], want[1]) {
			t.Errorf("the checks missed %s on %s", want[0], want[1])
		}
	}
	for _, p := range problems {
		if strings.Contains(p.String(), "Export statement") {
			t.Errorf("a label written by the rules was reported: %s", p)
		}
	}
	// On the macOS form a sentence-case label written by hand is not title
	// case, which kvit-ui gives every button it draws, so only the dialog's
	// words and the planted labels are reported.
	s.SetForm(kvitui.FormMac)
	s.Do(func() { problems = uitest.Labels(s.Window) })
	if found(problems, "WRD-6", "Export Statement") {
		t.Error("on the macOS form a button kvit-ui wrote in title case was reported")
	}
}

// "Not now", a dialog's safe button (WIN-3), needs no verb on either form,
// while other labels starting with "not" do.
func TestNotNowNeedsNoVerb(t *testing.T) {
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		return kvitui.Column(ui, kvitui.SizeSpace, kvitui.NewButton(ui, "Not now"), kvitui.NewButton(ui, "Not today"))
	})
	for _, form := range []kvitui.Form{kvitui.FormWindows, kvitui.FormMac} {
		s.SetForm(form)
		var problems []uitest.Problem
		s.Do(func() { problems = uitest.Labels(s.Window) })
		if found(problems, "WRD-1", "Not now") || found(problems, "WRD-1", "Not Now") {
			t.Errorf("on the %s form Not now was reported", form)
		}
		if !found(problems, "WRD-1", "Not today") && !found(problems, "WRD-1", "Not Today") {
			t.Errorf("on the %s form Not today was not reported", form)
		}
	}
}

// Each destructive line has nothing but destructive lines after it (CMD-23):
// one further up is found though the last line is destructive too.
func TestADestructiveLineAmongOthersIsFound(t *testing.T) {
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler { return kvitui.NewButton(ui, "Import") })
	check := func(lines ...kvitui.MenuItem) []uitest.Problem {
		var problems []uitest.Problem
		s.Do(func() {
			s.Window.SetMenuBar(kvitui.NewMenuBar(s.UI).AddMenu("Statement", lines...))
			problems = uitest.Labels(s.Window)
		})
		return problems
	}
	remove, erase := kvitui.MenuItem{Text: "Remove statement", Danger: true}, kvitui.MenuItem{Text: "Erase history", Danger: true}
	line, sep := kvitui.MenuItem{Text: "Export statement"}, kvitui.MenuItem{Separator: true}
	if !found(check(remove, line, sep, erase), "CMD-23", "Remove statement") {
		t.Error("a destructive line above a plain one was not found")
	}
	if problems := check(line, sep, remove, erase); found(problems, "CMD-23", "") {
		t.Errorf("destructive lines at the end were reported: %v", problems)
	}
}

// A context menu may have a submenu on both forms, one level deep (CMD-12).
func TestAContextMenuMayHaveASubmenu(t *testing.T) {
	var row *kvitui.Button
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		row = kvitui.NewButton(ui, "Open")
		return row
	})
	into := []kvitui.MenuItem{{Text: "2026", Verbatim: true}}
	deeper := []kvitui.MenuItem{{Text: "Archive", Items: []kvitui.MenuItem{{Text: "2025", Verbatim: true}}}}
	for _, form := range []kvitui.Form{kvitui.FormWindows, kvitui.FormMac} {
		s.SetForm(form)
		for _, c := range []struct {
			items []kvitui.MenuItem
			want  bool
		}{{into, false}, {deeper, true}} {
			var problems []uitest.Problem
			s.Do(func() {
				s.UI.SetContextMenu(row, func(geom.Point) (string, []kvitui.MenuItem) {
					return "Statement", []kvitui.MenuItem{{Text: "Move to", Items: c.items}}
				})
				row.Focus()
			})
			s.Screen.KeyPress(unison.KeyMenu, 0)
			s.Do(func() { problems = uitest.Labels(s.Window) })
			s.Screen.KeyPress(unison.KeyEscape, 0)
			if got := found(problems, "CMD-12", ""); got != c.want {
				t.Errorf("on the %s form a submenu of %d levels is reported: %v", form, map[bool]int{false: 1, true: 2}[c.want], got)
			}
		}
	}
}

// A Verbatim button's words are a name the reader gave, so they are not
// checked as a command's, on a page or in a dialog, where two names may
// differ only in their capitals. What is not about the words still is: a
// disabled button that does not say why, two primary buttons in one region
// and an explanation that repeats the words.
func TestTheLabelChecksLeaveAVerbatimButtonsWordsAlone(t *testing.T) {
	names := []string{"in review", "In Review", "QA", "#docs", "+ later", "Paste", "Help", "Apply", "Cancel",
		"a list of things to look at before the summer trip", "waiting:", "Sam's own note"}
	build := func(ui *kvitui.UI, verbatim bool) *unison.Panel {
		var buttons []unison.Paneler
		for _, name := range names {
			b := kvitui.NewButton(ui, kvitui.PlainMenuText(name))
			b.Verbatim = verbatim
			buttons = append(buttons, b)
		}
		return kvitui.Column(ui, kvitui.SizeSpace, buttons...)
	}
	appSource(t, `package app

var example = "Sam's own note"
`)
	for _, form := range []kvitui.Form{kvitui.FormWindows, kvitui.FormMac} {
		for _, verbatim := range []bool{true, false} {
			s := uitest.Open(t, uitest.Options{Form: form}, func(ui *kvitui.UI) unison.Paneler { return build(ui, verbatim) })
			var problems []uitest.Problem
			s.Do(func() {
				// An Edit menu, beside which a Paste button is a second place
				// for one command.
				s.Window.SetMenuBar(kvitui.NewMenuBar(s.UI).Add(&kvitui.Command{Std: kvitui.StdUndo, Run: func() {}}))
				problems = uitest.Labels(s.Window)
			})
			screen := s.Collect("names")
			if verbatim {
				if len(problems) > 0 {
					t.Errorf("on the %s form names the reader gave were reported: %v", form, problems)
				}
				if found(uitest.App(screen), "CON-1", "in review") {
					t.Errorf("on the %s form two of the reader's names were reported as one command", form)
				}
			} else {
				// The same words on ordinary buttons break the rules.
				for _, want := range [][2]string{{"WRD-1", `"#`}, {"CMD-22", "QA"}, {"WRD-2", "11 words"}, {"WRD-15", "Sam's own"},
					{"WIN-23", "Apply"}, {"HLP-6", "Help"}, {"CMD-21", "Paste"}} {
					if !found(problems, want[0], want[1]) {
						t.Errorf("on the %s form the checks missed %s on %s: %v", form, want[0], want[1], problems)
					}
				}
				if form == kvitui.FormWindows && (!found(problems, "WRD-6", "In Review") || !found(uitest.App(screen), "CON-1", "in review")) {
					t.Errorf("the checks missed the capitals of In Review: %v", problems)
				}
			}
			if verbatim {
				s.Do(func() {
					d := kvitui.NewDialog(s.UI, "Card details", build(s.UI, true))
					d.ConfirmText = "Save"
					d.Open(s.Window)
				})
				s.Sync()
				s.Do(func() { problems = uitest.Labels(s.Window) })
				if len(problems) > 0 {
					t.Errorf("on the %s form names in a dialog were reported: %v", form, problems)
				}
			}
			// One headless screen runs at a time.
			s.Screen.Stop()
		}
	}

	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		var buttons []unison.Paneler
		for _, name := range []string{"in review", "done", "to do"} {
			b := kvitui.NewButton(ui, name)
			b.Verbatim = true
			buttons = append(buttons, b)
		}
		disabled, first, second := buttons[0].(*kvitui.Button), buttons[1].(*kvitui.Button), buttons[2].(*kvitui.Button)
		disabled.SetEnabled(false)
		first.Form, second.Form = kvitui.ButtonPrimary, kvitui.ButtonPrimary
		second.Explanation = "To do."
		return kvitui.Column(ui, kvitui.SizeSpace, buttons...)
	})
	var problems []uitest.Problem
	s.Do(func() { problems = uitest.Labels(s.Window) })
	for _, want := range [][2]string{{"CTL-8", "in review"}, {"CTL-1", "2 primary buttons"}, {"WRD-13", "to do"}} {
		if !found(problems, want[0], want[1]) {
			t.Errorf("the checks missed %s on %s: %v", want[0], want[1], problems)
		}
	}
	if len(problems) != 3 {
		t.Errorf("found %d problems, want 3: %v", len(problems), problems)
	}
}

// On the macOS form a button's words are in title case and a symbol
// button's name in sentence case, as Apple writes a tooltip, so a button and
// a symbol button for one command are not one command written two ways.
func TestTheAppChecksTakeTheMacFormsCases(t *testing.T) {
	s := uitest.Open(t, uitest.Options{Form: kvitui.FormMac}, func(ui *kvitui.UI) unison.Paneler {
		return kvitui.Column(ui, kvitui.SizeSpace, kvitui.NewButton(ui, "Add agent"),
			kvitui.NewIconButton(ui, "plus", "Add agent"))
	})
	if problems := uitest.App(s.Collect("agents")); found(problems, "CON-1", "add agent") {
		t.Errorf("a button and a symbol button for one command were reported: %v", problems)
	}
}

// The whole-app checks find one command written two ways, one symbol with
// two meanings, one key for two commands, a standard command made by hand
// and a command on no surface.
func TestTheAppChecksFindWhatIsPlanted(t *testing.T) {
	run := func() {}
	var screens []uitest.Screen
	for i, build := range []func(ui *kvitui.UI) unison.Paneler{
		func(ui *kvitui.UI) unison.Paneler {
			capture := &kvitui.Command{Name: "Quick capture", Asks: true, Shortcut: kvitui.Keys(unison.KeyK, kvitui.ModPrimary), Run: run}
			archive := kvitui.NewIconButton(ui, "close", "Archive")
			closing := kvitui.NewIconButton(ui, "close", "Close")
			return kvitui.Column(ui, kvitui.SizeSpace, kvitui.NewCommandButton(ui, capture), archive, closing)
		},
		func(ui *kvitui.UI) unison.Paneler {
			note := &kvitui.Command{Name: "Quick capture note", Shortcut: kvitui.Keys(unison.KeyK, kvitui.ModPrimary), Run: run}
			save := &kvitui.Command{Name: "Save", Run: run}
			other := kvitui.NewButton(ui, "Quick Capture")
			return kvitui.Column(ui, kvitui.SizeSpace, kvitui.NewCommandButton(ui, note), kvitui.NewCommandButton(ui, save), other)
		},
	} {
		s := uitest.Open(t, uitest.Options{}, build)
		screens = append(screens, s.Collect([]string{"capture", "notes"}[i]))
		// One headless screen runs at a time.
		s.Screen.Stop()
	}
	problems := uitest.App(screens...)
	for _, want := range [][2]string{
		{"CON-1", "quick capture"}, {"CON-2", "close"}, {"KEY-5", "Ctrl+K"}, {"KEY-2", "Save"}, {"CMD-1", "Quick capture"},
	} {
		if !found(problems, want[0], want[1]) {
			t.Errorf("the checks missed %s on %s: %v", want[0], want[1], problems)
		}
	}
}

// A switch on a key, read once on and once off on the macOS form, is one
// command, though its menu line says Show in one state and Hide in the other.
func TestTheAppChecksTakeASwitchsTwoWordsAsOneCommand(t *testing.T) {
	on := false
	pane := &kvitui.Command{Name: "Ask pane", TurnOn: "Show Ask pane", TurnOff: "Hide Ask pane",
		Checked: func() bool { return on }, Shortcut: kvitui.Keys(unison.KeyJ, kvitui.ModPrimary), Run: func() { on = !on }}
	s := uitest.Open(t, uitest.Options{Form: kvitui.FormMac}, func(ui *kvitui.UI) unison.Paneler {
		return kvitui.Column(ui, kvitui.SizeSpace, kvitui.NewCommandButton(ui, pane))
	})
	closed := s.Collect("closed")
	on = true
	open := s.Collect("open")
	if problems := uitest.App(closed, open); found(problems, "KEY-5", "J") || found(problems, "CON-1", "pane") {
		t.Errorf("one switch was reported as two commands: %v", problems)
	}
}

// A help link is worded as a whole question, never generically; the macOS
// form has one help button to a window; a generic Help button is reported;
// and the whole-app checks report a topic the app does not ship (HLP-6).
func TestTheHelpChecksFindWhatIsPlanted(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "budgets.html"), []byte(`<h2 id="rollover">Rolling over</h2>`), 0o644); err != nil {
		t.Fatal(err)
	}
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		ui.HelpRoot = root
		return kvitui.Column(ui, kvitui.SizeSpace,
			kvitui.NewHelpLink(ui, "budgets#rollover", "How does a budget roll over?"),
			kvitui.NewHelpLink(ui, "budgets#carry", "Learn more about budgets"),
			kvitui.NewHelpLink(ui, "goals", "What is a goal?!"),
			kvitui.NewButton(ui, "Help"))
	})
	var problems []uitest.Problem
	s.Do(func() { problems = uitest.Labels(s.Window) })
	for _, want := range [][2]string{
		{"HLP-6", "Learn more about budgets"}, {"HLP-6", "What is a goal?!"}, {"HLP-6", `button "Help"`},
	} {
		if !found(problems, want[0], want[1]) {
			t.Errorf("the checks missed %s on %s: %v", want[0], want[1], problems)
		}
	}
	if found(problems, "HLP-6", "How does a budget roll over?") || found(problems, "HLP-6", "help buttons") {
		t.Errorf("on the Windows form a good help link, or the count of help buttons, was reported: %v", problems)
	}
	s.SetForm(kvitui.FormMac)
	s.Do(func() { problems = uitest.Labels(s.Window) })
	if !found(problems, "HLP-6", "3 help buttons") {
		t.Errorf("on the macOS form three help buttons in one window were not reported: %v", problems)
	}
	app := uitest.App(s.Collect("budgets"))
	for _, want := range []string{"carry", "goals"} {
		if !found(app, "HLP-6", want) {
			t.Errorf("the app checks missed the topic %q that is not shipped: %v", want, app)
		}
	}
	if found(app, "HLP-6", "rollover") {
		t.Errorf("a shipped topic was reported: %v", app)
	}
}

// reversed lays its children out in the opposite order to the Tab order:
// the last child first, down a column or along a row.
type reversed struct{ row bool }

func (l reversed) LayoutSizes(target *unison.Panel, _ geom.Size) (minSize, prefSize, maxSize geom.Size) {
	var size geom.Size
	for _, c := range target.Children() {
		_, p, _ := c.Sizes(geom.Size{})
		if l.row {
			size.Width += p.Width
			size.Height = max(size.Height, p.Height)
		} else {
			size.Height += p.Height
			size.Width = max(size.Width, p.Width)
		}
	}
	return size, size, size
}

func (l reversed) PerformLayout(target *unison.Panel) {
	var at float32
	kids := target.Children()
	for i := len(kids) - 1; i >= 0; i-- {
		_, p, _ := kids[i].Sizes(geom.Size{})
		if l.row {
			kids[i].SetFrameRect(geom.NewRect(at, 0, p.Width, p.Height))
			at += p.Width
		} else {
			kids[i].SetFrameRect(geom.NewRect(0, at, p.Width, p.Height))
			at += p.Height
		}
	}
}

// Tab going back up a column or back along a row is reported; two columns
// read one after the other, and a dialog's help after its buttons, are not
// (KEY-9).
func TestTheTabOrderCheckFollowsTheReadingOrder(t *testing.T) {
	group := func(ui *kvitui.UI, row bool, words ...string) unison.Paneler {
		p := unison.NewPanel()
		p.SetLayout(reversed{row})
		for _, w := range words {
			p.AddChild(kvitui.NewButton(ui, w))
		}
		return kvitui.Left(p)
	}
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		columns := kvitui.Row(ui, kvitui.SizeSpace,
			kvitui.Column(ui, kvitui.SizeSpace, kvitui.NewButton(ui, "Add account"), kvitui.NewButton(ui, "Import file")),
			kvitui.Column(ui, kvitui.SizeSpace, kvitui.NewButton(ui, "Export ledger"), kvitui.NewButton(ui, "Print report")))
		return kvitui.Column(ui, kvitui.SizeSpace, columns,
			group(ui, false, "Open budget", "Close budget"),
			group(ui, true, "Archive note", "Restore note"))
	})
	var problems []uitest.Problem
	s.Do(func() { problems = uitest.Labels(s.Window) })
	for _, want := range []string{`button "Close budget": Tab goes back up`, `button "Restore note": Tab goes back to the left`} {
		if !found(problems, "KEY-9", want) {
			t.Errorf("the check missed %s: %v", want, problems)
		}
	}
	for _, p := range problems {
		if p.Rule == "KEY-9" && (strings.Contains(p.Where, "Export ledger") || strings.Contains(p.Where, "Print report")) {
			t.Errorf("the second column was reported: %s", p)
		}
	}
	for _, form := range []kvitui.Form{kvitui.FormWindows, kvitui.FormMac} {
		s.SetForm(form)
		s.Do(func() {
			d := kvitui.NewDialog(s.UI, "Roll the budget over?")
			d.ConfirmText, d.OtherText = "Roll over", "Start empty"
			d.Help = kvitui.NewHelpLink(s.UI, "budgets#rollover", "How does a budget roll over?")
			d.Open(s.Window)
		})
		s.Sync()
		s.Do(func() { problems = uitest.Labels(s.Window) })
		if found(problems, "KEY-9", "") {
			t.Errorf("on the %s form a dialog with help was reported: %v", form, problems)
		}
		s.Screen.KeyPress(unison.KeyEscape, 0)
		s.Sync()
	}
}

// scrolledToFoot lays its children out in a column read at its foot, as a
// scroll view shows a list scrolled to its end: only the last child is in
// sight, and the ones before it are above the panel.
type scrolledToFoot struct{}

func (scrolledToFoot) LayoutSizes(target *unison.Panel, _ geom.Size) (minSize, prefSize, maxSize geom.Size) {
	kids := target.Children()
	_, p, _ := kids[len(kids)-1].Sizes(geom.Size{})
	return p, p, p
}

func (scrolledToFoot) PerformLayout(target *unison.Panel) {
	kids := target.Children()
	var at float32
	for i := len(kids) - 1; i >= 0; i-- {
		_, p, _ := kids[i].Sizes(geom.Size{})
		kids[i].SetFrameRect(geom.NewRect(0, at, p.Width, p.Height))
		at -= p.Height
	}
}

// A Tab stop scrolled out of sight is not compared: from a button over a
// list read at its foot, Tab goes to the list's first row, above the
// button but out of sight (KEY-9).
func TestTheTabOrderCheckLeavesOutWhatIsScrolledAway(t *testing.T) {
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		list := unison.NewPanel()
		list.SetLayout(scrolledToFoot{})
		for _, w := range []string{"Open January", "Open February", "Open March", "Open April"} {
			list.AddChild(kvitui.NewButton(ui, w))
		}
		return kvitui.Column(ui, kvitui.SizeSpace, kvitui.NewButton(ui, "Go to start"), kvitui.Left(list))
	})
	var problems []uitest.Problem
	s.Do(func() { problems = uitest.Labels(s.Window) })
	if found(problems, "KEY-9", "") {
		t.Errorf("a row out of sight was compared: %v", problems)
	}
}

// Apply is reported outside a properties dialog, and OK or Cancel on a page
// of settings; a properties dialog's own buttons are not (WIN-23).
func TestTheApplyChecksFindWhatIsPlanted(t *testing.T) {
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		settings := kvitui.NewRegion(ui, kvitui.Column(ui, kvitui.SizeSpace,
			kvitui.FullWidth(kvitui.NewSettingRow(ui, "Reduce motion", "", kvitui.NewSwitch(ui, ""))),
			kvitui.Row(ui, kvitui.SizeSpace, kvitui.NewButton(ui, "OK"), kvitui.NewButton(ui, "Cancel"))))
		return kvitui.Column(ui, kvitui.SizeSpace, kvitui.Left(kvitui.NewButton(ui, "Apply")),
			kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(200), settings)))
	})
	var problems []uitest.Problem
	s.Do(func() { problems = uitest.Labels(s.Window) })
	for _, want := range []string{`button "Apply": Apply outside a properties dialog`, `button "OK": on a page of settings`, `button "Cancel": on a page of settings`} {
		if !found(problems, "WIN-23", want) {
			t.Errorf("the checks missed %s: %v", want, problems)
		}
	}
	s.Do(func() {
		d := kvitui.NewDialog(s.UI, "Checking properties")
		d.Kind = kvitui.DialogProperties
		d.Open(s.Window)
	})
	s.Sync()
	s.Do(func() { problems = uitest.Labels(s.Window) })
	n := 0
	for _, p := range problems {
		if p.Rule == "WIN-23" && strings.Contains(p.Where, "Apply") {
			n++
		}
	}
	// The page's own Apply is still there; the dialog's is not reported.
	if n != 1 {
		t.Errorf("with a properties dialog open, Apply was reported %d times: %v", n, problems)
	}
}

// Report fails what is not known, and a known problem that is gone.
func TestReportKeepsTheKnownListShrinking(t *testing.T) {
	problems := []uitest.Problem{{Rule: "WRD-3", Where: `button "Delete the file"`, What: "an article"}}
	rec := &recorder{}
	uitest.Report(rec, problems, `button "Delete the file"`, "gone")
	if len(rec.errors) != 1 || !strings.Contains(rec.errors[0], "gone") {
		t.Errorf("Report said %v", rec.errors)
	}
}

// recorder is a testing.TB that keeps what it is told.
type recorder struct {
	testing.TB
	errors []string
}

func (r *recorder) Helper() {}

func (r *recorder) Error(args ...any) { r.errors = append(r.errors, fmt.Sprint(args...)) }

func (r *recorder) Errorf(format string, args ...any) {
	r.errors = append(r.errors, fmt.Sprintf(format, args...))
}

// Names sharing a verb are one meaning of a symbol: several Add … buttons
// and a stepper's Increase … button on plus are not reported; two verbs
// outside such a table, as next period and show fields on one chevron, are
// (CON-2).
func TestSymbolUsesSharingAVerbAreOneMeaning(t *testing.T) {
	plus := func(ui *kvitui.UI, words string) *kvitui.Button {
		b := kvitui.NewButton(ui, words)
		b.Symbol = "plus"
		return b
	}
	var screens []uitest.Screen
	for i, build := range []func(ui *kvitui.UI) unison.Paneler{
		func(ui *kvitui.UI) unison.Paneler {
			return kvitui.Column(ui, kvitui.SizeSpace,
				plus(ui, "Add rule"), plus(ui, "Add condition"), plus(ui, "Add action"))
		},
		func(ui *kvitui.UI) unison.Paneler {
			return kvitui.Column(ui, kvitui.SizeSpace,
				kvitui.NewStepper(ui, "Interface size", 10, 12),
				kvitui.NewIconButton(ui, "chevron-down", "Next period"),
				kvitui.NewIconButton(ui, "chevron-down", "Show fields"))
		},
	} {
		s := uitest.Open(t, uitest.Options{}, build)
		screens = append(screens, s.Collect([]string{"rules", "ledger"}[i]))
		// One headless screen runs at a time.
		s.Screen.Stop()
	}
	problems := uitest.App(screens...)
	for _, symbol := range []string{"plus", "minus"} {
		if found(problems, "CON-2", symbol) {
			t.Errorf("uses sharing the adding or taking-away verb were reported: %v", problems)
		}
	}
	if !found(problems, "CON-2", "chevron-down") {
		t.Errorf("two verbs sharing one chevron were not reported: %v", problems)
	}
}

// Finding and searching are one meaning of the magnifier: the standard Find
// command and an app's own Search button, both on the search symbol, are not
// reported in either form, while a third use of it under another verb is
// reported as two meanings, search and zoom (CON-2).
func TestFindAndSearchAreOneMeaningOfTheMagnifier(t *testing.T) {
	collect := func(name string, zoom bool) []uitest.Screen {
		s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
			find := kvitui.NewCommandIconButton(ui, &kvitui.Command{Std: kvitui.StdFind, Run: func() {}})
			search := kvitui.NewButton(ui, "Search")
			search.Symbol = "search"
			parts := []unison.Paneler{find, search}
			if zoom {
				parts = append(parts, kvitui.NewIconButton(ui, "search", "Zoom in"))
			}
			return kvitui.Column(ui, kvitui.SizeSpace, parts...)
		})
		screens := []uitest.Screen{s.Collect(name)}
		s.SetForm(kvitui.FormMac)
		screens = append(screens, s.Collect(name))
		// One headless screen runs at a time.
		s.Screen.Stop()
		return screens
	}
	if problems := uitest.App(collect("project", false)...); found(problems, "CON-2", "search") {
		t.Errorf("Find and Search on the magnifier were reported as two meanings: %v", problems)
	}
	var magnifier []uitest.Problem
	for _, p := range uitest.App(collect("viewer", true)...) {
		if p.Rule == "CON-2" && strings.Contains(p.Where, `"search"`) {
			magnifier = append(magnifier, p)
		}
	}
	if len(magnifier) != 2 {
		t.Fatalf("Zoom in on the magnifier was not reported once in each form: %v", magnifier)
	}
	for _, p := range magnifier {
		if p.What != "used for search, zoom" {
			t.Errorf("the magnifier's meanings were not search and zoom: %s", p)
		}
	}
}

// A placeholder that is only a dash stands for a value that is not set,
// while words ending in punctuation are still reported (WRD-19).
func TestADashPlaceholderStandsForAnUnsetValue(t *testing.T) {
	field := func(ui *kvitui.UI, label, placeholder string) *kvitui.Field {
		f := kvitui.NewField(ui)
		f.Label, f.Placeholder = label, placeholder
		return f
	}
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		return kvitui.Column(ui, kvitui.SizeSpace,
			field(ui, "Payee", "—"), field(ui, "Notes", " – "),
			field(ui, "Code", "-"), field(ui, "Name", "Enter a name:"))
	})
	var problems []uitest.Problem
	s.Do(func() { problems = uitest.Labels(s.Window) })
	for _, label := range []string{"Payee", "Notes", "Code"} {
		if found(problems, "WRD-19", label) {
			t.Errorf("a dash standing for an unset value was reported: %v", problems)
		}
	}
	if !found(problems, "WRD-19", "Name") {
		t.Errorf("words ending in punctuation were not reported: %v", problems)
	}
}

// A select's command lines are commands, whose words start with a verb
// (WRD-1), closed or open, in either form, while its options stay exempt.
func TestASelectsCommandsAreReadAsCommands(t *testing.T) {
	var sel *kvitui.Select
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		sel = kvitui.NewSelect(ui, "Agent",
			kvitui.Option{Value: "claude", Label: "Claude Code"},
			kvitui.Option{Value: "copilot", Label: "Copilot"})
		sel.Commands = []kvitui.MenuItem{
			{Text: "Add agent", Asks: true, OnSelect: func() {}},
			{Text: "Agent settings", OnSelect: func() {}},
		}
		return kvitui.Column(ui, kvitui.SizeSpace, kvitui.Width(ui, kvitui.Px(200), sel))
	})
	read := func(what string) {
		t.Helper()
		for _, form := range []kvitui.Form{kvitui.FormWindows, kvitui.FormMac} {
			s.SetForm(form)
			var problems []uitest.Problem
			s.Do(func() { problems = uitest.Labels(s.Window) })
			reported := false
			for _, p := range problems {
				if p.Rule != "WRD-1" {
					continue
				}
				// The macOS form writes the command's words in title case.
				switch line := strings.ToLower(p.String()); {
				case strings.Contains(line, `line "agent settings"`):
					reported = true
				case strings.Contains(line, "add agent"), strings.Contains(line, "claude code"), strings.Contains(line, "copilot"):
					t.Errorf("%s on the %v form, a line was read wrongly: %s", what, form, p)
				}
			}
			if !reported {
				t.Errorf("%s on the %v form, the command without a verb was not reported: %v", what, form, problems)
			}
		}
		s.SetForm(kvitui.FormWindows)
	}
	read("closed")
	s.Do(func() { sel.Focus() })
	s.Screen.KeyPress(unison.KeySpace, 0)
	s.WaitFor("the select's list", func() bool { return len(s.Nodes(role.MenuItem)) == 4 })
	read("open")
}

// Each option of a select, a radio group and a segmented control has a value
// of its own (CTL-4): the check names the control and the words of the options
// that share one, in either form. It takes an empty value as a value, and
// passes options with the same words and different values.
func TestAChoicesOptionsEachHaveAValueOfTheirOwn(t *testing.T) {
	const path = "/home/me/atlas"
	option := func(value, label string) kvitui.Option { return kvitui.Option{Value: value, Label: label} }
	cases := []struct {
		label   string
		options []kvitui.Option
		// want are the problems' words after the select's name, none for a
		// select that passes.
		want []string
	}{
		{"Project by folder", []kvitui.Option{option("/home/me/notes", "notes · North"), option(path, "atlas · North"), option(path, "atlas · South")},
			[]string{`options "atlas · North" and "atlas · South" have the same value, "/home/me/atlas"`}},
		{"Project by machine and folder", []kvitui.Option{option("north:"+path, "atlas · North"), option("south:"+path, "atlas · South")}, nil},
		{"Same words, two values", []kvitui.Option{option("north:"+path, "atlas"), option("south:"+path, "atlas")}, nil},
		{"Same words, one value", []kvitui.Option{option(path, "atlas"), option(path, "atlas")},
			[]string{`options "atlas" and "atlas" have the same value`}},
		{"Two values repeated", []kvitui.Option{option("a", "One"), option("b", "Two"), option("a", "Three"), option("b", "Four"), option("a", "Five")},
			[]string{`options "One", "Three" and "Five" have the same value, "a"`, `options "Two" and "Four" have the same value, "b"`}},
		{"One empty value", []kvitui.Option{option("", "All accounts"), option("main", "Main account")}, nil},
		{"Two empty values", []kvitui.Option{option("", "All accounts"), option("main", "Main account"), option("", "No account")},
			[]string{`options "All accounts" and "No account" have the same value, ""`}},
		{"No options", nil, nil},
	}
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		var rows []unison.Paneler
		for _, c := range cases {
			sel := kvitui.NewSelect(ui, c.label, c.options...)
			// The lines that are no options: separators and a command that
			// cannot act, none of which has a value to compare.
			sel.Commands = []kvitui.MenuItem{{Text: "Add item", OnSelect: func() {}}, {Separator: true},
				{Text: "Remove item", Disabled: true}, {Separator: true}, {Text: "Edit items", OnSelect: func() {}}}
			radios := make([]kvitui.RadioOption, len(c.options))
			for i, o := range c.options {
				radios[i] = kvitui.RadioOption{Value: o.Value, Label: o.Label}
			}
			rows = append(rows, kvitui.Width(ui, kvitui.Px(200), sel),
				kvitui.NewRadioGroup(ui, c.label, radios...), kvitui.NewSegmented(ui, c.label, c.options...))
		}
		// The choice fused to a button is a select too.
		rows = append(rows, kvitui.NewChoiceButton(ui, "Move", "Where to", option(path, "atlas · North"), option(path, "atlas · South")))
		return kvitui.Column(ui, kvitui.SizeSpace, rows...)
	})
	for _, form := range []kvitui.Form{kvitui.FormWindows, kvitui.FormMac} {
		s.SetForm(form)
		var problems []uitest.Problem
		s.Do(func() { problems = uitest.Labels(s.Window) })
		got := map[string][]string{}
		for _, p := range problems {
			if p.Rule == "CTL-4" {
				got[p.Where] = append(got[p.Where], p.What)
			}
		}
		check := func(kind, label string, want []string) {
			t.Helper()
			where := kind + ` "` + label + `"`
			what := got[where]
			if len(what) != len(want) {
				t.Errorf("%v form, %s: %d problems, want %d: %q", form, where, len(what), len(want), what)
				return
			}
			for i := range want {
				if !strings.HasPrefix(what[i], want[i]) {
					t.Errorf("%v form, %s: reported %q, want it to start %q", form, where, what[i], want[i])
				}
			}
		}
		for _, c := range cases {
			for _, kind := range []string{"select", "radio group", "segmented"} {
				check(kind, c.label, c.want)
			}
		}
		check("select", "Where to", []string{`options "atlas · North" and "atlas · South" have the same value`})
	}
}

// A compact select's words are the value in force: no WRD-1 in either form,
// and one calendar meaning whatever the period is (CON-2).
func TestACompactSelectReadsAsAValue(t *testing.T) {
	build := func(value string) func(ui *kvitui.UI) unison.Paneler {
		return func(ui *kvitui.UI) unison.Paneler {
			s := kvitui.NewSelect(ui, "Period",
				kvitui.Option{Value: "all", Label: "All history"},
				kvitui.Option{Value: "month", Label: "Month"})
			s.Symbol, s.Compact, s.Current = "calendar", true, value
			return kvitui.Column(ui, kvitui.SizeSpace, s)
		}
	}
	s := uitest.Open(t, uitest.Options{}, build("all"))
	var problems []uitest.Problem
	s.Do(func() { problems = uitest.Labels(s.Window) })
	s.SetForm(kvitui.FormMac)
	s.Do(func() { problems = append(problems, uitest.Labels(s.Window)...) })
	for _, p := range problems {
		if p.Rule == "WRD-1" && strings.Contains(p.String(), "All history") {
			t.Errorf("a compact select's value was read as a command: %s", p)
		}
	}
	// One headless screen runs at a time.
	s.Screen.Stop()
	var screens []uitest.Screen
	for i, value := range []string{"all", "month"} {
		r := uitest.Open(t, uitest.Options{}, build(value))
		screens = append(screens, r.Collect([]string{"ledger", "ledger-month"}[i]))
		// One headless screen runs at a time.
		r.Screen.Stop()
	}
	if app := uitest.App(screens...); found(app, "CON-2", "calendar") {
		t.Errorf("one calendar meaning period was reported: %v", app)
	}
}

// A command whose words and key follow what it would do now is one command:
// one key, whatever it reads in each state. A key the app takes from one
// command and gives to another, both on the screen all along, means one thing
// at a time and is not reported either. Two commands that each hold the key
// on a screen of their own still are, and so are two that hold it at once.
func TestTheAppChecksFollowAKeyFromStateToState(t *testing.T) {
	run := func() {}
	key := kvitui.Keys(unison.KeyU, kvitui.ModPrimary|kvitui.ModShift)
	publish := &kvitui.Command{Name: "Publish and close", Shortcut: key, Run: run}
	result := &kvitui.Command{Name: "Show result", Run: run}
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		return kvitui.Column(ui, kvitui.SizeSpace, kvitui.NewCommandButton(ui, publish), kvitui.NewCommandButton(ui, result))
	})
	ready := s.Collect("ready")
	publish.Name = "Close"
	nothing := s.Collect("nothing to publish")
	publish.Shortcut, result.Shortcut = kvitui.Shortcut{}, key
	published := s.Collect("published")
	if problems := uitest.App(ready, nothing); found(problems, "KEY-5", "Ctrl+Shift+U") {
		t.Errorf("one command with two names was reported as two: %v", problems)
	}
	if problems := uitest.App(ready, nothing, published); found(problems, "KEY-5", "Ctrl+Shift+U") || found(problems, "CON-1", "two sets of keys") {
		t.Errorf("a key handed from one command to another was reported: %v", problems)
	}

	// The same command on two keys is still two sets of keys.
	result.Shortcut = kvitui.Keys(unison.KeyR, kvitui.ModPrimary|kvitui.ModShift)
	if problems := uitest.App(published, s.Collect("another key")); !found(problems, "CON-1", "two sets of keys") {
		t.Errorf("one command on two keys was not reported: %v", problems)
	}
	// Both at once.
	publish.Shortcut, result.Shortcut = key, key
	both := s.Collect("both")
	if problems := uitest.App(both); !found(problems, "KEY-5", "Ctrl+Shift+U") {
		t.Errorf("two commands holding one key at once were not reported: %v", problems)
	}
	if problems := uitest.App(ready, published, both); !found(problems, "KEY-5", "Ctrl+Shift+U") {
		t.Errorf("a key handed over on some screens and held twice on another was not reported: %v", problems)
	}
	s.Screen.Stop()

	// A third command holds the key on a screen the first is not on.
	upload := &kvitui.Command{Name: "Upload copy", Shortcut: key, Run: run}
	other := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		return kvitui.Column(ui, kvitui.SizeSpace, kvitui.NewCommandButton(ui, upload))
	})
	if problems := uitest.App(ready, nothing, other.Collect("copies")); !found(problems, "KEY-5", "upload copy") {
		t.Errorf("two commands with one key on two screens were not reported: %v", problems)
	}
}

// A menu too long because it lists things by name is reported with what to use
// instead: SplitMenu, or a TypeAhead for more names than that can list. One of
// commands, or a context menu, is reported without.
func TestATooLongMenuOfNamesIsToldWhatToUse(t *testing.T) {
	const split, field = "kvitui.SplitMenu", "kvitui.TypeAhead"
	line := func(name string) kvitui.MenuItem {
		return kvitui.MenuItem{Text: name, Verbatim: true, OnSelect: func() {}}
	}
	names := func(n int) []string {
		out := make([]string, n)
		for i := range out {
			out[i] = fmt.Sprintf("n%03d", i+1)
		}
		return out
	}
	flat := func(n int) []kvitui.MenuItem {
		var out []kvitui.MenuItem
		for _, name := range names(n) {
			out = append(out, line(name))
		}
		return out
	}
	var commands []kvitui.MenuItem
	for i := range 8 {
		commands = append(commands, kvitui.MenuItem{Text: fmt.Sprintf("Open part %d", i+1), OnSelect: func() {}})
	}
	for _, c := range []struct {
		what    string
		items   []kvitui.MenuItem
		context bool
		// want is how many CMD-13 problems there are, and use what each names.
		want int
		use  string
	}{
		{"eight names", flat(8), false, 1, split},
		{"thirty names", flat(30), false, 2, split},
		{"thirty names split", kvitui.SplitMenu(names(30), nil, line), false, 0, ""},
		{"134 names", flat(134), false, 2, field},
		{"134 names split", kvitui.SplitMenu(names(134), names(7), line), false, 1, field},
		{"eight commands", commands, false, 1, ""},
		{"eight names in a context menu", flat(8), true, 1, ""},
	} {
		t.Run(c.what, func(t *testing.T) {
			var button *kvitui.Button
			s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
				button = kvitui.NewButton(ui, "Move")
				ui.SetContextMenu(button, func(geom.Point) (string, []kvitui.MenuItem) { return "Projects", c.items })
				return kvitui.Left(button)
			})
			s.Do(func() {
				button.Focus()
				if !c.context {
					s.UI.ShowMenu(button, "Projects", c.items)
				}
			})
			if c.context {
				s.Screen.KeyPress(unison.KeyMenu, 0)
			}
			s.WaitFor("the menu", func() bool { return len(s.Window.ShownMenus()) == 1 })
			var got []string
			s.Do(func() {
				for _, p := range uitest.Labels(s.Window) {
					if p.Rule == "CMD-13" {
						got = append(got, p.What)
					}
				}
			})
			if len(got) != c.want {
				t.Errorf("%d problems, want %d: %q", len(got), c.want, got)
			}
			for _, what := range got {
				for _, name := range []string{split, field} {
					if strings.Contains(what, name) != (name == c.use) {
						t.Errorf("reported %q, want it to name %q alone", what, c.use)
					}
				}
			}
		})
	}
}
