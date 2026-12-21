package kvitui

import (
	"math"
	"slices"
	"time"

	"github.com/kvit-s/kvit-ui/kvitui/icons"
	"github.com/kvit-s/kvit-ui/kvitui/palette"
	"github.com/kvit-s/kvit-ui/kvitui/text"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/accessibility"
	"github.com/richardwilkes/unison/enums/check"
	"github.com/richardwilkes/unison/enums/mod"
	"github.com/richardwilkes/unison/enums/pathop"
	"github.com/richardwilkes/unison/enums/role"
)

// menuBullet is the width of the dot marking the chosen one of a set of options
// on the Windows form. It is painted rather than taken from the symbol font,
// whose own dot is a speck two or three pixels wide that a reader scanning the
// column of marks does not find.
var menuBullet = Px(7)

// menuSymbolAt and menuWordsAt are where a line's symbol or picture stands and
// where its words start in Kvit's own look, from the line's left edge. A menu
// with a column for marks has both moved along by its width.
var (
	menuSymbolAt = SizeSpace
	menuWordsAt  = Px(30)
)

// menuMaxLines caps a menu's height: at most this many slim rows inside its
// frame, and never taller than the room the window has on the side it opens.
const menuMaxLines = 15

// menu is the Kvit menu: a list of commands in the window's popup layer. It
// takes the keyboard focus while open and gives it back when it closes.
type menu struct {
	unison.Panel
	ui       *UI
	title    string
	items    []MenuItem
	lit      int // the lit line, -1 for none
	pressed  bool
	hide     func()
	previous *unison.Panel
	tip      partTip
	parent   *menu // the menu this one opened from, for a submenu
	context  bool  // a context menu, which marks its default line
	list     bool  // a select's options, which a system look draws as its own list
	// marksApart gives the lines' marks a column of their own before the one
	// for symbols and pictures, so that a marked line keeps its picture: in a
	// menu that has both a line with a picture and one that can have a mark.
	marksApart bool
	// ownerWidth is the width of the select whose options the menu lists.
	ownerWidth func() float32
	keyed      bool // the lit line was lit by a key, which Windows' look rings
	// onSide, when set, is asked to open the menu beside this one, -1 for
	// the one before and 1 for the one after, on Left at the top level and
	// Right on a line without a submenu, as a menu bar's menus do.
	onSide func(dir int)
	// onClose, when set, runs once the menu has closed.
	onClose  func()
	sub      *menu // the submenu open beside a line, or nil
	subLine  int   // the line the submenu belongs to
	hoverGen int   // counts pointer moves, so a late submenu opening can tell it is stale
	// scrollY is how far the lines are scrolled, for a menu taller than its
	// frame; ease moves it the distance the wheel was turned.
	scrollY float32
	ease    wheelScroll
	// needInitialScroll opens on the checked line, once the frame's height
	// is known.
	needInitialScroll bool
	// dragging moves the handle, with the pointer's start and the scroll it
	// started from.
	dragging        bool
	dragStartY      float32
	dragStartScroll float32
	// handleHover lights the handle while the pointer rests on it.
	handleHover bool
	// chip draws the marks at the end of the lines.
	chip *Chip
	// cut says which lines had their words cut short when last drawn.
	cut map[int]bool
}

func newMenu(ui *UI, title string, items []MenuItem) *menu {
	if ui.form == FormWindows {
		items = menuAccessKeys(items)
	}
	m := &menu{ui: ui, title: title, items: items, lit: -1, needInitialScroll: true, chip: NewChip(ui, ""), cut: map[int]bool{}}
	m.marksApart = slices.ContainsFunc(items, func(it MenuItem) bool { return hasPicture(it.Picture) }) &&
		slices.ContainsFunc(items, func(it MenuItem) bool { return it.canHaveMark(ui.Mac()) })
	m.Self = m
	m.tip = partTip{ui: ui, owner: m}
	m.SetFocusable(true)
	m.SetSizer(m.sizes)
	m.ease = wheelScroll{ui: ui,
		at:     func() (x, y float32) { return 0, m.scrollY },
		travel: func() (x, y float32) { return 0, m.travel() },
		moveTo: func(_, y float32) { m.scrollTo(y) }}
	m.DrawCallback = m.draw
	m.KeyDownCallback = m.keyDown
	m.MouseWheelCallback = func(_ geom.Point, delta geom.Point, _ mod.Modifiers) bool { return m.ease.wheel(delta) }
	m.MouseMoveCallback = func(where geom.Point, _ mod.Modifiers) bool { m.pointerAt(where, false); return true }
	m.MouseDragCallback = func(where geom.Point, _ int, _ mod.Modifiers) bool { m.pointerAt(where, true); return true }
	// The first move over the menu arrives as the pointer entering it.
	m.MouseEnterCallback = m.MouseMoveCallback
	m.MouseExitCallback = func() bool {
		m.handleHover = false
		// The pointer leaving for the open submenu leaves its line lit.
		if m.sub == nil {
			m.light(-1)
		}
		m.MarkForRedraw()
		return true
	}
	m.MouseDownCallback = func(where geom.Point, _, _ int, _ mod.Modifiers) bool {
		if m.travel() > 0 && where.In(m.grabRect()) {
			m.dragging = true
			m.dragStartY, m.dragStartScroll = where.Y, m.scrollY
			return true
		}
		if m.travel() > 0 && where.In(m.stripRect()) {
			// A press on the track pages, as a scroll bar's does.
			if where.Y < m.thumbRect().Y {
				m.scrollTo(m.scrollY - m.viewH())
			} else {
				m.scrollTo(m.scrollY + m.viewH())
			}
			m.pressed = false
			return true
		}
		m.pressed = true
		m.light(m.lineAt(where))
		return true
	}
	m.MouseUpCallback = func(where geom.Point, _ int, _ mod.Modifiers) bool {
		if m.dragging {
			m.dragging = false
			m.MarkForRedraw()
			return true
		}
		if m.pressed {
			m.pressed = false
			if i := m.lineAt(where); i >= 0 {
				if len(m.items[i].Items) > 0 {
					m.openSub(i, false)
				} else {
					m.choose(i)
				}
			}
		}
		return true
	}
	m.FrameChangeCallback = func() {
		if w := m.Window(); w != nil {
			ui.watchWindow(w)
		}
	}
	return m
}

// frame is the width of the edge and the padding inside it, above the first
// line and below the last.
func (m *menu) frame() float32 {
	i := m.ui.Interface
	if l, ok := m.shape(); ok {
		return float32(i.Hairline()) + l.edge
	}
	return float32(i.Hairline() + i.SpaceSnug())
}

// frameSide is the same at the sides. In a system look the lines reach the
// outline, and the ground of the lit one keeps away from it instead.
func (m *menu) frameSide() float32 {
	if _, ok := m.ui.lookMetrics(); ok {
		return float32(m.ui.Interface.Hairline())
	}
	return m.frame()
}

func (m *menu) lineHeight(it MenuItem) float32 {
	if l, ok := m.shape(); ok {
		if it.Separator {
			return l.px(l.m.MenuRule)
		}
		return l.line
	}
	if it.Separator {
		return float32(m.ui.Interface.Hairline())
	}
	return float32(m.ui.Interface.RowHeightSlim())
}

// plainLine is the height of a line that is not a separator.
func (m *menu) plainLine() float32 { return m.lineHeight(MenuItem{}) }

// canHaveMark reports whether the line has a mark for its state or would have
// one in another state, so that a menu is laid out the same whether a line in it
// is on or off. mac is the macOS form, where a switch whose words say what
// choosing it does has no tick.
func (it MenuItem) canHaveMark(mac bool) bool {
	c := it.Command
	return it.Checked || it.Mixed || it.Radio || it.TurnOn != "" && !(mac && it.TurnOff != "") ||
		c != nil && c.Checked != nil && !(mac && c.TurnOn != "" && c.TurnOff != "")
}

// marksRoom is the width of the column kept for marks before the one for symbols
// and pictures: 0 where the two share one, and in a list whose chosen line is
// marked by a pill.
func (m *menu) marksRoom() float32 {
	if !m.marksApart {
		return 0
	}
	if l, ok := m.shape(); ok {
		if l.pill {
			return 0
		}
		return l.px(l.m.MenuMark)
	}
	return float32(menuWordsAt.Of(m.ui) - menuSymbolAt.Of(m.ui))
}

// stateMark is the mark that says a line's state (CMD-15): a bullet for the
// chosen one of a set of options on the Windows form, or the symbol of a tick,
// or of a dash for a line on for part of the selection on the macOS form. A line
// with nothing to say has neither.
func (m *menu) stateMark(it MenuItem) (symbol string, bullet bool) {
	switch {
	case it.Checked && it.Radio && !m.ui.Mac():
		return "", true
	case it.Checked:
		return "check", false
	case it.Mixed && m.ui.Mac():
		return "minus", false
	}
	return "", false
}

// drawBullet draws the bullet in the middle of box, on whole pixels, so its two
// sides are drawn alike.
func (m *menu) drawBullet(p painter, box geom.Rect, ink palette.Color) {
	d := float32(menuBullet.Of(m.ui))
	whole := func(v float32) float32 { return float32(math.Round(float64(v))) }
	p.round(geom.NewRect(whole(box.X+(box.Width-d)/2), whole(box.Y+(box.Height-d)/2), d, d), d/2, ink)
}

// wordsInk is the colour of a line's words in Kvit's own look.
func (m *menu) wordsInk(it MenuItem) palette.Color {
	t := m.ui.Theme.Tokens()
	switch {
	case it.Disabled:
		return t.TextDisabled
	case it.Danger:
		return t.Danger
	}
	return t.TextPrimary
}

// wordsWidth is the width of a line's words, none of them cut.
func (m *menu) wordsWidth(it MenuItem) float32 {
	w, _ := m.wordsIn(it, 0, m.wordsInk(it)).Size()
	return w
}

// wordsIn lays out a line's words in a colour, cut short to width when width is
// above 0.
func (m *menu) wordsIn(it MenuItem, width float32, ink palette.Color) *text.Layout {
	ui := m.ui
	weight := text.Regular
	if it.Default && !ui.Mac() {
		weight = text.Bold
	}
	st := ui.Type(RoleBody, weight, ink)
	words, _, at := AccessText(it.Text)
	if ui.Mac() {
		at = -1
	}
	spans := []text.Span{{Text: words, Style: st}}
	if at >= 0 {
		rs := []rune(words)
		key := st
		key.Underline = true
		spans = []text.Span{{Text: string(rs[:at]), Style: st}, {Text: string(rs[at : at+1]), Style: key}, {Text: string(rs[at+1:]), Style: st}}
	}
	return ui.Fonts.Layout(spans, text.Options{MaxWidth: width, Elide: width > 0})
}

func (m *menu) shortcut(it MenuItem) *text.Layout {
	return m.shortcutIn(it, RoleSmall, m.ui.Theme.Tokens().TextFaint)
}

// shortcutIn is the line's shortcut in a type role and a colour, or nil.
func (m *menu) shortcutIn(it MenuItem, role TypeRole, ink palette.Color) *text.Layout {
	words := m.ui.shortcutWords(it)
	if words == "" {
		return nil
	}
	return m.ui.Fonts.Layout([]text.Span{{Text: words, Style: m.ui.Type(role, text.Regular, ink)}}, text.Options{})
}

// endMarkWidth is the width of the marks at the end of the lines: that of the
// widest for all of them, so that they stand in a column, and 0 in a menu
// without any.
func (m *menu) endMarkWidth() float32 {
	widest, seen := float32(0), map[string]bool{}
	for _, it := range m.items {
		if it.endMark == "" || seen[it.endMark] {
			continue
		}
		seen[it.endMark] = true
		m.chip.Text = it.endMark
		widest = max(widest, preferred(m.chip).Width)
	}
	return wholeWidth(widest)
}

// MarkWordsOf are the marks a panel draws in place of the words a screen reader
// is told for them, each with those words: in a select's open list, each
// option's Mark with its MarkWords. A mark told as it is drawn is left out. It
// is for a test that compares what is drawn with what is told, as uitest's word
// table does.
func MarkWordsOf(p unison.Paneler) map[string][]string {
	m, ok := p.AsPanel().Self.(*menu)
	if !ok {
		return nil
	}
	marks := map[string][]string{}
	for _, it := range m.items {
		if it.endMark != "" && it.endMarkWords != it.endMark {
			marks[it.endMark] = append(marks[it.endMark], it.endMarkWords)
		}
	}
	return marks
}

// drawEndMark draws the mark of line i, width wide, halfway down box with its end
// at right. onAccent says the line is on the accent, which the chip's own ground
// would let through, so the window's is put under it as in a selected row.
func (m *menu) drawEndMark(p painter, i int, box geom.Rect, right, width float32, onAccent bool) {
	size := m.ui.Interface
	h := float32(size.ChipHeight())
	at := toWholePixels(m.AsPanel(), geom.NewRect(right-width, box.Y+(box.Height-h)/2, width, h))
	if onAccent {
		p.round(at, float32(size.RadiusChip()), m.ui.Theme.Tokens().WindowBackground)
	}
	m.chip.Text, m.chip.onHover = m.items[i].endMark, i == m.lit && !onAccent
	stampAt(p.gc, m.chip, at)
}

// fullH is the height of every line inside the frame.
func (m *menu) fullH() float32 {
	h := float32(0)
	for _, it := range m.items {
		h += m.lineHeight(it)
	}
	return h
}

// maxInsideH is the tallest the lines may stand inside the frame: 15 lines,
// read at layout and draw time so it follows the interface size.
func (m *menu) maxInsideH() float32 {
	return float32(menuMaxLines) * m.plainLine()
}

// viewH is the height the lines are shown in: all of them up to the
// maximum, scrolling past that, and never taller than the frame the window
// gave the menu.
func (m *menu) viewH() float32 {
	full := m.fullH()
	maxInside := m.maxInsideH()
	r := m.ContentRect(false)
	vh := r.Height - 2*m.frame()
	if vh <= 0 {
		return min(full, maxInside)
	}
	return max(0, min(full, vh, maxInside))
}

// travel is how far the lines can scroll.
func (m *menu) travel() float32 { return max(0, m.fullH()-m.viewH()) }

// scrollTo moves the view, kept within its ends.
func (m *menu) scrollTo(y float32) {
	y = max(0, min(m.travel(), y))
	if y != m.scrollY {
		m.scrollY = y
		m.MarkForRedraw()
		if m.sub != nil {
			// The submenu hangs from its line, so it follows the line as
			// drawn.
			if w := m.ui.windowOf(m); w != nil {
				w.Content().MarkForLayoutAndRedraw()
			}
		}
	}
}

// offsetTop is how far the top of a line stands below the top of the view
// while unrolled.
func (m *menu) offsetTop(i int) float32 {
	top := float32(0)
	for j := range i {
		top += m.lineHeight(m.items[j])
	}
	return top
}

// reveal scrolls a line into view.
func (m *menu) reveal(i int) {
	if i < 0 || i >= len(m.items) {
		return
	}
	top := m.offsetTop(i)
	bottom := top + m.lineHeight(m.items[i])
	view := m.viewH()
	switch {
	case top < m.scrollY:
		m.scrollTo(top)
	case bottom > m.scrollY+view:
		m.scrollTo(bottom - view)
	}
}

// viewRect is where the lines show, inside the frame.
func (m *menu) viewRect() geom.Rect {
	r := m.ContentRect(false)
	return geom.NewRect(r.X+m.frameSide(), r.Y+m.frame(), r.Width-2*m.frameSide(), m.viewH())
}

// stripRect is the handle's strip at the view's right edge, kept while the
// lines scroll.
func (m *menu) stripRect() geom.Rect {
	v := m.viewRect()
	w := float32(m.ui.Interface.SpaceWide())
	return geom.NewRect(v.Right()-w, v.Y, w, v.Height)
}

// thumbRect is the handle, sized by how much shows and placed by where the
// view is.
func (m *menu) thumbRect() geom.Rect {
	v := m.viewRect()
	full := m.fullH()
	if full <= 0 || v.Height >= full {
		return geom.Rect{}
	}
	tight := float32(m.ui.Interface.SpaceTight())
	w := max(1, float32(m.ui.Interface.SpaceWide())-2*tight)
	h := max(float32(m.ui.Interface.Px(24)), v.Height*v.Height/full)
	h = min(h, v.Height)
	travel := m.travel()
	y := v.Y
	if travel > 0 {
		y += (v.Height - h) * m.scrollY / travel
	}
	return geom.NewRect(v.Right()-tight-w, y, w, h)
}

// grabRect is the handle with room around it, so it takes a press on its
// near misses too.
func (m *menu) grabRect() geom.Rect {
	return m.thumbRect().Inset(geom.NewUniformInsets(-float32(m.ui.Interface.SpaceSnug())))
}

// pointerAt answers the pointer at a point: dragging the handle moves the
// view, resting on it lights it, and anywhere else lights the line there.
func (m *menu) pointerAt(where geom.Point, dragging bool) {
	if m.dragging {
		thumbH := m.thumbRect().Height
		span := m.viewH() - thumbH
		if span > 0 {
			m.scrollTo(m.dragStartScroll + (where.Y-m.dragStartY)*m.travel()/span)
		}
		return
	}
	if m.travel() > 0 && (where.In(m.stripRect()) || where.In(m.grabRect())) {
		over := where.In(m.grabRect())
		if over != m.handleHover {
			m.handleHover = over
			m.MarkForRedraw()
		}
		if !dragging {
			m.hover(-1)
		}
		return
	}
	if m.handleHover {
		m.handleHover = false
		m.MarkForRedraw()
	}
	m.hover(m.lineAt(where))
}

// initialScroll opens on the checked line, as a select's list opens on its
// current value.
func (m *menu) initialScroll(view float32) {
	for i, it := range m.items {
		if it.Checked {
			top := m.offsetTop(i)
			bottom := top + m.lineHeight(it)
			switch {
			case top < m.scrollY:
				m.scrollY = top
			case bottom > m.scrollY+view:
				m.scrollY = bottom - view
			}
			m.scrollY = max(0, min(m.travelFor(view), m.scrollY))
			return
		}
	}
}

// travelFor is the travel for a view height not yet laid out.
func (m *menu) travelFor(view float32) float32 { return max(0, m.fullH()-view) }

// sizes: 200 design pixels wide, or wider for a long line, and as tall as its
// lines up to the maximum of 15 of them. A system look has a least width of
// its own.
func (m *menu) sizes(geom.Size) (minSize, prefSize, maxSize geom.Size) {
	if l, ok := m.shape(); ok {
		size := m.lookSize(l)
		return size, size, size
	}
	i := m.ui.Interface
	w := float32(i.Px(200)) - 2*m.frame()
	h, marks, endMarks := float32(0), m.marksRoom(), m.endMarkWidth()
	for _, it := range m.items {
		h += m.lineHeight(it)
		if it.Separator {
			continue
		}
		need := marks + m.wordsWidth(it) + float32(i.Px(72))
		if k := m.shortcut(it); k != nil {
			kw, _ := k.Size()
			need += kw
		} else if len(it.Items) > 0 {
			need += float32(i.IconSizeSmall())
		} else if it.endMark != "" {
			need += endMarks
		}
		w = max(w, float32(i.Px(180)), need)
	}
	h = min(h, m.maxInsideH())
	size := geom.NewSize(w+2*m.frame(), h+2*m.frame())
	return size, size, size
}

// lineBox is where a line is drawn, scrolled with the view. A line out of
// view stands outside it, above or below, where it would be.
func (m *menu) lineBox(i int) geom.Rect {
	r := m.ContentRect(false)
	y := r.Y + m.frame() - m.scrollY
	for j := range i {
		y += m.lineHeight(m.items[j])
	}
	return geom.NewRect(r.X+m.frameSide(), y, r.Width-2*m.frameSide(), m.lineHeight(m.items[i]))
}

// lineAt is the line that can be chosen under a point, or -1: the scrolled
// line drawn there, on its visible part. A line cut by the frame's edge
// answers on the part that shows. The handle's strip is never a line.
func (m *menu) lineAt(where geom.Point) int {
	if m.travel() > 0 && where.In(m.stripRect()) {
		return -1
	}
	if !where.In(m.viewRect()) {
		return -1
	}
	for i, it := range m.items {
		if !it.Separator && !it.Disabled && where.In(m.lineBox(i)) {
			return i
		}
	}
	return -1
}

// drawWords draws the words of line i from x in the middle of box, cut short to
// room, and notes whether they were.
func (m *menu) drawWords(gc *unison.Canvas, i int, box geom.Rect, x, room float32, ink palette.Color) {
	l := m.wordsIn(m.items[i], max(1, room), ink)
	words, _, _ := AccessText(m.items[i].Text)
	m.cut[i] = l.Text() != words
	_, h := l.Size()
	l.Draw(gc, x, box.Y+(box.Height-h)/2)
}

// disclosed is what is shown beside line i while it is lit: its words where
// they are cut short (PTR-12), and its explanation. The words wait while a
// submenu is open, which they would lie over.
func (m *menu) disclosed(i int) string {
	whole := ""
	if m.cut[i] && m.sub == nil {
		whole, _, _ = AccessText(m.items[i].Text)
	}
	return joinLines(whole, m.items[i].Explanation)
}

// light lights a line, and shows what it discloses beside it.
func (m *menu) light(i int) {
	if i == m.lit {
		return
	}
	m.lit = i
	m.MarkForRedraw()
	m.disclose()
}

// disclose shows what the lit line discloses, after a moment.
func (m *menu) disclose() {
	i := m.lit
	if i < 0 {
		m.tip.clear()
		return
	}
	// A key may light a line as the menu opens, before it is drawn.
	m.tip.tooltipLater(i, func() string { return m.disclosed(i) }, func() geom.Rect { return m.lineBox(i) })
}

// submenuChanged takes the words of a lit line cut short away as its submenu
// opens, and shows them again once it has closed.
func (m *menu) submenuChanged() {
	if m.cut[m.lit] {
		m.tip.clear()
		m.disclose()
	}
}

// ringLit says whether a key lit the line that is lit, which Windows' look
// shows with the focus ring.
func (m *menu) ringLit(on bool) {
	if on != m.keyed {
		m.keyed = on
		m.MarkForRedraw()
	}
}

// hover lights the line under the pointer, and after a moment's rest opens
// its submenu, or closes the submenu of another line: the pause lets the
// pointer cross a neighbouring line on its way into a submenu.
func (m *menu) hover(i int) {
	if i < 0 && m.sub != nil {
		return
	}
	m.ringLit(false)
	m.light(i)
	m.hoverGen++
	gen := m.hoverGen
	unison.InvokeTaskAfter(func() {
		if gen != m.hoverGen || m.hide == nil || m.lit != i || i < 0 {
			return
		}
		switch {
		case len(m.items[i].Items) > 0 && (m.sub == nil || m.subLine != i):
			m.openSub(i, false)
		case len(m.items[i].Items) == 0 && m.sub != nil:
			m.sub.close()
		}
	}, 200*time.Millisecond)
}

// openSub opens a line's submenu beside the line, taking the keyboard, with
// its first line lit when first is set, as Right and Return open it.
func (m *menu) openSub(i int, first bool) {
	if m.sub != nil {
		if m.subLine == i {
			if first {
				m.sub.ringLit(true)
				m.sub.light(m.sub.step(-1, 1))
				m.sub.reveal(m.sub.lit)
			}
			return
		}
		m.sub.close()
	}
	w := m.ui.windowOf(m)
	if w == nil {
		return
	}
	it := m.items[i]
	subTitle, _, _ := AccessText(it.Text)
	sub := newMenu(m.ui, subTitle, it.Items)
	sub.parent, sub.previous = m, m.AsPanel()
	m.sub, m.subLine = sub, i
	m.light(i)
	m.submenuChanged()
	line := func() geom.Rect { return partIn(m, m.lineBox(i)) }
	outer := func() geom.Rect { return anchorIn(m) }
	sub.hide = w.Show(&Popup{Panel: sub, Anchor: m, OnEscape: sub.close, OnPressOutside: sub.close,
		Place: func(bounds geom.Rect, size geom.Size) geom.Rect {
			// Beside the menu, its first line level with the line it came from
			// while that fits, or on the other side where there is no room.
			// At most the maximum height, and never taller or wider than the
			// window.
			a, o := line(), outer()
			size.Width = min(size.Width, bounds.Width)
			over := m.ui.lookPx(func(l tokens.LookMetrics) int { return l.SubmenuOverlap })
			x, y := o.Right()-over, a.Y-sub.frame()
			if x+size.Width > bounds.Right() {
				x = max(bounds.X, o.X+over-size.Width)
			}
			h := min(size.Height, bounds.Height)
			view := max(0, h-2*sub.frame())
			if sub.needInitialScroll {
				sub.initialScroll(view)
				sub.needInitialScroll = false
			}
			sub.scrollY = max(0, min(sub.travelFor(view), sub.scrollY))
			if y+h > bounds.Bottom() {
				y = max(bounds.Y, bounds.Bottom()-h)
			}
			if y < bounds.Y {
				y = bounds.Y
			}
			return geom.NewRect(x, y, size.Width, h)
		}})
	if first {
		sub.ringLit(true)
		sub.light(sub.step(-1, 1))
		sub.reveal(sub.lit)
	}
	unison.InvokeTask(func() {
		if sub.hide != nil {
			sub.RequestFocus()
		}
	})
	m.MarkForRedraw()
}

// ShownMenu is a menu open in a window, as ShownMenus gives it.
type ShownMenu struct {
	// Title names the menu.
	Title string
	// Items are its lines as shown.
	Items []MenuItem
	// Context says it is a context menu.
	Context bool
}

// ShownMenus are the Kvit menus open in the window now, the topmost last.
func (w *Window) ShownMenus() []ShownMenu {
	var out []ShownMenu
	for _, p := range w.popups {
		if m, ok := p.Panel.(*menu); ok {
			out = append(out, ShownMenu{Title: m.title, Items: m.items, Context: m.root().context})
		}
	}
	return out
}

// menuFrom reports whether a Kvit menu hanging from owner is open now.
func (w *Window) menuFrom(owner unison.Paneler) bool {
	return slices.ContainsFunc(w.popups, func(p *Popup) bool {
		_, isMenu := p.Panel.(*menu)
		return isMenu && p.Anchor == owner
	})
}

// menuOpenFrom reports whether a Kvit menu hanging from owner is open now in
// owner's window, as a select or a menu button tells a screen reader.
func (u *UI) menuOpenFrom(owner unison.Paneler) bool {
	w := u.windowOf(owner)
	return w != nil && w.menuFrom(owner)
}

// closeMenuFrom closes the Kvit menus hanging from owner, as a screen
// reader's Collapse on a select or a menu button asks.
func (u *UI) closeMenuFrom(owner unison.Paneler) {
	w := u.windowOf(owner)
	if w == nil {
		return
	}
	var open []*menu
	for _, p := range w.popups {
		if m, ok := p.Panel.(*menu); ok && p.Anchor == owner {
			open = append(open, m)
		}
	}
	for _, m := range open {
		m.close()
	}
}

// root is the menu a chain of submenus opened from.
func (m *menu) root() *menu {
	for m.parent != nil {
		m = m.parent
	}
	return m
}

// holdsFocus reports whether the menu or a submenu of it holds the focus.
func (m *menu) holdsFocus() bool {
	for q := m; q != nil; q = q.sub {
		if q.Focused() {
			return true
		}
	}
	return false
}

func (m *menu) open(owner unison.Paneler, part geom.Rect) {
	w := m.ui.windowOf(owner)
	if w == nil {
		return
	}
	if m.previous == nil {
		m.previous = w.CurrentFocus()
	}
	below := func() geom.Rect { return partIn(owner, part) }
	// A press on the part the menu hangs from, such as a select's chevron,
	// closes it and does not open it again.
	m.hide = w.Show(&Popup{Panel: m, Anchor: owner, OnEscape: m.close, OnPressOutside: m.close, OpenedFrom: below,
		Place: func(bounds geom.Rect, size geom.Size) geom.Rect {
			// Below its anchor while the whole menu fits there, otherwise on
			// the side with more room, at the height that side allows up to
			// the maximum. It is never wider than the window: its words are cut
			// there, and not the shortcuts and marks at the far end.
			a := below()
			size.Width = min(size.Width, bounds.Width)
			x := a.X
			if x+size.Width > bounds.Right() {
				x = max(bounds.X, bounds.Right()-size.Width)
			}
			if !m.context && !a.Empty() && m.onSide == nil {
				// A control's menu stands off it in a system look.
				off := m.ui.lookPx(func(l tokens.LookMetrics) int { return l.MenuOffset })
				a = a.Inset(geom.NewVerticalInsets(-off))
			}
			roomBelow := max(0, bounds.Bottom()-a.Bottom())
			roomAbove := max(0, a.Y-bounds.Y)
			var y, h float32
			switch {
			case size.Height <= roomBelow:
				y, h = a.Bottom(), size.Height
			case roomAbove > roomBelow:
				h = min(size.Height, roomAbove)
				y = a.Y - h
			default:
				h = min(size.Height, roomBelow)
				y = a.Bottom()
			}
			if h <= 0 {
				h = min(size.Height, bounds.Height)
				y = bounds.Y
			}
			view := max(0, h-2*m.frame())
			if m.needInitialScroll {
				m.initialScroll(view)
				m.needInitialScroll = false
			}
			m.scrollY = max(0, min(m.travelFor(view), m.scrollY))
			return geom.NewRect(x, y, size.Width, h)
		}})
	unison.InvokeTask(func() {
		if m.hide != nil {
			m.RequestFocus()
		}
	})
}

// close takes the menu and any submenu of it away, and gives the focus back
// to where it was: a submenu's goes back to the menu it opened from.
func (m *menu) close() {
	if m.hide == nil {
		return
	}
	focused := m.holdsFocus()
	if m.sub != nil {
		m.sub.close()
	}
	m.tip.clear()
	m.hide()
	m.hide = nil
	if p := m.parent; p != nil && p.sub == m {
		p.sub = nil
		p.submenuChanged()
		p.MarkForRedraw()
	}
	if focused && m.previous != nil && m.previous.Window() != nil {
		m.previous.RequestFocus()
	}
	if m.onClose != nil {
		m.onClose()
	}
}

// choose closes the menu and runs the line, in that order, so a line that
// opens something else opens it over a closed menu.
func (m *menu) choose(i int) {
	it := m.items[i]
	if it.Separator || it.Disabled {
		return
	}
	if len(it.Items) > 0 {
		m.openSub(i, true)
		return
	}
	// A line in a submenu closes the whole chain.
	m.root().close()
	if it.OnSelect != nil {
		it.OnSelect()
	}
}

// step moves the light to the next line that can be chosen, wrapping.
func (m *menu) step(from, by int) int {
	n := len(m.items)
	for range n {
		from = (from + by + n) % n
		if it := m.items[from]; !it.Separator && !it.Disabled {
			return from
		}
	}
	return -1
}

func (m *menu) keyDown(key unison.KeyCode, _ mod.Modifiers, _ bool) bool {
	switch key {
	case unison.KeyDown, unison.KeyUp, unison.KeyHome, unison.KeyEnd:
		m.ringLit(true)
	}
	switch key {
	case unison.KeyDown:
		m.light(m.step(max(-1, m.lit), 1))
		m.reveal(m.lit)
	case unison.KeyUp:
		start := m.lit
		if start < 0 {
			start = len(m.items)
		}
		m.light(m.step(start, -1))
		m.reveal(m.lit)
	case unison.KeyHome:
		m.light(m.step(-1, 1))
		m.reveal(m.lit)
	case unison.KeyEnd:
		m.light(m.step(len(m.items), -1))
		m.reveal(m.lit)
	case unison.KeyReturn, unison.KeyNumPadEnter, unison.KeySpace:
		if m.lit >= 0 {
			m.choose(m.lit)
		}
	case unison.KeyRight:
		if m.lit < 0 || len(m.items[m.lit].Items) == 0 {
			if r := m.root(); r.onSide != nil {
				r.onSide(1)
				return true
			}
			return false
		}
		m.openSub(m.lit, true)
	case unison.KeyLeft:
		if m.parent == nil {
			if m.onSide != nil {
				m.onSide(-1)
				return true
			}
			return false
		}
		m.close()
	case unison.KeyTab:
		m.root().close()
	default:
		return m.accessKey(key)
	}
	return true
}

// accessKey chooses the line whose access key was typed, or with several
// lines sharing it, lights the next of them.
func (m *menu) accessKey(key unison.KeyCode) bool {
	var typed rune
	switch {
	case key >= unison.KeyA && key <= unison.KeyZ:
		typed = rune('a' + int(key-unison.KeyA))
	case key >= unison.Key0 && key <= unison.Key9:
		typed = rune('0' + int(key-unison.Key0))
	default:
		return false
	}
	var hits []int
	for i, it := range m.items {
		if _, k, _ := AccessText(it.Text); k == typed && !it.Disabled && !it.Separator {
			hits = append(hits, i)
		}
	}
	switch len(hits) {
	case 0:
		return false
	case 1:
		m.light(hits[0])
		m.reveal(hits[0])
		if len(m.items[hits[0]].Items) > 0 {
			m.openSub(hits[0], true)
		} else {
			m.choose(hits[0])
		}
		return true
	}

	next := hits[0]
	for _, h := range hits {
		if h > m.lit {
			next = h
			break
		}
	}
	m.light(next)
	m.reveal(next)
	return true
}

func (m *menu) draw(gc *unison.Canvas, _ geom.Rect) {
	if l, ok := m.shape(); ok {
		m.drawLook(gc, l)
		return
	}
	ui, t, i := m.ui, m.ui.Theme.Tokens(), m.ui.Interface
	p := painterFor(gc, ui)
	r := m.ContentRect(false)
	radius := float32(i.RadiusControl())
	p.round(r, radius, t.PopupBackground)
	p.outline(r, radius, float32(i.Hairline()), t.BorderStrong)
	snug, marks, endMarks := float32(i.SpaceSnug()), m.marksRoom(), m.endMarkWidth()
	// The lines scroll inside the frame: only the view shows.
	v := m.viewRect()
	gc.Save()
	gc.ClipRect(v, pathop.Intersect, false)
	for j, it := range m.items {
		box := m.lineBox(j)
		if box.Bottom() <= v.Y || box.Y >= v.Bottom() {
			continue
		}
		if it.Separator {
			p.fill(geom.NewRect(box.X+snug, box.Y, max(0, box.Width-2*snug), box.Height), t.Border)
			continue
		}
		if j == m.lit {
			p.fill(box, t.HoverTint)
		}
		s := float32(i.IconSizeSmall())
		column := geom.NewRect(box.X+float32(menuSymbolAt.Of(ui)), box.Y+(box.Height-s)/2, s, s)
		if mark, bullet := m.stateMark(it); bullet {
			m.drawBullet(p, column, t.Accent)
		} else if g, ok := icons.Glyph(mark); ok {
			drawGlyph(gc, ui, g, s, t.Accent, column)
		}
		column.X += marks
		switch {
		case hasPicture(it.Picture):
			drawPicture(gc, ui, m.AsPanel(), it.Picture, column, nil, it.Disabled)
		case marks == 0 && (it.Checked || it.Mixed):
			// The state has the one column whatever symbol the line has, since
			// it is what the reader is scanning for.
		default:
			ink := t.TextMuted
			if it.Danger {
				ink = t.Danger
			}
			if g, ok := icons.Glyph(it.Symbol); ok {
				drawGlyph(gc, ui, g, s, ink, column)
			}
		}
		right := box.Right() - float32(i.Space())
		if k := m.shortcut(it); k != nil {
			kw, kh := k.Size()
			k.Draw(gc, right-kw, box.Y+(box.Height-kh)/2)
			right -= kw + float32(i.SpaceLoose())
		} else if len(it.Items) > 0 {
			s := float32(i.IconSizeSmall())
			if g, ok := icons.Glyph("chevron-right"); ok {
				drawGlyph(gc, ui, g, s, t.TextMuted, geom.NewRect(right-s, box.Y+(box.Height-s)/2, s, s))
			}
			right -= s + float32(i.SpaceLoose())
		} else if it.endMark != "" {
			if m.travel() > 0 {
				right -= float32(i.SpaceWide()) // clear of the handle
			}
			m.drawEndMark(p, j, box, right, endMarks, false)
			right -= endMarks + float32(i.SpaceLoose())
		}
		x := box.X + marks + float32(menuWordsAt.Of(ui))
		m.drawWords(gc, j, box, x, right-x, m.wordsInk(it))
	}
	gc.Restore()
	m.drawHandle(p)
}

// drawHandle draws the handle, only while the lines do not fit, in the
// scroll bar's colours.
func (m *menu) drawHandle(p painter) {
	t := m.ui.Theme.Tokens()
	if m.travel() > 0 {
		thumb := m.thumbRect()
		if !thumb.Empty() {
			ink := t.Border
			if m.dragging || m.handleHover {
				ink = t.BorderStrong
			}
			p.round(thumb, min(thumb.Width, thumb.Height)/2, ink)
		}
	}
}

// ProvideAccessibility describes the menu and its lines, the focus on the lit
// one.
func (m *menu) ProvideAccessibility(b *unison.AccessibilityBuilder) {
	n := b.Node()
	n.Role = role.Menu
	n.Name = m.title
	for i, it := range m.items {
		if it.Separator {
			continue
		}
		box := m.lineBox(i)
		id := b.AddVirtualChild(i, func(v *accessibility.Node) {
			v.Role = role.MenuItem
			v.Name, _, _ = AccessText(it.Text)
			v.Description = joinWords(it.endMarkWords, it.Explanation, m.ui.shortcutWords(it))
			v.Bounds = box
			v.Disabled = it.Disabled
			v.Focusable = !it.Disabled
			switch {
			case it.Checked:
				v.HasCheck, v.Checked = true, check.On
			case it.Mixed:
				v.HasCheck, v.Checked = true, check.Mixed
			case it.Radio:
				v.HasCheck, v.Checked = true, check.Off
			}
			if !it.Disabled {
				v.Actions = v.Actions.With(accessibility.Press, accessibility.Focus)
			}
			if len(it.Items) > 0 {
				v.Expandable, v.Expanded = true, m.sub != nil && m.subLine == i
				if !it.Disabled {
					v.Actions = v.Actions.With(accessibility.Expand, accessibility.Collapse)
				}
			}
		})
		if i == m.lit {
			b.FocusChild(id)
		}
	}
}

// shortcutWords is a line's shortcut as the form writes it, or "".
func (u *UI) shortcutWords(it MenuItem) string {
	if !it.Shortcut.IsZero() {
		return u.ShortcutText(it.Shortcut)
	}
	if it.Key.KeyCode == 0 {
		return ""
	}
	return it.Key.String()
}

// PerformAccessibilityAction chooses a line, or lights it, for a screen
// reader.
func (m *menu) PerformAccessibilityAction(req accessibility.ActionRequest) bool {
	i, ok := req.Key.(int)
	if !ok || i < 0 || i >= len(m.items) || m.items[i].Separator || m.items[i].Disabled {
		return false
	}
	switch req.Action {
	case accessibility.Press, accessibility.Expand:
		m.choose(i)
	case accessibility.Collapse:
		if m.sub != nil && m.subLine == i {
			m.sub.close()
		}
	case accessibility.Focus:
		// Focusing a line out of view from a screen reader scrolls it into
		// view.
		m.light(i)
		m.reveal(i)
	default:
		return false
	}
	return true
}
