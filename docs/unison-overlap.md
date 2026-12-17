# Which kvit-ui components could use unison's own widgets

kvit-ui is the component library the Kvit desktop apps draw with, built on the
unison toolkit. unison ships its own widgets: buttons, tables, lists, menus,
dialogs, a docking layout and more. kvit-ui creates almost none of them;
it draws its 94 components itself on plain unison panels. This document checks,
one pair at a time, whether a kvit-ui component could be replaced by the
nearest unison widget, and what each side has that the other lacks.

It was written on 2026-12-09 against kvit-ui at commit `c957596` and unison
v0.108.1. File references without a prefix are kvit-ui files in
`kvitui/`, the library's folder; `unison/…` means the file in unison's module
(`$(go env GOMODCACHE)/github.com/richardwilkes/unison@v0.108.1/`).

## Result

kvit-ui already builds on five of unison's widgets: the text field, the scroll
bar and scroll panel, the window, and the system menus on macOS. Six more
could be swapped in with work. For two of those six, the number field and the
divider, so little of unison's widget would survive that copying the one
missing feature into kvit-ui is less code. Every other pair is blocked by how
unison draws text, by keyboard behaviour kvit-ui's rules require, or by
unison having no such widget.

| kvit-ui component | Nearest unison widget | Verdict |
|---|---|---|
| `Field`, `TextArea`, `SearchField` | `Field` | Already unison's, with a Kvit frame and behaviour around it |
| `ScrollBar`, `Region` | `ScrollBar`, `ScrollPanel` | Already unison's, with sizes, colours and keys added |
| `Window` | `Window` | Already unison's, wrapped |
| `Menu`, `MenuBar` on macOS | `Menu`, menu bar | Already unison's (the system's own menus) |
| Undo inside a focused field | `UndoManager` | Already unison's |
| `UndoStack` | `UndoManager` | Could replace with work |
| `Tree` | `Table` with child rows | Could replace with work |
| `DualList` (its two lists) | `List` | Could replace with work |
| `NumberField`, `MoneyField` | `NumericField` | Could replace with work; copying the one missing feature is less code |
| `Slider` | `Slider` | Could replace with work; unison's would supply about 50 of kvit-ui's 217 lines |
| `Divider` | `Separator` | Could replace with work; copying the one missing feature is less code |
| `Button`, `IconButton`, `ChipButton`, `MenuButton`, split button, `ChoiceButton` | `Button` | Cannot replace |
| `Check` | `CheckBox` | Cannot replace |
| `RadioGroup` | `RadioButton` + `Group` | Cannot replace |
| `Select` | `PopupMenu` | Cannot replace |
| `TypeAhead` | `ComboField` | Cannot replace (a different control) |
| `Progress` | `ProgressBar` | Cannot replace |
| `Link` | `NewLink` | Cannot replace |
| `Label` | `Label` | Cannot replace |
| `Badge`, `Chip`, `Tag` | `Tag` | Cannot replace |
| `Table` | `Table` | Cannot replace |
| `ListRow`, `SlimRow` | `List` | Cannot replace |
| `Menu`, `MenuBar` on Windows and Linux | `Menu`, menu bar | Cannot replace |
| `Tooltip`, hover card | `Tooltip` | Cannot replace |
| `Dialog` | `Dialog` | Cannot replace |
| `SplitView`, `Tab`, `Pane` | `Dock` | Cannot replace |
| `Command`, shortcuts | `Action`, `KeyBinding` | Cannot replace (built on unison's key types) |
| `Switch`, charts, `Timeline`, `Popover`, `Hint`, `Tip`, `ConfirmInPlace`, `Card`, `Disclosure`, `Toast`, `Notice`, sidebar, breadcrumb, toolbar, status bar, segmented control, stepper and the rest | none | No unison counterpart |
| none | `Markdown`, `Well`, `ColorEditor`, `GradientEditor`, `FontPanel` | unison only; see the last section |

## The reasons that apply to every widget

Four properties of unison decide most of the verdicts, so they are stated once
here.

**unison draws text one character at a time.** `unison.Text` keeps one width
per character and draws one glyph per character (`unison/text.go:21-55`), so it
has no kerning, does not join emoji sequences, and does not order
right-to-left text. kvit-ui draws every word with its own `text` package, and
its rules forbid unison's text. Every unison widget that shows words holds a
`*unison.Text`. Button, CheckBox, RadioButton, Label and Tag can show a
`Drawable` in its place, which could draw kvit's text. When they do, the
button's name for a screen reader falls back to its tooltip
(`unison/button.go:295-300`), and Label and Tag stop giving their text to
screen readers. Of a Label, nothing useful is then left.

**Sizes are copied into each widget when it is built.** kvit-ui has one
interface-size setting, 10 to 24 px, that every size follows while the app
runs. unison's widgets copy their theme's numbers (margins, corner radii, mark
sizes) when they are created: `NewButton` starts with
`ButtonTheme: DefaultButtonTheme` (`unison/button.go:79-80`). Fonts and colours
are different: unison's standard fonts are shared `IndirectFont` pointers
(`unison/font.go:44-50`) and its colours are shared too, so a widget follows a
change to them without being rebuilt. kvit-ui's `Field` gets round the copied
numbers by writing the font, colours and padding into unison's field each time
the field is sized or drawn (`field.go:371-396`, `578-586`), and the same
method would work for any widget's exported theme fields. Menus are also an
exception, because unison builds a new menu panel each time one opens and
reads `DefaultMenuItemTheme` while drawing, and kvit-ui rewrites that theme on
every change (`menu.go:1418-1435`).

**unison has no access keys.** On the Windows form, every control with words
has an underlined letter that Alt plus that letter presses (`accesskey.go`).
Nothing in unison supports this.

**unison's controls answer fewer keys and show focus differently.** kvit-ui's
shared control code (`control.go`) draws the focus ring only when the keyboard
moved the focus, ignores key repeat and mouse buttons other than the left, and
presses on Return or Enter where the Windows form expects it. unison's buttons
and boxes answer Space only (`unison/button.go:247-253`), draw a focus edge on
any focus, and `Button.Click` sleeps for its 100 ms press animation on the
user-interface thread (`unison/button.go:205-215`).

## Controls

**Buttons.** Besides the points above, kvit-ui's buttons have four looks and a
danger colour, a hover state (unison's draws none), words taken from a command
with "…" when the button asks for more, title case on the macOS form, the
Windows and Mac system looks, and a joined part on the right for split and
choice buttons (`button.go:17-68`, `321-365`, `411-534`). unison's has buttons
that stay pressed inside a `Group`, which kvit-ui does not offer. After
replacing unison's drawing, keys and name, what remains is the pressed flag
and the click callback, which `control.go` already has.

**Check, RadioGroup, Switch.** kvit-ui's radio group is one Tab stop; arrows
move and choose, stop at the ends on Windows and wrap on macOS, and skip
disabled options (`radiogroup.go:107-173`). unison makes each radio button its
own Tab stop answering Space only, and `Group` only records which one is
selected (`unison/group.go:26-99`). unison has no switch. unison's check box
offers screen readers a Toggle action as well as Press
(`unison/check_box.go:69`); kvit-ui's `Check` refuses Toggle
(`check.go:157-168`), which is about two lines to add.

**Select and TypeAhead.** unison's `PopupMenu` tells screen readers whether its
list is open and offers Expand and Collapse (`unison/popup_menu.go:508-525`),
and its options can be disabled; kvit-ui's `Select` does neither
(`select.go:443-461`, `segmented.go:15-34`). kvit-ui's changes value with Up
and Down while closed, opens with Alt+Down, jumps by typing an option's first
letters, and opens Kvit's own menu on Windows and Linux. unison's `ComboField`
is a different control from `TypeAhead`: it shows the whole option list as a
menu, with no filtering and no "Create …" row (`typeahead.go:131-154`,
`397-412`).

**NumberField and MoneyField.** unison's `NumericField` is described to screen
readers as a spin button with its value, range and step, and offers Increment
and Decrement (`unison/numeric_field.go:127-153`); kvit-ui's number field is
described as plain text. kvit-ui accepts the locale's decimal separator, keeps
text that is out of range and explains it under the field, and stores money in
whole cents (`numberfield.go:62-186`), where unison refuses the key with a
beep and clamps the value silently. Building on `NumericField` would mean
overriding its typing and focus-loss handling, leaving only the spin-button
description; setting those fields in kvit-ui's own screen-reader callback is
less code.

**Slider.** unison's slider draws no text, so the text problem does not apply.
It has a vertical form and a snap callback; kvit-ui's has a settable step,
the value with its unit beside it and read to screen readers, and the focus
ring only for keyboard focus (`slider.go:32-33`, `166-193`). Replacing it
would keep unison's clamping and drag arithmetic, about 50 of kvit-ui's 217
lines, and replace the drawing and keys.

**Progress, Link, Label, Badge and Chip, Divider.** unison's `ProgressBar` has a
fixed 8 px height and animates its unknown-total bar every 33 ms with no
reduced-motion setting (`unison/progress_bar.go:29`, `133-175`); kvit-ui's
has a label, percentage, time left, stop and pause buttons, and a still bar
under reduced motion. unison's `NewLink` returns a `Label` with mouse handlers
only, so the keyboard cannot reach it (`unison/link.go:78-107`). unison's
`Label` gives screen readers its text with each character's position, so they
can review it by character and word (`unison/label.go:113-130`), which
kvit-ui's `Label` does not. unison's `Tag` draws a rounded fill behind unison
text and nothing else. unison's `Separator` is always 1 px in a colour
kvit-ui's theme does not set; kvit-ui's `Divider` is 2 px from interface size
18 and has end insets, and lacks only the horizontal or vertical orientation
unison reports to screen readers.

**Field, TextArea, SearchField** already wrap unison's `Field`. kvit-ui adds
the Kvit and system-look frames, an error line under the field, a read-only
mode unison lacks, word-wise Ctrl+Backspace and Ctrl+arrow on Windows and
Linux, a Kvit context menu, a clear button, and a caret that stops blinking
after 10 s because unison redraws the whole window for each blink
(`field.go`, `fieldword.go`, `fieldcaret.go`).

## Data views

**Table: cannot replace.** unison's table needs every row as an object with
an ID, a parent and children (`unison/table_model.go:28-50`). Each time it
rebuilds its list of rows, it asks every cell of every shown row for its
height (`unison/table.go:2152-2185`), and dragging a column's edge repeats
this at every step. For kvit-ui's 250,000-row, 13-column test model
(`benchmark.go`) that is 3.25 million size requests per rebuild. kvit-ui's
model answers only how many rows there are and what one cell holds; the view
keeps no rows and draws only the cells on screen, without a panel per cell
(`table.go:41`, `tablebody.go:150`, `cell.go:174`). The two tables also offer
different features:

| Only unison's table | Only kvit-ui's table |
|---|---|
| Rows with child rows | Columns moved by drag and by keys |
| Editing inside cells, with Tab between cells | Columns hidden, and a column menu |
| Dragging rows between tables, with undo | Column width changed from the keyboard |
| Sorting by several columns | Header as one Tab stop |
| Filtering done by the table | A tick-box column with a three-state header box |
| Double-click a column edge to fit it | Rows copied as tab-separated text with units |
| Sort direction given to screen readers as a property | Jump to a row by typing; Page Up and Page Down |

**Tree: could replace with work** by unison's table with child rows, which
would add several-row selection, columns beside the tree, and dragging rows
to a new parent. The work is building row objects from kvit-ui's path-based
model, drawing cells with kvit-ui's text, rebuilding when the interface size
changes, and adding kvit-ui's keys: Right steps into an open node and Left
out to the parent (`tree.go:353-366`), plus jump by typing.

**List rows and DualList.** unison's `List` builds a throwaway panel for each
row it draws, so a row cannot keep a focused control (`unison/list.go:309-316`);
kvit-ui's `ListRow` holds buttons, so it cannot be replaced. `DualList`'s two
lists could be unison `List`s with a cell drawer using kvit-ui's text, plus a
key handler for Return and jump by typing.

**Charts and figures.** unison has nothing comparable to `Bar`, `StackedBar`,
`Spark`, `Distribution`, `Gauge`, `Delta`, `StatTile`, `Trend`, `NetFlow`,
`Timeline` or `Figure`.

## Menus, overlays, containers and app plumbing

**Menus and the menu bar.** On macOS, or outside a Kvit window, kvit-ui
already opens unison's menus (`menu.go:193`, `337-415`) and uses unison's
system menu bar, renaming "Preferences…" to "Settings…" (`menubar.go:642-696`).
On Windows and Linux it draws its own, because unison's has no access keys,
answers only Up, Down, Left, Right, Return and Escape, and has no keyboard
entry into the bar (Alt alone or F10 in kvit-ui, `menubar.go:551-595`).
unison's ready-made menus also bind Ctrl+Q and put Preferences under Edit,
which is not the Windows form. unison's Window menu lists the open windows,
which kvit-ui's bar on Windows and Linux does not.

**Tooltips.** unison shows a tooltip only when the pointer moves, with a
fixed 1.5 s delay and 5 s display (`unison/tooltip.go:30-31`); the call that
shows one is private (`unison/root_panel.go:108`). kvit-ui shows a tooltip
when the keyboard reaches a control, after 0.5 s, for a time that grows with
the text's length, and hides it on press (`tooltip.go:98-182`).

**Dialog.** unison's dialog is a separate system window with no title, its
buttons right-aligned in the order the caller gives (`unison/dialog.go:86`,
`123-143`). kvit-ui's orders buttons by form, words them by kind of dialog,
allows one modal at a time, puts focus on the first field and back on the
opener afterwards, and closes with Command-period on macOS
(`dialog.go:15-28`, `286-307`, `434-487`). A separate window is the one thing
unison's offers that kvit-ui's does not; kvit-ui's dialog panel could be put
in a `unison.Window` if that were wanted.

**SplitView, Tab and Pane against Dock.** unison's `Dock` is a rearrangeable
document layout: panels can be dragged between tab groups, maximised, and the
arrangement saved and restored (`unison/dock.go:271-449`,
`unison/dock_state.go:22-30`). Its dividers can only be dragged with the
mouse and are not described to screen readers, which breaks the library's
rule that every interactive part has a role and a name. kvit-ui's split
handle takes focus, moves with arrows, and is described as a separator with a
value (`splitview.go:239-295`).

**Undo: could replace with work.** unison's `UndoManager` merges consecutive
edits (`Absorb`), limits the total cost of stored edits, and recovers when an
edit panics (`unison/undo_manager.go:84-100`, `188`). kvit-ui's `UndoStack`
could keep its interface and store each edit in an `UndoManager`, keeping its
own wording ("Undo delete transaction" rather than unison's "Undo %s") and a
large cost limit, since it keeps every edit since the document opened
(`undo.go:6-7`, `103-133`).

**Commands.** unison's `Action` has a title, one key and enabled and run
callbacks, and its key works only through an item in unison's menu bar
(`unison/menu.go:407-430`). kvit-ui's commands have standard keys per form,
a symbol, a checked state, an explanation, and a per-window key list that
refuses duplicates and keys the system owns (`command.go:18-191`,
`commandkeys.go:25-165`). They already use unison's key codes and key
bindings underneath.

**Window.** kvit-ui's `Window` embeds `*unison.Window`, so nothing of
unison's is lost. It adds the header, sidebar, body and status-bar layout, the
popup layer with a dimmed backdrop behind modal dialogs, the order in which keys are
tried, remembering the window's position, and full screen, which unison does
not have (`window.go`, `layer.go`, `windowstate.go`).

## What unison has that kvit-ui lacks

**Screen-reader details copied into kvit-ui.** kvit-ui now has these, each
checked by a test:

- `Check` accepts a toggle request as well as a press. On Linux the toggle is
  an action of its own; on Windows unison already turned a toggle into a press.
  (`TestACheckTakesAScreenReadersToggle`)
- `Select` and `MenuButton` say whether their menu is open, and accept Expand
  and Collapse. (`TestASelectAndAMenuButtonSayWhetherTheirMenuIsOpen`) So do
  a choice button's menu part, which is a `Select`, and a split button's
  arrow, which is described as a popup button.
  (`TestASplitButtonsArrowSaysWhetherItsMenuIsOpen`)
- `TypeAhead` is a combo box to a screen reader, as unison's `ComboField` is:
  it says whether its list of matches is showing and accepts Expand and
  Collapse. (`TestATypeAheadSaysWhetherItsListIsOpen`)
- `Link` has a `URL` field. A screen reader is told it, and following a link
  with a URL and no `OnActivate` opens it in the browser; `HelpLink` fills it
  with the help page's address. (`TestLinkFollowsAndIsALink`,
  `TestAHelpLinkSaysWhereItsPageIs`)
- `Divider` says whether it runs across or down.
  (`TestADividerIsOneHairline`)

**Screen-reader details not copied:**

- `NumberField`'s value and range. unison tells Windows screen readers a
  field's range only when the field is a spin button, and a spin button is
  expected to step with Up and Down. The owner decided on 2026-12-10 that
  number and money fields do not step with the arrow keys, so they stay text
  fields to a screen reader and their range is not given.
- `Label`'s text given with character positions, so it can be reviewed by
  character and word.
- Disabled options in `Select`.

**Larger features an app might want:** editing inside table cells, dragging
rows with undo, child rows in a table, sorting by several columns, a Window
menu listing open windows on Windows and Linux, a dialog in its own window,
undo merging, and Dock's rearrangeable, saveable layout (whose dividers would
first need keyboard and screen-reader support).

**unison widgets kvit-ui has no use for at present.** `Markdown` renders
headings, lists, tables, code and links, but every block is unison text with
no way to replace the drawing (`unison/markdown.go:456`, `492`, `594`), so it
does not suit kvit-ui. kvit-ui has no document view of its own; its `text`
package and the document sizes in `tokens/typography.go` are what one would be
built from. `Well`, `ColorEditor` and `GradientEditor` offer free colour
choice, which the owner's decision in `docs/ui-guidelines/rules.md` (rule
CTL-20) rules out: readers pick colours only for their own categories and
only from the chart ramp's named steps. `FontPanel` chooses unison fonts,
not the fonts kvit-ui's `text` package finds.

## A bug found on the way, now fixed

`Slider` accepted NaN from a screen reader. `PerformAccessibilityAction` passed
the requested number to `set`, which clamps it with `max(lo, min(hi, v))`
(`slider.go:98`). Go's `min` and `max` return NaN when any argument is NaN, so
the slider stored NaN as its value and called `OnChange` with it. unison's
slider refuses NaN and infinity (`unison/slider.go:358`), and kvit-ui's now
does the same: the screen reader's set-value request returns false for either,
leaving the value and `OnChange` untouched. `TestASliderRefusesANumberThatIsNotOne`
in `flow_test.go` checks it.

## How this was checked

Three agents read both codebases, one for controls, one for data views and
one for menus, overlays and containers. I rechecked these claims against the
source:

- the table's row model and sizing pass
- the list's throwaway row panels
- the dock's lack of keyboard and screen-reader handling
- the private tooltip call and fixed delay
- the dialog's button order
- the button's sleep on press
- the shared font pointers
- the slider's NaN path

Nothing was run or timed; the 3.25 million figure is arithmetic from the code.
