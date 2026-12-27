package kvitui_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/richardwilkes/toolbox/v2/geom"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/role"
	"golang.org/x/text/language"
)

func TestChartsSayWhatTheyShow(t *testing.T) {
	var bar, unmeasured *kvitui.Bar
	var stack *kvitui.StackedBar
	var spark *kvitui.Spark
	var dist *kvitui.Distribution
	var gauge *kvitui.Gauge
	var up, down, flat, unknown *kvitui.Delta
	var tile *kvitui.StatTile
	var block *kvitui.FigureBlock
	screen, _ := session(t, func(ui *kvitui.UI) []unison.Paneler {
		bar = kvitui.NewBar(ui, 62, 100)
		bar.Label, bar.Unit = "Attention", "h"
		unmeasured = kvitui.NewBar(ui, 0, 100)
		unmeasured.Measured = false
		stack = kvitui.NewStackedBar(ui, kvitui.Segment{Value: 420, Label: "rent"}, kvitui.Segment{Value: 180, Label: "groceries"})
		spark = kvitui.NewSpark(ui, 3, kvitui.NotMeasured, 9)
		dist = kvitui.NewDistribution(ui)
		dist.Minimum, dist.LowerQuartile, dist.Median, dist.UpperQuartile, dist.Maximum, dist.Unit = 1, 2, 3, 5, 21, "d"
		gauge = kvitui.NewGauge(ui, 720, 600)
		gauge.Unit = "GBP"
		up, down, flat, unknown = kvitui.NewDelta(ui, 12.4), kvitui.NewDelta(ui, -3.2), kvitui.NewDelta(ui, 0), kvitui.NewDelta(ui, 5)
		up.Unit, up.Precision, down.Unit, down.Precision = "%", 1, "%", 1
		unknown.Measured = false
		tile = kvitui.NewStatTile(ui, "Balance", "4,182.30", "GBP")
		block = kvitui.NewFigureBlock(ui, "1,284", "", "Transactions")
		return []unison.Paneler{kvitui.Column(ui, kvitui.SizeSpace, bar, unmeasured, stack, spark, dist, gauge,
			kvitui.Row(ui, kvitui.SizeSpace, up, down, flat, unknown), kvitui.Left(tile), kvitui.Left(block))}
	})
	for _, c := range []struct {
		p                 unison.Paneler
		role              role.Enum
		name, description string
	}{
		{bar, role.ProgressBar, "Attention", "62 of 100 h"},
		{unmeasured, role.ProgressBar, "", "not measured"},
		{stack, role.Image, "", "420 rent, 180 groceries"},
		{spark, role.Image, "", "3 periods"},
		{dist, role.Image, "", "median 3 d, middle half 2 to 5, range 1 to 21"},
		{gauge, role.ProgressBar, "", "720 of 600 GBP, over by 120"},
		{up, role.Label, "up 12.4 %", ""},
		{down, role.Label, "down 3.2 %", ""},
		{flat, role.Label, "unchanged", ""},
		{unknown, role.Label, "not measured", ""},
		{block, role.Label, "Transactions: 1,284", ""},
	} {
		n := screen.AccessibilityNodeFor(c.p)
		if n == nil || n.Role != c.role || n.Name != c.name || n.Description != c.description {
			t.Errorf("want %v %q %q, got %+v", c.role, c.name, c.description, n)
		}
	}
	if n := screen.AccessibilityNodeFor(tile); n == nil || n.Name != "Balance: 4,182.30 GBP" {
		t.Errorf("the tile's node: %+v", n)
	}
	screen.Do(func() {
		if w := tile.FrameRect().Width; w < 200 {
			t.Errorf("a stat tile is %.1f wide, under 200", w)
		}
	})
}

// A trend with nothing to plot says so, rather than drawing an empty axis.
func TestATrendSaysWhenItIsEmpty(t *testing.T) {
	var full, empty *kvitui.Trend
	screen, _ := session(t, func(ui *kvitui.UI) []unison.Paneler {
		full = kvitui.NewTrend(ui, 400, 620, 580)
		full.Label, full.MaximumY = "Balance", 2000
		empty = kvitui.NewTrend(ui)
		empty.Label = "Savings"
		return []unison.Paneler{full, empty}
	})
	screen.Do(func() {
		if full.Children()[0].Hidden != true || empty.Children()[0].Hidden {
			t.Error("the empty state shows on the full trend, or not on the empty one")
		}
	})
	if n := screen.AccessibilityNodeFor(full); n == nil || n.Description != "3 points, 0 to 2000" {
		t.Errorf("the trend's node: %+v", n)
	}
}

// Nor does it draw one behind those words, which stand where its middle
// gridline would be: no gridline, and no value beside one.
func TestAnEmptyTrendDrawsNoAxis(t *testing.T) {
	for name, empty := range map[string]bool{"empty": true, "with points": false} {
		t.Run(name, func(t *testing.T) {
			var trend *kvitui.Trend
			s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
				trend = kvitui.NewTrend(ui)
				if !empty {
					trend.Points = []float64{0.4, 0.4}
				}
				col := kvitui.Column(ui, kvitui.SizeSpace, kvitui.Sized(ui, kvitui.Px(320), kvitui.Px(90), trend))
				col.SetBorder(kvitui.Padding(ui, kvitui.SizeViewMargin))
				return col
			})
			words := drawn(s)
			if _, says := words["Nothing recorded yet"]; says != empty || (empty && len(words) != 1) {
				t.Errorf("the trend draws the words %v", words)
			}
			var box geom.Rect
			s.Do(func() { box = rootRect(trend) })
			img, x, lines := s.Capture(), int(box.Right())-3, 0
			for y := int(box.Y) + 1; y < int(box.Bottom()); y++ {
				if !samePixel(img.At(x, y), img.At(x, y-1)) {
					lines++
				}
			}
			if (lines == 0) != empty {
				t.Errorf("the colour changes %d times down the trend's side", lines)
			}
		})
	}
}

// unison clips each panel to its box, so what a Kvit component draws
// outside it, like a gauge's pace tick standing out of the bar, is drawn by
// the window over the page.
func TestAGaugesPaceTickStandsOutOfTheBar(t *testing.T) {
	var gauge *kvitui.Gauge
	screen, ui, _ := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		gauge = kvitui.NewGauge(ui, 100, 600)
		gauge.Pace = 0.5
		return []unison.Paneler{kvitui.Width(ui, kvitui.Px(300), gauge)}
	})
	var box geom.Rect
	screen.Do(func() { box = gauge.RectToRoot(gauge.ContentRect(true)) })
	img := screen.Capture()
	want := kvitui.Color(ui.Theme.Tokens().TextPrimary)
	x := int(box.X + box.Width/2)
	for _, y := range []int{int(box.Y) - 1, int(box.Bottom())} {
		found := false
		for dx := -1; dx <= 1; dx++ {
			r, g, b, _ := img.At(x+dx, y).RGBA()
			found = found || (r>>8 == uint32(want.Red()) && g>>8 == uint32(want.Green()) && b>>8 == uint32(want.Blue()))
		}
		if !found {
			t.Errorf("no pace tick at row %d, outside the gauge's box %v", y, box)
		}
	}
}

func TestANetFlowSaysWhatItShows(t *testing.T) {
	var flow *kvitui.NetFlow
	screen, _ := session(t, func(ui *kvitui.UI) []unison.Paneler {
		flow = kvitui.NewNetFlow(ui, []float64{0.6, kvitui.NotMeasured, 0.2}, []float64{0.4, kvitui.NotMeasured, 0.9}, "Jan", "Feb", "Mar")
		flow.Label = "Cash flow by month"
		flow.RisingLabel, flow.FallingLabel = "Money in", "Money out"
		return []unison.Paneler{kvitui.FullWidth(flow)}
	})
	if n := screen.AccessibilityNodeFor(flow); n == nil || n.Role != role.Image || n.Name != "Cash flow by month" ||
		n.Description != "3 periods, what came in above the line and what went out below it" {
		t.Errorf("the chart's node is %+v", n)
	}
}

// moneyTrend is a chart of amounts of money over days, on a scale whose top
// is written as widest.
func moneyTrend(ui *kvitui.UI, widest string) *kvitui.Trend {
	ui.Locale = language.AmericanEnglish
	first := time.Date(2027, time.March, 14, 0, 0, 0, 0, time.UTC)
	trend := kvitui.NewTrend(ui, 8214, 6100, kvitui.NotMeasured, 9050, 7300)
	trend.Label, trend.Unit, trend.MaximumY = "Balance", "USD", 1250000
	trend.Format = func(value float64) string {
		if value == trend.MaximumY {
			return widest
		}
		return "$" + ui.Number(int(value))
	}
	trend.PeriodName = func(period int) string { return first.AddDate(0, 0, period).Format("Jan 2, 2006") }
	return trend
}

// holds reports whether a box is wholly inside another, but for the rounding
// of a width.
func holds(outer, inner geom.Rect) bool {
	return inner.X >= outer.X-0.5 && inner.Right() <= outer.Right()+0.5 && inner.Y >= outer.Y-0.5 && inner.Bottom() <= outer.Bottom()+0.5
}

// The column of values beside a trend's gridlines is as wide as the widest
// value, so each is on one line, left of the plot and inside the chart.
func TestATrendsScaleFitsItsValues(t *testing.T) {
	for _, theme := range []string{tokens.Light, tokens.Dark, tokens.Sepia, tokens.HighContrast} {
		for _, size := range []int{12, 16, 24} {
			for _, widest := range []string{"$1,250,000", "-$1,250,000", "CA$1,250,000"} {
				t.Run(fmt.Sprintf("%s at %d px, %s", theme, size, widest), func(t *testing.T) {
					var trend *kvitui.Trend
					var plot geom.Rect
					s := uitest.Open(t, uitest.Options{Theme: theme, InterfaceSize: size}, func(ui *kvitui.UI) unison.Paneler {
						trend = moneyTrend(ui, widest)
						trend.Overlay = func(_ *unison.Canvas, r geom.Rect) { plot = r }
						return kvitui.FullWidth(trend)
					})
					words := drawn(s)
					var box, inRoot geom.Rect
					s.Do(func() { box, inRoot = rootRect(trend), trend.RectToRoot(plot) })
					for _, value := range []string{widest, "$625,000", "$0"} {
						where, ok := words[value]
						if !ok {
							t.Errorf("%q is not on one line: %v", value, words)
							continue
						}
						if where.X < box.X-0.5 || where.Right() > inRoot.X {
							t.Errorf("%q is at %v, not between the chart's edge %v and the plot %v", value, where, box, inRoot)
						}
					}
				})
			}
		}
	}
}

// With short values the plot stays where it was, 36 design pixels in, and
// takes the rest of the chart's box.
func TestATrendWithShortValuesKeepsItsPlot(t *testing.T) {
	var trend *kvitui.Trend
	var plot, box geom.Rect
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		trend = kvitui.NewTrend(ui, 400, 620)
		trend.MaximumY = 2000
		trend.Overlay = func(_ *unison.Canvas, r geom.Rect) { plot = r }
		return kvitui.FullWidth(trend)
	})
	drawn(s)
	s.Do(func() { box = trend.ContentRect(false) })
	axis := float32(s.UI.Interface.Px(36))
	if want := geom.NewRect(axis, 0, box.Width-axis, box.Height); plot != want {
		t.Errorf("the plot is %v, want %v", plot, want)
	}
}

// The pointer over a period shows its name and its value as the caller writes
// them, inside the plot at both ends, and so for each of two series.
func TestATrendNamesThePeriodUnderThePointer(t *testing.T) {
	for _, two := range []bool{false, true} {
		t.Run(fmt.Sprintf("two series %v", two), func(t *testing.T) {
			var trend *kvitui.Trend
			var plot geom.Rect
			s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
				trend = moneyTrend(ui, "$1,250,000")
				trend.Overlay = func(_ *unison.Canvas, r geom.Rect) { plot = r }
				if two {
					trend.Second, trend.SecondLabel = []float64{kvitui.NotMeasured, 1, 2, 3, 1234567}, "With plans"
				}
				return kvitui.Width(ui, kvitui.Px(400), trend)
			})
			drawn(s)
			for _, c := range []struct {
				period int
				one    []string
				both   []string
			}{
				{0, []string{"Mar 14, 2027", "$8,214"}, []string{"Mar 14, 2027", "Balance: $8,214", "With plans: not measured"}},
				{2, []string{"Mar 16, 2027", "not measured"}, []string{"Mar 16, 2027", "Balance: not measured", "With plans: $2"}},
				{4, []string{"Mar 18, 2027", "$7,300"}, []string{"Mar 18, 2027", "Balance: $7,300", "With plans: $1,234,567"}},
			} {
				var inRoot geom.Rect
				s.Do(func() { inRoot = trend.RectToRoot(plot) })
				s.Screen.MouseMove(geom.NewPoint(inRoot.X+inRoot.Width*float32(c.period)/4-1+float32(2*(4-c.period)/4), inRoot.Center().Y), 0)
				want := c.one
				if two {
					want = c.both
				}
				words, left := drawn(s), float32(0)
				for i, line := range want {
					where, ok := words[line]
					if !ok || !holds(inRoot, where) {
						t.Errorf("period %d: %q is at %v (drawn: %v), the plot at %v", c.period, line, where, ok, inRoot)
					}
					if i > 0 && where.X != left {
						t.Errorf("period %d: %q starts at %v, the line above it at %v", c.period, line, where.X, left)
					}
					left = where.X
				}
			}
		})
	}
}

// Names under the plot are centred on their periods, held inside the chart at
// both ends, and left out where they would touch the one before. The plot
// gives up their height, and no more than that when there are none to draw.
func TestATrendNamesPeriodsUnderThePlot(t *testing.T) {
	var trend *kvitui.Trend
	var plot, box geom.Rect
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		trend = moneyTrend(ui, "$1,250,000")
		trend.Points = make([]float64, 101)
		trend.Overlay = func(_ *unison.Canvas, r geom.Rect) { plot = r }
		return kvitui.Width(ui, kvitui.Px(400), trend)
	})
	place := func(ticks ...kvitui.TrendTick) map[string]geom.Rect {
		s.Do(func() { trend.Ticks = ticks })
		words := drawn(s)
		s.Do(func() { box = rootRect(trend) })
		return words
	}
	place()
	full := plot
	place(kvitui.TrendTick{Period: 101, Label: "after"}, kvitui.TrendTick{Period: -1, Label: "before"}, kvitui.TrendTick{Period: 3})
	if plot != full {
		t.Errorf("with no name to draw the plot is %v, not %v", plot, full)
	}
	words := place(kvitui.TrendTick{Period: 100, Label: "the last day"}, kvitui.TrendTick{Period: 0, Label: "a first day with a long name"},
		kvitui.TrendTick{Period: 50, Label: "middle"}, kvitui.TrendTick{Period: 51, Label: "crowded"})
	if plot.Height >= full.Height || plot.Width != full.Width {
		t.Errorf("the plot is %v with names under it and %v without", plot, full)
	}
	var inRoot geom.Rect
	s.Do(func() { inRoot = trend.RectToRoot(plot) })
	for _, name := range []string{"a first day with a long name", "middle", "the last day"} {
		if where, ok := words[name]; !ok || !holds(box, where) || where.Y < inRoot.Bottom() {
			t.Errorf("%q is at %v (drawn: %v), the chart at %v and its plot at %v", name, where, ok, box, inRoot)
		}
	}
	if d := words["middle"].Center().X - inRoot.Center().X; d < -1 || d > 1 {
		t.Errorf("a name is %v from its period", d)
	}
	if where, ok := words["crowded"]; ok {
		t.Errorf("a name that touches another is drawn at %v", where)
	}
	if zero := words["$0"]; zero.Bottom() > words["a first day with a long name"].Y+0.5 {
		t.Errorf("the scale's last value, at %v, is over the first name, at %v", zero, words["a first day with a long name"])
	}
}

// EdgeRoom keeps a mark around a point at the plot's edges inside the chart.
func TestATrendKeepsRoomAtItsEdges(t *testing.T) {
	var trend *kvitui.Trend
	var plot, box geom.Rect
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		trend = kvitui.NewTrend(ui, 0, 1)
		trend.EdgeRoom = kvitui.Px(6)
		trend.Overlay = func(_ *unison.Canvas, r geom.Rect) { plot = r }
		return kvitui.FullWidth(trend)
	})
	drawn(s)
	s.Do(func() { box = trend.ContentRect(false) })
	room := float32(s.UI.Interface.Px(6))
	if plot.Y != room || box.Right()-plot.Right() != room || box.Bottom()-plot.Bottom() != room {
		t.Errorf("the plot is %v in a chart of %v, want %v free above, below and right", plot, box, room)
	}
}

// A screen reader is told the scale and the first and last period in the
// caller's words, and Unit is not added to a value the caller wrote.
func TestATrendIsDescribedInTheCallersWords(t *testing.T) {
	var one, two, day *kvitui.Trend
	screen, _ := session(t, func(ui *kvitui.UI) []unison.Paneler {
		one, two, day = moneyTrend(ui, "$1,250,000"), moneyTrend(ui, "$1,250,000"), moneyTrend(ui, "$1,250,000")
		two.Second, two.SecondLabel = []float64{1}, "With plans"
		day.Points = []float64{3}
		return []unison.Paneler{one, two, day}
	})
	for _, c := range []struct {
		trend *kvitui.Trend
		want  string
	}{
		{one, "5 points, Mar 14, 2027 to Mar 18, 2027, $0 to $1,250,000"},
		{two, "5 periods, Mar 14, 2027 to Mar 18, 2027, $0 to $1,250,000, two series: Balance and With plans"},
		{day, "1 point, Mar 14, 2027, $0 to $1,250,000"},
	} {
		if n := screen.AccessibilityNodeFor(c.trend); n == nil || n.Description != c.want {
			t.Errorf("want %q, got %+v", c.want, n)
		}
	}
}
