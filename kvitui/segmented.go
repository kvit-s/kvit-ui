package kvitui

import (
	"github.com/kvit-s/kvit-ui/kvitui/text"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/accessibility"
	"github.com/richardwilkes/unison/enums/align"
	"github.com/richardwilkes/unison/enums/mod"
	"github.com/richardwilkes/unison/enums/role"
)

// Option is one choice in a Segmented control or a Select.
type Option struct {
	// Value is what the choice means to the caller, different for every option
	// of one control, since the chosen option is known by it alone: items from
	// several projects, machines or accounts need the project, machine or
	// account in it too. uitest.Labels reports a control that repeats one
	// (CTL-4).
	Value string
	// Label is what the segment, or the select's line, says, in sentence
	// case: a segment is written in title case on the macOS form (WRD-6). It
	// is also what a screen reader is told, whatever Symbol or Picture is set.
	Label string
	// Symbol is an optional meaning name drawn before the words of the
	// option's line in a Select's list, as a MenuItem's is. The closed select
	// draws the chosen option's words alone. Segmented and DualList ignore it.
	Symbol string
	// Picture is drawn before the words of the option's line in a Select's
	// list in place of Symbol, as a MenuItem's is: a choice naming something
	// with a picture of its own, such as a project's icon. The chosen line
	// draws its bullet (Windows form) or tick (macOS form) in its place, and
	// the system's own menu on macOS draws no pictures and no symbols. The
	// closed select draws the chosen option's words alone. Segmented and
	// DualList ignore it.
	Picture unison.Drawable
}

// Segmented is one choice from two to five short options, all visible: a
// period (week, month, quarter, year) governing a whole screen, which should
// say what the screen is showing without being opened. Past about five
// options the segments grow too narrow for their words, and a select is the
// right control.
//
// The chosen segment is filled with the accent, the colour that means
// selection, with its label in the colour that contrasts with the fill and
// bold, and no outline of its own. This is kvit-cash's form of the control:
// an outlined segment raised out of the strip read as three buttons rather
// than as one choice of three, and a raised shape is the shape of a control
// being pressed.
type Segmented struct {
	unison.Panel
	ui *UI
	// Label names the choice for a screen reader, such as "Theme".
	Label string
	// Current is the Value of the chosen option.
	Current string
	// OnChoose runs after an option is chosen, with its value.
	OnChoose func(value string)

	segments []*segment
}

type segment struct {
	control
	s      *Segmented
	option Option
}

// NewSegmented returns a choice of options, the first chosen.
func NewSegmented(ui *UI, label string, options ...Option) *Segmented {
	s := &Segmented{ui: ui, Label: label}
	s.Self = s
	for _, o := range options {
		seg := &segment{s: s, option: o}
		seg.Self = seg
		seg.initControl(ui, func() { s.Choose(seg.option.Value) }, unison.KeySpace)
		// The strip is one stop in the Tab order; the arrow keys choose the
		// segment before or after (KEY-9).
		keys := seg.KeyDownCallback
		seg.KeyDownCallback = func(key unison.KeyCode, mods mod.Modifiers, repeat bool) bool {
			if mods&mod.NonSticky == 0 {
				if next, moved := roveStep(s.segments, seg, key, false, ui.form == FormMac); moved {
					if next != nil {
						next.SetFocusable(true)
						next.Focus()
						next.fire()
					}
					return true
				}
			}
			return keys(key, mods, repeat)
		}
		seg.ringRadius = func() float32 {
			if l, ok := ui.systemLook(); ok {
				return l.px(l.m.Radius)
			}
			return float32(ui.Interface.RadiusBar())
		}
		seg.SetSizer(seg.sizes)
		seg.DrawCallback = seg.draw
		seg.SetLayoutData(&unison.FlexLayoutData{VAlign: align.Fill, VGrab: true})
		s.segments = append(s.segments, seg)
		s.AddChild(seg)
	}
	if len(options) > 0 {
		s.Current = options[0].Value
	}
	// The strip stands a hairline taller than a control on each side, so a
	// segment, the thing that is pressed, is the full control height: the
	// height of a tab.
	s.SetBorder(Padding(ui, SizeHairline))
	// A tab's height in Kvit's own look, and a button's in a system look.
	height := func(m *tokens.Interface) int {
		if l, ok := ui.lookMetrics(); ok {
			return m.Px(l.ControlHeight)
		}
		return m.TabHeight()
	}
	s.SetLayout(AtLeast(ui, height, &unison.FlexLayout{Columns: max(1, len(options))}))
	s.DrawCallback = func(gc *unison.Canvas, _ geom.Rect) {
		t, m := ui.Theme.Tokens(), ui.Interface
		p := painterFor(gc, ui)
		r := s.ContentRect(true)
		if l, ok := ui.systemLook(); ok {
			// The strip is faint, with a faint outline, as the Windows
			// Community Toolkit's segmented control and the Mac's are.
			radius := l.px(l.m.Radius)
			p.roundTint(r, radius, l.c.TrackOff.Color, float32(l.c.TrackOff.Share))
			if l.c.Stroke.Shown() {
				p.outlineTint(r, radius, float32(m.Hairline()), l.c.Stroke)
			}
			return
		}
		radius := float32(m.RadiusControl())
		p.round(r, radius, t.ChipBackground)
		p.outline(r, radius, float32(m.Hairline()), t.BorderStrong)
	}
	return s
}

// Options are the choices, in order.
func (s *Segmented) Options() []Option {
	out := make([]Option, len(s.segments))
	for i, g := range s.segments {
		out[i] = g.option
	}
	return out
}

// Choose makes the option with a value the chosen one.
func (s *Segmented) Choose(value string) {
	s.Current = value
	s.MarkForRedraw()
	if s.OnChoose != nil {
		s.OnChoose(value)
	}
}

func (g *segment) label() *text.Layout {
	ui, t := g.ui, g.ui.Theme.Tokens()
	weight, ink := text.Regular, t.TextMuted
	if g.chosen() {
		weight, ink = text.Bold, tokens.LabelOn(t.Accent)
	}
	if l, ok := ui.systemLook(); ok {
		// A system look tells the chosen segment by its raised ground, and
		// keeps every segment's words regular and in the text colour.
		weight, ink = text.Regular, t.TextPrimary
		if g.pressed && l.look == LookWindows {
			ink = t.TextSecondary
		}
	}
	return ui.Fonts.Layout([]text.Span{{Text: ui.CommandCase(g.option.Label), Style: ui.Type(RoleBody, weight, ink)}}, text.Options{})
}

func (g *segment) chosen() bool { return g.option.Value == g.s.Current }

func (g *segment) sizes(geom.Size) (minSize, prefSize, maxSize geom.Size) {
	oneStop(g.s.segments, (*segment).chosen)
	m := g.ui.Interface
	w, _ := g.label().Size()
	h := float32(m.TabHeight() - 2*m.Hairline())
	pad := float32(m.SpaceLoose())
	if l, ok := g.ui.systemLook(); ok {
		h = l.px(l.m.ControlHeight) - float32(2*m.Hairline())
		pad = l.px(l.m.ButtonPadding)
	}
	size := geom.NewSize(max(w+2*pad, float32(m.Px(56))), h)
	return size, size, geom.NewSize(size.Width, unison.DefaultMaxSize)
}

func (g *segment) draw(gc *unison.Canvas, _ geom.Rect) {
	t, m := g.ui.Theme.Tokens(), g.ui.Interface
	r := g.ContentRect(false)
	if l, ok := g.ui.systemLook(); ok {
		g.drawLook(gc, l, r)
		return
	}
	radius := float32(m.RadiusBar())
	switch {
	case g.chosen():
		painterFor(gc, g.ui).round(r, radius, t.Accent)
	case g.hovered:
		painterFor(gc, g.ui).round(r, radius, t.HoverTint)
	}
	l := g.label()
	w, h := l.Size()
	l.Draw(gc, r.X+(r.Width-w)/2, r.Y+(r.Height-h)/2)
}

// drawLook draws a segment in a system look: the chosen one raised as an
// ordinary button is, with Windows' accent pill under its words, and the
// others with a faint ground under the pointer and while pressed.
func (g *segment) drawLook(gc *unison.Canvas, l systemLook, r geom.Rect) {
	p := painterFor(gc, g.ui)
	radius := l.px(l.m.Radius)
	c := l.c
	box := r
	if g.chosen() {
		l.drawFace(p, r, radius, l.controlFace(g.Enabled(), false, g.hovered))
		box = l.bezel(r)
		if w, h := l.px(l.m.SegmentPillWidth), l.px(l.m.SegmentPillHeight); w > 0 && h > 0 {
			pill := c.Accent
			switch {
			case g.pressed:
				pill = c.AccentPressed
			case g.hovered:
				pill = c.AccentHover
			}
			mark := geom.NewRect(box.X+(box.Width-w)/2, box.Bottom()-h, w, h)
			p.roundTint(mark, h/2, pill.Color, float32(pill.Share))
		}
	} else {
		var ground tokens.Tint
		switch {
		case g.pressed:
			ground = c.SubtlePressed
		case g.hovered:
			ground = c.SubtleHover
		}
		if ground.Shown() {
			p.roundTint(r, radius, ground.Color, float32(ground.Share))
		}
	}
	words := g.label()
	w, h := words.Size()
	words.Draw(gc, box.X+(box.Width-w)/2, box.Y+(box.Height-h)/2)
}

// ProvideAccessibility names the strip as a list of tabs.
func (s *Segmented) ProvideAccessibility(b *unison.AccessibilityBuilder) {
	n := b.Node()
	if n.Role == role.Auto {
		n.Role = role.TabList
	}
	n.Name = s.Label
}

// ProvideAccessibility describes a segment as a tab that is or is not the
// chosen one.
func (g *segment) ProvideAccessibility(b *unison.AccessibilityBuilder) {
	n := b.Node()
	if n.Role == role.Auto {
		n.Role = role.Tab
	}
	n.Name = g.ui.CommandCase(g.option.Label)
	n.Selectable, n.Selected = true, g.chosen()
	if g.Enabled() {
		n.Actions = n.Actions.With(accessibility.Press)
	}
}

// PerformAccessibilityAction chooses the segment for a screen reader.
func (g *segment) PerformAccessibilityAction(req accessibility.ActionRequest) bool {
	if req.Action != accessibility.Press || !g.Enabled() {
		return false
	}
	g.fire()
	return true
}
