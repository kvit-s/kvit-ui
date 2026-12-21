package kvitui

import (
	"weak"

	"github.com/kvit-s/kvit-ui/kvitui/icons"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/accessibility"
	"github.com/richardwilkes/unison/enums/align"
	"github.com/richardwilkes/unison/enums/mod"
	"github.com/richardwilkes/unison/enums/role"
)

// Card is a bounded block of content sitting on a surface: a dashboard
// widget, a summary, a group of related figures. It has a corner radius
// where a panel has none, because it is an object on a surface rather than a
// part of the window.
//
// Its outline is the ordinary border colour unless the card can be pressed,
// in which case it is a control and takes the strong border colour, the
// hover tint, and the chevron a pressable row has, in its top corner. A
// press on something inside the card that acts on a press of its own is that
// thing's, and not also the card's. A pressable card also takes the keyboard
// focus and opens on Return, Enter or Space.
type Card struct {
	control
	// Interactive makes the card something to press.
	Interactive bool
	// NoOpensMark leaves the chevron off a pressable card whose ways in are
	// the rows inside it, so each row carries its own.
	NoOpensMark bool
	// OpensLabel says in words what pressing the card opens: the tooltip on
	// the chevron, and the card's accessible description.
	OpensLabel string
	// Selected marks a chosen card.
	Selected bool
	// Label is what a screen reader calls the card; the words it holds
	// unless set. A pressable card with no name is read as a bare "group".
	Label string
	// Padding is the space inside the edge; the loose space unless set.
	Padding Measure
	// OnActivate runs when a pressable card is pressed.
	OnActivate func()

	// over says the card is drawn as the one under the pointer, as pointedAt
	// decides, and watched is the window the pointer is followed in.
	over    bool
	watched *unison.Window
}

// NewCard returns a card holding content, stacked top to bottom.
func NewCard(ui *UI, content ...unison.Paneler) *Card {
	c := &Card{Padding: SizeSpaceLoose}
	c.Self = c
	c.initCard(ui, content...)
	return c
}

func (c *Card) initCard(ui *UI, content ...unison.Paneler) {
	c.initControl(ui, func() {
		if c.Interactive && c.OnActivate != nil {
			c.OnActivate()
		}
	}, unison.KeyReturn, unison.KeyNumPadEnter, unison.KeySpace)
	down, up := c.MouseDownCallback, c.MouseUpCallback
	c.MouseDownCallback = func(where geom.Point, button, clicks int, mods mod.Modifiers) bool {
		return c.Interactive && down(where, button, clicks, mods)
	}
	c.MouseUpCallback = func(where geom.Point, button int, mods mod.Modifiers) bool {
		return c.Interactive && up(where, button, mods)
	}
	c.ringRadius = func() float32 {
		if l, ok := ui.systemLook(); ok {
			return l.px(l.m.CardRadius)
		}
		return float32(ui.Interface.RadiusCard())
	}
	for _, p := range content {
		if p.AsPanel().LayoutData() == nil {
			p.AsPanel().SetLayoutData(&unison.FlexLayoutData{HAlign: align.Fill, HGrab: true})
		}
		c.AddChild(p)
	}
	c.SetBorder(cardInsets{c})
	c.SetLayout(syncing{Layout: &unison.FlexLayout{Columns: 1}, sync: func() {
		c.SetFocusable(c.Interactive)
		c.watchPointer()
	}})
	c.DrawCallback = c.draw
	c.tip = func() string {
		if c.opens() {
			return c.OpensLabel
		}
		return ""
	}
	c.tipArea = c.opensStrip
}

// watchPointer follows the pointer over the card and what it holds, since
// unison tells only the innermost panel under the pointer that it has arrived:
// the card's tint would be lost over its words.
func (c *Card) watchPointer() {
	w := c.Window()
	if !c.Interactive || w == nil || w == c.watched {
		return
	}
	c.watched = w
	// The window keeps the listener, which must not keep the card.
	card := weak.Make(c)
	c.ui.OnPointer(w, c.AsPanel(), func(where geom.Point, inside bool) {
		c := card.Value()
		if c == nil {
			return
		}
		if over := c.ui.pointedAt(c.AsPanel(), where, inside); over != c.over {
			c.over = over
			c.MarkForRedraw()
		}
	})
}

// faced is a panel with a face of its own under what it holds: a Card, or a
// component built on one.
type faced interface {
	// faceTint is what the face has over its ground under the pointer or a
	// press, and nothing at rest.
	faceTint() tokens.Tint
}

func (c *Card) faceTint() tokens.Tint {
	if l, ok := c.ui.systemLook(); ok {
		return l.subtle(c.Interactive && c.Enabled(), c.pressed, c.over)
	}
	if c.Interactive && c.over && !c.Selected {
		return tokens.Solid(c.ui.Theme.Tokens().HoverTint)
	}
	return tokens.Tint{}
}

func (c *Card) opens() bool { return c.Interactive && !c.NoOpensMark }

func (c *Card) takesPress() bool { return c.Interactive }

// opensStrip is where the chevron sits: the top corner, on the card's first
// line rather than halfway down, since a card is as tall as its content and
// a mark in the middle belongs to whatever it happens to be beside.
func (c *Card) opensStrip() geom.Rect {
	m := c.ui.Interface
	b := c.ContentRect(true)
	pad := orZero(c.ui, c.Padding)
	w := float32(m.IconSizeSmall() + 2*m.SpaceTight())
	return geom.NewRect(b.Right()-pad-w, b.Y+pad, w, float32(m.RowHeightCompact()))
}

// cardInsets are the padding, and the chevron's room at the right of a card
// that opens something.
type cardInsets struct{ c *Card }

func (b cardInsets) Insets() geom.Insets {
	c := b.c
	pad := orZero(c.ui, c.Padding)
	in := geom.NewUniformInsets(pad)
	if c.opens() {
		in.Right += float32(c.ui.Interface.IconSizeSmall() + c.ui.Interface.SpaceNear())
	}
	return in
}

func (b cardInsets) Draw(*unison.Canvas, geom.Rect) {}

func (c *Card) draw(gc *unison.Canvas, _ geom.Rect) {
	ui, t, m := c.ui, c.ui.Theme.Tokens(), c.ui.Interface
	p := painterFor(gc, ui)
	r := c.ContentRect(true)
	hovered := c.over
	if l, ok := ui.systemLook(); ok {
		l.drawCardFace(p, r, choice{chosen: c.Selected, enabled: c.Interactive && c.Enabled(), pressed: c.pressed, hovered: hovered})
	} else {
		radius := float32(m.RadiusCard())
		ground := t.ListBackground
		switch {
		case c.Selected:
			ground = t.SelectionTint
		case c.faceTint().Shown():
			ground = t.HoverTint
		}
		p.round(r, radius, ground)
		edge := t.Border
		if c.Interactive {
			edge = t.BorderStrong
		}
		p.outline(r, radius, float32(m.Hairline()), edge)
	}
	if c.opens() {
		ink := t.TextFaint
		if hovered {
			ink = t.TextSecondary
		}
		if g, ok := icons.Glyph("chevron-right"); ok {
			s := float32(m.IconSizeSmall())
			strip := c.opensStrip()
			drawGlyph(gc, ui, g, s, ink, geom.NewRect(strip.X+(strip.Width-s)/2, strip.Y+(strip.Height-s)/2, s, s))
		}
	}
}

// ProvideAccessibility describes a pressable card as a group that can be
// pressed, with what it opens as its description.
func (c *Card) ProvideAccessibility(b *unison.AccessibilityBuilder) {
	n := b.Node()
	if n.Role == role.Auto {
		n.Role = role.Group
	}
	n.Name = c.Label
	if n.Name == "" && c.Interactive {
		n.Name = wordsIn(c.AsPanel())
	}
	if c.opens() {
		n.Description = c.OpensLabel
	}
	n.Selectable, n.Selected = c.Interactive || c.Selected, c.Selected
	if c.Interactive && c.Enabled() {
		n.Actions = n.Actions.With(accessibility.Press)
	} else {
		// unison offers a press on anything with a mouse handler; a card
		// that does nothing when pressed must not be offered as one.
		n.Actions = n.Actions.Without(accessibility.Press)
	}
}

// PerformAccessibilityAction presses the card for a screen reader.
func (c *Card) PerformAccessibilityAction(req accessibility.ActionRequest) bool {
	if req.Action != accessibility.Press || !c.Interactive || !c.Enabled() {
		return false
	}
	c.fire()
	return true
}
