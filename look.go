package kvitui

import (
	"runtime"

	"github.com/kvit-s/kvit-ui/palette"
	"github.com/kvit-s/kvit-ui/text"
	"github.com/kvit-s/kvit-ui/tokens"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/paintstyle"
	"github.com/richardwilkes/unison/enums/pathop"
)

// Look is how the components are drawn: in Kvit's own look, or in the look
// of a system, as Windows 11 or macOS draws its own controls. It is beside
// the Form, which says whose conventions the app follows; the look changes
// how a control is drawn and never what it does or says. docs/system-look-plan.md
// says what a look changes and what stays the theme's.
//
// Kvit's own look is the default, and an app that does not choose draws as
// it always has. Only the button, the text field and the switch have a
// system look so far; every other component draws in Kvit's own look in any
// look, with the system look's focus ring.
type Look int

const (
	// LookKvit is Kvit's own look.
	LookKvit Look = iota
	// LookWindows is Windows 11's look, as WinUI 3 draws its controls.
	LookWindows
	// LookMac is the Mac's look, as AppKit draws its controls.
	LookMac
)

// String is the look's name as the gallery shows it.
func (l Look) String() string {
	switch l {
	case LookWindows:
		return "Windows"
	case LookMac:
		return "macOS"
	}
	return "Kvit"
}

// SystemLook is the look of the system the app runs on: Windows' on Windows
// and the Mac's on a Mac. Linux has no look of its own yet, and keeps Kvit's
// until the owner decides which it draws in.
func SystemLook() Look {
	switch runtime.GOOS {
	case "windows":
		return LookWindows
	case "darwin":
		return LookMac
	}
	return LookKvit
}

// Look is the look the app's windows are drawn in now. Components read it at
// layout and draw time, as they read colours and sizes.
func (u *UI) Look() Look { return u.look }

// SetLook draws the app's windows in a look, and lays them out and draws them
// again. An app that wants the system's look sets SystemLook(); tests and the
// gallery set any look on any system.
func (u *UI) SetLook(l Look) {
	if l == u.look {
		return
	}
	u.look = l
	u.changed()
}

// systemLook is a system look's values in the current theme and interface
// size.
type systemLook struct {
	ui   *UI
	look Look
	m    tokens.LookMetrics
	c    tokens.LookColors
	t    tokens.Tokens
}

// systemLook returns the system look's values, or false in Kvit's own look.
func (u *UI) systemLook() (systemLook, bool) {
	t := u.Theme.Tokens()
	resolved := u.Theme.ResolvedTheme()
	switch u.look {
	case LookWindows:
		return systemLook{ui: u, look: LookWindows, m: tokens.WindowsMetrics(), c: tokens.WindowsColors(resolved, t), t: t}, true
	case LookMac:
		return systemLook{ui: u, look: LookMac, m: tokens.MacMetrics(), c: tokens.MacColors(resolved, t), t: t}, true
	}
	return systemLook{}, false
}

// px is a size of the look's, at the current interface size.
func (s systemLook) px(v int) float32 { return float32(s.ui.Interface.Px(v)) }

// family is the font a control's words are set in: the look's, unless the
// reader chose the chrome's family, which stays their choice in any look.
func (s systemLook) family() string {
	if f := s.ui.Interface.FontFamily(); f != "" {
		return f
	}
	return s.m.Family
}

// words is the style of a control's words in the look: its font, at its body
// size.
func (s systemLook) words(ink palette.Color) text.Style {
	return text.Style{Family: s.family(), Size: s.px(s.m.Text), Weight: text.Regular, Color: TextColor(ink)}
}

// solid is the colour a tint makes over the window's ground, for words and
// symbols, which are drawn in one colour.
func (s systemLook) solid(t tokens.Tint) palette.Color { return t.Over(s.t.WindowBackground) }

// controlWords is the style of the words on a button or a switch, and of what
// is typed in a field: the body role in the chrome's family in Kvit's own
// look, and the look's font and size in a system look.
func (u *UI) controlWords(ink palette.Color) text.Style {
	if s, ok := u.systemLook(); ok {
		return s.words(ink)
	}
	return u.Chrome(u.Size(RoleBody), text.Regular, ink)
}

// controlHeight is the height of a button and a text field in the look.
func (u *UI) controlHeight() float32 {
	if s, ok := u.systemLook(); ok {
		return s.px(s.m.ControlHeight)
	}
	return float32(u.Interface.ControlHeight())
}

// face is how a control's ground and outline are drawn in a system look.
type face struct {
	fill, stroke tokens.Tint
	// edge is the line along one edge drawn in another colour, at the top
	// when edgeTop is set and at the bottom otherwise.
	edge    tokens.Tint
	edgeTop bool
	// shadow is drawn under the control, a look's Shadow pixels lower.
	shadow tokens.Tint
}

// drawFace draws a control's ground and outline in r: the shadow, the
// ground, the outline a hairline wide, and the edge line, kept inside the
// rounded shape so it follows the corners. A look with a shadow draws the
// control that much shorter, with the shadow showing under it.
func (s systemLook) drawFace(p painter, r geom.Rect, radius float32, f face) {
	if s.m.Shadow > 0 {
		r.Height -= s.px(s.m.Shadow)
		if f.shadow.Shown() {
			below := r
			below.Y += s.px(s.m.Shadow)
			p.roundTint(below, radius, f.shadow.Color, float32(f.shadow.Share))
		}
	}
	if f.fill.Shown() {
		p.roundTint(r, radius, f.fill.Color, float32(f.fill.Share))
	}
	hairline := float32(s.ui.Interface.Hairline())
	if f.stroke.Shown() {
		p.outlineTint(r, radius, hairline, f.stroke)
	}
	if f.edge.Shown() {
		line := geom.NewRect(r.X, r.Bottom()-hairline, r.Width, hairline)
		if f.edgeTop {
			line.Y = r.Y
		}
		s.inShape(p.gc, r, radius, func() { p.fillTint(line, f.edge.Color, float32(f.edge.Share)) })
	}
}

// bezel is the part of r a control's ground is drawn in: all of it, less the
// shadow under it in a look that has one.
func (s systemLook) bezel(r geom.Rect) geom.Rect {
	r.Height -= s.px(s.m.Shadow)
	return r
}

// inShape runs draw clipped to a rounded rectangle.
func (s systemLook) inShape(gc *unison.Canvas, r geom.Rect, radius float32, draw func()) {
	path := unison.NewPath()
	path.RoundedRect(r, geom.NewSize(radius, radius))
	gc.Save()
	gc.ClipPath(path, pathop.Intersect, true)
	draw()
	gc.Restore()
}

// ringReach is how far the look's focus ring reaches outside the control.
func (s systemLook) ringReach() float32 { return s.px(s.m.FocusOuter + s.m.FocusInner) }

// drawRing draws the look's focus ring around box, a control's own box whose
// corners have the given radius: the inner stroke against the control's
// edge, and the outer one outside it.
func (s systemLook) drawRing(gc *unison.Canvas, box geom.Rect, radius float32) {
	stroke := func(r geom.Rect, rad, width float32, t tokens.Tint) {
		paint := Color(t.Color).SetAlphaIntensity(float32(t.Share)).Paint(gc, r, paintstyle.Stroke)
		paint.SetStrokeWidth(width)
		gc.DrawRoundedRect(r, geom.NewSize(rad, rad), paint)
	}
	inner, outer := s.px(s.m.FocusInner), s.px(s.m.FocusOuter)
	if s.m.FocusInner > 0 && s.c.FocusInner.Shown() {
		stroke(box.Inset(geom.NewUniformInsets(-inner/2)), radius+inner/2, inner, s.c.FocusInner)
	} else {
		inner = 0
	}
	grow := inner + outer/2
	stroke(box.Inset(geom.NewUniformInsets(-grow)), radius+grow, outer, s.c.FocusOuter)
}

// outlineTint strokes a rounded rectangle whose outer edge is r, in a tint.
func (p painter) outlineTint(r geom.Rect, radius, width float32, t tokens.Tint) {
	paint := Color(t.Color).SetAlphaIntensity(float32(t.Share)).Paint(p.gc, r, paintstyle.Stroke)
	paint.SetStrokeWidth(width)
	inner := max(0, radius-width/2)
	p.gc.DrawRoundedRect(r.Inset(geom.NewUniformInsets(width/2)), geom.NewSize(inner, inner), paint)
}
