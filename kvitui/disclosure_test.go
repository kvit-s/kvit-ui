package kvitui_test

import (
	"strings"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/icons"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/accessibility"
)

func TestDisclosureRowsAlignWithTheirHeading(t *testing.T) {
	var d *kvitui.Disclosure
	var row *kvitui.ListRow
	var lead *kvitui.Icon
	var trigger *unison.Panel
	presses := 0
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		row = kvitui.NewListRow(ui)
		row.Title, row.Trailing = kvitui.NewLabel(ui, "Orders"), kvitui.NewLabel(ui, "12")
		row.Label, row.Interactive, row.NoOpensMark = "Orders", true, true
		row.OnActivate = func() { presses++ }
		d = kvitui.NewDisclosure(ui, "&Accounts", row)
		d.Count = 128
		lead = kvitui.NewIcon(ui, "inbox")
		lead.Label = "Decoration"
		d.SetLead(lead)
		trigger = d.Children()[0]
		return kvitui.Width(ui, kvitui.SizeSidebarWidth, d)
	})
	right, _ := icons.Glyph("chevron-right")
	down, _ := icons.Glyph("chevron-down")
	for _, size := range leadSizes {
		s.SetInterfaceSize(size)
		closed := drawn(s)
		if n := s.Node(trigger); n == nil || n.Name != "Accounts" || n.Expanded || n.Description != "Collapsed, 128" {
			t.Fatalf("%d px: closed heading %+v", size, n)
		}
		if s.Named("Decoration") != nil || s.Node(row) != nil || rootRect(d).Height != rootRect(trigger).Height {
			t.Fatalf("%d px: a closed section still shows its picture's name or content", size)
		}
		s.Screen.Click(s.Screen.PanelCenter(lead))
		s.Sync()
		open := drawn(s)
		if n := s.Node(trigger); n == nil || !n.Expanded || n.Description != "Expanded, 128" {
			t.Fatalf("%d px: pressing the icon left the heading %+v", size, n)
		}
		name, mark, count := open["Accounts"], open[string(down)], open["128"]
		if name.Empty() || mark.Empty() || count.Empty() || rootRect(lead).Right() >= name.X ||
			name.Right() >= mark.X || mark.Right() >= count.X {
			t.Fatalf("%d px: expected icon, name, chevron, count in order, got %v", size, open)
		}
		if closed["Accounts"] != name || closed["128"] != count || closed[string(right)].Center() != mark.Center() {
			t.Errorf("%d px: the heading moved on opening, closed %v, open %v", size, closed, open)
		}
		if open["Orders"].X <= rootRect(lead).X || open["12"].Right() != count.Right() {
			t.Errorf("%d px: expected an indented row and aligned counts, got %v", size, open)
		}
		s.Screen.Click(s.Screen.PanelCenter(row))
		s.Sync()
		if presses != 1 || !d.Expanded() {
			t.Fatalf("%d px: pressing the child ran it %d times, open %v", size, presses, d.Expanded())
		}
		presses = 0
		s.Do(func() { row.Focus() })
		s.Screen.PerformAccessibilityAction(accessibility.ActionRequest{Node: s.Node(trigger).ID, Action: accessibility.Press})
		s.Sync()
		if n := s.Focused(); n == nil || n.Name != "Accounts" || n.Expanded {
			t.Fatalf("%d px: after closing with focus inside, focus is on %+v", size, n)
		}
	}
	s.CheckNamed()
}

// Press the actual glyph bounds recorded by the renderer, including
// when the last visible character of the name is an ellipsis.
func TestLongNamesStopBeforeTheDisclosureChevron(t *testing.T) {
	const name = "Correspondence about the spring exhibition and the autumn exhibition"
	for _, kind := range []string{"panel", "heading", "sidebar"} {
		t.Run(kind, func(t *testing.T) {
			var target *unison.Panel
			var tip interface{ TooltipWords() string }
			toggles, actions := 0, 0
			toggle := func(bool) { toggles++ }
			act := func() { actions++ }
			s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
				var p unison.Paneler
				switch kind {
				case "panel":
					d := kvitui.NewDisclosure(ui, name, kvitui.NewLabel(ui, "Letters"))
					d.Count, d.OnToggle = 27, toggle
					d.SetLead(kvitui.NewIcon(ui, "folder"))
					p, target = d, d.Children()[0]
				case "heading":
					h := kvitui.NewSectionHeading(ui, name)
					h.Count, h.Collapsible, h.Expanded, h.OnToggle = 27, true, false, toggle
					h.Action, h.OnAction = "Move all", act
					h.SetLead(kvitui.NewIcon(ui, "folder"))
					p, target = h, h.AsPanel()
				case "sidebar":
					it := kvitui.NewSidebarItem(ui, name, "folder")
					it.Count, it.Selected, it.OnToggle, it.OnClick = 27, true, toggle, act
					it.Add(kvitui.NewSidebarItem(ui, "Letters", "folder"))
					p, target = kvitui.NewSidebar(ui, it), it.AsPanel()
				}
				tip = target.Self.(interface{ TooltipWords() string })
				return kvitui.Width(ui, kvitui.Px(176), p)
			})
			for _, size := range leadSizes {
				s.SetInterfaceSize(size)
				for i, symbol := range []string{"chevron-right", "chevron-down"} {
					lines := drawn(s)
					var label geom.Rect
					for words, at := range lines {
						if strings.HasSuffix(words, "…") && strings.HasPrefix(name, strings.TrimSuffix(words, "…")) {
							label = at
						}
					}
					g, _ := icons.Glyph(symbol)
					mark, count := lines[string(g)], lines["27"]
					if label.Empty() || mark.Empty() || count.Empty() || label.Right() >= mark.X || mark.Right() >= count.X {
						t.Fatalf("%d px: the shortened name, %s and count must fit separately, got %v", size, symbol, lines)
					}
					if kind == "heading" && count.Right() >= lines["Move all"].X {
						t.Fatalf("%d px: count overlaps the action, got %v", size, lines)
					}
					s.Do(func() {
						if got := tip.TooltipWords(); got != name {
							t.Errorf("%d px: the full name on hover is %q", size, got)
						}
					})
					s.Screen.Click(s.Screen.PanelPoint(target, mark.Center().Sub(rootRect(target).Point)))
					s.Sync()
					if toggles != i+1 || actions != 0 {
						t.Fatalf("%d px: pressing %s toggled %d times and ran %d actions", size, symbol, toggles, actions)
					}
				}
				toggles = 0
			}
		})
	}
}

func TestNarrowSidebarKeepsTheChevronClearOfTheCount(t *testing.T) {
	var folder *kvitui.SidebarItem
	var width = 100
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		folder = kvitui.NewSidebarItem(ui, "Letters", "folder")
		folder.Count, folder.CountMax, folder.Counted = 123456, 999999, "message"
		folder.Add(kvitui.NewSidebarItem(ui, "Orders", "folder"))
		return kvitui.Width(ui, func(m *tokens.Interface) int { return m.Px(width) }, kvitui.NewSidebar(ui, folder))
	})
	for _, look := range []kvitui.Look{kvitui.LookKvit, kvitui.LookWindows, kvitui.LookMac} {
		s.SetLook(look)
		for _, w := range []int{100, 232} {
			s.Do(func() {
				width = w
				s.Window.Content().MarkForLayoutRecursively()
				s.Window.MarkForRedraw()
			})
			s.Sync()
			lines := drawn(s)
			_, shown := lines["123456"]
			if shown != (w == 232) {
				t.Errorf("%s at %d: count visible %t, drew %v", look, w, shown, lines)
			}
			s.Do(func() {
				if !shown && folder.TooltipWords() != folder.Name() {
					t.Errorf("%s at %d: missing count on hover: %q", look, w, folder.TooltipWords())
				}
			})
			symbol := "chevron-right"
			if look == kvitui.LookWindows {
				symbol = "chevron-down"
			}
			g, _ := icons.Glyph(symbol)
			mark := lines[string(g)]
			if mark.Empty() || !mark.Intersect(lines["123456"]).Empty() {
				t.Errorf("%s at %d: expected a separate chevron, got %v", look, w, lines)
			}
		}
	}
}

func TestDisclosureAddChildGrowsTheOpenSection(t *testing.T) {
	var section *kvitui.Disclosure
	var first, second *kvitui.ListRow
	var below *kvitui.Label
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		section = kvitui.NewDisclosure(ui, "Finished")
		first = kvitui.NewListRow(ui, kvitui.NewLabel(ui, "Draw the map"))
		second = kvitui.NewListRow(ui, kvitui.NewLabel(ui, "Print the map"))
		below = kvitui.NewLabel(ui, "Next week")
		return kvitui.Stack(ui, kvitui.Px(0), section, below)
	})
	s.Do(func() { section.AddChild(first) })
	s.Sync()
	if s.Node(first) != nil || !drawn(s)["Draw the map"].Empty() {
		t.Fatal("the closed section exposed its new row")
	}
	s.Do(func() { section.SetExpanded(true) })
	s.Sync()
	before := rootRect(below).Y
	if drawn(s)["Draw the map"].Empty() {
		t.Fatal("opening the section didn't show the first row")
	}
	s.Do(func() { section.AddChild(second) })
	s.Sync()
	lines := drawn(s)
	a, b := rootRect(first), rootRect(second)
	if a.Empty() || b.Empty() || a.Bottom() != b.Y || a.X != b.X || a.Width != b.Width ||
		lines["Draw the map"].X != a.X || lines["Print the map"].X != b.X ||
		rootRect(below).Y != before+b.Height {
		t.Fatalf("expected two aligned rows and space below, got %v, %v and %v", a, b, lines)
	}
	s.Do(func() { section.SetExpanded(false) })
	s.Sync()
	if s.Node(second) != nil || !drawn(s)["Print the map"].Empty() {
		t.Fatal("closing the section left the second row visible")
	}
}

func TestSidebarItemNoBadgeKeepsTheSpokenCount(t *testing.T) {
	var it *kvitui.SidebarItem
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		it = kvitui.NewSidebarItem(ui, "Inbox", "envelope")
		it.Count, it.Counted, it.CountInRail = 12, "message", true
		return kvitui.Width(ui, kvitui.SizeSidebarWidth, it)
	})
	for _, look := range []kvitui.Look{kvitui.LookKvit, kvitui.LookWindows, kvitui.LookMac} {
		s.SetLook(look)
		for _, rail := range []bool{false, true} {
			for _, hide := range []bool{true, false} {
				s.Do(func() {
					it.Collapsed, it.NoBadge = rail, hide
					kvitui.Relayout(it, true)
				})
				s.Sync()
				lines := drawn(s)
				if n := s.Node(it); n == nil || n.Name != "Inbox, 12 messages" ||
					lines["12"].Empty() != hide || (hide && s.Named("12 messages") != nil) {
					t.Errorf("%s, rail %t, NoBadge %t: item %+v, drew %v", look, rail, hide, n, lines)
				}
			}
		}
	}
}

func TestDisclosureSetContentKeepsStateAndFocus(t *testing.T) {
	var d *kvitui.Disclosure
	var draft, proof, revised *kvitui.ListRow
	var below *kvitui.Label
	toggles := 0
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		item := func(key, title string) *kvitui.ListRow {
			r := kvitui.NewListRow(ui)
			r.RefKey, r.Label, r.Title = key, title, kvitui.NewLabel(ui, title)
			r.Interactive, r.NoOpensMark = true, true
			return r
		}
		draft, proof = item("draft", "Draft"), item("proof", "Proof")
		revised = item("proof", "Revised proof")
		d = kvitui.NewDisclosure(ui, "Prints", draft, proof)
		d.SetExpanded(true)
		d.Count, d.OnToggle = 17, func(bool) { toggles++ }
		below = kvitui.NewLabel(ui, "Next week")
		return kvitui.Stack(ui, kvitui.Px(0), d, below)
	})
	s.Do(func() { proof.Focus() })
	s.Sync()
	before := rootRect(below).Y
	first := rootRect(draft)
	s.Do(func() { d.SetContent(revised, draft) })
	s.Sync()
	if n := s.Focused(); n == nil || n.Name != "Revised proof" || rootRect(revised) != first {
		t.Fatalf("focus didn't follow the replacement row's key to the first position: %+v", n)
	}
	s.Do(func() { d.SetContent(revised) })
	s.Sync()
	lines := drawn(s)
	if !d.Expanded() || toggles != 0 || d.Count != 17 || rootRect(revised) != first ||
		!lines["Draft"].Empty() || !lines["Proof"].Empty() || lines["Revised proof"].X != first.X ||
		rootRect(below).Y != before-first.Height || s.Node(proof) != nil {
		t.Fatalf("expected only the replacement row under the open heading, got %v", lines)
	}
	if n := s.Focused(); n == nil || n.Name != "Revised proof" {
		t.Fatalf("removing another row disturbed focus: %+v", n)
	}
	s.Do(func() { d.SetContent() })
	s.Sync()
	if n := s.Focused(); n == nil || n.Name != "Prints" || !n.Expanded || toggles != 0 ||
		rootRect(below).Y != rootRect(d.Children()[0]).Bottom() || s.Node(revised) != nil {
		t.Fatalf("clearing should leave just the open heading with focus, got %+v and %v", n, drawn(s))
	}
	s.Do(func() {
		d.SetExpanded(false)
		d.SetContent(proof, draft)
	})
	s.Sync()
	if d.Expanded() || toggles != 1 || s.Node(proof) != nil || s.Node(draft) != nil {
		t.Fatal("replacing content opened a closed section or exposed its rows")
	}
	s.Do(func() { d.SetExpanded(true) })
	s.Sync()
	if rootRect(proof) != first || rootRect(draft).Y != first.Bottom() || rootRect(below).Y != before || toggles != 2 {
		t.Fatalf("reopening didn't restore the two rows in the new order: %v", drawn(s))
	}
	s.CheckNamed()
}

func TestScrollingSidebarKeepsCountsAndChevronsClearOfTheBar(t *testing.T) {
	var side *kvitui.Sidebar
	var archive, folder *kvitui.SidebarItem
	s := uitest.Open(t, uitest.Options{Look: kvitui.LookKvit}, func(ui *kvitui.UI) unison.Paneler {
		folder = kvitui.NewSidebarItem(ui, "Correspondence about the spring exhibition and the autumn exhibition", "folder")
		folder.Add(kvitui.NewSidebarItem(ui, "Letters", "folder"))
		archive = kvitui.NewSidebarItem(ui, "Archive", "archive")
		archive.Count, archive.Selected = 27, true
		archive.Add(kvitui.NewSidebarItem(ui, "Orders", "folder"))
		side = kvitui.NewSidebar(ui, folder, archive)
		return kvitui.Sized(ui, kvitui.SizeSidebarWidth, func(m *tokens.Interface) int { return 2 * m.RowHeightSlim() }, side)
	})
	g, _ := icons.Glyph("chevron-right")
	bar, badge := side.Children()[0], archive.Children()[0]
	for size := tokens.MinInterfaceSize; size <= tokens.MaxInterfaceSize; size++ {
		s.SetInterfaceSize(size)
		if !bar.Hidden || rootRect(badge).Right() != rootRect(side).Right()-float32(s.UI.Interface.Space()) {
			t.Fatalf("%d px: the two closed folders should fit at full width", size)
		}
		// Opening Archive adds a third row. Only the long name still
		// has a right-pointing chevron.
		s.Do(func() { archive.SetExpanded(true) })
		lines := drawn(s)
		if bar.Hidden || badge.Hidden || lines["27"].Empty() {
			t.Fatalf("%d px: expected a scroll bar and a count", size)
		}
		edge := rootRect(bar).X
		if right := rootRect(badge).Right(); right >= edge {
			t.Errorf("%d px: count ends at %.1f, bar starts at %.1f", size, right, edge)
		}
		mark := lines[string(g)]
		if mark.Empty() || mark.Right() >= edge || rootRect(folder).Right() > edge || !lines[folder.Text].Empty() {
			t.Fatalf("%d px: expected a shortened name and chevron before the bar at %.1f, got %v", size, edge, lines)
		}
		s.Screen.Click(s.Screen.PanelPoint(folder, mark.Center().Sub(rootRect(folder).Point)))
		s.Sync()
		if !folder.Expanded || side.Position() != 0 {
			t.Fatalf("%d px: pressing the chevron left the folder open %v, scrolled to %.1f", size, folder.Expanded, side.Position())
		}
		s.Do(func() {
			folder.SetExpanded(false)
			archive.SetExpanded(false)
		})
	}
}
