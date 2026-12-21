package kvitui_test

import (
	"slices"
	"testing"
	"time"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
)

// elsewhere is a point of windowSession's window with nothing under it.
var elsewhere = geom.NewPoint(900, 800)

const wholeWords = "Counted from the last statement"

// wholeTip gives a panel a tooltip with Whole that says wholeWords.
func wholeTip(ui *kvitui.UI, p unison.Paneler) *kvitui.Tooltip {
	tip := kvitui.AddTooltip(ui, p, func() string { return wholeWords })
	tip.Whole = true
	return tip
}

// hoverWords are every tooltip shown in a window: Kvit's own, in its popup
// layer, and the one unison shows in a window of its own, as it does for a
// label cut short.
func hoverWords(screen *unison.HeadlessScreen, w *kvitui.Window) []string {
	words := tipWords(screen, w)
	if own := screen.TooltipWindow(w.Window); own != nil {
		screen.Do(func() { words = append(words, own.Content().Accessibility.Name) })
	}
	return words
}

// rest moves the pointer to a point and leaves it there until any tooltip is
// up.
func rest(screen *unison.HeadlessScreen, at geom.Point) {
	screen.MouseMove(at, 0)
	settle(screen, 700*time.Millisecond)
}

func TestAWholeTooltipShowsOverWhatThePanelHolds(t *testing.T) {
	type holder struct {
		what        string
		panel       unison.Paneler
		first, next *kvitui.Label
		tip         *kvitui.Tooltip
	}
	var holders []*holder
	screen, _, w := windowSession(t, func(ui *kvitui.UI) (out []unison.Paneler) {
		for _, what := range []string{"a row", "a card", "a plain panel"} {
			h := &holder{what: what, first: kvitui.NewLabel(ui, "Harlow depot"), next: kvitui.NewLabel(ui, "17 March 2026")}
			switch what {
			case "a row":
				h.panel = kvitui.NewListRow(ui, h.first, h.next)
			case "a card":
				h.panel = kvitui.NewCard(ui, h.first, h.next)
			default:
				h.panel = kvitui.Row(ui, kvitui.SizeSpace, h.first, h.next)
			}
			h.tip = wholeTip(ui, h.panel)
			h.tip.Stays = true
			holders = append(holders, h)
			out = append(out, kvitui.Width(ui, kvitui.Px(300), h.panel))
		}
		return out
	})
	shown := func(h *holder) (s bool) {
		screen.Do(func() { s = h.tip.Shown() })
		return s
	}
	for _, h := range holders {
		screen.MouseMove(screen.PanelCenter(h.first), 0)
		settle(screen, 300*time.Millisecond)
		if shown(h) {
			t.Errorf("over a label inside %s the tooltip showed before half a second", h.what)
		}
		waitFor(t, screen, "the tooltip over a label inside "+h.what, h.tip.Shown)
		var up *unison.Panel
		screen.Do(func() { up = w.Popups()[0].Panel.AsPanel() })
		// Onto the panel between the labels, and onto the next label: the same
		// tooltip stays up throughout.
		from, to := screen.PanelCenter(h.first), screen.PanelCenter(h.next)
		for i := range 11 {
			screen.MouseMove(geom.NewPoint(from.X+(to.X-from.X)*float32(i)/10, from.Y+(to.Y-from.Y)*float32(i)/10), 0)
			screen.Sync()
			var same bool
			screen.Do(func() { same = len(w.Popups()) == 1 && w.Popups()[0].Panel.AsPanel() == up })
			if !same {
				t.Fatalf("the tooltip of %s closed as the pointer moved from one label to the next", h.what)
			}
		}
		screen.MouseMove(elsewhere, 0)
		screen.Sync()
		if shown(h) || len(tipWords(screen, w)) != 0 {
			t.Errorf("the tooltip of %s stayed after the pointer left it", h.what)
		}
	}
	// From one panel straight to the next, each shows its own.
	screen.MouseMove(screen.PanelCenter(holders[0].first), 0)
	waitFor(t, screen, "the first tooltip", holders[0].tip.Shown)
	screen.MouseMove(screen.PanelCenter(holders[1].first), 0)
	screen.Sync()
	if shown(holders[0]) {
		t.Error("the row's tooltip stayed with the pointer on the card")
	}
	waitFor(t, screen, "the second tooltip", holders[1].tip.Shown)
}

// Over a part with words of its own, and over a control, the panel's tooltip
// gives way, from whichever side the pointer came, and shows again after it.
func TestAWholeTooltipGivesWayToWhatThePanelHolds(t *testing.T) {
	const long = "A category name much too long for the narrow room it is given here"
	// unison's own tooltip, which a label cut short has, waits a second and a
	// half.
	delay := unison.DefaultTooltipTheme.Delay
	unison.DefaultTooltipTheme.Delay = 500 * time.Millisecond
	t.Cleanup(func() { unison.DefaultTooltipTheme.Delay = delay })
	type part struct {
		what  string
		panel unison.Paneler
		want  []string
	}
	var tip *kvitui.Tooltip
	var plain *kvitui.Label
	var parts []part
	screen, _, w := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		plain = kvitui.NewLabel(ui, "Plain words")
		// A square with a tooltip, around a dot that takes the pointer from it.
		dot := box(8, 8)
		square := kvitui.Row(ui, kvitui.Px(0), kvitui.Left(dot))
		kvitui.AddTooltip(ui, square, func() string { return "Needs a look" }).Whole = true
		mark := box(20, 20)
		kvitui.AddTooltip(ui, mark, func() string { return "Settled" })
		silent := box(20, 20)
		kvitui.AddTooltip(ui, silent, func() string { return "" })
		cut, uncut := kvitui.NewLabel(ui, long), kvitui.NewLabel(ui, "Rent")
		chip := kvitui.NewChip(ui, "Stale")
		chip.Explanation = "Nothing was imported for 40 days."
		stop := kvitui.NewButton(ui, "Stop")
		off := kvitui.NewButton(ui, "Off")
		off.SetEnabled(false)
		link := kvitui.NewLink(ui, "Open the ledger")
		check := kvitui.NewCheck(ui, "Settled")
		field := kvitui.NewField(ui)
		plainRow := kvitui.NewListRow(ui, kvitui.NewLabel(ui, "Only words"))
		pressed := kvitui.NewListRow(ui, kvitui.NewLabel(ui, "Opens the account"))
		pressed.Interactive, pressed.NoOpensMark = true, true
		cutCell := kvitui.NewCell(ui, kvitui.CellText, kvitui.CellValue{Text: "Harlow", FullText: "Harlow depot, 14 Mill Lane"})
		shortCell := kvitui.NewCell(ui, kvitui.CellText, kvitui.CellValue{Text: "Harlow"})
		parts = []part{
			{"a mark with a tooltip", mark, []string{"Settled"}},
			{"a mark whose tooltip has no words", silent, []string{wholeWords}},
			{"a dot inside a square with a tooltip", dot, []string{"Needs a look"}},
			{"a label cut short", cut, []string{long}},
			{"a label that fits", uncut, []string{wholeWords}},
			{"a chip with an explanation", chip, []string{"Nothing was imported for 40 days."}},
			{"a button", stop, nil},
			{"a disabled button", off, nil},
			{"a link", link, nil},
			{"a check box", check, nil},
			{"a field", field, nil},
			{"the words of a row that cannot be pressed", plainRow.Children()[0], []string{wholeWords}},
			{"the words of a row that can be pressed", pressed.Children()[0], nil},
			{"a cell with more to say", cutCell, []string{"Harlow depot, 14 Mill Lane"}},
			{"a cell that says it all", shortCell, []string{wholeWords}},
		}
		card := kvitui.NewCard(ui, plain, kvitui.Left(square), kvitui.Left(mark), kvitui.Left(silent),
			kvitui.Left(kvitui.Width(ui, kvitui.Px(90), cut)), kvitui.Left(uncut), kvitui.Left(chip), kvitui.Left(stop), kvitui.Left(off),
			kvitui.Left(link), kvitui.Left(check), field, plainRow, pressed,
			kvitui.Left(kvitui.Width(ui, kvitui.Px(120), cutCell)), kvitui.Left(kvitui.Width(ui, kvitui.Px(120), shortCell)))
		tip = wholeTip(ui, card)
		tip.Stays, tip.Focus = true, kvitui.TipFocusNone
		return []unison.Paneler{kvitui.Width(ui, kvitui.Px(300), card)}
	})
	// Which tooltip the window tells the pointer is there, for every part.
	told := func() (on bool) {
		screen.Do(func() { on = slices.Contains(w.WholeTipsTold(), tip) })
		return on
	}
	for _, p := range parts {
		want := slices.Equal(p.want, []string{wholeWords})
		for _, from := range []struct {
			what string
			at   geom.Point
		}{{"outside", elsewhere}, {"inside", screen.PanelCenter(plain)}} {
			screen.MouseMove(from.at, 0)
			screen.Sync()
			screen.MouseMove(screen.PanelCenter(p.panel), 0)
			screen.Sync()
			if got := told(); got != want {
				t.Errorf("over %s, come to from %s the panel, the panel's tooltip is to show %v, want %v", p.what, from.what, got, want)
			}
		}
	}
	// What a reader sees, waiting for the tooltips themselves.
	for _, p := range parts {
		switch p.what {
		case "a mark with a tooltip", "a label cut short", "a button":
		default:
			continue
		}
		at := screen.PanelCenter(p.panel)
		screen.MouseMove(elsewhere, 0)
		rest(screen, at)
		if got := hoverWords(screen, w); !slices.Equal(got, p.want) {
			t.Errorf("over %s, come to from outside the panel, the tooltips say %q, want %q", p.what, got, p.want)
		}
		rest(screen, screen.PanelCenter(plain))
		if got := hoverWords(screen, w); !slices.Equal(got, []string{wholeWords}) {
			t.Errorf("back on the panel's plain words from %s, the tooltips say %q", p.what, got)
		}
		rest(screen, at)
		if got := hoverWords(screen, w); !slices.Equal(got, p.want) {
			t.Errorf("over %s, come to from inside the panel, the tooltips say %q, want %q", p.what, got, p.want)
		}
	}
}

// What the panel holds may be replaced, and the panel itself moved, without
// the tooltip being added again; Whole may be set once the panel is shown.
func TestAWholeTooltipOutlivesWhatThePanelHeld(t *testing.T) {
	var ui *kvitui.UI
	var row *unison.Panel
	var tip *kvitui.Tooltip
	var label *kvitui.Label
	screen, _, w := windowSession(t, func(u *kvitui.UI) []unison.Paneler {
		ui = u
		label = kvitui.NewLabel(ui, "Before")
		row = kvitui.Row(ui, kvitui.Px(0), label).AsPanel()
		tip = kvitui.AddTooltip(ui, row, func() string { return wholeWords })
		tip.Stays = true
		return []unison.Paneler{kvitui.Left(row)}
	})
	screen.MouseMove(screen.PanelCenter(label), 0)
	settle(screen, 700*time.Millisecond)
	if len(tipWords(screen, w)) != 0 {
		t.Fatal("without Whole the tooltip showed over a label that covers the panel")
	}
	screen.MouseMove(elsewhere, 0)
	replace := func(words string) {
		screen.Do(func() {
			row.RemoveAllChildren()
			label = kvitui.NewLabel(ui, words)
			row.AddChild(label)
			row.MarkForLayoutRecursivelyUpward()
			w.ValidateLayout()
		})
		screen.Sync()
	}
	screen.Do(func() { tip.Whole = true })
	replace("After")
	screen.MouseMove(screen.PanelCenter(label), 0)
	waitFor(t, screen, "the tooltip over the new words", tip.Shown)
	// Replaced under the resting pointer, it stays.
	replace("And after that")
	screen.MouseMove(screen.PanelCenter(label), 0)
	screen.Sync()
	if got := tipWords(screen, w); !slices.Equal(got, []string{wholeWords}) {
		t.Errorf("with the words under the pointer replaced the tooltips say %q", got)
	}
	screen.MouseMove(elsewhere, 0)
	screen.Sync()
	if len(tipWords(screen, w)) != 0 {
		t.Error("the tooltip stayed after the pointer left")
	}
	// The panel moved to another place in the window, at the size it had.
	screen.Do(func() {
		row.RemoveFromParent()
		w.SetBody(kvitui.Column(ui, kvitui.SizeSpace, kvitui.Left(row)))
		w.ValidateLayout()
	})
	screen.MouseMove(screen.PanelCenter(label), 0)
	waitFor(t, screen, "the tooltip of the panel moved", tip.Shown)
}

// A press hides a tooltip that does not stay until the pointer comes back, a
// part under a popup or scrolled out of view does not count, and a caller who
// tells the tooltip where the pointer is still does.
func TestWhenAWholeTooltipIsNotShown(t *testing.T) {
	var card *kvitui.Card
	var words, far, told *kvitui.Label
	var tip, farTip, toldTip *kvitui.Tooltip
	var scroll *kvitui.Region
	screen, _, w := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		words = kvitui.NewLabel(ui, "Harlow depot")
		card = kvitui.NewCard(ui, words)
		tip = wholeTip(ui, card)
		far = kvitui.NewLabel(ui, "Far down")
		farRow := kvitui.Row(ui, kvitui.Px(0), far)
		farTip = wholeTip(ui, farRow)
		scroll = kvitui.NewRegion(ui, kvitui.Stack(ui, nil, kvitui.Left(box(100, 300)), farRow))
		told = kvitui.NewLabel(ui, "Told")
		toldRow := kvitui.Row(ui, kvitui.Px(0), told)
		toldTip = wholeTip(ui, toldRow)
		toldTip.HoverTold = true
		return []unison.Paneler{kvitui.Width(ui, kvitui.Px(200), card), kvitui.Height(ui, kvitui.Px(80), scroll), kvitui.Left(toldRow)}
	})
	shown := func(tip *kvitui.Tooltip) (s bool) {
		screen.Do(func() { s = tip.Shown() })
		return s
	}
	at := screen.PanelCenter(words)
	screen.MouseMove(at, 0)
	waitFor(t, screen, "the tooltip", tip.Shown)
	screen.Click(at)
	screen.MouseMove(geom.NewPoint(at.X+2, at.Y), 0)
	settle(screen, 700*time.Millisecond)
	if shown(tip) {
		t.Error("after a press on the words the tooltip is still up, or came back with the pointer still there")
	}
	screen.MouseMove(elsewhere, 0)
	screen.Sync()
	screen.MouseMove(at, 0)
	waitFor(t, screen, "the tooltip once the pointer came back", tip.Shown)

	// A popup over the card, as a menu is.
	var hide func()
	screen.Do(func() {
		hide = w.Show(&kvitui.Popup{Panel: box(10, 10), Place: func(geom.Rect, geom.Size) geom.Rect {
			return w.Content().RectFromRoot(card.RectToRoot(card.ContentRect(true)))
		}})
	})
	screen.MouseMove(geom.NewPoint(at.X+1, at.Y), 0)
	settle(screen, 700*time.Millisecond)
	if shown(tip) {
		t.Error("the tooltip shows with the panel under a popup")
	}
	screen.Do(func() { hide() })
	screen.Sync()

	// The row scrolled out of view is below the region, where the pointer is
	// on what is drawn there.
	screen.MouseMove(screen.PanelCenter(far), 0)
	settle(screen, 700*time.Millisecond)
	if shown(farTip) {
		t.Error("the tooltip shows for a panel scrolled out of view")
	}

	screen.MouseMove(screen.PanelCenter(told), 0)
	settle(screen, 700*time.Millisecond)
	if shown(toldTip) {
		t.Error("a tooltip with HoverTold followed the pointer itself")
	}
	screen.Do(func() { toldTip.SetHovered(true) })
	waitFor(t, screen, "the told tooltip", toldTip.Shown)
}

// The tooltip of a row as wide as its surface lies over the row's trailing
// half. It stays up with the pointer on it, and gives way there to a part of
// the row that answers for itself.
func TestAWholeTooltipStaysWithThePointerOnIt(t *testing.T) {
	var row *kvitui.ListRow
	var name *kvitui.Label
	var button *kvitui.Button
	var tip *kvitui.Tooltip
	screen, _, w := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		name = kvitui.NewLabel(ui, "Harlow depot")
		name.SetLayoutData(&unison.FlexLayoutData{HGrab: true})
		button = kvitui.NewButton(ui, "Stop")
		row = kvitui.NewListRow(ui, name, button)
		row.Height = kvitui.Px(60)
		tip = wholeTip(ui, row)
		tip.Stays = true
		return []unison.Paneler{kvitui.FullWidth(row)}
	})
	screen.MouseMove(screen.PanelCenter(name), 0)
	waitFor(t, screen, "the tooltip", tip.Shown)
	var lies, over geom.Rect
	screen.Do(func() {
		p := w.Popups()[0].Panel.AsPanel()
		lies = p.RectToRoot(p.ContentRect(true))
		over = row.RectToRoot(row.ContentRect(true))
	})
	if !over.Contains(lies) {
		t.Fatalf("the tooltip at %v is not over the row at %v, so this tests nothing", lies, over)
	}
	for _, x := range []float32{0.1, 0.2, 0.3} {
		screen.MouseMove(geom.NewPoint(lies.X+lies.Width*x, lies.CenterY()), 0)
		screen.Sync()
		if got := tipWords(screen, w); !slices.Equal(got, []string{wholeWords}) {
			t.Fatalf("with the pointer on the tooltip the tooltips say %q", got)
		}
	}
	on := screen.PanelCenter(button)
	if !on.In(lies) {
		t.Fatalf("the button at %v is not under the tooltip at %v", on, lies)
	}
	screen.MouseMove(on, 0)
	screen.Sync()
	if got := tipWords(screen, w); len(got) != 0 {
		t.Errorf("with the pointer over the button under the tooltip the tooltips say %q", got)
	}
}

// A segmented control that is disabled says why in one tooltip for the whole
// strip, which stays up from one segment to the next, in place of the tooltip
// of the panel it stands in. It says nothing while it can be used, and nothing
// without a reason. A screen reader is told the reason with the strip and with
// the chosen segment.
func TestADisabledSegmentedControlSaysWhyUnderThePointer(t *testing.T) {
	const reason = "The notes are being imported."
	var strip *kvitui.Segmented
	screen, ui, w := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		strip = kvitui.NewSegmented(ui, "Notes about", kvitui.Option{Value: "all", Label: "Every project"},
			kvitui.Option{Value: "recipes", Label: "recipes"}, kvitui.Option{Value: "orbit", Label: "Orbit"})
		strip.UnavailableReason = reason
		row := kvitui.Row(ui, kvitui.SizeSpace, kvitui.NewLabel(ui, "Show"), strip)
		wholeTip(ui, row)
		return []unison.Paneler{kvitui.Left(row)}
	})
	segments := strip.Children()
	from, to := screen.PanelCenter(segments[0]), screen.PanelCenter(segments[2])
	told := func(want ...string) {
		t.Helper()
		screen.Sync()
		for i, p := range []unison.Paneler{strip, segments[0], segments[1], segments[2]} {
			if n := screen.AccessibilityNodeFor(p); n == nil || n.Description != want[i] {
				t.Errorf("a screen reader is told %+v of part %d, want the description %q", n, i, want[i])
			}
		}
	}
	enable := func(on bool) {
		screen.Do(func() { strip.SetEnabled(on) })
		screen.Sync()
	}
	shows := func(when string, want ...string) {
		t.Helper()
		if got := hoverWords(screen, w); !slices.Equal(got, want) {
			t.Errorf("%s the tooltips are %q, want %q", when, got, want)
		}
	}
	told("", "", "", "")
	rest(screen, from)
	shows("over an enabled strip")

	enable(false)
	told(reason, reason, "", "")
	screen.MouseMove(elsewhere, 0)
	screen.Sync()
	screen.MouseMove(from, 0)
	settle(screen, 300*time.Millisecond)
	shows("before half a second over a disabled strip")
	waitFor(t, screen, "the reason", func() bool { return len(w.Popups()) == 1 })
	shows("over a disabled strip", reason)
	var up *unison.Panel
	screen.Do(func() { up = w.Popups()[0].Panel.AsPanel() })
	for i := range 11 {
		screen.MouseMove(geom.NewPoint(from.X+(to.X-from.X)*float32(i)/10, from.Y), 0)
		screen.Sync()
		var same bool
		screen.Do(func() { same = len(w.Popups()) == 1 && w.Popups()[0].Panel.AsPanel() == up })
		if !same {
			t.Fatal("the tooltip closed as the pointer moved from one segment to the next")
		}
	}

	enable(true)
	shows("over a strip enabled while its tooltip is up")
	told("", "", "", "")

	screen.Do(func() { strip.UnavailableReason = "" })
	enable(false)
	told("", "", "", "")
	screen.MouseMove(elsewhere, 0)
	screen.Sync()
	rest(screen, from)
	shows("over a disabled strip with no reason")

	// A tooltip of the app's own takes the place of the reason's.
	screen.Do(func() {
		strip.UnavailableReason = reason
		kvitui.AddTooltip(ui, strip, func() string { return "Import first" }).Whole = true
	})
	screen.MouseMove(elsewhere, 0)
	screen.Sync()
	rest(screen, to)
	shows("over a strip the app gave a tooltip", "Import first")
}
