package kvitui

import (
	"github.com/kvit-s/kvit-ui/kvitui/icons"
	"github.com/kvit-s/kvit-ui/kvitui/palette"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
)

// Tabs, symbol buttons and the buttons of a settings window in a system look.
// Windows marks the chosen one of a row with a short pill in the accent under
// its words, as its SelectorBar does, and fills a symbol button that is on
// with the accent, as its AppBarToggleButton. The Mac draws a grey ground
// under either, and no button on a bar in a colour of its own.

// choice is the state of one of a row of things a reader chooses among.
type choice struct {
	chosen, enabled, pressed, hovered bool
	// mark is the share of its width the accent mark is drawn with, which
	// grows as the thing is chosen; 0 is all of it.
	mark float32
}

// grown is the share of its width to draw the accent mark under one of a row
// with now, g being where it has got to.
func (s systemLook) grown(g *glide, p *unison.Panel, chosen bool) float32 {
	k, _ := s.ui.lookMotion()
	if !chosen {
		// It goes at once, and starts small the next time.
		*g = glide{at: float32(k.MarkFrom), want: float32(k.MarkFrom), begun: true, waiting: g.waiting}
		return 1
	}
	return g.to(s.ui, p, 1, k.Mark)
}

// drawUnderMark draws the accent mark along the bottom of box that Windows gives
// the chosen one of a row, at a share of its width, 0 for all of it.
func (s systemLook) drawUnderMark(p painter, box geom.Rect, enabled, pressed, hovered bool, share float32) {
	w, h := s.px(s.m.SegmentPillWidth), s.px(s.m.SegmentPillHeight)
	if share > 0 {
		w *= share
	}
	if w <= 0 || h <= 0 {
		return
	}
	pill := s.c.Accent
	switch {
	case !enabled:
		pill = s.c.AccentDisabled
	case pressed:
		pill = s.c.AccentPressed
	case hovered:
		pill = s.c.AccentHover
	}
	p.roundTint(geom.NewRect(box.X+(box.Width-w)/2, box.Bottom()-h, w, h), h/2, pill.Color, float32(pill.Share))
}

// subtle is the ground of something that has none at rest, under the pointer
// and while it is pressed.
func (s systemLook) subtle(enabled, pressed, hovered bool) tokens.Tint {
	switch {
	case !enabled:
	case pressed:
		return s.c.SubtlePressed
	case hovered:
		return s.c.SubtleHover
	}
	return tokens.Tint{}
}

// drawChoice draws what marks one of a row in box: the ground of the chosen
// one, or the pill under it, and with grounds set a faint ground under any of
// the others the pointer is on.
func (s systemLook) drawChoice(p painter, box geom.Rect, st choice, grounds bool) {
	ground := tokens.Tint{}
	if st.chosen {
		ground = s.c.Lit
	}
	if grounds && !ground.Shown() {
		ground = s.subtle(st.enabled, st.pressed, st.hovered)
	}
	if ground.Shown() {
		p.roundTint(box, s.px(s.m.Radius), ground.Color, float32(ground.Share))
	}
	if st.chosen && !s.c.Lit.Shown() {
		// Full strength on a disabled one too, as Microsoft's Pivot has it.
		s.drawUnderMark(p, box, true, st.pressed, st.hovered, st.mark)
	}
}

// litInk is the colour of what is drawn on the Lit ground.
func (s systemLook) litInk() palette.Color {
	if s.c.OnLit.Shown() {
		return s.solid(s.c.OnLit)
	}
	return s.t.TextPrimary
}

// choiceInk is the colour of the words of one of a row. Windows writes them
// all in the text colour, fainter under the pointer and fainter again while
// pressed; the Mac writes the ones not chosen in the secondary colour.
func (s systemLook) choiceInk(st choice) palette.Color {
	t := s.t
	switch {
	case !st.enabled:
		return t.TextDisabled
	case st.chosen && s.c.Lit.Shown():
		return s.litInk()
	case s.look == LookMac:
		return t.TextSecondary
	case st.pressed:
		return t.TextMuted
	case st.hovered:
		return t.TextSecondary
	}
	return t.TextPrimary
}

// drawLook draws a button whose whole label is a symbol, in r.
func (b *IconButton) drawLook(p painter, s systemLook, r geom.Rect) {
	c, t := s.c, s.t
	enabled := b.Enabled()
	radius := s.px(s.m.Radius)
	box := r
	ink := t.TextPrimary
	ground := s.subtle(enabled, b.pressed, b.hovered)
	switch {
	case b.Checked && c.Lit.Shown():
		ground, ink = c.Lit, s.litInk()
	case b.Checked:
		ground, ink = c.Accent, s.solid(c.OnAccent)
		switch {
		case !enabled:
			ground = c.AccentDisabled
		case b.pressed:
			ground = c.AccentPressed
		case b.hovered:
			ground = c.AccentHover
		}
		if b.pressed {
			ink = c.OnAccentPressed.Over(s.solid(ground))
		}
		if !enabled {
			ink = c.OnAccentDisabled.Over(s.solid(ground))
		}
	case b.Form == Ordinary:
		ground = tokens.Tint{}
		f := s.controlFace(enabled, b.pressed, b.hovered)
		f.fill = b.fade.to(b.ui, b.AsPanel(), b.grounding(false), f.fill)
		s.drawFace(p, r, radius, f)
		box = s.bezel(r)
	}
	switch {
	case b.Checked && (enabled || !c.Lit.Shown()):
	case !enabled:
		ink = t.TextDisabled
	case s.look == LookMac && b.Form == Quiet, b.pressed && s.look == LookWindows:
		ink = t.TextSecondary
	}
	if b.Checked || b.Form != Ordinary {
		if enabled && ground.Share < 1 {
			// The row the button is in shows through its ground, so its symbol
			// is in the colour of words there.
			ink = b.ui.wordInk(b.AsPanel(), ink)
		}
		ground = b.fade.to(b.ui, b.AsPanel(), b.grounding(b.Checked), ground)
	}
	if ground.Shown() {
		p.roundTint(r, radius, ground.Color, float32(ground.Share))
	}
	size := s.m.SymbolSize
	if b.Dense {
		size = s.m.FieldGlyph
	}
	if g, ok := icons.Glyph(b.symbol()); ok {
		drawGlyph(p.gc, b.ui, g, s.px(size), ink, box)
	}
}

// symbolButtonSize is the size of a symbol button in the look, or false in
// Kvit's own look.
func (b *IconButton) symbolButtonSize() (geom.Size, bool) {
	m, ok := b.ui.lookMetrics()
	if !ok {
		return geom.Size{}, false
	}
	px := func(v int) float32 { return float32(b.ui.Interface.Px(v)) }
	if b.tool {
		return geom.NewSize(px(m.ToolWidth), px(m.ToolHeight)), true
	}
	return geom.NewSize(px(m.SymbolButton), px(m.SymbolButton)), true
}
