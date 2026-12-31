package kvitui

import (
	"slices"
	"weak"

	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/mod"
	"github.com/richardwilkes/unison/enums/role"
)

// Tooltip is a tooltip on any panel, given with AddTooltip: shown beside the
// panel half a second, or as long as Windows' hover time asks for, after the pointer comes to rest on it or the keyboard
// reaches it, placed and drawn as a control's own tooltip is. With every
// field at its zero value it behaves as a control's own does: the keyboard
// focus is watched, and the tooltip goes after long enough to read it and
// when the panel is pressed. Escape takes it away too while no popup is open,
// and so does Ctrl on the Windows form.
//
// Its words are read when it shows and not again while it is up. A tooltip
// may name something and may not be the only place its meaning lives.
type Tooltip struct {
	// Focus is how the tooltip learns that the keyboard is on the panel.
	Focus TipFocus
	// Keyboard, with TipFocusWatched, answers whether the focus just gained
	// came from the keyboard. Nil uses the rule Kvit's controls use: a key
	// moved the focus or Focus() asked for it, and a press did not.
	Keyboard func() bool
	// FocusAtOnce shows the tooltip for the keyboard without the half-second
	// pause.
	FocusAtOnce bool
	// Stays keeps the tooltip shown for as long as the pointer rests or the
	// keyboard stays. Without it the tooltip also goes after the time it
	// takes to read, at least three seconds or as long as Windows shows a
	// notification, and when a button goes down on
	// the panel.
	Stays bool
	// Whole shows the tooltip while the pointer rests anywhere over the panel,
	// the panels inside it included, for a row, a card or any other panel
	// whose content covers it: unison tells only the innermost panel under the
	// pointer that the pointer arrived, so without Whole a panel full of
	// labels shows its tooltip only over the gaps between them. The tooltip
	// stays up as the pointer moves from one part inside the panel to the
	// next.
	//
	// It is not shown over a part inside the panel that has words of its own
	// (TooltipWordsOf answers them) or the hover card of an amount, nor over a
	// control, whose press is not the panel's, and it shows again once the
	// pointer is back on the rest. A row, a card or a section heading that
	// cannot be pressed is not counted as a control, and neither is a segment
	// of a disabled Segmented that has a tooltip. What is inside the panel
	// may be replaced at any time. The words of the parts inside are asked as
	// the pointer moves over them.
	Whole bool
	// Leading puts the tooltip before the panel rather than after it, for a
	// mark that stands in front of the words it belongs to, which a tooltip
	// after the mark would cover. Where there is no room before the panel, as
	// at the window's left edge, it goes below the panel, or above it. On a
	// Chip it is then the only tooltip. The chip's own tooltip would open
	// under the chip, along the same words.
	Leading bool
	// Below shows the tooltip under the panel, or above it where the window
	// has no room below, for a small mark with words after it on the same
	// line, such as a chip in front of a name in a list. Without it the
	// tooltip goes beside the panel, over those words. It covers part of the
	// line below or above instead. A control in a row needs no Below: its
	// tooltip goes there by itself. With Leading set too, Below decides.
	Below bool
	// HoverTold leaves it to the caller to say, with SetHovered, whether the
	// pointer is on the panel, and neither the panel's own pointer callbacks
	// nor Whole is used for it: for a panel with a rule of its own for what
	// counts as the pointer being on it.
	HoverTold bool

	ui               *UI
	owner            *unison.Panel
	words            func() string
	hovered, focused bool
	// leaving says the pointer has left while the tooltip is up, until the
	// event that said so is over.
	leaving bool
	gen     int
	hide    func()
}

// TipFocus is how a Tooltip learns that the keyboard is on its panel.
type TipFocus int

const (
	// TipFocusWatched wraps the panel's focus callbacks.
	TipFocusWatched TipFocus = iota
	// TipFocusTold leaves it to the caller, who says with SetFocused.
	TipFocusTold
	// TipFocusNone never shows the tooltip for the keyboard.
	TipFocusNone
)

// tipSuppressor is a Kvit control, whose own tooltip stays away while one is
// added to it, so there are never two.
type tipSuppressor interface{ suppressOwnTip() }

// AddTooltip gives a panel a tooltip whose words are asked each time it is
// about to show; "" shows none. It wraps the panel's pointer and focus
// callbacks and calls the ones it replaced first, so set the panel's own
// before calling it. On a Kvit control the control's own tooltip no longer
// shows. It shows nothing outside a Kvit window.
func AddTooltip(ui *UI, owner unison.Paneler, words func() string) *Tooltip {
	p := owner.AsPanel()
	t := &Tooltip{ui: ui, owner: p, words: words}
	p.ClientData()[addedTipKey] = t
	if s, ok := p.Self.(tipSuppressor); ok {
		s.suppressOwnTip()
	}
	enter, exit, down := p.MouseEnterCallback, p.MouseExitCallback, p.MouseDownCallback
	gained, lost := p.GainedFocusCallback, p.LostFocusCallback
	p.MouseEnterCallback = func(where geom.Point, mods mod.Modifiers) bool {
		if enter != nil {
			enter(where, mods)
		}
		if !t.HoverTold && !t.Whole {
			t.arrive()
		}
		return false
	}
	p.MouseExitCallback = func() bool {
		if exit != nil {
			exit()
		}
		if !t.HoverTold && !t.Whole {
			t.leave()
		}
		return false
	}
	p.MouseDownCallback = func(where geom.Point, button, clicks int, mods mod.Modifiers) bool {
		if !t.Stays {
			// Gone until the pointer comes back or the keyboard arrives: the
			// focus the press gives must not bring it straight back.
			t.hovered = false
			t.Hide()
		}
		return down != nil && down(where, button, clicks, mods)
	}
	p.GainedFocusCallback = func() {
		if gained != nil {
			gained()
		}
		if t.Focus != TipFocusWatched {
			return
		}
		t.focused = t.keyboard()
		t.update(t.focused && !t.FocusAtOnce)
	}
	p.LostFocusCallback = func() {
		if lost != nil {
			lost()
		}
		if t.Focus != TipFocusWatched {
			return
		}
		t.focused = false
		t.update(false)
	}
	return t
}

// addedTipKey is where AddTooltip keeps the Tooltip in its panel's client
// data, for TooltipWordsOf.
const addedTipKey = "kvitui.addedTip"

// addedTip is the tooltip AddTooltip gave a panel, nil for none.
func addedTip(p *unison.Panel) *Tooltip {
	t, _ := p.ClientData()[addedTipKey].(*Tooltip)
	return t
}

// TooltipWordsOf returns the words a panel's tooltip shows now, "" for none.
// It includes tooltips added with AddTooltip, those of Kvit controls and
// chips, and the whole text of a label cut short. Tests use it to list
// what a person reads on hover, as uitest's word table does. A tooltip
// with Whole asks it which parts inside its panel answer for themselves.
func TooltipWordsOf(p unison.Paneler) string {
	panel := p.AsPanel()
	if t := addedTip(panel); t != nil {
		return t.Words()
	}
	switch c := panel.Self.(type) {
	case *Label:
		if !c.NoTooltip && c.Elided() {
			return c.Text
		}
	case interface{ TooltipWords() string }:
		return c.TooltipWords()
	}
	return ""
}

// keyboard reports whether the focus the panel just gained came from the
// keyboard.
func (t *Tooltip) keyboard() bool {
	if t.Keyboard != nil {
		return t.Keyboard()
	}
	if c, ok := t.owner.Self.(interface{ KeyboardFocus() bool }); ok {
		return c.KeyboardFocus()
	}
	return t.ui.keyTurn
}

// arrive says the pointer came to the panel. Coming back within the event in
// which it left, it changes nothing: the tooltip stays up, and goes when it
// would have gone.
func (t *Tooltip) arrive() {
	t.hovered = true
	if t.leaving {
		t.leaving = false
		return
	}
	t.update(true)
}

// leave says the pointer left the panel. A tooltip that is shown goes once the
// event is over, for the reason control.leaveTip gives.
func (t *Tooltip) leave() {
	t.hovered = false
	if t.hide == nil {
		t.update(false)
		return
	}
	t.leaving = true
	unison.InvokeTask(func() {
		if t.leaving {
			t.leaving = false
			t.update(false)
		}
	})
}

// update shows or hides the tooltip for the state as it is now, after the
// half-second pause when wait is set. Every change of state cancels a show
// that is waiting.
func (t *Tooltip) update(wait bool) {
	t.gen++
	if !t.hovered && !t.focused {
		if t.hide != nil {
			t.hide()
			t.hide = nil
		}
		return
	}
	if t.hide != nil {
		return
	}
	gen := t.gen
	show := func() {
		if gen != t.gen || t.hide != nil || (!t.hovered && !t.focused) {
			return
		}
		say := t.words()
		if say == "" {
			return
		}
		place := PlaceBeside(t.ui, t.owner)
		switch {
		case t.Below:
			place = placeUnder(t.ui, func() geom.Rect { return anchorIn(t.owner) })
		case t.Leading:
			place = placeBefore(t.ui, t.owner)
		}
		t.hide = t.ui.showTooltipAt(t.owner, say, place, t.Hide)
		if t.Stays {
			return
		}
		// For long enough to read (tiptimes.go).
		Later(t, t.ui.tips.stay(say), func(t *Tooltip) {
			if gen == t.gen && !t.Stays {
				t.Hide()
			}
		})
	}
	if wait {
		unison.InvokeTaskAfter(show, t.ui.tips.wait)
	} else {
		show()
	}
}

// Shown reports whether the tooltip is up.
func (t *Tooltip) Shown() bool { return t.hide != nil }

// Words are what the tooltip says now, "" for none.
func (t *Tooltip) Words() string { return t.words() }

// SetFocused says whether the keyboard is on the panel, for a tooltip whose
// Focus is TipFocusTold: typically called from the panel's own focus
// callbacks with whether its focus ring shows.
func (t *Tooltip) SetFocused(on bool) {
	t.focused = on
	t.update(on && !t.FocusAtOnce)
}

// SetHovered says whether the pointer is on the panel, for a tooltip with
// HoverTold: it shows half a second after the pointer arrived.
func (t *Tooltip) SetHovered(on bool) {
	t.hovered = on
	t.update(on)
}

// Hide takes the tooltip away, and cancels one about to show. It shows again
// the next time the pointer arrives or the keyboard does.
func (t *Tooltip) Hide() {
	t.gen++
	if t.hide != nil {
		t.hide()
		t.hide = nil
	}
}

// wholeTips follows the pointer over a window for the tooltips with Whole.
type wholeTips struct {
	at      geom.Point // where the pointer was last, in root coordinates
	inside  bool       // the pointer is in the window
	pending bool       // a look at where the pointer is waits for the event to end
	// told are the tooltips told that the pointer is on their panels, held
	// weakly, so a window never keeps a dropped panel alive.
	told []weak.Pointer[Tooltip]
}

// pointerAtForTips notes where the pointer is, in root coordinates, and tells
// the tooltips with Whole once the event is over: unison reports the pointer
// as gone and back each time it crosses from one panel to the next, so a
// tooltip told at once would close and open again.
func (w *Window) pointerAtForTips(where geom.Point, inside bool) {
	w.tips.at, w.tips.inside = where, inside
	if w.tips.pending {
		return
	}
	w.tips.pending = true
	unison.InvokeTask(func() {
		w.tips.pending = false
		if w.ui.windows[w.Window] == w { // still open
			w.tellWholeTips()
		}
	})
}

// tellWholeTips tells each tooltip with Whole whether the pointer is on its
// panel, where that changed.
func (w *Window) tellWholeTips() {
	var over []weak.Pointer[Tooltip]
	if w.tips.inside {
		for _, t := range w.wholeTipsAt(w.tips.at) {
			over = append(over, weak.Make(t))
		}
	}
	told := w.tips.told
	w.tips.told = over
	for _, p := range told {
		if t := p.Value(); t != nil && !slices.Contains(over, p) {
			t.SetHovered(false)
		}
	}
	for _, p := range over {
		if t := p.Value(); t != nil && !slices.Contains(told, p) {
			t.SetHovered(true)
		}
	}
}

// wholeTipsAt are the tooltips with Whole on the panels under a root point,
// innermost first, as far out as the first panel that answers for itself. The
// panels are asked only where a panel they sit in has such a tooltip.
func (w *Window) wholeTipsAt(where geom.Point) (over []*Tooltip) {
	q := w.underTooltips(where)
	for p := q; p != nil; p = p.Parent() {
		t := addedTip(p)
		if t == nil || !t.Whole || t.HoverTold {
			continue
		}
		for ; q != p; q = q.Parent() {
			if answersForItself(q, where) {
				return over
			}
		}
		over = append(over, t)
	}
	return over
}

// underTooltips is the innermost panel under a root point, looking past the
// tooltips shown there. The tooltip of a row as wide as its surface lies over
// the row's trailing half (PlaceBeside). If it counted as covering the row, it
// would go each time the pointer moved onto it and show again half a second
// later.
func (w *Window) underTooltips(where geom.Point) *unison.Panel {
	content := w.Content()
	at := content.PointFromRoot(where)
	for _, child := range content.Children() {
		if !child.Hidden && child.Accessibility.Role != role.Tooltip && at.In(child.FrameRect()) {
			return child.PanelAt(child.PointFromRoot(where))
		}
	}
	return content
}

// answersForItself reports whether a part inside a panel whose tooltip has
// Whole keeps that tooltip away while the pointer is at a root point over it:
// it is a control, or has words or a hover card of its own there.
func answersForItself(p *unison.Panel, where geom.Point) bool {
	switch c := p.Self.(type) {
	case *segment:
		// The words of a strip that cannot be used are over its segments.
		if c.Enabled() || TooltipWordsOf(c.s) == "" {
			return true
		}
	case pressTaker:
		if c.takesPress() {
			return true
		}
	case interface{ disclosesAt(where geom.Point) bool }:
		if c.disclosesAt(p.PointFromRoot(where)) {
			return true
		}
	case *Label:
		// One whose text can be selected has the keyboard once it is pressed,
		// and is words all the same.
	case *unison.ScrollBar:
		return true
	default:
		// A control that is not built on Kvit's own, such as a table's body
		// or a widget of unison's.
		if p.Focusable() {
			return true
		}
	}
	return p.Tooltip != nil || TooltipWordsOf(p) != ""
}
