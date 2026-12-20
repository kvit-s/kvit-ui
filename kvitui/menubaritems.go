package kvitui

import (
	"slices"

	"github.com/richardwilkes/unison"
)

// stdMenuLines are, per form and menu, the standard commands in their
// standard order, StdNone marking a separator.
var stdMenuLines = map[Form]map[StdMenu][]StdCommand{
	FormWindows: {
		MenuFile: {StdNew, StdNewTab, StdOpen, StdClose, StdCloseTab, StdReopenTab, StdNone, StdSave, StdSaveAs, StdNone,
			StdPrint, StdNone, StdProperties},
		MenuEdit: {StdUndo, StdRedo, StdNone, StdCut, StdCopy, StdPaste, StdNone, StdSelectAll, StdNone, StdDelete, StdRename,
			StdNone, StdFind, StdFindNext, StdReplace, StdGoTo},
		MenuView: {StdBack, StdNone, StdZoomIn, StdZoomOut, StdActualSize, StdNone, StdNextTab, StdPreviousTab, StdNone,
			StdFullScreen, StdRefresh},
		MenuHelp: {StdHelp},
	},
	FormMac: {
		MenuApp: {StdAbout},
		MenuFile: {StdNew, StdNewTab, StdOpen, StdNone, StdClose, StdCloseTab, StdReopenTab, StdSave, StdSaveAs, StdRename,
			StdProperties, StdNone, StdPrint},
		MenuEdit: {StdUndo, StdRedo, StdNone, StdCut, StdCopy, StdPaste, StdDelete, StdSelectAll, StdNone, StdFind,
			StdFindNext, StdReplace, StdGoTo},
		MenuView:   {StdBack, StdNone, StdRefresh, StdZoomIn, StdZoomOut, StdActualSize, StdNone, StdFullScreen},
		MenuWindow: {StdNextTab, StdPreviousTab},
		MenuHelp:   {StdHelp},
	},
}

// stdTitles are the standard menus' titles on the Windows form; the macOS
// form draws them without the access key, and names the app menu after the
// app.
var stdTitles = map[StdMenu]string{
	MenuFile: "&File", MenuEdit: "&Edit", MenuFormat: "F&ormat", MenuView: "&View", MenuTools: "&Tools",
	MenuWindow: "&Window", MenuHelp: "&Help",
}

// Menus are the bar's menus as the app's form arranges them, with their
// lines as they are now, the functions given to AddToFunc and AddMenuFunc
// called for them. A standard menu with no lines is left out, unless a
// function may give it some.
func (b *MenuBar) Menus() []BarMenu {
	out := b.layout()
	for i := range out {
		out[i].Items = b.linesOf(out[i])
	}
	return out
}

// layout is the bar's menus, their titles without their lines, so drawing
// the bar calls none of the app's functions.
func (b *MenuBar) layout() []BarMenu {
	f := b.ui.form
	order := []StdMenu{MenuFile, MenuEdit, MenuFormat, MenuView, MenuNone, MenuTools, MenuHelp}
	if f == FormMac {
		order = []StdMenu{MenuApp, MenuFile, MenuEdit, MenuFormat, MenuView, MenuNone, MenuWindow, MenuHelp}
	}
	var out []BarMenu
	for _, sm := range order {
		if sm == MenuNone {
			for i, o := range b.own {
				out = append(out, BarMenu{Title: o.title, own: i})
			}
			continue
		}
		if sm == MenuWindow && f != FormMac {
			continue
		}
		if !b.stdShown(sm) {
			continue
		}
		title := stdTitles[sm]
		if sm == MenuApp {
			title = b.ui.AppName
			if title == "" {
				title = "App"
			}
		}
		out = append(out, BarMenu{Title: title, std: sm})
	}
	return out
}

// linesOf are a menu's lines now, the functions given for it called.
func (b *MenuBar) linesOf(m BarMenu) []MenuItem {
	if m.std != MenuNone {
		return b.stdLines(m.std, true)
	}
	if m.own >= 0 && m.own < len(b.own) {
		return b.own[m.own].lines.lines()
	}
	return nil
}

// stdShown reports whether the bar shows a standard menu: one with lines,
// one given a function, and on the macOS form the app menu and Window,
// which are always there (CMD-7).
func (b *MenuBar) stdShown(sm StdMenu) bool {
	if b.ui.form == FormMac && (sm == MenuApp || sm == MenuWindow) {
		return true
	}
	if slices.ContainsFunc(b.extra[sm], func(g lineGroup) bool { return g.make != nil }) {
		return true
	}
	return len(b.stdLines(sm, false)) > 0
}

// extraLines are the app's own lines in a standard menu, with those its
// functions make now when call is set, and without them otherwise.
func (b *MenuBar) extraLines(sm StdMenu, call bool) []MenuItem {
	var out []MenuItem
	for _, g := range b.extra[sm] {
		if g.make != nil && !call {
			continue
		}
		out = append(out, g.lines()...)
	}
	return out
}

// stdLines are one standard menu's lines: the standard commands the app
// has in their order, with the app's own lines in their place, those its
// functions make among them when call is set. The macOS form's preview of
// the lines the system owns is left out of the system's own menu bar, which
// has the real ones.
func (b *MenuBar) stdLines(sm StdMenu, call bool) []MenuItem {
	f := b.ui.form
	has := func(s StdCommand) *Command {
		for _, c := range b.std {
			if c.Std == s && StdMenuOf(s, f) == sm {
				return c
			}
		}
		return nil
	}
	var std []MenuItem
	for _, s := range stdMenuLines[f][sm] {
		if s == StdNone {
			std = append(std, MenuItem{Separator: true})
		} else if c := has(s); c != nil {
			std = append(std, MenuItem{Command: c})
		}
	}
	// Commands placed in this menu that its standard order does not list,
	// such as Settings in Tools on the Windows form, unless the window's
	// sidebar holds it, which is where that form puts it (WIN-16).
	var last []MenuItem
	for _, c := range b.std {
		if StdMenuOf(c.Std, f) == sm && !slices.Contains(stdMenuLines[f][sm], c.Std) {
			if f == FormWindows && c.Std == StdSettings && b.window != nil && slices.Contains(b.window.sidebarCommands(), c) {
				continue
			}
			last = append(last, MenuItem{Command: c})
		}
	}
	extra := b.extraLines(sm, call)
	sep := []MenuItem{{Separator: true}}
	var items []MenuItem
	switch {
	case sm == MenuWindow:
		// The Window menu is always there on the macOS form (CMD-7).
		var system []MenuItem
		if !b.isNative() {
			system = b.macWindowLines()
		}
		items = slices.Concat(system, sep, std, sep, extra)
	case sm == MenuView:
		items = slices.Concat(extra, sep, std, sep, last)
	case sm == MenuApp:
		// About, Settings…, the app's own, then the system's, then Quit.
		var settings, quit, system []MenuItem
		for _, it := range last {
			switch it.Command.Std {
			case StdSettings:
				settings = append(settings, it)
			case StdQuit:
				quit = append(quit, it)
			}
		}
		if !b.isNative() {
			system = b.macSystemLines()
		}
		items = slices.Concat(std, sep, settings, sep, extra, sep, system, sep, quit)
	default:
		// Exit and Settings come last, after the app's own lines.
		items = slices.Concat(std, sep, extra, sep, last)
	}
	if !slices.ContainsFunc(items, func(it MenuItem) bool { return !it.Separator }) {
		return nil
	}
	return tidySeparators(items)
}

// macSystemLines are the app menu's lines the system owns, as the macOS
// form's preview shows them away from a Mac, where they cannot act.
func (b *MenuBar) macSystemLines() []MenuItem {
	name := b.ui.AppName
	if name == "" {
		name = "app"
	}
	return []MenuItem{
		{Text: "Hide " + name, Verbatim: true, Shortcut: Keys(unison.KeyH, ModPrimary), Disabled: true},
		{Text: "Hide Others", Verbatim: true, Shortcut: Keys(unison.KeyH, ModPrimary|ModAlt), Disabled: true},
		{Text: "Show All", Verbatim: true, Disabled: true},
	}
}

// macWindowLines are the Window menu's lines the system owns, as the macOS
// form's preview shows them away from a Mac, where they cannot act.
func (b *MenuBar) macWindowLines() []MenuItem {
	return []MenuItem{
		{Text: "Minimize", Verbatim: true, Shortcut: Keys(unison.KeyM, ModPrimary), Disabled: true},
		{Text: "Zoom", Verbatim: true, Disabled: true},
	}
}

// stdCommand is the bar's standard command of a kind, or nil.
func (b *MenuBar) stdCommand(s StdCommand) *Command {
	for _, c := range b.std {
		if c.Std == s {
			return c
		}
	}
	return nil
}
