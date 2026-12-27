package kvitui

import (
	"reflect"
	"slices"

	"github.com/richardwilkes/unison"
)

// rowPlace is where the keyboard is in a list of rows, a sidebar or a row of
// tabs, noted so that it can go to a neighbour when its row, place or tab is
// taken out of the window (KEY-8). unison otherwise leaves it nowhere, and the
// next Tab starts at the top of the window. Each of the three is called a row
// here.
type rowPlace struct {
	kind     listKind
	focus    *unison.Panel // what had the keyboard: the row, or a control in it
	keyboard bool          // the keyboard's ring was shown
	path     []int         // from the row to focus, as places among the children
	near     []keptRow     // the row itself, then the others, the nearest first
	group    *unison.Panel // what held the row
	at       int           // which of group's rows it was
	list     *unison.Panel // the whole list, as far as it scrolls
}

// keptRow is a row as it was: the panel, and the name it has again when the
// application builds the list anew.
type keptRow struct {
	panel *unison.Panel
	key   string
}

// listKind is what kind of row something is. The keyboard only goes from a row
// to another of its kind.
type listKind int

const (
	kindRow listKind = iota
	kindPlace
	kindTab
)

// listed is a component that is one of a list's rows, as those holding a
// ListRow are.
type listed interface {
	unison.Paneler
	listKind() listKind
}

func (r *ListRow) listKind() listKind      { return kindRow }
func (it *SidebarItem) listKind() listKind { return kindPlace }
func (t *Tab) listKind() listKind          { return kindTab }

// listRowOf is the row p is or is in, or nil.
func listRowOf(p *unison.Panel) listed {
	for ; p != nil; p = p.Parent() {
		if l, ok := p.Self.(listed); ok {
			return l
		}
	}
	return nil
}

// isRow reports whether p is a row of a kind.
func isRow(p *unison.Panel, kind listKind) bool {
	l, ok := p.Self.(listed)
	return ok && l.listKind() == kind
}

// scrolls reports whether p scrolls what it holds, which is where a list ends.
func scrolls(p *unison.Panel) bool {
	switch p.Self.(type) {
	case *unison.ScrollPanel, *Sidebar, Scroller:
		return true
	}
	return false
}

// rowsIn are the rows of a kind in p that are shown, in order, without those
// inside another row.
func rowsIn(p *unison.Panel, kind listKind) []*unison.Panel {
	var rows []*unison.Panel
	var walk func(p *unison.Panel)
	walk = func(p *unison.Panel) {
		for _, child := range p.Children() {
			if child.Hidden {
				continue
			}
			if isRow(child, kind) {
				rows = append(rows, child)
				continue
			}
			walk(child)
		}
	}
	walk(p)
	return rows
}

// placeInRows is where focus is in a list of rows, or nil when it is in none.
func placeInRows(focus *unison.Panel) *rowPlace {
	member := listRowOf(focus)
	if member == nil || member.AsPanel().Parent() == nil {
		return nil
	}
	row, kind := member.AsPanel(), member.listKind()
	pl := &rowPlace{kind: kind, focus: focus, group: row.Parent(), near: []keptRow{{row, row.RefKey}}}
	if c, ok := focus.Self.(interface{ KeyboardFocus() bool }); ok {
		pl.keyboard = c.KeyboardFocus()
	}
	for p := focus; p != row; p = p.Parent() {
		pl.path = append(pl.path, p.Parent().IndexOfChild(p))
	}
	slices.Reverse(pl.path)
	// The list reaches as far as what scrolls it. Where nothing does, only the
	// panel holding the row is known to be a list. A row of tabs is a list by
	// itself, whatever it stands in.
	pl.list = pl.group
	for p := pl.group; p != nil && kind != kindTab; p = p.Parent() {
		if scrolls(p) {
			pl.list = p
			break
		}
	}
	seen := map[*unison.Panel]bool{row: true}
	add := func(p *unison.Panel) {
		if !seen[p] {
			seen[p] = true
			pl.near = append(pl.near, keptRow{p, p.RefKey})
		}
	}
	// A place inside another of the sidebar goes to the places beside it, and
	// then to the one it is inside, which is also where it goes when that one
	// no longer shows its places.
	if it, ok := member.(*SidebarItem); ok && it.within != nil {
		beside := it.within.items
		if at := slices.Index(beside, it); at >= 0 {
			for _, after := range beside[at+1:] {
				add(after.AsPanel())
			}
			for i := at - 1; i >= 0; i-- {
				add(beside[i].AsPanel())
			}
		}
		add(it.within.AsPanel())
	}
	// The row after it first, then the one before, in its own group and then
	// in the groups around that.
	for p := pl.group; ; p = p.Parent() {
		rows := rowsIn(p, kind)
		at := slices.Index(rows, row)
		if at < 0 {
			break // the row is inside another row
		}
		if p == pl.group {
			pl.at = at
		}
		for _, after := range rows[at+1:] {
			add(after)
		}
		for i := at - 1; i >= 0; i-- {
			add(rows[i])
		}
		if p == pl.list {
			break
		}
	}
	return pl
}

// restore gives the keyboard to the nearest row still in w, and reports
// whether there was one that takes it.
func (pl *rowPlace) restore(w *unison.Window) bool {
	shown := pl.list.Window() == w
	for i, r := range pl.near {
		// The keyboard is on the chosen tab of a row of tabs, so when a tab is
		// gone it goes to the one the application chose instead.
		if i == 1 && pl.giveToChosenTab(w) {
			return true
		}
		row := r.panel
		if row.Window() != w {
			if r.key == "" || !shown {
				continue
			}
			if row = pl.list.FindRefKey(r.key); row == nil || !isRow(row, pl.kind) {
				continue
			}
		}
		if pl.giveTo(row) {
			return true
		}
	}
	// None is left, so the list was built anew without naming its rows: the
	// row now in the same place, or the chosen tab.
	if pl.giveToChosenTab(w) {
		return true
	}
	if pl.group.Window() != w {
		return false
	}
	rows := rowsIn(pl.group, pl.kind)
	at := min(pl.at, len(rows))
	for _, row := range rows[at:] {
		if pl.giveTo(row) {
			return true
		}
	}
	for i := at - 1; i >= 0; i-- {
		if pl.giveTo(rows[i]) {
			return true
		}
	}
	return false
}

// giveToChosenTab gives the keyboard to the chosen tab of the row of tabs, and
// reports whether there is one.
func (pl *rowPlace) giveToChosenTab(w *unison.Window) bool {
	if pl.kind != kindTab || pl.group.Window() != w {
		return false
	}
	for _, p := range rowsIn(pl.group, kindTab) {
		if t, ok := p.Self.(*Tab); ok && t.Selected {
			return pl.giveTo(p)
		}
	}
	return false
}

// giveTo gives the keyboard to the control of row that is where it was in the
// row that is gone, or to the row itself, or else to the first control in it.
func (pl *rowPlace) giveTo(row *unison.Panel) bool {
	if !allShown(row) {
		return false
	}
	if len(pl.path) > 0 {
		p := row
		for _, i := range pl.path {
			if i >= len(p.Children()) {
				p = nil
				break
			}
			p = p.Children()[i]
		}
		if p != nil && reflect.TypeOf(p.Self) == reflect.TypeOf(pl.focus.Self) && p.Focusable() && p.Enabled() && allShown(p) {
			pl.give(p)
			return true
		}
	}
	if r, ok := row.Self.(interface{ takesPress() bool }); ok && r.takesPress() {
		if !row.Enabled() {
			return false
		}
		// Of a sidebar's places and a row's tabs only one takes the keyboard
		// until it is given to another.
		row.SetFocusable(true)
		pl.give(row)
		return true
	}
	if p := row.FirstFocusableChild(); p != nil {
		pl.give(p)
		return true
	}
	return false
}

// give gives p the keyboard, with its ring when the one that is gone had it.
func (pl *rowPlace) give(p *unison.Panel) {
	if c, ok := p.Self.(interface{ Focus() }); ok && pl.keyboard {
		c.Focus()
		return
	}
	p.RequestFocus()
}

// noteRow notes where in a list of rows the keyboard is, which is on focus. It
// is called as the keyboard moves, since a tap can press a button and remove
// its row before the next frame, and for each frame, since the rows around it
// change.
//
// A popup has a place of its own, so that the one on the page is still known
// while a dialog is open.
func (w *Window) noteRow(focus *unison.Panel) {
	pl := placeInRows(focus)
	if slices.ContainsFunc(w.popups, func(p *Popup) bool { return within(focus, p.Panel.AsPanel()) }) {
		w.popupRow = pl
		return
	}
	w.pageRow, w.popupRow = pl, nil
}

// followRows is called once a frame is drawn. It moves the keyboard to a
// neighbour when the frame is the first without the row that had it. It moves
// nothing when the application has given the keyboard to something by then, or
// took it away while the row was still there.
func (w *Window) followRows() {
	if focus := w.CurrentFocus(); focus != nil {
		w.noteRow(focus)
		return
	}
	if !w.rowGone(w.popupRow) && !w.rowGone(w.pageRow) {
		return
	}
	unison.InvokeTask(func() {
		if w.ui.windows[w.Window] != w || w.CurrentFocus() != nil {
			return
		}
		popup, page := w.popupRow, w.pageRow
		w.popupRow, w.pageRow = nil, nil
		if w.rowGone(popup) && popup.restore(w.Window) {
			w.pageRow = page
			return
		}
		if slices.ContainsFunc(w.popups, func(p *Popup) bool { return p.Modal }) {
			w.pageRow = page // the page waits for the dialog
			return
		}
		if w.rowGone(page) {
			page.restore(w.Window)
		}
	})
}

// rowGone reports whether what had the keyboard in a list is out of the
// window.
func (w *Window) rowGone(pl *rowPlace) bool { return pl != nil && pl.focus.Window() != w.Window }
