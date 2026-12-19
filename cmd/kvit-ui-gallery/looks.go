package main

// The pictures comparing the looks: for each theme, one picture with the
// type roles and the components that have a system look drawn in Kvit's own
// look, Windows' look and the Mac's, side by side, each row of controls with
// one control holding the keyboard focus. A look is the UI's, not a panel's,
// so each part of the picture is drawn in a window of its own and the parts
// are put together here.

import (
	"fmt"
	"image"
	"image/draw"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/platform"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
)

// lookColumn is one column of a comparison picture: a look, in the form of
// the same system, under a title.
type lookColumn struct {
	look  kvitui.Look
	form  kvitui.Form
	title string
}

var lookColumns = []lookColumn{
	{kvitui.LookKvit, kvitui.FormWindows, "Kvit look"},
	{kvitui.LookWindows, kvitui.FormWindows, "Windows look"},
	{kvitui.LookMac, kvitui.FormMac, "macOS look"},
}

// lookRows are the rows of a comparison picture, the type roles and then one
// per component: what the row shows, built afresh in each look, and what
// gives a control in it the keyboard focus. The last is of components neither
// system has, which take a look's accent.
var lookRows = []func(ui *kvitui.UI) (unison.Paneler, func()){
	lookType, lookButtons, lookFields, lookFieldFamily, lookChoices, lookSwitches, lookChecks, lookRadios, lookAmounts,
	lookMenus, lookSurfaces, lookLists, lookPlaces, lookBars, lookScrolling, lookMessages, lookQuestion,
	lookMarks,
}

// lookStage is a row that the pointer or the keys have to act on before it is
// pictured, such as one that shows what opens above a window: menus, popovers
// and tooltips. It is drawn in a Kvit window, whose popup layer those need,
// and open acts on it, called once the window is shown.
type lookStage struct {
	unison.Panel
	open func(w *kvitui.Window, screen *unison.HeadlessScreen)
}

func newLookStage(ui *kvitui.UI, width, height kvitui.Measure, content unison.Paneler,
	open func(w *kvitui.Window, screen *unison.HeadlessScreen)) *lookStage {
	s := &lookStage{open: open}
	s.Self = s
	s.SetLayout(kvitui.OwnSizeLayout{})
	s.AddChild(kvitui.Sized(ui, width, height, content))
	return s
}

// lookMenus is a menu bar with one of its menus open, the keys having moved
// down it to a line with a submenu and opened that.
func lookMenus(ui *kvitui.UI) (unison.Paneler, func()) {
	run := func() {}
	bar := kvitui.NewMenuBar(ui).Add(&kvitui.Command{Std: kvitui.StdSave, Run: run}).
		AddMenu("&Statement",
			kvitui.MenuItem{Text: "Import", Symbol: "arrow-down", Shortcut: command(unison.KeyI), OnSelect: run},
			kvitui.MenuItem{Text: "Group by month", Checked: true, OnSelect: run},
			kvitui.MenuItem{Text: "Split", Symbol: "split", Disabled: true},
			kvitui.MenuItem{Text: "Sort by", Items: []kvitui.MenuItem{
				{Text: "Date", Radio: true, Checked: true, OnSelect: run},
				{Text: "Payee", Radio: true, OnSelect: run},
				{Text: "Amount", Radio: true, OnSelect: run}}},
			kvitui.MenuItem{Separator: true},
			kvitui.MenuItem{Text: "Delete", Symbol: "trash", Danger: true, OnSelect: run})
	content := kvitui.Column(ui, kvitui.SizeSpace, kvitui.FullWidth(bar))
	return newLookStage(ui, kvitui.Px(470), kvitui.Px(270), content, func(_ *kvitui.Window, screen *unison.HeadlessScreen) {
		screen.Do(func() {
			for i, m := range bar.Menus() {
				if strings.TrimPrefix(m.Title, "&") == "Statement" {
					bar.OpenMenu(i)
				}
			}
		})
		// The disabled line is passed over, so the third press is on the
		// line with the submenu.
		for range 3 {
			screen.KeyPress(unison.KeyDown, 0)
		}
		screen.KeyPress(unison.KeyRight, 0)
	}), func() {}
}

// lookSurfaces is the other surfaces that open above a window: a select's
// list, the pointer on an option that is not the chosen one, a popover, a
// tooltip and a hover card.
func lookSurfaces(ui *kvitui.UI) (unison.Paneler, func()) {
	currency := kvitui.NewSelect(ui, "Currency",
		kvitui.Option{Value: "gbp", Label: "Pound sterling"}, kvitui.Option{Value: "eur", Label: "Euro"},
		kvitui.Option{Value: "usd", Label: "US dollar"})
	filter := kvitui.NewButton(ui, "Filter")
	settled := kvitui.NewCheck(ui, "Settled")
	settled.Checked = true
	filters := kvitui.NewPopover(ui, "Filter", settled, kvitui.NewCheck(ui, "Pending"), kvitui.NewCheck(ui, "Disputed"))
	filters.Width = kvitui.Px(200)
	reconcile := kvitui.NewButton(ui, "Reconcile")
	name := kvitui.NewLabel(ui, "Payment to Harlow depot")
	name.Role = kvitui.RoleStrong
	when := kvitui.NewLabel(ui, "17 March 2026 at 09:14")
	when.Role, when.Ink = kvitui.RoleSmall, kvitui.InkTextMuted
	card := kvitui.NewHoverCard(ui, name, when, kvitui.NewFigure(ui, "1,284.50", "GBP"))
	payment := unison.NewPanel()
	content := kvitui.Column(ui, kvitui.SizeSpaceLoose,
		kvitui.Height(ui, kvitui.Px(190), kvitui.Column(ui, kvitui.SizeSpace,
			kvitui.Row(ui, kvitui.SizeSpaceWide, kvitui.Width(ui, kvitui.Px(200), currency), filter))),
		kvitui.At(ui, nil, nil, kvitui.Px(40), reconcile),
		kvitui.Height(ui, kvitui.Px(90), payment))
	return newLookStage(ui, kvitui.Px(470), kvitui.Px(340), content, func(w *kvitui.Window, screen *unison.HeadlessScreen) {
		screen.Do(currency.Focus)
		screen.KeyPress(unison.KeySpace, 0)
		screen.Sync()
		// The middle of the list is its second option.
		shown := w.Popups()
		screen.MouseMove(screen.PanelCenter(shown[len(shown)-1].Panel), 0)
		screen.Sync()
		screen.Do(func() {
			filters.Open(filter, kvitui.PlaceBelow(ui, filter))
			ui.ShowTooltip(reconcile, "Match these against the statement")
			w.Show(&kvitui.Popup{Panel: card, Place: kvitui.PlaceOver(payment), Anchor: payment, Passive: true})
		})
	}), func() {}
}

// lookPayments is the table of the comparison pictures: a date, a payee, a
// state and an amount.
type lookPayments [][4]string

func (p lookPayments) Rows() int { return len(p) }

func (p lookPayments) Columns() []kvitui.TableColumn {
	return []kvitui.TableColumn{
		{Title: "Date", Width: 92, Kind: kvitui.CellDate}, {Title: "Payee", Width: 122},
		{Title: "State", Width: 82, Kind: kvitui.CellChip}, {Title: "Amount", Width: 104, Kind: kvitui.CellMoney},
	}
}

func (p lookPayments) Cell(row, column int) kvitui.CellValue {
	v := kvitui.CellValue{Text: p[row][column]}
	switch {
	case column == 3:
		v.Unit = "GBP"
	case column == 2 && v.Text == "Settled":
		v.Tone = kvitui.ToneSuccess
	case column == 2:
		v.Tone = kvitui.ToneWarning
	}
	return v
}

// lookLists is a list of accounts, one selected and holding the keyboard and
// the pointer on another, and a table with two rows selected that the keyboard
// has left.
func lookLists(ui *kvitui.UI) (unison.Paneler, func()) {
	account := func(name, kind, figure string) *kvitui.SlimRow {
		r := kvitui.NewSlimRow(ui, name)
		r.Kind, r.Figure, r.Unit = kind, figure, "GBP"
		r.Interactive = true
		return r
	}
	checking, savings := account("Checking", "bank", "1,284.50"), account("Savings", "bank", "8,120.00")
	card, cash := account("Credit card", "card", "-312.75"), account("Cash", "wallet", "40.00")
	savings.Selected = true
	payments := kvitui.NewTable(ui, lookPayments{
		{"2026-03-17", "Harlow depot", "Settled", "-1,284.50"}, {"2026-03-16", "Globex", "Settled", "620.00"},
		{"2026-03-14", "Acme", "Pending", "-42.90"}, {"2026-03-11", "Corner shop", "Settled", "-8.15"},
		{"2026-03-09", "Globex", "Settled", "620.00"},
	})
	payments.Label, payments.SortColumn, payments.SortAscending = "Payments", 0, false
	content := kvitui.Column(ui, kvitui.SizeSpaceLoose,
		kvitui.FullWidth(kvitui.Column(ui, kvitui.Px(0), checking, savings, card, cash)),
		kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(212), payments)))
	return newLookStage(ui, kvitui.Px(470), kvitui.Px(392), content, func(_ *kvitui.Window, screen *unison.HeadlessScreen) {
		// The middle of the table is its third row or its second, and a drag
		// from there to the row above selects both.
		at := screen.PanelCenter(payments)
		screen.MouseDown(at, unison.ButtonLeft, 0)
		at.Y -= float32(ui.Interface.RowHeightSlim())
		screen.MouseMove(at, 0)
		screen.MouseUp(at, unison.ButtonLeft, 0)
		screen.Do(savings.Focus)
		screen.Sync()
		screen.MouseMove(screen.PanelCenter(card), 0)
	}), func() {}
}

// lookPlaces is a tree whose selected node holds the keyboard, and a sidebar
// with the pointer on a place that is not the one shown.
func lookPlaces(ui *kvitui.UI) (unison.Paneler, func()) {
	leaf := func(label string) kvitui.TreeNode { return kvitui.TreeNode{Label: label} }
	accounts := kvitui.NewTree(ui, "Accounts",
		kvitui.TreeNode{Label: "Everyday", Children: []kvitui.TreeNode{leaf("Checking"), leaf("Cash")}},
		kvitui.TreeNode{Label: "Savings", Children: []kvitui.TreeNode{
			{Label: "Certificates", Children: []kvitui.TreeNode{leaf("3 years")}}, leaf("Emergency fund")}},
		leaf("Credit card"))
	accounts.ExpandTo(1)
	all := kvitui.NewSidebarItem(ui, "All Notes", "note")
	all.Selected, all.Count = true, 148
	work := kvitui.NewSidebarItem(ui, "Work", "folder")
	work.Add(kvitui.NewSidebarItem(ui, "Clients", "folder"), kvitui.NewSidebarItem(ui, "Meetings", "folder"))
	work.Expanded = true
	old := kvitui.NewSidebarItem(ui, "Archive", "folder")
	old.Count = 12
	old.Add(kvitui.NewSidebarItem(ui, "2024", "folder"))
	places := kvitui.NewSidebar(ui, all, kvitui.NewSidebarHeading(ui, "Folders"), work, old)
	content := kvitui.Row(ui, kvitui.SizeColumnGap,
		kvitui.Sized(ui, kvitui.Px(216), kvitui.Px(262), accounts), kvitui.Width(ui, kvitui.Px(232), places))
	return newLookStage(ui, kvitui.Px(470), kvitui.Px(262), content, func(_ *kvitui.Window, screen *unison.HeadlessScreen) {
		screen.Do(accounts.RequestFocus)
		for range 2 {
			screen.KeyPress(unison.KeyDown, 0)
		}
		screen.Sync()
		screen.MouseMove(screen.PanelCenter(old), 0)
	}), func() {}
}

// lookBars is the strips of a window: a header with its tabs, one of them
// holding the keyboard, and symbol buttons, a toolbar with a command that is
// on and the pointer on another, a breadcrumb and a status bar.
func lookBars(ui *kvitui.UI) (unison.Paneler, func()) {
	run := func() {}
	overview, payments, rules := kvitui.NewTab(ui, "Overview"), kvitui.NewTab(ui, "Payments"), kvitui.NewTab(ui, "Rules")
	overview.Selected, payments.Count = true, 26
	header := kvitui.NewHeader(ui, "Ledger", kvitui.Row(ui, kvitui.SizeSpaceTight, overview, payments, rules),
		kvitui.NewIconButton(ui, "bell", "Notices"), kvitui.NewIconButton(ui, "settings", "Settings"))
	imports := &kvitui.Command{Name: "Import", Symbol: "arrow-down", Asks: true, Run: run}
	filter := &kvitui.Command{Name: "Filter", Symbol: "filter", Run: run, Checked: func() bool { return true }}
	locked := &kvitui.Command{Name: "Reconcile", Symbol: "check", Run: run, Enabled: func() bool { return false }}
	tools := kvitui.NewToolbar(ui, "Statement").Add(kvitui.ToolLeading, imports, filter, locked).
		Add(kvitui.ToolTrailing, &kvitui.Command{Std: kvitui.StdFind, Run: run}, &kvitui.Command{Std: kvitui.StdHelp, Run: run})
	trail := kvitui.NewBreadcrumb(ui, kvitui.Crumb{Label: "Accounts", ID: "accounts"},
		kvitui.Crumb{Label: "Everyday", ID: "everyday"}, kvitui.Crumb{Label: "Checking", ID: "checking"})
	status := kvitui.NewStatusBar(ui)
	status.Activity, status.Facts = "Importing the May statement…", []string{"26 payments", "GBP"}
	status.Groups = []kvitui.StatusGroup{{Facts: []kvitui.StatusFact{{Text: "2 to match", Symbol: "warning"}}}}
	content := kvitui.Column(ui, kvitui.SizeSpaceLoose, kvitui.FullWidth(header), kvitui.FullWidth(tools),
		kvitui.FullWidth(trail), kvitui.FullWidth(status))
	return newLookStage(ui, kvitui.Px(470), kvitui.Px(196), content, func(_ *kvitui.Window, screen *unison.HeadlessScreen) {
		screen.Do(overview.Focus)
		screen.Sync()
		var at geom.Point
		screen.Do(func() {
			r := tools.RectToRoot(tools.ContentRect(false))
			at = geom.NewPoint(r.X+float32(ui.Interface.SpaceLoose()), r.CenterY())
		})
		screen.MouseMove(at, 0)
	}), func() {}
}

// lookScrolling is two scrolling columns, the pointer on the scroll bar of the
// second, the panes of a settings window, and symbol buttons: quiet,
// ordinary, on, and one that cannot be pressed.
func lookScrolling(ui *kvitui.UI) (unison.Paneler, func()) {
	column := func() *kvitui.Region {
		var rows []unison.Paneler
		for _, payee := range []string{"Acme", "Corner shop", "Globex", "Harlow", "Initech", "Lakeside", "Station kiosk"} {
			rows = append(rows, kvitui.FullWidth(kvitui.NewSlimRow(ui, payee)))
		}
		return kvitui.NewRegion(ui, kvitui.Column(ui, kvitui.Px(0), rows...))
	}
	resting, reached := column(), column()
	panes := kvitui.NewSettingsPanes(ui, kvitui.SettingsPane{Name: "General", Symbol: "settings"},
		kvitui.SettingsPane{Name: "Accounts", Symbol: "bank"}, kvitui.SettingsPane{Name: "Privacy", Symbol: "lock"})
	quiet, ordinary := kvitui.NewIconButton(ui, "pencil", "Edit"), kvitui.NewIconButton(ui, "search", "Find")
	ordinary.Form = kvitui.Ordinary
	on, off := kvitui.NewIconButton(ui, "star", "Starred"), kvitui.NewIconButton(ui, "trash", "Delete")
	on.Checkable, on.Checked = true, true
	off.SetEnabled(false)
	content := kvitui.Column(ui, kvitui.SizeSpaceLoose,
		kvitui.Row(ui, kvitui.SizeColumnGap, kvitui.Sized(ui, kvitui.Px(228), kvitui.Px(130), resting),
			kvitui.Sized(ui, kvitui.Px(228), kvitui.Px(130), reached)),
		kvitui.FullWidth(panes), kvitui.Row(ui, kvitui.SizeSpace, quiet, ordinary, on, off))
	return newLookStage(ui, kvitui.Px(470), kvitui.Px(266), content, func(_ *kvitui.Window, screen *unison.HeadlessScreen) {
		var at geom.Point
		screen.Do(func() {
			r := reached.RectToRoot(reached.ContentRect(false))
			at = geom.NewPoint(r.Right()-float32(ui.Interface.SpaceNear()), r.CenterY()-float32(ui.Interface.ViewMargin()))
		})
		screen.MouseMove(at, 0)
	}), func() {}
}

// lookMessages is three cards, one that can be pressed and one that is chosen,
// a notice that can be dismissed and one that cannot, and two toasts, one with
// an action.
func lookMessages(ui *kvitui.UI) (unison.Paneler, func()) {
	card := func(name, amount string) *kvitui.Card {
		title := kvitui.NewLabel(ui, name)
		title.Ink = kvitui.InkTextMuted
		return kvitui.NewCard(ui, title, kvitui.NewFigure(ui, amount, "GBP"))
	}
	checking, savings, joint := card("Checking", "1,284.50"), card("Savings", "8,120.00"), card("Joint", "-312.75")
	savings.Interactive, joint.Selected = true, true
	expires := kvitui.NewNotice(ui, "The bank link ends in three days")
	expires.Tone, expires.Detail = kvitui.ToneWarning, "Renew it to keep importing statements."
	expires.Action, expires.Dismissible = "Renew", true
	failed := kvitui.NewNotice(ui, "The May statement could not be read")
	failed.Tone = kvitui.ToneDanger
	imported, archived := kvitui.NewToast(ui, "Statement imported"), kvitui.NewToast(ui, "40 transactions archived")
	imported.Tone, archived.Tone, archived.Action = kvitui.ToneSuccess, kvitui.ToneInfo, "Undo"
	first, second := unison.NewPanel(), unison.NewPanel()
	content := kvitui.Column(ui, kvitui.SizeSpaceLoose,
		kvitui.Row(ui, kvitui.SizeSpaceLoose, checking, savings, joint),
		kvitui.FullWidth(expires), kvitui.FullWidth(failed),
		kvitui.Height(ui, kvitui.Px(112), kvitui.Column(ui, kvitui.SizeSpaceLoose, kvitui.Height(ui, kvitui.Px(48), first), second)))
	return newLookStage(ui, kvitui.Px(470), kvitui.Px(342), content, func(w *kvitui.Window, screen *unison.HeadlessScreen) {
		screen.Do(func() {
			w.Show(&kvitui.Popup{Panel: imported, Place: kvitui.PlaceOver(first), Anchor: first, Passive: true})
			w.Show(&kvitui.Popup{Panel: archived, Place: kvitui.PlaceOver(second), Anchor: second, Passive: true})
		})
	}), func() {}
}

// lookQuestion is a dialog open over a list, which is shaded.
func lookQuestion(ui *kvitui.UI) (unison.Paneler, func()) {
	var rows []unison.Paneler
	for _, name := range []string{"Checking", "Savings", "Credit card", "Cash", "Joint", "Holiday", "Deposit"} {
		rows = append(rows, kvitui.FullWidth(kvitui.NewSlimRow(ui, name)))
	}
	save := kvitui.NewDialog(ui, "Save changes to the May budget?", kvitui.NewCheck(ui, "Also update the June budget"))
	save.Detail = "Your changes are lost if you don't save them."
	save.ConfirmText, save.OtherText = "Save", "Don't save"
	return newLookStage(ui, kvitui.Px(470), kvitui.Px(260), kvitui.Column(ui, kvitui.Px(0), rows...), func(w *kvitui.Window, screen *unison.HeadlessScreen) {
		screen.Do(func() {
			save.MoveTo(kvitui.Px(40), kvitui.Px(24))
			save.Open(w)
		})
	}), func() {}
}

// lookMarks is what Kvit draws of its own in the accent: chips, two badges, a
// signal, pips and two links; a chip that is chosen; a bar, a gauge and a
// distribution, a series as bars and as a line; and a field whose text is
// selected.
func lookMarks(ui *kvitui.UI) (unison.Paneler, func()) {
	chip := func(word string, tone kvitui.Tone, strong bool) unison.Paneler {
		c := kvitui.NewChip(ui, word)
		c.Tone, c.Strong = tone, strong
		return c
	}
	week, month, year := kvitui.NewChipButton(ui, "Week"), kvitui.NewChipButton(ui, "Month"), kvitui.NewChipButton(ui, "Year")
	week.Selectable, month.Selectable, year.Selectable, month.Selected = true, true, true, true
	open := kvitui.NewChipButton(ui, "3 changes")
	open.Current = true
	later := kvitui.NewBadge(ui, 42)
	later.Tone = kvitui.BadgeNeutral
	waiting := kvitui.NewSignal(ui, "2 need you")
	waiting.Count = 2
	calendar := kvitui.NewLink(ui, "Open calendar")
	calendar.Symbol = "calendar"
	spent := kvitui.NewBar(ui, 62, 100)
	groceries := kvitui.NewGauge(ui, 240, 600)
	groceries.Pace = 0.6
	settle := kvitui.NewDistribution(ui)
	settle.ScaleMaximum, settle.Minimum, settle.LowerQuartile, settle.Median, settle.UpperQuartile, settle.Maximum = 30, 1, 6, 10, 15, 26
	balance := []float64{400, 620, 580, 900, 1100, 1400, 1250, 1700}
	line := kvitui.NewTrend(ui, balance...)
	line.MaximumY = 2000
	payee := kvitui.NewField(ui)
	payee.Label = "Payee"
	payee.SetText("Harlow Market")
	content := kvitui.Width(ui, kvitui.Px(380), kvitui.Column(ui, kvitui.SizeSpaceLoose,
		kvitui.Row(ui, kvitui.SizeSpaceNear, chip("accent", kvitui.ToneAccent, false), chip("new", kvitui.ToneAccent, true),
			chip("info", kvitui.ToneInfo, false), chip("settled", kvitui.ToneSuccess, false), chip("draft", kvitui.ToneNeutral, false),
			kvitui.NewBadge(ui, 3), later, waiting, kvitui.NewPip(ui, 3, 5)),
		kvitui.Row(ui, kvitui.SizeSpaceNear, week, month, year, open),
		kvitui.Row(ui, kvitui.SizeSpaceLoose, kvitui.NewLink(ui, "Privacy policy"), calendar),
		kvitui.FullWidth(spent), kvitui.FullWidth(groceries), kvitui.FullWidth(settle),
		kvitui.Row(ui, kvitui.SizeColumnGap, kvitui.Width(ui, kvitui.Px(130), kvitui.NewSpark(ui, balance...)),
			kvitui.Sized(ui, kvitui.Px(230), kvitui.Px(80), line)),
		kvitui.Width(ui, kvitui.Px(220), payee)))
	// In a Kvit window, since a trend's axis values are drawn past its box.
	return newLookStage(ui, kvitui.Px(470), kvitui.Px(300), content, func(*kvitui.Window, *unison.HeadlessScreen) {}), func() {
		payee.Focus()
		payee.Edit().SelectAll()
	}
}

// lookChoices is the controls that choose among options or open a menu: a
// select and a disabled one, a segmented control, a menu button, a split
// button, a primary split button and a choice button.
func lookChoices(ui *kvitui.UI) (unison.Paneler, func()) {
	currency := kvitui.NewSelect(ui, "Currency",
		kvitui.Option{Value: "gbp", Label: "Pound sterling"}, kvitui.Option{Value: "eur", Label: "Euro"})
	locked := kvitui.NewSelect(ui, "Account", kvitui.Option{Value: "main", Label: "Main account"})
	locked.SetEnabled(false)
	period := kvitui.NewSegmented(ui, "Period",
		kvitui.Option{Value: "week", Label: "Week"}, kvitui.Option{Value: "month", Label: "Month"},
		kvitui.Option{Value: "year", Label: "Year"})
	period.Current = "month"
	run := func() {}
	sort := kvitui.NewMenuButton(ui, "Sort",
		kvitui.MenuItem{Text: "By date", OnSelect: run}, kvitui.MenuItem{Text: "By payee", OnSelect: run},
		kvitui.MenuItem{Text: "By amount", OnSelect: run})
	export := kvitui.NewSplitButton(ui, &kvitui.Command{Name: "Export as CSV", Run: run},
		&kvitui.Command{Name: "Export as PDF", Run: run})
	imports := kvitui.NewSplitButton(ui, &kvitui.Command{Name: "Import", Run: run},
		&kvitui.Command{Name: "Import from file", Run: run})
	imports.Form = kvitui.ButtonPrimary
	measure := kvitui.NewChoiceButton(ui, "Measure", "How many",
		kvitui.Option{Value: "all", Label: "All"}, kvitui.Option{Value: "10", Label: "10"})
	return kvitui.Column(ui, kvitui.SizeSpaceLoose,
		kvitui.Width(ui, kvitui.Px(220), currency), kvitui.Width(ui, kvitui.Px(220), locked), kvitui.Left(period),
		kvitui.Row(ui, kvitui.SizeSpace, sort, export),
		kvitui.Row(ui, kvitui.SizeSpace, imports, measure)), currency.Focus
}

// lookType is the seven type roles, each naming the system's text style it
// is drawn in.
func lookType(ui *kvitui.UI) (unison.Paneler, func()) {
	role := func(r kvitui.TypeRole, words string) *kvitui.Label {
		l := kvitui.NewLabel(ui, words)
		l.Role = r
		return l
	}
	return kvitui.Column(ui, kvitui.SizeSpaceSnug,
		role(kvitui.RoleDisplay, "Display: a page title"),
		role(kvitui.RoleHeadline, "Headline: a pane title"),
		role(kvitui.RoleTitle, "Title: a section heading"),
		role(kvitui.RoleStrong, "Strong: a name"),
		role(kvitui.RoleBody, "Body: row text and prose"),
		role(kvitui.RoleSmall, "Small: chip labels and sub-lines"),
		role(kvitui.RoleCaption, "Caption: kind tags and counts")), func() {}
}

func lookButtons(ui *kvitui.UI) (unison.Paneler, func()) {
	save := kvitui.NewButton(ui, "Save")
	save.Form = kvitui.ButtonPrimary
	cancel := kvitui.NewButton(ui, "Cancel")
	schedule := kvitui.NewButton(ui, "Schedule")
	schedule.Symbol = "calendar"
	remove := kvitui.NewButton(ui, "Delete")
	remove.Form, remove.Danger = kvitui.ButtonPrimary, true
	archive := kvitui.NewButton(ui, "Archive")
	archive.SetEnabled(false)
	region := kvitui.NewButton(ui, "Select region")
	region.Checkable, region.Checked = true, true
	return kvitui.Column(ui, kvitui.SizeSpaceLoose,
		kvitui.Row(ui, kvitui.SizeSpace, save, cancel, schedule),
		kvitui.Row(ui, kvitui.SizeSpace, remove, archive, region)), cancel.Focus
}

func lookFields(ui *kvitui.UI) (unison.Paneler, func()) {
	payee := kvitui.NewField(ui)
	payee.Label, payee.Placeholder = "Payee", "Who was paid"
	reference := kvitui.NewField(ui)
	reference.Label = "Reference"
	reference.SetText("TX-00173404")
	amount := kvitui.NewField(ui)
	amount.Label, amount.Error = "Amount", "Not a number"
	amount.SetText("twelve")
	locked := kvitui.NewField(ui)
	locked.Label = "Locked"
	locked.SetText("read only")
	locked.SetEnabled(false)
	return kvitui.Width(ui, kvitui.Px(220), kvitui.Column(ui, kvitui.SizeSpaceLoose, payee, reference, amount, locked)), reference.Focus
}

// lookFieldFamily is the fields built on the text field: two search fields,
// one filtering, a number, an amount of money and a text area.
func lookFieldFamily(ui *kvitui.UI) (unison.Paneler, func()) {
	payees := kvitui.NewSearchField(ui)
	payees.Label = "Filter payees"
	accounts := kvitui.NewSearchField(ui)
	accounts.Label = "Filter accounts"
	accounts.SetText("savings")
	copies := kvitui.NewNumberField(ui)
	copies.Label = "Copies"
	copies.SetText("12")
	amount := kvitui.NewMoneyField(ui, "GBP", 2)
	amount.Label = "Amount"
	amount.SetText("1250.00")
	note := kvitui.NewTextArea(ui)
	note.Label = "Note"
	note.SetText("Paid in two parts: the deposit in March,\nthe rest on delivery.")
	return kvitui.Width(ui, kvitui.Px(220), kvitui.Column(ui, kvitui.SizeSpaceLoose,
		payees, accounts, copies, amount, kvitui.Height(ui, kvitui.Px(72), note))), accounts.Focus
}

func lookSwitches(ui *kvitui.UI) (unison.Paneler, func()) {
	follow := kvitui.NewSwitch(ui, "Follow the system theme")
	follow.Checked = true
	motion := kvitui.NewSwitch(ui, "Reduce motion")
	cellular := kvitui.NewSwitch(ui, "Sync over cellular")
	cellular.SetEnabled(false)
	on := kvitui.NewSwitch(ui, "Sync over cellular")
	on.Checked = true
	on.SetEnabled(false)
	// An option of small scope, which the macOS form draws as a check box.
	menuBar := kvitui.NewSwitch(ui, "Show in the menu bar")
	menuBar.SmallScope, menuBar.Checked = true, true
	return kvitui.Column(ui, kvitui.SizeSpaceNear,
		kvitui.Left(follow), kvitui.Left(motion), kvitui.Left(cellular), kvitui.Left(on), kvitui.Left(menuBar)), follow.Focus
}

func lookChecks(ui *kvitui.UI) (unison.Paneler, func()) {
	archived := kvitui.NewCheck(ui, "Include archived")
	drafts := kvitui.NewCheck(ui, "Include drafts")
	drafts.Checked = true
	some := kvitui.NewCheck(ui, "Some of these")
	some.Partial = true
	unavailable := kvitui.NewCheck(ui, "Not available")
	unavailable.SetEnabled(false)
	locked := kvitui.NewCheck(ui, "Always included")
	locked.Checked = true
	locked.SetEnabled(false)
	return kvitui.Column(ui, kvitui.SizeSpaceNear, kvitui.Left(archived), kvitui.Left(drafts), kvitui.Left(some),
		kvitui.Left(unavailable), kvitui.Left(locked)), drafts.Focus
}

func lookRadios(ui *kvitui.UI) (unison.Paneler, func()) {
	appearance := kvitui.NewRadioGroup(ui, "Appearance",
		kvitui.RadioOption{Value: "system", Label: "Follow the system", Detail: "Light or dark as the desktop is."},
		kvitui.RadioOption{Value: "light", Label: "Always light"},
		kvitui.RadioOption{Value: "dark", Label: "Always dark"},
		kvitui.RadioOption{Value: "sepia", Label: "Sepia, not offered here"})
	appearance.Current = "system"
	options := appearance.AsPanel().Children()
	options[3].SetEnabled(false)
	// The chosen option is the group's stop in the tab order.
	focus := func() { options[0].Self.(interface{ Focus() }).Focus() }
	return kvitui.Width(ui, kvitui.Px(260), appearance), focus
}

// lookAmounts is the controls that set or show an amount: two sliders, one
// disabled, two steppers, one at the top of its range, progress bars at work,
// of unknown length, paused and held up by a problem, and a progress ring
// beside its words and a larger one.
func lookAmounts(ui *kvitui.UI) (unison.Paneler, func()) {
	opacity := kvitui.NewSlider(ui, "Opacity", 60)
	opacity.To, opacity.Unit = 100, "%"
	locked := kvitui.NewSlider(ui, "Contrast", 30)
	locked.To, locked.Unit = 100, "%"
	locked.SetEnabled(false)
	share := kvitui.NewStepper(ui, "Share", 1, 90)
	share.Value, share.Unit = 30, "%"
	copies := kvitui.NewStepper(ui, "Copies", 1, 5)
	copies.Value = 5
	importing := kvitui.NewProgress(ui, "Importing statement", 0.47)
	importing.Remaining = 3 * time.Minute
	matching := kvitui.NewProgress(ui, "Matching transfers", 0)
	matching.Determinate = false
	paused := kvitui.NewProgress(ui, "Exporting report", 0.3)
	paused.Paused = true
	blocked := kvitui.NewProgress(ui, "Syncing accounts", 0.62)
	blocked.Problem = "Can't reach the bank"
	words := "Reading the May statement…"
	large := kvitui.NewProgressRing(ui, "Fetching the accounts")
	large.Diameter = kvitui.Px(32)
	return kvitui.Width(ui, kvitui.Px(270), kvitui.Column(ui, kvitui.SizeSpaceLoose,
		kvitui.Width(ui, kvitui.Px(200), opacity), kvitui.Width(ui, kvitui.Px(200), locked),
		kvitui.Row(ui, kvitui.SizeSpaceLoose, share, copies),
		kvitui.FullWidth(importing), kvitui.FullWidth(matching), kvitui.FullWidth(paused), kvitui.FullWidth(blocked),
		kvitui.Row(ui, kvitui.SizeSpaceSnug, kvitui.NewProgressRing(ui, words), kvitui.NewLabel(ui, words)),
		kvitui.Left(large))), opacity.Focus
}

// lookPictureName names the comparison picture of a theme.
func lookPictureName(theme string) string { return fmt.Sprintf("looks-%s.png", theme) }

// writeLooks draws the comparison pictures headlessly, two per theme at the
// default interface size, into dir: the rows of components, and the sample
// app's window. The system looks are in the system's
// default blue, so the pictures are the same on every machine, unless
// desktopAccent asks for the accent colour the desktop is set to. It
// returns the files written.
func writeLooks(dir string, desktopAccent bool) ([]string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	ui, err := kvitui.New(kvitui.Options{IgnoreDesktop: true})
	if err != nil {
		return nil, err
	}
	if desktopAccent {
		ui.Appearance.SetAccent(platform.NewAppearance().Accent())
	}
	ui.Theme.SetReducedMotion(true)
	// Each part's window is closed once it is captured, and the next one
	// opened after it, so closing the last window open must not end the run.
	screen, err := unison.StartHeadless(unison.HeadlessConfig{Width: windowWidth, Height: windowHeight},
		unison.QuitAfterLastWindowClosedCallback(func() bool { return false }))
	if err != nil {
		return nil, err
	}
	defer screen.Stop()
	screen.Sync()
	var written []string
	for _, theme := range tokens.BuiltInThemes() {
		img, err := lookPicture(screen, ui, theme, lookRows)
		if err != nil {
			return written, err
		}
		name := lookPictureName(theme)
		if err := savePNG(filepath.Join(dir, name), img); err != nil {
			return written, err
		}
		written = append(written, name)
		if img, err = samplesInLooks(screen, ui, theme); err != nil {
			return written, err
		}
		name = sampleLooksName(theme)
		if err := savePNG(filepath.Join(dir, name), img); err != nil {
			return written, err
		}
		written = append(written, name)
	}
	for _, e := range screen.Errors() {
		return written, e
	}
	return written, nil
}

// sampleLooksName is the file of the picture of the sample app's window in each
// look in a theme.
func sampleLooksName(theme string) string { return fmt.Sprintf("sample-%s.png", theme) }

// samplesInLooks draws the sample app's window in each look, side by side, in
// a theme: the parts of a whole window together, where the other pictures show
// them one by one.
func samplesInLooks(screen *unison.HeadlessScreen, ui *kvitui.UI, theme string) (image.Image, error) {
	var row []image.Image
	var grounds []unison.Color
	for _, col := range lookColumns {
		img, err := samplePicture(screen, ui, theme, col)
		if err != nil {
			return nil, err
		}
		row = append(row, img)
		screen.Do(func() { grounds = append(grounds, kvitui.Color(ui.Theme.Tokens().WindowBackground)) })
	}
	return joinCells([][]image.Image{row}, grounds), nil
}

// lookPicture draws rows in each look, side by side, in a theme.
func lookPicture(screen *unison.HeadlessScreen, ui *kvitui.UI, theme string, rows []func(ui *kvitui.UI) (unison.Paneler, func())) (image.Image, error) {
	cells := make([][]image.Image, len(rows))
	var grounds []unison.Color
	for _, col := range lookColumns {
		for i, row := range rows {
			img, err := lookCell(screen, ui, theme, col, i == 0, row)
			if err != nil {
				return nil, err
			}
			cells[i] = append(cells[i], img)
		}
		screen.Do(func() { grounds = append(grounds, kvitui.Color(ui.Theme.Tokens().WindowBackground)) })
	}
	return joinCells(cells, grounds), nil
}

// lookCell draws one row of a comparison picture in a column's look, in a
// window of its own sized to it, with the row's control holding the
// keyboard focus, and captures it. The first row has the column's title
// above it. A lookStage is drawn in a Kvit window, which is no smaller than
// an app's smallest, and the part of the window it fills is captured.
func lookCell(screen *unison.HeadlessScreen, ui *kvitui.UI, theme string, col lookColumn, titled bool,
	row func(ui *kvitui.UI) (unison.Paneler, func())) (image.Image, error) {
	var w *unison.Window
	var kw *kvitui.Window
	var stage *lookStage
	var focus func()
	var size geom.Size
	var err error
	screen.Do(func() {
		ui.Theme.SetThemeID(theme)
		ui.SetForm(col.form)
		ui.SetLook(col.look)
		var shown unison.Paneler
		shown, focus = row(ui)
		var content *unison.Panel
		if s, ok := shown.(*lookStage); ok {
			if kw, err = kvitui.NewWindow(ui, col.title); err != nil {
				return
			}
			stage, w, content = s, kw.Window, unison.NewPanel()
			kw.SetBody(content)
		} else {
			if w, err = unison.NewWindow(col.title); err != nil {
				return
			}
			content = w.Content()
		}
		content.SetLayout(&unison.FlexLayout{Columns: 1, VSpacing: float32(ui.Interface.SpaceLoose())})
		content.SetBorder(kvitui.Padding(ui, kvitui.SizeViewMargin))
		if titled {
			title := kvitui.NewLabel(ui, col.title)
			title.Role = kvitui.RoleStrong
			content.AddChild(title)
		}
		content.AddChild(shown)
		_, pref, _ := content.Sizes(geom.Size{})
		// Whole pixels, as a window on a screen has.
		size = geom.NewSize(float32(math.Ceil(float64(pref.Width))), float32(math.Ceil(float64(pref.Height))))
		w.SetContentRect(geom.NewRect(0, 0, size.Width, size.Height))
		w.ToFront()
		w.MarkForRedraw()
	})
	if err != nil {
		return nil, err
	}
	screen.Sync()
	// The window gives its first control the focus when it opens, which
	// shows no ring, and asking a control that already has the focus for it
	// changes nothing; so the focus is taken away first, and the row's
	// control asks for it.
	screen.Do(func() {
		w.SetFocus(nil)
		focus()
	})
	screen.Sync()
	if stage != nil {
		stage.open(kw, screen)
		screen.Sync()
	}
	img := screen.CaptureWindow(w)
	screen.Do(w.Dispose)
	if stage == nil {
		return img, nil
	}
	size = size.Mul(screen.Scale())
	return img.SubImage(image.Rect(0, 0, int(size.Width), int(size.Height))), nil
}

// joinCells puts the cells together, rows down and columns across, each
// column as wide as its widest cell and each row as tall as its tallest, and
// each column on its own ground.
func joinCells(cells [][]image.Image, grounds []unison.Color) image.Image {
	var widths, heights []int
	for i, row := range cells {
		heights = append(heights, 0)
		for j, c := range row {
			if j >= len(widths) {
				widths = append(widths, 0)
			}
			widths[j] = max(widths[j], c.Bounds().Dx())
			heights[i] = max(heights[i], c.Bounds().Dy())
		}
	}
	total := func(v []int) int {
		n := 0
		for _, x := range v {
			n += x
		}
		return n
	}
	out := image.NewNRGBA(image.Rect(0, 0, total(widths), total(heights)))
	left, top := 0, 0
	for j, width := range widths {
		draw.Draw(out, image.Rect(left, 0, left+width, out.Rect.Dy()), image.NewUniform(grounds[j]), image.Point{}, draw.Src)
		left += width
	}
	for i, row := range cells {
		left := 0
		for j, c := range row {
			at := image.Pt(left, top)
			draw.Draw(out, c.Bounds().Sub(c.Bounds().Min).Add(at), c, c.Bounds().Min, draw.Src)
			left += widths[j]
		}
		top += heights[i]
	}
	return out
}
