package kvitui

import (
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/paintstyle"
)

// A dialog in a system look. Windows sets the title and the content on a
// lighter ground above the buttons, which share the dialog's width equally
// (WinUI's ContentDialog); the Mac has one ground, and its buttons are as wide
// as their words. Which buttons there are and their order are the form's, in
// every look.

// float implements floats.
func (d *Dialog) float(l systemLook) surface { return l.dialogSurface() }

// passage implements moves.
func (d *Dialog) passage(m tokens.LookMotion) tokens.SurfaceMotion { return m.Dialog }

// dialogSurface is the shape of a dialog.
func (s systemLook) dialogSurface() surface {
	return surface{radius: s.px(s.m.DialogRadius), elevation: tokens.ElevationDialog}
}

// drawDialog draws a dialog's ground and outline in r. strip is where the part
// holding the buttons starts, or 0 for a dialog with none.
func (s systemLook) drawDialog(gc *unison.Canvas, r geom.Rect, strip float32) {
	p, f := painterFor(gc, s.ui), s.dialogSurface()
	hairline := float32(s.ui.Interface.Hairline())
	p.roundTint(r, f.radius, s.c.Dialog.Color, float32(s.c.Dialog.Share))
	if top := s.c.DialogTop; top.Shown() {
		above := r
		if strip > 0 {
			above.Height = strip - r.Y
		}
		s.inShape(gc, r, f.radius, func() {
			p.fillTint(above, top.Color, float32(top.Share))
			if strip > 0 {
				p.fillTint(geom.NewRect(r.X, strip-hairline, r.Width, hairline), s.c.CardStroke.Color, float32(s.c.CardStroke.Share))
			}
		})
	}
	p.outlineTint(r, f.radius, hairline, s.c.DialogStroke)
}

// drawFloatingCard draws the card of a FloatingView in r: the main content's
// ground with a dialog's corners, outline and shadow.
func (s systemLook) drawFloatingCard(gc *unison.Canvas, r geom.Rect) {
	f := s.dialogSurface()
	s.drawShadow(gc, r, f)
	gc.DrawPath(f.path(r), Color(s.t.WindowBackground).Paint(gc, r, paintstyle.Fill))
	painterFor(gc, s.ui).outlineTint(r, f.radius, float32(s.ui.Interface.Hairline()), s.c.DialogStroke)
}

// width is how wide the dialog is drawn where nothing else says: 420 design
// pixels in Kvit's own look; in a system look as wide as keeps its title, its
// detail and its buttons on one line each, between the look's two widths.
func (d *Dialog) width() float32 {
	l, ok := d.ui.systemLook()
	if !ok {
		return float32(d.ui.Interface.Px(dialogWidth))
	}
	least, most := l.px(l.m.DialogWidth), l.px(l.m.DialogMost)
	if least >= most {
		return least
	}
	need := preferred(d.title).Width
	if d.ui.form == FormWindows {
		need += preferred(d.close).Width + float32(d.ui.Interface.Space())
	}
	if d.Detail != "" {
		need = max(need, preferred(d.detail).Width)
	}
	if b := d.buttons(); len(b) > 0 {
		n := float32(len(b))
		need = max(need, n*widest(b)+(n-1)*l.px(l.m.DialogButtonGap))
	}
	return max(least, min(most, need+2*l.px(l.m.DialogPadding)))
}

// widest is the width of the widest of some panels.
func widest(panels []unison.Paneler) float32 {
	w := float32(0)
	for _, p := range panels {
		w = max(w, preferred(p).Width)
	}
	return w
}

// arrangeLook places the parts across a width as the look has them and returns
// the dialog's height, as arrange does in Kvit's own look.
func (l dialogLayout) arrangeLook(s systemLook, r geom.Rect, set bool, cut float32) float32 {
	d, m := l.d, l.d.ui.Interface
	pad, gap, between := s.px(s.m.DialogPadding), s.px(s.m.DialogGap), s.px(s.m.DialogButtonGap)
	left, inner := r.X+pad, max(0, r.Width-2*pad)
	put := func(p unison.Paneler, box geom.Rect) {
		if set {
			p.AsPanel().SetFrameRect(box)
		}
	}
	y := r.Y + pad
	title, closeWidth := preferred(d.title), float32(0)
	if d.ui.form == FormWindows {
		c := preferred(d.close)
		put(d.close, geom.NewRect(left+inner-c.Width, y+(title.Height-c.Height)/2, c.Width, c.Height))
		closeWidth = c.Width + float32(m.Space())
	}
	put(d.title, geom.NewRect(left, y, max(0, inner-closeWidth), title.Height))
	y += title.Height
	// Each part that is there starts a gap below the one above it.
	space := s.px(s.m.DialogTitleGap)
	part := func(p unison.Paneler, w, h float32) {
		y += space
		put(p, geom.NewRect(left, y, w, h))
		y += h
		space = gap
	}
	if d.Detail != "" {
		_, p, _ := d.detail.Sizes(geom.NewSize(inner, 0))
		part(d.detail, inner, p.Height)
	}
	if len(d.body.Children()) > 0 {
		_, p, _ := d.scroll.Sizes(geom.NewSize(inner, 0))
		h := p.Height
		if cut > 0 {
			h = max(min(h, 2*float32(m.RowHeight())), h-cut)
		}
		part(d.scroll, inner, h)
	} else {
		put(d.scroll, geom.NewRect(left, y, inner, 0))
	}
	if d.suppress.Parent() != nil {
		p := preferred(d.suppress)
		part(d.suppress, p.Width, p.Height)
	}
	round := false
	if d.Help != nil && d.Help.Parent() == d.AsPanel() {
		if round = d.ui.form == FormMac; !round {
			_, p, _ := d.Help.Sizes(geom.NewSize(inner, 0))
			part(d.Help, min(p.Width, inner), p.Height)
		}
	}
	y += pad
	buttons := d.buttons()
	if set {
		d.strip = 0
	}
	if len(buttons) == 0 {
		return y - r.Y
	}
	if s.m.DialogButtonsFill {
		if set {
			d.strip = y
		}
		y += pad
	}
	height := float32(0)
	for _, b := range buttons {
		height = max(height, preferred(b).Height)
	}
	start := left
	if round {
		p := preferred(d.Help)
		put(d.Help, geom.NewRect(start, y+(height-p.Height)/2, p.Width, p.Height))
		start += p.Width + between
	}
	// Equal columns, and one button alone in the last of two, as WinUI has
	// them, where every button's words fit in one.
	columns := float32(max(2, len(buttons)))
	column := (left + inner - start - (columns-1)*between) / columns
	if s.m.DialogButtonsFill && column >= widest(buttons) {
		x := left + inner - column*float32(len(buttons)) - between*float32(len(buttons)-1)
		for _, b := range buttons {
			put(b, geom.NewRect(x, y, column, height))
			x += column + between
		}
		return y + height + pad - r.Y
	}
	x := left + inner
	for i := len(buttons) - 1; i >= 0; i-- {
		b := buttons[i]
		w := preferred(b).Width
		if d.ui.form == FormMac && b == unison.Paneler(d.other) && len(buttons) > 1 {
			// The second answer stands apart at the leading end.
			put(b, geom.NewRect(start, y, w, height))
			continue
		}
		x -= w
		put(b, geom.NewRect(x, y, w, height))
		x -= between
	}
	return y + height + pad - r.Y
}
