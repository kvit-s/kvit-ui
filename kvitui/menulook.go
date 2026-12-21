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

// markRoom is the width before the words for a line's tick and its symbol or
// picture: none in a menu no line of which can show one, so that its words start
// where the system starts them, and two columns in one that keeps marks apart.
func (m *menu) markRoom(l menuShape) float32 {
	for _, it := range m.items {
		if it.Symbol != "" || hasPicture(it.Picture) || it.Mixed || (it.Checked || it.Radio) && !l.pill ||
			it.Command != nil && it.Command.Checked != nil || it.TurnOn != "" {
			return m.marksRoom() + l.px(l.m.MenuMark)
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
	mark, endMarks := m.markRoom(l), m.endMarkWidth()
	for _, it := range m.items {
		h += m.lineHeight(it)
		if it.Separator {
			continue
		}
		need := 2*side + mark + m.wordsWidth(it)
		if k := m.shortcutIn(it, l.shortcutRole(), l.t.TextSecondary); k != nil {
			kw, _ := k.Size()
			need += l.px(l.m.MenuGap) + kw
		} else if len(it.Items) > 0 {
			need += l.px(l.m.MenuGap) + l.px(l.m.MenuArrowRight)
		} else if it.endMark != "" {
			need += l.px(l.m.MenuGap) + endMarks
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
// its shortcut or arrow. filled says the line has the lit line's ground.
func (l menuShape) lineInks(it MenuItem, filled bool) (words, mark, side palette.Color) {
	t := l.t
	if it.Disabled {
		return t.TextDisabled, t.TextDisabled, t.TextDisabled
	}
	if filled && l.c.OnMenuLit.Shown() {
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
	mark, marks, endMarks := m.markRoom(l), m.marksRoom(), m.endMarkWidth()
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
		m.drawLookLine(p, l, i, box, mark, marks, endMarks)
	}
	gc.Restore()
	m.drawHandle(p)
}

// drawLookLine draws line i of the menu in box, its words after the room mark
// wide for its tick and its symbol or picture, of which the first marks is the
// tick's alone, and before a column endMarks wide for a mark at its end.
func (m *menu) drawLookLine(p painter, l menuShape, i int, box geom.Rect, mark, marks, endMarks float32) {
	gc, it, lit := p.gc, m.items[i], i == m.lit
	ground := box.Inset(geom.NewSymmetricInsets(l.insetX, l.insetY))
	radius := l.px(l.m.MenuLineRadius)
	chosen := l.pill && it.Checked
	// The chosen line has the lit line's ground, so what is on it is drawn as on
	// the lit line, in the colour of words on the accent where that is the ground.
	filled := lit || chosen
	onAccent := filled && l.c.OnMenuLit.Shown()
	if filled {
		p.roundTint(ground, radius, l.c.MenuLit.Color, float32(l.c.MenuLit.Share))
	}
	if chosen {
		pill := l.c.Accent
		if onAccent {
			// On the accent the pill is all that tells the chosen line from the
			// lit one, and one in the accent would not show.
			pill = l.c.OnMenuLit
		}
		l.drawPill(p, ground, pill)
	}
	if lit && m.keyed && m.sub == nil && l.m.FocusInner > 0 {
		// Windows rings the line a key lit, inside the line's own box, until
		// the keys go on to its submenu.
		reach := l.ringReach()
		l.drawRing(gc, box.Inset(geom.NewUniformInsets(reach)), radius)
	}
	pad := l.px(l.m.MenuPadding)
	words, inMark, side := l.lineInks(it, filled)
	m.drawLookMark(p, l, it, geom.NewRect(ground.X+pad, box.Y, mark, box.Height), marks, inMark, onAccent)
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
	} else if it.endMark != "" {
		m.drawEndMark(p, i, box, right, endMarks, onAccent)
		right -= endMarks + l.px(l.m.MenuGap)
	}
	x := ground.X + pad + mark
	m.drawWords(gc, i, box, x, right-x, words)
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
		s.drawPill(p, ground, s.c.Accent)
	}
	return chosen && s.c.OnMenuLit.Shown()
}

// drawPill draws the mark at the start of a list's chosen option, whose ground
// is given, in a look that has one: in the accent, except on it.
func (s systemLook) drawPill(p painter, ground geom.Rect, ink tokens.Tint) {
	if s.m.ListPillWidth == 0 {
		return
	}
	w, h := s.px(s.m.ListPillWidth), s.px(s.m.ListPillHeight)
	p.roundTint(geom.NewRect(ground.X, ground.Y+(ground.Height-h)/2, w, h), w/2, ink.Color, float32(ink.Share))
}

// drawLookMark draws a line's tick, bullet or dash at the start of column, and
// its symbol or picture marks further along, or in the mark's place where that is
// 0. Each is the size it has on the look's controls. ink is the colour of all but
// the picture, and onAccent says the line is on the accent.
func (m *menu) drawLookMark(p painter, l menuShape, it MenuItem, column geom.Rect, marks float32, ink palette.Color, onAccent bool) {
	s := l.px(l.m.IconSize)
	at := geom.NewRect(column.X, column.Y+(column.Height-s)/2, s, s)
	// The chosen line of a list with a pill is marked by that alone.
	if !(l.pill && it.Checked) {
		if mark, bullet := m.stateMark(it); bullet {
			m.drawBullet(p, at, ink)
		} else if g, ok := icons.Glyph(mark); ok {
			drawGlyph(p.gc, m.ui, g, l.px(l.m.MenuTick), ink, at)
		}
		if marks == 0 && (it.Checked || it.Mixed) {
			return
		}
	}
	at.X += marks
	if hasPicture(it.Picture) {
		var beside func(palette.Color) palette.Color
		if onAccent {
			beside = func(palette.Color) palette.Color { return l.solid(l.c.OnMenuLit) }
		}
		drawPicture(p.gc, m.ui, m.AsPanel(), it.Picture, at, beside, it.Disabled)
		return
	}
	if g, ok := icons.Glyph(it.Symbol); ok {
		drawGlyph(p.gc, m.ui, g, s, ink, at)
	}
}
