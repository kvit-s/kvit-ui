package kvitui

import (
	"math"

	"runtime"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/kvit-s/kvit-ui/kvitui/icons"
	"github.com/kvit-s/kvit-ui/kvitui/palette"
	"github.com/kvit-s/kvit-ui/kvitui/text"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/accessibility"
	"github.com/richardwilkes/unison/enums/check"
	"github.com/richardwilkes/unison/enums/mod"
	"github.com/richardwilkes/unison/enums/pathop"
	"github.com/richardwilkes/unison/enums/role"
)

// MenuItem is one line of a menu opened with ShowMenu.
type MenuItem struct {
	// Command is what the line runs: its words, symbol, shortcut,
	// explanation, tick and whether it can act now all come from the
	// command, read as the menu opens, unless the fields below are set.
	Command *Command
	// Text is what the line says, in sentence case: kvit-ui writes it in
	// title case on the macOS form (WRD-6). An "&" before a letter makes it
	// the line's access key: "Open &folder…" is drawn with the f underlined
	// and chosen by typing F while the menu is open. "&&" is an ampersand.
	// The macOS form, which has no access keys, draws the words without the
	// marker.
	Text string
	// Verbatim leaves Text as written on both forms, for a line naming the
	// reader's own thing, such as a recent file; pass such words through
	// PlainMenuText too.
	Verbatim bool
	// Asks marks a line that asks for more before acting: "…" is added to
	// its words (WRD-4).
	Asks bool
	// Shortcut is the key shown at the right of the line, which is how a
	// menu teaches that there is a faster way; the zero value shows none. A
	// context menu on the macOS form shows none (CMD-11).
	Shortcut Shortcut
	// Key is a shortcut given as unison's key binding, shown as unison
	// writes it; Shortcut is the form-aware way.
	Key unison.KeyBinding
	// Symbol is an optional meaning name drawn before the words. A line made
	// from a Command takes the command's symbol if it has none, except a Radio
	// line, which draws only a symbol set here.
	Symbol string
	// Picture is drawn before the words in place of Symbol, fitted inside the
	// symbol's column with its shape kept: a line naming something with a
	// picture of its own, such as a project's icon. It keeps its own colours,
	// so a destructive line does not tint it, and a disabled line dims it. A
	// mark that says a line's state takes its place, as it does a symbol's: a
	// tick, the bullet or tick of the chosen Radio line, and a Mixed line's
	// mark, or its lack of one on the Windows form. An unchosen Radio line has
	// no mark, so it draws its picture. The system's own menu on macOS draws no
	// symbols and no pictures.
	Picture unison.Drawable
	// Explanation is one sentence saying what choosing the line does, for a
	// line whose words cannot say it: shown as its tooltip and told to a
	// screen reader, never in place of the words.
	Explanation string
	// Danger draws a destructive line in the danger colour. A destructive
	// line goes last, and the menu puts a separator before it (CMD-23), since
	// a red line among black ones is the commonest colour-only distinction
	// there is and misreading it costs the most.
	Danger bool
	// Checked marks an option that is on with a tick in place of its symbol.
	Checked bool
	// Radio marks the line as one of a set of options of which one is chosen:
	// the chosen one, Checked, has a bullet on the Windows form and a tick on
	// the macOS form (CMD-15). The bullet or tick stands in place of its Picture
	// or Symbol, and the others, with no mark to show, draw theirs. A Radio line
	// made from a Command does not take the command's symbol, so a set of options
	// used as a list of places stays plain.
	Radio bool
	// Mixed marks an option that is on for only part of the selection: no
	// mark on the Windows form, a dash on the macOS form (CMD-15).
	Mixed bool
	// TurnOn and TurnOff are an on-and-off line's words on the macOS form,
	// where the line says what choosing it does: TurnOn while it is off,
	// TurnOff while it is on, with no tick. The Windows form keeps Text and
	// ticks it while Checked (WRD-12).
	TurnOn, TurnOff string
	// Default marks what double-clicking or Return on the item does, drawn
	// in bold in a context menu on the Windows form (CMD-10, Q-33).
	Default bool
	// Disabled draws the line and does nothing when chosen. A context menu
	// leaves a line that cannot act out instead (CMD-10), except Cut, Copy and
	// Paste on the macOS form.
	Disabled bool
	// Separator makes the line a divider between groups instead.
	Separator bool
	// OnSelect runs when the line is chosen.
	OnSelect func()
	// Items make the line open a submenu of its own instead of acting: beside
	// the line, when the pointer rests on it or on Right, Return or Space, and
	// closed again by Left or Escape. The line draws a chevron where a
	// shortcut would go.
	Items []MenuItem

	// noAccessKey keeps the Windows form from giving the line an access key
	// of kvit-ui's choosing, for a command line in a select's list, where a
	// letter typed is meant for an option.
	noAccessKey bool
}

// AccessText splits a menu line's words at the access key: "Open &folder…"
// is "Open folder…" with the key f at rune 5. key is 0 and at -1 for words
// without one.
func AccessText(s string) (plain string, key rune, at int) {
	at = -1
	var b []rune
	rs := []rune(s)
	for i := 0; i < len(rs); i++ {
		if rs[i] == '&' && i+1 < len(rs) {
			i++
			if rs[i] != '&' && key == 0 {
				key, at = unicode.ToLower(rs[i]), len(b)
			}
		}
		b = append(b, rs[i])
	}
	return string(b), key, at
}

// menuAccessKeys gives every line of a menu an access key, unique in the
// menu, on the Windows form (KEY-15): the one the app chose with "&", and
// for the rest the first free letter of their words. A line naming the
// reader's own thing keeps its words as they are.
func menuAccessKeys(items []MenuItem) []MenuItem {
	out := slices.Clone(items)
	used := map[rune]bool{}
	for _, it := range out {
		if _, k, _ := AccessText(it.Text); k != 0 {
			used[k] = true
		}
	}
	for i, it := range out {
		if it.Separator || it.Verbatim || it.noAccessKey || it.Text == "" {
			continue
		}
		plain, k, _ := AccessText(it.Text)
		if k != 0 {
			continue
		}
		if r, at := unusedLetter(plain, used); r != 0 {
			used[r] = true
			rs := []rune(PlainMenuText(plain))
			// The plain words with their ampersands doubled, and the marker
			// before the chosen letter, counted in the doubled words.
			doubled := len([]rune(PlainMenuText(string([]rune(plain)[:at]))))
			out[i].Text = string(rs[:doubled]) + "&" + string(rs[doubled:])
		}
	}
	return out
}

// PlainMenuText escapes the ampersands of words that are not a menu line's
// own, such as a name read from disk, so none is taken for an access key.
func PlainMenuText(s string) string { return strings.ReplaceAll(s, "&", "&&") }

// menuIDs numbers the lines of native menus, clear of the ids unison and an
// application's menu bar use.
var menuIDs = 0x40000000

// ShowMenu opens a menu of items under anchor, and returns the function that
// closes it. On Windows and Linux it is the Kvit menu, drawn in the window's
// popup layer, with symbols, a destructive line in the danger colour,
// explanations as tooltips, and the arrow keys, Home, End, Return and
// Escape. On macOS it is the system's own menu, which draws only
// the words, the tick and the shortcut.
//
// title is what a screen reader calls the menu. It is not drawn, and it stays
// as written on both forms, so it can be, or have in it, a name the reader
// gave; an "&" in it is an ampersand.
func (u *UI) ShowMenu(anchor unison.Paneler, title string, items []MenuItem) (closeMenu func()) {
	return u.ShowMenuAt(anchor, anchor.AsPanel().ContentRect(true), title, items)
}

// ShowMenuAt opens a menu of items with its top left corner at the bottom
// left of one part of owner, given in owner's own coordinates, such as one
// column of a table's header or the point a right-click landed on, and
// returns the function that closes it. A menu with no room below opens
// above, and one with no room to the right is pulled back inside the window.
// title is as ShowMenu's.
func (u *UI) ShowMenuAt(owner unison.Paneler, part geom.Rect, title string, items []MenuItem) (closeMenu func()) {
	return u.showMenuAt(owner, part, title, items, false)
}

// showMenuAt opens a menu, a context menu when context is set. title is
// what a screen reader calls it, which no form draws, so it is told as given.
func (u *UI) showMenuAt(owner unison.Paneler, part geom.Rect, title string, items []MenuItem, context bool) func() {
	return u.openMenuAt(owner, part, title, items, context, false)
}

// openMenuAt is showMenuAt, and opens the menu as a list of options to choose
// from when list is set, as a select does.
func (u *UI) openMenuAt(owner unison.Paneler, part geom.Rect, title string, items []MenuItem, context, list bool) func() {
	var focus *unison.Panel
	if w := owner.AsPanel().Window(); w != nil {
		focus = w.CurrentFocus()
	}
	items = u.menuLines(items, context, focus)
	if runtime.GOOS == "darwin" || u.windowOf(owner) == nil {
		return u.nativeMenuAt(owner, part, title, items)
	}
	m := newMenu(u, title, items)
	m.context, m.list = context, list
	if list {
		m.ownerWidth = func() float32 { return part.Width }
	}
	m.open(owner, part)
	return m.close
}

// MenuLines are a menu's lines as they would be shown now in the app's form,
// as a context menu when context is set; see menuLines. The checks in uitest
// read menus through it.
func (u *UI) MenuLines(items []MenuItem, context bool) []MenuItem {
	return u.menuLines(items, context, nil)
}

// menuLines are a menu's lines as they are shown now in the app's form:
// each command's words, key and state read as the menu opens, the form's
// case, the ellipsis of a line that asks, the macOS form's words for a
// switch; in a context menu no line that cannot act (but Cut, Copy and Paste
// on the macOS form) and no shortcut on the macOS form; and a separator
// before a destructive line at the end. focus is what held the keyboard
// before the menu opened, which carries out a standard command such as
// Copy itself.
func (u *UI) menuLines(items []MenuItem, context bool, focus *unison.Panel) []MenuItem {
	var out []MenuItem
	for _, it := range items {
		if it.Separator {
			out = append(out, it)
			continue
		}
		it = u.menuLine(it, context, focus)
		if context && it.Disabled && len(it.Items) == 0 && !(u.Mac() && isClipboardLine(it)) {
			continue
		}
		if len(it.Items) > 0 {
			it.Items = u.menuLines(it.Items, context, focus)
		}
		out = append(out, it)
	}
	return tidySeparators(out)
}

// menuLine is one line as it is shown now; see menuLines.
func (u *UI) menuLine(it MenuItem, context bool, focus *unison.Panel) MenuItem {
	if c := it.Command; c != nil {
		if it.Text == "" {
			it.Text = c.name(u)
		} else if it.Asks || c.asks(u.form) {
			it.Text = asking(it.Text)
		}
		if it.Symbol == "" && !it.Radio {
			it.Symbol = c.SymbolName()
		}
		if it.Explanation == "" {
			it.Explanation = c.Explanation
		}
		if it.Shortcut.IsZero() && it.Key.KeyCode == 0 {
			it.Shortcut = c.FirstShortcut(u.form)
		}
		if !it.Disabled {
			it.Disabled = !c.CanRun() && !focusedCan(c, focus, u)
		}
		if c.Checked != nil && !(u.Mac() && c.TurnOn != "" && c.TurnOff != "") {
			it.Checked = c.IsChecked()
		}
		if it.OnSelect == nil {
			it.OnSelect = func() { u.runCommand(c) }
		}
	} else {
		if u.Mac() && it.TurnOn != "" && it.TurnOff != "" {
			it.Text = it.TurnOn
			if it.Checked {
				it.Text = it.TurnOff
			}
			it.Checked = false
		}
		if it.Asks && len(it.Items) == 0 {
			it.Text = asking(it.Text)
		}
	}
	if !it.Verbatim {
		it.Text = u.CommandCase(it.Text)
	}
	if context && u.Mac() {
		it.Shortcut, it.Key = Shortcut{}, unison.KeyBinding{}
	}
	return it
}

// runCommand runs a command chosen from a menu: in the control holding the
// focus when it carries the command out itself, as a text field copies,
// and otherwise the command's own.
func (u *UI) runCommand(c *Command) {
	var focus *unison.Panel
	if w := unison.ActiveWindow(); w != nil {
		focus = w.CurrentFocus()
	}
	if !runFocused(c, focus, u) {
		c.Do()
	}
}

// isClipboardLine reports whether a line is Cut, Copy or Paste.
func isClipboardLine(it MenuItem) bool {
	if it.Command == nil {
		return false
	}
	switch it.Command.Std {
	case StdCut, StdCopy, StdPaste:
		return true
	}
	return false
}

// tidySeparators drops separators at the ends and doubled ones, and puts
// one before a destructive line at the end that has none (CMD-23).
func tidySeparators(items []MenuItem) []MenuItem {
	var out []MenuItem
	for _, it := range items {
		if it.Separator && (len(out) == 0 || out[len(out)-1].Separator) {
			continue
		}
		out = append(out, it)
	}
	for len(out) > 0 && out[len(out)-1].Separator {
		out = out[:len(out)-1]
	}
	n := len(out)
	if n > 1 && out[n-1].Danger && !out[n-2].Separator && !out[n-2].Danger {
		// Before the run of destructive lines at the end.
		at := n - 1
		for at > 0 && out[at-1].Danger {
			at--
		}
		if at > 0 && !out[at-1].Separator {
			out = append(out[:at], append([]MenuItem{{Separator: true}}, out[at:]...)...)
		}
	}
	return out
}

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

// menuBullet is the width of the dot marking the chosen one of a set of options
// on the Windows form. It is painted rather than taken from the symbol font,
// whose own dot is a speck two or three pixels wide that a reader scanning the
// column of marks does not find.
var menuBullet = Px(7)

// menuMaxLines caps a menu's height: at most this many slim rows inside its
// frame, and never taller than the room the window has on the side it opens.
const menuMaxLines = 15

// menu is the Kvit menu: a list of commands in the window's popup layer. It
// takes the keyboard focus while open and gives it back when it closes.
type menu struct {
	unison.Panel
	ui       *UI
	title    string
	items    []MenuItem
	lit      int // the lit line, -1 for none
	pressed  bool
	hide     func()
	previous *unison.Panel
	tip      partTip
	parent   *menu // the menu this one opened from, for a submenu
	context  bool  // a context menu, which marks its default line
	list     bool  // a select's options, which a system look draws as its own list
	// ownerWidth is the width of the select whose options the menu lists.
	ownerWidth func() float32
	keyed      bool // the lit line was lit by a key, which Windows' look rings
	// onSide, when set, is asked to open the menu beside this one, -1 for
	// the one before and 1 for the one after, on Left at the top level and
	// Right on a line without a submenu, as a menu bar's menus do.
	onSide func(dir int)
	// onClose, when set, runs once the menu has closed.
	onClose  func()
	sub      *menu // the submenu open beside a line, or nil
	subLine  int   // the line the submenu belongs to
	hoverGen int   // counts pointer moves, so a late submenu opening can tell it is stale
	// scrollY is how far the lines are scrolled, for a menu taller than its
	// frame; ease moves it the distance the wheel was turned.
	scrollY float32
	ease    wheelScroll
	// needInitialScroll opens on the checked line, once the frame's height
	// is known.
	needInitialScroll bool
	// dragging moves the handle, with the pointer's start and the scroll it
	// started from.
	dragging        bool
	dragStartY      float32
	dragStartScroll float32
	// handleHover lights the handle while the pointer rests on it.
	handleHover bool
}

func newMenu(ui *UI, title string, items []MenuItem) *menu {
	if ui.form == FormWindows {
		items = menuAccessKeys(items)
	}
	m := &menu{ui: ui, title: title, items: items, lit: -1, needInitialScroll: true}
	m.Self = m
	m.tip = partTip{ui: ui, owner: m}
	m.SetFocusable(true)
	m.SetSizer(m.sizes)
	m.ease = wheelScroll{ui: ui,
		at:     func() (x, y float32) { return 0, m.scrollY },
		travel: func() (x, y float32) { return 0, m.travel() },
		moveTo: func(_, y float32) { m.scrollTo(y) }}
	m.DrawCallback = m.draw
	m.KeyDownCallback = m.keyDown
	m.MouseWheelCallback = func(_ geom.Point, delta geom.Point, _ mod.Modifiers) bool { return m.ease.wheel(delta) }
	m.MouseMoveCallback = func(where geom.Point, _ mod.Modifiers) bool { m.pointerAt(where, false); return true }
	m.MouseDragCallback = func(where geom.Point, _ int, _ mod.Modifiers) bool { m.pointerAt(where, true); return true }
	// The first move over the menu arrives as the pointer entering it.
	m.MouseEnterCallback = m.MouseMoveCallback
	m.MouseExitCallback = func() bool {
		m.handleHover = false
		// The pointer leaving for the open submenu leaves its line lit.
		if m.sub == nil {
			m.light(-1)
		}
		m.MarkForRedraw()
		return true
	}
	m.MouseDownCallback = func(where geom.Point, _, _ int, _ mod.Modifiers) bool {
		if m.travel() > 0 && where.In(m.grabRect()) {
			m.dragging = true
			m.dragStartY, m.dragStartScroll = where.Y, m.scrollY
			return true
		}
		if m.travel() > 0 && where.In(m.stripRect()) {
			// A press on the track pages, as a scroll bar's does.
			if where.Y < m.thumbRect().Y {
				m.scrollTo(m.scrollY - m.viewH())
			} else {
				m.scrollTo(m.scrollY + m.viewH())
			}
			m.pressed = false
			return true
		}
		m.pressed = true
		m.light(m.lineAt(where))
		return true
	}
	m.MouseUpCallback = func(where geom.Point, _ int, _ mod.Modifiers) bool {
		if m.dragging {
			m.dragging = false
			m.MarkForRedraw()
			return true
		}
		if m.pressed {
			m.pressed = false
			if i := m.lineAt(where); i >= 0 {
				if len(m.items[i].Items) > 0 {
					m.openSub(i, false)
				} else {
					m.choose(i)
				}
			}
		}
		return true
	}
	m.FrameChangeCallback = func() {
		if w := m.Window(); w != nil {
			ui.watchWindow(w)
		}
	}
	return m
}

// frame is the width of the edge and the padding inside it, above the first
// line and below the last.
func (m *menu) frame() float32 {
	i := m.ui.Interface
	if l, ok := m.shape(); ok {
		return float32(i.Hairline()) + l.edge
	}
	return float32(i.Hairline() + i.SpaceSnug())
}

// frameSide is the same at the sides. In a system look the lines reach the
// outline, and the ground of the lit one keeps away from it instead.
func (m *menu) frameSide() float32 {
	if _, ok := m.ui.lookMetrics(); ok {
		return float32(m.ui.Interface.Hairline())
	}
	return m.frame()
}

func (m *menu) lineHeight(it MenuItem) float32 {
	if l, ok := m.shape(); ok {
		if it.Separator {
			return l.px(l.m.MenuRule)
		}
		return l.line
	}
	if it.Separator {
		return float32(m.ui.Interface.Hairline())
	}
	return float32(m.ui.Interface.RowHeightSlim())
}

// plainLine is the height of a line that is not a separator.
func (m *menu) plainLine() float32 { return m.lineHeight(MenuItem{}) }

// words lays out a line's words, cut short to width when width is above 0.
func (m *menu) words(it MenuItem, width float32) *text.Layout {
	t := m.ui.Theme.Tokens()
	ink := t.TextPrimary
	switch {
	case it.Disabled:
		ink = t.TextDisabled
	case it.Danger:
		ink = t.Danger
	}
	return m.wordsIn(it, width, ink)
}

// wordsIn is words in a colour.
func (m *menu) wordsIn(it MenuItem, width float32, ink palette.Color) *text.Layout {
	ui := m.ui
	weight := text.Regular
	if it.Default && !ui.Mac() {
		weight = text.Bold
	}
	st := ui.Type(RoleBody, weight, ink)
	words, _, at := AccessText(it.Text)
	if ui.Mac() {
		at = -1
	}
	spans := []text.Span{{Text: words, Style: st}}
	if at >= 0 {
		rs := []rune(words)
		key := st
		key.Underline = true
		spans = []text.Span{{Text: string(rs[:at]), Style: st}, {Text: string(rs[at : at+1]), Style: key}, {Text: string(rs[at+1:]), Style: st}}
	}
	return ui.Fonts.Layout(spans, text.Options{MaxWidth: width, Elide: width > 0})
}

func (m *menu) shortcut(it MenuItem) *text.Layout {
	return m.shortcutIn(it, RoleSmall, m.ui.Theme.Tokens().TextFaint)
}

// shortcutIn is the line's shortcut in a type role and a colour, or nil.
func (m *menu) shortcutIn(it MenuItem, role TypeRole, ink palette.Color) *text.Layout {
	words := m.ui.shortcutWords(it)
	if words == "" {
		return nil
	}
	return m.ui.Fonts.Layout([]text.Span{{Text: words, Style: m.ui.Type(role, text.Regular, ink)}}, text.Options{})
}

// fullH is the height of every line inside the frame.
func (m *menu) fullH() float32 {
	h := float32(0)
	for _, it := range m.items {
		h += m.lineHeight(it)
	}
	return h
}

// maxInsideH is the tallest the lines may stand inside the frame: 15 lines,
// read at layout and draw time so it follows the interface size.
func (m *menu) maxInsideH() float32 {
	return float32(menuMaxLines) * m.plainLine()
}

// viewH is the height the lines are shown in: all of them up to the
// maximum, scrolling past that, and never taller than the frame the window
// gave the menu.
func (m *menu) viewH() float32 {
	full := m.fullH()
	maxInside := m.maxInsideH()
	r := m.ContentRect(false)
	vh := r.Height - 2*m.frame()
	if vh <= 0 {
		return min(full, maxInside)
	}
	return max(0, min(full, vh, maxInside))
}

// travel is how far the lines can scroll.
func (m *menu) travel() float32 { return max(0, m.fullH()-m.viewH()) }

// scrollTo moves the view, kept within its ends.
func (m *menu) scrollTo(y float32) {
	y = max(0, min(m.travel(), y))
	if y != m.scrollY {
		m.scrollY = y
		m.MarkForRedraw()
		if m.sub != nil {
			// The submenu hangs from its line, so it follows the line as
			// drawn.
			if w := m.ui.windowOf(m); w != nil {
				w.Content().MarkForLayoutAndRedraw()
			}
		}
	}
}

// offsetTop is how far the top of a line stands below the top of the view
// while unrolled.
func (m *menu) offsetTop(i int) float32 {
	top := float32(0)
	for j := range i {
		top += m.lineHeight(m.items[j])
	}
	return top
}

// reveal scrolls a line into view.
func (m *menu) reveal(i int) {
	if i < 0 || i >= len(m.items) {
		return
	}
	top := m.offsetTop(i)
	bottom := top + m.lineHeight(m.items[i])
	view := m.viewH()
	switch {
	case top < m.scrollY:
		m.scrollTo(top)
	case bottom > m.scrollY+view:
		m.scrollTo(bottom - view)
	}
}

// viewRect is where the lines show, inside the frame.
func (m *menu) viewRect() geom.Rect {
	r := m.ContentRect(false)
	return geom.NewRect(r.X+m.frameSide(), r.Y+m.frame(), r.Width-2*m.frameSide(), m.viewH())
}

// stripRect is the handle's strip at the view's right edge, kept while the
// lines scroll.
func (m *menu) stripRect() geom.Rect {
	v := m.viewRect()
	w := float32(m.ui.Interface.SpaceWide())
	return geom.NewRect(v.Right()-w, v.Y, w, v.Height)
}

// thumbRect is the handle, sized by how much shows and placed by where the
// view is.
func (m *menu) thumbRect() geom.Rect {
	v := m.viewRect()
	full := m.fullH()
	if full <= 0 || v.Height >= full {
		return geom.Rect{}
	}
	tight := float32(m.ui.Interface.SpaceTight())
	w := max(1, float32(m.ui.Interface.SpaceWide())-2*tight)
	h := max(float32(m.ui.Interface.Px(24)), v.Height*v.Height/full)
	h = min(h, v.Height)
	travel := m.travel()
	y := v.Y
	if travel > 0 {
		y += (v.Height - h) * m.scrollY / travel
	}
	return geom.NewRect(v.Right()-tight-w, y, w, h)
}

// grabRect is the handle with room around it, so it takes a press on its
// near misses too.
func (m *menu) grabRect() geom.Rect {
	return m.thumbRect().Inset(geom.NewUniformInsets(-float32(m.ui.Interface.SpaceSnug())))
}

// pointerAt answers the pointer at a point: dragging the handle moves the
// view, resting on it lights it, and anywhere else lights the line there.
func (m *menu) pointerAt(where geom.Point, dragging bool) {
	if m.dragging {
		thumbH := m.thumbRect().Height
		span := m.viewH() - thumbH
		if span > 0 {
			m.scrollTo(m.dragStartScroll + (where.Y-m.dragStartY)*m.travel()/span)
		}
		return
	}
	if m.travel() > 0 && (where.In(m.stripRect()) || where.In(m.grabRect())) {
		over := where.In(m.grabRect())
		if over != m.handleHover {
			m.handleHover = over
			m.MarkForRedraw()
		}
		if !dragging {
			m.hover(-1)
		}
		return
	}
	if m.handleHover {
		m.handleHover = false
		m.MarkForRedraw()
	}
	m.hover(m.lineAt(where))
}

// initialScroll opens on the checked line, as a select's list opens on its
// current value.
func (m *menu) initialScroll(view float32) {
	for i, it := range m.items {
		if it.Checked {
			top := m.offsetTop(i)
			bottom := top + m.lineHeight(it)
			switch {
			case top < m.scrollY:
				m.scrollY = top
			case bottom > m.scrollY+view:
				m.scrollY = bottom - view
			}
			m.scrollY = max(0, min(m.travelFor(view), m.scrollY))
			return
		}
	}
}

// travelFor is the travel for a view height not yet laid out.
func (m *menu) travelFor(view float32) float32 { return max(0, m.fullH()-view) }

// sizes: 200 design pixels wide, or wider for a long line, and as tall as its
// lines up to the maximum of 15 of them. A system look has a least width of
// its own.
func (m *menu) sizes(geom.Size) (minSize, prefSize, maxSize geom.Size) {
	if l, ok := m.shape(); ok {
		size := m.lookSize(l)
		return size, size, size
	}
	i := m.ui.Interface
	w := float32(i.Px(200)) - 2*m.frame()
	h := float32(0)
	for _, it := range m.items {
		h += m.lineHeight(it)
		if it.Separator {
			continue
		}
		lw, _ := m.words(it, 0).Size()
		need := lw + float32(i.Px(72))
		if k := m.shortcut(it); k != nil {
			kw, _ := k.Size()
			need += kw
		} else if len(it.Items) > 0 {
			need += float32(i.IconSizeSmall())
		}
		w = max(w, float32(i.Px(180)), need)
	}
	h = min(h, m.maxInsideH())
	size := geom.NewSize(w+2*m.frame(), h+2*m.frame())
	return size, size, size
}

// lineBox is where a line is drawn, scrolled with the view. A line out of
// view stands outside it, above or below, where it would be.
func (m *menu) lineBox(i int) geom.Rect {
	r := m.ContentRect(false)
	y := r.Y + m.frame() - m.scrollY
	for j := range i {
		y += m.lineHeight(m.items[j])
	}
	return geom.NewRect(r.X+m.frameSide(), y, r.Width-2*m.frameSide(), m.lineHeight(m.items[i]))
}

// lineAt is the line that can be chosen under a point, or -1: the scrolled
// line drawn there, on its visible part. A line cut by the frame's edge
// answers on the part that shows. The handle's strip is never a line.
func (m *menu) lineAt(where geom.Point) int {
	if m.travel() > 0 && where.In(m.stripRect()) {
		return -1
	}
	if !where.In(m.viewRect()) {
		return -1
	}
	for i, it := range m.items {
		if !it.Separator && !it.Disabled && where.In(m.lineBox(i)) {
			return i
		}
	}
	return -1
}

// light lights a line, and shows its explanation beside it.
func (m *menu) light(i int) {
	if i == m.lit {
		return
	}
	m.lit = i
	m.MarkForRedraw()
	if i < 0 || m.items[i].Explanation == "" {
		m.tip.clear()
		return
	}
	m.tip.tooltip(i, m.items[i].Explanation, func() geom.Rect { return m.lineBox(i) })
}

// ringLit says whether a key lit the line that is lit, which Windows' look
// shows with the focus ring.
func (m *menu) ringLit(on bool) {
	if on != m.keyed {
		m.keyed = on
		m.MarkForRedraw()
	}
}

// hover lights the line under the pointer, and after a moment's rest opens
// its submenu, or closes the submenu of another line: the pause lets the
// pointer cross a neighbouring line on its way into a submenu.
func (m *menu) hover(i int) {
	if i < 0 && m.sub != nil {
		return
	}
	m.ringLit(false)
	m.light(i)
	m.hoverGen++
	gen := m.hoverGen
	unison.InvokeTaskAfter(func() {
		if gen != m.hoverGen || m.hide == nil || m.lit != i || i < 0 {
			return
		}
		switch {
		case len(m.items[i].Items) > 0 && (m.sub == nil || m.subLine != i):
			m.openSub(i, false)
		case len(m.items[i].Items) == 0 && m.sub != nil:
			m.sub.close()
		}
	}, 200*time.Millisecond)
}

// openSub opens a line's submenu beside the line, taking the keyboard, with
// its first line lit when first is set, as Right and Return open it.
func (m *menu) openSub(i int, first bool) {
	if m.sub != nil {
		if m.subLine == i {
			if first {
				m.sub.ringLit(true)
				m.sub.light(m.sub.step(-1, 1))
				m.sub.reveal(m.sub.lit)
			}
			return
		}
		m.sub.close()
	}
	w := m.ui.windowOf(m)
	if w == nil {
		return
	}
	it := m.items[i]
	subTitle, _, _ := AccessText(it.Text)
	sub := newMenu(m.ui, subTitle, it.Items)
	sub.parent, sub.previous = m, m.AsPanel()
	m.sub, m.subLine = sub, i
	m.light(i)
	line := func() geom.Rect { return partIn(m, m.lineBox(i)) }
	outer := func() geom.Rect { return anchorIn(m) }
	sub.hide = w.Show(&Popup{Panel: sub, Anchor: m, OnEscape: sub.close, OnPressOutside: sub.close,
		Place: func(bounds geom.Rect, size geom.Size) geom.Rect {
			// Beside the menu, its first line level with the line it came from
			// while that fits, or on the other side where there is no room.
			// At most the maximum height, and never taller than the window.
			a, o := line(), outer()
			over := m.ui.lookPx(func(l tokens.LookMetrics) int { return l.SubmenuOverlap })
			x, y := o.Right()-over, a.Y-sub.frame()
			if x+size.Width > bounds.Right() {
				x = max(bounds.X, o.X+over-size.Width)
			}
			h := min(size.Height, bounds.Height)
			view := max(0, h-2*sub.frame())
			if sub.needInitialScroll {
				sub.initialScroll(view)
				sub.needInitialScroll = false
			}
			sub.scrollY = max(0, min(sub.travelFor(view), sub.scrollY))
			if y+h > bounds.Bottom() {
				y = max(bounds.Y, bounds.Bottom()-h)
			}
			if y < bounds.Y {
				y = bounds.Y
			}
			return geom.NewRect(x, y, size.Width, h)
		}})
	if first {
		sub.ringLit(true)
		sub.light(sub.step(-1, 1))
		sub.reveal(sub.lit)
	}
	unison.InvokeTask(func() {
		if sub.hide != nil {
			sub.RequestFocus()
		}
	})
	m.MarkForRedraw()
}

// ShownMenu is a menu open in a window, as ShownMenus gives it.
type ShownMenu struct {
	// Title names the menu.
	Title string
	// Items are its lines as shown.
	Items []MenuItem
	// Context says it is a context menu.
	Context bool
}

// ShownMenus are the Kvit menus open in the window now, the topmost last.
func (w *Window) ShownMenus() []ShownMenu {
	var out []ShownMenu
	for _, p := range w.popups {
		if m, ok := p.Panel.(*menu); ok {
			out = append(out, ShownMenu{Title: m.title, Items: m.items, Context: m.root().context})
		}
	}
	return out
}

// menuFrom reports whether a Kvit menu hanging from owner is open now.
func (w *Window) menuFrom(owner unison.Paneler) bool {
	return slices.ContainsFunc(w.popups, func(p *Popup) bool {
		_, isMenu := p.Panel.(*menu)
		return isMenu && p.Anchor == owner
	})
}

// menuOpenFrom reports whether a Kvit menu hanging from owner is open now in
// owner's window, as a select or a menu button tells a screen reader.
func (u *UI) menuOpenFrom(owner unison.Paneler) bool {
	w := u.windowOf(owner)
	return w != nil && w.menuFrom(owner)
}

// closeMenuFrom closes the Kvit menus hanging from owner, as a screen
// reader's Collapse on a select or a menu button asks.
func (u *UI) closeMenuFrom(owner unison.Paneler) {
	w := u.windowOf(owner)
	if w == nil {
		return
	}
	var open []*menu
	for _, p := range w.popups {
		if m, ok := p.Panel.(*menu); ok && p.Anchor == owner {
			open = append(open, m)
		}
	}
	for _, m := range open {
		m.close()
	}
}

// root is the menu a chain of submenus opened from.
func (m *menu) root() *menu {
	for m.parent != nil {
		m = m.parent
	}
	return m
}

// holdsFocus reports whether the menu or a submenu of it holds the focus.
func (m *menu) holdsFocus() bool {
	for q := m; q != nil; q = q.sub {
		if q.Focused() {
			return true
		}
	}
	return false
}

func (m *menu) open(owner unison.Paneler, part geom.Rect) {
	w := m.ui.windowOf(owner)
	if w == nil {
		return
	}
	if m.previous == nil {
		m.previous = w.CurrentFocus()
	}
	below := func() geom.Rect { return partIn(owner, part) }
	// A press on the part the menu hangs from, such as a select's chevron,
	// closes it and does not open it again.
	m.hide = w.Show(&Popup{Panel: m, Anchor: owner, OnEscape: m.close, OnPressOutside: m.close, OpenedFrom: below,
		Place: func(bounds geom.Rect, size geom.Size) geom.Rect {
			// Below its anchor while the whole menu fits there, otherwise on
			// the side with more room, at the height that side allows up to
			// the maximum.
			a := below()
			x := a.X
			if x+size.Width > bounds.Right() {
				x = max(bounds.X, bounds.Right()-size.Width)
			}
			if !m.context && !a.Empty() && m.onSide == nil {
				// A control's menu stands off it in a system look.
				off := m.ui.lookPx(func(l tokens.LookMetrics) int { return l.MenuOffset })
				a = a.Inset(geom.NewVerticalInsets(-off))
			}
			roomBelow := max(0, bounds.Bottom()-a.Bottom())
			roomAbove := max(0, a.Y-bounds.Y)
			var y, h float32
			switch {
			case size.Height <= roomBelow:
				y, h = a.Bottom(), size.Height
			case roomAbove > roomBelow:
				h = min(size.Height, roomAbove)
				y = a.Y - h
			default:
				h = min(size.Height, roomBelow)
				y = a.Bottom()
			}
			if h <= 0 {
				h = min(size.Height, bounds.Height)
				y = bounds.Y
			}
			view := max(0, h-2*m.frame())
			if m.needInitialScroll {
				m.initialScroll(view)
				m.needInitialScroll = false
			}
			m.scrollY = max(0, min(m.travelFor(view), m.scrollY))
			return geom.NewRect(x, y, size.Width, h)
		}})
	unison.InvokeTask(func() {
		if m.hide != nil {
			m.RequestFocus()
		}
	})
}

// close takes the menu and any submenu of it away, and gives the focus back
// to where it was: a submenu's goes back to the menu it opened from.
func (m *menu) close() {
	if m.hide == nil {
		return
	}
	focused := m.holdsFocus()
	if m.sub != nil {
		m.sub.close()
	}
	m.tip.clear()
	m.hide()
	m.hide = nil
	if p := m.parent; p != nil && p.sub == m {
		p.sub = nil
		p.MarkForRedraw()
	}
	if focused && m.previous != nil && m.previous.Window() != nil {
		m.previous.RequestFocus()
	}
	if m.onClose != nil {
		m.onClose()
	}
}

// choose closes the menu and runs the line, in that order, so a line that
// opens something else opens it over a closed menu.
func (m *menu) choose(i int) {
	it := m.items[i]
	if it.Separator || it.Disabled {
		return
	}
	if len(it.Items) > 0 {
		m.openSub(i, true)
		return
	}
	// A line in a submenu closes the whole chain.
	m.root().close()
	if it.OnSelect != nil {
		it.OnSelect()
	}
}

// step moves the light to the next line that can be chosen, wrapping.
func (m *menu) step(from, by int) int {
	n := len(m.items)
	for range n {
		from = (from + by + n) % n
		if it := m.items[from]; !it.Separator && !it.Disabled {
			return from
		}
	}
	return -1
}

func (m *menu) keyDown(key unison.KeyCode, _ mod.Modifiers, _ bool) bool {
	switch key {
	case unison.KeyDown, unison.KeyUp, unison.KeyHome, unison.KeyEnd:
		m.ringLit(true)
	}
	switch key {
	case unison.KeyDown:
		m.light(m.step(max(-1, m.lit), 1))
		m.reveal(m.lit)
	case unison.KeyUp:
		start := m.lit
		if start < 0 {
			start = len(m.items)
		}
		m.light(m.step(start, -1))
		m.reveal(m.lit)
	case unison.KeyHome:
		m.light(m.step(-1, 1))
		m.reveal(m.lit)
	case unison.KeyEnd:
		m.light(m.step(len(m.items), -1))
		m.reveal(m.lit)
	case unison.KeyReturn, unison.KeyNumPadEnter, unison.KeySpace:
		if m.lit >= 0 {
			m.choose(m.lit)
		}
	case unison.KeyRight:
		if m.lit < 0 || len(m.items[m.lit].Items) == 0 {
			if r := m.root(); r.onSide != nil {
				r.onSide(1)
				return true
			}
			return false
		}
		m.openSub(m.lit, true)
	case unison.KeyLeft:
		if m.parent == nil {
			if m.onSide != nil {
				m.onSide(-1)
				return true
			}
			return false
		}
		m.close()
	case unison.KeyTab:
		m.root().close()
	default:
		return m.accessKey(key)
	}
	return true
}

// accessKey chooses the line whose access key was typed, or with several
// lines sharing it, lights the next of them.
func (m *menu) accessKey(key unison.KeyCode) bool {
	var typed rune
	switch {
	case key >= unison.KeyA && key <= unison.KeyZ:
		typed = rune('a' + int(key-unison.KeyA))
	case key >= unison.Key0 && key <= unison.Key9:
		typed = rune('0' + int(key-unison.Key0))
	default:
		return false
	}
	var hits []int
	for i, it := range m.items {
		if _, k, _ := AccessText(it.Text); k == typed && !it.Disabled && !it.Separator {
			hits = append(hits, i)
		}
	}
	switch len(hits) {
	case 0:
		return false
	case 1:
		m.light(hits[0])
		m.reveal(hits[0])
		if len(m.items[hits[0]].Items) > 0 {
			m.openSub(hits[0], true)
		} else {
			m.choose(hits[0])
		}
		return true
	}

	next := hits[0]
	for _, h := range hits {
		if h > m.lit {
			next = h
			break
		}
	}
	m.light(next)
	m.reveal(next)
	return true
}

func (m *menu) draw(gc *unison.Canvas, _ geom.Rect) {
	if l, ok := m.shape(); ok {
		m.drawLook(gc, l)
		return
	}
	ui, t, i := m.ui, m.ui.Theme.Tokens(), m.ui.Interface
	p := painterFor(gc, ui)
	r := m.ContentRect(false)
	radius := float32(i.RadiusControl())
	p.round(r, radius, t.PopupBackground)
	p.outline(r, radius, float32(i.Hairline()), t.BorderStrong)
	snug := float32(i.SpaceSnug())
	// The lines scroll inside the frame: only the view shows.
	v := m.viewRect()
	gc.Save()
	gc.ClipRect(v, pathop.Intersect, false)
	for j, it := range m.items {
		box := m.lineBox(j)
		if box.Bottom() <= v.Y || box.Y >= v.Bottom() {
			continue
		}
		if it.Separator {
			p.fill(geom.NewRect(box.X+snug, box.Y, max(0, box.Width-2*snug), box.Height), t.Border)
			continue
		}
		if j == m.lit {
			p.fill(box, t.HoverTint)
		}
		symbol, ink, picture := it.Symbol, t.TextMuted, it.Picture
		bullet := false
		switch {
		case it.Checked && it.Radio && !ui.Mac():
			// The chosen one of a set of options has a bullet on the Windows
			// form, a tick on the macOS form.
			bullet = true
		case it.Checked:
			// The entry in use is marked as such whatever else it would show,
			// since the state is what the reader is scanning for.
			symbol, ink, picture = "check", t.Accent, nil
		case it.Mixed && ui.Mac():
			symbol, ink, picture = "minus", t.Accent, nil
		case it.Mixed:
			symbol, picture = "", nil
		case it.Danger:
			ink = t.Danger
		}
		s := float32(i.IconSizeSmall())
		column := geom.NewRect(box.X+float32(i.Space()), box.Y+(box.Height-s)/2, s, s)
		switch {
		case bullet:
			// On whole pixels, so its two sides are drawn alike.
			d := float32(menuBullet.Of(ui))
			at := geom.NewRect(float32(math.Round(float64(column.X+(s-d)/2))), float32(math.Round(float64(column.Y+(s-d)/2))), d, d)
			p.round(at, d/2, t.Accent)
		case hasPicture(picture):
			drawPicture(gc, m.AsPanel(), picture, column, it.Disabled)
		case symbol != "":
			if g, ok := icons.Glyph(symbol); ok {
				drawGlyph(gc, ui, g, s, ink, column)
			}
		}
		right := box.Right() - float32(i.Space())
		if k := m.shortcut(it); k != nil {
			kw, kh := k.Size()
			k.Draw(gc, right-kw, box.Y+(box.Height-kh)/2)
			right -= kw + float32(i.SpaceLoose())
		} else if len(it.Items) > 0 {
			s := float32(i.IconSizeSmall())
			if g, ok := icons.Glyph("chevron-right"); ok {
				drawGlyph(gc, ui, g, s, t.TextMuted, geom.NewRect(right-s, box.Y+(box.Height-s)/2, s, s))
			}
			right -= s + float32(i.SpaceLoose())
		}
		x := box.X + float32(i.Px(30))
		l := m.words(it, max(1, right-x))
		_, h := l.Size()
		l.Draw(gc, x, box.Y+(box.Height-h)/2)
	}
	gc.Restore()
	m.drawHandle(p)
}

// drawHandle draws the handle, only while the lines do not fit, in the
// scroll bar's colours.
func (m *menu) drawHandle(p painter) {
	t := m.ui.Theme.Tokens()
	if m.travel() > 0 {
		thumb := m.thumbRect()
		if !thumb.Empty() {
			ink := t.Border
			if m.dragging || m.handleHover {
				ink = t.BorderStrong
			}
			p.round(thumb, min(thumb.Width, thumb.Height)/2, ink)
		}
	}
}

// ProvideAccessibility describes the menu and its lines, the focus on the lit
// one.
func (m *menu) ProvideAccessibility(b *unison.AccessibilityBuilder) {
	n := b.Node()
	n.Role = role.Menu
	n.Name = m.title
	for i, it := range m.items {
		if it.Separator {
			continue
		}
		box := m.lineBox(i)
		id := b.AddVirtualChild(i, func(v *accessibility.Node) {
			v.Role = role.MenuItem
			v.Name, _, _ = AccessText(it.Text)
			v.Description = joinWords(it.Explanation, m.ui.shortcutWords(it))
			v.Bounds = box
			v.Disabled = it.Disabled
			v.Focusable = !it.Disabled
			switch {
			case it.Checked:
				v.HasCheck, v.Checked = true, check.On
			case it.Mixed:
				v.HasCheck, v.Checked = true, check.Mixed
			case it.Radio:
				v.HasCheck, v.Checked = true, check.Off
			}
			if !it.Disabled {
				v.Actions = v.Actions.With(accessibility.Press, accessibility.Focus)
			}
			if len(it.Items) > 0 {
				v.Expandable, v.Expanded = true, m.sub != nil && m.subLine == i
				if !it.Disabled {
					v.Actions = v.Actions.With(accessibility.Expand, accessibility.Collapse)
				}
			}
		})
		if i == m.lit {
			b.FocusChild(id)
		}
	}
}

// shortcutWords is a line's shortcut as the form writes it, or "".
func (u *UI) shortcutWords(it MenuItem) string {
	if !it.Shortcut.IsZero() {
		return u.ShortcutText(it.Shortcut)
	}
	if it.Key.KeyCode == 0 {
		return ""
	}
	return it.Key.String()
}

// PerformAccessibilityAction chooses a line, or lights it, for a screen
// reader.
func (m *menu) PerformAccessibilityAction(req accessibility.ActionRequest) bool {
	i, ok := req.Key.(int)
	if !ok || i < 0 || i >= len(m.items) || m.items[i].Separator || m.items[i].Disabled {
		return false
	}
	switch req.Action {
	case accessibility.Press, accessibility.Expand:
		m.choose(i)
	case accessibility.Collapse:
		if m.sub != nil && m.subLine == i {
			m.sub.close()
		}
	case accessibility.Focus:
		// Focusing a line out of view from a screen reader scrolls it into
		// view.
		m.light(i)
		m.reveal(i)
	default:
		return false
	}
	return true
}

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
				q.RequestFocus()
			}
			break
		}
	}
	return openContextMenu(target, target.PointFromRoot(content.PointToRoot(where)))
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
