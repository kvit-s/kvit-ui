package kvitui

import (
	"cmp"
	"strings"

	"github.com/kvit-s/kvit-ui/kvitui/text"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/accessibility"
	"github.com/richardwilkes/unison/enums/mod"
	"github.com/richardwilkes/unison/enums/paintstyle"
	"github.com/richardwilkes/unison/enums/role"
)

// SectionHeading is a group heading: a filled bar with a disclosure chevron,
// the group's name, what it holds, the count with the word for what was
// counted, and the one action that applies to every row under it. It is a
// filled bar rather than a label with a rule running off to the right,
// because a rule between the words and the action reads as a divider between
// two unrelated things.
//
// The hoisted action has to be true for every row under the heading; if it is
// not, the group is wrong and wants splitting. It is a control of its own, a
// link showing its words or an icon button showing a symbol, and it takes its
// own keys, so running it never also opens or closes the group. A heading
// that collapses joins the tab order and opens and closes on Return, Enter,
// Space and a screen reader's press, answering a key only while it holds the
// keyboard itself.
//
// An action that cannot be taken now stays where it is, drawn disabled, with
// ActionUnavailableReason saying why; the heading still opens and closes.
type SectionHeading struct {
	control
	// Text names the group.
	Text string
	// Count is how many rows the group holds; below zero draws none. A group
	// of one is still counted, so the count does not come and go as the
	// group changes size.
	Count int
	// Counted is the word for one of them; "" leaves the number bare.
	Counted string
	// CountedPlural is the word for several; "" adds an s to Counted.
	CountedPlural string
	// CountText is a count the caller has already written out, for a count
	// that is not a number, such as "1 · +0 −0". It is drawn as written,
	// beside the name, and replaces Count.
	CountText string
	// CountParts is a written count in inks of its own, such as the "+5" and
	// "−0" of "+5 −0". The parts' words, joined as they are, take the place of
	// CountText, and replace it when there are any; a part holds its own
	// spaces.
	CountParts []CountPart
	// Kind says what sort of thing the group holds, beside the name. It is
	// the part that gives way first when the bar is narrow.
	Kind string
	// Action is the hoisted action's words; "" for none.
	Action string
	// ActionSymbol draws the action as a symbol, keeping its words as the
	// button's name and tooltip, for an action a symbol can carry.
	ActionSymbol string
	// ActionExplanation says in a sentence what running the action does.
	ActionExplanation string
	// ActionUnavailableReason says why the action cannot be taken now; ""
	// means it can. While it is set, the action is drawn disabled, and a
	// press, a key or a screen reader's press on it does nothing. The reason
	// takes the place of ActionExplanation: it is the line under the
	// symbol's words in its tooltip, the whole tooltip of an action shown as
	// words (a tooltip does not repeat words already on screen), and the
	// description a screen reader hears. The heading itself still opens and
	// closes.
	ActionUnavailableReason string
	// Strong draws the name bold and the rule above in the strong border
	// colour.
	Strong bool
	// Collapsible lets the heading open and close its group.
	Collapsible bool
	// Expanded is whether the group is open.
	Expanded bool
	// OnToggle runs after the heading opened or closed, with the new state.
	OnToggle func(expanded bool)
	// OnAction runs when the hoisted action is taken.
	OnAction func()

	link     *Link
	button   *IconButton
	lead     unison.Paneler // drawn before the name (SetLead)
	controls *unison.Panel  // the app's controls before the action
	// heldByAction is set while a press that began on an action that cannot
	// be taken is held, so its drag and release do nothing to the heading.
	heldByAction bool
}

// CountPart is one stretch of a SectionHeading's written count.
type CountPart struct {
	// Text is drawn as written.
	Text string
	// Ink is the part's colour; nil is the faint ink of a written count.
	Ink Ink
}

// NewSectionHeading returns an open heading that does not collapse.
func NewSectionHeading(ui *UI, label string) *SectionHeading {
	h := &SectionHeading{Text: label, Count: -1, Expanded: true}
	h.Self = h
	h.initControl(ui, h.toggle, unison.KeyReturn, unison.KeyNumPadEnter, unison.KeySpace)
	h.pressKeys = spaceOnWindows
	h.tip = func() string {
		at := h.arrange(h.ContentRect(false))
		if at.count == nil {
			if words := cmp.Or(h.writtenCount(), h.CountPhrase()); words != "" {
				return h.Text + ", " + words
			}
		}
		if at.label.shortened(h.Text) {
			return h.Text
		}
		return ""
	}
	keyDown := h.KeyDownCallback
	h.KeyDownCallback = func(key unison.KeyCode, mods mod.Modifiers, repeat bool) bool {
		if !h.Collapsible || !h.Focused() {
			return false
		}
		return keyDown(key, mods, repeat)
	}
	// unison hands a press on a disabled panel to its parent, so a press on
	// an action that cannot be taken arrives here. It is taken and does
	// nothing, rather than opening or closing the group or passing on to
	// what holds the heading.
	down, drag, up := h.MouseDownCallback, h.MouseDragCallback, h.MouseUpCallback
	h.MouseDownCallback = func(where geom.Point, button, clicks int, mods mod.Modifiers) bool {
		if h.onUnavailableAction(where) {
			h.heldByAction = true
			return true
		}
		return h.Collapsible && down(where, button, clicks, mods)
	}
	h.MouseDragCallback = func(where geom.Point, button int, mods mod.Modifiers) bool {
		return h.heldByAction || drag(where, button, mods)
	}
	h.MouseUpCallback = func(where geom.Point, button int, mods mod.Modifiers) bool {
		if h.heldByAction {
			h.heldByAction = false
			return true
		}
		return up(where, button, mods)
	}
	// The ring is drawn inside the bar: a heading sits flush against the rows
	// above and below, which would paint over a ring outside it.
	h.noRing = true
	act := func() {
		if h.ActionUnavailableReason == "" && h.OnAction != nil {
			h.OnAction()
		}
	}
	h.link = NewLink(ui, "")
	h.link.Role = RoleSmall
	h.link.tip = func() string {
		if h.link.Explanation == "" {
			if w, _ := h.link.layout(0).Size(); w > h.link.ContentRect(false).Width {
				return h.Action
			}
		}
		return h.link.Explanation
	}
	h.link.OnActivate = act
	h.button = NewIconButton(ui, "dot", "")
	h.button.Dense = true
	h.button.OnClick = act
	h.AddChild(h.link)
	h.AddChild(h.button)
	h.SetLayout(syncing{Layout: headingLayout{h}, sync: h.sync})
	h.DrawCallback = func(gc *unison.Canvas, dirty geom.Rect) {
		// The action's state is read again here, before the action draws, so
		// a reason set or cleared shows at the next redraw, without waiting
		// for a layout.
		h.syncAction()
		h.draw(gc, dirty)
	}
	h.DrawOverCallback = func(gc *unison.Canvas, _ geom.Rect) {
		if !h.KeyboardFocus() {
			return
		}
		w := float32(ui.Interface.FocusRingWidth())
		ring := h.ContentRect(true).Inset(geom.NewUniformInsets(w + w/2))
		paint := Color(ui.Theme.Tokens().FocusRing).Paint(gc, ring, paintstyle.Stroke)
		paint.SetStrokeWidth(w)
		gc.DrawRect(ring, paint)
	}
	return h
}

// SetLead draws p before the name, as a picture of the
// group's own, such as a project's icon. It is part of the heading: a press on
// it presses the heading, the pointer resting on it rests on the heading, and a
// screen reader hears the heading's name and nothing of p. One taller than the
// bar is drawn smaller. Each heading needs a panel of its own. nil takes the
// lead away.
func (h *SectionHeading) SetLead(p unison.Paneler) {
	h.swapLead(h.lead, p)
	h.lead = p
	if p != nil {
		silenceLead(p.AsPanel())
	}
}

// Lead is the panel SetLead gave, nil for none.
func (h *SectionHeading) Lead() unison.Paneler { return h.lead }

// SetControls places the app's controls and status marks just before the
// action, or at the right edge when there is no action. Tab visits the
// controls in the order given, before the action. Pressing one never opens
// or closes the group.
//
// Use compact controls. The heading measures them at each layout and keeps
// its usual height. After hiding or resizing one, call MarkForLayoutAndRedraw
// on the heading. Call SetControls with no arguments to remove them all.
func (h *SectionHeading) SetControls(controls ...unison.Paneler) {
	if h.controls != nil {
		h.controls.RemoveAllChildren()
		h.RemoveChild(h.controls)
		h.controls = nil
	}
	if len(controls) > 0 {
		h.controls = Line(h.ui, SizeSpaceSnug, controls...)
		h.controls.Layout().(*LineLayout).ClipFixed = true
		// Unison passes a press on a disabled button or a status mark
		// to its parent. Stop it here before it reaches the heading.
		h.controls.MouseDownCallback = func(geom.Point, int, int, mod.Modifiers) bool { return true }
		h.AddChildAtIndex(h.controls, h.IndexOfChild(h.link))
	}
	h.MarkForLayoutAndRedraw()
}

func (h *SectionHeading) takesPress() bool { return h.Collapsible }

func (h *SectionHeading) toggle() {
	if !h.Collapsible {
		return
	}
	h.Expanded = !h.Expanded
	h.MarkForRedraw()
	if h.OnToggle != nil {
		h.OnToggle(h.Expanded)
	}
}

func (h *SectionHeading) sync() {
	h.SetFocusable(h.Collapsible)
	symbolic := h.Action != "" && h.ActionSymbol != ""
	h.link.Hidden = h.Action == "" || symbolic
	h.button.Hidden = !symbolic
	h.link.Text, h.button.Label = h.Action, h.Action
	if symbolic {
		h.button.Symbol = h.ActionSymbol
	}
	h.syncAction()
}

// syncAction gives the action its explanation, or the reason it cannot be
// taken, and enables or disables it to match.
func (h *SectionHeading) syncAction() {
	available := h.ActionUnavailableReason == ""
	explanation := h.ActionExplanation
	if !available {
		explanation = h.ActionUnavailableReason
	}
	h.link.Explanation, h.button.Explanation = explanation, explanation
	h.link.SetEnabled(available)
	h.button.SetEnabled(available)
}

// onUnavailableAction reports whether a point in the heading is on its
// action while the action cannot be taken.
func (h *SectionHeading) onUnavailableAction(where geom.Point) bool {
	if h.ActionUnavailableReason == "" {
		return false
	}
	for _, p := range []*unison.Panel{h.link.AsPanel(), h.button.AsPanel()} {
		if !p.Hidden && where.In(p.FrameRect()) {
			return true
		}
	}
	return false
}

// CountPhrase is the count at the right end: "1 account", "1,200 accounts",
// the grouped number alone when nothing was named, and "" when there is no
// count or the caller wrote one out in CountText or CountParts.
func (h *SectionHeading) CountPhrase() string {
	switch {
	case h.writtenCount() != "" || h.Count < 0:
		return ""
	case h.Counted == "":
		return h.ui.Number(h.Count)
	}
	return h.ui.CountPhrase(h.Count, h.Counted, h.CountedPlural)
}

// writtenCount is the count the caller wrote out, in words: the parts joined,
// or else CountText. "" when the caller wrote none.
func (h *SectionHeading) writtenCount() string {
	var b strings.Builder
	for _, part := range h.CountParts {
		b.WriteString(part.Text)
	}
	if b.Len() > 0 {
		return b.String()
	}
	return h.CountText
}

// nameStyle is the name's style: the small role, bold when strong.
func (h *SectionHeading) nameStyle() text.Style {
	weight := text.Regular
	if h.Strong {
		weight = text.Bold
	}
	return h.ui.Type(RoleSmall, weight, h.ui.Theme.Tokens().TextPrimary)
}

// countLayout returns the count and whether it belongs beside the name.
// A written count can include several colours.
func (h *SectionHeading) countLayout() (count *text.Layout, beside bool) {
	var parts []text.Span
	add := func(s string, ink Ink) {
		if s == "" {
			return
		}
		if ink == nil {
			ink = InkTextFaint
		}
		st := h.ui.Type(RoleSmall, text.Regular, ink.Of(h.ui))
		st.Tabular = true
		parts = append(parts, text.Span{Text: s, Style: st})
	}
	for _, part := range h.CountParts {
		add(part.Text, part.Ink)
	}
	if len(parts) == 0 {
		add(h.CountText, nil)
	}
	beside = len(parts) > 0
	if !beside {
		add(h.CountPhrase(), nil)
	}
	if len(parts) == 0 {
		return nil, false
	}
	return h.ui.Fonts.Layout(parts, text.Options{}), beside
}

type headingParts struct {
	lead        geom.Rect
	label, kind disclosureLabel
	count       *text.Layout
	countAt     geom.Point
}

// nameRoom keeps space for an ellipsis and the whole chevron.
func (h *SectionHeading) nameRoom() float32 {
	room := float32(h.ui.Size(RoleSmall))
	if h.Collapsible {
		room += h.ui.disclosureMarkRoom()
	}
	return room
}

// Use the same control positions for drawing and for the tooltip. Leave
// out a count that cannot fit in full, then fit the kind after the name.
func (h *SectionHeading) arrange(b geom.Rect) headingParts {
	ui, m := h.ui, h.ui.Interface
	gap := float32(m.StackGap())
	x, right := b.X+float32(m.Space()), b.Right()-float32(m.Space())
	var out headingParts
	reserve := h.nameRoom()
	// Both forms of the action get the same frame. Keep the wider gap
	// before a lone action and the usual gap before the app's controls.
	last, separation := h.link.FrameRect(), 2*gap
	if h.controls != nil && h.controls.FrameRect().Width > 0 {
		last, separation = h.controls.FrameRect(), gap
	}
	if last.Width > 0 {
		right = last.X - min(separation, max(0, last.X-x-reserve))
	}
	nameEnd := right
	count, beside := h.countLayout()
	if count != nil {
		if w, height := count.Size(); right-x >= reserve+gap+w {
			out.count = count
			out.countAt = geom.NewPoint(right-w, b.CenterY()-height/2)
			nameEnd = out.countAt.X - gap
			if !beside {
				right = nameEnd
			}
		}
	}
	if h.lead != nil {
		size := leadSize(h.lead.AsPanel(), b.Size)
		if nameEnd-x >= size.Width+gap+reserve {
			out.lead = geom.NewRect(x, b.CenterY()-size.Height/2, size.Width, size.Height)
			x += size.Width + gap
		}
	}
	out.label = ui.disclosureLabel(b, x, nameEnd, []text.Span{{Text: h.Text, Style: h.nameStyle()}}, h.Collapsible)
	x = out.label.end + gap
	if beside && out.count != nil {
		out.countAt.X = x
		w, _ := out.count.Size()
		x += w + gap
	}
	if h.Kind != "" {
		st := ui.Type(RoleSmall, text.Regular, ui.Theme.Tokens().TextMuted)
		out.kind = ui.disclosureLabel(b, x, right, []text.Span{{Text: h.Kind, Style: st}}, false)
	}
	return out
}

type headingLayout struct{ h *SectionHeading }

func (l headingLayout) LayoutSizes(*unison.Panel, geom.Size) (minSize, prefSize, maxSize geom.Size) {
	m := l.h.ui.Interface
	hgt := float32(m.RowHeightCompact())
	return geom.NewSize(0, hgt), geom.NewSize(float32(m.Px(400)), hgt), geom.NewSize(unison.DefaultMaxSize, hgt)
}

func (l headingLayout) PerformLayout(target *unison.Panel) {
	h, m := l.h, l.h.ui.Interface
	b := target.ContentRect(false)
	x, right := b.X+float32(m.Space()), b.Right()-float32(m.Space())
	var controls geom.Size
	if h.controls != nil {
		_, controls, _ = h.controls.Sizes(geom.Size{})
	}
	var action geom.Rect
	side := float32(m.RowHeightCompact() - 2*m.FocusRingWidth())
	if !h.link.Hidden || !h.button.Hidden {
		size := geom.NewSize(side, side)
		if !h.link.Hidden {
			_, size, _ = h.link.Sizes(geom.Size{})
			// Share the space left after the controls between the two names.
			room := right - x - controls.Width - 2*float32(m.StackGap())
			size.Width = min(size.Width, max(float32(m.Small()), room/2))
		}
		size.Width = min(size.Width, max(0, right-x))
		action = geom.NewRect(right-size.Width, b.CenterY()-size.Height/2, size.Width, size.Height)
		right = action.X
	}
	h.link.SetFrameRect(action)
	h.button.SetFrameRect(action)
	if h.controls != nil {
		room := max(0, right-x-h.nameRoom())
		controls.Width = min(controls.Width, room)
		controls.Height = min(controls.Height, side)
		if action.Width > 0 {
			right -= min(float32(m.SpaceSnug()), room-controls.Width)
		}
		h.controls.SetFrameRect(geom.NewRect(right-controls.Width, b.CenterY()-controls.Height/2, controls.Width, controls.Height))
		// Two controls can change size without changing their total width.
		h.controls.NeedsLayout = true
	}
	if h.lead != nil {
		h.lead.AsPanel().SetFrameRect(toWholePixels(target, h.arrange(b).lead))
	}
}

func (h *SectionHeading) draw(gc *unison.Canvas, _ geom.Rect) {
	ui, t, m := h.ui, h.ui.Theme.Tokens(), h.ui.Interface
	p := painterFor(gc, ui)
	b := h.ContentRect(false)
	ground := t.PanelBackground
	if h.Collapsible && h.hovered {
		ground = t.HoverTint
	}
	p.fill(b, ground)
	rule := t.Border
	if h.Strong {
		rule = t.BorderStrong
	}
	p.fill(geom.NewRect(b.X, b.Y, b.Width, float32(m.Hairline())), rule)
	at := h.arrange(b)
	at.label.draw(p, disclosureOpen(h.Expanded))
	at.kind.draw(p, 0)
	if at.count != nil {
		at.count.Draw(gc, at.countAt.X, at.countAt.Y)
	}
}

// ProvideAccessibility describes a collapsible heading as a button with its
// expanded state. Unison omits children of a text node, so a fixed heading
// needs the group role when it includes an action or the app's controls.
// Windows doesn't read a button or heading's Value, so the count goes in
// the description.
func (h *SectionHeading) ProvideAccessibility(b *unison.AccessibilityBuilder) {
	n := b.Node()
	if n.Role == role.Auto {
		switch {
		case h.Collapsible:
			n.Role = role.Button
		case h.Action != "" || h.controls != nil:
			n.Role = role.Group
		default:
			n.Role = role.Heading
		}
	}
	n.Name = h.Text
	if h.Collapsible {
		n.Expandable, n.Expanded = true, h.Expanded
		n.Description = "Collapsed"
		if h.Expanded {
			n.Description = "Expanded"
		}
		n.Actions = n.Actions.With(accessibility.Press)
	}
	if words := cmp.Or(h.writtenCount(), h.CountPhrase()); words != "" {
		if n.Description != "" {
			n.Description += ", "
		}
		n.Description += words
	}
}

// PerformAccessibilityAction opens or closes the group for a screen reader.
func (h *SectionHeading) PerformAccessibilityAction(req accessibility.ActionRequest) bool {
	if req.Action != accessibility.Press || !h.Collapsible {
		return false
	}
	h.toggle()
	return true
}
