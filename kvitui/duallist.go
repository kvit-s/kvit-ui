package kvitui

import (
	"slices"
	"strconv"

	"github.com/kvit-s/kvit-ui/kvitui/text"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/accessibility"
	"github.com/richardwilkes/unison/enums/align"
	"github.com/richardwilkes/unison/enums/mod"
	"github.com/richardwilkes/unison/enums/paintstyle"
	"github.com/richardwilkes/unison/enums/role"
)

// DualList is two lists with items moving between them: what is available,
// and what is chosen and in what order, which is the shape of choosing which
// columns a table shows. The chosen side is ordered and the available side is
// not, because column order matters and which columns exist does not.
// Everything works from the keyboard: each list is one stop in the tab order
// whose cursor the arrow keys move and whose Return moves the item across,
// and the buttons between them move and reorder, each saying which way with
// an arrow and what it does in its name. Alt with an arrow key moves a chosen
// item in the order too. An item can also be dragged, from either list to its
// place among the chosen ones or back: it is lifted over the others, which make
// room for it, and Escape puts it back. Dragging is never the only way, since a
// list ordered only by dragging is unusable without a mouse.
type DualList struct {
	unison.Panel
	ui *UI
	// Available and Chosen are the two lists; Chosen is in order.
	Available, Chosen []Option
	// AvailableLabel and ChosenLabel head the two lists.
	AvailableLabel, ChosenLabel string
	// OnChange runs after an item moves, with both lists as they now are. A
	// drag runs it once, as the item is let go in another place.
	OnChange func(available, chosen []Option)

	left, right                      *dualSide
	show, hide, earlier, later       *IconButton
	leftHead, rightHead              *Label
	leftColumn, rightColumn, buttons *unison.Panel
	drag                             *dualDrag // the press on an item, and the drag it becomes
}

// NewDualList returns the two lists.
func NewDualList(ui *UI, available, chosen []Option) *DualList {
	d := &DualList{ui: ui, Available: available, Chosen: chosen, AvailableLabel: "Available", ChosenLabel: "Shown, in order"}
	d.Self = d
	d.left = newDualSide(d, false)
	d.right = newDualSide(d, true)
	button := func(symbol, label string, act func()) *IconButton {
		b := NewIconButton(ui, symbol, label)
		b.Form = Ordinary
		b.OnClick = act
		return b
	}
	d.show = button("arrow-right", "Show", func() { d.moveAcross(false, d.left.cursor) })
	d.hide = button("arrow-left", "Hide", func() { d.moveAcross(true, d.right.cursor) })
	d.earlier = button("arrow-up", "Move up", func() { d.reorder(-1) })
	d.later = button("arrow-down", "Move down", func() { d.reorder(1) })
	d.leftHead, d.rightHead = NewLabel(ui, ""), NewLabel(ui, "")
	for _, l := range []*Label{d.leftHead, d.rightHead} {
		l.Role, l.Ink = RoleSmall, InkTextMuted
	}
	column := func(head *Label, side *dualSide) *unison.Panel {
		side.SetLayoutData(&unison.FlexLayoutData{HAlign: align.Fill, VAlign: align.Fill, HGrab: true, VGrab: true})
		c := Column(ui, SizeSpaceNear, head, side)
		c.SetLayoutData(&unison.FlexLayoutData{HAlign: align.Fill, VAlign: align.Fill, HGrab: true, VGrab: true})
		return c
	}
	d.leftColumn, d.rightColumn = column(d.leftHead, d.left), column(d.rightHead, d.right)
	d.buttons = Column(ui, SizeSpaceNear, d.show, d.hide, d.earlier, d.later)
	d.buttons.SetLayoutData(&unison.FlexLayoutData{VAlign: align.Middle})
	d.AddChild(d.leftColumn)
	d.AddChild(d.buttons)
	d.AddChild(d.rightColumn)
	d.SetLayout(syncing{Layout: &spaced{FlexLayout: unison.FlexLayout{Columns: 3}, ui: ui, gap: SizeColumnGap, horizontal: true}, sync: d.sync})
	d.DrawOverCallback = func(gc *unison.Canvas, _ geom.Rect) { d.drawHeld(gc) }
	return d
}

func (d *DualList) sync() {
	d.leftHead.Text, d.rightHead.Text = d.AvailableLabel, d.ChosenLabel
	d.left.clamp()
	d.right.clamp()
	d.show.SetEnabled(d.left.cursor >= 0 && d.left.cursor < len(d.Available))
	d.hide.SetEnabled(d.right.cursor >= 0 && d.right.cursor < len(d.Chosen))
	d.earlier.SetEnabled(d.right.cursor > 0 && d.right.cursor < len(d.Chosen))
	d.later.SetEnabled(d.right.cursor >= 0 && d.right.cursor < len(d.Chosen)-1)
}

// changed redraws after a move and says so.
func (d *DualList) changed() {
	d.MarkForLayoutAndRedraw()
	d.left.MarkForRedraw()
	d.right.MarkForRedraw()
	if d.OnChange != nil {
		d.OnChange(d.Available, d.Chosen)
	}
}

// moveAcross moves an item from one list to the end of the other.
func (d *DualList) moveAcross(fromChosen bool, i int) {
	d.abandon()
	from, to := &d.Available, &d.Chosen
	if fromChosen {
		from, to = to, from
	}
	if i < 0 || i >= len(*from) {
		return
	}
	item := (*from)[i]
	*from = slices.Delete(slices.Clone(*from), i, i+1)
	*to = append(slices.Clone(*to), item)
	d.changed()
	d.sayItem(item, !fromChosen, true)
}

// sayItem tells a screen reader where an item is, and in which of the lists
// when it has come from the other one.
func (d *DualList) sayItem(item Option, chosen, across bool) {
	list, in := d.Available, d.AvailableLabel
	if chosen {
		list, in = d.Chosen, d.ChosenLabel
	}
	if !across {
		in = ""
	}
	// The app may have put the lists in another order.
	if at := slices.IndexFunc(list, func(o Option) bool { return itemKey(o) == itemKey(item) }); at >= 0 {
		d.ui.sayPlace(item.Label, at, 1, len(list), in)
	}
}

// reorder moves the chosen item under the cursor one place earlier or later.
func (d *DualList) reorder(by int) {
	d.abandon()
	at := d.right.cursor
	to := at + by
	if at < 0 || at >= len(d.Chosen) {
		return
	}
	if to < 0 || to >= len(d.Chosen) {
		d.sayItem(d.Chosen[at], true, false)
		return
	}
	item := d.Chosen[at]
	list := slices.Clone(d.Chosen)
	list[at], list[to] = list[to], list[at]
	d.Chosen = list
	d.right.cursor = to
	d.changed()
	d.sayItem(item, true, false)
}

// dualSide is one of the two lists.
type dualSide struct {
	unison.Panel
	d       *DualList
	chosen  bool
	cursor  int
	hovered int
	look    focusLook // whether the keyboard brought the focus, for a system look's ring
	scrollY float32
	ease    wheelScroll
	jump    typeSelect // jumping to a row by typing its name
	moves   rowMoves
	order   []Option // the items as they stand during a drag
}

func newDualSide(d *DualList, chosen bool) *dualSide {
	s := &dualSide{d: d, chosen: chosen, hovered: -1}
	s.Self = s
	s.SetFocusable(true)
	s.ease = wheelScroll{ui: d.ui,
		at:     func() (x, y float32) { return 0, s.scrollY },
		travel: func() (x, y float32) { return 0, s.travel() },
		moveTo: func(_, y float32) { s.scrollTo(y) }}
	s.SetSizer(func(geom.Size) (geom.Size, geom.Size, geom.Size) {
		m := d.ui.Interface
		return geom.NewSize(float32(m.Px(80)), s.rowHeight()), geom.NewSize(float32(m.Px(200)), float32(m.Px(240))),
			geom.NewSize(unison.DefaultMaxSize, unison.DefaultMaxSize)
	})
	s.DrawCallback = s.draw
	s.MouseMoveCallback = func(where geom.Point, _ mod.Modifiers) bool { s.hover(s.rowAt(where)); return false }
	s.MouseExitCallback = func() bool { s.hover(-1); return false }
	s.MouseDownCallback = func(where geom.Point, button, _ int, _ mod.Modifiers) bool {
		if button != unison.ButtonLeft {
			return false
		}
		s.look.keyboard = false
		d.ui.FocusPressed(s.AsPanel())
		if i := s.rowAt(where); i >= 0 {
			s.cursor = i
			// A press on an available item shows it once the button is let
			// go; a press on a chosen one puts the cursor there for the
			// buttons. Either may be the start of a drag.
			s.press(i, where)
			d.MarkForLayoutAndRedraw()
			s.MarkForRedraw()
		}
		return true
	}
	s.MouseDragCallback = func(where geom.Point, _ int, _ mod.Modifiers) bool {
		d.dragTo(s.PointTo(where, d.AsPanel()))
		return true
	}
	s.MouseUpCallback = func(_ geom.Point, button int, _ mod.Modifiers) bool {
		if button == unison.ButtonLeft {
			d.release(true)
		}
		return true
	}
	s.MouseWheelCallback = func(_, delta geom.Point, _ mod.Modifiers) bool { return s.ease.wheel(delta) }
	s.KeyDownCallback = s.keyDown
	s.RuneTypedCallback = func(ch rune) bool {
		if !s.jump.typing(ch) {
			return false
		}
		items := s.items()
		if i := s.jump.next(ch, s.cursor, len(items), func(i int) string { return items[i].Label }); i >= 0 {
			s.cursor = i
			s.revealCursor()
		}
		return true
	}
	s.GainedFocusCallback = func() {
		s.look.gained(d.ui)
		s.MarkForRedraw()
	}
	s.LostFocusCallback = s.MarkForRedraw
	return s
}

func (s *dualSide) items() []Option {
	switch {
	case s.d.lifting():
		return s.order
	case s.chosen:
		return s.d.Chosen
	}
	return s.d.Available
}

func (s *dualSide) rowHeight() float32 {
	if h := s.d.ui.lookPx(func(l tokens.LookMetrics) int { return l.Row }); h > 0 {
		return h
	}
	return float32(s.d.ui.Interface.RowHeightSlim())
}

func (s *dualSide) clamp() {
	n := len(s.items())
	if s.cursor >= n {
		s.cursor = n - 1
	}
	if s.cursor < 0 && n > 0 {
		s.cursor = 0
	}
}

func (s *dualSide) travel() float32 {
	return max(0, float32(len(s.items()))*s.rowHeight()-s.ContentRect(false).Height)
}

func (s *dualSide) scrollTo(y float32) {
	y = max(0, min(s.travel(), y))
	if y != s.scrollY {
		s.scrollY = y
		s.MarkForRedraw()
	}
}

func (s *dualSide) rowAt(where geom.Point) int {
	r := s.ContentRect(false)
	if !where.In(r) {
		return -1
	}
	i := int((where.Y - r.Y + s.scrollY) / s.rowHeight())
	if i >= len(s.items()) {
		return -1
	}
	return i
}

func (s *dualSide) hover(i int) {
	if i != s.hovered {
		s.hovered = i
		s.MarkForRedraw()
	}
}

func (s *dualSide) keyDown(key unison.KeyCode, mods mod.Modifiers, _ bool) bool {
	n := len(s.items())
	if n == 0 {
		return false
	}
	if s.d.lifting() {
		return true // the item is in the reader's hand
	}
	s.look.keyboard = true
	if by := rowStep(key, mods); by != 0 {
		if s.chosen {
			s.d.reorder(by)
			s.revealCursor()
		}
		return true
	}
	switch key {
	case unison.KeyUp:
		s.cursor = max(0, s.cursor-1)
	case unison.KeyDown:
		s.cursor = min(n-1, s.cursor+1)
	case unison.KeyHome:
		s.cursor = 0
	case unison.KeyEnd:
		s.cursor = n - 1
	case unison.KeyReturn, unison.KeyNumPadEnter, unison.KeySpace:
		s.d.moveAcross(s.chosen, s.cursor)
	default:
		return false
	}
	s.revealCursor()
	return true
}

// revealCursor scrolls the cursor's row into view and draws it.
func (s *dualSide) revealCursor() {
	top := float32(s.cursor) * s.rowHeight()
	view := s.ContentRect(false).Height
	switch {
	case top < s.scrollY:
		s.scrollTo(top)
	case top+s.rowHeight() > s.scrollY+view:
		s.scrollTo(top + s.rowHeight() - view)
	}
	s.d.MarkForLayoutAndRedraw()
	s.MarkForRedraw()
}

func (s *dualSide) draw(gc *unison.Canvas, _ geom.Rect) {
	ui := s.d.ui
	t, m := ui.Theme.Tokens(), ui.Interface
	p := painterFor(gc, ui)
	b := s.ContentRect(false)
	if l, ok := ui.systemLook(); ok {
		l.drawCardFace(p, b, choice{})
		s.drawItems(gc, b)
		return // outlined with its ground
	}
	p.fill(b, t.PanelBackground)
	s.drawItems(gc, b)
	// The panel's rule on all four sides.
	hair := float32(m.Hairline())
	for _, r := range []geom.Rect{
		geom.NewRect(b.X, b.Y, b.Width, hair), geom.NewRect(b.X, b.Bottom()-hair, b.Width, hair),
		geom.NewRect(b.X, b.Y, hair, b.Height), geom.NewRect(b.Right()-hair, b.Y, hair, b.Height),
	} {
		p.fill(r, t.Border)
	}
}

// drawnItem is an item as it is drawn, which stays what it was when the item is
// removed.
type drawnItem struct {
	item   Option
	number int // its place in the order, from 1
	st     rowState
}

func (s *dualSide) drawn(i int) drawnItem {
	return drawnItem{item: s.items()[i], number: i + 1, st: rowState{selected: i == s.cursor, hovered: i == s.hovered, held: s.Focused()}}
}

// rowBox is where an item's row is, scrolled.
func (s *dualSide) rowBox(i int) geom.Rect {
	b, rowH := s.ContentRect(false), s.rowHeight()
	return geom.NewRect(b.X, b.Y+float32(i)*rowH-s.scrollY, b.Width, rowH)
}

// drawRow draws an item in a box.
func (s *dualSide) drawRow(gc *unison.Canvas, o drawnItem, box geom.Rect) {
	ui := s.d.ui
	t, m := ui.Theme.Tokens(), ui.Interface
	p := painterFor(gc, ui)
	st, near := o.st, float32(m.SpaceNear())
	start, end := near, near
	number, ink := t.TextFaint, t.TextPrimary
	look, inLook := ui.systemLook()
	switch {
	case inLook:
		start, end = look.px(look.m.RowStart), look.px(look.m.RowEnd)
		look.drawRow(p, look.rowGround(box), st)
		if words := look.rowWords(st); words.Shown() {
			number, ink = look.solid(words), look.solid(words)
		}
	case st.selected:
		p.fill(box, t.FocusTint)
	case st.hovered:
		p.fill(box, t.HoverTint)
	}
	x := box.X + start
	if s.chosen {
		style := ui.Type(RoleCaption, text.Regular, number)
		style.Tabular = true
		l := ui.Fonts.Layout([]text.Span{{Text: strconv.Itoa(o.number), Style: style}}, text.Options{})
		w, h := l.Size()
		l.Draw(gc, x, box.Y+(box.Height-h)/2)
		x += w + near
	}
	l := ui.Fonts.Layout([]text.Span{{Text: o.item.Label, Style: ui.Type(RoleBody, text.Regular, ink)}},
		text.Options{MaxWidth: max(1, box.Right()-end-x), Elide: true})
	_, h := l.Size()
	l.Draw(gc, x, box.Y+(box.Height-h)/2)
	// The cursor's row is outlined as well as tinted, as a list row
	// under a list's own cursor is. In a system look the ring shows while
	// the keyboard is in the list.
	if inLook {
		if st.selected && st.held && s.look.keyboard {
			look.drawRowRing(p, box, look.rowGround(box), st, true)
		}
	} else if st.selected {
		w := float32(m.FocusRingWidth())
		ring := box.Inset(geom.NewUniformInsets(w + w/2))
		paint := Color(t.FocusRing).Paint(gc, ring, paintstyle.Stroke)
		paint.SetStrokeWidth(w)
		radius := float32(m.RadiusControl())
		gc.DrawRoundedRect(ring, geom.NewSize(radius, radius), paint)
	}
}

// ProvideAccessibility describes a side as a list of its items, the focus
// on the one under the cursor.
func (s *dualSide) ProvideAccessibility(b *unison.AccessibilityBuilder) {
	n := b.Node()
	n.Role = role.List
	n.Name = s.d.AvailableLabel
	if s.chosen {
		n.Name = s.d.ChosenLabel
	}
	r := s.ContentRect(false)
	rowH := s.rowHeight()
	for i, o := range s.items() {
		id := b.AddVirtualChild(i, func(v *accessibility.Node) {
			v.Role = role.ListItem
			v.Name = o.Label
			v.RowIndex = i
			v.Bounds = geom.NewRect(r.X, r.Y+float32(i)*rowH-s.scrollY, r.Width, rowH)
			v.Selectable, v.Selected = true, i == s.cursor
			v.Focusable = true
			v.Actions = v.Actions.With(accessibility.Press, accessibility.Focus)
		})
		if i == s.cursor {
			b.FocusChild(id)
		}
	}
}

// PerformAccessibilityAction moves an item across, or puts the cursor on it,
// for a screen reader.
func (s *dualSide) PerformAccessibilityAction(req accessibility.ActionRequest) bool {
	i, ok := req.Key.(int)
	if !ok || i < 0 || i >= len(s.items()) {
		return false
	}
	switch req.Action {
	case accessibility.Press:
		s.d.moveAcross(s.chosen, i)
	case accessibility.Focus:
		s.cursor = i
		s.RequestFocus()
	default:
		return false
	}
	s.d.MarkForLayoutAndRedraw()
	return true
}
