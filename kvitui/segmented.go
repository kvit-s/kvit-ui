package kvitui

import (
	"cmp"

	"github.com/kvit-s/kvit-ui/kvitui/palette"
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
	// is also what a screen reader is told, whatever Symbol or Picture is set,
	// with the MarkWords after it in a Select's list.
	Label string
	// Symbol is an optional meaning name drawn before the words of the
	// option's line in a Select's list, as a MenuItem's is. The closed select
	// never draws it. Segmented and DualList ignore it.
	Symbol string
	// Picture is drawn before the words of the option's line in a Select's
	// list in place of Symbol, as a MenuItem's is: a choice naming something
	// with a picture of its own, such as a project's icon. The chosen line
	// draws its bullet (Windows form) or tick (macOS form) before it, and
	// the system's own menu on macOS draws no pictures and no symbols. The
	// closed select draws the chosen option's picture before its words where
	// Select.ShowPicture is set, and its words alone otherwise. Segmented draws
	// it before the segment's words. It keeps its own colours everywhere; one in
	// a single colour, such as a black logo, goes through InkPicture, which has
	// it follow the theme and the words beside it. DualList and ChoiceButton's
	// closed choice ignore it.
	Picture unison.Drawable
	// Mark is one short word or letter at the end of the option's line in a
	// Select's list, where a menu line has its shortcut, for one thing about the
	// choice that helps to tell it from the others: L, M or S for the size of an
	// agent. It is drawn as a neutral Chip, on the chosen line too, and the marks
	// of one list are one width, so that they stand in a column. Words too long
	// for the list are cut before it. The closed select never draws it, with or
	// without Select.ShowPicture, and typing finds an option by its Label alone.
	// Segmented, DualList and ChoiceButton's closed choice ignore it.
	Mark string
	// MarkWords says the Mark in full, such as "Large agent": a screen reader is
	// told it after the Label, or the Mark itself where MarkWords is empty. The
	// system's own menu on macOS, which draws no marks, writes it in parentheses
	// after the Label. With no Mark it is not used.
	MarkWords string
}

// markSaid is what the option's mark says in words, "" for an option without
// one.
func (o Option) markSaid() string {
	if o.Mark == "" {
		return ""
	}
	return cmp.Or(o.MarkWords, o.Mark)
}

// Segmented is one choice from two to five short options, all visible: a
// period (week, month, quarter, year) governing a whole screen, which should
// say what the screen is showing without being opened. Past about five
// options the segments grow too narrow for their words, and a select is the
// right control.
//
// The chosen segment is filled with the accent, the colour that means
// selection, with its label in the colour that contrasts with the fill and
// bold, and no outline of its own. A raised segment would look pressed.
//
// An option's Picture is drawn before its segment's words, the two centred
// together, for a choice of things known by their pictures, such as programs.
// It has the size and the gap a Select with ShowPicture gives its closed choice,
// the strip keeps its height, and the segment is wider by the picture and the
// gap. Options with a picture and options without can stand in one strip. An
// InkPicture has the colour of its segment's words in every state, whatever its
// own ink. A picture with colours of its own keeps them, and on the accent it
// stands on a small box of a field's ground, so that a logo as light as the
// accent can still be made out. A screen reader is told the option's label alone.
//
// A strip that cannot be used now, as SetEnabled makes it, has its words and
// pictures dimmed and the accent gone, and still shows which option is chosen.
// UnavailableReason says why, in a tooltip over the whole strip.
type Segmented struct {
	unison.Panel
	ui *UI
	// Label names the choice for a screen reader, such as "Theme".
	Label string
	// Current is the Value of the chosen option.
	Current string
	// OnChoose runs after an option is chosen, with its value.
	OnChoose func(value string)
	// UnavailableReason says why the strip cannot be used now, in a sentence
	// such as "The notes are being imported." While SetEnabled has the strip
	// disabled, it is the tooltip of every segment and a screen reader is told
	// it. It does not disable the strip, and is not shown while the strip is
	// enabled, so it can be set once and stay. Unlike a ChipButton's, it needs
	// SetEnabled(false) beside it.
	UnavailableReason string

	segments []*segment
	why      *Tooltip // UnavailableReason, over the strip
}

type segment struct {
	control
	s      *Segmented
	option Option
	mark   glide // the width of the accent mark under it, in Windows' look
	fade   fade  // its ground under the pointer as it changes, in Kvit's own look
}

// NewSegmented returns a choice of options, the first chosen.
func NewSegmented(ui *UI, label string, options ...Option) *Segmented {
	s := &Segmented{ui: ui, Label: label}
	s.Self = s
	for _, o := range options {
		seg := &segment{s: s, option: o}
		seg.Self = seg
		seg.initControl(ui, func() { s.Choose(seg.option.Value) }, unison.KeySpace)
		seg.rove(s.oneStop)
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
		edge := t.BorderStrong
		if !s.Enabled() {
			edge = t.Border
		}
		p.outline(r, radius, float32(m.Hairline()), edge)
	}
	// One tooltip for the strip rather than one for each segment, so that it
	// stays up as the pointer moves along. The keyboard never comes to a
	// disabled strip.
	s.why = AddTooltip(ui, s, s.unavailable)
	s.why.Whole, s.why.Focus = true, TipFocusNone
	return s
}

// unavailable is why the strip cannot be used, "" while it can.
func (s *Segmented) unavailable() string {
	if s.Enabled() {
		return ""
	}
	return s.UnavailableReason
}

// SetEnabled enables or disables the strip, every segment in it included. A
// disabled strip cannot be pressed or reached with Tab, a screen reader is told
// it is disabled, and it still shows which option is chosen, which Choose still
// changes for the app. Say why in UnavailableReason.
func (s *Segmented) SetEnabled(enabled bool) {
	s.Panel.SetEnabled(enabled)
	for _, g := range s.segments {
		g.SetEnabled(enabled)
	}
	if enabled {
		s.why.Hide()
	}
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
	s.oneStop()
	s.MarkForRedraw()
	if s.OnChoose != nil {
		s.OnChoose(value)
	}
}

// oneStop makes the strip one stop in the Tab order.
func (s *Segmented) oneStop() { oneStop(s.segments, (*segment).chosen) }

// wordsLook is the weight and the colour of the segment's words now.
func (g *segment) wordsLook() (weight int, ink palette.Color) {
	ui, t := g.ui, g.ui.Theme.Tokens()
	weight, ink = text.Regular, t.TextMuted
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
	if !g.Enabled() {
		ink = g.disabledInk()
	}
	return weight, ink
}

// disabledInk is the colour of the words of a segment that cannot be pressed:
// the theme's for disabled text. The Mac look fills the chosen segment over the
// strip's own fill, which on dark comes out as light as that colour, so there
// it is the system's ink on a disabled fill where that can be read better.
func (g *segment) disabledInk() palette.Color {
	t := g.ui.Theme.Tokens()
	l, ok := g.ui.systemLook()
	if !ok || l.look != LookMac || !g.chosen() {
		return t.TextDisabled
	}
	ground := l.c.FillDisabled.Over(l.solid(l.c.TrackOff))
	if own := l.c.OnAccentDisabled.Over(ground); palette.ContrastRatio(own, ground) > palette.ContrastRatio(t.TextDisabled, ground) {
		return own
	}
	return t.TextDisabled
}

func (g *segment) label() *text.Layout {
	weight, ink := g.wordsLook()
	return g.ui.Fonts.Layout([]text.Span{{Text: g.ui.CommandCase(g.option.Label), Style: g.ui.Type(RoleBody, weight, ink)}}, text.Options{})
}

// pictureRoom is the width the option's picture and the gap after it take
// before the words, nothing for no picture.
func (g *segment) pictureRoom() float32 {
	if !hasPicture(g.option.Picture) {
		return 0
	}
	side, gap := g.ui.pictureSize(false)
	return side + gap
}

// drawContent draws the option's picture and its words after it, centred
// together in box.
func (g *segment) drawContent(gc *unison.Canvas, box geom.Rect) {
	words, room := g.label(), g.pictureRoom()
	w, h := words.Size()
	x := box.X + (box.Width-room-w)/2
	if room > 0 {
		side, _ := g.ui.pictureSize(false)
		at := geom.NewRect(x, box.Y+(box.Height-side)/2, side, side)
		g.drawPlate(gc, at)
		beside := func(palette.Color) palette.Color {
			_, ink := g.wordsLook()
			return ink
		}
		// An InkPicture is dimmed by the colour of the words.
		_, inked := g.option.Picture.(*inkPicture)
		drawPicture(gc, g.ui, g.AsPanel(), g.option.Picture, at, beside, !g.Enabled() && !inked)
	}
	words.Draw(gc, x+room, box.Y+(box.Height-h)/2)
}

// drawPlate draws the ground a picture with colours of its own has on the
// accent of the chosen segment while it can be pressed, a little larger than
// the picture's box: that of a field, where a Select draws the same picture. An
// app's logo can be as light as the accent, and would then be told from it by
// its hue alone. An InkPicture has the colour of the words, which contrasts
// with the accent, and a system look fills the chosen segment with a button's
// ground, so neither has one.
func (g *segment) drawPlate(gc *unison.Canvas, picture geom.Rect) {
	if _, inked := g.option.Picture.(*inkPicture); inked || !g.chosen() || !g.Enabled() {
		return
	}
	if _, ok := g.ui.systemLook(); ok {
		return
	}
	m := g.ui.Interface
	around := toWholePixels(g.AsPanel(), picture).Inset(geom.NewUniformInsets(-float32(m.SpaceTight())))
	painterFor(gc, g.ui).round(around, float32(m.RadiusChip()), g.ui.Theme.Tokens().PopupBackground)
}

func (g *segment) chosen() bool { return g.option.Value == g.s.Current }

func (g *segment) sizes(geom.Size) (minSize, prefSize, maxSize geom.Size) {
	g.s.oneStop()
	m := g.ui.Interface
	w, _ := g.label().Size()
	h := float32(m.TabHeight() - 2*m.Hairline())
	pad := float32(m.SpaceLoose())
	if l, ok := g.ui.systemLook(); ok {
		h = l.px(l.m.ControlHeight) - float32(2*m.Hairline())
		pad = l.px(l.m.ButtonPadding)
	}
	// The least width has a picture's room added, so that the words keep theirs.
	size := geom.NewSize(max(w+2*pad, float32(m.Px(56)))+g.pictureRoom(), h)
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
	if !g.chosen() {
		var ground tokens.Tint
		if g.hovered && g.Enabled() {
			ground = tokens.Solid(t.HoverTint)
		}
		painterFor(gc, g.ui).roundGround(r, radius, g.fade.to(g.ui, g.AsPanel(), g.grounding(false), ground))
	}
	switch {
	case g.chosen() && !g.Enabled():
		// Without the accent, as a disabled check box is, and still marked by
		// more than the weight of its words.
		painterFor(gc, g.ui).outline(r, radius, float32(m.Hairline()), t.BorderStrong)
	case g.chosen():
		painterFor(gc, g.ui).round(r, radius, t.Accent)
	}
	if g.chosen() {
		// The words change colour at once, so the ground does as well.
		g.fade = fade{}
	}
	g.drawContent(gc, r)
}

// drawLook draws a segment in a system look: the chosen one raised as an
// ordinary button is, with Windows' accent pill under its words, and the
// others with a faint ground under the pointer and while pressed.
func (g *segment) drawLook(gc *unison.Canvas, l systemLook, r geom.Rect) {
	p := painterFor(gc, g.ui)
	radius := l.px(l.m.Radius)
	box := r
	mark := l.grown(&g.mark, g.AsPanel(), g.chosen())
	if g.chosen() {
		l.drawFace(p, r, radius, l.controlFace(g.Enabled(), false, g.hovered))
		box = l.bezel(r)
		l.drawUnderMark(p, box, g.Enabled(), g.pressed, g.hovered, mark)
	} else if ground := l.subtle(g.Enabled(), g.pressed, g.hovered); ground.Shown() {
		p.roundTint(r, radius, ground.Color, float32(ground.Share))
	}
	g.drawContent(gc, box)
}

// ProvideAccessibility names the strip as a list of tabs, and says why it
// cannot be used.
func (s *Segmented) ProvideAccessibility(b *unison.AccessibilityBuilder) {
	n := b.Node()
	if n.Role == role.Auto {
		n.Role = role.TabList
	}
	n.Name = s.Label
	n.Description = s.unavailable()
}

// ProvideAccessibility describes a segment as a tab that is or is not the
// chosen one. The chosen one, where a screen reader comes to the strip, says
// why the strip cannot be used, and the others do not repeat it.
func (g *segment) ProvideAccessibility(b *unison.AccessibilityBuilder) {
	n := b.Node()
	if n.Role == role.Auto {
		n.Role = role.Tab
	}
	n.Name = g.ui.CommandCase(g.option.Label)
	n.Selectable, n.Selected = true, g.chosen()
	if g.chosen() {
		n.Description = g.s.unavailable()
	}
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
