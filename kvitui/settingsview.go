package kvitui

import (
	"cmp"
	"slices"
	"strings"

	"github.com/kvit-s/kvit-ui/kvitui/text"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/mod"
	"github.com/richardwilkes/unison/enums/role"
)

// SettingsPane is one page of an app's settings in a SettingsView: its name, its
// symbol and what it holds, a column of SettingsSections (SettingsColumn).
type SettingsPane struct {
	// Name is a noun for what the pane covers, "Storage" or "Accounts": the
	// pane's line in the list, and the title while it is shown. Each pane's is
	// its own, since Show finds a pane by it.
	Name string
	// Symbol is the meaning name of the symbol beside the name.
	Symbol string
	// Content is what the pane holds.
	Content unison.Paneler

	// Group is the heading over the pane's line in the list, such as
	// "Privacy and security". Panes one after the other with the same group
	// share the heading; "" has none.
	Group string
	// Description is a line under the pane's title saying what it covers.
	Description string
	// Find are further words the search finds the pane by, for what its
	// Content does not hold yet, such as a list read when the pane is shown,
	// or another name for a setting. The words of its rows, headings, buttons
	// and choices are found without it.
	Find []string
	// Lead is drawn in place of the symbol, such as an account's picture.
	Lead unison.Paneler
	// Wide gives Content the whole width of the page instead of a readable
	// one, for a table or a list beside a form.
	Wide bool
}

// SettingsView is an app's settings, the same in every app and on every system
// (WIN-16). Opened in the app's window, it takes the place of the sidebar and
// the body: at the left the panes, in their groups, under a search field and
// over the way back; at the right the pane chosen, under its name. The header
// and the status bar stay. Each change takes effect as it is made, so there is
// no OK, Cancel or Apply (WIN-23).
//
// The search keeps the panes that hold every word typed, in their names,
// descriptions, rows, headings, buttons and choices, which it reads from the
// panes' content; SettingsPane.Find adds what is not there. Each has the number
// of rows found beside its name. Return opens the first one. On the page the
// rows found are marked, and the words in them, and a setting names the choices
// found in its closed list. Opening a pane brings its first row found into view.
// Find's key comes back to the search from anywhere.
//
// A pane opens a further page of its own, such as one account's, from a row made
// by NewSettingPageLink. The search reads that page too, and the row names the
// settings found on it. Escape goes back one step: it clears the search, then
// closes the subpage, then the settings.
//
// About is the last pane where the app gives one. Command is the Settings
// command that opens the view.
type SettingsView struct {
	ui *UI
	// Back is what the way back says, "Back to Mail"; "Back" unless set.
	Back string
	// OnShow runs when the reader or Show opens another pane, with its name,
	// so the app can read again what the pane shows or open the settings on it
	// the next time.
	OnShow func(pane string)
	// OnClose runs after the settings have given the window back.
	OnClose func()

	about   *SettingsPane  // the last pane, nil for none
	given   []SettingsPane // the app's own panes
	panes   []SettingsPane // the app's own and About
	current string         // the name of the pane shown
	sub     *SettingsPane  // the subpage open over it, nil for none
	subFrom *unison.Panel  // what had the keyboard when the subpage opened
	subAt   float32        // how far down the pane was then

	side   *Sidebar
	search *SearchField
	lines  []settingsLine // what the list holds, in order
	none   *SidebarHeading
	back   *SidebarItem

	// pages are the pages that links open, made for the search (inside).
	pages  map[*ListRow]*SettingsPane
	seeks  bool // the first row found is still to be brought into view
	page   *Region
	holder *settingsPagePanel

	window *Window
	from   *unison.Panel // what had the keyboard when the settings opened
}

// settingsLine is one row of the list: a pane's item, or what stands over a
// group, its heading or the gap before panes without one.
type settingsLine struct {
	pane int // the pane's index; -1 over a group
	item *SidebarItem
	over *unison.Panel
}

// NewSettingsView returns the settings with the first pane shown, not yet
// open. about is what the last pane says about the app, nil for no such pane.
func NewSettingsView(ui *UI, about *About, panes ...SettingsPane) *SettingsView {
	v := &SettingsView{ui: ui}
	if about != nil {
		v.about = &SettingsPane{Name: "About", Symbol: "info", Content: Column(ui, SizeSpaceNear, aboutParts(ui, *about)...)}
	}
	v.search = NewSearchField(ui)
	v.search.Placeholder, v.search.Label = "Search settings", "Search settings"
	v.search.MatchedNoun = "page"
	v.search.OnChange = func(string) { v.filter() }
	keys := v.search.edit.KeyDownCallback
	v.search.edit.KeyDownCallback = func(key unison.KeyCode, mods mod.Modifiers, repeat bool) bool {
		if (key == unison.KeyReturn || key == unison.KeyNumPadEnter) && mods&mod.NonSticky == 0 {
			if first := v.found(); len(first) > 0 && v.search.Text() != "" {
				v.Show(v.panes[first[0]].Name)
			}
			return true
		}
		// The field keeps Escape while there is something to clear.
		if key == unison.KeyEscape && v.search.Text() == "" {
			return v.escape(key, mods)
		}
		return keys(key, mods, repeat)
	}
	head := Column(ui, Px(0), FullWidth(v.search))
	head.SetBorder(Insets(ui, SizeSpace, SizeSpace, SizeSpaceTight, SizeSpace))

	v.side = NewSidebar(ui)
	v.side.SetHead(head)
	v.none = NewSidebarHeading(ui, "No settings found")
	v.back = NewSidebarItem(ui, "Back", "arrow-left")
	v.back.OnClick = v.Close
	v.side.AddFooter(NewDivider(ui), v.back)
	v.side.SetLayout(syncing{Layout: v.side.Layout(), sync: func() { v.back.Text = cmp.Or(v.Back, "Back") }})
	v.side.KeyDownCallback = func(key unison.KeyCode, mods mod.Modifiers, _ bool) bool { return v.escape(key, mods) }

	v.holder = newSettingsPagePanel(v)
	v.page = NewRegion(ui, v.holder)
	v.page.KeyDownCallback = func(key unison.KeyCode, mods mod.Modifiers, _ bool) bool { return v.escape(key, mods) }
	v.SetPanes(panes...)
	return v
}

// Command is the Settings command, which opens the settings in w: at the foot of
// the sidebar or in Tools on the Windows form, and in the app menu on the macOS
// form (WIN-16). An app with several windows, or one that a Mac can leave with
// no window open, has a command of its own (StdSettings) that picks or opens
// the window and calls OpenIn.
func (v *SettingsView) Command(w *Window) *Command {
	return &Command{Std: StdSettings, Run: func() { v.OpenIn(w) }}
}

// Panes are the panes the app gave, in the order of the list, without About.
func (v *SettingsView) Panes() []SettingsPane { return slices.Clone(v.given) }

// Current is the name of the pane shown.
func (v *SettingsView) Current() string { return v.current }

// Window is the window the settings are open in, or nil.
func (v *SettingsView) Window() *Window { return v.window }

// Parts are the list and the page, for a picture of the settings that is not in
// a window. An app opens the settings with OpenIn, so that they are in the same
// place in every app.
func (v *SettingsView) Parts() (list *Sidebar, page *Region) { return v.side, v.page }

// SetPanes gives the settings other panes, with About still the last, as when an
// account with a pane of its own is added. The pane shown stays when there is
// still one of its name, with its subpage; the first is shown otherwise.
func (v *SettingsView) SetPanes(panes ...SettingsPane) {
	v.given = slices.Clone(panes)
	v.panes = slices.Clone(panes)
	if v.about != nil {
		v.panes = append(v.panes, *v.about)
	}
	v.lines, v.pages = nil, nil
	var rows []unison.Paneler
	for i, p := range v.panes {
		if i == 0 && p.Group != "" || i > 0 && p.Group != v.panes[i-1].Group {
			over := settingsGap(v.ui)
			if p.Group != "" {
				over = NewSidebarHeading(v.ui, p.Group).AsPanel()
			}
			v.lines = append(v.lines, settingsLine{pane: -1, over: over})
			rows = append(rows, over)
		}
		it := NewSidebarItem(v.ui, p.Name, p.Symbol)
		it.RefKey = "settings." + p.Name
		if p.Lead != nil {
			it.SetLead(p.Lead)
		}
		it.Counted, it.CountedPlural = "match", "matches"
		it.OnClick = func() { v.Show(p.Name) }
		v.lines = append(v.lines, settingsLine{pane: i, item: it})
		rows = append(rows, it)
	}
	v.side.setPlaces(append(rows, v.none)...)
	if v.index(v.current) < 0 {
		v.current, v.sub, v.subFrom = "", nil, nil
		if len(v.panes) > 0 {
			v.current = v.panes[0].Name
		}
	}
	v.filter()
	v.sync()
}

// settingsGap is the space over panes that have no heading, after some that
// do.
func settingsGap(ui *UI) *unison.Panel {
	p := unison.NewPanel()
	p.SetSizer(func(geom.Size) (minSize, prefSize, maxSize geom.Size) {
		h := float32(ui.Interface.Space())
		return geom.NewSize(0, h), geom.NewSize(0, h), geom.NewSize(unison.DefaultMaxSize, h)
	})
	p.Accessibility.Role = role.None
	return p
}

func (v *SettingsView) index(name string) int {
	return slices.IndexFunc(v.panes, func(p SettingsPane) bool { return p.Name == name })
}

// Show shows the pane of that name, without a subpage, and reports whether there
// is one. It is shown from its top, or from the first row found while there is a
// search.
func (v *SettingsView) Show(name string) bool {
	if v.index(name) < 0 {
		return false
	}
	v.seeks = v.search.Text() != ""
	if v.current == name && v.sub == nil {
		v.mark()
		return true
	}
	v.current, v.sub, v.subFrom = name, nil, nil
	v.sync()
	v.page.ScrollTo(0)
	if v.window != nil {
		if f := v.window.CurrentFocus(); f == nil || f.Window() == nil {
			v.giveKeyboard(nil)
		}
	}
	if v.OnShow != nil {
		v.OnShow(name)
	}
	return true
}

// OpenSubpage shows a page of the pane shown in its place, such as one
// account's breakdown, with the way back to the pane over its name. A row made
// by NewSettingPageLink does it by itself, and the search finds only what such
// rows open. The subpage's Symbol, Group and Lead are not used.
func (v *SettingsView) OpenSubpage(sub SettingsPane) {
	if v.sub == nil {
		_, v.subAt = v.page.Position()
		v.subFrom = nil
		if v.window != nil {
			v.subFrom = v.window.CurrentFocus()
		}
	}
	v.sub, v.seeks = &sub, v.search.Text() != ""
	v.sync()
	v.page.ScrollTo(0)
	// What opened it has left the window, so the keyboard goes to the way back.
	if v.window != nil {
		v.window.ValidateLayout()
		if back := v.holder.trail.FirstFocusableChild(); back != nil {
			back.RequestFocus()
		}
	}
}

// Subpage is the name of the subpage open, "" for none.
func (v *SettingsView) Subpage() string {
	if v.sub == nil {
		return ""
	}
	return v.sub.Name
}

// CloseSubpage goes back to the pane, where the reader left it.
func (v *SettingsView) CloseSubpage() {
	if v.sub == nil {
		return
	}
	from, at := v.subFrom, v.subAt
	v.sub, v.subFrom = nil, nil
	v.sync()
	v.page.ValidateLayout()
	v.page.ScrollTo(at)
	v.giveKeyboard(from)
}

// OpenIn shows the settings in w, in place of its sidebar and body, with the
// keyboard on the pane shown. Settings open in another window close there.
func (v *SettingsView) OpenIn(w *Window) {
	if v.window == w {
		return
	}
	if v.window != nil {
		v.Close()
	}
	from := w.CurrentFocus()
	if other := w.settingsView; other != nil {
		from = other.from
		other.window, other.from = nil, nil
	}
	v.window, v.from = w, from
	v.search.SetText("")
	v.filter()
	w.showSettings(v)
	w.ValidateLayout()
	for _, l := range v.lines {
		if l.item != nil && l.item.Selected {
			l.item.SetFocusable(true)
			l.item.RequestFocus()
		}
	}
}

// Close gives the window back its sidebar and body, and the keyboard to what
// had it when the settings opened.
func (v *SettingsView) Close() {
	w, from := v.window, v.from
	if w == nil {
		return
	}
	v.window, v.from = nil, nil
	v.sub, v.subFrom = nil, nil
	v.sync()
	v.pages = nil
	w.showSettings(nil)
	w.ValidateLayout()
	if from != nil && from.Window() == w.Window {
		from.RequestFocus()
	}
	if v.OnClose != nil {
		v.OnClose()
	}
}

// giveKeyboard puts the keyboard on p where it is still in the window, and on
// the pane's line otherwise.
func (v *SettingsView) giveKeyboard(p *unison.Panel) {
	if v.window == nil {
		return
	}
	if p != nil && p.Window() == v.window.Window {
		p.RequestFocus()
		return
	}
	for _, l := range v.lines {
		if l.item != nil && l.item.Selected && l.item.Window() != nil {
			l.item.RequestFocus()
		}
	}
}

// escape goes back one step on Escape, for a key nothing inside has taken.
func (v *SettingsView) escape(key unison.KeyCode, mods mod.Modifiers) bool {
	if key != unison.KeyEscape || mods&mod.NonSticky != 0 || v.window == nil {
		return false
	}
	if v.sub != nil {
		v.CloseSubpage()
	} else {
		v.Close()
	}
	return true
}

// windowKey is offered each key before the app's commands. It puts the keyboard
// in the search on Find's keys, before a Find command of the app, whose screen
// the settings cover, and answers Escape while nothing has the keyboard.
func (v *SettingsView) windowKey(key unison.KeyCode, mods mod.Modifiers) bool {
	w := v.window
	if w == nil || w.popupOpen() || w.focusKeepsFindKey(key, mods) {
		return false
	}
	if f := w.CurrentFocus(); (f == nil || f.Window() == nil) && v.escape(key, mods) {
		return true
	}
	for _, s := range StdKeys(StdFind, v.ui.form) {
		if s.Matches(v.ui.form, key, mods) {
			v.FocusSearch()
			return true
		}
	}
	return false
}

// FocusSearch puts the keyboard in the search field, opening the rail where
// the window is too narrow for the list.
func (v *SettingsView) FocusSearch() {
	w := v.window
	if w == nil {
		return
	}
	if w.SidebarCollapsed() {
		w.setRail(w.railHovered, true)
		w.ValidateLayout()
	}
	v.search.Focus()
	v.search.edit.SelectAll()
}

// found are the panes that hold every word of the search, all of them while it
// is empty.
func (v *SettingsView) found() []int {
	words := v.words()
	var out []int
	for i, p := range v.panes {
		if len(words) > 0 {
			held := p.words()
			if p.Content != nil && !holdsAll(held, words) {
				held = strings.Join(v.insideWords(p.Content.AsPanel(), []string{held}), "\n")
			}
			if !holdsAll(held, words) {
				continue
			}
		}
		out = append(out, i)
	}
	return out
}

// words are what the search finds the pane by, in lower case, a line each.
func (p *SettingsPane) words() string {
	out := append([]string{p.Name, p.Description, p.Group}, p.Find...)
	if p.Content != nil {
		out = settingsWords(p.Content.AsPanel(), out)
	}
	return strings.ToLower(strings.Join(out, "\n"))
}

// settingsWords adds the words p and what is inside it show to out, those of a
// select's closed list included.
func settingsWords(p *unison.Panel, out []string) []string {
	switch c := p.Self.(type) {
	case *SettingRow:
		// Not the choices it names while there is a search.
		return settingsWords(c.control.AsPanel(), append(out, c.Label, c.Description))
	case *SettingsSection:
		// The rows it hides for now are not among its children.
		out = append(out, c.Title, c.Foot)
		for _, r := range c.rows {
			out = settingsWords(r.AsPanel(), out)
		}
		return out
	case *Label:
		out = append(out, c.Text)
	case *SectionHeading:
		out = append(out, c.Text)
	case *Switch:
		out = append(out, c.Text)
	case *Check:
		out = append(out, c.Text)
	case *Button:
		out = append(out, plainWords(c.Text))
	case *Link:
		out = append(out, c.Text)
	case *Field:
		out = append(out, c.Label)
	case *Stepper:
		out = append(out, c.Label)
	case *Select:
		out = append(out, c.Label)
		for _, o := range c.Options {
			out = append(out, o.Label)
		}
	case *Segmented:
		out = append(out, c.Label)
		for _, o := range c.Options() {
			out = append(out, o.Label)
		}
	case *RadioGroup:
		out = append(out, c.Label)
		for _, o := range c.Options() {
			out = append(out, o.Label)
		}
	}
	for _, c := range p.Children() {
		out = settingsWords(c, out)
	}
	return out
}

// filter shows the lines of the panes found, and the headings over them.
func (v *SettingsView) filter() {
	words := v.words()
	if len(words) == 0 {
		v.pages = nil
	}
	found := v.found()
	for i := len(v.lines) - 1; i >= 0; i-- {
		l := v.lines[i]
		if l.item != nil {
			l.item.Hidden = !slices.Contains(found, l.pane)
			l.count(v.panes[l.pane].matches(words, v.insideWords))
			continue
		}
		// A heading shows while one of the panes under it does.
		l.over.Hidden = true
		for _, under := range v.lines[i+1:] {
			if under.item == nil {
				break
			}
			if !under.item.Hidden {
				l.over.Hidden = false
				break
			}
		}
	}
	v.none.Hidden = len(found) > 0
	v.search.Matches = -1
	if v.search.Text() != "" {
		v.search.Matches = len(found)
	}
	v.side.ScrollTo(0)
	v.side.MarkForLayoutAndRedraw()
	v.seeks = false
	v.mark()
}

// words are the words of the search, in lower case.
func (v *SettingsView) words() []string {
	return strings.Fields(strings.ToLower(v.search.Text()))
}

// mark marks what the search found on the page: its rows, and the words in
// them, in the title and description of the page and in those of a section. The
// page calls it as it is laid out, so rows that come later are marked too.
func (v *SettingsView) mark() {
	pane := v.shown()
	if v.holder == nil || pane == nil {
		return
	}
	words := v.words()
	found := pane.matches(words, v.insideWords)
	only := func(on bool) []string {
		if on {
			return words
		}
		return nil
	}
	v.holder.title.markWords(only(found.head))
	v.holder.about.markWords(only(found.head))
	var first *unison.Panel
	if pane.Content != nil {
		for _, s := range settingsSectionsIn(pane.Content.AsPanel(), nil) {
			on := slices.Contains(found.sections, s)
			s.titleWords.markWords(only(on))
			s.footWords.markWords(only(on))
			if on && first == nil {
				first = s.AsPanel()
			}
			for _, b := range s.boxes {
				on := slices.Contains(found.rows, b)
				b.setFound(on)
				v.nameWithin(b.AsPanel(), only(on))
				markWordsIn(b.AsPanel(), only(on))
			}
		}
	}
	if v.sub == nil {
		for _, l := range v.lines {
			if l.item != nil && v.panes[l.pane].Name == v.current {
				l.count(found)
			}
		}
	}
	if len(found.rows) > 0 {
		first = found.rows[0].AsPanel()
	}
	if v.seeks && v.window != nil && first != nil {
		v.seeks = false
		// Once the page is laid out with what it shows now.
		unison.InvokeTask(func() { v.bringIntoView(first) })
	}
}

// count puts how many rows the search found on the line's pane beside its name,
// and nothing where it found none, as when it found the pane by its name.
func (l settingsLine) count(found settingsFound) {
	n := len(found.rows)
	if n == 0 {
		n = -1
	}
	if l.item.Count != n {
		l.item.Count = n
		l.item.MarkForLayoutAndRedraw()
	}
}

// nameWithin has every setting inside p name what the search found in it that
// it does not show: the choices in its closed list, or the settings on the page
// it opens. The row would otherwise be marked with nothing on it to say why.
func (v *SettingsView) nameWithin(p *unison.Panel, words []string) {
	switch r := p.Self.(type) {
	case *ListRow:
		if r.page == nil {
			break
		}
		var found []string
		if missing := wordsMissing(strings.Join(settingsWords(p, nil), "\n"), words); len(missing) > 0 {
			found = v.inside(r).named(missing)
		}
		r.setting.showWithin("Inside: ", found)
		return
	case *SettingRow:
		shown, options := closedLists(r.control.AsPanel(), []string{r.Label, r.Description}, nil)
		missing := wordsMissing(strings.Join(shown, "\n"), words)
		var found []string
		for _, o := range options {
			if !slices.Contains(found, o) && holdsOne(strings.ToLower(o), missing) {
				found = append(found, o)
			}
		}
		lead := "Choice: "
		if len(found) > 1 {
			lead = "Choices: "
		}
		r.showWithin(lead, found)
		return
	}
	for _, c := range p.Children() {
		v.nameWithin(c, words)
	}
}

// closedLists adds the words a setting's control shows to shown, and the choices
// in its closed lists to options.
func closedLists(p *unison.Panel, shown, options []string) (_, _ []string) {
	switch c := p.Self.(type) {
	case *Select:
		for _, o := range c.Options {
			options = append(options, o.Label)
		}
		return shown, options
	case *Label:
		shown = append(shown, c.Text)
	case *Segmented, *RadioGroup, *Button, *Link, *Check, *Switch:
		return settingsWords(p, shown), options
	}
	for _, c := range p.Children() {
		shown, options = closedLists(c, shown, options)
	}
	return shown, options
}

// wordsMissing are those of words that shown does not hold.
func wordsMissing(shown string, words []string) []string {
	shown = strings.ToLower(shown)
	var out []string
	for _, w := range words {
		if !strings.Contains(shown, w) {
			out = append(out, w)
		}
	}
	return out
}

// named are the names of what on the pane holds words: its settings, or else its
// sections, or else the further words it is found by.
func (p *SettingsPane) named(words []string) []string {
	var out []string
	add := func(name string) {
		if name != "" && !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	found := p.matches(words, nil)
	for _, b := range found.rows {
		add(settingName(b.AsPanel()))
	}
	if len(out) == 0 {
		for _, s := range found.sections {
			add(s.Title)
		}
	}
	if len(out) == 0 {
		for _, f := range p.Find {
			if holdsOne(strings.ToLower(f), words) {
				add(f)
			}
		}
	}
	return out
}

// settingName is the name of the first setting inside p, and its first words
// where it has none.
func settingName(p *unison.Panel) string {
	switch r := p.Self.(type) {
	case *SettingRow:
		return r.Label
	case *ListRow:
		if r.Label != "" {
			return r.Label
		}
	case *Label:
		return r.Text
	}
	for _, c := range p.Children() {
		if name := settingName(c); name != "" {
			return name
		}
	}
	return ""
}

// inside is the page a link opens, as it was when the search began.
func (v *SettingsView) inside(r *ListRow) *SettingsPane {
	p, ok := v.pages[r]
	if !ok {
		made := r.page()
		p = &made
		if v.pages == nil {
			v.pages = map[*ListRow]*SettingsPane{}
		}
		v.pages[r] = p
	}
	return p
}

// insideWords are the words on the pages that the links inside p open. A link on
// one of those pages is not followed.
func (v *SettingsView) insideWords(p *unison.Panel, out []string) []string {
	switch c := p.Self.(type) {
	case *ListRow:
		if c.page != nil {
			return append(out, v.inside(c).words())
		}
	case *SettingsSection:
		// The rows it hides for now are not among its children.
		for _, r := range c.rows {
			out = v.insideWords(r.AsPanel(), out)
		}
		return out
	}
	for _, c := range p.Children() {
		out = v.insideWords(c, out)
	}
	return out
}

// markWordsIn marks the words in every label inside p.
func markWordsIn(p *unison.Panel, words []string) {
	if l, ok := p.Self.(*Label); ok {
		l.markWords(words)
	}
	for _, c := range p.Children() {
		markWordsIn(c, words)
	}
}

// settingsFound is what the search found on one pane.
type settingsFound struct {
	head     bool               // the pane's name and description
	sections []*SettingsSection // by their title and the line under them
	rows     []*settingsBox
}

// matches are the parts of the pane that hold every one of words, or, where the
// words are spread over the pane, those that hold one of them. inside, where it
// is not nil, adds the words on the pages a row opens to the row's.
func (p *SettingsPane) matches(words []string, inside func(*unison.Panel, []string) []string) settingsFound {
	var whole, some settingsFound
	if len(words) == 0 {
		return whole
	}
	holds := func(parts ...string) (all, one bool) {
		held := strings.ToLower(strings.Join(parts, "\n"))
		return holdsAll(held, words), holdsOne(held, words)
	}
	whole.head, some.head = holds(p.Name, p.Description)
	if p.Content != nil {
		for _, s := range settingsSectionsIn(p.Content.AsPanel(), nil) {
			all, one := holds(s.Title, s.Foot)
			if all {
				whole.sections = append(whole.sections, s)
			}
			if one {
				some.sections = append(some.sections, s)
			}
			for i, b := range s.boxes {
				row := s.rows[i].AsPanel()
				if row.Hidden {
					continue
				}
				held := settingsWords(row, nil)
				if inside != nil {
					held = inside(row, held)
				}
				all, one := holds(held...)
				if all {
					whole.rows = append(whole.rows, b)
				}
				if one {
					some.rows = append(some.rows, b)
				}
			}
		}
	}
	if whole.head || len(whole.sections) > 0 || len(whole.rows) > 0 {
		return whole
	}
	return some
}

// holdsAll reports whether s holds every one of words.
func holdsAll(s string, words []string) bool {
	return !slices.ContainsFunc(words, func(w string) bool { return !strings.Contains(s, w) })
}

// holdsOne reports whether s holds one of words.
func holdsOne(s string, words []string) bool {
	return slices.ContainsFunc(words, func(w string) bool { return strings.Contains(s, w) })
}

// settingsSectionsIn adds the sections inside p to out, top to bottom.
func settingsSectionsIn(p *unison.Panel, out []*SettingsSection) []*SettingsSection {
	if s, ok := p.Self.(*SettingsSection); ok {
		return append(out, s)
	}
	for _, c := range p.Children() {
		out = settingsSectionsIn(c, out)
	}
	return out
}

// bringIntoView scrolls the page to p: not at all where p is in view from the
// page's top, which keeps the title in sight, and otherwise with p in the
// middle.
func (v *SettingsView) bringIntoView(p *unison.Panel) {
	if v.window == nil || p.Window() != v.window.Window {
		return
	}
	v.window.ValidateLayout()
	box := v.holder.RectFromRoot(p.RectToRoot(p.ContentRect(true)))
	box.Y += float32(v.ui.Interface.ViewMargin())
	at := float32(0)
	if view := v.page.ViewHeight(); box.Bottom() > view {
		at = min(box.Y-float32(v.ui.Interface.Space()), box.Center().Y-view/2)
	}
	v.page.ScrollTo(at)
}

// shown is the pane or the subpage on the page, nil with no panes.
func (v *SettingsView) shown() *SettingsPane {
	if v.sub != nil {
		return v.sub
	}
	if i := v.index(v.current); i >= 0 {
		return &v.panes[i]
	}
	return nil
}

// sync marks the pane shown in the list and puts it on the page.
func (v *SettingsView) sync() {
	for _, l := range v.lines {
		if l.item != nil {
			l.item.Selected = v.panes[l.pane].Name == v.current
			l.item.MarkForRedraw()
		}
	}
	v.holder.sync()
	v.mark()
	v.holder.MarkForLayoutRecursivelyUpward()
	v.holder.MarkForRedraw()
}

// settingsPagePanel is what the page scrolls: the way back to the pane on a
// subpage, the title, the description and the content, in a column of a
// readable width in the middle of the page, or as wide as the page for a pane
// that is Wide.
type settingsPagePanel struct {
	unison.Panel
	v     *SettingsView
	trail *Breadcrumb
	title *Label
	about *Label
	shown *SettingsPane
	// content holds the pane's Content, a wider space under the head than is
	// between its lines.
	content *unison.Panel
	column  *unison.Panel
}

func newSettingsPagePanel(v *SettingsView) *settingsPagePanel {
	p := &settingsPagePanel{v: v}
	p.Self = p
	p.trail = NewBreadcrumb(v.ui)
	p.trail.OnActivate = func(Crumb) { v.CloseSubpage() }
	p.title = NewLabel(v.ui, "")
	p.title.Role, p.title.Weight, p.title.Heading = RoleDisplay, text.Bold, true
	p.about = NewLabel(v.ui, "")
	p.about.Ink, p.about.Wrap = InkTextMuted, true
	p.content = FullWidth(Column(v.ui, Px(0)))
	p.content.SetBorder(Insets(v.ui, SizeSpaceWide, nil, nil, nil))
	p.column = Column(v.ui, SizeSpaceNear)
	p.AddChild(p.column)
	p.SetLayout(p)
	p.Accessibility.Role = role.None
	return p
}

// sync puts the pane shown in the column.
func (p *settingsPagePanel) sync() {
	p.shown = p.v.shown()
	var parts []unison.Paneler
	if p.shown != nil {
		if p.v.sub != nil {
			p.trail.Trail = []Crumb{{Label: p.v.current}, {Label: p.shown.Name}}
			parts = append(parts, Left(p.trail))
		}
		p.title.Text, p.about.Text = p.shown.Name, p.shown.Description
		parts = append(parts, p.title)
		if p.shown.Description != "" {
			parts = append(parts, FullWidth(p.about))
		}
		if p.shown.Content != nil {
			showOnly(p.content, FullWidth(p.shown.Content))
			parts = append(parts, p.content)
		}
		p.column.Accessibility.Role, p.column.Accessibility.Name = role.Group, p.shown.Name
	}
	showOnly(p.column, parts...)
}

// settingsWidth is the readable width of the page, so that a setting's control
// stays near its name in a wide window.
var settingsWidth = Px(720)

func (p *settingsPagePanel) width(available float32) float32 {
	most := float32(settingsWidth.Of(p.v.ui))
	if available <= 0 || p.shown != nil && p.shown.Wide {
		return max(available, 0)
	}
	return min(available, most)
}

// LayoutSizes implements unison.Layout.
func (p *settingsPagePanel) LayoutSizes(_ *unison.Panel, hint geom.Size) (minSize, prefSize, maxSize geom.Size) {
	// A row that names the choices found is a line taller.
	p.v.mark()
	w := p.width(hint.Width)
	if w == 0 {
		w = float32(settingsWidth.Of(p.v.ui))
	}
	cmin, cp, _ := p.column.Sizes(geom.NewSize(w, 0))
	return geom.NewSize(cmin.Width, cp.Height), geom.NewSize(w, cp.Height), geom.NewSize(unison.DefaultMaxSize, cp.Height)
}

// PerformLayout implements unison.Layout.
func (p *settingsPagePanel) PerformLayout(target *unison.Panel) {
	p.v.mark()
	r := target.ContentRect(false)
	w := p.width(r.Width)
	_, cp, _ := p.column.Sizes(geom.NewSize(w, 0))
	p.column.SetFrameRect(toWholePixels(target, geom.NewRect(r.X+(r.Width-w)/2, r.Y, w, cp.Height)))
}
