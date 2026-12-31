package kvitui

import (
	"github.com/kvit-s/kvit-ui/kvitui/text"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/align"
	"github.com/richardwilkes/unison/enums/role"
)

// ShowTooltip shows a tooltip beside an anchor until the returned function is
// called, placed as a control's own tooltip is. A tooltip may name something
// and may not be the only place its meaning lives: a control explained only
// by its tooltip is unusable on a keyboard, a screen reader or a touch screen.
// It does nothing outside a Kvit window.
func (u *UI) ShowTooltip(anchor unison.Paneler, words string) (hide func()) {
	return u.showTooltipAt(anchor, words, PlaceBeside(u, anchor), nil)
}

// showTooltipAt is ShowTooltip with the tooltip where place puts it. dismiss
// runs when the reader takes it away with a key; nil hides it.
func (u *UI) showTooltipAt(anchor unison.Paneler, words string, place func(bounds geom.Rect, size geom.Size) geom.Rect, dismiss func()) (hide func()) {
	var hidden bool
	var remove func()
	hide = func() {
		hidden = true
		if remove != nil {
			remove()
		}
	}
	if dismiss == nil {
		dismiss = hide
	}
	show := func() {
		if w := u.windowOf(anchor); w != nil && words != "" && !hidden {
			remove = w.Show(&Popup{Panel: newTooltip(u, words, ""), Place: place, Anchor: anchor,
				Passive: true, dismiss: dismiss})
		}
	}
	// An anchor not in a window yet shows it once it is.
	if anchor.AsPanel().Window() == nil {
		unison.InvokeTask(show)
	} else {
		show()
	}
	return hide
}

// Popover is a small surface anchored to a control, holding something the
// reader can act on: a picker, a filter, a short form. It takes the keyboard
// focus and closes on Escape or on a press outside it, which is what sets it
// apart from a HoverCard: a surface a reader can type into has to be
// reachable and dismissible by keyboard, and one that only appears on hover
// can be neither. Closing gives the focus back to where it was before, unless
// the reader has put it somewhere else since.
type Popover struct {
	unison.Panel
	ui *UI
	// Title names the popover for a screen reader.
	Title string
	// Width holds the popover to a width, its height following from it; nil
	// takes the width its content asks for.
	Width Measure
	// OnClose runs after the popover closes.
	OnClose func()
	// OnEscape runs when Escape is pressed while the popover is open, in
	// place of closing it; nil closes it.
	OnEscape func()
	// OnPressOutside runs when the pointer is pressed outside the popover,
	// in place of closing it; nil closes it.
	OnPressOutside func()
	// PressOutsideIgnored makes a press outside the popover do nothing;
	// OnPressOutside is not used.
	PressOutsideIgnored bool
	// ModalPress is what becomes of a press outside a popover opened with
	// OpenModal, once it has closed the popover or run OnPressOutside: it
	// goes no further (the default), or it goes on to what is behind.
	ModalPress ModalPress
	// MayClose, when set, is asked by Close, and by Escape and a press
	// outside where they close the popover: false leaves it open, as while it
	// shows work that cannot be stopped.
	MayClose func() bool
	// MaxHeight, when set, holds the popover to this height, its
	// content scrolling within it; a popover without one takes the
	// height its content asks for, capped only by the window at
	// placement. For a popover whose content is a calendar, which
	// cannot be taller than the window it opens in.
	MaxHeight int
	// Opener, when set, is the control the popover was opened from, in
	// place of the anchor panel: a press on it runs OnPressOutside and
	// goes no further, while a press on another part of the anchor goes
	// on as it would without the popover. For an anchor holding several
	// controls, such as a field holding its calendar button.
	Opener unison.Paneler
	// FirstFocus answers what takes the keyboard when the popover opens; nil,
	// or answering nil, gives it to the first control inside. A field takes it
	// in its text, whatever buttons it holds.
	FirstFocus func() *unison.Panel
	// NoFocusBack leaves the focus alone when the popover closes, where Close
	// otherwise gives it back to what held it when the popover opened.
	NoFocusBack bool

	hide     func()
	previous *unison.Panel // what held the focus when it opened
	popup    *Popup
}

// NewPopover returns a closed popover holding content, stacked top to bottom
// a near space apart.
func NewPopover(ui *UI, title string, content ...unison.Paneler) *Popover {
	p := &Popover{ui: ui, Title: title}
	p.Self = p
	col := &spaced{FlexLayout: unison.FlexLayout{Columns: 1}, ui: ui, gap: SizeSpaceNear}
	for _, c := range content {
		if c.AsPanel().LayoutData() == nil {
			c.AsPanel().SetLayoutData(&unison.FlexLayoutData{HAlign: align.Fill, HGrab: true})
		}
		p.AddChild(c)
	}
	p.SetBorder(surfacePadding{ui, SizeSpaceLoose})
	p.SetLayout(col)
	p.DrawCallback = func(gc *unison.Canvas, _ geom.Rect) { drawSurface(gc, ui, p.ContentRect(true)) }
	return p
}

// float implements floats.
func (p *Popover) float(l systemLook) surface { return l.popoverSurface() }

// passage implements moves.
func (p *Popover) passage(m tokens.LookMotion) tokens.SurfaceMotion { return m.Flyout }

// drawSurface is DrawSurface with a popover's corners.
func drawSurface(gc *unison.Canvas, ui *UI, r geom.Rect) { DrawSurface(gc, ui, r, nil) }

// DrawSurface draws the ground a floating surface stands on: the popup
// colour with a strong hairline edge, its corners rounded by radius. A nil
// radius is the corners a Popover draws: a card's in Kvit's own look, and in
// a system look the system's, whose fainter outline it has too. The shadow
// the system draws under such a surface is the window's to draw, for the
// library's own popups only.
func DrawSurface(gc *unison.Canvas, ui *UI, r geom.Rect, radius Measure) {
	l, ok := ui.systemLook()
	if !ok {
		drawCard(gc, ui, r, radius)
		return
	}
	s := l.popoverSurface()
	if radius != nil {
		s.radius = float32(radius.Of(ui))
	}
	l.drawSurface(gc, r, s)
}

// drawCard draws the ground of a floating surface in Kvit's own look: the
// popup colour with a strong hairline edge and a card's corners, or corners
// rounded by radius.
func drawCard(gc *unison.Canvas, ui *UI, r geom.Rect, radius Measure) {
	round := float32(ui.Interface.RadiusCard())
	if radius != nil {
		round = float32(radius.Of(ui))
	}
	drawRounded(gc, ui, r, round)
}

// drawRounded is drawCard with the corners' radius in pixels.
func drawRounded(gc *unison.Canvas, ui *UI, r geom.Rect, radius float32) {
	t, p := ui.Theme.Tokens(), painterFor(gc, ui)
	p.round(r, radius, t.PopupBackground)
	p.outline(r, radius, float32(ui.Interface.Hairline()), t.BorderStrong)
}

// Open shows the popover in the anchor's window, where place puts it, and
// gives it the keyboard focus. It does nothing outside a Kvit window.
func (p *Popover) Open(anchor unison.Paneler, place func(bounds geom.Rect, size geom.Size) geom.Rect) {
	p.open(anchor, place, false)
}

// ModalPress is what becomes of a press outside a modal popover.
type ModalPress int

const (
	// ModalPressStops ends the press at the popover: it closes the popover,
	// or runs OnPressOutside, and presses nothing behind.
	ModalPressStops ModalPress = iota
	// ModalPressPasses closes the popover, or runs OnPressOutside, at once,
	// and where that closed the popover the same press goes on to what is
	// behind it. While the popover stays open the scrim takes the press.
	ModalPressPasses
)

// OpenModal shows the popover as Open does, over a scrim that takes every
// press, so nothing behind it can be used until it closes. ModalPress says
// whether the press that closes it from outside reaches what is behind.
func (p *Popover) OpenModal(anchor unison.Paneler, place func(bounds geom.Rect, size geom.Size) geom.Rect) {
	p.open(anchor, place, true)
}

func (p *Popover) open(anchor unison.Paneler, place func(bounds geom.Rect, size geom.Size) geom.Rect, modal bool) {
	if anchor.AsPanel().Window() == nil {
		// Not in a window yet: open once it is.
		unison.InvokeTask(func() {
			if anchor.AsPanel().Window() != nil {
				p.open(anchor, place, modal)
			}
		})
		return
	}
	w := p.ui.windowOf(anchor)
	if w == nil || p.Opened() {
		return
	}
	p.previous = w.CurrentFocus()
	sized := func(bounds geom.Rect, size geom.Size) geom.Rect {
		if p.Width != nil {
			size.Width = orZero(p.ui, p.Width)
		}
		room := float32(p.ui.Interface.Space())
		if size.Width > bounds.Width-2*room {
			size.Width = bounds.Width - 2*room
		}
		// The height is the one at that width: words that wrap answer with
		// the height of one line when asked with no width.
		_, pref, _ := p.Sizes(geom.NewSize(size.Width, 0))
		size.Height = pref.Height
		if size.Height > bounds.Height-2*room {
			size.Height = bounds.Height - 2*room
		}
		return place(bounds, size)
	}
	popup := &Popup{Panel: p, Place: sized, Anchor: anchor, HoldsKeyboard: true, Modal: modal}
	p.popup = popup
	if p.Opener != nil {
		// Only the control the popover was opened from is suppressed:
		// a press on another part of the anchor goes on as it would
		// without the popover.
		popup.OpenedFrom = func() geom.Rect { return anchorIn(p.Opener) }
	}
	popup.OnEscape = func() {
		if p.OnEscape != nil {
			p.OnEscape()
			return
		}
		p.Close()
	}
	// A press outside that is ignored is left to whatever it lands on, where
	// one that closes the popover goes no further.
	if !p.PressOutsideIgnored {
		outside := func() {
			if p.OnPressOutside != nil {
				p.OnPressOutside()
				return
			}
			p.Close()
		}
		popup.OnPressOutside = outside
		if modal && p.ModalPress == ModalPressStops {
			// Once the press is over: closing takes the scrim away, and a
			// press still under way would reach what is behind it.
			popup.OnPressOutside = func() {
				unison.InvokeTask(func() {
					if p.hide != nil {
						outside()
					}
				})
			}
		}
	}
	p.hide = w.Show(popup)
	unison.InvokeTask(func() {
		var f *unison.Panel
		if p.FirstFocus != nil {
			f = p.FirstFocus()
		}
		if f == nil {
			f = p.AsPanel()
		}
		if f = firstStop(f); f != nil {
			f.RequestFocus()
		}
	})
}

// Opened reports whether the popover is showing. It does not change
// the popover's state: a popup the window has dropped (its anchor left
// the window) reports false here and is forgotten by Close, so a
// restored anchor can be opened from again.
func (p *Popover) Opened() bool {
	if p.hide == nil {
		return false
	}
	if p.popup != nil {
		w := p.ui.windowOf(p.popup.Anchor)
		return w != nil && w.Showing(p.popup)
	}
	return p.AsPanel().Window() != nil
}

// Close takes the popover away and gives the focus back, unless NoFocusBack.
func (p *Popover) Close() {
	if p.hide == nil || (p.MayClose != nil && !p.MayClose()) {
		return
	}
	w := p.Window()
	inside := false
	if w != nil {
		for f := w.CurrentFocus(); f != nil; f = f.Parent() {
			if f == p.AsPanel() {
				inside = true
				break
			}
		}
	}
	p.hide()
	p.hide, p.popup = nil, nil
	if inside && !p.NoFocusBack && p.previous != nil && p.previous.Window() != nil {
		p.previous.RequestFocus()
	}
	if p.OnClose != nil {
		p.OnClose()
	}
}

// ProvideAccessibility names the popover as a dialog.
func (p *Popover) ProvideAccessibility(b *unison.AccessibilityBuilder) {
	n := b.Node()
	if n.Role == role.Auto {
		n.Role = role.Dialog
	}
	n.Name = p.Title
}

// Hint is an information symbol that opens an explanation too long for a
// tooltip. A press, or Space or Return on it, opens a popover holding the
// label and the explanation, which stays while it is read; Escape or a press
// outside closes it. There is no tooltip first: the label and the explanation
// are one piece of information, reached by one action.
type Hint struct {
	unison.Panel
	ui *UI
	// Label names what is explained; it is the button's name and the
	// popover's title.
	Label string
	// Text is the explanation.
	Text    string
	trigger *IconButton
	pop     *Popover
	title   *Label
	detail  *Label
}

// NewHint returns an information symbol explaining something.
func NewHint(ui *UI, label, explanation string) *Hint {
	h := &Hint{ui: ui, Label: label, Text: explanation}
	h.Self = h
	h.trigger = NewIconButton(ui, "info", label)
	h.trigger.TooltipEnabled = false
	OpensPopup(h.trigger)
	h.trigger.OnClick = func() {
		if h.pop.Opened() {
			h.pop.Close()
		} else {
			h.Open()
		}
	}
	h.title = NewLabel(ui, label)
	h.title.Weight = text.Bold
	h.detail = NewLabel(ui, explanation)
	h.detail.Role, h.detail.Ink, h.detail.Wrap, h.detail.LineHeight = RoleSmall, InkTextSecondary, true, 1.3
	h.pop = NewPopover(ui, label, h.title, h.detail)
	h.pop.Width = Px(280)
	h.AddChild(h.trigger)
	h.SetLayout(&unison.FlexLayout{Columns: 1})
	return h
}

// Open shows the explanation under the symbol, or ending at its right edge
// where it would run off the window.
func (h *Hint) Open() {
	h.title.Text, h.detail.Text, h.pop.Title = h.Label, h.Text, h.Label
	h.pop.Open(h, PlaceBelow(h.ui, h))
}

// Opened reports whether the explanation is showing.
func (h *Hint) Opened() bool { return h.pop.Opened() }

// Close takes the explanation away.
func (h *Hint) Close() { h.pop.Close() }
