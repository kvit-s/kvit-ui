package kvitui_test

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/text"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/accessibility"
	"github.com/richardwilkes/unison/enums/role"
)

// A menu, a submenu and a select's list are as wide as their longest line, and
// in a window with less room no wider than the window. Words are cut short there
// with "…", the shortcut and the arrow after them stand whole inside the window,
// and the cut line shows its words in full where the pointer rests on it or a
// key lights it, with its explanation after them, but not while its submenu is
// open. A line whose words fit shows nothing. That holds in every look, at the smallest and largest interface
// sizes.
func TestAMenuIsNoWiderThanItsWindow(t *testing.T) {
	long := strings.TrimSpace(strings.Repeat("The quarterly review of accounts and their settings ", 6))
	const why = "Opens the review."
	for _, look := range threeLooks {
		for _, size := range []int{tokens.MinInterfaceSize, tokens.MaxInterfaceSize} {
			t.Run(fmt.Sprintf("%s look at %d", look, size), func(t *testing.T) {
				var button *kvitui.Button
				var sel *kvitui.Select
				s := uitest.Open(t, uitest.Options{Look: look, InterfaceSize: size, Width: 1000, Height: 800}, func(ui *kvitui.UI) unison.Paneler {
					button = kvitui.NewButton(ui, "More")
					sel = kvitui.NewSelect(ui, "Review", kvitui.Option{Value: "short", Label: "None"}, kvitui.Option{Value: "long", Label: long})
					return kvitui.Column(ui, kvitui.SizeSpace, kvitui.Left(button), kvitui.Width(ui, kvitui.Px(120), sel))
				})
				var window geom.Rect
				s.Do(func() { window = s.Window.Content().ContentRect(true) })
				inside := func(what string, r geom.Rect) {
					t.Helper()
					if r.X < window.X || r.Right() > window.Right() {
						t.Errorf("%s is from %.1f to %.1f, in a window %.0f wide", what, r.X, r.Right(), window.Width)
					}
				}
				cut := func(what string, line *accessibility.Node, drawn []text.DrawnLine) (end float32) {
					t.Helper()
					for _, d := range drawn {
						if strings.HasPrefix(d.Words, "The quarterly") && d.Where.Center().In(line.Bounds) {
							if !strings.HasSuffix(d.Words, "…") || len(d.Words) < 20 {
								t.Errorf("%s says %q", what, d.Words)
							}
							inside("the words of "+what, d.Where)
							return d.Where.Right()
						}
					}
					t.Fatalf("%s does not draw its words", what)
					return 0
				}
				sorted := func() []*accessibility.Node {
					lines := s.Nodes(role.MenuItem)
					slices.SortFunc(lines, func(a, b *accessibility.Node) int { return cmp.Compare(a.Bounds.Y, b.Bounds.Y) })
					return lines
				}
				tip := func(what, want string) {
					t.Helper()
					s.WaitFor("the tooltip of "+what, func() bool { return len(s.Nodes(role.Tooltip)) == 1 })
					n := s.Nodes(role.Tooltip)[0]
					if n.Name != want {
						t.Errorf("the tooltip of %s says %q, want %q", what, n.Name, want)
					}
					inside("the tooltip of "+what, n.Bounds)
				}

				s.Do(func() {
					s.UI.ShowMenu(button, "More", []kvitui.MenuItem{
						{Text: "Rename", Shortcut: kvitui.Keys(unison.KeyF2, 0)},
						{Text: long, Verbatim: true, Shortcut: kvitui.Keys(unison.KeyF9, 0), Explanation: why},
						{Text: long + " again", Verbatim: true, Items: []kvitui.MenuItem{{Text: long, Verbatim: true}}},
					})
				})
				s.WaitFor("the menu", func() bool { return len(s.Nodes(role.MenuItem)) == 3 })
				inside("the menu", popupBox(s, 0))
				lines := sorted()
				drawn, _ := drawnNow(s)
				end := cut("the line with a shortcut", lines[1], drawn)
				if key, ok := wordsOn(lines[1], drawn, "F9"); !ok || key.X < end {
					t.Errorf("the shortcut is at %v, drawn whole: %v, and the words end at %.1f", key, ok, end)
				} else {
					inside("the shortcut", key)
				}
				cut("the line with a submenu", lines[2], drawn)
				s.Screen.MouseMove(lines[1].Bounds.Center(), 0)
				tip("the line with a shortcut", long+"\n"+why)
				s.Screen.MouseMove(lines[0].Bounds.Center(), 0)
				time.Sleep(700 * time.Millisecond)
				s.Sync()
				if n := s.Nodes(role.Tooltip); len(n) != 0 {
					t.Errorf("a line whose words fit shows %q", n[0].Name)
				}

				// The submenu, opened by a key, which lights its first line before
				// it is drawn.
				s.Screen.KeyPress(unison.KeyEnd, 0)
				s.Screen.KeyPress(unison.KeyRight, 0)
				s.WaitFor("the submenu", func() bool { return len(s.Nodes(role.MenuItem)) == 4 })
				inside("the submenu", popupBox(s, 0))
				// Its own words are shown, and those of the line it opened from,
				// which would lie over it, only once it has closed.
				tip("the submenu's line", long)
				s.Screen.KeyPress(unison.KeyLeft, 0)
				s.WaitFor("the submenu to close", func() bool { return len(s.Nodes(role.MenuItem)) == 3 })
				tip("the line with a submenu", long+" again")
				closeList(s)
				if n := s.Nodes(role.Tooltip); len(n) != 0 {
					t.Errorf("the closed menu leaves %q shown", n[0].Name)
				}

				lines, drawn, _ = openList(s, sel)
				inside("the select's list", popupBox(s, 0))
				cut("the option", lines[1], drawn)
				s.Screen.MouseMove(lines[1].Bounds.Center(), 0)
				tip("the option", long)
			})
		}
	}
}
