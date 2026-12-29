package kvitui_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/icons"
	"github.com/kvit-s/kvit-ui/kvitui/palette"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/accessibility"
	"github.com/richardwilkes/unison/enums/role"
)

const (
	terminalReason      = "A Push of Notes into main is running"
	terminalExplanation = "Opens a terminal in the project’s folder."
)

// terminalHeading is a Terminal heading that opens and closes, whose action,
// Open terminal, is drawn as a symbol or as words and cannot be taken.
func terminalHeading(ui *kvitui.UI, symbolic bool) *kvitui.SectionHeading {
	h := kvitui.NewSectionHeading(ui, "Terminal")
	h.Collapsible = true
	h.Action, h.ActionExplanation = "Open terminal", terminalExplanation
	if symbolic {
		h.ActionSymbol = "terminal"
	}
	h.ActionUnavailableReason = terminalReason
	return h
}

// headingAction is the control a heading shows for its action: the link or
// the symbol button, whichever is not hidden.
func headingAction(s *uitest.Session, h *kvitui.SectionHeading) (action *unison.Panel) {
	s.Do(func() {
		for _, c := range h.Children() {
			switch c.Self.(type) {
			case *kvitui.Link, *kvitui.IconButton:
				if !c.Hidden {
					action = c
				}
			}
		}
	})
	return action
}

// Keep the bar at 250 actual pixels as the interface size changes. The
// written count fits at 12 px and must disappear in full at 24 px.
func TestSectionHeadingControlsLeaveRoomForCountParts(t *testing.T) {
	const words = "28 · +2345 −1789"
	down, _ := icons.Glyph("chevron-down")
	var h *kvitui.SectionHeading
	var dot *kvitui.Dot
	var view *kvitui.IconButton
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		h = kvitui.NewSectionHeading(ui, "Changes")
		h.Collapsible, h.ActionSymbol = true, "diff"
		h.CountParts = []kvitui.CountPart{
			{Text: "28 · "}, {Text: "+2345", Ink: kvitui.InkAddedText}, {Text: " −1789", Ink: kvitui.InkRemovedText},
		}
		dot = kvitui.NewDot(ui)
		dot.Label = "Running"
		view = kvitui.NewIconButton(ui, "folder", "Group by folder")
		view.Dense, view.Size = true, kvitui.Px(20)
		h.SetControls(dot, view)
		return kvitui.Width(ui, func(*tokens.Interface) int { return 250 }, h)
	})
	for _, action := range []string{"", "Open diff"} {
		s.Do(func() { h.Action = action })
		for _, size := range leadSizes {
			s.SetInterfaceSize(size)
			lines := drawn(s)
			mark, count := lines[string(down)], lines[words]
			first, last := rootRect(dot), rootRect(view)
			right := rootRect(h).Right() - float32(s.UI.Interface.Space())
			if action != "" {
				a := rootRect(headingAction(s, h))
				if last.Right() >= a.X || a.Right() != right {
					t.Fatalf("%d px: view button %v and action %v, right edge %v", size, last, a, right)
				}
			} else if last.Right() != right {
				t.Fatalf("%d px: view button ends at %v, want %v", size, last.Right(), right)
			}
			if first.Empty() || last.Empty() || first.Right() >= last.X || mark.Empty() || mark.Right() >= first.X {
				t.Fatalf("%d px: expected chevron, status mark and button in order, got %v, %v, %v", size, mark, first, last)
			}
			if n := s.Node(h); n == nil || n.Description != "Expanded, "+words {
				t.Fatalf("%d px: screen reader got %+v", size, n)
			}
			if size != tokens.MaxInterfaceSize {
				if count.Empty() || count.X <= mark.Right() || count.Right() >= first.X {
					t.Fatalf("%d px: count must fit between chevron and status mark at %v, drew %v", size, first, lines)
				}
				continue
			}
			for line := range lines {
				if strings.ContainsAny(line, "0123456789") {
					t.Fatalf("%d px: part of the count was drawn: %q", size, line)
				}
			}
			s.Do(func() {
				if got := h.TooltipWords(); got != "Changes, "+words {
					t.Errorf("%d px: missing count on hover: %q", size, got)
				}
			})
		}
	}
	// At the same width and size the extra button alone makes the count
	// give way. The kind still has to stop before the first control.
	s.SetInterfaceSize(tokens.DefaultInterfaceSize)
	s.Do(func() {
		h.Kind = "files in the selected folder"
		h.SetControls(dot, view, kvitui.NewButton(s.UI, "Review"))
	})
	s.Sync()
	lines := drawn(s)
	var kind geom.Rect
	for line, box := range lines {
		if strings.HasPrefix(line, "f") && strings.HasSuffix(line, "…") {
			kind = box
		}
	}
	if !lines[words].Empty() || kind.Empty() || kind.X <= lines[string(down)].Right() || kind.Right() >= rootRect(dot).X {
		t.Fatalf("expected the shortened kind before the status mark at %v, drew %v", rootRect(dot), lines)
	}
	s.Do(func() {
		if got := h.TooltipWords(); got != "Changes, "+words {
			t.Errorf("after adding a button the tooltip says %q", got)
		}
	})
}

func TestSectionHeadingCountEndsBeforeItsControls(t *testing.T) {
	const name = "Correspondence about the spring exhibition"
	var h *kvitui.SectionHeading
	var button *kvitui.IconButton
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		h = kvitui.NewSectionHeading(ui, name)
		h.Collapsible, h.Count = true, 81
		button = kvitui.NewIconButton(ui, "folder", "Group by folder")
		return kvitui.Width(ui, kvitui.Px(184), h)
	})
	down, _ := icons.Glyph("chevron-down")
	for _, size := range leadSizes {
		s.SetInterfaceSize(size)
		before := drawn(s)
		s.Do(func() { h.SetControls(button) })
		s.Sync()
		lines := drawn(s)
		var label geom.Rect
		for line, box := range lines {
			if strings.HasSuffix(line, "…") && strings.HasPrefix(name, strings.TrimSuffix(line, "…")) {
				label = box
			}
		}
		mark, count := lines[string(down)], lines["81"]
		if label.Empty() || mark.Size != before[string(down)].Size || label.Right() >= mark.X || mark.Right() >= count.X {
			t.Fatalf("%d px: expected shortened name, whole chevron and count in order, got %v", size, lines)
		}
		if want := rootRect(button).X - float32(s.UI.Interface.StackGap()); count.Right() != want {
			t.Errorf("%d px: count ends at %v, want %v", size, count.Right(), want)
		}
		s.Do(func() {
			button.Hidden = true
			h.MarkForLayoutAndRedraw()
		})
		s.Sync()
		if got := drawn(s); got["81"] != before["81"] || got[string(down)] != before[string(down)] {
			t.Errorf("%d px: hiding the button left a gap, got %v, before %v", size, got, before)
		}
		s.Do(func() {
			h.SetControls()
			button.Hidden = false
		})
		s.Sync()
		if button.Parent() != nil || drawn(s)["81"] != before["81"] {
			t.Errorf("%d px: removing the button did not restore the bar", size)
		}
	}
}

func TestSectionHeadingControlsTakeTheirOwnPressesInOrder(t *testing.T) {
	var h *kvitui.SectionHeading
	var view *kvitui.IconButton
	var send *kvitui.Link
	var dot *kvitui.Dot
	var pressed []string
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		h = kvitui.NewSectionHeading(ui, "Orders")
		h.Collapsible, h.Action = true, "Archive"
		h.OnToggle = func(bool) { pressed = append(pressed, h.Text) }
		h.OnAction = func() { pressed = append(pressed, h.Action) }
		dot = kvitui.NewDot(ui)
		dot.Label = "Running"
		view = kvitui.NewIconButton(ui, "list", "Show list")
		view.OnClick = func() { pressed = append(pressed, view.Label) }
		send = kvitui.NewLink(ui, "Ship")
		send.OnActivate = func() { pressed = append(pressed, send.Text) }
		h.SetControls(dot, view, send)
		h.SetLead(kvitui.NewIcon(ui, "folder"))
		return kvitui.Width(ui, kvitui.Px(250), h)
	})
	if rootRect(view).Right() >= rootRect(send).X || rootRect(send).Right() >= rootRect(headingAction(s, h)).X {
		t.Fatal("the controls are out of order")
	}
	s.Do(func() { h.Focus() })
	for _, want := range []string{"Show list", "Ship", "Archive"} {
		s.Screen.KeyPress(unison.KeyTab, 0)
		if n := s.Focused(); n == nil || n.Name != want {
			t.Fatalf("Tab reached %+v, want %s", n, want)
		}
		s.Screen.KeyPress(unison.KeySpace, 0)
	}
	s.Screen.Click(s.Screen.PanelCenter(view))
	s.Screen.PerformAccessibilityAction(accessibility.ActionRequest{Node: s.Node(send).ID, Action: accessibility.Press})
	s.Do(func() { view.SetEnabled(false) })
	s.Screen.Click(s.Screen.PanelCenter(dot))
	s.Screen.Click(s.Screen.PanelCenter(view))
	s.Screen.Drag(s.Screen.PanelCenter(view), s.Screen.PanelCenter(h), 4)
	s.Screen.Click(s.Screen.PanelCenter(h.Lead()))
	if !slices.Equal(pressed, []string{"Show list", "Ship", "Archive", "Show list", "Ship", "Orders"}) {
		t.Errorf("presses ran %v", pressed)
	}
	// A fixed heading without an action still exposes the app's controls.
	s.Do(func() {
		h.Collapsible, h.Action = false, ""
		h.SetControls(send)
	})
	s.Sync()
	if n := s.Node(h); n == nil || n.Role != role.Group || s.Node(send) == nil || s.Node(view) != nil {
		t.Errorf("after replacing controls on a fixed heading: %+v", n)
	}
	s.CheckNamed()
}

// An action that cannot be taken now is disabled, does nothing when pressed
// by the pointer, a key or a screen reader, and says why on hover and to a
// screen reader, while the heading still opens and closes. Clearing the
// reason gives the action back, with its explanation.
func TestASectionHeadingsActionCanBeUnavailable(t *testing.T) {
	for _, form := range []struct {
		name     string
		symbolic bool
		// tip is what the hover says while the action cannot be taken,
		// and again once it can.
		tip, tipAgain string
	}{
		{"symbol", true, "Open terminal\n" + terminalReason, "Open terminal\n" + terminalExplanation},
		// The words are on screen already, and a tooltip does not repeat
		// them (WRD-13).
		{"words", false, terminalReason, terminalExplanation},
	} {
		t.Run(form.name, func(t *testing.T) {
			var h *kvitui.SectionHeading
			var toggles []bool
			actions := 0
			s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
				h = terminalHeading(ui, form.symbolic)
				h.OnToggle = func(open bool) { toggles = append(toggles, open) }
				h.OnAction = func() { actions++ }
				return kvitui.FullWidth(h)
			})
			screen := s.Screen
			action := headingAction(s, h)
			if action == nil {
				t.Fatal("the heading shows no action")
			}
			node := func() *accessibility.Node { return screen.AccessibilityNodeFor(action) }
			away := geom.NewPoint(1400, 900)
			bar := screen.PanelPoint(h, geom.NewPoint(4, 4))

			// 1. Disabled, and nothing presses it.
			screen.Do(func() {
				if action.Enabled() || action.Focusable() {
					t.Errorf("the action is enabled %v and takes the focus %v", action.Enabled(), action.Focusable())
				}
			})
			if n := node(); n == nil || !n.Disabled || n.Name != "Open terminal" || n.Description != terminalReason || n.Actions.Has(accessibility.Press) {
				t.Fatalf("the unavailable action's node: %+v", n)
			}
			screen.Click(screen.PanelCenter(action))
			screen.DoubleClick(screen.PanelCenter(action))
			// A press that starts on the action and is released on the bar is
			// still nobody's press.
			screen.Drag(screen.PanelCenter(action), bar, 4)
			screen.PerformAccessibilityAction(accessibility.ActionRequest{Node: node().ID, Action: accessibility.Press})
			if actions != 0 || len(toggles) != 0 {
				t.Fatalf("presses on the unavailable action ran it %d times and toggled the group %v", actions, toggles)
			}

			// 2. The hover says why.
			screen.MouseMove(screen.PanelCenter(action), 0)
			waitFor(t, screen, "the tooltip", func() bool { return len(s.Window.Popups()) == 1 })
			if got := tipWords(screen, s.Window); !slices.Equal(got, []string{form.tip}) {
				t.Errorf("the unavailable action's tooltip says %q", got)
			}
			screen.MouseMove(away, 0)

			// 4. The heading opens and closes, by the pointer and by its keys.
			screen.Click(bar)
			screen.Do(func() { h.Focus() })
			screen.KeyPress(unison.KeySpace, 0)
			if !slices.Equal(toggles, []bool{false, true}) || actions != 0 {
				t.Fatalf("the heading toggled %v and the action ran %d times", toggles, actions)
			}

			// 3. Cleared, the action can be taken again, with its
			// explanation. A redraw is enough for the change to show.
			screen.Do(func() {
				h.ActionUnavailableReason = ""
				h.MarkForRedraw()
			})
			screen.Sync()
			if n := node(); n == nil || n.Disabled || n.Description != terminalExplanation || !n.Actions.Has(accessibility.Press) {
				t.Fatalf("the available action's node: %+v", n)
			}
			screen.MouseMove(screen.PanelCenter(action), 0)
			waitFor(t, screen, "the tooltip", func() bool { return len(s.Window.Popups()) == 1 })
			if got := tipWords(screen, s.Window); !slices.Equal(got, []string{form.tipAgain}) {
				t.Errorf("the available action's tooltip says %q", got)
			}
			screen.MouseMove(away, 0)
			screen.Click(screen.PanelCenter(action))
			if actions != 1 || len(toggles) != 2 {
				t.Fatalf("a click on the available action ran it %d times and toggled the group %v", actions, toggles)
			}

			// Taken away while it holds the keyboard, its keys do nothing,
			// and the heading's keys stay the heading's.
			screen.Do(func() { action.Self.(interface{ Focus() }).Focus() })
			screen.Do(func() {
				h.ActionUnavailableReason = terminalReason
				h.MarkForLayoutAndRedraw()
			})
			screen.Sync()
			for _, key := range []unison.KeyCode{unison.KeyReturn, unison.KeyNumPadEnter, unison.KeySpace} {
				screen.KeyPress(key, 0)
			}
			if actions != 1 || len(toggles) != 2 {
				t.Errorf("keys on the action taken away ran it %d times and toggled the group %v", actions, toggles)
			}
			s.CheckLabels()
		})
	}
}

// An action that cannot be taken is drawn in the disabled ink, the symbol and
// the words alike, in every theme, with no pixel in the ink it has when it
// can be taken; once it can, it is drawn in that ink again. (The edges of a
// stroke in that ink blend towards the ground through the disabled ink, so
// only its presence is checked then.) The largest interface size is the one
// whose strokes are thick enough to reach their ink.
func TestAnUnavailableHeadingActionIsDrawnDisabled(t *testing.T) {
	for _, theme := range tokens.BuiltInThemes() {
		t.Run(theme, func(t *testing.T) {
			var symbol, words *kvitui.SectionHeading
			s := uitest.Open(t, uitest.Options{Theme: theme, InterfaceSize: tokens.MaxInterfaceSize}, func(ui *kvitui.UI) unison.Paneler {
				symbol, words = terminalHeading(ui, true), terminalHeading(ui, false)
				return kvitui.Column(ui, kvitui.SizeSpace, kvitui.FullWidth(symbol), kvitui.FullWidth(words))
			})
			k := tokens.TokensFor(theme)
			forms := []struct {
				name string
				h    *kvitui.SectionHeading
				ink  palette.Color // the ink of the action that can be taken
			}{{"symbol", symbol, k.TextSecondary}, {"words", words, k.Link}}
			drawn := func(h *kvitui.SectionHeading, ink palette.Color) bool {
				_, _, found := inkSpan(s.Capture(), rootRect(headingAction(s, h)), ink)
				return found
			}
			for _, f := range forms {
				if !drawn(f.h, k.TextDisabled) || drawn(f.h, f.ink) {
					t.Errorf("the unavailable action as %s: drawn in the disabled ink %v, in its own ink %v",
						f.name, drawn(f.h, k.TextDisabled), drawn(f.h, f.ink))
				}
			}
			s.Do(func() {
				for _, f := range forms {
					f.h.ActionUnavailableReason = ""
					f.h.MarkForLayoutAndRedraw()
				}
			})
			s.Screen.Sync()
			for _, f := range forms {
				if !drawn(f.h, f.ink) {
					t.Errorf("the action as %s, available again, is not drawn in its own ink", f.name)
				}
			}
		})
	}
}
