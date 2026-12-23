package kvitui

import (
	"math"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/align"
	"github.com/richardwilkes/unison/enums/paintstyle"
	"github.com/richardwilkes/unison/enums/pathop"
)

// areaRows draws a text area whose text reaches past the part of the window
// being drawn, such as a file's source in a scrolling region.
//
// unison's field hands every row of its text to the canvas whenever it is
// drawn, in view or not, and looks up a glyph for each of its characters, so
// scrolling a file of 6,000 lines took ten times as long as scrolling one of
// a hundred. Here only the rows in view are drawn, broken, placed and
// coloured as the field does it, so both draw the same picture. The field
// still finds which rows those are, and the caret, the selection, the
// clipboard and what a screen reader is told remain its own.
type areaRows struct {
	// font and width are what broken was broken for; a width of 0 is for
	// text that does not wrap.
	font  unison.FontDescriptor
	width float32
	// broken is the rows of each line drawn in the last frame, by the
	// line's text, so that scrolling breaks a line again only when it comes
	// into view.
	broken map[string][]*unison.Text
	// placed is where the text was scrolled to when the field last drew
	// itself, and what it was scrolled in.
	placed areaPlace
}

// areaPlace is how far a field's text is scrolled and what decides how far
// it may be, apart from the text, since a change of that brings the scroll
// into range by itself.
type areaPlace struct {
	offset geom.Point
	size   geom.Size
	font   unison.FontDescriptor
	wrap   bool
}

// place is where the area's text is scrolled to now.
func (a *TextArea) place() areaPlace {
	e := a.edit
	return areaPlace{offset: e.ScrollOffset(), size: e.ContentRect(false).Size, font: e.Font.Descriptor(), wrap: e.Wrap()}
}

// drawWords draws the words, the selection and the caret: a long text area's
// row by row, everything else as unison's field does it.
func (f *Field) drawWords(gc *unison.Canvas, dirty geom.Rect) {
	if f.area != nil && f.area.drawRows(gc, dirty) {
		return
	}
	f.edit.DefaultDraw(gc, dirty)
	if f.area != nil {
		f.area.rows.placed = f.area.place()
	}
	f.rest.blinks = f.rest.seen.live && (f.rest.blinks || !f.edit.HasSelectionRange())
}

// drawRows draws the rows in view and answers true, or draws nothing and
// answers false when unison's field should draw instead: when all of the
// text is in view, when the field shows something drawn nowhere else, and
// for the two things only its own drawing does. Those are bringing back a
// text scrolled past its end, as one can be once its area has grown, and
// starting the timer that redraws the field for each blink of its caret.
func (a *TextArea) drawRows(gc *unison.Canvas, dirty geom.Rect) bool {
	e, r := a.edit, &a.rows
	content := e.ContentRect(false)
	view := dirty.Intersect(content)
	if view.Empty() || e.HAlign != align.Start || e.ObscurementRune != 0 || e.ShowLineNumbers() || e.BlinkRate <= 0 {
		return false
	}
	lineHeight := e.Font.LineHeight()
	bottom := e.FromSelectionIndex(math.MaxInt).Y + lineHeight
	// A row beyond each edge is drawn as well, for a glyph that reaches out
	// of its row.
	from, to := view.Y-lineHeight, view.Bottom()+lineHeight
	if e.FromSelectionIndex(0).Y >= from && bottom <= to {
		return false
	}
	if a.rest.seen.live && !e.HasSelectionRange() && !a.rest.blinks {
		return false
	}
	place := a.place()
	offset := place.offset
	if e.AutoScroll && place != r.placed {
		// How wide the text is, only the field knows; how high it is follows
		// from where its last row is.
		aside := r.placed
		aside.offset.Y = offset.Y
		if offset.X != 0 && place != aside || offset.Y > 0 || offset.Y < 0 && bottom < content.Bottom() {
			return false
		}
	}
	if !e.Enabled() {
		return true // Field.draw writes a disabled area's words itself.
	}

	text := e.Text()
	// The first row in view, and the line it belongs to: where the line
	// starts in the text's bytes and in its characters, and how high.
	start := e.ToSelectionIndex(geom.NewPoint(content.X+offset.X, from))
	at := byteOfRune(text, start)
	line := strings.LastIndexByte(text[:at], '\n') + 1
	start -= utf8.RuneCountInString(text[line:at])
	y := e.FromSelectionIndex(start).Y

	gc.ClipRect(content, pathop.Intersect, false)
	last := r.broken
	width := float32(0)
	if e.Wrap() {
		width = max(content.Width-2*caretWidth, 0)
	}
	if r.font != place.font || r.width != width {
		r.font, r.width, last = place.font, width, nil
	}
	r.broken = map[string][]*unison.Text{}
	left := content.X + caretWidth
	for y < to {
		words, rest, more := strings.Cut(text[line:], "\n")
		rows, ok := r.broken[words]
		if !ok {
			if rows, ok = last[words]; !ok {
				words = strings.Clone(words)
				rows = []*unison.Text{unison.NewText(words, &unison.TextDecoration{Font: e.Font})}
				if width > 0 {
					rows = rows[0].BreakToWidth(width)
				}
			}
			r.broken[words] = rows
		}
		for i, row := range rows {
			height := max(row.Height(), lineHeight)
			end := start + len(row.Runes())
			if i == len(rows)-1 {
				end++ // The line feed, or the place after the last character.
			}
			if y+height > from && y < to {
				a.drawRow(gc, row, geom.NewRect(left, y, content.Width, height), start, end)
			}
			y += height
			start = end
		}
		if !more {
			break
		}
		line = len(text) - len(rest)
	}
	return true
}

// caretWidth is the width of unison's caret, which its field also leaves
// free on either side of the text for the caret to stand in.
const caretWidth = 1

// drawRow draws one row of a text area at box, with the part of the
// selection in it, or the caret where that is. The row holds the characters
// from start up to end; its line feed is one of them, and is not drawn.
func (a *TextArea) drawRow(gc *unison.Canvas, row *unison.Text, box geom.Rect, start, end int) {
	e := a.edit
	ink, scrolled := e.OnEditableInk, e.ScrollOffset().X
	baseline := box.Y + row.Baseline()
	selStart, selEnd := e.Selection()
	live := a.rest.seen.live
	runes := row.Runes()
	piece := func(from, to int, ink unison.Ink) *unison.Text {
		return unison.NewTextFromRunes(runes[from-start:min(to-start, len(runes))], &unison.TextDecoration{Font: e.Font, OnBackgroundInk: ink})
	}
	if live && selStart < selEnd && selStart < end && selEnd > start {
		left := box.X + scrolled
		from, to := max(selStart, start), min(selEnd, end)
		if from > start {
			before := piece(start, from, ink)
			before.Draw(gc, geom.NewPoint(left, baseline))
			left += before.Width()
		}
		lit := piece(from, to, e.OnSelectionInk)
		right := left + lit.Width()
		ground := geom.NewRect(left, box.Y, right-left, box.Height)
		gc.DrawRect(ground, e.SelectionInk.Paint(gc, ground, paintstyle.Fill))
		lit.Draw(gc, geom.NewPoint(left, baseline))
		if to < end {
			piece(to, end, ink).Draw(gc, geom.NewPoint(right, baseline))
		}
		return
	}
	row.AdjustDecorations(func(d *unison.TextDecoration) { d.OnBackgroundInk = ink })
	row.Draw(gc, geom.NewPoint(box.X+scrolled, baseline))
	if live && selStart == selEnd && selEnd >= start && selEnd < end && a.caretLit() {
		caret := geom.NewRect(box.X+piece(start, selEnd, ink).Width()+scrolled-caretWidth/2.0, box.Y, caretWidth, box.Height)
		gc.DrawRect(caret, ink.Paint(gc, caret, paintstyle.Fill))
	}
}

// caretLit is whether the blinking caret is shown now: on while it rests,
// and otherwise on and off by turns, starting from the last key, press or
// caret move. unison's field keeps its own answer to itself, and redraws
// once in every turn.
func (f *Field) caretLit() bool {
	return f.rest.resting || time.Since(f.rest.last)/f.edit.BlinkRate%2 == 0
}

// byteOfRune is where the nth character of a text starts in its bytes.
func byteOfRune(text string, n int) int {
	for at := range text {
		if n == 0 {
			return at
		}
		n--
	}
	return len(text)
}
