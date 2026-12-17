package kvitui_test

import (
	"slices"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/palette"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/accessibility"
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
