package kvitui

import (
	"github.com/kvit-s/kvit-ui/kvitui/text"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/accessibility"
	"github.com/richardwilkes/unison/enums/mod"
	"github.com/richardwilkes/unison/enums/role"
)

// Tab is one tab in a row of them: a different view of the same thing. The
// selected tab is marked by an underline as well as by colour and weight, so
// the selection does not rest on colour alone, which is where that rule is
// most often broken: a coloured tab label looks obviously different to
// whoever drew it. In a system look it is drawn as the system's counterpart:
// an item of Windows' SelectorBar, marked by a short pill under its words, and
// on the Mac a button of an accessory bar, marked by a grey ground.
//
// When the tab with the keyboard is taken out of its row, the keyboard goes to
// the selected tab, or with none selected to a neighbour. The application
// selects the tab to show instead: getting the keyboard this way does not press
// a tab. A tab built anew with the RefKey it had keeps the keyboard.
type Tab struct {
	control
	// Text names the view, in sentence case: kvit-ui writes it in title
	// case on the macOS form (WRD-6).
	Text string
	// Selected marks the tab whose view is showing.
	Selected bool
	// Count is how many things the view holds, drawn beside the name; below
	// zero draws none.
	Count int
	// Explanation says in one sentence what the view shows, which two or
	// three words on a tab cannot. It is the tooltip and the accessible
	// description, and never a substitute for the name: a tab whose subject
	// is only in its explanation cannot be chosen without hovering it.
	Explanation string
	// OnClick runs when the tab is pressed.
	OnClick func()

	mark glide // the width of the accent mark under it, in Windows' look
	fade fade  // its ground under the pointer as it changes, in Kvit's own look
}

// NewTab returns an unselected tab with no count.
func NewTab(ui *UI, label string) *Tab {
	t := &Tab{Text: label, Count: -1}
	t.Self = t
	t.initControl(ui, func() {
		if t.OnClick != nil {
			t.OnClick()
		}
	}, unison.KeySpace)
	t.rove(t.oneStop)
	// The ring surrounds the tab's square ground, and in a system look has the
	// look's corners.
	t.ringRadius = func() float32 { return ui.lookPx(func(l tokens.LookMetrics) int { return l.Radius }) }
	// A row of tabs is one stop in the Tab order; Left and Right choose the
	// tab before or after (KEY-9).
	keys := t.KeyDownCallback
	t.KeyDownCallback = func(key unison.KeyCode, mods mod.Modifiers, repeat bool) bool {
		if mods&mod.NonSticky == 0 {
			// A row of tabs goes round at its ends, as Ctrl+Tab does.
			if next, moved := roveStep(siblings[*Tab](t.AsPanel()), t, key, false, true); moved {
				if next != nil {
					next.SetFocusable(true)
					next.Focus()
					next.fire()
				}
				return true
			}
		}
		return keys(key, mods, repeat)
	}
	t.SetSizer(t.sizes)
	t.DrawCallback = t.draw
	t.tip = func() string { return t.Explanation }
	return t
}

// layouts are the name and, when there is one, the count.
func (t *Tab) layouts() (name, count *text.Layout) {
	ui, tk := t.ui, t.ui.Theme.Tokens()
	weight, ink := text.Regular, tk.TextMuted
	if t.Selected {
		weight, ink = text.Bold, tk.TextPrimary
	}
	counted := tk.TextFaint
	if l, ok := ui.systemLook(); ok {
		// Windows writes the chosen tab as it writes the others, and the Mac
		// in semibold.
		weight, ink, counted = text.Regular, l.choiceInk(t.state()), tk.TextMuted
		if t.Selected && l.c.Lit.Shown() {
			weight = text.Semibold
			if l.c.OnLit.Shown() {
				counted = ink
			}
		}
	}
	name = ui.Fonts.Layout([]text.Span{{Text: ui.CommandCase(t.Text), Style: ui.Type(RoleBody, weight, ink)}}, text.Options{})
	if t.Count >= 0 {
		st := ui.Type(RoleCaption, text.Regular, counted)
		st.Tabular = true
		count = ui.Fonts.Layout([]text.Span{{Text: ui.Number(t.Count), Style: st}}, text.Options{})
	}
	return name, count
}

// content is the name, and the count a near space after it: their width and
// height together, and each laid out.
func (t *Tab) content() (width, height float32, name, count *text.Layout) {
	name, count = t.layouts()
	width, height = name.Size()
	if count != nil {
		cw, ch := count.Size()
		width += float32(t.ui.Interface.SpaceNear()) + cw
		height = max(height, ch)
	}
	return width, height, name, count
}

// state is what the tab is marked for in a system look.
func (t *Tab) state() choice {
	return choice{chosen: t.Selected, enabled: t.Enabled(), pressed: t.pressed, hovered: t.hovered}
}

// ground is the part of the tab its ground is drawn in, in a system look.
func (t *Tab) ground() geom.Rect {
	return t.ContentRect(false).Inset(geom.NewSymmetricInsets(t.ui.lookPx(func(l tokens.LookMetrics) int { return l.TabInset }), 0))
}

// ringBox is the box the focus ring goes round in a system look.
func (t *Tab) ringBox() (geom.Rect, bool) { return t.ground(), t.ui.Look() != LookKvit }

// oneStop makes the row the tab is in one stop in the Tab order.
func (t *Tab) oneStop() {
	oneStop(siblings[*Tab](t.AsPanel()), func(o *Tab) bool { return o.Selected })
}

func (t *Tab) sizes(geom.Size) (minSize, prefSize, maxSize geom.Size) {
	t.oneStop()
	m := t.ui.Interface
	w, h, _, _ := t.content()
	pad, tall := float32(m.SpaceLoose()), float32(m.TabHeight())
	if l, ok := t.ui.lookMetrics(); ok {
		pad, tall = float32(m.Px(l.TabPadding)), float32(m.Px(l.Tab))
	}
	size := geom.NewSize(w+2*pad, max(tall, h))
	return size, size, size
}

func (t *Tab) draw(gc *unison.Canvas, _ geom.Rect) {
	ui, tk, m := t.ui, t.ui.Theme.Tokens(), t.ui.Interface
	p := painterFor(gc, ui)
	b := t.ContentRect(false)
	l, inLook := ui.systemLook()
	if inLook {
		// Only the Mac draws a ground under a tab the pointer is on.
		st := t.state()
		st.mark = l.grown(&t.mark, t.AsPanel(), t.Selected)
		l.drawChoice(p, t.ground(), st, l.c.Lit.Shown())
	}
	if !inLook {
		var ground tokens.Tint
		if t.hovered && !t.Selected {
			ground = tokens.Solid(tk.HoverTint)
		}
		if at := t.fade.to(ui, t.AsPanel(), t.grounding(t.Selected), ground); at.Shown() {
			p.fillTint(b, at.Color, float32(at.Share))
		}
	}
	if !inLook && t.Selected {
		// Two design pixels, so it survives the smallest interface size and
		// does not read as a hairline rule.
		line := float32(m.SpaceTight())
		p.fill(geom.NewRect(b.X, b.Bottom()-line, b.Width, line), tk.Accent)
	}
	w, _, name, count := t.content()
	x := b.X + (b.Width-w)/2
	_, nh := name.Size()
	name.Draw(gc, x, b.Y+(b.Height-nh)/2)
	if count != nil {
		nw, _ := name.Size()
		_, ch := count.Size()
		count.Draw(gc, x+nw+float32(m.SpaceNear()), b.Y+(b.Height-ch)/2)
	}
}

// ProvideAccessibility announces a tab, with its count in its name, "Projects,
// 26 items", grouped as the reader groups digits, and says whether it is the
// selected one.
func (t *Tab) ProvideAccessibility(b *unison.AccessibilityBuilder) {
	n := b.Node()
	if n.Role == role.Auto {
		n.Role = role.Tab
	}
	n.Name = t.ui.CommandCase(t.Text)
	if t.Count >= 0 {
		n.Name += ", " + t.ui.CountPhrase(t.Count, "item", "")
	}
	n.Description = t.Explanation
	n.Selectable = true
	n.Selected = t.Selected
	if t.Enabled() {
		n.Actions = n.Actions.With(accessibility.Press)
	}
}

// PerformAccessibilityAction presses the tab for a screen reader.
func (t *Tab) PerformAccessibilityAction(req accessibility.ActionRequest) bool {
	if req.Action != accessibility.Press || !t.Enabled() {
		return false
	}
	t.fire()
	return true
}
