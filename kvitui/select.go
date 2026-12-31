package kvitui

import (
	"runtime"

	"github.com/kvit-s/kvit-ui/kvitui/icons"
	"github.com/kvit-s/kvit-ui/kvitui/palette"
	"github.com/kvit-s/kvit-ui/kvitui/text"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/accessibility"
	"github.com/richardwilkes/unison/enums/mod"
	"github.com/richardwilkes/unison/enums/role"
)

// Select is a choice from a list too long to lay out: a font family, a
// currency, a folder. For a few mutually exclusive options worth seeing at
// once, Segmented is right: a three-item list hides two of the answers behind
// a press. The list opens as a menu with
// the chosen option ticked; Up and Down change the choice without opening it.
// An option's Symbol or Picture is drawn before its words on its line in the
// list. The closed select draws the chosen option's words alone, unless
// ShowPicture is set, which draws its Picture before them. An option's Mark, a
// letter or a short word, is drawn at the end of its line in the list and never
// in the closed select. Commands are lines after the options, below a
// separator, that run something rather than choose a value, such as "Add
// agent…" at the end of a list of agents.
//
// Compact draws the same choice as a quiet button: the optional Symbol, or the
// chosen option's picture, before its words, no field outline. It is the
// control for a filter that states its value, such as a ledger's period
// reading All history, where the full-width field would take the room the list
// it filters needs. Its words are read as a value, never as a command.
//
// Plain draws the same choice as words in a row of a list, with a small arrow
// after them and a ground only under the pointer. It is the control for a
// value repeated down a list, where each row states one answer that reads with
// the row's name as a sentence and few rows get changed: there, Segmented
// repeats every answer on every row, outlined fields are heavier than what
// they say, and compact selects read as a column of buttons.
type Select struct {
	control
	// Label names the choice, and the list that opens, for a screen reader, as
	// written on both forms.
	Label string
	// Required tells a screen reader that the reader has to choose something.
	// A FormRow sets it from its own Required.
	Required bool
	// Options are the choices.
	Options []Option
	// Commands are lines drawn after the options, below a separator, that run
	// something rather than choose a value, such as "Add agent…" at the end of
	// a list of agents, for the reader whose option is not there. Choosing one
	// runs its OnSelect, or its Command, and leaves Current alone, without
	// calling OnChoose. Each is a plain menu line with its Symbol, Asks and
	// Explanation, never a radio line or ticked, and its words are a
	// command's, in title case on the macOS form. Up and Down on the closed
	// select and typing an option's words pass over them; in the open list the
	// arrow keys reach them as any line. A select with no options but a
	// command still opens, to the commands alone. On the Windows form kvit-ui
	// gives them no access key of its own choosing, as it gives the options
	// none, so a letter typed in the open list runs nothing by accident.
	Commands []MenuItem
	// Current is the Value of the chosen option.
	Current string
	// Placeholder is what the select says while no option is chosen.
	Placeholder string
	// Symbol is an optional meaning name drawn before the chosen option's
	// words in the compact form, naming what the choice is about, such as
	// calendar for a period. With ShowPicture, the picture of a chosen option
	// that has one is drawn in its place.
	Symbol string
	// ShowPicture draws the chosen option's Picture before its words in the
	// closed select too, in the field, the compact and the plain form, for a
	// choice of things known by their pictures, such as the programs that can
	// run a task. It is fitted, its shape kept, inside a square the size of a
	// symbol beside words, and dimmed while the select is disabled; the words
	// have the room that is left. An option with no Picture has its words where
	// they stand without ShowPicture: its Symbol is drawn in the list alone. A
	// screen reader is told the same either way.
	ShowPicture bool
	// Compact draws the select as a quiet button with the chosen option's
	// words, for a filter stating its value, rather than as a full-width
	// field.
	Compact bool
	// Plain draws the select as the chosen option's words and a small arrow,
	// with no ground or border until the pointer is on it, for a value
	// repeated down a list. It takes the width its layout gives it, its words,
	// or the picture before them, stand PlainSelectInset in from its left edge,
	// and words too long for the width are cut, with the arrow still shown. On
	// a selected row whose words have a colour of their own, as on the Mac
	// look's accent, its words, its arrow and an InkPicture take that colour
	// until it has a ground.
	// It wins over Compact.
	Plain bool
	// OnChoose runs after an option is chosen, with its value.
	OnChoose func(value string)

	jump       typeSelect // choosing an option by typing its words
	systemMenu bool       // the system's own menu is open, holding the program
	// fusedTo is the button whose right side the select is fused to, as a
	// ChoiceButton's choice is: drawn in the button's form with a
	// down-arrow, its left corners square, and the line between the two
	// along its left edge. nil for a select of its own.
	fusedTo *Button
	// fade is the ground of a Compact or a Plain select as it changes, and in
	// Kvit's own look that of a fused one.
	fade fade
}

// PlainSelectInset is how far a plain Select's words, or the picture before
// them, stand in from its left edge, which gives the ground under the pointer
// room around them. A list that names the column above its selects insets the
// name by this much, so the name stands over them.
var PlainSelectInset = SizeSpaceNear

// NewSelect returns a choice of options, the first chosen.
func NewSelect(ui *UI, label string, options ...Option) *Select {
	s := &Select{Label: label, Options: options}
	s.Self = s
	OpensPopup(s)
	if len(options) > 0 {
		s.Current = options[0].Value
	}
	s.initControl(ui, s.open, unison.KeySpace, unison.KeyReturn, unison.KeyNumPadEnter)
	keyDown := s.KeyDownCallback
	s.KeyDownCallback = func(key unison.KeyCode, mods mod.Modifiers, repeat bool) bool {
		switch key {
		case unison.KeyUp:
			return s.step(-1)
		case unison.KeyDown:
			if mods.OptionDown() {
				s.open()
				return true
			}
			return s.step(1)
		}
		return keyDown(key, mods, repeat)
	}
	// Typing the start of an option's words chooses it, open or closed
	// (KEY-9).
	s.RuneTypedCallback = func(ch rune) bool {
		if !s.jump.typing(ch) {
			return false
		}
		if i := s.jump.next(ch, s.index(), len(s.Options), func(i int) string { return s.Options[i].Label }); i >= 0 && s.Options[i].Value != s.Current {
			s.Choose(s.Options[i].Value)
		}
		return true
	}
	// Words cut short show whole where the pointer rests on them (PTR-12).
	s.tip = func() string {
		if s.Plain && s.plainWordsCut() && !s.menuOpen() {
			return s.shown()
		}
		return ""
	}
	s.ringRadius = func() float32 {
		if l, ok := ui.systemLook(); ok {
			return l.px(l.m.Radius)
		}
		return float32(ui.Interface.RadiusControl())
	}
	s.SetSizer(s.sizes)
	s.DrawCallback = s.draw
	return s
}

// sizes is the select's size: a full-width field in the field form, its
// natural width as a quiet button in the compact form, the width its layout
// gives it in the plain form, read at layout time so it follows the interface
// size.
func (s *Select) sizes(geom.Size) (minSize, prefSize, maxSize geom.Size) {
	m := s.ui.Interface
	h := float32(m.ControlHeight())
	if s.fusedTo != nil {
		size := geom.NewSize(s.fusedWidth(), h)
		return size, size, size
	}
	// The least width has a picture's room added, so that the words keep some.
	least := float32(m.Px(60)) + s.widestPictureRoom()
	if s.Plain {
		pref := s.plainWidth()
		return geom.NewSize(min(least, pref), h), geom.NewSize(pref, h), geom.NewSize(unison.DefaultMaxSize, h)
	}
	if !s.Compact {
		// As tall as a button, which in a system look is the system's.
		h = s.ui.controlHeight()
		return geom.NewSize(least, h), geom.NewSize(float32(m.Px(180)), h), geom.NewSize(unison.DefaultMaxSize, h)
	}
	w, _ := s.compactContent()
	size := geom.NewSize(w+2*float32(m.SpaceLoose()), max(h, float32(m.Px(22))))
	return size, size, size
}

// index is the position of the chosen option, or -1.
func (s *Select) index() int {
	for i, o := range s.Options {
		if o.Value == s.Current {
			return i
		}
	}
	return -1
}

// Choose makes the option with a value the chosen one.
func (s *Select) Choose(value string) {
	s.Current = value
	if s.Compact && !s.Plain {
		// Its width is that of what it shows.
		s.MarkForLayoutRecursivelyUpward()
	}
	s.MarkForRedraw()
	if s.OnChoose != nil {
		s.OnChoose(value)
	}
}

func (s *Select) step(by int) bool {
	if len(s.Options) == 0 || !s.Enabled() {
		return false
	}
	i := max(0, min(len(s.Options)-1, s.index()+by))
	if s.Options[i].Value != s.Current {
		s.Choose(s.Options[i].Value)
	}
	return true
}

// listLines are the lines of the list: the options, and the commands after
// them.
func (s *Select) listLines() []MenuItem {
	var items []MenuItem
	for _, o := range s.Options {
		items = append(items, MenuItem{Text: PlainMenuText(o.Label), Verbatim: true, Symbol: o.Symbol, Picture: o.Picture,
			Radio: true, Checked: o.Value == s.Current, OnSelect: func() { s.Choose(o.Value) },
			endMark: o.Mark, endMarkWords: o.markSaid()})
	}
	return append(items, s.commandLines()...)
}

func (s *Select) open() {
	if s.Plain && runtime.GOOS == "darwin" {
		// The system's menu holds the program until it closes, so the ground
		// that marks the row has to be drawn before it opens.
		s.systemMenu = true
		s.MarkForRedraw()
		if w := s.Window(); w != nil {
			w.FlushDrawing()
		}
		defer func() {
			s.systemMenu = false
			s.MarkForRedraw()
		}()
	}
	s.ui.openMenuAt(s, s.ContentRect(true), s.Label, s.listLines(), false, true)
}

// commandLines are the Commands as the list shows them: after a separator,
// which the menu drops when no option comes before it, as plain lines that
// are never a choice and have no access key of kvit-ui's choosing.
func (s *Select) commandLines() []MenuItem {
	if len(s.Commands) == 0 {
		return nil
	}
	lines := []MenuItem{{Separator: true}}
	for _, c := range s.Commands {
		c.Radio, c.Checked, c.Mixed = false, false, false
		c.noAccessKey = true
		lines = append(lines, c)
	}
	return lines
}

// menuOpen reports whether the select's list is open now.
func (s *Select) menuOpen() bool {
	return s.systemMenu || s.ui.menuOpenFrom(s)
}

// shown is the chosen option's label.
func (s *Select) shown() string {
	if i := s.index(); i >= 0 {
		return s.Options[i].Label
	}
	return s.Placeholder
}

// chosenPicture is the picture the closed select draws before the chosen
// option's words, or nil for none.
func (s *Select) chosenPicture() unison.Drawable {
	if i := s.index(); i >= 0 {
		return s.shownPicture(s.Options[i])
	}
	return nil
}

// shownPicture is the picture the closed select draws while an option is the
// chosen one, or nil for none.
func (s *Select) shownPicture(o Option) unison.Drawable {
	if !s.ShowPicture || s.fusedTo != nil || !hasPicture(o.Picture) {
		return nil
	}
	return o.Picture
}

// pictureSize is the side of the square a picture is fitted inside in the
// closed select, and the gap between it and the words. In a system look the
// field is drawn as the system's; the compact and plain forms are Kvit's own in
// every look.
func (s *Select) pictureSize() (side, gap float32) {
	return s.ui.pictureSize(s.Compact || s.Plain)
}

// pictureRoom is the width a picture and the gap after it take before the
// words, nothing for no picture.
func (s *Select) pictureRoom(picture unison.Drawable) float32 {
	if picture == nil {
		return 0
	}
	side, gap := s.pictureSize()
	return side + gap
}

// widestPictureRoom is the width kept for a picture whichever option is
// chosen.
func (s *Select) widestPictureRoom() float32 {
	var widest float32
	for _, o := range s.Options {
		widest = max(widest, s.pictureRoom(s.shownPicture(o)))
	}
	return widest
}

// drawChosenPicture draws the chosen option's picture at x, halfway down r,
// and returns where the words after it start: x itself with no picture. beside
// is drawPicture's.
func (s *Select) drawChosenPicture(gc *unison.Canvas, r geom.Rect, x float32, beside func(palette.Color) palette.Color) float32 {
	picture := s.chosenPicture()
	if picture == nil {
		return x
	}
	side, _ := s.pictureSize()
	drawPicture(gc, s.ui, s.AsPanel(), picture, geom.NewRect(x, r.Y+(r.Height-side)/2, side, side), beside, !s.Enabled())
	return x + s.pictureRoom(picture)
}

func (s *Select) draw(gc *unison.Canvas, _ geom.Rect) {
	if s.fusedTo != nil {
		s.drawFused(gc)
		return
	}
	if s.Plain {
		s.drawPlain(gc)
		return
	}
	if s.Compact {
		s.drawCompact(gc)
		return
	}
	if l, ok := s.ui.systemLook(); ok {
		s.drawLook(gc, l)
		return
	}
	ui, t, m := s.ui, s.ui.Theme.Tokens(), s.ui.Interface
	p := painterFor(gc, ui)
	r := s.ContentRect(false)
	radius := float32(m.RadiusControl())
	ground, ink := t.PopupBackground, t.TextPrimary
	if !s.Enabled() {
		ground, ink = t.ChipBackground, t.TextDisabled
	}
	p.round(r, radius, ground)
	edge := t.BorderStrong
	if s.Focused() {
		edge = t.FocusRing
	}
	p.outline(r, radius, float32(m.Hairline()), edge)
	// The indicator at the small icon size: at the full size it overpowers
	// the words beside it.
	c := float32(m.IconSizeSmall())
	near := float32(m.SpaceNear())
	if g, ok := icons.Glyph("chevron-down"); ok {
		drawGlyph(gc, ui, g, c, t.TextMuted, geom.NewRect(r.Right()-near-c, r.Y+(r.Height-c)/2, c, c))
	}
	x := s.drawChosenPicture(gc, r, r.X+near, nil)
	room := r.Right() - near - c - float32(m.SpaceLoose()) - x
	// At least 1, since a width of 0 would be no limit at all.
	l := ui.Fonts.Layout([]text.Span{{Text: s.shown(), Style: ui.Type(RoleBody, text.Regular, ink)}},
		text.Options{MaxWidth: max(1, room), Elide: true})
	_, h := l.Size()
	l.Draw(gc, x, r.Y+(r.Height-h)/2)
}

// drawLook draws the select in a system look, as the system draws its own:
// on Windows a combo box, drawn as a button is, with the chosen option's
// words at its start and a down-arrow at its end; on the Mac a pop-up
// button, whose up-and-down arrows sit in a box of the accent at its end.
func (s *Select) drawLook(gc *unison.Canvas, l systemLook) {
	ui, t, m := s.ui, l.t, l.m
	p := painterFor(gc, ui)
	r := s.ContentRect(false)
	radius := l.px(m.Radius)
	enabled := s.Enabled()
	l.drawFace(p, r, radius, l.controlFace(enabled, s.pressed, s.hovered))
	bezel := l.bezel(r)
	ink, mark := t.TextPrimary, t.TextSecondary
	switch {
	case !enabled:
		ink, mark = t.TextDisabled, t.TextDisabled
	case s.pressed && l.look == LookWindows:
		ink = t.TextSecondary
	}
	arrow := l.px(m.SelectArrow)
	symbol := "chevron-down"
	at := geom.NewRect(bezel.Right()-l.px(m.SelectArrowEnd)-arrow, bezel.Y+(bezel.Height-arrow)/2, arrow, arrow)
	if m.SelectBoxInset > 0 {
		in := l.px(m.SelectBoxInset)
		side := bezel.Height - 2*in
		box := geom.NewRect(bezel.Right()-in-side, bezel.Y+in, side, side)
		fill, on := l.c.Accent, l.c.OnAccent
		if !enabled {
			fill, on = l.c.AccentDisabled, l.c.OnAccentDisabled
		}
		p.roundTint(box, max(0, radius-in), fill.Color, float32(fill.Share))
		symbol, mark, at = "caret-up-down", on.Over(fill.Over(t.WindowBackground)), box
	}
	if g, ok := icons.Glyph(symbol); ok {
		drawGlyph(gc, ui, g, arrow, mark, at)
	}
	x := s.drawChosenPicture(gc, bezel, bezel.X+l.px(m.SelectPadding), nil)
	room := at.X - l.px(m.SelectPadding) - x
	words := ui.Fonts.Layout([]text.Span{{Text: s.shown(), Style: ui.controlWords(ink)}},
		text.Options{MaxWidth: max(1, room), Elide: true})
	_, h := words.Size()
	words.Draw(gc, x, bezel.Y+(bezel.Height-h)/2)
}

// compactContent is the width and height of the compact form's words and the
// picture or symbol before them, read at layout and draw time so both agree.
func (s *Select) compactContent() (width, height float32) {
	m := s.ui.Interface
	ink := s.ui.Theme.Tokens().TextPrimary
	if !s.Enabled() {
		ink = s.ui.Theme.Tokens().TextDisabled
	}
	l := s.ui.Fonts.Layout([]text.Span{{Text: s.shown(), Style: s.ui.Type(RoleBody, text.Regular, ink)}},
		text.Options{})
	width, height = l.Size()
	if picture := s.chosenPicture(); picture != nil {
		side, _ := s.pictureSize()
		width += s.pictureRoom(picture)
		height = max(height, side)
	} else if s.Symbol != "" {
		c := float32(m.IconSizeSmall())
		width += c + float32(m.SpaceNear())
		height = max(height, c)
	}
	return width, height
}

// drawCompact draws the select as a quiet button: the chip ground, the faint
// border rather than the field's strong one, the chosen option's picture or
// the optional symbol before its words. Hover and press answer as a button's do.
func (s *Select) drawCompact(gc *unison.Canvas) {
	ui, t, m := s.ui, s.ui.Theme.Tokens(), s.ui.Interface
	p := painterFor(gc, ui)
	r := s.ContentRect(false)
	radius := float32(m.RadiusControl())
	var ground palette.Color
	switch {
	case !s.Enabled():
		ground = t.ChipBackground
	case s.pressed:
		ground = t.SelectionTint
	case s.hovered:
		ground = t.HoverTint
	default:
		ground = t.ChipBackground
	}
	p.roundGround(r, radius, s.fade.to(ui, s.AsPanel(), s.grounding(false), tokens.Solid(ground)))
	edge := t.Border
	if s.Focused() {
		edge = t.FocusRing
	}
	p.outline(r, radius, float32(m.Hairline()), edge)
	ink := t.TextPrimary
	if !s.Enabled() {
		ink = t.TextDisabled
	}
	x := r.X + float32(m.SpaceLoose())
	if s.chosenPicture() != nil {
		x = s.drawChosenPicture(gc, r, x, nil)
	} else if s.Symbol != "" {
		c := float32(m.IconSizeSmall())
		if g, ok := icons.Glyph(s.Symbol); ok {
			drawGlyph(gc, ui, g, c, ink, geom.NewRect(x, r.Y+(r.Height-c)/2, c, c))
		}
		x += c + float32(m.SpaceNear())
	}
	l := ui.Fonts.Layout([]text.Span{{Text: s.shown(), Style: ui.Type(RoleBody, text.Regular, ink)}},
		text.Options{})
	_, h := l.Size()
	l.Draw(gc, x, r.Y+(r.Height-h)/2)
}

// plainRoom is the plain form's room around its words: the inset before them,
// the gap between them and the arrow, the arrow's size and the space after it.
func (s *Select) plainRoom() (before, gap, arrow, after float32) {
	m := s.ui.Interface
	inset := float32(PlainSelectInset.Of(s.ui))
	return inset, float32(m.SpaceNear()), float32(m.IconSizeSmall()), inset
}

// plainLayout is words as the plain form draws them.
func (s *Select) plainLayout(words string, ink palette.Color, opt text.Options) *text.Layout {
	return s.ui.Fonts.Layout([]text.Span{{Text: words, Style: s.ui.Type(RoleBody, text.Regular, ink)}}, opt)
}

// plainWidth is the plain form's preferred width: the widest option's words
// with the picture before them, so the select keeps its width whatever is
// chosen, and the room around them.
func (s *Select) plainWidth() float32 {
	ink := s.ui.Theme.Tokens().TextPrimary
	widest := s.widestWords(func(words string) *text.Layout { return s.plainLayout(words, ink, text.Options{}) })
	before, gap, arrow, after := s.plainRoom()
	return before + wholeWidth(widest) + gap + arrow + after
}

// plainWordsRoom is the width the plain form has for its words now, after the
// chosen option's picture.
func (s *Select) plainWordsRoom() float32 {
	before, gap, arrow, after := s.plainRoom()
	return s.ContentRect(false).Width - before - s.pictureRoom(s.chosenPicture()) - gap - arrow - after
}

// plainWordsCut reports whether the chosen option's words are too long for the
// plain form's width now.
func (s *Select) plainWordsCut() bool {
	w, _ := s.plainLayout(s.shown(), s.ui.Theme.Tokens().TextPrimary, text.Options{}).Size()
	return w > s.plainWordsRoom()
}

// drawPlain draws the select as words in a row of a list: the chosen option's
// words and, directly after them, a small arrow that says a press opens a
// choice. There is no ground and no border at rest, so the control repeated
// down a column weighs no more than the words. Under the pointer the whole
// control tints, and while pressed or with its list open it takes the
// selection's tint, which marks the row the open list belongs to. With no
// ground of its own it stands on the row's, so its words and arrow are in the
// colour of words there.
func (s *Select) drawPlain(gc *unison.Canvas) {
	ui, t, m := s.ui, s.ui.Theme.Tokens(), s.ui.Interface
	r := s.ContentRect(false)
	ink, mark := t.TextPrimary, t.TextMuted
	var ground tokens.Tint
	onRow := func(own palette.Color) palette.Color { return ui.wordInk(s.AsPanel(), own) }
	switch {
	case !s.Enabled():
		ink, mark = t.TextDisabled, t.TextDisabled
	case s.pressed || s.menuOpen():
		onRow = nil
		ground = tokens.Solid(t.SelectionTint)
	case s.hovered:
		onRow = nil
		ground = tokens.Solid(t.HoverTint)
	default:
		ink, mark = onRow(ink), onRow(mark)
	}
	painterFor(gc, ui).roundGround(r, float32(m.RadiusControl()),
		s.fade.to(ui, s.AsPanel(), s.grounding(s.menuOpen()), ground))
	before, gap, arrow, after := s.plainRoom()
	// At least 1, since a width of 0 would be no limit at all.
	l := s.plainLayout(s.shown(), ink, text.Options{MaxWidth: max(1, s.plainWordsRoom()), Elide: true})
	w, h := l.Size()
	x := s.drawChosenPicture(gc, r, r.X+before, onRow)
	l.Draw(gc, x, r.Y+(r.Height-h)/2)
	if g, ok := icons.Glyph("chevron-down"); ok {
		// A whole number of pixels after the words, so the arrow draws the same
		// on every row, and never past the room kept for it.
		at := min(x+wholeWidth(w)+gap, r.Right()-after-arrow)
		drawGlyph(gc, ui, g, arrow, mark, geom.NewRect(at, r.Y+(r.Height-arrow)/2, arrow, arrow))
	}
}

// widestWords is the width of the widest words the select can show, with the
// picture drawn before them: each option's, and the placeholder's, as layout
// lays them out.
func (s *Select) widestWords(layout func(words string) *text.Layout) float32 {
	widest, _ := layout(s.Placeholder).Size()
	for _, o := range s.Options {
		w, _ := layout(o.Label).Size()
		widest = max(widest, s.pictureRoom(s.shownPicture(o))+w)
	}
	return widest
}

// valueLayout is the words of one option as the fused form draws them, in
// the button's chrome and ink.
func (s *Select) valueLayout(words string) *text.Layout {
	ui := s.ui
	ink := s.fusedTo.foreground(ui.Theme.Tokens())
	return ui.Fonts.Layout([]text.Span{{Text: words, Style: ui.Type(RoleBody, text.Regular, ink)}}, text.Options{})
}

// fusedRoom is the fused form's room around its words: the padding before
// them, the least gap between them and the down-arrow, the arrow's size and
// the padding after it. The padding is tighter than a button's, since the
// arrow only marks the part as a list and the value is what the part says.
func (s *Select) fusedRoom() (before, gap, arrow, after float32) {
	m := s.ui.Interface
	return float32(m.Space()), float32(m.SpaceSnug()), s.fusedTo.fusedArrowSize(), float32(m.SpaceSnug())
}

// fusedWidth is the fused form's width: the widest option's words, so the
// pair keeps its width whatever is chosen, and the room around them.
func (s *Select) fusedWidth() float32 {
	before, gap, arrow, after := s.fusedRoom()
	return before + s.widestWords(s.valueLayout) + gap + arrow + after
}

// drawFused draws the select as the part fused to a button's right side,
// with the button's ground and outline, the chosen option's words, and a
// down-arrow at the right, in the button's ink. The words are centred in
// the room the widest option takes, as a button's are in its box, so a short
// value such as All does not sit against the line with a gap after it.
func (s *Select) drawFused(gc *unison.Canvas) {
	b := s.fusedTo
	r := s.ContentRect(false)
	b.drawFusedPart(gc, r, &s.control, &s.fade)
	if l, ok := s.ui.systemLook(); ok {
		// Above the shadow, in a look that draws one.
		r = l.bezel(r)
	}
	before, gap, arrow, after := s.fusedRoom()
	l := s.valueLayout(s.shown())
	w, h := l.Size()
	room := r.Width - before - gap - arrow - after
	l.Draw(gc, r.X+before+max(0, room-w)/2, r.Y+(r.Height-h)/2)
	if g, ok := icons.Glyph("chevron-down"); ok {
		drawGlyph(gc, s.ui, g, arrow, b.arrowInk(), geom.NewRect(r.Right()-after-arrow, r.Y+(r.Height-arrow)/2, arrow, arrow))
	}
}

// ProvideAccessibility describes the select as a combo box with its choice
// as its value.
func (s *Select) ProvideAccessibility(b *unison.AccessibilityBuilder) {
	n := b.Node()
	if n.Role == role.Auto {
		n.Role = role.ComboBox
	}
	n.Name, n.Value = s.Label, s.shown()
	if s.Required {
		n.Description = joinWords("Required", n.Description)
	}
	n.Expandable, n.Expanded = true, s.menuOpen()
	if s.Enabled() {
		n.Actions = n.Actions.With(accessibility.Press, accessibility.Expand, accessibility.Collapse)
	}
}

// PerformAccessibilityAction opens the list for a screen reader, or closes
// it. Expand on a list already open leaves it as it is, since opening it
// again would build it anew under a reader told it is open.
func (s *Select) PerformAccessibilityAction(req accessibility.ActionRequest) bool {
	if !s.Enabled() {
		return false
	}
	switch req.Action {
	case accessibility.Press:
		s.open()
	case accessibility.Expand:
		if !s.menuOpen() {
			s.open()
		}
	case accessibility.Collapse:
		s.ui.closeMenuFrom(s)
	default:
		return false
	}
	return true
}
