package kvitui

import (
	"log/slog"
	"slices"

	"github.com/kvit-s/kvit-ui/kvitui/text"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/accessibility"
	"github.com/richardwilkes/unison/enums/mod"
	"github.com/richardwilkes/unison/enums/role"
)

// MenuBar is a main window's menus, built from the app's commands, with the
// platform's standard menus in its standard order (CMD-1 to CMD-8). A
// standard command goes in its standard menu at its standard place without
// being told where: Save in File, Copy in Edit, Settings last in Tools on the
// Windows form and in the app menu on the macOS form, Exit last in File on
// the Windows form and Quit last in the app menu on the macOS form. The
// app's own commands go in a standard menu with AddTo or in a menu of their
// own with AddMenu; lines that change while the app runs, such as recent
// folders, are made by a function each time their menu opens, given to
// AddToFunc or AddMenuFunc.
//
// On the Windows form, which Linux takes, the bar is drawn by Kvit across
// the top of the window: File, Edit, View, the app's menus, Tools, Help,
// each with an access key. A press on a title opens its menu; Alt on its own
// or F10 puts the keyboard in the bar, and Alt with a title's letter opens
// that menu. On the macOS form on a Mac it is the system's menu bar: the app
// menu, File, Edit, Format, View, the app's menus, Window and Help. The app
// has one system menu bar for all its windows, which shows the menus of the
// bar of the window in front, each menu asking that bar for its lines as it
// opens. On the macOS form elsewhere, as in a test or the gallery, Kvit draws the macOS
// menus in the window, so the form can be seen on any system.
//
// Window.SetMenuBar puts the bar in a window and makes the window answer
// the keys of every command on it.
type MenuBar struct {
	unison.Panel
	ui    *UI
	std   []*Command
	extra map[StdMenu][]lineGroup
	own   []ownMenu

	window   *Window
	lit      int   // the title lit while the keyboard is in the bar, -1 for none
	openAt   int   // the title whose menu is open, -1 for none
	open     *menu // the menu open under a title
	previous *unison.Panel
	active   bool // the keyboard is in the bar
	altAlone bool // Alt is down with nothing else pressed since
	native   unison.Menu
}

// BarMenu is one menu of a menu bar: its title and its lines.
type BarMenu struct {
	// Title is the menu's name, with an access key: "&File".
	Title string
	// Items are its lines.
	Items []MenuItem
	// std is the standard menu it is, MenuNone for one of the app's.
	std StdMenu
	// own is which of the app's own menus it is, when std is MenuNone.
	own int
}

// barKey names a menu the same way on every window's bar: a standard menu by
// its kind, one of the app's own by its title without the access key. The
// system's menu bar on a Mac finds a menu on the bar in front by it.
type barKey struct {
	std   StdMenu
	title string
}

func (m BarMenu) key() barKey {
	if m.std != MenuNone {
		return barKey{std: m.std}
	}
	title, _, _ := AccessText(m.Title)
	return barKey{title: title}
}

// lineGroup is lines given to a menu bar: fixed ones, or a function that
// makes them each time their menu opens.
type lineGroup struct {
	items []MenuItem
	make  func() []MenuItem
}

// lines are the group's lines now, calling its function for them.
func (g lineGroup) lines() []MenuItem {
	if g.make != nil {
		return g.make()
	}
	return g.items
}

// ownMenu is one of the app's own menus: its title and its lines.
type ownMenu struct {
	title string
	lines lineGroup
}

// NewMenuBar returns an empty menu bar.
func NewMenuBar(ui *UI) *MenuBar {
	b := &MenuBar{ui: ui, extra: map[StdMenu][]lineGroup{}, lit: -1, openAt: -1}
	b.Self = b
	OpensPopup(b)
	b.SetSizer(b.sizes)
	b.DrawCallback = b.draw
	b.MouseDownCallback = func(where geom.Point, _, _ int, _ mod.Modifiers) bool {
		if i := b.titleAt(where); i >= 0 {
			if b.openAt == i {
				b.closeMenu(true)
			} else {
				b.openMenu(i, false)
			}
		}
		return true
	}
	b.MouseMoveCallback = func(where geom.Point, _ mod.Modifiers) bool {
		// With one menu open, the pointer moving onto another title opens
		// that one instead, as every menu bar does.
		if i := b.titleAt(where); i >= 0 && b.openAt >= 0 && i != b.openAt {
			b.openMenu(i, false)
		}
		return true
	}
	b.KeyDownCallback = b.keyDown
	b.LostFocusCallback = func() {
		if b.active && b.open == nil {
			b.leave(false)
		}
	}
	return b
}

// Add puts standard commands in their standard menus at their standard
// places in the app's form. A command of the app's own belongs in AddTo or
// AddMenu, and is left out with a warning.
func (b *MenuBar) Add(cmds ...*Command) *MenuBar {
	for _, c := range cmds {
		if c == nil {
			continue
		}
		if c.Std == StdNone {
			slog.Warn("kvitui: MenuBar.Add takes standard commands; give the app's own to AddTo or AddMenu", "command", c.Name)
			continue
		}
		b.std = append(b.std, c)
	}
	b.MarkForLayoutAndRedraw()
	return b
}

// AddTo puts the app's own lines in one of the standard menus, as a group
// of their own: in View before the standard lines (the window's parts and
// panes come first, CMD-6), in File before Exit, in Tools before Settings,
// and after the standard lines elsewhere.
func (b *MenuBar) AddTo(menu StdMenu, items ...MenuItem) *MenuBar {
	b.extra[menu] = append(b.extra[menu], lineGroup{items: items})
	b.MarkForLayoutAndRedraw()
	return b
}

// AddToFunc puts lines in one of the standard menus, where AddTo puts them,
// that lines makes each time the menu opens: for lines that come and go
// while the app runs, such as recent folders or the open folder's
// templates, and for a submenu whose lines change. The menu is in the bar
// whatever lines returns, so its title stays put.
//
// lines belongs to the bar's window, and makes the lines for that window.
// On the macOS form on a Mac, where the app has one system menu bar for all
// its windows, each menu asks the bar of the window in front, so two
// windows show their own lines. lines may be called more often than the menu
// opens, so it should only read: it is also called by Commands, Menus and
// SetMenuBar, and on a Mac the system may fill a menu to look for a key.
//
// The commands on the lines it returns when SetMenuBar puts the bar in a
// window are the ones whose keys the window answers; a command with a key
// is best made once and returned on every call.
func (b *MenuBar) AddToFunc(menu StdMenu, lines func() []MenuItem) *MenuBar {
	if lines != nil {
		b.extra[menu] = append(b.extra[menu], lineGroup{make: lines})
		b.MarkForLayoutAndRedraw()
	}
	return b
}

// AddMenu adds a menu of the app's own, after View and before Tools (or
// Window): title in sentence case, with its access key, "&Transaction".
func (b *MenuBar) AddMenu(title string, items ...MenuItem) *MenuBar {
	b.own = append(b.own, ownMenu{title: title, lines: lineGroup{items: items}})
	b.MarkForLayoutAndRedraw()
	return b
}

// AddMenuFunc adds a menu of the app's own, where AddMenu puts it, whose
// lines are made by lines each time it opens; AddToFunc says when lines is
// called and for which window.
func (b *MenuBar) AddMenuFunc(title string, lines func() []MenuItem) *MenuBar {
	if lines != nil {
		b.own = append(b.own, ownMenu{title: title, lines: lineGroup{make: lines}})
		b.MarkForLayoutAndRedraw()
	}
	return b
}

// Commands are every command on the bar, standard and the app's own, each
// once, in menu order. The functions given to AddToFunc and AddMenuFunc are
// called for the lines they make now.
func (b *MenuBar) Commands() []*Command {
	var out []*Command
	var walk func(items []MenuItem)
	walk = func(items []MenuItem) {
		for _, it := range items {
			if it.Command != nil && !slices.Contains(out, it.Command) {
				out = append(out, it.Command)
			}
			walk(it.Items)
		}
	}
	for _, m := range b.Menus() {
		walk(m.Items)
	}
	for _, c := range b.std {
		if !slices.Contains(out, c) {
			out = append(out, c)
		}
	}
	return out
}

// barTitle is a menu's title as the bar shows it, without its access-key
// marker, and where the access key is in it: in title case on the macOS form,
// but for the app menu's, which is the app's name (WRD-6).
func (u *UI) barTitle(m BarMenu) (words string, at int) {
	words, _, at = AccessText(m.Title)
	if m.std != MenuApp {
		words = u.CommandCase(words)
	}
	return words, at
}

// titleLayouts are the titles as drawn, without their access-key markers.
func (b *MenuBar) titleLayouts() []*text.Layout {
	ui, t := b.ui, b.ui.Theme.Tokens()
	var out []*text.Layout
	for _, m := range b.layout() {
		words, at := ui.barTitle(m)
		weight := text.Regular
		if m.std == MenuApp {
			weight = text.Bold
		}
		st := ui.Type(RoleBody, weight, t.TextPrimary)
		spans := []text.Span{{Text: words, Style: st}}
		// The access keys are underlined while the keyboard is in the bar or
		// Alt is held, or always where the system asks (KEY-15); the macOS
		// form has none.
		if at >= 0 && !ui.Mac() && (b.active || b.altAlone || ui.UnderlineAccessKeys) {
			rs := []rune(words)
			key := st
			key.Underline = true
			spans = []text.Span{{Text: string(rs[:at]), Style: st}, {Text: string(rs[at : at+1]), Style: key}, {Text: string(rs[at+1:]), Style: st}}
		}
		out = append(out, ui.Fonts.Layout(spans, text.Options{}))
	}
	return out
}

// titleBoxes are where the titles are, in the bar's coordinates.
func (b *MenuBar) titleBoxes() []geom.Rect {
	m := b.ui.Interface
	r := b.ContentRect(false)
	pad := float32(m.Space())
	x := r.X + float32(m.SpaceNear())
	if l, ok := b.ui.lookMetrics(); ok {
		// Each title's box is its ground and the space round it.
		pad = float32(m.Px(l.MenuBarPadding) + m.Px(l.MenuBarInsetX))
		x = r.X
	}
	var out []geom.Rect
	for _, l := range b.titleLayouts() {
		w, _ := l.Size()
		out = append(out, geom.NewRect(x, r.Y, w+2*pad, r.Height))
		x += w + 2*pad
	}
	return out
}

func (b *MenuBar) titleAt(where geom.Point) int {
	for i, box := range b.titleBoxes() {
		if where.In(box) {
			return i
		}
	}
	return -1
}

func (b *MenuBar) sizes(geom.Size) (minSize, prefSize, maxSize geom.Size) {
	m := b.ui.Interface
	if b.isNative() {
		return geom.Size{}, geom.Size{}, geom.Size{}
	}
	w := float32(0)
	for _, box := range b.titleBoxes() {
		w = max(w, box.Right())
	}
	h := float32(m.RowHeightCompact())
	if l, ok := b.ui.lookMetrics(); ok {
		h = float32(m.Px(l.MenuBarHeight))
	}
	return geom.NewSize(w, h), geom.NewSize(w, h), geom.NewSize(unison.DefaultMaxSize, h)
}

func (b *MenuBar) draw(gc *unison.Canvas, _ geom.Rect) {
	ui, t, m := b.ui, b.ui.Theme.Tokens(), b.ui.Interface
	p := painterFor(gc, ui)
	r := b.ContentRect(false)
	look, inLook := ui.systemLook()
	if inLook {
		p.fill(r, t.PanelBackground)
	} else {
		p.fill(r, t.WindowBackground)
	}
	if !ui.layered() {
		ui.drawRule(p, geom.NewRect(r.X, r.Bottom()-float32(m.Hairline()), r.Width, float32(m.Hairline())))
	}
	boxes := b.titleBoxes()
	for i, l := range b.titleLayouts() {
		box := boxes[i]
		switch {
		case inLook:
			b.drawLookTitle(p, look, i)
		case i == b.openAt:
			p.fill(box, t.SelectionTint)
		case i == b.lit:
			p.fill(box, t.HoverTint)
		}
		w, h := l.Size()
		l.Draw(gc, box.X+(box.Width-w)/2, box.Y+(box.Height-h)/2)
	}
}

// titleGround is the part of a title's box a system look marks.
func (b *MenuBar) titleGround(l systemLook, i int) geom.Rect {
	return b.titleBoxes()[i].Inset(geom.NewSymmetricInsets(l.px(l.m.MenuBarInsetX), l.px(l.m.MenuBarInsetY)))
}

// drawLookTitle draws the ground of the title at index i in a system look
// while its menu is open or it is lit, and Windows' focus ring round it while
// the keyboard is on it.
func (b *MenuBar) drawLookTitle(p painter, l systemLook, i int) {
	ground, radius := b.titleGround(l, i), l.px(l.m.MenuLineRadius)
	switch {
	case i == b.openAt:
		p.roundTint(ground, radius, l.c.SubtlePressed.Color, float32(l.c.SubtlePressed.Share))
	case i == b.lit:
		p.roundTint(ground, radius, l.c.SubtleHover.Color, float32(l.c.SubtleHover.Share))
		if b.active && l.m.FocusInner > 0 {
			l.drawRing(p.gc, ground, radius)
		}
	}
}

// OpenMenu opens the menu under the title at index i, as a press on the
// title does.
func (b *MenuBar) OpenMenu(i int) { b.openMenu(i, false) }

// openMenu opens the menu under a title, with its first line lit when
// first is set, as opening it from the keyboard does.
func (b *MenuBar) openMenu(i int, first bool) {
	menus := b.layout()
	if i < 0 || i >= len(menus) {
		return
	}
	w := b.ui.windowOf(b)
	if w == nil {
		return
	}
	if b.open != nil {
		// Moving from one menu to the next keeps the keyboard in the bar.
		prev := b.open
		b.open = nil
		prev.onSide = nil
		prev.close()
	}
	if b.previous == nil {
		b.previous = w.CurrentFocus()
	}
	focus := b.previous
	// The lines are made now, as the menu opens, so lines that a function
	// gives are as they are at this moment.
	items := b.ui.menuLines(b.linesOf(menus[i]), false, focus, b.window)
	title, _ := b.ui.barTitle(menus[i])
	mn := newMenu(b.ui, title, items)
	mn.previous = b.previous
	mn.onSide = func(dir int) {
		n := len(b.layout())
		b.openMenu((i+dir+n)%n, true)
	}
	mn.onClose = func() {
		if b.open == mn {
			b.open, b.openAt = nil, -1
			b.leave(true)
		}
	}
	b.open, b.openAt, b.lit = mn, i, i
	box := b.titleBoxes()[i]
	if l, ok := b.ui.systemLook(); ok {
		// Level with the ground of its title.
		ground := b.titleGround(l, i)
		box.X, box.Width = ground.X, ground.Width
	}
	mn.open(b, geom.NewRect(box.X, box.Y, box.Width, box.Height))
	if first {
		mn.ringLit(true)
		mn.light(mn.step(-1, 1))
	}
	b.MarkForRedraw()
}

// closeMenu closes the open menu, keeping the keyboard in the bar when keep
// is set.
func (b *MenuBar) closeMenu(keep bool) {
	if b.open == nil {
		return
	}
	mn := b.open
	b.open, b.openAt = nil, -1
	mn.onClose = nil
	mn.close()
	if keep && b.active {
		b.RequestFocus()
	} else {
		b.leave(true)
	}
	b.MarkForRedraw()
}

// enter puts the keyboard in the bar, its first title lit, as Alt or F10
// does.
func (b *MenuBar) enter() {
	if len(b.layout()) == 0 || b.isNative() {
		return
	}
	w := b.ui.windowOf(b)
	if w == nil {
		return
	}
	if !b.active {
		b.previous = w.CurrentFocus()
	}
	b.active, b.lit = true, max(0, b.lit)
	b.SetFocusable(true)
	b.RequestFocus()
	b.MarkForRedraw()
}

// leave takes the keyboard out of the bar, back to where it was when
// giveBack is set.
func (b *MenuBar) leave(giveBack bool) {
	previous := b.previous
	b.active, b.lit, b.previous = false, -1, nil
	b.SetFocusable(false)
	b.MarkForRedraw()
	if giveBack && previous != nil && previous.Window() != nil && b.open == nil {
		previous.RequestFocus()
	}
}

func (b *MenuBar) keyDown(key unison.KeyCode, mods mod.Modifiers, _ bool) bool {
	if !b.active {
		return false
	}
	n := len(b.layout())
	switch key {
	case unison.KeyLeft:
		b.lit = (b.lit - 1 + n) % n
	case unison.KeyRight:
		b.lit = (b.lit + 1) % n
	case unison.KeyDown, unison.KeyReturn, unison.KeyNumPadEnter, unison.KeySpace:
		b.openMenu(b.lit, true)
		return true
	case unison.KeyEscape, unison.KeyF10, unison.KeyTab:
		b.leave(true)
		return true
	default:
		if mods&(mod.Control|mod.Command) == 0 {
			if i := b.accessIndex(key); i >= 0 {
				b.openMenu(i, true)
				return true
			}
		}
		return false
	}
	b.MarkForRedraw()
	return true
}

// accessIndex is the menu whose title has the access key typed, or -1.
func (b *MenuBar) accessIndex(key unison.KeyCode) int {
	typed, ok := typedLetter(key)
	if !ok || b.ui.Mac() {
		return -1
	}
	for i, m := range b.layout() {
		if _, k, _ := AccessText(m.Title); k == typed {
			return i
		}
	}
	return -1
}

// typedLetter is the lower-case letter or digit a key types.
func typedLetter(key unison.KeyCode) (rune, bool) {
	switch {
	case key >= unison.KeyA && key <= unison.KeyZ:
		return rune('a' + int(key-unison.KeyA)), true
	case key >= unison.Key0 && key <= unison.Key9:
		return rune('0' + int(key-unison.Key0)), true
	}
	return 0, false
}

// windowKeyDown is offered every key press in the bar's window first: Alt
// with a title's letter opens its menu, F10 puts the keyboard in the bar,
// and Alt pressed on its own is noted, to put the keyboard in the bar when
// it is let go with nothing pressed in between.
func (b *MenuBar) windowKeyDown(key unison.KeyCode, mods mod.Modifiers) bool {
	if b.isNative() || b.ui.Mac() {
		return false
	}
	if key == unison.KeyLOption || key == unison.KeyROption {
		b.altAlone = mods&mod.NonSticky&^mod.Option == 0
		b.MarkForRedraw()
		return false
	}
	if b.altAlone {
		b.altAlone = false
		b.MarkForRedraw()
	}
	if key == unison.KeyF10 && mods&mod.NonSticky == 0 {
		if b.active {
			b.leave(true)
		} else {
			b.enter()
		}
		return true
	}
	if mods&mod.NonSticky == mod.Option {
		if i := b.accessIndex(key); i >= 0 {
			b.enter()
			b.openMenu(i, true)
			return true
		}
	}
	return false
}

// windowKeyUp puts the keyboard in the bar when Alt is let go after being
// pressed on its own, and takes it out again on a second Alt.
func (b *MenuBar) windowKeyUp(key unison.KeyCode) {
	if (key == unison.KeyLOption || key == unison.KeyROption) && b.altAlone {
		b.altAlone = false
		if b.active && b.open == nil {
			b.leave(true)
		} else if !b.active {
			b.enter()
		}
		b.MarkForRedraw()
	}
}

// ProvideAccessibility describes the bar and its menus' titles.
func (b *MenuBar) ProvideAccessibility(bl *unison.AccessibilityBuilder) {
	n := bl.Node()
	n.Role = role.MenuBar
	n.Name = "Menu bar"
	if b.isNative() {
		n.Ignored = true
		return
	}
	boxes := b.titleBoxes()
	for i, m := range b.layout() {
		box := boxes[i]
		id := bl.AddVirtualChild(i, func(v *accessibility.Node) {
			v.Role = role.MenuItem
			v.Name, _ = b.ui.barTitle(m)
			v.Bounds = box
			v.Focusable = true
			v.Expandable, v.Expanded = true, b.openAt == i
			v.Actions = v.Actions.With(accessibility.Press, accessibility.Expand, accessibility.Collapse)
		})
		if b.active && i == b.lit {
			bl.FocusChild(id)
		}
	}
}

// PerformAccessibilityAction opens or closes a menu for a screen reader.
func (b *MenuBar) PerformAccessibilityAction(req accessibility.ActionRequest) bool {
	i, ok := req.Key.(int)
	if !ok || i < 0 || i >= len(b.layout()) {
		return false
	}
	switch req.Action {
	case accessibility.Press, accessibility.Expand:
		b.openMenu(i, true)
	case accessibility.Collapse:
		b.closeMenu(false)
	default:
		return false
	}
	return true
}

// SetMenuBar puts a menu bar in the window, across the top on the Windows
// form and in the system's menu bar on the macOS form on a Mac, and makes the
// window answer the keys of every command on it.
func (w *Window) SetMenuBar(b *MenuBar) {
	if w.menuBar != nil {
		w.menuBar.window = nil
	}
	w.menuBar = b
	if b != nil {
		b.window = w
		// A refused key is reported by AddCommands; the command still runs
		// from its line.
		_ = w.AddCommands(b.Commands()...)
		if b.isNative() {
			b.installNative(w)
		}
	}
	w.rebuild()
}

// MenuBar is the window's menu bar, or nil.
func (w *Window) MenuBar() *MenuBar { return w.menuBar }

// sidebarCommands are the commands the items of the window's sidebar run, which
// is the app's own while the settings are shown in its place.
func (w *Window) sidebarCommands() []*Command {
	side := w.sidebar
	if w.settingsView != nil {
		side = w.behindSidebar
	}
	if side == nil {
		return nil
	}
	if s, ok := side.AsPanel().Self.(*Sidebar); ok {
		return s.Commands()
	}
	return nil
}

// OffSurface are the commands the window runs, by their keys or from a
// button, that are on none of its command surfaces: not on its menu bar, not
// in its sidebar, and not on a toolbar in it or in that toolbar's More menu. Every command
// belongs on a visible surface (CMD-1); one reached only by a key, a button
// or a context menu cannot be found.
func (w *Window) OffSurface() []*Command {
	on := w.sidebarCommands()
	if w.menuBar != nil {
		on = append(on, w.menuBar.Commands()...)
	}
	var runs []*Command
	add := func(c *Command) {
		if c != nil && !slices.Contains(runs, c) {
			runs = append(runs, c)
		}
	}
	for _, c := range w.commands {
		add(c)
	}
	var walk func(p *unison.Panel)
	walk = func(p *unison.Panel) {
		switch v := p.Self.(type) {
		case *Toolbar:
			on = append(on, v.Commands()...)
			return
		case *Button:
			add(v.Command)
		case *IconButton:
			add(v.Command)
		}
		for _, c := range p.Children() {
			walk(c)
		}
	}
	walk(w.Content())
	var out []*Command
	for _, c := range runs {
		if !slices.Contains(on, c) {
			out = append(out, c)
		}
	}
	return out
}
