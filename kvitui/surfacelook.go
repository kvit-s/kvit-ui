package kvitui

import (
	"github.com/kvit-s/kvit-ui/kvitui/palette"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/paintstyle"
	"github.com/richardwilkes/unison/enums/pathop"
)

// The surfaces of a window in a system look. Their colours come through the
// theme (tokens.WindowsSurfaces and tokens.MacSurfaces); this file draws what
// differs in shape: the layer Windows sets a window's main content on, the
// lines between the parts of a window, cards, the shade behind a dialog,
// toasts and notices. A dialog is in dialoglook.go.

// drawRule draws a decorative line in r: the theme's border colour in Kvit's
// own look, and in a system look the system's separator, which takes on the
// ground it is drawn over.
func (u *UI) drawRule(p painter, r geom.Rect) {
	if l, ok := u.systemLook(); ok {
		p.fillTint(r, l.c.Divider.Color, float32(l.c.Divider.Share))
		return
	}
	p.fill(r, u.Theme.Tokens().Border)
}

// layered reports whether the look draws a window's main content as a layer
// above the header and the sidebar, whose edges are then the layer's.
func (u *UI) layered() bool {
	m, ok := u.lookMetrics()
	return ok && m.LayerRadius > 0
}

// onPanelGround reports whether the whole window is on the ground of a header
// and a sidebar, as an app's settings are in a system look.
func (w *Window) onPanelGround() bool {
	_, ok := w.ui.systemLook()
	return ok && w.settings
}

// layer is the box and the corner radius of the layer the window's body is on,
// in the coordinates of the window's content, in a look with layers. The
// layer's far edges are past the body's, where they are not drawn, and so are
// its near ones where there is nothing beside them. Beside a sidebar it has a
// round corner.
func (w *Window) layer() (box geom.Rect, radius float32, ok bool) {
	l, ok := w.ui.systemLook()
	if !ok || l.m.LayerRadius == 0 || w.body == nil || w.onPanelGround() {
		return geom.Rect{}, 0, false
	}
	hairline := float32(w.ui.Interface.Hairline())
	r := w.Content().ContentRect(true)
	box = w.stage.FrameRect()
	switch {
	case box.X > r.X:
		radius = l.px(l.m.LayerRadius)
	case box.Y > r.Y:
		box.X -= hairline
		box.Width += hairline
	default:
		box = box.Inset(geom.NewUniformInsets(-hairline))
	}
	box.Width += 2*radius + hairline
	box.Height += 2*radius + hairline
	return box, radius, true
}

// drawGround draws what is under everything in the window. That is the window's
// ground, except in a look with layers, where the header, the sidebar and the
// status bar are on the base and the body is on a layer above it, outlined
// where it meets the header and the sidebar.
func (w *Window) drawGround(p painter, r geom.Rect) {
	t := w.ui.Theme.Tokens()
	if w.onPanelGround() {
		p.fill(r, t.PanelBackground)
		return
	}
	layer, radius, ok := w.layer()
	if !ok {
		p.fill(r, t.WindowBackground)
		return
	}
	l, _ := w.ui.systemLook()
	p.fill(r, t.PanelBackground)
	p.gc.Save()
	p.gc.ClipRect(w.stage.FrameRect(), pathop.Intersect, false)
	p.round(layer, radius, t.WindowBackground)
	p.outlineTint(layer, radius, float32(w.ui.Interface.Hairline()), l.c.CardStroke)
	p.gc.Restore()
}

// drawShade draws the shade over what is behind a dialog.
func (s systemLook) drawShade(gc *unison.Canvas, r geom.Rect) {
	gc.DrawRect(r, Color(s.c.Smoke.Color).SetAlphaIntensity(float32(s.c.Smoke.Share)).Paint(gc, r, paintstyle.Fill))
}

// drawCardFace draws a card's ground and outline in r. One that can be pressed
// has the ground of a row under the pointer while the pointer is on it, and a
// chosen one is outlined in the accent, twice as thick.
func (s systemLook) drawCardFace(p painter, r geom.Rect, st choice) {
	radius, hairline := s.px(s.m.CardRadius), float32(s.ui.Interface.Hairline())
	p.round(r, radius, s.t.ListBackground)
	if over := s.subtle(st.enabled, st.pressed, st.hovered); over.Shown() {
		p.roundTint(r, radius, over.Color, float32(over.Share))
	}
	if st.chosen {
		p.outlineTint(r, radius, 2*hairline, s.c.Accent)
		return
	}
	p.outlineTint(r, radius, hairline, s.c.CardStroke)
}

// messageInk is the colour of the symbol of a toast or a notice of a tone: the
// system's own for it where the look has one, and the theme's otherwise.
func (s systemLook) messageInk(tone Tone) palette.Color {
	own := s.c.Accent
	switch tone {
	case ToneSuccess:
		own = s.c.Success
	case ToneWarning:
		own = s.c.Caution
	case ToneDanger:
		own = s.c.Critical
	}
	if s.c.Success.Shown() || tone == ToneNeutral || tone == ToneInfo {
		return s.solid(own)
	}
	return messageTone(tone, s.t)
}

// noticeGround is the ground of a notice of a tone: the look's own for it, or
// nothing for a look that draws every notice on a card's ground.
func (s systemLook) noticeGround(tone Tone) tokens.Tint {
	switch tone {
	case ToneSuccess:
		return s.c.Good
	case ToneWarning:
		return s.c.Wait
	case ToneDanger:
		return s.c.Stop
	}
	return s.c.Info
}

// drawNotice draws the ground and outline of a notice, or of a strip like one,
// in r.
func (s systemLook) drawNotice(p painter, r geom.Rect, tone Tone) {
	radius := s.px(s.m.CardRadius)
	if ground := s.noticeGround(tone); ground.Shown() {
		p.roundTint(r, radius, ground.Color, float32(ground.Share))
	} else {
		p.round(r, radius, s.t.ListBackground)
	}
	p.outlineTint(r, radius, float32(s.ui.Interface.Hairline()), s.c.CardStroke)
}

// drawEmptyBar draws a bar of data before its value is drawn over it: its
// ground and, in a system look, an outline, since the ground alone can hardly
// be told from a look's light cards. AppKit outlines the track of its progress
// bar in the same way.
func (u *UI) drawEmptyBar(p painter, r geom.Rect, radius float32) {
	t := u.Theme.Tokens()
	p.round(r, radius, t.ChipBackground)
	if u.look != LookKvit {
		p.outline(r, radius, float32(u.Interface.Hairline()), t.Border)
	}
}

// selectedText is the ground of selected text and the colour of its words,
// which is their own unless the look has one: Windows sets them in white on
// the accent.
func (u *UI) selectedText(own palette.Color) (ground, words palette.Color) {
	l, ok := u.systemLook()
	if !ok {
		return u.Theme.Tokens().SelectionActiveTint, own
	}
	if l.c.OnTextLit.Shown() {
		own = l.solid(l.c.OnTextLit)
	}
	return l.solid(l.c.TextLit), own
}
