package kvitui

import "slices"

// menuGroupLines is the most lines of a menu that stand together between
// separators, and the most a submenu has (CMD-12, CMD-13).
const menuGroupLines = 7

// SplitMenu returns the lines of a menu that lists things by name, such as
// every project, split so that a long list keeps to the rules: at most seven
// lines to a group and to a submenu, and submenus one level deep (CMD-12,
// CMD-13).
//
// names are what to list, in the order to list them, usually alphabetical.
// line makes the line for one of them, with its symbol, Radio, Checked and
// OnSelect as in any menu, and its Text through PlainMenuText and Verbatim
// where it is a name the reader gave. It is called once for each. names can
// be ids instead, where two things can have the same name: the reader sees
// only what line writes. One given twice is listed once.
//
// Seven or fewer are one list, in the order of names. Of more, up to seven of
// first stand at the top, in the order of first, and one that is not in names
// is passed over. The others follow after a separator: directly when they are
// seven or fewer, and otherwise in submenus of seven, each called by its first
// and last line, as in "krok – kvit-notes", with a separator after every seven
// of them. One left over at the end is a line of its own.
//
// Give the current choice as the first of first, and then the likeliest ones:
// a choice left out of first can be inside a submenu, where its mark is not
// seen until that submenu is open.
//
// Up to 133 names always keep to about 25 lines in the menu itself (CMD-13).
// More are all still listed, in a menu that goes on past that. For a list that
// can grow so long, use a TypeAhead instead, in a dialog when a command asks
// for the choice: the reader types part of the name.
//
// The lines are for a menu that a press on a control opens: a MenuButton's
// Items, or ShowMenu from a button or from a command at the end of a Select's
// list, on both forms. They are not for a context menu, which has no submenus
// on the Windows form (CMD-12) and at most about 15 lines (CMD-10), nor for
// the Items of another line, since a submenu has none of its own. There, a
// line that Asks, such as "Move into…", opens a dialog with a TypeAhead.
func SplitMenu(names, first []string, line func(name string) MenuItem) []MenuItem {
	var all []string
	made := make(map[string]MenuItem, len(names))
	for _, n := range names {
		if _, ok := made[n]; !ok {
			all = append(all, n)
			made[n] = line(n)
		}
	}
	lines := func(names []string) []MenuItem {
		out := make([]MenuItem, len(names))
		for i, n := range names {
			out[i] = made[n]
		}
		return out
	}
	if len(all) <= menuGroupLines {
		return lines(all)
	}
	var top []string
	for _, n := range first {
		if _, ok := made[n]; ok && len(top) < menuGroupLines && !slices.Contains(top, n) {
			top = append(top, n)
		}
	}
	rest := lines(slices.DeleteFunc(all, func(n string) bool { return slices.Contains(top, n) }))
	if len(rest) > menuGroupLines {
		var parts []MenuItem
		for part := range slices.Chunk(rest, menuGroupLines) {
			if len(part) == 1 {
				parts = append(parts, part[0])
				continue
			}
			parts = append(parts, MenuItem{Text: menuRange(part), Verbatim: true, Items: part})
		}
		rest = parts
	}
	out := lines(top)
	for group := range slices.Chunk(rest, menuGroupLines) {
		if len(out) > 0 {
			out = append(out, MenuItem{Separator: true})
		}
		out = append(out, group...)
	}
	return out
}

// menuRange are the words of a line that opens to part: those of its first
// and its last line, without their access keys.
func menuRange(part []MenuItem) string {
	from, _, _ := AccessText(part[0].Text)
	to, _, _ := AccessText(part[len(part)-1].Text)
	return PlainMenuText(from + " – " + to)
}
