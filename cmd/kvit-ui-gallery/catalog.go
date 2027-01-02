package main

import (
	"embed"
	"go/ast"
	"go/parser"
	"go/token"
	"reflect"
	"runtime"
	"strings"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/richardwilkes/unison"
)

// specimen is one state or use of a component worth looking at: a caption,
// and the function that builds it. The function's own source is the code
// sample shown beside it, so a sample is always code that compiles.
type specimen struct {
	caption string
	build   func(ui *kvitui.UI) unison.Paneler
	// grows gives the specimen, which is held to a height that suits Kvit's
	// own look, the height it needs in a system look.
	grows bool
	// sourceOnly shows the code without drawing it, for the one thing a page
	// cannot draw: a window, which has no place inside another window. The
	// gallery's tests still build and run it.
	sourceOnly bool
}

// entry is one component's page.
type entry struct {
	name      string
	group     string
	summary   string
	specimens []specimen
}

// catalog is every component that has a page; --catalog writes them in this
// order.
var catalog = []entry{
	{
		name:    "KvitLabel",
		group:   "Foundation",
		summary: "A run of chrome text at one of the seven type roles. It sets its words in the interface's font and, unless it wraps, cuts them short with an ellipsis where they do not fit. `Middle` cuts one line short in its middle, `MaxLines` a wrapping label after so many lines, and a label cut short shows its whole text as a tooltip unless `NoTooltip` says not. `Italic`, `Align`, `WeightedMono` and `Size` change how the text is set; `Top` and `WrapOwnWidth` how a wrapping label sits and how wide it asks to be. `Name`, `Heading` and `Ignored` say what a screen reader is told, `EmptyTakesNoRoom` makes an empty label vanish, and `SetText` changes the words and lays out again.",
		specimens: []specimen{
			{caption: "The seven roles", build: labelRoles},
			{caption: "Monospace and tabular numerals", build: labelMonoAndTabular},
			{caption: "Content the reader may copy, selected by a press", build: labelSelectable},
			{caption: "Cut short at its end, in its middle, and after two lines", build: labelCutShort},
			{caption: "Italic, aligned, and monospace with a weight", build: labelItalicAndAligned},
			{caption: "What a screen reader is told, and a line that takes no room while empty", build: labelForScreenReaders},
		},
	},
	{
		name:    "KvitIcon",
		group:   "Foundation",
		summary: "A symbol asked for by what it means rather than by what it looks like. The font is embedded in the library, so nothing has to be added to an application. For a mark the font has no symbol for, such as another program's logo in one colour, an app draws a panel of its own and asks `UI.WordInk` for the colour, which is the one words have where the panel stands: the Mac look writes the words of a selected row in white while its list holds the keyboard. A logo given to a menu line or an option of a select or a segmented control as its `Picture` goes through `InkPicture`, which does the same.",
		specimens: []specimen{
			{caption: "At the sizes the chrome uses", build: iconSizes},
			{caption: "An unrecognised name is visible, not blank", build: iconUnknown},
			{caption: "A logo the app draws, in the colour of the words beside it", build: iconOwnLogo},
		},
	},
	{
		name:    "KvitIconButton",
		group:   "Foundation",
		summary: "A button whose whole label is a symbol. A real button, so it takes tab focus and a screen reader is told it is there; `Label` fills both the accessible name and the tooltip shown on pointer hover, and `Explanation` is the second sentence beside it. `Dense` draws the symbol at the 13 every symbol beside words in this library is drawn at, rather than at 18.",
		specimens: []specimen{
			{caption: "Quiet, ordinary and checked", build: iconButtonForms},
			{caption: "Two symbol sizes", build: iconButtonSizes},
			{caption: "A second sentence, where the name is not enough", build: iconButtonExplanation},
		},
	},
	{
		name:    "KvitLink",
		group:   "Foundation",
		summary: "Use a link to open a page, window or help topic. It can start with a symbol. Hover or move keyboard focus to a shortened link to see its full name. If you set `Explanation`, the tooltip shows it below the name or on its own when the name fits. A screen reader announces it as the link's description.",
		specimens: []specimen{
			{caption: "Plain, symbolic and keyboard-focused", build: linkForms},
			{caption: "Elided in a narrow column", build: linkElided},
		},
	},
	{
		name:    "KvitStack",
		group:   "Structure",
		summary: "Panels top to bottom, a gap apart, each as wide as the stack (`Stack`, or `NewStackLayout` on a panel of your own). Unlike a column, a hidden child takes no room and no gap, so a part comes and goes by its `Hidden` field alone. A child says more with `StackData`: `OwnWidth` and `OwnWidthEnd` keep it at its own width at either end, `Left` and `Right` keep room clear beside it, and `Wide` exempts it from the stack's `MaxWidth`, which holds the others to a reading column. `SkipEmpty` also leaves out a child that asks for no height.",
		specimens: []specimen{
			{caption: "A hidden part, and parts at their own width", build: stackShownAndHidden},
			{caption: "Held to a reading column, with one part reaching further", build: stackReadingColumn},
		},
	},
	{
		name:    "KvitTransition",
		group:   "Structure",
		summary: "Show where items go when a list changes. Wrap the list in `NewTransition` and call `Change` around the update. Give each item a unique `RefKey` and keep it when you rebuild the item as a row or card. Leave the groups around the items unkeyed. If the update scrolls to the top, wrap the scrolling region. An item removed shrinks a little as it fades, and the others close the gap a moment later. An item on its way has the colour of the surface behind it, so the words it passes do not show through. In the window's body, its sidebar or a `Panel` that colour is found by itself; set `Ground` on any other surface, such as `InkListBackground` in a card. With reduced motion the change appears at once.",
		specimens: []specimen{
			{caption: "Choose a row to open it as a card, or press Done to finish a task", build: transitionTasks},
		},
	},
	{
		name:    "KvitLine",
		group:   "Structure",
		summary: "Panels side by side, a gap apart, centred on the line (`Line`, or `NewLineLayout`). A hidden child takes no room and no gap. `Grow` and `GrowShare` give a child the width the others leave, `FixedWidth` holds one to a width, and any other keeps its own. The options reproduce what lines in the applications do: `GrowLast`, `ClipFixed`, `FillsHint`, `InsetsUncounted`, `Top`, `AlignTop` and `NoShrink`. `Row` counts its children each time it lays them out, so a row made empty and filled later keeps them on one line; `NewRowLayout` is its layout, for a panel `Row` does not make, and `ShownIn` and `InsetsOf` are for a layout of your own.",
		specimens: []specimen{
			{caption: "One part grows, one is held to a width, one keeps its own", build: lineGrowAndFixed},
			{caption: "Two growers sharing the width one to two", build: lineShares},
			{caption: "A button level with the top of a field that grows", build: lineAlignTop},
		},
	},
	{
		name:    "KvitFlowLayout",
		group:   "Structure",
		summary: "Panels left to right, starting a new line where the next does not fit (`NewFlowLayout`), with the same gap between parts and between lines. `Unasked` is the width assumed when none is offered, `FillsHint` makes it ask for the whole width, and `ItemWidth` gives every part one width worked out from the line's. Beside it are the smallest layouts: `FillLayout` gives every child the whole panel, `OwnSizeLayout` makes a panel the size of its one child, `AtMost` caps a panel's height as `AtLeast` floors it, and `Relayout` asks for a panel to be laid out again.",
		specimens: []specimen{
			{caption: "Wrapping at the width it is given", build: flowWraps},
			{caption: "Two to a line, at a width worked out from the line's", build: flowEqualBoxes},
			{caption: "As tall as its content up to a limit, with `AtMost`", build: heightLimit},
		},
	},
	{
		name:    "KvitHeader",
		group:   "Structure",
		summary: "The strip across the top of the window: the wordmark, navigation in the middle, actions on the right, in that fixed order on every screen.",
		specimens: []specimen{
			{caption: "With navigation and actions", build: headerWithNavigation},
		},
	},
	{
		name:    "KvitSidebar",
		group:   "Structure",
		summary: "The list of places down the left edge. Below the laptop breakpoint it collapses to its rail and every item becomes its symbol alone. A `KvitSidebarHeading` names a group of places, a `KvitSidebarItem` holds the places inside it, and places that do not fit scroll above the items at the foot.",
		specimens: []specimen{
			{caption: "Expanded and collapsed", build: sidebarExpandedAndCollapsed},
			{caption: "Help and Settings at the foot", build: sidebarFooter},
			{caption: "Places under headings, folders that open and close, and the same sidebar as its rail", build: sidebarSectionsAndFolders},
			{caption: "When the folders do not fit, they scroll above Trash", build: sidebarScrolling},
		},
	},
	{
		name:    "KvitSidebarHeading",
		group:   "Structure",
		summary: "The name of a group of places in a sidebar: \"Folders\" above the folders, \"Tags\" above the tags. It is words alone, a heading to a screen reader, and the rail leaves it out.",
		specimens: []specimen{
			{caption: "Two groups under their headings", build: sidebarHeadings},
		},
	},
	{
		name:    "KvitSidebarItem",
		group:   "Structure",
		summary: "One place in the sidebar. The selected item takes a bar down its leading edge as well as a tint, so the selection is not resting on colour. Set `NoBadge` when the app writes the count itself. A screen reader still gets the full count. By default the badge disappears once the sidebar collapses to the rail unless `CountInRail` asks for it, and `CountMax` raises the badge's cap where the place the item points at states the true number. `Add` puts places inside an item, such as folders inside a folder. In Kvit's look, the chevron follows the name. Press it to open or close the folder, or press the name to go there. Right and Left open and close it and step in and out. When the folder is closed, it shows the selection bar if the selected place is inside. `SetLead` draws a picture of the place instead of the symbol: a press on it presses the item, a screen reader hears the label alone, and the label stays where it is, so names with a picture and names with a symbol line up.",
		specimens: []specimen{
			{caption: "Selected, hovered and counted", build: sidebarItemStates},
			{caption: "The rail, with and without its counts", build: sidebarItemRail},
			{caption: "A picture in place of the symbol: an SVG and a PNG, beside a symbol, in the sidebar and the rail", build: sidebarItemPictures},
		},
	},
	{
		name:    "KvitBreadcrumb",
		group:   "Structure",
		summary: "Where the reader is and the way back. The last crumb is the current place and is deliberately not a link; a long trail elides from the middle, keeping the section and the current place.",
		specimens: []specimen{
			{caption: "A short trail and a long one", build: breadcrumbTrails},
		},
	},
	{
		name:    "KvitRegion",
		group:   "Structure",
		summary: "A body that takes the height left over and scrolls what does not fit. The scroll bar sits beside the content rather than over it, so nothing is ever hidden behind it. Around a card, `BarOverContent` lays the bar over the card's padding instead, so the card has the same width whether or not it scrolls. `FitContent` tells the layout around the region not to stretch it past its content, and `LeastHeight` not to squeeze it under a height.",
		specimens: []specimen{
			{caption: "Scrolling a column of rows", build: regionScrolling},
			{caption: "Around a card: as tall as the card, and in less room with the bar over its padding", build: regionAroundCard},
		},
	},
	{
		name:    "KvitViewHead",
		group:   "Structure",
		summary: "The strip at the top of a view: what the view is, how much is in it, and the controls that act on all of it.",
		specimens: []specimen{
			{caption: "Title, count and controls", build: viewHeadWithControls},
		},
	},
	{
		name:    "KvitStatusBar",
		group:   "Structure",
		summary: "The strip along the bottom: what is happening on the left, standing facts on the right. Facts come in three shapes — plain strings, named groups whose facts open what they name, and whole controls at the end. What the bar has no room for goes into a menu behind a control saying how many there are, rather than being cut off the end of the list. `GroupsFirst` puts the groups before the activity, for a bar whose left end is the list of what is waiting. A fact may have a mark the application draws in place of its symbol (`StatusFact.Mark`).",
		specimens: []specimen{
			{caption: "Working, with two facts", build: statusBarWorking},
			{caption: "Grouped facts that open what they name", build: statusBarGroups},
			{caption: "Narrow: what does not fit is in the menu, not gone", build: statusBarNarrow},
			{caption: "Groups first, for a bar whose left end is the work", build: statusBarGroupsFirst},
			{caption: "Facts with marks the application draws", build: statusBarMarks},
		},
	},
	{
		name:    "KvitWindow",
		group:   "Structure",
		summary: "The application shell: header, optional sidebar, body and status bar, with the sidebar collapsing to its rail below the laptop breakpoint and opening over the body while the pointer rests on it. `Busy` shows the busy pointer, the arrow with a small ring, over the window while short work that nothing else shows goes on, on Windows and Linux and not while a KvitProgress or KvitProgressRing is in the window (FDB-2). Not shown here because it is a window; see the code sample.",
		specimens: []specimen{
			{caption: "The whole shell", build: windowShell, sourceOnly: true},
			{caption: "A document's title, its unsaved mark, and where it was left", build: windowDocument, sourceOnly: true},
			{caption: "The busy pointer while short work goes on", build: windowBusy, sourceOnly: true},
		},
	},
	{
		name:    "KvitHistory",
		group:   "Structure",
		summary: "The reader's way back through the places they went in a window. The app says which moves are steps; Back, at the top leading corner, is disabled with nowhere to go, and answers Alt+Left on Windows and Linux and Cmd-[ on a Mac.",
		specimens: []specimen{
			{caption: "Back beside three places", build: historyBack},
		},
	},
	{
		name:    "KvitPages",
		group:   "Structure",
		summary: "One page at a time, showing which way the reader went when it changes. `Deeper` brings a page further in from the right, `Back` brings the page before it from the left, and `Replace` changes the page at once, for one beside it, such as another tab's. Keep what is the same on both pages, such as a header or a sidebar, outside it, so that it stays still, and put a scrolling region inside each page. Call `Deeper` beside a `History`'s `Visit`, and `Back` in its `OnGo`. The new page has the pointer and the keyboard from the start; give it the keyboard focus as after any change of page. With reduced motion the change appears at once.",
		specimens: []specimen{
			{caption: "Open a trip, then go back", build: pagesTrips},
		},
	},
	{
		name:    "KvitSectionHeading",
		group:   "Content",
		summary: "A heading for a group of rows. The name starts in the same place whether the group opens or stays fixed. When the group opens, the chevron after its name points down. The count and its noun appear on the right. Use `CountText` for a written count beside the name or `CountParts` to give each part its own ink. If the count cannot fit in full, the tooltip and screen reader still give the whole count. `SetControls` puts the app's buttons and status marks after the count, before the group action or at the right edge. Tab visits the controls in the order given, then the action. `ActionSymbol` draws the action as a symbol and keeps its words as the button's name and tooltip. `ActionExplanation` says what the action does. Use `ActionUnavailableReason` to disable the action and explain why in the tooltip and to a screen reader. A collapsible heading joins the tab order and opens on Space. Its controls and action run independently. `SetLead` places a picture before the name. Pressing it presses the heading, and a screen reader hears the name alone.",
		specimens: []specimen{
			{caption: "Collapsible, counted, with an action", build: sectionHeadingForms},
			{caption: "A picture before the name: an SVG and a PNG", build: sectionHeadingPictures},
			{caption: "Reached by tab, opened by Return", build: sectionHeadingKeyboard},
			{caption: "A written count, and an action drawn as a symbol", build: sectionHeadingWrittenCount},
			{caption: "A count in parts, a status mark and a button before the action", build: sectionHeadingCountParts},
			{caption: "What the action does, in a sentence", build: sectionHeadingExplanation},
			{caption: "An action that cannot be taken now, and why", build: sectionHeadingUnavailable},
		},
	},
	{
		name:    "KvitRow",
		group:   "Content",
		summary: "A list row at one of four heights, chosen by what the row carries rather than by how many rows a view wants to fit. Hover and keyboard focus are separate marks, because they are different rows. A row that does something when it is pressed says so first: the hover tint, the press and the chevron at its trailing edge all follow `Interactive`. A row that needs another size says so with `Height`, `FitContent`, `FitRoom`, `FitAtLeastForm` and `Margins`, and places its parts through the `Leading`, `Title`, `Subtitle` and `Trailing` slots, a layout of its own in `Arrange`, or a `Place` function. `Bar`, `Radius`, `RingAtEdge`, `RingHalfIn`, `RingOnAnyFocus`, `RingKeptOnPress`, `FocusRequestEndsOnBlur`, `NoHoverTint` and `NoHoverTintDisabled` change its marks. The hover tint covers its words, and goes while the pointer is on a button or another part with a press of its own. `HoverWhole` makes `Hovered` and `OnHover`, which reports a change, count the pointer on anything inside it, and `HoverYields` gives up the hover over a part with a hover of its own; `PressOn`, `AnyButton` and `NoFocusOnPress` say what a press does, `NoShiftActivate` leaves Return, Enter and Space pressed with Shift to what the row sits in, and `OnDoubleClick`, `OnPress`, `OnDrag`, `OnRelease`, `OnKeyDown`, `OnKey`, `OnFocus` and `OnBlur` are hooks for what a list does beyond this. `Description`, `Level`, `Expandable` and `Expanded` go to screen readers, for a tree's rows.",
		specimens: []specimen{
			{caption: "Pressable and static", build: rowPressableAndStatic},
			{caption: "Opened from the keyboard, without opening it twice", build: rowFromTheKeyboard},
			{caption: "The four heights, and the three states", build: rowHeights},
			{caption: "Slots, in a row as tall as its two lines", build: rowSlots},
			{caption: "A selection bar, rounded tints, and the ring at the edge or half its width in", build: rowBarAndRing},
			{caption: "Hovered over its own words, and saying so", build: rowHoveredWhole},
		},
	},
	{
		name:    "KvitSlimRow",
		group:   "Content",
		summary: "The row a reader sees most: a name, what it is, one phrase about it and one figure, right aligned, in that order on every screen.",
		specimens: []specimen{
			{caption: "Measured and unmeasured", build: slimRowMeasured},
		},
	},
	{
		name:    "KvitCard",
		group:   "Content",
		summary: "A bounded block of content on a surface. An interactive card takes the control-boundary token, the hover tint and the chevron a pressable row carries, so a card that responds to a click looks like it will before it is clicked.",
		specimens: []specimen{
			{caption: "Static and interactive", build: cardForms},
		},
	},
	{
		name:    "KvitPanel",
		group:   "Content",
		summary: "A region of the window with its own ground: a sidebar, a toolbar strip. Structural, where a card is content — which is why it has no radius.",
		specimens: []specimen{
			{caption: "With rules on two edges", build: panelWithRules},
		},
	},
	{
		name:    "KvitPane",
		group:   "Content",
		summary: "The side pane: detail about the one thing selected, the same width wherever it appears so the list beside it never reflows.",
		specimens: []specimen{
			{caption: "Open", build: paneOpen},
		},
	},
	{
		name:    "KvitDivider",
		group:   "Content",
		summary: "A rule between two things. One design pixel, in the decorative border token rather than the control-boundary one.",
		specimens: []specimen{
			{caption: "Horizontal and vertical", build: dividerBothWays},
		},
	},
	{
		name:    "KvitDisclosure",
		group:   "Content",
		summary: "Use `NewDisclosure` for an expandable panel. Pass the items in order or append them later with `AddChild`. Use `SetContent` to replace all the items without changing whether the section is open. Pass nothing to clear them. The whole heading opens and closes the section, with the chevron just after the name. `SetLead` puts an icon or picture before the name. The items start one level in and end under the count. Sections open independently unless you give them the same `Group`.",
		specimens: []specimen{
			{caption: "Mailboxes and message counts", build: disclosureMailboxes},
			{caption: "Open and closed", build: disclosureOpenAndClosed},
		},
	},
	{
		name:    "KvitDisclosureMark",
		group:   "Content",
		summary: "Use the chevron alone when your row places or draws its own parts. The row takes the press and tells screen readers whether it is open. `SetExpanded` turns the mark, immediately with reduced motion. Reserve `ui.DisclosureMarkRoom()` and pass the end of the visible name to `ui.DisclosureMarkBox`. To paint it yourself, call `ui.DrawDisclosureMark(gc, box, open)` with 0 for closed, 1 for open or the fraction open.",
		specimens: []specimen{
			{caption: "A row that places its own chevron", build: disclosureMarkPlacement},
		},
	},
	{
		name:    "KvitDisclosureName",
		group:   "Content",
		summary: "Use this for a row with its own columns or a link as its name. The chevron follows the name, even when it ends in an ellipsis. Hide the mark to give the name the full width. Use `Disclosure` to show and hide content automatically or `SectionHeading` for a group heading with a count or action.",
		specimens: []specimen{
			{caption: "Press a project name for its details or the row for its remaining task", build: disclosureNameProjects},
		},
	},
	{
		name:    "KvitEmptyState",
		group:   "Content",
		summary: "What a view says when it has nothing to show: what would be here, why it is not, and the action that would fill it. Also the answer for a chart with no data, in place of an axis drawn around zeros. The compact form is the same sentence on one line, at the height of a slim row and starting where the rows start, for a section in a stack of sections that may each be empty.",
		specimens: []specimen{
			{caption: "With an action", build: emptyStateWithAction},
			{caption: "Dashed, as a drop target", build: emptyStateDropTarget},
			{caption: "Compact, one line per empty section", build: emptyStateCompact},
		},
	},
	{
		name:    "KvitChip",
		group:   "Marks",
		summary: "A small label for a kind or a state. Choose a tone for its meaning and name the state in words so readers can tell it from the others without seeing its colour. Use a word like Unanswered, since Open can sound like a command. The chip has no outline and does nothing when pressed. Use KvitChipButton for a chip that opens something. In a Row, use FullWidth on the chip to give it the space left by its neighbours. When the word does not fit, the chip keeps its symbol and ends the word with an ellipsis. Hover to read the whole word and its explanation.",
		specimens: []specimen{
			{caption: "Every tone, tinted and filled", build: chipTones},
			{caption: "A label above the chip button of the same tone, which has an outline", build: chipBesideButton},
			{caption: "A state whose word is not enough to act on", build: chipExplanation},
			{caption: "The same status at full width and in a narrow space", build: chipNarrow},
		},
	},
	{
		name:    "KvitTag",
		group:   "Marks",
		summary: "A label a person put there, in a colour they chose. Theme-independent, because the reader picked that red and would not expect it to change; the words stay in the text colour of the theme, so they can be read on the tint. It does nothing when pressed and, like KvitChip, has no outline; its round ends tell it from a chip. A removable one has a close control in it, which is what is pressed.",
		specimens: []specimen{
			{caption: "Tinted, plain and removable", build: tagForms},
		},
	},
	{
		name:    "KvitBadge",
		group:   "Marks",
		summary: "A count attached to something else. Caps rather than growing wide, and hides at zero — a badge showing nought says look here about nothing. The number is drawn and announced with the reader's digit grouping, and the noun beside it comes from the caller in two slots, a singular and a plural.",
		specimens: []specimen{
			{caption: "Counts, capped, and hidden at zero", build: badgeCounts},
			{caption: "What the count counts", build: badgeNouns},
		},
	},
	{
		name:    "KvitSlug",
		group:   "Marks",
		summary: "An identifier: a reference, a hash, a key. Monospace, because the task is comparison rather than reading, and elided from the middle because the end is what distinguishes one from its neighbours.",
		specimens: []specimen{
			{caption: "With and without a ground", build: slugGrounds},
		},
	},
	{
		name:    "KvitDot",
		group:   "Marks",
		summary: "A small shape standing for one thing's state: a filled circle unless `Shape` makes it a square or a diamond, or `Hollow` draws its outline alone. The shape is the second channel: a level that differs only by hue says nothing to a reader who cannot separate red from amber.",
		specimens: []specimen{
			{caption: "Three shapes, three levels", build: dotLevels},
		},
	},
	{
		name:    "KvitSignal",
		group:   "Marks",
		summary: "A mark saying what state something is in and how many things are in it, for a list where one row may have several of each. The number is drawn only past one, because a column of marks all reading `1` says nothing the mark did not already say. The colour is the caller’s, since which states exist is for each application to decide; the shape and the hollow form are the second channel, so states told apart by hue alone are not.",
		specimens: []specimen{
			{caption: "One of each, and several of one", build: signalCounts},
			{caption: "Beside the words it marks", build: signalBesideWords},
		},
	},
	{
		name:    "KvitPip",
		group:   "Marks",
		summary: "A row of dots standing for a small count — three of five days recorded. For counts a reader takes in without counting; past about seven, the figure is faster.",
		specimens: []specimen{
			{caption: "Three of five, and none of four", build: pipCounts},
		},
	},
	{
		name:    "KvitFigure",
		group:   "Quantities",
		summary: "A measured value: tabular numerals, the unit in muted colour at the smaller role, and an em dash where nothing was measured rather than a zero. A balance nobody computed is not a balance of zero.",
		specimens: []specimen{
			{caption: "Measured, unmeasured and bounded", build: figureForms},
		},
	},
	{
		name:    "KvitBeforeAfter",
		group:   "Quantities",
		summary: "One value as it stands and the value something proposes to replace it with. Position, colour weight and the arrow all say which is which, so no reader depends on separating the two colours. A record being added has no before, and the em dash says so.",
		specimens: []specimen{
			{caption: "Changed, added, removed and unchanged", build: beforeAfterForms},
		},
	},
	{
		name:    "KvitButton",
		group:   "Controls",
		summary: "A button with words on it, in four forms: ordinary, primary, quiet and flat. One primary per screen region: it is the action the screen is for. `Danger` is separate from the form, because a destructive action can have any of them. `Explanation` is one sentence saying what the words cannot — why it is disabled, or what pressing it opens — and it is read on a disabled button too. `Verbatim` is for a button whose words are a name the reader gave: it keeps them as written on a Mac too, and takes no access key of kvit-ui's choosing.",
		specimens: []specimen{
			{caption: "Text, icon plus text, and busy text in every form", build: buttonForms},
			{caption: "Destructive and disabled", build: buttonDanger},
			{caption: "A button that stays on, beside the same button off", build: buttonChecked},
			{caption: "Why a button cannot be pressed", build: buttonExplanations},
			{caption: "Names the reader gave, kept as written", build: buttonVerbatim},
		},
	},
	{
		name:    "KvitChipButton",
		group:   "Controls",
		summary: "KvitChip's twin for a fact that opens something, in the same size and tones. It has an outline, which a KvitChip never has, so in a row mixing the two a reader sees which can be pressed before the pointer is on either; a filled one has the outline just inside its edge. It also has what every control has: a ground that changes under the pointer, a hand cursor, a focus ring and a button role. A chip that cannot be pressed keeps its place in the tab order and says why, a chip that can may say where it goes, and the chip whose destination is already open is drawn as the current one.",
		specimens: []specimen{
			{caption: "Every tone, tinted, filled and keyboard-focused", build: chipButtonTones},
			{caption: "What pressing it leads to, where the caller knows", build: chipButtonLeadsTo},
			{caption: "Unavailable, with the reason attached", build: chipButtonUnavailable},
			{caption: "Elided in a narrow column, at any interface size", build: chipButtonElided},
			{caption: "The one that is already open", build: chipButtonCurrent},
			{caption: "Where pressing one goes", build: chipButtonExplanation},
		},
	},
	{
		name:    "KvitStepper",
		group:   "Controls",
		summary: "A number with a minus and a plus beside it, for a small range a reader adjusts by one or two. The range comes from whatever owns it rather than being repeated at the call site. Holding a button keeps changing the number. On Windows and Linux, Up and Down change the number too, and Page Up and Page Down change it by ten steps.",
		specimens: []specimen{
			{caption: "The interface-size row, pointed at the right setting", build: stepperInterfaceSize},
		},
	},
	{
		name:    "KvitField",
		group:   "Controls",
		summary: "A single line of text. The outline is the control-boundary token, so its edges are visible. An error is a message and a border together, never a border alone.",
		specimens: []specimen{
			{caption: "Resting, filled and in error", build: fieldStates},
			{caption: "Masked, and past its length limit", build: formRowFields},
		},
	},
	{
		name:    "KvitTextArea",
		group:   "Controls",
		summary: "Several lines of text, typed or read. KvitField's outline and error rule in the field form, no ground at all in the plain one, which is for a document filling a pane. `Underlay` draws behind the words in the text's coordinates, so a wash over a marked passage does not mean replacing the background. `Fit` makes the area ask for exactly the size of its text (`FitText`, or `FitTextAtLeastOffered` for unwrapped text that should fill the width offered), where it otherwise asks for three rows.",
		specimens: []specimen{
			{caption: "Resting, filled, monospace and in error", build: textAreaStates},
			{caption: "Plain: a document filling a pane, with no ground of its own", build: textAreaPlain},
			{caption: "A wash behind a marked passage, drawn through `Underlay`", build: textAreaUnderlay},
			{caption: "Fitted to its text, for read-only text shown whole", build: textAreaFitted},
		},
	},
	{
		name:    "KvitSearchField",
		group:   "Controls",
		summary: "A field that filters something. Escape clears rather than reverting, and it announces its result count — filtering is the one interaction whose whole outcome happens somewhere else on the screen.",
		specimens: []specimen{
			{caption: "Empty and filtering", build: searchFieldStates},
		},
	},
	{
		name:    "KvitCheck",
		group:   "Controls",
		summary: "A checkbox in three states. The third — partial — is what a parent row shows when some of its children are checked; drawing that as unchecked loses the information and drawing it as checked is a lie.",
		specimens: []specimen{
			{caption: "Off, on, partial and disabled", build: checkStates},
		},
	},
	{
		name:    "KvitSelect",
		group:   "Controls",
		summary: "A choice from a list too long to lay out. For two to four self-evident options, KvitSegmented is right instead — a three-item dropdown hides two of the three answers for no reason. Compact draws the same choice as a quiet button with a leading symbol and the chosen value's words, for a filter stating its value such as a period; the field is for a choice on a form. Plain draws it as the value's words and a small arrow, with a ground only under the pointer, for a value repeated down a list, where each row states one answer and few rows get changed. An option's `Symbol`, or its `Picture` in place of it, is drawn before its words on its line in the list, as a KvitMenuItem's is, such as a project's icon in a list of projects. In a list with pictures the chosen line has its bullet or tick in a column before them and keeps its own picture; in one with symbols alone the bullet or tick takes the symbol's place. The closed select draws the chosen option's words alone; `ShowPicture` draws its `Picture` before them too, in the field, compact and plain forms, for a choice of things known by their pictures. A logo in one colour goes through `InkPicture`, which has it follow the theme and the words beside it. A screen reader hears the option's label either way. An option's `Mark` is one short word or letter at the end of its line in the list, drawn as a neutral KvitChip, for a second thing that helps to choose, such as L, M or S for the size of an agent; the marks of one list are one width and stand in a column, the chosen line keeps its own, and words too long for the list are cut before it. `MarkWords` says it in full, such as Large agent, and a screen reader hears that after the label. The system's menu on a Mac draws no marks, so there the line has the words in parentheses after its label. The closed select never draws a mark. KvitSegmented draws the `Picture` before a segment's words and ignores the `Symbol` and the `Mark`. `Commands` are lines after the options, below a separator, that run something rather than choose a value, such as Add account… at the end of a list of accounts, for the reader whose option is not there: choosing one leaves the chosen option and `OnChoose` alone, Up and Down on the closed select and typing pass over it, a screen reader hears it as a menu item rather than an option, and a select with no options but a command still opens to it.",
		specimens: []specimen{
			{caption: "A currency picker", build: selectCurrency},
			{caption: "Compact, a filter stating its value", build: selectCompact},
			{caption: "Plain, a value repeated down a list", build: selectPlainRows},
			{caption: "Options with a picture or a symbol on their lines in the list", build: selectPictures},
			{caption: "The chosen option's picture in the closed select: a field, a disabled one, compact and plain", build: selectShowPicture},
			{caption: "The list opened: pictures before the words and a short mark at the end of each line but one", build: selectMarks},
			{caption: "A command after the options, for an option that is not there", build: selectCommand},
		},
	},
	{
		name:    "KvitCalendar",
		group:   "Controls",
		summary: "One month of days to choose from, with buttons to the month before and after and one to today: the panel a scheduling page shows while the reader works, and the one a KvitCalendarPicker opens. `Mode` is `CalendarSingle` for one day in `Date`, or `CalendarRange` for a start and an end in `Start` and `End`: the first day chosen is the start, the second completes the range, and a day chosen before the start swaps the two. `Min` and `Max` bound the days that can be chosen, drawn disabled outside them, and `WeekStartsOn` sets the first column. The grid is one stop in the Tab order: the arrows move by a day or a week, Home and End to the ends of the week, Page Up and Page Down by a month and Shift with them by a year, moving to a month without the day lands on its last day, and Space or Return chooses. While a range waits for its second day, the days between it and the pointer are tinted. The chosen day is filled and bold, today is bold with a bar under its number, and a screen reader is told the whole date of every day. `Choose`, `ChooseRange` and `Show` change the choice and the month shown; `OnChoose` runs after a day is chosen. The footer's other button clears the choice. The month heading opens a months view, its year stepped by the header's buttons, for dates far off. Dates are written in the reader's language where the calendar has a form for it. `WeekNumbers` shows each row's ISO week number at its head. `TwoMonths` shows the next month beside the shown one, each keeping only its own days. `ShowPresets` adds Today, Last 7 days and Last 30 days, each ending today, and This week, the whole week today stands in including its future days, above the footer in range mode, held inside `Min` and `Max`, the matching one marked. `CustomPresets` adds ranges the app supplies to the same row. `MarkDay` marks the days that stand apart, weekends or a holiday: the number bold with a dot beside it, and the mark told after the date. `DisabledWeekdays` takes weekdays out of choice, drawn disabled and stepped past. `ShowMarkLegend` names the marks on show under the grid. `MarkedSpans` marks a run of days alike, ahead of `MarkDay`, each span standing with its own tone and shape where the app sets them. `HighlightThisWeek` draws a bar under every day of today's week. `ShowDayOfYear` states the chosen day's place in its year in the footer. In a system look the days are drawn as the system draws its calendar: the chosen day filled with the accent, today ringed in it, the range between tinted across.",
		specimens: []specimen{
			{caption: "One day chosen", build: calendarSingle},
			{caption: "A range chosen", build: calendarRange},
			{caption: "Bounded by a first and a last day", build: calendarBounds},
			{caption: "With week numbers", build: calendarWeekNumbers},
			{caption: "Two months side by side", build: calendarTwoMonths},
			{caption: "With preset ranges", build: calendarPresets},
			{caption: "Marked days: weekends and a holiday", build: calendarMarks},
			{caption: "Preset ranges supplied by the app", build: calendarCustomPresets},
			{caption: "Sundays cannot be chosen", build: calendarSundaysOff},
			{caption: "This week underlined", build: calendarThisWeek},
			{caption: "A span of days marked alike", build: calendarSpanMarks},
		},
	},
	{
		name:    "KvitCalendarPicker",
		group:   "Controls",
		summary: "A field showing the chosen date or range, with a calendar symbol at its end, for a form: pressing its calendar button, or Down in the field, opens a KvitCalendar in a popover under the field (above it where below would run off the window), and Escape or a press outside closes it. Space and Return in the field keep their field meanings: Return takes the typed words as the choice. In a single calendar choosing a day closes the popover; in a range it stays for the second day and closes when the range is complete. `Mode`, `Date`, `Start`, `End`, `Min`, `Max` and `WeekStartsOn` are the calendar's, and `Placeholder` says what the field shows while nothing is chosen, in a placeholder's faint ink where `Select a date` or `Select dates` stands by default. A range half chosen stays half chosen if the popover closes early: the field shows its start and an ellipsis. `OnChoose` runs after every day chosen or cleared, a range's first day included. The date may also be typed in the field, in the form it shows — in the reader's language where the calendar has a form for it — or year-first such as 2026-12-15, taken on Return or when the field is left; words that are not a date, or a date outside `Min` and `Max`, become the field's error and leave the choice as it was, and empty words clear it. `TwoMonths` and `ShowPresets` pass to the calendar it opens, as `WeekNumbers` does. `ShowTime` adds hour and minute steppers under that calendar, an AM/PM toggle at each row's end where the locale writes the 12-hour clock, and Done beside them; stepping an hour or minute past midnight there moves the date with it, where that day can be chosen: the chosen times then carry their time of day, typed words may end in a time such as 2026-12-15 14:30 (at midnight without one), and choosing a day in a single picker leaves the popover open for the time to be set. `MinuteStep` steps its minute steppers by more than a minute, 10 or 15 for the ten minutes or the quarter hour. `ShowDayOfYear` states the chosen date's place in its year beside it in the field, and the words are read back without it. `ShowSeconds` adds seconds steppers beside them, carried in the chosen times and in typed words, and `SecondStep` steps them by five seconds or another divisor of the minute. `DisabledWeekdays`, `ShowMarkLegend`, `HighlightThisWeek`, `MarkedSpans` and `MarkDay` pass to its calendar as a Calendar's do. In a system look the field is drawn as the system's text field, with the calendar button at its end.",
		specimens: []specimen{
			{caption: "A date", build: calendarPickerDate},
			{caption: "A range of dates", build: calendarPickerRange},
			{caption: "Nothing chosen, and unusable", build: calendarPickerEmpty},
			{caption: "Words typed, and words that are not a date", build: calendarPickerTyped},
			{caption: "Two months in its calendar", build: calendarPickerTwoMonths},
			{caption: "Preset ranges in its calendar", build: calendarPickerPresets},
			{caption: "A date and a time", build: calendarPickerDateTime},
			{caption: "Minutes stepped by the quarter hour", build: calendarPickerQuarterHour},
			{caption: "A date and a full time", build: calendarPickerSeconds},
			{caption: "Seconds stepped by five", build: calendarPickerCoarserSeconds},
			{caption: "The day of the year beside the date", build: calendarPickerDayOfYear},
		},
	},
	{
		name:    "KvitTab",
		group:   "Controls",
		summary: "One tab in a row of them. In Kvit's look the selected tab is marked by an underline as well as by colour and weight, since selection shown by colour alone is the most common place the rule gets broken. A system look marks it as the system does. `Explanation` is one sentence saying what the view behind the tab shows, which two or three words cannot.",
		specimens: []specimen{
			{caption: "Selected, counted and plain", build: tabForms},
			{caption: "Each tab saying what its view shows", build: tabExplanations},
		},
	},
	{
		name:    "KvitCommand",
		group:   "Commands",
		summary: "One thing the app can do, made once and offered on a menu line, a button, a symbol button and a key, so it has one name, one symbol and one shortcut everywhere and is disabled everywhere at once. A standard command (`Std`) takes its platform name and keys by itself: an app with Save answers Ctrl+S on Windows and Linux and Cmd-S on a Mac. A window answers the keys of the commands added to it, refuses a key that is taken, and leaves typing keys to a focused text field.",
		specimens: []specimen{
			{caption: "One command as a button, a symbol button and a menu line", build: commandEverywhere},
			{caption: "Standard commands, with the form's names and keys", build: commandStandard},
		},
	},
	{
		name:    "KvitMenuBar",
		group:   "Commands",
		summary: "A main window's menus, built from its commands, with each platform's standard menus in its standard order: File, Edit, View, the app's menus, Tools and Help drawn in the window on Windows and Linux, with access keys, Alt and F10; the app menu, File, Edit, View, the app's menus, Window and Help in the system's bar on a Mac. Standard commands go to their places by themselves.",
		specimens: []specimen{
			{caption: "A window's command surfaces: the menu bar and a toolbar", build: menuBarWindow},
			{caption: "The View menu: the parts of the window first, then the standard lines", build: menuBarOpened},
		},
	},
	{
		name:    "KvitToolbar",
		group:   "Commands",
		summary: "The commands for a window's main tasks, in leading, centre and trailing groups, added in order of importance. Too narrow for them all, it first moves the words into the tooltips and then the least important commands into a More menu, so every command stays reachable at any width.",
		specimens: []specimen{
			{caption: "Wide, with words; narrow, with a More menu", build: toolbarWideAndNarrow},
		},
	},
	{
		name:    "KvitMenuButton",
		group:   "Commands",
		summary: "A button with a down-arrow that opens a menu of three or more commands refining its own action. One or two commands are buttons of their own.",
		specimens: []specimen{
			{caption: "Three ways to sort", build: menuButtonRefinements},
		},
	},
	{
		name:    "KvitSplitButton",
		group:   "Commands",
		summary: "Variants of one command: the main part runs the variant it shows, the arrow opens them all. On Windows and Linux the main part runs the variant last chosen; on a Mac the likeliest, unless `RememberLast` is set. `NewToggleSplitButton` is for a feature that is on or off and comes in styles: the main part turns it on and off, the menu picks the style, and choosing a style turns it on. `Form` draws both parts in a button's form; a filled split button is the action the screen is for, and a toggle split button stays outlined, since a fill cannot show whether its feature is on.",
		specimens: []specimen{
			{caption: "Three export formats", build: splitButtonVariants},
			{caption: "Bullets, turned on and off, in three styles", build: toggleSplitButtonStyles},
			{caption: "Filled, for the action the screen is for", build: splitButtonPrimary},
		},
	},
	{
		name:    "KvitChoiceButton",
		group:   "Commands",
		summary: "A button with a choice of value fused to its right side, drawn as one control: the button runs the action with the value the choice shows, and the choice opens the list of values, where choosing one changes the value without running anything. It is for an action repeated with a setting changed less often, such as how many items Measure takes. When each value is an action of its own, run as it is chosen, KvitSplitButton is right instead.",
		specimens: []specimen{
			{caption: "Measure all, 5, 10 or 25 items", build: choiceButtonMeasure},
			{caption: "Busy, and disabled with the reason", build: choiceButtonStates},
		},
	},
	{
		name:    "KvitUndoStack",
		group:   "Commands",
		summary: "The edits that can be undone, each named for what it did, so the Edit menu reads Undo delete transaction rather than Undo. Its Undo and Redo are standard commands, done by a focused text field itself while it has an edit of its own; `Toast` and `Confirm` report the last edit with an undo that takes it back.",
		specimens: []specimen{
			{caption: "Undo and Redo named for the edit", build: undoStackMenu},
		},
	},
	{
		name:    "KvitFormRow",
		group:   "Controls",
		summary: "A field with its visible label: above the field on Windows and Linux, beside it on a Mac. The label names the field for a screen reader, ends without a colon, takes an asterisk when the field is `Required`, and holds the field's access key.",
		specimens: []specimen{
			{caption: "Required and optional", build: formRows},
		},
	},
	{
		name:    "KvitSettingRow",
		group:   "Controls",
		summary: "One setting: its name and one short line at the leading side, the control at the trailing edge, applying at once with no OK or Apply. A switch says On or Off beside it on Windows and Linux. Related rows stand together in a `KvitSettingsSection`, and a `KvitSettingsView` holds the sections. `NewAboutSection` is what an app says about itself, for the window a Mac opens from the app menu; the settings have the same as their last page. `NewLookSetting` is the row for choosing between Kvit's look and the system's, and `NewInterfaceSizeStepper` is the stepper for the interface size. Both save what is chosen.",
		specimens: []specimen{
			{caption: "A switch, a select and a stepper", build: settingRows},
			{caption: "The About section", build: settingsAbout},
			{caption: "The app's look, from `NewLookSetting`", build: settingLook},
		},
	},
	{
		name:    "KvitSettingsSection",
		group:   "Controls",
		summary: "Related settings on one card: a title over it, a line between each two rows, and under it, where needed, a line saying what goes for all of them. `SettingsColumn` stacks a pane's sections the same space apart in every app. `NewSettingPageLink` is the row that opens a further page in the `SettingsView` it is in, such as one account's; the whole row is pressed, and it can show a value before its chevron. The search finds what is on that page too. `NewSettingLink` is the same row for something else it opens, such as a dialog.",
		specimens: []specimen{
			{caption: "Rows that open a page, and a switch", build: settingsSections},
		},
	},
	{
		name:    "KvitSettingsView",
		group:   "Controls",
		summary: "An app's settings, the same in every app and on every system. `Command` is the Settings command, and `OpenIn` puts the settings in the app's window in place of its sidebar and body: at the left the panes in their groups (`SettingsPane.Group`), under Search settings and over the way back, and at the right the pane chosen, under its name and `Description`. The search keeps the panes that hold every word typed. It reads their rows, headings, buttons and choices by itself; `Find` adds words for what a pane reads only once it is shown. While there is a search, each pane has the number of rows found beside its name. Return opens the first pane found, with the rows found and the words typed marked, and the first row in view; a row found by a choice in its closed `Select` names the choice under its label, and one found by the page it opens (`NewSettingPageLink`) names the settings there. Ctrl+F comes back to the search, Command-F on a Mac. A `NewSettingPageLink` row opens a further page of a pane, with the way back over its name, and `OpenSubpage` does it from elsewhere. Escape goes back one step. `Back` names the place the settings go back to, `OnShow` runs when another pane is opened, and a pane that is `Wide` takes the whole width, for a table or a list beside a form. The panes end with About where `NewSettingsView` is given one. While the settings are open, `SetBody` and `SetSidebar` change what is shown once they close, so a command that goes elsewhere in the app calls `Close` too.",
		specimens: []specimen{
			{caption: "The list and a page, as the window holds them", build: settingsViewOnPage},
			{caption: "Opened in the window", build: settingsViewOpen},
		},
	},
	{
		name:    "KvitPhoneSettings",
		group:   "Controls",
		summary: "The Phone section of an app's settings, for the pages the app serves to a paired iPhone over Tailscale (package `phone`, `docs/phone-pages.md`): the switch that serves them, with their address under it; what Tailscale lacks, with Connect Tailscale or Check again; Pair phone, with the code it shows and a QR code of the address beside it; and each phone paired, with Unpair, which asks first. It takes the app's `*phone.Server` and the settings key of the switch, which the server follows. The QR code is dark on light in every theme, as a camera reads it.",
		specimens: []specimen{
			{caption: "Serving, with a code waiting and two phones paired", build: phoneSettingsPairing},
			{caption: "Turned on, before Tailscale passes the phone's requests", build: phoneSettingsSetUp},
		},
	},
	{
		name:    "KvitTooltip",
		group:   "Feedback",
		summary: "A short label next to a control after a pause. Never the only place a control's meaning lives — a control explained only by its tooltip is unusable on a keyboard, a screen reader and a touch screen. `SetTooltip` gives any control a tooltip or other words for the one it has. `AddTooltip` puts one on any panel and returns a `Tooltip`, whose fields say how it learns of the keyboard (`Focus`, `Keyboard`, `FocusAtOnce`), whether it stays while the pointer rests (`Stays`), and whether the caller reports the pointer itself (`HoverTold`). On a row, a card or any panel that holds labels, set `Whole`: the tooltip then shows with the pointer anywhere over the panel and what is inside it, and not over a control there or a part with a tooltip of its own, such as a mark, a chip with an explanation or a label cut short. Without `Whole` it shows only over the gaps between the labels. A tooltip goes beside its panel, after it, where it covers what follows on the same line; that of a control in a row goes under the row by itself, or above it where the window has no room below. On a small mark that stands in front of the words it belongs to, such as a chip before a name or a drop-down, set `Below` or `Leading`, and those words stay in view. With `Below` the tooltip goes under the mark, or above it where there is no room below. With `Leading` it goes before the mark, or below or above it at the window's left edge.",
		specimens: []specimen{
			{caption: "On a button", build: tooltipOnButton},
			{caption: "On any panel, with `AddTooltip`", build: tooltipOnAnyPanel},
			{caption: "Anywhere over a panel full of words, with `Whole`", build: tooltipOverAWholeCard},
			{caption: "Under a small mark with words after it, with `Below`", build: tooltipBelowAMark},
			{caption: "Before a mark that stands in front of a name, with `Leading`", build: tooltipBeforeAMark},
			{caption: "Given to a control that has none, or in place of its own, with `SetTooltip`", build: tooltipSetOnAControl},
		},
	},
	{
		name:    "KvitPopover",
		group:   "Feedback",
		summary: "A small surface anchored to a control holding something to act on. Takes focus, closes on Escape and on a click outside — which is what separates it from a hover card. `OpenModal` shows it over a scrim, so nothing behind can be used until it closes; `ModalPress` says whether the press outside that closes it stops there or goes on to what is behind. `OnEscape` and `OnPressOutside` run in place of closing, `PressOutsideIgnored` makes a press outside do nothing, `MayClose` holds it open while work cannot be stopped, `FirstFocus` says what takes the keyboard, and `NoFocusBack` leaves the focus alone when it closes. A `Mover` lets the reader drag any popup's panel by a band along its top, ending the drag at a second press with `AnyPressEnds`, and `DialogButtonOrder` puts a surface's buttons in the order the platform reads them.",
		specimens: []specimen{
			{caption: "Open, holding a form", build: popoverWithForm},
			{caption: "Opened modal from a button, moved by its title, with its buttons in the form's order", build: popoverModalMoved},
			{caption: "The ground a floating surface stands on, drawn with `DrawSurface`", build: surfaceGround},
		},
	},
	{
		name:    "KvitHint",
		group:   "Feedback",
		summary: "An information-icon trigger for an explanation too long for a tooltip. Click or keyboard activation keeps its KvitPopover open for reading, and Escape or an outside click dismisses it.",
		specimens: []specimen{
			{caption: "Open for a longer explanation", build: hintOpen},
		},
	},
	{
		name:    "KvitHoverCard",
		group:   "Feedback",
		summary: "More about the thing under the pointer. Read-only, always: a surface that appears on hover is unreachable by keyboard and by touch, so nothing inside one may be the only route to an action.",
		specimens: []specimen{
			{caption: "Showing what a row could not fit", build: hoverCardRow},
		},
	},
	{
		name:    "KvitToast",
		group:   "Feedback",
		summary: "A message that appears, says one thing and goes away. For confirming what already happened. A toast with an action stays until dismissed — an undo that times out mid-read is an undo the reader cannot use.",
		specimens: []specimen{
			{caption: "Four tones, and one with an undo", build: toastTones},
		},
	},
	{
		name:    "KvitNotice",
		group:   "Feedback",
		summary: "A message that stays: a condition that is still true, where a toast is an acknowledgement of something that finished. Dismissible only when dismissing it is meaningful.",
		specimens: []specimen{
			{caption: "A warning that can be dismissed, and an error that cannot", build: noticeForms},
		},
	},
	{
		name:    "KvitDialog",
		group:   "Feedback",
		summary: "A modal surface that has to be answered first. Expensive, and worth it only where the answer really does come first. Its buttons follow the platform: the action first and Cancel at the right end on Windows and Linux, Cancel and then the action at the trailing end on a Mac. `ConfirmText` names the action; there is no Confirm to fall back on. A message that only informs (`NewMessage`) has one button, Close on Windows and Linux and OK on a Mac. A properties dialog of one object (`DialogProperties`) has Save and Cancel on a Mac. On Windows and Linux it has OK, Cancel and Apply, which is enabled once `MarkChanged` says something changed and leaves the dialog open. Return presses the default button on a Mac (the action, unless destructive); on Windows and Linux Enter presses the focused button, and the action only where `DefaultConfirm` marks it. Escape cancels everywhere, and so does the close symbol beside the title on Windows and Linux. `Help` takes a KvitHelpLink: the question at the bottom of the content on Windows and Linux, which Tab reaches after the buttons, and the round help button at the leading end of the buttons on a Mac. The keyboard starts in the first field, stays inside, and goes back to the opener; `OnDiscard` is asked before the close symbol or Escape throws away typed input; one dialog is open at a time. An open dialog moves when its title row is dragged, staying inside the window; it opens in the middle unless the application says where with MoveTo, and OnMove tells the application where the reader left it, for it to keep.",
		specimens: []specimen{
			{caption: "A destructive confirmation", build: dialogDestructive},
			{caption: "A second answer, in the form's order", build: dialogSecondAnswer},
			{caption: "A message, which may offer not to show it again", build: dialogMessage, grows: true},
			{caption: "With the help for its question, placed by the form", build: dialogHelp},
			{caption: "The properties of one object, with Apply on Windows and Linux", build: dialogProperties},
			{caption: "Opened from a button, moved by its title row, and opened again where it was left", build: dialogMoved},
		},
	},
	{
		name:    "KvitTip",
		group:   "Feedback",
		summary: "A teaching tip beside a feature that is not obvious: a title, a sentence, a close button and at most one action. It blocks nothing, so the window goes on working around it; it closes when what it points at scrolls. Where that can scroll, the tip has no close button, and a press elsewhere or a key closes it. Once closed it is not shown again unless `ResetTips` is called. Spotlight is for a guided tour.",
		specimens: []specimen{
			{caption: "Beside the button it explains", build: tipBeside},
		},
	},
	{
		name:    "KvitHelpLink",
		group:   "Feedback",
		summary: "The way to the help topic for one place, an HTML page shipped with the app opened at its anchor: on Windows and Linux a link worded as the question the topic answers, on a Mac the round question-mark button, one per window.",
		specimens: []specimen{
			{caption: "A question, or the Mac's help button", build: helpLinkTopic},
		},
	},
	{
		name:    "KvitFloatingView",
		group:   "Feedback",
		summary: "Detail about the one thing selected, held over the list rather than beside it: a centred card with a name and a close control, and the list dimmed behind. Unlike KvitPane it takes no width out of the layout, so the list keeps the whole window at every size; unlike KvitDialog it is closed rather than answered, and it floats over one region rather than over the window.",
		specimens: []specimen{
			{caption: "A record held over the list it came from", build: floatingRecord},
		},
	},
	{
		name:    "KvitBar",
		group:   "Data",
		summary: "One quantity against a stated scale. A bar with no value draws a tick rather than a zero-width fill; a bounded figure is hatched, and the hatch survives grayscale; and the scale is required, because a bar drawn against its own list rescales invisibly.",
		specimens: []specimen{
			{caption: "Measured, bounded and unmeasured", build: barForms},
		},
	},
	{
		name:    "KvitStackedBar",
		group:   "Data",
		summary: "Several quantities adding to one total. The two-pixel gap is the reason this is a component: adjacent fills that touch read as one fill with a colour change in it.",
		specimens: []specimen{
			{caption: "A four-way breakdown", build: stackedBarBreakdown},
		},
	},
	{
		name:    "KvitSpark",
		group:   "Data",
		summary: "The shape of a series, small enough to sit in a row. A period that was never measured is a baseline tick rather than a zero-height bar: a missing week and a quiet week are different facts.",
		specimens: []specimen{
			{caption: "With a hole in the middle", build: sparkWithHole},
		},
	},
	{
		name:    "KvitNetFlow",
		group:   "Data",
		summary: "Two opposed series over the same periods, on one baseline and one scale, with what they come to drawn as a line. What comes in is drawn up from the baseline and what goes out is drawn down, so which of the two was larger in a period is a glance rather than a comparison between two strips an inch apart. Each column names its own period underneath, and the names thin out to whatever spacing they actually fit in.",
		specimens: []specimen{
			{caption: "A year of money in and money out, netted off", build: netFlowYear},
			{caption: "Daily columns, where the names thin out, and a period nobody measured", build: netFlowDays},
		},
	},
	{
		name:    "KvitTrend",
		group:   "Data",
		summary: "A series with a value axis and a hover crosshair — read for values, where a spark is read for shape. A gap in the data draws as a gap: interpolating over a hole asserts values nobody measured. A second series is dashed as well as differently coloured, and both are named in the key and in the crosshair. The caller can write the values, as amounts of money are, and name the periods.",
		specimens: []specimen{
			{caption: "A series, and the empty state", build: trendAndEmpty},
			{caption: "Two series, with an annotation drawn over the plot", build: trendTwoSeries},
			{caption: "Amounts of money over dates, with the lowest day ringed", build: trendMoneyAndDates},
		},
	},
	{
		name:    "KvitDistribution",
		group:   "Data",
		summary: "How a set of values is spread. An average of four days and an average made of one twenty-day outlier are the same number and different situations.",
		specimens: []specimen{
			{caption: "Two rows on one scale", build: distributionRows},
		},
	},
	{
		name:    "KvitGauge",
		group:   "Data",
		summary: "How much of an allowance is used, with the target marked and a pace mark saying where an even rate would have reached. Sixty percent spent is fine on day eighteen and a problem on day six.",
		specimens: []specimen{
			{caption: "Ahead of pace, behind it, and over", build: gaugePace},
		},
	},
	{
		name:    "KvitDelta",
		group:   "Data",
		summary: "How much something changed and in which direction, with an arrow as well as a colour. Whether up is good is the caller's to say: a rise in spending and a rise in savings are the same arrow and opposite colours.",
		specimens: []specimen{
			{caption: "Up, down and unchanged", build: deltaDirections},
		},
	},
	{
		name:    "KvitStatTile",
		group:   "Data",
		summary: "A card with a figure, its label, its change and a chart of recent values. Each part has a fixed position so readers can compare figures across a row of cards.",
		specimens: []specimen{
			{caption: "A dashboard row", build: statTileRow},
		},
	},
	{
		name:    "KvitFigureBlock",
		group:   "Data",
		summary: "A figure with its name under it: one number a reader is meant to take away. The number is above and larger, because a row of these is read across the numbers.",
		specimens: []specimen{
			{caption: "A row of three", build: figureBlockRow},
		},
	},
	{
		name:    "KvitCell",
		group:   "Data",
		summary: "One cell of a table, drawn according to what kind of value its column holds. The kind comes from the column, so every cell in it aligns the same way and says the same thing about a missing value. A cell formats nothing: Money and Figure are given the string they draw.",
		specimens: []specimen{
			{caption: "The six kinds a column of values can be", build: cellKinds},
			{caption: "Several states at once, and a row the reader picks", build: cellStatesAndPick},
			{caption: "A value the column cut short", build: cellCutShort},
		},
	},
	{
		name:    "KvitTable",
		group:   "Data",
		summary: "A dense, configurable table over a model. Columns sort, resize, move and open a menu from their own header, by keyboard as well as pointer; a row opens its record on one press; and a Check column draws a box per row with a box in its header for every row shown. The model says what each column is and answers each cell with its value, its unit, its marks, whether its box is ticked and the whole of a value the column cut short, which the cell then discloses on hover and under the keyboard cursor. Holds smooth scrolling and sub-100 ms filtering at 250,000 rows with twelve columns of value.",
		specimens: []specimen{
			{caption: "Two hundred and fifty thousand rows", build: tableQuarterMillion},
			{caption: "Sorting, a column menu and a column of boxes", build: tableSortingAndBoxes},
			{caption: "Nothing to show", build: tableEmpty},
			{caption: "Rows to sort, or to drag into order", build: tableRowsMove},
			{caption: "Rows to drag into a folder", build: tableRowsDrop},
		},
	},
	{
		name:    "KvitScrollBar",
		group:   "Flow",
		summary: "A scroll bar with its own space beside the content. The last column of a table stays visible while you scroll.",
		specimens: []specimen{
			{caption: "Beside a scrolling column", build: scrollBarBesideColumn},
		},
	},
	{
		name:    "KvitMenu",
		group:   "Flow",
		summary: "A list of commands opened by a button, a right-click, the Menu key or Shift+F10. Kvit draws menus on Windows and Linux. macOS draws its own. A long menu scrolls, showing up to fifteen lines at a time. A menu is never wider than its window: words too long for it are cut, the shortcut after them is not, and the line's tooltip shows them whole. `SplitMenu` makes the lines of a menu that lists things by name, such as every project: up to seven names are one list, and of more the ones to put first stand at the top and the others follow after a separator. Up to seven others are lines of the menu itself. More are in submenus of seven, each called by its first and last name, and one left over at the end is a line of its own. It is for a menu a press on a control opens, not for a context menu, and for up to 133 names; for a longer list use KvitTypeAhead.",
		specimens: []specimen{
			{caption: "Opened, with shortcuts and a destructive item", build: menuOpened},
			{caption: "Long, capped at fifteen lines with a handle for the rest", build: menuLong},
			{caption: "Thirty names split: the likeliest first, the others in submenus", build: menuSplit},
		},
	},
	{
		name:    "KvitMenuItem",
		group:   "Flow",
		summary: "One line of a menu, carrying its shortcut on the right — which is how a menu teaches a faster route to a reader who keeps using it. A line made from a `Command` takes its words, key and state from it. A switch keeps its name and a tick on Windows and Linux and swaps its words on a Mac; one of a set of options has a bullet on Windows and Linux and a tick on a Mac. `Picture` draws a picture for the line in the symbol's column, fitted inside it with its shape kept, in place of `Symbol`. A menu with both pictures and lines that can have a mark has a column for the marks before the one for the pictures, so a ticked line and the chosen one of a set of options keep their pictures; in a menu with no pictures the mark takes the symbol's place. The system's menu on a Mac draws no symbols and no pictures. A picture keeps its own colours, and one in a single colour given as `InkPicture(picture, ink)` is drawn in the ink instead, and in the words' colour on the line the Mac look lights.",
		specimens: []specimen{
			{caption: "Ordinary, disabled and destructive", build: menuItemForms},
			{caption: "A picture in the symbol's column: an SVG, a PNG and a wide PNG, a logo in one colour and a symbol, with the marks of a ticked line and a chosen option before them", build: menuItemPictures},
			{caption: "Lines that open a submenu", build: menuItemSubmenu},
			{caption: "A switch, a set of options and an option on for part of the selection", build: menuItemStates},
		},
	},
	{
		name:    "KvitTree",
		group:   "Flow",
		summary: "A nested list with branches that open and close. Use Left and Right to navigate the hierarchy from the keyboard. When the app takes the moves, a node can be dragged to another place or into another branch, with what it holds.",
		specimens: []specimen{
			{caption: "A small hierarchy", build: treeAccounts},
			{caption: "Notes to drag into order and into another folder", build: treeFolders},
		},
	},
	{
		name:    "KvitSwitch",
		group:   "Flow",
		summary: "An option that takes effect the moment it moves — where a checkbox is a value in a form that takes effect on submit. The knob moves and the track fills, so the state is not resting on hue. The Windows form says On or Off beside it; `OnText` and `OffText` put the app's words in their place on every form, such as why a disabled switch stays on, in the muted colour so they can be read, and a screen reader is told them as the switch's description.",
		specimens: []specimen{
			{caption: "On, off and disabled", build: switchForms},
			{caption: "Small scope: a checkbox on the macOS form", build: switchSmallScope},
			{caption: "The app's words in place of On, saying why it cannot be turned off", build: switchOwnWords},
		},
	},
	{
		name:    "KvitRadioGroup",
		group:   "Flow",
		summary: "One choice from a handful where the choice needs explaining. Arrow keys move within the group and Tab leaves it, which a column of separate controls does not do.",
		specimens: []specimen{
			{caption: "Three options with detail", build: radioAppearance},
		},
	},
	{
		name:    "KvitProgress",
		group:   "Flow",
		summary: "How far through something the application is. An unknown total is a moving band rather than a bar creeping toward the end, and it carries a label saying how far through what. Work that stands still shows it on the bar itself, by more than colour (FDB-2): while `Paused` the fill turns the warning colour, and with a `Problem` the danger colour, the fill and any band stop, and the pause or error symbol and the words take the place of the time left. The message saying how to fix a problem is the application's, in a KvitNotice beside the bar. When the label or the problem is cut short, both show whole in a tooltip while the pointer rests on the words or the bar.",
		specimens: []specimen{
			{caption: "Determinate and indeterminate", build: progressForms},
			{caption: "With Stop, Pause and the time left", build: progressHalt},
			{caption: "Paused, and held up by a problem", build: progressStopped},
		},
	},
	{
		name:    "KvitProgressRing",
		group:   "Flow",
		summary: "Work of unknown length that holds up the window, or a large part of it, shown where its result will appear (FDB-2). In Kvit's look it is a faint circle in the accent with a quarter of it at full strength going round. Windows' look draws an arc that grows and shrinks as it goes round, and the Mac's eight spokes, neither smaller than 20 design pixels across. A component of its own rather than a form of KvitProgress, since it draws no words and has no buttons; the words saying what is under way are the caller's, beside the ring or under it, and `Name` tells them to a screen reader, which hears a busy progress bar. `Diameter` is 14 design pixels unless set, to sit beside a line of body or small text. The quarter moves a twelfth of a turn every 100 ms, read from the clock so every ring turns together, and asks for one redraw at a time, so a hidden or removed ring stops asking. With motion reduced it stands still at the top right, which is how the gallery's screenshots, taken with motion reduced, draw it.",
		specimens: []specimen{
			{caption: "Beside the words of what is under way", build: progressRingBesideWords},
			{caption: "Larger, where a pane's result will appear", build: progressRingInPlace},
		},
	},
	{
		name:    "KvitSlider",
		group:   "Flow",
		summary: "A value chosen by dragging, for a feel rather than a number. Where the exact value matters, KvitStepper or KvitNumberField are right — hitting a particular number on a slider is hard and it cannot be typed.",
		specimens: []specimen{
			{caption: "With its value shown", build: sliderWithValue},
		},
	},
	{
		name:    "KvitSplitView",
		group:   "Flow",
		summary: "Two regions the reader can resize. The handle is a wide invisible strip with a hairline down the middle, so the target is comfortable and the rule is still thin; it also moves with the arrow keys.",
		specimens: []specimen{
			{caption: "Two panes", build: splitTwoPanes},
		},
	},
	{
		name:    "KvitSegmented",
		group:   "Flow",
		summary: "One choice from two to five short options, all visible. For example, show which period applies to every chart on a dashboard. An option's `Picture` is drawn before its segment's words, for a choice of things known by their pictures, at the size a KvitSelect with `ShowPicture` has it; options with a picture and options without can stand in one strip, which keeps its height. A logo in one colour goes through `InkPicture` and has the colour of its segment's words, chosen or not. A picture keeps its own colours, and on the chosen segment's accent it stands on a small box of a field's ground, so that one as light as the accent can still be made out. An option's `Symbol` is not drawn. A screen reader hears the option's label alone. `SetEnabled(false)` makes every segment unavailable: the words and pictures are dimmed, the accent goes and the chosen segment has an outline in its place, or the system's disabled fill in a system look. Say why in `UnavailableReason`: it is the tooltip of the whole strip while the strip is disabled, and a screen reader hears it.",
		specimens: []specimen{
			{caption: "A period control", build: segmentedPeriod},
			{caption: "Pictures before the words: one with its own colours chosen, and a logo in one colour chosen", build: segmentedPictures},
			{caption: "Disabled, with the reason in its tooltip", build: segmentedDisabled},
		},
	},
	{
		name:    "KvitTypeAhead",
		group:   "Flow",
		summary: "A field offering matches as the reader types, for a list too long to read. Whether the reader may make a new value has no default: a tag picker should let the reader invent one, a category picker should not.",
		specimens: []specimen{
			{caption: "A category picker that will not invent categories", build: typeAheadCategory},
		},
	},
	{
		name:    "KvitConfirmInPlace",
		group:   "Flow",
		summary: "A strip saying what just happened, with the undo inside it. Cheaper than a dialog before every action when the reader is doing the same thing forty times — and right only when the action can really be undone.",
		specimens: []specimen{
			{caption: "After a bulk edit", build: confirmAfterBulkEdit},
		},
	},
	{
		name:    "KvitTimeline",
		group:   "Flow",
		summary: "A list of events, newest first, showing when each change happened and who made it.",
		specimens: []specimen{
			{caption: "An account's recent history", build: timelineHistory},
		},
	},
	{
		name:    "KvitNumberField",
		group:   "Flow",
		summary: "A number the reader types, right-aligned in tabular numerals. It validates and says why rather than refusing keystrokes — a field that ignores a key gives no reason, and the usual cause is a decimal separator the reader's locale writes differently.",
		specimens: []specimen{
			{caption: "Integer and decimal, valid and out of range", build: numberFieldForms},
		},
	},
	{
		name:    "KvitMoneyField",
		group:   "Flow",
		summary: "An amount of money, in minor units. The reader types 12.34 and the field reports 1234, an integer — money in floating point drifts by a penny somewhere nobody can find. The caller gives the number of decimal places with the currency (`minorDigits`): 2 for most, 0 for the yen, 3 for the dinar. `Currency` is only the code shown in the field.",
		specimens: []specimen{
			{caption: "Sterling, yen and dinar", build: moneyFieldCurrencies},
		},
	},
	{
		name:    "KvitDualList",
		group:   "Flow",
		summary: "Two lists with items moving between them: what is available, and what is chosen and in what order. Everything works from the keyboard, which most implementations of this shape do not, and an item can also be dragged to its place, from either list.",
		specimens: []specimen{
			{caption: "Choosing table columns", build: dualListColumns},
		},
	},
	{
		name:    "KvitSpotlight",
		group:   "Flow",
		summary: "Darken everything except one region and say something about it — the primitive under a guided tour, and deliberately only the primitive: what drives the stepping differs between the two applications that want one.",
		specimens: []specimen{
			{caption: "Focusing a button", build: spotlightOnButton},
		},
	},
}

func entryNamed(name string) (entry, bool) {
	for _, e := range catalog {
		if e.name == name {
			return e, true
		}
	}
	return entry{}, false
}

//go:embed specimens_*.go
var specimenSources embed.FS

// sourceOf returns the source of a specimen function as written.
func sourceOf(fn func(ui *kvitui.UI) unison.Paneler) string {
	full := runtime.FuncForPC(reflect.ValueOf(fn).Pointer()).Name()
	name := full[strings.LastIndex(full, ".")+1:]
	files, _ := specimenSources.ReadDir(".")
	for _, f := range files {
		data, err := specimenSources.ReadFile(f.Name())
		if err != nil {
			continue
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, f.Name(), data, parser.ParseComments)
		if err != nil {
			continue
		}
		for _, d := range file.Decls {
			if fd, ok := d.(*ast.FuncDecl); ok && fd.Name.Name == name {
				start, end := fset.Position(fd.Pos()).Offset, fset.Position(fd.End()).Offset
				return strings.ReplaceAll(string(data[start:end]), "\t", "    ")
			}
		}
	}
	return "// source not found for " + name
}
