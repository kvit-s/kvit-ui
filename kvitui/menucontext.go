package kvitui

import (
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/mod"
)

// contextMenuKey is the client-data key under which a panel keeps what opens
// its context menu.
const contextMenuKey = "kvitui.contextMenu"

// contextOpener opens a panel's context menu for a point in its own
// coordinates, and reports whether it opened one.
type contextOpener func(where geom.Point) bool

// SetContextMenu gives a panel a context menu: what menu returns opens at
// the pointer on a right-click on the panel or anything inside it, and on the
// Menu key or Shift+F10 while the keyboard is in it, under the panel holding
// the focus, or where that panel's ContextMenuAnchor says. menu is given the
// point in the panel's coordinates; no items opens nothing. title is as
// ShowMenu's.
func (u *UI) SetContextMenu(p unison.Paneler, menu func(where geom.Point) (title string, items []MenuItem)) {
	panel := p.AsPanel()
	panel.ClientData()[contextMenuKey] = contextOpener(func(where geom.Point) bool {
		title, items := menu(where)
		if len(items) == 0 {
			return false
		}
		u.showMenuAt(panel, geom.NewRect(where.X, where.Y, 0, 0), title, items, true)
		return true
	})
}

// setContextOpener gives a panel a context menu it opens itself, as a
// table's header opens a column's menu under the column.
func setContextOpener(p unison.Paneler, open contextOpener) {
	p.AsPanel().ClientData()[contextMenuKey] = open
}

// isContextMenuKey reports whether a key asks for a context menu: the Menu
// key, or Shift+F10, as on every desktop.
func isContextMenuKey(key unison.KeyCode, mods mod.Modifiers) bool {
	switch key {
	case unison.KeyMenu:
		return mods&mod.NonSticky == 0
	case unison.KeyF10:
		return mods&mod.NonSticky == mod.Shift
	}
	return false
}

// openContextMenu opens the context menu of p, or of the nearest panel above
// it that has one, for a point in p's coordinates; a panel whose menu has
// nothing to offer now, such as a label that is not selectable, passes the
// request up. A panel with unison's own context menu, and nothing Kvit above
// it, is left to unison.
func openContextMenu(p *unison.Panel, where geom.Point) bool {
	for q := p; q != nil; q = q.Parent() {
		if open, ok := q.ClientData()[contextMenuKey].(contextOpener); ok {
			if open(q.PointFromRoot(p.PointToRoot(where))) {
				return true
			}
			continue
		}
		if q.ContextMenuCallback != nil {
			return false
		}
	}
	return false
}

// contextKeys opens the context menu of the panel holding the focus, for the
// Menu key and Shift+F10.
func (w *Window) contextKeys(key unison.KeyCode, mods mod.Modifiers) bool {
	if !isContextMenuKey(key, mods) {
		return false
	}
	focus := w.CurrentFocus()
	if focus == nil {
		return false
	}
	at := geom.NewPoint(0, focus.ContentRect(true).Height)
	if a, ok := focus.Self.(interface{ ContextMenuAnchor() geom.Point }); ok {
		at = a.ContextMenuAnchor()
	}
	return openContextMenu(focus, at)
}

// contextPress opens the context menu of what a right-click landed on, given
// in the window content's coordinates, giving it the focus first where it
// can hold it.
func (w *Window) contextPress(where geom.Point) bool {
	content := w.Content()
	target := content.PanelAt(where)
	if target == nil {
		return false
	}
	for q := target; q != nil; q = q.Parent() {
		if _, ok := q.ClientData()[contextMenuKey].(contextOpener); ok {
			if q.Focusable() && !q.Focused() {
				w.ui.FocusPressed(q)
			}
			break
		}
	}
	return openContextMenu(target, target.PointFromRoot(content.PointToRoot(where)))
}
