package kvitui

import (
	"github.com/kvit-s/kvit-ui/kvitui/icons"
	"github.com/kvit-s/kvit-ui/kvitui/palette"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
)

// Rows in a system look: how a list, a table, a tree and the sidebar mark the
// row that is selected, the one under the pointer and the one the keyboard is
// on, as the system marks them. Windows draws a rounded ground a little
// inside the row, with a mark in the accent at its start on a selected one.
// The Mac fills a selected row with the accent and sets its words in white
// while the list holds the keyboard, and in grey while it does not, and draws
// nothing under the pointer.

// rowState is what a row is marked for.
type rowState struct {
	selected, hovered, pressed bool
	// held says the row's list holds the keyboard.
	held bool
	// above and below say the rows beside it are selected too, which the Mac
	// draws as one ground.
	above, below bool
}

// rowWords is the colour of what a row shows, where its ground is one that
// words take a colour of their own on; nothing on any other row.
func (s systemLook) rowWords(st rowState) tokens.Tint {
	switch {
	case !st.selected:
		return tokens.Tint{}
	case st.held:
		return s.c.OnRowLit
	}
	return s.c.OnRowRest
}

// rowTint is the ground of a row in a state. Windows makes a selected row's
// ground fainter under the pointer, and a pressed row's the one a selected row
// has under the pointer.
func (s systemLook) rowTint(st rowState) tokens.Tint {
	c := s.c
	switch {
	case st.selected:
		ground := c.RowRest
		if st.held {
			ground = c.RowLit
		}
		if st.hovered && !st.pressed && c.RowHover.Shown() && !s.rowWords(st).Shown() {
			ground = c.SubtlePressed
		}
		return ground
	case st.pressed:
		return c.SubtlePressed
	case st.hovered:
		return c.RowHover
	}
	return tokens.Tint{}
}

// rowGround is the part of a row its ground is drawn in.
func (s systemLook) rowGround(row geom.Rect) geom.Rect {
	return row.Inset(geom.NewSymmetricInsets(s.px(s.m.RowInsetX), s.px(s.m.RowInsetY)))
}

// drawRow draws a row's ground in the part of the row it takes, and the mark
// of a selected row in a look that has one.
func (s systemLook) drawRow(p painter, ground geom.Rect, st rowState) {
	tint := s.rowTint(st)
	if !tint.Shown() {
		return
	}
	radius := s.px(s.m.RowRadius)
	p.roundTint(ground, radius, tint.Color, float32(tint.Share))
	if !st.selected {
		return
	}
	if s.m.RowInsetY == 0 && tint.Share == 1 {
		// Selected rows one above the other are one ground, its corners
		// square where they meet.
		if st.above {
			p.fill(geom.NewRect(ground.X, ground.Y, ground.Width, radius), tint.Color)
		}
		if st.below {
			p.fill(geom.NewRect(ground.X, ground.Bottom()-radius, ground.Width, radius), tint.Color)
		}
	}
	if !s.rowWords(st).Shown() {
		s.drawRowMark(p, ground, st.pressed)
	}
}

// drawRowMark draws the accent mark at the start of a selected row, in a look
// that has one: shorter while the row is pressed, and longer in a row much
// taller than one line.
func (s systemLook) drawRowMark(p painter, ground geom.Rect, pressed bool) {
	if s.m.ListPillWidth > 0 {
		s.drawMark(p, s.rowMark(ground, pressed))
	}
}

// rowMark is where that mark is.
func (s systemLook) rowMark(ground geom.Rect, pressed bool) geom.Rect {
	least := s.px(s.m.ListPillHeight)
	h := max(least, ground.Height-s.px(s.m.Row-2*s.m.RowInsetY))
	if pressed {
		h -= least - s.px(s.m.ListPillPressed)
	}
	return markAt(ground, s.px(s.m.ListPillWidth), min(h, ground.Height))
}

// markAt is a mark of a size at the start of a row's ground, halfway down it.
func markAt(ground geom.Rect, w, h float32) geom.Rect {
	return geom.NewRect(ground.X, ground.Y+(ground.Height-h)/2, w, h)
}

// drawMark draws an accent mark.
func (s systemLook) drawMark(p painter, r geom.Rect) {
	p.roundTint(r, r.Width/2, s.c.Accent.Color, float32(s.c.Accent.Share))
}

// rowRing is the box the focus ring goes round on the row the keyboard is on,
// so that the ring stays inside the row: a pixel inside the row on Windows,
// as FocusVisualMargin puts it, and inside the ground on the Mac.
func (s systemLook) rowRing(row, ground geom.Rect) geom.Rect {
	reach := s.ringReach()
	if s.m.FocusInner > 0 {
		return row.Inset(geom.NewUniformInsets(reach + float32(s.ui.Interface.Hairline())))
	}
	return ground.Inset(geom.NewUniformInsets(reach))
}

// drawRowRing draws the ring of the row the keyboard is on. On the Mac the
// accent under a selected row says the list holds the keyboard, so a row that
// is the only one selected has no ring, except in the high-contrast theme,
// whose accent is under a selected row either way. Around a row on the accent
// or on the grey of a list without the keyboard, the Mac's ring is in the
// colour of the words, since its own is the accent.
func (s systemLook) drawRowRing(p painter, row, ground geom.Rect, st rowState, only bool) {
	words := s.rowWords(st)
	if words.Shown() && st.held && only && s.c.RowLit != s.c.RowRest {
		return
	}
	radius := s.px(s.m.RowRadius)
	if !words.Shown() || s.m.FocusInner > 0 {
		s.drawRing(p.gc, s.rowRing(row, ground), radius)
		return
	}
	// A hairline in from the ground's edge, so the ground is seen around it.
	hair := float32(s.ui.Interface.Hairline())
	p.outlineTint(ground.Inset(geom.NewUniformInsets(hair)), radius-hair, float32(s.ui.Interface.FocusRingWidth()), words)
}

// rowArrow draws the arrow that opens and closes a row holding others, in the
// middle of box: to the right while it is closed and down while it is open.
func (s systemLook) rowArrow(gc *unison.Canvas, box geom.Rect, size int, open bool, ink palette.Color) {
	name := "chevron-right"
	if open {
		name = "chevron-down"
	}
	if g, ok := icons.Glyph(name); ok {
		drawGlyph(gc, s.ui, g, s.px(size), ink, box)
	}
}

// rowed is a panel that draws the ground of a row in a system look, and whose
// children draw their words in the colour of words on it: ListRow, and the
// panel a table's cells are drawn in.
type rowed interface {
	rowState() rowState
}

// onRow is the colour of words on the row a panel is in, where that row's
// ground is one that words take a colour of their own on, as they do on a
// selected row on the Mac. It looks no further up than a control with a ground
// of its own. held says the row's list holds the keyboard, so the
// ground is the accent, on which a mark in a colour of its own may not show.
func (u *UI) onRow(p *unison.Panel) (words palette.Color, held, ok bool) {
	if u.look == LookKvit {
		return palette.Color{}, false, false
	}
	if st, in := stateOfRow(p); in && st.selected {
		l, _ := u.systemLook()
		t := l.rowWords(st)
		return l.solid(t), st.held, t.Shown()
	}
	return palette.Color{}, false, false
}

// onTint reports whether what a panel stands on has the ground of a row or a
// card under the pointer, or of a row the keyboard is on.
func (u *UI) onTint(p *unison.Panel) bool {
	row, face := u.standsOn(p)
	return row || face != nil && face.faceTint().Shown()
}

// standsOn is what a panel stands on: a row with the ground of one under the
// pointer or with the keyboard, or else the face of a card. On a selected row
// and in a control, which have grounds of their own, it is neither. A row that
// is not marked has no ground, and lets that of a card it is on through.
func (u *UI) standsOn(p *unison.Panel) (tintedRow bool, face faced) {
	for q := p.Parent(); q != nil; q = q.Parent() {
		switch on := q.Self.(type) {
		case rowed:
			if st := on.rowState(); st.selected {
				return false, nil
			} else if u.rowTinted(st) {
				return true, nil
			}
			if stamps, ok := on.(*stampRow); ok {
				q = stamps.on
			}
		case faced:
			return false, on
		case *Link:
		case ringed:
			return false, nil
		}
	}
	return false, nil
}

// layersRounded is how much nearer to the words on it a ground of several tints
// may be on the screen, which rounds each of them to one of 256 levels, than it
// is worked out to be: about one level.
const layersRounded = 0.01

// inkOnFace is the colour of a mark's words where the mark, whose ground is
// tint, may be on a card: their own, or while the card is under the pointer or
// held down, the nearest shade of it that can be read there. The words of marks
// are chosen for every other ground (markGrounds). A card held down on the Mac
// is deeper than those, and words chosen for it as well would be stronger at
// rest for the sake of a moment. In the high-contrast theme a mark has the
// window's black under it wherever it is.
func (u *UI) inkOnFace(p *unison.Panel, ink palette.Color, tint func() tokens.Tint) palette.Color {
	if u.Theme.ResolvedTheme() == tokens.HighContrast {
		return ink
	}
	if _, face := u.standsOn(p); face != nil {
		if over := face.faceTint(); over.Shown() {
			ground := tint().Over(over.Over(u.Theme.Tokens().ListBackground))
			return tokens.Readable(ink, tokens.Tint{Color: ink, Share: layersRounded}.Over(ground))
		}
	}
	return ink
}

// rowTinted reports whether a row that is not selected has a ground for the
// state it is in. The Mac look gives one under the pointer none.
func (u *UI) rowTinted(st rowState) bool {
	if l, ok := u.systemLook(); ok {
		return l.rowTint(st).Shown()
	}
	return st.hovered
}

// stateOfRow is the state of the row a panel is in, looking no further up than
// a control. A link has no ground, so what stands before its words is on the
// row as they are.
func stateOfRow(p *unison.Panel) (rowState, bool) {
	for q := p.Parent(); q != nil; q = q.Parent() {
		if row, ok := q.Self.(rowed); ok {
			return row.rowState(), true
		}
		if _, ok := q.Self.(*Link); ok {
			continue
		}
		if _, ok := q.Self.(ringed); ok {
			break
		}
	}
	return rowState{}, false
}

// WordInk is the colour words with an ink of their own have where a panel
// stands, for a panel an app draws itself, such as a logo in one colour: read
// it each time the panel is drawn, as an Ink is. It is the ink's own colour,
// except in a selected row of a list whose words the system look sets in one
// colour whatever their ink, as Label and Icon follow it there: white in the
// Mac look while the list holds the keyboard, whose ground is then the accent.
// Inside a control with a ground of its own, such as a button in that row, and
// in a place of the sidebar, it is the ink's own. nil is InkTextPrimary.
func (u *UI) WordInk(p unison.Paneler, own Ink) palette.Color {
	if own == nil {
		own = InkTextPrimary
	}
	return u.wordInk(p.AsPanel(), own.Of(u))
}

// wordInk is the colour a panel draws words or a symbol in: its own, or that
// of words on the row it is in.
func (u *UI) wordInk(p *unison.Panel, own palette.Color) palette.Color {
	if c, _, ok := u.onRow(p); ok {
		return c
	}
	return own
}

// markInk is the colour a panel draws a mark in, such as a dot: its own,
// which says what state it stands for, except on the accent, where the mark
// is drawn as the words are and its shape is left to say it.
func (u *UI) markInk(p *unison.Panel, own palette.Color) palette.Color {
	if c, held, ok := u.onRow(p); ok && held {
		return c
	}
	return own
}

// chipGround draws the window's ground under a chip, a chip button or a tag on
// a row whose ground is dark or the accent, since the mark's own ground lets
// what is below show through. In the high-contrast theme it does so everywhere:
// a selected row there is a strong blue in every look, over which words in a
// tone could not be read.
func (u *UI) chipGround(p painter, panel *unison.Panel, r geom.Rect, radius float32) {
	if _, _, ok := u.onRow(panel); ok || u.Theme.ResolvedTheme() == tokens.HighContrast {
		p.round(r, radius, u.Theme.Tokens().WindowBackground)
	}
}

// stampRow is the row a table's cells are drawn in. The cells are drawn by a
// few panels used again for every cell, which sit in it so that they find the
// state of the row they are drawn on as the parts of a ListRow do.
type stampRow struct {
	unison.Panel
	// on is the panel the cells are drawn in, which the row is not a child of.
	on    *unison.Panel
	state rowState
}

func newStampRow(on *unison.Panel) *stampRow {
	s := &stampRow{on: on}
	s.Self = s
	return s
}

func (s *stampRow) rowState() rowState { return s.state }

// keyboardIn reports whether the keyboard is in the list a row is in: on the
// row or something inside it, on a row beside it, or on a panel they are all
// inside, such as a list that moves a cursor of its own over its rows. It is
// not while the window is behind another.
func keyboardIn(row *unison.Panel) bool {
	w := row.Window()
	if w == nil || !w.Focused() {
		return false
	}
	focus := w.CurrentFocus()
	for p := focus; p != nil; p = p.Parent() {
		if _, ok := p.Self.(rowed); ok {
			return p.Parent() == row.Parent()
		}
	}
	for p := row.Parent(); p != nil; p = p.Parent() {
		if p == focus {
			return true
		}
	}
	return false
}
