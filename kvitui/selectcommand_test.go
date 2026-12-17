package kvitui_test

import (
	"cmp"
	"slices"
	"strings"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/accessibility"
	"github.com/richardwilkes/unison/enums/role"
)

// agentChoice is a select of agents with one command after them, Add agent…,
// and what has happened to it: how often the command ran and which values
// OnChoose was given.
type agentChoice struct {
	s      *uitest.Session
	sel    *kvitui.Select
	ran    int
	chosen []string
}

const addAgentExplanation = "Opens the settings at the Agents tab."

// openAgentChoice opens a window holding a select of options, the last chosen,
// with the command Add agent… after them.
func openAgentChoice(t *testing.T, form kvitui.Form, options ...kvitui.Option) *agentChoice {
	t.Helper()
	a := &agentChoice{}
	a.s = uitest.Open(t, uitest.Options{Form: form}, func(ui *kvitui.UI) unison.Paneler {
		a.sel = kvitui.NewSelect(ui, "Agent", options...)
		if len(options) > 0 {
			a.sel.Current = options[len(options)-1].Value
		}
		a.sel.Placeholder = "No agent"
		a.sel.OnChoose = func(v string) { a.chosen = append(a.chosen, v) }
		a.sel.Commands = []kvitui.MenuItem{{Text: "Add agent", Asks: true, Symbol: "plus",
			Explanation: addAgentExplanation, OnSelect: func() { a.ran++ }}}
		return kvitui.Column(ui, kvitui.SizeSpace, kvitui.Width(ui, kvitui.Px(200), a.sel))
	})
	a.s.Do(func() { a.sel.Focus() })
	a.s.Sync()
	return a
}

var twoAgents = []kvitui.Option{{Value: "claude", Label: "Claude Code"}, {Value: "copilot", Label: "Copilot"}}

// openList opens the select's list with Space and waits for its lines.
func (a *agentChoice) openList(t *testing.T, lines int) []*accessibility.Node {
	t.Helper()
	a.s.Screen.KeyPress(unison.KeySpace, 0)
	a.s.WaitFor("the select's list", func() bool { return len(a.s.Nodes(role.MenuItem)) == lines })
	nodes := a.s.Nodes(role.MenuItem)
	slices.SortFunc(nodes, func(x, y *accessibility.Node) int { return cmp.Compare(x.Bounds.Y, y.Bounds.Y) })
	return nodes
}

// shownLines are the lines of the one menu open now.
func (a *agentChoice) shownLines(t *testing.T) []kvitui.MenuItem {
	t.Helper()
	var lines []kvitui.MenuItem
	a.s.Do(func() {
		menus := a.s.Window.ShownMenus()
		if len(menus) != 1 {
			t.Fatalf("%d menus are open, not the select's list", len(menus))
		}
		lines = menus[0].Items
	})
	return lines
}

// A select's command is drawn after its options, below a separator, as a
// plain menu line with its symbol, the ellipsis of a line that asks and its
// explanation, with no radio mark, no tick and no access key; a screen reader
// hears it as a menu item with no check, apart from the options. The arrow
// keys reach it in the open list, and choosing it runs it without choosing a
// value: Current, OnChoose and the closed select's words stay as they were.
func TestASelectsCommandFollowsItsOptionsAndChoosesNothing(t *testing.T) {
	a := openAgentChoice(t, kvitui.FormWindows, twoAgents...)
	nodes := a.openList(t, 3)

	lines := a.shownLines(t)
	if len(lines) != 4 || lines[0].Text != "Claude Code" || lines[1].Text != "Copilot" || !lines[2].Separator {
		t.Fatalf("the list is %+v, not the two options, a separator and the command", lines)
	}
	if !lines[0].Radio || lines[0].Checked || !lines[1].Radio || !lines[1].Checked {
		t.Errorf("the options are %+v and %+v", lines[0], lines[1])
	}
	cmd := lines[3]
	if cmd.Text != "Add agent…" || cmd.Radio || cmd.Checked || cmd.Mixed || cmd.Symbol != "plus" || cmd.Explanation != addAgentExplanation {
		t.Errorf("the command's line is %+v", cmd)
	}

	for i, n := range nodes[:2] {
		if n.Name != twoAgents[i].Label || !n.HasCheck {
			t.Errorf("the option %q is told to a screen reader as %+v", twoAgents[i].Label, n)
		}
	}
	if n := nodes[2]; n.Name != "Add agent…" || n.Role != role.MenuItem || n.HasCheck || n.Description != addAgentExplanation {
		t.Errorf("the command is told to a screen reader as %+v", n)
	}

	// Down from no lit line goes to the first option, then the second, then
	// past the separator to the command, which Return runs.
	for range 3 {
		a.s.Screen.KeyPress(unison.KeyDown, 0)
	}
	if f := a.s.Focused(); f == nil || f.Name != "Add agent…" {
		t.Errorf("three Downs in the list lit %+v, not the command", f)
	}
	a.s.Screen.KeyPress(unison.KeyReturn, 0)
	a.s.WaitFor("the list to close", func() bool { return len(a.s.Nodes(role.MenuItem)) == 0 })
	if a.ran != 1 || a.sel.Current != "copilot" || len(a.chosen) != 0 {
		t.Errorf("choosing the command ran it %d times, left %q chosen and told OnChoose %v", a.ran, a.sel.Current, a.chosen)
	}
	if n := a.s.Node(a.sel); n == nil || n.Value != "Copilot" {
		t.Errorf("after the command the closed select is told as %+v", n)
	}

	// A screen reader's press on the line runs it the same way.
	nodes = a.openList(t, 3)
	a.s.Screen.PerformAccessibilityAction(accessibility.ActionRequest{Node: nodes[2].ID, Action: accessibility.Press})
	a.s.WaitFor("the list to close", func() bool { return len(a.s.Nodes(role.MenuItem)) == 0 })
	if a.ran != 2 || a.sel.Current != "copilot" || len(a.chosen) != 0 {
		t.Errorf("a reader's press ran the command %d times in all, left %q chosen and told OnChoose %v", a.ran, a.sel.Current, a.chosen)
	}
}

// The keys on a closed select pass over its command: Down on the last option
// stays there, and typing the command's first letter chooses nothing. In the
// open list the letter runs nothing either, since the command has no access
// key.
func TestTheKeysOnASelectNeverRunItsCommand(t *testing.T) {
	a := openAgentChoice(t, kvitui.FormWindows, twoAgents...)
	a.s.Screen.KeyPress(unison.KeyDown, 0)
	a.s.Screen.KeyPress(unison.KeyDown, 0)
	a.s.Screen.Type("a")
	a.s.Sync()
	if a.ran != 0 || a.sel.Current != "copilot" || len(a.chosen) != 0 {
		t.Errorf("Down and a typed letter on the closed select ran the command %d times, left %q chosen and told OnChoose %v",
			a.ran, a.sel.Current, a.chosen)
	}
	a.s.Screen.KeyPress(unison.KeyUp, 0)
	if a.sel.Current != "claude" {
		t.Errorf("Up on the closed select chose %q, not the option before", a.sel.Current)
	}

	a.openList(t, 3)
	if cmd := a.shownLines(t)[3]; strings.Contains(cmd.Text, "&") {
		t.Errorf("the command was given an access key: %q", cmd.Text)
	}
	a.s.Screen.Type("a")
	a.s.Sync()
	if a.ran != 0 || len(a.s.Nodes(role.MenuItem)) != 3 {
		t.Errorf("typing a in the open list ran the command %d times and left %d lines", a.ran, len(a.s.Nodes(role.MenuItem)))
	}
}

// A select with no options but a command opens to the command alone, with no
// separator before it, and the arrows on the closed select do nothing.
func TestASelectWithOnlyACommandOpensToIt(t *testing.T) {
	a := openAgentChoice(t, kvitui.FormWindows)
	a.s.Screen.KeyPress(unison.KeyDown, 0)
	a.s.Screen.KeyPress(unison.KeyUp, 0)
	if a.ran != 0 || a.sel.Current != "" || len(a.chosen) != 0 || len(a.s.Nodes(role.MenuItem)) != 0 {
		t.Errorf("the arrows on an empty select ran the command %d times, chose %q, told OnChoose %v and opened %d lines",
			a.ran, a.sel.Current, a.chosen, len(a.s.Nodes(role.MenuItem)))
	}
	if n := a.s.Node(a.sel); n == nil || n.Value != "No agent" {
		t.Errorf("the empty select is told as %+v", n)
	}
	nodes := a.openList(t, 1)
	if lines := a.shownLines(t); len(lines) != 1 || lines[0].Text != "Add agent…" {
		t.Errorf("the empty select's list is %+v", lines)
	}
	a.s.Screen.PerformAccessibilityAction(accessibility.ActionRequest{Node: nodes[0].ID, Action: accessibility.Press})
	a.s.WaitFor("the list to close", func() bool { return len(a.s.Nodes(role.MenuItem)) == 0 })
	if a.ran != 1 || a.sel.Current != "" || len(a.chosen) != 0 {
		t.Errorf("the command in an empty select ran %d times, chose %q and told OnChoose %v", a.ran, a.sel.Current, a.chosen)
	}
}

// On the macOS form the command's words are in title case, as any menu
// line's, while the options keep their own words.
func TestASelectsCommandIsInTitleCaseOnTheMacOSForm(t *testing.T) {
	a := openAgentChoice(t, kvitui.FormMac, twoAgents...)
	a.openList(t, 3)
	lines := a.shownLines(t)
	if len(lines) != 4 || lines[0].Text != "Claude Code" || lines[1].Text != "Copilot" || !lines[2].Separator || lines[3].Text != "Add Agent…" {
		t.Errorf("the list on the macOS form is %+v", lines)
	}
}

// A select with no commands opens the list it always has: its options alone,
// with no separator.
func TestASelectWithoutCommandsListsOnlyItsOptions(t *testing.T) {
	var sel *kvitui.Select
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		sel = kvitui.NewSelect(ui, "Agent", twoAgents...)
		return kvitui.Column(ui, kvitui.SizeSpace, kvitui.Width(ui, kvitui.Px(200), sel))
	})
	s.Do(func() { sel.Focus() })
	s.Screen.KeyPress(unison.KeySpace, 0)
	s.WaitFor("the select's list", func() bool { return len(s.Nodes(role.MenuItem)) == 2 })
	s.Do(func() {
		menus := s.Window.ShownMenus()
		if len(menus) != 1 || len(menus[0].Items) != 2 || menus[0].Items[0].Separator || menus[0].Items[1].Separator {
			t.Errorf("a select without commands opened %+v", menus)
		}
	})
}
