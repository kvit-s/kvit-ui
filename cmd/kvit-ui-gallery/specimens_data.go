package main

// The Data group's specimens.

import (
	"cmp"
	"slices"
	"strconv"
	"time"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/paintstyle"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

func barForms(ui *kvitui.UI) unison.Paneler {
	attention := kvitui.NewBar(ui, 62, 100)
	attention.Label, attention.Unit = "Attention", "h"
	agent := kvitui.NewBar(ui, 38, 100)
	agent.Wide, agent.Bounded, agent.Ink = true, true, kvitui.InkAxisAgent
	agent.Label, agent.Unit = "Agent", "h"
	unrecorded := kvitui.NewBar(ui, 0, 100)
	unrecorded.Measured, unrecorded.Label = false, "Unrecorded"
	return kvitui.FullWidth(kvitui.Column(ui, kvitui.SizeSpaceLoose, attention, agent, unrecorded))
}

func stackedBarBreakdown(ui *kvitui.UI) unison.Paneler {
	month := kvitui.NewStackedBar(ui,
		kvitui.Segment{Value: 420, Label: "rent", Ink: kvitui.InkCategorical(0)},
		kvitui.Segment{Value: 180, Label: "groceries", Ink: kvitui.InkCategorical(1)},
		kvitui.Segment{Value: 95, Label: "transport", Ink: kvitui.InkCategorical(2)},
		kvitui.Segment{Value: 60, Label: "everything else", Ink: kvitui.InkCategorical(3)})
	month.Wide, month.Label = true, "Where the month went"
	return kvitui.FullWidth(month)
}

func sparkWithHole(ui *kvitui.UI) unison.Paneler {
	gap := kvitui.NotMeasured
	notes := kvitui.NewSpark(ui, 3, 5, 8, 6, gap, gap, 9, 12, 7, 4, 6, 11)
	notes.Label = "Notes written"
	return kvitui.Width(ui, kvitui.Px(160), notes)
}

func trendAndEmpty(ui *kvitui.UI) unison.Paneler {
	balance := kvitui.NewTrend(ui, 400, 620, 580, 900, kvitui.NotMeasured, 1400, 1250, 1700)
	balance.Label, balance.Unit, balance.MaximumY = "Balance", "GBP", 2000
	savings := kvitui.NewTrend(ui)
	savings.Label = "Savings"
	return kvitui.FullWidth(kvitui.Column(ui, kvitui.SizeSpaceLoose,
		balance, kvitui.Height(ui, kvitui.Px(90), savings)))
}

func trendTwoSeries(ui *kvitui.UI) unison.Paneler {
	gap := kvitui.NotMeasured
	worth := kvitui.NewTrend(ui, 400, 620, 580, 900, 1150, 1400, 1250, 1700)
	worth.Label, worth.SecondLabel, worth.Unit, worth.MaximumY = "Assets", "Liabilities", "GBP", 2000
	worth.Second = []float64{gap, gap, 300, 340, 320, 290, 260, 240}
	// Where the second account's history begins, drawn over the plot with
	// the same arithmetic the lines use.
	worth.Overlay = func(gc *unison.Canvas, plot geom.Rect) {
		x := plot.X + plot.Width*2/7
		mark := geom.NewRect(x, plot.Y, float32(ui.Interface.Hairline()), plot.Height)
		gc.DrawRect(mark, kvitui.Color(kvitui.InkMarker.Of(ui)).Paint(gc, mark, paintstyle.Fill))
		note := ui.Fonts.Layout(kvitui.Caption(ui, "history starts here", kvitui.InkTextFaint), kvitui.NoOptions)
		_, h := note.Size()
		note.Draw(gc, x+float32(ui.Interface.SpaceSnug()), plot.Bottom()-h)
	}
	return kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(150), worth))
}

func trendMoneyAndDates(ui *kvitui.UI) unison.Paneler {
	// Sixty days of a household's accounts: pay every 14 days, rent on the
	// first of the month, and a little spent each day.
	first := time.Date(2027, time.March, 14, 0, 0, 0, 0, time.UTC)
	var balance, planned []float64
	var ticks []kvitui.TrendTick
	amount, lowest := 6200.0, 0
	for i := range 60 {
		day := first.AddDate(0, 0, i)
		amount -= 95
		if i%14 == 5 {
			amount += 2150
		}
		if day.Day() == 1 {
			amount -= 2400
		}
		if day.Day() == 1 || day.Day() == 15 {
			ticks = append(ticks, kvitui.TrendTick{Period: i, Label: day.Format("Jan 2")})
		}
		balance = append(balance, amount)
		if amount < balance[lowest] {
			lowest = i
		}
		plan := kvitui.NotMeasured // before the first plan
		if i >= 24 {
			plan = amount - 1250
		}
		planned = append(planned, plan)
	}
	forecast := kvitui.NewTrend(ui, balance...)
	forecast.Second = planned
	forecast.Label, forecast.SecondLabel = "Balance", "With plans"
	forecast.MaximumY, forecast.Gridlines = 9000, 4
	dollars := message.NewPrinter(language.AmericanEnglish)
	forecast.Format = func(value float64) string {
		if value < 0 {
			return dollars.Sprintf("-$%.0f", -value)
		}
		return dollars.Sprintf("$%.0f", value)
	}
	forecast.PeriodName = func(period int) string { return first.AddDate(0, 0, period).Format("Jan 2, 2006") }
	forecast.Ticks = ticks
	// A ring around the lowest day, which EdgeRoom keeps whole when that is
	// the last one.
	forecast.EdgeRoom = kvitui.Px(6)
	forecast.Overlay = func(gc *unison.Canvas, plot geom.Rect) {
		x := plot.X + plot.Width*float32(lowest)/float32(len(balance)-1)
		y := plot.Bottom() - plot.Height*float32(balance[lowest]/forecast.MaximumY)
		radius := float32(ui.Interface.Px(4))
		ring := kvitui.Color(kvitui.InkTextPrimary.Of(ui)).Paint(gc, plot, paintstyle.Stroke)
		ring.SetStrokeWidth(float32(ui.Interface.Px(2)))
		gc.DrawCircle(geom.NewPoint(x, y), radius, ring)
	}
	return kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(180), forecast))
}

func distributionRows(ui *kvitui.UI) unison.Paneler {
	card := kvitui.NewDistribution(ui)
	card.Label, card.Unit, card.ScaleMaximum = "Time to settle, card", "d", 30
	card.Minimum, card.LowerQuartile, card.Median, card.UpperQuartile, card.Maximum = 1, 2, 3, 5, 21
	transfer := kvitui.NewDistribution(ui)
	transfer.Label, transfer.Unit, transfer.ScaleMaximum = "Time to settle, transfer", "d", 30
	transfer.Minimum, transfer.LowerQuartile, transfer.Median, transfer.UpperQuartile, transfer.Maximum = 1, 1, 2, 2, 4
	return kvitui.FullWidth(kvitui.Column(ui, kvitui.SizeSpaceLoose, card, transfer))
}

func gaugePace(ui *kvitui.UI) unison.Paneler {
	gauge := func(value float64, label string) unison.Paneler {
		g := kvitui.NewGauge(ui, value, 600)
		g.Pace, g.Label, g.Unit = 0.6, label, "GBP"
		return g
	}
	return kvitui.FullWidth(kvitui.Column(ui, kvitui.SizeSpaceLoose,
		gauge(240, "Groceries"), gauge(480, "Leisure"), gauge(720, "Transport")))
}

func deltaDirections(ui *kvitui.UI) unison.Paneler {
	delta := func(change float64, unit string, precision int, good kvitui.Direction) *kvitui.Delta {
		d := kvitui.NewDelta(ui, change)
		d.Unit, d.Precision, d.Good = unit, precision, good
		return d
	}
	unmeasured := kvitui.NewDelta(ui, 0)
	unmeasured.Measured = false
	return kvitui.Row(ui, kvitui.SizeSpaceLoose,
		delta(12.4, "%", 1, kvitui.Up), delta(-3.2, "%", 1, kvitui.Up), delta(18, "GBP", 0, kvitui.Down),
		delta(0, "", 0, kvitui.Neither), unmeasured)
}

func statTileRow(ui *kvitui.UI) unison.Paneler {
	balance := kvitui.NewStatTile(ui, "Balance", "4,182.30", "GBP")
	balance.HasChange, balance.Change, balance.Good = true, 240.10, kvitui.Up
	balance.History = []float64{3200, 3400, 3390, 3800, 4000, 4182}
	spent := kvitui.NewStatTile(ui, "Spent this month", "812.40", "GBP")
	spent.HasChange, spent.Change, spent.Good = true, 96.20, kvitui.Down
	spent.Caption = "12 days remaining"
	uncategorised := kvitui.NewStatTile(ui, "Uncategorised", "", "")
	uncategorised.Measured = false
	return kvitui.Row(ui, kvitui.SizeColumnGap, balance, spent, uncategorised)
}

func figureBlockRow(ui *kvitui.UI) unison.Paneler {
	reconciled := kvitui.NewFigureBlock(ui, "", "", "Reconciled")
	reconciled.Figure.Measured = false
	return kvitui.Row(ui, kvitui.Px(40),
		kvitui.NewFigureBlock(ui, "1,284", "", "Transactions"), kvitui.NewFigureBlock(ui, "97", "%", "Categorised"), reconciled)
}

func cellKinds(ui *kvitui.UI) unison.Paneler {
	cell := func(kind kvitui.CellKind, v kvitui.CellValue) unison.Paneler {
		return kvitui.FullWidth(kvitui.NewCell(ui, kind, v))
	}
	return kvitui.FullWidth(kvitui.Column(ui, kvitui.SizeSpaceTight,
		cell(kvitui.CellText, kvitui.CellValue{Text: "Payment to Harlow depot"}),
		cell(kvitui.CellDate, kvitui.CellValue{Date: time.Date(2026, 8, 30, 0, 0, 0, 0, time.UTC)}),
		cell(kvitui.CellSlug, kvitui.CellValue{Text: "TX-00173404"}),
		cell(kvitui.CellFigure, kvitui.CellValue{Text: "1284.5", Unit: "GBP"}),
		// Money takes an amount that has already been formatted. The cell
		// does no arithmetic: an amount is a count of the minor unit of its
		// own currency, and how many minor digits it has is the currency's.
		cell(kvitui.CellMoney, kvitui.CellValue{Text: "-42.90", Unit: "GBP"}),
		cell(kvitui.CellChip, kvitui.CellValue{Text: "Settled", Tone: kvitui.ToneSuccess}),
		cell(kvitui.CellFigure, kvitui.CellValue{Unmeasured: true})))
}

func cellStatesAndPick(ui *kvitui.UI) unison.Paneler {
	// Every state a row is in at once, one dot each. Each mark has a tone,
	// the shape that says the same thing without colour, and the word that
	// is both the tooltip and what a screen reader says.
	marks := kvitui.NewCell(ui, kvitui.CellMarks, kvitui.CellValue{Marks: []kvitui.CellMark{
		{Tone: kvitui.ToneSuccess, Shape: kvitui.ShapeCircle, Label: "Settled"},
		{Tone: kvitui.ToneWarning, Shape: kvitui.ShapeDiamond, Label: "Not reviewed"},
		{Tone: kvitui.ToneNeutral, Shape: kvitui.ShapeSquare, Label: "Has an attachment"},
	}})
	// The box does not tick itself. Whatever owns the selection does, and
	// the cell redraws from it, so a request that is refused leaves no tick.
	picked := kvitui.NewCell(ui, kvitui.CellCheck, kvitui.CellValue{Checked: true})
	picked.OnToggle = func(wanted bool) {
		picked.Value.Checked = wanted
		picked.MarkForLayoutAndRedraw()
	}
	return kvitui.FullWidth(kvitui.Column(ui, kvitui.SizeSpaceTight, kvitui.FullWidth(marks), kvitui.FullWidth(picked)))
}

func cellCutShort(ui *kvitui.UI) unison.Paneler {
	// A value wider than its column. The model gives the whole of it as
	// FullText, and the cell shows it under the pointer and under the
	// keyboard cursor, which the view says is here through Current.
	return kvitui.Width(ui, kvitui.Px(150), kvitui.NewCell(ui, kvitui.CellText, kvitui.CellValue{
		Text:     "Harlow depot retainer",
		FullText: "Harlow depot — quarterly maintenance retainer",
	}))
}

func tableQuarterMillion(ui *kvitui.UI) unison.Paneler {
	rows := kvitui.NewBenchmarkTableModel(kvitui.BenchmarkRows)
	return kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(260), kvitui.NewTable(ui, rows)))
}

func tableSortingAndBoxes(ui *kvitui.UI) unison.Paneler {
	rows := kvitui.NewBenchmarkTableModel(400)
	table := kvitui.NewTable(ui, rows)
	// Six of the thirteen columns, so the boxes at the right-hand end are on
	// screen without scrolling.
	table.HiddenColumns = []int{1, 2, 5, 8, 10, 11}
	// The table draws the indicator and says what was asked for; putting the
	// rows in that order is the application's, because the model is. Nothing
	// here sorts, so the arrow stays where it was set.
	table.SortColumn, table.SortAscending = 0, false
	// The column of boxes, and the box in its header for every row shown.
	// The ticks are the model's, kept by the underlying row, so narrowing
	// the filter does not lose them.
	ticked := func() {
		table.HeaderChecked, table.HeaderPartial = rows.AllShownChecked(), rows.SomeShownChecked()
		table.Refresh()
	}
	table.OnHeaderToggled = func(wanted bool) { rows.SetEveryShownChecked(wanted); ticked() }
	table.OnCellToggled = func(row, _ int, wanted bool) { rows.SetChecked(row, wanted); ticked() }
	// The mark that says a press on a row opens something, drawn at rest in
	// a strip of its own rather than in a column, so a reader can tell which
	// lists lead anywhere without sweeping the pointer across them.
	table.RowsOpen = true
	table.OnRowPressed = func(row int) { rows.SetChecked(row, true); ticked() }
	return kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(260), table))
}

// parcels is a small model that sorts itself. RowKey tells the table which row
// is which, so it moves each to its new place.
type parcels []struct{ name, place, kilos string }

func (p parcels) Rows() int { return len(p) }

func (p parcels) RowKey(row int) string { return p[row].name }

func (p parcels) Columns() []kvitui.TableColumn {
	return []kvitui.TableColumn{{Title: "Parcel", Width: 220}, {Title: "Depot", Width: 160}, {Title: "Weight", Width: 100, Kind: kvitui.CellFigure}}
}

func (p parcels) Cell(row, column int) kvitui.CellValue {
	switch r := p[row]; column {
	case 0:
		return kvitui.CellValue{Text: r.name}
	case 1:
		return kvitui.CellValue{Text: r.place}
	default:
		return kvitui.CellValue{Text: r.kilos, Unit: "kg"}
	}
}

func tableRowsDrop(ui *kvitui.UI) unison.Paneler {
	folders := kvitui.NewTree(ui, "Folders",
		kvitui.TreeNode{Label: "Harlow", Children: []kvitui.TreeNode{{Label: "Morning round"}, {Label: "Evening round"}}},
		kvitui.TreeNode{Label: "Ashford"})
	folders.ExpandTo(1)
	rows := parcels{{"Basket", "Harlow", "1.2"}, {"Chair", "Newhaven", "6.5"}, {"Desk lamp", "Harlow", "2.1"},
		{"Garden bench", "Ashford", "9.8"}, {"Mirror", "Ashford", "4.0"}}
	table := kvitui.NewTable(ui, rows)
	// The reader drags one row or several selected ones onto a folder, or uses
	// "Move to" in a row's menu.
	table.DropTree = folders
	table.OnRowsDropped = func(moved, into []int) {
		for _, row := range slices.Backward(moved) {
			rows = slices.Delete(slices.Clone(rows), row, row+1)
		}
		table.Model = rows
	}
	return kvitui.FullWidth(kvitui.Row(ui, kvitui.SizeColumnGap,
		kvitui.Sized(ui, kvitui.Px(180), kvitui.Px(200), folders), kvitui.Sized(ui, kvitui.Px(500), kvitui.Px(200), table)))
}

func tableRowsMove(ui *kvitui.UI) unison.Paneler {
	rows := parcels{{"Basket", "Harlow", "1.2"}, {"Chair", "Newhaven", "6.5"}, {"Desk lamp", "Harlow", "2.1"},
		{"Garden bench", "Ashford", "9.8"}, {"Mirror", "Ashford", "4.0"}}
	table := kvitui.NewTable(ui, rows)
	// While no column sorts the rows, the reader can put them in order: by
	// dragging one or several selected ones, with Alt and an arrow key, or from
	// a row's menu.
	table.OnRowsMoved = func(moved []int, to int) {
		copy(rows, kvitui.MovedRows(rows, moved, to))
	}
	table.OnSort = func(column int, ascending bool) {
		if column < 0 {
			return // the order stays, for the reader to change
		}
		slices.SortStableFunc(rows, func(a, b struct{ name, place, kilos string }) int {
			by := cmp.Compare([]string{a.name, a.place, a.kilos}[column], []string{b.name, b.place, b.kilos}[column])
			if !ascending {
				by = -by
			}
			return by
		})
		table.Refresh()
	}
	return kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(200), table))
}

func tableEmpty(ui *kvitui.UI) unison.Paneler {
	table := kvitui.NewTable(ui, kvitui.NewBenchmarkTableModel(0))
	table.EmptyTitle, table.EmptyDetail = "No transactions", "Nothing matches the current filter."
	return kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(200), table))
}

func netFlowYear(ui *kvitui.UI) unison.Paneler {
	flow := kvitui.NewNetFlow(ui,
		[]float64{0.62, 0.55, 0.71, 0.58, 0.64, 0.60, 0.66, 0.59, 0.63, 0.70, 0.61, 0.65},
		[]float64{0.48, 0.72, 0.51, 0.66, 0.44, 0.81, 0.52, 0.47, 0.69, 0.55, 0.90, 0.50},
		"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec")
	flow.Maximum = 1
	flow.RisingLabel, flow.FallingLabel, flow.NetLabel = "Money in", "Money out", "Kept"
	// Money in and money out are good and bad news, so this chart says so
	// with the meaning colours; a chart's default is the categorical pair.
	flow.RisingInk, flow.FallingInk = kvitui.InkSuccess, kvitui.InkDanger
	flow.Label = "Cash flow by month"
	return kvitui.FullWidth(flow)
}

func netFlowDays(ui *kvitui.UI) unison.Paneler {
	gap := kvitui.NotMeasured
	var days []string
	for d := 1; d <= 20; d++ {
		days = append(days, strconv.Itoa(d))
	}
	flow := kvitui.NewNetFlow(ui,
		[]float64{0.2, 0.0, 0.9, 0.1, gap, 0.3, 0.0, 0.5, 0.2, 0.0, 0.7, 0.1, 0.0, 0.4, 0.0, 0.8, 0.2, 0.0, 0.3, 0.6},
		[]float64{0.3, 0.4, 0.2, 0.5, gap, 0.1, 0.6, 0.2, 0.7, 0.3, 0.2, 0.4, 0.5, 0.1, 0.3, 0.2, 0.6, 0.4, 0.2, 0.3},
		days...)
	flow.Maximum, flow.Label = 1, "Cash flow by day"
	return kvitui.FullWidth(flow)
}
