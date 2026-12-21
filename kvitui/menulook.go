package kvitui

import (
	"math"

	"github.com/kvit-s/kvit-ui/kvitui/icons"
	"github.com/kvit-s/kvit-ui/kvitui/palette"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/pathop"
)

// A menu in a system look, drawn as the system draws its own: WinUI's menu
// flyout, or its combo box's list for the options of a select, and the Mac's
// menu. What a menu does is in menu.go and the same in every look.

// menuShape is a menu's sizes in a system look, at the interface size.
type menuShape struct {
	systemLook
	// edge is the space between the outline and the first and last lines,
	// and line a line's height.
	edge, line float32
	// insetX and insetY are how far the lit line's ground keeps from the
	// line's own box.
	insetX, insetY float32
	// pill says the chosen line is marked as a combo box marks it, by a mark
	// at its start and a ground of its own rather than by a tick.
	pill bool
}

// shape returns the menu's sizes in a system look, or false in Kvit's own.
func (m *menu) shape() (menuShape, bool) {
	l, ok := m.ui.systemLook()
	if !ok {
		return menuShape{}, false
	}
	k := l.m
	if m.list {
		return menuShape{systemLook: l, edge: l.px(k.ListEdge), line: l.px(k.ListLine), insetX: l.px(k.ListLineInsetX),
			insetY: l.px(k.MenuLineInsetY), pill: k.ListPillWidth > 0}, true
	}
	return menuShape{systemLook: l, edge: l.px(k.MenuEdge), line: l.px(k.MenuLine), insetX: l.px(k.MenuLineInsetX),
		insetY: l.px(k.MenuLineInsetY)}, true
}

// float implements floats: each submenu stands a little higher than the menu
// it opened from.
func (m *menu) float(l systemLook) surface {
	elevation := tokens.ElevationPopup
	for p := m.parent; p != nil; p = p.parent {
		elevation += tokens.ElevationSubmenu
	}
	return surface{radius: l.px(l.m.MenuRadius), elevation: elevation}
}

// passage implements moves.
func (m *menu) passage(k tokens.LookMotion) tokens.SurfaceMotion {
	switch {
	case m.list:
		return k.List
	case m.parent != nil:
		return k.Submenu
	}
	return k.Menu
}

// middle is the middle of the line a select's list opens from, its chosen
// one, or of the menu when none is.
func (m *menu) middle() float32 {
	for i, it := range m.items {
		if it.Checked || it.Radio {
			return m.lineBox(i).CenterY()
		}
	}
	return m.ContentRect(true).CenterY()
}

// markRoom is the width of the column before the words that holds a line's
// tick or symbol: none in a menu no line of which can show one, so that its
// words start where the system starts them.
func (m *menu) markRoom(l menuShape) float32 {
	for _, it := range m.items {
		if it.Symbol != "" || hasPicture(it.Picture) || it.Mixed || (it.Checked || it.Radio) && !l.pill ||
			it.Command != nil && it.Command.Checked != nil || it.TurnOn != "" {
			return l.px(l.m.MenuMark)
		}
	}
	return 0
}

// shortcutRole is the type role of the shortcuts: the Mac sets them at the
// size of the words.
func (l menuShape) shortcutRole() TypeRole {
	if l.look == LookMac {
		return RoleBody
	}
	return RoleCaption
}

// lookSize is the menu's size in a system look: as wide as its widest line
// needs, and no narrower than the system's least, or than the select whose
// options it lists.
func (m *menu) lookSize(l menuShape) geom.Size {
	w, h := l.px(l.m.MenuLeast), float32(0)
	if m.list && m.ownerWidth != nil {
		w = max(w, m.ownerWidth())
	}
	side := m.frameSide() + l.insetX + l.px(l.m.MenuPadding)
	mark := m.markRoom(l)
	for _, it := range m.items {
		h += m.lineHeight(it)
		if it.Separator {
			continue
		}
		words, _ := m.words(it, 0).Size()
		need := 2*side + mark + words
		if k := m.shortcutIn(it, l.shortcutRole(), l.t.TextSecondary); k != nil {
			kw, _ := k.Size()
			need += l.px(l.m.MenuGap) + kw
		} else if len(it.Items) > 0 {
			need += l.px(l.m.MenuGap) + l.px(l.m.MenuArrowRight)
		}
		w = max(w, float32(math.Ceil(float64(need))))
	}
	if h > m.maxInsideH() {
		// Room for the handle, clear of the words.
		w += float32(m.ui.Interface.SpaceWide())
	}
	return geom.NewSize(w, min(h, m.maxInsideH())+2*m.frame())
}

// lineInks are the colours of a line's words, of its tick or symbol, and of
// its shortcut or arrow.
func (l menuShape) lineInks(it MenuItem, lit bool) (words, mark, side palette.Color) {
	t := l.t
	if it.Disabled {
		return t.TextDisabled, t.TextDisabled, t.TextDisabled
	}
	if lit && l.c.OnMenuLit.Shown() {
		on := l.solid(l.c.OnMenuLit)
		return on, on, on
	}
	if it.Danger {
		red := l.solid(l.c.Critical)
		return red, red, t.TextSecondary
	}
	return t.TextPrimary, t.TextPrimary, t.TextSecondary
}

// drawLook draws the menu in a system look.
func (m *menu) drawLook(gc *unison.Canvas, l menuShape) {
	p := painterFor(gc, m.ui)
	l.drawSurface(gc, m.ContentRect(false), m.float(l.systemLook))
	v := m.viewRect()
	mark := m.markRoom(l)
	gc.Save()
	gc.ClipRect(v, pathop.Intersect, false)
	for i, it := range m.items {
		box := m.lineBox(i)
		if box.Bottom() <= v.Y || box.Y >= v.Bottom() {
			continue
		}
		if it.Separator {
			h, inset := float32(m.ui.Interface.Hairline()), l.px(l.m.MenuRuleInset)
			// On a whole pixel, so the line is drawn on one row.
			y := box.Y + float32(math.Floor(float64(box.Height-h)/2))
			p.fillTint(geom.NewRect(box.X+inset, y, max(0, box.Width-2*inset), h), l.c.Divider.Color, float32(l.c.Divider.Share))
			continue
		}
		m.drawLookLine(p, l, it, box, mark, i == m.lit)
	}
	gc.Restore()
	m.drawHandle(p)
}

// drawLookLine draws one line of the menu in box, its words after a column
// mark wide for its tick or symbol.
func (m *menu) drawLookLine(p painter, l menuShape, it MenuItem, box geom.Rect, mark float32, lit bool) {
	gc := p.gc
	ground := box.Inset(geom.NewSymmetricInsets(l.insetX, l.insetY))
	radius := l.px(l.m.MenuLineRadius)
	chosen := l.pill && it.Checked
	if lit || chosen {
		p.roundTint(ground, radius, l.c.MenuLit.Color, float32(l.c.MenuLit.Share))
	}
	if chosen {
		l.drawPill(p, ground)
	}
	if lit && m.keyed && m.sub == nil && l.m.FocusInner > 0 {
		// Windows rings the line a key lit, inside the line's own box, until
		// the keys go on to its submenu.
		reach := l.ringReach()
		l.drawRing(gc, box.Inset(geom.NewUniformInsets(reach)), radius)
	}
	pad := l.px(l.m.MenuPadding)
	words, inMark, side := l.lineInks(it, lit)
	m.drawLookMark(p, l, it, geom.NewRect(ground.X+pad, box.Y, mark, box.Height), inMark, lit)
	right := ground.Right() - pad
	if m.travel() > 0 {
		right -= float32(m.ui.Interface.SpaceWide())
	}
	if k := m.shortcutIn(it, l.shortcutRole(), side); k != nil {
		kw, kh := k.Size()
		k.Draw(gc, right-kw, box.Y+(box.Height-kh)/2)
		right -= kw + l.px(l.m.MenuGap)
	} else if len(it.Items) > 0 {
		s := l.px(l.m.MenuArrowRight)
		if g, ok := icons.Glyph("chevron-right"); ok {
			drawGlyph(gc, m.ui, g, s, side, geom.NewRect(right-s, box.Y+(box.Height-s)/2, s, s))
		}
		right -= s + l.px(l.m.MenuGap)
	}
	x := ground.X + pad + mark
	lay := m.wordsIn(it, max(1, right-x), words)
	_, h := lay.Size()
	lay.Draw(gc, x, box.Y+(box.Height-h)/2)
}

// drawListRow draws the ground of a row of a type-ahead's suggestions in box:
// the one the keyboard is on as a list marks its chosen option, and the one
// under the pointer as a menu marks its lit line. It reports whether the
// words are drawn in the colour of words on the accent.
func (s systemLook) drawListRow(p painter, box geom.Rect, chosen, hovered bool) (onAccent bool) {
	if !chosen && !hovered {
		return false
	}
	ground := box.Inset(geom.NewSymmetricInsets(s.px(s.m.ListLineInsetX), s.px(s.m.MenuLineInsetY)))
	lit := s.c.MenuLit
	if s.c.OnMenuLit.Shown() && !chosen {
		// The accent marks one row, the one the keyboard is on.
		lit = s.c.SubtleHover
	}
	p.roundTint(ground, s.px(s.m.MenuLineRadius), lit.Color, float32(lit.Share))
	if chosen {
		s.drawPill(p, ground)
	}
	return chosen && s.c.OnMenuLit.Shown()
}

// drawPill draws the accent mark at the start of a list's chosen option,
// whose ground is given, in a look that has one.
func (s systemLook) drawPill(p painter, ground geom.Rect) {
	if s.m.ListPillWidth == 0 {
		return
	}
	w, h := s.px(s.m.ListPillWidth), s.px(s.m.ListPillHeight)
	p.roundTint(geom.NewRect(ground.X, ground.Y+(ground.Height-h)/2, w, h), w/2, s.c.Accent.Color, float32(s.c.Accent.Share))
}

// drawLookMark draws a line's tick, bullet, dash, symbol or picture at the
// start of column, at the size a symbol has on the look's controls. ink is the
// colour of all but the picture.
func (m *menu) drawLookMark(p painter, l menuShape, it MenuItem, column geom.Rect, ink palette.Color, lit bool) {
	s := l.px(l.m.IconSize)
	at := geom.NewRect(column.X, column.Y+(column.Height-s)/2, s, s)
	symbol, size, picture := it.Symbol, s, it.Picture
	switch {
	case it.Checked && l.pill:
		// Marked by the pill, and keeps its own symbol.
	case it.Checked && it.Radio && !m.ui.Mac():
		// On whole pixels, so its two sides are drawn alike.
		d := float32(menuBullet.Of(m.ui))
		whole := func(v float32) float32 { return float32(math.Round(float64(v))) }
		p.round(geom.NewRect(whole(at.X+(s-d)/2), whole(at.Y+(s-d)/2), d, d), d/2, ink)
		return
	case it.Checked:
		symbol, size, picture = "check", l.px(l.m.MenuTick), nil
	case it.Mixed && m.ui.Mac():
		symbol, size, picture = "minus", l.px(l.m.MenuTick), nil
	case it.Mixed:
		return
	}
	if hasPicture(picture) {
		var beside func(palette.Color) palette.Color
		if lit && l.c.OnMenuLit.Shown() {
			beside = func(palette.Color) palette.Color { return l.solid(l.c.OnMenuLit) }
		}
		drawPicture(p.gc, m.ui, m.AsPanel(), picture, at, beside, it.Disabled)
		return
	}
	if symbol == "" {
		return
	}
	if g, ok := icons.Glyph(symbol); ok {
		drawGlyph(p.gc, m.ui, g, size, ink, at)
	}
}
