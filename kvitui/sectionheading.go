package kvitui

import (
	"cmp"
	"strings"

	"github.com/kvit-s/kvit-ui/kvitui/icons"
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

	link   *Link
	button *IconButton
	lead   unison.Paneler // drawn after the chevron, before the name (SetLead)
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

// SetLead draws p after the chevron and before the name: a picture of the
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

// texts are the name, the written count, the kind and the count phrase, at
// their natural widths.
func (h *SectionHeading) texts() (name, countText, kind, count *text.Layout) {
	ui := h.ui
	span := func(s string, ink Ink, tabular bool) text.Span {
		st := ui.Type(RoleSmall, text.Regular, ink.Of(ui))
		st.Tabular = tabular
		return text.Span{Text: s, Style: st}
	}
	lay := func(s string, ink Ink, tabular bool) *text.Layout {
		return ui.Fonts.Layout([]text.Span{span(s, ink, tabular)}, text.Options{})
	}
	var parts []text.Span
	for _, part := range h.CountParts {
		if part.Text == "" {
			continue
		}
		ink := part.Ink
		if ink == nil {
			ink = InkTextFaint
		}
		parts = append(parts, span(part.Text, ink, true))
	}
	if len(parts) == 0 {
		parts = []text.Span{span(h.CountText, InkTextFaint, true)}
	}
	name = ui.Fonts.Layout([]text.Span{{Text: h.Text, Style: h.nameStyle()}}, text.Options{})
	return name, ui.Fonts.Layout(parts, text.Options{}), lay(h.Kind, InkTextMuted, false), lay(h.CountPhrase(), InkTextFaint, true)
}

// headingParts is where each part of the bar goes.
type headingParts struct {
	chevron, lead, name, countText, kind, count, action geom.Rect
}

// arrange lays the bar out: a space in from each end, parts a stack gap
// apart, the empty room (or the kind, when there is one) taking what is
// left, and the action an extra stack gap from what is before it.
func (h *SectionHeading) arrange(b geom.Rect) headingParts {
	m := h.ui.Interface
	gap := float32(m.StackGap())
	name, countText, _, count := h.texts()
	written := h.writtenCount() != ""
	var out headingParts
	x, right := b.X+float32(m.Space()), b.Right()-float32(m.Space())
	mid := func(w, hgt float32) geom.Rect { return geom.NewRect(0, b.Y+(b.Height-hgt)/2, w, hgt) }
	// From the right: the action, then the count.
	if !h.link.Hidden || !h.button.Hidden {
		var size geom.Size
		if !h.button.Hidden {
			s := float32(m.RowHeightCompact() - 2*m.FocusRingWidth())
			size = geom.NewSize(s, s)
		} else {
			_, size, _ = h.link.Sizes(geom.Size{})
		}
		out.action = mid(size.Width, size.Height)
		out.action.X = right - size.Width
		right = out.action.X - 2*gap
	}
	if cw, ch := count.Size(); h.CountPhrase() != "" {
		out.count = mid(cw, ch)
		out.count.X = right - cw
		right = out.count.X - gap
	}
	if h.Collapsible {
		s := float32(m.IconSizeSmall())
		out.chevron = mid(s, s)
		out.chevron.X = x
		x += s + gap
	}
	if h.lead != nil {
		size := leadSize(h.lead.AsPanel(), geom.NewSize(max(0, right-x), b.Height))
		out.lead = mid(size.Width, size.Height)
		out.lead.X = x
		x += size.Width + gap
	}
	nw, nh := name.Size()
	var tw, th float32
	if written {
		tw, th = countText.Size()
	}
	// The room left is shared by the kind and the empty room; the kind takes
	// all of it and is cut short, then the name gives way.
	fixed := nw
	if written {
		fixed += gap + tw
	}
	room := right - x - fixed - gap
	if room < 0 {
		nw = max(0, nw+room)
		room = 0
	}
	out.name = mid(nw, nh)
	out.name.X = x
	x += nw + gap
	if written {
		out.countText = mid(tw, th)
		out.countText.X = x
		x += tw + gap
	}
	out.kind = geom.NewRect(x, b.Y, room, b.Height)
	return out
}

type headingLayout struct{ h *SectionHeading }

func (l headingLayout) LayoutSizes(*unison.Panel, geom.Size) (minSize, prefSize, maxSize geom.Size) {
	m := l.h.ui.Interface
	hgt := float32(m.RowHeightCompact())
	return geom.NewSize(0, hgt), geom.NewSize(float32(m.Px(400)), hgt), geom.NewSize(unison.DefaultMaxSize, hgt)
}

func (l headingLayout) PerformLayout(target *unison.Panel) {
	at := l.h.arrange(target.ContentRect(false))
	l.h.link.SetFrameRect(at.action)
	l.h.button.SetFrameRect(at.action)
	if l.h.lead != nil {
		l.h.lead.AsPanel().SetFrameRect(toWholePixels(target, at.lead))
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
	if h.Collapsible {
		symbol := "chevron-right"
		if h.Expanded {
			symbol = "chevron-down"
		}
		if g, ok := icons.Glyph(symbol); ok {
			drawGlyph(gc, ui, g, at.chevron.Width, t.TextFaint, at.chevron)
		}
	}
	_, countText, _, count := h.texts()
	put := func(l *text.Layout, box geom.Rect) {
		_, hgt := l.Size()
		l.Draw(gc, box.X, b.Y+(b.Height-hgt)/2)
	}
	put(ui.Fonts.Layout([]text.Span{{Text: h.Text, Style: h.nameStyle()}}, text.Options{MaxWidth: at.name.Width, Elide: true}), at.name)
	if h.writtenCount() != "" {
		put(countText, at.countText)
	}
	if h.Kind != "" && at.kind.Width > 0 {
		st := ui.Type(RoleSmall, text.Regular, t.TextMuted)
		put(ui.Fonts.Layout([]text.Span{{Text: h.Kind, Style: st}}, text.Options{MaxWidth: at.kind.Width, Elide: true}), at.kind)
	}
	if h.CountPhrase() != "" {
		put(count, at.count)
	}
}

// ProvideAccessibility describes the heading. unison treats a heading as a
// line of text and leaves its children out, so a heading that holds its
// action cannot be one: a heading that opens and closes is a button with its
// expanded state, the usual form of a disclosure, and a fixed heading with an
// action is a group named by the heading. Only a fixed heading with no action
// is a heading. The count, written out or a number, is spoken in the
// description, because Windows gives a button or a heading no value pattern, so
// a node's Value would never be read there.
func (h *SectionHeading) ProvideAccessibility(b *unison.AccessibilityBuilder) {
	n := b.Node()
	if n.Role == role.Auto {
		switch {
		case h.Collapsible:
			n.Role = role.Button
		case h.Action != "":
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
