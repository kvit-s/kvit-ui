package kvitui

import (
	"log/slog"

	"github.com/kvit-s/kvit-ui/kvitui/icons"
	"github.com/kvit-s/kvit-ui/kvitui/palette"
	"github.com/kvit-s/kvit-ui/kvitui/text"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/accessibility"
	"github.com/richardwilkes/unison/enums/check"
	"github.com/richardwilkes/unison/enums/role"
)

// ButtonForm is how a button with words on it looks.
type ButtonForm int

const (
	// ButtonOrdinary is outlined: every action that is not the one the
	// screen is for.
	ButtonOrdinary ButtonForm = iota
	// ButtonPrimary is filled with the accent: the action the screen is for,
	// one per region of the screen. A screen with three has told the reader
	// nothing about which to press.
	ButtonPrimary
	// ButtonQuiet has the chip ground and a hairline of the faint border, for
	// a dense strip where a row of full outlines would read as a fence. It is
	// drawn as pressable at rest rather than only once the pointer is on it.
	ButtonQuiet
	// ButtonFlat has no ground and no outline at rest, only the hover tint
	// under the pointer and the selection tint while pressed or checked, for
	// a toolbar of many buttons told apart by their words.
	ButtonFlat
)

// Button is a button with words on it. Danger is separate from the form,
// because a destructive action can take any of them: a primary Delete
// in a confirmation, an ordinary one in a settings row, a quiet one in a
// strip. The words on a filled button take the colour that contrasts with
// its own fill, so a filled danger button stays readable.
type Button struct {
	control
	// Command, when set, is what the button runs: its words, symbol,
	// explanation, whether it can act and whether it is on all come from
	// the command, read each time the button is drawn.
	Command *Command
	// Text is what the button says, in sentence case: kvit-ui writes it in
	// title case on the macOS form (WRD-6).
	Text string
	// Verbatim leaves Text as written on both forms, for a button naming the
	// reader's own thing, such as a recent search or a label they made; pass
	// such words through PlainMenuText too. A name's "&" that has not been
	// through PlainMenuText is read as the marker of an access key. The
	// Windows form gives such a button an access key only where the app chose
	// one with "&", so that the names a reader gave take no letters from the
	// app's own buttons; Tab reaches it.
	Verbatim bool
	// Asks marks a button that asks for more before acting, such as one
	// opening a dialog: "…" is added to its words (WRD-4).
	Asks bool
	// Form is ordinary, primary, quiet or flat.
	Form ButtonForm
	// Danger draws the button in the danger colour.
	Danger bool
	// Symbol is an optional meaning name drawn before the words.
	Symbol string
	// Busy says the button is doing something: it stays enabled so its name
	// can say what, and the words change to BusyText rather than a spinner
	// appearing, since a spinner says "wait" without saying for what.
	Busy bool
	// BusyText is what a busy button says: an -ing phrase naming the work,
	// "Importing statement…", never "Working…" (WRD-25). A busy button
	// without one keeps its words and is warned about once.
	BusyText string
	// Explanation is one sentence the words cannot say: why the button is
	// disabled, or what pressing it opens. It is the tooltip and the
	// accessible description, and a disabled button still shows it.
	Explanation string
	// Checkable makes a press toggle Checked.
	Checkable bool
	// Checked draws a button that turns a mode on as on: tinted and outlined
	// in the accent, two marks rather than one, since a tint alone is a few
	// percent of lightness in the high-contrast theme.
	Checked bool
	// OnClick runs when the button is pressed.
	OnClick func()

	// trailing is a symbol drawn after the words, as a menu button's
	// down-arrow is.
	trailing string
	// fusedRight says a part is fused to the button's right side, as a
	// ChoiceButton's choice is: the corners there are square and the
	// outline open, and the part draws the line between them.
	fusedRight bool
	// tool says the button is on a toolbar, where a system look has a size, a
	// symbol and on Windows a text style of its own for it.
	tool bool
	// warnedBusy is set once a busy button without BusyText was warned about.
	warnedBusy bool
	// fade is the button's ground as it changes.
	fade fade
}

// NewButton returns an ordinary button.
func NewButton(ui *UI, label string) *Button {
	b := &Button{Text: label}
	b.Self = b
	b.initControl(ui, b.click, unison.KeySpace)
	b.pressKeys = buttonKeys
	b.SetSizer(b.sizes)
	b.DrawCallback = b.draw
	b.ringRadius = func() float32 {
		if s, ok := ui.systemLook(); ok {
			return s.px(s.m.Radius)
		}
		return float32(ui.Interface.RadiusControl())
	}
	b.tip = func() string {
		if b.Command != nil {
			b.sync()
			// A tooltip that only says again what the button draws, as a
			// command's label does with no shortcut and no explanation,
			// adds nothing, so there is none.
			drawn := plainWords(b.label())
			if b.Busy && b.BusyText != "" {
				drawn = b.BusyText
			}
			if say := b.Command.tooltip(ui, plainWords(b.label()), ui.windowOf(b)); say != drawn {
				return say
			}
			return ""
		}
		return b.Explanation
	}
	return b
}

// NewCommandButton returns an ordinary button that runs a command.
func NewCommandButton(ui *UI, c *Command) *Button {
	b := NewButton(ui, "")
	b.Command = c
	return b
}

func (b *Button) click() {
	if c := b.Command; c != nil {
		c.Do()
		return
	}
	if b.Checkable {
		b.Checked = !b.Checked
		b.MarkForRedraw()
	}
	if b.OnClick != nil {
		b.OnClick()
	}
}

// sync reads the command's state: whether it can act and whether it is on.
func (b *Button) sync() {
	if c := b.Command; c != nil {
		b.SetEnabled(c.CanRun())
		b.Checked = c.IsChecked()
	}
}

// label is the button's words at rest, in the form's case or as written for
// a Verbatim button, with the ellipsis of a button that asks, and the
// access-key marker where the app wrote one.
func (b *Button) label() string {
	t := b.Text
	if b.Command != nil {
		t = b.Command.name(b.ui)
	} else if b.Asks {
		t = asking(t)
	}
	if b.Verbatim {
		return t
	}
	return b.ui.CommandCase(t)
}

// Words are what the button says now: its words in the form's case, or as
// written for a Verbatim button, with the ellipsis of a button that asks, or
// its busy words.
func (b *Button) Words() string {
	if b.Busy {
		if b.BusyText != "" {
			return b.BusyText
		}
		if !b.warnedBusy {
			b.warnedBusy = true
			slog.Warn("kvitui: a busy button has no BusyText saying what it is doing", "button", b.Text)
		}
	}
	return plainWords(b.label())
}

// accessWords are the button's words for its access key: none while busy,
// for OK, Cancel and Close, which Enter and Escape press, or for a Verbatim
// button whose letter the app did not choose.
func (b *Button) accessWords() string {
	words := b.label()
	plain, key, _ := AccessText(words)
	if b.Busy || noAccessKey[plain] || (b.Verbatim && key == 0) {
		return ""
	}
	return words
}

// accessPress presses the button, as its access key does.
func (b *Button) accessPress() {
	if b.Enabled() {
		b.fire()
	}
}

// symbol is the meaning name of the symbol before the words, or "".
func (b *Button) symbol() string {
	if b.Symbol == "" && b.Command != nil {
		return b.Command.SymbolName()
	}
	return b.Symbol
}

func (b *Button) fill(t tokens.Tokens) palette.Color {
	if b.Danger {
		return t.Danger
	}
	return t.Accent
}

func (b *Button) foreground(t tokens.Tokens) palette.Color {
	if s, ok := b.ui.systemLook(); ok {
		return b.lookForeground(s)
	}
	switch {
	case !b.Enabled():
		return t.TextDisabled
	case b.Form == ButtonPrimary:
		return tokens.LabelOn(b.fill(t))
	case b.Danger:
		return t.Danger
	}
	return t.TextPrimary
}

func (b *Button) layout() *text.Layout {
	ui := b.ui
	st := ui.controlWords(b.foreground(ui.Theme.Tokens()))
	if b.tool && ui.Look() == LookWindows {
		st = ui.Type(RoleCaption, text.Regular, b.foreground(ui.Theme.Tokens())) // AppBarButtonLabelFontSize
	}
	return ui.Fonts.Layout(ui.accessSpans(b.AsPanel(), b.Words(), st), text.Options{})
}

// content is the width and height of the symbol and the words, a near space
// apart.
func (b *Button) content() (width, height float32, l *text.Layout) {
	b.sync()
	l = b.layout()
	width, height = l.Size()
	icon, gap := b.iconSize()
	if b.symbol() != "" {
		width += icon + gap
		height = max(height, icon)
	}
	if b.trailing != "" {
		arrow, arrowGap := b.trailingSize()
		width += arrow + arrowGap
	}
	return width, height, l
}

// trailingSize is the size of the symbol after the words, a menu button's
// down-arrow, and the space before it: a symbol's size and gap in Kvit's own
// look, and the system's smaller arrow in a system look.
func (b *Button) trailingSize() (size, gap float32) {
	if s, ok := b.ui.systemLook(); ok {
		return s.px(s.m.MenuArrow), s.px(s.m.MenuArrowGap)
	}
	return b.iconSize()
}

// arrowInk is the colour of a down-arrow on the button or on a part joined
// to it: the words' colour, except in a system look on a ground that is not
// the accent, where it is the secondary text colour, as Windows draws the
// arrows of its drop-down and split buttons.
func (b *Button) arrowInk() palette.Color {
	t := b.ui.Theme.Tokens()
	if _, ok := b.ui.systemLook(); ok && !b.onAccent() && b.Enabled() {
		return t.TextSecondary
	}
	return b.foreground(t)
}

// iconSize is the size of a symbol on the button, and the space between it
// and the words.
func (b *Button) iconSize() (size, gap float32) {
	if s, ok := b.ui.systemLook(); ok {
		if b.tool {
			return s.px(s.m.SymbolSize), s.px(s.m.IconGap)
		}
		return s.px(s.m.IconSize), s.px(s.m.IconGap)
	}
	m := b.ui.Interface
	return float32(m.IconSizeSmall()), float32(m.SpaceNear())
}

func (b *Button) sizes(geom.Size) (minSize, prefSize, maxSize geom.Size) {
	m := b.ui.Interface
	w, h, _ := b.content()
	pad, tall := float32(m.SpaceLoose()), b.ui.controlHeight()
	if s, ok := b.ui.systemLook(); ok {
		pad = s.px(s.m.ButtonPadding)
		if b.tool {
			pad, tall = s.px(s.m.ToolPadding), s.px(s.m.ToolHeight)
		}
	}
	size := geom.NewSize(w+2*pad, max(tall, h))
	return size, size, size
}

// ground is the fill under a part of the button's form, or false for none:
// the button itself, or a part fused to it, pressed or under the pointer, in
// the button's form, danger and enabled state.
func (b *Button) ground(t tokens.Tokens, pressed, hovered, checked bool) (palette.Color, bool) {
	primary := b.Form == ButtonPrimary
	switch {
	case !b.Enabled():
		return t.ChipBackground, primary
	case primary && pressed:
		return b.fill(t).Darker(1.15), true
	case primary && hovered:
		return tokens.HoverFill(b.fill(t)), true
	case primary:
		return b.fill(t), true
	case pressed, checked:
		return t.SelectionTint, true
	case hovered:
		return t.HoverTint, true
	case b.Form == ButtonQuiet:
		return t.ChipBackground, true
	}
	return palette.Color{}, false
}

// groundTint is ground as a tint, which draws nothing where there is none.
func (b *Button) groundTint(t tokens.Tokens, pressed, hovered, checked bool) tokens.Tint {
	if ground, ok := b.ground(t, pressed, hovered, checked); ok {
		return tokens.Solid(ground)
	}
	return tokens.Tint{}
}

// edge is the colour of the button's outline, or false for none: a primary
// button has its fill instead, and a flat one has none unless it is on.
func (b *Button) edge(t tokens.Tokens) (palette.Color, bool) {
	if b.Form == ButtonPrimary || (b.Form == ButtonFlat && !b.Checked) {
		return palette.Color{}, false
	}
	switch {
	case !b.Enabled():
		return t.Border, true
	case b.Checked:
		return t.Accent, true
	case b.Danger:
		return t.Danger, true
	case b.Form == ButtonQuiet:
		return t.Border, true
	}
	return t.BorderStrong, true
}

// shape is the box the button's ground and outline are drawn in: its own,
// reaching past a fused right side by the corner radius, so the panel's clip
// squares the corners there and cuts the outline open.
func (b *Button) shape(r geom.Rect, radius float32) geom.Rect {
	if b.fusedRight {
		r.Width += radius
	}
	return r
}

// fusedArrow is the size of the down-arrow on a part fused to a button's
// right side: smaller than a symbol beside words, since it only marks the
// part as opening a list.
var fusedArrow = Px(10)

// fusedArrowSize is the size of the down-arrow on a part fused to the
// button: fusedArrow in Kvit's own look, and the system's arrow in a system
// look.
func (b *Button) fusedArrowSize() float32 {
	if s, ok := b.ui.systemLook(); ok {
		return s.px(s.m.MenuArrow)
	}
	return float32(fusedArrow.Of(b.ui))
}

// drawFusedPart draws the ground and outline of a part fused to the
// button's right side, as a ChoiceButton's choice and a SplitButton's arrow
// are, whose box is r: the button's ground for the part's own press and
// hover, the button's outline around both, open on the left, and the line
// between the two along the part's left edge. own is the part, and changing its
// ground as it changes.
func (b *Button) drawFusedPart(gc *unison.Canvas, r geom.Rect, own *control, changing *fade) {
	pressed, hovered := own.pressed, own.hovered
	// unison draws a panel's children last first, so the part is drawn
	// before the button and reads the button's command itself.
	b.sync()
	ui, t, m := b.ui, b.ui.Theme.Tokens(), b.ui.Interface
	p := painterFor(gc, ui)
	if s, ok := ui.systemLook(); ok {
		b.drawLookPart(p, s, r, pressed, hovered)
		return
	}
	radius := float32(m.RadiusControl())
	hairline := float32(m.Hairline())
	// Drawn past the left side by the corner radius, where the panel's clip
	// squares the corners and cuts the outline open.
	shape := r
	shape.X -= radius
	shape.Width += radius
	st := own.grounding(false)
	st.enabled = b.Enabled()
	p.roundGround(shape, radius, changing.to(ui, own.AsPanel(), st, b.groundTint(t, pressed, hovered, false)))
	line, share := t.Border, float32(1)
	if edge, ok := b.edge(t); ok {
		line = edge
		p.outline(shape, radius, hairline, line)
	} else if b.Form == ButtonPrimary && b.Enabled() {
		// A filled pair has no outline: the line between the parts is the
		// ink of the words on the fill, at a fifth of its strength, which
		// parts the two without cutting across the fill. The high-contrast
		// theme keeps it at full strength, since its edges are there to be
		// seen.
		line = b.foreground(t)
		if ui.Theme.ResolvedTheme() != tokens.HighContrast {
			share = 0.2
		}
	}
	// From inside the outline's top edge to inside its bottom one, so the
	// line meets the outline rather than poking past it, wherever the
	// pixels round.
	p.fillTint(geom.NewRect(r.X, r.Y+hairline, hairline, r.Height-2*hairline), line, share)
}

func (b *Button) draw(gc *unison.Canvas, _ geom.Rect) {
	b.sync()
	ui, t, m := b.ui, b.ui.Theme.Tokens(), b.ui.Interface
	p := painterFor(gc, ui)
	r := b.ContentRect(false)
	if s, ok := ui.systemLook(); ok {
		radius := s.px(s.m.Radius)
		f := b.lookFace(s, b.pressed, b.hovered)
		// Windows changes the ground of a split button at once.
		if !b.fusedRight {
			f.fill = b.fade.to(ui, b.AsPanel(), b.grounding(b.Checked), f.fill)
		}
		s.drawFace(p, b.shape(r, radius), radius, f)
		b.drawContent(gc, s.bezel(r))
		return
	}
	radius := float32(m.RadiusControl())
	shape := b.shape(r, radius)
	p.roundGround(shape, radius,
		b.fade.to(ui, b.AsPanel(), b.grounding(b.Checked), b.groundTint(t, b.pressed, b.hovered, b.Checked)))
	if edge, ok := b.edge(t); ok {
		p.outline(shape, radius, float32(m.Hairline()), edge)
	}
	b.drawContent(gc, r)
}

// drawContent draws the symbol, the words and the trailing symbol, centred
// in r.
func (b *Button) drawContent(gc *unison.Canvas, r geom.Rect) {
	ui, t := b.ui, b.ui.Theme.Tokens()
	icon, gap := b.iconSize()
	w, _, l := b.content()
	x := r.X + (r.Width-w)/2
	if symbol := b.symbol(); symbol != "" {
		if g, ok := icons.Glyph(symbol); ok {
			drawGlyph(gc, ui, g, icon, b.foreground(t), geom.NewRect(x, r.Y+(r.Height-icon)/2, icon, icon))
		}
		x += icon + gap
	}
	lw, h := l.Size()
	l.Draw(gc, x, r.Y+(r.Height-h)/2)
	if b.trailing != "" {
		if g, ok := icons.Glyph(b.trailing); ok {
			arrow, arrowGap := b.trailingSize()
			drawGlyph(gc, ui, g, arrow, b.arrowInk(), geom.NewRect(x+lw+arrowGap, r.Y+(r.Height-arrow)/2, arrow, arrow))
		}
	}
}

// onAccent reports whether the button is filled with the accent in a system
// look: a primary button, and one that is on, as Windows draws a toggle
// button that is on.
func (b *Button) onAccent() bool { return b.Form == ButtonPrimary || (b.Checked && !b.litTool()) }

// litTool reports whether the button is on and on a toolbar of the Mac's,
// which marks it by a grey ground, since no button there has a colour of its
// own.
func (b *Button) litTool() bool {
	if !b.tool || !b.Checked {
		return false
	}
	l, ok := b.ui.systemLook()
	return ok && l.c.Lit.Shown()
}

// lookFill is the button's ground in a system look, or a tint that draws
// nothing: the accent for a primary button, the system's red for a primary
// danger one, none at rest for a flat one, and the control fill for the
// rest, each in its pressed, hovered or disabled state.
func (b *Button) lookFill(s systemLook, pressed, hovered bool) tokens.Tint {
	c := s.c
	switch {
	case b.litTool():
		return c.Lit
	case b.onAccent() && !b.Enabled():
		return c.AccentDisabled
	case b.onAccent() && b.Danger && pressed:
		return tokens.Tint{Color: c.Critical.Color.Darker(1.15), Share: c.Critical.Share}
	case b.onAccent() && b.Danger && hovered:
		return c.Critical.At(c.AccentHover.Share / c.Accent.Share)
	case b.onAccent() && b.Danger:
		return c.Critical
	case b.onAccent() && pressed:
		return c.AccentPressed
	case b.onAccent() && hovered:
		return c.AccentHover
	case b.onAccent():
		return c.Accent
	case b.Form == ButtonFlat && !b.Enabled():
		return tokens.Tint{}
	case b.Form == ButtonFlat && pressed:
		return c.SubtlePressed
	case b.Form == ButtonFlat && hovered:
		return c.SubtleHover
	case b.Form == ButtonFlat:
		return tokens.Tint{}
	case !b.Enabled():
		return c.FillDisabled
	case pressed:
		return c.FillPressed
	case hovered:
		return c.FillHover
	}
	return c.Fill
}

// lookFace is how the button's ground and outline are drawn in a system
// look. Windows draws an outline with a darker bottom edge (a lighter top
// one on dark) at rest and a plain outline while pressed or disabled; a
// filled button has an outline of its own and none while pressed or
// disabled; a flat one has none. The Mac draws a shadow under a button that
// can be pressed.
func (b *Button) lookFace(s systemLook, pressed, hovered bool) face {
	c := s.c
	f := face{fill: b.lookFill(s, pressed, hovered)}
	switch {
	case b.Form == ButtonFlat && (!b.Checked || b.tool):
	case !b.Enabled():
		if !b.onAccent() {
			f.stroke = c.Stroke
		}
	case b.onAccent():
		f.shadow = c.Shadow
		if !pressed {
			f.stroke, f.edge = c.StrokeOnAccent, c.StrokeOnAccentEdge
		}
	default:
		f.shadow = c.Shadow
		f.stroke = c.Stroke
		if !pressed {
			f.edge, f.edgeTop = c.StrokeEdge, c.EdgeTop
		}
	}
	return f
}

// lookForeground is the colour of the button's words and symbols in a
// system look: the look's colour for words on the accent, and the theme's
// text colours on any other ground, with the system's red for a danger
// button. Windows dims the words of a button while it is pressed.
func (b *Button) lookForeground(s systemLook) palette.Color {
	t := s.t
	if b.onAccent() {
		ground := s.solid(b.lookFill(s, b.pressed, b.hovered))
		switch {
		case !b.Enabled():
			return s.c.OnAccentDisabled.Over(ground)
		case b.Danger:
			return tokens.LabelOn(ground)
		case b.pressed:
			return s.c.OnAccentPressed.Over(ground)
		}
		return s.c.OnAccent.Over(ground)
	}
	switch {
	case !b.Enabled():
		return t.TextDisabled
	case b.litTool():
		return s.litInk()
	case b.Danger:
		return s.solid(s.c.Critical)
	case b.pressed && s.look == LookWindows:
		return t.TextSecondary
	}
	return t.TextPrimary
}

// drawLookPart draws a part fused to the button's right side in a system
// look, whose box is r: the button's face for the part's own press and
// hover, open on the left, and the line between the two along the part's
// left edge.
func (b *Button) drawLookPart(p painter, s systemLook, r geom.Rect, pressed, hovered bool) {
	radius := s.px(s.m.Radius)
	shape := r
	shape.X -= radius
	shape.Width += radius
	s.drawFace(p, shape, radius, b.lookFace(s, pressed, hovered))
	line := s.c.Stroke
	switch {
	case b.onAccent() && b.Enabled():
		line = s.c.OnAccent.At(0.2)
	case !line.Shown():
		line = s.c.StrongStroke
	}
	hairline := float32(b.ui.Interface.Hairline())
	bezel := s.bezel(r)
	p.fillTint(geom.NewRect(r.X, bezel.Y+hairline, hairline, bezel.Height-2*hairline), line.Color, float32(line.Share))
}

// ProvideAccessibility describes the button by its words, what it is doing
// when busy, its explanation, and its checked state when it has one.
func (b *Button) ProvideAccessibility(bl *unison.AccessibilityBuilder) {
	n := bl.Node()
	if n.Role == role.Auto {
		n.Role = role.Button
	}
	b.sync()
	n.Name = b.Words()
	n.Description = b.Explanation
	if b.Command != nil && b.Explanation == "" {
		n.Description = b.Command.Explanation
	}
	if b.Checkable || b.Checked || (b.Command != nil && b.Command.Checked != nil) {
		n.HasCheck = true
		n.Checked = check.Off
		if b.Checked {
			n.Checked = check.On
		}
	}
	if b.Enabled() {
		n.Actions = n.Actions.With(accessibility.Press)
	}
}

// PerformAccessibilityAction presses the button for a screen reader.
func (b *Button) PerformAccessibilityAction(req accessibility.ActionRequest) bool {
	if req.Action != accessibility.Press || !b.Enabled() {
		return false
	}
	b.click()
	return true
}
