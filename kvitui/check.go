package kvitui

import (
	"github.com/kvit-s/kvit-ui/kvitui/icons"
	"github.com/kvit-s/kvit-ui/kvitui/text"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/accessibility"
	"github.com/richardwilkes/unison/enums/check"
	"github.com/richardwilkes/unison/enums/role"
)

// Check is a checkbox, in three states. The third, partial, is what a parent
// row shows when some of its children are checked and some are not: drawn as
// unchecked it loses that anything under it is selected, and drawn as
// checked it says something false that the reader acts on.
type Check struct {
	control
	// Text is the box's label.
	Text string
	// Checked is the box's state.
	Checked bool
	// Partial says some of what the box stands for is checked; it is drawn
	// with a dash, and a press checks the whole.
	Partial bool
	// OnChange runs after a press, with the new state.
	OnChange func(checked bool)
	// Name is what a screen reader calls a box with no words beside it, such
	// as the one on each row of a table; the words unless set.
	Name string

	box *unison.Panel
}

// NewCheck returns an unchecked box with a label.
func NewCheck(ui *UI, label string) *Check {
	c := &Check{Text: label}
	c.Self = c
	c.initControl(ui, c.toggle, unison.KeySpace)
	c.box = unison.NewPanel()
	c.box.DrawCallback = c.drawBox
	c.AddChild(c.box)
	c.passPointer(c.box)
	c.SetLayout(checkLayout{c})
	c.DrawCallback = c.drawLabel
	return c
}

func (c *Check) toggle() {
	c.Checked = c.Partial || !c.Checked
	c.Partial = false
	c.MarkForRedraw()
	if c.OnChange != nil {
		c.OnChange(c.Checked)
	}
}

// focusRing puts the ring around the box, not the label, in Kvit's own look
// and the Mac's. Windows puts it around the box and the words together.
func (c *Check) focusRing() (*unison.Panel, float32, bool) {
	if l, ok := c.ui.systemLook(); ok {
		if l.m.CheckRingAround {
			return c.AsPanel(), l.px(l.m.Radius), c.KeyboardFocus()
		}
		return c.box, l.px(l.m.CheckRadius), c.KeyboardFocus()
	}
	return c.box, float32(c.ui.Interface.RadiusBar()), c.KeyboardFocus()
}

// ringBox is the part of the box the ring goes round where it goes round the
// words too.
func (c *Check) ringBox() (geom.Rect, bool) {
	l, ok := c.ui.systemLook()
	if !ok || !l.m.CheckRingAround {
		return geom.Rect{}, false
	}
	box := c.box.FrameRect()
	end := box.Right()
	if c.Text != "" {
		w, _ := c.label().Size()
		_, gap, _ := c.ui.checkSizes()
		end += gap + w
	}
	return l.aroundWords(box, end, c.ContentRect(false)), true
}

// label is the box's words. They have no ground of their own, so they are in
// the colour of words on the row the box is in.
func (c *Check) label() *text.Layout {
	ui, t := c.ui, c.ui.Theme.Tokens()
	ink := ui.wordInk(c.AsPanel(), t.TextPrimary)
	if !c.Enabled() {
		ink = t.TextDisabled
	}
	return ui.Fonts.Layout(ui.accessSpans(c.AsPanel(), plainWords(c.Text), ui.controlWords(ink)), text.Options{})
}

// checkPadding is the space on each side of a check box. It is six pixels
// at every interface size.
const checkPadding = 6

// checkSizes are a check box's box, the space between it and its words, and
// the least height of the line they are on: 16, 6 and the control height in
// Kvit's own look, and the system's own sizes in a system look.
func (u *UI) checkSizes() (box, gap, height float32) {
	if l, ok := u.lookMetrics(); ok {
		px := func(v int) float32 { return float32(u.Interface.Px(v)) }
		return px(l.CheckSize), px(l.CheckGap), px(l.ControlHeight)
	}
	m := u.Interface
	return float32(m.Px(16)), float32(m.SpaceNear()), float32(m.ControlHeight())
}

type checkLayout struct{ c *Check }

func (l checkLayout) LayoutSizes(*unison.Panel, geom.Size) (minSize, prefSize, maxSize geom.Size) {
	box, gap, height := l.c.ui.checkSizes()
	w, h := l.c.label().Size()
	size := geom.NewSize(2*checkPadding+box+gap+w, max(height, h))
	return size, size, geom.NewSize(unison.DefaultMaxSize, size.Height)
}

func (l checkLayout) PerformLayout(target *unison.Panel) {
	s, _, _ := l.c.ui.checkSizes()
	r := target.ContentRect(false)
	l.c.box.SetFrameRect(geom.NewRect(r.X+checkPadding, r.Y+(r.Height-s)/2, s, s))
}

func (c *Check) drawBox(gc *unison.Canvas, _ geom.Rect) {
	drawCheckBox(gc, c.ui, c.box.ContentRect(false), boxState{
		on: c.Checked, partial: c.Partial, enabled: c.Enabled(), hovered: c.hovered, pressed: c.pressed,
	})
}

// boxState is what a check box or a radio button shows: ticked or chosen
// (on), partly ticked, whether it can be pressed, and whether the pointer
// is over it or pressing it.
type boxState struct {
	on, partial, enabled, hovered, pressed bool
}

// drawCheckBox draws a checkbox's box in r: filled with the accent and
// ticked while checked, a dash while partial, and its mark in the disabled
// colour while it cannot be pressed. A Switch drawn as a checkbox draws the
// same box. In a system look it is the system's check box, which also shows
// the pointer over it and a press.
func drawCheckBox(gc *unison.Canvas, ui *UI, r geom.Rect, st boxState) {
	if l, ok := ui.systemLook(); ok {
		l.drawCheckBox(painterFor(gc, ui), r, st)
		return
	}
	t, m := ui.Theme.Tokens(), ui.Interface
	p := painterFor(gc, ui)
	radius := float32(m.RadiusBar())
	checked, partial, enabled := st.on, st.partial, st.enabled
	on := checked || partial
	if on && enabled {
		p.round(r, radius, t.Accent)
	}
	edge := t.BorderStrong
	if !enabled {
		edge = t.Border
	}
	p.outline(r, radius, float32(m.Hairline()), edge)
	if on {
		symbol := "check"
		if partial {
			symbol = "minus"
		}
		// A disabled box has no fill, so its mark takes the disabled text
		// colour rather than the colour made for the accent fill.
		ink := tokens.LabelOn(t.Accent)
		if !enabled {
			ink = t.TextDisabled
		}
		if g, ok := icons.Glyph(symbol); ok {
			drawGlyph(gc, ui, g, r.Width-float32(m.SpaceSnug()), ink, r)
		}
	}
}

func (c *Check) drawLabel(gc *unison.Canvas, _ geom.Rect) {
	box, gap, _ := c.ui.checkSizes()
	r := c.ContentRect(false)
	l := c.label()
	_, h := l.Size()
	// Summed before it is added, as whole pixels, so Kvit's own look
	// places the words exactly where it always has.
	l.Draw(gc, r.X+(checkPadding+box+gap), r.Y+(r.Height-h)/2)
}

// ProvideAccessibility describes the box as a check box in one of three
// states.
func (c *Check) ProvideAccessibility(b *unison.AccessibilityBuilder) {
	n := b.Node()
	if n.Role == role.Auto {
		n.Role = role.CheckBox
	}
	n.Name = plainWords(c.Text)
	if c.Name != "" {
		n.Name = c.Name
	}
	n.HasCheck = true
	switch {
	case c.Partial:
		n.Checked = check.Mixed
	case c.Checked:
		n.Checked = check.On
	default:
		n.Checked = check.Off
	}
	if c.Enabled() {
		n.Actions = n.Actions.With(accessibility.Press, accessibility.Toggle)
	}
}

// PerformAccessibilityAction toggles the box for a screen reader, which may
// ask for it as a press or as a toggle. On Linux the toggle is an action of
// its own name that a screen reader lists beside the press; on Windows unison
// sends a press when no toggle is offered.
func (c *Check) PerformAccessibilityAction(req accessibility.ActionRequest) bool {
	if (req.Action != accessibility.Press && req.Action != accessibility.Toggle) || !c.Enabled() {
		return false
	}
	c.fire()
	return true
}

// accessWords are the box's words for its access key.
func (c *Check) accessWords() string { return c.Text }

// accessPress ticks or clears the box, as its access key does.
func (c *Check) accessPress() {
	if c.Enabled() {
		c.fire()
	}
}
