package kvitui

import (
	"slices"
	"weak"

	"github.com/kvit-s/kvit-ui/kvitui/icons"
	"github.com/kvit-s/kvit-ui/kvitui/palette"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/accessibility"
	"github.com/richardwilkes/unison/enums/align"
	"github.com/richardwilkes/unison/enums/mod"
	"github.com/richardwilkes/unison/enums/paintstyle"
	"github.com/richardwilkes/unison/enums/role"
)

// RowForm is one of a list row's four heights. Choose it to fit the
// contents of a single row.
type RowForm int

const (
	// RowSlim is one line: a name, what it is, one phrase and one figure.
	RowSlim RowForm = iota
	// RowFull is a name over a description, with chips and figures beside.
	RowFull
	// RowSub is a line expanded under a row, indented under its parent.
	RowSub
	// RowCompact is a disclosure or a group heading.
	RowCompact
)

// ListRow is a row in a list: the ground, the rule under it, and what a row
// that can be pressed says about itself. What sits on it is the caller's;
// SlimRow is the arrangement nearly every list wants.
//
// Hover and keyboard focus are separate marks, because the row under the
// pointer and the row the keyboard is on are different rows. A row that does
// something when pressed says so before it is pressed, with a chevron at its
// trailing edge, and a row that does nothing says nothing: a list of records
// and a pane of field names beside their values are both built from this, and
// when every row tints under the pointer the tint stops meaning anything.
//
// When the row with the keyboard is taken out of the window, the window gives
// the keyboard to the row after it, or else to the one before; to the same
// control in that row, where it was on one. Give each row a RefKey of its own
// where the application builds the list anew instead of removing one row, so
// that the neighbour is found again. A row that comes back with its RefKey in
// another group of the same scrolled list keeps the keyboard. In a list left
// empty nothing takes the keyboard, so the application gives it to something,
// as it does wherever a neighbour is the wrong place: the window leaves alone
// a keyboard that was moved together with the change.
type ListRow struct {
	control
	// Form is the row's height.
	Form RowForm
	// Selected marks a chosen row.
	Selected bool
	// Current marks the row a list's own cursor is on, for a list that moves
	// a cursor with the arrow keys rather than the focus.
	Current bool
	// Rule draws a hairline under the row; true unless turned off. A sub
	// line and a compact row never draw one, and nor does any row in a
	// system look: neither system draws a line between a list's rows.
	Rule bool
	// Label is what a screen reader says for the row. A row made of several
	// separate texts reads as a jumble without it.
	Label string
	// Interactive makes the row something to press: it takes the focus, tints
	// under the pointer, draws the chevron, and answers the pointer, Return,
	// Enter, Space and a screen reader's press, all with OnActivate.
	Interactive bool
	// NoOpensMark leaves the chevron off an interactive row that ends in a
	// control of its own for the same purpose.
	NoOpensMark bool
	// OpensLabel says in words what pressing the row opens: the tooltip over
	// the chevron, and the row's accessible description.
	OpensLabel string
	// OnActivate runs when an interactive row is pressed.
	OnActivate func()

	// Height, when set, is the row's height in place of the Form's. It is
	// read on every layout, so a measure that reads the row's state, such as
	// one taller with a second line, is followed.
	Height Measure
	// FitContent makes the row as tall as its tallest shown child at the
	// width offered less the margins' width, plus the margins' height.
	// Height wins over it.
	FitContent bool
	// FitRoom, with FitContent, is added to the content's height, in all,
	// beside the margins' height. It is room inside the content's box rather
	// than a margin: the children stay centred in the taller box, and a
	// release in it activates the row as one on the content does. Nil adds
	// nothing.
	FitRoom Measure
	// FitAtLeastForm, with FitContent, keeps the row at least as tall as its
	// Form's height.
	FitAtLeastForm bool
	// Margins, when set, replace the row's own margins on all four sides;
	// the chevron's room is still added on the right while the row opens
	// something. With it set, a release counts anywhere in the row's box,
	// margins included.
	Margins unison.Border
	// opensInside ends the chevron where Margins end the content of a row that
	// opens nothing, in place of the row's edge.
	opensInside bool
	// page makes the page a row of the settings opens, and setting is the row's
	// words (NewSettingPageLink).
	page    func() SettingsPane
	setting *SettingRow
	// Place, when set, places the row's children itself, given the box
	// inside the margins, in place of the row's own line. The row then asks
	// for the width it is offered.
	Place func(content geom.Rect)
	// Arrange, when set, lays the row's children out in place of the row's
	// own line, on the row's panel, whose border is the row's margins. The
	// row asks for the least and preferred widths Arrange reports, and with
	// FitContent takes Arrange's preferred height as its own, margins
	// included, before FitRoom and FitAtLeastForm. Place and the slots win
	// over it.
	Arrange unison.Layout
	// Leading, Title, Subtitle and Trailing are slots for a row that needs
	// no arithmetic of its own. When any is set the row holds those panels
	// and nothing else: Leading at its own size at the left, Title taking
	// the width left with Subtitle under it, and Trailing at its own width
	// at the right, a space apart, each centred on the row's height. A
	// hidden slot takes no room and no gap.
	Leading, Title, Subtitle, Trailing unison.Paneler

	// Bar draws an accent bar this wide down the row's left edge while it is
	// Selected; nil draws none. A system look marks a selected row its own
	// way, and draws no bar.
	Bar Measure
	// Radius rounds the hover, selection and cursor tints and the ring; nil
	// leaves them square. A system look has corners of its own.
	Radius Measure
	// RingAtEdge draws the ring just inside the row's edge, where it is
	// otherwise a ring's width further in.
	RingAtEdge bool
	// RingHalfIn draws the ring half a ring's width inside the row's edge.
	// RingAtEdge wins over it.
	RingHalfIn bool
	// RingOnAnyFocus shows the ring however the focus arrived, where it
	// otherwise shows only for focus that came from the keyboard.
	RingOnAnyFocus bool
	// RingKeptOnPress keeps the keyboard focus, and its ring, on a row that
	// holds it when the row is pressed, where a press otherwise ends it. A
	// press on a row that does not hold the focus still gives it the focus
	// without a ring.
	RingKeptOnPress bool
	// FocusRequestEndsOnBlur makes the row forget, when it loses the focus,
	// a Focus() call made while it already held the focus, as KeyFocus.Lost
	// does. Such a call changes nothing when it is made; without this, the
	// row counts its next gain of the focus as one from the keyboard, with
	// the ring, however that gain comes, such as a popover closing or code
	// asking for the focus. A Focus() call that gives the row the focus at
	// once is not affected, nor one made while the row could not take the
	// focus, which still waits for the row's next gain.
	FocusRequestEndsOnBlur bool
	// NoHoverTint leaves the row untinted under the pointer.
	NoHoverTint bool
	// NoHoverTintDisabled leaves a disabled row untinted under the pointer,
	// where it is otherwise tinted as an enabled one is.
	NoHoverTintDisabled bool

	// HoverWhole keeps the row hovered while the pointer is on anything
	// inside it, for Hovered and OnHover. unison tells only the innermost
	// panel that the pointer arrived, so a row full of labels is otherwise
	// not hovered over its own words. The row's tint is kept over its words
	// either way. With this set it is kept over a button in the row too,
	// unless HoverYields says otherwise.
	HoverWhole bool
	// HoverYields, with HoverWhole, leaves the row unhovered, and untinted,
	// while the pointer is on a part with a hover of its own: the innermost panel under
	// the pointer, or a panel between it and the row, that has a
	// MouseEnterCallback or a MouseExitCallback, as a button, a link and a
	// mark with a tooltip have. The row itself is not counted. Plain words
	// and symbols, however deep inside the row, keep the row hovered.
	HoverYields bool
	// OnHover runs after the hover changed, once the event that changed it
	// is over, and not at all when it changed back within that event.
	OnHover func(over bool)
	// PressOn is when a press activates the row: on the button's release
	// inside the row (the default), or as the button goes down.
	PressOn RowPress
	// AnyButton lets every button do what the left one does.
	AnyButton bool
	// OnDoubleClick runs as the left button goes down for the second time;
	// the release still activates the row.
	OnDoubleClick func()
	// OnPress runs as a button the row accepts goes down on it, after the
	// focus is asked for (unless NoFocusOnPress), with where in the row and
	// which button.
	OnPress func(where geom.Point, button int)
	// NoFocusOnPress leaves the focus where it is when the row is pressed;
	// the row is still reached by Tab, and the press still activates it.
	NoFocusOnPress bool
	// OnDrag runs as the pointer moves with the button held, with where it
	// is in the row's coordinates.
	OnDrag func(where geom.Point)
	// OnRelease runs first when the button is let go; true says the release
	// was used, as the end of a drag is, and the row does not activate.
	OnRelease func() (handled bool)

	// OnKey is offered every key that reaches the row, after OnKeyDown and
	// before the row's own handling: repeats, keys with modifiers, keys on a
	// row that is not Interactive and keys that come up from a control inside
	// the row among them. True says the key was used.
	OnKey func(key unison.KeyCode, mods mod.Modifiers) bool
	// OnKeyDown is offered every key that reaches the row before OnKey and
	// the row's own handling, with whether the key is a repeat. True says the
	// key was used. A row whose keys follow a rule of its own, such as
	// acting on a repeat or with a modifier held, answers its keys here.
	OnKeyDown func(key unison.KeyCode, mods mod.Modifiers, repeat bool) bool
	// NoShiftActivate leaves Return, Enter and Space pressed with Shift to
	// the panels the row sits in, where the row otherwise acts on them: a
	// Region pages up on Shift+Space. OnKeyDown and OnKey are still offered
	// them first.
	NoShiftActivate bool
	// OnFocus runs when the row gains the focus, with whether a press gave
	// it, which is the opposite of what KeyboardFocus then answers; OnBlur
	// when it loses it.
	OnFocus func(byPointer bool)
	OnBlur  func()

	// Description is the row's accessible description, on a row that shows
	// no chevron; one that does keeps OpensLabel.
	Description string
	// Level is the row's one-based depth in a tree, 0 for a row in a flat
	// list; Expandable and Expanded say whether it can open and has.
	Level                int
	Expandable, Expanded bool

	hoverSaid, hoverPending bool
	// over says the row is drawn as the one under the pointer, as pointedAt
	// decides.
	over    bool
	watched *unison.Window // the window whose pointer the row follows for HoverWhole
}

// RowPress is when a press activates a list row.
type RowPress int

const (
	// PressOnRelease activates the row when the button is let go inside it.
	PressOnRelease RowPress = iota
	// PressOnDown activates the row as the button goes down, and the
	// release does nothing.
	PressOnDown
)

// NewListRow returns a slim row holding content, laid out left to right inside
// its margins, a space apart and centred on the row's height. A child that
// should take the width left over says so with its layout data.
func NewListRow(ui *UI, content ...unison.Paneler) *ListRow {
	r := &ListRow{Rule: true}
	r.Self = r
	r.initListRow(ui, content...)
	return r
}

func (r *ListRow) initListRow(ui *UI, content ...unison.Paneler) {
	r.initControl(ui, func() {
		if r.Interactive && r.OnActivate != nil {
			r.OnActivate()
		}
	}, unison.KeyReturn, unison.KeyNumPadEnter, unison.KeySpace)
	// A row is usually a container, and a key pressed on a button inside it
	// is the button's. The row answers keys only while it holds the focus
	// itself, so one Space does not both press the button and open the row.
	keyDown := r.KeyDownCallback
	r.KeyDownCallback = func(key unison.KeyCode, mods mod.Modifiers, repeat bool) bool {
		if r.OnKeyDown != nil && r.OnKeyDown(key, mods, repeat) {
			return true
		}
		if r.OnKey != nil && r.OnKey(key, mods) {
			return true
		}
		if !r.Interactive || !r.Focused() {
			return false
		}
		// The row's own keys are only Return, Enter and Space, so leaving
		// every shifted key leaves just those.
		if r.NoShiftActivate && mods.ShiftDown() {
			return false
		}
		return keyDown(key, mods, repeat)
	}
	// A row nobody presses leaves a press to what it sits in, such as a card
	// that opens something.
	r.MouseDownCallback = r.mouseDown
	r.MouseDragCallback = r.mouseDrag
	r.MouseUpCallback = r.mouseUp
	enter, exit := r.MouseEnterCallback, r.MouseExitCallback
	r.MouseEnterCallback = func(where geom.Point, mods mod.Modifiers) bool {
		if r.HoverWhole {
			// The window's pointer watch says whether the row is hovered.
			r.pointerAt(where)
			return false
		}
		enter(where, mods)
		r.settleHover()
		return false
	}
	r.MouseExitCallback = func() bool {
		if r.HoverWhole {
			if !r.KeyboardFocus() {
				r.hideTip()
			}
			return false
		}
		exit()
		r.settleHover()
		return false
	}
	gained, lost := r.GainedFocusCallback, r.LostFocusCallback
	r.GainedFocusCallback = func() {
		gained()
		if r.OnFocus != nil {
			r.OnFocus(!r.keyboardFocus)
		}
	}
	r.LostFocusCallback = func() {
		lost()
		if r.FocusRequestEndsOnBlur {
			r.askedFocus = false
		}
		if r.OnBlur != nil {
			r.OnBlur()
		}
	}
	// The row draws its own ring, inside its edges, over what it holds.
	r.noRing = true
	for _, c := range content {
		if c.AsPanel().LayoutData() == nil {
			c.AsPanel().SetLayoutData(&unison.FlexLayoutData{VAlign: align.Middle})
		}
		r.AddChild(c)
	}
	r.SetBorder(listRowMargins{r})
	flex := &spaced{FlexLayout: unison.FlexLayout{VAlign: align.Middle}, ui: ui, gap: SizeSpace, horizontal: true}
	r.SetLayout(syncing{Layout: listRowLayout{r, flex}, sync: func() {
		r.SetFocusable(r.Interactive)
		if slots := r.slots(); len(slots) > 0 {
			holdOnly(r.AsPanel(), slots)
		}
		flex.Columns = max(1, len(r.Children()))
		r.watchPointer()
	}})
	r.DrawCallback = r.drawGround
	r.DrawOverCallback = r.drawMarks
	r.tip = func() string {
		if r.opens() {
			return r.OpensLabel
		}
		return ""
	}
	r.tipArea = r.opensStrip
}

func (r *ListRow) opens() bool { return r.Interactive && !r.NoOpensMark }

func (r *ListRow) takesPress() bool { return r.Interactive }

// mouseDown presses the row: the left button, or any with AnyButton. It
// gives the row the focus, unless NoFocusOnPress, and activates it at once
// where PressOn says so.
func (r *ListRow) mouseDown(where geom.Point, button, clicks int, _ mod.Modifiers) bool {
	if !r.Interactive || !r.Enabled() || (button != unison.ButtonLeft && !r.AnyButton) {
		return false
	}
	r.pressed = r.PressOn == PressOnRelease
	r.hideTip()
	if !r.NoFocusOnPress {
		// The focus arrives after this returns; the marker says where it came
		// from until then. A click also ends any keyboard focus shown, unless
		// the row keeps it.
		r.pointerFocus = true
		if !r.RingKeptOnPress {
			r.keyboardFocus = false
		}
		r.ui.FocusPressed(r.AsPanel())
	}
	r.MarkForRedraw()
	if r.OnPress != nil {
		r.OnPress(where, button)
	}
	if clicks == 2 && button == unison.ButtonLeft && r.OnDoubleClick != nil {
		r.OnDoubleClick()
	}
	if r.PressOn == PressOnDown {
		r.fire()
	}
	return true
}

// releaseBox is the part of the row a release has to be in to activate it.
func (r *ListRow) releaseBox() geom.Rect { return r.ContentRect(r.Margins != nil) }

func (r *ListRow) mouseDrag(where geom.Point, _ int, _ mod.Modifiers) bool {
	if r.PressOn == PressOnRelease {
		if inside := where.In(r.releaseBox()); inside != r.pressed {
			r.pressed = inside
			r.MarkForRedraw()
		}
	}
	if r.OnDrag != nil {
		r.OnDrag(where)
	}
	return true
}

func (r *ListRow) mouseUp(where geom.Point, _ int, _ mod.Modifiers) bool {
	if !r.Interactive {
		return false
	}
	was := r.pressed
	r.pressed = false
	r.pointerFocus = false
	r.MarkForRedraw()
	if r.OnRelease != nil && r.OnRelease() {
		return true
	}
	if was && r.PressOn == PressOnRelease && r.Enabled() && where.In(r.releaseBox()) {
		r.fire()
	}
	return true
}

// watchPointer follows the pointer over the row's whole window while the row
// can be pressed or HoverWhole is set, since unison tells only the innermost
// panel under the pointer that it has arrived.
func (r *ListRow) watchPointer() { r.watchPointerIn(r.Window()) }

// watchPointerIn registers the row with w's pointer watch, once per window.
// It takes the window rather than reading the row's own, so a test can
// register a row that is in no window.
func (r *ListRow) watchPointerIn(w *unison.Window) {
	if !r.HoverWhole && !r.Interactive || w == nil || w == r.watched {
		return
	}
	r.watched = w
	// The window keeps the listener, which must not keep the row.
	row := weak.Make(r)
	r.ui.OnPointer(w, r.AsPanel(), func(where geom.Point, inside bool) {
		r := row.Value()
		if r == nil {
			return
		}
		if over := r.ui.pointedAt(r.AsPanel(), where, inside); over != r.over {
			r.over = over
			r.MarkForRedraw()
		}
		if !r.HoverWhole {
			return
		}
		over := PointerOn(r.AsPanel(), where, inside)
		if over && r.HoverYields {
			over = !onOwnHover(r.AsPanel(), where)
		}
		if over != r.hovered {
			r.hovered = over
			r.MarkForRedraw()
			r.settleHover()
		}
	})
}

// onOwnHover reports whether the innermost panel under a root point, or a
// panel between it and p, has pointer callbacks of its own. p itself is not
// counted.
func onOwnHover(p *unison.Panel, where geom.Point) bool {
	content := p.Window().Content()
	for q := content.PanelAt(content.PointFromRoot(where)); q != nil && q != p; q = q.Parent() {
		if q.MouseEnterCallback != nil || q.MouseExitCallback != nil {
			return true
		}
	}
	return false
}

// settleHover tells OnHover that the hover changed, once the event that
// changed it is over. The pointer is reported as gone and back each time it
// crosses from one panel to the next, so the row is left and entered again
// as the pointer goes from its padding to its words; told at once, a tooltip
// that follows the hover would close and open again.
func (r *ListRow) settleHover() {
	if r.OnHover == nil || r.hoverPending {
		return
	}
	r.hoverPending = true
	unison.InvokeTask(func() {
		r.hoverPending = false
		if r.hovered == r.hoverSaid {
			return
		}
		r.hoverSaid = r.hovered
		if r.OnHover != nil {
			r.OnHover(r.hovered)
		}
	})
}

// slots are the row's slots that are set, in the order they are read.
func (r *ListRow) slots() []*unison.Panel {
	var out []*unison.Panel
	for _, s := range []unison.Paneler{r.Leading, r.Title, r.Subtitle, r.Trailing} {
		if s != nil {
			out = append(out, s.AsPanel())
		}
	}
	return out
}

// holdOnly makes a panel's children exactly these, changing nothing when
// they already are.
func holdOnly(p *unison.Panel, want []*unison.Panel) {
	have := p.Children()
	same := len(have) == len(want)
	for i := 0; same && i < len(want); i++ {
		same = have[i] == want[i]
	}
	if same {
		return
	}
	p.RemoveAllChildren()
	for _, c := range want {
		p.AddChild(c)
	}
}

// slotShown is a slot that is set and not hidden, or nil.
func slotShown(s unison.Paneler) *unison.Panel {
	if s == nil || s.AsPanel().Hidden {
		return nil
	}
	return s.AsPanel()
}

// arrangeSlots places the slots in a box, when set is true, and returns the
// width they ask for between them and the height of the tallest part.
func (r *ListRow) arrangeSlots(box geom.Rect, set bool) (width, height float32) {
	gap := float32(r.ui.Interface.Space())
	lead, title, sub, trail := slotShown(r.Leading), slotShown(r.Title), slotShown(r.Subtitle), slotShown(r.Trailing)
	left, right := box.X, box.Right()
	parts := 0
	if lead != nil {
		_, p, _ := lead.Sizes(geom.Size{})
		h := p.Height
		if set {
			h = min(h, box.Height)
			lead.SetFrameRect(geom.NewRect(left, box.Y+(box.Height-h)/2, p.Width, h))
		}
		left += p.Width + gap
		width, height = width+p.Width, max(height, p.Height)
		parts++
	}
	if trail != nil {
		_, p, _ := trail.Sizes(geom.Size{})
		h := p.Height
		if set {
			h = min(h, box.Height)
			trail.SetFrameRect(geom.NewRect(right-p.Width, box.Y+(box.Height-h)/2, p.Width, h))
		}
		right -= p.Width + gap
		width, height = width+p.Width, max(height, p.Height)
		parts++
	}
	if title != nil || sub != nil {
		room := max(0, right-left)
		var words, tall float32
		var heights [2]float32
		for i, c := range []*unison.Panel{title, sub} {
			if c == nil {
				continue
			}
			_, own, _ := c.Sizes(geom.Size{})
			words = max(words, own.Width)
			heights[i] = own.Height
			if box.Width > 0 {
				_, at, _ := c.Sizes(geom.NewSize(room, 0))
				heights[i] = at.Height
			}
			tall += heights[i]
		}
		if set {
			y := box.Y + max(0, (box.Height-tall)/2)
			for i, c := range []*unison.Panel{title, sub} {
				if c == nil {
					continue
				}
				c.SetFrameRect(geom.NewRect(left, y, room, heights[i]))
				y += heights[i]
			}
		}
		width, height = width+words, max(height, tall)
		parts++
	}
	return width + gap*float32(max(0, parts-1)), height
}

// contentHeight is the height of the row's tallest shown child at a width.
func (r *ListRow) contentHeight(width float32) float32 {
	if len(r.slots()) > 0 {
		_, h := r.arrangeSlots(geom.NewRect(0, 0, width, 0), false)
		return h
	}
	var h float32
	for _, c := range r.Children() {
		if c.Hidden {
			continue
		}
		_, p, _ := c.Sizes(geom.NewSize(width, 0))
		h = max(h, p.Height)
	}
	return h
}

// height is the row's height: Height, or its form's.
func (r *ListRow) height() float32 {
	if r.Height != nil {
		return float32(r.Height.Of(r.ui))
	}
	return r.formHeight()
}

// fitted is the row's height with FitContent for a content height that has
// the margins counted: with FitRoom added, and at least the form's height
// with FitAtLeastForm.
func (r *ListRow) fitted(h float32) float32 {
	h += orZero(r.ui, r.FitRoom)
	if r.FitAtLeastForm {
		h = max(h, r.formHeight())
	}
	return h
}

// formHeight is the height of the row's form.
func (r *ListRow) formHeight() float32 {
	m := r.ui.Interface
	switch r.Form {
	case RowFull:
		return float32(m.RowHeight())
	case RowSub:
		return float32(m.RowHeightSub())
	case RowCompact:
		return float32(m.RowHeightCompact())
	}
	if h := r.ui.lookPx(func(l tokens.LookMetrics) int { return l.Row }); h > 0 {
		return h
	}
	return float32(m.RowHeightSlim())
}

// listRowMargins are the margins the row's content sits inside: a sub line
// is indented under its parent, and an opening row keeps the chevron's room.
type listRowMargins struct{ r *ListRow }

func (b listRowMargins) Insets() geom.Insets { return b.r.contentInsets() }

func (b listRowMargins) Draw(*unison.Canvas, geom.Rect) {}

func (r *ListRow) contentInsets() geom.Insets {
	m := r.ui.Interface
	if l, ok := r.ui.lookMetrics(); ok && r.Margins == nil {
		in := geom.Insets{Left: float32(m.Px(l.RowStart)), Right: float32(m.Px(l.RowEnd))}
		if r.Form == RowSub {
			in.Left += float32(m.Px(24))
		}
		if r.opens() {
			in.Right += float32(m.IconSizeSmall() + m.SpaceNear())
		}
		return in
	}
	in := geom.Insets{Left: float32(m.SpaceTight()), Right: float32(m.SpaceTight())}
	if r.Form == RowSub {
		in.Left = float32(m.Px(34))
	}
	if r.Margins != nil {
		in = r.Margins.Insets()
	}
	if r.opens() {
		in.Right += float32(m.IconSizeSmall() + m.SpaceTight())
	}
	return in
}

// opensStrip is the trailing strip the chevron is centred in; the whole
// strip raises the tooltip, since a small glyph is a poor thing to aim at.
func (r *ListRow) opensStrip() geom.Rect {
	m := r.ui.Interface
	b := r.ContentRect(true)
	w := float32(m.IconSizeSmall() + 2*m.SpaceTight())
	if l, ok := r.ui.lookMetrics(); ok && r.Margins == nil {
		// The chevron ends where the row's content does on a row that opens
		// nothing.
		return geom.NewRect(b.Right()-float32(m.Px(l.RowEnd)-m.SpaceTight())-w, b.Y, w, b.Height)
	}
	if r.opensInside && r.Margins != nil {
		return geom.NewRect(b.Right()-(r.Margins.Insets().Right-float32(m.SpaceTight()))-w, b.Y, w, b.Height)
	}
	return geom.NewRect(b.Right()-w, b.Y, w, b.Height)
}

// listRowLayout is a row of the content, at the height of the row's form.
type listRowLayout struct {
	r *ListRow
	unison.Layout
}

func (l listRowLayout) LayoutSizes(target *unison.Panel, hint geom.Size) (minSize, prefSize, maxSize geom.Size) {
	r := l.r
	in := r.contentInsets()
	h := r.height()
	fits := r.Height == nil && r.FitContent
	arranged := r.Arrange != nil && r.Place == nil && len(r.slots()) == 0
	if fits && !arranged {
		width := hint.Width
		if width > 0 {
			width = max(0, width-in.Width())
		}
		h = r.fitted(r.contentHeight(width) + in.Height())
	}
	if !fits && r.Height == nil && r.Form == RowSlim && r.Place == nil && !arranged && r.ui.look != LookKvit {
		// The Mac's row is no taller than a line of text, and a row holding
		// a control, such as a select, has to be.
		h = max(h, r.contentHeight(0)+in.Height())
	}
	switch {
	case r.Place != nil:
		return geom.NewSize(0, h), geom.NewSize(hint.Width, h), geom.NewSize(unison.DefaultMaxSize, h)
	case len(r.slots()) > 0:
		w, _ := r.arrangeSlots(geom.Rect{}, false)
		return geom.NewSize(in.Width(), h), geom.NewSize(w+in.Width(), h), geom.NewSize(unison.DefaultMaxSize, h)
	case arranged:
		minSize, prefSize, _ = r.Arrange.LayoutSizes(target, hint)
		if fits {
			h = r.fitted(prefSize.Height)
		}
		return geom.NewSize(minSize.Width, h), geom.NewSize(prefSize.Width, h), geom.NewSize(unison.DefaultMaxSize, h)
	}
	minSize, prefSize, _ = l.Layout.LayoutSizes(target, hint)
	return geom.NewSize(minSize.Width, h), geom.NewSize(prefSize.Width, h), geom.NewSize(unison.DefaultMaxSize, h)
}

func (l listRowLayout) PerformLayout(target *unison.Panel) {
	r := l.r
	switch {
	case r.Place != nil:
		r.Place(target.ContentRect(false))
	case len(r.slots()) > 0:
		r.arrangeSlots(target.ContentRect(false), true)
	case r.Arrange != nil:
		r.Arrange.PerformLayout(target)
	default:
		l.Layout.PerformLayout(target)
	}
}

func (r *ListRow) drawGround(gc *unison.Canvas, _ geom.Rect) {
	t, m := r.ui.Theme.Tokens(), r.ui.Interface
	p := painterFor(gc, r.ui)
	if l, ok := r.ui.systemLook(); ok {
		l.drawRow(p, r.lookGround(l), r.rowState())
		return
	}
	b := r.ContentRect(true)
	fill := p.fill
	if r.Radius != nil {
		radius := float32(r.Radius.Of(r.ui))
		fill = func(box geom.Rect, c palette.Color) { p.round(box, radius, c) }
	}
	switch {
	case r.Selected:
		fill(b, t.SelectionTint)
	case r.Current:
		fill(b, t.FocusTint)
	case r.tinted():
		fill(b, t.HoverTint)
	}
	// The rule belongs to the row rather than to the list, so a group that
	// ends partway down a list still closes.
	if r.Rule && r.Form != RowSub && r.Form != RowCompact {
		h := float32(m.Hairline())
		p.fill(geom.NewRect(b.X, b.Bottom()-h, b.Width, h), t.Border)
	}
}

// tinted reports whether the row is drawn as one under the pointer, which only
// a row that can be pressed is.
func (r *ListRow) tinted() bool {
	over := r.over
	if r.HoverWhole {
		over = r.hovered // which HoverYields may have given up
	}
	return r.Interactive && over && !r.NoHoverTint && (r.Enabled() || !r.NoHoverTintDisabled)
}

// lookGround is the part of the row its ground is drawn in in a system look.
// A row with margins of its own is laid out to its edges, and its ground goes
// to them.
func (r *ListRow) lookGround(l systemLook) geom.Rect {
	ground := l.rowGround(r.ContentRect(true))
	if r.Margins != nil {
		b := r.ContentRect(true)
		ground.X, ground.Width = b.X, b.Width
	}
	return ground
}

// rowState is what the row is marked for, which a system look draws its ground
// by and a chip on it is drawn by. In a system look, a list that moves a cursor
// of its own marks the row it is on as a selected row of a list that
// holds the keyboard on the Mac, and as one under the pointer, with the ring,
// on Windows.
func (r *ListRow) rowState() rowState {
	chosen := r.marked()
	st := rowState{
		selected: chosen,
		hovered:  r.tinted() || r.Current,
		pressed:  r.Interactive && r.pressed,
	}
	if chosen {
		st.held = r.Current || keyboardIn(r.AsPanel())
		st.above, st.below = r.beside(-1), r.beside(1)
	}
	return st
}

// marked reports whether a system look draws the row as a selected one.
func (r *ListRow) marked() bool { return r.Selected || r.Current && r.ui.look == LookMac }

// beside reports whether the row above (-1) or below (1) is marked too and
// touches this one, so that the two are drawn as one ground.
func (r *ListRow) beside(by int) bool {
	if r.Parent() == nil {
		return false
	}
	rows := r.Parent().Children()
	i := slices.Index(rows, r.AsPanel()) + by
	if i < 0 || i >= len(rows) || rows[i].Hidden {
		return false
	}
	upper, lower := rows[i], r.AsPanel()
	if by > 0 {
		upper, lower = lower, upper
	}
	if lower.FrameRect().Y > upper.FrameRect().Bottom() {
		return false
	}
	row, ok := rows[i].Self.(interface{ marked() bool })
	return ok && row.marked()
}

// onlyMarked reports whether the row is marked and no other row of its list
// is.
func (r *ListRow) onlyMarked() bool {
	if !r.marked() {
		return false
	}
	if r.Parent() == nil {
		return true
	}
	return !slices.ContainsFunc(r.Parent().Children(), func(p *unison.Panel) bool {
		row, ok := p.Self.(interface{ marked() bool })
		return ok && p != r.AsPanel() && row.marked()
	})
}

// drawMarks draws, over the content, the chevron of a row that opens
// something and the ring of the row the keyboard is on.
func (r *ListRow) drawMarks(gc *unison.Canvas, _ geom.Rect) {
	t, m := r.ui.Theme.Tokens(), r.ui.Interface
	b := r.ContentRect(true)
	onIt := r.Current || r.KeyboardFocus()
	look, inLook := r.ui.systemLook()
	if r.opens() {
		ink := t.TextFaint
		if onIt {
			ink = t.TextSecondary
		}
		if inLook {
			if words := look.rowWords(r.rowState()); words.Shown() {
				ink = look.solid(words)
			}
		}
		if g, ok := icons.Glyph("chevron-right"); ok {
			s := float32(m.IconSizeSmall())
			strip := r.opensStrip()
			drawGlyph(gc, r.ui, g, s, ink, geom.NewRect(strip.X+(strip.Width-s)/2, strip.Y+(strip.Height-s)/2, s, s))
		}
	}
	if inLook {
		if onIt || (r.RingOnAnyFocus && r.Focused()) {
			look.drawRowRing(painterFor(gc, r.ui), b, r.lookGround(look), r.rowState(), r.onlyMarked())
		}
		return
	}
	if r.Bar != nil && r.Selected {
		bar := geom.NewRect(b.X, b.Y, float32(r.Bar.Of(r.ui)), b.Height)
		painterFor(gc, r.ui).fill(bar, t.Accent)
	}
	// Outlined as well as tinted: a tint alone is a two-percent difference in
	// lightness in the high-contrast theme, and invisible in grey.
	if onIt || (r.RingOnAnyFocus && r.Focused()) {
		w := float32(m.FocusRingWidth())
		inset := w + w/2
		switch {
		case r.RingAtEdge:
			inset = w / 2
		case r.RingHalfIn:
			inset = w
		}
		ring := b.Inset(geom.NewUniformInsets(inset))
		paint := Color(t.FocusRing).Paint(gc, ring, paintstyle.Stroke)
		paint.SetStrokeWidth(w)
		if r.Radius != nil {
			radius := float32(r.Radius.Of(r.ui))
			gc.DrawRoundedRect(ring, geom.NewSize(radius, radius), paint)
		} else {
			gc.DrawRect(ring, paint)
		}
	}
}

// ProvideAccessibility describes the row by what it does: a list item when
// it can be pressed, its line of text when it has a label, and otherwise a
// grouping of what it holds. A row holding a control is a grouping too, label
// or not, since a screen reader is told nothing of what is inside a line of
// text, and the control would be gone from what it can reach.
func (r *ListRow) ProvideAccessibility(b *unison.AccessibilityBuilder) {
	n := b.Node()
	if n.Role == role.Auto {
		switch {
		case r.Interactive:
			n.Role = role.ListItem
		case r.Label != "" && !holdsControl(r.AsPanel()):
			n.Role = role.Label
		default:
			n.Role = role.Group
		}
	}
	n.Name = r.Label
	if r.opens() {
		n.Description = r.OpensLabel
	} else if r.Description != "" {
		n.Description = r.Description
	}
	if r.Level > 0 {
		n.Level = r.Level
	}
	if r.Expandable {
		n.Expandable, n.Expanded = true, r.Expanded
	}
	n.Selectable = r.Interactive || r.Selected
	n.Selected = r.Selected
	if r.Interactive && r.Enabled() {
		n.Actions = n.Actions.With(accessibility.Press)
	}
}

// holdsControl reports whether a control sits anywhere inside a panel. A Kvit
// control counts while disabled, when it cannot take the focus, so a row does
// not change what it is as its control comes and goes.
func holdsControl(p *unison.Panel) bool {
	for _, c := range p.Children() {
		if _, kvit := c.Self.(ringed); kvit || c.Focusable() || holdsControl(c) {
			return true
		}
	}
	return false
}

// PerformAccessibilityAction opens the row for a screen reader, which names
// the row it means rather than tabbing to it.
func (r *ListRow) PerformAccessibilityAction(req accessibility.ActionRequest) bool {
	if req.Action != accessibility.Press || !r.Interactive || !r.Enabled() {
		return false
	}
	r.fire()
	return true
}
