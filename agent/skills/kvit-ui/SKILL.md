---
name: kvit-ui
description: Build and review Go desktop interfaces with kvit-ui and unison. Choose components, colours, labels, commands and shortcuts, then check the result in the gallery and in headless tests.
---

# Desktop interfaces with kvit-ui

Use the library's components and named design values to build Go
interfaces on unison. The HTML mockups let you compare layouts before
implementing a screen.

One `import "github.com/kvit-s/kvit-ui/kvitui"` reaches every component, the
`UI` that holds the theme (`ui.Theme`), the interface size (`ui.Interface`)
and the fonts, and every colour and size by name (`kvitui.InkTextMuted`,
`kvitui.SizeSpace`).

`catalog.md` beside this file is the reference. It says how many components
there are and lists every one of them: what it is for, the fields and
constructor it has, and a working sample. It is written from the same list
the gallery draws, so it describes what actually exists. In a checkout of
kvit-ui, this writes it again:

```sh
go run ./cmd/kvit-ui-gallery --catalog agent/skills/kvit-ui/catalog.md
```

## Ask for a screen in the vocabulary, not in measurements

The single most useful thing to get right. A request written in what things
*mean* is buildable; a request written in values is not.

> a slim row with the project name, a health phrase, and the attention figure
> right aligned

is buildable. It names components (`SlimRow`, `Figure`) and meanings (a name,
a phrase, a figure), and it draws correctly in all four themes.

> a 30-pixel row with #e6b877 text on the right

is not. It names values instead of meanings: the hex is wrong in three of the
four themes, and 30 pixels stops being right the moment somebody changes the
interface size. A screen written that way passes review on the machine it was
drawn on and fails everywhere else.

This applies to describing an existing screen as much as to asking for a new
one. "The stalled projects are red" is a description that survives a theme
change; "the stalled projects are #c0392b" is not.

## The rules that must not be broken

Each of them is enforced by a test, and each exists because breaking it
produced a specific defect.

**No colour literal.** Every colour comes from the theme, as an `Ink`
(`kvitui.InkDanger`) read when the component draws. A literal is correct in
the theme it was picked in and wrong in the other three, and the
high-contrast pass is what catches it. If a screen needs a hue that is not a
design value, it needs one: say so rather than writing the value.
`rules_test.go` fails on a colour literal outside the design values.

**No numeric font size.** Every size is a type role: `RoleCaption`,
`RoleSmall`, `RoleBody`, `RoleStrong`, `RoleTitle`, `RoleHeadline`,
`RoleDisplay`, turned into pixels by `ui.Size(role)`. A numeric size does not
move when the reader changes the interface size, so the text stays put while
everything around it grows.

**No unnamed spacing or geometry.** The interface names the spacing scale
(`SizeSpaceTight`, `SizeSpaceSnug`, `SizeSpaceNear`, `SizeSpace`,
`SizeSpaceWide`, `SizeSpaceLoose`), the row heights, the control heights, the
radii and the reflow breakpoints, each a `Measure` read at layout time.
`kvitui.Px(n)` is for a measurement that has no name yet; a `Px` with a
literal in it that a second view will also need is a design value waiting to
be added. A size read once when a panel is built keeps the size it had then.
`TestPagesFollowTheInterfaceSize` finds this in the gallery's pages where it
changes a page's height, and does not look at an app's screens.

**Every distinction carries a second channel besides hue.** About one man in
twelve cannot separate red from green, and every screenshot is judged in
grayscale by somebody eventually. So a selected tab has an underline as well
as a colour, a health level has a shape as well as a hue, a `Bar` that shows an
upper bound is hatched and a `Figure` that does has a "~" before it (`Bounded`
on both), a link is underlined under the pointer or the keyboard, and all the
time inside a sentence (`Underline` in its `text.Style`), and a chip's word
says the state its colour stands for. When adding a state, say what its second
channel is.

**A value that was not measured is not zero.** `Figure` draws an em dash,
`Bar` draws a tick at the origin, `Spark` draws a baseline tick, a chart
takes `kvitui.NotMeasured` for a hole, and a `Trend` with no data shows an
`EmptyState` rather than an axis drawn around zeros. The other charts do not:
an empty `Spark` draws nothing and an empty `NetFlow` its baseline alone, so
show an `EmptyState` in their place. A balance nobody has
computed and a balance of zero are different facts, and drawing them the
same way states something false.

**A count is handed over as a number and a noun, never as a finished
phrase.** The components that say how many of something there is —
`ViewHead`, `SectionHeading`, `Badge`, `SidebarItem`, `SearchField` — take the
number in `Count` (or `Matches`) and the word for one of the things in
`Counted` (or `MatchedNoun`), plus `CountedPlural` (or `MatchedNounPlural`)
where English's suffixed s is wrong. The component groups the digits the way
the reader's locale groups them (`ui.Number`) and picks the form, so one
account reads "1 account" and twelve hundred read "1,200 accounts".

**A control is a control, not a panel with a mouse handler.** Use `Button`,
`IconButton`, `Check`, `Switch` and the rest. A bare panel with a mouse
handler reaches no assistive technology: a screen reader is not told what it
is, the keyboard cannot get to it, and Space does nothing. Anything whose
whole label is a symbol also needs a `Label` in words, and that one string
becomes both the tooltip and the name a screen reader says. The gallery's
`TestEveryControlSaysWhatItIs` fails on a reachable control with no role or
no name, and on one a screen reader is told nothing about, as a button inside
a heading is; `Session.CheckNamed` checks an app's screen for the same.

**A label that does nothing does not look or read like a button.** `Chip` says
what something is or what state it is in, and does nothing when pressed: it
has a tinted ground and no outline. `ChipButton` opens something, and has an
outline, just inside its edge when it is `Strong`. The outline is all a reader
has to tell the two apart before the pointer is on either, so use `Chip` for
every label that cannot be pressed, `ChipButton` for every one that can, and
draw no outline round a label of the app's own.
`TestAChipCanBeToldFromAChipButtonAtRest` holds the two apart in every tone,
theme and look. The word matters as much: a chip's word is a kind or a state,
never one that is also a command: a status label reading "Open" is taken for a
button that opens something, and "Unanswered" is not. A `Tag`, content the
reader wrote, does nothing either and has no outline; its round ends tell it
from a chip, and the × of a removable one is what is pressed.

**A symbol is asked for by meaning.** `kvitui.NewIcon(ui, "chevron-right")`,
never a literal `›`. The catalogue lists the names. The name of a Phosphor
glyph works too, for a symbol that has no meaning name yet. For an unknown name
`Icon` draws a marked placeholder and logs a warning, which fails the gallery's
screenshot test. Some components, such as `Button`, draw no symbol then and log
nothing, so look at the picture.
Outside a window, as in a desktop notification, a symbol is an image drawn by
`icons.Picture` (rule 34).

**A mark an app draws itself takes its colour from `UI.WordInk`.** For a logo
in one colour that the font has no symbol for, write a panel and fill it with
`kvitui.Color(ui.WordInk(panel, kvitui.InkTextPrimary))`, asked for each time
it is drawn. That is the ink's own colour, except in a selected row of a list
in the Mac look, whose words turn white while the list holds the keyboard; the
ink's own colour is black on blue there. A logo with colours of its own needs
nothing. A picture given to `Option.Picture` or `MenuItem.Picture` is not a
panel, so give a one-colour one as
`kvitui.InkPicture(logo, kvitui.InkTextPrimary)`: the library draws its shape in
the ink, and in the colour of the words beside it on a lit menu line, a selected
row or a segment of a `Segmented`. Without that it keeps the colour in its file,
which is black on black in the dark theme.

## What each colour means

The names say what a colour is *for*. Using one for something else is how two
unrelated things end up looking related. Each is a field of `tokens.Tokens`
(`ui.Theme.Tokens().Border`) and an `Ink` (`kvitui.InkBorder`).

**Surfaces.** `WindowBackground` the window, `PanelBackground` a region with
its own ground, `ListBackground` a card or a list, `PopupBackground` anything
floating, `ChipBackground` a small mark, `FooterBackground` the status bar.

**Text.** `TextPrimary` what the reader is reading, `TextSecondary`
supporting text, `TextMuted` context, `TextFaint` a count or a timestamp,
`TextDisabled` a control that cannot be used.

**Lines.** `Border` is decorative: a rule between two panels, a separator. It
is deliberately below 3:1 in every theme but high contrast, where both borders
are white. `BorderStrong` is the
control-boundary colour: the outline that says where a button, field,
checkbox or card-you-can-click is, held to 3:1 by the contrast floors in the
theme test. A control outlined in `Border` has invisible edges; a separator
drawn in `BorderStrong` looks clickable.

**Meaning.** `Accent` is progress, selection and the fill of a primary button.
`Link` is words that can be pressed. `Success` is finished and nothing else.
`Warning` is something to look at. `Danger` is stalled or destructive, and
appears only where something can be settled today. `FocusRing` is the keyboard,
and nothing else uses it.

**Versions of the same text.** `ChangedTextBackground` marks text that
differs from another version without saying in which direction;
`AddedTextBackground` and `RemovedTextBackground` are the two directions, for
a diff. They are not `Success` and `Danger` — a removed line is not an error.
All three are close in luminance so text stays equally legible on any of
them, which means they separate by hue alone and are never the only mark: a
diff draws the `+` or `-` in the gutter and tints the line behind it. `AddedText`
and `RemovedText` are the figures of a diff, such as `+5 −0`, and are always
drawn beside their sign, which is their second channel; they too are not
`Success` and `Danger`.

**Time and scope.** `AxisAttention` is the reader's own time and `AxisAgent` is agent time,
everywhere, and the two never share a scale or a total. Each has a more
legible `…Text` partner for small type. `ScopeDiscovered` is work that turned
up rather than being planned. `SignalHard`, `SignalSoft` and `SignalHygiene`
are the three severities.

**Charts.** Three ramps, per theme, all checked by `kvitui/palette/palette_test.go`
against that theme's surfaces. The categorical ramp is also checked against
every hue that already means something, in a system look without the accent,
the link and the focus ring, which follow the desktop there.
`kvitui.InkCategorical(i)` for series identity, and `ui.InkBesideAccent()` for
one drawn beside a series in the accent, which in a system look is whatever the
desktop is set to; the sequential ramp for magnitude, the diverging ramp for
distance from a reference. Never a meaning colour for a chart series: a bar in
`Danger` says "stalled" to anyone who has read the conventions, whatever the
key claims.

## Motion

Motion tells the reader where something came from, where it went or what
changed. When a change needs none of that, make it at once. The components
already move by themselves, so an app's own part is mostly to use two of them,
`Transition` for a list whose changes the reader has to follow and `Pages` for
one page that takes the place of another, and to give a table's model a
`RowKey`.

- **Move what changes place or size, and fade what changes colour.** A button's
  ground fades when the pointer comes, and a row that goes to another place
  travels there.
- **Show where a thing came from and where it went.** Open a menu or a popover
  with its anchor (`Popover.Open`, `UI.ShowMenu`, `UI.SetContextMenu`), since it
  grows out of that. When something opens from nothing on the screen, as a
  dialog does, it fades in its place.
- **Show the direction when a page changes.** Going further in brings the page
  from the right (`Pages.Deeper`), and going back brings it from the left
  (`Pages.Back`). Pages beside each other, as those of a row of tabs are, change
  at once (`Pages.Replace`).
- **Keep still what is the same before and after.** Leave the header, the
  sidebar and the toolbar outside the `Pages`.
- **Let the reader see what left a list before the gap closes.** `Transition`
  does, when the app removes the item inside `Change`.
- **Give a table's rows keys.** When the model has `RowKey(row int) string`
  (`TableRowKeyer`), its rows go to their new places after a sort or a filter,
  once the app calls `Refresh` or `Reset`. Without it they change at once. A
  `Tree` knows its nodes by their labels, and a `DualList` its items by their
  values, so those need nothing.
- **Let people drag what they put in order, and never only that.** Escape puts
  back what is being dragged, and the app is told once, when it is let go.
  - `Table`: set `OnRowsMoved` when the order of the rows is the reader's to
    choose, and move the rows in the model there (`MovedRows` does it to a
    list). The reader can then drag a row, press Alt with an arrow key or use the
    row's menu, while no column sorts the rows. When the row is one of several
    selected ones, all of them go and stand together. When the app gives the
    table a context menu of its own, put `RowMoveItems` in it.
  - `Table` into a `Tree`: set `DropTree` and `OnRowsDropped` when rows can go
    into the tree's nodes, as notes into a folder, and move them in the app's
    data there. Refuse a node with `CanDropRows`, such as the folder the rows are
    in. The row's menu has "Move to" for the same; in a menu of the app's own,
    put `RowDropItems`. The table and the tree must be in the same window.
  - `Tree`: set `OnNodeMoved`, and move the node in the model there
    (`TreeNodes.Moved` does it to nodes written out in full). Say in `CanMove`
    what can go into what, such as only into a folder; without it, any node can
    go into any other. How far the pointer goes to the side sets how deep the
    node goes. Alt with Up or Down moves it among those beside it, and Alt and
    Shift with Right or Left moves it in or out. `NodeMoveItems` are the lines
    for a context menu of the app's own.
  - `DualList` needs nothing: its items can be dragged from either list to their
    place, and its buttons do the same. Enter or Space moves an item to the
    other list, and Alt with Up or Down moves it within the chosen one.
  - The components tell a screen reader where a thing went, such as "Lamp, 3 of
    6", so do not announce it again.
- **Do not blur what is behind a dialog.** The window is shaded there. A blur
  takes more than one frame's time on a common graphics chip.
- **Keep it short, and never make the reader wait for it.** The pointer, the
  keyboard and a screen reader have the new state from the start.
- **When the target changes on the way, go on from where the thing is,** and not
  from the start again.
- **With reduced motion on, make the change at once.** The components do. In an
  app's own drawing, ask `ui.Theme.ReducedMotion()`.
- **Mark a row of a list under the pointer at once.** The pointer crosses many
  rows on its way, and a fade on each would leave a trail behind it.
- **Never let motion be the only sign of a change.** The result is still on the
  screen once it is over (`docs/ui-guidelines/rules.md`, FDB-6 and FDB-8).

Take the lengths from the library. They are in `kvitui/tokens/motion.go` for
Kvit's own look, Windows' and the Mac's, and differ between them.

## Words, symbols, commands and shortcuts

Interface text is not prose. The writing rules for documents and reports ask
for whole sentences and no compressed labels; those two do not apply to a
button, a menu item, a tab or a tooltip. Interface text has its own
conventions, shared by Apple and Microsoft: a command starts with its verb,
takes one to three words, drops articles, and is named the same everywhere
it appears. A sentence on a button is a defect, however clear the sentence
is.

The rules below are about the form of the words. Choosing the words
themselves is in `wording.md` beside this file: no names from the code, no
invented phrases, no text that narrates what the program does, the specific
word for a status, short figures, and errors that name the cause. It gives
examples of labels and explains each suggested revision. Read it before writing any words for a screen.

The rules below hold on every system unless they say Windows or macOS; Linux
takes the Windows form. Each names its rules in
`docs/ui-guidelines/rules.md`, which links to their sources. The
library follows the system the app runs on (`UI.Form`: `FormWindows`, also
Linux's, or `FormMac`); a test draws either form on any system with
`uitest.Options{Form: kvitui.FormMac}`. `Session.CheckLabels` checks a screen
against these rules in both forms by itself. `uitest.CheckApp` checks an app's
screens in the form each was in when `Collect` read it, so collect every screen
in both, with `UI.SetForm` in between.
Two more checks cover layout and responses.
`Session.CheckReach` shrinks the window to its smallest size and fails a
control, scroll view, dialog or menu cut off
where nothing scrolls it into view (LAY-3), and `Session.CheckResponds`
fails an action that changes nothing a reader can see or hear. Call
`CheckReach` on every screen, with its dialogs and menus open, and
`CheckResponds` on each step of a scripted task.

`CheckReach` knows that a `Region`, a `Sidebar` and unison's scroll panel
scroll. When a panel of the app's own scrolls one of its children itself,
with its own wheel handling and a `NewScrollBar`, give it the method
`ScrolledChild() *unison.Panel`, returning that child, or nil while it
scrolls none (`kvitui.Scroller`). The check then lets what is inside the
child lie out of sight, and still reports the panel itself when it is cut
off. Prefer a `Region` where one will do. The check takes the panel's word
for it, so test that the wheel and Tab bring the child's last control into
view.

A panel of the app's own that takes the focus when it is pressed calls
`ui.FocusPressed(panel)` there, not `panel.RequestFocus()`. A `Region` then
leaves it under the pointer when its edge cuts through the panel; otherwise it
scrolls while the button is held, and the release misses what was pressed.
Kvit's own controls do this already.

### Labels

**1. A command is a verb that names what happens.** Buttons and menu items
start with a specific verb: Import, Archive, Reconcile, not Manage,
Configure or Do it. A statement or a description is not a command. (WRD-1)

- "The data is right" → "Mark correct"

**2. One to three words, within 26 characters.** Use only the words the
command needs. When a command seems to need a sentence, the sentence belongs
in its Explanation, its dialog, or nowhere. A toolbar label is preferably
one word. (WRD-2)

- "Take the new default" → "Reset to default…"
- "Save to the workspace" → "Save"
- "Move the selected column earlier" → "Move up"

**3. No articles, no "my" or "your".** Not on labels, menu items, tabs or
tooltips. (WRD-3)

- "Close the preview" on a back arrow → "Back"
- "Clear the filter" → "Clear"
- "Dismiss this notice" → "Dismiss"

**4. The label says exactly what happens.** Read the handler before naming
it. A label that names a different action from the one that runs is the
worst kind of wrong. (WRD-1, WRD-10)

- "Add the rows shown" that selects every row → "Select all"
- "Delete…" that moves a folder to the trash → "Move to Trash…" on macOS,
  "Delete…" on Windows and Linux with the dialog or undo saying it went to
  the Recycle Bin

**5. Ellipsis when the command asks for more.** A command that opens a
dialog, a chooser or a confirmation before acting ends with "…". Set `Asks`
on the Command, Button, IconButton or MenuItem and kvit-ui adds it; never
type it, and never three full stops. One that acts at once has none. A
command whose whole job is to show a window (Settings) sets `OpensWindow`,
which adds "…" on macOS only. (WRD-4)

- "Export the ledger" opening a dialog → "Export" with `Asks`

**6. Write sentence case.** Write every label once, in sentence case:
"Select all", "Don't save". That is the Windows and Linux form for all text,
window and dialog titles included. kvit-ui turns menu items, a menu bar's
titles, buttons, tabs, segments and column headings into title case on macOS
(`TitleCase`); never write title case yourself, and never mix the two in one
menu. A name kept lower case on purpose goes in `kvitui.TitleCaseKept`. A
Button or MenuItem whose words are a name the reader gave, such as a label, a
recent search or a file, sets `Verbatim`, which leaves the name as written on
both systems, and takes the name through `PlainMenuText`. The title given to
`ShowMenu`, `ShowMenuAt` or `SetContextMenu`, and a Select's `Label`, are not
drawn in the menu; a screen reader is told them as written, so a name in one
needs neither. (WRD-6)

- "Quick Capture…" beside "Quick capture note…" in one menu → every item in
  sentence case
- A button for the reader's column "in review" reading "In Review" on macOS →
  `Verbatim`

**7. Confirming buttons name the action; never Confirm.** The button that
carries out a dialog says what it does, so always set the ConfirmText of a
dialog that asks (`NewDialog`); there is no default, and one without it is
warned about. A message that only informs is `NewMessage`: one button, Close on
Windows, OK on macOS. A `DialogProperties` has OK, or Save on macOS, unless
ConfirmText says otherwise, Cancel, and Apply on Windows and Linux; no other
dialog has Apply,
or OK beside Cancel. Yes and No appear only together, on Windows, where no
specific answer is possible. The abandoning button is Cancel; once the work is
done, `Done()` turns it into Close (Done on macOS). Every dialog has a safe
button that leaves without acting. (WRD-7, WRD-8)

- "OK" on Insert link → "Insert"
- "OK" on Confirm import → "Import"
- "Delete them" → "Delete"

**8. Busy words say what is happening.** Not "Working…", "Loading…" or
"Please wait": an -ing phrase naming the operation. Always set Button's
BusyText; a busy button without one keeps its words and is warned about.
(WRD-25)

- "Working…" → "Importing statement…"

**9. A search field says what it searches.** Set SearchField's Placeholder;
its default, "Filter…", says nothing. (CTL-15)

- "Filter…" → "Search transactions"

**10. Tooltips are short and add something.** A symbol-only button's Label
is its tooltip and its screen-reader name: the command, verb first.
Explanation adds a sentence only when the name cannot say it: why the
control is disabled, what it opens. Where it says what the control does it
is an imperative, never the third person. Never repeat a visible label,
never explain how to operate the control. A tooltip opens after its panel; on a
mark in front of the words it belongs to, such as a size chip before a name
or a drop-down, set `Leading` on what `AddTooltip` returns, so that it opens
before the mark and not over those words. (WRD-13, WRD-30, HLP-2)

- "Select every row the current filter shows" → "Select shown rows"
- "Opens every changed file as one diff." → "Open every changed file as one
  diff."

### Symbols or words

**11. A symbol for a familiar action, words for the rest.** Bold, italic,
search, delete, close, back, add: symbols, as IconButtons with a Label. An
action people would have to guess from a symbol: words. (CMD-22)

**12. Never letters or punctuation standing in for a symbol.** A text button
reading "B", "<>" or "+ Insert" is a symbol drawn in the wrong component.
Use an IconButton with the meaning name and a Label in words: `bold`,
`italic`, `underline`, `strikethrough`, `code` and `heading` are in the
catalogue. If the symbol you need is not, say so; do not type it. (CMD-22)

- "B", "I", "U", "S" → IconButtons named "Bold", "Italic", "Underline",
  "Strikethrough"
- "<>" → an IconButton named "Code"; "H" → one named "Heading"
- "+ Insert" → "Insert…" with the `plus` symbol before the words

**13. One symbol, one meaning, across the whole app.** Before using a
symbol, check what else in the app uses it. The close symbol closes; it does
not archive, withdraw, remove or cancel. (CON-2)

- X for archive → `archive`, "Archive"
- X for withdraw → `undo`, "Withdraw"
- X labelled "Close" that opens a browser → `external`, "Open in
  browser"

### Commands

**14. One command, one name, everywhere.** A command has the same words in
the menu bar, on its button, in its tooltip, in the tray menu and in any
dialog it opens. Make each command once as a `kvitui.Command` (name, symbol,
shortcut, Enabled, Run) and build every place it appears from it:
`MenuItem{Command: c}`, `NewCommandButton`, `NewCommandIconButton`, a
`Toolbar`, a `MenuBar`. It is then disabled everywhere at once; call
`ui.Refresh()` when something other than a command changes what can run.
(CON-1, CMD-9)

- "Quick Capture…", "Quick capture note…" and "Quick capture" for one
  command → "Quick capture…" in every place

**15. Every command is on a visible command surface.** On macOS that is the
menu bar. On Windows and Linux it is the menu bar for an app with many
commands, or a `Toolbar` and its More menu for one with few. Buttons and
context menus are extra routes to commands that also live there; a command
reached only from a context menu or a hover button cannot be found.
`Window.OffSurface` lists the commands the window has a key for or shows on a
button that are on no menu bar, toolbar or sidebar. It cannot see a command
that is in a context menu alone. (CMD-1)

**16. Standard commands in the standard menus.** Give a standard command its
`Std` (StdSave, StdUndo, StdFind…) and `MenuBar.Add` puts it in its menu at
its place for the form: Undo, Redo, Cut, Copy, Paste, Select all and Find in
Edit; New, Open, Save, Close and Print in File; the app's own lines go in a
standard menu with `AddTo` or in a menu of their own with `AddMenu`. Lines
that change while the app runs, such as recent folders or a submenu of
templates, are made by a function each time the menu opens: `AddToFunc` and
`AddMenuFunc`. Give each window its own bar, whose functions make that
window's lines; on a Mac the one system menu bar shows the lines of the
window in front. A control of the app's own that does Undo, Redo, Cut,
Copy, Paste, Delete or Select all itself, such as an editor, installs a
handler for the command's ID (`kvitui.UndoItemID`, `kvitui.RedoItemID`,
`unison.CutItemID`, `unison.CopyItemID` and the others) with
`InstallCmdHandlers`, and gets the key and the menu line while it has the
keyboard. A text field undoes and redoes what was typed by itself, with or
without these commands in the window; `SetText` from the app clears that. On
Windows and Linux, Settings is the last item of the sidebar
(`Sidebar.AddFooter(NewSidebarCommand(ui, settings))`) or of Tools, and About
is the last page of the settings (`NewSettingsView`); on macOS both are in
the app menu. Exit on Windows, Quit on macOS. (CMD-2 to CMD-8)

**17. Menus: most used first, grouped, short, destructive last.** Separate
groups with separators; at most one level of submenu, in a context menu
too; a destructive item goes last, after a separator. A context menu holds only what applies to what was clicked. (CMD-10, CMD-12, CMD-13,
CMD-23)

A menu that lists things by name, such as every project, grows past seven
lines to a group and 25 to a level. Make its lines with `SplitMenu(names,
first, line)`: up to seven names stay one list, and of more, up to seven of
`first` stand at the top and the others follow after a separator. Up to seven
others are lines of the menu itself; more go into submenus called by their
first and last name ("krok – kvit-notes"). Put the current choice first in
`first`, so its mark is not hidden in a submenu. It is for a menu that a press
on a control opens: a `MenuButton`, or `ShowMenu` from a button or from a
command at the end of a `Select`. In a context menu, and for more than 133
names, use a line or button that opens a dialog with a `TypeAhead` instead.

**18. A toggle says what it does.** On Windows and Linux a menu item keeps
its name and shows a tick ("Sidebar" ✓); on macOS it swaps its words ("Show
sidebar" / "Hide sidebar"). Give the Command (or MenuItem) its `Checked`
and both words, `TurnOn` and `TurnOff`; kvit-ui shows each form's. One of a
set of options is `Radio`. A feature that is on or off and comes in styles,
such as bullets, is `NewToggleSplitButton`: its main part turns it on and
off and its menu picks the style. (WRD-12, CMD-15, CMD-17)

### Shortcuts

**19. Standard commands get the standard shortcut.** A Command with `Std`
has its platform's keys without choosing them: StdSave is Ctrl+S on
Windows and Linux and Cmd-S on macOS; Redo is both Ctrl+Y and Ctrl+Shift+Z
there, and Shift-Cmd-Z on macOS.
A window answers the keys of the commands on its menu bar
(`Window.SetMenuBar`), on a toolbar it shows, and given to
`Window.AddCommands`, wherever the focus is, leaving typing keys to a
focused field. Ctrl+F and Ctrl+E (Cmd-F alone on macOS) go to the window's
search field by themselves; a window that also has a find bar gives it a
Command with `Std: StdFind` and `FindBar: true`, which takes Ctrl+F (Cmd-F) and
on Windows and Linux leaves Ctrl+E to the search field. A control that uses a
Find key itself, as an editor uses Ctrl+E for inline code, says so with
`KeepsFindKey(editor, Keys(unison.KeyE, ModPrimary))` and gets the key while
the keyboard is in it. A shortcut whose command cannot act does nothing,
silently. (KEY-2, KEY-13)

- Save with no Ctrl+S → Save on Ctrl+S
- a window with search but no Ctrl+F → Ctrl+F focuses its SearchField

**20. Menus show their shortcuts.** A menu line made from a Command shows
its key, and a symbol button's tooltip adds it in parentheses on Windows and
Linux ("Bold (Ctrl+B)"); that is how people learn it. Context menus on macOS
show none, by themselves. (KEY-14, CMD-11)

- 23 menu items, none showing a shortcut → every item with a key shows it

Never type a key into words: "Ctrl+Z" reads wrong on the macOS form, where
it is "⌘Z". A command's key goes in its `Shortcut`. An Explanation that
names another command's key writes it with `ui.ShortcutText`, taking a
standard command's key from `kvitui.StdKeys(kvitui.StdUndo, ui.Form())[0]`:
`StdKeys` gives all of a command's keys, and none where the form has no key for
it.
`uitest.CheckRules` flags a key typed into a command's words, an
explanation, or any other words a component shows, such as a field's label
or a dialog's detail; a field's `Shortcut`, shown on the Windows form only,
is the one place to type one. (WRD-24)

- Explanation "Remove this card (Ctrl+Z undoes it)" → "Remove this card ("
  + ui.ShortcutText(undo) + " undoes it)", where `undo` is
  `kvitui.StdKeys(kvitui.StdUndo, ui.Form())[0]`

**21. Few new shortcuts, and never the system's.** Give a new shortcut only
to a frequent command, on a letter that recalls its name, written once for
both systems: `kvitui.Keys(unison.KeyK, kvitui.ModPrimary|kvitui.ModShift)`,
never `mod.Control` or `mod.Command` by hand. The window refuses, with a
warning, Alt+letter on Windows (access keys own it), Ctrl+Alt, Ctrl+Q, a
key the system owns, and a key another command or a standard one already
has. (KEY-3, KEY-4, KEY-5)

**22. Access keys on Windows and Linux.** Every control with words has one:
kvit-ui gives each the first letter of its words that is still free in the
window, or in the dialog that is open, underlines it while Alt is held (always,
where Windows' "Underline access keys" setting is on), and Alt with the letter
operates the control. When all letters of its words are taken, it shares one,
and Alt with that letter moves the keyboard from one of the controls to the
next. To choose the letter, put "&" before it ("&Import") in a Button, Check,
Switch, radio option, FormRow label or MenuItem; macOS draws the words without
it. OK, Cancel, Close, links, tabs, symbol buttons and what is on a toolbar
take none, and neither does a `Verbatim` button or line unless you choose its
letter. Text that comes from the reader's data goes through `PlainMenuText`.
Never write an access key in a tooltip or Explanation ("Alt+F"): the underline
shows it, and the macOS form has none. (KEY-15)

### Controls

**29. A filter that states its value is a compact `Select`.** Where the
control chooses one of a few values and shows the one in force — a ledger
period reading "All history" — use `Select` with `Compact` and a `Symbol`
naming what the choice is about (`calendar`). A `Button` or `MenuButton`
there reads its value as a command and fails WRD-1; the full-width `Select`
field is for a choice on a form or in settings, not for a filter bar.
(WRD-1)

A value repeated down a list, one per row, is `Select` with `Plain`: the
words and a small arrow, with a ground only under the pointer, taking the
width of its cell. `Compact` is for a filter that states its value, and down
a list it reads as a column of buttons. A column's name above the list stands
`PlainSelectInset` in from the cell's edge, over the words.

An option's `Picture` is drawn in the open list, on the chosen line too,
beside its mark. Where the reader knows the choices by their pictures, such
as the programs that can run a task, set `ShowPicture` on the `Select` to
draw the chosen option's picture before its words in the closed control too,
in all three forms. In the compact form it stands in place of `Symbol`. When
the chosen option has no picture, the compact form draws its `Symbol`, if it
has one, and the other two show the words alone.

A `Segmented` draws an option's `Picture` before its segment's words as soon as
it has one, with no field to set, and options without one can stand in the same
strip. Give a logo in one colour as an `InkPicture`: it has the colour of its
segment's words, on the chosen segment too. One with its own colours keeps
them, and stands on a small box of its own on the accent. A `Symbol` is not
drawn there.

`SetEnabled(false)` on a `Segmented` disables and dims every segment. Set
`UnavailableReason` to a sentence saying why: it is the tooltip of every segment
while the strip is disabled, and a screen reader is told it. It does not disable
the strip by itself, as a `ChipButton`'s does, and can stay set. (CTL-8)

Where a second thing about each option helps to choose, give the option a
`Mark`: one short word or letter, such as L, M or S for the size of an agent,
drawn as a neutral `Chip` at the end of its line in the list. Do not draw the
letter as a `Picture`, which takes the place of the option's own. Always set
`MarkWords` too ("Large agent"): a screen reader hears it after the label, and
the system's menu on a Mac, which draws no marks, writes it in parentheses
there. The closed select never shows the mark, so the label has to name the
option by itself.

Give every option of a `Select`, `RadioGroup` or `Segmented` a `Value` of its
own. The control knows the chosen option by its value alone, so where the
options come from different projects, machines or accounts, the value says
which of those as well as the item's name or path. `Session.CheckLabels` fails
a control that repeats a value. (CTL-4)

- Two projects at one path on two machines, each with the path as its value →
  the machine and the path as the value

**30. An action run with a chosen value is a `ChoiceButton`.** Where one
action is repeated with a setting changed less often than the action is
run, such as Measure taking all the items, or 5, or 10, use
`NewChoiceButton`: the button and the value it runs with are one control,
[Measure | All ▾], and choosing a value runs nothing. Where each value is an action of its
own, run as it is chosen (Export as CSV, Export as PDF), use `SplitButton`.
(CMD-17)

**33. Use `NewDisclosure` for a panel that expands down.** Pass the child
rows or other content in order. The heading opens and closes the panel,
and its chevron follows the name. Use `SetLead` for an icon or picture
before the name and `Count` for a number at the right edge. The panel
indents the content. Put each child’s number in a `ListRow` as its
`Trailing` label. The numbers line up with the heading’s count, as in
the catalogue’s mailboxes example. To append content later, call
`section.AddChild(panel)` on the `Disclosure`. Use `section.SetContent(rows...)`
to replace all the rows or `section.SetContent()` to clear them. The section
keeps its open or closed state. Update `Count` separately if it changes.
Leave `Group` empty unless the reader chose to have only one section
open at a time.

Use a collapsible `SectionHeading` for a group heading when the app shows
and hides the rows or needs a separate action for the group. In navigation,
use `SidebarItem.Add` so the name opens the place and the chevron shows its
children. If the app writes its own count, set `SidebarItem.NoBadge` and
keep `Count` and `Counted` for screen readers. (CTL-16)

When the row has its own columns or the name is a link, use
`name := kvitui.NewDisclosureName(ui, labelOrLink)` in the name column.
The chevron follows the last visible letter or the ellipsis. Pressing a
link follows it. Pressing the chevron activates the row. If a link ends in
an ellipsis, its tooltip shows the full name on hover or keyboard focus.
Use `Explanation` for extra detail. It appears below the full name.

- On a `ListRow`, set `Label`, `Interactive`, `Expandable` and `NoOpensMark`.
  The last field removes the separate arrow at the far right. In
  `OnActivate`, update `row.Expanded` for screen readers, call
  `name.Mark.SetExpanded(row.Expanded)` and show or hide the child rows.
  The catalogue's project example uses `Transition.Change` to move the
  rows below. The chevron turns on its own and follows reduced motion.
- If there is nothing to open, use `name.Mark.SetHidden(true)` to give
  the name the full width and leave `Expandable` false.
- If the app places the parts itself, use `kvitui.NewDisclosureMark(ui)`.
  Subtract `ui.DisclosureMarkRoom()` from the column width before laying
  out the name. Pass the column and the end of the text as drawn to
  `box := ui.DisclosureMarkBox(column, nameEnd)`. Use `mark.SetFrameRect(box)`
  to place the component. If the app paints the whole row, use
  `ui.DrawDisclosureMark(gc, box, open)` with 0 for closed and 1 for open.
  Pass a fraction between them only during the app's own animation.

**32. Around a card, a `Region` puts its bar over the card's padding.** A
`Region` normally keeps a strip beside its content for the bar and takes
whatever height its layout gives it. When it holds one card that should be as
tall as it needs and scroll only in a short window, such as a question over a
reply box, set `Padding` to `kvitui.Px(0)` and these three fields:

- `BarOverContent` lays the bar over the card's right edge and keeps no strip,
  so the card has the same width whether or not it scrolls. Give the card
  `SizeViewMargin` of padding, which leaves room for the bar in every look.
- `FitContent` makes the card's height the largest the region reports.
- `LeastHeight` is the smallest height it reports, or the card's own when that
  is less.

A layout of the app's own gets both heights from the region's `Sizes`.
unison's flex layout reads neither: there, use any `VAlign` but Fill, and set
the data's `MinSize`. Call `ScrollTo(0)` when the card comes to show something
else. (CTL-21)

`Region`, `Stack`, `Column`, `Row`, `Line`, `Card`, `ListRow`, `Disclosure`,
`Popover`, `Pane` and `Dialog` give what they hold the height it has at the
width it gets. unison's own `FlexLayout` does not always: it can cut off wrapped
words under something as wide as the panel, and give an editor a wrong height.
In a panel of the app's own, use one of the first five instead.

### Dialogs and messages

**23. Let Dialog place its buttons.** Give Dialog its ConfirmText, and
OtherText for a second answer such as "Don't save", and let it lay them out;
never build a row of dialog buttons yourself. Dialog puts the main action
first and the safe button last on Windows and Linux, and the default last
on macOS; Return presses the default (the action, unless destructive) on
macOS, and on Windows only where `DefaultConfirm` says the action is the
likely, safe answer. Set `OnDiscard` where closing would throw away typed
work. (WIN-1, KEY-6, WIN-8)

**24. Ask only when it matters.** No dialog before an action that can be
undone: do it, and show ConfirmInPlace or a toast with Undo. Ask before a
rare action that loses data for good, and then say what will be lost.
(MSG-3)

**25. A message says what happened and what to do.** The title is the
problem or the question, specific, never "Error". The detail adds the cause
and the fix. An input error sits under its field and says how to put it
right. No "Oops", no blame, and no "we": write "Couldn't save the file",
which reads right on both systems. (MSG-4, MSG-5, MSG-6, WRD-14, WRD-28)

**34. A notification's picture says what it is about.** When an app has
several accounts, projects or people, give a desktop notification
(`platform.Notification`) the picture the app's window shows for that one, in
`Icon`. Name it in the title or the message too, since a picture is not read
aloud and some systems leave it out. Never give the app's own icon, which the
system shows already. On Windows, kvit-ui shows a failure and a problem
without the picture, so that the error or warning symbol stays. Look at
`Tray.LastNotification` in a test. (MSG-11)

`icons.Picture` draws a symbol as an image without a window, on a filled disc
that can be read on a light and on a dark notification. Draw each size rather
than scaling one: Windows shows 40 pixels at a scale of 100 %, 60 at 150 % and
80 at 200 %, and makes an urgent one from 96.

```go
t := ui.Theme.Tokens()
var icon []image.Image
for _, size := range []int{40, 60, 80, 96} {
	if p, ok := icons.Picture("storefront", size, kvitui.Color(t.OnAccent), kvitui.Color(t.Accent)); ok {
		icon = append(icon, p)
	}
}
ui.Notify(tray, platform.Notification{Title: "Corner Shop", ID: "shop",
	Message: "Which supplier should the order go to?", Icon: icon})
```

**26. Explanations stay short.** A setting gets a label and at most one
short line. A longer explanation goes behind a Hint. A paragraph that is
always on screen is read once and then ignored. Under a step, a job, a
setting or a row, say what it does as an imperative, with no aside about
cost, timing, which program does the work or how the system works inside,
and leave the line out when it repeats the screen. (WRD-22, WRD-30)

- a permanent 50-word paragraph under one setting → one line, the rest in a
  Hint
- "Shows a code to type on the phone." → "Show a code to type on the phone."

**31. Choose the voice by who acts.** In a message, status line, tooltip or
explanation, make the doer the subject when the reader needs to know who
acts: the reader ("Save the file first", not "The file must be saved
first") or a named program. Use the passive when the doer is obvious,
unknown or does not matter ("The file was moved or deleted"), and when the
active would blame the reader (25). Never give a thing a person's verb
(knows, wants, hears) or a figurative one (carries, drives) to avoid a
passive: say what the thing does, name who acts, or use the passive.
(WRD-28)

- "Atlas leaves the sidebar" → "Atlas is removed from the sidebar"

**27. Settings look the same in every app.** On every system, Settings
replaces the sidebar and the body of the app's window with a `SettingsView`: a
list of pages at the left, in groups, under Search settings and over the way
back, and the page chosen at the right:

```go
view := kvitui.NewSettingsView(ui, &kvitui.About{Version: version}, // About is the last page
	kvitui.SettingsPane{Name: "Appearance", Symbol: "eye", Group: "App",
		Description: "How Ledger looks on this computer.",
		Content: kvitui.SettingsColumn(ui,
			kvitui.NewSettingsSection(ui, "Look", "", themeRow, sizeRow),
			kvitui.NewSettingsSection(ui, "Startup", "", lastAccountRow))},
	// …
)
view.Back = "Back to accounts"
settings := view.Command(w)
```

- Don't build another arrangement: no tabs, no dialog, no window of its own, no
  single long page, no page of settings inside one of the app's own screens.
  `SettingsWindow`, `SettingsPanes` and `NewSettingsPage` are deprecated.
- An app with several windows, or one a Mac can leave running with no window
  open, writes its own `&kvitui.Command{Std: kvitui.StdSettings, Run: …}`, which
  picks or opens the window and calls `OpenIn`.
- A page covers one subject a person would look for, named by a noun
  ("Storage", "Notifications"), with a symbol and a one-line `Description`.
  Groups have a few words too ("App", "Privacy and security"). Leave `Group`
  out of an app with five pages or fewer. Put the pages people open most first.
- Everything on a page is in a `NewSettingsSection`: a title, the rows on one
  card, and a line under it where one goes for all of them. Related settings
  share a section; a page with one section leaves its title out.
- What needs more room than a row opens a page of its own, from a
  `NewSettingPageLink` row, with the way back over the page's name. The function
  you give the row makes the page, for the search too, so it changes nothing and
  starts nothing. `NewSettingLink` is for a row that opens something else. A
  thing the person adds several of, such as an account, is a page in the list with its
  picture (`Lead`), or a link on a page; call `SetPanes` when they change.
- The search reads the words of the rows by itself, puts the number of rows found
  beside each page's name, marks those rows and the words typed in them, and
  scrolls to the first. A `SettingRow` found by a choice in its closed `Select`
  names the choice under its label, and a `NewSettingPageLink` row names the
  settings found on its page. It counts and marks only rows in a
  `NewSettingsSection`. Give a page `Find` for what it reads only when it is
  shown (`OnShow`), and for other names people use.
- A table, or a list beside a form, sets `Wide`.
- A link elsewhere in the app that leads to a setting calls `view.Show(name)`
  and then `view.OpenIn(w)`. A command that goes to another place in the app
  calls `view.Close()`, since `SetBody` changes only what is behind the
  settings.

Each change takes effect as it is made: no OK, Cancel or
Apply. On Windows a setting that applies at once is a switch, not a
checkbox; on macOS only one of large scope is, so set the Switch's
`SmallScope` on one that governs a single thing and it is drawn as a
checkbox there. A switch the app keeps on or off says why in a few words
of `OnText` or `OffText`, in place of the On or Off the Windows form says,
with the whole reason in its tooltip. Each setting is a `SettingRow`: its
label, a one-line description where needed, and the control. `NewInterfaceSizeStepper` is the control for the
interface size, and `NewLookSetting` the row that lets a person choose between
Kvit's look and the system's; it returns false on Linux, where the row is left
out. Until the person chooses, the app draws in the look it set with
`ui.SetLook(kvitui.SystemLook())`, or in Kvit's without that call. A test opens
a window in a look with `uitest.Options{Look: kvitui.LookMac}`. Both save the choice. A form's field is a `FormRow`, its label
above the field on Windows and beside it on macOS, with `Required` for an
asterisk. (WIN-16, WIN-23, CTL-2, WRD-22, LAY-6)

**28. Links go somewhere; buttons act.** A link opens a page, a window or a
help topic and commits nothing; anything that changes data is a button.
Labels end without a colon. Help for one place is a `HelpLink` worded as
the question its topic answers ("How does a budget roll over?"), never a
Help button or "Learn more"; a dialog takes it as `Help`, and kvit-ui
places it for the form. (CTL-26, WRD-19, HLP-6)

### Choices a dialog asks for

**Build every field before asking the app for choices.** A dialog often asks
the app's model for what to offer, such as a list, and gives it a function to
call with the answer. That function can run before the asking call returns: a
model in the same process, as in tests and screenshot runs, answers at once. A
field built further down is then still nil, and reading it panics. unison
recovers the panic and goes on, so the dialog never opens and nothing says why.
Over a connection the answer comes later, when every field is there, so using
the app does not show the fault.

Ask as the last step, after everything the function reads or changes is built:

```go
bed := kvitui.NewSelect(ui, "Bed")
summary := kvitui.NewLabel(ui, "")
d := kvitui.NewDialog(ui, "New plant", bed, summary)
d.ConfirmText = "Add plant"
// Last: the model may answer before Beds returns, and the answer writes to
// bed and summary.
model.Beds(func(names []string) {
	for _, n := range names {
		bed.Options = append(bed.Options, kvitui.Option{Value: n, Label: n})
	}
	summary.SetText(ui.CountPhrase(len(names), "bed", "") + " to choose from")
})
```

Where the asking cannot come last, have the function return when a field it
needs is nil, with a comment giving this reason, and fill the dialog from the
kept answer once it is built. The same goes for a pane, a popover or a page that
asks while it is built.

Test each such dialog over the model that answers at once.
`Session.CheckOpens("the New plant dialog", open)` in `uitest` fails when
nothing opens and when anything panics on the way. The first argument is only
what the failure calls it: any dialog, popover, menu or window that opens
passes, so check the title or the contents too where the wrong one could open.
Start the headless screen without a `unison.RecoveryCallback`, which would get
the panics instead.

## The workflow for a new screen

Four steps, in order. The first two are cheap and the last two are not, which
is the point: the drawing is where a screen gets rejected.

**1. Draw it as HTML.** A static page against `ux/tokens.css` and
`ux/frame.css` in this repository. `tokens.css` is written by
`tools/tokens-to-css` from the same design values the applications draw
with, so the drawing is in the colours the application will actually use.
`ux/PATTERN.md` is the contract for what a drawing may and may not do;
`ux/visual-language.md` is what the values mean. Nothing in a mockup loads
anything over the network.

**2. Show the rendered image to the user.** `ux/render.sh`
writes a PNG at 1440×960. The `kvit-preview` skill wraps this. A screen is
approved by looking at it rather than by reading a description of it.

**3. Build it in Go from the components.** Assemble it; do not redraw it. If
a screen needs something the vocabulary does not have, that is a component
to add to `kvit-ui` rather than a shape to draw in the application — say
so rather than building it there.

Showing HTML, such as an email, is the exception: kvit-ui has no viewer for it.
Use onerender in the application, as "Showing HTML" in kvit-ui's `README.md`
describes.

A screen that does something again after seconds or minutes, such as saying how
old a figure is, asks for it with `kvitui.Later(d, time.Minute, func(d *Dialog) { … })`
rather than `unison.InvokeTaskAfter`. unison keeps the function until it runs,
and with it the closed dialog, its window and everything they hold. `Later`
holds `d` weakly, so the function must reach it only through its argument.

**4. Finish with a screenshot run in four themes.** `./build.sh --shots` in
the application, or `./build.sh --shots` here for the components. Look at the
high-contrast pass in particular: it is where a distinction resting on a subtle
tint becomes obvious. Success, danger and warning have different hues there
too, so check that each also has a shape or a word.

## Improving an app's screens

`ux-process.md` explains how to replay a task, check each screen and
compare the result with the previous version. Use it when reviewing
an app or improving its screens. Keep app-specific evidence with the app, or
outside its repository when that is public.

## Where things live

- `agent/skills/kvit-ui/catalog.md`: every component, written by the gallery
  (the command is at the top of this page).
- `agent/skills/kvit-ui/ux-process.md`: how a round of interface work on an
  app is done, with checks for common problems.
- `agent/skills/kvit-ui/wording.md`: how to choose the words on a screen,
  with examples and suggested revisions.
- `kvitui/`: the components and `UI`. Most components have a file of their own,
  and related ones share one, as most charts do in `data.go`.
- `kvitui/tokens/`: `Theme`, `Interface` and `Typography`; `kvitui/palette/`:
  the colour arithmetic the chart ramps are checked with.
- `ux/`: `tokens.css` (generated), `frame.css`, `render.sh`, `PATTERN.md`,
  `visual-language.md`.
- `cmd/kvit-ui-gallery/`: the gallery, which is also the documentation and
  the screenshot run.
- The tests beside each file, and `kvitui/rules_test.go`: what holds all of the above
  to the rules on this page.
- `docs/ui-guidelines/`: the interface rules behind "Words, symbols, commands
  and shortcuts", merged from Apple's and Microsoft's guidelines, with a
  reviewer's checklist.

An application keeps its own mockups, its own data packs and its own
components built on top; only the stylesheets, the render script and the two
prose documents are shared. `render.sh` draws the pages in its own folder, so
copy it and the two stylesheets to where the app's mockups are.
