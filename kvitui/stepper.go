package kvitui

import (
	"math"
	"strconv"
	"time"

	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/accessibility"
	"github.com/richardwilkes/unison/enums/align"
	"github.com/richardwilkes/unison/enums/mod"
	"github.com/richardwilkes/unison/enums/role"
)

// Stepper is a number with a minus and a plus beside it: an interface size, a
// column count, a number of days. It is for a small whole-number range a
// reader adjusts by one or two, which is where a slider is wrong: a slider
// makes a precise value hard to hit and does not say what the value is.
//
// In Kvit's own look the number, with its unit, stands in the middle between
// the minus and the plus, in a room as wide for every number of the range.
//
// In a system look it is drawn as the system draws its own: on Windows a
// number box's frame with the number and the up and down buttons in it, and
// on the Mac the number with the two halves of one small button after it, up
// above down. The number is not typed in any look, so the frame on Windows
// has a button's outline rather than the line that marks a text field.
//
// A click on a button changes the number by a step. When the button is held,
// the number goes on changing until it is released, the pointer leaves the
// button or the number reaches the end of the range.
//
// On the Windows form, while the keyboard is on either button, Up and Down
// change the number by a step, and Page Up and Page Down by ten (CTL-9).
// They stop at the ends of the range. With AnnouncedFrom or AnnouncedTo set,
// Page Up and Page Down do nothing, since ten steps would run past an end
// that is there only to reach the neighbouring value.
type Stepper struct {
	unison.Panel
	ui *UI
	// Label names what the number is, such as "Interface size".
	Label string
	// Unit follows the number, in the muted colour.
	Unit string
	// Value is the number.
	Value int
	// From and To are the ends of the range; Step is how far a press moves.
	From, To, Step int
	// OnChange runs after a press changes the value, with the new value.
	OnChange func(value int)
	// Follow, when set, gives the value from whatever owns it, read before
	// every layout, so the stepper shows the owner's value when it changes
	// elsewhere.
	Follow func() int
	// AnnouncedFrom and AnnouncedTo, when set, are the range a screen
	// reader is told, in place of From and To: for a dial whose ends
	// carry into a neighbouring value, such as an hour dial crossing
	// midnight, whose own range is the hours of a day.
	AnnouncedFrom, AnnouncedTo *int
	// Shown, when set, gives the number and the unit shown for a value, in
	// place of the value and Unit, read before every layout: the interface
	// size is shown as a percentage in a system look. The number then keeps
	// the width of the widest one it can show.
	Shown func(value int) (number, unit string)

	minus, plus *IconButton
	figure      *Figure
	room        *fixedSize    // holds the number's width
	holder      *unison.Panel // the panel it is the layout of
	presses     int           // counts presses of the buttons, so a late repeat can tell its press is over
}

// NewInterfaceSizeStepper returns the stepper an app's settings show the
// interface size with: following the UI's interface size and setting it,
// and shown as the UI shows it, in pixels in Kvit's own look and as a
// percentage of the system's own sizes in a system look
// (UI.InterfaceSizeShown).
func NewInterfaceSizeStepper(ui *UI) *Stepper {
	s := NewStepper(ui, "Interface size", tokens.MinInterfaceSize, tokens.MaxInterfaceSize)
	s.Value, s.Unit = ui.Interface.FontSize(), "px"
	s.Follow = ui.Interface.FontSize
	s.OnChange = ui.Interface.SetFontSize
	s.Shown = ui.InterfaceSizeShown
	return s
}

// NewStepper returns a stepper over a range, at its lowest value.
func NewStepper(ui *UI, label string, from, to int) *Stepper {
	s := &Stepper{ui: ui, Label: label, From: from, To: to, Step: 1, Value: from}
	s.Self = s
	s.minus = NewIconButton(ui, "minus", "")
	s.plus = NewIconButton(ui, "plus", "")
	for _, b := range []*IconButton{s.minus, s.plus} {
		b.Form, b.Size = Ordinary, Px(22)
	}
	s.minus.OnClick = func() { s.apply(s.Value - s.Step) }
	s.plus.OnClick = func() { s.apply(s.Value + s.Step) }
	s.repeatWhileHeld(s.minus, -1)
	s.repeatWhileHeld(s.plus, 1)
	s.figure = NewFigure(ui, "", "")
	// One width for every number of the range, so what is beside it does not
	// shuffle sideways each time the number gains or loses a digit. sync sets
	// it.
	width := Width(ui, Px(34), s.figure)
	s.room, s.holder = width.Layout().(*fixedSize), width
	for _, p := range []unison.Paneler{s.minus, width, s.plus} {
		p.AsPanel().SetLayoutData(&unison.FlexLayoutData{VAlign: align.Middle})
		s.AddChild(p)
	}
	own := &spaced{FlexLayout: unison.FlexLayout{Columns: 3, VAlign: align.Middle}, ui: ui, gap: SizeSpaceSnug, horizontal: true}
	s.SetLayout(syncing{Layout: stepperLayout{Layout: own, s: s}, sync: s.sync})
	s.DrawCallback = s.drawLook
	// The keys are the stepper's rather than its buttons', since a button is
	// disabled at the end of the range and unison gives it none there.
	s.KeyDownCallback = s.stepKey
	for _, b := range []*IconButton{s.minus, s.plus} {
		draw := b.DrawCallback
		b.DrawCallback = func(gc *unison.Canvas, dirty geom.Rect) {
			if l, ok := ui.systemLook(); ok {
				f := b.FrameRect()
				box := l.bezel(s.lookBox(l))
				box.X, box.Y = box.X-f.X, box.Y-f.Y
				ground := l.stepGround(b.Enabled(), b.pressed, b.hovered)
				ground = b.fade.to(ui, b.AsPanel(), b.grounding(false), ground)
				l.drawStep(painterFor(gc, ui), b.ContentRect(false), box, ground, b.Symbol, b.Enabled(), b.pressed)
				return
			}
			draw(gc, dirty)
		}
		b.ringRadius = func() float32 {
			if l, ok := ui.systemLook(); ok {
				return l.px(l.m.Radius)
			}
			return float32(ui.Interface.RadiusControl())
		}
	}
	return s
}

// stepperLayout lays a stepper out in Kvit's own look with the layout it
// holds, the minus, the number and the plus in a row, and in a system look
// as the system lays out its own.
type stepperLayout struct {
	unison.Layout
	s *Stepper
}

// LayoutSizes implements unison.Layout.
func (o stepperLayout) LayoutSizes(target *unison.Panel, hint geom.Size) (minSize, prefSize, maxSize geom.Size) {
	if l, ok := o.s.ui.systemLook(); ok {
		size := o.s.lookSize(l)
		return size, size, size
	}
	return o.Layout.LayoutSizes(target, hint)
}

// PerformLayout implements unison.Layout.
func (o stepperLayout) PerformLayout(target *unison.Panel) {
	s := o.s
	l, ok := s.ui.systemLook()
	if !ok {
		o.Layout.PerformLayout(target)
		return
	}
	m := l.m
	size, number := s.lookSize(l), preferred(s.figure)
	r := target.ContentRect(false)
	r.Y += (r.Height - size.Height) / 2
	w, h, gap := l.px(m.StepWidth), l.px(m.StepHeight), l.px(m.StepGap)
	x := r.X + size.Width
	place := func(x float32) {
		s.holder.SetFrameRect(geom.NewRect(x, r.Y+(size.Height-number.Height)/2, number.Width, number.Height))
	}
	if m.StepStacked {
		// The number ends beside the buttons, however many digits it has.
		box := s.lookBox(l)
		s.plus.SetFrameRect(geom.NewRect(box.X, box.Y, w, h))
		s.minus.SetFrameRect(geom.NewRect(box.X, box.Y+h, w, l.bezel(box).Height-h))
		place(box.X - gap - number.Width)
		return
	}
	y := r.Y + (size.Height-h)/2
	s.minus.SetFrameRect(geom.NewRect(x-gap-w, y, w, h))
	s.plus.SetFrameRect(geom.NewRect(x-2*(gap+w), y, w, h))
	place(r.X + l.px(m.FieldPaddingLeft))
}

// lookSize is the stepper's size in a system look: the number's room, with
// the space a text field leaves round its text and the two buttons on
// Windows, and with the one small button after it on the Mac.
func (s *Stepper) lookSize(l systemLook) geom.Size {
	m := l.m
	room, w, gap := float32(s.room.w(s.ui.Interface)), l.px(m.StepWidth), l.px(m.StepGap)
	if m.StepStacked {
		return geom.NewSize(room+gap+w, l.px(m.ControlHeight))
	}
	return geom.NewSize(l.px(m.FieldPaddingLeft)+room+l.px(m.FieldPaddingRight)+2*(gap+w), l.px(m.ControlHeight))
}

// lookBox is the part of the stepper drawn as a control in a system look:
// all of it on Windows, and the button after the number on the Mac.
func (s *Stepper) lookBox(l systemLook) geom.Rect {
	size, r := s.lookSize(l), s.ContentRect(false)
	box := geom.NewRect(r.X, r.Y+(r.Height-size.Height)/2, size.Width, size.Height)
	if w := l.px(l.m.StepWidth); l.m.StepStacked {
		box.X, box.Width = box.Right()-w, w
	}
	return box
}

// drawLook draws the ground and outline the number and the buttons are in,
// in a system look; Kvit's own look draws none.
func (s *Stepper) drawLook(gc *unison.Canvas, _ geom.Rect) {
	if l, ok := s.ui.systemLook(); ok {
		l.drawFace(painterFor(gc, s.ui), s.lookBox(l), l.px(l.m.Radius), l.controlFace(true, false, false))
	}
}

func (s *Stepper) sync() {
	if s.Follow != nil {
		s.Value = s.Follow()
	}
	parts := []unison.Paneler{s.minus, s.holder, s.plus}
	s.minus.Symbol, s.plus.Symbol = "minus", "plus"
	_, inLook := s.ui.lookMetrics()
	// In a system look stepperLayout places the number as the system does.
	s.figure.centred = !inLook
	if inLook {
		// The systems draw arrows, the up one first, which is also the order
		// Tab takes them in.
		parts = []unison.Paneler{s.holder, s.plus, s.minus}
		s.minus.Symbol, s.plus.Symbol = "chevron-down", "chevron-up"
	}
	showOnly(s.AsPanel(), parts...)
	s.figure.Value, s.figure.Unit = s.shown(s.Value)
	// Digits are all one width, so the widest number is at an end of the
	// range, or is a value outside it.
	values := []int{s.From, s.To, s.Value}
	if s.Shown != nil {
		for v := s.From; v <= s.To && v-s.From < maxShownWidths; v++ {
			values = append(values, v)
		}
	}
	s.roomFor(values)
	what := lowerFirst(s.Label)
	s.minus.Label, s.plus.Label = "Decrease "+what, "Increase "+what
	s.minus.SetEnabled(s.Value > s.From)
	s.plus.SetEnabled(s.Value < s.To)
}

// roomFor makes the number's room as wide as the widest of the values needs.
// It is no narrower than the 34 pixels a short number has, except on the Mac, where the number ends beside the buttons and a wider room would
// show as a space before it.
func (s *Stepper) roomFor(values []int) {
	widest := float32(0)
	for _, v := range values {
		s.figure.Value, s.figure.Unit = s.shown(v)
		widest = max(widest, preferred(s.figure).Width)
	}
	s.figure.Value, s.figure.Unit = s.shown(s.Value)
	room := int(math.Ceil(float64(widest)))
	s.room.w = func(m *tokens.Interface) int {
		if l, ok := s.ui.lookMetrics(); ok && l.StepStacked {
			return room
		}
		return max(m.Px(34), room)
	}
}

// maxShownWidths is how many values a stepper with Shown measures to find
// its widest: all of a short range, such as the interface size's fifteen.
const maxShownWidths = 64

// shown is the number and unit shown for a value.
func (s *Stepper) shown(value int) (number, unit string) {
	if s.Shown != nil {
		return s.Shown(value)
	}
	return strconv.Itoa(value), s.Unit
}

// How long a button is held before the number goes on changing, and how long
// there is between two changes then.
const (
	holdBeforeRepeat = 500 * time.Millisecond
	repeatEvery      = 100 * time.Millisecond
)

// repeatWhileHeld makes a button change the value again and again while it is
// held. A shorter press is the button's own and counts when it is released, so
// it can still be taken back by leaving the button first.
func (s *Stepper) repeatWhileHeld(b *IconButton, way int) {
	repeated := false
	was := 0 // the value before the last repeat
	down, up := b.MouseDownCallback, b.MouseUpCallback
	b.MouseDownCallback = func(where geom.Point, button, count int, mods mod.Modifiers) bool {
		if !down(where, button, count, mods) {
			return false
		}
		repeated = false
		s.presses++
		press := s.presses
		var again func()
		again = func() {
			if s.presses != press || b.Window() == nil {
				return
			}
			if b.pressed {
				s.sync()
				refused := repeated && s.Value == was
				repeated, was = true, s.Value
				if !refused && b.Enabled() && b.Window() != nil {
					s.apply(was + way*s.Step)
				}
				// It ends at the end of the range, once the stepper has left
				// its window, or when the owner of the value did not take the
				// last change.
				if refused || !b.Enabled() || b.Window() == nil {
					// unison tells a disabled button nothing of the release.
					b.pressed = false
					b.MarkForRedraw()
					return
				}
			}
			unison.InvokeTaskAfter(again, repeatEvery)
		}
		unison.InvokeTaskAfter(again, holdBeforeRepeat)
		return true
	}
	b.MouseUpCallback = func(where geom.Point, button int, mods mod.Modifiers) bool {
		s.presses++
		if repeated {
			// The release ends the changes and is not one more of them.
			b.pressed = false
		}
		return up(where, button, mods)
	}
}

// stepKey changes the value when a key press is one that does, and reports
// whether it is.
func (s *Stepper) stepKey(key unison.KeyCode, mods mod.Modifiers, _ bool) bool {
	steps := keySteps(key)
	if steps == 0 || s.ui.form != FormWindows || mods&mod.NonSticky != 0 {
		return false
	}
	if (steps == largeStep || steps == -largeStep) && (s.AnnouncedFrom != nil || s.AnnouncedTo != nil) {
		return false
	}
	s.apply(s.Value + steps*s.Step)
	return true
}

// apply moves the value within the range, and reports a change.
func (s *Stepper) apply(next int) {
	next = max(s.From, min(s.To, next))
	if next == s.Value {
		return
	}
	s.Value = next
	s.sync()
	s.MarkForLayoutAndRedraw()
	if s.OnChange != nil {
		s.OnChange(next)
	}
}

// ProvideAccessibility describes the stepper as a spin button with its
// value, range and step. unison reads a spin button as text and leaves its
// children out, so the minus and plus are offered as its decrement and
// increment actions instead.
func (s *Stepper) ProvideAccessibility(b *unison.AccessibilityBuilder) {
	n := b.Node()
	if n.Role == role.Auto {
		n.Role = role.SpinButton
	}
	n.Name = s.Label
	n.Value = joinWords(s.shown(s.Value))
	n.HasNumber = true
	n.Number, n.Min, n.Max, n.Step = float64(s.Value), float64(s.From), float64(s.To), float64(s.Step)
	if s.AnnouncedFrom != nil {
		n.Min = float64(*s.AnnouncedFrom)
	}
	if s.AnnouncedTo != nil {
		n.Max = float64(*s.AnnouncedTo)
	}
	if s.Value < s.To {
		n.Actions = n.Actions.With(accessibility.Increment)
	}
	if s.Value > s.From {
		n.Actions = n.Actions.With(accessibility.Decrement)
	}
}

// PerformAccessibilityAction raises or lowers the value by a step.
func (s *Stepper) PerformAccessibilityAction(req accessibility.ActionRequest) bool {
	switch req.Action {
	case accessibility.Increment:
		s.apply(s.Value + s.Step)
	case accessibility.Decrement:
		s.apply(s.Value - s.Step)
	default:
		return false
	}
	return true
}
