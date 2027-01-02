package kvitui_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/mod"
	"github.com/richardwilkes/unison/enums/role"
)

// settingsSession is a window with a sidebar, a button that has the keyboard
// and settings of four panes, not yet open.
type settingsSession struct {
	*unison.HeadlessScreen
	t      *testing.T
	ui     *kvitui.UI
	w      *kvitui.Window
	button *kvitui.Button
	view   *kvitui.SettingsView
	link   *kvitui.ListRow
	opened int
}

func openSettingsSession(t *testing.T) *settingsSession {
	t.Helper()
	s := &settingsSession{t: t}
	s.HeadlessScreen, s.ui, s.w = windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		s.button = kvitui.NewButton(ui, "Import")
		return []unison.Paneler{kvitui.Left(s.button)}
	})
	s.Do(func() {
		ui := s.ui
		s.w.SetSidebar(kvitui.NewSidebar(ui, kvitui.NewSidebarItem(ui, "Everyday", "wallet")))
		theme := kvitui.NewSelect(ui, "", kvitui.Option{Value: "sepia", Label: "Sepia"})
		s.link = kvitui.NewSettingLink(ui, "Savings", "12 statements", nil, func() {
			s.opened++
			s.view.OpenSubpage(kvitui.SettingsPane{Name: "Savings", Content: kvitui.NewLabel(ui, "9 MB")})
		})
		s.view = kvitui.NewSettingsView(ui, &kvitui.About{Name: "Ledger", Version: "2.4.1"},
			kvitui.SettingsPane{Name: "Appearance", Symbol: "eye", Group: "App", Description: "How Ledger looks.",
				Content: kvitui.NewSettingsSection(ui, "Look", "", kvitui.NewSettingRow(ui, "Theme", "", theme))},
			kvitui.SettingsPane{Name: "Storage", Symbol: "folder", Group: "App",
				Content: kvitui.NewSettingsSection(ui, "Statements", "", s.link)},
			kvitui.SettingsPane{Name: "Locking", Symbol: "lock", Group: "Privacy", Find: []string{"password"},
				Content: kvitui.NewSettingsSection(ui, "", "", kvitui.NewSettingRow(ui, "Lock when idle", "", kvitui.NewSwitch(ui, "")))},
		)
		s.view.Back = "Back to accounts"
		s.button.Focus()
	})
	s.Sync()
	return s
}

func (s *settingsSession) open() {
	s.t.Helper()
	s.Do(func() { s.view.OpenIn(s.w) })
	s.Sync()
}

func (s *settingsSession) press(key unison.KeyCode, mods mod.Modifiers) {
	s.KeyPress(key, mods)
	s.Sync()
}

// places are the names of the sidebar's rows, top to bottom, headings in
// brackets.
func (s *settingsSession) places() []string {
	var out []string
	s.Do(func() {
		list, _ := s.view.Parts()
		for _, r := range list.Rows() {
			switch row := r.Self.(type) {
			case *kvitui.SidebarItem:
				out = append(out, row.Text)
			case *kvitui.SidebarHeading:
				out = append(out, "["+row.Text+"]")
			}
		}
	})
	return out
}

func (s *settingsSession) names(r role.Enum) []string {
	var out []string
	for _, n := range nodes(s.HeadlessScreen, s.w, r) {
		out = append(out, n.Name)
	}
	return out
}

// Opened, the settings take the place of the sidebar and the body, with the
// panes in their groups, About last and the way back at the foot; closed, they
// give both back, and the keyboard to what had it (WIN-16).
func TestTheSettingsTakeThePlaceOfTheSidebarAndTheBody(t *testing.T) {
	s := openSettingsSession(t)
	closed := 0
	s.Do(func() { s.view.OnClose = func() { closed++ } })
	s.open()
	if got, want := s.places(), []string{"[App]", "Appearance", "Storage", "[Privacy]", "Locking", "About"}; !slices.Equal(got, want) {
		t.Errorf("the list is %v, not %v", got, want)
	}
	if items := s.names(role.ListItem); !slices.Contains(items, "Back to accounts") {
		t.Errorf("the lines are %v, without the way back", items)
	}
	if s.button.Window() != nil {
		t.Error("the app's body is still in the window")
	}
	if heads := s.names(role.Heading); !slices.Contains(heads, "Appearance") || !slices.Contains(heads, "Look") {
		t.Errorf("the headings are %v, without the pane's name and its section's", heads)
	}
	if n := focusedNode(s.HeadlessScreen, s.w); n == nil || n.Name != "Appearance" {
		t.Errorf("the keyboard is on %+v, not on the pane shown", n)
	}
	var shown []string
	s.Do(func() {
		s.view.OnShow = func(name string) { shown = append(shown, name) }
		if !s.view.Show("About") || s.view.Show("Sounds") {
			t.Error("Show does not say whether there is a pane of the name")
		}
	})
	s.Sync()
	if s.view.Current() != "About" || !slices.Equal(shown, []string{"About"}) {
		t.Errorf("the pane shown is %q, and OnShow was told %v", s.view.Current(), shown)
	}
	s.press(unison.KeyEscape, 0)
	if s.view.Window() != nil || s.w.SettingsView() != nil || s.button.Window() == nil || closed != 1 {
		t.Fatalf("Escape did not give the window back; closed %d times", closed)
	}
	if !s.button.Focused() {
		t.Error("the keyboard did not go back to the button that had it")
	}
}

// What the app puts in the window while the settings are open is there once
// they close, and the list shows though the reader has hidden the sidebar.
func TestTheAppsPartsWaitBehindTheSettings(t *testing.T) {
	s := openSettingsSession(t)
	var next *kvitui.Label
	s.Do(func() {
		s.w.SidebarVisible = false
		s.view.OpenIn(s.w)
		next = kvitui.NewLabel(s.ui, "Reports")
		s.w.SetBody(next)
		s.w.ValidateLayout()
		list, _ := s.view.Parts()
		if next.Window() != nil || list.Window() == nil || list.Parent().Hidden {
			t.Error("the settings did not stay in front with their list")
		}
		s.view.Close()
		if next.Window() == nil {
			t.Error("the new body is not in the window once the settings close")
		}
	})
}

// The search keeps the panes that hold every word, by their rows, choices,
// group and further words, with the headings over them; Return opens the
// first, and Escape clears the search before it closes the settings.
func TestTheSettingsAreSearched(t *testing.T) {
	s := openSettingsSession(t)
	s.open()
	s.press(unison.KeyF, mod.Control)
	search := func(words string) []string {
		s.Do(func() {
			list, _ := s.view.Parts()
			for _, c := range list.Children()[1].Children() {
				if f, ok := c.Self.(*kvitui.SearchField); ok {
					f.SetText("")
				}
			}
		})
		s.Type(words)
		s.Sync()
		return s.places()
	}
	for _, c := range []struct {
		words string
		want  []string
	}{
		{"sepia", []string{"[App]", "Appearance"}},
		{"IDLE lock", []string{"[Privacy]", "Locking"}},
		{"password", []string{"[Privacy]", "Locking"}},
		{"statements", []string{"[App]", "Storage"}},
		{"2.4.1", []string{"About"}},
		{"sounds", []string{"[No settings found]"}},
	} {
		if got := search(c.words); !slices.Equal(got, c.want) {
			t.Errorf("%q finds %v, not %v", c.words, got, c.want)
		}
	}
	search("idle")
	s.press(unison.KeyReturn, 0)
	if s.view.Current() != "Locking" {
		t.Errorf("Return opened %q, not the pane found", s.view.Current())
	}
	s.press(unison.KeyEscape, 0)
	if got := s.places(); len(got) != 6 || s.view.Window() == nil {
		t.Errorf("Escape left %v; the settings are open in %v", got, s.view.Window())
	}
	s.press(unison.KeyEscape, 0)
	if s.view.Window() != nil {
		t.Error("a second Escape did not close the settings")
	}
}

// The rows found are marked for a screen reader and on the page, and opening the
// page brings the first into view: one that holds every word where there is
// one, and otherwise those that hold one of them. Nothing is marked once the
// search is cleared.
func TestTheRowsFoundAreMarkedAndBroughtIntoView(t *testing.T) {
	s := openSettingsSession(t)
	var rows []*kvitui.SettingRow
	s.Do(func() {
		var sections []unison.Paneler
		for i := range 30 {
			row := kvitui.NewSettingRow(s.ui, fmt.Sprintf("Limit %d", i+1), "For one account", kvitui.NewSwitch(s.ui, ""))
			rows = append(rows, row)
			sections = append(sections, kvitui.NewSettingsSection(s.ui, "Part", "", row))
		}
		s.view.SetPanes(append(s.view.Panes(), kvitui.SettingsPane{Name: "Limits", Symbol: "gauge",
			Content: kvitui.SettingsColumn(s.ui, sections...)})...)
	})
	s.open()
	_, page := s.view.Parts()
	at := func() (y float32) {
		s.Do(func() { _, y = page.Position() })
		return y
	}
	marked := func() (n int) {
		for _, name := range s.names(role.Group) {
			if name == "Search match" {
				n++
			}
		}
		return n
	}
	inView := func(r *kvitui.SettingRow) (in bool) {
		s.Do(func() {
			box, view := r.RectToRoot(r.ContentRect(true)), page.RectToRoot(page.ContentRect(true))
			in = box.Y >= view.Y && box.Bottom() <= view.Bottom()
		})
		return in
	}
	s.press(unison.KeyF, mod.Control)
	s.Type("limit 27")
	s.Sync()
	s.press(unison.KeyReturn, 0)
	if s.view.Current() != "Limits" || marked() != 1 || !inView(rows[26]) || at() == 0 {
		t.Errorf("Return shows %q with %d rows marked, scrolled to %.0f; the row is in view: %v", s.view.Current(), marked(), at(), inView(rows[26]))
	}
	// The same page again, for another row, near the top: its title stays.
	s.press(unison.KeyEscape, 0)
	if marked() != 0 {
		t.Errorf("%d rows are marked with the search cleared", marked())
	}
	s.Type("limit 30")
	s.Sync()
	s.press(unison.KeyReturn, 0)
	if !inView(rows[29]) {
		t.Error("Return on the page shown did not bring the other row into view")
	}
	s.press(unison.KeyEscape, 0)
	// The page's name and a word of a row: no row holds both.
	s.Type("appearance theme")
	s.Sync()
	s.press(unison.KeyReturn, 0)
	if s.view.Current() != "Appearance" || marked() != 1 || at() != 0 {
		t.Errorf("Return shows %q with %d rows marked, scrolled to %.0f", s.view.Current(), marked(), at())
	}
}

// Each page found has the number of its rows found beside its name, for a screen
// reader too, and the words typed are marked on the page: in the rows, in a
// section's title and the line under it, and in the page's own name and
// description. Rows that come later are counted as well.
func TestTheMatchesAreCountedAndTheirWordsMarked(t *testing.T) {
	s := openSettingsSession(t)
	var late *kvitui.SettingsSection
	row := func(label, desc string) *kvitui.SettingRow {
		return kvitui.NewSettingRow(s.ui, label, desc, kvitui.NewSwitch(s.ui, ""))
	}
	s.Do(func() {
		late = kvitui.NewSettingsSection(s.ui, "Alerts", "", row("Sound", "For a new statement"))
		hidden := row("Statement colour", "")
		hidden.Hidden = true
		s.view.SetPanes(
			kvitui.SettingsPane{Name: "Import", Symbol: "folder", Description: "Where statements come from.",
				Content: kvitui.NewSettingsSection(s.ui, "Statements", "Statements stay on this computer.",
					row("Keep Statements", "Every statement read"), row("Folder", ""), row("Ask first", "Before a statement is read"), hidden)},
			kvitui.SettingsPane{Name: "Alerts", Symbol: "bell", Content: late},
			kvitui.SettingsPane{Name: "Paper", Symbol: "printer", Find: []string{"statement"},
				Content: kvitui.NewSettingsSection(s.ui, "", "", row("Size", ""))})
	})
	s.open()
	list, page := s.view.Parts()
	count := func(name string) (said string) {
		s.Do(func() {
			for _, r := range list.Rows() {
				if it, ok := r.Self.(*kvitui.SidebarItem); ok && it.Text == name {
					said = it.Name()
				}
			}
		})
		return said
	}
	marked := func() (words []string) {
		s.Do(func() { words = kvitui.MarkedWords(page.AsPanel()) })
		return words
	}
	check := func(when string, want ...string) {
		t.Helper()
		if got := marked(); !slices.Equal(got, want) {
			t.Errorf("%s the words marked are %q, want %q", when, got, want)
		}
	}
	check("before a search")
	s.press(unison.KeyF, mod.Control)
	s.Type("STATEMENT")
	s.Sync()
	check("after a search", "statement", "Statement", "Statement", "statement", "statement", "Statement")
	for name, want := range map[string]string{"Import": "Import, 2 matches", "Alerts": "Alerts, 1 match", "Paper": "Paper"} {
		if got := count(name); got != want {
			t.Errorf("the line of %s says %q, want %q", name, got, want)
		}
	}
	s.Do(func() {
		s.view.Show("Alerts")
		late.SetRows(row("Sound", "For a new statement"), row("Statement ready", ""))
	})
	s.Sync()
	check("with a row more", "statement", "Statement")
	if got := count("Alerts"); got != "Alerts, 2 matches" {
		t.Errorf("with a row more the line says %q", got)
	}
	s.press(unison.KeyEscape, 0)
	check("with the search cleared")
	if got := count("Alerts"); got != "Alerts" {
		t.Errorf("with the search cleared the line says %q", got)
	}
	s.Do(func() { s.view.Show("Import") })
	s.Sync()
	check("on the first page with the search cleared")
	// Where the words are spread over the page, each is marked where it is.
	s.press(unison.KeyF, mod.Control)
	s.Type("folder ask")
	s.Sync()
	check("with a row for each word", "Folder", "Ask")
	if got := count("Import"); got != "Import, 2 matches" {
		t.Errorf("with a row for each word the line says %q", got)
	}
}

// A setting found by a choice in its closed list names the choice under its
// label, with the words marked, and is a line taller for it. It names none where
// its own words hold the search.
func TestASettingNamesTheChoicesFoundInItsClosedList(t *testing.T) {
	s := openSettingsSession(t)
	var row *kvitui.SettingRow
	s.Do(func() {
		var options []kvitui.Option
		for _, name := range []string{"Sepia", "Choice dark", "Blue dark", "Green dark", "Red dark"} {
			options = append(options, kvitui.Option{Value: name, Label: name})
		}
		row = kvitui.NewSettingRow(s.ui, "Theme", "For this computer", kvitui.NewSelect(s.ui, "", options...))
		s.view.SetPanes(kvitui.SettingsPane{Name: "Appearance", Symbol: "eye", Content: kvitui.NewSettingsSection(s.ui, "Look", "", row)})
	})
	s.open()
	_, page := s.view.Parts()
	height := func() (h float32) {
		s.Do(func() { h = row.FrameRect().Height })
		return h
	}
	plain := height()
	s.press(unison.KeyF, mod.Control)
	for _, c := range []struct {
		search, line string
		marked       []string
	}{
		{"sep", "Choice: Sepia", []string{"Sep"}},
		{"theme blue", "Choice: Blue dark", []string{"Theme", "Blue"}},
		{"dark", "Choices: Choice dark, Blue dark, Green dark, …", []string{"dark", "dark", "dark"}},
		{"choice", "Choice: Choice dark", []string{"Choice"}},
		{"e", "", []string{"e", "e", "e", "e", "e"}}, // two in the page's name
		{"theme", "", []string{"Theme"}},
	} {
		s.Type(c.search)
		s.Sync()
		var marked []string
		s.Do(func() { marked = kvitui.MarkedWords(page.AsPanel()) })
		if !slices.Equal(marked, c.marked) {
			t.Errorf("for %q the words marked are %q, want %q", c.search, marked, c.marked)
		}
		if named := slices.Contains(s.names(role.Label), c.line); c.line != "" && !named {
			t.Errorf("for %q a screen reader is not told %q: %q", c.search, c.line, s.names(role.Label))
		}
		if taller := height() > plain; taller != (c.line != "") {
			t.Errorf("for %q the row is %.0f tall, and %.0f without a search", c.search, height(), plain)
		}
		s.press(unison.KeyEscape, 0)
		if h := height(); h != plain {
			t.Errorf("with the search for %q cleared the row is %.0f tall, want %.0f", c.search, h, plain)
		}
	}
}

// The search reads the page a row opens: the row is found by it, and names the
// settings found there, and the page opens with them marked. The page is made
// once for a search, and again when it is opened.
func TestTheSearchReadsThePagesRowsOpen(t *testing.T) {
	s := openSettingsSession(t)
	made := 0
	var link *kvitui.ListRow
	s.Do(func() {
		row := func(label, desc string) *kvitui.SettingRow {
			return kvitui.NewSettingRow(s.ui, label, desc, kvitui.NewSwitch(s.ui, ""))
		}
		link = kvitui.NewSettingPageLink(s.ui, "Savings", "Instant access", nil, func() kvitui.SettingsPane {
			made++
			return kvitui.SettingsPane{Find: []string{"Overdraft"}, Content: kvitui.NewSettingsSection(s.ui, "Alerts", "",
				row("Warn when low", "Under 100"), row("Warn when late", "A bill was not paid"), row("Sound", ""))}
		})
		s.view.SetPanes(kvitui.SettingsPane{Name: "Look", Symbol: "eye", Content: kvitui.NewSettingsSection(s.ui, "", "", row("Theme", ""))},
			kvitui.SettingsPane{Name: "Accounts", Symbol: "bank", Content: kvitui.NewSettingsSection(s.ui, "", "", row("Hide closed", ""), link)})
	})
	s.open()
	if made != 0 {
		t.Errorf("the page was made %d times before a search", made)
	}
	list, page := s.view.Parts()
	marked := func() (words []string) {
		s.Do(func() { words = kvitui.MarkedWords(page.AsPanel()) })
		return words
	}
	s.press(unison.KeyF, mod.Control)
	for _, c := range []struct {
		search, line string
		marked       []string
	}{
		{"warn", "Inside: Warn when low, Warn when late", []string{"Warn", "Warn"}},
		{"savings late", "Inside: Warn when late", []string{"Savings", "late"}},
		{"overdraft", "Inside: Overdraft", []string{"Overdraft"}},
		{"alerts", "Inside: Alerts", []string{"Alerts"}},
		{"savings", "", []string{"Savings"}},
	} {
		made = 0
		s.Type(c.search)
		s.Sync()
		if got := s.places(); !slices.Equal(got, []string{"Accounts"}) {
			t.Errorf("for %q the list is %v", c.search, got)
		}
		s.press(unison.KeyReturn, 0)
		s.Do(func() {
			for _, r := range list.Rows() {
				if it, ok := r.Self.(*kvitui.SidebarItem); ok && it.Text == "Accounts" && it.Name() != "Accounts, 1 match" {
					t.Errorf("for %q the line of the page says %q", c.search, it.Name())
				}
			}
		})
		if got := marked(); !slices.Equal(got, c.marked) {
			t.Errorf("for %q the words marked are %q, want %q", c.search, got, c.marked)
		}
		if c.line != "" && !slices.Contains(s.names(role.Label), c.line) {
			t.Errorf("for %q a screen reader is not told %q: %q", c.search, c.line, s.names(role.Label))
		}
		if made != 1 {
			t.Errorf("the page was made %d times for the search for %q", made, c.search)
		}
		s.press(unison.KeyEscape, 0)
	}
	s.Type("late")
	s.Sync()
	s.press(unison.KeyReturn, 0)
	s.Do(func() { link.Focus() })
	s.press(unison.KeyReturn, 0)
	if s.view.Subpage() != "Savings" {
		t.Fatalf("the row opened %q", s.view.Subpage())
	}
	if got := marked(); !slices.Equal(got, []string{"late"}) {
		t.Errorf("on the page opened the words marked are %q", got)
	}
}

// The Settings command opens the same view on both forms, from a Mac's app menu
// too, and Find's key there is Command-F (WIN-16).
func TestTheSettingsOpenInTheWindowOnAMac(t *testing.T) {
	s := openSettingsSession(t)
	s.Do(func() {
		s.ui.SetForm(kvitui.FormMac)
		s.view.Command(s.w).Run()
	})
	s.Sync()
	if s.w.SettingsView() != s.view || s.button.Window() != nil {
		t.Fatal("on the macOS form Settings did not open in the app's window")
	}
	if got := s.places(); got[len(got)-1] != "About" {
		t.Errorf("the list is %v, without About last", got)
	}
	s.press(unison.KeyF, mod.Command)
	if n := focusedNode(s.HeadlessScreen, s.w); n == nil || n.Name != "Search settings" {
		t.Errorf("after Command-F the keyboard is on %+v", n)
	}
	s.press(unison.KeyEscape, 0)
	if s.w.SettingsView() != nil || s.button.Window() == nil {
		t.Error("Escape did not give the window back")
	}
}

// A link opens a page of its pane, with the way back over its name; Escape
// goes back to the pane, with the keyboard on the link.
func TestASettingLinkOpensASubpage(t *testing.T) {
	s := openSettingsSession(t)
	s.Do(func() { s.view.Show("Storage") })
	s.open()
	s.Do(func() { s.link.Focus() })
	s.press(unison.KeyReturn, 0)
	if s.opened != 1 || s.view.Subpage() != "Savings" {
		t.Fatalf("the link ran %d times and opened %q", s.opened, s.view.Subpage())
	}
	if links := s.names(role.Link); !slices.Contains(links, "Storage") {
		t.Errorf("the links are %v, without the way back to the pane", links)
	}
	s.press(unison.KeyEscape, 0)
	if s.view.Subpage() != "" || s.view.Window() == nil || !s.link.Focused() {
		t.Errorf("Escape left the subpage %q open; the link has the keyboard: %v", s.view.Subpage(), s.link.Focused())
	}
	// The whole row is pressed, its words included.
	var at geom.Point
	s.Do(func() {
		at = s.link.PointToRoot(geom.NewPoint(40, s.link.FrameRect().Height/2)).Add(s.w.ContentRect().Point)
	})
	s.Click(at)
	s.Sync()
	if s.opened != 2 {
		t.Error("a press on the link's words did not open it")
	}
}

// A pane stands in a readable column in the middle of the page, and one that
// is Wide takes its whole width.
func TestAWidePaneTakesThePagesWidth(t *testing.T) {
	s := openSettingsSession(t)
	var table *kvitui.Label
	s.Do(func() {
		panes := s.view.Panes()
		table = kvitui.NewLabel(s.ui, "Agents")
		s.view.SetPanes(append(panes, kvitui.SettingsPane{Name: "Agents", Symbol: "robot", Wide: true, Content: table})...)
		s.view.Show("Storage")
	})
	s.open()
	s.Do(func() {
		most := float32(s.ui.Interface.Px(720))
		_, page := s.view.Parts()
		box := s.link.Parent().RectToRoot(s.link.FrameRect())
		middle := page.RectToRoot(page.ContentRect(true)).Center().X
		if box.Width > most || box.Center().X < middle-20 || box.Center().X > middle+20 {
			t.Errorf("the row is at %v, not up to %.0f wide in the middle of the page, %.0f", box, most, middle)
		}
		s.view.Show("Agents")
		s.w.ValidateLayout()
		if got := table.FrameRect().Width; got <= most {
			t.Errorf("a wide pane is %.0f wide", got)
		}
	})
}

// A section leaves out a hidden row and its line.
func TestASettingsSectionLeavesOutAHiddenRow(t *testing.T) {
	var section *kvitui.SettingsSection
	var second *kvitui.SettingRow
	screen, _, _ := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		row := func(name string) *kvitui.SettingRow {
			return kvitui.NewSettingRow(ui, name, "", kvitui.NewSwitch(ui, ""))
		}
		second = row("Hide to tray")
		section = kvitui.NewSettingsSection(ui, "Window", "Applies from the next start.", row("Stay open"), second, row("Start with Windows"))
		return []unison.Paneler{section}
	})
	screen.Do(func() {
		_, whole, _ := section.Sizes(geom.Size{})
		second.Hidden = true
		section.MarkForLayoutAndRedraw()
		_, less, _ := section.Sizes(geom.Size{})
		if less.Height >= whole.Height || second.Window() != nil {
			t.Errorf("without the row the section is %.0f tall, from %.0f", less.Height, whole.Height)
		}
		second.Hidden = false
		if _, again, _ := section.Sizes(geom.Size{}); again != whole {
			t.Errorf("with the row back the section is %v, not %v", again, whole)
		}
	})
}

// In a window too narrow for the list, Ctrl+F opens the rail and puts the
// keyboard in the search, before a Find command of the app's own.
func TestTheSettingsAreSearchedFromTheRail(t *testing.T) {
	s := openSettingsSession(t)
	finds := 0
	s.Do(func() {
		if err := s.w.AddCommands(&kvitui.Command{Std: kvitui.StdFind, Run: func() { finds++ }}); err != nil {
			t.Fatal(err)
		}
		s.w.SetContentRect(geom.NewRect(0, 0, 900, 760))
	})
	s.open()
	// The keyboard goes to the page, and the list closes to its rail.
	s.Do(func() {
		s.view.Show("Locking")
		_, page := s.view.Parts()
		page.FirstFocusableChild().RequestFocus()
	})
	s.Sync()
	if !s.w.SidebarCollapsed() {
		t.Fatal("the list is not a rail in a window 900 wide")
	}
	s.press(unison.KeyF, mod.Control)
	if n := focusedNode(s.HeadlessScreen, s.w); s.w.SidebarCollapsed() || n == nil || n.Name != "Search settings" || finds != 0 {
		t.Errorf("after Ctrl+F the rail is closed: %v, the keyboard is on %+v, and the app's Find ran %d times", s.w.SidebarCollapsed(), n, finds)
	}
}
