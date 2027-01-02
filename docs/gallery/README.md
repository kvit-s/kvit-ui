<!-- Written by ./build.sh --publish from cmd/kvit-ui-gallery/publishtext.go. Edit that file instead. -->

# Component gallery

This page has a picture of every kvit-ui component. The pictures are in the
light or the dark theme, whichever your GitHub is set to. "Code" goes to a
component's fields and working samples.

To try the components themselves, run the gallery app:

```sh
go run github.com/kvit-s/kvit-ui/cmd/kvit-ui-gallery@latest
```

**[Windows and navigation](#windows-and-navigation):** [Window](#window), [Header](#header), [Sidebar](#sidebar), [SidebarItem](#sidebaritem), [SidebarHeading](#sidebarheading), [Tab](#tab), [Breadcrumb](#breadcrumb), [History](#history), [Pages](#pages), [ViewHead](#viewhead), [StatusBar](#statusbar)

**[Layout](#layout):** [Stack](#stack), [Transition](#transition), [Line](#line), [FlowLayout](#flowlayout), [SplitView](#splitview), [Pane](#pane), [Panel](#panel), [Card](#card), [Disclosure](#disclosure), [DisclosureMark](#disclosuremark), [DisclosureName](#disclosurename), [Region](#region), [ScrollBar](#scrollbar), [Divider](#divider)

**[Buttons, menus and commands](#buttons-menus-and-commands):** [Button](#button), [IconButton](#iconbutton), [MenuButton](#menubutton), [SplitButton](#splitbutton), [ChoiceButton](#choicebutton), [Menu](#menu), [MenuItem](#menuitem), [MenuBar](#menubar), [Toolbar](#toolbar), [Command](#command), [UndoStack](#undostack)

**[Fields and choices](#fields-and-choices):** [Field](#field), [TextArea](#textarea), [SearchField](#searchfield), [NumberField](#numberfield), [MoneyField](#moneyfield), [TypeAhead](#typeahead), [Select](#select), [Calendar](#calendar), [CalendarPicker](#calendarpicker), [Segmented](#segmented), [RadioGroup](#radiogroup), [Check](#check), [Switch](#switch), [Stepper](#stepper), [Slider](#slider), [DualList](#duallist), [FormRow](#formrow), [SettingRow](#settingrow), [SettingsSection](#settingssection), [SettingsView](#settingsview), [PhoneSettings](#phonesettings)

**[Tables and lists](#tables-and-lists):** [Table](#table), [Cell](#cell), [Row](#row), [SlimRow](#slimrow), [Tree](#tree), [SectionHeading](#sectionheading), [Timeline](#timeline), [EmptyState](#emptystate)

**[Charts and figures](#charts-and-figures):** [Trend](#trend), [NetFlow](#netflow), [Spark](#spark), [StatTile](#stattile), [Gauge](#gauge), [Bar](#bar), [StackedBar](#stackedbar), [Distribution](#distribution), [Delta](#delta), [Figure](#figure), [FigureBlock](#figureblock), [BeforeAfter](#beforeafter)

**[Text, symbols and labels](#text-symbols-and-labels):** [Label](#label), [Link](#link), [Icon](#icon), [Chip](#chip), [ChipButton](#chipbutton), [Tag](#tag), [Badge](#badge), [Slug](#slug), [Dot](#dot), [Signal](#signal), [Pip](#pip)

**[Messages, help and progress](#messages-help-and-progress):** [Dialog](#dialog), [Popover](#popover), [FloatingView](#floatingview), [Notice](#notice), [Toast](#toast), [ConfirmInPlace](#confirminplace), [Progress](#progress), [ProgressRing](#progressring), [Tooltip](#tooltip), [HoverCard](#hovercard), [Hint](#hint), [Tip](#tip), [HelpLink](#helplink), [Spotlight](#spotlight)

## Windows and navigation

### Window

An app's main window, with a menu bar, a header, a sidebar, a body and a status bar. [Code](../../agent/skills/kvit-ui/catalog.md#kvitwindow)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-sample.png">
  <img src="pictures/light-sample.png" alt="Window">
</picture>

### Header

The strip across the top: the app's name, its main tabs and a few buttons. [Code](../../agent/skills/kvit-ui/catalog.md#kvitheader)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Header.png">
  <img src="pictures/light-Header.png" alt="Header">
</picture>

### Sidebar

The list of places down the left side, with headings and folders. When the window is narrow, only the symbols are shown. [Code](../../agent/skills/kvit-ui/catalog.md#kvitsidebar)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Sidebar.png">
  <img src="pictures/light-Sidebar.png" alt="Sidebar">
</picture>

### SidebarItem

A single place in the sidebar: a symbol or a picture, a name and an optional count. [Code](../../agent/skills/kvit-ui/catalog.md#kvitsidebaritem)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-SidebarItem.png">
  <img src="pictures/light-SidebarItem.png" alt="SidebarItem">
</picture>

### SidebarHeading

The name above a group of places in the sidebar. [Code](../../agent/skills/kvit-ui/catalog.md#kvitsidebarheading)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-SidebarHeading.png">
  <img src="pictures/light-SidebarHeading.png" alt="SidebarHeading">
</picture>

### Tab

A tab in a row of tabs, with an optional count. [Code](../../agent/skills/kvit-ui/catalog.md#kvittab)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Tab.png">
  <img src="pictures/light-Tab.png" alt="Tab">
</picture>

### Breadcrumb

The path to the current page. A long path is shortened in the middle. [Code](../../agent/skills/kvit-ui/catalog.md#kvitbreadcrumb)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Breadcrumb.png">
  <img src="pictures/light-Breadcrumb.png" alt="Breadcrumb">
</picture>

### History

The places already visited, and a Back button for returning to them. [Code](../../agent/skills/kvit-ui/catalog.md#kvithistory)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-History.png">
  <img src="pictures/light-History.png" alt="History">
</picture>

### Pages

Shows one page at a time. A page further in slides in from the right, and going back brings the earlier one in from the left. [Code](../../agent/skills/kvit-ui/catalog.md#kvitpages)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Pages.png">
  <img src="pictures/light-Pages.png" alt="Pages">
</picture>

### ViewHead

The top of a page: its title, how many things are on it, and the controls that act on them. [Code](../../agent/skills/kvit-ui/catalog.md#kvitviewhead)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-ViewHead.png">
  <img src="pictures/light-ViewHead.png" alt="ViewHead">
</picture>

### StatusBar

The strip along the bottom: what the app is doing, and facts that can be links. [Code](../../agent/skills/kvit-ui/catalog.md#kvitstatusbar)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-StatusBar.png">
  <img src="pictures/light-StatusBar.png" alt="StatusBar">
</picture>

## Layout

### Stack

Puts parts one under another. A hidden part takes no space. [Code](../../agent/skills/kvit-ui/catalog.md#kvitstack)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Stack.png">
  <img src="pictures/light-Stack.png" alt="Stack">
</picture>

### Transition

When you choose a row, it moves up and opens into a card. When you press Done, the card shrinks a little and fades, and then the list closes the gap. [Code](../../agent/skills/kvit-ui/catalog.md#kvittransition)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Transition.png">
  <img src="pictures/light-Transition.png" alt="Transition">
</picture>

### Line

Puts parts side by side. Any part can grow to fill the width left over. [Code](../../agent/skills/kvit-ui/catalog.md#kvitline)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Line.png">
  <img src="pictures/light-Line.png" alt="Line">
</picture>

### FlowLayout

Puts parts left to right and starts a new line when the next one doesn't fit. [Code](../../agent/skills/kvit-ui/catalog.md#kvitflowlayout)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-FlowLayout.png">
  <img src="pictures/light-FlowLayout.png" alt="FlowLayout">
</picture>

### SplitView

Two panes with a draggable divider between them. [Code](../../agent/skills/kvit-ui/catalog.md#kvitsplitview)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-SplitView.png">
  <img src="pictures/light-SplitView.png" alt="SplitView">
</picture>

### Pane

A side pane with details of the selected thing. [Code](../../agent/skills/kvit-ui/catalog.md#kvitpane)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Pane.png">
  <img src="pictures/light-Pane.png" alt="Pane">
</picture>

### Panel

An area with a background of its own, such as a toolbar strip. [Code](../../agent/skills/kvit-ui/catalog.md#kvitpanel)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Panel.png">
  <img src="pictures/light-Panel.png" alt="Panel">
</picture>

### Card

A bordered box that holds one thing. It can be pressed or selected. [Code](../../agent/skills/kvit-ui/catalog.md#kvitcard)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Card.png">
  <img src="pictures/light-Card.png" alt="Card">
</picture>

### Disclosure

A heading you press to show or hide the items below it. The chevron follows the name, and the counts line up on the right. [Code](../../agent/skills/kvit-ui/catalog.md#kvitdisclosure)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Disclosure.png">
  <img src="pictures/light-Disclosure.png" alt="Disclosure">
</picture>

### DisclosureMark

A chevron for a row that you lay out yourself. It turns as the row opens or closes. [Code](../../agent/skills/kvit-ui/catalog.md#kvitdisclosuremark)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-DisclosureMark.png">
  <img src="pictures/light-DisclosureMark.png" alt="DisclosureMark">
</picture>

### DisclosureName

A name with a chevron after it, for the first column of a row. In the picture, pressing the name shows the project's details, and pressing the rest of the row shows the remaining task. [Code](../../agent/skills/kvit-ui/catalog.md#kvitdisclosurename)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-DisclosureName.png">
  <img src="pictures/light-DisclosureName.png" alt="DisclosureName">
</picture>

### Region

An area that scrolls when its content doesn't fit. [Code](../../agent/skills/kvit-ui/catalog.md#kvitregion)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Region.png">
  <img src="pictures/light-Region.png" alt="Region">
</picture>

### ScrollBar

A scroll bar in a strip of its own, so it never covers the content. [Code](../../agent/skills/kvit-ui/catalog.md#kvitscrollbar)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-ScrollBar.png">
  <img src="pictures/light-ScrollBar.png" alt="ScrollBar">
</picture>

### Divider

A thin line between two things. [Code](../../agent/skills/kvit-ui/catalog.md#kvitdivider)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Divider.png">
  <img src="pictures/light-Divider.png" alt="Divider">
</picture>

## Buttons, menus and commands

### Button

A button in three styles, and a fourth without an outline for toolbars. It can have a symbol, a busy state and a red version for deleting. [Code](../../agent/skills/kvit-ui/catalog.md#kvitbutton)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Button.png">
  <img src="pictures/light-Button.png" alt="Button">
</picture>

### IconButton

A button that only shows a symbol. Its name appears as a tooltip. [Code](../../agent/skills/kvit-ui/catalog.md#kviticonbutton)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-IconButton.png">
  <img src="pictures/light-IconButton.png" alt="IconButton">
</picture>

### MenuButton

A button that opens a menu. [Code](../../agent/skills/kvit-ui/catalog.md#kvitmenubutton)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-MenuButton.png">
  <img src="pictures/light-MenuButton.png" alt="MenuButton">
</picture>

### SplitButton

A button with an arrow beside it that offers other versions of the same action. [Code](../../agent/skills/kvit-ui/catalog.md#kvitsplitbutton)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-SplitButton.png">
  <img src="pictures/light-SplitButton.png" alt="SplitButton">
</picture>

### ChoiceButton

A button joined to a list of values. Pressing it runs the action with the chosen value. [Code](../../agent/skills/kvit-ui/catalog.md#kvitchoicebutton)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-ChoiceButton.png">
  <img src="pictures/light-ChoiceButton.png" alt="ChoiceButton">
</picture>

### Menu

A menu with symbols, shortcuts and access keys. A Mac shows its own menus instead. [Code](../../agent/skills/kvit-ui/catalog.md#kvitmenu)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Menu.png">
  <img src="pictures/light-Menu.png" alt="Menu">
</picture>

### MenuItem

A line in a menu. It can have a submenu, a tick, or a dot for the chosen option. [Code](../../agent/skills/kvit-ui/catalog.md#kvitmenuitem)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-MenuItem.png">
  <img src="pictures/light-MenuItem.png" alt="MenuItem">
</picture>

### MenuBar

The window's menus, in the order each system uses. On a Mac they are in the bar at the top of the screen. [Code](../../agent/skills/kvit-ui/catalog.md#kvitmenubar)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-MenuBar.png">
  <img src="pictures/light-MenuBar.png" alt="MenuBar">
</picture>

### Toolbar

The main commands as buttons. A narrow toolbar drops the words, and then puts the least important buttons in a menu. [Code](../../agent/skills/kvit-ui/catalog.md#kvittoolbar)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Toolbar.png">
  <img src="pictures/light-Toolbar.png" alt="Toolbar">
</picture>

### Command

An action written once, with its name, symbol and shortcut, and then shown on a button, in a menu or both. [Code](../../agent/skills/kvit-ui/catalog.md#kvitcommand)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Command.png">
  <img src="pictures/light-Command.png" alt="Command">
</picture>

### UndoStack

The changes that can be undone. The menu names the change, as in “Undo delete transaction”. [Code](../../agent/skills/kvit-ui/catalog.md#kvitundostack)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-UndoStack.png">
  <img src="pictures/light-UndoStack.png" alt="UndoStack">
</picture>

## Fields and choices

### Field

A line of text, with an error message, a password mode and a length limit. [Code](../../agent/skills/kvit-ui/catalog.md#kvitfield)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Field.png">
  <img src="pictures/light-Field.png" alt="Field">
</picture>

### TextArea

Several lines of text. [Code](../../agent/skills/kvit-ui/catalog.md#kvittextarea)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-TextArea.png">
  <img src="pictures/light-TextArea.png" alt="TextArea">
</picture>

### SearchField

A search box with a button that clears it. [Code](../../agent/skills/kvit-ui/catalog.md#kvitsearchfield)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-SearchField.png">
  <img src="pictures/light-SearchField.png" alt="SearchField">
</picture>

### NumberField

A number that is checked against a smallest and a largest value. [Code](../../agent/skills/kvit-ui/catalog.md#kvitnumberfield)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-NumberField.png">
  <img src="pictures/light-NumberField.png" alt="NumberField">
</picture>

### MoneyField

An amount of money, with the number of decimals its currency uses. [Code](../../agent/skills/kvit-ui/catalog.md#kvitmoneyfield)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-MoneyField.png">
  <img src="pictures/light-MoneyField.png" alt="MoneyField">
</picture>

### TypeAhead

A field that suggests matches while the user types. [Code](../../agent/skills/kvit-ui/catalog.md#kvittypeahead)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-TypeAhead.png">
  <img src="pictures/light-TypeAhead.png" alt="TypeAhead">
</picture>

### Select

A drop-down list, at full size or as plain text inside a table. [Code](../../agent/skills/kvit-ui/catalog.md#kvitselect)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Select.png">
  <img src="pictures/light-Select.png" alt="Select">
</picture>

### Calendar

A month of days, or two months side by side, for picking one day or a range. It has buttons for the previous and next month. [Code](../../agent/skills/kvit-ui/catalog.md#kvitcalendar)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Calendar.png">
  <img src="pictures/light-Calendar.png" alt="Calendar">
</picture>

### CalendarPicker

A field for a date or a range, typed or picked from its calendar. It can include a time of day. [Code](../../agent/skills/kvit-ui/catalog.md#kvitcalendarpicker)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-CalendarPicker.png">
  <img src="pictures/light-CalendarPicker.png" alt="CalendarPicker">
</picture>

### Segmented

Two to five short options, all shown at once, with one chosen. An option can have a picture before its words. [Code](../../agent/skills/kvit-ui/catalog.md#kvitsegmented)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Segmented.png">
  <img src="pictures/light-Segmented.png" alt="Segmented">
</picture>

### RadioGroup

A few options, with space to explain each one. [Code](../../agent/skills/kvit-ui/catalog.md#kvitradiogroup)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-RadioGroup.png">
  <img src="pictures/light-RadioGroup.png" alt="RadioGroup">
</picture>

### Check

A check box that is off, on or partly on. [Code](../../agent/skills/kvit-ui/catalog.md#kvitcheck)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Check.png">
  <img src="pictures/light-Check.png" alt="Check">
</picture>

### Switch

An on/off setting that takes effect at once. [Code](../../agent/skills/kvit-ui/catalog.md#kvitswitch)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Switch.png">
  <img src="pictures/light-Switch.png" alt="Switch">
</picture>

### Stepper

A small number with a minus and a plus button. [Code](../../agent/skills/kvit-ui/catalog.md#kvitstepper)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Stepper.png">
  <img src="pictures/light-Stepper.png" alt="Stepper">
</picture>

### Slider

A value chosen by dragging, with the number beside it. [Code](../../agent/skills/kvit-ui/catalog.md#kvitslider)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Slider.png">
  <img src="pictures/light-Slider.png" alt="Slider">
</picture>

### DualList

Two lists for choosing items and putting them in order, either with buttons or by dragging. [Code](../../agent/skills/kvit-ui/catalog.md#kvitduallist)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-DualList.png">
  <img src="pictures/light-DualList.png" alt="DualList">
</picture>

### FormRow

A field with its label, which is above the field on Windows and Linux and beside it on a Mac. [Code](../../agent/skills/kvit-ui/catalog.md#kvitformrow)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-FormRow.png">
  <img src="pictures/light-FormRow.png" alt="FormRow">
</picture>

### SettingRow

A row on a settings page, with the setting's name, a short explanation and the control. [Code](../../agent/skills/kvit-ui/catalog.md#kvitsettingrow)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-SettingRow.png">
  <img src="pictures/light-SettingRow.png" alt="SettingRow">
</picture>

### SettingsSection

Related settings on one card, with a title and a note. A row can open a page of its own. [Code](../../agent/skills/kvit-ui/catalog.md#kvitsettingssection)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-SettingsSection.png">
  <img src="pictures/light-SettingsSection.png" alt="SettingsSection">
</picture>

### SettingsView

An app's settings, shown in the app's window with a list of pages and a search. [Code](../../agent/skills/kvit-ui/catalog.md#kvitsettingsview)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-SettingsView.png">
  <img src="pictures/light-SettingsView.png" alt="SettingsView">
</picture>

### PhoneSettings

Settings for the pages your app serves to a paired iPhone over Tailscale. [Code](../../agent/skills/kvit-ui/catalog.md#kvitphonesettings)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-PhoneSettings.png">
  <img src="pictures/light-PhoneSettings.png" alt="PhoneSettings">
</picture>

## Tables and lists

### Table

A table whose columns can be sorted, resized, moved and hidden. The first one pictured has 250,000 rows. [Code](../../agent/skills/kvit-ui/catalog.md#kvittable)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Table.png">
  <img src="pictures/light-Table.png" alt="Table">
</picture>

### Cell

A cell in a table. It can hold text, a date, a reference, a number, money or a status. [Code](../../agent/skills/kvit-ui/catalog.md#kvitcell)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Cell.png">
  <img src="pictures/light-Cell.png" alt="Cell">
</picture>

### Row

A row in a list. It can hold a symbol, two lines of text and something at the end. [Code](../../agent/skills/kvit-ui/catalog.md#kvitrow)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Row.png">
  <img src="pictures/light-Row.png" alt="Row">
</picture>

### SlimRow

A one-line row: a name, what it is, its state and one figure. [Code](../../agent/skills/kvit-ui/catalog.md#kvitslimrow)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-SlimRow.png">
  <img src="pictures/light-SlimRow.png" alt="SlimRow">
</picture>

### Tree

A nested list. You can open and close its branches, and drag its items into order. [Code](../../agent/skills/kvit-ui/catalog.md#kvittree)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Tree.png">
  <img src="pictures/light-Tree.png" alt="Tree">
</picture>

### SectionHeading

A heading inside a list, with a count and an action for the whole group. [Code](../../agent/skills/kvit-ui/catalog.md#kvitsectionheading)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-SectionHeading.png">
  <img src="pictures/light-SectionHeading.png" alt="SectionHeading">
</picture>

### Timeline

What happened, newest first, and who did it. [Code](../../agent/skills/kvit-ui/catalog.md#kvittimeline)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Timeline.png">
  <img src="pictures/light-Timeline.png" alt="Timeline">
</picture>

### EmptyState

What an empty page says, with a button for adding the first item. It can also be used for dropping files. [Code](../../agent/skills/kvit-ui/catalog.md#kvitemptystate)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-EmptyState.png">
  <img src="pictures/light-EmptyState.png" alt="EmptyState">
</picture>

## Charts and figures

### Trend

A line chart of one or two series. The values are shown as the pointer moves over it. [Code](../../agent/skills/kvit-ui/catalog.md#kvittrend)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Trend.png">
  <img src="pictures/light-Trend.png" alt="Trend">
</picture>

### NetFlow

What came in and what went out in each period, with a line for the difference. [Code](../../agent/skills/kvit-ui/catalog.md#kvitnetflow)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-NetFlow.png">
  <img src="pictures/light-NetFlow.png" alt="NetFlow">
</picture>

### Spark

A tiny bar chart that fits in a row. A period with no data is left empty. [Code](../../agent/skills/kvit-ui/catalog.md#kvitspark)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Spark.png">
  <img src="pictures/light-Spark.png" alt="Spark">
</picture>

### StatTile

A single figure on a card, with its change and recent history. [Code](../../agent/skills/kvit-ui/catalog.md#kvitstattile)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-StatTile.png">
  <img src="pictures/light-StatTile.png" alt="StatTile">
</picture>

### Gauge

How much of a budget has been used. The tick shows where an even rate would be by now. [Code](../../agent/skills/kvit-ui/catalog.md#kvitgauge)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Gauge.png">
  <img src="pictures/light-Gauge.png" alt="Gauge">
</picture>

### Bar

A single amount on a scale. [Code](../../agent/skills/kvit-ui/catalog.md#kvitbar)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Bar.png">
  <img src="pictures/light-Bar.png" alt="Bar">
</picture>

### StackedBar

Several amounts that add up to one total. [Code](../../agent/skills/kvit-ui/catalog.md#kvitstackedbar)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-StackedBar.png">
  <img src="pictures/light-StackedBar.png" alt="StackedBar">
</picture>

### Distribution

The spread of a set of values: the smallest, the middle half, the median and the largest. [Code](../../agent/skills/kvit-ui/catalog.md#kvitdistribution)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Distribution.png">
  <img src="pictures/light-Distribution.png" alt="Distribution">
</picture>

### Delta

A change up or down, coloured by whether it is good news. [Code](../../agent/skills/kvit-ui/catalog.md#kvitdelta)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Delta.png">
  <img src="pictures/light-Delta.png" alt="Delta">
</picture>

### Figure

A number with its unit. A value that wasn't measured is shown as a dash rather than a zero. [Code](../../agent/skills/kvit-ui/catalog.md#kvitfigure)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Figure.png">
  <img src="pictures/light-Figure.png" alt="Figure">
</picture>

### FigureBlock

A large number with its name below. [Code](../../agent/skills/kvit-ui/catalog.md#kvitfigureblock)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-FigureBlock.png">
  <img src="pictures/light-FigureBlock.png" alt="FigureBlock">
</picture>

### BeforeAfter

The current value beside the one that would replace it. [Code](../../agent/skills/kvit-ui/catalog.md#kvitbeforeafter)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-BeforeAfter.png">
  <img src="pictures/light-BeforeAfter.png" alt="BeforeAfter">
</picture>

## Text, symbols and labels

### Label

Text in seven sizes. Text that doesn't fit is shortened at the end, in the middle or after a number of lines. [Code](../../agent/skills/kvit-ui/catalog.md#kvitlabel)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Label.png">
  <img src="pictures/light-Label.png" alt="Label">
</picture>

### Link

A link to a page or an action. [Code](../../agent/skills/kvit-ui/catalog.md#kvitlink)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Link.png">
  <img src="pictures/light-Link.png" alt="Link">
</picture>

### Icon

A symbol from the Phosphor icon font, which is built into the library. [Code](../../agent/skills/kvit-ui/catalog.md#kviticon)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Icon.png">
  <img src="pictures/light-Icon.png" alt="Icon">
</picture>

### Chip

A small label for a kind or a state. It does nothing when pressed, so it has no outline. If the label ends in an ellipsis, hover over it to read it in full. [Code](../../agent/skills/kvit-ui/catalog.md#kvitchip)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Chip.png">
  <img src="pictures/light-Chip.png" alt="Chip">
</picture>

### ChipButton

A chip that opens something when pressed. Its outline tells it from a plain chip. [Code](../../agent/skills/kvit-ui/catalog.md#kvitchipbutton)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-ChipButton.png">
  <img src="pictures/light-ChipButton.png" alt="ChipButton">
</picture>

### Tag

A label in a colour the user chose. The last one has an × for removing it. [Code](../../agent/skills/kvit-ui/catalog.md#kvittag)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Tag.png">
  <img src="pictures/light-Tag.png" alt="Tag">
</picture>

### Badge

A count on something else, such as unread messages. [Code](../../agent/skills/kvit-ui/catalog.md#kvitbadge)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Badge.png">
  <img src="pictures/light-Badge.png" alt="Badge">
</picture>

### Slug

A reference number or a code, in a fixed-width font. [Code](../../agent/skills/kvit-ui/catalog.md#kvitslug)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Slug.png">
  <img src="pictures/light-Slug.png" alt="Slug">
</picture>

### Dot

A small mark for a state. Its shape changes with its colour, for people who can't tell the colours apart. [Code](../../agent/skills/kvit-ui/catalog.md#kvitdot)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Dot.png">
  <img src="pictures/light-Dot.png" alt="Dot">
</picture>

### Signal

A mark that shows a state and how many things are in it. [Code](../../agent/skills/kvit-ui/catalog.md#kvitsignal)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Signal.png">
  <img src="pictures/light-Signal.png" alt="Signal">
</picture>

### Pip

A row of dots for a small count, such as three days out of five. [Code](../../agent/skills/kvit-ui/catalog.md#kvitpip)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Pip.png">
  <img src="pictures/light-Pip.png" alt="Pip">
</picture>

## Messages, help and progress

### Dialog

A question that has to be answered before you continue. Its buttons are in the order each system uses. [Code](../../agent/skills/kvit-ui/catalog.md#kvitdialog)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Dialog.png">
  <img src="pictures/light-Dialog.png" alt="Dialog">
</picture>

### Popover

A small panel that opens next to a control. [Code](../../agent/skills/kvit-ui/catalog.md#kvitpopover)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Popover.png">
  <img src="pictures/light-Popover.png" alt="Popover">
</picture>

### FloatingView

The details of a single item, shown over the list it came from. [Code](../../agent/skills/kvit-ui/catalog.md#kvitfloatingview)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-FloatingView.png">
  <img src="pictures/light-FloatingView.png" alt="FloatingView">
</picture>

### Notice

A message that stays until the problem is fixed. [Code](../../agent/skills/kvit-ui/catalog.md#kvitnotice)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Notice.png">
  <img src="pictures/light-Notice.png" alt="Notice">
</picture>

### Toast

A short message that goes away by itself. A toast with an Undo button stays until you close it. [Code](../../agent/skills/kvit-ui/catalog.md#kvittoast)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Toast.png">
  <img src="pictures/light-Toast.png" alt="Toast">
</picture>

### ConfirmInPlace

A strip that says what just happened, with an Undo button. [Code](../../agent/skills/kvit-ui/catalog.md#kvitconfirminplace)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-ConfirmInPlace.png">
  <img src="pictures/light-ConfirmInPlace.png" alt="ConfirmInPlace">
</picture>

### Progress

A progress bar, with the time left and buttons to pause or stop. [Code](../../agent/skills/kvit-ui/catalog.md#kvitprogress)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Progress.png">
  <img src="pictures/light-Progress.png" alt="Progress">
</picture>

### ProgressRing

A turning ring for a task that may take any length of time. [Code](../../agent/skills/kvit-ui/catalog.md#kvitprogressring)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-ProgressRing.png">
  <img src="pictures/light-ProgressRing.png" alt="ProgressRing">
</picture>

### Tooltip

A short label that appears when the pointer rests on a control. [Code](../../agent/skills/kvit-ui/catalog.md#kvittooltip)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Tooltip.png">
  <img src="pictures/light-Tooltip.png" alt="Tooltip">
</picture>

### HoverCard

More information about the thing under the pointer. [Code](../../agent/skills/kvit-ui/catalog.md#kvithovercard)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-HoverCard.png">
  <img src="pictures/light-HoverCard.png" alt="HoverCard">
</picture>

### Hint

An information symbol that opens an explanation. [Code](../../agent/skills/kvit-ui/catalog.md#kvithint)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Hint.png">
  <img src="pictures/light-Hint.png" alt="Hint">
</picture>

### Tip

A tip that points out a feature. An app shows it until the user closes it. [Code](../../agent/skills/kvit-ui/catalog.md#kvittip)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Tip.png">
  <img src="pictures/light-Tip.png" alt="Tip">
</picture>

### HelpLink

A link to the help page for one place in the app. On a Mac it is the round question-mark button. [Code](../../agent/skills/kvit-ui/catalog.md#kvithelplink)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-HelpLink.png">
  <img src="pictures/light-HelpLink.png" alt="HelpLink">
</picture>

### Spotlight

Darkens everything but one part of the window, for a guided tour. [Code](../../agent/skills/kvit-ui/catalog.md#kvitspotlight)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-Spotlight.png">
  <img src="pictures/light-Spotlight.png" alt="Spotlight">
</picture>

## System looks

The same controls in kvit-ui's own look, in Windows 11's and in macOS's. An app
chooses with `ui.SetLook`, and can let people choose with a settings row,
`NewLookSetting`. Most other controls have these looks too, such as text
fields, menus, tables, sidebars and toolbars. In the light and dark themes so do
the window's backgrounds. The other components, such as chips, badges and charts,
keep kvit-ui's shapes, in the system's font and accent colour.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="pictures/dark-looks.png">
  <img src="pictures/light-looks.png" alt="The same controls in three looks">
</picture>
