package kvitui

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/kvit-s/kvit-ui/kvitui/palette"
	"github.com/kvit-s/kvit-ui/kvitui/text"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/accessibility"
	"github.com/richardwilkes/unison/enums/align"
	"github.com/richardwilkes/unison/enums/check"
	"github.com/richardwilkes/unison/enums/mod"
	"github.com/richardwilkes/unison/enums/role"
)

// CalendarMode is what a Calendar, or the calendar a CalendarPicker opens,
// chooses.
type CalendarMode int

const (
	// CalendarSingle chooses one day, held in Date.
	CalendarSingle CalendarMode = iota
	// CalendarRange chooses a start day and an end day, held in Start and
	// End. The first day chosen is the start, still open; the second
	// completes the range, and a third starts a new one. Choosing a day
	// before the start swaps the two, so the order a reader picks in does
	// not matter.
	CalendarRange
)

// calendarCellSize is the side of one day's cell. Two digits at the body
// size stand in it with room to spare, and seven cells and their gaps make
// a calendar narrow enough for a popover.
var calendarCellSize = Px(32)

// calendarWeekSize is the width of the week-number column: two digits at
// the small size, narrower than a day so the days keep their room.
var calendarWeekSize = Px(28)

// CalendarPreset is one preset range a Calendar shows in its preset row,
// beside the built-in ones where ShowPresets asks for them. Its Label is
// written on the button, in sentence case, and Start and End are its
// days, put in order and held inside Min and Max as the built-in presets
// are; a preset with no Start is not shown.
type CalendarPreset struct {
	Label      string
	Start, End time.Time
}

// CalendarSpan is a run of days marked with one label, such as a trip
// or a closure: every day from Start to End stands with the mark, the
// ends put in order, only their days used. A span with no End marks its
// Start day alone; a span with no Start or no Label marks nothing. Tone and Shape are the dot its days and its
// legend entry stand with: the tone a neutral dot, the shape a circle,
// unless the app sets them, so two spans can be told apart by shape as
// well as by the words a screen reader is told.
type CalendarSpan struct {
	Label      string
	Start, End time.Time
	Tone       Tone
	Shape      Shape
}

// Calendar is one month laid out as a grid of days, with buttons to the
// month before and after and a Today button; TwoMonths shows the next
// month beside it: the panel a scheduling page
// shows while the reader works, and the one a CalendarPicker opens in its
// popover. Days of the months on either side are drawn muted, and choosing
// one goes to its month.
//
// The chosen day is never told by colour alone: the chosen day is filled
// and its number is bold, today has a bar under its number as well as bold
// words, and a screen reader is told the whole date of every day, with
// "today", "start of range" or "end of range" after it where that applies.
//
// The grid is one stop in the Tab order. The arrow keys move the day the
// keyboard is on by a day or a week, Home and End to the ends of its week,
// Page Up and Page Down by a month and Shift with them by a year, taking
// the day to the same date in the other month where it has one and to its
// last day where it has not. Space or Return chooses the day the keyboard
// is on; a press chooses the day it lands on. While a range waits for its
// second day, the days between it and the pointer are tinted, so the
// reader sees the range before committing to it.
//
// Date, Start, End, Min, Max, WeekStartsOn, CustomPresets and what
// MarkDay answers are read each time the calendar is drawn and laid out,
// so an app may set them when something else changes and the calendar
// follows at its next layout; Choose, ChooseRange and Show make the same
// changes to the choice and, for the first two, run OnChoose.
type Calendar struct {
	unison.Panel
	ui    *UI
	Label string
	// Mode is CalendarSingle or CalendarRange.
	Mode CalendarMode
	// Date is the chosen day in CalendarSingle; zero is no choice yet.
	// Only its day is used.
	Date time.Time
	// Start and End are the chosen range in CalendarRange. Start without
	// End is a range half chosen, waiting for its second day; both zero is
	// no choice yet.
	Start, End time.Time
	// Min and Max bound the days that can be chosen: a day outside them is
	// drawn disabled and the arrows stop there. Zero is no bound. Only
	// their days are used.
	Min, Max time.Time
	// WeekStartsOn is the first column of the grid, Sunday unless set.
	WeekStartsOn time.Weekday
	// WeekNumbers shows the week's number at the head of each row, in
	// the ISO week reckoning, for apps that plan by week.
	WeekNumbers bool
	// TwoMonths shows the month after the shown one beside it, for
	// choosing a range that crosses a month end without paging. Each
	// month then keeps only its own days, the other month's days blank
	// where a single calendar draws them muted, so no day is shown twice.
	TwoMonths bool
	// ShowPresets shows preset ranges above the footer, in range mode:
	// Today and, except for This week, Last 7 days and Last 30 days,
	// each ending today; This week is the whole week today stands in
	// (by WeekStartsOn), including its future days,
	// Last 7 days and Last 30 days, each ending today; This week is
	// the exception, the whole week today stands in, including its
	// future days. A preset is
	// held inside Min and Max, and the one matching the choice is
	// marked; a preset wholly outside the bounds is dimmed, saying why.
	ShowPresets bool
	// CustomPresets are preset ranges the app supplies, shown in the
	// same row after the built-in ones, in range mode, whether or not
	// ShowPresets is set. See CalendarPreset.
	CustomPresets []CalendarPreset
	// DisabledWeekdays are the weekdays that cannot be chosen, such as
	// Sunday for a calendar that closes on Sundays. A day on one is
	// drawn disabled, the arrow keys step past it, and a range or a
	// preset lands its ends on choosable days. All seven off leaves
	// nothing to choose.
	DisabledWeekdays []time.Weekday
	// MarkedSpans are runs of days marked alike. A day a span covers
	// takes the first such span's label, ahead of what MarkDay returns
	// for it.
	MarkedSpans []CalendarSpan
	// MarkDay says what a day is, where days stand apart: weekends, a
	// holiday, a deadline. It returns the day's mark in words, such as
	// "Weekend" or "Holiday", or "" where the day is ordinary. A marked
	// day's number is bold with a dot beside it, and a screen reader is
	// told the mark after the date. It is asked for each day shown, at
	// every layout, so what it answers from may change and the calendar
	// follows. nil marks nothing.
	MarkDay func(day time.Time) string
	// HighlightThisWeek draws a bar under every day of the week today
	// stands in, by WeekStartsOn, as today has its own bar under its
	// number. The bar is the mark, with the words' weight unchanged, so
	// the week is told by shape and not by colour alone.
	HighlightThisWeek bool
	// ShowDayOfYear states the chosen day's place in its year in the
	// footer: "Day 349", or for a range "Days 350–354". Nothing stands
	// there with nothing chosen.
	ShowDayOfYear bool
	// ShowMarkLegend shows, under the grid, one entry for each mark the
	// months on show carry: the mark's dot and its words. It stands only
	// where a shown day is marked.
	ShowMarkLegend bool
	// OnChoose runs after a day is chosen, in a range after the first day
	// and again after the second completes it. Read Date, Start or End for
	// what was chosen.
	OnChoose func()

	monthBtn   *Button
	prev       *IconButton
	next       *IconButton
	today      *Button
	clearBtn   *Button
	presetRow  *unison.Panel
	presetFlow *FlowLayout
	presetBtns []*Button
	legendRow  *unison.Panel
	legendFlow *FlowLayout
	dayOfYear  *Label
	// markCache holds mark answers across layouts, keyed by day, for
	// the MarkDay and spans in force when markCacheFor was set: repeated
	// size questions and a rebuild reuse them rather than asking again.
	// It is cleared by a task after the layout that filled it, so answers
	// an app changes underneath the same function are picked up at the
	// next layout while sizing within one pass reuses them.
	markCache        map[string]calendarMarkResult
	markCacheFor     string
	markClearPending bool
	// legendLabels are the marks of the months on show, in the order
	// their first day stands, and legendSig what the legend row was
	// built from.
	legendLabels []calendarLegendEntry
	legendSig    string
	presetDefs   []calendarPresetDef
	beforePreset func()
	presetMemo   string
	presetMemoOk bool
	// presetButtonsSig is the presets the buttons were built from, and
	// presetSig and markSig what sync last rebuilt from, so a change to
	// CustomPresets or to what MarkDay answers is picked up.
	presetButtonsSig string
	presetSig        string
	markSig          string
	panes            []*calendarPane
	headerRow        *unison.Panel
	footerRow        *unison.Panel
	daysView         *unison.Panel
	monthsView       *unison.Panel
	months           []*Button
	// picking is in the month-and-year view, pickYear the year its
	// buttons stand in.
	picking  bool
	pickYear int
	// shown is the first day of the month on show, active the day the
	// keyboard is on, hover the day the pointer is over while a range
	// waits for its second day.
	shown  time.Time
	active time.Time
	hover  time.Time
	// lastAnchor is the anchor the exported fields held at the last sync,
	// so adopting an app's change does not chase the keyboard.
	lastAnchor time.Time
	// applied is the exported state the cells were last built from, so a
	// change an app makes to the fields is adopted once and moving the
	// keyboard within the grid is not mistaken for one.
	applied calendarState
	ready   bool
}

// calendarPresetDef is one preset as rebuilt: its range held inside the
// bounds, and whether it stands wholly outside them.
type calendarPresetDef struct {
	id         int
	label      string
	start, end time.Time
	disabled   bool
}

type calendarState struct {
	mode                       CalendarMode
	date, start, end, min, max time.Time
	weekStartsOn               time.Weekday
	weekNumbers                bool
	twoMonths                  bool
	showPresets                bool
	mins, minsEnd              int
	secs, secsEnd              int
	weekdaysOff                [7]bool
	showMarkLegend             bool
	highlightWeek              bool
	showDayOfYear              bool
	today                      time.Time
}

// NewCalendar returns a calendar showing the current month, today under
// the keyboard and nothing chosen.
func NewCalendar(ui *UI, label string) *Calendar {
	c := &Calendar{ui: ui, Label: label}
	c.Self = c
	today := calendarToday()
	c.active, c.shown = today, calendarMonth(today)

	c.prev = NewIconButton(ui, "chevron-left", "Previous month")
	c.next = NewIconButton(ui, "chevron-right", "Next month")
	c.prev.OnClick = func() { c.stepHeader(-1) }
	c.next.OnClick = func() { c.stepHeader(1) }
	c.monthBtn = NewButton(ui, "")
	c.monthBtn.Form = ButtonFlat
	c.monthBtn.Checkable = true
	c.monthBtn.OnClick = c.togglePicking
	c.headerRow = Line(ui, SizeSpaceNear, c.prev, Grow(c.monthBtn), c.next)
	c.AddChild(c.headerRow)
	makePane := func(index int) *calendarPane {
		pane := &calendarPane{index: index}
		pane.title = NewLabel(ui, "")
		pane.title.Role, pane.title.Weight, pane.title.Align = RoleStrong, text.Bold, text.AlignMiddle
		pane.weekdays = make([]*Label, 7)
		pane.weekdaysRow = unison.NewPanel()
		pane.headLayout = &spaced{FlexLayout: unison.FlexLayout{Columns: 7}, ui: ui, gap: SizeSpaceTight}
		pane.weekdaysRow.SetLayout(pane.headLayout)
		for i := range pane.weekdays {
			l := NewLabel(ui, "")
			l.Role, l.Ink, l.Align = RoleCaption, InkTextMuted, text.AlignMiddle
			l.SetLayoutData(&unison.FlexLayoutData{HAlign: align.Start, VAlign: align.Start})
			pane.weekdays[i] = l
			pane.weekdaysRow.AddChild(Width(ui, calendarCellSize, l))
		}
		pane.weekHeadLabel = NewLabel(ui, "")
		pane.weekHeadLabel.Role, pane.weekHeadLabel.Ink, pane.weekHeadLabel.Align = RoleCaption, InkTextMuted, text.AlignMiddle
		pane.weekHead = Width(ui, calendarWeekSize, pane.weekHeadLabel)

		grid := unison.NewPanel()
		pane.grid = grid
		pane.gridLayout = &spaced{FlexLayout: unison.FlexLayout{Columns: 7}, ui: ui, gap: SizeSpaceTight}
		grid.SetLayout(pane.gridLayout)
		for range 42 {
			cell := &calendarDay{c: c, pane: index}
			cell.Self = cell
			cell.initControl(ui, func() {
				day := cell.date
				hadFocus := holdsKeyboard(cell.AsPanel())
				c.choose(day)
				if hadFocus {
					if next := c.cellFor(day); next != nil {
						next.Focus()
					}
				}
			}, unison.KeySpace, unison.KeyReturn, unison.KeyNumPadEnter)
			cell.rove(c.syncStop)
			cell.pressKeys = buttonKeys
			cell.ringRadius = func() float32 {
				if l, ok := ui.systemLook(); ok {
					if l.look == LookMac {
						return float32(calendarCellSize.Of(ui)) / 2
					}
					return l.px(l.m.Radius)
				}
				return float32(calendarCellSize.Of(ui)) / 2
			}
			cell.SetSizer(cell.sizes)
			cell.DrawCallback = cell.draw
			// The mark's words on hover and on keyboard focus, where
			// two marks could be told apart by shape or colour alone.
			cell.tip = func() string { return cell.mark }
			keys := cell.KeyDownCallback
			cell.KeyDownCallback = func(key unison.KeyCode, mods mod.Modifiers, repeat bool) bool {
				if c.move(cell, key, mods) {
					return true
				}
				return keys(key, mods, repeat)
			}
			enter, move, exit := cell.MouseEnterCallback, cell.MouseMoveCallback, cell.MouseExitCallback
			cell.MouseEnterCallback = func(where geom.Point, m mod.Modifiers) bool {
				c.hoverDay(cell)
				return enter(where, m)
			}
			cell.MouseMoveCallback = func(where geom.Point, m mod.Modifiers) bool {
				c.hoverDay(cell)
				return move(where, m)
			}
			cell.MouseExitCallback = func() bool {
				c.hover = time.Time{}
				c.MarkForRedraw()
				return exit()
			}
			cell.SetLayoutData(&unison.FlexLayoutData{HAlign: align.Start, VAlign: align.Start})
			pane.cells = append(pane.cells, cell)
			grid.AddChild(cell)
		}
		for range 6 {
			wl := NewLabel(ui, "")
			wl.Role, wl.Ink, wl.Align = RoleCaption, InkTextMuted, text.AlignMiddle
			pane.weekCells = append(pane.weekCells, wl)
		}
		pane.panel = Column(ui, SizeSpaceNear, pane.title, pane.weekdaysRow, grid)
		return pane
	}
	c.panes = []*calendarPane{makePane(0), makePane(1)}
	c.daysView = Row(ui, SizeSpaceLoose, c.panes[0].panel, c.panes[1].panel)
	c.monthsView = unison.NewPanel()
	c.monthsView.SetLayout(&spaced{FlexLayout: unison.FlexLayout{Columns: 3}, ui: ui, gap: SizeSpaceTight})
	c.monthsView.Hidden = true
	for m := time.January; m <= time.December; m++ {
		month := m
		b := NewButton(ui, month.String())
		b.Form = ButtonFlat
		b.Checkable = true
		b.SetLayoutData(&unison.FlexLayoutData{HAlign: align.Fill, HGrab: true})
		b.OnClick = func() { c.pickMonth(month) }
		keys := b.KeyDownCallback
		b.KeyDownCallback = func(key unison.KeyCode, mods mod.Modifiers, repeat bool) bool {
			if key == unison.KeyEscape {
				c.picking = false
				c.rebuild()
				c.focusActive()
				return true
			}
			return keys(key, mods, repeat)
		}
		c.months = append(c.months, b)
		c.monthsView.AddChild(b)
	}
	c.AddChild(c.daysView)
	c.AddChild(c.monthsView)

	c.today = NewButton(ui, "Choose today")
	c.today.Form = ButtonFlat
	c.today.OnClick = func() { c.Choose(calendarToday()) }
	c.clearBtn = NewButton(ui, "Clear date")
	c.clearBtn.Form = ButtonFlat
	c.clearBtn.OnClick = c.Clear
	c.dayOfYear = NewLabel(ui, "")
	c.dayOfYear.Role, c.dayOfYear.Ink = RoleSmall, InkTextMuted
	c.footerRow = unison.NewPanel()
	c.footerRow.SetLayout(NewFlowLayout(ui, SizeSpaceNear))
	c.footerRow.AddChild(c.today)
	c.footerRow.AddChild(c.clearBtn)
	c.footerRow.AddChild(c.dayOfYear)
	c.AddChild(c.footerRow)

	c.legendRow = unison.NewPanel()
	c.legendFlow = NewFlowLayout(ui, SizeSpaceNear)
	c.legendRow.SetLayout(c.legendFlow)
	c.legendRow.SetLayoutData(&unison.FlexLayoutData{HAlign: align.Fill, HGrab: true})
	c.AddChild(c.legendRow)
	c.presetRow = unison.NewPanel()
	c.presetFlow = NewFlowLayout(ui, SizeSpaceNear)
	c.presetRow.SetLayout(c.presetFlow)
	c.presetRow.SetLayoutData(&unison.FlexLayoutData{HAlign: align.Fill, HGrab: true})
	c.AddChild(c.presetRow)

	for _, child := range c.Children() {
		child.SetLayoutData(&unison.FlexLayoutData{HAlign: align.Fill, HGrab: true})
	}
	c.SetLayout(syncing{Layout: &spaced{FlexLayout: unison.FlexLayout{Columns: 1}, ui: ui, gap: SizeSpaceNear}, sync: c.sync})
	return c
}

// calendarPane is one month of the days view: its heading, weekday row
// and grid. A calendar has two, the second shown only where TwoMonths
// asks for the month after beside the shown one.
type calendarPane struct {
	index         int
	title         *Label
	weekdays      []*Label
	weekdaysRow   *unison.Panel
	headLayout    *spaced
	grid          *unison.Panel
	gridLayout    *spaced
	weekHead      *unison.Panel
	weekHeadLabel *Label
	weekCells     []*Label
	gridWeeks     bool
	panel         *unison.Panel
	cells         []*calendarDay
}

// calendarDay is one day in the grid.
type calendarDay struct {
	control
	c         *Calendar
	date      time.Time
	pane      int
	blank     bool   // another shown month's day, where two months stand together
	mark      string // the day's mark: a span's label, ahead of MarkDay's, "" for an ordinary day
	markTone  Tone   // a span's tone, where the mark is a span's
	markShape Shape  // a span's shape
	fromSpan  bool
}

func (d *calendarDay) sizes(geom.Size) (minSize, prefSize, maxSize geom.Size) {
	side := float32(calendarCellSize.Of(d.ui))
	size := geom.NewSize(side, side)
	return size, size, size
}

// chosen reports whether the day is an endpoint of the choice: the chosen
// day in a single calendar, the start or end of a range.
func (d *calendarDay) chosen() bool {
	c := d.c
	switch c.Mode {
	case CalendarRange:
		return (!c.Start.IsZero() && sameCalendarDay(c.Start, d.date)) ||
			(!c.End.IsZero() && sameCalendarDay(c.End, d.date))
	default:
		return !c.Date.IsZero() && sameCalendarDay(c.Date, d.date)
	}
}

// inRange reports whether the day stands inside the chosen range, or
// inside the range the pointer is drawing while the second day is awaited.
func (d *calendarDay) inRange() bool {
	c := d.c
	if c.Mode != CalendarRange {
		return false
	}
	start, end := calendarDayOf(c.Start), calendarDayOf(c.End)
	if c.End.IsZero() && !c.hover.IsZero() {
		end = c.hover
	}
	if start.IsZero() || end.IsZero() || d.chosen() {
		return false
	}
	if cmpCalendarDay(start, end) > 0 {
		start, end = end, start
	}
	return cmpCalendarDay(d.date, start) >= 0 && cmpCalendarDay(d.date, end) <= 0
}

// wordsLook is the weight and ink of the day's number now.
func (d *calendarDay) wordsLook() (int, palette.Color) {
	c, t := d.c, d.ui.Theme.Tokens()
	weight, ink := text.Regular, t.TextPrimary
	own := c.shown
	if c.TwoMonths && d.pane > 0 {
		own = c.shown.AddDate(0, 1, 0)
	}
	if d.date.Month() != own.Month() || d.date.Year() != own.Year() {
		ink = t.TextMuted
	}
	if d.chosen() {
		weight, ink = text.Bold, c.ui.labelOn(t.Accent)
	} else if sameCalendarDay(d.date, calendarToday()) || d.mark != "" {
		weight = text.Bold
	}
	if !d.Enabled() {
		ink = t.TextDisabled
	}
	return weight, ink
}

func (d *calendarDay) draw(gc *unison.Canvas, _ geom.Rect) {
	if d.blank {
		return
	}
	if l, ok := d.ui.systemLook(); ok {
		d.drawLook(gc, l)
		return
	}
	t, m := d.ui.Theme.Tokens(), d.ui.Interface
	p := painterFor(gc, d.ui)
	r := d.ContentRect(false)
	cell := float32(calendarCellSize.Of(d.ui))
	radius := cell / 2
	switch {
	case d.chosen() && d.Enabled():
		p.round(r, radius, t.Accent)
	case d.inRange() && d.Enabled():
		p.fill(r, t.SelectionTint)
		if d.pressed {
			p.round(r, radius, t.SelectionTint)
		}
	case d.pressed && d.Enabled():
		p.round(r, radius, t.SelectionTint)
	case d.hovered && d.Enabled():
		p.round(r, radius, t.HoverTint)
	}
	weight, ink := d.wordsLook()
	words := d.ui.Fonts.Layout([]text.Span{{Text: fmt.Sprint(d.date.Day()),
		Style: d.ui.Type(RoleBody, weight, ink)}}, text.Options{})
	w, h := words.Size()
	words.Draw(gc, r.X+(r.Width-w)/2, r.Y+(r.Height-h)/2)
	{
		weekInk := t.TextMuted
		switch {
		case !d.Enabled():
			weekInk = t.TextDisabled
		case d.chosen():
			weekInk = d.ui.labelOn(t.Accent)
		}
		d.drawWeekBar(gc, weekInk)
	}
	if sameCalendarDay(d.date, calendarToday()) {
		// A bar under the number, where bold alone would be the only
		// second channel beside the words' colour.
		barW := cell / 3
		barH := max(float32(m.Hairline()), float32(m.Px(2)))
		inset := float32(m.SpaceTight())
		barInk := ink
		if d.chosen() && d.Enabled() {
			barInk = d.ui.labelOn(t.Accent)
		}
		p.fill(geom.NewRect(r.X+(r.Width-barW)/2, r.Bottom()-inset-barH, barW, barH), barInk)
	}
	dotInk := t.Accent
	switch {
	case !d.Enabled():
		dotInk = t.TextDisabled
	case d.chosen():
		dotInk = d.ui.labelOn(t.Accent)
	case d.fromSpan:
		dotInk = d.markTone.color(t)
	}
	d.drawMarkDot(gc, dotInk, w, h)
}

// drawLook draws a day as a system calendar does: Windows fills the chosen
// day with the accent in a rounded square and rings today in it, the Mac
// fills it in a disc. The range between two days is tinted across, as
// either system tints it. Today is bold and ringed, never colour alone.
func (d *calendarDay) drawLook(gc *unison.Canvas, l systemLook) {
	t, m := l.t, d.ui.Interface
	p := painterFor(gc, d.ui)
	r := d.ContentRect(false)
	radius := l.px(l.m.Radius)
	if l.look == LookMac {
		radius = float32(calendarCellSize.Of(d.ui)) / 2
	}
	accent := func() tokens.Tint {
		switch {
		case !d.Enabled():
			return l.c.AccentDisabled
		case d.pressed:
			return l.c.AccentPressed
		case d.hovered:
			return l.c.AccentHover
		default:
			return l.c.Accent
		}
	}
	switch {
	case d.chosen():
		fill := accent()
		p.roundTint(r, radius, fill.Color, float32(fill.Share))
	case d.inRange() && d.Enabled():
		p.fill(r, t.SelectionTint)
		if ground := l.subtle(d.Enabled(), d.pressed, d.hovered); ground.Shown() {
			p.roundTint(r, radius, ground.Color, float32(ground.Share))
		}
	default:
		if ground := l.subtle(d.Enabled(), d.pressed, d.hovered); ground.Shown() {
			p.roundTint(r, radius, ground.Color, float32(ground.Share))
		}
	}
	if sameCalendarDay(d.date, calendarToday()) && d.Enabled() && !d.chosen() {
		ring := l.c.Accent
		inset := float32(m.Px(1))
		p.outlineTint(r.Inset(geom.NewUniformInsets(inset)), radius, float32(m.Px(2)), ring)
	}
	weight, ink := d.wordsLookLook(l)
	words := d.ui.Fonts.Layout([]text.Span{{Text: fmt.Sprint(d.date.Day()),
		Style: d.ui.Type(RoleBody, weight, ink)}}, text.Options{})
	w, h := words.Size()
	words.Draw(gc, r.X+(r.Width-w)/2, r.Y+(r.Height-h)/2)
	{
		weekInk := t.TextMuted
		switch {
		case !d.Enabled():
			weekInk = t.TextDisabled
		case d.chosen():
			weekInk = l.c.OnAccent.Over(l.c.Accent.Over(t.WindowBackground))
		}
		d.drawWeekBar(gc, weekInk)
	}
	dotInk := l.c.Accent.Over(t.WindowBackground)
	switch {
	case !d.Enabled() && !d.chosen():
		dotInk = t.TextDisabled
	case d.chosen() && d.fromSpan && d.Enabled():
		dotInk = l.c.OnAccent.Over(l.c.Accent.Over(t.WindowBackground))
	case d.fromSpan && d.Enabled():
		dotInk = d.markTone.color(t)
	case d.chosen():
		if d.Enabled() {
			dotInk = l.c.OnAccent.Over(l.c.Accent.Over(t.WindowBackground))
		} else {
			dotInk = l.c.OnAccentDisabled.Over(l.c.AccentDisabled.Over(t.WindowBackground))
		}
	}
	d.drawMarkDot(gc, dotInk, w, h)
}

// wordsLookLook is the weight and ink of a day's number in a system look.
func (d *calendarDay) wordsLookLook(l systemLook) (int, palette.Color) {
	c, t := d.c, l.t
	weight, ink := text.Regular, t.TextPrimary
	own := c.shown
	if c.TwoMonths && d.pane > 0 {
		own = c.shown.AddDate(0, 1, 0)
	}
	if d.date.Month() != own.Month() || d.date.Year() != own.Year() {
		ink = t.TextMuted
	}
	if d.chosen() {
		weight = text.Bold
		if d.Enabled() {
			ink = l.c.OnAccent.Over(l.c.Accent.Over(t.WindowBackground))
		} else {
			ink = l.c.OnAccentDisabled.Over(l.c.AccentDisabled.Over(t.WindowBackground))
		}
	} else if sameCalendarDay(d.date, calendarToday()) || d.mark != "" {
		weight = text.Bold
	}
	if !d.Enabled() && !d.chosen() {
		ink = t.TextDisabled
	}
	return weight, ink
}

// drawMarkDot draws the dot beside a marked day's number, in ink, at the
// number's top right: a shape beside the words, whatever their colour.
func (d *calendarDay) drawMarkDot(gc *unison.Canvas, ink palette.Color, numW, numH float32) {
	if d.mark == "" || d.blank {
		return
	}
	m := d.ui.Interface
	r := d.ContentRect(false)
	side := float32(m.Px(5))
	x := r.X + (r.Width-numW)/2 + numW + float32(m.Px(3))
	y := r.Y + (r.Height-numH)/2
	drawShape(gc, d.ui, geom.NewRect(x, y, side, side), d.markShape, false, ink)
}

// inThisWeek reports whether the day stands in the week today stands
// in, by the calendar's first weekday.
func (d *calendarDay) inThisWeek() bool {
	c := d.c
	if !c.HighlightThisWeek || d.blank {
		return false
	}
	today := calendarToday()
	back := (int(today.Weekday()) - int(c.WeekStartsOn) + 7) % 7
	start := today.AddDate(0, 0, -back)
	return cmpCalendarDay(d.date, start) >= 0 && cmpCalendarDay(d.date, start.AddDate(0, 0, 6)) <= 0
}

// drawWeekBar draws the bar under a day of this week: a hairline across
// most of the cell, under the number where today's thicker bar stands.
func (d *calendarDay) drawWeekBar(gc *unison.Canvas, ink palette.Color) {
	if !d.inThisWeek() {
		return
	}
	m := d.ui.Interface
	r := d.ContentRect(false)
	inset := float32(m.SpaceTight())
	bar := geom.NewRect(r.X+inset, r.Bottom()-inset-float32(m.Hairline()), r.Width-2*inset, float32(m.Hairline()))
	painterFor(gc, d.ui).fill(bar, ink)
}

// todaySuffix is what a screen reader is told after the day's full date.
func (d *calendarDay) suffix() string {
	var out []string
	if d.mark != "" {
		out = append(out, d.mark)
	}
	if sameCalendarDay(d.date, calendarToday()) {
		out = append(out, "today")
	}
	if d.inThisWeek() && !sameCalendarDay(d.date, calendarToday()) {
		out = append(out, "this week")
	}
	c := d.c
	if c.Mode == CalendarRange {
		switch {
		case !c.Start.IsZero() && sameCalendarDay(c.Start, d.date):
			out = append(out, "start of range")
		case !c.End.IsZero() && sameCalendarDay(c.End, d.date):
			out = append(out, "end of range")
		}
	}
	if len(out) == 0 {
		return ""
	}
	return ", " + strings.Join(out, ", ")
}

// ProvideAccessibility describes a day by its whole date, and whether it
// is the chosen one.
func (d *calendarDay) ProvideAccessibility(b *unison.AccessibilityBuilder) {
	n := b.Node()
	if d.blank {
		n.Role = role.None
		n.Name = ""
		return
	}
	c := d.c
	if c.Mode == CalendarRange {
		if n.Role == role.Auto {
			n.Role = role.Button
		}
	} else if n.Role == role.Auto {
		n.Role = role.RadioButton
	}
	n.Name = d.ui.dateLocaleFor().long(d.date) + d.suffix()
	n.Selected = d.chosen()
	if c.Mode != CalendarRange {
		n.HasCheck = true
		n.Checked = check.Off
		if d.chosen() {
			n.Checked = check.On
		}
	}
	if d.Enabled() {
		n.Actions = n.Actions.With(accessibility.Press)
	}
}

// PerformAccessibilityAction chooses the day for a screen reader.
func (d *calendarDay) PerformAccessibilityAction(req accessibility.ActionRequest) bool {
	if req.Action != accessibility.Press || !d.Enabled() {
		return false
	}
	d.c.choose(d.date)
	return true
}

// ProvideAccessibility names the calendar, by its label or by the month
// it shows where the app gave it none.
func (c *Calendar) ProvideAccessibility(b *unison.AccessibilityBuilder) {
	n := b.Node()
	if n.Role == role.Auto {
		n.Role = role.Group
	}
	if c.Label != "" {
		n.Name = c.Label
	} else {
		n.Name = "Calendar, " + c.ui.dateLocaleFor().monthOfYear(c.shown)
	}
}

// SetEnabled enables or disables the calendar, every day and button in it
// included. A disabled calendar still shows the choice it holds.
func (c *Calendar) SetEnabled(enabled bool) {
	c.Panel.SetEnabled(enabled)
	c.monthBtn.SetEnabled(enabled)
	for _, b := range c.months {
		b.SetEnabled(enabled)
	}
	// Rebuilt from the calendar's settings, so what the bounds and the
	// off weekdays had dimmed is dimmed again on re-enabling.
	c.sync()
	c.rebuild()
}

// state is the exported state of the calendar now, days only.
func (c *Calendar) state() calendarState {
	return calendarState{mode: c.Mode, date: calendarDayOf(c.Date), start: calendarDayOf(c.Start),
		end: calendarDayOf(c.End), min: calendarDayOf(c.Min), max: calendarDayOf(c.Max),
		weekStartsOn: c.WeekStartsOn, weekNumbers: c.WeekNumbers, twoMonths: c.TwoMonths,
		showPresets: c.ShowPresets, mins: -1, minsEnd: -1, secs: -1, secsEnd: -1,
		weekdaysOff: weekdaysOffFlags(c.DisabledWeekdays), showMarkLegend: c.ShowMarkLegend, highlightWeek: c.HighlightThisWeek, showDayOfYear: c.ShowDayOfYear, today: calendarDayOf(calendarToday())}
}

// markOf is the day's mark with its span's tone and shape, where a span
// covers it.
// markCacheKey names what the marks depend on: the MarkDay function and
// the spans. A new key clears the cache.
func (c *Calendar) markCacheKey() string {
	var fn uintptr
	if c.MarkDay != nil {
		fn = reflect.ValueOf(c.MarkDay).Pointer()
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%d|", fn)
	for _, span := range c.MarkedSpans {
		fmt.Fprintf(&b, "%s|%s|%s|%d|%d\x00", span.Label, span.Start.Format("2006-01-02"), span.End.Format("2006-01-02"), span.Tone, span.Shape)
	}
	return b.String()
}

func (c *Calendar) markOf(day time.Time) (string, Tone, Shape, bool) {
	day = calendarDayOf(day)
	key := c.markCacheKey()
	if key != c.markCacheFor {
		c.markCacheFor = key
		c.markCache = map[string]calendarMarkResult{}
	}
	if r, ok := c.markCache[day.Format("2006-01-02")]; ok {
		return r.label, r.tone, r.shape, r.span
	}
	label, tone, shape, span := c.markOfUncached(day)
	if c.markCache == nil {
		c.markCache = map[string]calendarMarkResult{}
	}
	c.markCache[day.Format("2006-01-02")] = calendarMarkResult{label: label, tone: tone, shape: shape, span: span}
	if !c.markClearPending {
		c.markClearPending = true
		unison.InvokeTask(func() {
			c.markCache = nil
			c.markCacheFor = ""
			c.markClearPending = false
		})
	}
	return label, tone, shape, span
}

func (c *Calendar) markOfUncached(day time.Time) (string, Tone, Shape, bool) {
	day = calendarDayOf(day)
	for _, span := range c.MarkedSpans {
		if span.Label == "" || span.Start.IsZero() {
			continue
		}
		start, end := calendarDayOf(span.Start), calendarDayOf(span.End)
		if span.End.IsZero() {
			end = start
		} else if cmpCalendarDay(end, start) < 0 {
			start, end = end, start
		}
		if cmpCalendarDay(day, start) >= 0 && cmpCalendarDay(day, end) <= 0 {
			return span.Label, span.Tone, span.Shape, true
		}
	}
	if c.MarkDay == nil {
		return "", ToneNeutral, ShapeCircle, false
	}
	return c.MarkDay(day), ToneNeutral, ShapeCircle, false
}

type calendarMarkResult struct {
	label string
	tone  Tone
	shape Shape
	span  bool
}

// calendarLegendEntry is one mark the legend names, with the tone and
// shape its dot stands in.
type calendarLegendEntry struct {
	label string
	tone  Tone
	shape Shape
	span  bool
}

// legendMarks are the distinct marks of the days on show now, in the
// order their first day stands, taken from the cells themselves: in a
// two-month calendar the blank days of the neighbouring months are not
// on show and their marks are not named.
func (c *Calendar) legendMarks() []calendarLegendEntry {
	var out []calendarLegendEntry
	seen := map[string]bool{}
	for _, cell := range c.visibleCells() {
		if cell.mark == "" || seen[cell.mark] {
			continue
		}
		seen[cell.mark] = true
		out = append(out, calendarLegendEntry{label: cell.mark, tone: cell.markTone, shape: cell.markShape, span: cell.fromSpan})
	}
	return out
}

// signatureFromCells is the visible cells' marks joined, as sync
// compares: what rebuild already asked MarkDay and the spans for, reused
// rather than asked again.
func (c *Calendar) signatureFromCells() string {
	var b strings.Builder
	for _, cell := range c.visibleCells() {
		fmt.Fprintf(&b, "%s|%d|%d|%t\x00", cell.mark, cell.markTone, cell.markShape, cell.fromSpan)
	}
	return b.String()
}

// markSignature is the marks of the months on show now, joined: what
// sync compares so a change in what MarkDay answers is rebuilt from.
func (c *Calendar) markSignature() string {
	if c.shown.IsZero() {
		return ""
	}
	months := 1
	if c.TwoMonths {
		months = 2
	}
	var b strings.Builder
	for pi := range months {
		month := c.shown.AddDate(0, pi, 0)
		offset := (int(month.Weekday()) - int(c.WeekStartsOn) + 7) % 7
		firstSerial := serialOf(month) - int64(offset)
		first, _ := dateFromSerial(firstSerial, month.Location())
		if first.IsZero() {
			y, m, d := civilFromDays(firstSerial)
			first = time.Date(y, m, d, 12, 0, 0, 0, month.Location())
		}
		for i := range 42 {
			day := first.AddDate(0, 0, i)
			if c.TwoMonths && (day.Month() != month.Month() || day.Year() != month.Year()) {
				continue
			}
			label, tone, shape, span := c.markOf(day)
			fmt.Fprintf(&b, "%s|%d|%d|%t\x00", label, tone, shape, span)
		}
	}
	return b.String()
}

// shownForActive puts the shown month at the active day's month, or
// the pair holding it where two months stand together.
func (c *Calendar) shownForActive() {
	if c.picking || c.active.IsZero() {
		return
	}
	activeMonth := calendarMonth(c.active)
	if c.TwoMonths {
		second := c.shown.AddDate(0, 1, 0)
		switch {
		case cmpCalendarDay(activeMonth, c.shown) < 0:
			c.shown = activeMonth
		case cmpCalendarDay(activeMonth, second) > 0:
			c.shown = activeMonth.AddDate(0, -1, 0)
		}
		return
	}
	c.shown = activeMonth
}

// sync adopts a change an app made to the exported fields: the keyboard
// goes to the chosen day and the month shown to its month. It runs before
// every size question and layout, through the syncing layout.
func (c *Calendar) sync() {
	st := c.state()
	// The shown month first, from the anchor the new state holds, so
	// the marks are asked for the month that will be drawn, not the
	// one being left.
	if !c.ready || c.anchor() != c.lastAnchor {
		if anchor := c.anchor(); !anchor.IsZero() {
			c.active = anchor
			c.shown = calendarMonth(anchor)
		}
	}
	// The month that will be drawn, from bounds and off weekdays, so
	// marks are asked only for its days.
	c.active = c.nearestChoosable(c.active, 1)
	c.shownForActive()
	marks := c.markSignature()
	presets := c.presetsSignature()
	if c.ready && st == c.applied && marks == c.markSig && presets == c.presetSig {
		return
	}
	var focused *calendarDay
	if c.ready {
		for _, cell := range c.visibleCells() {
			if holdsKeyboard(cell.AsPanel()) {
				focused = cell
				break
			}
		}
	}
	first := !c.ready
	c.applied = st
	if first {
		if anchor := c.anchor(); !anchor.IsZero() {
			c.active = anchor
			c.shown = calendarMonth(anchor)
		}
	} else if anchor := c.anchor(); !anchor.IsZero() && anchor != c.lastAnchor {
		c.active = anchor
		c.shown = calendarMonth(anchor)
	}
	c.lastAnchor = c.anchor()
	c.ready = true
	c.rebuild()
	if focused != nil {
		if cell := c.cellFor(c.active); cell != nil && cell.Enabled() {
			cell.Focus()
		}
	}
}

// anchor is the day the calendar opens on: the chosen day, or the start
// of a range, or zero when nothing is chosen.
func (c *Calendar) anchor() time.Time {
	switch c.Mode {
	case CalendarRange:
		if !c.Start.IsZero() {
			return calendarDayOf(c.Start)
		}
	default:
		if !c.Date.IsZero() {
			return calendarDayOf(c.Date)
		}
	}
	return time.Time{}
}

// pending reports whether a range has its first day and waits for the
// second.
func (c *Calendar) pending() bool {
	return c.Mode == CalendarRange && !c.Start.IsZero() && c.End.IsZero()
}

// rebuild lays the shown month's days into the cells, weekday headings
// under the week's first day, and the month buttons able or not.
func (c *Calendar) rebuild() {
	if c.shown.IsZero() {
		c.shown = calendarMonth(calendarToday())
	}
	if c.active.IsZero() {
		c.active = c.clamp(calendarToday())
	}
	c.active = c.nearestChoosable(c.active, 1)
	c.shown = calendarMonth(c.shown)
	c.shownForActive()
	loc := c.ui.dateLocaleFor()
	c.monthBtn.Checked = c.picking
	c.monthBtn.SetEnabled(c.Enabled())
	if c.picking {
		c.monthBtn.Text = fmt.Sprint(c.pickYear)
		c.monthBtn.Explanation = "Choose a month."
		c.prev.Label, c.next.Label = "Previous year", "Next year"
	} else {
		// The heading names the first month; where two stand together
		// each pane carries its own title.
		c.monthBtn.Text = loc.monthOfYear(c.shown)
		c.monthBtn.Explanation = "Choose a month and year."
		c.prev.Label, c.next.Label = "Previous month", "Next month"
	}
	c.presetDefs = c.computePresetDefs()
	calW := func(m *tokens.Interface) int {
		w := 7*calendarCellSize(m) + 6*SizeSpaceTight(m)
		if c.WeekNumbers {
			w += calendarWeekSize(m) + SizeSpaceTight(m)
		}
		if c.TwoMonths {
			w = 2*w + SizeSpaceLoose(m)
		}
		return w
	}
	c.presetFlow.Unasked = calW
	c.legendFlow.Unasked = calW
	c.showView()

	start := c.WeekStartsOn
	for pi, pane := range c.panes {
		if pi > 0 && !c.TwoMonths {
			break
		}
		month := c.shown
		if pi > 0 {
			month = c.shown.AddDate(0, 1, 0)
		}
		pane.title.Text = loc.monthOfYear(month)
		if c.TwoMonths {
			showOnly(pane.panel, pane.title, pane.weekdaysRow, pane.grid)
		} else {
			showOnly(pane.panel, pane.weekdaysRow, pane.grid)
		}
		for i, l := range pane.weekdays {
			l.Text = loc.weekdaysShort[(int(start)+i)%7]
		}
		if c.WeekNumbers != pane.gridWeeks {
			pane.gridWeeks = c.WeekNumbers
			c.layoutPane(pane)
		}
		if c.WeekNumbers {
			pane.weekHeadLabel.Text = loc.weekWord
		}
		offset := (int(month.Weekday()) - int(start) + 7) % 7
		firstSerial := serialOf(month) - int64(offset)
		first, _ := dateFromSerial(firstSerial, month.Location())
		if first.IsZero() {
			// The week's first day does not exist in this place: the
			// serial still counts its column, blanks fill it below.
			y, m, d := civilFromDays(firstSerial)
			first = time.Date(y, m, d, 12, 0, 0, 0, month.Location())
		}
		for i, cell := range pane.cells {
			if d, ok := dateFromSerial(firstSerial+int64(i), first.Location()); ok {
				cell.date = d
				cell.blank = c.TwoMonths &&
					(cell.date.Month() != month.Month() || cell.date.Year() != month.Year())
			} else {
				// A date that does not exist in this place (Samoa
				// skipped one whole day): the cell stands blank,
				// never repeating its neighbour.
				cell.date = first
				cell.blank = true
			}
			if cell.blank {
				cell.SetFocusable(false)
			}
			if cell.blank {
				cell.mark = ""
			} else {
				cell.mark, cell.markTone, cell.markShape, cell.fromSpan = c.markOf(cell.date)
			}
			cell.SetEnabled(c.Enabled() && !cell.blank && c.choosable(cell.date))
		}
		if c.WeekNumbers {
			toThursday := (int(time.Thursday) - int(start) + 7) % 7
			for r, wl := range pane.weekCells {
				thursday, _ := dateFromSerial(firstSerial+int64(r*7+toThursday), first.Location())
				if thursday.IsZero() {
					thursday = first.AddDate(0, 0, r*7+toThursday)
				}
				_, week := thursday.ISOWeek()
				wl.Text = c.ui.Number(week)
			}
		}
	}
	c.legendLabels = c.legendMarks()
	c.markSig = c.signatureFromCells()
	c.presetSig = presetsSignatureOf(c.presetDefs)
	c.rebuildLegend()
	c.showView()
	c.dayOfYear.Text = c.dayOfYearWords()
	if c.ShowDayOfYear && c.dayOfYear.Text != "" {
		showOnly(c.footerRow, c.today, c.clearBtn, c.dayOfYear)
	} else {
		showOnly(c.footerRow, c.today, c.clearBtn)
	}
	if c.Mode == CalendarRange {
		c.clearBtn.Text = "Clear range"
	} else {
		c.clearBtn.Text = "Clear date"
	}
	c.clearBtn.SetEnabled(c.Enabled() && c.hasChoice())
	c.today.SetEnabled(c.Enabled() && c.choosable(calendarToday()))
	switch today := calendarToday(); {
	case !c.Min.IsZero() && cmpCalendarDay(today, c.Min) < 0:
		c.today.Explanation = "Today is before " + loc.short(calendarDayOf(c.Min)) + "."
	case !c.Max.IsZero() && cmpCalendarDay(today, c.Max) > 0:
		c.today.Explanation = "Today is after " + loc.short(calendarDayOf(c.Max)) + "."
	case c.weekdayOff(today):
		c.today.Explanation = "Today is a " + today.Weekday().String() + ", which cannot be chosen."
	default:
		c.today.Explanation = ""
	}
	sig := presetsSignatureOf(c.presetDefs)
	if sig != c.presetButtonsSig {
		c.presetButtonsSig = sig
		c.rebuildPresetButtons()
	}
	for i, b := range c.presetBtns {
		if i >= len(c.presetDefs) {
			break
		}
		def := c.presetDefs[i]
		b.Checked = !def.disabled && c.Mode == CalendarRange && !c.Start.IsZero() && !c.End.IsZero() &&
			sameCalendarDay(c.Start, def.start) && sameCalendarDay(c.End, def.end)
		b.Explanation = ""
		if def.disabled {
			b.Explanation = "Outside the available dates."
		}
		b.SetEnabled(c.Enabled() && !def.disabled)
	}
	if c.picking {
		c.prev.SetEnabled(c.Enabled() && c.pickYear > c.yearBoundMin())
		c.next.SetEnabled(c.Enabled() && c.pickYear < c.yearBoundMax())
		for i, b := range c.months {
			b.Text = loc.monthsFull[i]
			m := time.Month(i + 1)
			b.Checked = c.pickYear == c.shown.Year() && m == c.shown.Month()
			b.SetEnabled(c.Enabled() && !c.monthOutside(c.pickYear, m))
		}
	} else {
		c.prev.SetEnabled(c.Enabled() && (c.Min.IsZero() || cmpCalendarDay(calendarMonth(c.Min), c.shown) < 0))
		c.next.SetEnabled(c.Enabled() && (c.Max.IsZero() || cmpCalendarDay(calendarMonth(c.Max), c.shown) > 0))
	}
	c.syncStop()
	c.MarkForRedraw()
}

// calWidthMeasure is the calendar's own width as a Measure, for
// holding its wrapping rows to the width the days take.
func (c *Calendar) calWidthMeasure() Measure {
	return func(m *tokens.Interface) int {
		w := 7*calendarCellSize(m) + 6*SizeSpaceTight(m)
		if c.WeekNumbers {
			w += calendarWeekSize(m) + SizeSpaceTight(m)
		}
		if c.TwoMonths {
			w = 2*w + SizeSpaceLoose(m)
		}
		return w
	}
}

// computePresetDefs is every preset as rebuilt: the built-in ones where
// ShowPresets asks, then CustomPresets, each held inside the bounds and
// marked disabled where it stands wholly outside them.
func (c *Calendar) computePresetDefs() []calendarPresetDef {
	key := c.presetMemoKey()
	if c.presetMemoOk && key == c.presetMemo {
		return c.presetDefs
	}
	defs := c.computePresetDefsFresh()
	c.presetDefs = defs
	c.presetMemo, c.presetMemoOk = key, true
	return defs
}

func (c *Calendar) presetMemoKey() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s|%s|%d|%t|%v|", c.Min.Format("2006-01-02"), c.Max.Format("2006-01-02"),
		c.WeekStartsOn, c.ShowPresets, weekdaysOffFlags(c.DisabledWeekdays))
	fmt.Fprintf(&b, "%d|", calendarToday().YearDay()+calendarToday().Year()*366)
	for _, cp := range c.CustomPresets {
		fmt.Fprintf(&b, "%s|%s|%s\x00", cp.Label, cp.Start.Format("2006-01-02"), cp.End.Format("2006-01-02"))
	}
	return b.String()
}

func (c *Calendar) computePresetDefsFresh() []calendarPresetDef {
	var defs []calendarPresetDef
	add := func(label string, start, end time.Time) {
		label = strings.TrimSpace(label)
		if start.IsZero() || label == "" {
			return
		}
		rawStart, rawEnd := calendarDayOf(start), calendarDayOf(end)
		if rawEnd.IsZero() {
			rawEnd = rawStart
		}
		if cmpCalendarDay(rawStart, rawEnd) > 0 {
			rawStart, rawEnd = rawEnd, rawStart
		}
		disabled := (!c.Min.IsZero() && cmpCalendarDay(rawEnd, c.Min) < 0) ||
			(!c.Max.IsZero() && cmpCalendarDay(rawStart, c.Max) > 0)
		r0, r1, ok := c.adjustRangeEnds(rawStart, rawEnd)
		if !ok {
			disabled = true
		}
		defs = append(defs, calendarPresetDef{id: len(defs), label: strings.TrimSpace(label), start: r0, end: r1, disabled: disabled})
	}
	if c.ShowPresets {
		for i, raw := range c.computePresets() {
			add([]string{"Today", "This week", "Last 7 days", "Last 30 days"}[i], raw[0], raw[1])
		}
	}
	for _, cp := range c.CustomPresets {
		add(cp.Label, cp.Start, cp.End)
	}
	return defs
}

// presetsSignatureOf is a preset list's signature: labels, ranges and
// disabled standings, joined. What sync compares so a change to the
// presets is rebuilt from.
func presetsSignatureOf(defs []calendarPresetDef) string {
	var b strings.Builder
	for _, d := range defs {
		fmt.Fprintf(&b, "%s|%s|%s|%t\x00", d.label, d.start.Format("2006-01-02"), d.end.Format("2006-01-02"), d.disabled)
	}
	return b.String()
}

func (c *Calendar) presetsSignature() string { return presetsSignatureOf(c.computePresetDefs()) }

// rebuildPresetButtons rebuilds the preset row's buttons from the
// presets as last computed.
func (c *Calendar) rebuildPresetButtons() {
	c.presetRow.RemoveAllChildren()
	c.presetBtns = nil
	for _, def := range c.presetDefs {
		id := def.id
		b := NewButton(c.ui, def.label)
		b.Form = ButtonFlat
		b.Checkable = true
		b.OnClick = func() {
			if c.beforePreset != nil {
				c.beforePreset()
			}
			// Recalculated against the limits in force now, not the
			// range as rebuilt: a limit the app moved since the last
			// layout still trims the preset's own days into bounds.
			defs := c.computePresetDefs()
			var d *calendarPresetDef
			for i := range defs {
				if defs[i].id == id {
					d = &defs[i]
					break
				}
			}
			if d == nil || d.disabled {
				return
			}
			if c.Mode == CalendarRange {
				c.ChooseRange(d.start, d.end)
			} else {
				c.Choose(d.start)
			}
		}
		c.presetBtns = append(c.presetBtns, b)
		c.presetRow.AddChild(b)
	}
	c.MarkForLayoutRecursivelyUpward()
}

// computePresets is the built-in preset ranges now, unheld: today, the week
// today stands in, and the last seven and thirty days ending today.
func (c *Calendar) computePresets() [][2]time.Time {
	today := calendarToday()
	back := (int(today.Weekday()) - int(c.WeekStartsOn) + 7) % 7
	weekStart := today.AddDate(0, 0, -back)
	return [][2]time.Time{
		{today, today},
		{weekStart, weekStart.AddDate(0, 0, 6)},
		{today.AddDate(0, 0, -6), today},
		{today.AddDate(0, 0, -29), today},
	}
}

// rebuildLegend rebuilds the legend row where the marks on show changed:
// one dot and its words per mark, in the order their first day stands.
func (c *Calendar) rebuildLegend() {
	var sigB strings.Builder
	for _, e := range c.legendLabels {
		fmt.Fprintf(&sigB, "%s|%d|%d|%t\x00", e.label, e.tone, e.shape, e.span)
	}
	sig := sigB.String()
	if sig == c.legendSig {
		return
	}
	c.legendSig = sig
	c.legendRow.RemoveAllChildren()
	for _, e := range c.legendLabels {
		dot := NewDot(c.ui)
		dot.Shape, dot.Label = e.shape, ""
		if e.span {
			tone := e.tone
			dot.Ink = func(tk tokens.Tokens) palette.Color { return tone.color(tk) }
		} else {
			dot.Ink = InkAccent
		}
		words := NewLabel(c.ui, e.label)
		words.Role, words.Ink = RoleSmall, InkTextMuted
		c.legendRow.AddChild(Line(c.ui, SizeSpaceTight, dot, words))
	}
	c.MarkForLayoutRecursivelyUpward()
}

// dayOfYearWords is the chosen day's place in its year, for the footer:
// "Day 349", "Days 350–354" for a whole range, "" for no choice, a half
// range its first day.
func (c *Calendar) dayOfYearWords() string {
	if !c.ShowDayOfYear {
		return ""
	}
	num := func(t time.Time) string { return c.ui.Number(t.YearDay()) }
	switch c.Mode {
	case CalendarRange:
		if c.Start.IsZero() {
			return ""
		}
		if c.End.IsZero() || calendarDayOf(c.Start).Equal(calendarDayOf(c.End)) {
			return "Day " + num(c.Start)
		}
		return "Days " + num(c.Start) + "–" + num(c.End)
	default:
		if c.Date.IsZero() {
			return ""
		}
		return "Day " + num(c.Date)
	}
}

// layoutPane puts the week-number column in a pane's grid and its heading
// row, or takes them out, where WeekNumbers asks. The grid's children are
// rebuilt in order, seven columns of days becoming eight with the week
// numbers first.
func (c *Calendar) layoutPane(pane *calendarPane) {
	if c.WeekNumbers {
		pane.gridLayout.Columns = 8
		pane.headLayout.Columns = 8
		pane.weekdaysRow.AddChildAtIndex(pane.weekHead, 0)
	} else {
		pane.gridLayout.Columns = 7
		pane.headLayout.Columns = 7
		pane.weekdaysRow.RemoveChild(pane.weekHead)
	}
	pane.grid.RemoveAllChildren()
	wrap := func(l *Label) *unison.Panel {
		w := Width(c.ui, calendarWeekSize, l)
		w.SetLayoutData(&unison.FlexLayoutData{HAlign: align.Start, VAlign: align.Start})
		return w
	}
	for i, cell := range pane.cells {
		if c.WeekNumbers && i%7 == 0 {
			pane.grid.AddChild(wrap(pane.weekCells[i/7]))
		}
		pane.grid.AddChild(cell)
	}
	c.MarkForLayoutRecursivelyUpward()
}

// visibleCells are the day cells on show now: both panes where two months
// stand together, the first otherwise, and no blank day among them.
func (c *Calendar) visibleCells() []*calendarDay {
	var out []*calendarDay
	for pi, pane := range c.panes {
		if pi > 0 && !c.TwoMonths {
			break
		}
		for _, cell := range pane.cells {
			if !cell.blank {
				out = append(out, cell)
			}
		}
	}
	return out
}

// syncStop makes the day the keyboard is on the grid's one stop in the Tab
// order.
func (c *Calendar) syncStop() {
	oneStop(c.visibleCells(), func(d *calendarDay) bool { return sameCalendarDay(d.date, c.active) && d.Enabled() })
}

// cellFor is the cell of a day in the grid now, or nil where the day is
// not on show.
func (c *Calendar) cellFor(day time.Time) *calendarDay {
	day = calendarDayOf(day)
	for _, cell := range c.visibleCells() {
		if sameCalendarDay(cell.date, day) {
			return cell
		}
	}
	return nil
}

// focusPanel is the panel that takes the keyboard when a popover holding
// the calendar opens: the day the keyboard is on.
func (c *Calendar) focusPanel() *unison.Panel {
	c.sync()
	if c.picking {
		for _, b := range c.months {
			if b.Enabled() {
				return b.AsPanel()
			}
		}
	}
	if cell := c.cellFor(c.active); cell != nil && cell.Enabled() {
		return cell.AsPanel()
	}
	for _, cell := range c.visibleCells() {
		if cell.Enabled() {
			return cell.AsPanel()
		}
	}
	return nil
}

// weekdaysOffFlags is a weekday list as flags, Sunday first.
func weekdaysOffFlags(days []time.Weekday) (flags [7]bool) {
	for _, d := range days {
		if d >= time.Sunday && d <= time.Saturday {
			flags[d] = true
		}
	}
	return flags
}

// weekdayOff reports whether a day falls on a weekday that cannot be
// chosen.
func (c *Calendar) weekdayOff(day time.Time) bool {
	return weekdaysOffFlags(c.DisabledWeekdays)[calendarDayOf(day).Weekday()]
}

// choosable reports whether a day can be chosen: inside the bounds and
// not on a weekday that is off.
func (c *Calendar) choosable(day time.Time) bool {
	if y := day.Year(); y < 1000 || y > 9999 {
		return false
	}
	return !c.outside(day) && !c.weekdayOff(day)
}

// nearestChoosable is the nearest choosable day to one, searching first
// in dir and then the other way, held inside the bounds. Where no day is
// choosable it is the day held inside the bounds.
func (c *Calendar) nearestChoosable(day time.Time, dir int) time.Time {
	if flags := weekdaysOffFlags(c.DisabledWeekdays); flags == [7]bool{true, true, true, true, true, true, true} {
		return c.clamp(day)
	}
	day = calendarDayOf(day)
	for _, step := range []int{dir, -dir} {
		z := serialOf(day)
		for range 20000 {
			d, exists := dateFromSerial(z, day.Location())
			if exists {
				if c.choosable(d) {
					return d
				}
				if step > 0 && !c.Max.IsZero() && cmpCalendarDay(d, c.Max) > 0 {
					break
				}
				if step < 0 && !c.Min.IsZero() && cmpCalendarDay(d, c.Min) < 0 {
					break
				}
			}
			z += int64(step)
		}
	}
	return c.clamp(day)
}

// choosableInMonth is the choosable day of a month nearest the given
// day of it: that day where it can be chosen, else forward through the
// month, else back through it. Where the month holds no choosable day
// it is the given day, clamped into the month.
func (c *Calendar) choosableInMonth(month time.Time, dayOfMonth int) time.Time {
	month = calendarMonth(month)
	candidate := dayInMonth(month, dayOfMonth)
	if c.choosable(candidate) {
		return candidate
	}
	firstZ := serialOf(month)
	lastZ := serialOf(month.AddDate(0, 1, -1))
	cz := serialOf(candidate)
	for z := cz + 1; z <= lastZ; z++ {
		if d, ok := dateFromSerial(z, month.Location()); ok && c.choosable(d) {
			return d
		}
	}
	for z := cz - 1; z >= firstZ; z-- {
		if d, ok := dateFromSerial(z, month.Location()); ok && c.choosable(d) {
			return d
		}
	}
	return candidate
}

// adjustRangeEnds puts a range's ends in order and on choosable days
// inside the range as given: the start forward to its first choosable
// day, the end back to its last. The second result is false, with the
// ends held inside the bounds, where the range holds no choosable day
// at all.
func (c *Calendar) adjustRangeEnds(start, end time.Time) (time.Time, time.Time, bool) {
	if flags := weekdaysOffFlags(c.DisabledWeekdays); flags == [7]bool{true, true, true, true, true, true, true} {
		return c.clamp(start), c.clamp(end), false
	}
	if cmpCalendarDay(start, end) > 0 {
		start, end = end, start
	}
	if !c.Min.IsZero() && cmpCalendarDay(end, c.Min) < 0 ||
		!c.Max.IsZero() && cmpCalendarDay(start, c.Max) > 0 {
		return c.clamp(start), c.clamp(end), false
	}
	start, end = c.clamp(start), c.clamp(end)
	first, last := time.Time{}, time.Time{}
	for z := serialOf(start); z <= serialOf(end); z++ {
		if d, ok := dateFromSerial(z, start.Location()); ok && c.choosable(d) {
			first = d
			break
		}
	}
	if first.IsZero() {
		return start, end, false
	}
	for z := serialOf(end); z >= serialOf(first); z-- {
		if d, ok := dateFromSerial(z, end.Location()); ok && c.choosable(d) {
			last = d
			break
		}
	}
	return first, last, true
}

// daysFromCivil is a calendar date's serial day number (Howard
// Hinnant's algorithm), so stepping through days is arithmetic on
// numbers, never on local times a skipped day can stall.
func daysFromCivil(y int, m time.Month, d int) int64 {
	yy := int64(y)
	mm := int64(m)
	dd := int64(d)
	if mm <= 2 {
		yy--
	}
	era := yy
	if era >= 0 {
		era /= 400
	} else {
		era = (yy - 399) / 400
	}
	yoe := yy - era*400
	mp := mm
	if mp > 2 {
		mp -= 3
	} else {
		mp += 9
	}
	doy := (153*mp+2)/5 + dd - 1
	doe := yoe*365 + yoe/4 - yoe/100 + doy
	return era*146097 + doe - 719468
}

func civilFromDays(z int64) (int, time.Month, int) {
	z += 719468
	era := z
	if era >= 0 {
		era /= 146097
	} else {
		era = (z - 146096) / 146097
	}
	doe := z - era*146097
	yoe := (doe - doe/1460 + doe/36524 - doe/146096) / 365
	y := yoe + era*400
	doy := doe - (365*yoe + yoe/4 - yoe/100)
	mp := (5*doy + 2) / 153
	d := doy - (153*mp+2)/5 + 1
	m := mp
	if m < 10 {
		m += 3
	} else {
		m -= 9
	}
	if m <= 2 {
		y++
	}
	return int(y), time.Month(m), int(d)
}

func serialOf(t time.Time) int64 { return daysFromCivil(t.Year(), t.Month(), t.Day()) }

// dateFromSerial is the local noon of a serial day, where that calendar
// date exists in loc (Samoa skipped one whole day in 2011).
func dateFromSerial(z int64, loc *time.Location) (time.Time, bool) {
	y, m, d := civilFromDays(z)
	t := time.Date(y, m, d, 12, 0, 0, 0, loc)
	if t.Year() != y || t.Month() != m || t.Day() != d {
		return time.Time{}, false
	}
	return t, true
}

// cmpCalendarDay compares two days by their year, month and day alone,
// in no regard to the places their times are in: a latest date given in
// UTC bounds a local calendar at its day, not at its instant.
func cmpCalendarDay(a, b time.Time) int {
	a, b = calendarDayOf(a), calendarDayOf(b)
	switch {
	case a.Year() != b.Year():
		return cmpInt(a.Year(), b.Year())
	case a.Month() != b.Month():
		return cmpInt(int(a.Month()), int(b.Month()))
	default:
		return cmpInt(a.Day(), b.Day())
	}
}

func cmpInt(a, b int) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	default:
		return 0
	}
}

// sameCalendarDay reports whether two times fall on the same day, in
// whatever places they are in.
func sameCalendarDay(a, b time.Time) bool { return cmpCalendarDay(a, b) == 0 }

// bounded reports whether a day is outside Min and Max.
func (c *Calendar) outside(day time.Time) bool {
	if !c.Min.IsZero() && cmpCalendarDay(day, c.Min) < 0 {
		return true
	}
	return !c.Max.IsZero() && cmpCalendarDay(day, c.Max) > 0
}

// clamp holds a day inside Min and Max, keeping the day's own place:
// a bound given in another zone bounds a local calendar at its day in
// the calendar's zone, not at the bound's midnight there or here.
func (c *Calendar) clamp(day time.Time) time.Time {
	held := calendarDayOf(day)
	at := func(bound time.Time) time.Time {
		return time.Date(bound.Year(), bound.Month(), bound.Day(), 12, 0, 0, 0, day.Location())
	}
	if !c.Min.IsZero() && cmpCalendarDay(day, c.Min) < 0 {
		return at(c.Min)
	}
	if !c.Max.IsZero() && cmpCalendarDay(day, c.Max) > 0 {
		return at(c.Max)
	}
	return held
}

// Choose makes a day the chosen one, in a single calendar the choice and
// in a range the next day of it, and runs OnChoose. A day outside Min and
// Max is not chosen.
func (c *Calendar) Choose(day time.Time) {
	wasFocused := c.gridFocused()
	c.sync()
	c.choose(calendarDayOf(day))
	if wasFocused {
		c.focusActive()
	}
}

// ChooseRange makes a whole range the choice at once and runs OnChoose.
// The ends are put in order and held inside Min and Max, on choosable
// days within the range given; a range holding no choosable day chooses
// nothing.
func (c *Calendar) ChooseRange(start, end time.Time) {
	wasFocused := c.gridFocused()
	c.sync()
	s, e, ok := c.adjustRangeEnds(start, end)
	if !ok {
		return
	}
	start, end = s, e
	c.Start, c.End = start, end
	c.active = start
	c.applied = c.state()
	c.lastAnchor = c.anchor()
	c.shown = calendarMonth(start)
	c.rebuild()
	if wasFocused {
		c.focusActive()
	}
	c.fire()
}

// hasChoice reports whether a day, or a range's first day, is chosen.
func (c *Calendar) hasChoice() bool {
	if c.Mode == CalendarRange {
		return !c.Start.IsZero()
	}
	return !c.Date.IsZero()
}

// Clear takes the choice away, in a range the half-chosen start with it,
// and runs OnChoose.
func (c *Calendar) Clear() {
	c.sync()
	if !c.hasChoice() {
		return
	}
	if c.Mode == CalendarRange {
		c.Start, c.End = time.Time{}, time.Time{}
	} else {
		c.Date = time.Time{}
	}
	c.applied = c.state()
	c.lastAnchor = time.Time{}
	c.rebuild()
	c.fire()
}

// Show puts a day under the keyboard and its month on show, choosing
// nothing, held inside Min and Max.
func (c *Calendar) Show(day time.Time) {
	wasFocused := c.gridFocused()
	c.sync()
	c.picking = false
	c.active = c.nearestChoosable(day, 1)
	c.shown = calendarMonth(c.active)
	c.pickYear = c.active.Year()
	c.rebuild()
	if wasFocused {
		c.focusActive()
	}
}

// gridFocused reports whether a day cell holds the keyboard.
func (c *Calendar) gridFocused() bool {
	for _, cell := range c.visibleCells() {
		if holdsKeyboard(cell.AsPanel()) {
			return true
		}
	}
	return false
}

func (c *Calendar) fire() {
	if c.OnChoose != nil {
		c.OnChoose()
	}
}

// choose is Choose for a day already known to be in the grid.
func (c *Calendar) choose(day time.Time) {
	if !c.choosable(day) || !c.Enabled() {
		return
	}
	c.picking = false
	day = calendarDayOf(day)
	c.active = day
	if c.TwoMonths {
		second := c.shown.AddDate(0, 1, 0)
		if m := calendarMonth(day); m.Before(c.shown) || m.After(second) {
			c.shown = calendarMonth(day)
		}
	} else {
		c.shown = calendarMonth(day)
	}
	switch c.Mode {
	case CalendarRange:
		if c.pending() && !c.choosable(c.Start) {
			// The half-chosen start fell out of bounds since it was
			// chosen: this day starts a new range.
			c.Start, c.End = day, time.Time{}
		} else if c.pending() {
			start := c.Start
			if cmpCalendarDay(day, start) < 0 {
				start, day = day, start
			}
			c.Start, c.End = start, day
		} else {
			c.Start, c.End = day, time.Time{}
		}
	default:
		c.Date = day
	}
	c.applied = c.state()
	c.lastAnchor = c.anchor()
	c.rebuild()
	c.fire()
}

// stepMonth shows the month by months from the one shown, and puts the
// keyboard on the same day of it where it has one.
func (c *Calendar) stepMonth(by int) {
	c.sync()
	shown := addMonthsClamped(c.shown, by)
	if !c.Min.IsZero() && cmpCalendarDay(shown, calendarMonth(c.Min)) < 0 {
		return
	}
	if !c.Max.IsZero() && cmpCalendarDay(shown, calendarMonth(c.Max)) > 0 {
		return
	}
	offset := 0
	if c.TwoMonths {
		offset = monthsBetween(c.shown, calendarMonth(c.active))
		if offset < 0 || offset > 1 {
			offset = 0
		}
	}
	c.shown = shown
	c.active = c.choosableInMonth(shown.AddDate(0, offset, 0), c.active.Day())
	c.rebuild()
}

// hoverDay notes the day under the pointer for a range still being drawn.
func (c *Calendar) hoverDay(d *calendarDay) {
	if !c.pending() || c.hover.Equal(d.date) {
		return
	}
	c.hover = d.date
	c.MarkForRedraw()
}

// move puts the keyboard on another day for an arrow, Home, End or Page
// key, and reports whether the key was one of those.
func (c *Calendar) move(from *calendarDay, key unison.KeyCode, mods mod.Modifiers) bool {
	if mods&mod.NonSticky != 0 && mods&mod.NonSticky != mod.Shift {
		return false
	}
	day := from.date
	dir := 1
	stepSerial := func(n int) time.Time {
		// Serial stepping past dates that do not exist in this place,
		// so Left from the day after a skipped day reaches the day
		// before it instead of staying on the same date.
		z := serialOf(day) + int64(n)
		step := int64(1)
		if n < 0 {
			step = -1
		}
		for range 10 {
			if d, ok := dateFromSerial(z, day.Location()); ok {
				return d
			}
			z += step
		}
		return day.AddDate(0, 0, n)
	}
	switch key {
	case unison.KeyLeft:
		dir = -1
		day = stepSerial(-1)
	case unison.KeyRight:
		day = stepSerial(1)
	case unison.KeyUp:
		dir = -1
		day = stepSerial(-7)
	case unison.KeyDown:
		day = stepSerial(7)
	case unison.KeyHome:
		dir = 1
		back := (int(day.Weekday()) - int(c.WeekStartsOn) + 7) % 7
		day = day.AddDate(0, 0, -back)
	case unison.KeyEnd:
		dir = -1
		forward := 6 - (int(day.Weekday())-int(c.WeekStartsOn)+7)%7
		day = day.AddDate(0, 0, forward)
	case unison.KeyPageUp:
		dir = -1
		months := -1
		if mods&mod.Shift != 0 {
			months = -12
		}
		day = addMonthsClamped(day, months)
	case unison.KeyPageDown:
		months := 1
		if mods&mod.Shift != 0 {
			months = 12
		}
		day = addMonthsClamped(day, months)
	default:
		return false
	}
	if key == unison.KeyPageUp || key == unison.KeyPageDown {
		day = c.choosableInMonth(calendarMonth(day), day.Day())
		if c.outside(day) {
			day = c.nearestChoosable(day, dir)
		}
	} else {
		day = c.nearestChoosable(day, dir)
	}
	c.active = day
	if c.TwoMonths {
		m := calendarMonth(day)
		second := c.shown.AddDate(0, 1, 0)
		switch {
		case m.Before(c.shown):
			c.shown = m
		case m.After(second):
			c.shown = m.AddDate(0, -1, 0)
		}
	} else if !calendarMonth(day).Equal(c.shown) {
		c.shown = calendarMonth(day)
	}
	c.rebuild()
	if cell := c.cellFor(c.active); cell != nil && cell.Enabled() {
		cell.Focus()
	}
	return true
}

// togglePicking opens the month-and-year view from the days, or goes back
// to the days from it without choosing. In that view the header's buttons
// step the year its months stand in.
func (c *Calendar) togglePicking() {
	c.sync()
	c.picking = !c.picking
	if c.picking {
		c.pickYear = c.shown.Year()
	}
	c.rebuild()
	c.MarkForLayoutRecursivelyUpward()
	if c.picking {
		c.focusMonth()
	}
}

// pickMonth shows a month of the picked year and goes back to its days,
// with the keyboard on the same day of the month where it has one.
func (c *Calendar) pickMonth(m time.Month) {
	shown := time.Date(c.pickYear, m, 1, 12, 0, 0, 0, c.shown.Location())
	if c.monthOutside(c.pickYear, m) || !c.Enabled() {
		return
	}
	c.shown = shown
	c.active = c.choosableInMonth(shown, c.active.Day())
	c.picking = false
	c.rebuild()
	c.MarkForLayoutRecursivelyUpward()
	c.focusActive()
}

// stepHeader is what the header's buttons do: a month in the days view, a
// year in the months view.
func (c *Calendar) stepHeader(by int) {
	if c.picking {
		c.pickYear = min(max(c.pickYear+by, c.yearBoundMin()), c.yearBoundMax())
		c.rebuild()
		return
	}
	c.stepMonth(by)
}

// yearBoundMin and yearBoundMax are the years the month view may stand
// in: the bounds' years where set, four-digit years where not.
func (c *Calendar) yearBoundMin() int {
	if !c.Min.IsZero() {
		return calendarDayOf(c.Min).Year()
	}
	return 1
}

func (c *Calendar) yearBoundMax() int {
	if !c.Max.IsZero() {
		return calendarDayOf(c.Max).Year()
	}
	return 9999
}

// monthOutside reports whether a month of a year is outside the bounds.
func (c *Calendar) monthOutside(year int, m time.Month) bool {
	cmpMonth := func(t time.Time) int {
		switch {
		case year != t.Year():
			return cmpInt(year, t.Year())
		default:
			return cmpInt(int(m), int(t.Month()))
		}
	}
	if !c.Min.IsZero() && cmpMonth(c.Min) < 0 {
		return true
	}
	return !c.Max.IsZero() && cmpMonth(c.Max) > 0
}

// showView makes the days or the months the calendar's middle part. The
// other is taken out of the children, as a flex layout would keep its
// room and its gap.
func (c *Calendar) showView() {
	c.daysView.Hidden = c.picking
	c.monthsView.Hidden = !c.picking
	if c.TwoMonths {
		showOnly(c.daysView, c.panes[0].panel, c.panes[1].panel)
	} else {
		showOnly(c.daysView, c.panes[0].panel)
	}
	view := c.daysView
	if c.picking {
		view = c.monthsView
	}
	c.presetRow.Hidden = !(len(c.presetDefs) > 0 && c.Mode == CalendarRange && !c.picking)
	legendShown := c.ShowMarkLegend && len(c.legendLabels) > 0 && !c.picking
	var parts []unison.Paneler
	parts = append(parts, c.headerRow, view)
	if legendShown {
		parts = append(parts, c.legendRow)
	}
	if !c.presetRow.Hidden {
		parts = append(parts, c.presetRow)
	}
	parts = append(parts, c.footerRow)
	showOnly(c.AsPanel(), parts...)
}

// focusActive puts the keyboard on the day it is on.
func (c *Calendar) focusActive() {
	if cell := c.cellFor(c.active); cell != nil {
		c.syncStop()
		cell.Focus()
	}
}

// focusMonth puts the keyboard on the shown month's button, or January's
// where the picked year is another.
func (c *Calendar) focusMonth() {
	for i, b := range c.months {
		if c.pickYear == c.shown.Year() && time.Month(i+1) == c.shown.Month() && b.Enabled() {
			b.Focus()
			return
		}
	}
	for _, b := range c.months {
		if b.Enabled() {
			b.Focus()
			return
		}
	}
}

// ShownMonth is the first day of the month on show.
func (c *Calendar) ShownMonth() time.Time {
	c.sync()
	return c.shown
}

// ActiveDay is the day the keyboard is on.
func (c *Calendar) ActiveDay() time.Time {
	c.sync()
	return c.active
}

// monthsBetween is how many months b's month stands after a's.
func monthsBetween(a, b time.Time) int {
	return (b.Year()-a.Year())*12 + int(b.Month()) - int(a.Month())
}

// calendarNow is the clock calendarToday reads, replaced in tests.
var calendarNow = time.Now

// calendarToday is today, day only.
func calendarToday() time.Time {
	now := calendarNow()
	return time.Date(now.Year(), now.Month(), now.Day(), 12, 0, 0, 0, now.Location())
}

// calendarDayOf is a time at its day, at noon in its own place: a day
// anchored at noon survives a midnight the clocks skip, where an
// anchor at midnight would be returned as the evening before and the
// day would be lost. Only its day is used everywhere a calendar reads
// one.
func calendarDayOf(t time.Time) time.Time {
	if t.IsZero() {
		return time.Time{}
	}
	return time.Date(t.Year(), t.Month(), t.Day(), 12, 0, 0, 0, t.Location())
}

// calendarMonth is the first day of a time's month.
func calendarMonth(t time.Time) time.Time {
	t = calendarDayOf(t)
	return time.Date(t.Year(), t.Month(), 1, 12, 0, 0, 0, t.Location())
}

// dayInMonth is the day of a month with a day of month, the month's last
// day where it has none that long.
func dayInMonth(month time.Time, day int) time.Time {
	month = calendarMonth(month)
	last := month.AddDate(0, 1, -1).Day()
	if day > last {
		day = last
	}
	return time.Date(month.Year(), month.Month(), day, 12, 0, 0, 0, month.Location())
}

// addMonthsClamped is a day months on, kept on the same day of the month
// where the other month has one and on its last day where it has not, as
// the arrows promise. time.Time.AddDate would spill into the month after,
// taking January 31 a month on to March 3.
func addMonthsClamped(day time.Time, months int) time.Time {
	day = calendarDayOf(day)
	target := time.Date(day.Year(), day.Month(), 1, 12, 0, 0, 0, day.Location()).AddDate(0, months, 0)
	return dayInMonth(target, day.Day())
}

// CalendarPicker is a field where a date or a range is typed or chosen
// from a calendar: the control for a date on a form, which asks for the
// value and lets the reader supply it either way. The words may be typed
// in the field or chosen in the calendar its button at the end opens,
// above the field where below would run off the window; Down in the
// field opens it too, and Return in the field takes the typed words.
// Escape or a press outside closes that calendar. In a single
// calendar choosing a day closes it; in a range it stays for the second
// day and closes when the range is complete, or when the range is
// cleared from its foot.
//
// Typed words are read as the words the field itself shows ("Dec 15,
// 2026", and for a range the two dates with a dash between them), in the
// reader's language where the calendar has a form for it, with the
// day written first and the month spelled out also read, and the
// year-first form ("2026-12-15") in every language. Words are taken when Return is pressed
// or the field is left; until then nothing is chosen from them. Words
// that are not a date, or a date outside Min and Max, leave the choice
// as it was and become the field's error, in a message under the field
// as well as its red outline, as every field reports bad input. Taking
// the words away altogether, leaving the field empty, clears the choice.
//
// Date, Start, End, Min, Max and WeekStartsOn are the calendar's, read
// when the field is drawn and laid out: setting them shows them in the
// field at its next layout, except words typed since, which stand until
// taken or left. Placeholder, inherited from Field, says what the field
// shows while nothing is chosen; "Select a date" or, for a range,
// "Select dates" unless the app sets its own. OnChoose runs after a day
// is chosen or taken away, by press, by keys, or by typed words.
type CalendarPicker struct {
	Field
	// Mode is CalendarSingle or CalendarRange.
	Mode CalendarMode
	// Date is the chosen day in CalendarSingle; zero is no choice yet.
	Date time.Time
	// Start and End are the chosen range in CalendarRange. Start without
	// End is a range half chosen, waiting for its second day.
	Start, End time.Time
	// Min and Max bound the days that can be chosen, as a Calendar's do.
	Min, Max time.Time
	// WeekStartsOn is the first column of the calendar it opens.
	WeekStartsOn time.Weekday
	// WeekNumbers shows week numbers in the calendar it opens, as a
	// Calendar's do.
	WeekNumbers bool
	// TwoMonths shows two months side by side in the calendar it opens,
	// as a Calendar's do.
	TwoMonths bool
	// ShowPresets shows preset ranges in the calendar it opens, as a
	// Calendar's do.
	ShowPresets bool
	// CustomPresets are preset ranges the app supplies in the calendar
	// it opens, as a Calendar's are.
	CustomPresets []CalendarPreset
	// MarkDay marks days in the calendar it opens, as a Calendar's does.
	MarkDay func(day time.Time) string
	// DisabledWeekdays are the weekdays that cannot be chosen in the
	// calendar it opens, as a Calendar's are. Typed words naming one
	// are refused in words.
	DisabledWeekdays []time.Weekday
	// ShowMarkLegend shows the marks' legend under the calendar it
	// opens, as a Calendar's does.
	ShowMarkLegend bool
	// HighlightThisWeek highlights today's week in the calendar it
	// opens, as a Calendar's does.
	HighlightThisWeek bool
	// ShowDayOfYear states the chosen day's place in its year in the
	// footer: "Day 349", or for a range "Days 350–354", in the reader's
	// grouping of the number. Nothing stands there with nothing chosen.
	ShowDayOfYear bool
	// MarkedSpans are runs of days marked alike in the calendar it
	// opens, as a Calendar's are.
	MarkedSpans []CalendarSpan
	// MinuteStep is how far the minute steppers step, where ShowTime
	// asks for them: 15 for the quarter hour. It must divide 60; 0, and
	// any other value, step by one minute. With a step, the minute
	// stepper stands on the nearest step to the chosen time, and
	// stepping it sets the nearest step's time; a time typed in keeps
	// its minutes until the minute stepper is used. The hour stepper
	// keeps the minutes as they are.
	MinuteStep int
	// ShowTime adds a time choice under the calendar it opens, hour and
	// minute steppers with Done beside them. The chosen times then carry
	// their time of day: Date in a single picker, Start and End in a
	// range, each with its own time row. Typed words may also end in a
	// time ("Dec 15, 2026 2:30 PM", "2026-12-15 14:30"); words without
	// one are taken at midnight. Choosing a
	// day in a single picker leaves the popover open, for the time to
	// be set; Done closes it. Stepping an hour or minute past midnight
	// moves the date with it, where that day can be chosen. Min and Max
	// still bound only the day.
	// MinuteStep steps the minute steppers by more than a minute where the
	// app asks for it.
	ShowTime bool
	// ShowSeconds adds a seconds stepper beside each minute stepper,
	// where ShowTime is set. The chosen times then carry their seconds,
	// and typed words may end in them ("14:30:15"); without it, seconds
	// in typed words are read and let go.
	ShowSeconds bool
	// SecondStep is how far the seconds steppers step, where
	// ShowSeconds asks for them: 5 steps by five seconds. It must
	// divide 60; 0, and any other value, step by one second. With a
	// step, a seconds stepper stands on the nearest step to the chosen
	// time, as the minute steppers do under MinuteStep.
	SecondStep int
	// OnChoose runs after a day is chosen or cleared, when the fields
	// already hold it.
	OnChoose func()

	cal       *Calendar
	pop       *Popover
	popBody   *unison.Panel
	timePanel *unison.Panel
	doneBtn   *Button

	startHourStep, startMinStep, startSecStep *Stepper
	endHourStep, endMinStep, endSecStep       *Stepper
	startColon1, startColon2                  *Label
	startCaption, endCaption                  *Label
	endColon1, endColon2                      *Label
	startAMPM, endAMPM                        *Button
	startClock, endClock                      int // minutes from midnight
	startSec, endSec                          int // seconds
	clockFromEnd                              bool
	savedDate, savedStart, savedEnd           time.Time
	appError                                  string
	stepDate, stepStart, stepEnd              time.Time
	stepSet                                   bool
	lastMinuteStep, lastSecondStep            int
	openBtn                                   *IconButton
	setting                                   bool // the text is being set from the fields, not typed
	edited                                    bool // the reader has typed since the text was last set
	badError                                  string
	autoWords                                 string
	// synced is the exported state the field's words were last set from.
	synced calendarState
	// pickerSync is the picker's exported state the open calendar was
	// last synced from, so an app's change while open reaches it once.
	pickerSync calendarState
}

// NewCalendarPicker returns a field opening a calendar in a popover, with
// nothing chosen.
func NewCalendarPicker(ui *UI, label string) *CalendarPicker {
	p := &CalendarPicker{autoWords: "Select a date", synced: calendarState{mins: -1, minsEnd: -1, secs: -1, secsEnd: -1}}
	p.ui = ui
	p.Self = p
	p.Label = label
	p.Placeholder = p.autoWords
	p.initField(ui, false)
	p.cal = NewCalendar(ui, label)
	p.cal.OnChoose = p.picked
	p.buildTimeRows(ui)
	p.popBody = Column(ui, SizeSpaceNear, p.cal, p.timePanel)
	region := NewRegion(ui, p.popBody)
	region.Padding, region.FitContent = Px(0), false
	region.SetLayoutData(&unison.FlexLayoutData{HAlign: align.Fill, VAlign: align.Fill, HGrab: true, VGrab: true})
	p.pop = NewPopover(ui, label, region)
	p.pop.Width = func(m *tokens.Interface) int {
		w := 7*calendarCellSize(m) + 6*SizeSpaceTight(m)
		if p.WeekNumbers {
			w += calendarWeekSize(m) + SizeSpaceTight(m)
		}
		if p.TwoMonths {
			w = 2*w + SizeSpaceLoose(m)
		}
		w += 2 * SizeSpaceLoose(m)
		if p.ShowTime && p.timePanel != nil {
			timeW := 0
			for _, st := range []*Stepper{p.startHourStep, p.startMinStep, p.startSecStep} {
				if st == nil || st.AsPanel().Hidden {
					continue
				}
				_, pref, _ := st.Sizes(geom.Size{})
				timeW += int(pref.Width)
			}
			for _, lab := range []*Label{p.startColon1, p.startColon2, p.startCaption, p.endCaption} {
				if lab != nil {
					_, pref, _ := lab.Sizes(geom.Size{})
					timeW += int(pref.Width)
				}
			}
			if p.startAMPM != nil && !p.startAMPM.AsPanel().Hidden {
				_, pref, _ := p.startAMPM.Sizes(geom.Size{})
				timeW += int(pref.Width)
			}
			timeW += 6 * SizeSpaceNear(m)
			if timeW > w {
				w = timeW
			}
		}
		if _, ok := p.ui.systemLook(); ok {
			// A system look's popover padding is wider, and its
			// scroll bar takes a strip from the content: both come
			// out of what the calendar itself is given.
			w += int(p.ui.scrollStrip()) + SizeSpace(m)
		}
		return w
	}
	p.pop.FirstFocus = func() *unison.Panel { return p.cal.focusPanel() }
	p.pop.OnClose = func() {
		p.cal.picking = false
		if anchor := p.cal.anchor(); !anchor.IsZero() {
			p.cal.active = anchor
			p.cal.shown = calendarMonth(anchor)
		}
		p.cal.rebuild()
		p.revertText()
	}

	p.openBtn = NewIconButton(ui, "calendar", "Open calendar")
	OpensPopup(p.openBtn)
	p.openBtn.OnClick = func() {
		if p.pop.Opened() {
			p.pop.Close()
		} else {
			p.Open()
		}
	}
	ui.fieldButton(p.openBtn, true)
	p.pop.Opener = p.openBtn
	p.AddChildAtIndex(p.openBtn, 0)
	p.padRight = func() float32 {
		if l, ok := p.systemLook(); ok {
			return l.px(l.m.SearchEnd) + l.px(l.m.SearchButton)
		}
		return float32(ui.Interface.ControlHeight()) + float32(ui.Interface.SpaceNear())
	}
	p.place = func(box geom.Rect) {
		p.syncFromFields()
		p.openBtn.Hidden = false
		if l, ok := p.systemLook(); ok {
			w := l.px(l.m.SearchButton)
			x := box.Right() - l.px(l.m.SearchEnd) - w
			p.openBtn.SetFrameRect(geom.NewRect(x, box.Y, w, box.Height))
			return
		}
		c := min(float32(ui.Interface.ControlHeight()), box.Height)
		p.openBtn.SetFrameRect(geom.NewRect(box.Right()-c, box.Y+(box.Height-c)/2, c, c))
	}
	p.changed = func() {
		if !p.setting {
			p.edited = true
		}
		if !p.setting && p.badError != "" && p.Error == p.badError {
			p.clearPickerError()
			p.MarkForLayoutAndRedraw()
			p.MarkForLayoutRecursivelyUpward()
		}
	}
	keyDown := p.edit.KeyDownCallback
	p.edit.KeyDownCallback = func(key unison.KeyCode, mods mod.Modifiers, repeat bool) bool {
		if !p.Enabled() {
			return keyDown(key, mods, repeat)
		}
		switch key {
		case unison.KeyDown:
			if !mods.CommandDown() && !mods.OptionDown() {
				p.Open()
				return true
			}
		case unison.KeyReturn, unison.KeyNumPadEnter:
			p.commitTyped()
			return true
		case unison.KeyEscape:
			p.revertText()
			return true
		}
		return keyDown(key, mods, repeat)
	}
	lostFocus := p.edit.LostFocusCallback
	p.edit.LostFocusCallback = func() {
		p.commitTyped()
		lostFocus()
	}
	return p
}

// minuteStep is how far the minute steppers step: MinuteStep where it
// divides the hour, one minute otherwise.
func (p *CalendarPicker) minuteStep() int {
	if p.MinuteStep <= 0 || 60%p.MinuteStep != 0 {
		return 1
	}
	return p.MinuteStep
}

// snapStand is a value's standing on a stepper stepping by step within
// period: the nearest step, clamped at the last step in the period
// where rounding would cross into the next, so stepping never moves
// backwards and never leaves the hour or minute it stands in. The
// untouched parts of the time keep their values when another part is
// stepped.
func snapStand(v, step, period int) int {
	if step <= 1 {
		return v % period
	}
	r := ((v%period + step/2) / step) * step
	if r >= period {
		r = period - step
	}
	return r
}

// secondStep is how far the seconds steppers step: SecondStep where it
// divides the minute, one second otherwise.
func (p *CalendarPicker) secondStep() int {
	if p.SecondStep <= 0 || 60%p.SecondStep != 0 {
		return 1
	}
	return p.SecondStep
}

// pickerChoosableDay reports whether a day can be chosen under the
// picker's limits as they stand now.
func (p *CalendarPicker) pickerChoosableDay(day time.Time) bool {
	return !p.calOutside(day) && !p.weekdayOff(day)
}

func (p *CalendarPicker) endpointDay(end bool) time.Time {
	if p.Mode == CalendarRange {
		if end {
			return p.End
		}
		return p.Start
	}
	return p.Date
}

func (p *CalendarPicker) setEndpointDay(end bool, day time.Time) {
	if p.Mode == CalendarRange {
		if end {
			p.End, p.cal.End = day, calendarDayOf(day)
		} else {
			p.Start, p.cal.Start = day, calendarDayOf(day)
		}
		return
	}
	p.Date, p.cal.Date = day, calendarDayOf(day)
}

// dateFromSerialOffset is the existing calendar date days from a day,
// stepping past dates that do not exist in its place (a skipped day).
func dateFromSerialOffset(day time.Time, days int) (time.Time, bool) {
	z := serialOf(day)
	dir := 1
	if days < 0 {
		dir = -1
	}
	remaining := days * dir
	for range 400 {
		z += int64(dir)
		if d, ok := dateFromSerial(z, day.Location()); ok {
			remaining--
			if remaining <= 0 {
				return d, true
			}
		}
		if remaining <= 0 {
			// days was 0: the day itself, where it exists.
			return dateFromSerial(serialOf(day), day.Location())
		}
	}
	return time.Time{}, false
}

// advanceEndpointDate moves an endpoint's date by days at the given
// clock time, where that day can be chosen and the time exists on it.
// It reports whether it did.
func (p *CalendarPicker) advanceEndpointDate(end bool, days, mins, secs int) bool {
	day := p.endpointDay(end)
	if day.IsZero() {
		return false
	}
	candidate, ok := dateFromSerialOffset(day, days)
	if !ok || !p.pickerChoosableDay(candidate) {
		return false
	}
	secsWanted := p.clockSecs(secs)
	var t time.Time
	found := false
	if days >= 0 {
		for m := mins; m < 24*60 && !found; m++ {
			cand := withClock(candidate, m, secsWanted)
			if clockTimeValid(cand, m, secsWanted) {
				t, found = cand, true
			}
		}
	} else {
		for m := mins; m >= 0 && !found; m-- {
			cand := withClock(candidate, m, secsWanted)
			if clockTimeValid(cand, m, secsWanted) {
				t, found = cand, true
			}
		}
	}
	if !found {
		return false
	}
	if p.Mode == CalendarRange {
		if end && !p.Start.IsZero() {
			if !p.pickerChoosableDay(p.Start) {
				return false
			}
			if cmpCalendarDay(t, p.Start) < 0 || (sameCalendarDay(t, p.Start) && t.Before(p.Start)) {
				return false
			}
		}
		if !end && !p.End.IsZero() {
			if !p.pickerChoosableDay(p.End) {
				return false
			}
			if cmpCalendarDay(t, p.End) > 0 || (sameCalendarDay(t, p.End) && t.After(p.End)) {
				return false
			}
		}
	}
	p.setEndpointDay(end, t)
	return true
}

// clearPickerError clears the picker's own error, restoring an app's
// warning it replaced while the explanation stood.
func (p *CalendarPicker) clearPickerError() {
	if p.Error == p.badError && p.badError != "" {
		p.Error, p.badError = p.appError, ""
		p.appError = ""
	}
}

// refuseTimeStep reverts a stepper press that would leave the chosen
// date or land on a day that cannot be chosen, saying why.
func (p *CalendarPicker) refuseTimeStep(words string) {
	// The popover goes first: the explanation stands under the field,
	// where an open calendar would cover it.
	if p.pop != nil && p.pop.Opened() {
		p.pop.Close()
	}
	if p.Error != "" && p.Error != p.badError {
		p.appError = p.Error
	}
	p.Error, p.badError = words, words
	p.MarkForLayoutAndRedraw()
	p.MarkForLayoutRecursivelyUpward()
	p.syncTimeRows()
}

// buildTimeRows makes the time rows the popover holds under the calendar:
// an hour and a minute stepper, with an AM/PM choice where the locale
// writes the 12-hour clock, for the start and, in a range, for the end,
// and Done to close the popover. They stand in the popover only where
// ShowTime asks, taken out of their parents otherwise.
func (p *CalendarPicker) buildTimeRows(ui *UI) {
	hour12 := p.ui.dateLocaleFor().hour12
	hourFrom, hourTo := 0, 23
	if hour12 {
		hourFrom, hourTo = 1, 12
	}
	makeRow := func(caption, hourLabel, minLabel string, end bool) (*unison.Panel, *Stepper, *Stepper, *Stepper, *Button, *Label, *Label) {
		hour := NewStepper(ui, hourLabel, hourFrom, hourTo)
		minute := NewStepper(ui, minLabel, 0, 59)
		secondLabel := "Second"
		if end {
			secondLabel = "End second"
		}
		second := NewStepper(ui, secondLabel, 0, 59)
		ampm := NewButton(ui, "AM")
		ampm.Form = ButtonFlat
		ampm.Checkable = true
		rawClock := func() (int, int) {
			if end {
				return p.endClock, p.endSec
			}
			return p.startClock, p.startSec
		}
		setRawClock := func(m, sec int) {
			if end {
				p.endClock, p.endSec = m, sec
			} else {
				p.startClock, p.startSec = m, sec
			}
		}
		hour.Follow = func() int {
			m, _ := rawClock()
			return p.shownHour(m)
		}
		minute.Follow = func() int {
			m, _ := rawClock()
			return snapStand(m, p.minuteStep(), 60)
		}
		hour.OnChange = func(v int) {
			if !p.Enabled() || !p.ShowTime || (end && p.Mode != CalendarRange) {
				return
			}
			// The step the dial showed before this press, stale or not:
			// the press is a step from there, applied to the latest
			// time the app has set.
			staleM, _ := rawClock()
			delta := v - p.shownHour(staleM)
			p.mergePickerChoiceIntoCalendar()
			p.initClocksFromFields()
			p.stepDate, p.stepStart, p.stepEnd, p.stepSet = p.Date, p.Start, p.End, true
			p.clockFromEnd = end
			oldM, sec := rawClock()
			dir := 0
			if delta > 0 {
				dir = 1
			} else if delta < 0 {
				dir = -1
			}
			newM := oldM + dir*60
			cross := 0
			if newM >= 24*60 {
				cross = 1
				newM -= 24 * 60
			} else if newM < 0 {
				cross = -1
				newM += 24 * 60
			}
			if cross != 0 && !p.endpointDay(end).IsZero() {
				if p.advanceEndpointDate(end, cross, newM, sec) {
					setRawClock(newM, sec)
				} else {
					setRawClock(oldM, sec)
					words := "That time is on the next day, which cannot be chosen."
					if cross < 0 {
						words = "That time is on the previous day, which cannot be chosen."
					}
					p.refuseTimeStep(words)
					return
				}
			} else {
				setRawClock(newM, sec)
			}
			p.skipMissingHourDir(end, dir, sec, 60)
			p.applyClocks()
		}
		minute.OnChange = func(v int) {
			if !p.Enabled() || !p.ShowTime || (end && p.Mode != CalendarRange) {
				return
			}
			staleM, staleSec := rawClock()
			lastStep := p.lastMinuteStep
			if lastStep <= 0 {
				lastStep = p.minuteStep()
			}
			standBefore := snapStand(staleM, lastStep, 60)
			p.mergePickerChoiceIntoCalendar()
			p.initClocksFromFields()
			p.stepDate, p.stepStart, p.stepEnd, p.stepSet = p.Date, p.Start, p.End, true
			p.clockFromEnd = end
			m, sec := rawClock()
			dir := 0
			if v > standBefore {
				dir = 1
			} else if v < standBefore {
				dir = -1
			}
			if m == staleM && sec == staleSec {
				// The dial was current: v is the reading to set,
				// with 60 and -step carrying across the hour.
				if v == 60 {
					newM := m/60*60 + 60
					if newM >= 24*60 {
						if !p.endpointDay(end).IsZero() && p.advanceEndpointDate(end, 1, 0, sec) {
							setRawClock(0, sec)
						} else if p.endpointDay(end).IsZero() {
							setRawClock(newM-24*60, sec)
						} else {
							setRawClock(m, sec)
							p.refuseTimeStep("That time is on the next day, which cannot be chosen.")
							return
						}
					} else {
						setRawClock(newM, sec)
					}
				} else if v < 0 {
					newM := m/60*60 + v
					if newM < 0 {
						if !p.endpointDay(end).IsZero() && p.advanceEndpointDate(end, -1, newM+24*60, sec) {
							setRawClock(newM+24*60, sec)
						} else if p.endpointDay(end).IsZero() {
							setRawClock(newM+24*60, sec)
						} else {
							setRawClock(m, sec)
							p.refuseTimeStep("That time is on the previous day, which cannot be chosen.")
							return
						}
					} else {
						setRawClock(newM, sec)
					}
				} else if p.minuteStep() > 1 && v%p.minuteStep() != 0 {
					// The step size changed since the dial was laid
					// out: v is not a standing of the current step.
					// Step the latest time's standing by one current
					// step, carrying across the hour where needed.
					target := snapStand(m, p.minuteStep(), 60) + dir*p.minuteStep()
					newM := m/60*60 + target
					cross := 0
					if newM >= 24*60 {
						cross = 1
						newM -= 24 * 60
					} else if newM < 0 {
						cross = -1
						newM += 24 * 60
					}
					if cross != 0 && !p.endpointDay(end).IsZero() {
						if p.advanceEndpointDate(end, cross, newM, sec) {
							setRawClock(newM, sec)
						} else {
							setRawClock(m, sec)
							words := "That time is on the next day, which cannot be chosen."
							if cross < 0 {
								words = "That time is on the previous day, which cannot be chosen."
							}
							p.refuseTimeStep(words)
							return
						}
					} else {
						setRawClock(newM, sec)
					}
				} else {
					setRawClock(m/60*60+v, sec)
				}
			} else {
				// The app changed the time since the dial was laid
				// out: step from the latest time's standing, as the
				// dial showed it, by one step.
				newM := m/60*60 + snapStand(m, p.minuteStep(), 60) + dir*p.minuteStep()
				cross := 0
				if newM >= 24*60 {
					cross = 1
					newM -= 24 * 60
				} else if newM < 0 {
					cross = -1
					newM += 24 * 60
				}
				if cross != 0 && !p.endpointDay(end).IsZero() {
					if p.advanceEndpointDate(end, cross, newM, sec) {
						setRawClock(newM, sec)
					} else {
						setRawClock(m, sec)
						words := "That time is on the next day, which cannot be chosen."
						if cross < 0 {
							words = "That time is on the previous day, which cannot be chosen."
						}
						p.refuseTimeStep(words)
						return
					}
				} else {
					setRawClock(newM, sec)
				}
			}
			p.skipMissingHourDir(end, dir, sec, p.minuteStep())
			p.applyClocks()
		}
		second.Follow = func() int {
			_, sec := rawClock()
			return snapStand(sec, p.secondStep(), 60)
		}
		second.OnChange = func(v int) {
			if !p.Enabled() || !p.ShowTime || !p.ShowSeconds || (end && p.Mode != CalendarRange) {
				return
			}
			staleM, staleSec := rawClock()
			lastSecStep := p.lastSecondStep
			if lastSecStep <= 0 {
				lastSecStep = p.secondStep()
			}
			standBefore := snapStand(staleSec, lastSecStep, 60)
			p.mergePickerChoiceIntoCalendar()
			p.initClocksFromFields()
			p.stepDate, p.stepStart, p.stepEnd, p.stepSet = p.Date, p.Start, p.End, true
			p.clockFromEnd = end
			m, sec := rawClock()
			dir := 0
			if v > standBefore {
				dir = 1
			} else if v < standBefore {
				dir = -1
			}
			var total int
			if m == staleM && sec == staleSec {
				// The dial was current, as in the minute row.
				switch {
				case v == 60:
					total = (m + 1) * 60
				case v < 0:
					total = m*60 + v
				case p.secondStep() > 1 && v%p.secondStep() != 0:
					total = m*60 + snapStand(sec, p.secondStep(), 60) + dir*p.secondStep()
				default:
					total = m*60 + v
				}
			} else {
				total = m*60 + snapStand(sec, p.secondStep(), 60) + dir*p.secondStep()
			}
			cross := 0
			if total >= 24*3600 {
				cross = 1
				total -= 24 * 3600
			} else if total < 0 {
				cross = -1
				total += 24 * 3600
			}
			newM, newSec := total/60, total%60
			if cross != 0 && !p.endpointDay(end).IsZero() {
				if p.advanceEndpointDate(end, cross, newM, newSec) {
					setRawClock(newM, newSec)
				} else {
					setRawClock(m, sec)
					words := "That time is on the next day, which cannot be chosen."
					if cross < 0 {
						words = "That time is on the previous day, which cannot be chosen."
					}
					p.refuseTimeStep(words)
					return
				}
			} else {
				setRawClock(newM, newSec)
			}
			p.skipMissingHourDir(end, dir, newSec, 1)
			p.applyClocks()
		}
		ampm.OnClick = func() {
			if !p.Enabled() || !p.ShowTime || (end && p.Mode != CalendarRange) {
				return
			}
			p.mergePickerChoiceIntoCalendar()
			p.initClocksFromFields()
			p.stepDate, p.stepStart, p.stepEnd, p.stepSet = p.Date, p.Start, p.End, true
			p.clockFromEnd = end
			// Toggle from the latest time's half of the day, not the
			// button's possibly stale checked state.
			m, sec := rawClock()
			pm := m < 720
			dir := 1
			if !pm {
				dir = -1
			}
			p.setHour(&m, p.shownHour(m), pm)
			setRawClock(m, sec)
			p.skipMissingHourDir(end, dir, sec, 60)
			p.applyClocks()
			p.syncTimeRows()
		}
		captionLabel := NewLabel(ui, caption)
		captionLabel.Role = RoleSmall
		colon := NewLabel(ui, ":")
		colon.Role = RoleSmall
		colon2 := NewLabel(ui, ":")
		colon2.Role = RoleSmall
		row := unison.NewPanel()
		row.SetLayout(NewFlowLayout(ui, SizeSpaceNear))
		for _, kid := range []unison.Paneler{captionLabel, hour, colon, minute, colon2, second, ampm} {
			row.AddChild(kid)
		}
		row.ClientData()["calendarCaption"] = captionLabel
		return row, hour, minute, second, ampm, colon, colon2
	}
	var startRow, endRow *unison.Panel
	startRow, p.startHourStep, p.startMinStep, p.startSecStep, p.startAMPM, p.startColon1, p.startColon2 = makeRow("Time", "Hour", "Minute", false)
	endRow, p.endHourStep, p.endMinStep, p.endSecStep, p.endAMPM, p.endColon1, p.endColon2 = makeRow("End", "End hour", "End minute", true)
	p.doneBtn = NewButton(ui, "Done")
	p.doneBtn.Form = ButtonFlat
	p.doneBtn.OnClick = func() { p.pop.Close() }
	doneRow := Row(ui, SizeSpaceNear, Left(p.doneBtn))
	p.timePanel = Column(ui, SizeSpaceNear, startRow, endRow, doneRow)
	p.timePanel.ClientData()["calendarStartRow"] = startRow
	p.timePanel.ClientData()["calendarEndRow"] = endRow
	p.timePanel.ClientData()["calendarDoneRow"] = doneRow
}

// setHour puts an hour of the clock in a minutes-from-midnight value,
// reading it in the locale's 12-hour form where it has one.
func (p *CalendarPicker) setHour(clock *int, hour int, pm bool) {
	if p.ui.dateLocaleFor().hour12 {
		switch {
		case pm && hour < 12:
			hour += 12
		case !pm && hour == 12:
			hour = 0
		}
	}
	*clock = hour*60 + *clock%60
}

// shownHour is a clock's hour as the hour stepper shows it.
func (p *CalendarPicker) shownHour(mins int) int {
	h := mins / 60
	if p.ui.dateLocaleFor().hour12 {
		h %= 12
		if h == 0 {
			h = 12
		}
	}
	return h
}

// clockTimeValid reports whether t stands at the requested clock time:
// on the morning the clocks advance a requested time may not exist, and
// time.Date would return a different time of day in its place.
func clockTimeValid(t time.Time, mins, secs int) bool {
	if secs < 0 {
		secs = 0
	}
	// The wall clock the zone shows for this instant, which is not
	// always the wall clock it was constructed with where that time
	// did not exist: both readings must be the requested time.
	shown := t.UTC().In(t.Location())
	return t.Hour() == mins/60 && t.Minute() == mins%60 && t.Second() == secs &&
		shown.Hour() == mins/60 && shown.Minute() == mins%60 && shown.Second() == secs
}

// withClock is a day at a minutes-from-midnight time of day, and a
// second of the minute where secs is given.
func withClock(t time.Time, mins, secs int) time.Time {
	if t.IsZero() || mins < 0 {
		return t
	}
	if secs < 0 {
		secs = 0
	}
	return time.Date(t.Year(), t.Month(), t.Day(), mins/60, mins%60, secs, 0, t.Location())
}

// withClockOffset is withClock keeping the current instant's offset
// where the requested wall time occurs twice (the repeated hour when
// clocks go back): stepping within that hour stays in its second
// occurrence instead of falling back to the first.
func withClockOffset(cur time.Time, mins, secs int) time.Time {
	if cur.IsZero() {
		return cur
	}
	if secs < 0 {
		secs = 0
	}
	base := withClock(cur, mins, secs)
	if base.Hour() == mins/60 && base.Minute() == mins%60 && base.Second() == secs && sameCalendarDay(base, cur) {
		_, baseOff := base.Zone()
		_, curOff := cur.Zone()
		if baseOff == curOff {
			return base
		}
		// Occurrences of a repeated wall time differ by the zone's
		// offset change, which is an hour in most places, half an
		// hour on Lord Howe and two hours at Casey Station: try every
		// half hour up to a day either way for one in the current
		// offset, on the same calendar day as cur.
		for half := -52; half <= 52; half++ {
			if half == 0 {
				continue
			}
			alt := base.Add(time.Duration(half) * 30 * time.Minute)
			if !sameCalendarDay(alt, cur) {
				continue
			}
			if alt.Hour() == mins/60 && alt.Minute() == mins%60 && alt.Second() == secs {
				if _, off := alt.Zone(); off == curOff {
					return alt
				}
			}
		}
		return base
	}
	// The requested wall time does not occur on cur's day (the hour
	// the clocks skip): stay on that day at a different time of day,
	// so validity checks fail on the hour rather than the date
	// silently moving to a neighbouring day. The candidate search
	// above is likewise confined to cur's calendar day, so a repeated
	// wall time is never found on the day before or after.
	return time.Date(cur.Year(), cur.Month(), cur.Day(), 12, 0, 0, 0, cur.Location())
}

// clockSecs is a seconds stepper's seconds where ShowSeconds asks for
// them, and none where it does not.
func (p *CalendarPicker) clockSecs(secs int) int {
	if !p.ShowSeconds {
		return 0
	}
	return secs
}

// initClocksFromFields takes each time row's clock from its chosen
// time. A row whose day is not chosen keeps the clock it holds, so a
// limit change or a sync while choosing never discards a time the
// reader set before its day, nor the end time while a range waits for
// its second day.
func (p *CalendarPicker) initClocksFromFields() {
	if p.Mode == CalendarRange {
		if !p.Start.IsZero() {
			p.startClock = p.Start.Hour()*60 + p.Start.Minute()
			p.startSec = p.Start.Second()
		}
		if !p.End.IsZero() {
			p.endClock = p.End.Hour()*60 + p.End.Minute()
			p.endSec = p.End.Second()
		}
		return
	}
	if !p.Date.IsZero() {
		p.startClock = p.Date.Hour()*60 + p.Date.Minute()
		p.startSec = p.Date.Second()
		p.endClock = p.startClock
		p.endSec = p.startSec
	}
}

// adoptPickerChoiceIntoCalendar copies the picker's choice and its
// non-zero endpoints' times into the open calendar, after OnChoose may
// have changed the fields, so the next press builds on the app's values
// rather than the ones just superseded.
func (p *CalendarPicker) adoptPickerChoiceIntoCalendar() {
	if p.Mode == CalendarRange {
		p.cal.Start, p.cal.End = p.Start, p.End
		if !p.Start.IsZero() {
			p.startClock = p.Start.Hour()*60 + p.Start.Minute()
			p.startSec = p.Start.Second()
		}
		if !p.End.IsZero() {
			p.endClock = p.End.Hour()*60 + p.End.Minute()
			p.endSec = p.End.Second()
		}
		return
	}
	p.cal.Date = p.Date
	if !p.Date.IsZero() {
		p.startClock = p.Date.Hour()*60 + p.Date.Minute()
		p.startSec = p.Date.Second()
		p.endClock = p.startClock
		p.endSec = p.startSec
	}
}

// skipMissingHourDir moves a clock past an hour that does not exist on
// its chosen date, the hour the clocks skip at spring's turn: stepping
// into that hour lands in the next hour that does (forwards) or the
// previous one (backwards), at the same minutes. The adjacent date is
// taken by serial day at noon, so a date whose midnight does not exist
// is still the date before or after. Where no date is chosen yet there
// is nothing to skip.
func (p *CalendarPicker) skipMissingHourDir(end bool, dir int, secs int, stepMins int) {
	var day time.Time
	var clock *int
	if end {
		day, clock = p.End, &p.endClock
	} else if p.Mode == CalendarRange {
		day, clock = p.Start, &p.startClock
	} else {
		day, clock = p.Date, &p.startClock
	}
	if day.IsZero() || dir == 0 {
		return
	}
	curDay := calendarDayOf(day)
	curClock := *clock
	moved := false
	for range 3000 {
		t := withClock(curDay, curClock, secs)
		if clockTimeValid(t, curClock, secs) && sameCalendarDay(t, curDay) {
			if !moved {
				return
			}
			if !p.pickerChoosableDay(curDay) {
				return
			}
			if p.Mode == CalendarRange {
				if end && !p.Start.IsZero() && (t.Before(p.Start) || cmpCalendarDay(t, p.Start) < 0) {
					return
				}
				if !end && !p.End.IsZero() && (t.After(p.End) || cmpCalendarDay(t, p.End) > 0) {
					return
				}
			}
			p.setEndpointDay(end, t)
			*clock = curClock
			return
		}
		if stepMins <= 0 {
			stepMins = 60
		}
		curClock += dir * stepMins
		moved = true
		if curClock < 0 {
			next, ok := dateFromSerial(serialOf(curDay)-1, curDay.Location())
			if !ok {
				return
			}
			curDay = next
			curClock += 24 * 60
			moved = true
		} else if curClock >= 24*60 {
			next, ok := dateFromSerial(serialOf(curDay)+1, curDay.Location())
			if !ok {
				return
			}
			curDay = next
			curClock -= 24 * 60
			moved = true
		}
	}
}

// restoreClocksFrom puts both clocks back at the given choice's times,
// seconds included, mode-aware: only the endpoints the current mode
// uses are read, the other row keeps its clock.
func (p *CalendarPicker) restoreClocksFrom(date, start, end time.Time) {
	if p.Mode == CalendarRange {
		if !start.IsZero() {
			p.startClock, p.startSec = start.Hour()*60+start.Minute(), start.Second()
		}
		if !end.IsZero() {
			p.endClock, p.endSec = end.Hour()*60+end.Minute(), end.Second()
		}
		return
	}
	if !date.IsZero() {
		p.startClock, p.startSec = date.Hour()*60+date.Minute(), date.Second()
		p.endClock, p.endSec = p.startClock, p.startSec
	}
}

// restoreSavedClocks puts both clocks back at the last accepted times,
// from the saved choice, so a refused step leaves no trace in either
// row, with seconds as they were accepted.
func (p *CalendarPicker) restoreSavedClocks() {
	if !p.savedStart.IsZero() {
		p.startClock, p.startSec = p.savedStart.Hour()*60+p.savedStart.Minute(), p.savedStart.Second()
	} else if !p.savedDate.IsZero() {
		p.startClock, p.startSec = p.savedDate.Hour()*60+p.savedDate.Minute(), p.savedDate.Second()
	}
	if !p.savedEnd.IsZero() {
		p.endClock, p.endSec = p.savedEnd.Hour()*60+p.savedEnd.Minute(), p.savedEnd.Second()
	} else {
		p.endClock, p.endSec = p.startClock, p.startSec
	}
}

// applyClocks puts the time rows' clocks on the chosen times and shows
// them, running OnChoose where a chosen time changed. A clock time that
// does not exist on its day (the hour the clocks skip) is not applied:
// the stepper falls back to the time the field already holds. In a
// range on one day, the end is held at the start and the start at the
// end, whichever was stepped, so a range never ends before it starts.
func (p *CalendarPicker) applyClocks() {
	if !p.ShowTime || !p.Enabled() {
		return
	}
	defer p.syncTimeRows()
	origDate, origStart, origEnd := p.Date, p.Start, p.End
	if p.stepSet {
		origDate, origStart, origEnd = p.stepDate, p.stepStart, p.stepEnd
	}
	defer func() { p.stepSet = false }()
	dateChangedEarly := !p.Date.Equal(p.savedDate) || !p.Start.Equal(p.savedStart) || !p.End.Equal(p.savedEnd)
	p.mergePickerChoiceIntoCalendar()
	// Current limits judge this press, even before any layout: a range
	// either of whose ends the app has since forbidden cannot gain a
	// new time at either end.
	p.syncCalendarFromPicker(false)
	endpoints := []time.Time{p.Date}
	if p.Mode == CalendarRange {
		endpoints = []time.Time{p.Start, p.End}
	}
	for _, endpoint := range endpoints {
		if !endpoint.IsZero() && (p.calOutside(endpoint) || p.weekdayOff(endpoint)) {
			p.Date, p.Start, p.End = p.savedDate, p.savedStart, p.savedEnd
			p.cal.Date, p.cal.Start, p.cal.End = p.savedDate, p.savedStart, p.savedEnd
			p.cal.rebuild()
			p.restoreSavedClocks()
			p.refuseTimeStep("That date cannot be chosen.")
			return
		}
	}
	// A date advanced past midnight by the press itself arrives here
	// already changed on the fields, ahead of the clocks: it is a
	// change to tell the app, not a no-op. Captured before the merge
	// above records it as synchronized.
	dateChanged := dateChangedEarly
	if p.Mode == CalendarRange && !p.Start.IsZero() && !p.End.IsZero() && sameCalendarDay(p.Start, p.End) {
		startInst := withClockOffset(p.Start, p.startClock, p.clockSecs(p.startSec))
		endInst := withClockOffset(p.End, p.endClock, p.clockSecs(p.endSec))
		clampedStart, clampedEnd := false, false
		if p.clockFromEnd && endInst.Before(startInst) {
			p.endClock, p.endSec = p.startClock, p.startSec
			clampedEnd = true
		} else if !p.clockFromEnd && startInst.After(endInst) {
			p.startClock, p.startSec = p.endClock, p.endSec
			clampedStart = true
		}
		defer func() { _ = clampedStart; _ = clampedEnd }()
	}
	changed := false
	reverted := false
	apply := func(cur time.Time, mins, secs int, revert func()) (time.Time, bool) {
		nd := withClockOffset(cur, mins, p.clockSecs(secs))
		if !clockTimeValid(nd, mins, p.clockSecs(secs)) {
			revert()
			reverted = true
			return cur, false
		}
		return nd, true
	}
	defer func() {
		if reverted {
			p.Date, p.Start, p.End = origDate, origStart, origEnd
			p.cal.Date, p.cal.Start, p.cal.End = origDate, origStart, origEnd
			p.restoreClocksFrom(origDate, origStart, origEnd)
			if p.Error == "" {
				p.pop.Close()
				p.Error = "That time does not exist on that date. The clocks move forward that morning."
				p.badError = p.Error
				p.MarkForLayoutAndRedraw()
				p.MarkForLayoutRecursivelyUpward()
			}
		}
	}()
	// Only the endpoint that was stepped is rewritten from its clock;
	// the other keeps its exact instant (seconds and offset included)
	// unless the order clamp above already moved its clock.
	if p.Mode == CalendarRange {
		if p.clockFromEnd {
			if !p.End.IsZero() {
				nd, ok := apply(p.End, p.endClock, p.endSec, func() {
					p.endClock, p.endSec = p.End.Hour()*60+p.End.Minute(), p.End.Second()
				})
				if ok && !nd.Equal(p.End) {
					p.End, changed = nd, true
				}
			}
		} else if !p.Start.IsZero() {
			nd, ok := apply(p.Start, p.startClock, p.startSec, func() {
				p.startClock, p.startSec = p.Start.Hour()*60+p.Start.Minute(), p.Start.Second()
			})
			if ok && !nd.Equal(p.Start) {
				p.Start, changed = nd, true
			}
		}
		// Where the other end's hidden seconds (not shown, not held
		// in its clock) still stand past the stepped end, hold the
		// stepped end at that exact instant instead of reversing.
		if changed && p.Mode == CalendarRange {
			if p.clockFromEnd && !p.Start.IsZero() && p.End.Before(p.Start) {
				p.End = p.Start
				p.endClock, p.endSec = p.Start.Hour()*60+p.Start.Minute(), p.Start.Second()
			} else if !p.clockFromEnd && !p.End.IsZero() && p.Start.After(p.End) {
				p.Start = p.End
				p.startClock, p.startSec = p.End.Hour()*60+p.End.Minute(), p.End.Second()
			}
		}
	} else if !p.Date.IsZero() {
		nd, ok := apply(p.Date, p.startClock, p.startSec, func() {
			p.startClock, p.startSec = p.Date.Hour()*60+p.Date.Minute(), p.Date.Second()
		})
		if ok && !nd.Equal(p.Date) {
			p.Date, changed = nd, true
		}
	}
	if !changed && !dateChanged {
		return
	}
	if p.Error == p.badError {
		p.clearPickerError()
	}
	p.synced = p.state()
	p.pickerSync = p.state()
	p.savedDate, p.savedStart, p.savedEnd = p.Date, p.Start, p.End
	p.revertText()
	if p.timePanel != nil {
		p.timePanel.MarkForLayoutAndRedraw()
	}
	if p.OnChoose != nil {
		p.OnChoose()
	}
	if !p.Enabled() {
		return
	}
	p.adoptPickerChoiceIntoCalendar()
	p.savedDate, p.savedStart, p.savedEnd = p.Date, p.Start, p.End
	p.pickerSync = p.state()
	p.syncCalendarFromPicker(false)
}

// syncTimeRows makes the time rows stand where ShowTime and the mode ask,
// in the hours the locale writes, with the AM/PM choices holding the
// clocks' halves of the day.
func (p *CalendarPicker) syncTimeRows() {
	if p.timePanel == nil {
		return
	}
	hour12 := p.ui.dateLocaleFor().hour12
	announce := func(st *Stepper, from, to int) {
		f, tt := from, to
		st.AnnouncedFrom, st.AnnouncedTo = &f, &tt
	}
	if hour12 {
		announce(p.startHourStep, 1, 12)
		announce(p.endHourStep, 1, 12)
	} else {
		announce(p.startHourStep, 0, 23)
		announce(p.endHourStep, 0, 23)
	}
	announce(p.startMinStep, 0, 59)
	announce(p.endMinStep, 0, 59)
	announce(p.startSecStep, 0, 59)
	announce(p.endSecStep, 0, 59)
	for _, st := range []*Stepper{p.startHourStep, p.endHourStep} {
		if hour12 {
			// 0 stands for 12 stepping down and 13 for 1 stepping up,
			// so the dial wraps at twelve instead of stopping there.
			st.From, st.To = 0, 13
			st.Shown = nil
		} else {
			// -1 and 24 stand for 23 of the day before and 0 of the
			// next, so the dial crosses midnight at a step of one
			// hour as the 12-hour dial crosses at twelve.
			st.From, st.To = -1, 24
			st.Shown = func(v int) (string, string) {
				switch v {
				case -1:
					return "23", ""
				case 24:
					return "0", ""
				default:
					return fmt.Sprint(v), ""
				}
			}
		}
	}
	// With a step, -step stands for the last step of the hour or
	// minute before and 60 for the first step of the next, so stepping
	// across a boundary carries there instead of stopping. Shown maps
	// both onto the dial.
	stepShown := func(step int) func(int) (string, string) {
		return func(v int) (string, string) {
			switch {
			case v < 0:
				return fmt.Sprint(v + 60), ""
			case v >= 60:
				return "0", ""
			default:
				return fmt.Sprint(v), ""
			}
		}
	}
	sstep := p.secondStep()
	p.lastSecondStep = sstep
	for _, st := range []*Stepper{p.startSecStep, p.endSecStep} {
		st.Step = sstep
		// -1 and 60 stand for the last second of the minute before
		// and the first of the next, at a step of one as at a step.
		st.To = 60
		st.From = -1
		if sstep > 1 {
			st.From = -sstep
		}
		st.Shown = stepShown(sstep)
	}
	step := p.minuteStep()
	p.lastMinuteStep = step
	for _, st := range []*Stepper{p.startMinStep, p.endMinStep} {
		st.Step = step
		st.To = 60
		st.From = -1
		if step > 1 {
			st.From = -step
		}
		st.Shown = stepShown(step)
	}
	setAMPM := func(btn *Button, mins int) {
		if btn == nil {
			return
		}
		btn.Hidden = !hour12
		if mins/60 >= 12 {
			btn.Text, btn.Checked, btn.Symbol = "PM", true, "moon"
		} else {
			btn.Text, btn.Checked, btn.Symbol = "AM", false, "sun"
		}
	}
	setAMPM(p.startAMPM, p.startClock)
	setAMPM(p.endAMPM, p.endClock)
	if caption := p.timePanel.ClientData()["calendarStartRow"].(*unison.Panel).ClientData()["calendarCaption"].(*Label); caption != nil {
		if p.Mode == CalendarRange {
			caption.Text = "Start"
			p.startAMPM.Explanation = "Start time, morning or afternoon."
			p.endAMPM.Explanation = "End time, morning or afternoon."
			p.startHourStep.Label, p.startMinStep.Label, p.startSecStep.Label = "Start hour", "Start minute", "Start second"
		} else {
			caption.Text = "Time"
			p.startAMPM.Explanation = "Time, morning or afternoon."
			p.endAMPM.Explanation = "End time, morning or afternoon."
			p.startHourStep.Label, p.startMinStep.Label, p.startSecStep.Label = "Hour", "Minute", "Second"
		}
	}

	showSec := p.ShowTime && p.ShowSeconds
	for _, row := range []*unison.Panel{
		p.timePanel.ClientData()["calendarStartRow"].(*unison.Panel),
		p.timePanel.ClientData()["calendarEndRow"].(*unison.Panel),
	} {
		if row == p.timePanel.ClientData()["calendarStartRow"].(*unison.Panel) {
			if showSec {
				showOnly(row, row.ClientData()["calendarCaption"].(unison.Paneler), p.startHourStep, p.startColon1, p.startMinStep, p.startColon2, p.startSecStep, p.startAMPM)
			} else {
				showOnly(row, row.ClientData()["calendarCaption"].(unison.Paneler), p.startHourStep, p.startColon1, p.startMinStep, p.startAMPM)
			}
		} else if showSec {
			showOnly(row, row.ClientData()["calendarCaption"].(unison.Paneler), p.endHourStep, p.endColon1, p.endMinStep, p.endColon2, p.endSecStep, p.endAMPM)
		} else {
			showOnly(row, row.ClientData()["calendarCaption"].(unison.Paneler), p.endHourStep, p.endColon1, p.endMinStep, p.endAMPM)
		}
	}

	startRow := p.timePanel.ClientData()["calendarStartRow"].(*unison.Panel)
	endRow := p.timePanel.ClientData()["calendarEndRow"].(*unison.Panel)
	doneRow := p.timePanel.ClientData()["calendarDoneRow"].(*unison.Panel)
	startRow.Hidden = !p.ShowTime
	endRow.Hidden = !(p.ShowTime && p.Mode == CalendarRange)
	doneRow.Hidden = !p.ShowTime
	if p.ShowTime {
		if endRow.Hidden {
			showOnly(p.timePanel, startRow, doneRow)
		} else {
			showOnly(p.timePanel, startRow, endRow, doneRow)
		}
		showOnly(p.popBody, p.cal, p.timePanel)
	} else {
		showOnly(p.timePanel)
		showOnly(p.popBody, p.cal)
	}
	p.timePanel.MarkForLayoutRecursively()
}

// SetEnabled enables or disables the field and its calendar button. The
// button stays usable on a read-only field, where choosing from the
// calendar is the way in.
func (p *CalendarPicker) SetEnabled(enabled bool) {
	if !enabled && p.pop != nil && p.pop.Opened() {
		p.pop.Close()
	}
	p.Field.SetEnabled(enabled)
	p.openBtn.SetEnabled(enabled)
	for _, st := range []*Stepper{p.startHourStep, p.startMinStep, p.startSecStep, p.endHourStep, p.endMinStep, p.endSecStep} {
		if st != nil {
			st.SetEnabled(enabled)
		}
	}
	for _, sel := range []*Button{p.startAMPM, p.endAMPM} {
		if sel != nil {
			sel.SetEnabled(enabled)
		}
	}
	if p.doneBtn != nil {
		p.doneBtn.SetEnabled(enabled)
	}
}

// state is the picker's exported choice and bounds now: days, and their
// times where ShowTime asks for them.
func (p *CalendarPicker) state() calendarState {
	mins, minsEnd := -1, -1
	secs, secsEnd := -1, -1
	if p.ShowSeconds {
		switch p.Mode {
		case CalendarRange:
			if !p.Start.IsZero() {
				secs = p.Start.Second()
			}
			if !p.End.IsZero() {
				secsEnd = p.End.Second()
			}
		default:
			if !p.Date.IsZero() {
				secs = p.Date.Second()
			}
		}
	}
	if p.ShowTime {
		switch p.Mode {
		case CalendarRange:
			if !p.Start.IsZero() {
				mins = p.Start.Hour()*60 + p.Start.Minute()
			}
			if !p.End.IsZero() {
				minsEnd = p.End.Hour()*60 + p.End.Minute()
			}
		default:
			if !p.Date.IsZero() {
				mins = p.Date.Hour()*60 + p.Date.Minute()
			}
		}
	}
	return calendarState{mode: p.Mode, date: calendarDayOf(p.Date), start: calendarDayOf(p.Start),
		end: calendarDayOf(p.End), min: calendarDayOf(p.Min), max: calendarDayOf(p.Max),
		weekStartsOn: p.WeekStartsOn, weekNumbers: p.WeekNumbers, twoMonths: p.TwoMonths,
		showPresets: p.ShowPresets, mins: mins, minsEnd: minsEnd, secs: secs, secsEnd: secsEnd,
		weekdaysOff: weekdaysOffFlags(p.DisabledWeekdays), showMarkLegend: p.ShowMarkLegend, highlightWeek: p.HighlightThisWeek, showDayOfYear: p.ShowDayOfYear, today: calendarDayOf(calendarToday())}
}

// mergePickerChoiceIntoCalendar copies only the endpoints the app
// changed since the last synchronization into the calendar, keeping
// the day just chosen on the others, and only the endpoints the
// picker's current mode uses. It reports which of a range's ends it
// copied, for picked to recombine with the clicked day. It does not
// record the copies as accepted: saved stands until a choice based on
// them is accepted.
func (p *CalendarPicker) mergePickerChoiceIntoCalendar() (changedStart, changedEnd bool) {
	st := p.state()
	if st == p.pickerSync {
		return false, false
	}
	clicked := calendarDayOf(p.cal.active)
	skip := func(cur time.Time) bool {
		return !clicked.IsZero() && sameCalendarDay(cur, clicked)
	}
	if p.Mode != CalendarRange {
		if st.date != p.pickerSync.date || st.mins != p.pickerSync.mins || st.secs != p.pickerSync.secs {
			if !skip(p.cal.Date) || p.Date.IsZero() {
				p.cal.Date = p.Date
			}
			if !p.Date.IsZero() {
				p.startClock = p.Date.Hour()*60 + p.Date.Minute()
				p.startSec = p.Date.Second()
			}
		}
	} else {
		if st.start != p.pickerSync.start || st.mins != p.pickerSync.mins || st.secs != p.pickerSync.secs {
			changedStart = true
			if !skip(p.cal.Start) || p.Start.IsZero() {
				p.cal.Start = p.Start
			}
			if !p.Start.IsZero() {
				p.startClock = p.Start.Hour()*60 + p.Start.Minute()
				p.startSec = p.Start.Second()
			}
		}
		if st.end != p.pickerSync.end || st.minsEnd != p.pickerSync.minsEnd || st.secsEnd != p.pickerSync.secsEnd {
			changedEnd = true
			if !skip(p.cal.End) || p.End.IsZero() {
				p.cal.End = p.End
			}
			if !p.End.IsZero() {
				p.endClock = p.End.Hour()*60 + p.End.Minute()
				p.endSec = p.End.Second()
			}
		}
	}
	p.pickerSync = st
	return changedStart, changedEnd
}

// syncCalendarFromPicker puts the picker's settings on its calendar and
// syncs it: the bounds, the off weekdays, the marks and the rest, read
// again where they changed while the popover is open, so a day chosen
// next is judged against the limits in force now.
func (p *CalendarPicker) syncCalendarFromPicker(push bool) {
	if push && p.state() != p.pickerSync {
		p.adoptPickerChoiceIntoCalendar()
		p.savedDate, p.savedStart, p.savedEnd = p.Date, p.Start, p.End
		p.pickerSync = p.state()
	}
	p.cal.Mode = p.Mode
	p.cal.Min, p.cal.Max, p.cal.WeekStartsOn = p.Min, p.Max, p.WeekStartsOn
	p.cal.WeekNumbers = p.WeekNumbers
	p.cal.TwoMonths = p.TwoMonths
	p.cal.ShowPresets = p.ShowPresets
	p.cal.CustomPresets = p.CustomPresets
	p.cal.MarkDay = p.MarkDay
	p.cal.DisabledWeekdays = p.DisabledWeekdays
	p.cal.ShowMarkLegend = p.ShowMarkLegend
	p.cal.HighlightThisWeek = p.HighlightThisWeek
	p.cal.ShowDayOfYear = p.ShowDayOfYear
	p.cal.MarkedSpans = p.MarkedSpans
	p.cal.beforePreset = func() { p.syncCalendarFromPicker(false) }
	p.cal.sync()
}

// Open shows the calendar under the field, holding the choice the field
// holds now. Words typed but not yet taken are taken first, and words
// that are not a date stay in the field as its error while the calendar
// is open to fix them.
func (p *CalendarPicker) Open() {
	if !p.Enabled() || p.pop.Opened() {
		return
	}
	p.commitTyped()
	if !p.Enabled() {
		return
	}
	p.cal.Date, p.cal.Start, p.cal.End = p.Date, p.Start, p.End
	p.syncCalendarFromPicker(true)
	p.initClocksFromFields()
	p.pickerSync = p.state()
	p.savedDate, p.savedStart, p.savedEnd = p.Date, p.Start, p.End
	p.syncTimeRows()
	p.pop.MaxHeight = p.ui.Interface.HeightFloor()
	p.pop.Open(p, p.placeCalendar)
}

// placeCalendar puts the popover under the field where it fits there,
// above the field where it would run off the bottom of the window, and
// inside the window's edges either way, so no part of the calendar is
// cut off at the smallest window.
func (p *CalendarPicker) placeCalendar(bounds geom.Rect, size geom.Size) geom.Rect {
	if room0 := float32(p.ui.Interface.Space()); size.Width > bounds.Width-2*room0 {
		size.Width = bounds.Width - 2*room0
	}
	a := anchorIn(p)
	gap := float32(p.ui.Interface.SpaceNear())
	room := float32(p.ui.Interface.Space())
	x := a.X
	if x+size.Width > bounds.Right()-room {
		x = a.Right() - size.Width
	}
	if x < bounds.X+room {
		x = bounds.X + room
	}
	if x+size.Width > bounds.Right()-room {
		x = max(bounds.X, bounds.Right()-room-size.Width)
	}
	availW := bounds.Width - 2*room
	if size.Width > availW {
		size.Width = availW
	}
	availH := bounds.Height - 2*room
	height := size.Height
	if height > availH {
		height = availH
	}
	y := a.Bottom() + gap
	if y+height > bounds.Bottom()-room {
		above := a.Y - gap - height
		if above >= bounds.Y+room {
			y = above
		} else if a.Y-bounds.Y >= bounds.Bottom()-(a.Bottom()+gap) {
			y = max(bounds.Y+room, a.Y-gap-height)
		} else {
			y = bounds.Y + room
		}
	}
	if y+height > bounds.Bottom()-room {
		y = max(bounds.Y+room, bounds.Bottom()-room-height)
	}
	return geom.NewRect(x, y, size.Width, height)
}

// Opened reports whether the calendar is showing.
func (p *CalendarPicker) Opened() bool { return p.pop.Opened() }

// Close takes the calendar away, leaving the words the fields hold.
func (p *CalendarPicker) Close() { p.pop.Close() }

// Calendar is the calendar the popover holds, for an app that would style
// or drive it itself.
func (p *CalendarPicker) Calendar() *Calendar { return p.cal }

// picked copies the calendar's choice into the field's and, where the
// choice is complete, closes the popover.
func (p *CalendarPicker) picked() {
	if !p.Enabled() {
		return
	}
	// Limits first, and the app's own newer choice with them: what the
	// app changed while the popover was open judges this press, merged
	// endpoint by endpoint so the day just chosen is not overwritten
	// by the fields as they stood at the last synchronization.
	// Clearing bypasses merge and validation alike: an empty choice in
	// the calendar is the user's action, whatever now forbids the day
	// that was chosen. A cleared start the app made while open is
	// applied first, so the clicked day starts a new range.
	// Clearing is judged by what the calendar shows in its own mode:
	// a range calendar cleared both ends, a single one its date. The
	// picker's fields for its current mode then clear, the other
	// mode's saved values untouched.
	cleared := (p.cal.Mode == CalendarRange && p.cal.Start.IsZero() && p.cal.End.IsZero()) ||
		(p.cal.Mode != CalendarRange && p.cal.Date.IsZero())
	if cleared {
		if p.Mode == CalendarRange {
			p.Start, p.End = time.Time{}, time.Time{}
			p.savedStart, p.savedEnd = time.Time{}, time.Time{}
		} else {
			p.Date = time.Time{}
			p.savedDate = time.Time{}
		}
		p.revertText()
		if p.OnChoose != nil {
			p.OnChoose()
		}
		if !p.Enabled() {
			return
		}
		p.pickerSync = p.state()
		p.syncCalendarFromPicker(false)
		p.pop.Close()
		return
	}
	changedStart, changedEnd := p.mergePickerChoiceIntoCalendar()
	clickedDay := calendarDayOf(p.cal.active)
	modeSwitched := p.cal.Mode != p.Mode
	mergedStart, mergedEnd := p.Start, p.End
	p.syncCalendarFromPicker(false)
	// The app's latest choice, after the merge: a refusal restores
	// this, not the older saved one.
	accDate, accStart, accEnd := p.Date, p.Start, p.End
	// The clicked day is judged first, before reconstruction can move
	// the other end onto it.
	if !clickedDay.IsZero() && !p.pickerChoosableDay(clickedDay) {
		p.Date, p.Start, p.End = accDate, accStart, accEnd
		p.cal.Date, p.cal.Start, p.cal.End = accDate, accStart, accEnd
		p.cal.rebuild()
		return
	}
	reject := func() {
		p.Date, p.Start, p.End = accDate, accStart, accEnd
		p.cal.Date, p.cal.Start, p.cal.End = accDate, accStart, accEnd
		p.cal.rebuild()
	}
	// A start or end the app changed while the popover was open combines
	// with the day just clicked, which the calendar paired against the
	// values it held before: put the two together in order, unless the
	// change cleared that end, in which case the clicked day stands
	// alone as a new start. Where the app supplied both ends, the
	// range was already complete and the click starts a new one.
	if p.Mode == CalendarRange {
		switch {
		case changedStart && changedEnd:
			p.cal.Start, p.cal.End = clickedDay, time.Time{}
		case changedEnd && mergedEnd.IsZero():
			p.cal.Start, p.cal.End = clickedDay, time.Time{}
		case changedStart && mergedStart.IsZero():
			p.cal.Start, p.cal.End = clickedDay, time.Time{}
		case changedStart && !mergedStart.IsZero() && sameCalendarDay(mergedStart, clickedDay):
			// The app moved the start onto the clicked day: the
			// click confirms that start alone.
			p.cal.Start, p.cal.End = mergedStart, time.Time{}
		case changedStart && !mergedStart.IsZero():
			p.cal.Start, p.cal.End = mergedStart, clickedDay
			if cmpCalendarDay(p.cal.End, p.cal.Start) < 0 {
				p.cal.Start, p.cal.End = p.cal.End, p.cal.Start
			}
		case changedEnd && !mergedEnd.IsZero() && !sameCalendarDay(mergedEnd, clickedDay):
			p.cal.Start, p.cal.End = mergedEnd, clickedDay
			if cmpCalendarDay(p.cal.End, p.cal.Start) < 0 {
				p.cal.Start, p.cal.End = p.cal.End, p.cal.Start
			}
		}
	}
	// The day just clicked is judged against the limits in force now,
	// before any sorting against the other end.
	clicked := clickedDay
	// A mode the app switched while the popover was open applies to
	// this click: the calendar chose in the old mode, so reinterpret
	// the clicked day in the current one.
	if modeSwitched {
		if p.Mode == CalendarRange {
			if !mergedStart.IsZero() && !sameCalendarDay(mergedStart, clicked) {
				p.cal.Start, p.cal.End = mergedStart, clicked
				if cmpCalendarDay(p.cal.End, p.cal.Start) < 0 {
					p.cal.Start, p.cal.End = p.cal.End, p.cal.Start
				}
			} else {
				p.cal.Start, p.cal.End = clicked, time.Time{}
			}
			p.cal.Date = time.Time{}
		} else {
			p.cal.Date, p.cal.Start, p.cal.End = clicked, time.Time{}, time.Time{}
		}
		p.cal.Mode = p.Mode
	}
	if p.Mode == CalendarRange {
		if !p.cal.Start.IsZero() && !p.cal.End.IsZero() &&
			(cmpCalendarDay(p.cal.End, p.cal.Start) < 0 ||
				(sameCalendarDay(p.cal.End, p.cal.Start) && p.cal.End.Before(p.cal.Start))) {
			p.cal.Start, p.cal.End = p.cal.End, p.cal.Start
		}
		if !p.cal.Start.IsZero() && !p.cal.choosable(p.cal.Start) {
			if !p.cal.End.IsZero() && p.cal.choosable(p.cal.End) && !sameCalendarDay(p.cal.End, p.cal.Start) {
				// The start fell out of bounds: the day just
				// chosen starts a new range.
				p.cal.Start, p.cal.End = p.cal.End, time.Time{}
			} else {
				reject()
				return
			}
		}
		if !p.cal.End.IsZero() && !p.cal.choosable(p.cal.End) {
			// The other end fell out of bounds: the day just
			// chosen, itself choosable above, restarts the range.
			p.cal.Start, p.cal.End = clicked, time.Time{}
		}
	} else if !p.cal.Date.IsZero() && !p.cal.choosable(p.cal.Date) {
		reject()
		return
	}
	if p.Mode == CalendarRange {
		p.Start, p.End = p.cal.Start, p.cal.End
	} else {
		p.Date = p.cal.Date
	}
	complete := p.Mode != CalendarRange ||
		(!p.Start.IsZero() && !p.End.IsZero()) || p.Start.IsZero()
	if p.ShowTime {
		// A nonexistent time of day on the chosen date (the hour the
		// clocks skip) refuses the choice: the field keeps its date,
		// the controls their time, and the error says why.
		invalid := func(t time.Time, mins, secs int) bool {
			return !t.IsZero() && !clockTimeValid(withClock(t, mins, p.clockSecs(secs)), mins, p.clockSecs(secs))
		}
		invalidAny := invalid(p.Date, p.startClock, p.startSec)
		if p.Mode == CalendarRange {
			invalidAny = invalid(p.Start, p.startClock, p.startSec) || invalid(p.End, p.endClock, p.endSec)
		}
		if invalidAny {
			// The latest accepted value stands, with the time rows'
			// clocks kept: stepping time again applies it there too.
			p.Date, p.Start, p.End = accDate, accStart, accEnd
			p.cal.Date, p.cal.Start, p.cal.End = accDate, accStart, accEnd
			p.cal.rebuild()
			p.revertText()
			p.pop.Close()
			p.Error, p.badError = "That time does not exist on that date. The clocks move forward that morning.", "That time does not exist on that date. The clocks move forward that morning."
			p.MarkForLayoutAndRedraw()
			p.MarkForLayoutRecursivelyUpward()
			return
		}
		off := func(cur, saved time.Time, mins, secs int) time.Time {
			if !saved.IsZero() && sameCalendarDay(saved, cur) {
				return withClockOffset(saved, mins, secs)
			}
			return withClockOffset(cur, mins, secs)
		}
		if p.Mode == CalendarRange {
			p.Start = off(p.Start, p.savedStart, p.startClock, p.clockSecs(p.startSec))
			p.End = off(p.End, p.savedEnd, p.endClock, p.clockSecs(p.endSec))
		} else {
			p.Date = off(p.Date, p.savedDate, p.startClock, p.clockSecs(p.startSec))
		}
		if p.Mode == CalendarRange && !p.Start.IsZero() && !p.End.IsZero() &&
			sameCalendarDay(p.Start, p.End) && p.End.Before(p.Start) {
			p.endClock, p.endSec = p.startClock, p.startSec
			p.End = p.Start
		}
	}
	if p.Error == p.badError {
		p.clearPickerError()
	}
	p.synced = p.state()
	p.revertText()
	if p.OnChoose != nil {
		p.OnChoose()
	}
	if !p.Enabled() {
		return
	}
	p.adoptPickerChoiceIntoCalendar()
	p.savedDate, p.savedStart, p.savedEnd = p.Date, p.Start, p.End
	p.pickerSync = p.state()
	p.syncCalendarFromPicker(false)
	if p.ShowTime && p.Mode != CalendarRange {
		complete = false // the popover stays for the time; Done closes it
	}
	if complete {
		p.pop.Close()
	}
}

// shown is the words the fields carry, in the form the field shows and
// reads back.
func (p *CalendarPicker) shown() string {
	loc := p.ui.dateLocaleFor()
	at := func(t time.Time) string {
		base := ""
		if p.ShowDayOfYear {
			base = " · day " + p.ui.Number(calendarDayOf(t).YearDay())
		}
		if p.ShowTime {
			words := loc.short(calendarDayOf(t)) + " " + loc.clock(t)
			if p.ShowSeconds {
				if loc.hour12 {
					h := t.Hour() % 12
					if h == 0 {
						h = 12
					}
					suffix := "AM"
					if t.Hour() >= 12 {
						suffix = "PM"
					}
					words = loc.short(calendarDayOf(t)) + fmt.Sprintf(" %d:%02d:%02d %s", h, t.Minute(), t.Second(), suffix)
				} else {
					words = loc.short(calendarDayOf(t)) + fmt.Sprintf(" %02d:%02d:%02d", t.Hour(), t.Minute(), t.Second())
				}
			}
			return words + base
		}
		return loc.short(calendarDayOf(t)) + base
	}
	switch p.Mode {
	case CalendarRange:
		switch {
		case p.Start.IsZero():
			return ""
		case p.End.IsZero():
			return at(p.Start) + " – …"
		default:
			return at(p.Start) + " – " + at(p.End)
		}
	default:
		if p.Date.IsZero() {
			return ""
		}
		return at(p.Date)
	}
}

// syncFromFields puts the fields' words in the field where an app has
// set the fields since they were last shown there, and keeps the
// placeholder the mode asks for where the app set none of its own. It
// runs at every layout, through the field's place hook: words being
// typed do not change the fields, so they stand.
func (p *CalendarPicker) syncFromFields() {
	want := "Select a date"
	if p.Mode == CalendarRange {
		want = "Select dates"
	}
	if p.Placeholder == p.autoWords {
		p.autoWords = want
		p.Placeholder = want
	}
	if st := p.state(); st != p.synced {
		p.synced = st
		p.initClocksFromFields()
		if !p.edited {
			p.revertText()
		}
	}
	if p.pop != nil && p.pop.Opened() {
		p.syncCalendarFromPicker(true)
	}
	p.syncTimeRows()
}

// revertText puts the fields' words back in the field, words typed but
// not taken giving way to them, and takes a bad-input error away.
func (p *CalendarPicker) revertText() {
	if p.Error == p.badError && p.Error != "" {
		p.clearPickerError()
		p.MarkForLayoutAndRedraw()
		p.MarkForLayoutRecursivelyUpward()
	}
	if words := p.shown(); !p.setting && p.Text() != words {
		p.setting = true
		p.SetText(words)
		p.setting = false
	}
	p.edited = false
}

// commitTyped takes the words in the field as the choice, where they are
// a date or two. Words that are not a date, or outside the bounds, become
// the field's error and leave the choice as it was. Empty words clear
// the choice. Words already showing the choice, untouched, do nothing.
func (p *CalendarPicker) commitTyped() {
	if !p.Enabled() {
		return
	}
	// Fields the app changed since the text was last shown win over
	// the old text: syncing puts their words in the field first, so
	// leaving or opening cannot restore a superseded choice. Words
	// being typed do not change the fields, so they stand.
	p.syncFromFields()
	raw := strings.TrimSpace(p.Text())
	// The field's own words for the choice it holds, the half-chosen
	// range's ellipsis among them, are not input to parse.
	if raw == p.shown() {
		p.edited = false
		if p.Error == p.badError {
			p.clearPickerError()
			p.MarkForLayoutAndRedraw()
			p.MarkForLayoutRecursivelyUpward()
		}
		return
	}
	date, start, end, errWords := p.parseTyped(raw)
	if errWords != "" {
		p.Error, p.badError = errWords, errWords
		p.MarkForLayoutAndRedraw()
		p.MarkForLayoutRecursivelyUpward()
		return
	}
	sameValue := func(a, b time.Time) bool {
		if a.IsZero() || b.IsZero() {
			return a.IsZero() && b.IsZero()
		}
		if p.ShowTime {
			if p.ShowSeconds {
				return sameCalendarDay(a, b) && a.Hour() == b.Hour() && a.Minute() == b.Minute() && a.Second() == b.Second()
			}
			return sameCalendarDay(a, b) && a.Hour() == b.Hour() && a.Minute() == b.Minute()
		}
		return sameCalendarDay(a, b)
	}
	if sameValue(date, p.Date) && sameValue(start, p.Start) && sameValue(end, p.End) {
		// The value stands, but the words may not be its form (typed
		// seconds let go): show them again.
		p.revertText()
		if p.Error == p.badError {
			p.clearPickerError()
		}
		return
	}
	if p.Mode == CalendarRange {
		p.Start, p.End = start, end
	} else {
		p.Date = date
	}
	p.initClocksFromFields()
	if p.Error == p.badError {
		p.clearPickerError()
	}
	p.synced = p.state()
	p.pickerSync = p.state()
	p.revertText()
	p.savedDate, p.savedStart, p.savedEnd = p.Date, p.Start, p.End
	if p.OnChoose != nil {
		p.OnChoose()
	}
	if p.pop.Opened() {
		p.adoptPickerChoiceIntoCalendar()
		p.savedDate, p.savedStart, p.savedEnd = p.Date, p.Start, p.End
		p.pickerSync = p.state()
		p.syncCalendarFromPicker(false)
	}
}

// parseTyped reads typed words as a choice, in the form the field shows
// and the other forms its words promise. The second result is the error
// to show, "" where the words were read.
func (p *CalendarPicker) parseTyped(raw string) (date, start, end time.Time, errWords string) {
	if raw == "" {
		return time.Time{}, time.Time{}, time.Time{}, ""
	}
	// The picker's own unfinished range, edited at its start: the
	// dash and ellipsis stand, the date before them is the new start.
	if p.Mode == CalendarRange {
		for _, suffix := range []string{" – …", " — …", " - …"} {
			if strings.HasSuffix(raw, suffix) {
				d, code := parseTypedPart(strings.TrimSuffix(raw, suffix), p.ui.dateLocaleFor(), p.ShowTime, p.ShowSeconds)
				if code == typedNoSuchTime {
					return time.Time{}, time.Time{}, time.Time{}, "That time does not exist on that date. The clocks move forward that morning."
				}
				if code != typedOK {
					return time.Time{}, time.Time{}, time.Time{}, p.notDateWords()
				}
				if p.calOutside(d) {
					return time.Time{}, time.Time{}, time.Time{}, p.outsideWords()
				}
				if p.weekdayOff(d) {
					return time.Time{}, time.Time{}, time.Time{}, p.weekdayOffWords()
				}
				return time.Time{}, d, time.Time{}, ""
			}
		}
	}
	parts := splitTypedRange(raw)
	dates := make([]time.Time, len(parts))
	for i, part := range parts {
		d, code := parseTypedPart(part, p.ui.dateLocaleFor(), p.ShowTime, p.ShowSeconds)
		if code == typedNoSuchTime {
			return time.Time{}, time.Time{}, time.Time{}, "That time does not exist on that date. The clocks move forward that morning."
		}
		if code != typedOK {
			return time.Time{}, time.Time{}, time.Time{}, p.notDateWords()
		}
		if p.calOutside(d) {
			return time.Time{}, time.Time{}, time.Time{}, p.outsideWords()
		}
		if p.weekdayOff(d) {
			return time.Time{}, time.Time{}, time.Time{}, p.weekdayOffWords()
		}
		dates[i] = d
	}
	switch p.Mode {
	case CalendarRange:
		switch len(dates) {
		case 1:
			return time.Time{}, dates[0], time.Time{}, ""
		case 2:
			a, b := dates[0], dates[1]
			if a.After(b) {
				a, b = b, a
			}
			return time.Time{}, a, b, ""
		default:
			return time.Time{}, time.Time{}, time.Time{}, p.notDateWords()
		}
	default:
		if len(dates) != 1 {
			return time.Time{}, time.Time{}, time.Time{}, p.notDateWords()
		}
		return dates[0], time.Time{}, time.Time{}, ""
	}
}

// splitTypedRange is the one or two dates words carry, the dash between
// them a space either side or standing with the dates.
func splitTypedRange(raw string) []string {
	for _, sep := range []string{" – ", " — ", " - "} {
		if i := strings.Index(raw, sep); i >= 0 {
			return []string{strings.TrimSpace(raw[:i]), strings.TrimSpace(raw[i+len(sep):])}
		}
	}
	return []string{raw}
}

// typedDateLayouts are the forms typed words are read in: the form the
// field shows, the month spelled out, the day first, and year first with
// dashes, which no other form here can be mistaken for.
var typedDateLayouts = []string{
	"Jan 2, 2006",
	"January 2, 2006",
	"2 Jan 2006",
	"2 January 2006",
	"2006-01-02",
}

// parseTypedDate reads one date, runs of spaces collapsed as a typist's
// hand leaves them. The forms with English month names are always read,
// whatever the locale; the locale's own month names and its numeric form
// are read beside them.
func parseTypedDate(words string, loc dateLocale) (time.Time, bool) {
	words = strings.Join(strings.Fields(words), " ")
	for _, layout := range typedDateLayouts {
		// Read in UTC, where no local midnight is skipped, and take
		// the day as written into a local date.
		if t, err := time.Parse(layout, strings.TrimSuffix(words, ".")); err == nil {
			return typedDateValid(t.Year(), int(t.Month()), t.Day())
		}
	}
	fields := strings.FieldsFunc(words, func(r rune) bool { return r == ' ' || r == ',' })
	month, year := 0, 0
	var nums []int
	scanOK := true
	for _, f := range fields {
		core := strings.TrimSuffix(f, ".")
		if core == "de" {
			continue
		}
		if m := monthNamed(f, loc); m > 0 && month == 0 {
			month = m
			continue
		}
		if n, err := strconv.Atoi(core); err == nil {
			nums = append(nums, n)
			if len(core) == 4 {
				year = n
			}
			continue
		}
		// Not a word of the named form: the numeric form below may
		// still read it, a dotted date being one token here.
		scanOK = false
		break
	}
	if scanOK && month > 0 && len(nums) == 2 && year > 0 {
		day := nums[0]
		if nums[1] == year {
			day = nums[0]
		} else if nums[0] == year {
			day = nums[1]
		} else {
			return time.Time{}, false
		}
		return typedDateValid(year, month, day)
	}
	if loc.numericSep != "" {
		if parts := strings.Split(words, loc.numericSep); len(parts) == 3 {
			var n [3]int
			ok := true
			// Years are four decimal digits: a two-digit or signed
			// year would select a date centuries off silently.
			yearPart := strings.TrimSpace(parts[2])
			if len(yearPart) != 4 {
				ok = false
			}
			for _, r := range yearPart {
				if r < '0' || r > '9' {
					ok = false
				}
			}
			for i, part := range parts {
				v, err := strconv.Atoi(strings.TrimSpace(part))
				if err != nil {
					ok = false
					break
				}
				n[i] = v
			}
			if ok && n[2] < 1000 {
				ok = false
			}
			if ok {
				if loc.numericDMY {
					return typedDateValid(n[2], n[1], n[0])
				}
				return typedDateValid(n[2], n[0], n[1])
			}
		}
	}
	return time.Time{}, false
}

// monthNamed is the number of the month a word names in a locale, its
// full or short name, a trailing stop left on or off.
func monthNamed(word string, loc dateLocale) int {
	for i := range loc.monthsFull {
		if strings.EqualFold(word, loc.monthsFull[i]) || strings.EqualFold(word, loc.monthsShort[i]) {
			return i + 1
		}
	}
	return 0
}

// typedDateValid is a date of parts, refused where the month has no such
// day instead of spilling into the next month.
func typedDateValid(year, month, day int) (time.Time, bool) {
	if year < 1000 || year > 9999 {
		return time.Time{}, false
	}
	t := time.Date(year, time.Month(month), day, 12, 0, 0, 0, time.Local)
	if t.Year() != year || int(t.Month()) != month || t.Day() != day {
		return time.Time{}, false
	}
	return t, true
}

// calOutside reports whether a day is outside Min and Max.
func (p *CalendarPicker) calOutside(day time.Time) bool {
	if !p.Min.IsZero() && cmpCalendarDay(day, p.Min) < 0 {
		return true
	}
	return !p.Max.IsZero() && cmpCalendarDay(day, p.Max) > 0
}

// notDateWords is the field's error for words that are not a date.
func (p *CalendarPicker) notDateWords() string {
	loc := p.ui.dateLocaleFor()
	at := func(day int) string {
		t := time.Date(2026, time.December, day, 14, 30, 0, 0, time.Local)
		if p.ShowTime {
			return loc.short(t) + " " + loc.clock(t)
		}
		return loc.short(t)
	}
	if p.Mode == CalendarRange {
		example := at(16) + " – " + at(20)
		return "Enter a date or two dates such as " + example + "."
	}
	return "Enter a date such as " + at(15) + ", or 2026-12-15."
}

// weekdayOff reports whether a day falls on a weekday the picker will
// not choose.
func (p *CalendarPicker) weekdayOff(day time.Time) bool {
	return weekdaysOffFlags(p.DisabledWeekdays)[calendarDayOf(day).Weekday()]
}

// weekdayOffWords is the field's error for a date on a weekday that
// cannot be chosen, naming the weekdays that can.
func (p *CalendarPicker) weekdayOffWords() string {
	var off []string
	for wd := time.Sunday; wd <= time.Saturday; wd++ {
		if weekdaysOffFlags(p.DisabledWeekdays)[wd] {
			off = append(off, wd.String()+"s")
		}
	}
	if len(off) == 0 {
		return "Enter a date that can be chosen."
	}
	word := off[0]
	switch len(off) {
	case 1:
	case 2:
		word += " and " + off[1]
	default:
		word = strings.Join(off[:len(off)-1], ", ") + " and " + off[len(off)-1]
	}
	return word + " cannot be chosen."
}

// outsideWords is the field's error for a date outside the bounds.
func (p *CalendarPicker) outsideWords() string {
	date := "a date"
	if p.Mode == CalendarRange {
		date = "dates"
	}
	loc := p.ui.dateLocaleFor()
	lo, hi := calendarDayOf(p.Min), calendarDayOf(p.Max)
	switch {
	case !lo.IsZero() && !hi.IsZero():
		return "Enter " + date + " from " + loc.short(lo) + " to " + loc.short(hi) + "."
	case !lo.IsZero():
		return "Enter " + date + " on or after " + loc.short(lo) + "."
	default:
		return "Enter " + date + " on or before " + loc.short(hi) + "."
	}
}

// dateLocale is how the reader's language writes a date: the month and
// weekday names, and the order the parts stand in when a date is shown in
// full or short, and read back from typed words. The library's own words
// stay English; only dates take the reader's form, as numbers do. A
// language with no table here, and no language set at all, takes the
// American English form the calendar first showed.
type dateLocale struct {
	monthsFull    [12]string
	monthsShort   [12]string
	weekdaysFull  [7]string // Sunday first
	weekdaysShort [7]string // Sunday first, two letters for a column head
	weekWord      string    // the week column's heading, with week numbers
	shortDate     func(day int, month string, year int) string
	longDate      func(weekday string, day int, month string, year int) string
	monthYear     func(month string, year int) string
	// numericSep and numericDMY say how a typed date of three numbers is
	// read: the separator between them, and whether the day comes before
	// the month.
	numericSep string
	numericDMY bool
	// hour12 marks the 12-hour clock with AM and PM; the other forms
	// write the hour 0 to 23.
	hour12 bool
}

func (l dateLocale) short(t time.Time) string {
	return l.shortDate(t.Day(), l.monthsShort[t.Month()-1], t.Year())
}

func (l dateLocale) long(t time.Time) string {
	return l.longDate(l.weekdaysFull[t.Weekday()], t.Day(), l.monthsFull[t.Month()-1], t.Year())
}

// clock is a time of day in this locale's form, hour and minute.
func (l dateLocale) clock(t time.Time) string {
	if l.hour12 {
		h := t.Hour() % 12
		if h == 0 {
			h = 12
		}
		suffix := "AM"
		if t.Hour() >= 12 {
			suffix = "PM"
		}
		return fmt.Sprintf("%d:%02d %s", h, t.Minute(), suffix)
	}
	return fmt.Sprintf("%02d:%02d", t.Hour(), t.Minute())
}

func (l dateLocale) monthOfYear(t time.Time) string {
	return l.monthYear(l.monthsFull[t.Month()-1], t.Year())
}

// dateLocaleFor is the reader's date locale, from the language the
// interface was set up with.
func (u *UI) dateLocaleFor() dateLocale {
	base, _ := u.Locale.Base()
	switch base.String() {
	case "de":
		return dateLocaleGerman
	case "fr":
		return dateLocaleFrench
	case "es":
		return dateLocaleSpanish
	case "it":
		return dateLocaleItalian
	case "pt":
		return dateLocalePortuguese
	case "nl":
		return dateLocaleDutch
	case "en":
		if region, _ := u.Locale.Region(); region.String() == "GB" {
			return dateLocaleBritish
		}
		return dateLocaleAmerican
	default:
		return dateLocaleAmerican
	}
}

var dateLocaleAmerican = dateLocale{
	monthsFull:    [12]string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"},
	monthsShort:   [12]string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"},
	weekdaysFull:  [7]string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"},
	weekdaysShort: [7]string{"Su", "Mo", "Tu", "We", "Th", "Fr", "Sa"},
	weekWord:      "Wk",
	shortDate:     func(day int, month string, year int) string { return fmt.Sprintf("%s %d, %d", month, day, year) },
	longDate: func(weekday string, day int, month string, year int) string {
		return fmt.Sprintf("%s, %s %d, %d", weekday, month, day, year)
	},
	monthYear:  func(month string, year int) string { return fmt.Sprintf("%s %d", month, year) },
	numericSep: "/",
	hour12:     true,
}

var dateLocaleBritish = dateLocale{
	monthsFull:    dateLocaleAmerican.monthsFull,
	monthsShort:   dateLocaleAmerican.monthsShort,
	weekdaysFull:  dateLocaleAmerican.weekdaysFull,
	weekdaysShort: dateLocaleAmerican.weekdaysShort,
	weekWord:      "Wk",
	shortDate:     func(day int, month string, year int) string { return fmt.Sprintf("%d %s %d", day, month, year) },
	longDate: func(weekday string, day int, month string, year int) string {
		return fmt.Sprintf("%s, %d %s %d", weekday, day, month, year)
	},
	monthYear:  dateLocaleAmerican.monthYear,
	numericSep: "/",
	numericDMY: true,
}

var dateLocaleGerman = dateLocale{
	monthsFull:    [12]string{"Januar", "Februar", "März", "April", "Mai", "Juni", "Juli", "August", "September", "Oktober", "November", "Dezember"},
	monthsShort:   [12]string{"Jan", "Feb", "Mär", "Apr", "Mai", "Jun", "Jul", "Aug", "Sep", "Okt", "Nov", "Dez"},
	weekdaysFull:  [7]string{"Sonntag", "Montag", "Dienstag", "Mittwoch", "Donnerstag", "Freitag", "Samstag"},
	weekdaysShort: [7]string{"So", "Mo", "Di", "Mi", "Do", "Fr", "Sa"},
	weekWord:      "KW",
	shortDate:     func(day int, month string, year int) string { return fmt.Sprintf("%d. %s %d", day, month, year) },
	longDate: func(weekday string, day int, month string, year int) string {
		return fmt.Sprintf("%s, %d. %s %d", weekday, day, month, year)
	},
	monthYear:  dateLocaleAmerican.monthYear,
	numericSep: ".",
	numericDMY: true,
}

var dateLocaleFrench = dateLocale{
	monthsFull:    [12]string{"janvier", "février", "mars", "avril", "mai", "juin", "juillet", "août", "septembre", "octobre", "novembre", "décembre"},
	monthsShort:   [12]string{"janv.", "févr.", "mars", "avr.", "mai", "juin", "juil.", "août", "sept.", "oct.", "nov.", "déc."},
	weekdaysFull:  [7]string{"dimanche", "lundi", "mardi", "mercredi", "jeudi", "vendredi", "samedi"},
	weekdaysShort: [7]string{"di", "lu", "ma", "me", "je", "ve", "sa"},
	weekWord:      "Sem",
	shortDate:     func(day int, month string, year int) string { return fmt.Sprintf("%d %s %d", day, month, year) },
	longDate: func(weekday string, day int, month string, year int) string {
		return fmt.Sprintf("%s %d %s %d", weekday, day, month, year)
	},
	monthYear:  dateLocaleAmerican.monthYear,
	numericSep: "/",
	numericDMY: true,
}

var dateLocaleSpanish = dateLocale{
	monthsFull:    [12]string{"enero", "febrero", "marzo", "abril", "mayo", "junio", "julio", "agosto", "septiembre", "octubre", "noviembre", "diciembre"},
	monthsShort:   [12]string{"ene", "feb", "mar", "abr", "may", "jun", "jul", "ago", "sept", "oct", "nov", "dic"},
	weekdaysFull:  [7]string{"domingo", "lunes", "martes", "miércoles", "jueves", "viernes", "sábado"},
	weekdaysShort: [7]string{"do", "lu", "ma", "mi", "ju", "vi", "sá"},
	weekWord:      "Sem",
	shortDate:     func(day int, month string, year int) string { return fmt.Sprintf("%d %s %d", day, month, year) },
	longDate: func(weekday string, day int, month string, year int) string {
		return fmt.Sprintf("%s, %d de %s de %d", weekday, day, month, year)
	},
	monthYear:  dateLocaleAmerican.monthYear,
	numericSep: "/",
	numericDMY: true,
}

var dateLocaleItalian = dateLocale{
	monthsFull:    [12]string{"gennaio", "febbraio", "marzo", "aprile", "maggio", "giugno", "luglio", "agosto", "settembre", "ottobre", "novembre", "dicembre"},
	monthsShort:   [12]string{"gen", "feb", "mar", "apr", "mag", "giu", "lug", "ago", "set", "ott", "nov", "dic"},
	weekdaysFull:  [7]string{"domenica", "lunedì", "martedì", "mercoledì", "giovedì", "venerdì", "sabato"},
	weekdaysShort: [7]string{"do", "lu", "ma", "me", "gi", "ve", "sa"},
	weekWord:      "Sett",
	shortDate:     func(day int, month string, year int) string { return fmt.Sprintf("%d %s %d", day, month, year) },
	longDate: func(weekday string, day int, month string, year int) string {
		return fmt.Sprintf("%s %d %s %d", weekday, day, month, year)
	},
	monthYear:  dateLocaleAmerican.monthYear,
	numericSep: "/",
	numericDMY: true,
}

var dateLocalePortuguese = dateLocale{
	monthsFull:    [12]string{"janeiro", "fevereiro", "março", "abril", "maio", "junho", "julho", "agosto", "setembro", "outubro", "novembro", "dezembro"},
	monthsShort:   [12]string{"jan", "fev", "mar", "abr", "mai", "jun", "jul", "ago", "set", "out", "nov", "dez"},
	weekdaysFull:  [7]string{"domingo", "segunda-feira", "terça-feira", "quarta-feira", "quinta-feira", "sexta-feira", "sábado"},
	weekdaysShort: [7]string{"do", "se", "te", "qa", "qi", "sx", "sá"},
	weekWord:      "Sem",
	shortDate:     func(day int, month string, year int) string { return fmt.Sprintf("%d %s %d", day, month, year) },
	longDate: func(weekday string, day int, month string, year int) string {
		return fmt.Sprintf("%s, %d de %s de %d", weekday, day, month, year)
	},
	monthYear:  dateLocaleAmerican.monthYear,
	numericSep: "/",
	numericDMY: true,
}

var dateLocaleDutch = dateLocale{
	monthsFull:    [12]string{"januari", "februari", "maart", "april", "mei", "juni", "juli", "augustus", "september", "oktober", "november", "december"},
	monthsShort:   [12]string{"jan", "feb", "mrt", "apr", "mei", "jun", "jul", "aug", "sep", "okt", "nov", "dec"},
	weekdaysFull:  [7]string{"zondag", "maandag", "dinsdag", "woensdag", "donderdag", "vrijdag", "zaterdag"},
	weekdaysShort: [7]string{"zo", "ma", "di", "wo", "do", "vr", "za"},
	weekWord:      "Wk",
	shortDate:     func(day int, month string, year int) string { return fmt.Sprintf("%d %s %d", day, month, year) },
	longDate: func(weekday string, day int, month string, year int) string {
		return fmt.Sprintf("%s %d %s %d", weekday, day, month, year)
	},
	monthYear:  dateLocaleAmerican.monthYear,
	numericSep: "/",
	numericDMY: true,
}

// typedReadings are how parseTypedPart reports a part of typed words.
const (
	typedOK = iota
	typedNotDate
	typedNoSuchTime
)

// parseTypedPart reads one typed date, with its time of day after it
// where ShowTime asks: a trailing "14:30", a trailing "2:30 PM", or the
// year-first form joined to its time by a T. Without a time the date is
// at midnight. A time of day that does not exist on that date, the hour
// the clocks skip, reports typedNoSuchTime.
func parseTypedPart(words string, loc dateLocale, withTime, withSeconds bool) (time.Time, int) {
	words = strings.Join(strings.Fields(words), " ")
	// The day-of-year suffix the field itself shows ("· day 349", or a
	// trailing "day 349") is let go: the date before it is the choice.
	for _, sep := range []string{" · day ", " · Day ", " day ", " Day "} {
		if i := strings.LastIndex(words, sep); i > 0 {
			if _, err := strconv.Atoi(words[i+len(sep):]); err == nil {
				words = words[:i]
				break
			}
		}
	}
	if !withTime {
		d, ok := parseTypedDate(words, loc)
		if !ok {
			return time.Time{}, typedNotDate
		}
		return d, typedOK
	}
	withSec := func(sec int) int {
		if withSeconds {
			return sec
		}
		return 0
	}
	makeLocal := func(d time.Time, h, m, sec int) (time.Time, int) {
		t := time.Date(d.Year(), d.Month(), d.Day(), h, m, sec, 0, d.Location())
		if t.Hour() != h || t.Minute() != m || t.Second() != sec || !sameCalendarDay(t, d) {
			return time.Time{}, typedNoSuchTime
		}
		return t, typedOK
	}
	if i := strings.Index(words, "T"); i > 0 {
		if d, ok := parseTypedDate(words[:i], loc); ok {
			if h, m, sec, ok := parseClock(words[i+1:]); ok {
				return makeLocal(d, h, m, withSec(sec))
			}
		}
	}
	fields := strings.Fields(words)
	if len(fields) >= 3 {
		last := strings.ToUpper(strings.ReplaceAll(fields[len(fields)-1], ".", ""))
		if last == "AM" || last == "PM" {
			if h, m, sec, ok := parseClock(fields[len(fields)-2]); ok && h >= 1 && h <= 12 {
				if last == "PM" && h < 12 {
					h += 12
				}
				if last == "AM" && h == 12 {
					h = 0
				}
				if d, ok := parseTypedDate(strings.Join(fields[:len(fields)-2], " "), loc); ok {
					return makeLocal(d, h, m, withSec(sec))
				}
			}
		}
	}
	if len(fields) >= 2 {
		if h, m, sec, ok := parseClock(fields[len(fields)-1]); ok {
			if d, ok := parseTypedDate(strings.Join(fields[:len(fields)-1], " "), loc); ok {
				return makeLocal(d, h, m, withSec(sec))
			}
		}
	}
	d, ok := parseTypedDate(words, loc)
	if !ok {
		return time.Time{}, typedNotDate
	}
	// A date alone is taken at midnight, explicitly, where that time
	// exists on the date.
	return makeLocal(d, 0, 0, 0)
}

// parseClock reads an hour and minute and an optional seconds part:
// "14:30", "2:30", "14:30:15". The caller keeps the seconds where it
// asks for them and lets them go otherwise.
func parseClock(words string) (hour, minute, second int, ok bool) {
	parts := strings.Split(words, ":")
	if len(parts) < 2 || len(parts) > 3 {
		return 0, 0, 0, false
	}
	vals := make([]int, len(parts))
	for i, part := range parts {
		if part == "" || len(part) > 2 {
			return 0, 0, 0, false
		}
		v, err := strconv.Atoi(part)
		if err != nil || v < 0 {
			return 0, 0, 0, false
		}
		vals[i] = v
	}
	if vals[0] > 23 || vals[1] > 59 || (len(vals) == 3 && vals[2] > 59) {
		return 0, 0, 0, false
	}
	if len(vals) == 3 {
		return vals[0], vals[1], vals[2], true
	}
	return vals[0], vals[1], 0, true
}
