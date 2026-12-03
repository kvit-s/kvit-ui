package tokens

// The system looks' design values: the colours and sizes Windows 11 and
// macOS draw their own controls with, for the components kvit-ui can draw in
// those looks. This file is edited by hand, as tables_gen.go is.
//
// The Windows values are WinUI 3's own, read from Microsoft's theme resources
// (microsoft/microsoft-ui-xaml, controls/dev/CommonStyles: Common_themeresources_any.xaml,
// Button_themeresources.xaml, TextBox_themeresources.xaml and
// ToggleSwitch_themeresources.xaml), written here as WinUI writes them:
// "#AARRGGBB", a colour and how much of it covers what is below. Not read in
// those files, and the values WinUI is known to use: Windows 11's default
// accent, #005FB8 on light and #60CDFF on dark, the toggle switch's 40 × 20
// track and its 12-pixel gap to the words, and the focus ring's strokes of 2
// and 1 pixels.
//
// The Mac values are macOS 15's, as AppKit draws its push button, bezelled
// text field and NSSwitch. Apple's guidelines give no control sizes, radii or
// control colours (they say to read the system's colours at run time), so
// these are not from a published source and are to be checked against a
// screenshot taken on a Mac (docs/system-look-plan.md).

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/kvit-s/kvit-ui/palette"
)

// Tint is a colour drawn at a share of its strength over whatever is below
// it. Most of a system look's control colours are given this way: Windows
// 11's fills and strokes are white or black at a few percent, so a control
// takes on the surface it sits on.
type Tint struct {
	Color palette.Color
	Share float64
}

// Solid is a colour at full strength.
func Solid(c palette.Color) Tint { return Tint{Color: c, Share: 1} }

// Shown reports whether the tint draws anything.
func (t Tint) Shown() bool { return t.Share > 0 }

// Over is the colour the tint makes drawn over a ground, mixed as the screen
// mixes it, in sRGB.
func (t Tint) Over(ground palette.Color) palette.Color {
	mix := func(over, under float64) float64 { return under + (over-under)*t.Share }
	return palette.Color{R: mix(t.Color.R, ground.R), G: mix(t.Color.G, ground.G), B: mix(t.Color.B, ground.B)}
}

// At is the tint with its share multiplied, as an accent button under the
// pointer is the accent at nine tenths.
func (t Tint) At(share float64) Tint { return Tint{Color: t.Color, Share: t.Share * share} }

// argb reads a colour as XAML writes it: "#AARRGGBB", or "#RRGGBB" at full
// strength. It panics on anything else, which suits the constant tables here.
func argb(s string) Tint {
	h := strings.TrimPrefix(s, "#")
	switch len(h) {
	case 6:
		return Solid(palette.Hex(s))
	case 8:
		a, err := strconv.ParseUint(h[:2], 16, 8)
		if err != nil {
			panic(fmt.Sprintf("tokens: %q is not a #AARRGGBB colour", s))
		}
		return Tint{Color: palette.Hex("#" + h[2:]), Share: float64(a) / 255}
	}
	panic(fmt.Sprintf("tokens: %q is not a #AARRGGBB colour", s))
}

// LookMetrics are a system look's sizes, in the system's own pixels at the
// default interface size. Interface.Px scales them as it scales every other
// design value, so at the default size a Windows button is the 32 pixels
// Windows draws it, and at twice the default size it is 64.
type LookMetrics struct {
	// Family is the font a control's words are set in: a list of families,
	// separated by commas, tried in order.
	Family string
	// Text is the size of a control's words: the system's body text.
	Text int
	// ControlHeight is the height of a button and of a text field.
	ControlHeight int
	// Radius is the corner radius of a button and of a text field.
	Radius int
	// ButtonPadding is the space between a button's edge and its words, on
	// each side.
	ButtonPadding int
	// IconSize is a symbol's size on a button, and IconGap the space between
	// it and the words.
	IconSize, IconGap int
	// FieldPaddingLeft and FieldPaddingRight are the space between a text
	// field's edge and its text.
	FieldPaddingLeft, FieldPaddingRight int
	// FieldFocusEdge is the thickness of the accent line along the bottom of
	// a text field that holds the caret; 0 for a look that draws the focus
	// ring around the field instead.
	FieldFocusEdge int
	// Shadow is the height of the shadow under a button, 0 for none.
	Shadow int
	// TrackWidth and TrackHeight are a switch's track; the track's ends are
	// round.
	TrackWidth, TrackHeight int
	// Knob is the knob's diameter at rest and KnobHover under the pointer.
	// KnobPressed is its width while pressed, when it stretches; it keeps
	// the height it has under the pointer.
	Knob, KnobHover, KnobPressed int
	// SwitchGap is the space between a switch's track and its words.
	SwitchGap int
	// FocusOuter and FocusInner are the widths of the focus ring's two
	// strokes, outside the control's edge, the outer one first. FocusInner
	// is 0 for a ring of one stroke.
	FocusOuter, FocusInner int
}

// WindowsMetrics are Windows 11's sizes, from WinUI 3: a 32-pixel button and
// text box with 4-pixel corners and 14-pixel Segoe UI Variable, the toggle
// switch's 40 × 20 track, and the two-stroke focus ring 3 pixels outside the
// control.
func WindowsMetrics() LookMetrics {
	return LookMetrics{
		Family:            "Segoe UI Variable Text, Segoe UI Variable, Segoe UI",
		Text:              14,
		ControlHeight:     32,
		Radius:            4,
		ButtonPadding:     12, // 11 of padding inside a 1-pixel border
		IconSize:          16,
		IconGap:           8,
		FieldPaddingLeft:  11, // 10 of padding inside a 1-pixel border
		FieldPaddingRight: 7,  // 6 of padding inside a 1-pixel border
		FieldFocusEdge:    2,
		TrackWidth:        40,
		TrackHeight:       20,
		Knob:              12,
		KnobHover:         14,
		KnobPressed:       17,
		SwitchGap:         12,
		FocusOuter:        2,
		FocusInner:        1,
	}
}

// MacMetrics are macOS 15's sizes for regular-size controls: a 22-point push
// button (21 of bezel and 1 of shadow) and text field with 5-point corners,
// 13-point SF Pro, the 38 × 22 switch, and a focus ring of one 3-point
// stroke. Unchecked against a Mac.
func MacMetrics() LookMetrics {
	return LookMetrics{
		Family:            "SF Pro Text, SF Pro, Helvetica Neue",
		Text:              13,
		ControlHeight:     22,
		Radius:            5,
		ButtonPadding:     12,
		IconSize:          14,
		IconGap:           4,
		FieldPaddingLeft:  6,
		FieldPaddingRight: 6,
		Shadow:            1,
		TrackWidth:        38,
		TrackHeight:       22,
		Knob:              20,
		KnobHover:         20,
		KnobPressed:       24,
		SwitchGap:         8,
		FocusOuter:        3,
	}
}

// LookColors are the colours a system look draws its controls with in one
// theme. The words on a control that is not filled with the accent are the
// theme's text colours in every look; these are the grounds, outlines and
// marks, and the words on the accent.
type LookColors struct {
	// Fill is a button's or text field's ground at rest, FillHover under the
	// pointer, FillPressed while pressed and FillDisabled when it cannot be
	// used. FillInput is a text field's ground while it holds the caret.
	Fill, FillHover, FillPressed, FillDisabled, FillInput Tint
	// SubtleHover and SubtlePressed are the ground of a button that has none
	// at rest (Windows' subtle button, the Mac's borderless one).
	SubtleHover, SubtlePressed Tint
	// Accent fills the primary button and a switch that is on, at rest,
	// under the pointer, pressed and disabled.
	Accent, AccentHover, AccentPressed, AccentDisabled Tint
	// OnAccent is the words and knob on the accent, OnAccentPressed while
	// pressed, OnAccentDisabled on a disabled accent fill.
	OnAccent, OnAccentPressed, OnAccentDisabled Tint
	// Stroke is a control's outline. StrokeEdge is the one-pixel line along
	// an edge that Windows draws in another colour, so a button reads as
	// raised: its bottom on light, its top on dark (EdgeTop).
	Stroke, StrokeEdge Tint
	EdgeTop            bool
	// StrokeOnAccent and StrokeOnAccentEdge are the same for a control
	// filled with the accent; the edge is at its bottom.
	StrokeOnAccent, StrokeOnAccentEdge Tint
	// StrongStroke is the line a reader finds a text field by: Windows draws
	// it along the field's bottom, the Mac all around. StrongStrokeDisabled
	// is the same on a disabled field.
	StrongStroke, StrongStrokeDisabled Tint
	// TrackOff, TrackOffHover, TrackOffPressed and TrackOffDisabled fill a
	// switch's track while it is off; TrackStroke and TrackStrokeDisabled
	// outline it. TrackOnDisabled fills the track of a disabled switch that
	// is on, where the accent fills an enabled one.
	TrackOff, TrackOffHover, TrackOffPressed, TrackOffDisabled Tint
	TrackStroke, TrackStrokeDisabled, TrackOnDisabled          Tint
	// KnobOff and KnobOn are the knob while the switch is off and on, and
	// KnobOffDisabled and KnobOnDisabled on a disabled switch. KnobShadow is
	// drawn under the knob, a pixel lower.
	KnobOff, KnobOn, KnobOffDisabled, KnobOnDisabled, KnobShadow Tint
	// Shadow is drawn under a button, as the Mac does.
	Shadow Tint
	// FocusOuter and FocusInner colour the focus ring's two strokes.
	FocusOuter, FocusInner Tint
	// Critical is the system's red, for a control in error and a button that
	// destroys something.
	Critical Tint
}

// windowsLight is WinUI 3's light theme, under its own names in the comments.
var windowsLight = LookColors{
	Fill:                 argb("#B3FFFFFF"), // ControlFillColorDefault
	FillHover:            argb("#80F9F9F9"), // ControlFillColorSecondary
	FillPressed:          argb("#4DF9F9F9"), // ControlFillColorTertiary
	FillDisabled:         argb("#4DF9F9F9"), // ControlFillColorDisabled
	FillInput:            argb("#FFFFFFFF"), // ControlFillColorInputActive
	SubtleHover:          argb("#09000000"), // SubtleFillColorSecondary
	SubtlePressed:        argb("#06000000"), // SubtleFillColorTertiary
	Accent:               argb("#005FB8"),   // AccentFillColorDefault: SystemAccentColorDark1
	AccentHover:          argb("#E6005FB8"), // AccentFillColorSecondary: Dark1 at 0.9
	AccentPressed:        argb("#CC005FB8"), // AccentFillColorTertiary: Dark1 at 0.8
	AccentDisabled:       argb("#37000000"), // AccentFillColorDisabled
	OnAccent:             argb("#FFFFFF"),   // TextOnAccentFillColorPrimary
	OnAccentPressed:      argb("#B3FFFFFF"), // TextOnAccentFillColorSecondary
	OnAccentDisabled:     argb("#FFFFFF"),   // TextOnAccentFillColorDisabled
	Stroke:               argb("#0F000000"), // ControlStrokeColorDefault
	StrokeEdge:           argb("#29000000"), // ControlStrokeColorSecondary, at the bottom
	StrokeOnAccent:       argb("#14FFFFFF"), // ControlStrokeColorOnAccentDefault
	StrokeOnAccentEdge:   argb("#66000000"), // ControlStrokeColorOnAccentSecondary
	StrongStroke:         argb("#72000000"), // ControlStrongStrokeColorDefault
	StrongStrokeDisabled: argb("#37000000"), // ControlStrongStrokeColorDisabled
	TrackOff:             argb("#06000000"), // ControlAltFillColorSecondary
	TrackOffHover:        argb("#0F000000"), // ControlAltFillColorTertiary
	TrackOffPressed:      argb("#18000000"), // ControlAltFillColorQuarternary
	TrackOffDisabled:     argb("#00FFFFFF"), // ControlAltFillColorDisabled
	TrackStroke:          argb("#72000000"), // ControlStrongStrokeColorDefault
	TrackStrokeDisabled:  argb("#37000000"), // ControlStrongStrokeColorDisabled
	TrackOnDisabled:      argb("#37000000"), // AccentFillColorDisabled
	KnobOff:              argb("#9E000000"), // TextFillColorSecondary
	KnobOn:               argb("#FFFFFF"),   // TextOnAccentFillColorPrimary
	KnobOffDisabled:      argb("#5C000000"), // TextFillColorDisabled
	KnobOnDisabled:       argb("#FFFFFF"),   // TextOnAccentFillColorDisabled
	FocusOuter:           argb("#E4000000"), // FocusStrokeColorOuter
	FocusInner:           argb("#B3FFFFFF"), // FocusStrokeColorInner
	Critical:             argb("#C42B1C"),   // SystemFillColorCritical
}

// windowsDark is WinUI 3's dark theme ("Default" in its files).
var windowsDark = LookColors{
	Fill:                 argb("#0FFFFFFF"),
	FillHover:            argb("#15FFFFFF"),
	FillPressed:          argb("#08FFFFFF"),
	FillDisabled:         argb("#0BFFFFFF"),
	FillInput:            argb("#B31E1E1E"),
	SubtleHover:          argb("#0FFFFFFF"),
	SubtlePressed:        argb("#0AFFFFFF"),
	Accent:               argb("#60CDFF"), // SystemAccentColorLight2
	AccentHover:          argb("#E660CDFF"),
	AccentPressed:        argb("#CC60CDFF"),
	AccentDisabled:       argb("#28FFFFFF"),
	OnAccent:             argb("#000000"),
	OnAccentPressed:      argb("#80000000"),
	OnAccentDisabled:     argb("#87FFFFFF"),
	Stroke:               argb("#12FFFFFF"),
	StrokeEdge:           argb("#18FFFFFF"), // at the top
	EdgeTop:              true,
	StrokeOnAccent:       argb("#14FFFFFF"),
	StrokeOnAccentEdge:   argb("#23000000"),
	StrongStroke:         argb("#8BFFFFFF"),
	StrongStrokeDisabled: argb("#28FFFFFF"),
	TrackOff:             argb("#19000000"),
	TrackOffHover:        argb("#0BFFFFFF"),
	TrackOffPressed:      argb("#12FFFFFF"),
	TrackOffDisabled:     argb("#00FFFFFF"),
	TrackStroke:          argb("#8BFFFFFF"),
	TrackStrokeDisabled:  argb("#28FFFFFF"),
	TrackOnDisabled:      argb("#28FFFFFF"),
	KnobOff:              argb("#C5FFFFFF"),
	KnobOn:               argb("#000000"),
	KnobOffDisabled:      argb("#5DFFFFFF"),
	KnobOnDisabled:       argb("#87FFFFFF"),
	FocusOuter:           argb("#FFFFFF"),
	FocusInner:           argb("#B3000000"),
	Critical:             argb("#FF99A4"),
}

// macLight is macOS 15's light appearance: a white bezel with a faint
// outline and a shadow, the system blue, and a white knob. Unchecked against
// a Mac.
var macLight = LookColors{
	Fill:                 argb("#FFFFFF"),
	FillHover:            argb("#FFFFFF"),
	FillPressed:          argb("#E5E5E5"),
	FillDisabled:         argb("#80FFFFFF"),
	FillInput:            argb("#FFFFFF"),
	SubtleHover:          argb("#0D000000"),
	SubtlePressed:        argb("#1A000000"),
	Accent:               argb("#007AFF"),
	AccentHover:          argb("#007AFF"),
	AccentPressed:        argb("#0062CC"),
	AccentDisabled:       argb("#80FFFFFF"),
	OnAccent:             argb("#FFFFFF"),
	OnAccentPressed:      argb("#FFFFFF"),
	OnAccentDisabled:     argb("#40000000"),
	Stroke:               argb("#1A000000"),
	StrongStroke:         argb("#33000000"),
	StrongStrokeDisabled: argb("#1A000000"),
	TrackOff:             argb("#17000000"),
	TrackOffHover:        argb("#17000000"),
	TrackOffPressed:      argb("#26000000"),
	TrackOffDisabled:     argb("#0D000000"),
	TrackStroke:          argb("#0F000000"),
	TrackStrokeDisabled:  argb("#08000000"),
	TrackOnDisabled:      argb("#59007AFF"),
	KnobOff:              argb("#FFFFFF"),
	KnobOn:               argb("#FFFFFF"),
	KnobOffDisabled:      argb("#FFFFFF"),
	KnobOnDisabled:       argb("#FFFFFF"),
	KnobShadow:           argb("#40000000"),
	Shadow:               argb("#1F000000"),
	FocusOuter:           argb("#80007AFF"),
	Critical:             argb("#FF3B30"),
}

// macDark is macOS 15's dark appearance: a translucent white bezel with no
// outline. Unchecked against a Mac.
var macDark = LookColors{
	Fill:                 argb("#40FFFFFF"),
	FillHover:            argb("#40FFFFFF"),
	FillPressed:          argb("#59FFFFFF"),
	FillDisabled:         argb("#1FFFFFFF"),
	FillInput:            argb("#0DFFFFFF"),
	SubtleHover:          argb("#14FFFFFF"),
	SubtlePressed:        argb("#26FFFFFF"),
	Accent:               argb("#0A84FF"),
	AccentHover:          argb("#0A84FF"),
	AccentPressed:        argb("#3395FF"),
	AccentDisabled:       argb("#1FFFFFFF"),
	OnAccent:             argb("#FFFFFF"),
	OnAccentPressed:      argb("#FFFFFF"),
	OnAccentDisabled:     argb("#40FFFFFF"),
	StrongStroke:         argb("#33FFFFFF"),
	StrongStrokeDisabled: argb("#1AFFFFFF"),
	TrackOff:             argb("#26FFFFFF"),
	TrackOffHover:        argb("#26FFFFFF"),
	TrackOffPressed:      argb("#38FFFFFF"),
	TrackOffDisabled:     argb("#14FFFFFF"),
	TrackStroke:          argb("#0FFFFFFF"),
	TrackStrokeDisabled:  argb("#08FFFFFF"),
	TrackOnDisabled:      argb("#590A84FF"),
	KnobOff:              argb("#DCDCDC"),
	KnobOn:               argb("#FFFFFF"),
	KnobOffDisabled:      argb("#80DCDCDC"),
	KnobOnDisabled:       argb("#80FFFFFF"),
	KnobShadow:           argb("#4D000000"),
	Shadow:               argb("#33000000"),
	FocusOuter:           argb("#800A84FF"),
	Critical:             argb("#FF453A"),
}

// WindowsColors are the colours Windows 11 draws its controls with in a
// resolved theme: WinUI's light colours in the light and sepia themes, its
// dark ones in the dark theme, and in the high-contrast theme the theme's own
// colours placed as Windows places its contrast colours (contrastLook).
func WindowsColors(resolved string, t Tokens) LookColors {
	switch resolved {
	case Dark:
		return windowsDark
	case HighContrast:
		return contrastLook(t, true)
	}
	return windowsLight
}

// MacColors are the colours the Mac draws its controls with in a resolved
// theme, chosen as WindowsColors chooses.
func MacColors(resolved string, t Tokens) LookColors {
	switch resolved {
	case Dark:
		return macDark
	case HighContrast:
		return contrastLook(t, false)
	}
	return macLight
}

// contrastLook is a system look in the high-contrast theme. Windows draws its
// controls in a contrast theme with the theme's own few colours, as a button
// face with a button-text outline and the highlight for what is on, and the
// Mac with "Increase contrast" draws dark outlines; both are the theme's
// table here, so every contrast the theme is held to still holds. A Windows
// focus ring keeps its inner stroke, in the window's colour.
func contrastLook(t Tokens, inner bool) LookColors {
	c := LookColors{
		Fill:                 Solid(t.WindowBackground),
		FillHover:            Solid(t.HoverTint),
		FillPressed:          Solid(t.SelectionTint),
		FillDisabled:         Solid(t.WindowBackground),
		FillInput:            Solid(t.WindowBackground),
		SubtleHover:          Solid(t.HoverTint),
		SubtlePressed:        Solid(t.SelectionTint),
		Accent:               Solid(t.Accent),
		AccentHover:          Solid(t.Accent),
		AccentPressed:        Solid(t.Accent),
		AccentDisabled:       Solid(t.ChipBackground),
		OnAccent:             Solid(t.OnAccent),
		OnAccentPressed:      Solid(t.OnAccent),
		OnAccentDisabled:     Solid(t.TextDisabled),
		Stroke:               Solid(t.BorderStrong),
		StrongStroke:         Solid(t.BorderStrong),
		StrongStrokeDisabled: Solid(t.Border),
		TrackOff:             Solid(t.WindowBackground),
		TrackOffHover:        Solid(t.HoverTint),
		TrackOffPressed:      Solid(t.SelectionTint),
		TrackOffDisabled:     Solid(t.WindowBackground),
		TrackStroke:          Solid(t.BorderStrong),
		TrackStrokeDisabled:  Solid(t.Border),
		TrackOnDisabled:      Solid(t.ChipBackground),
		KnobOff:              Solid(t.TextPrimary),
		KnobOn:               Solid(t.OnAccent),
		KnobOffDisabled:      Solid(t.TextDisabled),
		KnobOnDisabled:       Solid(t.TextDisabled),
		FocusOuter:           Solid(t.FocusRing),
		Critical:             Solid(t.Danger),
	}
	if inner {
		c.FocusInner = Solid(t.WindowBackground)
	}
	return c
}
