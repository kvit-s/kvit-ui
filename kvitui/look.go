package kvitui

import (
	"math"
	"runtime"
	"strconv"

	"github.com/kvit-s/kvit-ui/kvitui/icons"
	"github.com/kvit-s/kvit-ui/kvitui/palette"
	"github.com/kvit-s/kvit-ui/kvitui/platform"
	"github.com/kvit-s/kvit-ui/kvitui/text"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/paintstyle"
	"github.com/richardwilkes/unison/enums/pathop"
)

// Look is how the components are drawn: in Kvit's own look, or in the look
// of a system, as Windows 11 or macOS draws its own controls. It is beside
// the Form, which says whose conventions the app follows; the look changes
// how a control is drawn and never what it does or says. docs/system-look-plan.md
// says what a look changes and what stays the theme's.
//
// Kvit's own look is the default, and an app that does not choose draws as
// it always has. In a system look all text takes the system's font and type
// ramp, and the button, the text field and the fields built on it, the switch,
// the check box, the radio button, the select, the segmented control, the
// menu, split and choice buttons, the slider, the stepper, the progress bar,
// the progress ring, the menu, the menu bar, the tooltip, the popover, the
// hint, the hover card, the teaching tip, the rows of a list, a table, a
// tree, the dual list and the sidebar, the tab, the symbol button, the toolbar,
// the header, the status bar, the breadcrumb, the panes of a settings window,
// the scroll bar, the card, the panel, the floating view, the dialog, the toast
// and the notice are drawn as the system draws them. The window's grounds are
// the system's too, in the light and the dark theme. Every other component
// keeps Kvit's own shapes on them, in the system's accent colour and with its
// focus ring.
type Look int

const (
	// LookKvit is Kvit's own look.
	LookKvit Look = iota
	// LookWindows is Windows 11's look, as WinUI 3 draws its controls.
	LookWindows
	// LookMac is the Mac's look, as AppKit draws its controls.
	LookMac
)

// String is the look's name as the gallery shows it.
func (l Look) String() string {
	switch l {
	case LookWindows:
		return "Windows"
	case LookMac:
		return "macOS"
	}
	return "Kvit"
}

// SystemLook is the look of the system the app runs on: Windows' on Windows
// and the Mac's on a Mac. Linux uses Kvit's own look because Linux
// desktops have no single system look (docs/system-look-plan.md, L-1).
func SystemLook() Look {
	switch runtime.GOOS {
	case "windows":
		return LookWindows
	case "darwin":
		return LookMac
	}
	return LookKvit
}

// Look is the look the app's windows are drawn in now. Components read it at
// layout and draw time, as they read colours and sizes.
func (u *UI) Look() Look { return u.look }

// SetLook draws the app's windows in a look, and lays them out and draws them
// again. An app that wants the system's look sets SystemLook(); tests and the
// gallery set any look on any system. A look the reader chose in the app's
// settings (NewLookSetting) wins over it, and the app's is then the one drawn
// until they have chosen.
func (u *UI) SetLook(l Look) {
	u.appLook = l
	u.applyLook()
}

// applyLook draws the windows in the look wanted now, where that is another
// than they are drawn in.
func (u *UI) applyLook() {
	l := u.wantedLook()
	if l == u.look {
		return
	}
	u.look = l
	// The theme takes the look's grounds and its accent, which lays the
	// windows out and draws them again.
	surfaces := tokens.WindowsSurfaces
	switch l {
	case LookMac:
		surfaces = tokens.MacSurfaces
	case LookKvit:
		u.Theme.SetLook(nil)
		return
	}
	u.Theme.SetLook(func(resolved string, t tokens.Tokens) tokens.Tokens {
		t = surfaces(resolved, t)
		return t.WithAccentOf(resolved, u.lookColors(resolved, t))
	})
}

// systemLook is a system look's values in the current theme and interface
// size.
type systemLook struct {
	ui   *UI
	look Look
	m    tokens.LookMetrics
	c    tokens.LookColors
	t    tokens.Tokens
	// theme is the theme drawn, the one the desktop asks for where the
	// reader chose to follow it.
	theme string
}

// systemLook returns the system look's values, or false in Kvit's own look.
func (u *UI) systemLook() (systemLook, bool) {
	m, ok := u.lookMetrics()
	if !ok {
		return systemLook{}, false
	}
	t := u.Theme.Tokens()
	resolved := u.Theme.ResolvedTheme()
	return systemLook{ui: u, look: u.look, m: m, c: u.lookColors(resolved, t), t: t, theme: resolved}, true
}

// lookColors are the system look's colours in a theme, with the accent the
// desktop is set to, as the system fills a control with it in that theme
// (L-4). The high-contrast theme keeps its own colours.
func (u *UI) lookColors(resolved string, t tokens.Tokens) tokens.LookColors {
	c := tokens.WindowsColors(resolved, t)
	if u.look == LookMac {
		c = tokens.MacColors(resolved, t)
	}
	if u.Appearance == nil || resolved == tokens.HighContrast {
		return c
	}
	a := u.Appearance.Accent()
	if !a.Known {
		return c
	}
	colour := func(v platform.RGB) palette.Color { return palette.RGB8(v.R, v.G, v.B) }
	fill, words := a.Light, a.LightWords
	if resolved == tokens.Dark {
		fill, words = a.Dark, a.DarkWords
	}
	accent := tokens.LookAccent{Fill: colour(fill)}
	if a.Shades {
		accent.Words, accent.Lit = tokens.Solid(colour(words)), tokens.Solid(colour(a.Lit))
	}
	return c.WithAccent(accent, u.look == LookWindows)
}

// lookMetrics returns the system look's sizes, or false in Kvit's own look.
// It is what text asks, which is drawn often, so it reads no colours.
func (u *UI) lookMetrics() (tokens.LookMetrics, bool) {
	switch u.look {
	case LookWindows:
		return tokens.WindowsMetrics(), true
	case LookMac:
		return tokens.MacMetrics(), true
	}
	return tokens.LookMetrics{}, false
}

// px is a size of the look's, at the current interface size.
func (s systemLook) px(v int) float32 { return float32(s.ui.Interface.Px(v)) }

// lookPx is one of a system look's sizes, at the current interface size, and
// nothing in Kvit's own look.
func (u *UI) lookPx(size func(tokens.LookMetrics) int) float32 {
	if m, ok := u.lookMetrics(); ok {
		return float32(u.Interface.Px(size(m)))
	}
	return 0
}

// lookOr is a Measure that is one of the look's sizes in a system look, and
// own in Kvit's own look.
func (u *UI) lookOr(size func(tokens.LookMetrics) int, own Measure) Measure {
	return func(m *tokens.Interface) int {
		if l, ok := u.lookMetrics(); ok {
			return m.Px(size(l))
		}
		return own(m)
	}
}

// ChromeFamily is the font family the interface's text is set in: the one
// the reader chose, which stays their choice in any look; otherwise the
// system's font in a system look, and the desktop's own interface face ("")
// in Kvit's own look.
func (u *UI) ChromeFamily() string {
	if f := u.Interface.FontFamily(); f != "" {
		return f
	}
	if m, ok := u.lookMetrics(); ok {
		return m.Family
	}
	return ""
}

// familyFor is the family the interface's text is set in at a weight,
// upright or italic: ChromeFamily, except that in a look whose font is a
// variable font drawn only at its default instance, regular and upright
// (the Windows look's Segoe UI Variable), text in any other weight or in
// italic takes the look's StaticFamily. A family the reader chose is theirs
// at every weight.
func (u *UI) familyFor(weight int, italic bool) string {
	if u.Interface.FontFamily() == "" {
		if m, ok := u.lookMetrics(); ok && m.StaticFamily != "" && (italic || (weight != 0 && weight != text.Regular)) {
			return m.StaticFamily
		}
	}
	return u.ChromeFamily()
}

// lookType is a type role's text style in a system look's ramp.
func lookType(m tokens.LookMetrics, r TypeRole) tokens.LookType {
	switch r {
	case RoleCaption:
		return m.Type.Caption
	case RoleSmall:
		return m.Type.Small
	case RoleStrong:
		return m.Type.Strong
	case RoleTitle:
		return m.Type.Title
	case RoleHeadline:
		return m.Type.Headline
	case RoleDisplay:
		return m.Type.Display
	}
	return m.Type.Body
}

// Type is the style of a run of the interface's text in a type role, in a
// weight and a colour. In Kvit's own look it is the role's size in the
// chrome's family, as Chrome gives it. In a system look it is the system's
// text style for the role (docs/system-look-plan.md has the table): the
// system's font and size, and a weight no lighter than the style's own, so
// the strong role, which a system sets at the body's size, is still told
// from the body by its weight. It is no heavier than the look's heaviest
// weight either: Windows' type ramp has no bold, so bold is semibold there.
func (u *UI) Type(r TypeRole, weight int, color palette.Color) text.Style {
	m, ok := u.lookMetrics()
	if !ok {
		return u.Chrome(u.Size(r), weight, color)
	}
	lt := lookType(m, r)
	return u.Chrome(u.Interface.Px(lt.Size), min(max(weight, lt.Weight), m.Type.MaxWeight), color)
}

// InterfaceSizeShown is the interface size as the reader is shown it: in
// pixels in Kvit's own look ("12", "px"), where it is the body text's size,
// and in a system look as a percentage of the system's own sizes ("100",
// "%"), where the body text is the system's size at 12 and so no longer the
// interface size (docs/system-look-plan.md, L-6).
func (u *UI) InterfaceSizeShown(size int) (number, unit string) {
	if u.look == LookKvit {
		return strconv.Itoa(size), "px"
	}
	return strconv.Itoa(int(math.Round(float64(size) * 100 / tokens.DefaultInterfaceSize))), "%"
}

// solid is the colour a tint makes over the window's ground, for words and
// symbols, which are drawn in one colour.
func (s systemLook) solid(t tokens.Tint) palette.Color { return t.Over(s.t.WindowBackground) }

// controlWords is the style of the words on a button or a switch, and of what
// is typed in a field: the body role, in the look's font and size.
func (u *UI) controlWords(ink palette.Color) text.Style {
	return u.Type(RoleBody, text.Regular, ink)
}

// controlHeight is the height of a button and a text field in the look.
func (u *UI) controlHeight() float32 {
	if s, ok := u.systemLook(); ok {
		return s.px(s.m.ControlHeight)
	}
	return float32(u.Interface.ControlHeight())
}

// face is how a control's ground and outline are drawn in a system look.
type face struct {
	fill, stroke tokens.Tint
	// edge is the line along one edge drawn in another colour, at the top
	// when edgeTop is set and at the bottom otherwise.
	edge    tokens.Tint
	edgeTop bool
	// shadow is drawn under the control, a look's Shadow pixels lower.
	shadow tokens.Tint
}

// drawFace draws a control's ground and outline in r: the shadow, the
// ground, the outline a hairline wide, and the edge line, kept inside the
// rounded shape so it follows the corners. A look with a shadow draws the
// control that much shorter, with the shadow showing under it.
func (s systemLook) drawFace(p painter, r geom.Rect, radius float32, f face) {
	if s.m.Shadow > 0 {
		r.Height -= s.px(s.m.Shadow)
		if f.shadow.Shown() {
			below := r
			below.Y += s.px(s.m.Shadow)
			p.roundTint(below, radius, f.shadow.Color, float32(f.shadow.Share))
		}
	}
	if f.fill.Shown() {
		p.roundTint(r, radius, f.fill.Color, float32(f.fill.Share))
	}
	hairline := float32(s.ui.Interface.Hairline())
	if f.stroke.Shown() {
		p.outlineTint(r, radius, hairline, f.stroke)
	}
	if f.edge.Shown() {
		line := geom.NewRect(r.X, r.Bottom()-hairline, r.Width, hairline)
		if f.edgeTop {
			line.Y = r.Y
		}
		s.inShape(p.gc, r, radius, func() { p.fillTint(line, f.edge.Color, float32(f.edge.Share)) })
	}
}

// bezel is the part of r a control's ground is drawn in: all of it, less the
// shadow under it in a look that has one.
func (s systemLook) bezel(r geom.Rect) geom.Rect {
	r.Height -= s.px(s.m.Shadow)
	return r
}

// inShape runs draw clipped to a rounded rectangle.
func (s systemLook) inShape(gc *unison.Canvas, r geom.Rect, radius float32, draw func()) {
	path := unison.NewPath()
	path.RoundedRect(r, geom.NewSize(radius, radius))
	gc.Save()
	gc.ClipPath(path, pathop.Intersect, true)
	draw()
	gc.Restore()
}

// ringReach is how far the look's focus ring reaches outside the control.
func (s systemLook) ringReach() float32 { return s.px(s.m.FocusOuter + s.m.FocusInner) }

// drawRing draws the look's focus ring around box, a control's own box whose
// corners have the given radius: the inner stroke against the control's
// edge, and the outer one outside it.
func (s systemLook) drawRing(gc *unison.Canvas, box geom.Rect, radius float32) {
	stroke := func(r geom.Rect, rad, width float32, t tokens.Tint) {
		paint := Color(t.Color).SetAlphaIntensity(float32(t.Share)).Paint(gc, r, paintstyle.Stroke)
		paint.SetStrokeWidth(width)
		gc.DrawRoundedRect(r, geom.NewSize(rad, rad), paint)
	}
	inner, outer := s.px(s.m.FocusInner), s.px(s.m.FocusOuter)
	if s.m.FocusInner > 0 && s.c.FocusInner.Shown() {
		stroke(box.Inset(geom.NewUniformInsets(-inner/2)), radius+inner/2, inner, s.c.FocusInner)
	} else {
		inner = 0
	}
	grow := inner + outer/2
	stroke(box.Inset(geom.NewUniformInsets(-grow)), radius+grow, outer, s.c.FocusOuter)
}

// outlineTint strokes a rounded rectangle whose outer edge is r, in a tint.
func (p painter) outlineTint(r geom.Rect, radius, width float32, t tokens.Tint) {
	paint := Color(t.Color).SetAlphaIntensity(float32(t.Share)).Paint(p.gc, r, paintstyle.Stroke)
	paint.SetStrokeWidth(width)
	inner := max(0, radius-width/2)
	p.gc.DrawRoundedRect(r.Inset(geom.NewUniformInsets(width/2)), geom.NewSize(inner, inner), paint)
}

// boxTints are the ground, outline and mark of a check box or a radio
// button in a state, as the system draws them: the accent and the colour of
// words on it while ticked or chosen, the box's own colours while not.
// WinUI outlines a ticked box in its fill, which is drawn here as no
// outline. The mark of a box that is not on is the dot Windows shows in a
// radio button while it is pressed.
func (s systemLook) boxTints(st boxState) (fill, stroke, mark tokens.Tint) {
	c := s.c
	on := st.on || st.partial
	switch {
	case on && !st.enabled:
		return c.BoxOnDisabled, c.BoxStrokeDisabled, c.MarkOnDisabled
	case on && st.pressed:
		return c.AccentPressed, tokens.Tint{}, c.OnAccentPressed
	case on && st.hovered:
		return c.AccentHover, tokens.Tint{}, c.OnAccent
	case on:
		return c.Accent, tokens.Tint{}, c.OnAccent
	case !st.enabled:
		return c.BoxOffDisabled, c.BoxStrokeDisabled, tokens.Tint{}
	case st.pressed:
		return c.BoxOffPressed, c.BoxStrokePressed, c.OnAccent
	case st.hovered:
		return c.BoxOffHover, c.BoxStroke, tokens.Tint{}
	}
	return c.BoxOff, c.BoxStroke, tokens.Tint{}
}

// drawBox draws the ground and outline of a check box or radio button in r,
// with the look's shadow a hairline under it, fainter while it cannot be
// pressed.
func (s systemLook) drawBox(p painter, r geom.Rect, radius float32, fill, stroke tokens.Tint, enabled bool) {
	hairline := float32(s.ui.Interface.Hairline())
	if shadow := s.c.Shadow; shadow.Shown() {
		if !enabled {
			shadow = shadow.At(0.5)
		}
		below := r
		below.Y += hairline
		p.roundTint(below, radius, shadow.Color, float32(shadow.Share))
	}
	if fill.Shown() {
		p.roundTint(r, radius, fill.Color, float32(fill.Share))
	}
	if stroke.Shown() {
		p.outlineTint(r, radius, hairline, stroke)
	}
}

// drawCheckBox draws the system's check box in r: ticked or dashed in the
// colour of words on the accent while on.
func (s systemLook) drawCheckBox(p painter, r geom.Rect, st boxState) {
	fill, stroke, mark := s.boxTints(st)
	s.drawBox(p, r, s.px(s.m.CheckRadius), fill, stroke, st.enabled)
	if !(st.on || st.partial) || !mark.Shown() {
		return
	}
	symbol := "check"
	if st.partial {
		symbol = "minus"
	}
	if g, ok := icons.Glyph(symbol); ok {
		// A glyph is drawn in one colour: the mark's tint over the fill.
		ink := mark.Over(fill.Over(s.t.WindowBackground))
		drawGlyph(p.gc, s.ui, g, s.px(s.m.CheckGlyph), ink, r)
	}
}

// drawRadio draws the system's radio button in r: a circle, filled with the
// accent and holding a dot while chosen. Windows grows the dot under the
// pointer and shrinks it while pressed, and shows a dot in a radio button
// that is not chosen while it is pressed.
func (s systemLook) drawRadio(p painter, r geom.Rect, st boxState) {
	fill, stroke, mark := s.boxTints(st)
	s.drawBox(p, r, r.Width/2, fill, stroke, st.enabled)
	m := s.m
	dot := 0
	switch {
	case st.on && st.enabled && st.pressed:
		dot = m.DotPressed
	case st.on && st.enabled && st.hovered:
		dot = m.DotHover
	case st.on:
		dot = m.Dot
	case st.enabled && st.pressed:
		dot = m.PressDot
	}
	if dot == 0 || !mark.Shown() {
		return
	}
	d := s.px(dot)
	k := geom.NewRect(r.X+(r.Width-d)/2, r.Y+(r.Height-d)/2, d, d)
	p.roundTint(k, d/2, mark.Color, float32(mark.Share))
}

// sliderAccent is the accent in a slider in a state: the track up to the
// thumb, and the dot in the thumb.
func (s systemLook) sliderAccent(enabled, pressed, hovered bool) tokens.Tint {
	switch {
	case !enabled:
		return s.c.TrackOnDisabled
	case pressed:
		return s.c.AccentPressed
	case hovered:
		return s.c.AccentHover
	}
	return s.c.Accent
}

// drawThumb draws a slider's thumb, r being the part of the track it takes: a
// solid disc with a control's outline. Windows draws a dot of the accent in
// it, dot wide; the Mac draws a shadow under it, as under a switch's knob.
func (s systemLook) drawThumb(p painter, r geom.Rect, enabled, pressed, hovered bool, dot float32) {
	c, m := s.c, s.m
	hairline := float32(s.ui.Interface.Hairline())
	disc := r.Inset(geom.NewUniformInsets(-s.px(m.ThumbReach)))
	radius := disc.Width / 2
	if shadow := c.KnobShadow; shadow.Shown() {
		if !enabled {
			shadow = shadow.At(0.5)
		}
		below := disc
		below.Y += hairline
		p.roundTint(below, radius, shadow.Color, float32(shadow.Share))
	}
	ground := c.Thumb
	switch {
	case !enabled:
		ground = c.ThumbDisabled
	case pressed:
		ground = c.ThumbPressed
	}
	p.roundTint(disc, radius, ground.Color, float32(ground.Share))
	if c.Stroke.Shown() {
		p.outlineTint(disc, radius, hairline, c.Stroke)
	}
	if c.StrokeEdge.Shown() {
		line := geom.NewRect(disc.X, disc.Bottom()-hairline, disc.Width, hairline)
		if c.EdgeTop {
			line.Y = disc.Y
		}
		s.inShape(p.gc, disc, radius, func() { p.fillTint(line, c.StrokeEdge.Color, float32(c.StrokeEdge.Share)) })
	}
	if dot == 0 {
		return
	}
	mark := s.sliderAccent(enabled, pressed, hovered)
	p.roundTint(geom.NewRect(disc.X+(disc.Width-dot)/2, disc.Y+(disc.Height-dot)/2, dot, dot), dot/2, mark.Color, float32(mark.Share))
}

// stepGround is the ground of a stepper's up or down button under the pointer
// and while pressed. The Mac's shows nothing under the pointer.
func (s systemLook) stepGround(enabled, pressed, hovered bool) tokens.Tint {
	return s.subtle(enabled, pressed, hovered && !s.m.StepStacked)
}

// drawStep draws a stepper's up or down button, b being the box of the
// control it is part of, in the button's own coordinates r: its ground and its
// arrow. On Windows each button has rounded corners of its own; on the Mac it
// is half of one button, whose corners and outline it keeps to.
func (s systemLook) drawStep(p painter, r, b geom.Rect, ground tokens.Tint, symbol string, enabled, pressed bool) {
	t := s.t
	ink := t.TextSecondary
	if s.m.StepStacked {
		ink = t.TextPrimary
	}
	switch {
	case !enabled:
		ink = t.TextDisabled
	case pressed && !s.m.StepStacked:
		ink = t.TextMuted
	}
	if ground.Shown() {
		radius := s.px(s.m.Radius)
		if s.m.StepStacked {
			hairline := float32(s.ui.Interface.Hairline())
			s.inShape(p.gc, b.Inset(geom.NewUniformInsets(hairline)), radius-hairline, func() {
				p.fillTint(r, ground.Color, float32(ground.Share))
			})
		} else {
			p.roundTint(r, radius, ground.Color, float32(ground.Share))
		}
	}
	if g, ok := icons.Glyph(symbol); ok {
		drawGlyph(p.gc, s.ui, g, s.px(s.m.StepGlyph), ink, r)
	}
}

// caution is the colour of work that is paused: the system's own, or the
// theme's warning colour in a look that has none.
func (s systemLook) caution() palette.Color {
	if s.c.Caution.Shown() {
		return s.solid(s.c.Caution)
	}
	return s.t.Warning
}

// aroundWords is the box a focus ring goes round where it takes in a check
// box's or radio button's words, as Windows draws it: from the box's
// leading edge to the words' end, each side reaching the look's
// CheckRingSide further, over the control's whole height (row).
func (s systemLook) aroundWords(box geom.Rect, end float32, row geom.Rect) geom.Rect {
	side := s.px(s.m.CheckRingSide)
	return geom.NewRect(box.X-side, row.Y, end-box.X+2*side, row.Height)
}

// drawFieldButton draws a button inside a text field's end in a system look,
// such as the clear button, in r, the part of the field it takes. Windows
// draws the symbol over a ground that shows under the pointer and while
// pressed, kept FieldButtonInset from the field's top and bottom, and from
// its end where end is set. The Mac draws a round button: a circle in a
// faint text colour with the symbol in the window's colour on it.
func (s systemLook) drawFieldButton(p painter, r geom.Rect, symbol string, hovered, pressed, end bool) {
	t := s.t
	g, ok := icons.Glyph(symbol)
	if !ok {
		return
	}
	if s.m.ClearCircle > 0 {
		d := s.px(s.m.ClearCircle)
		circle := geom.NewRect(r.X+(r.Width-d)/2, r.Y+(r.Height-d)/2, d, d)
		ground := t.TextFaint
		if pressed {
			ground = t.TextMuted
		}
		p.round(circle, d/2, ground)
		drawGlyph(p.gc, s.ui, g, s.px(s.m.ClearCircleGlyph), t.WindowBackground, circle)
		return
	}
	inset := s.px(s.m.FieldButtonInset)
	ground := r.Inset(geom.Insets{Top: inset, Bottom: inset})
	if end {
		ground.Width -= inset
	}
	var fill tokens.Tint
	switch {
	case pressed:
		fill = s.c.SubtlePressed
	case hovered:
		fill = s.c.SubtleHover
	}
	if fill.Shown() {
		p.roundTint(ground, s.px(s.m.Radius), fill.Color, float32(fill.Share))
	}
	ink := t.TextSecondary
	if pressed {
		ink = t.TextMuted
	}
	drawGlyph(p.gc, s.ui, g, s.px(s.m.FieldGlyph), ink, ground)
}

// fieldButton draws an icon button inside a field in a system look, and as
// it draws itself in Kvit's own look.
func (u *UI) fieldButton(b *IconButton, end bool) {
	own := b.DrawCallback
	b.DrawCallback = func(gc *unison.Canvas, dirty geom.Rect) {
		if s, ok := u.systemLook(); ok {
			s.drawFieldButton(painterFor(gc, u), b.ContentRect(false), b.Symbol, b.hovered, b.pressed, end)
			return
		}
		own(gc, dirty)
	}
}

// controlFace is the face of a control drawn as an ordinary button is, in a
// state: the control fill with the outline, Windows' darker edge and the
// Mac's shadow at rest and under the pointer, and a plain outline while
// pressed or disabled. A select, and a segmented control's chosen segment,
// are drawn so.
func (s systemLook) controlFace(enabled, pressed, hovered bool) face {
	c := s.c
	switch {
	case !enabled:
		return face{fill: c.FillDisabled, stroke: c.Stroke}
	case pressed:
		return face{fill: c.FillPressed, stroke: c.Stroke, shadow: c.Shadow}
	case hovered:
		return face{fill: c.FillHover, stroke: c.Stroke, edge: c.StrokeEdge, edgeTop: c.EdgeTop, shadow: c.Shadow}
	}
	return face{fill: c.Fill, stroke: c.Stroke, edge: c.StrokeEdge, edgeTop: c.EdgeTop, shadow: c.Shadow}
}
