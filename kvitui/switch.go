package kvitui

import (
	"math"
	"time"

	"github.com/kvit-s/kvit-ui/kvitui/palette"
	"github.com/kvit-s/kvit-ui/kvitui/text"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/accessibility"
	"github.com/richardwilkes/unison/enums/check"
	"github.com/richardwilkes/unison/enums/role"
)

// Switch is an option that is on or off and takes effect the moment it moves,
// where a Check is a value in a form that takes effect when the form is
// submitted: a settings row that applies at once is a switch, and a row of
// options above a Save button is checkboxes. The knob moves as well as the
// track filling, so the state is told by position as well as by colour.
//
// The macOS form keeps the switch for a setting of large scope and draws any
// other on/off option as a checkbox, where the Windows form draws a switch
// for every option that applies at once (CTL-2): set SmallScope on one that
// governs a single thing, such as whether one agent is offered.
type Switch struct {
	control
	// Text is what the switch turns on.
	Text string
	// Name names the switch for a screen reader where it has no Text, as in
	// a SettingRow, which sets it.
	Name string
	// Checked is whether it is on.
	Checked bool
	// SmallScope marks an option of narrow reach, which the macOS form draws
	// as a checkbox, without the On or Off the Windows form says beside a
	// switch; it acts at once either way.
	SmallScope bool
	// OnText and OffText are what the switch says after its Text while it
	// is on and while it is off, in place of the On and Off the Windows form
	// says (CTL-6), such as why a switch that cannot be pressed stays on:
	// "Needed for Ask", with the whole reason in its tooltip. They are said
	// on every form, the macOS form and a checkbox included, where no On or
	// Off is; in the muted text colour even while the switch is disabled, so
	// that they can be read; and to a screen reader as the switch's
	// description. "" keeps On or Off on the Windows form and says nothing
	// on the macOS form.
	OnText, OffText string
	// OnChange runs after a press, with the new state.
	OnChange func(checked bool)

	track  *unison.Panel
	knob   float32 // where the knob is drawn, 0 off to 1 on
	moving bool
	// place, tall and wide are where the knob is and its size in a system
	// look, on their way there.
	place, tall, wide glide
}

// NewSwitch returns a switch that is off.
func NewSwitch(ui *UI, label string) *Switch {
	s := &Switch{Text: label}
	s.Self = s
	s.initControl(ui, s.toggle, unison.KeySpace)
	s.track = unison.NewPanel()
	s.track.DrawCallback = s.drawTrack
	s.AddChild(s.track)
	s.passPointer(s.track)
	s.SetLayout(syncing{Layout: switchLayout{s}, sync: s.sync})
	s.DrawCallback = s.drawLabel
	return s
}

func (s *Switch) toggle() {
	s.Checked = !s.Checked
	s.slide()
	if s.OnChange != nil {
		s.OnChange(s.Checked)
	}
}

// sync puts the knob where the state says when nothing is moving it, so a
// switch set by its owner is drawn set.
func (s *Switch) sync() {
	if !s.moving {
		s.knob = s.target()
	}
}

func (s *Switch) target() float32 {
	if s.Checked {
		return 1
	}
	return 0
}

// asCheck reports whether the switch is drawn as a checkbox, as the macOS
// form draws an option of small scope.
func (s *Switch) asCheck() bool { return s.SmallScope && s.ui.form == FormMac }

// slide moves the knob to the state over 120 ms, easing out, or at once when
// motion is reduced or the switch is drawn as a checkbox. In a system look
// drawLookTrack moves it, as the look does.
func (s *Switch) slide() {
	scale := s.ui.Theme.MotionScale()
	if _, ok := s.systemLook(); ok || scale == 0 || s.Window() == nil || s.asCheck() {
		s.knob = s.target()
		s.MarkForRedraw()
		return
	}
	from, start := s.knob, time.Now()
	s.moving = true
	var step func()
	step = func() {
		t := min(1, float64(time.Since(start))/(120*scale*float64(time.Millisecond)))
		to := s.target()
		s.knob = from + (to-from)*float32(1-math.Pow(1-t, 3))
		s.MarkForRedraw()
		if t >= 1 {
			s.knob, s.moving = to, false
			return
		}
		unison.InvokeTaskAfter(step, 16*time.Millisecond)
	}
	unison.InvokeTaskAfter(step, 16*time.Millisecond)
}

// focusRing puts the ring around the track, or the box. Windows puts it
// around the whole switch, its words included.
func (s *Switch) focusRing() (*unison.Panel, float32, bool) {
	if s.asCheck() {
		if l, ok := s.ui.systemLook(); ok {
			if l.m.CheckRingAround {
				return s.AsPanel(), l.px(l.m.Radius), s.KeyboardFocus()
			}
			return s.track, l.px(l.m.CheckRadius), s.KeyboardFocus()
		}
		return s.track, float32(s.ui.Interface.RadiusBar()), s.KeyboardFocus()
	}
	if l, ok := s.systemLook(); ok {
		if l.look == LookWindows {
			return s.AsPanel(), l.px(l.m.Radius), s.KeyboardFocus()
		}
		return s.track, l.px(l.m.TrackHeight) / 2, s.KeyboardFocus()
	}
	return s.track, float32(s.ui.Interface.Px(16)) / 2, s.KeyboardFocus()
}

// ringBox is the part of the switch the ring goes round in a look that rings
// a control's words as well as its mark, as Windows does: the track or box
// and the words, rather than the whole row the switch may fill.
func (s *Switch) ringBox() (geom.Rect, bool) {
	l, ok := s.ui.systemLook()
	if !ok || !l.m.CheckRingAround {
		return geom.Rect{}, false
	}
	mark := s.track.FrameRect()
	end := mark.Right()
	if w, _ := s.label().Size(); w > 0 {
		end = s.ContentRect(false).X + float32(checkPadding) + s.mark() + w
	}
	return l.aroundWords(mark, end, s.ContentRect(false)), true
}

// systemLook is the system look the switch is drawn in, or false in Kvit's
// own look and when it is drawn as a checkbox, which is drawn as a Check is.
func (s *Switch) systemLook() (systemLook, bool) {
	if s.asCheck() {
		return systemLook{}, false
	}
	return s.ui.systemLook()
}

// mark is the width of what is drawn before the words, the track or the
// box, with the space after it.
func (s *Switch) mark() float32 {
	m := s.ui.Interface
	if s.asCheck() {
		box, gap, _ := s.ui.checkSizes()
		return box + gap
	}
	if l, ok := s.systemLook(); ok {
		return l.px(l.m.TrackWidth) + l.px(l.m.SwitchGap)
	}
	return float32(m.Px(28) + m.Space())
}

// words is the style of the switch's words in the ink given.
func (s *Switch) words(ink palette.Color) text.Style { return s.ui.controlWords(ink) }

// label is the switch's words and what it says after them. They have no ground
// of their own, so they are in the colour of words on the row the switch is in.
func (s *Switch) label() *text.Layout {
	ui, t := s.ui, s.ui.Theme.Tokens()
	ink := ui.wordInk(s.AsPanel(), t.TextPrimary)
	if !s.Enabled() {
		ink = t.TextDisabled
	}
	spans := ui.accessSpans(s.AsPanel(), plainWords(s.Text), s.words(ink))
	if state, own := s.state(); state != "" {
		if s.Text != "" {
			state = "  " + state
		}
		muted := ui.wordInk(s.AsPanel(), t.TextMuted)
		if !s.Enabled() && !own {
			muted = t.TextDisabled
		}
		spans = append(spans, text.Span{Text: state, Style: s.words(muted)})
	}
	return ui.Fonts.Layout(spans, text.Options{})
}

// state is what the switch says after its words, and whether the app gave
// it: OnText or OffText, or else On or Off on the Windows form, which says
// the state beside a switch (CTL-6, decided Q-44).
func (s *Switch) state() (string, bool) {
	own := s.OffText
	if s.Checked {
		own = s.OnText
	}
	switch {
	case own != "":
		return own, true
	case s.ui.form != FormWindows:
		return "", false
	case s.Checked:
		return "On", false
	}
	return "Off", false
}

type switchLayout struct{ s *Switch }

func (l switchLayout) LayoutSizes(*unison.Panel, geom.Size) (minSize, prefSize, maxSize geom.Size) {
	m := l.s.ui.Interface
	w, h := l.s.label().Size()
	height := float32(m.ControlHeight())
	if look, ok := l.s.systemLook(); ok {
		// As tall as a button in the look.
		height = look.px(look.m.ControlHeight)
	}
	if l.s.asCheck() {
		_, _, height = l.s.ui.checkSizes()
	}
	size := geom.NewSize(float32(2*checkPadding)+l.s.mark()+w, max(height, h))
	return size, size, geom.NewSize(unison.DefaultMaxSize, size.Height)
}

func (l switchLayout) PerformLayout(target *unison.Panel) {
	m := l.s.ui.Interface
	r := target.ContentRect(false)
	h, w := float32(m.Px(16)), float32(m.Px(28))
	if l.s.asCheck() {
		h, _, _ = l.s.ui.checkSizes()
		w = h
	}
	if look, ok := l.s.systemLook(); ok {
		h, w = look.px(look.m.TrackHeight), look.px(look.m.TrackWidth)
	}
	l.s.track.SetFrameRect(geom.NewRect(r.X+checkPadding, r.Y+(r.Height-h)/2, w, h))
}

func (s *Switch) drawTrack(gc *unison.Canvas, _ geom.Rect) {
	ui, t, m := s.ui, s.ui.Theme.Tokens(), s.ui.Interface
	if s.asCheck() {
		drawCheckBox(gc, ui, s.track.ContentRect(false), boxState{on: s.Checked, enabled: s.Enabled(), hovered: s.hovered, pressed: s.pressed})
		return
	}
	p := painterFor(gc, ui)
	if look, ok := s.systemLook(); ok {
		s.drawLookTrack(p, look)
		return
	}
	r := s.track.ContentRect(false)
	on := s.Checked && s.Enabled()
	ground, edge := t.ChipBackground, t.BorderStrong
	if on {
		ground = t.Accent
	}
	if !s.Enabled() {
		edge = t.Border
	}
	p.round(r, r.Height/2, ground)
	p.outline(r, r.Height/2, float32(m.Hairline()), edge)
	tight := float32(m.SpaceTight())
	size := r.Height - float32(m.SpaceSnug())
	x := r.X + tight + s.knob*(r.Width-size-2*tight)
	ink := t.TextMuted
	if on {
		ink = tokens.LabelOn(t.Accent)
	}
	p.round(geom.NewRect(x, r.Y+tight, size, size), size/2, ink)
}

func (s *Switch) drawLabel(gc *unison.Canvas, _ geom.Rect) {
	r := s.ContentRect(false)
	l := s.label()
	_, h := l.Size()
	l.Draw(gc, r.X+float32(checkPadding)+s.mark(), r.Y+(r.Height-h)/2)
}

// ProvideAccessibility describes the switch as a box that is ticked or not.
func (s *Switch) ProvideAccessibility(b *unison.AccessibilityBuilder) {
	n := b.Node()
	if n.Role == role.Auto {
		n.Role = role.CheckBox
	}
	n.Name = plainWords(s.Text)
	if n.Name == "" {
		n.Name = s.Name
	}
	n.HasCheck = true
	n.Checked = check.Off
	if s.Checked {
		n.Checked = check.On
	}
	if state, own := s.state(); own {
		n.Description = state
	}
	if s.Enabled() {
		n.Actions = n.Actions.With(accessibility.Press)
	}
}

// PerformAccessibilityAction turns the switch over for a screen reader.
func (s *Switch) PerformAccessibilityAction(req accessibility.ActionRequest) bool {
	if req.Action != accessibility.Press || !s.Enabled() {
		return false
	}
	s.fire()
	return true
}

// accessWords are the switch's words for its access key.
func (s *Switch) accessWords() string { return s.Text }

// accessPress turns the switch over, as its access key does.
func (s *Switch) accessPress() {
	if s.Enabled() {
		s.fire()
	}
}

// drawLookTrack draws the track and knob in a system look. Off, the track
// is outlined and lightly filled, with a knob in a text colour; on, it is
// filled with the accent and the knob is in the colour of words on it.
// Windows grows the knob under the pointer and stretches it while pressed,
// and the Mac's white knob has a shadow; both move it, so the state is told
// by position as well as by colour.
func (s *Switch) drawLookTrack(p painter, l systemLook) {
	c, m := l.c, l.m
	r := s.track.ContentRect(false)
	enabled := s.Enabled()
	on := s.Checked
	fill, stroke, knob := c.TrackOff, c.TrackStroke, c.KnobOff
	switch {
	case on && !enabled:
		fill, stroke, knob = c.TrackOnDisabled, tokens.Tint{}, c.KnobOnDisabled
	case on && s.pressed:
		fill, stroke, knob = c.AccentPressed, tokens.Tint{}, c.KnobOn
	case on && s.hovered:
		fill, stroke, knob = c.AccentHover, tokens.Tint{}, c.KnobOn
	case on:
		fill, stroke, knob = c.Accent, tokens.Tint{}, c.KnobOn
	case !enabled:
		fill, stroke, knob = c.TrackOffDisabled, c.TrackStrokeDisabled, c.KnobOffDisabled
	case s.pressed:
		fill = c.TrackOffPressed
	case s.hovered:
		fill = c.TrackOffHover
	}
	radius := r.Height / 2
	if fill.Shown() {
		p.roundTint(r, radius, fill.Color, float32(fill.Share))
	}
	if stroke.Shown() {
		p.outlineTint(r, radius, float32(s.ui.Interface.Hairline()), stroke)
	}
	kh := l.px(m.Knob)
	kw := kh
	switch {
	case !enabled:
	case s.pressed:
		kh, kw = l.px(m.KnobHover), l.px(m.KnobPressed)
	case s.hovered:
		kh, kw = l.px(m.KnobHover), l.px(m.KnobHover)
	}
	at := s.target()
	if k, ok := s.ui.lookMotion(); ok {
		at = s.place.to(s.ui, s.AsPanel(), at, k.Knob)
		kh, kw = s.tall.to(s.ui, s.AsPanel(), kh, k.KnobSize), s.wide.to(s.ui, s.AsPanel(), kw, k.KnobSize)
	}
	// The knob keeps as far from the track's end as from its top and
	// bottom, wherever it is.
	inset := (r.Height - kh) / 2
	x := r.X + inset + at*(r.Width-kw-2*inset)
	k := geom.NewRect(x, r.Y+inset, kw, kh)
	if shadow := c.KnobShadow; shadow.Shown() {
		if !enabled {
			// A disabled switch is drawn fainter as a whole, its shadow
			// included.
			shadow = shadow.At(0.5)
		}
		below := k
		below.Y += float32(s.ui.Interface.Hairline())
		p.roundTint(below, kh/2, shadow.Color, float32(shadow.Share))
	}
	p.roundTint(k, kh/2, knob.Color, float32(knob.Share))
}
