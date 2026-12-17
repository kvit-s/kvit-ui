package kvitui

import (
	"github.com/kvit-s/kvit-ui/kvitui/text"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/accessibility"
	"github.com/richardwilkes/unison/enums/align"
	"github.com/richardwilkes/unison/enums/check"
	"github.com/richardwilkes/unison/enums/mod"
	"github.com/richardwilkes/unison/enums/role"
)

// RadioOption is one choice in a RadioGroup, with an optional sentence under
// it saying what it means.
type RadioOption struct {
	Value  string
	Label  string
	Detail string
}

// RadioGroup is one choice from a handful, all visible, each with room for a
// sentence saying what it means: "Follow the system" beside "Always dark"
// beside "Always light", each with a line under it. A Segmented control is
// for two to four short options whose words explain themselves, and a Select
// for a list too long to lay out. The arrow keys move within the group and
// choose, and Tab leaves it, which is what a screen reader user expects of a
// radio group and what a column of separate controls does not do. On the
// Windows form Ctrl and an arrow move without choosing, and Space chooses
// the option the keyboard is on (KEY-9).
type RadioGroup struct {
	unison.Panel
	ui *UI
	// Label names the group for a screen reader.
	Label string
	// Current is the chosen option's value.
	Current string
	// OnChoose runs when the reader chooses an option.
	OnChoose func(value string)

	options []*radioOption
	// keyAt is the option Ctrl and an arrow moved the keyboard to, which is
	// the group's stop until the keyboard leaves it; -1 for none.
	keyAt int
}

type radioOption struct {
	control
	g      *RadioGroup
	option RadioOption
	circle *unison.Panel
}

// Options are the group's options, in order.
func (g *RadioGroup) Options() []RadioOption {
	out := make([]RadioOption, len(g.options))
	for i, o := range g.options {
		out[i] = o.option
	}
	return out
}

// NewRadioGroup returns a group of options, none chosen.
func NewRadioGroup(ui *UI, label string, options ...RadioOption) *RadioGroup {
	g := &RadioGroup{ui: ui, Label: label, keyAt: -1}
	g.Self = g
	for _, o := range options {
		opt := &radioOption{g: g, option: o}
		opt.Self = opt
		opt.initControl(ui, func() { g.Choose(opt.option.Value) }, unison.KeySpace)
		opt.ringRadius = func() float32 { return float32(ui.Interface.Px(16)) / 2 }
		keys := opt.KeyDownCallback
		opt.KeyDownCallback = func(key unison.KeyCode, mods mod.Modifiers, repeat bool) bool {
			if g.arrow(opt, key, mods) {
				return true
			}
			return keys(key, mods, repeat)
		}
		lost := opt.LostFocusCallback
		opt.LostFocusCallback = func() {
			lost()
			// Once the keyboard has left the group, Tab comes back to the
			// chosen option.
			unison.InvokeTask(func() {
				for _, o := range g.options {
					if o.Focused() {
						return
					}
				}
				g.keyAt = -1
				g.sync()
			})
		}
		opt.circle = unison.NewPanel()
		opt.circle.DrawCallback = opt.drawCircle
		opt.AddChild(opt.circle)
		opt.SetLayout(radioLayout{opt})
		opt.DrawCallback = opt.draw
		opt.SetLayoutData(&unison.FlexLayoutData{HAlign: align.Fill, HGrab: true})
		g.options = append(g.options, opt)
		g.AddChild(opt)
	}
	g.SetLayout(syncing{Layout: &spaced{FlexLayout: unison.FlexLayout{Columns: 1}, ui: ui, gap: SizeSpaceNear}, sync: g.sync})
	return g
}

// sync makes the chosen option, or the first when none is, the group's one
// stop in the tab order; while Ctrl and an arrow have the keyboard on
// another option, that one.
func (g *RadioGroup) sync() {
	stop := 0
	for i, o := range g.options {
		if o.option.Value == g.Current {
			stop = i
		}
	}
	if g.keyAt >= 0 && g.keyAt < len(g.options) {
		stop = g.keyAt
	}
	for i, o := range g.options {
		o.SetFocusable(i == stop)
	}
}

// Choose makes the option with a value the chosen one.
func (g *RadioGroup) Choose(value string) {
	g.Current, g.keyAt = value, -1
	g.sync()
	g.MarkForRedraw()
	if g.OnChoose != nil {
		g.OnChoose(value)
	}
}

// arrow moves to the option before or after, choosing it; with Ctrl on the
// Windows form, without choosing it.
func (g *RadioGroup) arrow(from *radioOption, key unison.KeyCode, mods mod.Modifiers) bool {
	only := g.ui.form == FormWindows && mods&mod.NonSticky == mod.Control
	by := 0
	switch key {
	case unison.KeyUp, unison.KeyLeft:
		by = -1
	case unison.KeyDown, unison.KeyRight:
		by = 1
	default:
		return false
	}
	at := 0
	for i, o := range g.options {
		if o == from {
			at = i
		}
	}
	n := len(g.options)
	for range n {
		// The Windows form stops at the ends; the macOS form goes round.
		if g.ui.form == FormWindows && (at+by < 0 || at+by >= n) {
			return true
		}
		at = (at + by + n) % n
		if o := g.options[at]; o.Enabled() {
			if only {
				g.keyAt = at
				g.sync()
			} else {
				g.Choose(o.option.Value)
			}
			o.Focus()
			return true
		}
	}
	return true
}

// focusRing puts the ring around the circle, in Kvit's own look and the
// Mac's. Windows puts it around the circle and the words together.
func (o *radioOption) focusRing() (*unison.Panel, float32, bool) {
	if l, ok := o.ui.systemLook(); ok && l.m.CheckRingAround {
		return o.AsPanel(), l.px(l.m.Radius), o.KeyboardFocus()
	}
	circle, _, _ := o.ui.radioSizes()
	return o.circle, circle / 2, o.KeyboardFocus()
}

// ringBox is the part of the option the ring goes round where it goes round
// the words too: as wide as the words, rather than the whole row the option
// fills.
func (o *radioOption) ringBox() (geom.Rect, bool) {
	l, ok := o.ui.systemLook()
	if !ok || !l.m.CheckRingAround {
		return geom.Rect{}, false
	}
	r := o.ContentRect(false)
	label, detail := o.layouts(max(1, r.Width-o.indent()))
	w, _ := label.Size()
	if detail != nil {
		dw, _ := detail.Size()
		w = max(w, dw)
	}
	return l.aroundWords(o.circle.FrameRect(), r.X+o.indent()+w, r), true
}

// radioSizes are a radio button's circle, the space between it and its
// words, and the least height of its first line: 16, 8 and the circle's
// own height in Kvit's own look, and in a system look the system's own
// sizes, where a radio button's line is as tall as its other controls.
func (u *UI) radioSizes() (circle, gap, line float32) {
	if l, ok := u.lookMetrics(); ok {
		px := func(v int) float32 { return float32(u.Interface.Px(v)) }
		return px(l.CheckSize), px(l.CheckGap), px(l.ControlHeight)
	}
	m := u.Interface
	circle = float32(m.Px(16))
	return circle, float32(m.Space()), circle
}

// indent is where the words start: past the circle and a space.
func (o *radioOption) indent() float32 {
	circle, gap, _ := o.ui.radioSizes()
	return circle + gap
}

func (o *radioOption) layouts(width float32) (label, detail *text.Layout) {
	ui, t := o.ui, o.ui.Theme.Tokens()
	ink := t.TextPrimary
	if !o.Enabled() {
		ink = t.TextDisabled
	}
	label = ui.Fonts.Layout(ui.accessSpans(o.AsPanel(), plainWords(o.option.Label), ui.controlWords(ink)),
		text.Options{MaxWidth: width, Elide: width > 0})
	if o.option.Detail != "" {
		// The detail is a sentence, so it wraps where the label is cut short:
		// cutting the end off an explanation loses the half that explains.
		detail = ui.Fonts.Layout([]text.Span{{Text: o.option.Detail, Style: ui.Type(RoleSmall, text.Regular, t.TextMuted)}},
			text.Options{MaxWidth: width})
	}
	return label, detail
}

// line is the height of the first line, which holds the circle and the
// label side by side and is as tall as the taller of the two. The label's
// line is shorter than the circle at every interface size, and a circle
// centred on it alone reached above the option, where unison's clip to the
// option's box cut its top off.
func (o *radioOption) line(label *text.Layout) float32 {
	_, lh := label.Size()
	_, _, line := o.ui.radioSizes()
	return max(lh, line)
}

type radioLayout struct{ o *radioOption }

func (l radioLayout) LayoutSizes(_ *unison.Panel, hint geom.Size) (minSize, prefSize, maxSize geom.Size) {
	o := l.o
	width := float32(0)
	if hint.Width > 0 {
		width = max(1, hint.Width-o.indent())
	}
	label, detail := o.layouts(width)
	w, _ := label.Size()
	h := o.line(label)
	if detail != nil {
		dw, dh := detail.Size()
		w = max(w, dw)
		h += float32(o.ui.Interface.SpaceTight()) + dh
	}
	return geom.NewSize(o.indent(), h), geom.NewSize(o.indent()+w, h), geom.NewSize(unison.DefaultMaxSize, h)
}

func (l radioLayout) PerformLayout(target *unison.Panel) {
	o := l.o
	r := target.ContentRect(false)
	label, _ := o.layouts(max(1, r.Width-o.indent()))
	s, _, _ := o.ui.radioSizes()
	// Centred on the first line rather than on the option, which with a
	// line of detail under it is two lines tall.
	o.circle.SetFrameRect(geom.NewRect(r.X, r.Y+(o.line(label)-s)/2, s, s))
}

func (o *radioOption) drawCircle(gc *unison.Canvas, _ geom.Rect) {
	t, m := o.ui.Theme.Tokens(), o.ui.Interface
	p := painterFor(gc, o.ui)
	r := o.circle.ContentRect(false)
	if l, ok := o.ui.systemLook(); ok {
		l.drawRadio(p, r, boxState{
			on: o.option.Value == o.g.Current, enabled: o.Enabled(), hovered: o.hovered, pressed: o.pressed,
		})
		return
	}
	edge := t.BorderStrong
	if !o.Enabled() {
		edge = t.Border
	}
	p.outline(r, r.Width/2, float32(m.Hairline()), edge)
	if o.option.Value == o.g.Current {
		dot := r.Inset(geom.NewUniformInsets(float32(m.SpaceNear()) / 2))
		p.round(dot, dot.Width/2, t.Accent)
	}
}

func (o *radioOption) draw(gc *unison.Canvas, _ geom.Rect) {
	r := o.ContentRect(false)
	x := r.X + o.indent()
	label, detail := o.layouts(max(1, r.Width-o.indent()))
	line := o.line(label)
	_, lh := label.Size()
	label.Draw(gc, x, r.Y+(line-lh)/2)
	if detail != nil {
		detail.Draw(gc, x, r.Y+line+float32(o.ui.Interface.SpaceTight()))
	}
}

// ProvideAccessibility names the group.
func (g *RadioGroup) ProvideAccessibility(b *unison.AccessibilityBuilder) {
	n := b.Node()
	if n.Role == role.Auto {
		n.Role = role.Group
	}
	n.Name = g.Label
}

// ProvideAccessibility reads an option as its label and its detail, and
// whether it is the one chosen.
func (o *radioOption) ProvideAccessibility(b *unison.AccessibilityBuilder) {
	n := b.Node()
	if n.Role == role.Auto {
		n.Role = role.RadioButton
	}
	n.Name = plainWords(o.option.Label)
	if o.option.Detail != "" {
		n.Name = plainWords(o.option.Label) + ". " + o.option.Detail
	}
	n.HasCheck = true
	n.Checked = check.Off
	if o.option.Value == o.g.Current {
		n.Checked = check.On
	}
	if o.Enabled() {
		n.Actions = n.Actions.With(accessibility.Press)
	}
}

// PerformAccessibilityAction chooses the option for a screen reader.
func (o *radioOption) PerformAccessibilityAction(req accessibility.ActionRequest) bool {
	if req.Action != accessibility.Press || !o.Enabled() {
		return false
	}
	o.fire()
	return true
}

// accessWords are the option's words for its access key.
func (o *radioOption) accessWords() string { return o.option.Label }

// accessPress chooses the option, as its access key does.
func (o *radioOption) accessPress() {
	if o.Enabled() {
		o.fire()
	}
}
