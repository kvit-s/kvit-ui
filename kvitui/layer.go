package kvitui

import (
	"slices"

	"github.com/kvit-s/kvit-ui/kvitui/palette"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/mod"
	"github.com/richardwilkes/unison/enums/role"
)

// Popup is a surface shown above everything else in a Window: a tooltip, a
// popover, a dialog.
type Popup struct {
	// Panel is what is shown.
	Panel unison.Paneler
	// Place gives where it goes, in the window's content coordinates, from
	// the content's bounds and the panel's preferred size. It is asked on
	// every layout, so the popup follows its anchor when the window changes.
	Place func(bounds geom.Rect, size geom.Size) geom.Rect
	// Modal lays a scrim over everything below it that takes every press,
	// so the popup has to be answered first.
	Modal bool
	// OnEscape runs when Escape is pressed while this is the topmost popup
	// that is not passive; nil leaves Escape alone.
	OnEscape func()
	// Passive is a popup that only informs, such as a tooltip: it never has
	// the focus, so Escape passes it by and goes to the popup under it, or to
	// the window when there is none.
	Passive bool
	// OnPressOutside runs when the pointer is pressed outside it. The press
	// closes the popup and goes no further, so it never presses a button
	// behind it, except on a control that opens a popup of its own, which
	// opens in the same press (PTR-13; see OpensPopup).
	OnPressOutside func()
	// PressPasses lets the press that runs OnPressOutside go on to what is
	// under the pointer, whatever that is. It is for a field shown over the
	// place it edits, such as a table's cell: a press on another cell closes
	// this field and opens that one in the same press. A press that also
	// closes a popup without it, such as a menu above the field, still goes
	// no further.
	PressPasses bool
	// OpenedFrom, when set, is the part of the window the popup was opened
	// from, such as a menu's button, in the window's content coordinates. A
	// press there runs OnPressOutside and goes no further: reaching the
	// button, it would open the popup again as soon as it closed.
	OpenedFrom func() geom.Rect
	// Anchor, when set, is what the popup belongs to: once it is no longer in
	// the window, as when the page holding it is replaced, the popup goes too.
	Anchor unison.Paneler
	// Ambient is a popup that takes nothing from the window, as a teaching
	// tip does: the window's keys, Escape and Tab go on working around it, a
	// press outside it leaves it where it is, and a press inside it reaches
	// its controls.
	Ambient bool
	// HoldsKeyboard keeps Tab and Shift+Tab among the popup's own controls
	// while it is the topmost, as a popover does until it closes (KEY-8); a
	// modal popup always does.
	HoldsKeyboard bool

	// dismiss takes a tooltip or a hover card away for the reader, who asked
	// with a key (HLP-1), through what showed it, so that it does not come
	// back before the pointer or the keyboard has left and returned.
	dismiss func()
	// onUse runs when the reader presses somewhere else, or presses a key
	// that does not go to the popup, and the press or the key goes on.
	onUse func()
}

// windowOf is the Kvit window a panel is shown in, or nil.
func (u *UI) windowOf(p unison.Paneler) *Window {
	if p == nil {
		return nil
	}
	if w := p.AsPanel().Window(); w != nil {
		return u.windows[w]
	}
	return nil
}

// Show puts a popup above everything in the window and returns the function
// that takes it away again. Popups shown later are above those shown before.
func (w *Window) Show(p *Popup) (hide func()) {
	w.popups = append(w.popups, p)
	w.arrive(p)
	w.rebuild()
	return func() {
		if i := slices.Index(w.popups, p); i >= 0 {
			w.leave(p)
			w.popups = slices.Delete(w.popups, i, i+1)
			w.rebuild()
		}
	}
}

// Showing reports whether a popup is shown in the window.
func (w *Window) Showing(p *Popup) bool { return slices.Contains(w.popups, p) }

// top is the topmost popup, or nil.
func (w *Window) top() *Popup {
	if len(w.popups) == 0 {
		return nil
	}
	return w.popups[len(w.popups)-1]
}

// scrimInk and scrimShade are how strongly the window behind a modal popup is
// shaded in Kvit's own look: with the colour of its words where those are
// darker than its ground, and with black where they are lighter, since they
// would lighten the window there.
const scrimInk, scrimShade = 0.18, 0.28

// scrim is the layer behind a modal popup: it draws a faint shade over the
// window and takes every press, so nothing behind can be used until the
// popup is answered.
//
// The window behind it is not blurred. Tried on an Intel UHD 630, a blur of two
// pixels doubled the time of a frame at 1480 by 960, and at 2560 by 1440 and
// above took from 22 to 93 ms a frame or never came back; drawn without a
// graphics card it took 90 ms where the window took 5. Colours alone cannot be
// taken out of the window without the same layer, since canvas v0.3.2 panics
// over the blend mode that would.
type scrim struct {
	unison.Panel
	ui *UI
}

func newScrim(ui *UI) *scrim {
	s := &scrim{ui: ui}
	s.Self = s
	s.MouseDownCallback = func(geom.Point, int, int, mod.Modifiers) bool { return true }
	s.MouseUpCallback = func(geom.Point, int, mod.Modifiers) bool { return true }
	s.MouseWheelCallback = func(geom.Point, geom.Point, mod.Modifiers) bool { return true }
	s.DrawCallback = func(gc *unison.Canvas, _ geom.Rect) {
		ui.drawShade(gc, s.ContentRect(true))
	}
	s.Accessibility.Role = role.None
	return s
}

// drawShade draws the shade over what is behind a modal popup.
func (u *UI) drawShade(gc *unison.Canvas, r geom.Rect) {
	if l, ok := u.systemLook(); ok {
		l.drawShade(gc, r)
		return
	}
	t := u.Theme.Tokens()
	shade, share := t.TextPrimary, float32(scrimInk)
	if palette.RelativeLuminance(shade) > palette.RelativeLuminance(t.WindowBackground) {
		shade, share = palette.Shade, scrimShade
	}
	painterFor(gc, u).roundTint(r, 0, shade, share)
}

// addPopups puts the popups first among the content's children, topmost
// first, which is the child unison draws last and asks first about a press,
// with a scrim behind the topmost modal one.
func (w *Window) addPopups(content *unison.Panel) {
	modal := -1
	for i, p := range w.popups {
		if p.Modal {
			modal = i
		}
	}
	at := 0
	for i := len(w.popups) - 1; i >= 0; i-- {
		content.AddChildAtIndex(w.popups[i].Panel, at)
		at++
		if i == modal {
			if w.scrim == nil {
				w.scrim = newScrim(w.ui)
			}
			content.AddChildAtIndex(w.scrim, at)
			at++
		}
	}
}

// layoutPopups places the scrim over the whole content and each popup where
// it asks to go.
func (w *Window) layoutPopups(r geom.Rect) {
	gone := slices.DeleteFunc(slices.Clone(w.popups), func(p *Popup) bool {
		return p.Anchor == nil || p.Anchor.AsPanel().Window() == w.Window
	})
	if len(gone) > 0 {
		w.popups = slices.DeleteFunc(w.popups, func(p *Popup) bool { return slices.Contains(gone, p) })
		for _, p := range gone {
			p.Panel.AsPanel().RemoveFromParent()
		}
	}
	if w.scrim != nil && w.scrim.Parent() != nil {
		w.scrim.SetFrameRect(r)
	}
	for _, p := range w.popups {
		_, size, _ := p.Panel.AsPanel().Sizes(geom.Size{})
		p.Panel.AsPanel().SetFrameRect(p.Place(r, size))
	}
}

// popupKeys closes the topmost popup on Escape, and on Command-period on
// the macOS form (KEY-7), before any control sees the key. Passive popups
// are passed by. A popup that is not passive and has no OnEscape leaves the
// key to the focused control, as the typeahead's list does for its field,
// which closes the list. With no popup but passive ones open, Escape takes a
// tooltip away and goes no further.
func (w *Window) popupKeys(key unison.KeyCode, mods mod.Modifiers) bool {
	cmdPeriod := w.ui.form == FormMac && key == unison.KeyPeriod && mods&mod.NonSticky == mod.Command
	if key != unison.KeyEscape && !cmdPeriod {
		return false
	}
	for i := len(w.popups) - 1; i >= 0; i-- {
		p := w.popups[i]
		if p.Passive || p.Ambient {
			continue
		}
		if p.OnEscape != nil {
			p.OnEscape()
			return true
		}
		return false
	}
	return w.dismissTips()
}

// dismissTips takes away the tooltips and hover cards shown in the window,
// and reports whether there were any.
func (w *Window) dismissTips() bool {
	any := false
	for _, p := range slices.Clone(w.popups) {
		if p.dismiss != nil {
			p.dismiss()
			any = true
		}
	}
	return any
}

// tellOfUse runs onUse of each popup that has one, but those the use was in.
func (w *Window) tellOfUse(in func(p *Popup) bool) {
	for _, p := range slices.Clone(w.popups) {
		if p.onUse != nil && !in(p) {
			p.onUse()
		}
	}
}

// isModifier reports whether a key only changes what others do.
func isModifier(key unison.KeyCode) bool {
	return key >= unison.KeyLShift && key <= unison.KeyRCommand
}

// tipKeys tells the popups that go when the window is used of a key press,
// and takes the tooltips away when Ctrl is pressed on the Windows form,
// as Windows 11 does (HLP-1). The key goes on, since it may be the start of a
// shortcut. unison takes its own tooltip away on every other key by itself.
func (w *Window) tipKeys(key unison.KeyCode, repeat bool) {
	if key != unison.KeyEscape && key != unison.KeyTab && !isModifier(key) {
		w.tellOfUse(func(p *Popup) bool { return within(w.CurrentFocus(), p.Panel.AsPanel()) })
	}
	if repeat || w.ui.form != FormWindows || (key != unison.KeyLControl && key != unison.KeyRControl) {
		return
	}
	w.dismissTips()
	w.ClearTooltip()
}

// popupTab moves the keyboard to the next or previous control inside the
// topmost popup that holds the keyboard, going round at the ends, so Tab
// never leaves an open dialog or popover for what is behind it.
func (w *Window) popupTab(key unison.KeyCode, mods mod.Modifiers) bool {
	if key != unison.KeyTab || mods&mod.NonSticky&^mod.Shift != 0 {
		return false
	}
	var top *Popup
	for i := len(w.popups) - 1; i >= 0; i-- {
		if !w.popups[i].Passive && !w.popups[i].Ambient {
			top = w.popups[i]
			break
		}
	}
	if top == nil || !(top.Modal || top.HoldsKeyboard) {
		return false
	}
	w.tabWithin(top.Panel.AsPanel(), mods.ShiftDown(), nil)
	return true
}

// popupPress tells the popups a press landed outside them. It returns true to
// stop the press, which a press on the part a popup was opened from does.
//
// A passive popup under the press goes first, so the press reaches what it
// covers: it only informs, and the reader pressing there means what is
// under it. unison finds the panel for the press after this returns, so it
// no longer finds the popup.
func (w *Window) popupPress(where geom.Point) bool {
	if n := len(w.popups); n > 0 {
		covers := func(p *Popup) bool { return p.Passive && where.In(p.Panel.AsPanel().FrameRect()) }
		for _, p := range w.popups {
			if covers(p) {
				w.leave(p)
			}
		}
		w.popups = slices.DeleteFunc(w.popups, covers)
		if len(w.popups) != n {
			w.rebuild()
		}
	}
	w.tellOfUse(func(p *Popup) bool { return where.In(p.Panel.AsPanel().FrameRect()) })
	closed := false
	for i := len(w.popups) - 1; i >= 0; i-- {
		if i >= len(w.popups) {
			// Closing one popup took others with it.
			continue
		}
		p := w.popups[i]
		inside := where.In(p.Panel.AsPanel().FrameRect())
		if inside {
			return false
		}
		if p.OnPressOutside != nil {
			// Measured before the popup closes, since closing lays the window out again.
			onOpener := p.OpenedFrom != nil && where.In(p.OpenedFrom())
			opens := w.opensPopupAt(where)
			p.OnPressOutside()
			if onOpener {
				return true
			}
			closed = closed || !(opens || p.PressPasses)
		}
		if p.Modal {
			return false // the scrim takes it
		}
	}
	return closed
}

// opensPopupKey is the client-data key that marks a control that opens a
// popup of its own.
const opensPopupKey = "kvitui.opensPopup"

// OpensPopup marks a control that opens a popover or a menu of its own: a
// press on it while another popup is open closes that one and still reaches
// the control, so its own popup opens in the same press (PTR-13). The
// library's own openers, a select, a menu button, a hint, are marked
// already. A popup whose closing press should reach anything under it says
// so itself, with Popup.PressPasses.
func OpensPopup(p unison.Paneler) { p.AsPanel().ClientData()[opensPopupKey] = true }

// opensPopupAt reports whether a press at a point in the window's content
// lands on a control that opens a popup of its own.
func (w *Window) opensPopupAt(where geom.Point) bool {
	for p := w.Content().PanelAt(where); p != nil; p = p.Parent() {
		if p.ClientData()[opensPopupKey] == true {
			return true
		}
	}
	return false
}

// PlaceBeside is where a tooltip goes, taking the first of these places that
// fits: beside the anchor on its trailing side, level with its top, since a
// row in a list has neighbours above and below and none across; inside the
// anchor's own band, at its trailing end, for a row as wide as its surface,
// where it covers no more than the anchor's trailing half; then below it;
// then above. A tooltip wider than that would sit over a small anchor, such
// as a close button at the window's edge, hiding what it names.
//
// A control in a row (rowOf) has its neighbours across, so its tooltip goes
// below the row, or above it where there is no room below, and the next
// control stays in view (HLP-2).
func PlaceBeside(ui *UI, anchor unison.Paneler) func(bounds geom.Rect, size geom.Size) geom.Rect {
	beside := placeBeside(ui, func() geom.Rect { return anchorIn(anchor) })
	return func(bounds geom.Rect, size geom.Size) geom.Rect {
		if row, ok := rowOf(ui, anchor.AsPanel()); ok {
			return placeUnder(ui, func() geom.Rect { return row })(bounds, size)
		}
		return beside(bounds, size)
	}
}

// rowOf reports whether a panel is a control in a row, where a tooltip beside
// it would cover what comes next: something follows it on its line, or another
// control comes before it there, so that the last tooltip of a row opens on
// the same side as the others. The box is as wide as the control and as tall as
// everything on the line, since a link is shorter than the button after it, in
// the window's content coordinates.
//
// The line is what the control's parent holds, and what the panels around that
// hold for as long as they are one line, so that a control in a group or a
// wrapper of its own has the neighbours it is drawn beside. A tall panel, such
// as the pane across from a column of buttons, is not on the line, and neither
// is what stands beside a stack of controls.
//
// A list row and a card are not controls in a row: they hold the row, and
// their tooltip belongs to the chevron at their trailing end.
func rowOf(ui *UI, at *unison.Panel) (box geom.Rect, ok bool) {
	tallest := 2 * float32(ui.Interface.ControlHeight())
	if part, has := at.Self.(interface{ tipOnPart() bool }); !isControl(at) || has && part.tipOnPart() || at.FrameRect().Height > tallest {
		return box, false
	}
	box = anchorIn(at)
	for p := at.Parent(); p != nil; at, p = p, p.Parent() {
		own := at.FrameRect()
		stacked := false
		for _, c := range p.Children() {
			r := c.FrameRect()
			switch {
			case c == at || c.Hidden || r.Empty() || r.Height > tallest || isGap(c):
			case r.Bottom() <= own.Y || r.Y >= own.Bottom():
				stacked = true
			default:
				ok = ok || r.X >= own.CenterX() || r.Right() <= own.CenterX() && (isControl(c) || holdsControl(c))
				on := partIn(p, r)
				top, bottom := min(box.Y, on.Y), max(box.Bottom(), on.Bottom())
				box.Y, box.Height = top, bottom-top
			}
		}
		if stacked || p.FrameRect().Height > tallest {
			break
		}
	}
	return box, ok
}

// isControl reports whether a panel is a Kvit control, disabled or not. A
// Segmented is one here, since its tooltip is the whole strip's.
func isControl(p *unison.Panel) bool {
	if _, strip := p.Self.(*Segmented); strip {
		return true
	}
	c, ok := p.Self.(pressTaker)
	return ok && c.takesPress()
}

// isGap reports whether a panel only parts what is on either side of it: a
// rule, or an empty panel that draws nothing.
func isGap(p *unison.Panel) bool {
	_, rule := p.Self.(*Divider)
	return rule || len(p.Children()) == 0 && p.DrawCallback == nil
}

// placeBeside is PlaceBeside for a box in the window's content coordinates,
// such as one cell of a table, asked on every layout.
func placeBeside(ui *UI, box func() geom.Rect) func(bounds geom.Rect, size geom.Size) geom.Rect {
	return func(bounds geom.Rect, size geom.Size) geom.Rect {
		a := box()
		m := ui.Interface
		gap, room := float32(m.SpaceTight()), float32(m.Space())
		switch {
		case a.Right()+gap+size.Width+room <= bounds.Right():
			return geom.NewRect(a.Right()+gap, levelWith(a, bounds, size, room), size.Width, size.Height)
		case size.Height <= a.Height && 2*size.Width <= a.Width:
			return geom.NewRect(max(bounds.X, a.Right()-size.Width), a.Y+(a.Height-size.Height)/2, size.Width, size.Height)
		}
		return underOrOver(a, bounds, size, gap, room)
	}
}

// placeUnder is where a tooltip with Below goes, and that of a control in a
// row: under a box in the window's content coordinates, starting at its left
// edge, or above it where there is no room below. Both leave a near space, so
// that words on the same line, which may be taller than the box, stay in view.
// It is never past the window's left or top edge.
func placeUnder(ui *UI, box func() geom.Rect) func(bounds geom.Rect, size geom.Size) geom.Rect {
	return func(bounds geom.Rect, size geom.Size) geom.Rect {
		m := ui.Interface
		r := underOrOver(box(), bounds, size, float32(m.SpaceNear()), float32(m.Space()))
		r.X, r.Y = max(bounds.X, r.X), max(bounds.Y, r.Y)
		return r
	}
}

// underOrOver is a box of a size a gap under a, or above it where that would
// leave less than room to the bottom of bounds. It starts at a's left edge, or
// as far left of that as keeps room to the right of it.
func underOrOver(a, bounds geom.Rect, size geom.Size, gap, room float32) geom.Rect {
	x, y := a.X, a.Bottom()+gap
	if over := x + size.Width + room - bounds.Right(); over > 0 {
		x -= over
	}
	if y+size.Height+room > bounds.Bottom() {
		y = a.Y - gap - size.Height
	}
	return geom.NewRect(x, y, size.Width, size.Height)
}

// levelWith is how far down a tooltip across from an anchor's box starts:
// level with the box's top, or higher where it would run off the bottom.
func levelWith(a, bounds geom.Rect, size geom.Size, room float32) float32 {
	if over := a.Y + size.Height + room - bounds.Bottom(); over > 0 {
		return max(bounds.Y, a.Y-over)
	}
	return a.Y
}

// placeBefore is where a tooltip with Leading goes, taking the first of these
// places that fits: before the anchor, level with its top; below it; above
// it. Each leaves the words after the anchor in view. In a window with room
// for none of them it goes where PlaceBeside puts it.
func placeBefore(ui *UI, anchor unison.Paneler) func(bounds geom.Rect, size geom.Size) geom.Rect {
	beside := PlaceBeside(ui, anchor)
	return func(bounds geom.Rect, size geom.Size) geom.Rect {
		a := anchorIn(anchor)
		m := ui.Interface
		gap, room := float32(m.SpaceTight()), float32(m.Space())
		if x := a.X - gap - size.Width; x-room >= bounds.X {
			return geom.NewRect(x, levelWith(a, bounds, size, room), size.Width, size.Height)
		}
		x := max(bounds.X, min(a.X, bounds.Right()-room-size.Width))
		if y := a.Bottom() + gap; y+size.Height+room <= bounds.Bottom() {
			return geom.NewRect(x, y, size.Width, size.Height)
		}
		if y := a.Y - gap - size.Height; y-room >= bounds.Y {
			return geom.NewRect(x, y, size.Width, size.Height)
		}
		return beside(bounds, size)
	}
}

// PlaceBelow is under the anchor, a near space below it, starting at its
// left edge, or ending at its right edge where that would run off the window.
func PlaceBelow(ui *UI, anchor unison.Paneler) func(bounds geom.Rect, size geom.Size) geom.Rect {
	return func(bounds geom.Rect, size geom.Size) geom.Rect {
		a := anchorIn(anchor)
		x := a.X
		if x+size.Width > bounds.Right() {
			x = a.Right() - size.Width
		}
		return geom.NewRect(x, a.Bottom()+float32(ui.Interface.SpaceNear()), size.Width, size.Height)
	}
}

// PlaceOver is at the anchor's top-left corner.
func PlaceOver(anchor unison.Paneler) func(bounds geom.Rect, size geom.Size) geom.Rect {
	return func(_ geom.Rect, size geom.Size) geom.Rect {
		a := anchorIn(anchor)
		return geom.NewRect(a.X, a.Y, size.Width, size.Height)
	}
}

// PlaceCentred is in the middle of the anchor, or of the window when the
// anchor is nil.
func PlaceCentred(anchor unison.Paneler) func(bounds geom.Rect, size geom.Size) geom.Rect {
	return func(bounds geom.Rect, size geom.Size) geom.Rect {
		a := bounds
		if anchor != nil {
			a = anchorIn(anchor)
		}
		return geom.NewRect(a.X+(a.Width-size.Width)/2, a.Y+(a.Height-size.Height)/2, size.Width, size.Height)
	}
}

// anchorIn is an anchor's box in its window's content coordinates.
func anchorIn(anchor unison.Paneler) geom.Rect {
	return partIn(anchor, anchor.AsPanel().ContentRect(true))
}

// partIn is a box in a panel's own coordinates, such as one cell of a table,
// in its window's content coordinates.
func partIn(owner unison.Paneler, box geom.Rect) geom.Rect {
	p := owner.AsPanel()
	r := p.RectToRoot(box)
	if w := p.Window(); w != nil {
		return w.Content().RectFromRoot(r)
	}
	return r
}

// Popups are the popups shown, the topmost last.
func (w *Window) Popups() []*Popup { return slices.Clone(w.popups) }
