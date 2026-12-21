package kvitui_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/mod"
)

// tipWords are the words of the tooltips shown in a window.
func tipWords(screen *unison.HeadlessScreen, w *kvitui.Window) (words []string) {
	screen.Do(func() {
		for _, p := range w.Popups() {
			words = append(words, p.Panel.AsPanel().Accessibility.Name)
		}
	})
	return words
}

// settle lets a pause pass and everything waiting on it run.
func settle(screen *unison.HeadlessScreen, d time.Duration) {
	time.Sleep(d)
	screen.Sync()
}

func TestATooltipOnAnyPanelFollowsThePointer(t *testing.T) {
	var owner, silent *unison.Panel
	var tip, none *kvitui.Tooltip
	entered, left := 0, 0
	words := "Three files changed"
	screen, _, w := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		owner, silent = box(120, 30), box(120, 30)
		owner.MouseEnterCallback = func(geom.Point, mod.Modifiers) bool { entered++; return false }
		owner.MouseExitCallback = func() bool { left++; return false }
		tip = kvitui.AddTooltip(ui, owner, func() string { return words })
		none = kvitui.AddTooltip(ui, silent, func() string { return "" })
		return []unison.Paneler{kvitui.Left(owner), kvitui.Left(silent)}
	})
	shown := func(tip *kvitui.Tooltip) (s bool) {
		screen.Do(func() { s = tip.Shown() })
		return s
	}
	away := geom.NewPoint(900, 700)
	screen.MouseMove(screen.PanelCenter(owner), 0)
	if shown(tip) || entered != 1 {
		t.Fatalf("as the pointer arrived the tooltip is shown %v and the panel's own callback ran %d times", shown(tip), entered)
	}
	settle(screen, 300*time.Millisecond)
	if shown(tip) {
		t.Error("the tooltip showed before half a second")
	}
	waitFor(t, screen, "the tooltip", func() bool { return tip.Shown() })
	if got := tipWords(screen, w); len(got) != 1 || got[0] != words || tip.Words() != words {
		t.Errorf("the tooltip says %v and answers %q", got, tip.Words())
	}
	screen.MouseMove(away, 0)
	if shown(tip) || len(tipWords(screen, w)) != 0 || left != 1 {
		t.Errorf("after the pointer left the tooltip is shown %v and the panel's own callback ran %d times", shown(tip), left)
	}
	// A pointer that leaves within the half second shows nothing.
	screen.MouseMove(screen.PanelCenter(owner), 0)
	settle(screen, 200*time.Millisecond)
	screen.MouseMove(away, 0)
	settle(screen, 600*time.Millisecond)
	if shown(tip) {
		t.Error("a pointer that left before half a second showed the tooltip")
	}
	// Empty words show nothing.
	screen.MouseMove(screen.PanelCenter(silent), 0)
	settle(screen, 700*time.Millisecond)
	if shown(none) || len(tipWords(screen, w)) != 0 {
		t.Error("a tooltip with no words showed")
	}
	// Hide takes it away until the pointer comes back.
	screen.MouseMove(screen.PanelCenter(owner), 0)
	waitFor(t, screen, "the tooltip again", func() bool { return tip.Shown() })
	screen.Do(func() { tip.Hide() })
	settle(screen, 700*time.Millisecond)
	if shown(tip) {
		t.Error("a hidden tooltip came back with the pointer still there")
	}
}

// A tooltip that stays is shown for as long as the keyboard is there, and
// through a press; one that does not goes after the time it takes to read,
// and on a press.
func TestATooltipStaysOrGoes(t *testing.T) {
	var staying, going *unison.Panel
	var stays, goes *kvitui.Tooltip
	screen, _, w := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		staying, going = box(120, 30), box(120, 30)
		stays = kvitui.AddTooltip(ui, staying, func() string { return "Stays" })
		stays.Stays, stays.Focus, stays.FocusAtOnce = true, kvitui.TipFocusTold, true
		goes = kvitui.AddTooltip(ui, going, func() string { return "Goes" })
		goes.Focus, goes.FocusAtOnce = kvitui.TipFocusTold, true
		return []unison.Paneler{kvitui.Left(staying), kvitui.Left(going)}
	})
	screen.Do(func() {
		stays.SetFocused(true)
		goes.SetFocused(true)
	})
	screen.Sync()
	if got := tipWords(screen, w); len(got) != 2 {
		t.Fatalf("two tooltips told the keyboard is there, at once, show %v", got)
	}
	settle(screen, 2500*time.Millisecond)
	if got := tipWords(screen, w); len(got) != 2 {
		t.Errorf("after two and a half seconds the tooltips shown are %v", got)
	}
	settle(screen, 1600*time.Millisecond)
	if got := tipWords(screen, w); len(got) != 1 || got[0] != "Stays" {
		t.Errorf("after four seconds the tooltips shown are %v, want the one that stays", got)
	}
	screen.Do(func() {
		stays.SetFocused(false)
		goes.SetFocused(false)
	})
	screen.Sync()
	if got := tipWords(screen, w); len(got) != 0 {
		t.Errorf("with the keyboard gone and the pointer elsewhere the tooltips shown are %v", got)
	}

	// A press on the panel.
	for _, c := range []struct {
		owner *unison.Panel
		tip   *kvitui.Tooltip
		after bool
	}{{staying, stays, true}, {going, goes, false}} {
		at := screen.PanelCenter(c.owner)
		screen.MouseMove(at, 0)
		waitFor(t, screen, "the tooltip under the pointer", func() bool { return c.tip.Shown() })
		screen.Click(at)
		settle(screen, 100*time.Millisecond)
		var shown bool
		screen.Do(func() { shown = c.tip.Shown() })
		if shown != c.after {
			t.Errorf("after a press the tooltip with Stays %v is shown %v", c.tip.Stays, shown)
		}
		screen.MouseMove(geom.NewPoint(900, 700), 0)
	}
}

func TestHowATooltipLearnsOfTheKeyboard(t *testing.T) {
	var before, never, watched *kvitui.Check
	var told, asked *unison.Panel
	var tipNever, tipWatched, tipTold, tipAsked *kvitui.Tooltip
	questions, fromKeyboard := 0, false
	screen, _, w := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		before = kvitui.NewCheck(ui, "Before")
		never = kvitui.NewCheck(ui, "Never")
		tipNever = kvitui.AddTooltip(ui, never, func() string { return "Never" })
		tipNever.Focus = kvitui.TipFocusNone
		watched = kvitui.NewCheck(ui, "Watched")
		tipWatched = kvitui.AddTooltip(ui, watched, func() string { return "Watched" })
		told = box(120, 30)
		tipTold = kvitui.AddTooltip(ui, told, func() string { return "Told" })
		tipTold.Focus = kvitui.TipFocusTold
		asked = box(120, 30)
		asked.SetFocusable(true)
		tipAsked = kvitui.AddTooltip(ui, asked, func() string { return "Asked" })
		tipAsked.FocusAtOnce = true
		tipAsked.Keyboard = func() bool { questions++; return fromKeyboard }
		return []unison.Paneler{kvitui.Left(before), kvitui.Left(never), kvitui.Left(watched), kvitui.Left(told), kvitui.Left(asked)}
	})
	shown := func(tip *kvitui.Tooltip) (s bool) {
		screen.Do(func() { s = tip.Shown() })
		return s
	}
	// Never: Tab onto it shows nothing.
	screen.Do(func() { before.Focus() })
	screen.KeyPress(unison.KeyTab, 0)
	settle(screen, 700*time.Millisecond)
	if shown(tipNever) || len(tipWords(screen, w)) != 0 {
		t.Error("a tooltip that ignores the keyboard showed for Tab")
	}
	// Watched: Tab onto it shows it after the pause; a press does not.
	screen.KeyPress(unison.KeyTab, 0)
	if shown(tipWatched) {
		t.Error("a watched tooltip showed for Tab without the pause")
	}
	waitFor(t, screen, "the watched tooltip", func() bool { return tipWatched.Shown() })
	screen.Do(func() { before.Focus() })
	screen.Sync()
	if shown(tipWatched) {
		t.Error("the watched tooltip stayed after the keyboard left")
	}
	screen.Click(screen.PanelCenter(watched))
	screen.MouseMove(geom.NewPoint(900, 700), 0)
	settle(screen, 700*time.Millisecond)
	if shown(tipWatched) {
		t.Error("a press that gave the focus showed the watched tooltip")
	}
	// Told: after the pause, or at once; gone when told the keyboard left.
	screen.Do(func() { tipTold.SetFocused(true) })
	screen.Sync()
	if shown(tipTold) {
		t.Error("a told tooltip showed without the pause")
	}
	waitFor(t, screen, "the told tooltip", func() bool { return tipTold.Shown() })
	screen.Do(func() { tipTold.SetFocused(false) })
	if shown(tipTold) {
		t.Error("the told tooltip stayed after the keyboard left")
	}
	screen.Do(func() {
		tipTold.FocusAtOnce = true
		tipTold.SetFocused(true)
	})
	screen.Sync()
	if !shown(tipTold) {
		t.Error("a told tooltip that shows at once did not")
	}
	screen.Do(func() { tipTold.SetFocused(false) })
	// A Keyboard function is asked, and believed.
	screen.Do(func() { asked.RequestFocus() })
	screen.Sync()
	if questions != 1 || shown(tipAsked) {
		t.Errorf("focus the function says is not the keyboard's: asked %d times, shown %v", questions, shown(tipAsked))
	}
	fromKeyboard = true
	screen.Do(func() { before.Focus() })
	screen.Sync()
	screen.Do(func() { asked.RequestFocus() })
	screen.Sync()
	if questions != 2 || !shown(tipAsked) {
		t.Errorf("focus the function says is the keyboard's: asked %d times, shown %v", questions, shown(tipAsked))
	}
}

func TestAControlsTooltipCanBeSet(t *testing.T) {
	var check *kvitui.Check
	var toggle *kvitui.Switch
	var button, added *kvitui.IconButton
	screen, _, w := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		check = kvitui.NewCheck(ui, "Wrap lines")
		check.SetTooltip(func() string { return "Wraps long lines" })
		toggle = kvitui.NewSwitch(ui, "Sync")
		toggle.SetTooltip(func() string { return "Keeps the folder in step" })
		button = kvitui.NewIconButton(ui, "pencil", "Edit")
		button.SetTooltip(func() string { return "Rename the track" })
		added = kvitui.NewIconButton(ui, "trash", "Delete")
		kvitui.AddTooltip(ui, added, func() string { return "Delete the track for good" })
		return []unison.Paneler{kvitui.Left(check), kvitui.Left(toggle), kvitui.Left(button), kvitui.Left(added)}
	})
	away := geom.NewPoint(900, 700)
	hover := func(p unison.Paneler, want string) {
		t.Helper()
		screen.MouseMove(screen.PanelCenter(p), 0)
		waitFor(t, screen, "the tooltip saying "+want, func() bool { return len(w.Popups()) == 1 })
		if got := tipWords(screen, w); got[0] != want {
			t.Errorf("the tooltip says %q, want %q", got[0], want)
		}
		screen.MouseMove(away, 0)
		screen.Sync()
	}
	hover(check, "Wraps long lines")
	hover(toggle, "Keeps the folder in step")
	hover(button, "Rename the track")
	if got := button.TooltipWords(); got != "Rename the track" {
		t.Errorf("TooltipWords answers %q for a button given other words", got)
	}
	// Nil gives the button back its own.
	screen.Do(func() { button.SetTooltip(nil) })
	hover(button, "Edit")
	if got := button.TooltipWords(); got != "Edit" {
		t.Errorf("TooltipWords answers %q for a button given its own back", got)
	}
	// A tooltip added to a control is the only one it shows.
	screen.MouseMove(screen.PanelCenter(added), 0)
	waitFor(t, screen, "the added tooltip", func() bool { return len(w.Popups()) > 0 })
	settle(screen, 700*time.Millisecond)
	if got := tipWords(screen, w); len(got) != 1 || got[0] != "Delete the track for good" {
		t.Errorf("a button with an added tooltip shows %v", got)
	}
}

// The mark of a switch or a check box, its track or its box, is a panel of its
// own, and unison tells only the innermost panel under the pointer that the
// pointer is there.
func TestAMarkShowsItsControlsTooltip(t *testing.T) {
	var on, locked *kvitui.Switch
	var check *kvitui.Check
	var cell *kvitui.Cell
	screen, _, w := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		on = kvitui.NewSwitch(ui, "Sync the folder")
		on.SetTooltip(func() string { return "Keeps the folder in step" })
		locked = kvitui.NewSwitch(ui, "Keep a copy")
		locked.Checked = true
		locked.SetEnabled(false)
		locked.SetTooltip(func() string { return "Needed for backups" })
		check = kvitui.NewCheck(ui, "Wrap long lines")
		check.SetTooltip(func() string { return "Wraps at the window's edge" })
		cell = kvitui.NewCell(ui, kvitui.CellCheck, kvitui.CellValue{})
		return []unison.Paneler{kvitui.Left(on), kvitui.Left(locked), kvitui.Left(check), kvitui.Left(cell)}
	})
	away := geom.NewPoint(900, 700)
	type marked interface {
		unison.Paneler
		Hovered() bool
	}
	// point rests the pointer on the middle of a control's mark, and reports
	// whether the control counts as under the pointer there.
	point := func(c marked) (hovered bool) {
		t.Helper()
		var mark *unison.Panel
		screen.Do(func() { mark = c.AsPanel().Children()[0] })
		screen.MouseMove(screen.PanelCenter(mark), 0)
		screen.Do(func() { hovered = c.Hovered() })
		return hovered
	}
	for _, c := range []struct {
		name    string
		control marked
		want    string
	}{
		{"an enabled switch", on, "Keeps the folder in step"},
		{"a disabled switch", locked, "Needed for backups"},
		{"a check box", check, "Wraps at the window's edge"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if !point(c.control) {
				t.Error("the pointer on the mark does not count as on the control")
			}
			waitFor(t, screen, "the tooltip saying "+c.want, func() bool { return len(w.Popups()) == 1 })
			if got := tipWords(screen, w); got[0] != c.want {
				t.Errorf("the tooltip says %q, want %q", got[0], c.want)
			}
			screen.MouseMove(away, 0)
			screen.Sync()
			if got := tipWords(screen, w); len(got) != 0 {
				t.Errorf("the tooltip %q stayed after the pointer left the mark", got)
			}
		})
	}
	t.Run("a table's check cell", func(t *testing.T) {
		var box *kvitui.Check
		screen.Do(func() { box, _ = cell.Children()[0].Self.(*kvitui.Check) })
		if box == nil {
			t.Fatal("the cell holds no check box")
		}
		if !point(box) {
			t.Error("the pointer on the mark does not count as on the cell's check box")
		}
	})
}

// unison reports the pointer as gone and back when it crosses between a mark
// and its words, and the tooltip stays up through that, whether it is the
// control's own or an added one. It still goes when the pointer leaves the
// control, and crossing gives it no more time than it had.
func TestATooltipStaysUpBetweenAMarkAndItsWords(t *testing.T) {
	var own, added, leading *kvitui.Switch
	var check *kvitui.Check
	var railed *kvitui.SidebarItem
	screen, _, w := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		own = kvitui.NewSwitch(ui, "Sync the folder")
		own.SetTooltip(func() string { return "Keeps the folder in step" })
		added = kvitui.NewSwitch(ui, "Keep a copy")
		kvitui.AddTooltip(ui, added, func() string { return "Needed for backups" })
		leading = kvitui.NewSwitch(ui, "Keep the log")
		kvitui.AddTooltip(ui, leading, func() string { return "Needed for support" }).Leading = true
		check = kvitui.NewCheck(ui, "Wrap long lines")
		check.SetTooltip(func() string { return "Wraps at the window's edge" })
		railed = kvitui.NewSidebarItem(ui, "Inbox", "folder")
		railed.Count, railed.CountInRail = 3, true
		rail := kvitui.NewSidebar(ui, railed)
		rail.Collapsed = true
		return []unison.Paneler{kvitui.Left(own), kvitui.Left(added), kvitui.Left(leading), kvitui.Left(check), kvitui.Left(rail)}
	})
	away := geom.NewPoint(900, 700)
	// up is the tooltip shown, nil for none.
	up := func() (p *kvitui.Popup) {
		screen.Do(func() {
			if shown := w.Popups(); len(shown) == 1 {
				p = shown[0]
			}
		})
		return p
	}
	for _, c := range []struct {
		name    string
		control unison.Paneler
	}{
		{"a switch", own}, {"a switch with an added tooltip", added}, {"a switch with a leading one", leading},
		{"a check box", check}, {"a sidebar item in the rail", railed},
	} {
		t.Run(c.name, func(t *testing.T) {
			var mark, rest geom.Point
			screen.Do(func() {
				p := c.control.AsPanel()
				m := p.Children()[0]
				mark = m.RectToRoot(m.ContentRect(false)).Center()
				box := p.RectToRoot(p.ContentRect(false))
				rest = geom.NewPoint(box.CenterX(), box.Bottom()-3)
			})
			screen.MouseMove(mark, 0)
			waitFor(t, screen, "the tooltip", func() bool { return len(w.Popups()) == 1 })
			first := up()
			for _, to := range []geom.Point{rest, mark, rest} {
				screen.MouseMove(to, 0)
				screen.Sync()
				if up() != first {
					t.Fatalf("the tooltip went as the pointer crossed to %v", to)
				}
			}
			screen.MouseMove(away, 0)
			screen.Sync()
			if up() != nil {
				t.Error("the tooltip stayed after the pointer left the control")
			}
		})
	}
	screen.MouseMove(screen.PanelCenter(added.Children()[0]), 0)
	waitFor(t, screen, "the added tooltip", func() bool { return len(w.Popups()) == 1 })
	screen.MouseMove(screen.PanelCenter(added), 0)
	settle(screen, 3200*time.Millisecond)
	if up() != nil {
		t.Error("the tooltip outstayed the time it takes to read, once the pointer crossed")
	}
}

// TooltipWordsOf reads what a panel shows on hover whichever way it was
// given: a tooltip added to any panel, a control's own, and the whole text
// of a label cut short.
func TestTooltipWordsOfReadsEveryKindOfTooltip(t *testing.T) {
	var added, plain *unison.Panel
	var button *kvitui.IconButton
	var cut, whole *kvitui.Label
	screen, _, _ := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		added, plain = box(120, 30), box(120, 30)
		kvitui.AddTooltip(ui, added, func() string { return "Three files changed" })
		button = kvitui.NewIconButton(ui, "x", "Close statements")
		button.OnClick = func() {}
		cut = kvitui.NewLabel(ui, "A sentence much too long for the narrow room it is given here")
		whole = kvitui.NewLabel(ui, "Short")
		return []unison.Paneler{kvitui.Left(added), kvitui.Left(plain), kvitui.Left(button),
			kvitui.Width(ui, kvitui.Px(80), cut), kvitui.Left(whole)}
	})
	screen.Do(func() {
		for _, c := range []struct {
			panel unison.Paneler
			want  string
		}{
			{added, "Three files changed"},
			{plain, ""},
			{button, "Close statements"},
			{cut, cut.Text},
			{whole, ""},
		} {
			if got := kvitui.TooltipWordsOf(c.panel); got != c.want {
				t.Errorf("the tooltip of %T reads %q, want %q", c.panel, got, c.want)
			}
		}
	})
}

// A tooltip with Leading on a mark in front of a name opens before the mark,
// and below or above it where there is no room before it, and never over the
// name. The chip has an explanation, whose own tooltip, unison's, would open
// under the chip and along the name.
func TestALeadingTooltipLeavesTheWordsAfterItsMarkInView(t *testing.T) {
	delay := unison.DefaultTooltipTheme.Delay
	unison.DefaultTooltipTheme.Delay = 500 * time.Millisecond
	t.Cleanup(func() { unison.DefaultTooltipTheme.Delay = delay })
	for _, look := range []kvitui.Look{kvitui.LookKvit, kvitui.LookWindows, kvitui.LookMac} {
		for _, size := range []int{12, 24} {
			for _, c := range []struct {
				where      string
				left, down kvitui.Measure
				is         func(tip, mark geom.Rect, gap float32) bool
			}{
				{"with room before it", kvitui.Px(300), kvitui.Px(60), func(tip, mark geom.Rect, gap float32) bool {
					return tip.Right() == mark.X-gap && tip.Y == mark.Y
				}},
				{"at the window's left edge", kvitui.Px(0), kvitui.Px(60), func(tip, mark geom.Rect, gap float32) bool {
					return tip.X == mark.X && tip.Y == mark.Bottom()+gap
				}},
				{"in the window's bottom left corner", kvitui.Px(0), kvitui.Px(910), func(tip, mark geom.Rect, gap float32) bool {
					return tip.X == mark.X && tip.Bottom() == mark.Y-gap
				}},
			} {
				t.Run(fmt.Sprintf("%s look at %d px, %s", look, size, c.where), func(t *testing.T) {
					var mark *kvitui.Chip
					var name *kvitui.Label
					s := uitest.Open(t, uitest.Options{Look: look, InterfaceSize: size, Width: 3000, Height: 2000}, func(ui *kvitui.UI) unison.Paneler {
						mark, name = kvitui.NewChip(ui, "L"), kvitui.NewLabel(ui, "opus")
						mark.Explanation = "Large agent"
						kvitui.AddTooltip(ui, mark, mark.TooltipWords).Leading = true
						return kvitui.At(ui, c.left, c.down, kvitui.Px(940), kvitui.Row(ui, kvitui.SizeSpaceNear, mark, name))
					})
					rest(s.Screen, s.Screen.PanelCenter(mark))
					if got := hoverWords(s.Screen, s.Window); !slices.Equal(got, []string{"Large agent"}) {
						t.Fatalf("the tooltips shown say %q, want the one", got)
					}
					tip := popupBox(s, 0)
					var chip, label, window geom.Rect
					var gap float32
					s.Do(func() {
						content := s.Window.Content()
						in := func(p unison.Paneler) geom.Rect {
							return content.RectFromRoot(p.AsPanel().RectToRoot(p.AsPanel().ContentRect(true)))
						}
						chip, label, window = in(mark), in(name), content.ContentRect(true)
						gap = float32(s.UI.Interface.SpaceTight())
					})
					if tip.Intersects(label) || tip.Intersects(chip) {
						t.Errorf("the tooltip at %v covers the mark at %v or the name at %v", tip, chip, label)
					}
					if !window.Contains(tip) {
						t.Errorf("the tooltip at %v is not all in the window, %v", tip, window)
					}
					if !c.is(tip, chip, gap) {
						t.Errorf("the tooltip is at %v, for the mark at %v and a gap of %v", tip, chip, gap)
					}
				})
			}
		}
	}
}

// The pointer going from a mark onto its leading tooltip takes the tooltip
// away once, as it does one after the mark, and does not bring it back.
func TestALeadingTooltipDoesNotFlickerUnderThePointer(t *testing.T) {
	var mark *kvitui.Chip
	shows := 0
	screen, _, w := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		mark = kvitui.NewChip(ui, "L")
		kvitui.AddTooltip(ui, mark, func() string { shows++; return "Large agent" }).Leading = true
		return []unison.Paneler{kvitui.At(ui, kvitui.Px(300), kvitui.Px(0), kvitui.Px(40), mark)}
	})
	screen.MouseMove(screen.PanelCenter(mark), 0)
	waitFor(t, screen, "the tooltip", func() bool { return len(w.Popups()) == 1 })
	var onTip geom.Point
	screen.Do(func() {
		p := w.Popups()[0].Panel.AsPanel()
		onTip = p.RectToRoot(p.ContentRect(true)).Center()
	})
	screen.MouseMove(onTip, 0)
	settle(screen, 700*time.Millisecond)
	if got := tipWords(screen, w); len(got) != 0 || shows != 1 {
		t.Errorf("with the pointer moved from the mark to its tooltip, %q is shown and it came up %d times, want once and gone", got, shows)
	}
}
