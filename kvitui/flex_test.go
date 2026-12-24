package kvitui_test

import (
	"math/rand/v2"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/align"
)

// holders are the components that lay out content of an app's with a flex
// layout.
var holders = map[string]func(ui *kvitui.UI, c *unison.Panel) unison.Paneler{
	"a column": func(ui *kvitui.UI, c *unison.Panel) unison.Paneler { return kvitui.Column(ui, kvitui.Px(0), c) },
	"a row": func(ui *kvitui.UI, c *unison.Panel) unison.Paneler {
		return kvitui.Row(ui, kvitui.Px(0), kvitui.FullWidth(c))
	},
	"a card":     func(ui *kvitui.UI, c *unison.Panel) unison.Paneler { return kvitui.NewCard(ui, c) },
	"a list row": func(ui *kvitui.UI, c *unison.Panel) unison.Paneler { return kvitui.NewListRow(ui, kvitui.FullWidth(c)) },
	"a disclosure": func(ui *kvitui.UI, c *unison.Panel) unison.Paneler {
		d := kvitui.NewDisclosure(ui, "More", c)
		d.SetExpanded(true)
		return d
	},
	"a popover": func(ui *kvitui.UI, c *unison.Panel) unison.Paneler { return kvitui.NewPopover(ui, "More", c) },
	"a pane":    func(ui *kvitui.UI, c *unison.Panel) unison.Paneler { return kvitui.NewPane(ui, "More", topped(c)) },
	"a dialog": func(ui *kvitui.UI, c *unison.Panel) unison.Paneler {
		d := kvitui.NewDialog(ui, "Which statement?", c)
		d.ConfirmText = "Keep"
		return d
	},
	"a card in a region": func(ui *kvitui.UI, c *unison.Panel) unison.Paneler {
		r := kvitui.NewRegion(ui, kvitui.NewCard(ui, kvitui.Column(ui, kvitui.SizeSpace, c)))
		r.Padding, r.BarOverContent = kvitui.Px(0), true
		return r
	},
}

// topped keeps a panel at its own height at the top of a pane, which
// otherwise stretches it to the pane's.
func topped(c *unison.Panel) *unison.Panel {
	c.SetLayoutData(&unison.FlexLayoutData{HAlign: align.Fill, HGrab: true})
	return c
}

// A component gives its content the height the content has at the width the
// component gives it, at every width, whatever the content answers when it is
// asked for its size with no width.
func TestComponentsMeasureTheirContentAtTheWidthItHas(t *testing.T) {
	for holder, hold := range holders {
		for name, build := range regionContents {
			t.Run(holder+", "+name, func(t *testing.T) {
				var outer unison.Paneler
				var content *unison.Panel
				screen, _ := session(t, func(ui *kvitui.UI) []unison.Paneler {
					content = build(ui)
					outer = hold(ui, content)
					return []unison.Paneler{outer}
				})
				screen.Do(func() {
					p := outer.AsPanel()
					// Every width the 300 px of the fixed one could be left
					// at by a component's own padding, then two others twice,
					// for the width the content last had.
					var widths []float32
					for w := float32(300); w <= 380; w++ {
						widths = append(widths, w)
					}
					met := false
					for _, w := range append(widths, 420, 420, 500, 500) {
						_, pref, _ := p.Sizes(geom.NewSize(w, 0))
						laid(p, w, pref.Height)
						box := content.FrameRect()
						met = met || box.Width == 300
						if want := heightAt(content, box.Width); box.Height != want {
							t.Errorf("%v wide, it gives its content %v by %v, which needs %v", w, box.Width, box.Height, want)
							return
						}
					}
					if !met {
						t.Error("the content was never exactly 300 px wide, so the test shows nothing")
					}
				})
			})
		}
	}
}

// A popover with no width of its own is as wide as its widest part and as
// tall as its words are at that width.
func TestAPopoverIsAsTallAsItsWordsAtItsOwnWidth(t *testing.T) {
	var opener *kvitui.Button
	var pop *kvitui.Popover
	var words *kvitui.Label
	screen, ui, _ := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		opener = kvitui.NewButton(ui, "Statements")
		return []unison.Paneler{kvitui.Left(opener)}
	})
	screen.Do(func() {
		words = kvitui.NewLabel(ui, "The March statement is already here, and the one you dropped has two more transactions.")
		words.Wrap = true
		pop = kvitui.NewPopover(ui, "Statements", kvitui.Width(ui, kvitui.Px(220), kvitui.NewButton(ui, "Compare")), words)
		pop.Open(opener, kvitui.PlaceBelow(ui, opener))
	})
	waitFor(t, screen, "the popover to be laid out", func() bool { return words.FrameRect().Width > 0 })
	screen.Do(func() {
		box, around := pop.FrameRect(), words.FrameRect()
		if want := heightAt(words, 220); around.Width != 220 || around.Height != want {
			t.Errorf("the words are %v, want 220 by %v", around.Size, want)
		}
		if want := heightAt(pop, box.Width); box.Height != want {
			t.Errorf("the popover is %v, and needs %v", box.Size, want)
		}
	})
}

// wrapping is a panel of an area, never narrower than a width: the narrower
// it is, the taller. Its answer to a question with no width is true at the
// width in it.
func wrapping(least, own, area float32) *unison.Panel {
	p := unison.NewPanel()
	p.SetSizer(func(hint geom.Size) (minSize, prefSize, maxSize geom.Size) {
		w := own
		if hint.Width > 0 {
			w = max(least, hint.Width)
		}
		h := float32(int(area / w))
		return geom.NewSize(least, h), geom.NewSize(own, h), geom.NewSize(unison.DefaultMaxSize, h)
	})
	return p
}

// Where every answer is true at the width in it, columns and rows place their
// children exactly where unison's flex layout does, whatever the children's
// layout data says, and answer the same sizes.
func TestColumnsAndRowsPlaceWhatUnisonsFlexLayoutPlaces(t *testing.T) {
	screen, ui := layoutSession(t)
	screen.Do(func() {
		rnd := rand.New(rand.NewPCG(1, 2))
		aligns := []align.Enum{align.Start, align.Middle, align.End, align.Fill}
		some := func(n int) float32 { return float32(max(0, rnd.IntN(2*n)-n)) }
		for round := range 2000 {
			ours, theirs := unison.NewPanel(), unison.NewPanel()
			row := round%2 == 1
			gap := rnd.IntN(12)
			n := 1 + rnd.IntN(5)
			var mine, plain []unison.Paneler
			for range n {
				least, own, area := some(60), float32(20+rnd.IntN(200)), float32(400+rnd.IntN(20000))
				data := unison.FlexLayoutData{
					SizeHint: geom.NewSize(some(80), some(40)), MinSize: geom.NewSize(some(80), some(40)),
					HAlign: aligns[rnd.IntN(4)], VAlign: aligns[rnd.IntN(4)], HGrab: rnd.IntN(2) == 0, VGrab: rnd.IntN(3) == 0,
				}
				// Held to more than its own width, a child has another
				// height than it answers, and unison's keeps that one.
				own = max(least, own, data.MinSize.Width)
				for _, to := range []*[]unison.Paneler{&mine, &plain} {
					c, own := wrapping(least, own, area), data
					c.SetLayoutData(&own)
					*to = append(*to, c)
				}
			}
			flex := &unison.FlexLayout{Columns: 1, VSpacing: float32(gap)}
			if row {
				ours = kvitui.Row(ui, kvitui.Px(gap), mine...)
				flex = &unison.FlexLayout{Columns: n, HSpacing: float32(gap), VAlign: align.Middle}
			} else {
				ours = kvitui.Column(ui, kvitui.Px(gap), mine...)
			}
			theirs.SetLayout(flex)
			for _, c := range plain {
				theirs.AddChild(c)
			}
			border := kvitui.Insets(ui, kvitui.Px(3), kvitui.Px(5), kvitui.Px(7), kvitui.Px(11))
			ours.SetBorder(border)
			theirs.SetBorder(border)
			for _, hint := range []geom.Size{{}, geom.NewSize(260, 0), geom.NewSize(90, 0), geom.NewSize(400, 300)} {
				a, b, c := ours.Sizes(hint)
				d, e, f := theirs.Sizes(hint)
				if a != d || b != e || c != f {
					t.Errorf("round %d, row %v, asked at %v: %v %v %v, and unison's %v %v %v", round, row, hint, a, b, c, d, e, f)
					return
				}
			}
			for _, size := range []geom.Size{geom.NewSize(260, 200), geom.NewSize(90, 500), geom.NewSize(400, 40), geom.NewSize(4, 4)} {
				laid(ours, size.Width, size.Height)
				laid(theirs, size.Width, size.Height)
				for i := range mine {
					if got, want := mine[i].AsPanel().FrameRect(), plain[i].AsPanel().FrameRect(); got != want {
						t.Errorf("round %d, row %v, in %v: child %d is at %v, and unison's at %v", round, row, size, i, got, want)
						return
					}
				}
			}
		}
	})
}

// Nesting makes a layout ask the innermost panel for its size once more a
// level at most, rather than twice as often a level.
func TestNestedColumnsAndRowsAskFewSizes(t *testing.T) {
	screen, ui := layoutSession(t)
	screen.Do(func() {
		for _, kind := range []string{"filling columns", "columns at their own width", "rows at their own width", "cards"} {
			asked := 0
			inner := unison.NewPanel()
			inner.SetSizer(func(geom.Size) (minSize, prefSize, maxSize geom.Size) {
				asked++
				return geom.Size{}, geom.NewSize(100, 20), geom.NewSize(unison.DefaultMaxSize, 20)
			})
			const depth = 12
			p := inner
			for range depth {
				switch kind {
				case "filling columns":
					p = kvitui.Column(ui, kvitui.Px(0), p)
				case "columns at their own width":
					p = kvitui.Column(ui, kvitui.Px(0), kvitui.Left(p))
				case "rows at their own width":
					p = kvitui.Row(ui, kvitui.Px(0), p)
				case "cards":
					p = kvitui.NewCard(ui, p).AsPanel()
				}
			}
			p.Sizes(geom.NewSize(600, 0))
			if most := 2 * (depth + 1); asked > most {
				t.Errorf("%d %s ask the panel inside them %d times, want at most %d", depth, kind, asked, most)
			}
		}
	})
}
