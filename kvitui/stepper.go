package kvitui

import (
	"math"
	"strconv"

	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/accessibility"
	"github.com/richardwilkes/unison/enums/align"
	"github.com/richardwilkes/unison/enums/role"
)

// Stepper is a number with a minus and a plus beside it: an interface size, a
// column count, a number of days. It is for a small whole-number range a
// reader adjusts by one or two, which is where a slider is wrong: a slider
// makes a precise value hard to hit and does not say what the value is.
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
	// Shown, when set, gives the number and the unit shown for a value, in
	// place of the value and Unit, read before every layout: the interface
	// size is shown as a percentage in a system look. The number then keeps
	// the width of the widest one it can show.
	Shown func(value int) (number, unit string)

	minus, plus *IconButton
	figure      *Figure
	room        *fixedSize // holds the number's width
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
	s.figure = NewFigure(ui, "", "")
	// A fixed width, so what is beside it does not shuffle sideways each time
	// the number gains or loses a digit.
	width := Width(ui, Px(34), s.figure)
	s.room = width.Layout().(*fixedSize)
	for _, p := range []unison.Paneler{s.minus, width, s.plus} {
		p.AsPanel().SetLayoutData(&unison.FlexLayoutData{VAlign: align.Middle})
		s.AddChild(p)
	}
	s.SetLayout(syncing{Layout: &spaced{FlexLayout: unison.FlexLayout{Columns: 3, VAlign: align.Middle}, ui: ui, gap: SizeSpaceSnug, horizontal: true}, sync: s.sync})
	return s
}

func (s *Stepper) sync() {
	if s.Follow != nil {
		s.Value = s.Follow()
	}
	s.figure.Value, s.figure.Unit = s.shown(s.Value)
	s.room.w = Px(34)
	if s.Shown != nil {
		widest := float32(0)
		for v := s.From; v <= s.To && v-s.From < maxShownWidths; v++ {
			s.figure.Value, s.figure.Unit = s.Shown(v)
			widest = max(widest, preferred(s.figure).Width)
		}
		s.figure.Value, s.figure.Unit = s.shown(s.Value)
		room := int(math.Ceil(float64(widest)))
		s.room.w = func(m *tokens.Interface) int { return max(m.Px(34), room) }
	}
	what := lowerFirst(s.Label)
	s.minus.Label, s.plus.Label = "Decrease "+what, "Increase "+what
	s.minus.SetEnabled(s.Value > s.From)
	s.plus.SetEnabled(s.Value < s.To)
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
