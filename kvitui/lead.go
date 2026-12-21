package kvitui

import (
	"github.com/kvit-s/kvit-ui/kvitui/palette"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/toolbox/v2/xreflect"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/blendmode"
	"github.com/richardwilkes/unison/enums/filtermode"
	"github.com/richardwilkes/unison/enums/mipmapmode"
	"github.com/richardwilkes/unison/enums/mod"
	"github.com/richardwilkes/unison/enums/role"
)

// disabledPictureOpacity is how much of a picture shows on a line that cannot
// act: a picture has its own colours, so it cannot take the disabled text
// colour as a symbol would.
const disabledPictureOpacity = 0.4

// swapLead puts p where old was: a panel the control draws before its words,
// which the pointer treats as part of the control. It is the control's first
// child, so whatever else the control holds, such as a badge, draws over it.
func (c *control) swapLead(old, p unison.Paneler) {
	if old != nil && old.AsPanel().Parent() == c.AsPanel() {
		old.AsPanel().RemoveFromParent()
	}
	if p != nil {
		c.AddChildAtIndex(p, 0)
		c.passPointer(p.AsPanel())
	}
	c.MarkForLayoutAndRedraw()
}

// passPointer makes p and every panel inside it, such as the one Sized holds,
// tell the control where the pointer is. unison tells only the panel under the
// pointer. A press needs nothing here: unison offers it to the panel's parents
// until one takes it, and the control does.
func (c *control) passPointer(p *unison.Panel) {
	here := func(where geom.Point) geom.Point { return c.PointFromRoot(p.PointToRoot(where)) }
	p.MouseEnterCallback = func(where geom.Point, mods mod.Modifiers) bool {
		return c.MouseEnterCallback(here(where), mods)
	}
	p.MouseMoveCallback = func(where geom.Point, mods mod.Modifiers) bool {
		return c.MouseMoveCallback(here(where), mods)
	}
	p.MouseExitCallback = func() bool { return c.MouseExitCallback() }
	p.UpdateCursorCallback = c.UpdateCursorCallback
	for _, child := range p.Children() {
		c.passPointer(child)
	}
}

// silenceLead takes a lead and everything inside it out of what a screen
// reader is told, so the control's name is all that is heard of it.
func silenceLead(p *unison.Panel) {
	p.Accessibility.Role = role.None
	for _, child := range p.Children() {
		silenceLead(child)
	}
}

// leadSize is the size a lead asks for, made smaller with its shape kept where
// it would not fit room.
func leadSize(lead *unison.Panel, room geom.Size) geom.Size {
	_, pref, _ := lead.Sizes(geom.Size{})
	if pref.Width <= room.Width && pref.Height <= room.Height {
		return pref
	}
	return fitted(geom.Rect{Size: room}, pref).Size
}

// fitted is the largest rectangle of natural's shape that fits box, centred in
// it, or box itself for a natural size that has no shape.
func fitted(box geom.Rect, natural geom.Size) geom.Rect {
	if natural.Width <= 0 || natural.Height <= 0 {
		return box
	}
	scale := min(box.Width/natural.Width, box.Height/natural.Height)
	w, h := natural.Width*scale, natural.Height*scale
	return geom.NewRect(box.X+(box.Width-w)/2, box.Y+(box.Height-h)/2, w, h)
}

// pictureSampling blends a picture's pixels when it is drawn at another size,
// which unison's default sampling does not, leaving a reduced picture jagged.
var pictureSampling = &unison.SamplingOptions{FilterMode: filtermode.Linear, MipMapMode: mipmapmode.Linear}

// InkPicture is a picture in one colour, such as another program's logo in
// black, for Option.Picture and MenuItem.Picture. Only the picture's shape is
// used: it is drawn in the ink's colour in the current theme, and in the colour
// of the words beside it where a system look gives them one colour whatever
// their ink, as Label and Icon are. That is white on the Mac look's lit menu
// line, and in a plain Select in a selected row whose list holds the keyboard.
// A Segmented draws it in the colour of its segment's words in every look, since
// that says which segment is chosen. nil is InkTextPrimary. A picture that is
// nil, or a loader's nil image, gives nil, which counts as no picture.
//
// It has to be what Picture is set to, not something another Drawable holds. An
// app that draws it itself, in a panel of its own, gets the picture as it was
// given; UI.WordInk is the colour to draw it in there.
func InkPicture(picture unison.Drawable, ink Ink) unison.Drawable {
	if !hasPicture(picture) {
		return nil
	}
	if ink == nil {
		ink = InkTextPrimary
	}
	return &inkPicture{Drawable: picture, ink: ink}
}

// inkPicture is a picture drawPicture draws in one colour.
type inkPicture struct {
	unison.Drawable
	ink Ink
}

// drawPicture draws a picture fitted inside box with its shape kept, on whole
// pixels of the window, and dimmed when dim is set. A picture is drawn with no
// paint, since a paint would replace an SVG's own colours with one. One in a
// single ink is drawn in that ink, or in what beside makes of its colour, for a
// place whose words may have a colour of their own; nil leaves the ink's.
func drawPicture(gc *unison.Canvas, ui *UI, owner *unison.Panel, picture unison.Drawable, box geom.Rect, beside func(own palette.Color) palette.Color, dim bool) {
	if dim {
		gc.SaveWithOpacity(disabledPictureOpacity)
		defer gc.Restore()
	}
	if one, ok := picture.(*inkPicture); ok {
		c := one.ink.Of(ui)
		if beside != nil {
			c = beside(c)
		}
		// What is drawn until Restore keeps its shape and takes the colour,
		// whether it is an SVG, an image or a drawing of the app's own.
		paint := unison.NewPaint()
		paint.SetColorFilter(unison.NewBlendColorFilter(Color(c), blendmode.SrcIn))
		gc.SaveLayer(paint)
		defer gc.Restore()
	}
	picture.DrawInRect(gc, toWholePixels(owner, fitted(box, picture.LogicalSize())), pictureSampling, nil)
}

// pictureSize is the side of the square an option's picture is fitted inside
// before the words of a closed control, the size a symbol has there, and the
// gap between it and the words. In a system look both are the system's, except
// with own set, for a control that is Kvit's own in every look.
func (u *UI) pictureSize(own bool) (side, gap float32) {
	if l, ok := u.systemLook(); ok && !own {
		return l.px(l.m.IconSize), l.px(l.m.IconGap)
	}
	m := u.Interface
	return float32(m.IconSizeSmall()), float32(m.SpaceNear())
}

// hasPicture reports whether a picture is there to draw. A loader's nil image
// in the interface counts as none.
func hasPicture(picture unison.Drawable) bool { return !xreflect.IsNil(picture) }
