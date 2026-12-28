package kvitui

import (
	"slices"
	"time"

	"github.com/kvit-s/kvit-ui/kvitui/text"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/mod"
	"github.com/richardwilkes/unison/enums/paintstyle"
	"github.com/richardwilkes/unison/enums/pathop"
	"github.com/richardwilkes/unison/enums/role"
)

// TypeRole names one of the interface's seven type roles: what a run of
// chrome text is, rather than how big it is.
type TypeRole int

// The seven roles, smallest first.
const (
	RoleBody     TypeRole = iota // 12 px at the default size: row text, prose
	RoleCaption                  // 10: kind tags, counts
	RoleSmall                    // 11: chip labels, sub-lines
	RoleStrong                   // 13: a name, an emphasised row
	RoleTitle                    // 15: a section heading
	RoleHeadline                 // 17: a pane title, the wordmark
	RoleDisplay                  // 20: a page title
)

// Size is a role's pixel size at the current interface size: Kvit's own
// ramp in Kvit's own look, and the system's in a system look.
func (u *UI) Size(r TypeRole) int {
	m := u.Interface
	if lm, ok := u.lookMetrics(); ok {
		return m.Px(lookType(lm, r).Size)
	}
	switch r {
	case RoleCaption:
		return m.Caption()
	case RoleSmall:
		return m.Small()
	case RoleStrong:
		return m.Strong()
	case RoleTitle:
		return m.Title()
	case RoleHeadline:
		return m.Headline()
	case RoleDisplay:
		return m.Display()
	}
	return m.Body()
}

// control is what the interactive components share: hover and press state,
// activation by the pointer and by the keyboard, and a focus ring that shows
// only when the focus arrived from the keyboard. A ring on every click is
// noise; a keyboard user needs to see where they are. The focus a window
// hands its first control when it opens came from neither, and shows no
// ring either.
type control struct {
	unison.Panel
	ui            *UI
	hovered       bool
	pressed       bool
	keyboardFocus bool // the focus came from the keyboard, so the ring shows
	pointerFocus  bool // set while a press is giving the control the focus
	askedFocus    bool // set while Focus is giving the control the focus
	activate      func()
	keys          []unison.KeyCode // the keys that activate the control
	// pressKeys, when set, gives the keys that activate the control in the
	// app's form, in place of keys.
	pressKeys  func(ui *UI) []unison.KeyCode
	ringRadius func() float32 // the corner radius of the shape the ring surrounds
	noRing     bool           // shows keyboard focus its own way instead of a ring
	// tip gives the tooltip's words, "" for none: shown beside the control
	// on pointer hover and on keyboard focus.
	tip func() string
	// tipArea, when set, is the part of the control the pointer has to be
	// over for the tooltip, as a row's trailing chevron is.
	tipArea func() geom.Rect
	// tipSet, when set, is the tooltip's words given with SetTooltip, in
	// place of tip's and over the whole control.
	tipSet func() string
	// tipAdded says a Tooltip was added to the control with AddTooltip, so
	// its own stays away.
	tipAdded bool
	tipGen   int    // counts tooltip changes, so a late show can tell it is stale
	tipHide  func() // takes the tooltip away while one is shown
}

// initControl wires the callbacks. activate runs on a click, on one of keys,
// and on a screen reader's press.
func (c *control) initControl(ui *UI, activate func(), keys ...unison.KeyCode) {
	c.ui = ui
	c.activate = activate
	c.keys = keys
	c.SetFocusable(true)
	// Laid out in a window means shown in it, before anybody can press a key
	// there, which is when the window has to start watching for keys.
	c.FrameChangeCallback = func() {
		if w := c.Window(); w != nil {
			ui.watchWindow(w)
		}
	}
	c.MouseEnterCallback = func(where geom.Point, _ mod.Modifiers) bool {
		c.hovered = true
		c.MarkForRedraw()
		c.pointerAt(where)
		return false
	}
	c.MouseMoveCallback = func(where geom.Point, _ mod.Modifiers) bool {
		c.pointerAt(where)
		return false
	}
	c.MouseExitCallback = func() bool {
		c.hovered = false
		c.MarkForRedraw()
		c.leaveTip()
		return false
	}
	// Outside a Kvit window there is no layer to show a tooltip in, and
	// unison shows its own on pointer hover instead.
	c.UpdateTooltipCallback = func(geom.Point, geom.Rect) geom.Rect {
		c.Tooltip = nil
		if c.hasTip() && ui.windowOf(c) == nil {
			if say := c.tipWords(); say != "" {
				c.Tooltip = newTooltip(ui, say, "")
			}
		}
		return c.RectToRoot(c.ContentRect(true))
	}
	c.MouseDownCallback = func(_ geom.Point, button, _ int, _ mod.Modifiers) bool {
		if !c.Enabled() || button != unison.ButtonLeft {
			return false
		}
		c.pressed = true
		c.hideTip()
		// The focus arrives after this returns; the marker says where it came
		// from until then. A click also ends any keyboard focus shown.
		c.pointerFocus = true
		c.keyboardFocus = false
		c.RequestFocus()
		c.MarkForRedraw()
		return true
	}
	c.MouseDragCallback = func(where geom.Point, _ int, _ mod.Modifiers) bool {
		if inside := where.In(c.ContentRect(false)); inside != c.pressed {
			c.pressed = inside
			c.MarkForRedraw()
		}
		return true
	}
	c.MouseUpCallback = func(where geom.Point, _ int, _ mod.Modifiers) bool {
		was := c.pressed
		c.pressed = false
		c.pointerFocus = false
		c.MarkForRedraw()
		if was && c.Enabled() && where.In(c.ContentRect(false)) {
			c.fire()
		}
		return true
	}
	c.KeyDownCallback = func(key unison.KeyCode, mods mod.Modifiers, repeat bool) bool {
		keys := c.keys
		if c.pressKeys != nil {
			keys = c.pressKeys(ui)
		}
		if !c.Enabled() || repeat || mods.CommandDown() || mods.OptionDown() || mods.ControlDown() || !slices.Contains(keys, key) {
			return false
		}
		c.fire()
		return true
	}
	c.GainedFocusCallback = func() {
		c.keyboardFocus = !c.pointerFocus && (c.askedFocus || ui.keyTurn)
		c.pointerFocus, c.askedFocus = false, false
		c.MarkForRedraw()
		if c.keyboardFocus {
			c.showTipSoon()
		}
		if w := c.Window(); w != nil {
			ui.watchWindow(w)
			w.MarkForRedraw()
		}
	}
	c.LostFocusCallback = func() {
		c.keyboardFocus = false
		if !c.hovered {
			c.hideTip()
		}
		c.MarkForRedraw()
		if w := c.Window(); w != nil {
			w.MarkForRedraw()
		}
	}
}

// pointerAt shows the tooltip after the pointer rests, where the pointer is
// over the part that has one.
func (c *control) pointerAt(where geom.Point) {
	if !c.hasTip() {
		return
	}
	if c.tipArea != nil && c.tipSet == nil && !where.In(c.tipArea()) {
		if !c.KeyboardFocus() {
			c.hideTip()
		}
		return
	}
	if c.tipHide == nil {
		c.showTipSoon()
	}
}

// showTipSoon shows the tooltip after a pause, unless something changes
// before then.
func (c *control) showTipSoon() {
	if !c.hasTip() || c.ui.windowOf(c) == nil {
		return
	}
	c.tipGen++
	gen := c.tipGen
	unison.InvokeTaskAfter(func() {
		if gen == c.tipGen && c.tipHide == nil {
			c.showTip()
		}
	}, 500*time.Millisecond)
}

// showTip puts the tooltip beside the control, for long enough to read: at
// least three seconds, and longer for more words. A tooltip that vanishes
// while somebody is reading it is worse than none.
func (c *control) showTip() {
	w := c.ui.windowOf(c)
	if w == nil || !c.hasTip() {
		return
	}
	say := c.tipWords()
	if say == "" {
		return
	}
	hide := w.Show(&Popup{Panel: newTooltip(c.ui, say, ""), Place: PlaceBeside(c.ui, c), Anchor: c, Passive: true})
	c.tipHide = hide
	gen := c.tipGen
	Later(c, time.Duration(max(3000, len([]rune(say))*60))*time.Millisecond, func(c *control) {
		if gen == c.tipGen {
			c.hideTip()
		}
	})
}

// hideTip takes the tooltip away, and cancels one about to show.
func (c *control) hideTip() {
	c.tipGen++
	if c.tipHide != nil {
		c.tipHide()
		c.tipHide = nil
	}
}

// leaveTip takes the tooltip away because the pointer left, unless the
// keyboard is on the control. One that is shown goes once the event is over
// and the pointer is still off the control: unison reports the pointer as gone
// and back when it crosses between the control and a part passPointer speaks
// for, and a tooltip taken away at once would show again half a second later.
func (c *control) leaveTip() {
	switch {
	case c.KeyboardFocus():
	case c.tipHide == nil:
		c.hideTip()
	default:
		unison.InvokeTask(func() {
			if !c.hovered && !c.KeyboardFocus() {
				c.hideTip()
			}
		})
	}
}

// buttonKeys are the keys that press a focused button: Space, and on the
// Windows form Enter too; on the macOS form Return presses only a dialog's
// default button (KEY-6, decided Q-7).
func buttonKeys(ui *UI) []unison.KeyCode {
	if ui.form == FormWindows {
		return []unison.KeyCode{unison.KeySpace, unison.KeyReturn, unison.KeyNumPadEnter}
	}
	return []unison.KeyCode{unison.KeySpace}
}

// TooltipWords are what the control's tooltip says now, "" for none.
func (c *control) TooltipWords() string { return c.tipWords() }

// SetTooltip gives the control a tooltip of these words, asked each time it
// is about to show, with the timing every control's tooltip has; "" shows
// none. It replaces the tooltip a control has of its own, such as an icon
// button's label, and nil gives the control back its own.
func (c *control) SetTooltip(words func() string) {
	c.tipSet = words
	c.hideTip()
}

// tipWords are the words of the control's tooltip, "" for none.
func (c *control) tipWords() string {
	switch {
	case c.tipSet != nil:
		return c.tipSet()
	case c.tip != nil:
		return c.tip()
	}
	return ""
}

// hasTip reports whether the control shows a tooltip of its own.
func (c *control) hasTip() bool { return !c.tipAdded && (c.tipSet != nil || c.tip != nil) }

// tipOnPart reports whether the control's own tooltip belongs to a part of it,
// as a row's does to the chevron at its trailing end.
func (c *control) tipOnPart() bool { return c.tipArea != nil }

// suppressOwnTip keeps the control's own tooltip away, for one added with
// AddTooltip.
func (c *control) suppressOwnTip() {
	c.tipAdded = true
	c.hideTip()
}

// spaceOnWindows are the keys that operate a disclosure: Space, and Return
// too on the macOS form; on the Windows form Enter belongs to a dialog's
// buttons (KEY-6).
func spaceOnWindows(ui *UI) []unison.KeyCode {
	if ui.form == FormWindows {
		return []unison.KeyCode{unison.KeySpace}
	}
	return []unison.KeyCode{unison.KeySpace, unison.KeyReturn, unison.KeyNumPadEnter}
}

func (c *control) fire() {
	if c.activate != nil {
		c.activate()
	}
}

// grounding is the state the colour of the control's ground follows from, on
// being whether it is one that is on.
func (c *control) grounding(on bool) grounding {
	return grounding{enabled: c.Enabled(), pressed: c.pressed, hovered: c.hovered, on: on}
}

// Focus gives the control the keyboard focus, with its ring, as a Tab to it
// would. A control not in a window yet takes it once it is. A member of a
// group that is one stop in the Tab order, such as an unchosen tab, takes it
// too, and keeps it while it holds it.
func (c *control) Focus() {
	if c.Window() != nil {
		c.askedFocus = true
		c.SetFocusable(true)
		c.RequestFocus()
		return
	}
	unison.InvokeTask(func() {
		if c.Window() != nil {
			c.askedFocus = true
			c.SetFocusable(true)
			c.RequestFocus()
		}
	})
}

// KeyboardFocus reports whether the control holds the focus and it arrived
// from the keyboard, which is when its focus ring shows.
func (c *control) KeyboardFocus() bool { return c.keyboardFocus && c.Focused() }

// takesPress reports whether a press on the control is its own, rather than
// what holds it: always, but for the components that are pressed only when
// the application says so, which answer for themselves.
func (c *control) takesPress() bool { return true }

// Hovered reports whether the pointer is over the control.
func (c *control) Hovered() bool { return c.hovered }

// Pressed reports whether the control is being pressed.
func (c *control) Pressed() bool { return c.pressed }

// ringOwnerKey is the client-data key under which a unison widget, such as
// the field inside a Field, names the Kvit component that draws its ring.
const ringOwnerKey = "kvitui.ringOwner"

// ringed is a component whose keyboard focus the window draws a ring around.
type ringed interface {
	focusRing() (panel *unison.Panel, radius float32, show bool)
}

// ringBoxed is a ringed component whose ring goes round a box of its own
// rather than all of the panel focusRing names, as a check box in the
// Windows look rings its box and words and not the rest of the row it
// fills. The box is in that panel's coordinates, and may reach past it.
type ringBoxed interface {
	ringBox() (box geom.Rect, ok bool)
}

func (c *control) focusRing() (*unison.Panel, float32, bool) {
	r := float32(c.ui.Interface.RadiusControl())
	if c.ringRadius != nil {
		r = c.ringRadius()
	}
	return c.AsPanel(), r, c.KeyboardFocus() && !c.noRing
}

// windowWatchedKey is the client-data key under which a window records that
// it draws focus rings and watches keys.
const windowWatchedKey = "kvitui.watched"

// watchWindow makes a window draw the focus ring of whichever Kvit control
// holds its keyboard focus, and tell the controls when a key is being
// handled, so a control can tell focus moved by Tab from the focus the window
// hands out when it opens.
//
// The ring sits outside the control's own box, and unison clips each
// panel's drawing to its bounds, so it is drawn by the window over
// everything, clipped to the area the control's container shows.
//
// A control that is hidden, or in a panel that is, has no ring, and has it
// back once it is shown again. unison does not draw the window again because a
// panel's Hidden changed, so whoever sets it marks the panel for layout or for
// redraw, which takes the control and its ring off the screen in one frame.
//
// The key watch wraps the window's KeyDownCallback. An application that sets
// its own after Kvit controls are shown in the window has to call the one it
// replaces.
func (u *UI) watchWindow(w *unison.Window) {
	// The window is marked in its own client data rather than listed by the
	// UI, which would keep every window that ever closed (menus, popovers
	// and dialogs among them) with all its panels for the life of the
	// program.
	if w.ClientData()[windowWatchedKey] != nil {
		return
	}
	w.ClientData()[windowWatchedKey] = true
	previousKey := w.KeyDownCallback
	w.KeyDownCallback = func(key unison.KeyCode, mods mod.Modifiers, repeat bool) bool {
		// unison moves the focus for Tab after this returns, within the same
		// key press; the turn ends once the press has been handled.
		u.keyTurn = true
		unison.InvokeTask(func() { u.keyTurn = false })
		if previousKey != nil {
			return previousKey(key, mods, repeat)
		}
		return false
	}
	content := w.Content()
	previous := content.DrawOverCallback
	content.DrawOverCallback = func(gc *unison.Canvas, rect geom.Rect) {
		if previous != nil {
			previous(gc, rect)
		}
		if kvit := u.windows[w]; kvit == nil || !kvit.drawsRing() {
			u.drawFocusRing(gc, w)
		}
	}
}

// ringMover is a panel that draws what it holds somewhere else than in its
// place for a while. moveRing gives where the focus ring round a control p
// inside it goes then, and the part of the window it shows in.
type ringMover interface {
	moveRing(content, p *unison.Panel, box, clip geom.Rect, width float32) (geom.Rect, geom.Rect)
}

// drawFocusRing draws the ring around the control that has the focus, in the
// coordinates of the window's content.
func (u *UI) drawFocusRing(gc *unison.Canvas, w *unison.Window) {
	content := w.Content()
	// CurrentFocus rather than Focus, which hands the focus to the first
	// control it finds when nothing holds it.
	focus := w.CurrentFocus()
	if focus == nil {
		return
	}
	r, ok := focus.Self.(ringed)
	if !ok {
		// A unison widget a Kvit component is built around names the
		// component in its client data.
		if r, ok = focus.ClientData()[ringOwnerKey].(ringed); !ok {
			return
		}
	}
	p, radius, show := r.focusRing()
	// unison leaves the focus on a control that is hidden, and the ring is
	// drawn over whatever stands in its place by then.
	if !show || !allShown(focus) || !allShown(p) {
		return
	}
	m := u.Interface
	width := float32(m.FocusRingWidth())
	look, inLook := u.systemLook()
	if inLook {
		// How far the ring reaches past the control, which the clip
		// below grows by.
		width = look.ringReach()
	}
	own := p.ContentRect(true)
	box := content.RectFromRoot(p.RectToRoot(own))
	// How far past the panel a box of the component's own reaches, which
	// the containers' clip grows by as well as the ring's width.
	past := float32(0)
	if b, ok := r.(ringBoxed); ok {
		if part, ok := b.ringBox(); ok {
			past = max(0, own.X-part.X, own.Y-part.Y, part.Right()-own.Right(), part.Bottom()-own.Bottom())
			box = content.RectFromRoot(p.RectToRoot(part))
		}
	}
	// Clip to what the control's containers show, grown by the ring.
	clip := box.Inset(geom.NewUniformInsets(-2 * width))
	for a := p.Parent(); a != nil; a = a.Parent() {
		if t, ok := a.Self.(ringMover); ok {
			box, clip = t.moveRing(content, p, box, clip, width)
		}
		clip = clip.Intersect(content.RectFromRoot(a.RectToRoot(a.ContentRect(false))).Inset(geom.NewUniformInsets(-width - past)))
	}
	if clip.Empty() {
		return
	}
	gc.Save()
	gc.ClipRect(clip, pathop.Intersect, false)
	if inLook {
		look.drawRing(gc, box, radius)
	} else {
		ring := box.Inset(geom.NewUniformInsets(-width / 2))
		paint := Color(u.Theme.Tokens().FocusRing).Paint(gc, ring, paintstyle.Stroke)
		paint.SetStrokeWidth(width)
		gc.DrawRoundedRect(ring, geom.NewSize(radius+width/2, radius+width/2), paint)
	}
	gc.Restore()
}

// joinLines joins the non-empty parts, one to a line.
func joinLines(parts ...string) string {
	out := ""
	for _, p := range parts {
		if p == "" {
			continue
		}
		if out != "" {
			out += "\n"
		}
		out += p
	}
	return out
}

// newTooltip is the Kvit tooltip: the label, and the explanation on a line
// of its own after it, in the small role on the popup ground; in a system
// look with the system's padding, corners and outline. unison shows a panel's
// tooltip on pointer hover after a delay.
func newTooltip(ui *UI, label, explanation string) *unison.Panel {
	t := ui.Theme.Tokens()
	m := ui.Interface
	body := label
	if explanation != "" {
		if body != "" {
			body += "\n"
		}
		body += explanation
	}
	l := ui.Fonts.Layout([]text.Span{{Text: body, Style: ui.Type(RoleSmall, text.Regular, t.TextPrimary)}},
		text.Options{MaxWidth: tooltipWidth(ui)})
	pad := geom.NewUniformInsets(float32(m.SpaceNear()))
	look, inLook := ui.systemLook()
	if inLook {
		pad = look.edges(look.m.TipPadding)
	}
	w, h := l.Size()
	p := &tooltipPanel{}
	p.Self = p
	// Named by its words, as the tooltip it is, for a screen reader that
	// reads what appears.
	p.Accessibility.Role, p.Accessibility.Name = role.Tooltip, body
	size := geom.NewSize(w+pad.Width(), h+pad.Height())
	p.SetSizer(func(geom.Size) (geom.Size, geom.Size, geom.Size) { return size, size, size })
	p.DrawCallback = func(gc *unison.Canvas, _ geom.Rect) {
		b := p.ContentRect(false)
		if inLook {
			look.drawSurface(gc, b, p.float(look))
		} else {
			pt := painterFor(gc, ui)
			pt.round(b, float32(m.RadiusControl()), t.PopupBackground)
			pt.outline(b, float32(m.RadiusControl()), float32(m.Hairline()), t.BorderStrong)
		}
		l.Draw(gc, pad.Left, pad.Top)
	}
	return p.AsPanel()
}

// tooltipPanel is the panel of a tooltip.
type tooltipPanel struct{ unison.Panel }

// float implements floats.
func (p *tooltipPanel) float(l systemLook) surface {
	return surface{radius: l.px(l.m.TipRadius), elevation: tokens.ElevationTip}
}

// passage implements moves.
func (p *tooltipPanel) passage(m tokens.LookMotion) tokens.SurfaceMotion { return m.Tip }

// tooltipWidth is the widest the words of a tooltip are drawn before they
// wrap.
func tooltipWidth(ui *UI) float32 {
	if l, ok := ui.lookMetrics(); ok {
		return float32(ui.Interface.Px(l.TipWidth))
	}
	return float32(ui.Interface.Px(280))
}
