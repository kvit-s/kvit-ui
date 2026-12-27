package kvitui

import (
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
)

// Panel is a region of the window with its own ground: a sidebar, a toolbar
// strip, the area behind a group of controls. A panel is part of the
// window's furniture and its edges are the window's edges, so it has no
// corner radius; a card is an object sitting on a surface, and has one.
type Panel struct {
	unison.Panel
	ui *UI
	// RuleTop, RuleBottom, RuleLeft and RuleRight draw a hairline along that
	// edge. A panel between two others usually wants one on the side it
	// abuts and none anywhere else.
	RuleTop, RuleBottom, RuleLeft, RuleRight bool
	// joined is set by the Window for its header and its sidebar: in a look
	// that draws the main content as a layer, the layer's outline is the line
	// between them and it. above, when set, reports whether the panel lies
	// over the content instead, as an open rail does.
	joined bool
	above  func() bool
}

// NewPanel returns a panel with no rules.
func NewPanel(ui *UI) *Panel {
	p := &Panel{ui: ui}
	p.Self = p
	p.DrawCallback = p.draw
	p.DrawOverCallback = p.drawRules
	return p
}

// draw fills the panel's ground, under its children.
func (p *Panel) draw(gc *unison.Canvas, _ geom.Rect) {
	painterFor(gc, p.ui).fill(p.ContentRect(true), p.standsOn().Of(p.ui))
}

// standsOn is the ground what is in the panel stands on, which a Transition
// inside it puts behind the items it moves.
func (p *Panel) standsOn() Ink {
	if p.over() {
		return InkPopupBackground
	}
	return InkPanelBackground
}

// over reports whether the panel is drawn as something lying over the window's
// content, in a look with layers.
func (p *Panel) over() bool { return p.above != nil && p.ui.layered() && p.above() }

// drawRules draws the rules over the panel's children. They are the panel's
// own edges and the content sits inside them, but anything opaque a child
// draws at an edge would otherwise paint the rule out. For example, a
// sidebar's scroll bar can cover the border along the scrolling list.
func (p *Panel) drawRules(gc *unison.Canvas, _ geom.Rect) {
	if p.joined && p.ui.layered() && !p.over() {
		return
	}
	pt := painterFor(gc, p.ui)
	b := p.ContentRect(true)
	h := float32(p.ui.Interface.Hairline())
	if p.RuleTop {
		p.ui.drawRule(pt, geom.NewRect(b.X, b.Y, b.Width, h))
	}
	if p.RuleBottom {
		p.ui.drawRule(pt, geom.NewRect(b.X, b.Bottom()-h, b.Width, h))
	}
	if p.RuleLeft {
		p.ui.drawRule(pt, geom.NewRect(b.X, b.Y, h, b.Height))
	}
	if p.RuleRight {
		p.ui.drawRule(pt, geom.NewRect(b.Right()-h, b.Y, h, b.Height))
	}
}
