package kvitui_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/text"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/align"
	"github.com/richardwilkes/unison/enums/mod"
	"github.com/richardwilkes/unison/enums/pathop"
)

// longText is a text of n lines, all different: some too long for the
// tests' areas, some empty, and some with characters from other fonts, whose
// rows are taller.
func longText(n int) string {
	var b strings.Builder
	for i := range n {
		fmt.Fprintf(&b, "%d", i+1)
		switch i % 7 {
		case 1:
			b.WriteString(strings.Repeat(" the quick brown fox jumps over the lazy dog", 5))
		case 2:
			b.WriteString("\tif err != nil {\treturn err }")
		case 3:
			b.WriteString(" 日本語 and 🙂 and zażółć")
		case 4:
			b.WriteString(strings.Repeat("unbroken", 30))
		case 5:
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}
	return b.String()
}

// pictured is what a function draws in one part of a field, as bytes.
func pictured(t *testing.T, part geom.Rect, draw func(gc *unison.Canvas)) []byte {
	t.Helper()
	img, err := unison.NewImageFromDrawing(int(part.Width), int(part.Height), 72, func(gc *unison.Canvas) {
		gc.DrawPaint(unison.White.Paint(gc, geom.Rect{}, 0))
		gc.Translate(geom.NewPoint(-part.X, -part.Y))
		gc.ClipRect(part, pathop.Intersect, false)
		draw(gc)
	})
	if err != nil {
		t.Fatal(err)
	}
	shown, err := img.ToNRGBA()
	if err != nil {
		t.Fatal(err)
	}
	return shown.Pix
}

// A long text area draws the same picture as unison's field, which draws
// all of the text, and breaks and draws only the lines in view.
func TestALongTextAreaDrawsTheRowsInViewAsTheFieldDoes(t *testing.T) {
	const lines = 700
	for _, test := range []struct {
		name string
		set  func(a *kvitui.TextArea)
		// fill gives the area the window's height, with the text scrolled
		// inside it, rather than its text's height inside a region.
		fill bool
	}{
		{name: "wrapped", set: func(a *kvitui.TextArea) { a.Fit = kvitui.FitText }},
		{name: "not wrapped", set: func(a *kvitui.TextArea) {
			a.Fit, a.Mono, a.Plain = kvitui.FitTextAtLeastOffered, true, true
			a.Edit().SetWrap(false)
		}},
		{name: "scrolled inside", set: func(*kvitui.TextArea) {}, fill: true},
		{name: "scrolled inside, not wrapped", set: func(a *kvitui.TextArea) { a.Edit().SetWrap(false) }, fill: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			var a *kvitui.TextArea
			s := uitest.Open(t, uitest.Options{Width: 500, Height: 400}, func(ui *kvitui.UI) unison.Paneler {
				a = kvitui.NewTextArea(ui)
				a.Label = "Source"
				a.SetText(longText(lines))
				test.set(a)
				var shown unison.Paneler = a
				if !test.fill {
					shown = kvitui.NewRegion(ui, a)
				}
				shown.AsPanel().SetLayoutData(&unison.FlexLayoutData{HAlign: align.Fill, VAlign: align.Fill, HGrab: true, VGrab: true})
				return shown
			})
			e := a.Edit()
			s.Do(a.Focus)
			// same compares the two pictures of the part of the field a
			// frame draws, at a place in the text and with a selection.
			same := func(what string, start, end int) {
				t.Helper()
				s.Do(func() { e.SetSelection(start, end) })
				s.Screen.Sync()
				s.Do(func() {
					e.SetSelection(start, end)
					box := e.ContentRect(true)
					part := geom.NewRect(box.X, max(0, e.FromSelectionIndex(start).Y-150), min(box.Width, 480), 320).Intersect(box).Align()
					whole := pictured(t, part, func(gc *unison.Canvas) { e.DefaultDraw(gc, part) })
					broken := 0
					rows := pictured(t, part, func(gc *unison.Canvas) { broken = kvitui.DrawRows(a, gc, part) })
					if broken == 0 || broken > 40 {
						t.Errorf("%s: %d lines broken and drawn, want those in view", what, broken)
					}
					differ := 0
					for i := range whole {
						if whole[i] != rows[i] {
							differ++
						}
					}
					if differ != 0 {
						t.Errorf("%s: %d of %d bytes differ from the field's own picture", what, differ, len(whole))
					}
				})
			}
			text := []rune(a.Text())
			place := func(words string) int { return len([]rune(a.Text()[:max(0, strings.Index(a.Text(), words))])) }
			same("the start", 0, 0)
			same("the caret in the middle", place("\n352")+3, place("\n352")+3)
			same("the caret at the end of a line", place("\n361 "), place("\n361 "))
			same("the caret inside a broken line", place("\n352 ")+120, place("\n352 ")+120)
			same("a few characters selected", place("\n353")+4, place("\n353")+9)
			same("a selection inside a broken line", place("\n352 ")+30, place("\n352 ")+150)
			same("a selection from a line feed", place("\n353"), place("\n353")+1)
			same("many lines selected", place("\n352")+6, place("\n420"))
			same("everything selected", 0, len(text))
			same("the end", len(text), len(text))
			same("the start again", 1, 1)
		})
	}
}

// A field whose text all shows is drawn by unison's field, however large the
// area is.
func TestAShortTextAreaIsDrawnByTheField(t *testing.T) {
	var a *kvitui.TextArea
	s := uitest.Open(t, uitest.Options{Width: 500, Height: 400}, func(ui *kvitui.UI) unison.Paneler {
		a = kvitui.NewTextArea(ui)
		a.Label = "Message"
		a.SetText("one\ntwo\nthree")
		return a
	})
	s.Do(func() {
		box := a.Edit().ContentRect(true)
		pictured(t, box, func(gc *unison.Canvas) {
			if n := kvitui.DrawRows(a, gc, box); n != 0 {
				t.Errorf("a text of three lines was drawn row by row, %d lines", n)
			}
		})
	})
}

// A text scrolled further than its end, as it is once the area has grown,
// is brought back.
func TestALongTextAreaBringsBackATextScrolledPastItsEnd(t *testing.T) {
	var a *kvitui.TextArea
	s := uitest.Open(t, uitest.Options{Width: 500, Height: 200}, func(ui *kvitui.UI) unison.Paneler {
		a = kvitui.NewTextArea(ui)
		a.Label = "Source"
		a.SetText(longText(300))
		a.SetLayoutData(&unison.FlexLayoutData{HAlign: align.Fill, VAlign: align.Fill, HGrab: true, VGrab: true})
		return a
	})
	e := a.Edit()
	s.Do(func() { e.SetSelectionToEnd() })
	s.Screen.Sync()
	var bottom, at float32
	place := func() {
		at = e.FromSelectionIndex(len([]rune(a.Text()))).Y + e.Font.LineHeight()
		bottom = e.ContentRect(false).Bottom()
	}
	s.Do(func() { e.SetScrollOffset(e.ScrollOffset().Sub(geom.NewPoint(0, 90))) })
	s.Screen.Sync()
	if s.Do(place); at < bottom-1 || at > bottom+1 {
		t.Errorf("the last row ends at %.1f in an area whose text ends at %.1f", at, bottom)
	}
}

// The caret of a long text area blinks: a press shows it, and it goes and
// comes back until the area has been left alone.
func TestTheCaretOfALongTextAreaBlinks(t *testing.T) {
	t.Cleanup(kvitui.SetCaretRestAfter(restAfter))
	var a *kvitui.TextArea
	var w *caretWatch
	s := uitest.Open(t, uitest.Options{Width: 500, Height: 300}, func(ui *kvitui.UI) unison.Paneler {
		a = kvitui.NewTextArea(ui)
		a.Label = "Source"
		a.SetText("\n" + longText(300))
		w = watchCaret(a.Edit())
		a.SetLayoutData(&unison.FlexLayoutData{HAlign: align.Fill, VAlign: align.Fill, HGrab: true, VGrab: true})
		return a
	})
	e := a.Edit()
	// lit is whether each frame drawn since the last call shows the caret,
	// which stands on an empty first line.
	var lit []bool
	s.Do(func() {
		e.SetSelectionToStart()
		draw := e.DrawCallback
		e.DrawCallback = func(gc *unison.Canvas, dirty geom.Rect) {
			draw(gc, dirty)
			at := e.FromSelectionIndex(0)
			part := geom.NewRect(at.X-1, at.Y+2, 2, 6).Align()
			blank := pictured(t, part, func(*unison.Canvas) {})
			lit = append(lit, string(pictured(t, part, func(gc *unison.Canvas) { kvitui.DrawRows(a, gc, dirty) })) != string(blank))
		}
	})
	w.rests(t, "pressed on the first line", func() { s.Screen.Click(s.Screen.PanelPoint(e, geom.NewPoint(4, 4))) })
	s.Do(func() {
		shown, turns := 0, 0
		for i, on := range lit {
			if on {
				shown++
			}
			if i > 0 && on != lit[i-1] {
				turns++
			}
		}
		if turns < 6 || shown == 0 || shown == len(lit) || !lit[len(lit)-1] {
			t.Errorf("over %d frames the caret was shown in %d and changed %d times, the last frame showing it: %v; want it blinking and left shown",
				len(lit), shown, turns, len(lit) > 0 && lit[len(lit)-1])
		}
		lit = nil
	})
	w.rests(t, "a key after the rest", func() { s.Screen.KeyPress(unison.KeyLeft, mod.Shift) })
}

// A disabled area draws the words in view in the disabled colour, a long
// text's as a short one's.
func TestALongDisabledTextAreaDrawsItsWords(t *testing.T) {
	var a *kvitui.TextArea
	s := uitest.Open(t, uitest.Options{Width: 500, Height: 300}, func(ui *kvitui.UI) unison.Paneler {
		a = kvitui.NewTextArea(ui)
		a.Label, a.Fit = "Source", kvitui.FitText
		a.SetText(longText(300))
		a.SetEnabled(false)
		return kvitui.NewRegion(ui, a)
	})
	var drawn []string
	text.RecordLines(func(l text.DrawnLine) { drawn = append(drawn, l.Words) })
	defer text.RecordLines(nil)
	s.Do(func() { a.MarkForRedraw() })
	s.Screen.Sync()
	if len(drawn) < 5 || drawn[0] != "1" || len(drawn) > 60 {
		t.Errorf("%d lines drawn, from %q, want those in view from the first", len(drawn), drawn[:min(3, len(drawn))])
	}
}
