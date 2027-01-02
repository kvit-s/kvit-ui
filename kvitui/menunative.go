package kvitui

import (
	"runtime"
	"slices"

	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/check"
)

// menuIDs numbers the lines of native menus, clear of the ids unison and an
// application's menu bar use.
var menuIDs = 0x40000000

// systemMenus reports whether unison's menus are the system's own, as they are
// on a Mac, and menuFactory makes them. Tests set both, to see on any system
// what a Mac is asked for.
var (
	systemMenus = runtime.GOOS == "darwin"
	menuFactory = unison.DefaultMenuFactory
)

// nativeMenuAt opens unison's menu: the system's own on macOS, and drawn by
// unison outside a Kvit window elsewhere. list is set for a select's options.
// Where the system's menu opens is tested as far as what unison is asked for;
// not yet run on a Mac.
func (u *UI) nativeMenuAt(owner unison.Paneler, part geom.Rect, title string, items []MenuItem, list bool) func() {
	m := nativeMenu(menuFactory(), u.form, title, items)
	if m.Count() == 0 {
		m.Dispose()
		return func() {}
	}
	at := owner.AsPanel().RectToRoot(part)
	if !systemMenus {
		// No line is lit when the menu opens, until the pointer or an arrow key
		// reaches one.
		m.Popup(at, -1)
		return m.Dispose
	}
	var room geom.Rect
	if w := owner.AsPanel().Window(); w != nil {
		room = screenRoom(w, at)
		// Nothing is drawn while the system's menu is open, so what the press
		// changed, such as the row a right-click selected, is drawn before.
		w.FlushDrawing()
	}
	where, line := systemMenuPlace(m, at, room, list)
	// It returns once the menu has closed. The chosen line runs after that,
	// from the event loop, and no longer needs the menu.
	m.Popup(where, line)
	m.Dispose()
	return func() {}
}

// screenRoom is the usable area of the screen that at, a part of a window,
// is on, in the window's coordinates.
func screenRoom(w *unison.Window, at geom.Rect) geom.Rect {
	origin := w.ContentRect().Point
	at.Point = at.Point.Add(origin)
	d := unison.BestDisplayForRect(at)
	if d == nil {
		return geom.Rect{}
	}
	room := d.Usable
	room.Point = room.Point.Sub(origin)
	return room
}

// macMenuOutline is the line round a Mac's menu. macMenuLeast is the width of
// the rectangle a Mac is given to open a menu at, other than a select's list:
// the system makes the menu at least that wide, so it leaves the width to the
// lines.
const macMenuOutline, macMenuLeast = 1, 1

// systemMenuPlace says how to ask a Mac for a menu that is not empty, opened
// from at: the rectangle to give it, and the index of the line the system puts
// over that rectangle. It has to be the index of a line that exists, since
// unison opens nothing for any other.
//
// A select's list has its chosen option over the select, or its first line
// when none is chosen, as a Mac's pop-up button does. Any other menu opens
// below at, or above it when only there is room for the whole menu in room,
// the usable screen. With room on neither side, it is moved up from below as
// far as it has to be, since the system would not move it. An empty room
// limits nothing.
//
// unison does not say how tall the system's menu is, so its height is reckoned
// from the sizes of a Mac's menus, which the interface size does not change.
func systemMenuPlace(m unison.Menu, at, room geom.Rect, list bool) (where geom.Rect, line int) {
	if list {
		return at, max(0, checkedLine(m))
	}
	sizes := tokens.MacMetrics()
	lineHeight, edge := float32(sizes.MenuLine), float32(sizes.MenuEdge)+macMenuOutline
	height := 2 * edge
	for i := range m.Count() {
		if m.ItemAtIndex(i).IsSeparator() {
			height += float32(sizes.MenuRule)
		} else {
			height += lineHeight
		}
	}
	where = geom.NewRect(at.X, at.Bottom()+edge, macMenuLeast, lineHeight)
	switch {
	case room.Empty() || at.Bottom()+height <= room.Bottom():
	case at.Y-height >= room.Y:
		// The last line stands just above.
		where.Y = at.Y - edge - lineHeight
		line = m.Count() - 1
	default:
		where.Y = max(room.Y, room.Bottom()-height) + edge
	}
	return where, line
}

// checkedLine is the index of the first ticked line of one of unison's menus,
// or -1 for none.
func checkedLine(m unison.Menu) int {
	for i := range m.Count() {
		if mi := m.ItemAtIndex(i); !mi.IsSeparator() && mi.CheckState() == check.On {
			return i
		}
	}
	return -1
}

// nativeMenu builds unison's menu of items, a submenu for a line with items,
// with their keys as a form writes them.
func nativeMenu(f unison.MenuFactory, form Form, title string, items []MenuItem) unison.Menu {
	menuIDs++
	m := f.NewMenu(menuIDs, title, nil)
	fillNative(m, form, items)
	return m
}

// nativeMenuOf builds unison's menu whose lines are read again each time it
// opens, as a menu of the system's menu bar is, so a command's words, tick
// and state are current.
func nativeMenuOf(f unison.MenuFactory, form Form, title string, lines func() []MenuItem) unison.Menu {
	menuIDs++
	return f.NewMenu(menuIDs, title, func(m unison.Menu) {
		m.RemoveAll()
		fillNative(m, form, lines())
	})
}

// fillNative adds lines to one of unison's menus.
func fillNative(m unison.Menu, form Form, items []MenuItem) { insertNative(m, -1, form, items) }

// insertNative puts lines in one of unison's menus from index at on, or at
// its end for -1, and returns how many entries it put there: a separator
// that would follow another, or open the menu, is left out.
func insertNative(m unison.Menu, at int, form Form, items []MenuItem) int {
	f := m.Factory()
	before := m.Count()
	next := func() int {
		if at < 0 {
			return -1
		}
		return at + m.Count() - before
	}
	for _, it := range items {
		if it.Separator {
			m.InsertSeparator(next(), true)
			continue
		}
		if len(it.Items) > 0 {
			words, _, _ := AccessText(it.Text)
			m.InsertMenu(next(), nativeMenu(f, form, words, it.Items))
			continue
		}
		m.InsertItem(next(), nativeItem(f, form, it))
	}
	return m.Count() - before
}

// nativeItem is one line as unison's menu item.
func nativeItem(f unison.MenuFactory, form Form, it MenuItem) unison.MenuItem {
	menuIDs++
	words, _, _ := AccessText(it.Text)
	if it.endMarkWords != "" {
		// unison's menu item has no place for a mark, so the line says it.
		words += " (" + it.endMarkWords + ")"
	}
	key := it.Key
	if !it.Shortcut.IsZero() {
		key = it.Shortcut.Binding(form)
	}
	mi := f.NewItem(menuIDs, words, key,
		func(unison.MenuItem) bool { return !it.Disabled },
		func(unison.MenuItem) {
			if it.OnSelect != nil {
				it.OnSelect()
			}
		})
	switch {
	case it.Checked:
		mi.SetCheckState(check.On)
	case it.Mixed:
		mi.SetCheckState(check.Mixed)
	}
	return mi
}

// applyMenuTheme draws unison's menus in the Kvit colours and type: the popup
// ground with a strong hairline edge, the hover tint on the line under the
// pointer, lines a slim row tall, and the shortcut in the small role.
func (u *UI) applyMenuTheme() {
	t, m := u.Theme.Tokens(), u.Interface
	title := unisonFont(u, u.ChromeFamily(), u.Size(RoleBody))
	th := &unison.DefaultMenuItemTheme
	th.TitleFont = title
	th.KeyFont = unisonFont(u, u.ChromeFamily(), u.Size(RoleSmall))
	th.BackgroundColor, th.OnBackgroundColor = Color(t.PopupBackground), Color(t.TextPrimary)
	th.SelectionColor, th.OnSelectionColor = Color(t.HoverTint), Color(t.TextPrimary)
	v := max(0, (float32(m.RowHeightSlim())-title.LineHeight())/2)
	space := float32(m.Space())
	th.ItemBorder = unison.NewEmptyBorder(geom.Insets{Top: v, Bottom: v, Left: space, Right: space})
	th.SeparatorBorder = unison.NewEmptyBorder(geom.NewVerticalInsets(float32(m.SpaceSnug())))
	th.KeyGap = float32(m.SpaceLoose())
	radius := float32(m.RadiusControl())
	unison.DefaultMenuTheme.MenuBorder = unison.NewCompoundBorder(
		unison.NewLineBorder(Color(t.BorderStrong), geom.NewSize(radius, radius), geom.NewUniformInsets(float32(m.Hairline())), false),
		unison.NewEmptyBorder(geom.NewUniformInsets(float32(m.SpaceSnug()))))
}

// isNative reports whether the bar is the system's, which it is on the macOS
// form on a Mac.
func (b *MenuBar) isNative() bool { return runtime.GOOS == "darwin" && b.ui.form == FormMac }

// installNative makes the system's menu bar on a Mac show the bar's
// menus, which is what the macOS form is there. unison makes one menu bar for
// the whole app, from the first window that asks for it, so the bar is made
// once and then follows the window in front: its menus after the app menu
// are those of the front window's bar (syncNativeBar), put in again when a
// window whose bar has other menus comes to the front, and each menu asks
// the front window's bar for its lines every time it opens (nativeLines).
// About and Settings… run the front window's commands. unison's app menu
// calls the settings command "Preferences…", so its line is renamed
// Settings…. Compiled, but not yet run on a Mac.
func (b *MenuBar) installNative(w *Window) {
	u := b.ui
	f := unison.DefaultMenuFactory()
	u.nativeBar = f.BarForWindow(w.Window, func(bar unison.Menu) {
		bar.InsertMenu(-1, u.nativeAppMenu(f, b))
	})
	if w.Window.ClientData()[nativeBarWatchKey] == nil {
		w.Window.ClientData()[nativeBarWatchKey] = true
		gained := w.Window.GainedFocusCallback
		w.Window.GainedFocusCallback = func() {
			if gained != nil {
				gained()
			}
			u.syncNativeBar()
		}
	}
	u.syncNativeBar()
}

// nativeBarWatchKey marks a window whose coming to the front puts its bar's
// menus in the system's menu bar.
const nativeBarWatchKey = "kvitui.nativeBar"

// nativeAppMenu is the app menu of the system's menu bar: unison's, with
// About and Settings… running the front window's commands, and the app's
// own lines (AddTo and AddToFunc with MenuApp) after Settings…, made again
// from the front window's bar each time it opens. b is the bar that makes
// the system's menu bar, which decides whether About and Settings… are
// there at all.
func (u *UI) nativeAppMenu(f unison.MenuFactory, b *MenuBar) unison.Menu {
	run := func(s StdCommand) func(unison.MenuItem) {
		if b.stdCommand(s) == nil {
			return nil
		}
		return func(unison.MenuItem) {
			if front := u.frontMenuBar(); front != nil {
				if c := front.stdCommand(s); c != nil {
					u.runCommand(c)
				}
			}
		}
	}
	// The app's own lines go after About, its separator and Settings….
	const at = 3
	shown := 0
	app := unison.NewAppMenu(f, run(StdAbout), run(StdSettings), func(m unison.Menu) {
		for ; shown > 0; shown-- {
			m.RemoveItem(at)
		}
		shown = insertNative(m, at, FormMac, u.nativeLines(barKey{std: MenuApp}))
	})
	if mi := app.Item(unison.PreferencesItemID); mi != nil {
		mi.SetTitle(u.CommandCase("Settings…"))
	}
	return app
}

// syncNativeBar puts the menus of the front window's bar in the system's
// menu bar after the app menu, when they are not the ones it shows already.
func (u *UI) syncNativeBar() {
	bar, front := u.nativeBar, u.frontMenuBar()
	if bar == nil || front == nil {
		return
	}
	menus := front.layout()
	var keys []barKey
	for _, m := range menus {
		if m.std != MenuApp {
			keys = append(keys, m.key())
		}
	}
	if u.nativeShown != nil && slices.Equal(keys, u.nativeShown) {
		return
	}
	for i := bar.Count() - 1; i >= 1; i-- {
		bar.RemoveItem(i)
	}
	f := bar.Factory()
	for _, m := range menus {
		key := m.key()
		lines := func() []MenuItem { return u.nativeLines(key) }
		switch m.std {
		case MenuApp:
			continue
		case MenuWindow:
			// unison's Window menu, with Minimize and Zoom, and the window's
			// own lines after them, made again each time it opens.
			shown := 0
			win := unison.NewWindowMenu(f, func(wm unison.Menu) {
				for ; shown > 0; shown-- {
					wm.RemoveItem(2)
				}
				if items := lines(); len(items) > 0 {
					shown = insertNative(wm, 2, FormMac, slices.Concat([]MenuItem{{Separator: true}}, items))
				}
			})
			bar.InsertMenu(-1, win)
			continue
		}
		title, _ := u.barTitle(m)
		bar.InsertMenu(-1, nativeMenuOf(f, FormMac, title, lines))
	}
	u.nativeShown = keys
}

// frontMenuBar is the menu bar of the window in front: the active window's,
// or, while a window without one is in front, such as a dialog, that of the
// window most recently in front that has one. unison lists the windows most
// recently active first.
func (u *UI) frontMenuBar() *MenuBar {
	list := unison.Windows()
	if aw := unison.ActiveWindow(); aw != nil {
		list = append([]*unison.Window{aw}, list...)
	}
	for _, uw := range list {
		if w := u.windows[uw]; w != nil && w.menuBar != nil {
			return w.menuBar
		}
	}
	return nil
}

// nativeLines are the lines a menu of the system's menu bar shows now: those
// of the menu of the same name on the front window's bar, its functions
// called for them, with Copy and the like enabled by what has the keyboard
// in the active window.
func (u *UI) nativeLines(key barKey) []MenuItem {
	b := u.frontMenuBar()
	if b == nil {
		return nil
	}
	var items []MenuItem
	if key.std == MenuApp {
		// The rest of the app menu is unison's and the system's.
		items = b.extraLines(MenuApp, true)
	} else {
		for _, m := range b.layout() {
			if m.key() == key {
				items = b.linesOf(m)
				break
			}
		}
	}
	var focus *unison.Panel
	if aw := unison.ActiveWindow(); aw != nil {
		focus = aw.CurrentFocus()
	}
	return u.menuLines(items, false, focus, b.window)
}
