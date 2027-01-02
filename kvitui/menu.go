package kvitui

import (
	"slices"
	"strings"
	"unicode"

	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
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
	// so neither a destructive line nor the lit line of a system look whose
	// words change colour there tints it, and a disabled line dims it; one in a
	// single colour, such as a black logo, goes through InkPicture, which has it
	// follow the theme and that lit line's words. A line keeps its picture
	// whatever its state: a menu that has both a line with a picture and one that
	// can have a mark, being Checked, Radio or Mixed, draws the marks in a column
	// of their own before the pictures. Every line of that menu keeps its Symbol
	// beside its mark too, and starts its picture or symbol, and its words, under
	// the others'. The system's own menu on macOS draws no symbols and no
	// pictures.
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
	// Checked marks an option that is on with a tick. The tick stands before its
	// Picture, and in place of its Symbol in a menu with no pictures.
	Checked bool
	// Radio marks the line as one of a set of options of which one is chosen:
	// the chosen one, Checked, has a bullet on the Windows form and a tick on
	// the macOS form (CMD-15). The bullet or tick stands where a tick does: before
	// its Picture, and in place of its Symbol in a menu with no pictures, where
	// the others, with no mark to show, draw theirs. A Radio line made from a
	// Command does not take the command's symbol, so a set of options used as a
	// list of places stays plain.
	Radio bool
	// Mixed marks an option that is on for only part of the selection: no
	// mark on the Windows form, a dash on the macOS form (CMD-15). In a menu with
	// no pictures it draws no Symbol on either form.
	Mixed bool
	// TurnOn and TurnOff are an on-and-off line's words on the macOS form,
	// where the line says what choosing it does: TurnOn while it is off,
	// TurnOff while it is on, with no tick. The Windows form keeps Text and
	// ticks it while Checked (WRD-12).
	TurnOn, TurnOff string
	// Default marks what double-clicking or Return on the item does, drawn
	// in bold in a context menu on the Windows form (CMD-10).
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
	// endMark is the Mark of an option in a select's list, drawn at the end of
	// the line as a neutral Chip, and endMarkWords what it says in full, for a
	// screen reader and the system's own menu.
	endMark, endMarkWords string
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

// ShowMenu opens a menu of items under anchor, and returns the function that
// closes it. On Windows and Linux it is the Kvit menu, drawn in the window's
// popup layer, with symbols, a destructive line in the danger colour,
// explanations as tooltips, and the arrow keys, Home, End, Return and
// Escape. On macOS it is the system's own menu, which draws only
// the words, the tick and the shortcut, and ShowMenu returns once that menu has
// closed.
//
// The Kvit menu is as wide as its longest line, and never wider than the
// window: there the words are cut short, with the shortcut after them still
// whole, and a cut line shows its words in full in its tooltip.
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
	items = u.menuLines(items, context, focus, u.windowOf(owner))
	if systemMenus || u.windowOf(owner) == nil {
		return u.nativeMenuAt(owner, part, title, items, list)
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
	return u.menuLines(items, context, nil, nil)
}

// menuLines are a menu's lines as they are shown now in the app's form:
// each command's words, key and state read as the menu opens, the form's
// case, the ellipsis of a line that asks, the macOS form's words for a
// switch; in a context menu no line that cannot act (but Cut, Copy and Paste
// on the macOS form) and no shortcut on the macOS form; and a separator
// before a destructive line at the end. focus is what held the keyboard
// before the menu opened, which carries out a standard command such as
// Copy itself. A key that w, the window the menu is shown in, refused the
// command is left out.
func (u *UI) menuLines(items []MenuItem, context bool, focus *unison.Panel, w *Window) []MenuItem {
	var out []MenuItem
	for _, it := range items {
		if it.Separator {
			out = append(out, it)
			continue
		}
		it = u.menuLine(it, context, focus, w)
		if context && it.Disabled && len(it.Items) == 0 && !(u.Mac() && isClipboardLine(it)) {
			continue
		}
		if len(it.Items) > 0 {
			it.Items = u.menuLines(it.Items, context, focus, w)
		}
		out = append(out, it)
	}
	return tidySeparators(out)
}

// menuLine is one line as it is shown now; see menuLines.
func (u *UI) menuLine(it MenuItem, context bool, focus *unison.Panel, w *Window) MenuItem {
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
			it.Shortcut = u.shownKey(c, w)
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
