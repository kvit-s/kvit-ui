package kvitui

import (
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/blur"
	"github.com/richardwilkes/unison/enums/paintstyle"
	"github.com/richardwilkes/unison/enums/pathop"
)

// The surfaces that stand above a window in a system look: menus, popovers,
// hover cards, tooltips and toasts, drawn with the system's corners, outline
// and shadow on the theme's popup colour, which a look replaces with its own
// (tokens.WindowsSurfaces). A dialog has its shape here and its grounds in
// dialoglook.go.

// floats is a surface shown in a window's popup layer that a system look
// draws with a shadow. float gives its shape and how high it stands.
type floats interface {
	float(l systemLook) surface
}

// surface is the shape of something standing above the window: the radius of
// its corners, and its elevation in the units tokens.WindowsShadow takes.
type surface struct {
	radius    float32
	elevation int
	// joined is the side of the surface that lies against what it opened
	// from, whose corners are square.
	joined joinedSide
}

// joinedSide is a side of a surface.
type joinedSide int

const (
	joinedNone joinedSide = iota
	joinedTop
	joinedBottom
)

// popoverSurface is the shape of a popover, a hover card and a tip.
func (s systemLook) popoverSurface() surface {
	return surface{radius: s.px(s.m.PopoverRadius), elevation: tokens.ElevationPopup}
}

// path is the surface's outline in a box.
func (f surface) path(r geom.Rect) *unison.Path {
	path := unison.NewPath()
	path.RoundedRect(r, geom.NewSize(f.radius, f.radius))
	if f.joined != joinedNone {
		half := geom.NewRect(r.X, r.Y, r.Width, r.Height/2)
		if f.joined == joinedBottom {
			half.Y += half.Height
		}
		square := unison.NewPath()
		square.Rect(half)
		path.Union(square)
	}
	return path
}

// drawSurface draws the ground and the outline of a surface in r.
func (s systemLook) drawSurface(gc *unison.Canvas, r geom.Rect, f surface) {
	gc.DrawPath(f.path(r), Color(s.t.PopupBackground).Paint(gc, r, paintstyle.Fill))
	line := float32(s.ui.Interface.Hairline())
	stroke := s.c.SurfaceStroke
	paint := Color(stroke.Color).SetAlphaIntensity(float32(stroke.Share)).Paint(gc, r, paintstyle.Stroke)
	paint.SetStrokeWidth(line)
	inner := f
	inner.radius = max(0, f.radius-line/2)
	gc.DrawPath(inner.path(r.Inset(geom.NewUniformInsets(line/2))), paint)
}

// shapeOf is the shape of a popup's panel in the look drawn. In Kvit's own look
// no surface has a shadow, and a menu and a tooltip have a control's corners
// and the others a card's.
func (u *UI) shapeOf(p *unison.Panel) surface {
	if l, ok := u.systemLook(); ok {
		if f, ok := p.Self.(floats); ok {
			return f.float(l)
		}
		return surface{}
	}
	switch p.Self.(type) {
	case *menu, *tooltipPanel:
		return surface{radius: float32(u.Interface.RadiusControl())}
	}
	return surface{radius: float32(u.Interface.RadiusCard())}
}

// drawSurfaceOf draws the ground and the outline of a surface in r, in the look
// drawn.
func (u *UI) drawSurfaceOf(gc *unison.Canvas, r geom.Rect, f surface) {
	if l, ok := u.systemLook(); ok {
		l.drawSurface(gc, r, f)
		return
	}
	drawRounded(gc, u, r, f.radius)
}

// shadows are the shadows under a surface at an elevation: none in the
// high-contrast theme, where the outline alone marks the surface.
func (s systemLook) shadows(elevation int) []tokens.Shadow {
	if s.theme == tokens.HighContrast {
		return nil
	}
	if s.look == LookMac {
		return tokens.MacShadow(elevation, s.theme == tokens.Dark)
	}
	return tokens.WindowsShadow(elevation, s.theme == tokens.Dark)
}

// shadowSigmas is how many standard deviations of the blur a shadow's Blur
// is, the distance past the edge at which a blur has faded out.
const shadowSigmas = 3

// drawShadow draws the shadows of a surface in r, outside the surface alone,
// since they are drawn after it.
func (s systemLook) drawShadow(gc *unison.Canvas, r geom.Rect, f surface) {
	shadows := s.shadows(f.elevation)
	if len(shadows) == 0 {
		return
	}
	scale := float32(s.ui.Interface.Scale())
	gc.Save()
	gc.ClipPath(f.path(r), pathop.Difference, true)
	for _, shadow := range shadows {
		below := r
		below.Y += float32(shadow.Drop) * scale
		paint := unison.Black.SetAlphaIntensity(float32(shadow.Share)).Paint(gc, below, paintstyle.Fill)
		paint.SetMaskFilter(unison.NewBlurMaskFilter(blur.Normal, float32(shadow.Blur)*scale/shadowSigmas, true))
		gc.DrawPath(f.path(below), paint)
	}
	gc.Restore()
}

// drawShadows draws the shadows of the window's popups in a system look. A
// panel's drawing is clipped to its box, so the window's content draws them,
// over everything in it and around the popups: each popup's shadow lies on
// what is below the popup, and not on the popups above it.
func (w *Window) drawShadows(gc *unison.Canvas) {
	l, ok := w.ui.systemLook()
	if !ok {
		return
	}
	// The popups on their way in or out, and those above them, are drawn after
	// this, each with its own shadow.
	popups := w.popups[:w.lowest()]
	for i, p := range popups {
		f, ok := p.Panel.AsPanel().Self.(floats)
		if !ok {
			continue
		}
		gc.Save()
		for _, above := range popups[i+1:] {
			r := above.Panel.AsPanel().FrameRect()
			if a, ok := above.Panel.AsPanel().Self.(floats); ok {
				gc.ClipPath(a.float(l).path(r), pathop.Difference, true)
			} else {
				gc.ClipRect(r, pathop.Difference, false)
			}
		}
		l.drawShadow(gc, p.Panel.AsPanel().FrameRect(), f.float(l))
		gc.Restore()
	}
}

// surfacePadding is the space inside a floating surface's edge: the look's
// in a system look, and own in Kvit's.
type surfacePadding struct {
	ui  *UI
	own Measure
}

func (b surfacePadding) Insets() geom.Insets {
	if l, ok := b.ui.systemLook(); ok {
		return l.edges(l.m.PopoverPadding)
	}
	return padding{b.ui, b.own}.Insets()
}

func (b surfacePadding) Draw(*unison.Canvas, geom.Rect) {}

// edges are a look's four edges as insets, at the interface size.
func (s systemLook) edges(e tokens.Edges) geom.Insets {
	return geom.Insets{Top: s.px(e.Top), Left: s.px(e.Left), Bottom: s.px(e.Bottom), Right: s.px(e.Right)}
}
