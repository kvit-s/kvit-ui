package main

import (
	"fmt"
	"strings"

	"github.com/kvit-s/kvit-ui/kvitui/tokens"
)

// The words and the order of the published gallery (docs/gallery), written
// for somebody who has not used the library. The catalogue's own summaries
// are longer and say how each component is meant to be used.

// publicGroup is one section of the published gallery.
type publicGroup struct {
	name       string
	components []publicComponent
}

// publicComponent is one component in the published gallery: its name in
// the catalogue, a line saying what it is, and which of its specimens, from
// 0, its picture shows; none means all of them.
type publicComponent struct {
	name, about string
	pick        []int
}

// specimens are the specimens the component's picture shows.
func (c publicComponent) specimens(e entry) []specimen {
	if len(c.pick) == 0 {
		return e.specimens
	}
	var out []specimen
	for _, i := range c.pick {
		out = append(out, e.specimens[i])
	}
	return out
}

var publicGroups = []publicGroup{
	{"Windows and navigation", []publicComponent{
		{name: "KvitWindow", about: "An app's main window, with a menu bar, a header, a sidebar, a body and a status bar."},
		{name: "KvitHeader", about: "The strip across the top: the app's name, its main tabs and a few buttons."},
		{name: "KvitSidebar", about: "The list of places down the left side, with headings and folders. When the window is narrow, only the symbols are shown.", pick: []int{2}},
		{name: "KvitSidebarItem", about: "A single place in the sidebar: a symbol or a picture, a name and an optional count.", pick: []int{0, 1}},
		{name: "KvitSidebarHeading", about: "The name above a group of places in the sidebar."},
		{name: "KvitTab", about: "A tab in a row of tabs, with an optional count.", pick: []int{0}},
		{name: "KvitBreadcrumb", about: "The path to the current page. A long path is shortened in the middle."},
		{name: "KvitHistory", about: "The places already visited, and a Back button for returning to them."},
		{name: "KvitPages", about: "Shows one page at a time. A page further in slides in from the right, and going back brings the earlier one in from the left."},
		{name: "KvitViewHead", about: "The top of a page: its title, how many things are on it, and the controls that act on them."},
		{name: "KvitStatusBar", about: "The strip along the bottom: what the app is doing, and facts that can be links.", pick: []int{0, 1}},
	}},
	{"Layout", []publicComponent{
		{name: "KvitStack", about: "Puts parts one under another. A hidden part takes no space.", pick: []int{0}},
		{name: "KvitTransition", about: "When you choose a row, it moves up and opens into a card. When you press Done, the card shrinks a little and fades, and then the list closes the gap."},
		{name: "KvitLine", about: "Puts parts side by side. Any part can grow to fill the width left over."},
		{name: "KvitFlowLayout", about: "Puts parts left to right and starts a new line when the next one doesn't fit.", pick: []int{0, 1}},
		{name: "KvitSplitView", about: "Two panes with a draggable divider between them."},
		{name: "KvitPane", about: "A side pane with details of the selected thing."},
		{name: "KvitPanel", about: "An area with a background of its own, such as a toolbar strip."},
		{name: "KvitCard", about: "A bordered box that holds one thing. It can be pressed or selected."},
		{name: "KvitDisclosure", about: "A heading you press to show or hide the items below it. The chevron follows the name, and the counts line up on the right.", pick: []int{0, 1}},
		{name: "KvitDisclosureMark", about: "A chevron for a row that you lay out yourself. It turns as the row opens or closes."},
		{name: "KvitDisclosureName", about: "A name with a chevron after it, for the first column of a row. In the picture, pressing the name shows the project's details, and pressing the rest of the row shows the remaining task."},
		{name: "KvitRegion", about: "An area that scrolls when its content doesn't fit."},
		{name: "KvitScrollBar", about: "A scroll bar in a strip of its own, so it never covers the content."},
		{name: "KvitDivider", about: "A thin line between two things."},
	}},
	{"Buttons, menus and commands", []publicComponent{
		{name: "KvitButton", about: "A button in three styles, and a fourth without an outline for toolbars. It can have a symbol, a busy state and a red version for deleting.", pick: []int{0, 1, 2}},
		{name: "KvitIconButton", about: "A button that only shows a symbol. Its name appears as a tooltip.", pick: []int{0, 1}},
		{name: "KvitMenuButton", about: "A button that opens a menu."},
		{name: "KvitSplitButton", about: "A button with an arrow beside it that offers other versions of the same action."},
		{name: "KvitChoiceButton", about: "A button joined to a list of values. Pressing it runs the action with the chosen value."},
		{name: "KvitMenu", about: "A menu with symbols, shortcuts and access keys. A Mac shows its own menus instead.", pick: []int{0}},
		{name: "KvitMenuItem", about: "A line in a menu. It can have a submenu, a tick, or a dot for the chosen option.", pick: []int{2, 3}},
		{name: "KvitMenuBar", about: "The window's menus, in the order each system uses. On a Mac they are in the bar at the top of the screen.", pick: []int{1}},
		{name: "KvitToolbar", about: "The main commands as buttons. A narrow toolbar drops the words, and then puts the least important buttons in a menu."},
		{name: "KvitCommand", about: "An action written once, with its name, symbol and shortcut, and then shown on a button, in a menu or both.", pick: []int{0}},
		{name: "KvitUndoStack", about: "The changes that can be undone. The menu names the change, as in “Undo delete transaction”."},
	}},
	{"Fields and choices", []publicComponent{
		{name: "KvitField", about: "A line of text, with an error message, a password mode and a length limit."},
		{name: "KvitTextArea", about: "Several lines of text.", pick: []int{0}},
		{name: "KvitSearchField", about: "A search box with a button that clears it."},
		{name: "KvitNumberField", about: "A number that is checked against a smallest and a largest value."},
		{name: "KvitMoneyField", about: "An amount of money, with the number of decimals its currency uses."},
		{name: "KvitTypeAhead", about: "A field that suggests matches while the user types."},
		{name: "KvitSelect", about: "A drop-down list, at full size or as plain text inside a table.", pick: []int{0, 2}},
		{name: "KvitCalendar", about: "A month of days, or two months side by side, for picking one day or a range. It has buttons for the previous and next month.", pick: []int{6, 9, 10}},
		{name: "KvitCalendarPicker", about: "A field for a date or a range, typed or picked from its calendar. It can include a time of day.", pick: []int{6, 8, 10}},
		{name: "KvitSegmented", about: "Two to five short options, all shown at once, with one chosen. An option can have a picture before its words."},
		{name: "KvitRadioGroup", about: "A few options, with space to explain each one."},
		{name: "KvitCheck", about: "A check box that is off, on or partly on."},
		{name: "KvitSwitch", about: "An on/off setting that takes effect at once.", pick: []int{0}},
		{name: "KvitStepper", about: "A small number with a minus and a plus button."},
		{name: "KvitSlider", about: "A value chosen by dragging, with the number beside it."},
		{name: "KvitDualList", about: "Two lists for choosing items and putting them in order, either with buttons or by dragging."},
		{name: "KvitFormRow", about: "A field with its label, which is above the field on Windows and Linux and beside it on a Mac."},
		{name: "KvitSettingRow", about: "A row on a settings page, with the setting's name, a short explanation and the control.", pick: []int{0}},
		{name: "KvitSettingsSection", about: "Related settings on one card, with a title and a note. A row can open a page of its own."},
		{name: "KvitSettingsView", about: "An app's settings, shown in the app's window with a list of pages and a search.", pick: []int{0}},
		{name: "KvitPhoneSettings", about: "Settings for the pages your app serves to a paired iPhone over Tailscale.", pick: []int{0}},
	}},
	{"Tables and lists", []publicComponent{
		{name: "KvitTable", about: "A table whose columns can be sorted, resized, moved and hidden. The first one pictured has 250,000 rows.", pick: []int{0, 1}},
		{name: "KvitCell", about: "A cell in a table. It can hold text, a date, a reference, a number, money or a status.", pick: []int{0}},
		{name: "KvitRow", about: "A row in a list. It can hold a symbol, two lines of text and something at the end.", pick: []int{3}},
		{name: "KvitSlimRow", about: "A one-line row: a name, what it is, its state and one figure."},
		{name: "KvitTree", about: "A nested list. You can open and close its branches, and drag its items into order."},
		{name: "KvitSectionHeading", about: "A heading inside a list, with a count and an action for the whole group.", pick: []int{0, 4}},
		{name: "KvitTimeline", about: "What happened, newest first, and who did it."},
		{name: "KvitEmptyState", about: "What an empty page says, with a button for adding the first item. It can also be used for dropping files.", pick: []int{0, 1}},
	}},
	{"Charts and figures", []publicComponent{
		{name: "KvitTrend", about: "A line chart of one or two series. The values are shown as the pointer moves over it.", pick: []int{1, 2}},
		{name: "KvitNetFlow", about: "What came in and what went out in each period, with a line for the difference."},
		{name: "KvitSpark", about: "A tiny bar chart that fits in a row. A period with no data is left empty."},
		{name: "KvitStatTile", about: "A single figure on a card, with its change and recent history."},
		{name: "KvitGauge", about: "How much of a budget has been used. The tick shows where an even rate would be by now."},
		{name: "KvitBar", about: "A single amount on a scale."},
		{name: "KvitStackedBar", about: "Several amounts that add up to one total."},
		{name: "KvitDistribution", about: "The spread of a set of values: the smallest, the middle half, the median and the largest."},
		{name: "KvitDelta", about: "A change up or down, coloured by whether it is good news."},
		{name: "KvitFigure", about: "A number with its unit. A value that wasn't measured is shown as a dash rather than a zero."},
		{name: "KvitFigureBlock", about: "A large number with its name below."},
		{name: "KvitBeforeAfter", about: "The current value beside the one that would replace it."},
	}},
	{"Text, symbols and labels", []publicComponent{
		{name: "KvitLabel", about: "Text in seven sizes. Text that doesn't fit is shortened at the end, in the middle or after a number of lines.", pick: []int{0, 3}},
		{name: "KvitLink", about: "A link to a page or an action.", pick: []int{0}},
		{name: "KvitIcon", about: "A symbol from the Phosphor icon font, which is built into the library.", pick: []int{0}},
		{name: "KvitChip", about: "A small label for a kind or a state. It does nothing when pressed, so it has no outline. If the label ends in an ellipsis, hover over it to read it in full.", pick: []int{0, 3}},
		{name: "KvitChipButton", about: "A chip that opens something when pressed. Its outline tells it from a plain chip.", pick: []int{1, 4}},
		{name: "KvitTag", about: "A label in a colour the user chose. The last one has an × for removing it."},
		{name: "KvitBadge", about: "A count on something else, such as unread messages.", pick: []int{0}},
		{name: "KvitSlug", about: "A reference number or a code, in a fixed-width font."},
		{name: "KvitDot", about: "A small mark for a state. Its shape changes with its colour, for people who can't tell the colours apart."},
		{name: "KvitSignal", about: "A mark that shows a state and how many things are in it."},
		{name: "KvitPip", about: "A row of dots for a small count, such as three days out of five."},
	}},
	{"Messages, help and progress", []publicComponent{
		{name: "KvitDialog", about: "A question that has to be answered before you continue. Its buttons are in the order each system uses.", pick: []int{0, 4}},
		{name: "KvitPopover", about: "A small panel that opens next to a control.", pick: []int{0}},
		{name: "KvitFloatingView", about: "The details of a single item, shown over the list it came from."},
		{name: "KvitNotice", about: "A message that stays until the problem is fixed."},
		{name: "KvitToast", about: "A short message that goes away by itself. A toast with an Undo button stays until you close it."},
		{name: "KvitConfirmInPlace", about: "A strip that says what just happened, with an Undo button."},
		{name: "KvitProgress", about: "A progress bar, with the time left and buttons to pause or stop."},
		{name: "KvitProgressRing", about: "A turning ring for a task that may take any length of time."},
		{name: "KvitTooltip", about: "A short label that appears when the pointer rests on a control.", pick: []int{0}},
		{name: "KvitHoverCard", about: "More information about the thing under the pointer."},
		{name: "KvitHint", about: "An information symbol that opens an explanation."},
		{name: "KvitTip", about: "A tip that points out a feature. An app shows it until the user closes it."},
		{name: "KvitHelpLink", about: "A link to the help page for one place in the app. On a Mac it is the round question-mark button."},
		{name: "KvitSpotlight", about: "Darkens everything but one part of the window, for a guided tour."},
	}},
}

// anchor is the link GitHub gives a heading.
func anchor(heading string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(heading) {
		switch {
		case r == ' ':
			b.WriteByte('-')
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '-':
			b.WriteRune(r)
		}
	}
	return b.String()
}

// pictureTag shows a picture in the light theme, or in the dark one to a
// reader whose GitHub is dark.
func pictureTag(folder, name, alt string) string {
	return fmt.Sprintf(`<picture>
  <source media="(prefers-color-scheme: dark)" srcset="%[1]s%[2]s">
  <img src="%[1]s%[3]s" alt="%[4]s">
</picture>`, folder, pictureFile(tokens.Dark, name), pictureFile(tokens.Light, name), alt)
}

// renderGallery is the published gallery's README.md.
func renderGallery() string {
	const catalogue = "../../agent/skills/kvit-ui/catalog.md"
	var b strings.Builder
	b.WriteString(`<!-- Written by ./build.sh --publish from cmd/kvit-ui-gallery/publishtext.go. Edit that file instead. -->

# Component gallery

This page has a picture of every kvit-ui component. The pictures are in the
light or the dark theme, whichever your GitHub is set to. "Code" goes to a
component's fields and working samples.

To try the components themselves, run the gallery app:

` + "```sh\ngo run github.com/kvit-s/kvit-ui/cmd/kvit-ui-gallery@latest\n```\n")
	for _, g := range publicGroups {
		var links []string
		for _, c := range g.components {
			name := publicName(c.name)
			links = append(links, fmt.Sprintf("[%s](#%s)", name, anchor(name)))
		}
		fmt.Fprintf(&b, "\n**[%s](#%s):** %s\n", g.name, anchor(g.name), strings.Join(links, ", "))
	}
	for _, g := range publicGroups {
		fmt.Fprintf(&b, "\n## %s\n", g.name)
		for _, c := range g.components {
			name, shown := publicName(c.name), publicName(c.name)
			if c.name == "KvitWindow" {
				shown = "sample"
			}
			fmt.Fprintf(&b, "\n### %s\n\n%s [Code](%s#%s)\n\n%s\n", name, c.about, catalogue, anchor(c.name),
				pictureTag("pictures/", shown, name))
		}
	}
	fmt.Fprintf(&b, `
## System looks

The same controls in kvit-ui's own look, in Windows 11's and in macOS's. An app
chooses with `+"`ui.SetLook`"+`, and can let people choose with a settings row,
`+"`NewLookSetting`"+`. Most other controls have these looks too, such as text
fields, menus, tables, sidebars and toolbars. In the light and dark themes so do
the window's backgrounds. The other components, such as chips, badges and charts,
keep kvit-ui's shapes, in the system's font and accent colour.

%s
`, pictureTag("pictures/", "looks", "The same controls in three looks"))
	return b.String()
}
