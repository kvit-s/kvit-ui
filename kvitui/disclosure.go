package kvitui

import (
	"github.com/kvit-s/kvit-ui/kvitui/text"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/toolbox/v2/xreflect"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/accessibility"
	"github.com/richardwilkes/unison/enums/align"
	"github.com/richardwilkes/unison/enums/role"
)

// Disclosure opens and closes a section under its heading. The chevron
// follows the title and turns as the section opens. With reduced motion
// the whole change happens at once.
//
// Sections that share a Group behave as an accordion: opening one closes the
// others in the same window.
type Disclosure struct {
	unison.Panel
	ui *UI
	// Title names the section.
	Title string
	// Group makes sections sharing it an accordion; "" stands alone.
	Group string
	// Count appears at the right edge, aligned with the end of the content.
	// A negative count leaves the space for the title.
	Count int
	// OnToggle runs after the section opened or closed, with the new state.
	OnToggle func(expanded bool)

	disclosureMotion
	trigger *disclosureTrigger
	body    *unison.Panel
	lead    unison.Paneler
}

// disclosureTrigger is the row that opens and closes the section.
type disclosureTrigger struct {
	control
	d *Disclosure
}

// NewDisclosure returns a closed section holding content. A ListRow
// directly inside uses the section's margins unless it has its own.
func NewDisclosure(ui *UI, title string, content ...unison.Paneler) *Disclosure {
	d := &Disclosure{ui: ui, Title: title, Count: -1}
	d.Self = d
	t := &disclosureTrigger{d: d}
	t.Self = t
	t.initControl(ui, func() { d.SetExpanded(!d.expanded) }, unison.KeySpace, unison.KeyReturn, unison.KeyNumPadEnter)
	// On the Windows form Enter belongs to a dialog's focused or default
	// button, so Space alone opens and closes the section (KEY-6).
	t.pressKeys = spaceOnWindows
	t.ringRadius = func() float32 { return float32(ui.Interface.RadiusCard()) }
	t.tip = func() string {
		at := t.arrange(t.ContentRect(false))
		title := plainWords(d.Title)
		if d.Count >= 0 && at.count == nil {
			return title + ", " + ui.Number(d.Count)
		}
		if at.label.shortened(title) {
			return title
		}
		return ""
	}
	t.DrawCallback = t.draw
	d.trigger = t
	d.body = newSpillClip()
	d.body.SetLayout(oneColumn())
	d.Panel.AddChild(t)
	d.Panel.AddChild(d.body)
	d.SetLayout(disclosureLayout{d})
	d.SetContent(content...)
	return d
}

// SetContent replaces the panels below the heading without opening or
// closing the section. Call it with no arguments to clear the section.
// Count stays as set by the caller.
func (d *Disclosure) SetContent(content ...unison.Paneler) {
	children := make([]*unison.Panel, 0, len(content))
	for _, p := range content {
		if child := d.prepareChild(p); child != nil {
			children = append(children, child)
		}
	}
	w := d.Window()
	var focus *unison.Panel
	if w != nil {
		focus = w.CurrentFocus()
	}
	inside := within(focus, d.body)
	holdOnly(d.body, children)
	Relayout(d.body, true)
	if inside && w.CurrentFocus() == nil {
		// The window restores focus by row key or position when rows
		// remain. Otherwise return it to the heading, as on closing.
		if row := listRowOf(focus); row == nil || len(rowsIn(d.body, row.listKind())) == 0 {
			d.trigger.Focus()
		}
	}
}

// AddChild appends content below the heading, just like passing it to
// NewDisclosure. If the section is open, it grows to fit the new content.
func (d *Disclosure) AddChild(p unison.Paneler) {
	if child := d.prepareChild(p); child != nil {
		d.body.AddChild(child)
		Relayout(d, false)
	}
}

func (d *Disclosure) prepareChild(p unison.Paneler) *unison.Panel {
	if xreflect.IsNil(p) {
		return nil
	}
	child := p.AsPanel()
	if row, ok := child.Self.(*ListRow); ok && row.Margins == nil {
		row.Margins = Padding(d.ui, Px(0))
	}
	if child.LayoutData() == nil {
		child.SetLayoutData(&unison.FlexLayoutData{HAlign: align.Fill, HGrab: true})
	}
	return child
}

// SetLead puts a picture or icon before the title. Pressing it opens or
// closes the section. Pass nil to remove it.
func (d *Disclosure) SetLead(p unison.Paneler) {
	d.trigger.swapLead(d.lead, p)
	d.lead = p
	if p != nil {
		silenceLead(p.AsPanel())
	}
	d.MarkForLayoutAndRedraw()
}

// Lead returns the picture before the title, or nil.
func (d *Disclosure) Lead() unison.Paneler { return d.lead }

// Expanded reports whether the section is open.
func (d *Disclosure) Expanded() bool { return d.expanded }

// SetExpanded opens or closes the section, and closes the others in its
// group when it opens.
func (d *Disclosure) SetExpanded(expanded bool) {
	if d.expanded == expanded {
		return
	}
	d.expanded = expanded
	if w := d.Window(); w != nil {
		if !expanded && within(w.CurrentFocus(), d.body) {
			d.trigger.Focus()
		}
		if expanded && d.Group != "" {
			closeGroup(w.Content(), d)
		}
	}
	d.animate(d.ui, d.AsPanel(), d.relayoutWindow)
	if d.OnToggle != nil {
		d.OnToggle(expanded)
	}
}

// closeGroup closes every other open section in d's group under p.
func closeGroup(p *unison.Panel, d *Disclosure) {
	for _, c := range p.Children() {
		if o, ok := c.Self.(*Disclosure); ok && o != d && o.Group == d.Group && o.expanded {
			o.SetExpanded(false)
		}
		closeGroup(c, d)
	}
}

// relayoutWindow lays the window out again, since the section's height moves
// what is below it.
func (d *Disclosure) relayoutWindow() {
	if w := d.Window(); w != nil {
		w.Content().MarkForLayoutRecursively()
		w.MarkForRedraw()
	} else {
		d.MarkForLayoutRecursivelyUpward()
	}
}

// The body starts one level in and ends under the right edge of the
// count. Measure wrapped content at exactly the width it will get.
type disclosureLayout struct{ d *Disclosure }

func (l disclosureLayout) bodyRect(width float32) geom.Rect {
	m := l.d.ui.Interface
	left := float32(m.Space() + m.ViewMargin())
	w := max(0, width-left-float32(m.Space()))
	_, p, _ := l.d.body.Sizes(geom.NewSize(w, 0))
	return geom.NewRect(left, float32(m.RowHeightSlim()+m.SpaceSnug()), w, p.Height)
}

func (l disclosureLayout) LayoutSizes(_ *unison.Panel, hint geom.Size) (minSize, prefSize, maxSize geom.Size) {
	m := l.d.ui.Interface
	w := float32(m.Px(400))
	if hint.Width > 0 {
		w = hint.Width
	}
	h := float32(m.RowHeightSlim())
	if l.d.open > 0 && len(l.d.body.Children()) > 0 {
		h += l.d.open * (l.bodyRect(w).Height + 2*float32(m.SpaceSnug()))
	}
	return geom.NewSize(0, h), geom.NewSize(float32(m.Px(400)), h), geom.NewSize(unison.DefaultMaxSize, h)
}

func (l disclosureLayout) PerformLayout(target *unison.Panel) {
	d, m := l.d, l.d.ui.Interface
	r := target.ContentRect(false)
	d.trigger.SetFrameRect(geom.NewRect(r.X, r.Y, r.Width, float32(m.RowHeightSlim())))
	if d.lead != nil {
		at := d.trigger.arrange(d.trigger.ContentRect(false))
		d.lead.AsPanel().SetFrameRect(toWholePixels(d.trigger.AsPanel(), at.lead))
	}
	d.body.Hidden = d.open == 0 || len(d.body.Children()) == 0
	if !d.body.Hidden {
		body := l.bodyRect(r.Width)
		body.X += r.X
		body.Y += r.Y
		body.Height *= d.open
		d.body.SetFrameRect(body)
	}
}

type disclosureParts struct {
	lead    geom.Rect
	label   disclosureLabel
	count   *text.Layout
	countAt geom.Point
}

func (t *disclosureTrigger) arrange(b geom.Rect) disclosureParts {
	d, ui := t.d, t.ui
	tk, m := ui.Theme.Tokens(), ui.Interface
	x, right := b.X+float32(m.Space()), b.Right()-float32(m.Space())
	gap := float32(m.SpaceNear())
	var out disclosureParts
	reserve := ui.DisclosureMarkRoom() + float32(ui.Size(RoleBody))
	if d.Count >= 0 {
		st := ui.Type(RoleCaption, text.Regular, tk.TextMuted)
		st.Tabular = true
		count := ui.Fonts.Layout([]text.Span{{Text: ui.Number(d.Count), Style: st}}, text.Options{})
		if w, h := count.Size(); right-x >= w+gap+reserve {
			out.count = count
			out.countAt = geom.NewPoint(right-w, b.CenterY()-h/2)
			right -= w + gap
		}
	}
	if d.lead != nil {
		side := float32(m.IconSize())
		if right-x >= side+gap+reserve {
			size := leadSize(d.lead.AsPanel(), geom.NewSize(side, side))
			out.lead = geom.NewRect(x+(side-size.Width)/2, b.CenterY()-size.Height/2, size.Width, size.Height)
			x += side + gap
		}
	}
	words := ui.accessSpans(t.AsPanel(), plainWords(d.Title), ui.Type(RoleBody, text.Regular, tk.TextPrimary))
	out.label = ui.disclosureLabel(b, x, right, words, true)
	return out
}

func (t *disclosureTrigger) draw(gc *unison.Canvas, _ geom.Rect) {
	d, ui := t.d, t.ui
	tk, m := ui.Theme.Tokens(), ui.Interface
	b := t.ContentRect(false)
	p := painterFor(gc, ui)
	switch {
	case t.hovered:
		p.round(b, float32(m.RadiusCard()), tk.HoverTint)
	case d.expanded:
		p.round(b, float32(m.RadiusCard()), tk.PanelBackground)
	}
	at := t.arrange(b)
	at.label.draw(p, d.open)
	if at.count != nil {
		at.count.Draw(gc, at.countAt.X, at.countAt.Y)
	}
}

// ProvideAccessibility describes the trigger as a button that says whether
// its section is open, which the chevron says to everybody else.
func (t *disclosureTrigger) ProvideAccessibility(b *unison.AccessibilityBuilder) {
	n := b.Node()
	if n.Role == role.Auto {
		n.Role = role.Button
	}
	n.Name = plainWords(t.d.Title)
	n.Expandable, n.Expanded = true, t.d.expanded
	n.Description = "Collapsed"
	if t.d.expanded {
		n.Description = "Expanded"
	}
	if t.d.Count >= 0 {
		n.Description += ", " + t.ui.Number(t.d.Count)
	}
	if t.Enabled() {
		n.Actions = n.Actions.With(accessibility.Press)
	}
}

// PerformAccessibilityAction opens or closes the section for a screen reader.
func (t *disclosureTrigger) PerformAccessibilityAction(req accessibility.ActionRequest) bool {
	if req.Action != accessibility.Press || !t.Enabled() {
		return false
	}
	t.fire()
	return true
}

// accessWords are the section's title for its access key.
func (t *disclosureTrigger) accessWords() string { return t.d.Title }

// accessPress opens or closes the section, as its access key does.
func (t *disclosureTrigger) accessPress() {
	if t.Enabled() {
		t.fire()
	}
}
