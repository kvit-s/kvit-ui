package tokens

// The system looks' design values: the colours and sizes Windows 11 and
// macOS draw their own controls with, for the components kvit-ui can draw in
// those looks. This file is edited by hand, as tables_gen.go is.
//
// The Windows values are WinUI 3's own, read from Microsoft's theme resources
// (microsoft/microsoft-ui-xaml, controls/dev/CommonStyles: Common_themeresources_any.xaml,
// Button_themeresources.xaml, TextBox_themeresources.xaml,
// ToggleSwitch_themeresources.xaml, CheckBox_themeresources.xaml,
// RadioButton_themeresources.xaml, Slider_themeresources.xaml,
// MenuFlyout_themeresources.xaml, FlyoutPresenter_themeresources.xaml,
// ToolTip_themeresources.xaml, ListViewItem_themeresources.xaml and
// ContentDialog_themeresources.xaml, and the ProgressBar, ProgressRing,
// NumberBox, ComboBox, MenuBar, TreeView, NavigationView, InfoBar and
// Materials folders beside it), written here as WinUI writes them:
// "#AARRGGBB", a colour and how much of it covers what is below. Not read in
// those files, and the values WinUI is known to use: Windows 11's default
// accent, #005FB8 on light and #60CDFF on dark, and its shades for links and
// selected text, the toggle switch's 40 × 20 track and its 12-pixel gap to the
// words, and the focus ring's strokes of 2 and 1 pixels.
//
// The type ramps are Microsoft's type ramp for Windows 11 and the "macOS
// built-in text styles" table of Apple's typography guidelines.
//
// The Mac's control values are macOS 15's, as AppKit draws its push button,
// bezelled text field, NSSwitch, check box, radio button, slider, stepper,
// progress indicators, menus, popovers, tooltips, tables, outlines, sidebars
// and alerts. Apple's guidelines give no control sizes, radii or control
// colours (they say to read the system's colours at run time). The grounds of
// a window, of a list and of text, the colour of a link and the ground of
// selected text are the colours AppKit printed on a Mac,
// which others published; the rest is not from a published source and is to be
// checked against a screenshot taken on a Mac (docs/system-look-plan.md).

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/kvit-s/kvit-ui/kvitui/palette"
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

// Toward is the tint a share of the way to another, 0 being the tint itself
// and 1 the other. What each adds to the ground is mixed, so a tint that comes
// from nothing has its own colour from the start.
func (t Tint) Toward(to Tint, share float64) Tint {
	switch {
	case share <= 0:
		return t
	case share >= 1:
		return to
	}
	whole := t.Share + (to.Share-t.Share)*share
	if whole <= 0 {
		return Tint{}
	}
	mix := func(a, b float64) float64 { return (a*t.Share*(1-share) + b*to.Share*share) / whole }
	return Tint{Share: whole, Color: palette.Color{
		R: mix(t.Color.R, to.Color.R), G: mix(t.Color.G, to.Color.G), B: mix(t.Color.B, to.Color.B)}}
}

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
	// Family is the font all the interface's text is set in: a list of
	// families, separated by commas, tried in order.
	Family string
	// StaticFamily, when set, is the font text in any weight but regular, or
	// in italic, is set in, because Family is a variable font (one file
	// holding every weight) that kvit-ui draws only at its default instance,
	// regular and upright: unison's canvas sets no variable font's axes.
	StaticFamily string
	// Type is the look's text style for each of Kvit's seven type roles.
	Type LookRamp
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
	// FieldPaddingTop and FieldPaddingBottom are the space above and below
	// the text of a text area, which holds several lines.
	FieldPaddingTop, FieldPaddingBottom int
	// FieldButton is the width of the clear button at a text field's end,
	// FieldButtonInset how far the ground drawn under it keeps from the
	// field's top, bottom and end, and FieldGlyph the size of its symbol
	// and of a search field's magnifier. ClearCircle, when set, is the
	// diameter of a round clear button, as the Mac draws one, in place of a
	// ground under the symbol.
	FieldButton, FieldButtonInset, FieldGlyph, ClearCircle int
	// ClearCircleGlyph is the size of the symbol cut out of a round clear
	// button.
	ClearCircleGlyph int
	// SearchSymbolEnd says a search field's magnifier is at its trailing
	// end, after the clear button, as Windows draws it; otherwise it is at
	// the start, as the Mac draws it. SearchButton is the width of the part
	// holding the magnifier and of a search field's clear button, SearchGap
	// the space between the two and SearchEnd the space after the last.
	SearchSymbolEnd                    bool
	SearchButton, SearchGap, SearchEnd int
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
	// CheckSize is the side of a check box's square and the diameter of a
	// radio button's circle, and CheckRadius the square's corner radius.
	// CheckGlyph is the size of the tick or dash in a check box, and
	// CheckGap the space between the box or circle and its words.
	CheckSize, CheckRadius, CheckGlyph, CheckGap int
	// CheckRingAround says the focus ring goes round a check box's or radio
	// button's words as well as its box, as Windows draws it, and
	// CheckRingSide how much further than the ring's own reach it goes past
	// the box's leading edge and the words' end.
	CheckRingAround bool
	CheckRingSide   int
	// SelectPadding is the space before a select's words, SelectArrow the
	// size of its arrow and SelectArrowEnd the space after the arrow. The
	// Mac draws the arrow in a box of the accent, SelectBoxInset from the
	// select's top, bottom and end; 0 for a look that draws the arrow alone.
	SelectPadding, SelectArrow, SelectArrowEnd, SelectBoxInset int
	// SegmentPillWidth and SegmentPillHeight are the accent mark under the
	// words of a segmented control's chosen segment, as the Windows
	// Community Toolkit draws it, of a chosen tab and of the settings pane
	// shown; 0 for none.
	SegmentPillWidth, SegmentPillHeight int
	// MenuArrow is the size of the down-arrow after a menu button's words
	// and on the part joined to a split or choice button, MenuArrowGap the
	// space between the words and the arrow, and SplitPart the width of a
	// split button's arrow part.
	MenuArrow, MenuArrowGap, SplitPart int
	// Dot is the diameter of the dot in a chosen radio button at rest,
	// DotHover under the pointer and DotPressed while pressed. PressDot is
	// the dot a radio button that is not chosen shows while it is pressed, 0
	// for none.
	Dot, DotHover, DotPressed, PressDot int
	// SliderTrack is the thickness of a slider's track, whose ends are
	// round. Thumb is the width the thumb takes along the track, flush with
	// the track's end at either end of the range, and ThumbReach how far the
	// disc drawn for it reaches past that on every side.
	SliderTrack, Thumb, ThumbReach int
	// ThumbDot is the diameter of the accent dot in a slider's thumb at
	// rest, ThumbDotHover with the pointer on the thumb or the slider
	// disabled, and ThumbDotPressed while it is dragged; 0 for a thumb with
	// no dot.
	ThumbDot, ThumbDotHover, ThumbDotPressed int
	// SliderRingAround says the focus ring goes round the whole slider, as
	// Windows draws it, rather than round its thumb, and SliderRingSide how
	// much further than the ring's own reach it goes past the track's ends.
	SliderRingAround bool
	SliderRingSide   int
	// StepWidth and StepHeight are a stepper's up button and its down
	// button, and StepGlyph the size of the arrow on each. Windows puts the
	// two side by side in the end of the box that holds the number, StepGap
	// from each other and from the box's end. With StepStacked the two are
	// the halves of one button, up above down, StepGap after the number,
	// as the Mac draws them.
	StepWidth, StepHeight, StepGap, StepGlyph int
	StepStacked                               bool
	// BarHeight is the thickness of a progress bar's fill and BarTrack that
	// of the track behind it, which Windows draws thinner than the fill.
	BarHeight, BarTrack int
	// RingLeast is the smallest a progress ring is drawn, and RingSpokes
	// how many spokes it has, as the Mac's has; 0 for a ring that is an arc.
	RingLeast, RingSpokes int
	// MenuRadius, PopoverRadius and TipRadius are the corners of a menu, of a
	// popover and a hover card, and of a tooltip.
	MenuRadius, PopoverRadius, TipRadius int
	// MenuLine is the height of a menu's lines, and MenuEdge the space
	// between the menu's outline and its first and last lines. MenuLineInsetX
	// and MenuLineInsetY are how far the ground of the lit line keeps from
	// the menu's sides and from the lines beside it, and MenuLineRadius its
	// corners. MenuPadding is the space between that ground's ends and what
	// the line shows.
	MenuLine, MenuEdge, MenuLineInsetX, MenuLineInsetY, MenuLineRadius, MenuPadding int
	// MenuMark is the width of the column before a menu's words that holds a
	// line's tick or symbol, with the space after it, left out of a menu
	// whose lines have neither. A menu with both pictures and ticks has two,
	// the ticks' first. MenuTick is the size of the tick and
	// MenuArrowRight that of the arrow on a line with a submenu. MenuGap is
	// the least space between a line's words and its shortcut or arrow.
	MenuMark, MenuTick, MenuArrowRight, MenuGap int
	// MenuRule is the height of the part of a menu a separator takes, with
	// the space round its line, and MenuRuleInset how far the line keeps
	// from the menu's sides.
	MenuRule, MenuRuleInset int
	// MenuLeast is the least width of a menu, MenuOffset the space between a
	// control and the menu it opens, and SubmenuOverlap how far a submenu
	// lies over the menu it opened from.
	MenuLeast, MenuOffset, SubmenuOverlap int
	// ListLine, ListEdge and ListLineInsetX are MenuLine, MenuEdge and
	// MenuLineInsetX for the list of options a select opens and a
	// type-ahead's suggestions. ListPillWidth and ListPillHeight are the
	// accent mark at the start of the chosen option; 0 for a look that ticks
	// it as in any menu.
	ListLine, ListEdge, ListLineInsetX, ListPillWidth, ListPillHeight int
	// MenuBarHeight is the height of a window's menu bar. MenuBarInsetX and
	// MenuBarInsetY are the space round the ground of a title, and
	// MenuBarPadding that between the ground's ends and the title's words.
	MenuBarHeight, MenuBarInsetX, MenuBarInsetY, MenuBarPadding int
	// PopoverPadding is the space between a popover's or hover card's edge
	// and what it holds, its outline included. TipPadding is the same for a
	// tooltip, and TipWidth the widest a tooltip's words are drawn.
	PopoverPadding, TipPadding Edges
	TipWidth                   int
	// Row is the height of a list's one-line row. RowInsetX and RowInsetY
	// are how far the ground of a row that is selected or under the pointer
	// keeps from the row's sides and from the rows beside it, and RowRadius
	// its corners. A selected row's accent mark is the one a list's chosen
	// option has (ListPillWidth and ListPillHeight), and ListPillPressed its
	// height while the row is pressed.
	Row, RowInsetX, RowInsetY, RowRadius, ListPillPressed int
	// RowStart and RowEnd are the space between a row's sides and what it
	// shows, the ground's inset counted.
	RowStart, RowEnd int
	// TableRow and TableHead are the heights of a table's rows and of its
	// row of column titles. HeadArrow is the size of the arrow on the title
	// of the column the rows are sorted by, and HeadRuleInset how far the
	// line between two titles keeps from the header's top and bottom.
	TableRow, TableHead, HeadArrow, HeadRuleInset int
	// TreeRow is the height of a tree's rows and TreeStep how much further
	// in each level stands. TreeArrow is the size of the arrow that opens and
	// closes a node, TreeArrowStart the space before it and TreeText the
	// space before a top-level node's words.
	TreeRow, TreeStep, TreeArrow, TreeArrowStart, TreeText int
	// SidebarRow is the height of a place in the sidebar and of a heading.
	// SidebarSymbol is the size of a place's symbol, SidebarStart the space
	// before it, SidebarGap the space between it and the words, SidebarStep
	// how much further in the places inside a place stand and SidebarEnd the
	// space after a count.
	SidebarRow, SidebarSymbol, SidebarStart, SidebarGap, SidebarStep, SidebarEnd int
	// SidebarArrow is the size of the arrow that opens and closes a place
	// holding others, and SidebarArrowRoom the width of the part of the row
	// that holds it: the end of the row with SidebarArrowLast, as Windows
	// draws it, and otherwise before the symbol, as the Mac does.
	SidebarArrow, SidebarArrowRoom int
	SidebarArrowLast               bool
	// Tab is the height of a tab, TabPadding the space at either side of what
	// it shows, and TabInset how far its ground keeps from its sides, so the
	// grounds of two tabs that touch are apart.
	Tab, TabPadding, TabInset int
	// SymbolButton is the side of a button that shows only a symbol, and
	// SymbolSize the symbol's size on it and on a toolbar.
	SymbolButton, SymbolSize int
	// Toolbar is the height of a toolbar. ToolHeight is that of the ground of
	// each button on it, ToolWidth the width of one that shows only its
	// symbol, ToolGap the space between two and ToolPadding the space at
	// either side of what one with words shows.
	Toolbar, ToolHeight, ToolWidth, ToolGap, ToolPadding int
	// Header is the height of a window's header and StatusBar that of its
	// status bar.
	Header, StatusBar int
	// CrumbArrow is the size of the arrow between two places of a breadcrumb,
	// and CrumbGap the space at either side of it.
	CrumbArrow, CrumbGap int
	// ScrollStrip is the width of the strip a scroll bar takes. ScrollThumb is
	// the thickness of its handle, ScrollThumbRest that of the handle while
	// the pointer is away from the bar, and ScrollInset the space between the
	// handle and the strip's outer edge, and between it and the ends of its
	// travel. ScrollLeast is the least length of the handle, those two spaces
	// counted.
	ScrollStrip, ScrollThumb, ScrollThumbRest, ScrollInset, ScrollLeast int
	// ScrollArrow is the length of the button at each end of a scroll bar and
	// ScrollArrowSize the width of the arrow on it, shown while the pointer is
	// on the bar; 0 for a look whose bars have none.
	ScrollArrow, ScrollArrowSize int
	// CardRadius is the corner radius of a card.
	CardRadius int
	// LayerRadius is the corner the main content has where it meets the
	// header and the sidebar, for a look that draws the content as a layer
	// above the rest of the window; 0 for one that does not.
	LayerRadius int
	// DialogRadius is the corner radius of a dialog and DialogPadding the
	// space inside its edges and around its row of buttons. DialogTitleGap is
	// the space under its title, DialogGap that between two parts of its
	// content and DialogButtonGap that between two buttons. A dialog is
	// DialogWidth wide, and up to DialogMost where its words would otherwise
	// wrap.
	DialogRadius, DialogPadding, DialogTitleGap, DialogGap, DialogButtonGap int
	DialogWidth, DialogMost                                                 int
	// DialogButtonsFill says a dialog's buttons share its width equally, as
	// Windows draws them, on a strip of their own under a line; otherwise
	// each is as wide as its words need, at the trailing end.
	DialogButtonsFill bool
	// NoticeHeight is the least height of a notice, NoticePadding the space
	// before its symbol, NoticeSymbol the symbol's size, NoticeGap the space
	// after it and NoticeEdge that above and below the words.
	NoticeHeight, NoticePadding, NoticeSymbol, NoticeGap, NoticeEdge int
}

// Edges are the spaces inside a box's four edges.
type Edges struct{ Top, Left, Bottom, Right int }

// The elevations of the surfaces that stand above a window, in WinUI's units
// (the Z of its Translation): a tooltip, a menu or a popover, how much
// higher each submenu stands than the menu it opened from, and a dialog
// (ElevationHelper.cpp and ToolTip_Partial.cpp in microsoft-ui-xaml).
const (
	ElevationTip     = 16
	ElevationPopup   = 32
	ElevationSubmenu = 8
	// ElevationDialog is a dialog's (ContentDialog_Partial.cpp).
	ElevationDialog = 128
)

// Shadow is one of the shadows under a surface that stands above the window:
// black at Share of its strength, Drop lower than the surface and blurred so
// that it fades out Blur pixels past its edge, both in the system's own pixels
// at the default interface size.
type Shadow struct{ Drop, Blur, Share float64 }

// WindowsShadow is the shadow Windows 11 draws under a surface at an
// elevation, as WinUI works it out (GetDropShadowRecipe in
// DropShadowRecipe.h): one shadow up to an elevation of 32, and a second, all
// round, above that.
func WindowsShadow(elevation int, dark bool) []Shadow {
	e := min(64, float64(elevation)/2)
	switch {
	case e < 2:
		return nil
	case e <= 16:
		share := min(e/100+0.06, 0.14)
		if dark {
			share = 0.26
		}
		return []Shadow{{Drop: e / 2, Blur: e, Share: share}}
	}
	ambient, directional := 0.15, 0.19
	if dark {
		ambient, directional = 0.37, 0.37
	}
	return []Shadow{{Drop: 2, Blur: e / 3, Share: ambient}, {Drop: e / 2, Blur: e, Share: directional}}
}

// MacShadow is the shadow the Mac draws under a surface at an elevation: a
// wide soft one under a menu or a popover, a wider one under a dialog and a
// small one under a tooltip. Unchecked against a Mac.
func MacShadow(elevation int, dark bool) []Shadow {
	s := Shadow{Drop: 6, Blur: 24, Share: 0.22}
	switch {
	case elevation < ElevationPopup:
		s = Shadow{Drop: 2, Blur: 8, Share: 0.18}
	case elevation >= ElevationDialog:
		s = Shadow{Drop: 16, Blur: 48, Share: 0.3}
	}
	if dark {
		s.Share *= 2
	}
	return []Shadow{s}
}

// LookType is one of a system's text styles: its size in the system's own
// pixels at the default interface size, and its weight (400 regular, 600
// semibold, 700 bold).
type LookType struct {
	Size, Weight int
}

// LookRamp is a system look's text style for each of Kvit's seven type
// roles. MaxWeight is the heaviest weight the look draws: Windows' type ramp
// has no bold, so a run Kvit draws bold is semibold there.
type LookRamp struct {
	Caption, Small, Body, Strong, Title, Headline, Display LookType
	MaxWeight                                              int
}

// WindowsMetrics are Windows 11's sizes, from WinUI 3: a 32-pixel button and
// text box with 4-pixel corners and 14-pixel Segoe UI Variable, the toggle
// switch's 40 × 20 track, the 20-pixel check box and radio button, and the
// two-stroke focus ring 3 pixels outside the control, the slider's 4-pixel
// track and 22-pixel thumb, the number box's two buttons, the 3-pixel
// progress bar, and menus, flyouts and tooltips.
//
// The height of a menu's line is a 19-pixel line of text with the padding
// WinUI gives a menu opened with the mouse or the keyboard
// (MenuFlyoutItemThemePaddingNarrow, 4 above and 5 below) and
// MenuFlyoutItemMargin's 2 above and below. That of an option in a combo
// box's list is the same with ComboBoxItemThemePadding, 5 above and 7 below.
//
// WinUI 3 has no table. The heights of a table's rows and header are those of
// the Windows Community Toolkit's DataGrid, and its rows are marked as a
// list's are.
//
// The type ramp is Microsoft's: Caption 12, Body 14, Body Strong 14
// semibold, Body Large 18, Subtitle 20 semibold and Title 28 semibold. Kvit's
// caption and small roles both take Caption, the smallest text Windows
// draws.
func WindowsMetrics() LookMetrics {
	return LookMetrics{
		Family:       "Segoe UI Variable Text, Segoe UI Variable, Segoe UI",
		StaticFamily: "Segoe UI", // its semibold, bold and italic are files of their own
		Type: LookRamp{
			Caption:   LookType{12, 400}, // Caption
			Small:     LookType{12, 400}, // Caption
			Body:      LookType{14, 400}, // Body
			Strong:    LookType{14, 600}, // Body Strong
			Title:     LookType{18, 400}, // Body Large
			Headline:  LookType{20, 600}, // Subtitle
			Display:   LookType{28, 600}, // Title
			MaxWeight: 600,
		},
		ControlHeight:      32,
		Radius:             4,
		ButtonPadding:      12, // 11 of padding inside a 1-pixel border
		IconSize:           16,
		IconGap:            8,
		FieldPaddingLeft:   11, // TextControlThemePadding's 10 inside a 1-pixel border
		FieldPaddingRight:  7,  // TextControlThemePadding's 6 inside a 1-pixel border
		FieldPaddingTop:    6,  // TextControlThemePadding's 5 inside a 1-pixel border
		FieldPaddingBottom: 7,  // TextControlThemePadding's 6 inside a 1-pixel border
		FieldButton:        30, // the TextBox's DeleteButton
		FieldButtonInset:   4,  // TextBoxInnerButtonMargin
		FieldGlyph:         12, // TextBoxIconFontSize, AutoSuggestBoxIconFontSize
		SearchSymbolEnd:    true,
		SearchButton:       32, // the AutoSuggestBox's DeleteButton and QueryButton
		SearchGap:          2,  // the QueryButton's left margin
		SearchEnd:          4,  // AutoSuggestBoxRightButtonMargin
		FieldFocusEdge:     2,
		TrackWidth:         40,
		TrackHeight:        20,
		Knob:               12,
		KnobHover:          14,
		KnobPressed:        17,
		SwitchGap:          12,
		FocusOuter:         2,
		FocusInner:         1,
		CheckSize:          20, // CheckBoxSize, and the RadioButton's OuterEllipse
		CheckRadius:        4,  // ControlCornerRadius
		CheckGlyph:         12, // CheckBoxGlyphSize
		CheckGap:           8,  // CheckBoxPadding's left
		CheckRingAround:    true,
		CheckRingSide:      4,  // CheckBoxFocusVisualMargin's 7 at the sides, less the ring's own 3
		Dot:                12, // RadioButtonCheckGlyphSize
		DotHover:           14, // RadioButtonCheckGlyphPointerOverSize
		DotPressed:         10, // RadioButtonCheckGlyphPressedOverSize
		PressDot:           10, // PressedCheckGlyph, grown to 10
		SelectPadding:      12, // ComboBoxPadding's left
		SelectArrow:        12, // the DropDownGlyph
		SelectArrowEnd:     14, // the DropDownGlyph's right margin
		SegmentPillWidth:   16, // the Toolkit's PART_Pill, 4 scaled to 4 times
		SegmentPillHeight:  3,
		MenuArrow:          8,  // DropDownButton's and SplitButton's chevron, E96E at 8
		MenuArrowGap:       8,  // DropDownButton's ChevronIcon margin
		SplitPart:          35, // SplitButtonSecondaryButtonSize
		SliderTrack:        4,  // SliderTrackThemeHeight
		Thumb:              18, // SliderHorizontalThumbWidth
		ThumbReach:         2,  // the thumb's Border, whose margin is -2
		ThumbDot:           10, // SliderInnerThumbWidth, 12, scaled to 0.86
		ThumbDotHover:      14, // scaled to 1.167
		ThumbDotPressed:    9,  // scaled to 0.71
		SliderRingAround:   true,
		SliderRingSide:     4,  // the Slider's FocusVisualMargin's 7 at the sides, less the ring's own 3
		StepWidth:          32, // NumberBoxSpinButtonStyle's MinWidth
		StepHeight:         24, // a NumberBox's 32, less the buttons' margin of 4 above and below
		StepGap:            4,  // the same margin
		StepGlyph:          14, // the NumberBox's own font size, which its template gives the buttons
		BarHeight:          3,  // ProgressBarMinHeight
		BarTrack:           1,  // ProgressBarTrackHeight
		RingLeast:          20, // Microsoft's guidance for a progress ring
		MenuRadius:         8,  // OverlayCornerRadius
		PopoverRadius:      8,  // OverlayCornerRadius
		TipRadius:          4,  // ControlCornerRadius
		MenuLine:           32,
		MenuEdge:           2,  // MenuFlyoutPresenterThemePadding
		MenuLineInsetX:     4,  // MenuFlyoutItemMargin
		MenuLineInsetY:     2,  // MenuFlyoutItemMargin
		MenuLineRadius:     4,  // ControlCornerRadius
		MenuPadding:        11, // MenuFlyoutItemThemePaddingNarrow's left and right
		MenuMark:           28, // MenuFlyoutItemPlaceholderThemeThickness, and half its Double's 56
		MenuTick:           12, // the CheckGlyph
		MenuArrowRight:     12, // the SubItemChevron
		MenuGap:            24, // MenuFlyoutItemChevronMargin, and the KeyboardAcceleratorTextBlock's margin
		MenuRule:           3,  // MenuFlyoutSeparatorHeight, 1, and MenuFlyoutSeparatorThemePadding, 1 above and below
		MenuLeast:          96, // FlyoutThemeMinWidth
		MenuOffset:         4,
		SubmenuOverlap:     4, // m_subMenuOverlapPixels
		ListLine:           35,
		ListEdge:           4,                                               // ComboBoxDropdownContentMargin
		ListLineInsetX:     5,                                               // the ComboBoxItem's margin
		ListPillWidth:      3,                                               // ComboBoxItemPillWidth
		ListPillHeight:     16,                                              // ComboBoxItemPillHeight
		MenuBarHeight:      40,                                              // MenuBarHeight
		MenuBarInsetX:      4,                                               // MenuBarItemMargin
		MenuBarInsetY:      4,                                               // MenuBarItemMargin
		MenuBarPadding:     10,                                              // MenuBarItemButtonPadding
		PopoverPadding:     Edges{Top: 16, Left: 17, Bottom: 18, Right: 17}, // FlyoutContentPadding inside a 1-pixel border
		TipPadding:         Edges{Top: 7, Left: 10, Bottom: 9, Right: 10},   // ToolTipBorderPadding inside a 1-pixel border
		TipWidth:           300,                                             // ToolTipMaxWidth, 320, less the padding
		Row:                40,                                              // ListViewItemMinHeight
		RowInsetX:          4,                                               // s_backplateMargin, in ListViewBaseItemChrome.cpp
		RowInsetY:          2,                                               // the same
		RowRadius:          4,                                               // ListViewItemCornerRadius
		ListPillPressed:    10,                                              // less s_selectionIndicatorHeightShrinkage, 6
		RowStart:           16,                                              // the ListViewItem's Padding
		RowEnd:             12,                                              // the same
		TableRow:           32,                                              // the Toolkit's DataGridCell's MinHeight
		TableHead:          32,                                              // the Toolkit's DataGridColumnHeader's MinHeight
		HeadArrow:          12,                                              // the SortIcon, at the header's own font size
		TreeRow:            32,                                              // TreeViewItemMinHeight, 28, and TreeViewItemPresenterMargin, 2 above and below
		TreeStep:           16,                                              // TreeViewItem::UpdateIndentation
		TreeArrow:          12,                                              // the box of the CollapsedGlyph
		TreeArrowStart:     18,                                              // TreeViewItemPresenterMargin's 4 and the ExpandCollapseChevron's padding, 14
		TreeText:           44,                                              // the same margin, and the ExpandCollapseChevron's 40
		SidebarRow:         40,                                              // NavigationViewItemOnLeftMinHeight, 36, and NavigationViewItemButtonMargin, 2 above and below
		SidebarSymbol:      16,                                              // NavigationViewItemOnLeftIconBoxHeight
		SidebarStart:       16,                                              // the same margin's 4, and the symbol centred in NavigationViewIconBoxWidth's 40
		SidebarGap:         16,                                              // the rest of those 40, and NavigationViewItemContentPresenterMargin's 4
		SidebarStep:        31,                                              // c_itemIndentation
		SidebarEnd:         18,                                              // the same margin's 4 and the ContentGrid's 14
		SidebarArrow:       12,                                              // the ExpandCollapseChevronIcon
		SidebarArrowRoom:   40,                                              // the ExpandCollapseChevron
		SidebarArrowLast:   true,
		Tab:                40, // the SelectorBarItem: a line of text, its padding and the pill under it
		TabPadding:         12, // SelectorBarItemPadding's left and right
		SymbolButton:       32, // a button's MinHeight, both ways
		SymbolSize:         16, // the AppBarButton's ContentViewbox
		Toolbar:            48, // AppBarThemeCompactHeight
		ToolHeight:         36, // that less AppBarButtonInnerBorderMargin, 6 above and below
		ToolWidth:          36, // as wide as it is tall
		ToolGap:            4,  // the same margin, of two buttons
		ToolPadding:        10, // AppBarButtonContentViewboxMargin's 12, less the same margin
		Header:             48, // TitleBarExpandedHeight
		StatusBar:          24, // WinUI has none; LOOK-4's 4-pixel grid
		CrumbArrow:         12, // BreadcrumbBarChevronFontSize
		CrumbGap:           3,  // BreadcrumbBarChevronPadding's 2, and the item's own 1
		ScrollStrip:        12, // ScrollBarSize
		ScrollThumb:        6,  // the same, less ScrollBarThumbStrokeThickness
		ScrollThumbRest:    2,  // ScrollBarVerticalThumbMinWidth, 8, less the same
		ScrollInset:        3,  // half of ScrollBarThumbStrokeThickness
		ScrollLeast:        30, // ScrollBarVerticalThumbMinHeight
		ScrollArrow:        12, // the VerticalSmallDecrease and VerticalSmallIncrease buttons
		ScrollArrowSize:    6,  // the arrow in ScrollBarButtonArrowIconFontSize, 8
		CardRadius:         4,  // ControlCornerRadius
		LayerRadius:        8,  // NavigationViewContentGridCornerRadius
		DialogRadius:       8,  // OverlayCornerRadius
		DialogPadding:      24, // ContentDialogPadding
		DialogTitleGap:     12, // ContentDialogTitleMargin
		DialogGap:          12,
		DialogButtonGap:    8, // ContentDialogButtonSpacing
		DialogWidth:        420,
		DialogMost:         548, // ContentDialogMaxWidth
		DialogButtonsFill:  true,
		NoticeHeight:       48, // InfoBarMinHeight
		NoticePadding:      16, // InfoBarContentRootPadding
		NoticeSymbol:       16, // InfoBarIconFontSize
		NoticeGap:          14, // InfoBarIconMargin's right
		NoticeEdge:         13, // InfoBarPanelVerticalOrientationPadding's 14, less the line's own room
	}
}

// MacMetrics are macOS 15's sizes for regular-size controls: a 22-point push
// button (21 of bezel and 1 of shadow) and text field with 5-point corners,
// 13-point SF Pro, the 38 × 22 switch, the 14-point check box and radio
// button, a focus ring of one 3-point stroke, the slider's 4-point track and
// 20-point knob, the 13 × 22 stepper, the 6-point progress bar, the spinner
// of eight spokes, menus of 22-point lines, popovers and tooltips, rows of 24
// points with the selection kept 10 from the list's sides, as NSTableView's
// inset style draws them, and sidebar rows of 28. The control sizes are
// unchecked against a Mac.
//
// The type ramp is Apple's macOS text styles: Caption 1 10, Subheadline 11,
// Body 13, Headline 13 bold, Title 3 15, Title 2 17 and Title 1 22.
func MacMetrics() LookMetrics {
	return LookMetrics{
		Family: "SF Pro Text, SF Pro, Helvetica Neue",
		Type: LookRamp{
			Caption:   LookType{10, 400}, // Caption 1
			Small:     LookType{11, 400}, // Subheadline
			Body:      LookType{13, 400}, // Body
			Strong:    LookType{13, 700}, // Headline
			Title:     LookType{15, 400}, // Title 3
			Headline:  LookType{17, 400}, // Title 2
			Display:   LookType{22, 400}, // Title 1
			MaxWeight: 700,
		},
		ControlHeight:      22,
		Radius:             5,
		ButtonPadding:      12,
		IconSize:           14,
		IconGap:            4,
		FieldPaddingLeft:   6,
		FieldPaddingRight:  6,
		FieldPaddingTop:    4,
		FieldPaddingBottom: 4,
		FieldButton:        20,
		FieldButtonInset:   3,
		FieldGlyph:         12,
		ClearCircle:        14,
		ClearCircleGlyph:   8,
		SearchButton:       20,
		SearchEnd:          3,
		Shadow:             1,
		TrackWidth:         38,
		TrackHeight:        22,
		Knob:               20,
		KnobHover:          20,
		KnobPressed:        24,
		SwitchGap:          8,
		FocusOuter:         3,
		CheckSize:          14,
		CheckRadius:        3,
		CheckGlyph:         10,
		CheckGap:           6,
		Dot:                6,
		DotHover:           6,
		DotPressed:         6,
		SelectPadding:      9,
		SelectArrow:        10,
		SelectArrowEnd:     2,
		SelectBoxInset:     2,
		MenuArrow:          9,
		MenuArrowGap:       6,
		SplitPart:          22,
		SliderTrack:        4,
		Thumb:              20,
		StepWidth:          13,
		StepHeight:         11,
		StepGap:            6,
		StepGlyph:          8,
		StepStacked:        true,
		BarHeight:          6,
		BarTrack:           6,
		RingLeast:          20, // between the 16 and 32 points AppKit draws, held to LOOK-7's least
		RingSpokes:         8,
		MenuRadius:         6,
		PopoverRadius:      10,
		TipRadius:          4,
		MenuLine:           22,
		MenuEdge:           4, // with the outline, 5 from the menu's edge
		MenuLineInsetX:     4,
		MenuLineRadius:     4,
		MenuPadding:        9,
		MenuMark:           18,
		MenuTick:           10,
		MenuArrowRight:     10,
		MenuGap:            24,
		MenuRule:           11,
		MenuRuleInset:      13, // in line with the words
		MenuLeast:          96,
		MenuOffset:         4,
		ListLine:           22,
		ListEdge:           4,
		ListLineInsetX:     4,
		MenuBarHeight:      24,
		MenuBarPadding:     10,
		PopoverPadding:     Edges{Top: 16, Left: 16, Bottom: 16, Right: 16},
		TipPadding:         Edges{Top: 4, Left: 7, Bottom: 4, Right: 7},
		TipWidth:           280,
		Row:                24,
		RowInsetX:          10,
		RowRadius:          5,
		RowStart:           16,
		RowEnd:             16,
		TableRow:           24,
		TableHead:          28,
		HeadArrow:          10,
		HeadRuleInset:      6,
		TreeRow:            24,
		TreeStep:           16,
		TreeArrow:          10,
		TreeArrowStart:     16,
		TreeText:           32,
		SidebarRow:         28, // the sidebar's medium size, the default
		SidebarSymbol:      16,
		SidebarStart:       18,
		SidebarGap:         6,
		SidebarStep:        16,
		SidebarEnd:         18,
		SidebarArrow:       10,
		SidebarArrowRoom:   16,
		Tab:                24,
		TabPadding:         10,
		TabInset:           1,
		SymbolButton:       28, // the target Apple's guidelines ask for
		SymbolSize:         16,
		Toolbar:            38,
		ToolHeight:         28,
		ToolWidth:          36,
		ToolGap:            2,
		ToolPadding:        10, // as the guidelines ask round a picture in a button
		Header:             52,
		StatusBar:          22,
		CrumbArrow:         9,
		CrumbGap:           4,
		ScrollStrip:        15, // NSScroller's width, for a bar that is always shown
		ScrollThumb:        8,  // the rest as Chromium draws the Mac's scroll bar
		ScrollThumbRest:    8,
		ScrollInset:        3,
		ScrollLeast:        24,
		CardRadius:         6,
		DialogRadius:       10, // a window's
		DialogPadding:      20,
		DialogTitleGap:     8,
		DialogGap:          12,
		DialogButtonGap:    12,
		DialogWidth:        420,
		DialogMost:         420,
		NoticeHeight:       36,
		NoticePadding:      12,
		NoticeSymbol:       16,
		NoticeGap:          8,
		NoticeEdge:         8,
	}
}

// LookColors are the colours a system look draws its controls with in one
// theme. The words on a control that is not filled with the accent are the
// theme's text colours in every look; these are the grounds, outlines and
// marks, and the words on the accent.
type LookColors struct {
	// Fill is a button's or text field's ground at rest, FillHover under the
	// pointer, FillPressed while pressed and FillDisabled when it cannot be
	// used. FillInput is a text field's ground while it holds the caret, and
	// the Mac's at rest as well.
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
	// BoxOff, BoxOffHover, BoxOffPressed and BoxOffDisabled fill a check box
	// that is not ticked and a radio button that is not chosen; BoxStroke,
	// BoxStrokePressed and BoxStrokeDisabled outline it. Ticked or chosen,
	// it is filled with the accent (Accent and the states after it) and
	// marked in OnAccent; BoxOnDisabled fills a disabled one and
	// MarkOnDisabled marks it.
	BoxOff, BoxOffHover, BoxOffPressed, BoxOffDisabled Tint
	BoxStroke, BoxStrokePressed, BoxStrokeDisabled     Tint
	BoxOnDisabled, MarkOnDisabled                      Tint
	// Groove is a slider's track past its thumb and GrooveDisabled the same
	// on a disabled slider; the track up to the thumb is the accent (Accent
	// and the states after it, TrackOnDisabled on a disabled one). Thumb,
	// ThumbPressed and ThumbDisabled fill the thumb's disc, which hides the
	// track below it and so is a solid colour.
	Groove, GrooveDisabled             Tint
	Thumb, ThumbPressed, ThumbDisabled Tint
	// BarTrack is a progress bar's track and BarStroke its outline. The fill
	// is the accent, Critical where a problem holds the work up, and Caution
	// while it is paused; a look with no Caution has no colour of its own for
	// that, and takes the theme's warning colour.
	BarTrack, BarStroke, Caution Tint
	// SurfaceStroke outlines a menu, a popover and a tooltip, and Divider is
	// the line between a menu's groups.
	SurfaceStroke, Divider Tint
	// MenuLit is the ground of a menu's lit line and OnMenuLit what is drawn
	// on it; a look whose OnMenuLit is nothing draws the line's words and
	// symbols on it as on any other line.
	MenuLit, OnMenuLit Tint
	// RowHover is the ground of a row under the pointer, for a look that
	// draws one. RowLit is that of a selected row in a list that holds the
	// keyboard and RowRest that of one in a list that does not. OnRowLit and
	// OnRowRest are the words on them; a look whose words are nothing draws
	// them as on any other row. RowStripe is drawn under every other row of
	// a wide table.
	RowHover, RowLit, OnRowLit, RowRest, OnRowRest, RowStripe Tint
	// SidebarLit is the ground of the selected place in the sidebar and
	// OnSidebarLit its words and symbol; where that is nothing the words are
	// as on any other place and the symbol is in the accent.
	SidebarLit, OnSidebarLit Tint
	// Lit is the ground of a chosen tab, of the settings pane shown and of a
	// symbol button that is on, and OnLit what is drawn on it; a look whose
	// OnLit is nothing draws them as on any other ground. A look whose Lit is
	// nothing marks the first two with the accent pill
	// (LookMetrics.SegmentPillWidth) and fills the button with the accent.
	Lit, OnLit Tint
	// ScrollThumb is the handle of a scroll bar, and ScrollThumbHeld the same
	// under the pointer and while it is dragged. ScrollTrack is the ground of
	// the bar's strip and ScrollEdge the line along its inner edge, for a look
	// that always draws them; Windows draws the popup colour under a bar the
	// pointer is on.
	ScrollThumb, ScrollThumbHeld, ScrollTrack, ScrollEdge Tint
	// Shadow is drawn under a button, a check box and a radio button, as
	// the Mac does.
	Shadow Tint
	// Words is the colour of a link and of other words in the accent, a
	// shade of it that can be read. TextLit is the ground of selected text and
	// OnTextLit its words; a look that leaves selected words in their own
	// colour has no OnTextLit.
	Words, TextLit, OnTextLit Tint
	// FocusOuter and FocusInner colour the focus ring's two strokes.
	FocusOuter, FocusInner Tint
	// Critical is the system's red, for a control in error and a button that
	// destroys something.
	Critical Tint
	// CardStroke outlines a card and the layer the main content is drawn on.
	CardStroke Tint
	// Dialog is a dialog's ground and DialogStroke its outline. DialogTop is
	// drawn over the ground down to the line above the buttons, for a look
	// that sets its buttons on a strip of their own. Smoke is drawn over the
	// window behind a dialog.
	Dialog, DialogTop, DialogStroke, Smoke Tint
	// Info, Good, Wait and Stop are the grounds of a notice that informs, says
	// something went well, warns and says something is wrong, and Success the
	// symbol of the second; the others' symbols are the accent, Caution and
	// Critical. A look with none of them draws a notice on the ground of a
	// card, its symbol in the theme's colour for what it says.
	Info, Good, Wait, Stop, Success Tint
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
	BoxOff:               argb("#06000000"), // ControlAltFillColorSecondary
	BoxOffHover:          argb("#0F000000"), // ControlAltFillColorTertiary
	BoxOffPressed:        argb("#18000000"), // ControlAltFillColorQuarternary
	BoxOffDisabled:       argb("#00FFFFFF"), // ControlAltFillColorDisabled
	BoxStroke:            argb("#72000000"), // ControlStrongStrokeColorDefault
	BoxStrokePressed:     argb("#37000000"), // ControlStrongStrokeColorDisabled
	BoxStrokeDisabled:    argb("#37000000"), // ControlStrongStrokeColorDisabled
	BoxOnDisabled:        argb("#37000000"), // AccentFillColorDisabled
	MarkOnDisabled:       argb("#FFFFFF"),   // TextOnAccentFillColorDisabled
	Groove:               argb("#72000000"), // ControlStrongFillColorDefault
	GrooveDisabled:       argb("#51000000"), // ControlStrongFillColorDisabled
	Thumb:                argb("#FFFFFF"),   // ControlSolidFillColorDefault
	ThumbPressed:         argb("#FFFFFF"),   // ControlSolidFillColorDefault
	ThumbDisabled:        argb("#FFFFFF"),   // ControlSolidFillColorDefault
	BarTrack:             argb("#72000000"), // ControlStrongStrokeColorDefault
	Caution:              argb("#9D5D00"),   // SystemFillColorCaution
	SurfaceStroke:        argb("#0F000000"), // SurfaceStrokeColorFlyout
	Divider:              argb("#0F000000"), // DividerStrokeColorDefault
	MenuLit:              argb("#09000000"), // SubtleFillColorSecondary
	RowHover:             argb("#09000000"), // SubtleFillColorSecondary
	RowLit:               argb("#09000000"), // SubtleFillColorSecondary
	RowRest:              argb("#09000000"), // SubtleFillColorSecondary
	SidebarLit:           argb("#09000000"), // SubtleFillColorSecondary
	ScrollThumb:          argb("#72000000"), // ControlStrongFillColorDefault
	ScrollThumbHeld:      argb("#72000000"), // ControlStrongFillColorDefault
	Words:                argb("#003E92"),   // AccentTextFillColorPrimary
	TextLit:              argb("#0078D4"),   // AccentFillColorSelectedTextBackground
	OnTextLit:            argb("#FFFFFF"),   // TextOnAccentFillColorSelectedText
	FocusOuter:           argb("#E4000000"), // FocusStrokeColorOuter
	FocusInner:           argb("#B3FFFFFF"), // FocusStrokeColorInner
	Critical:             argb("#C42B1C"),   // SystemFillColorCritical
	CardStroke:           argb("#0F000000"), // CardStrokeColorDefault
	Dialog:               argb("#F3F3F3"),   // SolidBackgroundFillColorBase
	DialogTop:            argb("#FFFFFF"),   // LayerFillColorAlt
	DialogStroke:         argb("#66757575"), // SurfaceStrokeColorDefault
	Smoke:                argb("#4D000000"), // SmokeFillColorDefault
	Info:                 argb("#80F6F6F6"), // SystemFillColorAttentionBackground
	Good:                 argb("#DFF6DD"),   // SystemFillColorSuccessBackground
	Wait:                 argb("#FFF4CE"),   // SystemFillColorCautionBackground
	Stop:                 argb("#FDE7E9"),   // SystemFillColorCriticalBackground
	Success:              argb("#0F7B0F"),   // SystemFillColorSuccess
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
	BoxOff:               argb("#19000000"),
	BoxOffHover:          argb("#0BFFFFFF"),
	BoxOffPressed:        argb("#12FFFFFF"),
	BoxOffDisabled:       argb("#00FFFFFF"),
	BoxStroke:            argb("#8BFFFFFF"),
	BoxStrokePressed:     argb("#28FFFFFF"),
	BoxStrokeDisabled:    argb("#28FFFFFF"),
	BoxOnDisabled:        argb("#28FFFFFF"),
	MarkOnDisabled:       argb("#87FFFFFF"),
	Groove:               argb("#8BFFFFFF"),
	GrooveDisabled:       argb("#3FFFFFFF"),
	Thumb:                argb("#454545"),
	ThumbPressed:         argb("#454545"),
	ThumbDisabled:        argb("#454545"),
	BarTrack:             argb("#8BFFFFFF"),
	Caution:              argb("#FCE100"),
	SurfaceStroke:        argb("#33000000"),
	Divider:              argb("#15FFFFFF"),
	MenuLit:              argb("#0FFFFFFF"),
	RowHover:             argb("#0FFFFFFF"),
	RowLit:               argb("#0FFFFFFF"),
	RowRest:              argb("#0FFFFFFF"),
	SidebarLit:           argb("#0FFFFFFF"),
	ScrollThumb:          argb("#8BFFFFFF"),
	ScrollThumbHeld:      argb("#8BFFFFFF"),
	Words:                argb("#99EBFF"),
	TextLit:              argb("#0078D4"),
	OnTextLit:            argb("#FFFFFF"),
	FocusOuter:           argb("#FFFFFF"),
	FocusInner:           argb("#B3000000"),
	Critical:             argb("#FF99A4"),
	CardStroke:           argb("#19000000"),
	Dialog:               argb("#202020"),
	DialogTop:            argb("#0DFFFFFF"),
	DialogStroke:         argb("#66757575"),
	Smoke:                argb("#4D000000"),
	Info:                 argb("#08FFFFFF"),
	Good:                 argb("#393D1B"),
	Wait:                 argb("#433519"),
	Stop:                 argb("#442726"),
	Success:              argb("#6CCB5F"),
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
	BoxOff:               argb("#FFFFFF"), // as the push button's bezel
	BoxOffHover:          argb("#FFFFFF"),
	BoxOffPressed:        argb("#E5E5E5"),
	BoxOffDisabled:       argb("#80FFFFFF"),
	BoxStroke:            argb("#33000000"), // as the text field's outline
	BoxStrokePressed:     argb("#33000000"),
	BoxStrokeDisabled:    argb("#1A000000"),
	BoxOnDisabled:        argb("#59007AFF"), // as a disabled switch that is on
	MarkOnDisabled:       argb("#FFFFFF"),
	Groove:               argb("#17000000"), // as a switch that is off
	GrooveDisabled:       argb("#0D000000"),
	Thumb:                argb("#FFFFFF"),
	ThumbPressed:         argb("#F0F0F0"),
	ThumbDisabled:        argb("#FFFFFF"),
	BarTrack:             argb("#17000000"),
	BarStroke:            argb("#0F000000"),
	SurfaceStroke:        argb("#26000000"),
	Divider:              argb("#1A000000"),
	MenuLit:              argb("#007AFF"),
	OnMenuLit:            argb("#FFFFFF"),
	RowLit:               argb("#0063E1"), // selectedContentBackgroundColor
	OnRowLit:             argb("#FFFFFF"),
	RowRest:              argb("#DCDCDC"),   // unemphasizedSelectedContentBackgroundColor
	OnRowRest:            argb("#000000"),   // unemphasizedSelectedTextColor
	RowStripe:            argb("#0B000000"), // alternatingContentBackgroundColors' second
	SidebarLit:           argb("#1A000000"),
	Lit:                  argb("#1A000000"),
	ScrollThumb:          argb("#3A000000"),
	ScrollThumbHeld:      argb("#80000000"),
	ScrollTrack:          argb("#05000000"),
	ScrollEdge:           argb("#17000000"),
	Shadow:               argb("#1F000000"),
	Words:                argb("#0068DA"), // linkColor
	TextLit:              argb("#B3D7FF"), // selectedTextBackgroundColor
	FocusOuter:           argb("#80007AFF"),
	Critical:             argb("#FF3B30"),
	CardStroke:           argb("#1A000000"),
	Dialog:               argb("#ECECEC"), // windowBackgroundColor
	DialogStroke:         argb("#26000000"),
	Smoke:                argb("#33000000"),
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
	BoxOff:               argb("#40FFFFFF"),
	BoxOffHover:          argb("#40FFFFFF"),
	BoxOffPressed:        argb("#59FFFFFF"),
	BoxOffDisabled:       argb("#1FFFFFFF"),
	BoxStroke:            argb("#33FFFFFF"),
	BoxStrokePressed:     argb("#33FFFFFF"),
	BoxStrokeDisabled:    argb("#1AFFFFFF"),
	BoxOnDisabled:        argb("#590A84FF"),
	MarkOnDisabled:       argb("#80FFFFFF"),
	Groove:               argb("#26FFFFFF"),
	GrooveDisabled:       argb("#14FFFFFF"),
	Thumb:                argb("#DCDCDC"), // as the knob of a switch that is off
	ThumbPressed:         argb("#FFFFFF"),
	ThumbDisabled:        argb("#808080"),
	BarTrack:             argb("#26FFFFFF"),
	BarStroke:            argb("#0FFFFFFF"),
	SurfaceStroke:        argb("#33FFFFFF"),
	Divider:              argb("#1AFFFFFF"),
	MenuLit:              argb("#0A84FF"),
	OnMenuLit:            argb("#FFFFFF"),
	RowLit:               argb("#0058D0"),
	OnRowLit:             argb("#FFFFFF"),
	RowRest:              argb("#464646"),
	OnRowRest:            argb("#FFFFFF"),
	RowStripe:            argb("#0DFFFFFF"),
	SidebarLit:           argb("#1FFFFFFF"),
	Lit:                  argb("#1FFFFFFF"),
	ScrollThumb:          argb("#59FFFFFF"),
	ScrollThumbHeld:      argb("#80FFFFFF"),
	ScrollTrack:          argb("#0DFFFFFF"),
	ScrollEdge:           argb("#1AFFFFFF"),
	Shadow:               argb("#33000000"),
	Words:                argb("#419CFF"),
	TextLit:              argb("#3F638B"),
	FocusOuter:           argb("#800A84FF"),
	Critical:             argb("#FF453A"),
	CardStroke:           argb("#1AFFFFFF"),
	Dialog:               argb("#323232"), // windowBackgroundColor
	DialogStroke:         argb("#33FFFFFF"),
	Smoke:                argb("#66000000"),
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
	case Sepia:
		c := windowsLight
		c.Dialog, c.DialogTop = Solid(t.PanelBackground), Solid(t.PopupBackground)
		return c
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
	case Sepia:
		c := macLight
		c.Dialog = Solid(t.PopupBackground)
		return c
	}
	return macLight
}

// WindowsSurfaces are a resolved theme's colours with Windows' own grounds in
// place of the theme's, in the light and the dark theme: the solid colours
// Windows 11 draws where its materials, which show what is behind the window,
// are turned off. The window's furniture (its header, sidebar and status bar)
// is on the base, the colour Mica falls back to, and its main content on a
// layer above that; a card is above the layer, and a menu or a popover has the
// colour Acrylic falls back to. The sepia and the high-contrast theme keep
// their own grounds.
//
// The theme's text and lines stay its own but for those that would fall below
// the contrast the theme holds them to, on the layer or on a card: each of
// these is a few steps darker on light, or lighter on dark.
func WindowsSurfaces(resolved string, t Tokens) Tokens {
	switch resolved {
	case Light:
		return t.on(grounds{
			base:    palette.Hex("#F3F3F3"), // SolidBackgroundFillColorBase
			content: palette.Hex("#F9F9F9"), // LayerFillColorDefault over the base
			card:    palette.Hex("#FDFDFD"), // CardBackgroundFillColorDefault over the layer
			popup:   palette.Hex("#F9F9F9"), // AcrylicInAppFillColorDefault's fallback
			rule:    palette.Hex("#DEDEDE"),
			hover:   t.HoverTint,
			block:   palette.Hex("#F0F0F0"), // SubtleFillColorSecondary over the layer
			code:    palette.Hex("#FFFFFF"),
			chip:    t.ChipBackground,
			off:     palette.Hex("#9F9F9F"), // TextFillColorDisabled over the layer
			faint:   palette.Hex("#727272"),
			edge:    palette.Hex("#909090"),
			glyph:   palette.Hex("#7C8E9D"),
			success: palette.Hex("#188348"),
			warning: palette.Hex("#A76200"),
			danger:  t.Danger,
			added:   palette.Hex("#1E793C"),
			removed: t.RemovedText,
		})
	case Dark:
		return t.on(grounds{
			base:    palette.Hex("#202020"),
			content: palette.Hex("#282828"),
			card:    palette.Hex("#333333"),
			popup:   palette.Hex("#2C2C2C"),
			rule:    palette.Hex("#474747"),
			hover:   palette.Hex("#3D3D3D"),
			block:   palette.Hex("#303030"),
			code:    palette.Hex("#1E1E1E"),
			chip:    palette.Hex("#1D1D1D"),
			off:     palette.Hex("#767676"),
			faint:   palette.Hex("#9B9B9B"),
			edge:    palette.Hex("#7C7C7C"),
			glyph:   t.MutedGlyph,
			success: t.Success,
			warning: t.Warning,
			danger:  palette.Hex("#F17858"),
			added:   t.AddedText,
			removed: palette.Hex("#F5897F"),
		})
	}
	return t
}

// MacSurfaces are a resolved theme's colours with the Mac's own grounds, as
// WindowsSurfaces gives Windows'. The window's furniture has AppKit's window
// background, its main content the ground of a list or of text, and a card
// the ground AppKit draws under every other row of a list. The values are
// those AppKit printed on a Mac running macOS 11 and 12, and a menu's on light
// the one WebKit's tests drew (docs/system-look-plan.md, "Sources"). No value
// was found for a menu on dark, which has the window background here.
func MacSurfaces(resolved string, t Tokens) Tokens {
	switch resolved {
	case Light:
		return t.on(grounds{
			base:    palette.Hex("#ECECEC"), // windowBackgroundColor
			content: palette.Hex("#FFFFFF"), // controlBackgroundColor
			card:    palette.Hex("#F4F5F5"), // alternatingContentBackgroundColors[1]
			popup:   palette.Hex("#F6F6F6"),
			rule:    palette.Hex("#DADADA"),
			hover:   palette.Hex("#E0E0E0"),
			block:   t.BlockHoverTint,
			code:    t.CodePanelBackground,
			chip:    t.ChipBackground,
			off:     t.TextDisabled,
			faint:   palette.Hex("#707070"),
			edge:    palette.Hex("#8D8D8D"),
			glyph:   palette.Hex("#778A99"),
			success: palette.Hex("#128045"),
			warning: palette.Hex("#A75E00"),
			danger:  t.Danger,
			added:   palette.Hex("#137236"),
			removed: t.RemovedText,
		})
	case Dark:
		return t.on(grounds{
			base:    palette.Hex("#323232"),
			content: palette.Hex("#1E1E1E"),
			card:    palette.Hex("#292929"),
			popup:   palette.Hex("#323232"),
			rule:    palette.Hex("#424242"),
			hover:   palette.Hex("#404040"),
			block:   t.BlockHoverTint,
			code:    t.CodePanelBackground,
			chip:    t.ChipBackground,
			off:     palette.Hex("#6A6A6A"),
			faint:   palette.Hex("#909090"),
			edge:    palette.Hex("#727272"),
			glyph:   t.MutedGlyph,
			success: t.Success,
			warning: t.Warning,
			danger:  palette.Hex("#E16D61"),
			added:   t.AddedText,
			removed: palette.Hex("#FA8D82"),
		})
	}
	return t
}

// grounds are the colours a system look draws a window's surfaces with, and
// the theme's text and lines as they are drawn on them.
type grounds struct {
	// base is the ground of the window's header, sidebar, status bar and
	// other panels, content that of its main content, card that of a card
	// and popup that of a menu, a popover and a tooltip.
	base, content, card, popup palette.Color
	// rule is the outline of what is not drawn as the system draws it, such as
	// the empty part of a bar, and can be seen on a card too; the lines between
	// a window's parts are LookColors.Divider. hover is the ground of something under the
	// pointer, block the fainter one of a block of a document, and code the
	// ground of a block of code.
	rule, hover, block, code palette.Color
	// chip is the ground of a neutral chip button and of the empty part of a
	// bar, and off the words on what cannot be used.
	chip, off palette.Color
	// faint is the faintest text, edge a control's outline and the bar beside
	// a quotation, and glyph a muted symbol.
	faint, edge, glyph palette.Color
	// The colours that mean something, and a diff's figures.
	success, warning, danger, added, removed palette.Color
}

// on is the theme's colours drawn on a system look's grounds.
func (t Tokens) on(g grounds) Tokens {
	t.WindowBackground, t.HatchAlt = g.content, g.content
	t.PanelBackground, t.FooterBackground = g.base, g.base
	t.ListBackground, t.PopupBackground = g.card, g.popup
	t.Border, t.HoverTint, t.BlockHoverTint, t.CodePanelBackground = g.rule, g.hover, g.block, g.code
	t.ChipBackground, t.TextDisabled = g.chip, g.off
	t.TextFaint, t.MutedGlyph = g.faint, g.glyph
	t.BorderStrong, t.QuoteBar, t.Marker = g.edge, g.edge, g.edge
	t.Success, t.Warning, t.Danger = g.success, g.warning, g.danger
	t.AddedText, t.RemovedText = g.added, g.removed
	return t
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
		BoxOff:               Solid(t.WindowBackground),
		BoxOffHover:          Solid(t.HoverTint),
		BoxOffPressed:        Solid(t.SelectionTint),
		BoxOffDisabled:       Solid(t.WindowBackground),
		BoxStroke:            Solid(t.BorderStrong),
		BoxStrokePressed:     Solid(t.BorderStrong),
		BoxStrokeDisabled:    Solid(t.Border),
		BoxOnDisabled:        Solid(t.ChipBackground),
		MarkOnDisabled:       Solid(t.TextDisabled),
		Groove:               Solid(t.BorderStrong),
		GrooveDisabled:       Solid(t.Border),
		Thumb:                Solid(t.WindowBackground),
		ThumbPressed:         Solid(t.SelectionTint),
		ThumbDisabled:        Solid(t.WindowBackground),
		BarTrack:             Solid(t.WindowBackground),
		BarStroke:            Solid(t.BorderStrong),
		SurfaceStroke:        Solid(t.BorderStrong),
		Divider:              Solid(t.Border),
		MenuLit:              Solid(t.Accent),
		OnMenuLit:            Solid(t.OnAccent),
		RowLit:               Solid(t.Accent),
		OnRowLit:             Solid(t.OnAccent),
		RowRest:              Solid(t.Accent),
		OnRowRest:            Solid(t.OnAccent),
		SidebarLit:           Solid(t.Accent),
		OnSidebarLit:         Solid(t.OnAccent),
		Lit:                  Solid(t.Accent),
		OnLit:                Solid(t.OnAccent),
		ScrollThumb:          Solid(t.BorderStrong),
		ScrollThumbHeld:      Solid(t.Accent),
		ScrollEdge:           Solid(t.Border),
		Words:                Solid(t.Link),
		TextLit:              Solid(t.SelectionActiveTint),
		FocusOuter:           Solid(t.FocusRing),
		Critical:             Solid(t.Danger),
		CardStroke:           Solid(t.Border),
		Dialog:               Solid(t.PopupBackground),
		DialogStroke:         Solid(t.BorderStrong),
		Smoke:                Tint{Color: t.WindowBackground, Share: 0.8}, // ContentDialogSmokeFill
	}
	if inner {
		c.FocusInner = Solid(t.WindowBackground)
		c.RowHover = Solid(t.HoverTint)
		c.Lit, c.OnLit, c.ScrollEdge = Tint{}, Tint{}, Tint{}
		// Windows' track is a line a pixel thick, with no room for a ground
		// inside an outline.
		c.BarTrack, c.BarStroke = Solid(t.BorderStrong), Tint{}
	}
	return c
}

// LookAccent is an accent colour the desktop is set to, in one theme: Fill is
// what the system fills a control with. Words, for links, and Lit, under
// selected text, are the shades Windows keeps for them; a desktop that says
// neither leaves them without a share, and they are worked out from Fill.
type LookAccent struct {
	Fill       palette.Color
	Words, Lit Tint
}

// WithAccent is the colours with an accent of the reader's own in place of
// the system's default one. Every fill drawn in the default accent (at rest,
// under the pointer, pressed, a disabled switch or box that is on, and the
// Mac's focus ring) takes the new colour at the same strength; a shade of its
// own, as the Mac has for a pressed button and a selected row, keeps the
// lightness step it had from the default.
//
// On windows, links and selected text take the accent's own shades, and the
// words and the knob on the accent are white or black, whichever contrasts
// more with it, which is always 4.5:1 or more. Otherwise the words keep the
// system's own colour, as the Mac keeps white (L-3 in
// docs/system-look-plan.md) and its link blue, and the ground of selected text
// moves with the accent by the share of it the Mac draws there.
func (c LookColors) WithAccent(a LookAccent, windows bool) LookColors {
	accent, old := a.Fill, c.Accent.Color
	if accent.Equal(old) {
		return c
	}
	for _, t := range []*Tint{&c.Accent, &c.AccentHover, &c.AccentPressed, &c.TrackOnDisabled, &c.BoxOnDisabled, &c.MenuLit, &c.FocusOuter} {
		if t.Color.Equal(old) {
			t.Color = accent
		}
	}
	// A shade's step from the default accent, in OKLCH lightness, taken from
	// the new accent.
	step := func(shade palette.Color) palette.Color {
		p := palette.ToOklch(accent)
		p.L = min(1, max(0, p.L+palette.ToOklch(shade).L-palette.ToOklch(old).L))
		return palette.FromOklch(p)
	}
	if !c.AccentPressed.Color.Equal(accent) {
		c.AccentPressed.Color = step(c.AccentPressed.Color)
	}
	if c.OnRowLit.Shown() {
		c.RowLit.Color = step(c.RowLit.Color)
	}
	if !windows {
		move := func(lit, from, to float64) float64 { return min(1, max(0, lit+macTextLitShare*(to-from))) }
		lit, words := c.TextLit.Color, lightTable.TextPrimary
		if LabelOn(lit).Equal(white) {
			words = darkTable.TextPrimary
		}
		c.TextLit.Color = shown(palette.Color{R: move(lit.R, old.R, accent.R), G: move(lit.G, old.G, accent.G), B: move(lit.B, old.B, accent.B)}, wordFloor, words)
		return c
	}
	if c.Words = Solid(step(c.Words.Color)); a.Words.Shown() {
		c.Words = a.Words
	}
	if c.TextLit = Solid(step(c.TextLit.Color)); a.Lit.Shown() {
		c.TextLit = a.Lit
	}
	// Windows keeps the words white on every accent, so they turn black only
	// where white cannot be read.
	if palette.ContrastRatio(c.OnTextLit.Color, c.TextLit.Color) < wordFloor {
		c.OnTextLit.Color = wordsOn(c.TextLit.Color)
	}
	words := wordsOn(accent)
	for _, t := range []*Tint{&c.OnAccent, &c.OnAccentPressed, &c.KnobOn} {
		t.Color = words
	}
	return c
}

// macTextLitShare is how much of the accent is in the ground the Mac draws
// under selected text: selectedTextBackgroundColor is the accent at this
// strength over white on light, and over a grey on dark.
const macTextLitShare = 0.3

// WithAccentOf returns the table with a system look's accent in place of the
// theme's own, so that the components neither system has (a badge, a chip, a
// bar of data) are drawn in the colour of the controls around them: the
// accent, its words, links, the focus ring, and the grounds of what is
// selected. The high-contrast theme keeps its own.
//
// The desktop's accent can be any colour, and a bar of data in it has to be
// seen. So the accent is the look's own where that reaches 3:1 on every ground
// marks are drawn on, as each system's default does, and otherwise the
// nearest shade of it that does; a link reaches 4.5:1 in the same way.
func (t Tokens) WithAccentOf(resolved string, c LookColors) Tokens {
	if resolved == HighContrast {
		return t
	}
	fill := c.Accent.Over(t.WindowBackground)
	t.Accent = shown(fill, markFloor, t.Surfaces()...)
	if t.OnAccent = c.OnAccent.Over(t.Accent); palette.ContrastRatio(t.OnAccent, t.Accent) < accentWordFloor {
		t.OnAccent = LabelOn(t.Accent)
	}
	t.Link = shown(c.Words.Over(t.WindowBackground), wordFloor, t.WindowBackground, t.PanelBackground, t.ListBackground, t.PopupBackground)
	// Windows' ring is black or white. The Mac's is the accent at half
	// strength, which a ring one pixel thick could not be seen in.
	if t.FocusRing = t.Accent; c.FocusInner.Shown() {
		t.FocusRing = c.FocusOuter.Over(t.WindowBackground)
	}
	s := lightAccentShares
	if resolved == Dark {
		s = darkAccentShares
	}
	on := func(share float64) palette.Color { return Tint{Color: fill, Share: share}.Over(t.WindowBackground) }
	t.FocusTint, t.SelectionTint, t.BlockSelectionTint, t.SelectionActiveTint = on(s.focus), on(s.selected), on(s.block), on(s.active)
	t.SelectionActiveTint = shown(t.SelectionActiveTint, wordFloor, t.TextPrimary)
	return t
}

// markFloor is the least contrast of a mark or a control's edge with what is
// behind it, and wordFloor that of words (WCAG 2.1 AA). accentWordFloor is
// where the Mac's white words on its accent give way to Kvit's own choice,
// below what they reach on Apple's blue (L-3).
const markFloor, wordFloor, accentWordFloor = 3.0, 4.5, 3.5

// accentShares is how much of the accent is in each of the theme's tinted
// grounds, as it is in Kvit's own tables.
type accentShares struct{ focus, selected, block, active float64 }

var (
	lightAccentShares = accentShares{focus: 0.1, selected: 0.18, block: 0.18, active: 0.3}
	darkAccentShares  = accentShares{focus: 0.16, selected: 0.28, block: 0.26, active: 0.38}
)

// Readable is the nearest shade of a colour that words can be read in on every
// one of the grounds, at 4.5:1 or more, and the colour itself where it can.
func Readable(c palette.Color, grounds ...palette.Color) palette.Color {
	return shown(c, wordFloor, grounds...)
}

// shown is the nearest shade of a colour, darker beside light colours and
// lighter beside dark ones, that contrasts with every one of the others by
// floor, and the colour itself where it does.
func shown(c palette.Color, floor float64, others ...palette.Color) palette.Color {
	const step = 0.01
	darker := LabelOn(others[0]).Equal(nearBlack)
	p := palette.ToOklch(c)
	for _, o := range others {
		for palette.ContrastRatio(c, o) < floor && (darker && p.L > 0 || !darker && p.L < 1) {
			if darker {
				p.L = max(0, p.L-step)
			} else {
				p.L = min(1, p.L+step)
			}
			c = palette.FromOklch(p)
		}
	}
	return c
}

// wordsOn is white or black, whichever contrasts more with a fill.
func wordsOn(fill palette.Color) palette.Color {
	white, black := palette.Hex("#ffffff"), palette.Hex("#000000")
	if palette.ContrastRatio(black, fill) > palette.ContrastRatio(white, fill) {
		return black
	}
	return white
}
