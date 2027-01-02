package main

// The sample app window: one screen of an imagined accounts app, with made-up
// figures, built from nothing but the library's components. It is the picture
// at the top of the README, and --sample opens it as a window.

import (
	"time"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/richardwilkes/unison"
)

// The sample window's size in design pixels: wide enough for the sidebar in
// full, and small enough to be read when GitHub draws its picture narrower.
const (
	sampleWidth  = 1180
	sampleHeight = 844
)

// newSampleWindow opens the sample app's window. Its commands do nothing, but
// for Settings.
func newSampleWindow(ui *kvitui.UI) (*kvitui.Window, error) {
	ui.AppName = "Ledger"
	w, err := kvitui.NewWindow(ui, "Ledger")
	if err != nil {
		return nil, err
	}
	run := func() {}
	find := &kvitui.Command{Std: kvitui.StdFind, Run: run}
	view := kvitui.NewSettingsView(ui, &kvitui.About{Version: "2.4.1"}, settingsPanes(ui)...)
	view.Back = "Back to accounts"
	settings := view.Command(w)
	help := &kvitui.Command{Std: kvitui.StdHelp, Run: run}
	add := &kvitui.Command{Name: "Add transaction", Symbol: "plus", Run: run,
		Shortcut: kvitui.Keys(unison.KeyT, kvitui.ModPrimary)}
	imports := &kvitui.Command{Name: "Import", Symbol: "arrow-down", Asks: true, Run: run}
	reconcile := &kvitui.Command{Name: "Reconcile", Symbol: "check", Run: run}
	w.SetMenuBar(kvitui.NewMenuBar(ui).
		Add(&kvitui.Command{Std: kvitui.StdUndo, Run: run}, find, settings, help, &kvitui.Command{Std: kvitui.StdQuit, Run: unison.AttemptQuit}).
		AddMenu("&Account", kvitui.MenuItem{Command: add}, kvitui.MenuItem{Command: imports}, kvitui.MenuItem{Command: reconcile}))

	tab := func(words string, selected bool) *kvitui.Tab {
		t := kvitui.NewTab(ui, words)
		t.Selected = selected
		return t
	}
	w.SetHeader(kvitui.NewHeader(ui, "Ledger",
		kvitui.Row(ui, kvitui.SizeSpace, tab("Accounts", true), tab("Budgets", false), tab("Reports", false)),
		kvitui.NewCommandIconButton(ui, find), kvitui.NewIconButton(ui, "print", "Print")))
	w.SetSidebar(sampleSidebar(ui, help, settings))

	search := kvitui.NewSearchField(ui)
	search.Placeholder = "Search transactions"
	primary := kvitui.NewCommandButton(ui, add)
	primary.Form = kvitui.ButtonPrimary
	head := kvitui.NewViewHead(ui, "Everyday", kvitui.Width(ui, kvitui.Px(190), search),
		kvitui.NewCommandButton(ui, imports), primary)
	head.Count, head.Counted = 1284, "transaction"
	head.Padding = kvitui.Px(0) // the region already has the view margin

	table := kvitui.NewTable(ui, sampleLedger{})
	table.Label, table.RowsOpen = "Transactions", true
	table.SortColumn, table.SortAscending = 0, false
	share := func(parts ...unison.Paneler) unison.Paneler {
		for _, p := range parts {
			kvitui.GrowShare(p, 1)
		}
		return kvitui.FullWidth(kvitui.Line(ui, kvitui.SizeColumnGap, parts...))
	}
	w.SetBody(kvitui.NewRegion(ui, kvitui.Column(ui, kvitui.SizeColumnGap,
		kvitui.FullWidth(head),
		share(sampleTiles(ui)...),
		share(sampleCashFlow(ui), sampleBudgets(ui)),
		kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(312), table)))))

	status := kvitui.NewStatusBar(ui)
	status.Activity = "Matching 4 of 26 statements"
	status.Facts = []string{"15 to review", "last synced 14:02"}
	w.SetStatusBar(status)
	return w, nil
}

func sampleSidebar(ui *kvitui.UI, help, settings *kvitui.Command) *kvitui.Sidebar {
	place := func(label, symbol string, count int) *kvitui.SidebarItem {
		it := kvitui.NewSidebarItem(ui, label, symbol)
		if count > 0 {
			it.Count, it.Counted = count, "transaction to review"
			it.CountedPlural = "transactions to review"
		}
		return it
	}
	everyday := place("Everyday", "wallet", 12)
	everyday.Selected = true
	trips := place("Trips", "folder", 0)
	trips.Add(place("Lisbon", "folder", 0), place("Oslo", "folder", 0))
	trips.Expanded = true
	side := kvitui.NewSidebar(ui,
		kvitui.NewSidebarHeading(ui, "Accounts"),
		everyday, place("Savings", "bank", 0), place("Credit card", "receipt", 3), place("Cash", "coins", 0),
		kvitui.NewSidebarHeading(ui, "Projects"),
		trips, place("House", "folder", 0),
		kvitui.NewSidebarHeading(ui, "Tags"),
		place("shared", "tag", 0), place("tax-deductible", "tag", 0))
	side.AddFooter(kvitui.NewSidebarCommand(ui, help), kvitui.NewSidebarCommand(ui, settings))
	return side
}

func sampleTiles(ui *kvitui.UI) []unison.Paneler {
	tile := func(label, value, unit string, change float64, good kvitui.Direction, history ...float64) unison.Paneler {
		t := kvitui.NewStatTile(ui, label, value, unit)
		t.HasChange, t.Change, t.Good, t.History = true, change, good, history
		return t
	}
	return []unison.Paneler{
		tile("Balance", "4,182.30", "USD", 240.10, kvitui.Up, 3200, 3400, 3390, 3800, 3650, 4000, 3942, 4182),
		tile("Spent this month", "1,812.40", "USD", -96.20, kvitui.Down, 2100, 1950, 2240, 1870, 1990, 2060, 1908, 1812),
		tile("Saved this year", "7,460.00", "USD", 620, kvitui.Up, 600, 1300, 2100, 3000, 4100, 5200, 6840, 7460),
	}
}

// sampleCard is a card under a heading.
func sampleCard(ui *kvitui.UI, title string, content unison.Paneler) unison.Paneler {
	words := kvitui.NewLabel(ui, title)
	words.Role = kvitui.RoleStrong
	// Both cards in the row are the same height, whatever each holds.
	return kvitui.Height(ui, kvitui.Px(186), kvitui.NewCard(ui,
		kvitui.FullWidth(kvitui.Column(ui, kvitui.SizeSpaceLoose, words, kvitui.FullWidth(content)))))
}

func sampleCashFlow(ui *kvitui.UI) unison.Paneler {
	flow := kvitui.NewNetFlow(ui,
		[]float64{3200, 3200, 3450, 3200, 3200, 3900, 3200, 3200, 3350, 3200, 3200, 4100},
		[]float64{2100, 2600, 1950, 2240, 3400, 1870, 2900, 1990, 2060, 2380, 1908, 1812},
		"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec")
	flow.RisingLabel, flow.FallingLabel, flow.NetLabel = "Money in", "Money out", "Kept"
	flow.RisingInk, flow.FallingInk = kvitui.InkAccent, ui.InkBesideAccent()
	flow.Label, flow.PlotHeight = "Cash flow by month", kvitui.Px(96)
	return sampleCard(ui, "Cash flow", flow)
}

func sampleBudgets(ui *kvitui.UI) unison.Paneler {
	budget := func(label, spent, of string, value, allowance float64) unison.Paneler {
		name := kvitui.NewLabel(ui, label)
		amount := kvitui.NewLabel(ui, spent+" of "+of+" USD")
		amount.Ink, amount.Tabular = kvitui.InkTextMuted, true
		g := kvitui.NewGauge(ui, value, allowance)
		g.Pace, g.Label, g.Unit = 0.6, label, "USD"
		return kvitui.FullWidth(kvitui.Column(ui, kvitui.SizeSpaceNear,
			kvitui.FullWidth(kvitui.Line(ui, kvitui.SizeSpace, kvitui.Grow(name), amount)), kvitui.FullWidth(g)))
	}
	return sampleCard(ui, "Budgets", kvitui.Column(ui, kvitui.SizeSpaceLoose,
		budget("Groceries", "310", "600", 310, 600),
		budget("Eating out", "214", "250", 214, 250),
		budget("Transport", "132", "120", 132, 120)))
}

// sampleLedger is the transactions in the sample's table.
type sampleLedger struct{}

var sampleRows = []struct {
	day                              int
	payee, category, amount, balance string
	pending                          bool
}{
	{16, "Northside Market", "Groceries", "-64.18", "4,182.30", true},
	{15, "Harbor Coffee", "Eating out", "-11.40", "4,246.48", true},
	{15, "Acme Payroll", "Income", "3,200.00", "4,257.88", false},
	{14, "City Transit", "Transport", "-32.00", "1,057.88", false},
	{12, "Maple Street Rentals", "Rent", "-1,150.00", "1,089.88", false},
	{11, "Bright Energy", "Utilities", "-84.75", "2,239.88", false},
	{10, "Corner Bakery", "Eating out", "-9.20", "2,324.63", false},
	{9, "Northside Market", "Groceries", "-71.02", "2,333.83", false},
	{8, "Lakeside Books", "Leisure", "-23.50", "2,404.85", false},
}

func (sampleLedger) Rows() int { return len(sampleRows) }

func (sampleLedger) Columns() []kvitui.TableColumn {
	return []kvitui.TableColumn{
		{Title: "Date", Width: 104, Kind: kvitui.CellDate},
		{Title: "Payee", Width: 254},
		{Title: "Category", Width: 130},
		{Title: "Amount", Width: 130, Kind: kvitui.CellMoney},
		{Title: "Balance", Width: 130, Kind: kvitui.CellFigure},
		{Title: "Status", Width: 110, Kind: kvitui.CellChip},
	}
}

func (sampleLedger) Cell(row, column int) kvitui.CellValue {
	r := sampleRows[row]
	switch column {
	case 0:
		return kvitui.CellValue{Date: time.Date(2026, 12, r.day, 0, 0, 0, 0, time.UTC)}
	case 1:
		return kvitui.CellValue{Text: r.payee}
	case 2:
		return kvitui.CellValue{Text: r.category}
	case 3:
		return kvitui.CellValue{Text: r.amount, Unit: "USD"}
	case 4:
		return kvitui.CellValue{Text: r.balance, Unit: "USD"}
	}
	if r.pending {
		return kvitui.CellValue{Text: "Pending", Tone: kvitui.ToneWarning}
	}
	return kvitui.CellValue{Text: "Settled", Tone: kvitui.ToneSuccess}
}
