package kvitui

import (
	"runtime"
	"slices"

	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/check"
)

// menuIDs numbers the lines of native menus, clear of the ids unison and an
// application's menu bar use.
var menuIDs = 0x40000000

// nativeMenuAt opens unison's menu: the system's own on macOS, and drawn by
// unison outside a Kvit window elsewhere.
func (u *UI) nativeMenuAt(owner unison.Paneler, part geom.Rect, title string, items []MenuItem) func() {
	f := unison.DefaultMenuFactory()
	m := nativeMenu(f, u.form, title, items)
	// No line is lit when the menu opens, until the pointer or an arrow key
	// reaches one.
	m.Popup(owner.AsPanel().RectToRoot(part), -1)
	return m.Dispose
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
