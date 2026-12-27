package kvitui_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/role"
)

// numberedNames are n names in alphabetical order.
func numberedNames(n int) []string {
	names := make([]string, n)
	for i := range names {
		names[i] = fmt.Sprintf("n%03d", i+1)
	}
	return names
}

// nameLine is the line for a name the reader gave.
func nameLine(name string) kvitui.MenuItem {
	return kvitui.MenuItem{Text: kvitui.PlainMenuText(name), Verbatim: true, Radio: true, OnSelect: func() {}}
}

// A menu of names is one list up to seven, and of more has those to put first
// at the top and the others after a separator, in submenus where they are more
// than seven.
func TestSplitMenuSplitsALongList(t *testing.T) {
	abc := func(s string) []string { return strings.Split(s, "") }
	for _, c := range []struct {
		what         string
		names, first []string
		want         string
	}{
		{"no names", nil, abc("a"), ""},
		{"seven names, in their own order", abc("abcdefg"), abc("c"), "a, b, c, d, e, f, g"},
		{"eight, the others few enough to stand directly", abc("abcdefgh"), abc("ca"), "c, a, -, b, d, e, f, g, h"},
		{"eight with none first", abc("abcdefgh"), nil, "a – g [a, b, c, d, e, f, g], h"},
		{"nine with none first", abc("abcdefghi"), nil, "a – g [a, b, c, d, e, f, g], h – i [h, i]"},
		{"one left over is a line", abc("abcdefghi"), abc("d"), "d, -, a – h [a, b, c, e, f, g, h], i"},
		{"a stranger and a repeat among the first", abc("abcdefgh"), abc("xbbxa"), "b, a, -, c, d, e, f, g, h"},
		{"no more than seven first", abc("abcdefghi"), abc("ihgfedcba"), "i, h, g, f, e, d, c, -, a, b"},
		{"a repeat among the names", abc("aabcdefg"), abc("g"), "a, b, c, d, e, f, g"},
	} {
		if got := lineWords(kvitui.SplitMenu(c.names, c.first, nameLine)); got != c.want {
			t.Errorf("%s: %s\nwant %s", c.what, got, c.want)
		}
	}
}

// However many names there are, each stands in the menu once, no group and no
// submenu has more than seven lines, no submenu is inside another, and up to
// 133 names the menu itself has at most 25 lines (CMD-12, CMD-13).
func TestSplitMenuKeepsToTheMenuRulesAtEveryLength(t *testing.T) {
	const most = 133
	for n := range 201 {
		names := numberedNames(n)
		for f := range 10 {
			// The last names are first, so that they are out of their order.
			first := slices.Clone(names[max(0, n-f):])
			calls := map[string]int{}
			items := kvitui.SplitMenu(names, first, func(name string) kvitui.MenuItem {
				calls[name]++
				return nameLine(name)
			})
			var listed []string
			group, level := 0, 0
			for i, it := range items {
				if it.Separator {
					if group == 0 || i == len(items)-1 {
						t.Fatalf("%d names, %d first: a separator with no line on one side", n, f)
					}
					group = 0
					continue
				}
				group++
				level++
				if group > 7 {
					t.Fatalf("%d names, %d first: a group of more than seven lines", n, f)
				}
				if len(it.Items) == 0 {
					listed = append(listed, it.Text)
					continue
				}
				if len(it.Items) == 1 || len(it.Items) > 7 {
					t.Fatalf("%d names, %d first: a submenu of %d lines", n, f, len(it.Items))
				}
				for _, sub := range it.Items {
					if len(sub.Items) > 0 || sub.Separator {
						t.Fatalf("%d names, %d first: a submenu has %+v in it", n, f, sub)
					}
					listed = append(listed, sub.Text)
				}
			}
			slices.Sort(listed)
			if !slices.Equal(listed, names) {
				t.Fatalf("%d names, %d first: the menu lists %v", n, f, listed)
			}
			for name, c := range calls {
				if c != 1 {
					t.Fatalf("%d names, %d first: the line for %s was made %d times", n, f, name, c)
				}
			}
			if n <= most && level > 25 {
				t.Errorf("%d names, %d first: %d lines in the menu itself, want at most 25", n, f, level)
			}
			if n == most+1 && f == 7 && level != 26 {
				t.Errorf("%d names, 7 first: %d lines in the menu itself; the documentation says %d is the most for 25", n, level, most)
			}
		}
	}
}

// The line that opens a submenu has the words of its first and last line, with
// an "&" in a name kept and an access key left out, as written on both forms;
// and the caller's slices are left as they were.
func TestSplitMenuNamesASubmenuByItsLines(t *testing.T) {
	names := []string{"1", "2", "3", "4", "5", "6", "7", "8", "9"}
	first := []string{"9"}
	text := map[string]string{"1": kvitui.PlainMenuText("r&d notes"), "8": "&garden"}
	items := kvitui.SplitMenu(names, first, func(id string) kvitui.MenuItem {
		it := nameLine(id)
		if s, ok := text[id]; ok {
			it.Text = s
		}
		return it
	})
	ui, err := kvitui.New(kvitui.Options{IgnoreDesktop: true, Fonts: sharedFonts(t)})
	if err != nil {
		t.Fatal(err)
	}
	for _, form := range []kvitui.Form{kvitui.FormWindows, kvitui.FormMac} {
		ui.SetForm(form)
		shown := ui.MenuLines(items, false)
		if got, want := lineWords(shown), "9, -, r&&d notes – 7 [r&&d notes, 2, 3, 4, 5, 6, 7], &garden"; got != want {
			t.Errorf("on the %s form the menu is %q, want %q", form, got, want)
		}
	}
	items = kvitui.SplitMenu(append(names, "10"), nil, func(id string) kvitui.MenuItem {
		it := nameLine(id)
		if id == "10" {
			it.Text = "&open r&&d"
		}
		return it
	})
	if got, want := items[1].Text, "8 – open r&&d"; got != want {
		t.Errorf("the second submenu is called %q, want %q", got, want)
	}
	if names[0] != "1" || names[8] != "9" || first[0] != "9" {
		t.Errorf("the caller's lists became %v and %v", names, first)
	}
}

// Opened from a button, a split menu of 38 names breaks no rule in either form
// or theme, and a name in a submenu is chosen with the keys.
func TestASplitMenuOpensAndChooses(t *testing.T) {
	for _, form := range []kvitui.Form{kvitui.FormWindows, kvitui.FormMac} {
		for _, theme := range []string{tokens.Light, tokens.Dark} {
			t.Run(form.String()+" "+theme, func(t *testing.T) {
				var button *kvitui.MenuButton
				var chosen []string
				s := uitest.Open(t, uitest.Options{Form: form, Theme: theme}, func(ui *kvitui.UI) unison.Paneler {
					names := numberedNames(38)
					button = kvitui.NewMenuButton(ui, "Move", kvitui.SplitMenu(names, []string{"n020", "n003"}, func(name string) kvitui.MenuItem {
						it := nameLine(name)
						it.Checked = name == "n020"
						it.OnSelect = func() { chosen = append(chosen, name) }
						return it
					})...)
					return kvitui.Left(button)
				})
				s.Do(button.Focus)
				s.Screen.KeyPress(unison.KeySpace, 0)
				// Two names, and the other 36 in five submenus and a line.
				s.WaitFor("the menu", func() bool { return len(s.Nodes(role.MenuItem)) == 8 })
				s.CheckLabels()
				// Down goes to n020, n003 and the first submenu's line, and
				// Right opens that submenu on its first line, n001.
				for range 3 {
					s.Screen.KeyPress(unison.KeyDown, 0)
				}
				s.Screen.KeyPress(unison.KeyRight, 0)
				s.Screen.KeyPress(unison.KeyDown, 0)
				s.Screen.KeyPress(unison.KeyReturn, 0)
				s.Do(func() {
					if !slices.Equal(chosen, []string{"n002"}) || len(s.Window.Popups()) != 0 {
						t.Errorf("the keys chose %v and left %d menus open, want n002 and none", chosen, len(s.Window.Popups()))
					}
				})
			})
		}
	}
}
