package kvitui_test

import (
	"cmp"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/align"
	"github.com/richardwilkes/unison/enums/mod"
	"github.com/richardwilkes/unison/enums/role"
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

func TestShortenedLinkShowsItsFullName(t *testing.T) {
	const title = "Walking routes along the northern coast"
	const explanation = "Opens the map."
	var link *kvitui.Link
	var name *kvitui.DisclosureName
	s := uitest.Open(t, uitest.Options{InterfaceSize: 12}, func(ui *kvitui.UI) unison.Paneler {
		link = kvitui.NewLink(ui, title)
		link.Symbol = "folder"
		name = kvitui.NewDisclosureName(ui, link)
		// The words alone fit. Beside the symbol and chevron they don't.
		_, pref, _ := name.Sizes(geom.Size{})
		column := kvitui.Width(ui, kvitui.Px(int(pref.Width)-ui.Interface.IconSizeSmall()/2), name)
		return kvitui.Column(ui, kvitui.SizeSpace, kvitui.NewButton(ui, "Back"), column)
	})
	screen := s.Screen
	check := func(want string) {
		t.Helper()
		waitFor(t, screen, "the full link name", func() bool { return len(s.Window.Popups()) > 0 })
		if got := tipWords(screen, s.Window); !slices.Equal(got, []string{want}) {
			t.Fatalf("link tooltip %q, want %q", got, want)
		}
	}
	if !drawn(s)[title].Empty() {
		t.Fatal("expected a shortened link beside the chevron")
	}
	screen.MouseMove(screen.PanelCenter(link), 0)
	check(title)
	screen.MouseMove(geom.NewPoint(600, 400), 0)
	s.Sync()
	s.Do(func() {
		link.Explanation = explanation
		link.Focus()
	})
	check(title + "\n" + explanation)
	if n := s.Node(link); n == nil || n.Name != title || n.Description != explanation {
		t.Fatalf("the link's name and explanation should stay separate: %+v", n)
	}
	s.Do(func() {
		link.SetTooltip(func() string { return "View route details" })
		if got := link.TooltipWords(); got != "View route details" {
			t.Errorf("custom tooltip replaced by %q", got)
		}
		link.SetTooltip(nil)
		name.Mark.SetHidden(true)
	})
	s.Sync()
	if drawn(s)[title].Empty() {
		t.Fatal("the whole name should fit once the chevron is hidden")
	}
	s.Do(func() {
		if got := link.TooltipWords(); got != explanation {
			t.Errorf("full link tooltip %q, want just the explanation", got)
		}
		link.Explanation = ""
		if got := kvitui.TooltipWordsOf(link); got != "" {
			t.Errorf("a link that fits repeats its name in %q", got)
		}
	})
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

// A tooltip with Below, on a chip in front of a name in a list, leaves the name
// readable and stays inside the window: under the chip, and above it in the last
// row, at the window's bottom edge. Without Below it goes beside the chip, over
// the name.
func TestATooltipBelowAMarkLeavesTheNameAfterItReadable(t *testing.T) {
	type row struct {
		panel, chip unison.Paneler
		name        *kvitui.Label
		tip         *kvitui.Tooltip
	}
	var rows []*row
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler { return kvitui.NewLabel(ui, "") })
	s.Do(func() {
		ui := s.UI
		for range 3 {
			chip := kvitui.NewChip(ui, "L")
			r := &row{chip: chip, name: kvitui.NewLabel(ui, "kc")}
			r.tip = kvitui.AddTooltip(ui, chip, func() string { return "Large agent" })
			// Shown at once when the test says so, without the pause.
			r.tip.Focus, r.tip.FocusAtOnce, r.tip.Stays = kvitui.TipFocusTold, true, true
			r.panel = kvitui.FullWidth(kvitui.NewListRow(ui, chip, r.name))
			rows = append(rows, r)
		}
		between := unison.NewPanel()
		between.SetLayoutData(&unison.FlexLayoutData{HGrab: true, VGrab: true, HAlign: align.Fill, VAlign: align.Fill})
		s.Window.SetBody(kvitui.Column(ui, kvitui.Px(0), rows[0].panel, rows[1].panel, between, rows[2].panel))
	})
	box := func(p unison.Paneler) geom.Rect { return p.AsPanel().RectToRoot(p.AsPanel().ContentRect(true)) }
	// tooltip is where the tooltip of a row's chip lies, and where the chip
	// and the name after it are.
	tooltip := func(r *row, below bool) (lies, chip, name geom.Rect) {
		t.Helper()
		s.Do(func() {
			r.tip.Below = below
			r.tip.SetFocused(true)
		})
		s.Sync()
		s.Do(func() {
			if up := s.Window.Popups(); len(up) == 1 {
				lies, chip, name = box(up[0].Panel), box(r.chip), box(r.name)
			}
			r.tip.SetFocused(false)
		})
		if lies.Empty() {
			t.Fatal("the chip shows no tooltip")
		}
		return lies, chip, name
	}
	for _, look := range []kvitui.Look{kvitui.LookKvit, kvitui.LookWindows, kvitui.LookMac} {
		s.SetLook(look)
		for _, size := range []int{10, 14, 24} {
			s.SetInterfaceSize(size)
			t.Run(fmt.Sprintf("%v look at %d px", look, size), func(t *testing.T) {
				var window, last geom.Rect
				s.Do(func() { window, last = box(s.Window.Content()), box(rows[2].panel) })
				if last.Bottom() != window.Bottom() {
					t.Fatalf("the last row at %v is not at the bottom of the window at %v, so this tests nothing", last, window)
				}
				for i, r := range rows {
					lies, chip, name := tooltip(r, true)
					if lies.Intersects(name) || lies.Intersects(chip) {
						t.Errorf("row %d: the tooltip at %v covers the chip at %v or the name at %v", i, lies, chip, name)
					}
					if !window.Contains(lies) {
						t.Errorf("row %d: the tooltip at %v is not inside the window at %v", i, lies, window)
					}
					if above := lies.Y < chip.Y; above != (i == 2) {
						t.Errorf("row %d: the tooltip at %v is above the chip at %v: %v", i, lies, chip, above)
					}
				}
				if lies, chip, name := tooltip(rows[0], false); !lies.Intersects(name) || lies.Y != chip.Y {
					t.Errorf("without Below the tooltip at %v is not beside the chip at %v, over the name at %v", lies, chip, name)
				}
			})
		}
	}
}

// The tooltip under a chip covers the chip of the next row, and does not keep a
// pointer moving down the list from it: the first tooltip goes, and the next
// row's shows.
func TestATooltipBelowAMarkLetsThePointerOnToTheNextRow(t *testing.T) {
	var chips []*kvitui.Chip
	var tips []*kvitui.Tooltip
	screen, _, w := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		var rows []unison.Paneler
		for _, words := range []string{"Large agent", "Small agent"} {
			chip := kvitui.NewChip(ui, words[:1])
			tip := kvitui.AddTooltip(ui, chip, func() string { return words })
			tip.Below = true
			chips, tips = append(chips, chip), append(tips, tip)
			rows = append(rows, kvitui.FullWidth(kvitui.NewListRow(ui, chip, kvitui.NewLabel(ui, "kc"))))
		}
		return []unison.Paneler{kvitui.Column(ui, kvitui.Px(0), rows...)}
	})
	from, to := screen.PanelCenter(chips[0]), screen.PanelCenter(chips[1])
	screen.MouseMove(from, 0)
	waitFor(t, screen, "the first tooltip", tips[0].Shown)
	screen.Sync()
	var covers bool
	screen.Do(func() { covers = to.In(w.Popups()[0].Panel.AsPanel().FrameRect()) })
	if !covers {
		t.Fatal("the first tooltip does not cover the next row's chip, so this tests nothing")
	}
	for y := from.Y; y < to.Y; y += 3 {
		screen.MouseMove(geom.NewPoint(from.X, y), 0)
	}
	screen.MouseMove(to, 0)
	waitFor(t, screen, "the second tooltip", tips[1].Shown)
	if got := tipWords(screen, w); len(got) != 1 || got[0] != "Small agent" {
		t.Errorf("on the second chip the tooltips say %q", got)
	}
}

// A tooltip with Below on a mark near the window's right edge starts further
// left, and one that fits neither below nor above its mark is moved down to
// start at the window's top edge.
func TestATooltipBelowAMarkStaysInsideTheWindow(t *testing.T) {
	var tip *kvitui.Tooltip
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler { return kvitui.NewLabel(ui, "") })
	s.Do(func() {
		mark := kvitui.NewChip(s.UI, "L")
		mark.SetLayoutData(&unison.FlexLayoutData{HAlign: align.End, VAlign: align.Middle, HGrab: true, VGrab: true})
		tip = kvitui.AddTooltip(s.UI, mark, func() string { return "Large agent, for work that spans many files" })
		tip.Below, tip.Focus, tip.FocusAtOnce, tip.Stays = true, kvitui.TipFocusTold, true, true
		s.Window.SetBody(kvitui.Column(s.UI, kvitui.Px(0), mark))
		tip.SetFocused(true)
	})
	s.Sync()
	s.Do(func() {
		p := s.Window.Popups()[0]
		window := s.Window.Content().ContentRect(true)
		if lies := p.Panel.AsPanel().FrameRect(); !window.Contains(lies) {
			t.Errorf("the tooltip at %v is not inside the window at %v", lies, window)
		}
		_, size, _ := p.Panel.AsPanel().Sizes(geom.Size{})
		tall := geom.NewSize(size.Width, window.Height*0.6)
		if lies := p.Place(window, tall); !window.Contains(lies) {
			t.Errorf("a tooltip as tall as %v, at %v, is not inside the window at %v", tall, lies, window)
		}
	})
}

// The tooltip of a control in a row covers no other control there (HLP-2): it
// goes under the control, and above it in a row at the window's bottom edge,
// whatever the controls are and however the row is built. Where nothing follows
// the control and no control comes before it, as in a column, the tooltip stays
// beside it.
func TestATooltipInARowCoversNoOtherControl(t *testing.T) {
	type place int
	const (
		beside place = iota
		under
		over
	)
	type arrangement struct {
		name     string
		want     place
		controls []unison.Paneler
	}
	var all []*arrangement
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler { return kvitui.NewLabel(ui, "") })
	s.Do(func() {
		ui := s.UI
		add := func(name string, want place, controls ...unison.Paneler) []unison.Paneler {
			all = append(all, &arrangement{name: name, want: want, controls: controls})
			return slices.Clone(controls)
		}
		// symbols makes some symbol buttons.
		symbols := func(n int) (out []unison.Paneler) {
			for _, of := range []struct{ symbol, label string }{{"pencil", "Edit"}, {"trash", "Delete"}, {"pin", "Pin"}}[:n] {
				out = append(out, kvitui.NewIconButton(ui, of.symbol, of.label))
			}
			return out
		}
		row := func(content ...unison.Paneler) unison.Paneler {
			return kvitui.Row(ui, kvitui.SizeSpaceNear, content...)
		}
		listRow := func(name string, controls ...unison.Paneler) unison.Paneler {
			r := kvitui.NewListRow(ui, append([]unison.Paneler{kvitui.NewLabel(ui, name)}, controls...)...)
			r.Label = name
			return kvitui.Width(ui, kvitui.Px(300), r)
		}
		field := kvitui.NewField(ui)
		field.Label = "Payee"
		mixed := add("of every kind of control", under, kvitui.NewButton(ui, "Import"), field,
			kvitui.NewSelect(ui, "Account", kvitui.Option{Value: "a", Label: "Checking"}), kvitui.NewCheck(ui, "Settled"),
			kvitui.NewSwitch(ui, "Sync"), kvitui.NewSegmented(ui, "Show", kvitui.Option{Value: "all", Label: "All"}, kvitui.Option{Value: "due", Label: "Due"}),
			kvitui.NewChipButton(ui, "Groceries"), kvitui.NewLink(ui, "Statement"),
			kvitui.NewTab(ui, "May"), kvitui.NewMenuButton(ui, "Export", kvitui.MenuItem{Text: "Print"}), kvitui.NewButton(ui, "Close"))
		mixed[1] = kvitui.Width(ui, kvitui.Px(120), field)
		grouped := add("in groups of their own", under, symbols(3)...)
		column := add("in a column", beside, symbols(3)...)
		for i, b := range column {
			column[i] = kvitui.Left(b)
		}
		stacked := add("in a stack beside a button", beside, kvitui.NewCheck(ui, "Settled"), kvitui.NewCheck(ui, "Pending"))
		toolbar := kvitui.NewToolbar(ui, "Statement")
		toolbar.Words = false
		toolbar.Add(kvitui.ToolLeading, &kvitui.Command{Name: "Find", Symbol: "search", Run: func() {}},
			&kvitui.Command{Name: "Print", Symbol: "print", Run: func() {}})
		toolbar.Add(kvitui.ToolTrailing, &kvitui.Command{Name: "Settings", Symbol: "settings", Run: func() {}})
		var tools []unison.Paneler
		for _, c := range toolbar.Children() {
			if b, ok := c.Self.(*kvitui.IconButton); ok && b.Command != nil {
				tools = append(tools, b)
			}
		}
		add("on a toolbar", under, tools...)
		between := unison.NewPanel()
		between.SetLayoutData(&unison.FlexLayoutData{HGrab: true, VGrab: true, HAlign: align.Fill, VAlign: align.Fill})
		s.Window.SetBody(kvitui.Column(ui, kvitui.SizeSpace,
			kvitui.FullWidth(toolbar),
			row(mixed...),
			row(add("of symbol buttons", under, symbols(3)...)...),
			row(row(grouped[:2]...), kvitui.Left(grouped[2])),
			row(append(add("before words", under, symbols(1)...), kvitui.NewLabel(ui, "Statement"))...),
			listRow("Harlow depot", add("at the end of a list row", under, symbols(2)...)...),
			listRow("Rent", add("alone at the end of a list row", beside, kvitui.NewButton(ui, "Stop"))...),
			row(add("alone before a rule", beside, kvitui.NewButton(ui, "Stop"))[0], kvitui.NewDivider(ui)),
			kvitui.Column(ui, kvitui.SizeSpaceNear, column...),
			row(kvitui.Column(ui, kvitui.Px(0), stacked...), kvitui.NewButton(ui, "Apply")),
			between,
			row(add("at the window's bottom", over, symbols(3)...)...)))
	})
	box := func(p unison.Paneler) geom.Rect { return p.AsPanel().RectToRoot(p.AsPanel().ContentRect(true)) }
	for _, look := range []kvitui.Look{kvitui.LookKvit, kvitui.LookWindows, kvitui.LookMac} {
		s.SetLook(look)
		for _, a := range all {
			t.Run(fmt.Sprintf("%v look, %s", look, a.name), func(t *testing.T) {
				if len(a.controls) == 0 {
					t.Fatal("there are no controls to try")
				}
				var hide []func()
				s.Do(func() {
					for _, c := range a.controls {
						hide = append(hide, s.UI.ShowTooltip(c, "Words about it"))
					}
				})
				s.Sync()
				s.Do(func() {
					window := box(s.Window.Content())
					for i, up := range s.Window.Popups() {
						c := a.controls[i]
						lies, own := box(up.Panel), box(c)
						got := beside
						switch {
						case lies.Y >= own.Bottom():
							got = under
						case lies.Bottom() <= own.Y:
							got = over
						}
						if got != a.want {
							t.Errorf("the tooltip of control %d, a %T, at %v is in place %d of it at %v, want %d", i, c, lies, got, own, a.want)
						}
						if !window.Contains(lies) {
							t.Errorf("the tooltip of control %d, a %T, at %v is not inside the window at %v", i, c, lies, window)
						}
						for _, other := range a.controls {
							if a.want != beside && lies.Intersects(box(other)) {
								t.Errorf("the tooltip of control %d, a %T, at %v covers a %T at %v", i, c, lies, other, box(other))
							}
						}
					}
					if n := len(s.Window.Popups()); n != len(a.controls) {
						t.Errorf("%d tooltips show for %d controls", n, len(a.controls))
					}
					for _, h := range hide {
						h()
					}
				})
			})
		}
	}
}

// The tooltip of a button in a table's header goes under the header, and
// leaves the next heading readable.
func TestATooltipInATablesHeaderCoversNoHeading(t *testing.T) {
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		return kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(300), kvitui.NewTable(ui, kvitui.NewBenchmarkTableModel(40))))
	})
	var headings []geom.Rect
	for _, n := range s.Nodes(role.ColumnHeader) {
		headings = append(headings, n.Bounds)
	}
	slices.SortFunc(headings, func(a, b geom.Rect) int { return cmp.Compare(a.X, b.X) })
	if len(headings) < 3 {
		t.Fatalf("the table has headings at %v", headings)
	}
	at := headings[1]
	s.Screen.MouseMove(geom.NewPoint(at.Right()-float32(s.UI.Interface.ControlHeight())/2, at.CenterY()), 0)
	s.WaitFor("the tooltip", func() bool { return len(s.Window.Popups()) == 1 })
	s.Do(func() {
		p := s.Window.Popups()[0].Panel.AsPanel()
		if p.Accessibility.Name != "Column options" {
			t.Fatalf("the tooltip says %q", p.Accessibility.Name)
		}
		lies := p.RectToRoot(p.ContentRect(true))
		for _, h := range headings {
			if lies.Intersects(h) {
				t.Errorf("the tooltip at %v covers the heading at %v", lies, h)
			}
		}
	})
}

// The tooltip of a mark in a row of marks goes under the mark, in a table and in
// a cell of its own, and leaves the marks beside it in view.
func TestATooltipOfAMarkInACellCoversNoOtherMark(t *testing.T) {
	for _, c := range []struct {
		name  string
		build func(ui *kvitui.UI) unison.Paneler
	}{
		{"a table", func(ui *kvitui.UI) unison.Paneler {
			return kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(160), kvitui.NewTable(ui, markedRow{})))
		}},
		{"a cell", func(ui *kvitui.UI) unison.Paneler {
			return kvitui.NewCell(ui, kvitui.CellMarks, markedRow{}.Cell(0, 0))
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := uitest.Open(t, uitest.Options{}, c.build)
			marks := map[string]geom.Rect{}
			for _, n := range s.Nodes(role.Image) {
				marks[n.Name] = n.Bounds
			}
			if len(marks) != 3 {
				t.Fatalf("the marks are %v, want three", marks)
			}
			for _, name := range []string{"Settled", "Not reviewed", "Disputed"} {
				s.Screen.MouseMove(marks[name].Center(), 0)
				var lies geom.Rect
				s.WaitFor("the tooltip of "+name, func() bool {
					up := s.Window.Popups()
					if len(up) != 1 || up[0].Panel.AsPanel().Accessibility.Name != name {
						return false
					}
					p := up[0].Panel.AsPanel()
					lies = p.RectToRoot(p.ContentRect(true))
					return !lies.Empty()
				})
				if lies.Y < marks[name].Bottom() {
					t.Errorf("the tooltip of %s at %v is not under its mark at %v", name, lies, marks[name])
				}
				for other, at := range marks {
					if lies.Intersects(at) {
						t.Errorf("the tooltip of %s at %v covers the mark of %s at %v", name, lies, other, at)
					}
				}
			}
		})
	}
}

// markedRow is a table of one row in three states.
type markedRow struct{}

func (markedRow) Rows() int { return 1 }
func (markedRow) Columns() []kvitui.TableColumn {
	return []kvitui.TableColumn{{Title: "Status", Width: 160, Kind: kvitui.CellMarks}}
}
func (markedRow) Cell(int, int) kvitui.CellValue {
	return kvitui.CellValue{Marks: []kvitui.CellMark{kvitui.MarkFor(kvitui.ToneSuccess, "Settled"),
		kvitui.MarkFor(kvitui.ToneWarning, "Not reviewed"), kvitui.MarkFor(kvitui.ToneDanger, "Disputed")}}
}

// TooltipWordsOf reads what a panel shows on hover whichever way it was
// given: a tooltip added to any panel, a control's own, and the whole text
// of a label cut short.
func TestTooltipWordsOfReadsEveryKindOfTooltip(t *testing.T) {
	var added, plain *unison.Panel
	var button *kvitui.IconButton
	var cut, whole *kvitui.Label
	var strip, off *kvitui.Segmented
	screen, _, _ := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		added, plain = box(120, 30), box(120, 30)
		for _, s := range []**kvitui.Segmented{&strip, &off} {
			*s = kvitui.NewSegmented(ui, "Show", kvitui.Option{Value: "all", Label: "All"}, kvitui.Option{Value: "due", Label: "Due"})
			(*s).UnavailableReason = "The bills are being read."
		}
		off.SetEnabled(false)
		kvitui.AddTooltip(ui, added, func() string { return "Three files changed" })
		button = kvitui.NewIconButton(ui, "x", "Close statements")
		button.OnClick = func() {}
		cut = kvitui.NewLabel(ui, "A sentence much too long for the narrow room it is given here")
		whole = kvitui.NewLabel(ui, "Short")
		return []unison.Paneler{kvitui.Left(added), kvitui.Left(plain), kvitui.Left(button),
			kvitui.Width(ui, kvitui.Px(80), cut), kvitui.Left(whole), kvitui.Left(strip), kvitui.Left(off)}
	})
	screen.Do(func() {
		for _, c := range []struct {
			panel unison.Paneler
			want  string
		}{
			{strip, ""},
			{off, "The bills are being read."},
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
