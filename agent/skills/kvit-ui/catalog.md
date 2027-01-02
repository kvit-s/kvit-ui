# The kvit-ui component catalogue

GENERATED FILE — do not edit. Written by `kvit-ui-gallery --catalog`
from the same list the gallery draws and the library's own source, so what is
described here is what the repository contains.

Every component is in the `kvitui` package: one
`import "github.com/kvit-s/kvit-ui/kvitui"` reaches all of them, the `UI` that
holds the theme, the interface size and the fonts, and every colour and size
by name.

Each entry gives what the component is for, how to make one, its fields and
methods, and a working sample. The samples are the functions the gallery
draws, compiled with it and run by its tests, so one that does not work stops
the build.

## What there is

102 components, grouped by what they are for.

**Foundation** — `KvitLabel`, `KvitIcon`, `KvitIconButton`, `KvitLink`
**Structure** — `KvitStack`, `KvitLine`, `KvitFlowLayout`, `KvitHeader`, `KvitSidebar`, `KvitSidebarItem`, `KvitSidebarHeading`, `KvitBreadcrumb`, `KvitRegion`, `KvitViewHead`, `KvitStatusBar`, `KvitWindow`, `KvitHistory`, `KvitPages`, `KvitTransition`
**Content** — `KvitSectionHeading`, `KvitRow`, `KvitSlimRow`, `KvitCard`, `KvitPanel`, `KvitPane`, `KvitDivider`, `KvitDisclosure`, `KvitDisclosureMark`, `KvitDisclosureName`, `KvitEmptyState`
**Marks** — `KvitChip`, `KvitTag`, `KvitBadge`, `KvitSlug`, `KvitDot`, `KvitSignal`, `KvitPip`
**Quantities** — `KvitFigure`, `KvitBeforeAfter`
**Controls** — `KvitButton`, `KvitChipButton`, `KvitStepper`, `KvitField`, `KvitTextArea`, `KvitSearchField`, `KvitCheck`, `KvitSelect`, `KvitCalendar`, `KvitCalendarPicker`, `KvitTab`, `KvitFormRow`, `KvitSettingRow`, `KvitSettingsSection`, `KvitSettingsView`, `KvitPhoneSettings`
**Commands** — `KvitCommand`, `KvitMenuBar`, `KvitToolbar`, `KvitMenuButton`, `KvitSplitButton`, `KvitChoiceButton`, `KvitUndoStack`
**Feedback** — `KvitTooltip`, `KvitPopover`, `KvitHint`, `KvitHoverCard`, `KvitToast`, `KvitNotice`, `KvitDialog`, `KvitTip`, `KvitHelpLink`, `KvitFloatingView`
**Data** — `KvitBar`, `KvitStackedBar`, `KvitSpark`, `KvitNetFlow`, `KvitTrend`, `KvitDistribution`, `KvitGauge`, `KvitDelta`, `KvitStatTile`, `KvitFigureBlock`, `KvitCell`, `KvitTable`
**Flow** — `KvitScrollBar`, `KvitMenu`, `KvitMenuItem`, `KvitTree`, `KvitSwitch`, `KvitRadioGroup`, `KvitProgress`, `KvitProgressRing`, `KvitSlider`, `KvitSplitView`, `KvitSegmented`, `KvitTypeAhead`, `KvitConfirmInPlace`, `KvitTimeline`, `KvitNumberField`, `KvitMoneyField`, `KvitDualList`, `KvitSpotlight`

## Symbols

`NewIcon` and every component that takes a `Symbol` accept these names.
They say what a symbol means rather than what it looks like, so the drawing
can change without touching a call site. The name of a Phosphor glyph works too,
for a symbol that has no name here yet. For any other name, `Icon` draws a
marked placeholder and logs a warning, which fails the gallery's tests, and
some components, such as `Button`, draw no symbol and log nothing.

`plus`, `messages-square`, `message-square`, `send`, `chevron-right`, `chevron-down`, `zoom-in`, `zoom-out`, `pencil`, `check`, `archive`, `inbox`, `rotate-ccw`, `chevron-left`, `chevron-up`, `close`, `sidebar`, `list`, `search`, `note`, `tag`, `caret-sort`, `sort-ascending`, `sort-descending`, `dot`, `dot-outline`, `circle`, `square`, `minus`, `info`, `warning`, `error`, `success`, `question`, `settings`, `filter`, `columns`, `calendar`, `clock`, `user`, `robot`, `folder`, `file`, `link`, `external`, `copy`, `trash`, `undo`, `redo`, `refresh`, `more`, `more-vertical`, `drag`, `pin`, `star`, `eye`, `eye-off`, `lock`, `arrow-up`, `arrow-down`, `arrow-left`, `arrow-right`, `trend-up`, `trend-down`, `chart`, `wallet`, `coins`, `bank`, `receipt`, `repeat`, `split`, `merge`, `play`, `pause`, `stop`, `attachment`, `diff`, `git`, `agent`, `ask`, `ask-in`, `rename`, `terminal`, `chat`, `open`, `save`, `print`, `cut`, `paste`, `full-screen`, `bold`, `italic`, `underline`, `strikethrough`, `code`, `heading`

## The components

### KvitLabel

A run of chrome text at one of the seven type roles. It sets its words in the interface's font and, unless it wraps, cuts them short with an ellipsis where they do not fit. `Middle` cuts one line short in its middle, `MaxLines` a wrapping label after so many lines, and a label cut short shows its whole text as a tooltip unless `NoTooltip` says not. `Italic`, `Align`, `WeightedMono` and `Size` change how the text is set; `Top` and `WrapOwnWidth` how a wrapping label sits and how wide it asks to be. `Name`, `Heading` and `Ignored` say what a screen reader is told, `EmptyTakesNoRoom` makes an empty label vanish, and `SetText` changes the words and lays out again.

```go
func NewLabel(ui *UI, s string) *Label
```

| Field | Type | |
|---|---|---|
| `Text` | `string` | Text is what the label says. |
| `Role` | `TypeRole` | Role is what the text is; its size follows from it. |
| `Mono` | `bool` | Mono sets the text in the monospace family, for an identifier that has to line up down a column. |
| `Tabular` | `bool` | Tabular gives every digit the same width, so a column of figures lines up and a changing value does not shift the text beside it. |
| `Weight` | `int` | Weight is text.Regular unless set. |
| `Ink` | `Ink` | Ink is the colour; InkTextPrimary unless set. |
| `Wrap` | `bool` | Wrap lets the text run onto further lines instead of being cut short. |
| `LineHeight` | `float32` | LineHeight multiplies the lines' height, for a paragraph read in a popover; 0 is 1. |
| `Selectable` | `bool` | Selectable lets content text the reader may want again, a message, an address, an identifier, be selected whole and copied: a press selects it, and Copy, Ctrl+C or the context menu copies it (CTL-18). |
| `Italic` | `bool` | Italic sets the text in italics, in the chrome and the monospace family alike. |
| `MaxLines` | `int` | MaxLines, with Wrap, cuts the text short with "…" after this many lines; 0 is no limit. |
| `Middle` | `bool` | Middle cuts one line short in its middle rather than at its end, keeping the text's start and its end. |
| `Align` | `text.Alignment` | Align places each line across the label's width: at its start (the default), in its middle or at its end. |
| `Name` | `string` | Name is what a screen reader is told; the text when "". |
| `Heading` | `bool` | Heading describes the label to screen readers as a heading. |
| `Ignored` | `bool` | Ignored keeps the label from screen readers. |
| `NoTooltip` | `bool` | NoTooltip leaves a label that is cut short without the tooltip of its whole text. |
| `EmptyTakesNoRoom` | `bool` | EmptyTakesNoRoom makes a label with no text ask for no size, draw nothing and stay out of a screen reader's way, so a line vanishes when it is emptied. |
| `Top` | `bool` | Top, with Wrap, draws the text from the top of the label's box, where it is otherwise centred on the box's height. |
| `WeightedMono` | `bool` | WeightedMono, with Mono, applies Weight, which the monospace family otherwise ignores. |
| `WrapOwnWidth` | `bool` | WrapOwnWidth, with Wrap, makes the label ask for its text's width, up to the width offered, where a wrapping label otherwise asks for no width of its own. |
| `Size` | `Measure` | Size, when set, is the text's size in place of the Role's. |

Methods: `Elided`, `Layout`, `SetText`.

*The seven roles*

```go
func labelRoles(ui *kvitui.UI) unison.Paneler {
    role := func(r kvitui.TypeRole, s string) *kvitui.Label {
        l := kvitui.NewLabel(ui, s)
        l.Role = r
        return l
    }
    return kvitui.Column(ui, kvitui.SizeSpaceSnug,
        role(kvitui.RoleDisplay, "display — a page title"),
        role(kvitui.RoleHeadline, "headline — a pane title"),
        role(kvitui.RoleTitle, "title — a section heading"),
        role(kvitui.RoleStrong, "strong — a name"),
        role(kvitui.RoleBody, "body — row text and prose"),
        role(kvitui.RoleSmall, "small — chip labels and sub-lines"),
        role(kvitui.RoleCaption, "caption — kind tags and counts"),
    )
}
```

*Monospace and tabular numerals*

```go
func labelMonoAndTabular(ui *kvitui.UI) unison.Paneler {
    id := kvitui.NewLabel(ui, "a1b2c3d4")
    id.Mono = true
    amount := kvitui.NewLabel(ui, "1,234.56")
    amount.Tabular = true
    return kvitui.Column(ui, kvitui.SizeSpaceSnug, id, amount)
}
```

*Content the reader may copy, selected by a press*

```go
func labelSelectable(ui *kvitui.UI) unison.Paneler {
    // Content the reader may want again can be selected and copied; a
    // control's label cannot.
    iban := kvitui.NewLabel(ui, "GB33 BUKB 2020 1555 5555 55")
    iban.Mono, iban.Selectable = true, true
    return iban
}
```

*Cut short at its end, in its middle, and after two lines*

```go
func labelCutShort(ui *kvitui.UI) unison.Paneler {
    path := "projects/ledger/exports/2026/quarterly-report-final.pdf"
    end := kvitui.NewLabel(ui, path)
    middle := kvitui.NewLabel(ui, path)
    // The end of a file's name is what tells it from its neighbours.
    middle.Middle = true
    two := kvitui.NewLabel(ui, "A wrapping label kept to two lines is cut short at the end of the second, so a long message takes the same room in every row of a list however much it says.")
    two.Wrap, two.MaxLines, two.Ink = true, 2, kvitui.InkTextSecondary
    return kvitui.Width(ui, kvitui.Px(260), kvitui.Stack(ui, kvitui.SizeSpaceSnug, end, middle, two))
}
```

*Italic, aligned, and monospace with a weight*

```go
func labelItalicAndAligned(ui *kvitui.UI) unison.Paneler {
    aside := kvitui.NewLabel(ui, "An aside, in italics")
    aside.Italic = true
    centred := kvitui.NewLabel(ui, "In the middle")
    centred.Align = text.AlignMiddle
    total := kvitui.NewLabel(ui, "At the end")
    total.Align = text.AlignEnd
    id := kvitui.NewLabel(ui, "a1b2c3d4, semibold")
    id.Mono, id.WeightedMono, id.Weight = true, true, text.Semibold
    return kvitui.Width(ui, kvitui.Px(260), kvitui.Stack(ui, kvitui.SizeSpaceSnug, aside, centred, total, id))
}
```

*What a screen reader is told, and a line that takes no room while empty*

```go
func labelForScreenReaders(ui *kvitui.UI) unison.Paneler {
    // A heading by role, a count with its meaning spelt out, and a line that
    // takes no room until it has something to say.
    heading := kvitui.NewLabel(ui, "Changes")
    heading.Role, heading.Heading = kvitui.RoleTitle, true
    count := kvitui.NewLabel(ui, "3 / 12")
    count.Name, count.Tabular = "3 of 12 files reviewed", true
    status := kvitui.NewLabel(ui, "")
    status.EmptyTakesNoRoom = true
    save := kvitui.NewButton(ui, "Save changes")
    save.OnClick = func() { status.SetText("Saved just now") }
    return kvitui.Stack(ui, kvitui.SizeSpaceSnug, heading, count, status, kvitui.OwnWidth(save))
}
```

### KvitIcon

A symbol asked for by what it means rather than by what it looks like. The font is embedded in the library, so nothing has to be added to an application. For a mark the font has no symbol for, such as another program's logo in one colour, an app draws a panel of its own and asks `UI.WordInk` for the colour, which is the one words have where the panel stands: the Mac look writes the words of a selected row in white while its list holds the keyboard. A logo given to a menu line or an option of a select or a segmented control as its `Picture` goes through `InkPicture`, which does the same.

```go
func NewIcon(ui *UI, name string) *Icon
```

| Field | Type | |
|---|---|---|
| `Name` | `string` | Name is the symbol's meaning name. |
| `Ink` | `Ink` | Ink is the colour; InkTextPrimary unless set. |
| `Size` | `Measure` | Size is the glyph's size; SizeIconSize unless set. |
| `Label` | `string` | Label, when set, is what a screen reader is told the symbol means. |

Methods: `Recognized`.

*At the sizes the chrome uses*

```go
func iconSizes(ui *kvitui.UI) unison.Paneler {
    search := kvitui.NewIcon(ui, "search")
    search.Size = kvitui.SizeIconSizeSmall
    trash := kvitui.NewIcon(ui, "trash")
    trash.Ink = kvitui.InkDanger
    success := kvitui.NewIcon(ui, "success")
    success.Ink = kvitui.InkSuccess
    return kvitui.Row(ui, kvitui.SizeSpace, search, kvitui.NewIcon(ui, "chevron-right"), trash, success)
}
```

*An unrecognised name is visible, not blank*

```go
func iconUnknown(ui *kvitui.UI) unison.Paneler {
    return kvitui.NewIcon(ui, "not-a-symbol")
}
```

*A logo the app draws, in the colour of the words beside it*

```go
func iconOwnLogo(ui *kvitui.UI) unison.Paneler {
    // A logo in one colour, which no symbol of the font stands for. The Mac
    // look writes the words of a selected row in white while its list holds
    // the keyboard. WordInk is the colour words have where the logo stands, so
    // it follows them, as an Icon and a button with no ground of its own do. A
    // logo handed to the library as a picture, here a select's option, does the
    // same through InkPicture.
    logo := func() unison.Paneler {
        p := unison.NewPanel()
        p.DrawCallback = func(gc *unison.Canvas, _ geom.Rect) {
            r := p.ContentRect(false)
            ink := kvitui.Color(ui.WordInk(p, kvitui.InkTextPrimary)).Paint(gc, r, paintstyle.Fill)
            gc.DrawCircle(geom.NewPoint(r.X+r.Width/3, r.CenterY()), r.Width/3, ink)
            gc.DrawCircle(geom.NewPoint(r.Right()-r.Width/8, r.CenterY()), r.Width/8, ink)
        }
        return kvitui.Sized(ui, kvitui.SizeIconSizeSmall, kvitui.SizeIconSizeSmall, p)
    }
    row := func(name string) *kvitui.ListRow {
        runs := kvitui.NewSelect(ui, "Runs "+name, kvitui.Option{Value: "orbit", Label: "Orbit",
            Picture: kvitui.InkPicture(logoPicture(), kvitui.InkTextPrimary)})
        runs.Plain, runs.ShowPicture = true, true
        r := kvitui.NewListRow(ui, logo(), kvitui.FullWidth(kvitui.NewLabel(ui, name)),
            kvitui.Width(ui, kvitui.Px(90), runs), kvitui.NewIconButton(ui, "close", "Remove "+name))
        r.Label, r.Interactive, r.NoOpensMark = name, true, true
        return r
    }
    chosen := row("Orbit")
    chosen.Selected = true
    chosen.Focus()
    return kvitui.Width(ui, kvitui.Px(340), kvitui.Column(ui, kvitui.Px(0), chosen, row("Orbit nightly")))
}
```

### KvitIconButton

A button whose whole label is a symbol. A real button, so it takes tab focus and a screen reader is told it is there; `Label` fills both the accessible name and the tooltip shown on pointer hover, and `Explanation` is the second sentence beside it. `Dense` draws the symbol at the 13 every symbol beside words in this library is drawn at, rather than at 18.

```go
func NewBackButton(ui *UI, h *History) *IconButton
func NewCommandIconButton(ui *UI, c *Command) *IconButton
func NewIconButton(ui *UI, symbol, label string) *IconButton
```

| Field | Type | |
|---|---|---|
| `Command` | `*Command` | Command, when set, is what the button runs: its symbol, name, explanation, whether it can act and whether it is on all come from the command, read each time the button is drawn, and on the Windows form its tooltip shows the command's shortcut. |
| `Symbol` | `string` | Symbol is the meaning name of the symbol drawn. |
| `Label` | `string` | Label says what the button does: a verb first, in sentence case, as a tooltip is written on both forms. |
| `Asks` | `bool` | Asks marks a button that asks for more before acting: "…" is added to its tooltip (WRD-4). |
| `Explanation` | `string` | Explanation says more than the label can; optional. |
| `Form` | `IconButtonForm` | Form is Quiet or Ordinary. |
| `Dense` | `bool` | Dense draws the symbol at the small icon size, the size every symbol beside words is drawn at, rather than the full one. |
| `Checkable` | `bool` | Checkable makes a press toggle Checked. |
| `Checked` | `bool` | Checked draws the button as on: an accent edge as well as a tint, so the state does not rest on colour alone. |
| `TooltipEnabled` | `bool` | TooltipEnabled shows the tooltip; true unless turned off by a control that already shows the label in a surface of its own. |
| `Size` | `Measure` | Size is the button's square side; a control's height unless set, and in a system look the side the system gives such a button. |
| `OnClick` | `func()` | OnClick runs when the button is pressed. |

Methods: `Focus`, `Hovered`, `KeyboardFocus`, `Name`, `Pressed`, `SetTooltip`, `TooltipWords`.

*Quiet, ordinary and checked*

```go
func iconButtonForms(ui *kvitui.UI) unison.Paneler {
    remove := kvitui.NewIconButton(ui, "trash", "Delete")
    remove.Form = kvitui.Ordinary
    pin := kvitui.NewIconButton(ui, "pin", "Pin")
    pin.Checked = true
    duplicate := kvitui.NewIconButton(ui, "copy", "Duplicate")
    duplicate.Explanation = "Only a saved report can be duplicated."
    duplicate.SetEnabled(false)
    settings := kvitui.NewIconButton(ui, "settings", "Settings")
    settings.Focus()
    return kvitui.Row(ui, kvitui.SizeSpace,
        kvitui.NewIconButton(ui, "pencil", "Edit"), remove, pin, duplicate, settings)
}
```

*Two symbol sizes*

```go
func iconButtonSizes(ui *kvitui.UI) unison.Paneler {
    // A symbol standing on its own is drawn at the full icon size. Dense
    // draws it at the small one, the size every symbol beside words in this
    // library is drawn at: a strip of buttons across a header, or on a
    // heading bar, reads as larger than its row at the full size.
    strip := func(dense bool) *unison.Panel {
        search := kvitui.NewIconButton(ui, "search", "Search")
        add := kvitui.NewIconButton(ui, "plus", "New branch")
        branch := kvitui.NewIconButton(ui, "git", "Switch branch")
        search.Dense, add.Dense, branch.Dense = dense, dense, dense
        return kvitui.Row(ui, kvitui.SizeSpace, search, add, branch)
    }
    return kvitui.Column(ui, kvitui.SizeSpace, strip(false), strip(true))
}
```

*A second sentence, where the name is not enough*

```go
func iconButtonExplanation(ui *kvitui.UI) unison.Paneler {
    // Label names the button and is what a screen reader is told.
    // Explanation is the sentence beside it, for what the name cannot hold:
    // what pressing this changes, or why it cannot be pressed. Both go to
    // the tooltip and to the accessible description, in that order.
    rename := kvitui.NewIconButton(ui, "rename", "Rename")
    rename.Explanation = "Rename the local branch."
    rename.Focus()
    archive := kvitui.NewIconButton(ui, "archive", "Archive")
    archive.Explanation = "The branch has work that has not been pushed."
    archive.SetEnabled(false)
    return kvitui.Row(ui, kvitui.SizeSpace, rename, archive)
}
```

### KvitLink

Use a link to open a page, window or help topic. It can start with a symbol. Hover or move keyboard focus to a shortened link to see its full name. If you set `Explanation`, the tooltip shows it below the name or on its own when the name fits. A screen reader announces it as the link's description.

```go
func NewLink(ui *UI, s string) *Link
```

| Field | Type | |
|---|---|---|
| `Text` | `string` | Text is what the link says. |
| `Symbol` | `string` | Symbol is an optional meaning name drawn before the text. |
| `Role` | `TypeRole` | Role is the text's type role; RoleBody unless set. |
| `Explanation` | `string` | Explanation says in a sentence where following the link goes, for a destination its words alone do not describe. |
| `OnActivate` | `func()` | OnActivate runs when the link is followed. |
| `URL` | `string` | URL is where the link leads, for a link to a web page or a file: a screen reader is told it, and following the link opens it in the system's browser when OnActivate is not set. |

Methods: `Focus`, `Hovered`, `KeyboardFocus`, `Lead`, `Pressed`, `SetLead`, `SetTooltip`, `TooltipWords`.

*Plain, symbolic and keyboard-focused*

```go
func linkForms(ui *kvitui.UI) unison.Paneler {
    calendar := kvitui.NewLink(ui, "Open calendar")
    calendar.Symbol = "calendar"
    focused := kvitui.NewLink(ui, "Keyboard focus")
    focused.Focus()
    return kvitui.Row(ui, kvitui.SizeSpaceLoose, kvitui.NewLink(ui, "Privacy policy"), calendar, focused)
}
```

*Elided in a narrow column*

```go
func linkElided(ui *kvitui.UI) unison.Paneler {
    return kvitui.Width(ui, kvitui.Px(120), kvitui.NewLink(ui, "A destination whose full name does not fit here"))
}
```

### KvitStack

Panels top to bottom, a gap apart, each as wide as the stack (`Stack`, or `NewStackLayout` on a panel of your own). Unlike a column, a hidden child takes no room and no gap, so a part comes and goes by its `Hidden` field alone. A child says more with `StackData`: `OwnWidth` and `OwnWidthEnd` keep it at its own width at either end, `Left` and `Right` keep room clear beside it, and `Wide` exempts it from the stack's `MaxWidth`, which holds the others to a reading column. `SkipEmpty` also leaves out a child that asks for no height.

*A hidden part, and parts at their own width*

```go
func stackShownAndHidden(ui *kvitui.UI) unison.Paneler {
    note := func(words string) *kvitui.Label {
        l := kvitui.NewLabel(ui, words)
        l.Ink, l.Wrap = kvitui.InkTextSecondary, true
        return l
    }
    // The middle part is hidden, and takes no room and no gap: a part comes
    // and goes by its Hidden field alone.
    gone := note("Hidden, so not here")
    gone.Hidden = true
    return kvitui.Width(ui, kvitui.Px(360), kvitui.Stack(ui, kvitui.SizeSpace,
        note("Every part is as wide as the stack, unless it keeps its own width at the start or at the end"),
        gone,
        kvitui.OwnWidth(kvitui.NewButton(ui, "Add account")),
        kvitui.OwnWidthEnd(kvitui.NewButton(ui, "Save changes"))))
}
```

*Held to a reading column, with one part reaching further*

```go
func stackReadingColumn(ui *kvitui.UI) unison.Paneler {
    held := kvitui.NewLabel(ui, "A part held to the stack's width limit wraps inside it, however wide the stack is.")
    held.Wrap = true
    wide := kvitui.NewLabel(ui, "A part marked Wide reaches as far right as the stack does.")
    wide.Wrap = true
    wide.SetLayoutData(kvitui.StackData{Wide: true})
    stack := kvitui.NewStackLayout(ui, kvitui.SizeSpace)
    stack.MaxWidth = kvitui.Px(240)
    column := unison.NewPanel()
    column.SetLayout(stack)
    column.AddChild(held)
    column.AddChild(wide)
    return kvitui.Width(ui, kvitui.Px(520), column)
}
```

### KvitTransition

Show where items go when a list changes. Wrap the list in `NewTransition` and call `Change` around the update. Give each item a unique `RefKey` and keep it when you rebuild the item as a row or card. Leave the groups around the items unkeyed. If the update scrolls to the top, wrap the scrolling region. An item removed shrinks a little as it fades, and the others close the gap a moment later. An item on its way has the colour of the surface behind it, so the words it passes do not show through. In the window's body, its sidebar or a `Panel` that colour is found by itself; set `Ground` on any other surface, such as `InkListBackground` in a card. With reduced motion the change appears at once.

```go
func NewTransition(ui *UI, content unison.Paneler) *Transition
```

| Field | Type | |
|---|---|---|
| `Ground` | `Ink` | Ground is the colour of the surface the items stand on. |

Methods: `Change`.

*Choose a row to open it as a card, or press Done to finish a task*

```go
func transitionTasks(ui *kvitui.UI) unison.Paneler {
    type task struct{ id, name, detail string }
    tasks := []task{
        {"proof", "Check the print proof", "Compare the colours on the cover with the original."},
        {"poster", "Hang the posters", "Put one by each entrance to the hall."},
        {"chairs", "Set out the chairs", "Leave a wide aisle down the middle."},
        {"doors", "Open the doors", "Welcome visitors and hand out programmes."},
    }
    list := kvitui.Stack(ui, kvitui.SizeSpaceLoose)
    view := kvitui.NewTransition(ui, list)
    view.Ground = kvitui.InkListBackground // the box this example stands in
    var finished []task
    var show func()
    show = func() {
        list.RemoveAllChildren()
        if n := len(finished); n > 0 {
            last := finished[n-1]
            notice := kvitui.NewNotice(ui, "Done · "+last.name)
            notice.RefKey, notice.Tone, notice.Action = "done-"+last.id, kvitui.ToneSuccess, "Undo"
            notice.OnAction = func() {
                finished = finished[:n-1]
                tasks = append([]task{last}, tasks...)
                view.Change(show)
            }
            list.AddChild(notice)
        }
        if len(tasks) == 0 {
            list.RequestFocus() // Undo
            return
        }
        first := tasks[0]
        title := kvitui.NewLabel(ui, first.name)
        title.Role, title.Weight = kvitui.RoleHeadline, text.Bold
        detail := kvitui.NewLabel(ui, first.detail)
        detail.Ink, detail.Wrap = kvitui.InkTextSecondary, true
        done := kvitui.NewButton(ui, "Done")
        done.Form, done.Symbol = kvitui.ButtonPrimary, "check"
        done.OnClick = func() {
            finished, tasks = append(finished, first), tasks[1:]
            view.Change(show)
        }
        card := kvitui.NewCard(ui, kvitui.Stack(ui, kvitui.SizeSpace, title, detail, kvitui.OwnWidth(done)))
        card.RefKey = first.id
        list.AddChild(card)
        done.RequestFocus()
        if len(tasks) > 1 {
            rows := kvitui.Stack(ui, kvitui.Px(0))
            heading := kvitui.NewSectionHeading(ui, "Up next")
            heading.RefKey = "next"
            rows.AddChild(heading)
            for i, next := range tasks[1:] {
                row := kvitui.NewSlimRow(ui, next.name)
                row.RefKey, row.Interactive, row.OpensLabel = next.id, true, "Show task"
                row.OnActivate = func() {
                    copy(tasks[1:i+2], tasks[:i+1])
                    tasks[0] = next
                    view.Change(show)
                }
                rows.AddChild(row)
            }
            list.AddChild(rows)
        }
    }
    show()
    return kvitui.Width(ui, kvitui.Px(480), view)
}
```

### KvitLine

Panels side by side, a gap apart, centred on the line (`Line`, or `NewLineLayout`). A hidden child takes no room and no gap. `Grow` and `GrowShare` give a child the width the others leave, `FixedWidth` holds one to a width, and any other keeps its own. The options reproduce what lines in the applications do: `GrowLast`, `ClipFixed`, `FillsHint`, `InsetsUncounted`, `Top`, `AlignTop` and `NoShrink`. `Row` counts its children each time it lays them out, so a row made empty and filled later keeps them on one line; `NewRowLayout` is its layout, for a panel `Row` does not make, and `ShownIn` and `InsetsOf` are for a layout of your own.

*One part grows, one is held to a width, one keeps its own*

```go
func lineGrowAndFixed(ui *kvitui.UI) unison.Paneler {
    name := kvitui.NewLabel(ui, "quarterly-report-final.pdf")
    name.Middle = true
    size := kvitui.NewLabel(ui, "2.4 MB")
    size.Ink, size.Align = kvitui.InkTextMuted, text.AlignEnd
    // The name takes the width the others leave; the size is held to a
    // width; the button keeps its own.
    return kvitui.Width(ui, kvitui.Px(360), kvitui.Line(ui, kvitui.SizeSpace,
        kvitui.Grow(name), kvitui.FixedWidth(size, kvitui.Px(64)), kvitui.NewButton(ui, "Open")))
}
```

*Two growers sharing the width one to two*

```go
func lineShares(ui *kvitui.UI) unison.Paneler {
    part := func(words string) *kvitui.Button { return kvitui.NewButton(ui, words) }
    return kvitui.Width(ui, kvitui.Px(360), kvitui.Line(ui, kvitui.SizeSpace,
        kvitui.GrowShare(part("Import file"), 1), kvitui.GrowShare(part("Export ledger"), 2)))
}
```

*A button level with the top of a field that grows*

```go
func lineAlignTop(ui *kvitui.UI) unison.Paneler {
    path := kvitui.NewField(ui)
    path.Label, path.Placeholder = "Project folder", "Project folder"
    path.Error = "No folder of that name"
    line := kvitui.NewLineLayout(ui, kvitui.SizeSpaceSnug)
    // The button stays level with the field's line as the error under the
    // field makes it taller.
    line.AlignTop = true
    browse := kvitui.NewButton(ui, "Browse")
    browse.Asks = true
    row := unison.NewPanel()
    row.SetLayout(line)
    row.AddChild(kvitui.Grow(path))
    row.AddChild(browse)
    return kvitui.Width(ui, kvitui.Px(360), row)
}
```

### KvitFlowLayout

Panels left to right, starting a new line where the next does not fit (`NewFlowLayout`), with the same gap between parts and between lines. `Unasked` is the width assumed when none is offered, `FillsHint` makes it ask for the whole width, and `ItemWidth` gives every part one width worked out from the line's. Beside it are the smallest layouts: `FillLayout` gives every child the whole panel, `OwnSizeLayout` makes a panel the size of its one child, `AtMost` caps a panel's height as `AtLeast` floors it, and `Relayout` asks for a panel to be laid out again.

```go
func NewFlowLayout(ui *UI, gap Measure) *FlowLayout
```

| Field | Type | |
|---|---|---|
| `Gap` | `Measure` | Gap is the room between children in a line and between lines. |
| `Unasked` | `Measure` | Unasked is the width to assume when none is offered; nil assumes the width of every child on one line. |
| `FillsHint` | `bool` | FillsHint makes the width asked for the width offered or assumed, where it is otherwise the width of every child on one line. |
| `ItemWidth` | `func(lineWidth float32) float32` | ItemWidth, when set, answers the width every child is measured at and framed to, from the line's width, in place of the child's own. |

Methods: `LayoutSizes`, `PerformLayout`.

*Wrapping at the width it is given*

```go
func flowWraps(ui *kvitui.UI) unison.Paneler {
    flow := unison.NewPanel()
    flow.SetLayout(kvitui.NewFlowLayout(ui, kvitui.SizeSpaceNear))
    for _, verb := range []string{"Import", "Export", "Reconcile", "Archive", "Duplicate", "Rename", "Share"} {
        flow.AddChild(kvitui.NewButton(ui, verb))
    }
    return kvitui.Width(ui, kvitui.Px(300), flow)
}
```

*Two to a line, at a width worked out from the line's*

```go
func flowEqualBoxes(ui *kvitui.UI) unison.Paneler {
    layout := kvitui.NewFlowLayout(ui, kvitui.SizeSpaceNear)
    // Two to a line, whatever each would ask for.
    layout.ItemWidth = func(lineWidth float32) float32 {
        return (lineWidth - float32(kvitui.SizeSpaceNear.Of(ui))) / 2
    }
    flow := unison.NewPanel()
    flow.SetLayout(layout)
    for _, name := range []string{"Open ledger", "Close month", "Print report"} {
        flow.AddChild(kvitui.NewButton(ui, name))
    }
    return kvitui.Width(ui, kvitui.Px(300), flow)
}
```

*As tall as its content up to a limit, with `AtMost`*

```go
func heightLimit(ui *kvitui.UI) unison.Paneler {
    lines := kvitui.NewLabel(ui, "As tall as what it holds,\nup to the limit,\nand no taller:\nthe rest is cut off here,\nwhere a scrolling region would scroll.")
    lines.Wrap, lines.Top = true, true
    capped := unison.NewPanel()
    capped.AddChild(lines)
    capped.SetLayout(kvitui.AtMost(ui, kvitui.Px(56), kvitui.OwnSizeLayout{}))
    return kvitui.Width(ui, kvitui.Px(300), capped)
}
```

### KvitHeader

The strip across the top of the window: the wordmark, navigation in the middle, actions on the right, in that fixed order on every screen.

```go
func NewHeader(ui *UI, wordmark string, navigation unison.Paneler, actions ...unison.Paneler) *Header
```

| Field | Type | |
|---|---|---|
| `Panel` | embedded | Everything a Panel has. |

*With navigation and actions*

```go
func headerWithNavigation(ui *kvitui.UI) unison.Paneler {
    today := kvitui.NewTab(ui, "Today")
    today.Selected = true
    projects := kvitui.NewTab(ui, "Projects")
    projects.Count = 26
    decisions := kvitui.NewTab(ui, "Decisions")
    decisions.Count = 4
    return kvitui.FullWidth(kvitui.NewHeader(ui, "kvit",
        kvitui.Row(ui, kvitui.SizeSpace, today, projects, decisions),
        kvitui.NewIconButton(ui, "settings", "Settings")))
}
```

### KvitSidebar

The list of places down the left edge. Below the laptop breakpoint it collapses to its rail and every item becomes its symbol alone. A `KvitSidebarHeading` names a group of places, a `KvitSidebarItem` holds the places inside it, and places that do not fit scroll above the items at the foot.

```go
func NewSidebar(ui *UI, items ...unison.Paneler) *Sidebar
```

| Field | Type | |
|---|---|---|
| `Collapsed` | `bool` | Collapsed draws the sidebar as its rail. |

Methods: `AddFooter`, `Commands`, `Position`, `Rows`, `ScrollTo`, `SetHead`.

*Expanded and collapsed*

```go
func sidebarExpandedAndCollapsed(ui *kvitui.UI) unison.Paneler {
    today := kvitui.NewSidebarItem(ui, "Today", "calendar")
    today.Selected = true
    projects := kvitui.NewSidebarItem(ui, "Projects", "folder")
    projects.Count = 26
    decisions := kvitui.NewSidebarItem(ui, "Decisions", "question")
    decisions.Count = 4
    expanded := kvitui.NewSidebar(ui, today, projects, decisions)

    railToday := kvitui.NewSidebarItem(ui, "Today", "calendar")
    railToday.Selected = true
    rail := kvitui.NewSidebar(ui, railToday,
        kvitui.NewSidebarItem(ui, "Projects", "folder"),
        kvitui.NewSidebarItem(ui, "Decisions", "question"))
    rail.Collapsed = true
    return kvitui.Row(ui, kvitui.SizeColumnGap, expanded, rail)
}
```

*Help and Settings at the foot*

```go
func sidebarFooter(ui *kvitui.UI) unison.Paneler {
    // Settings is the last item of the sidebar, at its foot, below Help; a
    // window whose sidebar holds it has no Settings in a Tools menu.
    accounts := kvitui.NewSidebarItem(ui, "Accounts", "wallet")
    accounts.Selected = true
    side := kvitui.NewSidebar(ui, accounts, kvitui.NewSidebarItem(ui, "Budgets", "chart"))
    run := func() {}
    side.AddFooter(kvitui.NewSidebarCommand(ui, &kvitui.Command{Std: kvitui.StdHelp, Run: run}),
        kvitui.NewSidebarCommand(ui, &kvitui.Command{Std: kvitui.StdSettings, Run: run}))
    return kvitui.Height(ui, kvitui.Px(220), side)
}
```

*Places under headings, folders that open and close, and the same sidebar as its rail*

```go
func sidebarSectionsAndFolders(ui *kvitui.UI) unison.Paneler {
    // A notes app's places: two at the top, the folders under a heading, each
    // folder holding its own, the tags under another, and the trash at the
    // foot. The selected place is inside "Archive", which is closed, so
    // "Archive" takes its bar.
    places := func(collapsed bool) unison.Paneler {
        folder := func(label string, count int, inside ...*kvitui.SidebarItem) *kvitui.SidebarItem {
            it := kvitui.NewSidebarItem(ui, label, "folder")
            it.Count, it.Counted = count, "note"
            it.Add(inside...)
            return it
        }
        all := kvitui.NewSidebarItem(ui, "All Notes", "note")
        all.Count, all.Counted = 148, "note"
        work := folder("Work", 41, folder("Clients", 17, folder("Acme", 9), folder("Globex", 8)), folder("Meetings", 24))
        work.Expanded = true
        work.Items()[0].Expanded = true
        old := folder("2024", 12)
        old.Selected = true
        tag := kvitui.NewSidebarItem(ui, "urgent", "tag")
        tag.Count, tag.Counted = 6, "note"
        sidebar := kvitui.NewSidebar(ui, all, kvitui.NewSidebarItem(ui, "Favorites", "star"),
            kvitui.NewSidebarHeading(ui, "Folders"), work, folder("Home", 30), folder("Archive", 12, old),
            kvitui.NewSidebarHeading(ui, "Tags"), tag, kvitui.NewSidebarItem(ui, "reading", "tag"))
        sidebar.AddFooter(kvitui.NewSidebarItem(ui, "Trash", "trash"))
        sidebar.Collapsed = collapsed
        return kvitui.Height(ui, kvitui.Px(420), sidebar)
    }
    return kvitui.Row(ui, kvitui.SizeColumnGap, places(false), places(true))
}
```

*When the folders do not fit, they scroll above Trash*

```go
func sidebarScrolling(ui *kvitui.UI) unison.Paneler {
    // Twelve folders in room for five: the wheel, the bar and the arrow keys
    // scroll them, and the trash keeps its place at the foot.
    accounts := kvitui.NewSidebarItem(ui, "Accounts", "folder")
    accounts.Selected, accounts.Count, accounts.Counted = true, 27, "note"
    rows := []unison.Paneler{kvitui.NewSidebarHeading(ui, "Folders"), accounts}
    for _, name := range []string{"Budget", "Clients", "Drafts", "Events", "Finance", "Garden", "Health", "Ideas", "Journal", "Kitchen", "Letters"} {
        rows = append(rows, kvitui.NewSidebarItem(ui, name, "folder"))
    }
    sidebar := kvitui.NewSidebar(ui, rows...)
    sidebar.AddFooter(kvitui.NewSidebarItem(ui, "Trash", "trash"))
    return kvitui.Height(ui, kvitui.Px(220), sidebar)
}
```

### KvitSidebarHeading

The name of a group of places in a sidebar: "Folders" above the folders, "Tags" above the tags. It is words alone, a heading to a screen reader, and the rail leaves it out.

```go
func NewSidebarHeading(ui *UI, label string) *SidebarHeading
```

| Field | Type | |
|---|---|---|
| `Text` | `string` | Text names the group. |

*Two groups under their headings*

```go
func sidebarHeadings(ui *kvitui.UI) unison.Paneler {
    checking := kvitui.NewSidebarItem(ui, "Checking", "bank")
    checking.Selected = true
    return kvitui.NewSidebar(ui,
        kvitui.NewSidebarHeading(ui, "Accounts"), checking, kvitui.NewSidebarItem(ui, "Savings", "wallet"),
        kvitui.NewSidebarHeading(ui, "Reports"), kvitui.NewSidebarItem(ui, "Spending", "chart"))
}
```

### KvitSidebarItem

One place in the sidebar. The selected item takes a bar down its leading edge as well as a tint, so the selection is not resting on colour. Set `NoBadge` when the app writes the count itself. A screen reader still gets the full count. By default the badge disappears once the sidebar collapses to the rail unless `CountInRail` asks for it, and `CountMax` raises the badge's cap where the place the item points at states the true number. `Add` puts places inside an item, such as folders inside a folder. In Kvit's look, the chevron follows the name. Press it to open or close the folder, or press the name to go there. Right and Left open and close it and step in and out. When the folder is closed, it shows the selection bar if the selected place is inside. `SetLead` draws a picture of the place instead of the symbol: a press on it presses the item, a screen reader hears the label alone, and the label stays where it is, so names with a picture and names with a symbol line up.

```go
func NewSidebarCommand(ui *UI, c *Command) *SidebarItem
func NewSidebarItem(ui *UI, label, symbol string) *SidebarItem
```

| Field | Type | |
|---|---|---|
| `Text` | `string` | Text names the place. |
| `Symbol` | `string` | Symbol is the meaning name of the item's symbol. |
| `Selected` | `bool` | Selected marks the place the window is showing. |
| `Collapsed` | `bool` | Collapsed draws the item as part of the rail; its Sidebar sets it. |
| `Count` | `int` | Count is how many things are waiting there, drawn as a badge; below zero draws none, and zero draws no badge but is still announced. |
| `Counted` | `string` | Counted is the word for one of the things counted, so a screen reader hears "Review, 1 decision"; "" says "items". |
| `CountedPlural` | `string` | CountedPlural is the word for several; "" adds an s to Counted. |
| `NoBadge` | `bool` | NoBadge omits the badge in both the sidebar and the rail while a screen reader still announces Count with its noun. |
| `CountInRail` | `bool` | CountInRail keeps the badge once the sidebar collapses, on the symbol's upper corner. |
| `CountMax` | `int` | CountMax is the largest count the badge writes out, 99 unless set. |
| `OnClick` | `func()` | OnClick runs when the item is pressed. |
| `Command` | `*Command` | Command, when set, is what the item runs, and gives its words and symbol where they are empty: the settings command at the foot of the sidebar is one. |
| `Expanded` | `bool` | Expanded shows the places inside the item (Add). |
| `OnToggle` | `func(expanded bool)` | OnToggle runs after the reader opened or closed the item, with the new state. |

Methods: `Add`, `Clear`, `Depth`, `Focus`, `Hovered`, `Items`, `KeyboardFocus`, `Lead`, `Name`, `Pressed`, `SetExpanded`, `SetLead`, `SetTooltip`, `TooltipWords`, `Within`.

*Selected, hovered and counted*

```go
func sidebarItemStates(ui *kvitui.UI) unison.Paneler {
    inbox := kvitui.NewSidebarItem(ui, "Inbox", "note")
    inbox.Selected = true
    inbox.Count, inbox.Counted = 12, "message"
    archive := kvitui.NewSidebarItem(ui, "Archive", "archive")
    return kvitui.Width(ui, kvitui.SizeSidebarWidth, kvitui.Column(ui, kvitui.Px(0), inbox, archive))
}
```

*The rail, with and without its counts*

```go
func sidebarItemRail(ui *kvitui.UI) unison.Paneler {
    // The default: a rail is a strip of symbols, and the count stays behind
    // with the label.
    review := kvitui.NewSidebarItem(ui, "Review", "question")
    review.Count = 214
    plain := kvitui.NewSidebar(ui, review, kvitui.NewSidebarItem(ui, "Accounts", "bank"))
    plain.Collapsed = true

    // A rail that has to keep the backlog in front of the reader. The badge
    // moves onto the symbol's upper corner, and CountMax is raised past the
    // badge's default of 99 because the screen this points at states the
    // true number, and a badge reading "99+" beside it disagrees with it.
    backlog := kvitui.NewSidebarItem(ui, "Review", "question")
    backlog.Count, backlog.CountInRail, backlog.CountMax = 214, true, 999
    counted := kvitui.NewSidebar(ui, backlog, kvitui.NewSidebarItem(ui, "Accounts", "bank"))
    counted.Collapsed = true
    return kvitui.Row(ui, kvitui.SizeColumnGap, plain, counted)
}
```

*A picture in place of the symbol: an SVG and a PNG, beside a symbol, in the sidebar and the rail*

```go
func sidebarItemPictures(ui *kvitui.UI) unison.Paneler {
    // A place with a picture of its own: the picture stands where the symbol
    // stands, larger than the symbol or not, and the labels line up. The
    // symbol is what the item goes back to without one.
    places := func(collapsed bool) *kvitui.Sidebar {
        svg := kvitui.NewSidebarItem(ui, "An SVG picture", "folder")
        svg.SetLead(pictureLead(ui, svgPicture()))
        svg.Selected = true
        png := kvitui.NewSidebarItem(ui, "A PNG picture", "folder")
        png.SetLead(pictureLead(ui, pngPicture()))
        png.Count, png.CountInRail = 3, true
        sidebar := kvitui.NewSidebar(ui, svg, png, kvitui.NewSidebarItem(ui, "The folder symbol", "folder"))
        sidebar.Collapsed = collapsed
        return sidebar
    }
    return kvitui.Row(ui, kvitui.SizeColumnGap, places(false), places(true))
}
```

### KvitBreadcrumb

Where the reader is and the way back. The last crumb is the current place and is deliberately not a link; a long trail elides from the middle, keeping the section and the current place.

```go
func NewBreadcrumb(ui *UI, trail ...Crumb) *Breadcrumb
```

| Field | Type | |
|---|---|---|
| `Trail` | `[]Crumb` | Trail is the places from the root to the current one. |
| `MaximumVisible` | `int` | MaximumVisible is how many crumbs are drawn before the middle of the trail is replaced by "…"; 4 unless set. |
| `OnActivate` | `func(Crumb)` | OnActivate runs when a crumb before the current one is followed. |

Methods: `Shown`.

*A short trail and a long one*

```go
func breadcrumbTrails(ui *kvitui.UI) unison.Paneler {
    short := kvitui.NewBreadcrumb(ui,
        kvitui.Crumb{Label: "Projects", ID: "p"},
        kvitui.Crumb{Label: "kvit-ui", ID: "u"})
    long := kvitui.NewBreadcrumb(ui,
        kvitui.Crumb{Label: "Projects", ID: "p"}, kvitui.Crumb{Label: "kvit", ID: "k"},
        kvitui.Crumb{Label: "Wave 1", ID: "w"}, kvitui.Crumb{Label: "Tokens", ID: "t"},
        kvitui.Crumb{Label: "Theme", ID: "h"})
    return kvitui.Column(ui, kvitui.SizeSpace, short, long)
}
```

### KvitRegion

A body that takes the height left over and scrolls what does not fit. The scroll bar sits beside the content rather than over it, so nothing is ever hidden behind it. Around a card, `BarOverContent` lays the bar over the card's padding instead, so the card has the same width whether or not it scrolls. `FitContent` tells the layout around the region not to stretch it past its content, and `LeastHeight` not to squeeze it under a height.

```go
func NewRegion(ui *UI, content unison.Paneler) *Region
func NewSettingsPage(ui *UI, about *About, panes ...SettingsPane) *Region
```

| Field | Type | |
|---|---|---|
| `Padding` | `Measure` | Padding is the space inside the scrolled area, around the content; the view margin unless set, which is what a body directly inside a window wants. |
| `Horizontal` | `bool` | Horizontal lets the content be wider than the region and scroll sideways too. |
| `StripWhenScrolling` | `bool` | StripWhenScrolling keeps no strip for the vertical bar while all the content fits, so the content has the region's whole width until it scrolls: for a region that usually shows everything it holds, as a dialog's content does, whose layout should not change for a bar that is not there. |
| `BarOverContent` | `bool` | BarOverContent keeps no strip for the vertical bar at any time and lays the bar over the content's right edge while it scrolls, where the content's own padding has to leave it room, so the content has the region's whole width whether or not it scrolls. |
| `FitContent` | `bool` | FitContent makes the content's height at the width given, with the strip under it when the region is Horizontal, the largest height the region reports, so that a layout with room to spare does not stretch it past what it holds. |
| `LeastHeight` | `Measure` | LeastHeight is the smallest height the region reports, or the content's height when that is less, for a layout short of room; nil is none. |

Methods: `Position`, `ScrollTo`, `Scrolls`, `ViewHeight`.

*Scrolling a column of rows*

```go
func regionScrolling(ui *kvitui.UI) unison.Paneler {
    rows := make([]unison.Paneler, 12)
    for i := range rows {
        rows[i] = kvitui.NewSlimRow(ui, fmt.Sprintf("Row %d", i+1))
    }
    region := kvitui.NewRegion(ui, kvitui.Column(ui, kvitui.Px(0), rows...))
    return kvitui.Sized(ui, kvitui.Px(480), kvitui.Px(140), region)
}
```

*Around a card: as tall as the card, and in less room with the bar over its padding*

```go
func regionAroundCard(ui *kvitui.UI) unison.Paneler {
    // One card twice: with room for all of it, and in a height too short for
    // it. The bar lies over the card's own padding, so the card's words wrap
    // at the same places in both.
    question := func() *kvitui.Region {
        words := kvitui.NewLabel(ui, "The March statement is already here. Which of the two should the ledger keep?")
        words.Wrap = true
        answers := kvitui.NewRadioGroup(ui, "Statement to keep",
            kvitui.RadioOption{Value: "new", Label: "The new one", Detail: "Replace the 40 already here with its 42."},
            kvitui.RadioOption{Value: "old", Label: "The one already here"},
            kvitui.RadioOption{Value: "both", Label: "Both"})
        answers.Current = "new"
        card := kvitui.NewCard(ui, kvitui.Column(ui, kvitui.SizeSpace, words, answers))
        card.Padding = kvitui.SizeViewMargin // room for the bar in every look
        region := kvitui.NewRegion(ui, card)
        region.Padding = kvitui.Px(0)
        region.BarOverContent = true
        region.FitContent = true
        region.LeastHeight = kvitui.Px(96)
        return region
    }
    whole := kvitui.Width(ui, kvitui.Px(300), question())
    short := kvitui.Sized(ui, kvitui.Px(300), kvitui.Px(120), question())
    short.SetLayoutData(&unison.FlexLayoutData{VAlign: align.Start})
    return kvitui.Row(ui, kvitui.SizeColumnGap, whole, short)
}
```

### KvitViewHead

The strip at the top of a view: what the view is, how much is in it, and the controls that act on all of it.

```go
func NewViewHead(ui *UI, title string, controls ...unison.Paneler) *ViewHead
```

| Field | Type | |
|---|---|---|
| `Title` | `string` | Title names the view, and is the heading a screen reader announces. |
| `Count` | `int` | Count is how many things the view holds; below zero shows no count. |
| `Counted` | `string` | Counted is the word for one of the things counted, "item" unless set. |
| `CountedPlural` | `string` | CountedPlural is the word for several; "" adds an s to Counted. |
| `Subtitle` | `string` | Subtitle is a sentence under the title. |
| `Padding` | `Measure` | Padding is how far the content sits in from the left and right edges of the region the head belongs to; the view margin unless set. |

Methods: `CountPhrase`.

*Title, count and controls*

```go
func viewHeadWithControls(ui *kvitui.UI) unison.Paneler {
    search := kvitui.NewSearchField(ui)
    search.Placeholder = "Search transactions"
    head := kvitui.NewViewHead(ui, "Transactions", kvitui.Width(ui, kvitui.Px(180), search), kvitui.NewButton(ui, "Export"))
    head.Count, head.Counted = 1284, "transaction"
    head.Subtitle = "Everything since the account was opened"
    return kvitui.FullWidth(head)
}
```

### KvitStatusBar

The strip along the bottom: what is happening on the left, standing facts on the right. Facts come in three shapes — plain strings, named groups whose facts open what they name, and whole controls at the end. What the bar has no room for goes into a menu behind a control saying how many there are, rather than being cut off the end of the list. `GroupsFirst` puts the groups before the activity, for a bar whose left end is the list of what is waiting. A fact may have a mark the application draws in place of its symbol (`StatusFact.Mark`).

```go
func NewStatusBar(ui *UI, controls ...unison.Paneler) *StatusBar
```

| Field | Type | |
|---|---|---|
| `Activity` | `string` | Activity says what is happening now; "" leaves the left blank, which is the resting state. |
| `Facts` | `[]string` | Facts are the standing facts, at the right, separated by dots. |
| `Groups` | `[]StatusGroup` | Groups are the facts that do something. |
| `GroupsFirst` | `bool` | GroupsFirst puts the groups at the left, before the activity, for a bar whose left end is the list of what is waiting rather than a sentence about what is running. |
| `OnFact` | `func(group, fact int)` | OnFact runs when a fact is pressed, on the bar or in the menu, with the index of its group and its index in the group. |

Methods: `Shown`.

*Working, with two facts*

```go
func statusBarWorking(ui *kvitui.UI) unison.Paneler {
    bar := kvitui.NewStatusBar(ui)
    bar.Activity = "Reindexing 4 of 26 projects"
    bar.Facts = []string{"1,284 notes", "last synced 14:02"}
    return kvitui.FullWidth(bar)
}
```

*Grouped facts that open what they name*

```go
func statusBarGroups(ui *kvitui.UI) unison.Paneler {
    // Each fact is a control: it takes tab focus, says its own name to a
    // screen reader and answers Return and Space. The bar keeps none of the
    // caller's state: it is handed words and hands back which one was
    // pressed.
    bar := kvitui.NewStatusBar(ui)
    bar.Activity = "Indexing 4 of 26 working copies"
    bar.Groups = []kvitui.StatusGroup{
        {Label: "Waiting on you", Facts: []kvitui.StatusFact{
            {Text: "3 reviews", Symbol: "question"}, {Text: "1 conflict", Symbol: "warning"}}},
        {Label: "Running", Facts: []kvitui.StatusFact{{Text: "2 agents", Symbol: "robot"}}},
    }
    bar.OnFact = func(group, fact int) {
        bar.Activity = fmt.Sprintf("Pressed fact %d of group %d", fact, group)
        bar.MarkForLayoutAndRedraw()
    }
    return kvitui.FullWidth(bar)
}
```

*Narrow: what does not fit is in the menu, not gone*

```go
func statusBarNarrow(ui *kvitui.UI) unison.Paneler {
    // The same two groups in a bar too narrow for them. The groups that fit
    // are drawn left to right; the rest are behind the count of what is not
    // there, which is a link: Tab reaches it, Return opens the menu, and the
    // arrow keys move through it. Nothing is dropped, and nothing is silent
    // about it.
    narrow := kvitui.NewStatusBar(ui)
    narrow.Activity = "Indexing"
    narrow.Groups = []kvitui.StatusGroup{
        {Label: "Waiting on you", Facts: []kvitui.StatusFact{
            {Text: "3 reviews", Symbol: "question"}, {Text: "1 conflict", Symbol: "warning"}}},
        {Label: "Running", Facts: []kvitui.StatusFact{{Text: "2 agents", Symbol: "robot"}}},
    }
    // The resting height is unchanged: a bar holding only text is as tall as
    // the text, and only a control in the slot at the end makes it grow.
    plain := kvitui.NewStatusBar(ui)
    plain.Facts = []string{"1,284 notes", "last synced 14:02"}
    return kvitui.Column(ui, kvitui.SizeColumnGap,
        kvitui.Width(ui, kvitui.Px(420), narrow), kvitui.Width(ui, kvitui.Px(320), plain))
}
```

*Groups first, for a bar whose left end is the work*

```go
func statusBarGroupsFirst(ui *kvitui.UI) unison.Paneler {
    // A bar whose left end is the work rather than a sentence about it: what
    // is waiting and what is running, each item something to press, with
    // the standing facts at the right. GroupsFirst is the whole of the
    // difference.
    bar := kvitui.NewStatusBar(ui)
    bar.GroupsFirst = true
    bar.Activity = "Fetching origin"
    bar.Groups = []kvitui.StatusGroup{
        {Label: "Waiting on you", Facts: []kvitui.StatusFact{
            {Text: "3 reviews", Symbol: "question"}, {Text: "1 conflict", Symbol: "warning"}}},
        {Label: "Running", Facts: []kvitui.StatusFact{{Text: "2 agents", Symbol: "robot"}}},
    }
    bar.Facts = []string{"7 changes", "main, 2 ahead"}
    return kvitui.FullWidth(bar)
}
```

*Facts with marks the application draws*

```go
func statusBarMarks(ui *kvitui.UI) unison.Paneler {
    // An application with marks of its own for what waits and what runs
    // hands the bar one panel per fact, drawn where the symbol would be. It
    // is part of the fact's link: pressing it follows the fact, and hover
    // over it is hover over the link.
    mark := func(ink kvitui.Ink, label string) *kvitui.Dot {
        d := kvitui.NewDot(ui)
        d.Ink, d.Label, d.Size = ink, label, kvitui.SizeIconSizeSmall
        return d
    }
    bar := kvitui.NewStatusBar(ui)
    bar.GroupsFirst = true
    bar.Groups = []kvitui.StatusGroup{
        {Facts: []kvitui.StatusFact{{Text: "Scout", Mark: mark(kvitui.InkAccent, "Waiting")}}},
        {Facts: []kvitui.StatusFact{{Text: "Verify", Mark: mark(kvitui.InkSuccess, "Running")}}},
    }
    bar.Facts = []string{"7 changes", "main, 2 ahead"}
    return kvitui.FullWidth(bar)
}
```

### KvitWindow

The application shell: header, optional sidebar, body and status bar, with the sidebar collapsing to its rail below the laptop breakpoint and opening over the body while the pointer rests on it. `Busy` shows the busy pointer, the arrow with a small ring, over the window while short work that nothing else shows goes on, on Windows and Linux and not while a KvitProgress or KvitProgressRing is in the window (FDB-2). Not shown here because it is a window; see the code sample.

```go
func NewWindow(ui *UI, title string) (*Window, error)
```

| Field | Type | |
|---|---|---|
| `SidebarVisible` | `bool` | SidebarVisible false hides the sidebar entirely, which is a reader's choice, where a collapsed one is the window being narrow. |
| `SidebarExpandsOnHover` | `bool` | SidebarExpandsOnHover opens the rail while the pointer rests on it or the keyboard is inside it; on unless an application has a reason. |
| `AllowClose` | `func() bool` | AllowClose, when set, is asked before the window closes, by its close button, Close, Exit or Quit: true lets it close, false keeps it open, as when the reader cancels the question about unsaved changes. |
| `OnKeyDown` | `func(key unison.KeyCode, mods mod.Modifiers, repeat bool) bool` | OnKeyDown is offered every key press before the focused control, for the application's own shortcuts; true says it used the key. |
| `OnFocusHidden` | `func(hidden *unison.Panel)` | OnFocusHidden, when set, is given the panel that has the keyboard once it is hidden, or a panel it is in is, for the application to give the keyboard to another control; unison leaves it where it was, and typing can still go there. |

Methods: `AccessKeys`, `AddCommands`, `Busy`, `Commands`, `DocumentTitle`, `Edited`, `FitToScreen`, `FullScreenCommand`, `FullScreen`, `MenuBar`, `Narrow`, `OffSurface`, `Popups`, `RememberFrame`, `SetBody`, `SetDocument`, `SetEdited`, `SetFullScreen`, `SetHeader`, `SetMenuBar`, `SetSidebar`, `SetStatusBar`, `SettingsView`, `Show`, `Showing`, `ShownMenus`, `ShowsAccessKeys`, `SidebarCollapsed`, `SidebarExpanded`, `SidebarNarrow`, `UI`.

*The whole shell*

```go
func windowShell(ui *kvitui.UI) unison.Paneler {
    // Source only: a window has no place inside another window, so this is
    // the one page that shows a sample without drawing it. The gallery's
    // tests build and run it like every other sample.
    window, err := kvitui.NewWindow(ui, "ledger")
    if err != nil {
        return nil
    }
    accounts := kvitui.NewTab(ui, "Accounts")
    accounts.Selected = true
    window.SetHeader(kvitui.NewHeader(ui, "kvit",
        kvitui.Row(ui, kvitui.SizeSpace, accounts, kvitui.NewTab(ui, "Budget"))))

    // The window says when it is narrow, and a Sidebar in it is drawn as a
    // rail when it is.
    everyday := kvitui.NewSidebarItem(ui, "Everyday", "wallet")
    everyday.Selected = true
    window.SetSidebar(kvitui.NewSidebar(ui, everyday,
        kvitui.NewSidebarItem(ui, "Savings", "bank"), kvitui.NewSidebarItem(ui, "Budget", "chart-line")))

    window.SetBody(kvitui.NewRegion(ui, kvitui.Column(ui, kvitui.Px(0),
        kvitui.NewSlimRow(ui, "Checking"), kvitui.NewSlimRow(ui, "Joint checking"), kvitui.NewSlimRow(ui, "Emergency fund"))))

    status := kvitui.NewStatusBar(ui)
    status.Activity = "Matching 4 of 26 statements"
    status.Facts = []string{"1,284 transactions", "last synced 14:02"}
    window.SetStatusBar(status)
    window.ToFront()
    return nil
}
```

*A document's title, its unsaved mark, and where it was left*

```go
func windowDocument(ui *kvitui.UI) unison.Paneler {
    // Source only, as every window is. The title is the document and the
    // app on Windows and Linux, with an asterisk while there are unsaved
    // changes, and the document alone on a Mac; AllowClose asks before the
    // window closes; RememberFrame puts it back where it was left.
    ui.AppName = "Ledger"
    window, err := kvitui.NewWindow(ui, "")
    if err != nil {
        return nil
    }
    window.SetDocument("May budget")
    window.SetEdited(true)
    window.AllowClose = func() bool { return true }
    window.RememberFrame("window.budget")
    window.SetBody(kvitui.NewRegion(ui, kvitui.NewSlimRow(ui, "Groceries")))
    window.ToFront()
    return nil
}
```

*The busy pointer while short work goes on*

```go
func windowBusy(ui *kvitui.UI) unison.Paneler {
    // Source only, as every window is. Short work that nothing else shows,
    // one to five seconds, turns the arrow into the busy arrow until it
    // ends; longer work shows a Progress instead. Here two seconds stand in
    // for the work.
    window, err := kvitui.NewWindow(ui, "")
    if err != nil {
        return nil
    }
    done := window.Busy()
    unison.InvokeTaskAfter(done, 2*time.Second)
    return nil
}
```

### KvitHistory

The reader's way back through the places they went in a window. The app says which moves are steps; Back, at the top leading corner, is disabled with nowhere to go, and answers Alt+Left on Windows and Linux and Cmd-[ on a Mac.

```go
func NewHistory(ui *UI, start any, onGo func(place any)) *History
```

| Field | Type | |
|---|---|---|
| `OnGo` | `func(place any)` | OnGo shows a place the reader went back to. |

Methods: `Back`, `CanGoBack`, `Command`, `Current`, `Visit`.

*Back beside three places*

```go
func historyBack(ui *kvitui.UI) unison.Paneler {
    var tabs []*kvitui.Tab
    var h *kvitui.History
    show := func(place any) {
        for _, t := range tabs {
            t.Selected = t.Text == place
            t.MarkForRedraw()
        }
    }
    h = kvitui.NewHistory(ui, "Accounts", show)
    for _, name := range []string{"Accounts", "Budgets", "Reports"} {
        t := kvitui.NewTab(ui, name)
        t.Selected = name == "Accounts"
        t.OnClick = func() {
            h.Visit(name)
            show(name)
        }
        tabs = append(tabs, t)
    }
    row := []unison.Paneler{kvitui.NewBackButton(ui, h)}
    for _, t := range tabs {
        row = append(row, t)
    }
    return kvitui.Row(ui, kvitui.SizeSpace, row...)
}
```

### KvitPages

One page at a time, showing which way the reader went when it changes. `Deeper` brings a page further in from the right, `Back` brings the page before it from the left, and `Replace` changes the page at once, for one beside it, such as another tab's. Keep what is the same on both pages, such as a header or a sidebar, outside it, so that it stays still, and put a scrolling region inside each page. Call `Deeper` beside a `History`'s `Visit`, and `Back` in its `OnGo`. The new page has the pointer and the keyboard from the start; give it the keyboard focus as after any change of page. With reduced motion the change appears at once.

```go
func NewPages(ui *UI, page unison.Paneler) *Pages
```

Methods: `Back`, `Deeper`, `Page`, `Replace`.

*Open a trip, then go back*

```go
func pagesTrips(ui *kvitui.UI) unison.Paneler {
    trips := []struct{ name, detail string }{
        {"Lisbon", "Four nights in May. The train tickets are booked."},
        {"Oslo", "A weekend in June. The hotel is not chosen yet."},
        {"Vienna", "Two concerts in October."},
    }
    // The title and Back are above the pages, so they stay still.
    title := kvitui.NewLabel(ui, "Trips")
    title.Role = kvitui.RoleTitle
    var pages *kvitui.Pages
    var history *kvitui.History
    list := kvitui.Stack(ui, kvitui.Px(0))
    history = kvitui.NewHistory(ui, "Trips", func(any) {
        title.SetText("Trips")
        pages.Back(list)
    })
    for _, trip := range trips {
        row := kvitui.NewSlimRow(ui, trip.name)
        row.Interactive, row.OpensLabel = true, "Show trip"
        row.OnActivate = func() {
            history.Visit(trip.name)
            title.SetText(trip.name)
            detail := kvitui.NewLabel(ui, trip.detail)
            detail.Wrap = true
            pages.Deeper(detail)
        }
        list.AddChild(row)
    }
    pages = kvitui.NewPages(ui, list)
    return kvitui.Width(ui, kvitui.Px(360), kvitui.Stack(ui, kvitui.SizeSpace,
        kvitui.Row(ui, kvitui.SizeSpace, kvitui.NewBackButton(ui, history), title),
        kvitui.Height(ui, kvitui.Px(110), pages)))
}
```

### KvitSectionHeading

A heading for a group of rows. The name starts in the same place whether the group opens or stays fixed. When the group opens, the chevron after its name points down. The count and its noun appear on the right. Use `CountText` for a written count beside the name or `CountParts` to give each part its own ink. If the count cannot fit in full, the tooltip and screen reader still give the whole count. `SetControls` puts the app's buttons and status marks after the count, before the group action or at the right edge. Tab visits the controls in the order given, then the action. `ActionSymbol` draws the action as a symbol and keeps its words as the button's name and tooltip. `ActionExplanation` says what the action does. Use `ActionUnavailableReason` to disable the action and explain why in the tooltip and to a screen reader. A collapsible heading joins the tab order and opens on Space. Its controls and action run independently. `SetLead` places a picture before the name. Pressing it presses the heading, and a screen reader hears the name alone.

```go
func NewSectionHeading(ui *UI, label string) *SectionHeading
```

| Field | Type | |
|---|---|---|
| `Text` | `string` | Text names the group. |
| `Count` | `int` | Count is how many rows the group holds; below zero draws none. |
| `Counted` | `string` | Counted is the word for one of them; "" leaves the number bare. |
| `CountedPlural` | `string` | CountedPlural is the word for several; "" adds an s to Counted. |
| `CountText` | `string` | CountText is a count the caller has already written out, for a count that is not a number, such as "1 · +0 −0". |
| `CountParts` | `[]CountPart` | CountParts is a written count in inks of its own, such as the "+5" and "−0" of "+5 −0". |
| `Kind` | `string` | Kind says what sort of thing the group holds, beside the name. |
| `Action` | `string` | Action is the hoisted action's words; "" for none. |
| `ActionSymbol` | `string` | ActionSymbol draws the action as a symbol, keeping its words as the button's name and tooltip, for an action a symbol can carry. |
| `ActionExplanation` | `string` | ActionExplanation says in a sentence what running the action does. |
| `ActionUnavailableReason` | `string` | ActionUnavailableReason says why the action cannot be taken now; "" means it can. |
| `Strong` | `bool` | Strong draws the name bold and the rule above in the strong border colour. |
| `Collapsible` | `bool` | Collapsible lets the heading open and close its group. |
| `Expanded` | `bool` | Expanded is whether the group is open. |
| `OnToggle` | `func(expanded bool)` | OnToggle runs after the heading opened or closed, with the new state. |
| `OnAction` | `func()` | OnAction runs when the hoisted action is taken. |

Methods: `CountPhrase`, `Focus`, `Hovered`, `KeyboardFocus`, `Lead`, `Pressed`, `SetControls`, `SetLead`, `SetTooltip`, `TooltipWords`.

*Collapsible, counted, with an action*

```go
func sectionHeadingForms(ui *kvitui.UI) unison.Paneler {
    mine := kvitui.NewSectionHeading(ui, "Waiting on me")
    mine.Counted, mine.Count = "project", 4
    mine.Action, mine.Collapsible = "Hand all to an agent", true
    // A group of one is still counted. The count is drawn wherever the
    // caller gives one, so it does not come and go as the group changes size.
    sams := kvitui.NewSectionHeading(ui, "Waiting on Sam")
    sams.Counted, sams.Count = "project", 1
    archived := kvitui.NewSectionHeading(ui, "Archived")
    archived.Kind = "closed last quarter"
    archived.Collapsible, archived.Expanded, archived.Strong = true, false, true
    return kvitui.FullWidth(kvitui.Column(ui, kvitui.SizeSpace, mine, sams, archived))
}
```

*A picture before the name: an SVG and a PNG*

```go
func sectionHeadingPictures(ui *kvitui.UI) unison.Paneler {
    // Each picture comes before the name, even on a fixed heading.
    // Pressing the picture opens and closes the group, as pressing the bar
    // does, and a screen reader hears the name alone.
    svg := kvitui.NewSectionHeading(ui, "An SVG picture")
    svg.Counted, svg.Count, svg.Collapsible = "decision", 4, true
    svg.SetLead(pictureLead(ui, svgPicture()))
    png := kvitui.NewSectionHeading(ui, "A PNG picture")
    png.Counted, png.Count, png.Collapsible, png.Expanded = "decision", 1, true, false
    png.SetLead(pictureLead(ui, pngPicture()))
    fixed := kvitui.NewSectionHeading(ui, "A picture, and no chevron")
    fixed.SetLead(pictureLead(ui, pngPicture()))
    return kvitui.FullWidth(kvitui.Column(ui, kvitui.SizeSpace, svg, png, fixed))
}
```

*Reached by tab, opened by Return*

```go
func sectionHeadingKeyboard(ui *kvitui.UI) unison.Paneler {
    // The ring says the heading has the keyboard; Return, Enter and Space
    // open and close it. The action beside it is a Link, which takes its own
    // keys, so tabbing on to it and pressing Space runs the action and leaves
    // the group where it was.
    mine := kvitui.NewSectionHeading(ui, "Waiting on me")
    mine.Counted, mine.Count = "project", 4
    mine.Action, mine.Collapsible = "Hand all to an agent", true
    mine.Focus()
    archived := kvitui.NewSectionHeading(ui, "Archived")
    archived.Kind = "closed last quarter"
    archived.Collapsible, archived.Expanded = true, false
    return kvitui.FullWidth(kvitui.Column(ui, kvitui.SizeSpace, mine, archived))
}
```

*A written count, and an action drawn as a symbol*

```go
func sectionHeadingWrittenCount(ui *kvitui.UI) unison.Paneler {
    // Some counts are not numbers. A Changes heading reads "1 · +0 −0": one
    // changed file, and the lines added and removed across it, which the
    // service hands over already written and which no integer expresses.
    // CountText is drawn exactly as given, beside the name rather than at the
    // right end where a number goes.
    //
    // ActionSymbol draws the hoisted action as a symbol. The words stay in
    // Action and become the button's accessible name and its tooltip.
    changes := kvitui.NewSectionHeading(ui, "Changes")
    changes.CountText, changes.Collapsible = "1 · +0 −0", true
    changes.Action, changes.ActionSymbol = "Open diff", "diff"
    agents := kvitui.NewSectionHeading(ui, "Agents")
    agents.CountText, agents.Collapsible = "2 running", true
    agents.Action, agents.ActionSymbol = "Start agent", "plus"
    terminal := kvitui.NewSectionHeading(ui, "Terminal")
    terminal.Action, terminal.ActionSymbol = "Open terminal", "terminal"
    return kvitui.FullWidth(kvitui.Column(ui, kvitui.SizeSpace, changes, agents, terminal))
}
```

*A count in parts, a status mark and a button before the action*

```go
func sectionHeadingCountParts(ui *kvitui.UI) unison.Paneler {
    // The heading shows the count beside the name when it fits in full.
    // A screen reader reads the parts together even when the bar is narrow.
    changes := kvitui.NewSectionHeading(ui, "Changes")
    changes.CountParts = []kvitui.CountPart{
        {Text: "3 · "},
        {Text: "+128", Ink: kvitui.InkAddedText},
        {Text: " "},
        {Text: "−24", Ink: kvitui.InkRemovedText},
    }
    changes.Collapsible = true
    changes.Action, changes.ActionSymbol = "Open diff", "diff"
    // Tab reaches the folder button before Open diff. The dot and the
    // button both take their space out of the room for the name and count.
    checking := kvitui.NewDot(ui)
    checking.Label = "Checking files"
    group := kvitui.NewIconButton(ui, "folder", "Group by folder")
    group.Checkable, group.Dense, group.Size = true, true, kvitui.Px(20)
    changes.SetControls(checking, group)
    added := kvitui.NewSectionHeading(ui, "Only added")
    added.CountParts = []kvitui.CountPart{
        {Text: "+5", Ink: kvitui.InkAddedText},
        {Text: " "},
        {Text: "−0"},
    }
    added.Kind = "one file"
    return kvitui.FullWidth(kvitui.Column(ui, kvitui.SizeSpace, changes, added))
}
```

*What the action does, in a sentence*

```go
func sectionHeadingExplanation(ui *kvitui.UI) unison.Paneler {
    // ActionExplanation is the sentence beside the action's name, on the
    // action rather than on the heading: a heading is not something a reader
    // presses. Hover either action, or tab to it, to read it; it is the
    // accessible description too.
    agents := kvitui.NewSectionHeading(ui, "Agents")
    agents.CountText, agents.Collapsible = "2 running", true
    agents.Action, agents.ActionSymbol = "Start agent", "plus"
    agents.ActionExplanation = "Create an agent at this project’s root."
    changes := kvitui.NewSectionHeading(ui, "Changes")
    changes.CountText, changes.Collapsible = "1 · +0 −0", true
    changes.Action = "Review all"
    changes.ActionExplanation = "Open every changed file as one diff."
    return kvitui.FullWidth(kvitui.Column(ui, kvitui.SizeSpace, agents, changes))
}
```

*An action that cannot be taken now, and why*

```go
func sectionHeadingUnavailable(ui *kvitui.UI) unison.Paneler {
    // An action that cannot be taken now stays where it is, drawn disabled,
    // and ActionUnavailableReason says why. Hover the symbol for its words
    // with the reason under them; hover the words for the reason alone, since
    // a tooltip does not repeat what is already on screen. A screen reader
    // hears the reason as the action's description. A press or a key on the
    // action does nothing, and the heading still opens and closes.
    terminal := kvitui.NewSectionHeading(ui, "Terminal")
    terminal.Collapsible = true
    terminal.Action, terminal.ActionSymbol = "Open terminal", "terminal"
    terminal.ActionUnavailableReason = "A Push of Notes into main is running"
    changes := kvitui.NewSectionHeading(ui, "Changes")
    changes.CountText, changes.Collapsible = "0 · +0 −0", true
    changes.Action = "Review all"
    changes.ActionUnavailableReason = "Nothing has changed since main"
    return kvitui.FullWidth(kvitui.Column(ui, kvitui.SizeSpace, terminal, changes))
}
```

### KvitRow

A list row at one of four heights, chosen by what the row carries rather than by how many rows a view wants to fit. Hover and keyboard focus are separate marks, because they are different rows. A row that does something when it is pressed says so first: the hover tint, the press and the chevron at its trailing edge all follow `Interactive`. A row that needs another size says so with `Height`, `FitContent`, `FitRoom`, `FitAtLeastForm` and `Margins`, and places its parts through the `Leading`, `Title`, `Subtitle` and `Trailing` slots, a layout of its own in `Arrange`, or a `Place` function. `Bar`, `Radius`, `RingAtEdge`, `RingHalfIn`, `RingOnAnyFocus`, `RingKeptOnPress`, `FocusRequestEndsOnBlur`, `NoHoverTint` and `NoHoverTintDisabled` change its marks. The hover tint covers its words, and goes while the pointer is on a button or another part with a press of its own. `HoverWhole` makes `Hovered` and `OnHover`, which reports a change, count the pointer on anything inside it, and `HoverYields` gives up the hover over a part with a hover of its own; `PressOn`, `AnyButton` and `NoFocusOnPress` say what a press does, `NoShiftActivate` leaves Return, Enter and Space pressed with Shift to what the row sits in, and `OnDoubleClick`, `OnPress`, `OnDrag`, `OnRelease`, `OnKeyDown`, `OnKey`, `OnFocus` and `OnBlur` are hooks for what a list does beyond this. `Description`, `Level`, `Expandable` and `Expanded` go to screen readers, for a tree's rows.

*Pressable and static*

```go
func rowPressableAndStatic(ui *kvitui.UI) unison.Paneler {
    // A row that opens something is reachable by the keyboard, and takes the
    // hover tint, the press and the chevron with it.
    opens := kvitui.NewListRow(ui, kvitui.Centred(kvitui.NewLabel(ui, "opens the record")))
    opens.Interactive, opens.Label = true, "Groceries"
    // A field name beside its value declares nothing, draws no hover tint and
    // answers no press.
    static := kvitui.NewListRow(ui, kvitui.Centred(kvitui.NewLabel(ui, "layout only")))
    static.Label = "Amount"
    return kvitui.FullWidth(kvitui.Column(ui, kvitui.Px(0), opens, static))
}
```

*Opened from the keyboard, without opening it twice*

```go
func rowFromTheKeyboard(ui *kvitui.UI) unison.Paneler {
    // Tab reaches this row, the ring says which row the keyboard is on, and
    // Return, Enter or Space opens it. A screen reader's press action does
    // the same one thing.
    groceries := kvitui.NewListRow(ui, kvitui.NewLabel(ui, "keyboard focus — Return opens it"))
    groceries.Form, groceries.Interactive, groceries.Label = kvitui.RowSub, true, "Groceries"
    groceries.Focus()
    // A row is usually a container, and the key may be meant for something
    // inside it. The row answers only while the row itself has the keyboard,
    // so Space on this button presses the button and leaves the record shut.
    split := kvitui.NewButton(ui, "Split")
    split.Form = kvitui.ButtonQuiet
    rent := kvitui.NewListRow(ui, kvitui.FullWidth(kvitui.NewLabel(ui, "the button takes its own Space")), split)
    rent.Form, rent.Interactive, rent.Label = kvitui.RowSub, true, "Rent"
    return kvitui.FullWidth(kvitui.Column(ui, kvitui.Px(0), groceries, rent))
}
```

*The four heights, and the three states*

```go
func rowHeights(ui *kvitui.UI) unison.Paneler {
    row := func(form kvitui.RowForm, label, note string) *kvitui.ListRow {
        r := kvitui.NewListRow(ui, kvitui.Centred(kvitui.NewLabel(ui, note)))
        r.Form, r.Label = form, label
        return r
    }
    slim := row(kvitui.RowSlim, "Slim", "slim — 30, selected")
    slim.Selected = true
    compact := row(kvitui.RowCompact, "Compact", "compact — 24, keyboard focus")
    compact.Current = true
    return kvitui.FullWidth(kvitui.Column(ui, kvitui.Px(0),
        row(kvitui.RowFull, "Full", "full — 56"), row(kvitui.RowSub, "Sub", "sub — 48"), slim, compact))
}
```

*Slots, in a row as tall as its two lines*

```go
func rowSlots(ui *kvitui.UI) unison.Paneler {
    row := func(symbol, name, about, when string) *kvitui.ListRow {
        title := kvitui.NewLabel(ui, name)
        title.Role = kvitui.RoleStrong
        subtitle := kvitui.NewLabel(ui, about)
        subtitle.Role, subtitle.Ink = kvitui.RoleSmall, kvitui.InkTextMuted
        trailing := kvitui.NewLabel(ui, when)
        trailing.Role, trailing.Ink = kvitui.RoleSmall, kvitui.InkTextMuted
        r := kvitui.NewListRow(ui)
        r.Leading, r.Title, r.Subtitle, r.Trailing = kvitui.NewIcon(ui, symbol), title, subtitle, trailing
        r.Label, r.Interactive, r.NoOpensMark = name+", "+about, true, true
        // As tall as the two lines, inside margins of its own.
        r.FitContent, r.Margins = true, kvitui.Insets(ui, kvitui.SizeSpaceNear, kvitui.SizeSpace, kvitui.SizeSpaceNear, kvitui.SizeSpace)
        return r
    }
    return kvitui.Width(ui, kvitui.Px(380), kvitui.Stack(ui, nil,
        row("folder", "Ledger", "Reconcile March against the statement", "2 min ago"),
        row("folder", "Website", "Waiting on you: approve the new header", "Yesterday")))
}
```

*A selection bar, rounded tints, and the ring at the edge or half its width in*

```go
func rowBarAndRing(ui *kvitui.UI) unison.Paneler {
    row := func(words string) *kvitui.ListRow {
        r := kvitui.NewListRow(ui, kvitui.NewLabel(ui, words))
        r.Label, r.Interactive, r.NoOpensMark, r.Rule = words, true, true, false
        r.Margins = kvitui.Insets(ui, nil, kvitui.SizeSpace, nil, kvitui.SizeSpace)
        return r
    }
    // Selection said twice, with a bar as well as a tint; rounded tints; and
    // the cursor's ring at the row's edge.
    barred := row("Selected, with a bar down its edge")
    barred.Bar, barred.Selected = kvitui.Px(3), true
    round := row("Selected, with rounded corners")
    round.Radius, round.Selected = kvitui.SizeRadiusControl, true
    edge := row("The cursor's ring at the row's edge")
    edge.RingAtEdge, edge.Radius, edge.Current = true, kvitui.SizeRadiusControl, true
    half := row("The cursor's ring half its width in")
    half.RingHalfIn, half.Current = true, true
    return kvitui.Width(ui, kvitui.Px(380), kvitui.Stack(ui, kvitui.SizeSpaceTight, barred, round, edge, half))
}
```

*Hovered over its own words, and saying so*

```go
func rowHoveredWhole(ui *kvitui.UI) unison.Paneler {
    said := kvitui.NewLabel(ui, "Move the pointer over the row's words")
    said.Ink = kvitui.InkTextMuted
    name := kvitui.NewLabel(ui, "A row full of words stays tinted over them")
    r := kvitui.NewListRow(ui, kvitui.FullWidth(name), kvitui.NewIcon(ui, "folder"))
    r.Label, r.Interactive, r.NoOpensMark, r.HoverWhole = name.Text, true, true, true
    r.OnHover = func(over bool) {
        if over {
            said.SetText("The pointer is on the row")
        } else {
            said.SetText("The pointer has left the row")
        }
    }
    return kvitui.Width(ui, kvitui.Px(380), kvitui.Stack(ui, kvitui.SizeSpaceTight, r, said))
}
```

### KvitSlimRow

The row a reader sees most: a name, what it is, one phrase about it and one figure, right aligned, in that order on every screen.

```go
func NewSlimRow(ui *UI, name string) *SlimRow
```

| Field | Type | |
|---|---|---|
| `ListRow` | embedded | Everything a ListRow has. |
| `Name` | `string` | Name is what the row is about. |
| `Kind` | `string` | Kind says what sort of thing it is, where the name does not. |
| `Phrase` | `string` | Phrase says one thing about its state, muted, because it is context rather than identity. |
| `Figure` | `string` | Figure is the number at the right, as the caller formatted it. |
| `Unit` | `string` | Unit follows the figure. |
| `Measured` | `bool` | Measured is false for a value nobody measured, drawn as "—". |
| `Symbol` | `string` | Symbol is an optional meaning name drawn before the name. |

Methods: `Focus`, `Hovered`, `KeyboardFocus`, `Pressed`, `SetTooltip`, `TooltipWords`.

*Measured and unmeasured*

```go
func slimRowMeasured(ui *kvitui.UI) unison.Paneler {
    library := kvitui.NewSlimRow(ui, "kvit-ui")
    library.Symbol, library.Kind, library.Phrase = "folder", "library", "waiting on review"
    library.Figure, library.Unit = "3.5", "d"
    app := kvitui.NewSlimRow(ui, "ledger")
    app.Symbol, app.Kind, app.Phrase = "folder", "application", "not started"
    app.Measured = false
    return kvitui.FullWidth(kvitui.Column(ui, kvitui.Px(0), library, app))
}
```

### KvitCard

A bounded block of content on a surface. An interactive card takes the control-boundary token, the hover tint and the chevron a pressable row carries, so a card that responds to a click looks like it will before it is clicked.

```go
func NewCard(ui *UI, content ...unison.Paneler) *Card
```

| Field | Type | |
|---|---|---|
| `Interactive` | `bool` | Interactive makes the card something to press. |
| `NoOpensMark` | `bool` | NoOpensMark leaves the chevron off a pressable card whose ways in are the rows inside it, so each row carries its own. |
| `OpensLabel` | `string` | OpensLabel says in words what pressing the card opens: the tooltip on the chevron, and the card's accessible description. |
| `Selected` | `bool` | Selected marks a chosen card. |
| `Label` | `string` | Label is what a screen reader calls the card; the words it holds unless set. |
| `Padding` | `Measure` | Padding is the space inside the edge; the loose space unless set. |
| `OnActivate` | `func()` | OnActivate runs when a pressable card is pressed. |

Methods: `Focus`, `Hovered`, `KeyboardFocus`, `Pressed`, `SetTooltip`, `TooltipWords`.

*Static and interactive*

```go
func cardForms(ui *kvitui.UI) unison.Paneler {
    interactive := kvitui.NewCard(ui, kvitui.NewLabel(ui, "Interactive"))
    interactive.Interactive = true
    selected := kvitui.NewCard(ui, kvitui.NewLabel(ui, "Selected"))
    selected.Selected = true
    return kvitui.Row(ui, kvitui.SizeColumnGap, kvitui.NewCard(ui, kvitui.NewLabel(ui, "A card")), interactive, selected)
}
```

### KvitPanel

A region of the window with its own ground: a sidebar, a toolbar strip. Structural, where a card is content — which is why it has no radius.

```go
func NewPanel(ui *UI) *Panel
```

| Field | Type | |
|---|---|---|
| `RuleTop` | `bool` | RuleTop, RuleBottom, RuleLeft and RuleRight draw a hairline along that edge. |
| `RuleBottom` | `bool` | RuleTop, RuleBottom, RuleLeft and RuleRight draw a hairline along that edge. |
| `RuleLeft` | `bool` | RuleTop, RuleBottom, RuleLeft and RuleRight draw a hairline along that edge. |
| `RuleRight` | `bool` | RuleTop, RuleBottom, RuleLeft and RuleRight draw a hairline along that edge. |

*With rules on two edges*

```go
func panelWithRules(ui *kvitui.UI) unison.Paneler {
    p := kvitui.NewPanel(ui)
    p.RuleTop, p.RuleBottom = true, true
    label := kvitui.NewLabel(ui, "A panel")
    label.SetLayoutData(&unison.FlexLayoutData{HAlign: align.Middle, VAlign: align.Middle, HGrab: true, VGrab: true})
    p.AddChild(label)
    p.SetLayout(kvitui.AtLeast(ui, kvitui.Px(60), &unison.FlexLayout{Columns: 1}))
    return kvitui.FullWidth(p)
}
```

### KvitPane

The side pane: detail about the one thing selected, the same width wherever it appears so the list beside it never reflows.

```go
func NewPane(ui *UI, title string, content ...unison.Paneler) *Pane
```

| Field | Type | |
|---|---|---|
| `Panel` | embedded | Everything a Panel has. |
| `Title` | `string` | Title names what the pane shows. |
| `CloseLabel` | `string` | CloseLabel is what the close control is called, on hover and to a screen reader: "Close record" for a pane holding one record, since the reader is closing the record rather than the furniture it arrived in. |
| `Closable` | `bool` | Closable draws the close control; true unless set, and off for a pane the reader cannot dismiss. |
| `OnClose` | `func()` | OnClose runs when the close control is pressed. |

Methods: `Open`, `SetOpen`.

*Open*

```go
func paneOpen(ui *kvitui.UI) unison.Paneler {
    pane := kvitui.NewPane(ui, "Transaction", kvitui.Centred(kvitui.NewLabel(ui, "Detail goes here")))
    return kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(160), kvitui.WithPane(ui, nil, pane)))
}
```

### KvitDivider

A rule between two things. One design pixel, in the decorative border token rather than the control-boundary one.

```go
func NewDivider(ui *UI) *Divider
```

| Field | Type | |
|---|---|---|
| `Vertical` | `bool` | Vertical draws the rule top to bottom rather than across. |
| `Inset` | `Measure` | Inset stops the rule short of both ends, for a rule inside a padded container where a full-length line would cut the padding in half. |

*Horizontal and vertical*

```go
func dividerBothWays(ui *kvitui.UI) unison.Paneler {
    down := kvitui.NewDivider(ui)
    down.Vertical = true
    down.SetLayoutData(&unison.FlexLayoutData{VAlign: align.Fill, VGrab: true})
    beside := kvitui.Row(ui, kvitui.SizeSpace, kvitui.NewLabel(ui, "left"), down, kvitui.NewLabel(ui, "right"))
    beside.SetLayout(kvitui.AtLeast(ui, kvitui.Px(24), beside.Layout()))
    return kvitui.FullWidth(kvitui.Column(ui, kvitui.SizeSpace, kvitui.NewDivider(ui), beside))
}
```

### KvitDisclosure

Use `NewDisclosure` for an expandable panel. Pass the items in order or append them later with `AddChild`. Use `SetContent` to replace all the items without changing whether the section is open. Pass nothing to clear them. The whole heading opens and closes the section, with the chevron just after the name. `SetLead` puts an icon or picture before the name. The items start one level in and end under the count. Sections open independently unless you give them the same `Group`.

```go
func NewDisclosure(ui *UI, title string, content ...unison.Paneler) *Disclosure
```

| Field | Type | |
|---|---|---|
| `Title` | `string` | Title names the section. |
| `Group` | `string` | Group makes sections sharing it an accordion; "" stands alone. |
| `Count` | `int` | Count appears at the right edge, aligned with the end of the content. |
| `OnToggle` | `func(expanded bool)` | OnToggle runs after the section opened or closed, with the new state. |

Methods: `AddChild`, `Expanded`, `Lead`, `SetContent`, `SetExpanded`, `SetLead`.

*Mailboxes and message counts*

```go
func disclosureMailboxes(ui *kvitui.UI) unison.Paneler {
    account := func(name string, count int) *kvitui.ListRow {
        row := kvitui.NewListRow(ui)
        row.Rule = false
        row.Label = name + ", " + ui.CountPhrase(count, "message", "")
        row.Leading, row.Title = kvitui.NewIcon(ui, "envelope"), kvitui.NewLabel(ui, name)
        number := kvitui.NewLabel(ui, ui.Number(count))
        number.Role, number.Tabular, number.Ink = kvitui.RoleCaption, true, kvitui.InkTextMuted
        row.Trailing = number
        return row
    }
    all := kvitui.NewDisclosure(ui, "All inboxes",
        account("alex@example.com", 1268), account("orders@northwind.example", 46))
    all.SetLead(kvitui.NewIcon(ui, "inbox"))
    all.Count = 1314
    all.SetExpanded(true)
    sent := kvitui.NewDisclosure(ui, "Sent", account("alex@example.com", 135), account("orders@northwind.example", 52))
    sent.SetLead(kvitui.NewIcon(ui, "send"))
    sent.Count = 187
    return kvitui.Width(ui, kvitui.SizeSidebarWidth, kvitui.Column(ui, kvitui.Px(0), all, sent))
}
```

*Open and closed*

```go
func disclosureOpenAndClosed(ui *kvitui.UI) unison.Paneler {
    changed := kvitui.NewDisclosure(ui, "Edited files")
    changed.AddChild(kvitui.NewLabel(ui, "Costs.csv"))
    changed.AddChild(kvitui.NewLabel(ui, "Orders.csv"))
    changed.Count = 2
    changed.SetExpanded(true)
    unchanged := kvitui.NewDisclosure(ui, "Unchanged files", kvitui.NewLabel(ui, "Suppliers.csv"))
    unchanged.Count = 1
    return kvitui.FullWidth(kvitui.Column(ui, kvitui.SizeSpace, changed, unchanged))
}
```

### KvitDisclosureMark

Use the chevron alone when your row places or draws its own parts. The row takes the press and tells screen readers whether it is open. `SetExpanded` turns the mark, immediately with reduced motion. Reserve `ui.DisclosureMarkRoom()` and pass the end of the visible name to `ui.DisclosureMarkBox`. To paint it yourself, call `ui.DrawDisclosureMark(gc, box, open)` with 0 for closed, 1 for open or the fraction open.

```go
func NewDisclosureMark(ui *UI) *DisclosureMark
```

Methods: `Expanded`, `SetExpanded`, `SetHidden`.

*A row that places its own chevron*

```go
func disclosureMarkPlacement(ui *kvitui.UI) unison.Paneler {
    name := kvitui.NewLabel(ui, "Travel expenses")
    mark := kvitui.NewDisclosureMark(ui)
    row := kvitui.NewListRow(ui, name, mark)
    row.Label = name.Text
    row.Interactive, row.Expandable, row.NoOpensMark = true, true, true
    row.Place = func(column geom.Rect) {
        room := max(0, column.Width-ui.DisclosureMarkRoom())
        w, _ := name.Layout(room).Size()
        if w > room {
            w = 0
        }
        name.SetFrameRect(geom.NewRect(column.X, column.Y, w, column.Height))
        mark.SetFrameRect(ui.DisclosureMarkBox(column, column.X+w))
    }
    detail := kvitui.NewListRow(ui)
    detail.Form, detail.Height = kvitui.RowSub, kvitui.SizeRowHeightSlim
    detail.Label = "Train tickets, £48.00"
    detail.Title = kvitui.NewLabel(ui, "Train tickets")
    detail.Trailing = kvitui.NewLabel(ui, "£48.00")
    list := kvitui.Stack(ui, kvitui.Px(0), row, detail)
    setOpen := func(open bool) {
        row.Expanded, detail.Hidden = open, !open
        mark.SetExpanded(open)
        kvitui.Relayout(list, false)
    }
    setOpen(true)
    row.OnActivate = func() { setOpen(!row.Expanded) }
    return kvitui.Width(ui, kvitui.SizeSidebarWidth, list)
}
```

### KvitDisclosureName

Use this for a row with its own columns or a link as its name. The chevron follows the name, even when it ends in an ellipsis. Hide the mark to give the name the full width. Use `Disclosure` to show and hide content automatically or `SectionHeading` for a group heading with a count or action.

```go
func NewDisclosureName(ui *UI, name unison.Paneler) *DisclosureName
```

| Field | Type | |
|---|---|---|
| `Mark` | `*DisclosureMark` | Mark is the chevron to update with SetExpanded and SetHidden. |

*Press a project name for its details or the row for its remaining task*

```go
func disclosureNameProjects(ui *kvitui.UI) unison.Paneler {
    list := kvitui.Stack(ui, kvitui.Px(0))
    view := kvitui.NewTransition(ui, list)
    view.Ground = kvitui.InkListBackground
    project := func(title, stage, progress, task string, open bool) {
        link := kvitui.NewLink(ui, title)
        link.OnActivate = func() {
            info := kvitui.NewPopover(ui, title, kvitui.NewLabel(ui, title),
                kvitui.NewLabel(ui, stage+" · "+progress))
            info.Open(link, kvitui.PlaceBelow(ui, link))
        }
        name := kvitui.NewDisclosureName(ui, link)
        row := kvitui.NewListRow(ui)
        row.RefKey, row.Label = title, title+", "+stage+", "+progress
        row.Title = kvitui.Line(ui, kvitui.SizeSpace, kvitui.Grow(name),
            kvitui.FixedWidth(kvitui.NewLabel(ui, stage), kvitui.Px(110)))
        row.Trailing = kvitui.NewLabel(ui, progress)
        row.Interactive, row.Expandable, row.NoOpensMark = task != "", task != "", true
        list.AddChild(row)
        if !row.Expandable {
            name.Mark.SetHidden(true)
            return
        }
        next := kvitui.NewListRow(ui)
        next.Form, next.Height = kvitui.RowSub, kvitui.SizeRowHeightSlim
        next.RefKey, next.Label, next.Title = task, task, kvitui.NewLabel(ui, task)
        list.AddChild(next)
        setOpen := func(open bool) {
            row.Expanded, next.Hidden = open, !open
            name.Mark.SetExpanded(open)
        }
        setOpen(open)
        row.OnActivate = func() {
            view.Change(func() { setOpen(!row.Expanded) })
        }
    }
    project("Town map", "Printing", "3 of 4 tasks done", "Approve the proof", true)
    project("Walking routes along the northern coast", "Editing", "5 of 6 tasks done", "Check the distances", false)
    project("Station signs", "Installed", "8 of 8 tasks done", "", false)
    return kvitui.Width(ui, kvitui.Px(440), view)
}
```

### KvitEmptyState

What a view says when it has nothing to show: what would be here, why it is not, and the action that would fill it. Also the answer for a chart with no data, in place of an axis drawn around zeros. The compact form is the same sentence on one line, at the height of a slim row and starting where the rows start, for a section in a stack of sections that may each be empty.

```go
func NewEmptyState(ui *UI, title string) *EmptyState
```

| Field | Type | |
|---|---|---|
| `Form` | `EmptyForm` | Form is the full block or the compact line. |
| `Title` | `string` | Title says what would be here, in one short sentence. |
| `Detail` | `string` | Detail says why it is not, or what to do about it; optional. |
| `Symbol` | `string` | Symbol is an optional meaning name. |
| `Action` | `string` | Action is the words of the action that would fill it; "" for none. |
| `Dashed` | `bool` | Dashed draws a dashed edge, for a region something can be put into. |
| `OnAction` | `func()` | OnAction runs when the action is taken. |

*With an action*

```go
func emptyStateWithAction(ui *kvitui.UI) unison.Paneler {
    empty := kvitui.NewEmptyState(ui, "No transactions yet")
    empty.Symbol = "wallet"
    empty.Detail = "Import a statement or add one by hand."
    empty.Action = "Import statement"
    return kvitui.FullWidth(empty)
}
```

*Dashed, as a drop target*

```go
func emptyStateDropTarget(ui *kvitui.UI) unison.Paneler {
    drop := kvitui.NewEmptyState(ui, "Drop a statement here")
    drop.Dashed, drop.Symbol = true, "file-arrow-down"
    drop.Detail = "CSV, OFX or QIF."
    drop.Action = "Choose file"
    return kvitui.FullWidth(drop)
}
```

*Compact, one line per empty section*

```go
func emptyStateCompact(ui *kvitui.UI) unison.Paneler {
    // A column of sections, each of which may have nothing in it. The full
    // block is several times taller than the rows it stands in for, so a
    // stack of them uses the one-line form; the words are the same words.
    changes := kvitui.NewSectionHeading(ui, "Changes")
    changes.Count, changes.Counted = 0, "change"
    noChanges := kvitui.NewEmptyState(ui, "No changes")
    noChanges.Form = kvitui.EmptyCompact
    agents := kvitui.NewSectionHeading(ui, "Agents")
    agents.Count, agents.Counted = 0, "agent"
    noAgents := kvitui.NewEmptyState(ui, "No agents")
    noAgents.Form, noAgents.Symbol = kvitui.EmptyCompact, "robot"
    noAgents.Detail, noAgents.Action = "none started here yet", "Start one"
    return kvitui.FullWidth(kvitui.Column(ui, kvitui.SizeSpaceSnug, changes, noChanges, agents, noAgents))
}
```

### KvitChip

A small label for a kind or a state. Choose a tone for its meaning and name the state in words so readers can tell it from the others without seeing its colour. Use a word like Unanswered, since Open can sound like a command. The chip has no outline and does nothing when pressed. Use KvitChipButton for a chip that opens something. In a Row, use FullWidth on the chip to give it the space left by its neighbours. When the word does not fit, the chip keeps its symbol and ends the word with an ellipsis. Hover to read the whole word and its explanation.

```go
func NewChip(ui *UI, word string) *Chip
```

| Field | Type | |
|---|---|---|
| `Text` | `string` | Text names a kind or a state. |
| `Tone` | `Tone` | Tone is what its colour means. |
| `Strong` | `bool` | Strong fills the chip, for the one chip on a row that is its point. |
| `Symbol` | `string` | Symbol is an optional meaning name before the word. |
| `Explanation` | `string` | Explanation says in a sentence what the word means and what to do about it: the tooltip and the accessible description. |

Methods: `TooltipWords`.

*Every tone, tinted and filled*

```go
func chipTones(ui *kvitui.UI) unison.Paneler {
    chip := func(word string, tone kvitui.Tone) unison.Paneler {
        c := kvitui.NewChip(ui, word)
        c.Tone = tone
        return c
    }
    settled := kvitui.NewChip(ui, "settled")
    settled.Tone, settled.Strong = kvitui.ToneSuccess, true
    disputed := kvitui.NewChip(ui, "disputed")
    disputed.Tone, disputed.Strong, disputed.Symbol = kvitui.ToneDanger, true, "warning"
    return kvitui.Column(ui, kvitui.SizeSpace,
        kvitui.Left(kvitui.Row(ui, kvitui.SizeSpaceNear, chip("neutral", kvitui.ToneNeutral), chip("accent", kvitui.ToneAccent),
            chip("success", kvitui.ToneSuccess), chip("warning", kvitui.ToneWarning), chip("danger", kvitui.ToneDanger),
            chip("info", kvitui.ToneInfo))),
        kvitui.Left(kvitui.Row(ui, kvitui.SizeSpaceNear, settled, disputed)))
}
```

*A label above the chip button of the same tone, which has an outline*

```go
func chipBesideButton(ui *kvitui.UI) unison.Paneler {
    // The first of each pair is a label, which has no outline, and the second
    // can be pressed, which its outline says. A Strong one is filled, so its
    // outline is just inside its edge.
    tones := []struct {
        word string
        tone kvitui.Tone
    }{{"neutral", kvitui.ToneNeutral}, {"accent", kvitui.ToneAccent}, {"success", kvitui.ToneSuccess},
        {"warning", kvitui.ToneWarning}, {"danger", kvitui.ToneDanger}, {"info", kvitui.ToneInfo}}
    pairs := func(strong bool) unison.Paneler {
        var each []unison.Paneler
        for _, t := range tones {
            label, button := kvitui.NewChip(ui, t.word), kvitui.NewChipButton(ui, t.word)
            label.Tone, label.Strong = t.tone, strong
            button.Tone, button.Strong = t.tone, strong
            each = append(each, kvitui.Column(ui, kvitui.SizeSpaceNear, kvitui.Left(label), kvitui.Left(button)))
        }
        return kvitui.Left(kvitui.Row(ui, kvitui.SizeSpaceNear, each...))
    }
    return kvitui.Column(ui, kvitui.SizeSpaceLoose, pairs(false), pairs(true))
}
```

*A state whose word is not enough to act on*

```go
func chipExplanation(ui *kvitui.UI) unison.Paneler {
    // A chip that names a kind of thing is finished at its word. A chip that
    // names a state somebody has to act on is not, and Explanation is where
    // the rest of it goes: the tooltip and the accessible description.
    stale := kvitui.NewChip(ui, "stale")
    stale.Tone = kvitui.ToneWarning
    stale.Explanation = "The note changed since this was staged."
    readOnly := kvitui.NewChip(ui, "read only")
    readOnly.Explanation = "Another session is editing this copy."
    return kvitui.Row(ui, kvitui.SizeSpaceNear, stale, readOnly)
}
```

*The same status at full width and in a narrow space*

```go
func chipNarrow(ui *kvitui.UI) unison.Paneler {
    pending := func() *kvitui.Chip {
        c := kvitui.NewChip(ui, "Waiting for approval")
        c.Tone, c.Symbol = kvitui.ToneWarning, "warning"
        c.Explanation = "The payment is on hold."
        return c
    }
    // Leave the full text on both chips. Hover over the narrow one
    // to read it above the explanation.
    return kvitui.Row(ui, kvitui.SizeSpace, pending(), kvitui.Width(ui, kvitui.Px(90), pending()))
}
```

### KvitTag

A label a person put there, in a colour they chose. Theme-independent, because the reader picked that red and would not expect it to change; the words stay in the text colour of the theme, so they can be read on the tint. It does nothing when pressed and, like KvitChip, has no outline; its round ends tell it from a chip. A removable one has a close control in it, which is what is pressed.

```go
func NewTag(ui *UI, label string) *Tag
```

| Field | Type | |
|---|---|---|
| `Text` | `string` | Text is the tag. |
| `Tint` | `palette.Color` | Tint is the colour the reader chose; an untinted tag has a neutral ground. |
| `Tinted` | `bool` | Tinted says Tint is set. |
| `Removable` | `bool` | Removable draws a close control, which calls OnRemove. |
| `OnRemove` | `func()` | OnRemove runs when the close control is pressed. |

Methods: `SetTint`.

*Tinted, plain and removable*

```go
func tagForms(ui *kvitui.UI) unison.Paneler {
    colours := tokens.ColorPalette()
    groceries := kvitui.NewTag(ui, "groceries")
    groceries.SetTint(colours[0])
    transport := kvitui.NewTag(ui, "transport")
    transport.SetTint(colours[2])
    removable := kvitui.NewTag(ui, "removable")
    removable.SetTint(colours[4])
    removable.Removable = true
    return kvitui.Row(ui, kvitui.SizeSpaceNear, groceries, transport, kvitui.NewTag(ui, "untinted"), removable)
}
```

### KvitBadge

A count attached to something else. Caps rather than growing wide, and hides at zero — a badge showing nought says look here about nothing. The number is drawn and announced with the reader's digit grouping, and the noun beside it comes from the caller in two slots, a singular and a plural.

```go
func NewBadge(ui *UI, count int) *Badge
```

| Field | Type | |
|---|---|---|
| `Count` | `int` | Count is the number; zero or less hides the badge. |
| `Max` | `int` | Max is the largest count written out; 99 unless set. |
| `Counted` | `string` | Counted is the word for one of the things counted, so a screen reader hears "1 decision" or "11 decisions"; "" says "items". |
| `CountedPlural` | `string` | CountedPlural is the word for several; "" adds an s to Counted. |
| `Tone` | `BadgeTone` | Tone is the pill's colour. |

Methods: `Phrase`, `Shows`, `Text`.

*Counts, capped, and hidden at zero*

```go
func badgeCounts(ui *kvitui.UI) unison.Paneler {
    neutral := kvitui.NewBadge(ui, 42)
    neutral.Tone = kvitui.BadgeNeutral
    danger := kvitui.NewBadge(ui, 1204)
    danger.Tone = kvitui.BadgeDanger
    return kvitui.Row(ui, kvitui.SizeSpace, kvitui.NewBadge(ui, 3), neutral, danger, kvitui.NewBadge(ui, 0))
}
```

*What the count counts*

```go
func badgeNouns(ui *kvitui.UI) unison.Paneler {
    // Same three pills, three different sentences for a screen reader:
    // "1 decision", "214 decisions", "214 entries". One already inflected
    // word would be right at one count and wrong at every other.
    one := kvitui.NewBadge(ui, 1)
    one.Counted = "decision"
    many := kvitui.NewBadge(ui, 214)
    many.Counted, many.Max = "decision", 999
    entries := kvitui.NewBadge(ui, 214)
    entries.Max, entries.Tone = 999, kvitui.BadgeNeutral
    entries.Counted, entries.CountedPlural = "entry", "entries"
    return kvitui.Row(ui, kvitui.SizeSpace, one, many, entries)
}
```

### KvitSlug

An identifier: a reference, a hash, a key. Monospace, because the task is comparison rather than reading, and elided from the middle because the end is what distinguishes one from its neighbours.

```go
func NewSlug(ui *UI, id string) *Slug
```

| Field | Type | |
|---|---|---|
| `Text` | `string` | Text is the identifier. |
| `Ground` | `bool` | Ground draws the inline-code ground; true unless turned off, for a slug in a table cell where a ground on every row reads as a column of boxes. |

*With and without a ground*

```go
func slugGrounds(ui *kvitui.UI) unison.Paneler {
    bare := kvitui.NewSlug(ui, "9f2c1ab4e77d0031")
    bare.Ground = false
    return kvitui.Column(ui, kvitui.SizeSpaceNear, kvitui.Left(kvitui.NewSlug(ui, "TX-00173404")), kvitui.Left(bare))
}
```

### KvitDot

A small shape standing for one thing's state: a filled circle unless `Shape` makes it a square or a diamond, or `Hollow` draws its outline alone. The shape is the second channel: a level that differs only by hue says nothing to a reader who cannot separate red from amber.

```go
func NewDot(ui *UI) *Dot
```

| Field | Type | |
|---|---|---|
| `Ink` | `Ink` | Ink is the colour; the muted text colour unless set. |
| `Shape` | `Shape` | Shape is circle, square or diamond. |
| `Hollow` | `bool` | Hollow draws the outline only. |
| `Label` | `string` | Label says what the dot means, for a screen reader; "" hides it from one. |
| `Size` | `Measure` | Size is the dot's side; a near space unless set. |

*Three shapes, three levels*

```go
func dotLevels(ui *kvitui.UI) unison.Paneler {
    dot := func(ink kvitui.Ink, shape kvitui.Shape, hollow bool, label string) unison.Paneler {
        d := kvitui.NewDot(ui)
        d.Ink, d.Shape, d.Hollow, d.Label = ink, shape, hollow, label
        return d
    }
    return kvitui.Row(ui, kvitui.SizeSpace,
        dot(kvitui.InkSuccess, kvitui.ShapeCircle, false, "healthy"),
        dot(kvitui.InkWarning, kvitui.ShapeSquare, false, "slipping"),
        dot(kvitui.InkDanger, kvitui.ShapeDiamond, false, "stalled"),
        dot(kvitui.InkTextMuted, kvitui.ShapeCircle, true, "not measured"))
}
```

### KvitSignal

A mark saying what state something is in and how many things are in it, for a list where one row may have several of each. The number is drawn only past one, because a column of marks all reading `1` says nothing the mark did not already say. The colour is the caller’s, since which states exist is for each application to decide; the shape and the hollow form are the second channel, so states told apart by hue alone are not.

```go
func NewSignal(ui *UI, label string) *Signal
```

| Field | Type | |
|---|---|---|
| `Count` | `int` | Count is how many are in the state; zero or less hides the mark. |
| `Max` | `int` | Max is the largest count written out; 99 unless set. |
| `Ink` | `Ink` | Ink is the state's colour, the application's own idea; the accent unless set. |
| `Shape` | `Shape` | Shape is square or circle; a diamond would turn the number with it. |
| `Hollow` | `bool` | Hollow draws the outline only, a third distinction without another hue. |
| `Label` | `string` | Label says what the mark means, "2 agents running": the colour and the number do not say it. |

*One of each, and several of one*

```go
func signalCounts(ui *kvitui.UI) unison.Paneler {
    // At one the mark is the whole statement. Past one the count goes inside
    // it, and the mark grows sideways to hold the digits rather than growing
    // taller and pushing the row apart.
    signal := func(count int, ink kvitui.Ink, shape kvitui.Shape, hollow bool, label string) unison.Paneler {
        s := kvitui.NewSignal(ui, label)
        s.Count, s.Ink, s.Shape, s.Hollow = count, ink, shape, hollow
        return s
    }
    return kvitui.Column(ui, kvitui.SizeSpace,
        kvitui.Left(kvitui.Row(ui, kvitui.SizeSpace,
            signal(1, kvitui.InkAccent, kvitui.ShapeSquare, false, "1 needs you"),
            signal(1, kvitui.InkSuccess, kvitui.ShapeCircle, false, "1 running"),
            signal(1, kvitui.InkDanger, kvitui.ShapeSquare, true, "1 failed"))),
        kvitui.Left(kvitui.Row(ui, kvitui.SizeSpace,
            signal(4, kvitui.InkAccent, kvitui.ShapeSquare, false, "4 need you"),
            signal(12, kvitui.InkSuccess, kvitui.ShapeCircle, false, "12 running"),
            signal(240, kvitui.InkDanger, kvitui.ShapeSquare, true, "240 failed"))))
}
```

*Beside the words it marks*

```go
func signalBesideWords(ui *kvitui.UI) unison.Paneler {
    // Where these are drawn: at the head of a row, in front of what the row
    // is about. The mark is a caption's height plus a margin, which lets it
    // sit in a line of text without setting the line's height.
    scoutSignal := kvitui.NewSignal(ui, "2 need you")
    scoutSignal.Count = 2
    scoutName := kvitui.NewLabel(ui, "Dialog Scout")
    scoutName.Role = kvitui.RoleSmall
    scout := kvitui.NewListRow(ui, scoutSignal, scoutName)
    scout.Label = "Dialog Scout, 2 need you"

    nightlySignal := kvitui.NewSignal(ui, "1 running")
    nightlySignal.Ink, nightlySignal.Shape = kvitui.InkSuccess, kvitui.ShapeCircle
    nightlyName := kvitui.NewLabel(ui, "Nightly check")
    nightlyName.Role = kvitui.RoleSmall
    nightly := kvitui.NewListRow(ui, nightlySignal, nightlyName)
    nightly.Label = "Nightly check, running"
    return kvitui.FullWidth(kvitui.Column(ui, kvitui.Px(0), scout, nightly))
}
```

### KvitPip

A row of dots standing for a small count — three of five days recorded. For counts a reader takes in without counting; past about seven, the figure is faster.

```go
func NewPip(ui *UI, filled, total int) *Pip
```

| Field | Type | |
|---|---|---|
| `Filled` | `int` | Filled of Total dots are filled. |
| `Total` | `int` | Filled of Total dots are filled. |
| `Ink` | `Ink` | Ink is the filled dots' colour; the accent unless set. |
| `Label` | `string` | Label says what is counted; "3 of 5" unless set. |

*Three of five, and none of four*

```go
func pipCounts(ui *kvitui.UI) unison.Paneler {
    days := kvitui.NewPip(ui, 3, 5)
    days.Label = "3 of 5 days recorded"
    checks := kvitui.NewPip(ui, 0, 4)
    checks.Ink, checks.Label = kvitui.InkWarning, "no checks passed"
    return kvitui.Column(ui, kvitui.SizeSpace, kvitui.Left(days), kvitui.Left(checks))
}
```

### KvitFigure

A measured value: tabular numerals, the unit in muted colour at the smaller role, and an em dash where nothing was measured rather than a zero. A balance nobody computed is not a balance of zero.

```go
func NewFigure(ui *UI, value, unit string) *Figure
```

| Field | Type | |
|---|---|---|
| `Value` | `string` | Value is the number as the caller formatted it. |
| `Unit` | `string` | Unit follows the value; "" for none. |
| `Measured` | `bool` | Measured is false for a value nobody measured, which draws "—". |
| `Bounded` | `bool` | Bounded marks an upper bound rather than a measurement, drawn "~12". |
| `Role` | `TypeRole` | Role is the value's type role; RoleBody unless set. |
| `Ink` | `Ink` | Ink is the value's colour; InkTextPrimary unless set. |

Methods: `Phrase`.

*Measured, unmeasured and bounded*

```go
func figureForms(ui *kvitui.UI) unison.Paneler {
    unmeasured := kvitui.NewFigure(ui, "", "")
    unmeasured.Measured = false
    bounded := kvitui.NewFigure(ui, "12", "d")
    bounded.Bounded = true
    large := kvitui.NewFigure(ui, "94", "%")
    large.Role = kvitui.RoleDisplay
    return kvitui.Column(ui, kvitui.SizeSpaceNear,
        kvitui.NewFigure(ui, "1,284.50", "GBP"), kvitui.NewFigure(ui, "0", "d"), unmeasured, bounded, large)
}
```

### KvitBeforeAfter

One value as it stands and the value something proposes to replace it with. Position, colour weight and the arrow all say which is which, so no reader depends on separating the two colours. A record being added has no before, and the em dash says so.

```go
func NewBeforeAfter(ui *UI, label, before, after string) *BeforeAfter
```

| Field | Type | |
|---|---|---|
| `Before` | `string` | Before and After are the values, already formatted. |
| `After` | `string` | Before and After are the values, already formatted. |
| `Unit` | `string` | Unit is drawn after each value. |
| `BeforeMeasured` | `bool` | BeforeMeasured and AfterMeasured false draw an em dash on that side. |
| `AfterMeasured` | `bool` | BeforeMeasured and AfterMeasured false draw an em dash on that side. |
| `Label` | `string` | Label says what the pair is a value of; "" for none, where a heading already says it. |
| `Role` | `TypeRole` | Role is both values' type role, so the two are always the same size. |

Methods: `Unchanged`.

*Changed, added, removed and unchanged*

```go
func beforeAfterForms(ui *kvitui.UI) unison.Paneler {
    amount := kvitui.NewBeforeAfter(ui, "Amount", "42.00", "44.50")
    amount.Unit = "GBP"
    category := kvitui.NewBeforeAfter(ui, "Category", "", "Groceries")
    category.BeforeMeasured = false
    payee := kvitui.NewBeforeAfter(ui, "Payee", "TESCO 4471", "")
    payee.AfterMeasured = false
    date := kvitui.NewBeforeAfter(ui, "Date", "2026-08-14", "2026-08-14")
    balance := kvitui.NewBeforeAfter(ui, "", "1,284.50", "1,301.75")
    balance.Unit, balance.Role = "GBP", kvitui.RoleStrong
    return kvitui.Column(ui, kvitui.SizeSpaceNear,
        kvitui.Left(amount), kvitui.Left(category), kvitui.Left(payee), kvitui.Left(date), kvitui.Left(balance))
}
```

### KvitButton

A button with words on it, in four forms: ordinary, primary, quiet and flat. One primary per screen region: it is the action the screen is for. `Danger` is separate from the form, because a destructive action can have any of them. `Explanation` is one sentence saying what the words cannot — why it is disabled, or what pressing it opens — and it is read on a disabled button too. `Verbatim` is for a button whose words are a name the reader gave: it keeps them as written on a Mac too, and takes no access key of kvit-ui's choosing.

```go
func NewButton(ui *UI, label string) *Button
func NewCommandButton(ui *UI, c *Command) *Button
```

| Field | Type | |
|---|---|---|
| `Command` | `*Command` | Command, when set, is what the button runs: its words, symbol, explanation, whether it can act and whether it is on all come from the command, read each time the button is drawn. |
| `Text` | `string` | Text is what the button says, in sentence case: kvit-ui writes it in title case on the macOS form (WRD-6). |
| `Verbatim` | `bool` | Verbatim leaves Text as written on both forms, for a button naming the reader's own thing, such as a recent search or a label they made; pass such words through PlainMenuText too. |
| `Asks` | `bool` | Asks marks a button that asks for more before acting, such as one opening a dialog: "…" is added to its words (WRD-4). |
| `Form` | `ButtonForm` | Form is ordinary, primary, quiet or flat. |
| `Danger` | `bool` | Danger draws the button in the danger colour. |
| `Symbol` | `string` | Symbol is an optional meaning name drawn before the words. |
| `Busy` | `bool` | Busy says the button is doing something: it stays enabled so its name can say what, and the words change to BusyText rather than a spinner appearing, since a spinner says "wait" without saying for what. |
| `BusyText` | `string` | BusyText is what a busy button says: an -ing phrase naming the work, "Importing statement…", never "Working…" (WRD-25). |
| `Explanation` | `string` | Explanation is one sentence the words cannot say: why the button is disabled, or what pressing it opens. |
| `Checkable` | `bool` | Checkable makes a press toggle Checked. |
| `Checked` | `bool` | Checked draws a button that turns a mode on as on: tinted and outlined in the accent, two marks rather than one, since a tint alone is a few percent of lightness in the high-contrast theme. |
| `OnClick` | `func()` | OnClick runs when the button is pressed. |

Methods: `Focus`, `Hovered`, `KeyboardFocus`, `Pressed`, `SetTooltip`, `TooltipWords`, `Words`.

*Text, icon plus text, and busy text in every form*

```go
func buttonForms(ui *kvitui.UI) unison.Paneler {
    row := func(label, symbol string, busy bool) *unison.Panel {
        var buttons []unison.Paneler
        for _, form := range []kvitui.ButtonForm{kvitui.ButtonPrimary, kvitui.ButtonOrdinary, kvitui.ButtonQuiet} {
            b := kvitui.NewButton(ui, label)
            b.Form, b.Symbol, b.Busy = form, symbol, busy
            b.BusyText = "Saving…"
            buttons = append(buttons, b)
        }
        return kvitui.Row(ui, kvitui.SizeSpace, buttons...)
    }
    return kvitui.Column(ui, kvitui.SizeSpace, row("Save", "", false), row("Schedule", "calendar", false), row("Save", "", true))
}
```

*Destructive and disabled*

```go
func buttonDanger(ui *kvitui.UI) unison.Paneler {
    primary := kvitui.NewButton(ui, "Delete")
    primary.Form, primary.Danger = kvitui.ButtonPrimary, true
    ordinary := kvitui.NewButton(ui, "Delete")
    ordinary.Danger, ordinary.Symbol = true, "trash"
    disabled := kvitui.NewButton(ui, "Archive")
    disabled.Explanation = "Only a closed account can be archived."
    disabled.SetEnabled(false)
    return kvitui.Row(ui, kvitui.SizeSpace, primary, ordinary, disabled)
}
```

*A button that stays on, beside the same button off*

```go
func buttonChecked(ui *kvitui.UI) unison.Paneler {
    on := kvitui.NewButton(ui, "Select region")
    on.Checkable, on.Checked = true, true
    off := kvitui.NewButton(ui, "Select region")
    off.Checkable = true
    return kvitui.Row(ui, kvitui.SizeSpace, on, off)
}
```

*Why a button cannot be pressed*

```go
func buttonExplanations(ui *kvitui.UI) unison.Paneler {
    // The reason a control is in the state it is in often lives somewhere the
    // reader cannot see. A disabled button with nothing to say about itself
    // is a grey rectangle and no account of it; Explanation is where that
    // sentence goes, shown on hover and announced as the accessible
    // description. It is read on a disabled button too, which is the case it
    // exists for.
    pull := kvitui.NewButton(ui, "Pull")
    pull.Explanation = "Bring the remote’s 2 commits into this branch."
    push := kvitui.NewButton(ui, "Push")
    push.SetEnabled(false)
    push.Explanation = "Nothing here has been committed yet."
    archive := kvitui.NewButton(ui, "Archive")
    archive.SetEnabled(false)
    archive.Danger = true
    archive.Explanation = "The branch has work that has not been pushed."
    return kvitui.Row(ui, kvitui.SizeSpace, pull, push, archive)
}
```

*Names the reader gave, kept as written*

```go
func buttonVerbatim(ui *kvitui.UI) unison.Paneler {
    // The columns a card can move to, named by the reader. Verbatim keeps
    // each name as they typed it, where the Mac's title case would make the
    // first two look the same, and PlainMenuText keeps the "&" of the last.
    var columns []unison.Paneler
    for _, name := range []string{"in review", "In Review", "R&D"} {
        b := kvitui.NewButton(ui, kvitui.PlainMenuText(name))
        b.Verbatim = true
        columns = append(columns, b)
    }
    return kvitui.Row(ui, kvitui.SizeSpace, columns...)
}
```

### KvitChipButton

KvitChip's twin for a fact that opens something, in the same size and tones. It has an outline, which a KvitChip never has, so in a row mixing the two a reader sees which can be pressed before the pointer is on either; a filled one has the outline just inside its edge. It also has what every control has: a ground that changes under the pointer, a hand cursor, a focus ring and a button role. A chip that cannot be pressed keeps its place in the tab order and says why, a chip that can may say where it goes, and the chip whose destination is already open is drawn as the current one.

```go
func NewChipButton(ui *UI, words string) *ChipButton
```

| Field | Type | |
|---|---|---|
| `Text` | `string` | Text is the chip's words. |
| `Tone` | `Tone` | Tone is what its colour means. |
| `Strong` | `bool` | Strong fills the chip in its tone. |
| `Symbol` | `string` | Symbol is an optional meaning name before the words; TrailingSymbol one after them, for a caller that knows where pressing leads. |
| `TrailingSymbol` | `string` | Symbol is an optional meaning name before the words; TrailingSymbol one after them, for a caller that knows where pressing leads. |
| `Explanation` | `string` | Explanation says where pressing the chip goes, where the words do not. |
| `UnavailableReason` | `string` | UnavailableReason says why the chip cannot be pressed; "" means it can. |
| `Current` | `bool` | Current marks the chip whose destination is already open. |
| `Selectable` | `bool` | Selectable makes the chip a choice that is on or off; Selected is whether it is on. |
| `Selected` | `bool` | Selectable makes the chip a choice that is on or off; Selected is whether it is on. |
| `OnActivate` | `func()` | OnActivate runs when an available chip is pressed. |

Methods: `Focus`, `Hovered`, `KeyboardFocus`, `Pressed`, `SetTooltip`, `TooltipWords`.

*Every tone, tinted, filled and keyboard-focused*

```go
func chipButtonTones(ui *kvitui.UI) unison.Paneler {
    chip := func(words string, tone kvitui.Tone) *kvitui.ChipButton {
        c := kvitui.NewChipButton(ui, words)
        c.Tone = tone
        return c
    }
    settled := chip("settled", kvitui.ToneSuccess)
    settled.Strong = true
    disputed := chip("disputed", kvitui.ToneDanger)
    disputed.Strong, disputed.Symbol = true, "warning"
    focused := chip("keyboard focus", kvitui.ToneNeutral)
    focused.Focus()
    return kvitui.Column(ui, kvitui.SizeSpace,
        kvitui.Left(kvitui.Row(ui, kvitui.SizeSpaceNear, chip("neutral", kvitui.ToneNeutral), chip("accent", kvitui.ToneAccent),
            chip("success", kvitui.ToneSuccess), chip("warning", kvitui.ToneWarning), chip("danger", kvitui.ToneDanger),
            chip("info", kvitui.ToneInfo))),
        kvitui.Left(kvitui.Row(ui, kvitui.SizeSpaceNear, settled, disputed, focused)))
}
```

*What pressing it leads to, where the caller knows*

```go
func chipButtonLeadsTo(ui *kvitui.UI) unison.Paneler {
    // No chevron is drawn for a chip that acts. Whether pressing it discloses
    // a list under the row, leaves the view or opens another window belongs
    // to the destination, which is why the symbol is the caller's to name.
    changes := kvitui.NewChipButton(ui, "3 changes")
    changes.Symbol = "file"
    ahead := kvitui.NewChipButton(ui, "1 ahead")
    ahead.TrailingSymbol = "chevron-right"
    behind := kvitui.NewChipButton(ui, "2 behind")
    behind.TrailingSymbol = "chevron-right"
    browser := kvitui.NewChipButton(ui, "Open in browser")
    browser.TrailingSymbol = "external"
    return kvitui.Row(ui, kvitui.SizeSpaceNear, changes, ahead, behind, browser)
}
```

*Unavailable, with the reason attached*

```go
func chipButtonUnavailable(ui *kvitui.UI) unison.Paneler {
    // A chip with a reason keeps its place in the tab order, still shows the
    // words in its tooltip and its accessible description, and does nothing
    // when pressed. The fill going away rather than changing hue is what a
    // reader who cannot separate the tones still sees.
    behind := kvitui.NewChipButton(ui, "2 behind")
    behind.UnavailableReason = "The other branch has not been fetched yet."
    inSync := kvitui.NewChipButton(ui, "in sync")
    inSync.Tone, inSync.UnavailableReason = kvitui.ToneSuccess, "There is nothing on either side to compare."
    return kvitui.Row(ui, kvitui.SizeSpaceNear, kvitui.NewChipButton(ui, "1 ahead"), behind, inSync)
}
```

*Elided in a narrow column, at any interface size*

```go
func chipButtonElided(ui *kvitui.UI) unison.Paneler {
    // The label gives way and the symbols keep their size: a symbol at half
    // width is a smudge, and the trailing one says where pressing this goes.
    // The whole label is in the tooltip once it no longer fits.
    long := kvitui.NewChipButton(ui, "A fact whose whole phrase does not fit in this column")
    long.Symbol, long.TrailingSymbol = "warning", "chevron-right"
    short := kvitui.NewChipButton(ui, "A fact whose whole phrase does not fit in this column")
    return kvitui.Column(ui, kvitui.SizeSpaceSnug,
        kvitui.Width(ui, kvitui.Px(150), long), kvitui.Width(ui, kvitui.Px(90), short))
}
```

*The one that is already open*

```go
func chipButtonCurrent(ui *kvitui.UI) unison.Paneler {
    // One chip in a row of places to go is where the reader already is:
    // the selection tint under it, the accent on its edge, and bold words,
    // since the tints are nothing in a grayscale screenshot.
    changes := kvitui.NewChipButton(ui, "3 changes")
    changes.Symbol = "diff"
    ahead := kvitui.NewChipButton(ui, "1 ahead")
    ahead.Current, ahead.TrailingSymbol = true, "chevron-right"
    behind := kvitui.NewChipButton(ui, "2 behind")
    behind.TrailingSymbol = "chevron-right"
    return kvitui.Row(ui, kvitui.SizeSpaceNear, changes, ahead, behind)
}
```

*Where pressing one goes*

```go
func chipButtonExplanation(ui *kvitui.UI) unison.Paneler {
    // "1 ahead" is a count; what it opens is the one commit. Explanation is
    // that sentence; UnavailableReason is the other one, about a chip that
    // cannot be pressed at all.
    ahead := kvitui.NewChipButton(ui, "1 ahead")
    ahead.TrailingSymbol = "chevron-right"
    ahead.Explanation = "Open the commit the remote does not have."
    ahead.Focus()
    behind := kvitui.NewChipButton(ui, "2 behind")
    behind.UnavailableReason = "The remote has not been fetched yet."
    return kvitui.Row(ui, kvitui.SizeSpaceNear, ahead, behind)
}
```

### KvitStepper

A number with a minus and a plus beside it, for a small range a reader adjusts by one or two. The range comes from whatever owns it rather than being repeated at the call site. Holding a button keeps changing the number. On Windows and Linux, Up and Down change the number too, and Page Up and Page Down change it by ten steps.

```go
func NewInterfaceSizeStepper(ui *UI) *Stepper
func NewStepper(ui *UI, label string, from, to int) *Stepper
```

| Field | Type | |
|---|---|---|
| `Label` | `string` | Label names what the number is, such as "Interface size". |
| `Unit` | `string` | Unit follows the number, in the muted colour. |
| `Value` | `int` | Value is the number. |
| `From` | `int` | From and To are the ends of the range; Step is how far a press moves. |
| `To` | `int` | From and To are the ends of the range; Step is how far a press moves. |
| `Step` | `int` | From and To are the ends of the range; Step is how far a press moves. |
| `OnChange` | `func(value int)` | OnChange runs after a press changes the value, with the new value. |
| `Follow` | `func() int` | Follow, when set, gives the value from whatever owns it, read before every layout, so the stepper shows the owner's value when it changes elsewhere. |
| `AnnouncedFrom` | `*int` | AnnouncedFrom and AnnouncedTo, when set, are the range a screen reader is told, in place of From and To: for a dial whose ends carry into a neighbouring value, such as an hour dial crossing midnight, whose own range is the hours of a day. |
| `AnnouncedTo` | `*int` | AnnouncedFrom and AnnouncedTo, when set, are the range a screen reader is told, in place of From and To: for a dial whose ends carry into a neighbouring value, such as an hour dial crossing midnight, whose own range is the hours of a day. |
| `Shown` | `func(value int) (number, unit string)` | Shown, when set, gives the number and the unit shown for a value, in place of the value and Unit, read before every layout: the interface size is shown as a percentage in a system look. |

*The interface-size row, pointed at the right setting*

```go
func stepperInterfaceSize(ui *kvitui.UI) unison.Paneler {
    size := kvitui.NewStepper(ui, "Interface size", tokens.MinInterfaceSize, tokens.MaxInterfaceSize)
    size.Unit = "px"
    size.Follow = ui.Interface.FontSize
    size.OnChange = ui.Interface.SetFontSize
    return size
}
```

### KvitField

A single line of text. The outline is the control-boundary token, so its edges are visible. An error is a message and a border together, never a border alone.

```go
func NewField(ui *UI) *Field
```

| Field | Type | |
|---|---|---|
| `Label` | `string` | Label names the field for a screen reader. |
| `Placeholder` | `string` | Placeholder is shown, faint, while the field is empty. |
| `Error` | `string` | Error is a message under the field. |
| `Shortcut` | `string` | Shortcut names the keys that reach the field, where something does. |
| `ReadOnly` | `bool` | ReadOnly lets the text be selected and copied but not changed. |
| `Required` | `bool` | Required marks a field that must be filled: told to a screen reader, and drawn as an asterisk after the label of the FormRow holding it (CON-4). |
| `Masked` | `bool` | Masked hides what is typed behind dots, for a secret; the text can be neither copied nor cut (CTL-7). |
| `MaxLength` | `int` | MaxLength is the most characters the field takes, 0 for no limit. |
| `OnChange` | `func(text string)` | OnChange runs after every change to the text. |

Methods: `Edit`, `Focus`, `Paste`, `RequestFocus`, `SetEnabled`, `SetText`, `Text`, `UndoManager`.

*Resting, filled and in error*

```go
func fieldStates(ui *kvitui.UI) unison.Paneler {
    payee := kvitui.NewField(ui)
    payee.Label, payee.Placeholder = "Payee", "Who was paid"
    reference := kvitui.NewField(ui)
    reference.Label = "Reference"
    reference.SetText("TX-00173404")
    amount := kvitui.NewField(ui)
    amount.Label, amount.Error = "Amount", "Not a number"
    amount.SetText("twelve")
    locked := kvitui.NewField(ui)
    locked.Label = "Locked"
    locked.SetText("read only")
    locked.SetEnabled(false)
    return kvitui.Width(ui, kvitui.Px(200), kvitui.Column(ui, kvitui.SizeSpaceLoose, payee, reference, amount, locked))
}
```

*Masked, and past its length limit*

```go
func formRowFields(ui *kvitui.UI) unison.Paneler {
    // A secret is masked; a field past its limit keeps what was typed and
    // says by how much it is over, rather than cutting it.
    password := kvitui.NewField(ui)
    password.Masked = true
    password.SetText("correct horse")
    code := kvitui.NewField(ui)
    code.MaxLength = 6
    code.SetText("BUKB20201")
    return kvitui.Width(ui, kvitui.Px(320), kvitui.Column(ui, kvitui.SizeSpaceLoose,
        kvitui.FullWidth(kvitui.NewFormRow(ui, "Pass&word", password)),
        kvitui.FullWidth(kvitui.NewFormRow(ui, "Sort &code", code))))
}
```

### KvitTextArea

Several lines of text, typed or read. KvitField's outline and error rule in the field form, no ground at all in the plain one, which is for a document filling a pane. `Underlay` draws behind the words in the text's coordinates, so a wash over a marked passage does not mean replacing the background. `Fit` makes the area ask for exactly the size of its text (`FitText`, or `FitTextAtLeastOffered` for unwrapped text that should fill the width offered), where it otherwise asks for three rows.

```go
func NewTextArea(ui *UI) *TextArea
```

| Field | Type | |
|---|---|---|
| `Field` | embedded | Everything a Field has. |
| `Plain` | `bool` | Plain draws a document filling a pane: no ground and no outline, since a whole-pane rectangle drawn as a field says there is something beside it. |
| `Mono` | `bool` | Mono draws the text in the monospace family, for source text and anything where a column has to line up. |
| `Underlay` | `func(gc *unison.Canvas, at func(index int) geom.Rect)` | Underlay draws behind the words, such as a wash behind a marked passage. |
| `Fit` | `TextFit` | Fit makes the area ask for exactly the size of its text, for read-only text shown whole inside a scrolling region; FitNone asks for three rows whatever it holds. |

*Resting, filled, monospace and in error*

```go
func textAreaStates(ui *kvitui.UI) unison.Paneler {
    message := kvitui.NewTextArea(ui)
    message.Label, message.Placeholder = "Message", "What happened"
    source := kvitui.NewTextArea(ui)
    source.Label, source.Mono, source.ReadOnly = "Source", true, true
    source.SetText("# Notes\n\nThe file as it stands.")
    summary := kvitui.NewTextArea(ui)
    summary.Label, summary.Error = "Summary", "Say what changed"
    summary.SetText("Fixed")
    return kvitui.Width(ui, kvitui.Px(280), kvitui.Column(ui, kvitui.SizeSpaceLoose, message, source, summary))
}
```

*Plain: a document filling a pane, with no ground of its own*

```go
func textAreaPlain(ui *kvitui.UI) unison.Paneler {
    source := kvitui.NewTextArea(ui)
    source.Label, source.Plain, source.Mono, source.ReadOnly = "Source", true, true, true
    source.SetText("# Notes\n\nA document has no edges to find:\nthe pane is its edge.")
    return kvitui.Width(ui, kvitui.Px(280), source)
}
```

*A wash behind a marked passage, drawn through `Underlay`*

```go
func textAreaUnderlay(ui *kvitui.UI) unison.Paneler {
    marked := kvitui.NewTextArea(ui)
    marked.Label, marked.Mono, marked.ReadOnly = "Reviewed source", true, true
    marked.SetText("one\ntwo\nthree")
    // A wash behind the second line, placed where the text says the fifth
    // character is.
    marked.Underlay = func(gc *unison.Canvas, at func(index int) geom.Rect) {
        box := at(4)
        box.Width = float32(ui.Interface.Px(40))
        gc.DrawRect(box, kvitui.Color(ui.Theme.Tokens().SelectionTint).Paint(gc, box, paintstyle.Fill))
    }
    return kvitui.Width(ui, kvitui.Px(280), marked)
}
```

*Fitted to its text, for read-only text shown whole*

```go
func textAreaFitted(ui *kvitui.UI) unison.Paneler {
    // Read-only text shown whole: the area is exactly as tall as its text at
    // the width it is given, for a scrolling region around it to scroll.
    output := kvitui.NewTextArea(ui)
    output.Label, output.Plain, output.Mono, output.ReadOnly = "Output", true, true, true
    output.Fit = kvitui.FitText
    output.SetText("ok   ledger   0.412s\nok   export   1.038s\nok   import   0.277s\nok   rules    0.090s\nok   report   0.731s")
    return kvitui.Width(ui, kvitui.Px(280), output)
}
```

### KvitSearchField

A field that filters something. Escape clears rather than reverting, and it announces its result count — filtering is the one interaction whose whole outcome happens somewhere else on the screen.

```go
func NewSearchField(ui *UI) *SearchField
```

| Field | Type | |
|---|---|---|
| `Field` | embedded | Everything a Field has. |
| `Matches` | `int` | Matches is how many things the filter left; below zero says nothing, for a filter whose result is not a countable list. |
| `MatchedNoun` | `string` | MatchedNoun is the word for one of them, "result" unless set. |
| `MatchedNounPlural` | `string` | MatchedNounPlural is the word for several; "" adds an s. |

Methods: `MatchPhrase`.

*Empty and filtering*

```go
func searchFieldStates(ui *kvitui.UI) unison.Paneler {
    empty := kvitui.NewSearchField(ui)
    empty.Placeholder = "Search transactions"
    filtering := kvitui.NewSearchField(ui)
    filtering.Placeholder = "Search transactions"
    filtering.SetText("harlow")
    filtering.Matches, filtering.MatchedNoun = 47, "transaction"
    // What a screen reader is told is a sentence: the digits grouped by the
    // reader's locale and the plural a word, so "250,000 entries" rather than
    // "250000 entry(s)". A noun that does not take an s says its own plural.
    year := kvitui.NewSearchField(ui)
    year.Placeholder = "Search entries"
    year.SetText("2026")
    year.Matches, year.MatchedNoun, year.MatchedNounPlural = 250000, "entry", "entries"
    return kvitui.Width(ui, kvitui.Px(220), kvitui.Column(ui, kvitui.SizeSpaceLoose, empty, filtering, year))
}
```

### KvitCheck

A checkbox in three states. The third — partial — is what a parent row shows when some of its children are checked; drawing that as unchecked loses the information and drawing it as checked is a lie.

```go
func NewCheck(ui *UI, label string) *Check
```

| Field | Type | |
|---|---|---|
| `Text` | `string` | Text is the box's label. |
| `Checked` | `bool` | Checked is the box's state. |
| `Partial` | `bool` | Partial says some of what the box stands for is checked; it is drawn with a dash, and a press checks the whole. |
| `OnChange` | `func(checked bool)` | OnChange runs after a press, with the new state. |
| `Name` | `string` | Name is what a screen reader calls a box with no words beside it, such as the one on each row of a table; the words unless set. |

Methods: `Focus`, `Hovered`, `KeyboardFocus`, `Pressed`, `SetTooltip`, `TooltipWords`.

*Off, on, partial and disabled*

```go
func checkStates(ui *kvitui.UI) unison.Paneler {
    drafts := kvitui.NewCheck(ui, "Include drafts")
    drafts.Checked = true
    some := kvitui.NewCheck(ui, "Some of these")
    some.Partial = true
    unavailable := kvitui.NewCheck(ui, "Not available")
    unavailable.SetEnabled(false)
    return kvitui.Column(ui, kvitui.SizeSpaceNear,
        kvitui.Left(kvitui.NewCheck(ui, "Include archived")), kvitui.Left(drafts), kvitui.Left(some), kvitui.Left(unavailable))
}
```

### KvitSelect

A choice from a list too long to lay out. For two to four self-evident options, KvitSegmented is right instead — a three-item dropdown hides two of the three answers for no reason. Compact draws the same choice as a quiet button with a leading symbol and the chosen value's words, for a filter stating its value such as a period; the field is for a choice on a form. Plain draws it as the value's words and a small arrow, with a ground only under the pointer, for a value repeated down a list, where each row states one answer and few rows get changed. An option's `Symbol`, or its `Picture` in place of it, is drawn before its words on its line in the list, as a KvitMenuItem's is, such as a project's icon in a list of projects. In a list with pictures the chosen line has its bullet or tick in a column before them and keeps its own picture; in one with symbols alone the bullet or tick takes the symbol's place. The closed select draws the chosen option's words alone; `ShowPicture` draws its `Picture` before them too, in the field, compact and plain forms, for a choice of things known by their pictures. A logo in one colour goes through `InkPicture`, which has it follow the theme and the words beside it. A screen reader hears the option's label either way. An option's `Mark` is one short word or letter at the end of its line in the list, drawn as a neutral KvitChip, for a second thing that helps to choose, such as L, M or S for the size of an agent; the marks of one list are one width and stand in a column, the chosen line keeps its own, and words too long for the list are cut before it. `MarkWords` says it in full, such as Large agent, and a screen reader hears that after the label. The system's menu on a Mac draws no marks, so there the line has the words in parentheses after its label. The closed select never draws a mark. KvitSegmented draws the `Picture` before a segment's words and ignores the `Symbol` and the `Mark`. `Commands` are lines after the options, below a separator, that run something rather than choose a value, such as Add account… at the end of a list of accounts, for the reader whose option is not there: choosing one leaves the chosen option and `OnChoose` alone, Up and Down on the closed select and typing pass over it, a screen reader hears it as a menu item rather than an option, and a select with no options but a command still opens to it.

```go
func NewSelect(ui *UI, label string, options ...Option) *Select
```

| Field | Type | |
|---|---|---|
| `Label` | `string` | Label names the choice, and the list that opens, for a screen reader, as written on both forms. |
| `Required` | `bool` | Required tells a screen reader that the reader has to choose something. |
| `Options` | `[]Option` | Options are the choices. |
| `Commands` | `[]MenuItem` | Commands are lines drawn after the options, below a separator, that run something rather than choose a value, such as "Add agent…" at the end of a list of agents, for the reader whose option is not there. |
| `Current` | `string` | Current is the Value of the chosen option. |
| `Placeholder` | `string` | Placeholder is what the select says while no option is chosen. |
| `Symbol` | `string` | Symbol is an optional meaning name drawn before the chosen option's words in the compact form, naming what the choice is about, such as calendar for a period. |
| `ShowPicture` | `bool` | ShowPicture draws the chosen option's Picture before its words in the closed select too, in the field, the compact and the plain form, for a choice of things known by their pictures, such as the programs that can run a task. |
| `Compact` | `bool` | Compact draws the select as a quiet button with the chosen option's words, for a filter stating its value, rather than as a full-width field. |
| `Plain` | `bool` | Plain draws the select as the chosen option's words and a small arrow, with no ground or border until the pointer is on it, for a value repeated down a list. |
| `OnChoose` | `func(value string)` | OnChoose runs after an option is chosen, with its value. |

Methods: `Choose`, `Focus`, `Hovered`, `KeyboardFocus`, `Pressed`, `SetTooltip`, `TooltipWords`.

*A currency picker*

```go
func selectCurrency(ui *kvitui.UI) unison.Paneler {
    var options []kvitui.Option
    for _, code := range []string{"GBP", "EUR", "USD", "JPY", "CHF", "SEK"} {
        options = append(options, kvitui.Option{Value: code, Label: code})
    }
    return kvitui.NewSelect(ui, "Currency", options...)
}
```

*Compact, a filter stating its value*

```go
func selectCompact(ui *kvitui.UI) unison.Paneler {
    // A filter that states its value: the quiet button with the calendar
    // before the period in force, opening the same list as the field form.
    period := kvitui.NewSelect(ui, "Period",
        kvitui.Option{Value: "all", Label: "All history"},
        kvitui.Option{Value: "month", Label: "Month"},
        kvitui.Option{Value: "custom", Label: "1–31 Jan 2026"})
    period.Symbol, period.Compact = "calendar", true
    return kvitui.Left(period)
}
```

*Plain, a value repeated down a list*

```go
func selectPlainRows(ui *kvitui.UI) unison.Paneler {
    // One value repeated down a list: each row reads along as a sentence, the
    // arrow says a press opens the list, and a press anywhere in the cell does.
    // The name of the column stands over the words, inset by as much as they
    // are. Words too long for the cell are cut, with the arrow still shown.
    options := []kvitui.Option{
        {Value: "project", Label: "Project"},
        {Value: "none", Label: "Not a project"},
        {Value: "home", Label: "Part of home-auto"},
        {Value: "accounts", Label: "Part of the household accounts archive"},
    }
    cell := kvitui.Px(160)
    row := func(name, current string) *kvitui.ListRow {
        what := kvitui.NewSelect(ui, name, options...)
        what.Plain, what.Current = true, current
        r := kvitui.NewListRow(ui, kvitui.FullWidth(kvitui.NewLabel(ui, name)), kvitui.Width(ui, cell, what))
        r.Label = name
        return r
    }
    heading := func(words string) *kvitui.Label {
        l := kvitui.NewLabel(ui, words)
        l.Role, l.Ink = kvitui.RoleSmall, kvitui.InkTextMuted
        return l
    }
    whatItIs := heading("What it is")
    whatItIs.SetBorder(kvitui.Insets(ui, nil, kvitui.PlainSelectInset, nil, nil))
    head := kvitui.NewListRow(ui, kvitui.FullWidth(heading("Folder")), kvitui.Width(ui, cell, whatItIs))
    head.Label = "Folder, What it is"
    return kvitui.Width(ui, kvitui.Px(420), kvitui.Column(ui, kvitui.Px(0), head,
        row("photo-sync", "project"), row("recipes", "project"), row("old-backups", "none"),
        row("thermostat-logs", "home"), row("ledger-exports", "accounts")))
}
```

*Options with a picture or a symbol on their lines in the list*

```go
func selectPictures(ui *kvitui.UI) unison.Paneler {
    // A choice of things with pictures of their own, such as projects: each
    // line of the list has the option's picture before its words, or its
    // symbol where it has none, and the chosen line has its mark in a column
    // before them. The closed select says the chosen option's words alone, unless
    // it is told to show the picture too.
    return kvitui.NewSelect(ui, "Move to",
        kvitui.Option{Value: "photo-sync", Label: "photo-sync", Picture: svgPicture()},
        kvitui.Option{Value: "recipes", Label: "recipes", Picture: pngPicture()},
        kvitui.Option{Value: "old-backups", Label: "old-backups", Symbol: "folder"})
}
```

*The chosen option's picture in the closed select: a field, a disabled one, compact and plain*

```go
func selectShowPicture(ui *kvitui.UI) unison.Paneler {
    // The same choice with the chosen option's picture before its words in
    // the closed select, for things the reader knows by their pictures: as a
    // field, disabled, as a quiet button and as plain words in a row of a
    // list. The last option has no picture, so its words stand where they
    // would without one.
    choice := func(current string) *kvitui.Select {
        c := kvitui.NewSelect(ui, "Move to",
            kvitui.Option{Value: "photo-sync", Label: "photo-sync", Picture: svgPicture()},
            kvitui.Option{Value: "recipes", Label: "recipes", Picture: widePicture()},
            kvitui.Option{Value: "old-backups", Label: "old-backups", Symbol: "folder"})
        c.ShowPicture, c.Current = true, current
        return c
    }
    field, off, compact, plain, none := choice("photo-sync"), choice("photo-sync"), choice("photo-sync"), choice("recipes"), choice("old-backups")
    off.SetEnabled(false)
    off.SetTooltip(func() string { return "The project is being moved." })
    compact.Compact = true
    plain.Plain, none.Plain = true, true
    width := kvitui.Px(180)
    return kvitui.Column(ui, kvitui.SizeSpace,
        kvitui.Row(ui, kvitui.SizeSpace, kvitui.Width(ui, width, field), kvitui.Width(ui, width, off)),
        kvitui.Row(ui, kvitui.SizeSpace, compact, kvitui.Width(ui, width, plain), kvitui.Width(ui, width, none)))
}
```

*The list opened: pictures before the words and a short mark at the end of each line but one*

```go
func selectMarks(ui *kvitui.UI) unison.Paneler {
    // Two things about each option help to choose it: its picture before the
    // words, and a letter at the end of its line, here the size of an agent.
    // MarkWords says the letter in full to a screen reader. The marks stand in a
    // column, the chosen line's too, and an option may have none. The closed
    // select never draws one.
    agent := kvitui.NewSelect(ui, "Agent",
        kvitui.Option{Value: "orbit", Label: "Orbit", Picture: svgPicture(), Mark: "L", MarkWords: "Large agent"},
        kvitui.Option{Value: "comet", Label: "Comet", Picture: kvitui.InkPicture(logoPicture(), nil), Mark: "M", MarkWords: "Medium agent"},
        kvitui.Option{Value: "comet-mini", Label: "Comet Mini", Picture: kvitui.InkPicture(logoPicture(), nil), Mark: "S", MarkWords: "Small agent"},
        kvitui.Option{Value: "ask", Label: "Ask each time", Symbol: "question"})
    agent.Current, agent.ShowPicture = "comet", true
    // The list, opened as a press on the select opens it, with room below for
    // it to open in.
    room := kvitui.Height(ui, kvitui.Px(160), unison.NewPanel())
    whenShown(room, func() {
        agent.PerformAccessibilityAction(accessibility.ActionRequest{Action: accessibility.Expand})
    })
    return kvitui.Width(ui, kvitui.Px(240), kvitui.Column(ui, kvitui.Px(0), agent, room))
}
```

*A command after the options, for an option that is not there*

```go
func selectCommand(ui *kvitui.UI) unison.Paneler {
    // A choice whose list may lack the option the reader wants: one line
    // after the options, below a separator, runs a command rather than
    // choosing, here opening the form to add an account. It leaves the
    // chosen option as it was, and Up and Down on the closed select pass
    // over it.
    account := kvitui.NewSelect(ui, "Account",
        kvitui.Option{Value: "everyday", Label: "Everyday"},
        kvitui.Option{Value: "savings", Label: "Savings"})
    account.Commands = []kvitui.MenuItem{{Text: "Add account", Asks: true, OnSelect: func() {}}}
    return account
}
```

### KvitCalendar

One month of days to choose from, with buttons to the month before and after and one to today: the panel a scheduling page shows while the reader works, and the one a KvitCalendarPicker opens. `Mode` is `CalendarSingle` for one day in `Date`, or `CalendarRange` for a start and an end in `Start` and `End`: the first day chosen is the start, the second completes the range, and a day chosen before the start swaps the two. `Min` and `Max` bound the days that can be chosen, drawn disabled outside them, and `WeekStartsOn` sets the first column. The grid is one stop in the Tab order: the arrows move by a day or a week, Home and End to the ends of the week, Page Up and Page Down by a month and Shift with them by a year, moving to a month without the day lands on its last day, and Space or Return chooses. While a range waits for its second day, the days between it and the pointer are tinted. The chosen day is filled and bold, today is bold with a bar under its number, and a screen reader is told the whole date of every day. `Choose`, `ChooseRange` and `Show` change the choice and the month shown; `OnChoose` runs after a day is chosen. The footer's other button clears the choice. The month heading opens a months view, its year stepped by the header's buttons, for dates far off. Dates are written in the reader's language where the calendar has a form for it. `WeekNumbers` shows each row's ISO week number at its head. `TwoMonths` shows the next month beside the shown one, each keeping only its own days. `ShowPresets` adds Today, Last 7 days and Last 30 days, each ending today, and This week, the whole week today stands in including its future days, above the footer in range mode, held inside `Min` and `Max`, the matching one marked. `CustomPresets` adds ranges the app supplies to the same row. `MarkDay` marks the days that stand apart, weekends or a holiday: the number bold with a dot beside it, and the mark told after the date. `DisabledWeekdays` takes weekdays out of choice, drawn disabled and stepped past. `ShowMarkLegend` names the marks on show under the grid. `MarkedSpans` marks a run of days alike, ahead of `MarkDay`, each span standing with its own tone and shape where the app sets them. `HighlightThisWeek` draws a bar under every day of today's week. `ShowDayOfYear` states the chosen day's place in its year in the footer. In a system look the days are drawn as the system draws its calendar: the chosen day filled with the accent, today ringed in it, the range between tinted across.

```go
func NewCalendar(ui *UI, label string) *Calendar
```

| Field | Type | |
|---|---|---|
| `Label` | `string` |  |
| `Mode` | `CalendarMode` | Mode is CalendarSingle or CalendarRange. |
| `Date` | `time.Time` | Date is the chosen day in CalendarSingle; zero is no choice yet. |
| `Start` | `time.Time` | Start and End are the chosen range in CalendarRange. |
| `End` | `time.Time` | Start and End are the chosen range in CalendarRange. |
| `Min` | `time.Time` | Min and Max bound the days that can be chosen: a day outside them is drawn disabled and the arrows stop there. |
| `Max` | `time.Time` | Min and Max bound the days that can be chosen: a day outside them is drawn disabled and the arrows stop there. |
| `WeekStartsOn` | `time.Weekday` | WeekStartsOn is the first column of the grid, Sunday unless set. |
| `WeekNumbers` | `bool` | WeekNumbers shows the week's number at the head of each row, in the ISO week reckoning, for apps that plan by week. |
| `TwoMonths` | `bool` | TwoMonths shows the month after the shown one beside it, for choosing a range that crosses a month end without paging. |
| `ShowPresets` | `bool` | ShowPresets shows preset ranges above the footer, in range mode: Today, This week, Last 7 days and Last 30 days. |
| `CustomPresets` | `[]CalendarPreset` | CustomPresets are preset ranges the app supplies, shown in the same row after the built-in ones, in range mode, whether or not ShowPresets is set. |
| `DisabledWeekdays` | `[]time.Weekday` | DisabledWeekdays are the weekdays that cannot be chosen, such as Sunday for a calendar that closes on Sundays. |
| `MarkedSpans` | `[]CalendarSpan` | MarkedSpans are runs of days marked alike. |
| `MarkDay` | `func(day time.Time) string` | MarkDay says what a day is, where days stand apart: weekends, a holiday, a deadline. |
| `HighlightThisWeek` | `bool` | HighlightThisWeek draws a bar under every day of the week today stands in, by WeekStartsOn, as today has its own bar under its number. |
| `ShowDayOfYear` | `bool` | ShowDayOfYear states the chosen day's place in its year in the footer: "Day 349", or for a range "Days 350–354". |
| `ShowMarkLegend` | `bool` | ShowMarkLegend shows, under the grid, one entry for each mark the months on show carry: the mark's dot and its words. |
| `OnChoose` | `func()` | OnChoose runs after a day is chosen, in a range after the first day and again after the second completes it. |

Methods: `ActiveDay`, `ChooseRange`, `Choose`, `Clear`, `SetEnabled`, `Show`, `ShownMonth`.

*One day chosen*

```go
func calendarSingle(ui *kvitui.UI) unison.Paneler {
    cal := kvitui.NewCalendar(ui, "Start date")
    cal.Date = time.Date(2026, time.December, 15, 0, 0, 0, 0, time.Local)
    return kvitui.Left(cal)
}
```

*A range chosen*

```go
func calendarRange(ui *kvitui.UI) unison.Paneler {
    cal := kvitui.NewCalendar(ui, "Stay")
    cal.Mode = kvitui.CalendarRange
    cal.Start = time.Date(2026, time.December, 16, 0, 0, 0, 0, time.Local)
    cal.End = time.Date(2026, time.December, 20, 0, 0, 0, 0, time.Local)
    return kvitui.Left(cal)
}
```

*Bounded by a first and a last day*

```go
func calendarBounds(ui *kvitui.UI) unison.Paneler {
    cal := kvitui.NewCalendar(ui, "Start date")
    cal.Min = time.Date(2026, time.December, 10, 0, 0, 0, 0, time.Local)
    cal.Max = time.Date(2026, time.December, 20, 0, 0, 0, 0, time.Local)
    cal.Date = time.Date(2026, time.December, 15, 0, 0, 0, 0, time.Local)
    return kvitui.Left(cal)
}
```

*With week numbers*

```go
func calendarWeekNumbers(ui *kvitui.UI) unison.Paneler {
    cal := kvitui.NewCalendar(ui, "Start date")
    cal.WeekNumbers = true
    cal.Date = time.Date(2026, time.December, 15, 0, 0, 0, 0, time.Local)
    return kvitui.Left(cal)
}
```

*Two months side by side*

```go
func calendarTwoMonths(ui *kvitui.UI) unison.Paneler {
    cal := kvitui.NewCalendar(ui, "Stay")
    cal.Mode = kvitui.CalendarRange
    cal.TwoMonths = true
    cal.Start = time.Date(2026, time.December, 30, 0, 0, 0, 0, time.Local)
    cal.End = time.Date(2027, time.January, 2, 0, 0, 0, 0, time.Local)
    return kvitui.Left(cal)
}
```

*With preset ranges*

```go
func calendarPresets(ui *kvitui.UI) unison.Paneler {
    today := time.Now()
    cal := kvitui.NewCalendar(ui, "Stay")
    cal.Mode = kvitui.CalendarRange
    cal.ShowPresets = true
    cal.Start = today.AddDate(0, 0, -29)
    cal.End = today
    return kvitui.Left(cal)
}
```

*Marked days: weekends and a holiday*

```go
func calendarMarks(ui *kvitui.UI) unison.Paneler {
    // Days that stand apart: weekends, and the holiday between them. A
    // marked day's number is bold with a dot beside it, and a screen
    // reader is told the mark after the date.
    cal := kvitui.NewCalendar(ui, "Start date")
    cal.ShowMarkLegend = true
    cal.Date = time.Date(2026, time.December, 15, 0, 0, 0, 0, time.Local)
    cal.MarkDay = func(day time.Time) string {
        switch {
        case day.Month() == time.December && day.Day() == 25:
            return "Holiday"
        case day.Weekday() == time.Saturday || day.Weekday() == time.Sunday:
            return "Weekend"
        default:
            return ""
        }
    }
    return kvitui.Left(cal)
}
```

*Preset ranges supplied by the app*

```go
func calendarCustomPresets(ui *kvitui.UI) unison.Paneler {
    // The app's own ranges after the built-in ones, in the same row. The
    // one matching the choice is marked.
    cal := kvitui.NewCalendar(ui, "Stay")
    cal.Mode = kvitui.CalendarRange
    cal.ShowPresets = true
    cal.CustomPresets = []kvitui.CalendarPreset{
        {Label: "Pay period", Start: time.Date(2026, time.December, 16, 0, 0, 0, 0, time.Local),
            End: time.Date(2026, time.December, 20, 0, 0, 0, 0, time.Local)},
    }
    cal.Start = time.Date(2026, time.December, 16, 0, 0, 0, 0, time.Local)
    cal.End = time.Date(2026, time.December, 20, 0, 0, 0, 0, time.Local)
    return kvitui.Left(cal)
}
```

*Sundays cannot be chosen*

```go
func calendarSundaysOff(ui *kvitui.UI) unison.Paneler {
    // Sundays cannot be chosen: drawn disabled, stepped past by the
    // arrow keys, and refused in typed words.
    cal := kvitui.NewCalendar(ui, "Start date")
    cal.DisabledWeekdays = []time.Weekday{time.Sunday}
    cal.Date = time.Date(2026, time.December, 19, 0, 0, 0, 0, time.Local)
    return kvitui.Left(cal)
}
```

*This week underlined*

```go
func calendarThisWeek(ui *kvitui.UI) unison.Paneler {
    // Today's week underlined: a hairline under each of its days, today
    // keeping its thicker bar over the line.
    cal := kvitui.NewCalendar(ui, "Start date")
    cal.HighlightThisWeek = true
    cal.Date = time.Now()
    return kvitui.Left(cal)
}
```

*A span of days marked alike*

```go
func calendarSpanMarks(ui *kvitui.UI) unison.Paneler {
    // A run of days marked alike: the span's label stands on each of
    // them, ahead of what MarkDay answers, and in the legend.
    cal := kvitui.NewCalendar(ui, "Start date")
    cal.ShowMarkLegend = true
    cal.Date = time.Date(2026, time.December, 15, 0, 0, 0, 0, time.Local)
    cal.MarkedSpans = []kvitui.CalendarSpan{
        {Label: "Winter trip", Tone: kvitui.ToneWarning, Shape: kvitui.ShapeDiamond,
            Start: time.Date(2026, time.December, 24, 0, 0, 0, 0, time.Local),
            End:   time.Date(2026, time.December, 27, 0, 0, 0, 0, time.Local)},
    }
    cal.MarkDay = func(day time.Time) string {
        if day.Month() == time.December && day.Day() == 25 {
            return "Holiday"
        }
        return ""
    }
    return kvitui.Left(cal)
}
```

### KvitCalendarPicker

A field showing the chosen date or range, with a calendar symbol at its end, for a form: pressing its calendar button, or Down in the field, opens a KvitCalendar in a popover under the field (above it where below would run off the window), and Escape or a press outside closes it. Space and Return in the field keep their field meanings: Return takes the typed words as the choice. In a single calendar choosing a day closes the popover; in a range it stays for the second day and closes when the range is complete. `Mode`, `Date`, `Start`, `End`, `Min`, `Max` and `WeekStartsOn` are the calendar's, and `Placeholder` says what the field shows while nothing is chosen, in a placeholder's faint ink where `Select a date` or `Select dates` stands by default. A range half chosen stays half chosen if the popover closes early: the field shows its start and an ellipsis. `OnChoose` runs after every day chosen or cleared, a range's first day included. The date may also be typed in the field, in the form it shows — in the reader's language where the calendar has a form for it — or year-first such as 2026-12-15, taken on Return or when the field is left; words that are not a date, or a date outside `Min` and `Max`, become the field's error and leave the choice as it was, and empty words clear it. `TwoMonths` and `ShowPresets` pass to the calendar it opens, as `WeekNumbers` does. `ShowTime` adds hour and minute steppers under that calendar, an AM/PM toggle at each row's end where the locale writes the 12-hour clock, and Done beside them; stepping an hour or minute past midnight there moves the date with it, where that day can be chosen: the chosen times then carry their time of day, typed words may end in a time such as 2026-12-15 14:30 (at midnight without one), and choosing a day in a single picker leaves the popover open for the time to be set. `MinuteStep` steps its minute steppers by more than a minute, 10 or 15 for the ten minutes or the quarter hour. `ShowDayOfYear` states the chosen date's place in its year beside it in the field, and the words are read back without it. `ShowSeconds` adds seconds steppers beside them, carried in the chosen times and in typed words, and `SecondStep` steps them by five seconds or another divisor of the minute. `DisabledWeekdays`, `ShowMarkLegend`, `HighlightThisWeek`, `MarkedSpans` and `MarkDay` pass to its calendar as a Calendar's do. In a system look the field is drawn as the system's text field, with the calendar button at its end.

```go
func NewCalendarPicker(ui *UI, label string) *CalendarPicker
```

| Field | Type | |
|---|---|---|
| `Field` | embedded | Everything a Field has. |
| `Mode` | `CalendarMode` | Mode is CalendarSingle or CalendarRange. |
| `Date` | `time.Time` | Date is the chosen day in CalendarSingle; zero is no choice yet. |
| `Start` | `time.Time` | Start and End are the chosen range in CalendarRange. |
| `End` | `time.Time` | Start and End are the chosen range in CalendarRange. |
| `Min` | `time.Time` | Min and Max bound the days that can be chosen, as a Calendar's do. |
| `Max` | `time.Time` | Min and Max bound the days that can be chosen, as a Calendar's do. |
| `WeekStartsOn` | `time.Weekday` | WeekStartsOn is the first column of the calendar it opens. |
| `WeekNumbers` | `bool` | WeekNumbers shows week numbers in the calendar it opens, as a Calendar's do. |
| `TwoMonths` | `bool` | TwoMonths shows two months side by side in the calendar it opens, as a Calendar's do. |
| `ShowPresets` | `bool` | ShowPresets shows preset ranges in the calendar it opens, as a Calendar's do. |
| `CustomPresets` | `[]CalendarPreset` | CustomPresets are preset ranges the app supplies in the calendar it opens, as a Calendar's are. |
| `MarkDay` | `func(day time.Time) string` | MarkDay marks days in the calendar it opens, as a Calendar's does. |
| `DisabledWeekdays` | `[]time.Weekday` | DisabledWeekdays are the weekdays that cannot be chosen in the calendar it opens, as a Calendar's are. |
| `ShowMarkLegend` | `bool` | ShowMarkLegend shows the marks' legend under the calendar it opens, as a Calendar's does. |
| `HighlightThisWeek` | `bool` | HighlightThisWeek highlights today's week in the calendar it opens, as a Calendar's does. |
| `ShowDayOfYear` | `bool` | ShowDayOfYear states the chosen day's place in its year in the footer: "Day 349", or for a range "Days 350–354", in the reader's grouping of the number. |
| `MarkedSpans` | `[]CalendarSpan` | MarkedSpans are runs of days marked alike in the calendar it opens, as a Calendar's are. |
| `MinuteStep` | `int` | MinuteStep is how far the minute steppers step, where ShowTime asks for them: 15 for the quarter hour. |
| `ShowTime` | `bool` | ShowTime adds a time choice under the calendar it opens, hour and minute steppers with Done beside them. |
| `ShowSeconds` | `bool` | ShowSeconds adds a seconds stepper beside each minute stepper, where ShowTime is set. |
| `SecondStep` | `int` | SecondStep is how far the seconds steppers step, where ShowSeconds asks for them: 5 steps by five seconds. |
| `OnChoose` | `func()` | OnChoose runs after a day is chosen or cleared, when the fields already hold it. |

Methods: `Calendar`, `Close`, `Open`, `Opened`, `SetEnabled`.

*A date*

```go
func calendarPickerDate(ui *kvitui.UI) unison.Paneler {
    picker := kvitui.NewCalendarPicker(ui, "Start date")
    picker.Date = time.Date(2026, time.December, 15, 0, 0, 0, 0, time.Local)
    return kvitui.Width(ui, kvitui.Px(220), picker)
}
```

*A range of dates*

```go
func calendarPickerRange(ui *kvitui.UI) unison.Paneler {
    picker := kvitui.NewCalendarPicker(ui, "Stay")
    picker.Mode = kvitui.CalendarRange
    picker.Start = time.Date(2026, time.December, 16, 0, 0, 0, 0, time.Local)
    picker.End = time.Date(2026, time.December, 20, 0, 0, 0, 0, time.Local)
    return kvitui.Width(ui, kvitui.Px(280), picker)
}
```

*Nothing chosen, and unusable*

```go
func calendarPickerEmpty(ui *kvitui.UI) unison.Paneler {
    empty := kvitui.NewCalendarPicker(ui, "Start date")
    disabled := kvitui.NewCalendarPicker(ui, "End date")
    disabled.Date = time.Date(2026, time.December, 20, 0, 0, 0, 0, time.Local)
    disabled.SetEnabled(false)
    return kvitui.Column(ui, kvitui.SizeSpace,
        kvitui.Width(ui, kvitui.Px(220), empty),
        kvitui.Width(ui, kvitui.Px(220), disabled))
}
```

*Words typed, and words that are not a date*

```go
func calendarPickerTyped(ui *kvitui.UI) unison.Paneler {
    // Words typed and not yet taken stand as typed; words that are not a
    // date become the field's error when the field is left, leaving the
    // choice it held before them.
    typed := kvitui.NewCalendarPicker(ui, "Start date")
    typed.SetText("2026-12-15")
    bad := kvitui.NewCalendarPicker(ui, "End date")
    bad.SetText("tomorrow")
    bad.Error = "Enter a date such as Dec 15, 2026, or 2026-12-15."
    return kvitui.Column(ui, kvitui.SizeSpace,
        kvitui.Width(ui, kvitui.Px(220), typed),
        kvitui.Width(ui, kvitui.Px(220), bad))
}
```

*Two months in its calendar*

```go
func calendarPickerTwoMonths(ui *kvitui.UI) unison.Paneler {
    picker := kvitui.NewCalendarPicker(ui, "Stay")
    picker.Mode = kvitui.CalendarRange
    picker.TwoMonths = true
    picker.Start = time.Date(2026, time.December, 30, 0, 0, 0, 0, time.Local)
    picker.End = time.Date(2027, time.January, 2, 0, 0, 0, 0, time.Local)
    return kvitui.Width(ui, kvitui.Px(320), picker)
}
```

*Preset ranges in its calendar*

```go
func calendarPickerPresets(ui *kvitui.UI) unison.Paneler {
    today := time.Now()
    picker := kvitui.NewCalendarPicker(ui, "Stay")
    picker.Mode = kvitui.CalendarRange
    picker.ShowPresets = true
    picker.Start = today.AddDate(0, 0, -6)
    picker.End = today
    return kvitui.Width(ui, kvitui.Px(320), picker)
}
```

*A date and a time*

```go
func calendarPickerDateTime(ui *kvitui.UI) unison.Paneler {
    // A date and its time together: the field shows both, and typed
    // words may carry the time after the date.
    chosen := kvitui.NewCalendarPicker(ui, "Appointment")
    chosen.ShowTime = true
    chosen.Date = time.Date(2026, time.December, 15, 14, 30, 0, 0, time.Local)
    typed := kvitui.NewCalendarPicker(ui, "Departure")
    typed.ShowTime = true
    typed.SetText("2026-12-15 14:30")
    return kvitui.Column(ui, kvitui.SizeSpace,
        kvitui.Width(ui, kvitui.Px(280), chosen),
        kvitui.Width(ui, kvitui.Px(280), typed))
}
```

*Minutes stepped by the quarter hour*

```go
func calendarPickerQuarterHour(ui *kvitui.UI) unison.Paneler {
    // The minute steppers in its popover step by the quarter hour, and
    // stand on the nearest quarter to the chosen time.
    picker := kvitui.NewCalendarPicker(ui, "Appointment")
    picker.ShowTime = true
    picker.MinuteStep = 15
    picker.Date = time.Date(2026, time.December, 15, 14, 30, 0, 0, time.Local)
    return kvitui.Width(ui, kvitui.Px(280), picker)
}
```

*A date and a full time*

```go
func calendarPickerSeconds(ui *kvitui.UI) unison.Paneler {
    // A date and a full time: seconds stepped beside the minutes in its
    // popover, and carried in typed words.
    picker := kvitui.NewCalendarPicker(ui, "Departure")
    picker.ShowTime = true
    picker.ShowSeconds = true
    picker.Date = time.Date(2026, time.December, 15, 14, 30, 15, 0, time.Local)
    return kvitui.Width(ui, kvitui.Px(320), picker)
}
```

*Seconds stepped by five*

```go
func calendarPickerCoarserSeconds(ui *kvitui.UI) unison.Paneler {
    // Its seconds steppers step by five seconds, standing on the
    // nearest five to the chosen time.
    picker := kvitui.NewCalendarPicker(ui, "Departure")
    picker.ShowTime = true
    picker.ShowSeconds = true
    picker.SecondStep = 5
    picker.Date = time.Date(2026, time.December, 15, 14, 30, 15, 0, time.Local)
    return kvitui.Width(ui, kvitui.Px(320), picker)
}
```

*The day of the year beside the date*

```go
func calendarPickerDayOfYear(ui *kvitui.UI) unison.Paneler {
    // The chosen date's place in its year stands beside it in the
    // field, and the words are read back without it.
    picker := kvitui.NewCalendarPicker(ui, "Start date")
    picker.ShowDayOfYear = true
    picker.Date = time.Date(2026, time.December, 15, 0, 0, 0, 0, time.Local)
    return kvitui.Width(ui, kvitui.Px(320), picker)
}
```

### KvitTab

One tab in a row of them. In Kvit's look the selected tab is marked by an underline as well as by colour and weight, since selection shown by colour alone is the most common place the rule gets broken. A system look marks it as the system does. `Explanation` is one sentence saying what the view behind the tab shows, which two or three words cannot.

```go
func NewTab(ui *UI, label string) *Tab
```

| Field | Type | |
|---|---|---|
| `Text` | `string` | Text names the view, in sentence case: kvit-ui writes it in title case on the macOS form (WRD-6). |
| `Selected` | `bool` | Selected marks the tab whose view is showing. |
| `Count` | `int` | Count is how many things the view holds, drawn beside the name; below zero draws none. |
| `Explanation` | `string` | Explanation says in one sentence what the view shows, which two or three words on a tab cannot. |
| `OnClick` | `func()` | OnClick runs when the tab is pressed. |

Methods: `Focus`, `Hovered`, `KeyboardFocus`, `Pressed`, `SetTooltip`, `TooltipWords`.

*Selected, counted and plain*

```go
func tabForms(ui *kvitui.UI) unison.Paneler {
    all := kvitui.NewTab(ui, "All")
    all.Selected, all.Count = true, 1284
    uncategorised := kvitui.NewTab(ui, "Uncategorised")
    uncategorised.Count = 47
    return kvitui.Row(ui, kvitui.Px(0), all, uncategorised, kvitui.NewTab(ui, "Disputed"))
}
```

*Each tab saying what its view shows*

```go
func tabExplanations(ui *kvitui.UI) unison.Paneler {
    changes := kvitui.NewTab(ui, "Changes")
    changes.Selected = true
    changes.Explanation = "What this version changed."
    source := kvitui.NewTab(ui, "Source")
    source.Explanation = "The file as plain text."
    history := kvitui.NewTab(ui, "History")
    history.Explanation = "Every version and who wrote it."
    return kvitui.Row(ui, kvitui.Px(0), changes, source, history)
}
```

### KvitCommand

One thing the app can do, made once and offered on a menu line, a button, a symbol button and a key, so it has one name, one symbol and one shortcut everywhere and is disabled everywhere at once. A standard command (`Std`) takes its platform name and keys by itself: an app with Save answers Ctrl+S on Windows and Linux and Cmd-S on a Mac. A window answers the keys of the commands added to it, refuses a key that is taken, and leaves typing keys to a focused text field.

| Field | Type | |
|---|---|---|
| `Name` | `string` | Name is what the command is called everywhere: a verb first, in sentence case, "Export…" with the ellipsis left to Asks. |
| `Std` | `StdCommand` | Std names a standard command, StdNone for the app's own. |
| `Symbol` | `string` | Symbol is the meaning name of its symbol, drawn on a symbol button and before the words in a menu on the Windows form, unless the menu line is one of a set of options (MenuItem.Radio); a standard command has its standard one unless set. |
| `Shortcut` | `Shortcut` | Shortcut is the app's own key for the command; a standard command's keys are the form's standard ones, and this adds one more. |
| `Asks` | `bool` | Asks marks a command that asks for more before it acts, a dialog, a chooser or a confirmation: its name gains "…" on both forms (WRD-4). |
| `OpensWindow` | `bool` | OpensWindow marks a command whose whole job is to show a window, such as Settings: "…" on the macOS form only (WRD-4). |
| `Explanation` | `string` | Explanation is one sentence the name cannot say, such as why the command cannot act now: a tooltip's second line and the description a screen reader is told. |
| `Enabled` | `func() bool` | Enabled reports whether the command can act now; nil is always. |
| `Checked` | `func() bool` | Checked makes the command a switch, reporting whether it is on now: a tick on its menu line and a checked button. |
| `FindBar` | `bool` | FindBar, on a Find command (Std: StdFind), says the command opens a find bar of the app's own, apart from the window's search field: it takes only Find's first key on each form, Ctrl+F or Cmd-F, and the Windows form's Ctrl+E still goes to the search field (KEY-13). |
| `TurnOn` | `string` | TurnOn and TurnOff are a switch's words on the macOS form, where the menu line says what choosing it does: "Show sidebar" while it is off, "Hide sidebar" while it is on. |
| `TurnOff` | `string` | TurnOn and TurnOff are a switch's words on the macOS form, where the menu line says what choosing it does: "Show sidebar" while it is off, "Hide sidebar" while it is on. |
| `Run` | `func()` | Run does it. |

Methods: `CanRun`, `Do`, `FirstShortcut`, `IsChecked`, `Label`, `Plain`, `Shortcuts`, `SymbolName`.

*One command as a button, a symbol button and a menu line*

```go
func commandEverywhere(ui *kvitui.UI) unison.Paneler {
    export := &kvitui.Command{Name: "Export statement", Asks: true, Symbol: "external",
        Shortcut: kvitui.Keys(unison.KeyE, kvitui.ModPrimary|kvitui.ModShift), Run: func() {}}
    stage := kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(60), unison.NewPanel()))
    whenShown(stage, func() {
        ui.ShowMenuAt(stage, geom.Rect{}, "Statement", []kvitui.MenuItem{{Command: export}})
    })
    return kvitui.Column(ui, kvitui.SizeSpace,
        kvitui.Row(ui, kvitui.SizeSpace, kvitui.NewCommandButton(ui, export), kvitui.NewCommandIconButton(ui, export)), stage)
}
```

*Standard commands, with the form's names and keys*

```go
func commandStandard(ui *kvitui.UI) unison.Paneler {
    run := func() {}
    stage := kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(150), unison.NewPanel()))
    whenShown(stage, func() {
        ui.ShowMenuAt(stage, geom.Rect{}, "Edit", []kvitui.MenuItem{
            {Command: &kvitui.Command{Std: kvitui.StdUndo, Run: run}},
            {Command: &kvitui.Command{Std: kvitui.StdRedo, Run: run}},
            {Separator: true},
            {Command: &kvitui.Command{Std: kvitui.StdSelectAll, Run: run}},
            {Command: &kvitui.Command{Std: kvitui.StdFind, Run: run}},
        })
    })
    return stage
}
```

### KvitMenuBar

A main window's menus, built from its commands, with each platform's standard menus in its standard order: File, Edit, View, the app's menus, Tools and Help drawn in the window on Windows and Linux, with access keys, Alt and F10; the app menu, File, Edit, View, the app's menus, Window and Help in the system's bar on a Mac. Standard commands go to their places by themselves.

```go
func NewMenuBar(ui *UI) *MenuBar
```

Methods: `AddMenuFunc`, `AddMenu`, `AddToFunc`, `AddTo`, `Add`, `Commands`, `Menus`, `OpenMenu`.

*A window's command surfaces: the menu bar and a toolbar*

```go
func menuBarWindow(ui *kvitui.UI) unison.Paneler {
    bar, tools := windowSurfaces(ui)
    body := kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(40), unison.NewPanel()))
    return kvitui.FullWidth(kvitui.Column(ui, kvitui.SizeSpace, kvitui.FullWidth(bar), kvitui.FullWidth(tools), body))
}
```

*The View menu: the parts of the window first, then the standard lines*

```go
func menuBarOpened(ui *kvitui.UI) unison.Paneler {
    bar, _ := windowSurfaces(ui)
    stage := kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(150), unison.NewPanel()))
    // The View menu, opened once the bar is in a window: the window's own
    // parts first, then the standard lines.
    whenShown(stage, func() {
        for i, m := range bar.Menus() {
            if m.Title == "&View" || m.Title == "View" {
                bar.OpenMenu(i)
            }
        }
    })
    return kvitui.FullWidth(kvitui.Column(ui, kvitui.Px(0), kvitui.FullWidth(bar), stage))
}
```

### KvitToolbar

The commands for a window's main tasks, in leading, centre and trailing groups, added in order of importance. Too narrow for them all, it first moves the words into the tooltips and then the least important commands into a More menu, so every command stays reachable at any width.

```go
func NewToolbar(ui *UI, label string) *Toolbar
```

| Field | Type | |
|---|---|---|
| `Label` | `string` | Label names the toolbar for a screen reader: "Statement". |
| `Words` | `bool` | Words shows each command's words beside its symbol, where there is room, on the Windows form (CMD-22). |

Methods: `AddMenu`, `Add`, `Commands`, `InMore`.

*Wide, with words; narrow, with a More menu*

```go
func toolbarWideAndNarrow(ui *kvitui.UI) unison.Paneler {
    _, wide := windowSurfaces(ui)
    _, narrow := windowSurfaces(ui)
    return kvitui.FullWidth(kvitui.Column(ui, kvitui.SizeSpaceLoose,
        kvitui.FullWidth(wide), kvitui.Width(ui, kvitui.Px(150), narrow)))
}
```

### KvitMenuButton

A button with a down-arrow that opens a menu of three or more commands refining its own action. One or two commands are buttons of their own.

```go
func NewMenuButton(ui *UI, label string, items ...MenuItem) *MenuButton
```

| Field | Type | |
|---|---|---|
| `Button` | embedded | Everything a Button has. |
| `Items` | `[]MenuItem` | Items are the menu's lines. |

Methods: `Focus`, `Hovered`, `KeyboardFocus`, `Pressed`, `SetTooltip`, `TooltipWords`.

*Three ways to sort*

```go
func menuButtonRefinements(ui *kvitui.UI) unison.Paneler {
    run := func() {}
    sort := kvitui.NewMenuButton(ui, "Sort",
        kvitui.MenuItem{Text: "By date", Radio: true, Checked: true, OnSelect: run},
        kvitui.MenuItem{Text: "By payee", Radio: true, OnSelect: run},
        kvitui.MenuItem{Text: "By amount", Radio: true, OnSelect: run})
    return sort
}
```

### KvitSplitButton

Variants of one command: the main part runs the variant it shows, the arrow opens them all. On Windows and Linux the main part runs the variant last chosen; on a Mac the likeliest, unless `RememberLast` is set. `NewToggleSplitButton` is for a feature that is on or off and comes in styles: the main part turns it on and off, the menu picks the style, and choosing a style turns it on. `Form` draws both parts in a button's form; a filled split button is the action the screen is for, and a toggle split button stays outlined, since a fill cannot show whether its feature is on.

```go
func NewSplitButton(ui *UI, variants ...*Command) *SplitButton
func NewToggleSplitButton(ui *UI, toggle *Command, styles ...*Command) *SplitButton
```

| Field | Type | |
|---|---|---|
| `Variants` | `[]*Command` | Variants are the commands the button offers, the likeliest first; a toggle split button's styles. |
| `Current` | `int` | Current is the variant the main part runs, or the style in use. |
| `Toggle` | `*Command` | Toggle is a toggle split button's switch: a command whose Checked says whether the feature is on and whose Run turns it on or off. |
| `RememberLast` | `bool` | RememberLast makes the main part run the variant last chosen on the macOS form too. |
| `MenuLabel` | `string` | MenuLabel names the arrow for a screen reader and its tooltip. |
| `Form` | `ButtonForm` | Form is how both parts look: ordinary, primary, quiet or flat. |

*Three export formats*

```go
func splitButtonVariants(ui *kvitui.UI) unison.Paneler {
    run := func() {}
    split := kvitui.NewSplitButton(ui,
        &kvitui.Command{Name: "Export as CSV", Run: run},
        &kvitui.Command{Name: "Export as PDF", Run: run},
        &kvitui.Command{Name: "Export as OFX", Run: run})
    split.MenuLabel = "Choose format"
    return split
}
```

*Bullets, turned on and off, in three styles*

```go
func toggleSplitButtonStyles(ui *kvitui.UI) unison.Paneler {
    // The main part turns the bullets on and off, and shows them on here;
    // the menu picks how they look, and choosing a style turns them on.
    on := true
    bullets := &kvitui.Command{Name: "Bullets", Symbol: "list-bullets",
        Checked: func() bool { return on }, Run: func() { on = !on }}
    run := func() {}
    return kvitui.NewToggleSplitButton(ui, bullets,
        &kvitui.Command{Name: "Dot bullets", Run: run},
        &kvitui.Command{Name: "Dash bullets", Run: run},
        &kvitui.Command{Name: "Arrow bullets", Run: run})
}
```

*Filled, for the action the screen is for*

```go
func splitButtonPrimary(ui *kvitui.UI) unison.Paneler {
    // Both parts take the fill, parted by a soft line.
    run := func() {}
    imports := kvitui.NewSplitButton(ui,
        &kvitui.Command{Name: "Import from bank", Run: run},
        &kvitui.Command{Name: "Import from file", Run: run},
        &kvitui.Command{Name: "Import from clipboard", Run: run})
    imports.MenuLabel = "Choose source"
    imports.Form = kvitui.ButtonPrimary
    return imports
}
```

### KvitChoiceButton

A button with a choice of value fused to its right side, drawn as one control: the button runs the action with the value the choice shows, and the choice opens the list of values, where choosing one changes the value without running anything. It is for an action repeated with a setting changed less often, such as how many items Measure takes. When each value is an action of its own, run as it is chosen, KvitSplitButton is right instead.

```go
func NewChoiceButton(ui *UI, label, choiceLabel string, options ...Option) *ChoiceButton
```

| Field | Type | |
|---|---|---|
| `Command` | `*Command` | Command, when set, is what the button runs, as a Button's is: its words, symbol, explanation and whether it can act come from the command, and its Run reads Current for the value. |
| `Text` | `string` | Text is what the button says, in sentence case: kvit-ui writes it in title case on the macOS form (WRD-6). |
| `Form` | `ButtonForm` | Form is how both parts look: ordinary, primary, quiet or flat. |
| `Danger` | `bool` | Danger draws both parts in the danger colour. |
| `Symbol` | `string` | Symbol is an optional meaning name drawn before the button's words. |
| `Busy` | `bool` | Busy says the action is running: the button's words change to BusyText, as a Button's do. |
| `BusyText` | `string` | BusyText is what the busy button says: an -ing phrase naming the work, such as "Measuring…" (WRD-25). |
| `Explanation` | `string` | Explanation is one sentence the words cannot say: why the button is disabled, or what pressing it does. |
| `ChoiceLabel` | `string` | ChoiceLabel names the choice for a screen reader, saying what its values are, such as "How many". |
| `Options` | `[]Option` | Options are the values to choose from. |
| `Current` | `string` | Current is the Value of the chosen option. |
| `OnChoose` | `func(value string)` | OnChoose runs after a value is chosen, with the value. |
| `OnPress` | `func(value string)` | OnPress runs when the button is pressed, with the value chosen. |

*Measure all, 5, 10 or 25 items*

```go
func choiceButtonMeasure(ui *kvitui.UI) unison.Paneler {
    // The button runs Measure with the value the choice shows; choosing a
    // value from the list changes what the next press measures.
    measure := kvitui.NewChoiceButton(ui, "Measure", "How many",
        kvitui.Option{Value: "all", Label: "All"},
        kvitui.Option{Value: "5", Label: "5"},
        kvitui.Option{Value: "10", Label: "10"},
        kvitui.Option{Value: "25", Label: "25"})
    measure.Form = kvitui.ButtonPrimary
    measure.OnPress = func(howMany string) {}
    return kvitui.Left(measure)
}
```

*Busy, and disabled with the reason*

```go
func choiceButtonStates(ui *kvitui.UI) unison.Paneler {
    values := []kvitui.Option{{Value: "all", Label: "All"}, {Value: "5", Label: "5"}, {Value: "10", Label: "10"}}
    busy := kvitui.NewChoiceButton(ui, "Measure", "How many", values...)
    busy.Busy, busy.BusyText = true, "Measuring…"
    // Disabled as one: a value means nothing apart from its action.
    disabled := kvitui.NewChoiceButton(ui, "Import", "How many statements", values...)
    disabled.Explanation = "Connect a bank to import its statements."
    disabled.SetEnabled(false)
    return kvitui.Row(ui, kvitui.SizeSpace, busy, disabled)
}
```

### KvitUndoStack

The edits that can be undone, each named for what it did, so the Edit menu reads Undo delete transaction rather than Undo. Its Undo and Redo are standard commands, done by a focused text field itself while it has an edit of its own; `Toast` and `Confirm` report the last edit with an undo that takes it back.

```go
func NewUndoStack(ui *UI) *UndoStack
```

Methods: `Add`, `CanRedo`, `CanUndo`, `Clear`, `Commands`, `Confirm`, `RedoName`, `Redo`, `Toast`, `UndoName`, `Undo`.

*Undo and Redo named for the edit*

```go
func undoStackMenu(ui *kvitui.UI) unison.Paneler {
    stack := kvitui.NewUndoStack(ui)
    stack.Add("Delete transaction", func() {}, func() {})
    undo, redo := stack.Commands()
    stage := kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(80), unison.NewPanel()))
    whenShown(stage, func() {
        ui.ShowMenuAt(stage, geom.Rect{}, "Edit", []kvitui.MenuItem{{Command: undo}, {Command: redo}})
    })
    return stage
}
```

### KvitFormRow

A field with its visible label: above the field on Windows and Linux, beside it on a Mac. The label names the field for a screen reader, ends without a colon, takes an asterisk when the field is `Required`, and holds the field's access key.

```go
func NewFormRow(ui *UI, label string, field unison.Paneler) *FormRow
```

| Field | Type | |
|---|---|---|
| `Label` | `string` | Label names the field, in sentence case, with an "&" before the access key's letter where the app chooses one. |
| `Required` | `bool` | Required marks a field that must be filled. |
| `LabelWidth` | `Measure` | LabelWidth, on the macOS form, is the width of the label's column, so the fields of a form line up; nil takes the label's own width. |

*Required and optional*

```go
func formRows(ui *kvitui.UI) unison.Paneler {
    payee := kvitui.NewField(ui)
    payee.SetText("Harlow Market")
    payeeRow := kvitui.NewFormRow(ui, "&Payee", payee)
    payeeRow.Required = true
    memo := kvitui.NewFormRow(ui, "&Memo", kvitui.NewField(ui))
    return kvitui.Width(ui, kvitui.Px(320), kvitui.Column(ui, kvitui.SizeSpaceLoose, kvitui.FullWidth(payeeRow), kvitui.FullWidth(memo)))
}
```

### KvitSettingRow

One setting: its name and one short line at the leading side, the control at the trailing edge, applying at once with no OK or Apply. A switch says On or Off beside it on Windows and Linux. Related rows stand together in a `KvitSettingsSection`, and a `KvitSettingsView` holds the sections. `NewAboutSection` is what an app says about itself, for the window a Mac opens from the app menu; the settings have the same as their last page. `NewLookSetting` is the row for choosing between Kvit's look and the system's, and `NewInterfaceSizeStepper` is the stepper for the interface size. Both save what is chosen.

```go
func NewLookSetting(ui *UI) (*SettingRow, bool)
func NewSettingRow(ui *UI, label, description string, control unison.Paneler) *SettingRow
```

| Field | Type | |
|---|---|---|
| `Label` | `string` | Label names the setting. |
| `Description` | `string` | Description says in one short line what the setting does, "" for none. |

*A switch, a select and a stepper*

```go
func settingRows(ui *kvitui.UI) unison.Paneler {
    motion := kvitui.NewSwitch(ui, "")
    motion.Checked = true
    theme := kvitui.NewSelect(ui, "", kvitui.Option{Value: "system", Label: "Follow the system"},
        kvitui.Option{Value: "light", Label: "Light"}, kvitui.Option{Value: "dark", Label: "Dark"})
    size := kvitui.NewStepper(ui, "", 10, 24)
    size.Value, size.Unit = 13, "px"
    return kvitui.Width(ui, kvitui.Px(520), kvitui.Column(ui, kvitui.Px(0),
        kvitui.FullWidth(kvitui.NewSettingRow(ui, "Reduce motion", "Open panels without sliding.", motion)),
        kvitui.FullWidth(kvitui.NewSettingRow(ui, "Theme", "", theme)),
        kvitui.FullWidth(kvitui.NewSettingRow(ui, "Interface size", "Scale every part of the window.", size))))
}
```

*The About section*

```go
func settingsAbout(ui *kvitui.UI) unison.Paneler {
    // About is the last page of the settings (NewSettingsView), and on a Mac also
    // in the app menu, which opens the same section in a window.
    return kvitui.Width(ui, kvitui.Px(520), kvitui.NewAboutSection(ui, kvitui.About{
        Name: "Ledger", Version: "2.4.1", Details: []string{"Build 2026-10-24"},
        Links: []kvitui.AboutLink{{Text: "Report a problem"}, {Text: "Third-party notices"}, {Text: "Terms of use"}},
    }))
}
```

*The app's look, from `NewLookSetting`*

```go
func settingLook(ui *kvitui.UI) unison.Paneler {
    // The row works here: choosing a look draws the whole app in it and saves
    // it for the next start. Linux has no look of its own, so an app leaves
    // the row out there.
    row, ok := kvitui.NewLookSetting(ui)
    if !ok {
        return kvitui.NewLabel(ui, "Linux has no look of its own to choose, so an app leaves this row out.")
    }
    return kvitui.Width(ui, kvitui.Px(520), kvitui.Column(ui, kvitui.Px(0), kvitui.FullWidth(row)))
}
```

### KvitSettingsSection

Related settings on one card: a title over it, a line between each two rows, and under it, where needed, a line saying what goes for all of them. `SettingsColumn` stacks a pane's sections the same space apart in every app. `NewSettingPageLink` is the row that opens a further page in the `SettingsView` it is in, such as one account's; the whole row is pressed, and it can show a value before its chevron. The search finds what is on that page too. `NewSettingLink` is the same row for something else it opens, such as a dialog.

```go
func NewSettingsSection(ui *UI, title, foot string, rows ...unison.Paneler) *SettingsSection
```

| Field | Type | |
|---|---|---|
| `Title` | `string` | Title names the group; "" has none, for a pane's only group. |
| `Foot` | `string` | Foot is the line under the card, "" for none. |

Methods: `Rows`, `SetRows`.

*Rows that open a page, and a switch*

```go
func settingsSections(ui *kvitui.UI) unison.Paneler {
    // Related settings stand on one card under their title, with a line under
    // the card for what goes for all of them.
    value := func(words string) *kvitui.Label { return kvitui.NewLabel(ui, words) }
    // The page a row opens in the SettingsView around it, under the row's name.
    page := func() kvitui.SettingsPane {
        return kvitui.SettingsPane{Content: kvitui.NewSettingsSection(ui, "", "",
            kvitui.NewSettingRow(ui, "Download statements", "On the first of each month", kvitui.NewSwitch(ui, "")))}
    }
    return kvitui.Width(ui, kvitui.Px(560), kvitui.SettingsColumn(ui,
        kvitui.NewSettingsSection(ui, "Statements", "A statement removed here is kept by your bank.",
            kvitui.NewSettingPageLink(ui, "Everyday", "36 statements", value("48 MB"), page),
            kvitui.NewSettingPageLink(ui, "Savings", "12 statements", value("9 MB"), page)),
        kvitui.NewSettingsSection(ui, "Cleanup", "",
            kvitui.NewSettingRow(ui, "Remove old statements", "After seven years", kvitui.NewSwitch(ui, "")))))
}
```

### KvitSettingsView

An app's settings, the same in every app and on every system. `Command` is the Settings command, and `OpenIn` puts the settings in the app's window in place of its sidebar and body: at the left the panes in their groups (`SettingsPane.Group`), under Search settings and over the way back, and at the right the pane chosen, under its name and `Description`. The search keeps the panes that hold every word typed. It reads their rows, headings, buttons and choices by itself; `Find` adds words for what a pane reads only once it is shown. While there is a search, each pane has the number of rows found beside its name. Return opens the first pane found, with the rows found and the words typed marked, and the first row in view; a row found by a choice in its closed `Select` names the choice under its label, and one found by the page it opens (`NewSettingPageLink`) names the settings there. Ctrl+F comes back to the search, Command-F on a Mac. A `NewSettingPageLink` row opens a further page of a pane, with the way back over its name, and `OpenSubpage` does it from elsewhere. Escape goes back one step. `Back` names the place the settings go back to, `OnShow` runs when another pane is opened, and a pane that is `Wide` takes the whole width, for a table or a list beside a form. The panes end with About where `NewSettingsView` is given one. While the settings are open, `SetBody` and `SetSidebar` change what is shown once they close, so a command that goes elsewhere in the app calls `Close` too.

```go
func NewSettingsView(ui *UI, about *About, panes ...SettingsPane) *SettingsView
```

| Field | Type | |
|---|---|---|
| `Back` | `string` | Back is what the way back says, "Back to Mail"; "Back" unless set. |
| `OnShow` | `func(pane string)` | OnShow runs when the reader or Show opens another pane, with its name, so the app can read again what the pane shows or open the settings on it the next time. |
| `OnClose` | `func()` | OnClose runs after the settings have given the window back. |

Methods: `CloseSubpage`, `Close`, `Command`, `Current`, `FocusSearch`, `OpenIn`, `OpenSubpage`, `Panes`, `Parts`, `SetPanes`, `Show`, `Subpage`, `Window`.

*The list and a page, as the window holds them*

```go
func settingsViewOnPage(ui *kvitui.UI) unison.Paneler {
    // The list and the page as the app's window holds them, drawn on the page
    // in a ruled frame. An app calls OpenIn(w) instead.
    view := kvitui.NewSettingsView(ui, &kvitui.About{Name: "Ledger", Version: "2.4.1"}, settingsPanes(ui)...)
    view.Back = "Back to accounts"
    list, page := view.Parts()
    side := kvitui.NewPanel(ui)
    side.RuleRight = true
    side.SetLayout(&unison.FlexLayout{Columns: 1, HAlign: align.Fill, VAlign: align.Fill})
    list.SetLayoutData(&unison.FlexLayoutData{HAlign: align.Fill, VAlign: align.Fill, HGrab: true, VGrab: true})
    side.AddChild(list)
    frame := kvitui.NewPanel(ui)
    frame.RuleTop, frame.RuleBottom, frame.RuleLeft, frame.RuleRight = true, true, true, true
    frame.SetLayout(&unison.FlexLayout{Columns: 2, HAlign: align.Fill, VAlign: align.Fill})
    side.SetLayoutData(&unison.FlexLayoutData{HAlign: align.Fill, VAlign: align.Fill, VGrab: true})
    page.SetLayoutData(&unison.FlexLayoutData{HAlign: align.Fill, VAlign: align.Fill, HGrab: true, VGrab: true})
    frame.AddChild(side)
    frame.AddChild(page)
    return kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(440), frame))
}
```

*Opened in the window*

```go
func settingsViewOpen(ui *kvitui.UI) unison.Paneler {
    // The Settings command (view.Command(w)) opens the view in the app's window,
    // in place of its sidebar and body. This button opens it in the gallery's
    // own window.
    view := kvitui.NewSettingsView(ui, &kvitui.About{Name: "Ledger", Version: "2.4.1"}, settingsPanes(ui)...)
    view.Back = "Back to gallery"
    open := kvitui.NewButton(ui, "Show settings")
    open.OnClick = func() {
        if w := ui.WindowOf(open); w != nil {
            view.OpenIn(w)
        }
    }
    return kvitui.Left(open)
}
```

### KvitPhoneSettings

The Phone section of an app's settings, for the pages the app serves to a paired iPhone over Tailscale (package `phone`, `docs/phone-pages.md`): the switch that serves them, with their address under it; what Tailscale lacks, with Connect Tailscale or Check again; Pair phone, with the code it shows and a QR code of the address beside it; and each phone paired, with Unpair, which asks first. It takes the app's `*phone.Server` and the settings key of the switch, which the server follows. The QR code is dark on light in every theme, as a camera reads it.

```go
func NewPhoneSettings(ui *UI, pages PhonePages, key string) *PhoneSettings
```

| Field | Type | |
|---|---|---|
| `Key` | `string` | Key is the settings key of the switch that serves the pages. |

Methods: `Changed`, `Confirming`, `Refresh`.

*Serving, with a code waiting and two phones paired*

```go
func phoneSettingsPairing(ui *kvitui.UI) unison.Paneler {
    // An app gives the section its *phone.Server; here, pages that stand still.
    pages := &galleryPhonePages{status: phone.Status{On: true, Address: "https://my-pc.example.ts.net:8443",
        Code: "K7QM-3RXA", Expires: time.Now().Add(9*time.Minute + 20*time.Second),
        Phones: []phone.Phone{
            {ID: "00000001", Name: "iPhone", PairedAt: time.Date(2026, 11, 2, 19, 4, 0, 0, time.UTC), Notifies: true},
            {ID: "00000002", Name: "iPad", PairedAt: time.Date(2026, 11, 20, 9, 30, 0, 0, time.UTC)},
        }}}
    return kvitui.Width(ui, kvitui.Px(560), kvitui.NewPhoneSettings(ui, pages, "phone.pages"))
}
```

*Turned on, before Tailscale passes the phone's requests*

```go
func phoneSettingsSetUp(ui *kvitui.UI) unison.Paneler {
    pages := &galleryPhonePages{status: phone.Status{On: true, Listening: "127.0.0.1:47410", Tailscale: phone.MissingServe}}
    return kvitui.Width(ui, kvitui.Px(560), kvitui.NewPhoneSettings(ui, pages, "phone.pages"))
}
```

### KvitTooltip

A short label next to a control after a pause. Never the only place a control's meaning lives — a control explained only by its tooltip is unusable on a keyboard, a screen reader and a touch screen. `SetTooltip` gives any control a tooltip or other words for the one it has. `AddTooltip` puts one on any panel and returns a `Tooltip`, whose fields say how it learns of the keyboard (`Focus`, `Keyboard`, `FocusAtOnce`), whether it stays while the pointer rests (`Stays`), and whether the caller reports the pointer itself (`HoverTold`). On a row, a card or any panel that holds labels, set `Whole`: the tooltip then shows with the pointer anywhere over the panel and what is inside it, and not over a control there or a part with a tooltip of its own, such as a mark, a chip with an explanation or a label cut short. Without `Whole` it shows only over the gaps between the labels. A tooltip goes beside its panel, after it, where it covers what follows on the same line; that of a control in a row goes under the row by itself, or above it where the window has no room below. On a small mark that stands in front of the words it belongs to, such as a chip before a name or a drop-down, set `Below` or `Leading`, and those words stay in view. With `Below` the tooltip goes under the mark, or above it where there is no room below. With `Leading` it goes before the mark, or below or above it at the window's left edge.

```go
func (u *UI) ShowTooltip(anchor unison.Paneler, words string) (hide func())
```

ShowTooltip shows a tooltip beside an anchor until the returned function is called, placed as a control's own tooltip is.

*On a button*

```go
func tooltipOnButton(ui *kvitui.UI) unison.Paneler {
    reconcile := kvitui.NewButton(ui, "Reconcile")
    // Shown here for good; a control shows its own on hover and on keyboard
    // focus.
    ui.ShowTooltip(reconcile, "Match these against the statement")
    return kvitui.FullWidth(kvitui.At(ui, kvitui.Px(60), kvitui.Px(40), kvitui.Px(80), reconcile))
}
```

*On any panel, with `AddTooltip`*

```go
func tooltipOnAnyPanel(ui *kvitui.UI) unison.Paneler {
    changed := kvitui.NewLabel(ui, "3 files changed")
    tip := kvitui.AddTooltip(ui, changed, func() string { return "ledger.go, export.go and export_test.go" })
    // Shown here for good, as the keyboard resting on the label would show
    // it; left alone, it shows half a second after the pointer comes to rest.
    tip.Focus, tip.FocusAtOnce, tip.Stays = kvitui.TipFocusTold, true, true
    tip.SetFocused(true)
    return kvitui.FullWidth(kvitui.At(ui, kvitui.Px(60), kvitui.Px(30), kvitui.Px(70), changed))
}
```

*Anywhere over a panel full of words, with `Whole`*

```go
func tooltipOverAWholeCard(ui *kvitui.UI) unison.Paneler {
    name := kvitui.NewLabel(ui, "Harlow depot")
    name.Role = kvitui.RoleStrong
    when := kvitui.NewLabel(ui, "Last statement 17 March 2026")
    when.Role, when.Ink = kvitui.RoleSmall, kvitui.InkTextMuted
    stale := kvitui.NewChip(ui, "Stale")
    stale.Explanation = "Nothing was imported for 40 days."
    card := kvitui.NewCard(ui, name, when, kvitui.Left(stale))
    tip := kvitui.AddTooltip(ui, card, func() string { return "Counted from the last statement" })
    // Over the card's words as well as the gaps between them. The chip has a
    // tooltip of its own, which shows there instead.
    tip.Whole = true
    // Shown here for good, as in the example above.
    tip.Focus, tip.FocusAtOnce, tip.Stays = kvitui.TipFocusTold, true, true
    tip.SetFocused(true)
    return kvitui.Left(kvitui.Width(ui, kvitui.Px(240), card))
}
```

*Under a small mark with words after it, with `Below`*

```go
func tooltipBelowAMark(ui *kvitui.UI) unison.Paneler {
    agent := func(size, means, name string) (*kvitui.Tooltip, unison.Paneler) {
        chip := kvitui.NewChip(ui, size)
        chip.Explanation = means
        // The added tooltip in place of the chip's own.
        chip.UpdateTooltipCallback = nil
        tip := kvitui.AddTooltip(ui, chip, chip.TooltipWords)
        // Beside the chip it would cover the name.
        tip.Below = true
        row := kvitui.NewListRow(ui, chip, kvitui.NewLabel(ui, name))
        row.Label = name
        return tip, kvitui.FullWidth(row)
    }
    tip, ledger := agent("L", "Large agent", "Ledger")
    _, tidy := agent("S", "Small agent", "Tidy")
    _, search := agent("S", "Small agent", "Search")
    // Shown here for good, as in the examples above.
    tip.Focus, tip.FocusAtOnce, tip.Stays = kvitui.TipFocusTold, true, true
    tip.SetFocused(true)
    return kvitui.Left(kvitui.Width(ui, kvitui.Px(240), kvitui.Column(ui, kvitui.Px(0), ledger, tidy, search)))
}
```

*Before a mark that stands in front of a name, with `Leading`*

```go
func tooltipBeforeAMark(ui *kvitui.UI) unison.Paneler {
    size := kvitui.NewChip(ui, "L")
    size.Explanation = "Large depot"
    tip := kvitui.AddTooltip(ui, size, size.TooltipWords)
    // After the chip, where a tooltip goes otherwise, it would cover the name.
    tip.Leading = true
    // Shown here for good, as in the examples above.
    tip.Focus, tip.FocusAtOnce, tip.Stays = kvitui.TipFocusTold, true, true
    tip.SetFocused(true)
    named := kvitui.Row(ui, kvitui.SizeSpaceNear, size, kvitui.NewLabel(ui, "Harlow"))
    return kvitui.FullWidth(kvitui.At(ui, kvitui.Px(140), kvitui.Px(10), kvitui.Px(40), named))
}
```

*Given to a control that has none, or in place of its own, with `SetTooltip`*

```go
func tooltipSetOnAControl(ui *kvitui.UI) unison.Paneler {
    wrap := kvitui.NewCheck(ui, "Wrap long lines")
    wrap.SetTooltip(func() string { return "Lines wider than the pane continue on the next line" })
    rename := kvitui.NewIconButton(ui, "pencil", "Edit")
    rename.SetTooltip(func() string { return "Rename the branch" })
    return kvitui.Row(ui, kvitui.SizeSpaceLoose, wrap, rename)
}
```

### KvitPopover

A small surface anchored to a control holding something to act on. Takes focus, closes on Escape and on a click outside — which is what separates it from a hover card. `OpenModal` shows it over a scrim, so nothing behind can be used until it closes; `ModalPress` says whether the press outside that closes it stops there or goes on to what is behind. `OnEscape` and `OnPressOutside` run in place of closing, `PressOutsideIgnored` makes a press outside do nothing, `MayClose` holds it open while work cannot be stopped, `FirstFocus` says what takes the keyboard, and `NoFocusBack` leaves the focus alone when it closes. A `Mover` lets the reader drag any popup's panel by a band along its top, ending the drag at a second press with `AnyPressEnds`, and `DialogButtonOrder` puts a surface's buttons in the order the platform reads them.

```go
func NewPopover(ui *UI, title string, content ...unison.Paneler) *Popover
```

| Field | Type | |
|---|---|---|
| `Title` | `string` | Title names the popover for a screen reader. |
| `Width` | `Measure` | Width holds the popover to a width, its height following from it; nil takes the width its content asks for. |
| `OnClose` | `func()` | OnClose runs after the popover closes. |
| `OnEscape` | `func()` | OnEscape runs when Escape is pressed while the popover is open, in place of closing it; nil closes it. |
| `OnPressOutside` | `func()` | OnPressOutside runs when the pointer is pressed outside the popover, in place of closing it; nil closes it. |
| `PressOutsideIgnored` | `bool` | PressOutsideIgnored makes a press outside the popover do nothing; OnPressOutside is not used. |
| `ModalPress` | `ModalPress` | ModalPress is what becomes of a press outside a popover opened with OpenModal, once it has closed the popover or run OnPressOutside: it goes no further (the default), or it goes on to what is behind. |
| `MayClose` | `func() bool` | MayClose, when set, is asked by Close, and by Escape and a press outside where they close the popover: false leaves it open, as while it shows work that cannot be stopped. |
| `MaxHeight` | `int` | MaxHeight, when set, holds the popover to this height, its content scrolling within it; a popover without one takes the height its content asks for, capped only by the window at placement. |
| `Opener` | `unison.Paneler` | Opener, when set, is the control the popover was opened from, in place of the anchor panel: a press on it runs OnPressOutside and goes no further, while a press on another part of the anchor goes on as it would without the popover. |
| `FirstFocus` | `func() *unison.Panel` | FirstFocus answers what takes the keyboard when the popover opens; nil, or answering nil, gives it to the first control inside. |
| `NoFocusBack` | `bool` | NoFocusBack leaves the focus alone when the popover closes, where Close otherwise gives it back to what held it when the popover opened. |

Methods: `Close`, `OpenModal`, `Open`, `Opened`.

*Open, holding a form*

```go
func popoverWithForm(ui *kvitui.UI) unison.Paneler {
    settled := kvitui.NewCheck(ui, "Settled")
    settled.Checked = true
    filter := kvitui.NewPopover(ui, "Filter", settled, kvitui.NewCheck(ui, "Pending"), kvitui.NewCheck(ui, "Disputed"))
    filter.Width = kvitui.Px(240)
    stage := kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(150), unison.NewPanel()))
    filter.Open(stage, kvitui.PlaceOver(stage))
    return stage
}
```

*Opened modal from a button, moved by its title, with its buttons in the form's order*

```go
func popoverModalMoved(ui *kvitui.UI) unison.Paneler {
    open := kvitui.NewButton(ui, "Choose account")
    open.Asks = true
    title := kvitui.NewLabel(ui, "Choose an account")
    title.Role, title.Weight = kvitui.RoleStrong, text.Bold
    words := kvitui.NewLabel(ui, "Drag this surface by its title to move it. Nothing behind it can be used until it closes.")
    words.Wrap, words.Ink = true, kvitui.InkTextSecondary
    cancel, choose := kvitui.NewButton(ui, "Cancel"), kvitui.NewButton(ui, "Choose")
    // The buttons in the order the platform reads them.
    buttons := kvitui.OwnWidthEnd(kvitui.Line(ui, kvitui.SizeSpaceNear, kvitui.DialogButtonOrder(ui, cancel, choose)...))
    pop := kvitui.NewPopover(ui, "Choose an account", kvitui.Stack(ui, kvitui.SizeSpace, title, words, buttons))
    pop.Width = kvitui.Px(340)
    cancel.OnClick, choose.OnClick = pop.Close, pop.Close
    // The band a drag starts in: the padding and the title's line.
    mover := kvitui.NewMover(ui, pop, func() float32 {
        return float32(kvitui.SizeSpaceLoose.Of(ui)) + title.FrameRect().Height
    })
    open.OnClick = func() {
        pop.OpenModal(open, func(bounds geom.Rect, size geom.Size) geom.Rect {
            return mover.Place(bounds, kvitui.PlaceCentred(nil)(bounds, size))
        })
    }
    return kvitui.Left(open)
}
```

*The ground a floating surface stands on, drawn with `DrawSurface`*

```go
func surfaceGround(ui *kvitui.UI) unison.Paneler {
    surface := func(words string, radius kvitui.Measure) *unison.Panel {
        p := unison.NewPanel()
        p.AddChild(kvitui.NewLabel(ui, words))
        p.SetBorder(kvitui.Padding(ui, kvitui.SizeSpaceLoose))
        p.SetLayout(kvitui.OwnSizeLayout{CountInsets: true})
        p.DrawCallback = func(gc *unison.Canvas, _ geom.Rect) { kvitui.DrawSurface(gc, ui, p.ContentRect(true), radius) }
        return p
    }
    return kvitui.Line(ui, kvitui.SizeSpaceLoose, surface("A card's corners", nil), surface("Corners of its own", kvitui.SizeRadiusControl))
}
```

### KvitHint

An information-icon trigger for an explanation too long for a tooltip. Click or keyboard activation keeps its KvitPopover open for reading, and Escape or an outside click dismisses it.

```go
func NewHint(ui *UI, label, explanation string) *Hint
```

| Field | Type | |
|---|---|---|
| `Label` | `string` | Label names what is explained; it is the button's name and the popover's title. |
| `Text` | `string` | Text is the explanation. |

Methods: `Close`, `Open`, `Opened`.

*Open for a longer explanation*

```go
func hintOpen(ui *kvitui.UI) unison.Paneler {
    hint := kvitui.NewHint(ui, "About automatic matching",
        "Automatic matching compares the date, amount and reference. It never changes the imported statement.")
    hint.Open()
    return kvitui.FullWidth(kvitui.At(ui, nil, nil, kvitui.Px(130), hint))
}
```

### KvitHoverCard

More about the thing under the pointer. Read-only, always: a surface that appears on hover is unreachable by keyboard and by touch, so nothing inside one may be the only route to an action.

```go
func NewHoverCard(ui *UI, content ...unison.Paneler) *HoverCard
```

*Showing what a row could not fit*

```go
func hoverCardRow(ui *kvitui.UI) unison.Paneler {
    name := kvitui.NewLabel(ui, "Payment to Harlow depot")
    name.Role = kvitui.RoleStrong
    when := kvitui.NewLabel(ui, "17 March 2026 at 09:14")
    when.Role, when.Ink = kvitui.RoleSmall, kvitui.InkTextMuted
    return kvitui.NewHoverCard(ui, name, when, kvitui.NewFigure(ui, "1,284.50", "GBP"))
}
```

### KvitToast

A message that appears, says one thing and goes away. For confirming what already happened. A toast with an action stays until dismissed — an undo that times out mid-read is an undo the reader cannot use.

```go
func NewToast(ui *UI, words string) *Toast
```

| Field | Type | |
|---|---|---|
| `Text` | `string` | Text is the message. |
| `Tone` | `Tone` | Tone is info, success, warning or danger. |
| `Action` | `string` | Action is the words of the one action; "" for none. |
| `Timeout` | `time.Duration` | Timeout is how long a toast without an action stays; 4 s unless set. |
| `OnAction` | `func()` | OnAction runs when the action is taken; OnDismiss when the toast goes, by its timeout or its close control. |
| `OnDismiss` | `func()` | OnAction runs when the action is taken; OnDismiss when the toast goes, by its timeout or its close control. |

Methods: `Shown`.

*Four tones, and one with an undo*

```go
func toastTones(ui *kvitui.UI) unison.Paneler {
    toast := func(words string, tone kvitui.Tone, action string) unison.Paneler {
        t := kvitui.NewToast(ui, words)
        t.Tone, t.Action = tone, action
        return kvitui.Left(t)
    }
    return kvitui.Column(ui, kvitui.SizeSpace,
        toast("Copied to the clipboard", kvitui.ToneInfo, ""),
        toast("Statement imported", kvitui.ToneSuccess, ""),
        toast("Two rows could not be matched", kvitui.ToneWarning, ""),
        toast("The file could not be read", kvitui.ToneDanger, ""),
        toast("40 transactions archived", kvitui.ToneSuccess, "Undo"))
}
```

### KvitNotice

A message that stays: a condition that is still true, where a toast is an acknowledgement of something that finished. Dismissible only when dismissing it is meaningful.

```go
func NewNotice(ui *UI, condition string) *Notice
```

| Field | Type | |
|---|---|---|
| `Text` | `string` | Text is the condition; Detail, optional, says more. |
| `Detail` | `string` | Text is the condition; Detail, optional, says more. |
| `Tone` | `Tone` | Tone is info, success, warning or danger. |
| `Action` | `string` | Action is the words of the way out of the condition; "" for none. |
| `ActionHint` | `string` | ActionHint is the tooltip explaining what the action does. |
| `Dismissible` | `bool` | Dismissible draws a close control. |
| `OnAction` | `func()` | OnAction and OnDismiss run when the action or the close control is pressed. |
| `OnDismiss` | `func()` | OnAction and OnDismiss run when the action or the close control is pressed. |

*A warning that can be dismissed, and an error that cannot*

```go
func noticeForms(ui *kvitui.UI) unison.Paneler {
    licence := kvitui.NewNotice(ui, "Your licence expires in three days")
    licence.Tone, licence.Detail = kvitui.ToneWarning, "Renew before 30 March to keep syncing."
    licence.Action, licence.Dismissible = "Renew", true
    vault := kvitui.NewNotice(ui, "This vault could not be saved")
    vault.Tone, vault.Detail = kvitui.ToneDanger, "The disk is full. Nothing has been lost; the changes are still held."
    return kvitui.FullWidth(kvitui.Column(ui, kvitui.SizeSpace, licence, vault))
}
```

### KvitDialog

A modal surface that has to be answered first. Expensive, and worth it only where the answer really does come first. Its buttons follow the platform: the action first and Cancel at the right end on Windows and Linux, Cancel and then the action at the trailing end on a Mac. `ConfirmText` names the action; there is no Confirm to fall back on. A message that only informs (`NewMessage`) has one button, Close on Windows and Linux and OK on a Mac. A properties dialog of one object (`DialogProperties`) has Save and Cancel on a Mac. On Windows and Linux it has OK, Cancel and Apply, which is enabled once `MarkChanged` says something changed and leaves the dialog open. Return presses the default button on a Mac (the action, unless destructive); on Windows and Linux Enter presses the focused button, and the action only where `DefaultConfirm` marks it. Escape cancels everywhere, and so does the close symbol beside the title on Windows and Linux. `Help` takes a KvitHelpLink: the question at the bottom of the content on Windows and Linux, which Tab reaches after the buttons, and the round help button at the leading end of the buttons on a Mac. The keyboard starts in the first field, stays inside, and goes back to the opener; `OnDiscard` is asked before the close symbol or Escape throws away typed input; one dialog is open at a time. An open dialog moves when its title row is dragged, staying inside the window; it opens in the middle unless the application says where with MoveTo, and OnMove tells the application where the reader left it, for it to keep.

```go
func NewDialog(ui *UI, title string, content ...unison.Paneler) *Dialog
func NewMessage(ui *UI, title, detail string) *Dialog
```

| Field | Type | |
|---|---|---|
| `Kind` | `DialogKind` | Kind is what the dialog is for: asking (the default), informing, or showing an object's properties. |
| `Title` | `string` | Title names the question or what happened, on every dialog (WIN-6); Detail says more. |
| `Detail` | `string` | Title names the question or what happened, on every dialog (WIN-6); Detail says more. |
| `ConfirmText` | `string` | ConfirmText names the action the dialog confirms, "Import" or "Delete": a dialog that asks needs it, and has no "Confirm" to fall back on (WRD-7). |
| `CancelText` | `string` | CancelText is the safe button's words, Cancel unless set; a dialog that asks always has one (WIN-3). |
| `OtherText` | `string` | OtherText is an optional second answer, such as "Don't save", beside the action on the Windows form and at the leading end on the macOS form; "" for none. |
| `Destructive` | `bool` | Destructive draws the confirming button in the danger colour, and takes away the default on both forms. |
| `DefaultConfirm` | `bool` | DefaultConfirm makes the action the default on the Windows form, which Enter presses wherever the keyboard is in the dialog: only where it is clearly the likely and safe answer. |
| `Suppressible` | `bool` | Suppressible offers "Don't show this message again" under the detail, for a routine message that can recur; an error or a destructive question never offers it (WIN-2). |
| `SuppressNoun` | `string` |  |
| `Helper` | `bool` | Helper lets the dialog open over another on the Windows form, as a chooser over the dialog that needs it; an informing dialog may open over another on both forms. |
| `Alert` | `bool` | Alert lets a question about something outside the dialog under it, such as quitting while that dialog is open, open over it on both forms, as an alert may sit over a dialog (WIN-7). |
| `OnAccept` | `func()` | OnAccept and OnReject run when the dialog is answered; OnOther when the second answer is chosen; OnApply when a properties dialog's Apply is pressed, which leaves it open. |
| `OnReject` | `func()` | OnAccept and OnReject run when the dialog is answered; OnOther when the second answer is chosen; OnApply when a properties dialog's Apply is pressed, which leaves it open. |
| `OnOther` | `func()` | OnAccept and OnReject run when the dialog is answered; OnOther when the second answer is chosen; OnApply when a properties dialog's Apply is pressed, which leaves it open. |
| `OnApply` | `func()` | OnAccept and OnReject run when the dialog is answered; OnOther when the second answer is chosen; OnApply when a properties dialog's Apply is pressed, which leaves it open. |
| `OnDiscard` | `func() bool` | OnDiscard is asked before the close symbol or Escape throws away what the reader put into the dialog: true goes ahead, false keeps it open. |
| `OnMove` | `func(x, y int)` | OnMove runs when the reader lets go of the dialog after dragging it, with where its top-left corner is now, as Position gives it. |
| `Help` | `*HelpLink` | Help opens the help topic for the dialog, where the topic says what the dialog cannot; nil for none (HLP-6). |
| `ConfirmKeepsOpen` | `bool` | ConfirmKeepsOpen leaves the dialog open when it is confirmed, for an answer the application checks and may refuse, saying why in the dialog; Close takes it away once the answer is taken. |

Methods: `Accept`, `ApplyButton`, `ButtonWords`, `Buttons`, `CancelButton`, `Close`, `ConfirmButton`, `Done`, `MarkChanged`, `MoveTo`, `Open`, `OtherButton`, `Position`, `SafeButton`, `Suppressed`.

*A destructive confirmation*

```go
func dialogDestructive(ui *kvitui.UI) unison.Paneler {
    // Shown here without its modality so it sits on the page. A real one is
    // opened with Open, modal and in the middle of the window.
    confirm := kvitui.NewDialog(ui, "Delete 40 transactions?")
    confirm.Detail = "They will be removed from every report. This cannot be undone."
    confirm.ConfirmText, confirm.Destructive = "Delete", true
    return kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(210), kvitui.Centred(kvitui.Width(ui, kvitui.Px(420), confirm))))
}
```

*A second answer, in the form's order*

```go
func dialogSecondAnswer(ui *kvitui.UI) unison.Paneler {
    // The buttons are in the form's order: Save, Don't save, Cancel from the
    // left on Windows and Linux; Don't Save apart, then Cancel and Save at
    // the trailing end on a Mac.
    save := kvitui.NewDialog(ui, "Save changes to the May budget?")
    save.Detail = "Your changes are lost if you don't save them."
    save.ConfirmText, save.OtherText = "Save", "Don't save"
    return kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(190), kvitui.Centred(kvitui.Width(ui, kvitui.Px(460), save))))
}
```

*A message, which may offer not to show it again*

```go
func dialogMessage(ui *kvitui.UI) unison.Paneler {
    // A message has one button: Close on Windows and Linux, OK on a Mac. A
    // routine one may offer not to show it again; an error never does.
    done := kvitui.NewMessage(ui, "Import finished", "212 transactions were added. 3 were already in the ledger.")
    done.Suppressible = true
    return kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(220), kvitui.Centred(kvitui.Width(ui, kvitui.Px(420), done))))
}
```

*With the help for its question, placed by the form*

```go
func dialogHelp(ui *kvitui.UI) unison.Paneler {
    // The help is a question at the bottom of the content on Windows and
    // Linux, reached by Tab after the buttons, and the round help button at
    // the leading end of the buttons on a Mac.
    roll := kvitui.NewDialog(ui, "Roll the May budget over?")
    roll.Detail = "What is left in each category moves into June."
    roll.ConfirmText, roll.OtherText = "Roll over", "Start empty"
    roll.Help = kvitui.NewHelpLink(ui, "budgets#rollover", "How does a budget roll over?")
    return kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(220), kvitui.Centred(kvitui.Width(ui, kvitui.Px(460), roll))))
}
```

*The properties of one object, with Apply on Windows and Linux*

```go
func dialogProperties(ui *kvitui.UI) unison.Paneler {
    // The settings of one account: OK, Cancel and, once something has
    // changed, Apply on Windows and Linux; Cancel and Save on a Mac.
    name := kvitui.NewField(ui)
    name.SetText("Joint checking")
    hidden := kvitui.NewCheck(ui, "Hide from reports")
    props := kvitui.NewDialog(ui, "Account properties",
        kvitui.FullWidth(kvitui.NewFormRow(ui, "Name", name)), hidden)
    props.Kind = kvitui.DialogProperties
    name.OnChange = func(string) { props.MarkChanged() }
    hidden.OnChange = func(bool) { props.MarkChanged() }
    return kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(260), kvitui.Centred(kvitui.Width(ui, kvitui.Px(420), props))))
}
```

*Opened from a button, moved by its title row, and opened again where it was left*

```go
func dialogMoved(ui *kvitui.UI) unison.Paneler {
    // An application keeps where the reader left the dialog in its own
    // settings and gives it back the next time; this page keeps it for as
    // long as the gallery runs.
    var x, y int
    left := false
    export := kvitui.NewButton(ui, "Export ledger")
    export.Asks = true
    export.OnClick = func() {
        ask := kvitui.NewDialog(ui, "Export the ledger?")
        ask.Detail = "Drag this dialog by its title to move it. It opens again where you leave it."
        ask.ConfirmText = "Export"
        if left {
            ask.MoveTo(kvitui.Px(x), kvitui.Px(y))
        }
        ask.OnMove = func(nx, ny int) { x, y, left = nx, ny, true }
        ask.Open(ui.WindowOf(export))
    }
    return kvitui.Left(export)
}
```

### KvitTip

A teaching tip beside a feature that is not obvious: a title, a sentence, a close button and at most one action. It blocks nothing, so the window goes on working around it; it closes when what it points at scrolls. Where that can scroll, the tip has no close button, and a press elsewhere or a key closes it. Once closed it is not shown again unless `ResetTips` is called. Spotlight is for a guided tour.

```go
func NewTip(ui *UI, id, title, words string) *Tip
```

| Field | Type | |
|---|---|---|
| `ID` | `string` | ID names the tip in the settings file, which keeps whether it was seen. |
| `Title` | `string` | Title says what the feature is; Text says what it does for the reader. |
| `Text` | `string` | Title says what the feature is; Text says what it does for the reader. |
| `Action` | `string` | Action is the words of the tip's one action, "" for none. |
| `OnAction` | `func()` | OnAction runs when the action is taken, after the tip closes; OnClose when the tip closes in any other way. |
| `OnClose` | `func()` | OnAction runs when the action is taken, after the tip closes; OnClose when the tip closes in any other way. |

Methods: `Seen`, `ShowBeside`, `ShowInWindow`, `Shown`.

*Beside the button it explains*

```go
func tipBeside(ui *kvitui.UI) unison.Paneler {
    split := kvitui.NewButton(ui, "Split")
    stage := kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(170), kvitui.Column(ui, kvitui.Px(0),
        kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(120), unison.NewPanel())), kvitui.Left(split))))
    tip := kvitui.NewTip(ui, "gallery.split", "Split a transaction", "Share one payment among several categories.")
    tip.Action = "Try it"
    whenShown(stage, func() {
        // The gallery shows the tip every time; an app shows it once.
        ui.ResetTips()
        tip.ShowBeside(split)
    })
    return stage
}
```

### KvitHelpLink

The way to the help topic for one place, an HTML page shipped with the app opened at its anchor: on Windows and Linux a link worded as the question the topic answers, on a Mac the round question-mark button, one per window.

```go
func NewHelpLink(ui *UI, topic, question string) *HelpLink
```

| Field | Type | |
|---|---|---|
| `Topic` | `string` | Topic is the page and its anchor under UI.HelpRoot. |
| `Question` | `string` | Question is what the topic answers, a whole question ending in a question mark; the link's words on the Windows form. |

Methods: `Open`.

*A question, or the Mac's help button*

```go
func helpLinkTopic(ui *kvitui.UI) unison.Paneler {
    // A link worded as the question its topic answers on Windows and Linux;
    // the round question-mark button on a Mac.
    return kvitui.NewHelpLink(ui, "budgets#rollover", "How does a budget roll over?")
}
```

### KvitFloatingView

Detail about the one thing selected, held over the list rather than beside it: a centred card with a name and a close control, and the list dimmed behind. Unlike KvitPane it takes no width out of the layout, so the list keeps the whole window at every size; unlike KvitDialog it is closed rather than answered, and it floats over one region rather than over the window.

```go
func NewFloatingView(ui *UI, title string, body unison.Paneler) *FloatingView
```

| Field | Type | |
|---|---|---|
| `Title` | `string` | Title names what is in the view. |
| `TitleDetail` | `string` | TitleDetail is the whole of what the title names where the title is shortened, shown under the pointer on the title; "" says the title is the whole of it. |
| `CloseLabel` | `string` | CloseLabel is what the close control is called on hover and to a screen reader: "Close record" rather than "Close the view", since the reader is closing the record. |
| `Closable` | `bool` | Closable draws the close control. |
| `ViewWidth` | `Measure` | ViewWidth is the card's width, at most the region's less the margins; the floating view width unless set. |
| `CloseOnPressOutside` | `bool` | CloseOnPressOutside closes the view on a press on the dimmed area. |
| `OnCloseRequested` | `func()` | OnCloseRequested runs when the reader asks to close the view, by the close control, Escape, or a press outside where that is on. |

Methods: `Close`, `Open`, `Opened`.

*A record held over the list it came from*

```go
func floatingRecord(ui *kvitui.UI) unison.Paneler {
    // Shown over a stand-in list, which is what a floating view is always
    // over: the card is centred on the region it floats in, and the region is
    // the list's, not the window's.
    row := func(name, figure string) unison.Paneler {
        r := kvitui.NewSlimRow(ui, name)
        r.Figure = figure
        return kvitui.FullWidth(r)
    }
    list := kvitui.Column(ui, kvitui.Px(0),
        row("Whole Foods", "-84.10"), row("Rent", "-1,850.00"), row("Payroll", "3,204.55"), row("Con Edison", "-96.22"))
    stage := kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(260), list))
    detail := func(name, phrase string) unison.Paneler {
        r := kvitui.NewSlimRow(ui, name)
        r.Phrase = phrase
        return kvitui.FullWidth(r)
    }
    body := kvitui.NewRegion(ui, kvitui.Column(ui, kvitui.SizeSpace,
        kvitui.FullWidth(kvitui.NewSectionHeading(ui, "Source record")),
        detail("Payee", "Whole Foods"), detail("Category", "Groceries")))
    record := kvitui.NewFloatingView(ui, "Whole Foods · 3 Sep", body)
    record.CloseLabel = "Close record"
    record.OnCloseRequested = record.Close
    whenShown(stage, func() { record.Open(stage) })
    return stage
}
```

### KvitBar

One quantity against a stated scale. A bar with no value draws a tick rather than a zero-width fill; a bounded figure is hatched, and the hatch survives grayscale; and the scale is required, because a bar drawn against its own list rescales invisibly.

```go
func NewBar(ui *UI, value, maximum float64) *Bar
```

| Field | Type | |
|---|---|---|
| `Value` | `float64` | Value against Maximum, the scale. |
| `Maximum` | `float64` | Value against Maximum, the scale. |
| `Measured` | `bool` | Measured is false for a value nobody measured. |
| `Bounded` | `bool` | Bounded marks the value as "at most this much". |
| `Ink` | `Ink` | Ink is the fill; the accent unless set. |
| `Wide` | `bool` | Wide draws the taller form. |
| `Label` | `string` | Label and Unit say what the bar is, for a screen reader. |
| `Unit` | `string` | Label and Unit say what the bar is, for a screen reader. |

*Measured, bounded and unmeasured*

```go
func barForms(ui *kvitui.UI) unison.Paneler {
    attention := kvitui.NewBar(ui, 62, 100)
    attention.Label, attention.Unit = "Attention", "h"
    agent := kvitui.NewBar(ui, 38, 100)
    agent.Wide, agent.Bounded, agent.Ink = true, true, kvitui.InkAxisAgent
    agent.Label, agent.Unit = "Agent", "h"
    unrecorded := kvitui.NewBar(ui, 0, 100)
    unrecorded.Measured, unrecorded.Label = false, "Unrecorded"
    return kvitui.FullWidth(kvitui.Column(ui, kvitui.SizeSpaceLoose, attention, agent, unrecorded))
}
```

### KvitStackedBar

Several quantities adding to one total. The two-pixel gap is the reason this is a component: adjacent fills that touch read as one fill with a colour change in it.

```go
func NewStackedBar(ui *UI, segments ...Segment) *StackedBar
```

| Field | Type | |
|---|---|---|
| `Segments` | `[]Segment` | Segments are the parts, left to right. |
| `Maximum` | `float64` | Maximum is the scale; the sum of the segments unless set, which is right for a bar that is a breakdown of its own total. |
| `Wide` | `bool` | Wide draws the taller form. |
| `Label` | `string` | Label names the bar for a screen reader. |

*A four-way breakdown*

```go
func stackedBarBreakdown(ui *kvitui.UI) unison.Paneler {
    month := kvitui.NewStackedBar(ui,
        kvitui.Segment{Value: 420, Label: "rent", Ink: kvitui.InkCategorical(0)},
        kvitui.Segment{Value: 180, Label: "groceries", Ink: kvitui.InkCategorical(1)},
        kvitui.Segment{Value: 95, Label: "transport", Ink: kvitui.InkCategorical(2)},
        kvitui.Segment{Value: 60, Label: "everything else", Ink: kvitui.InkCategorical(3)})
    month.Wide, month.Label = true, "Where the month went"
    return kvitui.FullWidth(month)
}
```

### KvitSpark

The shape of a series, small enough to sit in a row. A period that was never measured is a baseline tick rather than a zero-height bar: a missing week and a quiet week are different facts.

```go
func NewSpark(ui *UI, values ...float64) *Spark
```

| Field | Type | |
|---|---|---|
| `Values` | `[]float64` | Values are the periods, oldest first; NotMeasured for a gap. |
| `Ink` | `Ink` | Ink is the bars' colour; the accent unless set. |
| `Maximum` | `float64` | Maximum is the scale; the largest value unless set. |
| `Label` | `string` | Label names the series for a screen reader. |

*With a hole in the middle*

```go
func sparkWithHole(ui *kvitui.UI) unison.Paneler {
    gap := kvitui.NotMeasured
    notes := kvitui.NewSpark(ui, 3, 5, 8, 6, gap, gap, 9, 12, 7, 4, 6, 11)
    notes.Label = "Notes written"
    return kvitui.Width(ui, kvitui.Px(160), notes)
}
```

### KvitNetFlow

Two opposed series over the same periods, on one baseline and one scale, with what they come to drawn as a line. What comes in is drawn up from the baseline and what goes out is drawn down, so which of the two was larger in a period is a glance rather than a comparison between two strips an inch apart. Each column names its own period underneath, and the names thin out to whatever spacing they actually fit in.

```go
func NewNetFlow(ui *UI, ins, outs []float64, periods ...string) *NetFlow
```

| Field | Type | |
|---|---|---|
| `Ins` | `[]float64` | Ins and Outs are what came in and went out over each period, indexed together; NotMeasured is a period nobody measured, drawn as a tick on the baseline rather than as a zero. |
| `Outs` | `[]float64` | Ins and Outs are what came in and went out over each period, indexed together; NotMeasured is a period nobody measured, drawn as a tick on the baseline rather than as a zero. |
| `Periods` | `[]string` | Periods name the columns, one each, in the same order. |
| `Maximum` | `float64` | Maximum is the scale both directions are drawn against; 0 takes the largest value present. |
| `RisingLabel` | `string` | RisingLabel, FallingLabel and NetLabel name the parts in a key above the plot; all empty draws no key. |
| `FallingLabel` | `string` | RisingLabel, FallingLabel and NetLabel name the parts in a key above the plot; all empty draws no key. |
| `NetLabel` | `string` | RisingLabel, FallingLabel and NetLabel name the parts in a key above the plot; all empty draws no key. |
| `RisingInk` | `Ink` | RisingInk and FallingInk are the bars' colours: the first two categorical colours unless set, never a meaning colour by default, since success and danger mean finished and stalled everywhere else. |
| `FallingInk` | `Ink` | RisingInk and FallingInk are the bars' colours: the first two categorical colours unless set, never a meaning colour by default, since success and danger mean finished and stalled everywhere else. |
| `NetInk` | `Ink` | NetInk is the net line's colour; the primary text colour unless set. |
| `Label` | `string` | Label names the chart for a screen reader. |
| `PlotHeight` | `Measure` | PlotHeight is the plot's height without the key and the names; 64 design pixels unless set. |

*A year of money in and money out, netted off*

```go
func netFlowYear(ui *kvitui.UI) unison.Paneler {
    flow := kvitui.NewNetFlow(ui,
        []float64{0.62, 0.55, 0.71, 0.58, 0.64, 0.60, 0.66, 0.59, 0.63, 0.70, 0.61, 0.65},
        []float64{0.48, 0.72, 0.51, 0.66, 0.44, 0.81, 0.52, 0.47, 0.69, 0.55, 0.90, 0.50},
        "Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec")
    flow.Maximum = 1
    flow.RisingLabel, flow.FallingLabel, flow.NetLabel = "Money in", "Money out", "Kept"
    // Money in and money out are good and bad news, so this chart says so
    // with the meaning colours; a chart's default is the categorical pair.
    flow.RisingInk, flow.FallingInk = kvitui.InkSuccess, kvitui.InkDanger
    flow.Label = "Cash flow by month"
    return kvitui.FullWidth(flow)
}
```

*Daily columns, where the names thin out, and a period nobody measured*

```go
func netFlowDays(ui *kvitui.UI) unison.Paneler {
    gap := kvitui.NotMeasured
    var days []string
    for d := 1; d <= 20; d++ {
        days = append(days, strconv.Itoa(d))
    }
    flow := kvitui.NewNetFlow(ui,
        []float64{0.2, 0.0, 0.9, 0.1, gap, 0.3, 0.0, 0.5, 0.2, 0.0, 0.7, 0.1, 0.0, 0.4, 0.0, 0.8, 0.2, 0.0, 0.3, 0.6},
        []float64{0.3, 0.4, 0.2, 0.5, gap, 0.1, 0.6, 0.2, 0.7, 0.3, 0.2, 0.4, 0.5, 0.1, 0.3, 0.2, 0.6, 0.4, 0.2, 0.3},
        days...)
    flow.Maximum, flow.Label = 1, "Cash flow by day"
    return kvitui.FullWidth(flow)
}
```

### KvitTrend

A series with a value axis and a hover crosshair — read for values, where a spark is read for shape. A gap in the data draws as a gap: interpolating over a hole asserts values nobody measured. A second series is dashed as well as differently coloured, and both are named in the key and in the crosshair. The caller can write the values, as amounts of money are, and name the periods.

```go
func NewTrend(ui *UI, points ...float64) *Trend
```

| Field | Type | |
|---|---|---|
| `Points` | `[]float64` | Points are the values, oldest first; NotMeasured for a gap. |
| `MinimumY` | `float64` | MinimumY and MaximumY are the scale's ends. |
| `MaximumY` | `float64` | MinimumY and MaximumY are the scale's ends. |
| `Ink` | `Ink` | Ink is the line's colour; the accent unless set. |
| `Label` | `string` | Label and Unit say what the line is. |
| `Unit` | `string` | Label and Unit say what the line is. |
| `Format` | `func(value float64) string` | Format writes a value as the reader sees it, such as "$8,000": beside the gridlines, under the pointer and in the scale a screen reader is told, none of which then has Unit after it. |
| `PeriodName` | `func(period int) string` | PeriodName names a period, counted from 0, such as "Mar 14, 2027". |
| `Ticks` | `[]TrendTick` | Ticks are names drawn under the plot, each centred on its period and kept inside the chart. |
| `EdgeRoom` | `Measure` | EdgeRoom is room kept free above, below and to the right of the plot, so that a mark Overlay draws around a point on the plot's edge is not cut off, nor the line's round end; none unless set. |
| `Gridlines` | `int` | Gridlines is how many horizontal lines, at least two; 3 unless set. |
| `Second` | `[]float64` | Second is an optional second series, dashed, in SecondInk (UI.InkBesideAccent unless set), named SecondLabel. |
| `SecondInk` | `Ink` |  |
| `SecondLabel` | `string` |  |
| `Overlay` | `func(gc *unison.Canvas, plot geom.Rect)` | Overlay draws over the plot after the lines, given the plot's box, so an annotation lines up with the same arithmetic the lines use. |

*A series, and the empty state*

```go
func trendAndEmpty(ui *kvitui.UI) unison.Paneler {
    balance := kvitui.NewTrend(ui, 400, 620, 580, 900, kvitui.NotMeasured, 1400, 1250, 1700)
    balance.Label, balance.Unit, balance.MaximumY = "Balance", "GBP", 2000
    savings := kvitui.NewTrend(ui)
    savings.Label = "Savings"
    return kvitui.FullWidth(kvitui.Column(ui, kvitui.SizeSpaceLoose,
        balance, kvitui.Height(ui, kvitui.Px(90), savings)))
}
```

*Two series, with an annotation drawn over the plot*

```go
func trendTwoSeries(ui *kvitui.UI) unison.Paneler {
    gap := kvitui.NotMeasured
    worth := kvitui.NewTrend(ui, 400, 620, 580, 900, 1150, 1400, 1250, 1700)
    worth.Label, worth.SecondLabel, worth.Unit, worth.MaximumY = "Assets", "Liabilities", "GBP", 2000
    worth.Second = []float64{gap, gap, 300, 340, 320, 290, 260, 240}
    // Where the second account's history begins, drawn over the plot with
    // the same arithmetic the lines use.
    worth.Overlay = func(gc *unison.Canvas, plot geom.Rect) {
        x := plot.X + plot.Width*2/7
        mark := geom.NewRect(x, plot.Y, float32(ui.Interface.Hairline()), plot.Height)
        gc.DrawRect(mark, kvitui.Color(kvitui.InkMarker.Of(ui)).Paint(gc, mark, paintstyle.Fill))
        note := ui.Fonts.Layout(kvitui.Caption(ui, "history starts here", kvitui.InkTextFaint), kvitui.NoOptions)
        _, h := note.Size()
        note.Draw(gc, x+float32(ui.Interface.SpaceSnug()), plot.Bottom()-h)
    }
    return kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(150), worth))
}
```

*Amounts of money over dates, with the lowest day ringed*

```go
func trendMoneyAndDates(ui *kvitui.UI) unison.Paneler {
    // Sixty days of a household's accounts: pay every 14 days, rent on the
    // first of the month, and a little spent each day.
    first := time.Date(2027, time.March, 14, 0, 0, 0, 0, time.UTC)
    var balance, planned []float64
    var ticks []kvitui.TrendTick
    amount, lowest := 6200.0, 0
    for i := range 60 {
        day := first.AddDate(0, 0, i)
        amount -= 95
        if i%14 == 5 {
            amount += 2150
        }
        if day.Day() == 1 {
            amount -= 2400
        }
        if day.Day() == 1 || day.Day() == 15 {
            ticks = append(ticks, kvitui.TrendTick{Period: i, Label: day.Format("Jan 2")})
        }
        balance = append(balance, amount)
        if amount < balance[lowest] {
            lowest = i
        }
        plan := kvitui.NotMeasured // before the first plan
        if i >= 24 {
            plan = amount - 1250
        }
        planned = append(planned, plan)
    }
    forecast := kvitui.NewTrend(ui, balance...)
    forecast.Second = planned
    forecast.Label, forecast.SecondLabel = "Balance", "With plans"
    forecast.MaximumY, forecast.Gridlines = 9000, 4
    dollars := message.NewPrinter(language.AmericanEnglish)
    forecast.Format = func(value float64) string {
        if value < 0 {
            return dollars.Sprintf("-$%.0f", -value)
        }
        return dollars.Sprintf("$%.0f", value)
    }
    forecast.PeriodName = func(period int) string { return first.AddDate(0, 0, period).Format("Jan 2, 2006") }
    forecast.Ticks = ticks
    // A ring around the lowest day, which EdgeRoom keeps whole when that is
    // the last one.
    forecast.EdgeRoom = kvitui.Px(6)
    forecast.Overlay = func(gc *unison.Canvas, plot geom.Rect) {
        x := plot.X + plot.Width*float32(lowest)/float32(len(balance)-1)
        y := plot.Bottom() - plot.Height*float32(balance[lowest]/forecast.MaximumY)
        radius := float32(ui.Interface.Px(4))
        ring := kvitui.Color(kvitui.InkTextPrimary.Of(ui)).Paint(gc, plot, paintstyle.Stroke)
        ring.SetStrokeWidth(float32(ui.Interface.Px(2)))
        gc.DrawCircle(geom.NewPoint(x, y), radius, ring)
    }
    return kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(180), forecast))
}
```

### KvitDistribution

How a set of values is spread. An average of four days and an average made of one twenty-day outlier are the same number and different situations.

```go
func NewDistribution(ui *UI) *Distribution
```

| Field | Type | |
|---|---|---|
| `Minimum` | `float64` | The five numbers. |
| `LowerQuartile` | `float64` | The five numbers. |
| `Median` | `float64` | The five numbers. |
| `UpperQuartile` | `float64` | The five numbers. |
| `Maximum` | `float64` | The five numbers. |
| `ScaleMinimum` | `float64` | ScaleMinimum and ScaleMaximum are the scale's ends. |
| `ScaleMaximum` | `float64` | ScaleMinimum and ScaleMaximum are the scale's ends. |
| `Measured` | `bool` | Measured is false for a spread nobody measured, drawn as "—". |
| `Ink` | `Ink` | Ink is the box's colour; the accent unless set. |
| `Label` | `string` | Label and Unit say what it is, for a screen reader. |
| `Unit` | `string` | Label and Unit say what it is, for a screen reader. |

*Two rows on one scale*

```go
func distributionRows(ui *kvitui.UI) unison.Paneler {
    card := kvitui.NewDistribution(ui)
    card.Label, card.Unit, card.ScaleMaximum = "Time to settle, card", "d", 30
    card.Minimum, card.LowerQuartile, card.Median, card.UpperQuartile, card.Maximum = 1, 2, 3, 5, 21
    transfer := kvitui.NewDistribution(ui)
    transfer.Label, transfer.Unit, transfer.ScaleMaximum = "Time to settle, transfer", "d", 30
    transfer.Minimum, transfer.LowerQuartile, transfer.Median, transfer.UpperQuartile, transfer.Maximum = 1, 1, 2, 2, 4
    return kvitui.FullWidth(kvitui.Column(ui, kvitui.SizeSpaceLoose, card, transfer))
}
```

### KvitGauge

How much of an allowance is used, with the target marked and a pace mark saying where an even rate would have reached. Sixty percent spent is fine on day eighteen and a problem on day six.

```go
func NewGauge(ui *UI, value, allowance float64) *Gauge
```

| Field | Type | |
|---|---|---|
| `Value` | `float64` | Value against Allowance. |
| `Allowance` | `float64` | Value against Allowance. |
| `Pace` | `float64` | Pace is how far through the period it is, 0 to 1, drawn as a tick; below zero draws none. |
| `Measured` | `bool` | Measured is false for a value nobody measured. |
| `Label` | `string` | Label and Unit say what it is, for a screen reader. |
| `Unit` | `string` | Label and Unit say what it is, for a screen reader. |

*Ahead of pace, behind it, and over*

```go
func gaugePace(ui *kvitui.UI) unison.Paneler {
    gauge := func(value float64, label string) unison.Paneler {
        g := kvitui.NewGauge(ui, value, 600)
        g.Pace, g.Label, g.Unit = 0.6, label, "GBP"
        return g
    }
    return kvitui.FullWidth(kvitui.Column(ui, kvitui.SizeSpaceLoose,
        gauge(240, "Groceries"), gauge(480, "Leisure"), gauge(720, "Transport")))
}
```

### KvitDelta

How much something changed and in which direction, with an arrow as well as a colour. Whether up is good is the caller's to say: a rise in spending and a rise in savings are the same arrow and opposite colours.

```go
func NewDelta(ui *UI, change float64) *Delta
```

| Field | Type | |
|---|---|---|
| `Change` | `float64` | Change is the change. |
| `Unit` | `string` | Unit follows it. |
| `Measured` | `bool` | Measured is false for a change nobody measured. |
| `Good` | `Direction` | Good is the direction that is good; Neither draws the muted colour. |
| `Precision` | `int` | Precision is how many decimal places to draw. |

*Up, down and unchanged*

```go
func deltaDirections(ui *kvitui.UI) unison.Paneler {
    delta := func(change float64, unit string, precision int, good kvitui.Direction) *kvitui.Delta {
        d := kvitui.NewDelta(ui, change)
        d.Unit, d.Precision, d.Good = unit, precision, good
        return d
    }
    unmeasured := kvitui.NewDelta(ui, 0)
    unmeasured.Measured = false
    return kvitui.Row(ui, kvitui.SizeSpaceLoose,
        delta(12.4, "%", 1, kvitui.Up), delta(-3.2, "%", 1, kvitui.Up), delta(18, "GBP", 0, kvitui.Down),
        delta(0, "", 0, kvitui.Neither), unmeasured)
}
```

### KvitStatTile

A card with a figure, its label, its change and a chart of recent values. Each part has a fixed position so readers can compare figures across a row of cards.

```go
func NewStatTile(ui *UI, label, value, unit string) *StatTile
```

| Field | Type | |
|---|---|---|
| `Card` | embedded | Everything a Card has. |
| `Label` | `string` | Label names the figure; Value and Unit are the figure. |
| `Value` | `string` | Label names the figure; Value and Unit are the figure. |
| `Unit` | `string` | Label names the figure; Value and Unit are the figure. |
| `Measured` | `bool` | Measured is false for a figure nobody measured. |
| `HasChange` | `bool` | HasChange draws Change with the Good direction. |
| `Change` | `float64` |  |
| `Good` | `Direction` |  |
| `History` | `[]float64` | History is the recent shape; NotMeasured for a gap. |
| `Caption` | `string` | Caption is a line under it all. |

Methods: `Focus`, `Hovered`, `KeyboardFocus`, `Pressed`, `SetTooltip`, `TooltipWords`.

*A dashboard row*

```go
func statTileRow(ui *kvitui.UI) unison.Paneler {
    balance := kvitui.NewStatTile(ui, "Balance", "4,182.30", "GBP")
    balance.HasChange, balance.Change, balance.Good = true, 240.10, kvitui.Up
    balance.History = []float64{3200, 3400, 3390, 3800, 4000, 4182}
    spent := kvitui.NewStatTile(ui, "Spent this month", "812.40", "GBP")
    spent.HasChange, spent.Change, spent.Good = true, 96.20, kvitui.Down
    spent.Caption = "12 days remaining"
    uncategorised := kvitui.NewStatTile(ui, "Uncategorised", "", "")
    uncategorised.Measured = false
    return kvitui.Row(ui, kvitui.SizeColumnGap, balance, spent, uncategorised)
}
```

### KvitFigureBlock

A figure with its name under it: one number a reader is meant to take away. The number is above and larger, because a row of these is read across the numbers.

```go
func NewFigureBlock(ui *UI, value, unit, label string) *FigureBlock
```

| Field | Type | |
|---|---|---|
| `Figure` | `*Figure` |  |
| `Label` | `string` | Label names the figure. |

*A row of three*

```go
func figureBlockRow(ui *kvitui.UI) unison.Paneler {
    reconciled := kvitui.NewFigureBlock(ui, "", "", "Reconciled")
    reconciled.Figure.Measured = false
    return kvitui.Row(ui, kvitui.Px(40),
        kvitui.NewFigureBlock(ui, "1,284", "", "Transactions"), kvitui.NewFigureBlock(ui, "97", "%", "Categorised"), reconciled)
}
```

### KvitCell

One cell of a table, drawn according to what kind of value its column holds. The kind comes from the column, so every cell in it aligns the same way and says the same thing about a missing value. A cell formats nothing: Money and Figure are given the string they draw.

```go
func NewCell(ui *UI, kind CellKind, v CellValue) *Cell
```

| Field | Type | |
|---|---|---|
| `Kind` | `CellKind` | Kind is how the cell is drawn. |
| `Value` | `CellValue` | Value is what it holds. |
| `Leads` | `bool` | Leads draws the text in the link colour: the row's name, which the reader presses to open the row. |
| `Selected` | `bool` | Selected draws the text in the primary colour. |
| `Current` | `bool` | Current says the keyboard cursor is on the cell, which discloses a value cut short as the pointer does. |
| `OnToggle` | `func(checked bool)` | OnToggle asks for a Check cell's box to change. |

*The six kinds a column of values can be*

```go
func cellKinds(ui *kvitui.UI) unison.Paneler {
    cell := func(kind kvitui.CellKind, v kvitui.CellValue) unison.Paneler {
        return kvitui.FullWidth(kvitui.NewCell(ui, kind, v))
    }
    return kvitui.FullWidth(kvitui.Column(ui, kvitui.SizeSpaceTight,
        cell(kvitui.CellText, kvitui.CellValue{Text: "Payment to Harlow depot"}),
        cell(kvitui.CellDate, kvitui.CellValue{Date: time.Date(2026, 8, 30, 0, 0, 0, 0, time.UTC)}),
        cell(kvitui.CellSlug, kvitui.CellValue{Text: "TX-00173404"}),
        cell(kvitui.CellFigure, kvitui.CellValue{Text: "1284.5", Unit: "GBP"}),
        // Money takes an amount that has already been formatted. The cell
        // does no arithmetic: an amount is a count of the minor unit of its
        // own currency, and how many minor digits it has is the currency's.
        cell(kvitui.CellMoney, kvitui.CellValue{Text: "-42.90", Unit: "GBP"}),
        cell(kvitui.CellChip, kvitui.CellValue{Text: "Settled", Tone: kvitui.ToneSuccess}),
        cell(kvitui.CellFigure, kvitui.CellValue{Unmeasured: true})))
}
```

*Several states at once, and a row the reader picks*

```go
func cellStatesAndPick(ui *kvitui.UI) unison.Paneler {
    // Every state a row is in at once, one dot each. Each mark has a tone,
    // the shape that says the same thing without colour, and the word that
    // is both the tooltip and what a screen reader says.
    marks := kvitui.NewCell(ui, kvitui.CellMarks, kvitui.CellValue{Marks: []kvitui.CellMark{
        {Tone: kvitui.ToneSuccess, Shape: kvitui.ShapeCircle, Label: "Settled"},
        {Tone: kvitui.ToneWarning, Shape: kvitui.ShapeDiamond, Label: "Not reviewed"},
        {Tone: kvitui.ToneNeutral, Shape: kvitui.ShapeSquare, Label: "Has an attachment"},
    }})
    // The box does not tick itself. Whatever owns the selection does, and
    // the cell redraws from it, so a request that is refused leaves no tick.
    picked := kvitui.NewCell(ui, kvitui.CellCheck, kvitui.CellValue{Checked: true})
    picked.OnToggle = func(wanted bool) {
        picked.Value.Checked = wanted
        picked.MarkForLayoutAndRedraw()
    }
    return kvitui.FullWidth(kvitui.Column(ui, kvitui.SizeSpaceTight, kvitui.FullWidth(marks), kvitui.FullWidth(picked)))
}
```

*A value the column cut short*

```go
func cellCutShort(ui *kvitui.UI) unison.Paneler {
    // A value wider than its column. The model gives the whole of it as
    // FullText, and the cell shows it under the pointer and under the
    // keyboard cursor, which the view says is here through Current.
    return kvitui.Width(ui, kvitui.Px(150), kvitui.NewCell(ui, kvitui.CellText, kvitui.CellValue{
        Text:     "Harlow depot retainer",
        FullText: "Harlow depot — quarterly maintenance retainer",
    }))
}
```

### KvitTable

A dense, configurable table over a model. Columns sort, resize, move and open a menu from their own header, by keyboard as well as pointer; a row opens its record on one press; and a Check column draws a box per row with a box in its header for every row shown. The model says what each column is and answers each cell with its value, its unit, its marks, whether its box is ticked and the whole of a value the column cut short, which the cell then discloses on hover and under the keyboard cursor. Holds smooth scrolling and sub-100 ms filtering at 250,000 rows with twelve columns of value.

```go
func NewTable(ui *UI, model TableModel) *Table
```

| Field | Type | |
|---|---|---|
| `Model` | `TableModel` | Model is what the table shows. |
| `Label` | `string` | Label names the table for a screen reader; "Table" unless set. |
| `EmptyTitle` | `string` | EmptyTitle and EmptyDetail are what the table says when it has no rows, which is a thing to say rather than a blank grid to leave. |
| `EmptyDetail` | `string` | EmptyTitle and EmptyDetail are what the table says when it has no rows, which is a thing to say rather than a blank grid to leave. |
| `HiddenColumns` | `[]int` | HiddenColumns are the model columns the reader has hidden. |
| `Order` | `[]int` | Order is the model columns in the order they are shown; nil is the model's order. |
| `Widths` | `map[int]int` | Widths are the columns the reader has resized, by model column, in design pixels. |
| `SortColumn` | `int` | SortColumn is the column the rows are ordered by, -1 for none, and SortAscending its direction. |
| `SortAscending` | `bool` |  |
| `HeaderChecked` | `bool` | HeaderChecked and HeaderPartial are what the box in a Check column's header shows: every row shown, or some of them. |
| `HeaderPartial` | `bool` | HeaderChecked and HeaderPartial are what the box in a Check column's header shows: every row shown, or some of them. |
| `RowsOpen` | `bool` | RowsOpen draws, in a strip of its own down the right-hand edge, the mark that says a press on a row opens something. |
| `OpensColumn` | `int` | OpensColumn is the column holding the row's name, drawn in the link colour to say the row opens something; -1 for none. |
| `OpensLabel` | `string` | OpensLabel says in words what pressing a row opens, on the strip's tooltip. |
| `OnRowPressed` | `func(row int)` | OnRowPressed runs on one press on a row, which is how a ledger row opens its record; OnRowActivated on a double press and on Return. |
| `OnRowActivated` | `func(row int)` | OnRowPressed runs on one press on a row, which is how a ledger row opens its record; OnRowActivated on a double press and on Return. |
| `OnSort` | `func(column int, ascending bool)` | OnSort runs when the reader asks for a different order. |
| `OnHeaderToggled` | `func(checked bool)` | OnHeaderToggled runs when the box in a Check column's header is pressed, with the state asked for. |
| `OnCellToggled` | `func(row, column int, checked bool)` | OnCellToggled runs when one row's box is pressed, with the state asked for. |
| `OnRowsMoved` | `func(rows []int, to int)` | OnRowsMoved lets the reader put the rows in order by hand, while they are not sorted by a column. |
| `DropTree` | `*Tree` | DropTree is a tree in the same window that the rows can be moved into, as notes into a folder. |
| `OnRowsDropped` | `func(rows, into []int)` | OnRowsDropped runs when the reader has moved rows into a node of DropTree, with their places, in order, and the node's path. |
| `CanDropRows` | `func(rows, into []int) bool` | CanDropRows says whether a node takes the rows, such as not the folder they are in. |

Methods: `CanMoveRows`, `CopySelection`, `CurrentRow`, `DropRows`, `FocusRow`, `HideColumn`, `IsRowSelected`, `MoveColumnBy`, `MoveRowBy`, `MoveRows`, `Position`, `Refresh`, `Reset`, `ResizeColumnBy`, `RowAt`, `RowCount`, `RowDropItems`, `RowMoveItems`, `ScrollTo`, `SelectedRows`, `SortBy`.

*Two hundred and fifty thousand rows*

```go
func tableQuarterMillion(ui *kvitui.UI) unison.Paneler {
    rows := kvitui.NewBenchmarkTableModel(kvitui.BenchmarkRows)
    return kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(260), kvitui.NewTable(ui, rows)))
}
```

*Sorting, a column menu and a column of boxes*

```go
func tableSortingAndBoxes(ui *kvitui.UI) unison.Paneler {
    rows := kvitui.NewBenchmarkTableModel(400)
    table := kvitui.NewTable(ui, rows)
    // Six of the thirteen columns, so the boxes at the right-hand end are on
    // screen without scrolling.
    table.HiddenColumns = []int{1, 2, 5, 8, 10, 11}
    // The table draws the indicator and says what was asked for; putting the
    // rows in that order is the application's, because the model is. Nothing
    // here sorts, so the arrow stays where it was set.
    table.SortColumn, table.SortAscending = 0, false
    // The column of boxes, and the box in its header for every row shown.
    // The ticks are the model's, kept by the underlying row, so narrowing
    // the filter does not lose them.
    ticked := func() {
        table.HeaderChecked, table.HeaderPartial = rows.AllShownChecked(), rows.SomeShownChecked()
        table.Refresh()
    }
    table.OnHeaderToggled = func(wanted bool) { rows.SetEveryShownChecked(wanted); ticked() }
    table.OnCellToggled = func(row, _ int, wanted bool) { rows.SetChecked(row, wanted); ticked() }
    // The mark that says a press on a row opens something, drawn at rest in
    // a strip of its own rather than in a column, so a reader can tell which
    // lists lead anywhere without sweeping the pointer across them.
    table.RowsOpen = true
    table.OnRowPressed = func(row int) { rows.SetChecked(row, true); ticked() }
    return kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(260), table))
}
```

*Nothing to show*

```go
func tableEmpty(ui *kvitui.UI) unison.Paneler {
    table := kvitui.NewTable(ui, kvitui.NewBenchmarkTableModel(0))
    table.EmptyTitle, table.EmptyDetail = "No transactions", "Nothing matches the current filter."
    return kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(200), table))
}
```

*Rows to sort, or to drag into order*

```go
func tableRowsMove(ui *kvitui.UI) unison.Paneler {
    rows := parcels{{"Basket", "Harlow", "1.2"}, {"Chair", "Newhaven", "6.5"}, {"Desk lamp", "Harlow", "2.1"},
        {"Garden bench", "Ashford", "9.8"}, {"Mirror", "Ashford", "4.0"}}
    table := kvitui.NewTable(ui, rows)
    // While no column sorts the rows, the reader can put them in order: by
    // dragging one or several selected ones, with Alt and an arrow key, or from
    // a row's menu.
    table.OnRowsMoved = func(moved []int, to int) {
        copy(rows, kvitui.MovedRows(rows, moved, to))
    }
    table.OnSort = func(column int, ascending bool) {
        if column < 0 {
            return // the order stays, for the reader to change
        }
        slices.SortStableFunc(rows, func(a, b struct{ name, place, kilos string }) int {
            by := cmp.Compare([]string{a.name, a.place, a.kilos}[column], []string{b.name, b.place, b.kilos}[column])
            if !ascending {
                by = -by
            }
            return by
        })
        table.Refresh()
    }
    return kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(200), table))
}
```

*Rows to drag into a folder*

```go
func tableRowsDrop(ui *kvitui.UI) unison.Paneler {
    folders := kvitui.NewTree(ui, "Folders",
        kvitui.TreeNode{Label: "Harlow", Children: []kvitui.TreeNode{{Label: "Morning round"}, {Label: "Evening round"}}},
        kvitui.TreeNode{Label: "Ashford"})
    folders.ExpandTo(1)
    rows := parcels{{"Basket", "Harlow", "1.2"}, {"Chair", "Newhaven", "6.5"}, {"Desk lamp", "Harlow", "2.1"},
        {"Garden bench", "Ashford", "9.8"}, {"Mirror", "Ashford", "4.0"}}
    table := kvitui.NewTable(ui, rows)
    // The reader drags one row or several selected ones onto a folder, or uses
    // "Move to" in a row's menu.
    table.DropTree = folders
    table.OnRowsDropped = func(moved, into []int) {
        for _, row := range slices.Backward(moved) {
            rows = slices.Delete(slices.Clone(rows), row, row+1)
        }
        table.Model = rows
    }
    return kvitui.FullWidth(kvitui.Row(ui, kvitui.SizeColumnGap,
        kvitui.Sized(ui, kvitui.Px(180), kvitui.Px(200), folders), kvitui.Sized(ui, kvitui.Px(500), kvitui.Px(200), table)))
}
```

### KvitScrollBar

A scroll bar with its own space beside the content. The last column of a table stays visible while you scroll.

```go
func NewScrollBar(ui *UI, horizontal bool) *unison.ScrollBar
```

NewScrollBar returns a scroll bar that occupies a strip of its own rather than floating over what it scrolls.

*Beside a scrolling column*

```go
func scrollBarBesideColumn(ui *kvitui.UI) unison.Paneler {
    rows := make([]unison.Paneler, 10)
    for i := range rows {
        rows[i] = kvitui.NewSlimRow(ui, fmt.Sprintf("Row %d", i+1))
    }
    region := kvitui.NewRegion(ui, kvitui.Column(ui, kvitui.Px(0), rows...))
    return kvitui.Sized(ui, kvitui.Px(480), kvitui.Px(120), region)
}
```

### KvitMenu

A list of commands opened by a button, a right-click, the Menu key or Shift+F10. Kvit draws menus on Windows and Linux. macOS draws its own. A long menu scrolls, showing up to fifteen lines at a time. A menu is never wider than its window: words too long for it are cut, the shortcut after them is not, and the line's tooltip shows them whole. `SplitMenu` makes the lines of a menu that lists things by name, such as every project: up to seven names are one list, and of more the ones to put first stand at the top and the others follow after a separator. Up to seven others are lines of the menu itself. More are in submenus of seven, each called by its first and last name, and one left over at the end is a line of its own. It is for a menu a press on a control opens, not for a context menu, and for up to 133 names; for a longer list use KvitTypeAhead.

```go
func (u *UI) ShowMenu(anchor unison.Paneler, title string, items []MenuItem) (closeMenu func())
```

ShowMenu opens a menu of items under anchor, and returns the function that closes it.

```go
func (u *UI) ShowMenuAt(owner unison.Paneler, part geom.Rect, title string, items []MenuItem) (closeMenu func())
```

ShowMenuAt opens a menu of items with its top left corner at the bottom left of one part of owner, given in owner's own coordinates, such as one column of a table's header or the point a right-click landed on, and returns the function that closes it.

```go
func SplitMenu(names, first []string, line func(name string) MenuItem) []MenuItem
```

SplitMenu returns the lines of a menu that lists things by name, such as every project, split so that a long list keeps to the rules: at most seven lines to a group and to a submenu, and submenus one level deep (CMD-12, CMD-13).

*Opened, with shortcuts and a destructive item*

```go
func menuOpened(ui *kvitui.UI) unison.Paneler {
    stage := kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(170), unison.NewPanel()))
    // Opened at the stage's top left once it is in a window.
    whenShown(stage, func() {
        ui.ShowMenuAt(stage, geom.Rect{}, "", []kvitui.MenuItem{
            {Text: "Open", Symbol: "file", Shortcut: command(unison.KeyO)},
            {Text: "Duplicate", Symbol: "copy", Shortcut: command(unison.KeyD)},
            {Text: "Archive", Symbol: "archive"},
            {Separator: true},
            {Text: "Delete", Symbol: "trash", Danger: true},
        })
    })
    return stage
}
```

*Long, capped at fifteen lines with a handle for the rest*

```go
func menuLong(ui *kvitui.UI) unison.Paneler {
    stage := kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(170), unison.NewPanel()))
    // A menu of twenty-one projects in three groups of seven, capped at
    // fifteen lines with a handle for the rest: the lines scroll under the
    // wheel and the arrow keys. The groups keep the seven-to-a-group rule.
    whenShown(stage, func() {
        var items []kvitui.MenuItem
        for i := 1; i <= 21; i++ {
            if i == 8 || i == 15 {
                items = append(items, kvitui.MenuItem{Separator: true})
            }
            items = append(items, kvitui.MenuItem{Text: fmt.Sprintf("Project %02d", i), Verbatim: true})
        }
        ui.ShowMenuAt(stage, geom.Rect{}, "Projects", items)
    })
    return stage
}
```

*Thirty names split: the likeliest first, the others in submenus*

```go
func menuSplit(ui *kvitui.UI) unison.Paneler {
    stage := kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(290), unison.NewPanel()))
    // Thirty projects, more than a menu should list in one go: the current one
    // and those worked on lately stand first, and the others are in submenus
    // of seven, each called by its first and last name.
    projects := []string{"almanac", "atlas", "beehive", "birdsong", "chess-club", "compost", "darkroom", "field-notes",
        "garden", "harbour", "herbarium", "invoices", "kiln", "ledger", "lighthouse", "maps", "night-sky", "orchard",
        "photo-sync", "pottery", "quilts", "r&d", "recipes", "sailing", "seed-swap", "tide-tables", "trail-log",
        "violin", "weather", "workshop"}
    current := "recipes"
    recent := []string{current, "photo-sync", "garden"}
    whenShown(stage, func() {
        ui.ShowMenuAt(stage, geom.Rect{}, "Move into", kvitui.SplitMenu(projects, recent, func(name string) kvitui.MenuItem {
            return kvitui.MenuItem{Text: kvitui.PlainMenuText(name), Verbatim: true, Radio: true, Checked: name == current,
                OnSelect: func() {}}
        }))
    })
    return stage
}
```

### KvitMenuItem

One line of a menu, carrying its shortcut on the right — which is how a menu teaches a faster route to a reader who keeps using it. A line made from a `Command` takes its words, key and state from it. A switch keeps its name and a tick on Windows and Linux and swaps its words on a Mac; one of a set of options has a bullet on Windows and Linux and a tick on a Mac. `Picture` draws a picture for the line in the symbol's column, fitted inside it with its shape kept, in place of `Symbol`. A menu with both pictures and lines that can have a mark has a column for the marks before the one for the pictures, so a ticked line and the chosen one of a set of options keep their pictures; in a menu with no pictures the mark takes the symbol's place. The system's menu on a Mac draws no symbols and no pictures. A picture keeps its own colours, and one in a single colour given as `InkPicture(picture, ink)` is drawn in the ink instead, and in the words' colour on the line the Mac look lights.

| Field | Type | |
|---|---|---|
| `Command` | `*Command` | Command is what the line runs: its words, symbol, shortcut, explanation, tick and whether it can act now all come from the command, read as the menu opens, unless the fields below are set. |
| `Text` | `string` | Text is what the line says, in sentence case: kvit-ui writes it in title case on the macOS form (WRD-6). |
| `Verbatim` | `bool` | Verbatim leaves Text as written on both forms, for a line naming the reader's own thing, such as a recent file; pass such words through PlainMenuText too. |
| `Asks` | `bool` | Asks marks a line that asks for more before acting: "…" is added to its words (WRD-4). |
| `Shortcut` | `Shortcut` | Shortcut is the key shown at the right of the line, which is how a menu teaches that there is a faster way; the zero value shows none. |
| `Key` | `unison.KeyBinding` | Key is a shortcut given as unison's key binding, shown as unison writes it; Shortcut is the form-aware way. |
| `Symbol` | `string` | Symbol is an optional meaning name drawn before the words. |
| `Picture` | `unison.Drawable` | Picture is drawn before the words in place of Symbol, fitted inside the symbol's column with its shape kept: a line naming something with a picture of its own, such as a project's icon. |
| `Explanation` | `string` | Explanation is one sentence saying what choosing the line does, for a line whose words cannot say it: shown as its tooltip and told to a screen reader, never in place of the words. |
| `Danger` | `bool` | Danger draws a destructive line in the danger colour. |
| `Checked` | `bool` | Checked marks an option that is on with a tick. |
| `Radio` | `bool` | Radio marks the line as one of a set of options of which one is chosen: the chosen one, Checked, has a bullet on the Windows form and a tick on the macOS form (CMD-15). |
| `Mixed` | `bool` | Mixed marks an option that is on for only part of the selection: no mark on the Windows form, a dash on the macOS form (CMD-15). |
| `TurnOn` | `string` | TurnOn and TurnOff are an on-and-off line's words on the macOS form, where the line says what choosing it does: TurnOn while it is off, TurnOff while it is on, with no tick. |
| `TurnOff` | `string` | TurnOn and TurnOff are an on-and-off line's words on the macOS form, where the line says what choosing it does: TurnOn while it is off, TurnOff while it is on, with no tick. |
| `Default` | `bool` | Default marks what double-clicking or Return on the item does, drawn in bold in a context menu on the Windows form (CMD-10). |
| `Disabled` | `bool` | Disabled draws the line and does nothing when chosen. |
| `Separator` | `bool` | Separator makes the line a divider between groups instead. |
| `OnSelect` | `func()` | OnSelect runs when the line is chosen. |
| `Items` | `[]MenuItem` | Items make the line open a submenu of its own instead of acting: beside the line, when the pointer rests on it or on Right, Return or Space, and closed again by Left or Escape. |

*Ordinary, disabled and destructive*

```go
func menuItemForms(ui *kvitui.UI) unison.Paneler {
    stage := kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(110), unison.NewPanel()))
    whenShown(stage, func() {
        ui.ShowMenuAt(stage, geom.Rect{}, "", []kvitui.MenuItem{
            {Text: "Reconcile", Symbol: "check", Shortcut: command(unison.KeyR)},
            {Text: "Split", Symbol: "split", Disabled: true},
            {Text: "Delete", Symbol: "trash", Danger: true},
        })
    })
    return stage
}
```

*A picture in the symbol's column: an SVG, a PNG and a wide PNG, a logo in one colour and a symbol, with the marks of a ticked line and a chosen option before them*

```go
func menuItemPictures(ui *kvitui.UI) unison.Paneler {
    stage := kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(330), unison.NewPanel()))
    // A line naming something with a picture of its own: the picture stands in
    // the symbol's column, fitted inside it with its shape kept, and the words
    // line up. Words that are not the app's own are Verbatim. A tick, and the
    // bullet of the chosen one of a set of options, stand in a column of their
    // own before the pictures, so a marked line keeps its picture or symbol. A
    // line that cannot act dims its picture. A logo in
    // one colour goes through InkPicture, which draws it in the colour of the
    // words in every theme, and in white on the line the Mac look lights.
    whenShown(stage, func() {
        ui.ShowMenuAt(stage, geom.Rect{}, "Add to project", []kvitui.MenuItem{
            {Text: "An SVG picture", Verbatim: true, Picture: svgPicture()},
            {Text: "A PNG picture", Verbatim: true, Picture: pngPicture()},
            {Text: "A wide PNG picture", Verbatim: true, Picture: widePicture()},
            {Text: "A logo in one colour", Verbatim: true, Picture: kvitui.InkPicture(logoPicture(), kvitui.InkTextPrimary)},
            {Text: "The folder symbol", Verbatim: true, Symbol: "folder"},
            {Text: "A picture, ticked", Verbatim: true, Picture: pngPicture(), Checked: true},
            {Text: "A picture, disabled", Verbatim: true, Picture: pngPicture(), Disabled: true},
            {Separator: true},
            {Text: "An option with a picture", Verbatim: true, Radio: true, Picture: svgPicture()},
            {Text: "An option with a symbol", Verbatim: true, Radio: true, Symbol: "folder"},
            {Text: "An option chosen", Verbatim: true, Radio: true, Checked: true, Picture: pngPicture()},
        })
    })
    return stage
}
```

*Lines that open a submenu*

```go
func menuItemSubmenu(ui *kvitui.UI) unison.Paneler {
    stage := kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(80), unison.NewPanel()))
    // A line with items of its own opens them beside it, and draws a
    // chevron where a shortcut would go.
    whenShown(stage, func() {
        ui.ShowMenuAt(stage, geom.Rect{}, "", []kvitui.MenuItem{
            {Text: "Turn into", Symbol: "rename", Items: []kvitui.MenuItem{{Text: "Heading"}, {Text: "Quote"}}},
            {Text: "Copy as", Symbol: "copy", Items: []kvitui.MenuItem{{Text: "Markdown"}, {Text: "Plain text"}}},
        })
    })
    return stage
}
```

*A switch, a set of options and an option on for part of the selection*

```go
func menuItemStates(ui *kvitui.UI) unison.Paneler {
    stage := kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(170), unison.NewPanel()))
    whenShown(stage, func() {
        ui.ShowMenuAt(stage, geom.Rect{}, "View", []kvitui.MenuItem{
            {Text: "Status bar", TurnOn: "Show status bar", TurnOff: "Hide status bar", Checked: true},
            {Separator: true},
            {Text: "Compact rows", Radio: true},
            {Text: "Comfortable rows", Radio: true, Checked: true},
            {Separator: true},
            {Text: "Bold", Mixed: true},
        })
    })
    return stage
}
```

### KvitTree

A nested list with branches that open and close. Use Left and Right to navigate the hierarchy from the keyboard. When the app takes the moves, a node can be dragged to another place or into another branch, with what it holds.

```go
func NewTree(ui *UI, label string, nodes ...TreeNode) *Tree
```

| Field | Type | |
|---|---|---|
| `Label` | `string` | Label names the tree for a screen reader. |
| `Model` | `TreeModel` | Model is what the tree shows. |
| `OnChoose` | `func(path []int)` | OnChoose runs when the reader moves to a node. |
| `OnActivate` | `func(path []int)` | OnActivate runs when the reader presses Return on a node with no children, or presses one twice. |
| `OnNodeMoved` | `func(from, to []int)` | OnNodeMoved lets the reader put the nodes in order by hand. |
| `CanMove` | `func(node, into []int) bool` | CanMove says whether a node can go into another one, such as only into a folder, and is given an empty path for the top level. |

Methods: `ContextMenuAnchor`, `Current`, `ExpandTo`, `IsExpanded`, `MoveNode`, `NodeAt`, `NodeMoveItems`, `Refresh`, `SetExpanded`.

*A small hierarchy*

```go
func treeAccounts(ui *kvitui.UI) unison.Paneler {
    leaf := func(label string) kvitui.TreeNode { return kvitui.TreeNode{Label: label} }
    accounts := kvitui.NewTree(ui, "Accounts",
        kvitui.TreeNode{Label: "Everyday", Children: []kvitui.TreeNode{leaf("Checking"), leaf("Joint checking"), leaf("Cash")}},
        kvitui.TreeNode{Label: "Savings", Children: []kvitui.TreeNode{
            leaf("Emergency fund"),
            {Label: "Certificates", Children: []kvitui.TreeNode{leaf("18 months"), leaf("3 years")}}}},
        leaf("Credit card"))
    // The top level open, and everything under it closed.
    accounts.ExpandTo(1)
    return kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(250), accounts))
}
```

*Notes to drag into order and into another folder*

```go
func treeFolders(ui *kvitui.UI) unison.Paneler {
    leaf := func(label string) kvitui.TreeNode { return kvitui.TreeNode{Label: label} }
    folders := kvitui.TreeNodes{
        {Label: "Recipes", Children: []kvitui.TreeNode{leaf("Bread"), leaf("Soup"), leaf("Lentil stew")}},
        {Label: "Travel", Children: []kvitui.TreeNode{leaf("Packing list"), leaf("Train times")}},
        {Label: "Garden", Children: []kvitui.TreeNode{leaf("Seeds")}}}
    tree := kvitui.NewTree(ui, "Notes", folders...)
    tree.ExpandTo(1)
    // The reader drags a node to its place, or presses Alt with an arrow key.
    tree.OnNodeMoved = func(from, to []int) {
        folders = folders.Moved(from, to)
        tree.Model = folders
    }
    // A folder stays at the top, and a note goes into a folder.
    tree.CanMove = func(node, into []int) bool { return len(node) == 2 && len(into) == 1 }
    return kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(280), tree))
}
```

### KvitSwitch

An option that takes effect the moment it moves — where a checkbox is a value in a form that takes effect on submit. The knob moves and the track fills, so the state is not resting on hue. The Windows form says On or Off beside it; `OnText` and `OffText` put the app's words in their place on every form, such as why a disabled switch stays on, in the muted colour so they can be read, and a screen reader is told them as the switch's description.

```go
func NewSwitch(ui *UI, label string) *Switch
```

| Field | Type | |
|---|---|---|
| `Text` | `string` | Text is what the switch turns on. |
| `Name` | `string` | Name names the switch for a screen reader where it has no Text, as in a SettingRow, which sets it. |
| `Checked` | `bool` | Checked is whether it is on. |
| `SmallScope` | `bool` | SmallScope marks an option of narrow reach, which the macOS form draws as a checkbox, without the On or Off the Windows form says beside a switch; it acts at once either way. |
| `OnText` | `string` | OnText and OffText are what the switch says after its Text while it is on and while it is off, in place of the On and Off the Windows form says (CTL-6), such as why a switch that cannot be pressed stays on: "Needed for Ask", with the whole reason in its tooltip. |
| `OffText` | `string` | OnText and OffText are what the switch says after its Text while it is on and while it is off, in place of the On and Off the Windows form says (CTL-6), such as why a switch that cannot be pressed stays on: "Needed for Ask", with the whole reason in its tooltip. |
| `OnChange` | `func(checked bool)` | OnChange runs after a press, with the new state. |

Methods: `Focus`, `Hovered`, `KeyboardFocus`, `Pressed`, `SetTooltip`, `TooltipWords`.

*On, off and disabled*

```go
func switchForms(ui *kvitui.UI) unison.Paneler {
    follow := kvitui.NewSwitch(ui, "Follow the system theme")
    follow.Checked = true
    cellular := kvitui.NewSwitch(ui, "Sync over cellular")
    cellular.SetEnabled(false)
    return kvitui.Column(ui, kvitui.SizeSpaceNear,
        kvitui.Left(follow), kvitui.Left(kvitui.NewSwitch(ui, "Reduce motion")), kvitui.Left(cellular))
}
```

*Small scope: a checkbox on the macOS form*

```go
func switchSmallScope(ui *kvitui.UI) unison.Paneler {
    // Whether one account syncs governs one thing; the macOS form draws it
    // as a checkbox, the Windows form as a switch.
    savings := kvitui.NewSwitch(ui, "Sync savings account")
    savings.SmallScope, savings.Checked = true, true
    cards := kvitui.NewSwitch(ui, "Sync credit card")
    cards.SmallScope = true
    return kvitui.Column(ui, kvitui.SizeSpaceNear, kvitui.Left(savings), kvitui.Left(cards))
}
```

*The app's words in place of On, saying why it cannot be turned off*

```go
func switchOwnWords(ui *kvitui.UI) unison.Paneler {
    // Two budgets read this account's spending, so it cannot be turned off:
    // in place of On the switch says why, and its tooltip says it in full.
    checking := kvitui.NewSwitch(ui, "Sync checking account")
    checking.SmallScope, checking.Checked = true, true
    checking.OnText = "Needed for budgets"
    checking.SetEnabled(false)
    checking.SetTooltip(func() string {
        return "Groceries and Travel use this account."
    })
    savings := kvitui.NewSwitch(ui, "Sync savings account")
    savings.SmallScope = true
    return kvitui.Column(ui, kvitui.SizeSpaceNear, kvitui.Left(checking), kvitui.Left(savings))
}
```

### KvitRadioGroup

One choice from a handful where the choice needs explaining. Arrow keys move within the group and Tab leaves it, which a column of separate controls does not do.

```go
func NewRadioGroup(ui *UI, label string, options ...RadioOption) *RadioGroup
```

| Field | Type | |
|---|---|---|
| `Label` | `string` | Label names the group for a screen reader. |
| `Current` | `string` | Current is the chosen option's value. |
| `OnChoose` | `func(value string)` | OnChoose runs when the reader chooses an option. |

Methods: `Choose`, `Options`.

*Three options with detail*

```go
func radioAppearance(ui *kvitui.UI) unison.Paneler {
    appearance := kvitui.NewRadioGroup(ui, "Appearance",
        kvitui.RadioOption{Value: "system", Label: "Follow the system",
            Detail: "Light or dark, whichever the desktop is set to."},
        kvitui.RadioOption{Value: "light", Label: "Always light"},
        kvitui.RadioOption{Value: "dark", Label: "Always dark"})
    appearance.Current = "system"
    return kvitui.FullWidth(appearance)
}
```

### KvitProgress

How far through something the application is. An unknown total is a moving band rather than a bar creeping toward the end, and it carries a label saying how far through what. Work that stands still shows it on the bar itself, by more than colour (FDB-2): while `Paused` the fill turns the warning colour, and with a `Problem` the danger colour, the fill and any band stop, and the pause or error symbol and the words take the place of the time left. The message saying how to fix a problem is the application's, in a KvitNotice beside the bar. When the label or the problem is cut short, both show whole in a tooltip while the pointer rests on the words or the bar.

```go
func NewProgress(ui *UI, label string, value float64) *Progress
```

| Field | Type | |
|---|---|---|
| `Value` | `float64` | Value against Maximum, 1 unless set. |
| `Maximum` | `float64` | Value against Maximum, 1 unless set. |
| `Determinate` | `bool` | Determinate says the total is known; false draws the moving band. |
| `Label` | `string` | Label says what is happening. |
| `ShowPercent` | `bool` | ShowPercent draws the share done beside the label; off unless set, since the label saying what is happening is what the reader needs (FDB-10). |
| `Remaining` | `time.Duration` | Remaining is how long the work is expected to take still, said as "About 3 minutes left" beside the label; 0 says nothing (FDB-10). |
| `HaltText` | `string` | HaltText is the words of the button that stops the work: Cancel while stopping leaves no trace, Stop once what is done is kept (FDB-3, WRD-8); "" draws no button. |
| `OnHalt` | `func()` |  |
| `Pausable` | `bool` | Pausable draws Pause beside the bar, Resume while Paused, for work that cancelling would throw away (FDB-3); OnPause runs with the new state. |
| `Paused` | `bool` | Pausable draws Pause beside the bar, Resume while Paused, for work that cancelling would throw away (FDB-3); OnPause runs with the new state. |
| `OnPause` | `func(paused bool)` |  |
| `Problem` | `string` | Problem says in a few words what stops the work going on, such as "Can't reach the bank"; "" while nothing does. |

Methods: `TooltipWords`.

*Determinate and indeterminate*

```go
func progressForms(ui *kvitui.UI) unison.Paneler {
    reconciling := kvitui.NewProgress(ui, "Reconciling", 0)
    reconciling.Determinate = false
    return kvitui.FullWidth(kvitui.Column(ui, kvitui.SizeSpaceLoose,
        kvitui.FullWidth(kvitui.NewProgress(ui, "Importing statement", 0.47)), kvitui.FullWidth(reconciling)))
}
```

*With Stop, Pause and the time left*

```go
func progressHalt(ui *kvitui.UI) unison.Paneler {
    p := kvitui.NewProgress(ui, "Importing statement", 0.4)
    p.HaltText, p.OnHalt = "Stop", func() {}
    p.Pausable = true
    p.Remaining = 3 * time.Minute
    return kvitui.Width(ui, kvitui.Px(480), p)
}
```

*Paused, and held up by a problem*

```go
func progressStopped(ui *kvitui.UI) unison.Paneler {
    // Work the reader paused and work a problem holds up each show it on the
    // bar itself, by colour, symbol and words. The message saying how to fix
    // the problem is the app's, in a notice beside the bar.
    paused := kvitui.NewProgress(ui, "Importing statement", 0.47)
    paused.Pausable, paused.Paused = true, true
    blocked := kvitui.NewProgress(ui, "Syncing accounts", 0.62)
    blocked.Problem = "Can't reach the bank"
    return kvitui.Width(ui, kvitui.Px(480), kvitui.Column(ui, kvitui.SizeSpaceLoose, kvitui.FullWidth(paused), kvitui.FullWidth(blocked)))
}
```

### KvitProgressRing

Work of unknown length that holds up the window, or a large part of it, shown where its result will appear (FDB-2). In Kvit's look it is a faint circle in the accent with a quarter of it at full strength going round. Windows' look draws an arc that grows and shrinks as it goes round, and the Mac's eight spokes, neither smaller than 20 design pixels across. A component of its own rather than a form of KvitProgress, since it draws no words and has no buttons; the words saying what is under way are the caller's, beside the ring or under it, and `Name` tells them to a screen reader, which hears a busy progress bar. `Diameter` is 14 design pixels unless set, to sit beside a line of body or small text. The quarter moves a twelfth of a turn every 100 ms, read from the clock so every ring turns together, and asks for one redraw at a time, so a hidden or removed ring stops asking. With motion reduced it stands still at the top right, which is how the gallery's screenshots, taken with motion reduced, draw it.

```go
func NewProgressRing(ui *UI, name string) *ProgressRing
```

| Field | Type | |
|---|---|---|
| `Name` | `string` | Name is what a screen reader calls the ring: what is under way. |
| `Diameter` | `Measure` | Diameter is how wide the ring is; 14 design pixels unless set, to sit beside a line of body or small text. |

*Beside the words of what is under way*

```go
func progressRingBesideWords(ui *kvitui.UI) unison.Paneler {
    // The ring stands in front of the line saying what is under way, and a
    // screen reader is told the same words.
    words := "Reading the May statement…"
    return kvitui.Row(ui, kvitui.SizeSpaceSnug, kvitui.NewProgressRing(ui, words), kvitui.NewLabel(ui, words))
}
```

*Larger, where a pane's result will appear*

```go
func progressRingInPlace(ui *kvitui.UI) unison.Paneler {
    // Work that holds up a whole pane shows a larger ring in the middle of
    // where its result will appear, over the words of what it waits for.
    words := "Fetching the accounts from the bank…"
    ring := kvitui.NewProgressRing(ui, words)
    ring.Diameter = kvitui.Px(32)
    waiting := kvitui.Column(ui, kvitui.SizeSpace, kvitui.Centred(ring), kvitui.Centred(kvitui.NewLabel(ui, words)))
    pane := kvitui.NewPanel(ui)
    pane.SetLayout(&unison.FlexLayout{Columns: 1})
    pane.AddChild(kvitui.Centred(waiting))
    return kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(160), pane))
}
```

### KvitSlider

A value chosen by dragging, for a feel rather than a number. Where the exact value matters, KvitStepper or KvitNumberField are right — hitting a particular number on a slider is hard and it cannot be typed.

```go
func NewSlider(ui *UI, label string, value float64) *Slider
```

| Field | Type | |
|---|---|---|
| `Label` | `string` | Label names the value, for a screen reader. |
| `Unit` | `string` | Unit follows the value. |
| `Precision` | `int` | Precision is how many decimal places the value is drawn with. |
| `Value` | `float64` | Value is the value, From and To the range; 0 to 1 unless set. |
| `From` | `float64` | Value is the value, From and To the range; 0 to 1 unless set. |
| `To` | `float64` | Value is the value, From and To the range; 0 to 1 unless set. |
| `Step` | `float64` | Step is how far an arrow key moves it; a tenth of the range unless set. |
| `OnChange` | `func(value float64)` | OnChange runs as the value moves. |

Methods: `Focus`, `Hovered`, `KeyboardFocus`, `Pressed`, `SetTooltip`, `TooltipWords`.

*With its value shown*

```go
func sliderWithValue(ui *kvitui.UI) unison.Paneler {
    opacity := kvitui.NewSlider(ui, "Opacity", 60)
    opacity.To, opacity.Unit = 100, "%"
    return kvitui.Width(ui, kvitui.Px(200), opacity)
}
```

### KvitSplitView

Two regions the reader can resize. The handle is a wide invisible strip with a hairline down the middle, so the target is comfortable and the rule is still thin; it also moves with the arrow keys.

```go
func NewSplitView(ui *UI, panes ...unison.Paneler) *SplitView
```

| Field | Type | |
|---|---|---|
| `Vertical` | `bool` | Vertical stacks the regions top to bottom rather than side by side. |
| `Fill` | `int` | Fill is the region that takes the room the others leave; the last unless set. |
| `OnResize` | `func(pane, design int)` | OnResize runs after the reader resized a region, by dragging a handle or with its arrow keys, with the region and its new size in design pixels, so an application can remember it. |

Methods: `DesignSize`, `SetSize`.

*Two panes*

```go
func splitTwoPanes(ui *kvitui.UI) unison.Paneler {
    pane := func(words string) unison.Paneler {
        p := kvitui.NewPanel(ui)
        p.SetLayout(&unison.FlexLayout{Columns: 1})
        p.AddChild(kvitui.Centred(kvitui.NewLabel(ui, words)))
        return p
    }
    split := kvitui.NewSplitView(ui, pane("left"), pane("right"))
    split.SetSize(0, kvitui.Px(160))
    return kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(120), split))
}
```

### KvitSegmented

One choice from two to five short options, all visible. For example, show which period applies to every chart on a dashboard. An option's `Picture` is drawn before its segment's words, for a choice of things known by their pictures, at the size a KvitSelect with `ShowPicture` has it; options with a picture and options without can stand in one strip, which keeps its height. A logo in one colour goes through `InkPicture` and has the colour of its segment's words, chosen or not. A picture keeps its own colours, and on the chosen segment's accent it stands on a small box of a field's ground, so that one as light as the accent can still be made out. An option's `Symbol` is not drawn. A screen reader hears the option's label alone. `SetEnabled(false)` makes every segment unavailable: the words and pictures are dimmed, the accent goes and the chosen segment has an outline in its place, or the system's disabled fill in a system look. Say why in `UnavailableReason`: it is the tooltip of the whole strip while the strip is disabled, and a screen reader hears it.

```go
func NewSegmented(ui *UI, label string, options ...Option) *Segmented
```

| Field | Type | |
|---|---|---|
| `Label` | `string` | Label names the choice for a screen reader, such as "Theme". |
| `Current` | `string` | Current is the Value of the chosen option. |
| `OnChoose` | `func(value string)` | OnChoose runs after an option is chosen, with its value. |
| `UnavailableReason` | `string` | UnavailableReason says why the strip cannot be used now, in a sentence such as "The notes are being imported." While SetEnabled has the strip disabled, it is the tooltip of every segment and a screen reader is told it. |

Methods: `Choose`, `Options`, `SetEnabled`.

*A period control*

```go
func segmentedPeriod(ui *kvitui.UI) unison.Paneler {
    period := kvitui.NewSegmented(ui, "Period",
        kvitui.Option{Value: "week", Label: "Week"}, kvitui.Option{Value: "month", Label: "Month"},
        kvitui.Option{Value: "quarter", Label: "Quarter"}, kvitui.Option{Value: "year", Label: "Year"})
    period.Current = "month"
    whose := kvitui.NewSegmented(ui, "",
        kvitui.Option{Value: "All", Label: "All"}, kvitui.Option{Value: "Mine", Label: "Mine"})
    return kvitui.Column(ui, kvitui.SizeSpace, kvitui.Left(period), kvitui.Left(whose))
}
```

*Pictures before the words: one with its own colours chosen, and a logo in one colour chosen*

```go
func segmentedPictures(ui *kvitui.UI) unison.Paneler {
    // A choice of things the reader knows by their pictures. The first segment
    // stands for all of them and has none. A logo in one colour goes through
    // InkPicture, which draws it in the colour of its segment's words; the
    // others keep their own colours, on a box of their own while chosen.
    choice := func(current string) *kvitui.Segmented {
        c := kvitui.NewSegmented(ui, "Notes about",
            kvitui.Option{Value: "all", Label: "Every project"},
            kvitui.Option{Value: "photo-sync", Label: "photo-sync", Picture: svgPicture()},
            kvitui.Option{Value: "recipes", Label: "recipes", Picture: widePicture()},
            kvitui.Option{Value: "orbit", Label: "Orbit", Picture: kvitui.InkPicture(logoPicture(), kvitui.InkTextPrimary)})
        c.Current = current
        return c
    }
    return kvitui.Column(ui, kvitui.SizeSpace,
        kvitui.Left(choice("photo-sync")), kvitui.Left(choice("recipes")), kvitui.Left(choice("orbit")))
}
```

*Disabled, with the reason in its tooltip*

```go
func segmentedDisabled(ui *kvitui.UI) unison.Paneler {
    // A choice that cannot be changed now still shows what is chosen, and says
    // why with the pointer over any segment. It is set once: it shows only while
    // the control is disabled.
    notes := kvitui.NewSegmented(ui, "Notes about",
        kvitui.Option{Value: "all", Label: "Every project"},
        kvitui.Option{Value: "photo-sync", Label: "photo-sync", Picture: svgPicture()},
        kvitui.Option{Value: "orbit", Label: "Orbit", Picture: kvitui.InkPicture(logoPicture(), kvitui.InkTextPrimary)})
    notes.Current = "photo-sync"
    notes.UnavailableReason = "The notes are being imported."
    notes.SetEnabled(false)
    return kvitui.Left(notes)
}
```

### KvitTypeAhead

A field offering matches as the reader types, for a list too long to read. Whether the reader may make a new value has no default: a tag picker should let the reader invent one, a category picker should not.

```go
func NewTypeAhead(ui *UI, label string, allowNew bool, source ...Suggestion) *TypeAhead
```

| Field | Type | |
|---|---|---|
| `Field` | embedded | Everything a Field has. |
| `Source` | `[]Suggestion` | Source is everything that could be matched. |
| `AllowNew` | `bool` | AllowNew offers to make what was typed when nothing matches it exactly. |
| `MaximumSuggestions` | `int` | MaximumSuggestions caps the matches shown; 8 unless set. |
| `OnChoose` | `func(value string)` | OnChoose runs with the value chosen, or the words typed when a new one is made. |
| `Rank` | `func(typed string, source []Suggestion) []Suggestion` | Rank, when set, chooses the matches for what is typed and puts them in order, best first, for a list whose order is its own, such as notes ranked by how well their names match; the list still shows at most MaximumSuggestions of them. |

Methods: `Matches`, `SetText`, `SetTrailing`.

*A category picker that will not invent categories*

```go
func typeAheadCategory(ui *kvitui.UI) unison.Paneler {
    var categories []kvitui.Suggestion
    for _, c := range []string{"Groceries", "Transport", "Utilities", "Rent", "Leisure", "Health", "Savings", "Income"} {
        categories = append(categories, kvitui.Suggestion{Value: c})
    }
    // A category picker that will not invent categories: a typo would make
    // a second category beside the right one.
    category := kvitui.NewTypeAhead(ui, "Category", false, categories...)
    category.Placeholder = "Start typing"
    return kvitui.Width(ui, kvitui.Px(240), category)
}
```

### KvitConfirmInPlace

A strip saying what just happened, with the undo inside it. Cheaper than a dialog before every action when the reader is doing the same thing forty times — and right only when the action can really be undone.

```go
func NewConfirmInPlace(ui *UI, text string) *ConfirmInPlace
```

| Field | Type | |
|---|---|---|
| `Text` | `string` | Text says what happened. |
| `UndoText` | `string` | UndoText is the words on the undo; "" draws no undo, for an action that has stopped being reversible. |
| `Shown` | `bool` | Shown opens the strip, growing to its height; false closes it. |
| `Affected` | `int` | Affected is how many things the action touched, so the reader can check the count before undoing; below zero says nothing. |
| `OnUndo` | `func()` | OnUndo and OnDismiss run when the undo or the close button is pressed. |
| `OnDismiss` | `func()` | OnUndo and OnDismiss run when the undo or the close button is pressed. |

*After a bulk edit*

```go
func confirmAfterBulkEdit(ui *kvitui.UI) unison.Paneler {
    done := kvitui.NewConfirmInPlace(ui, "Recategorised as Groceries")
    done.Shown, done.Affected = true, 40
    return kvitui.FullWidth(done)
}
```

### KvitTimeline

A list of events, newest first, showing when each change happened and who made it.

```go
func NewTimeline(ui *UI, label string, entries ...TimelineEntry) *Timeline
```

| Field | Type | |
|---|---|---|
| `Label` | `string` | Label names the history for a screen reader. |
| `Entries` | `[]TimelineEntry` | Entries are the events, newest first. |

*An account's recent history*

```go
func timelineHistory(ui *kvitui.UI) unison.Paneler {
    return kvitui.FullWidth(kvitui.NewTimeline(ui, "Account history",
        kvitui.TimelineEntry{When: "14:02", What: "Statement imported", Who: "agent",
            Detail: "412 transactions, 8 unmatched", Tone: kvitui.ToneSuccess},
        kvitui.TimelineEntry{When: "11:20", What: "Two rows disputed", Who: "you", Tone: kvitui.ToneWarning},
        kvitui.TimelineEntry{When: "Yesterday", What: "Account opened", Who: "you"}))
}
```

### KvitNumberField

A number the reader types, right-aligned in tabular numerals. It validates and says why rather than refusing keystrokes — a field that ignores a key gives no reason, and the usual cause is a decimal separator the reader's locale writes differently.

```go
func NewNumberField(ui *UI) *NumberField
```

| Field | Type | |
|---|---|---|
| `Field` | embedded | Everything a Field has. |
| `Minimum` | `float64` | Minimum and Maximum bound the value; no bound unless set. |
| `Maximum` | `float64` | Minimum and Maximum bound the value; no bound unless set. |
| `Decimals` | `int` | Decimals is how many decimal places the value has; 0 for a whole number. |
| `Step` | `float64` | Step is how far Up and Down move the value on the Windows form, 1 unless set; Page Up and Page Down move it ten times as far (CTL-9). |

Methods: `SetText`, `Valid`, `Value`.

*Integer and decimal, valid and out of range*

```go
func numberFieldForms(ui *kvitui.UI) unison.Paneler {
    field := func(label, text string, minimum, maximum float64, decimals int) unison.Paneler {
        f := kvitui.NewNumberField(ui)
        f.Label, f.Minimum, f.Maximum, f.Decimals = label, minimum, maximum, decimals
        f.SetText(text)
        return kvitui.Left(f)
    }
    unbounded := math.Inf(1)
    return kvitui.Column(ui, kvitui.SizeSpaceLoose,
        field("Days", "14", 1, 365, 0),
        field("Rate", "4.25", -unbounded, unbounded, 2),
        field("Days", "999", 1, 365, 0))
}
```

### KvitMoneyField

An amount of money, in minor units. The reader types 12.34 and the field reports 1234, an integer — money in floating point drifts by a penny somewhere nobody can find. The caller gives the number of decimal places with the currency (`minorDigits`): 2 for most, 0 for the yen, 3 for the dinar. `Currency` is only the code shown in the field.

```go
func NewMoneyField(ui *UI, currency string, minorDigits int) *MoneyField
```

| Field | Type | |
|---|---|---|
| `NumberField` | embedded | Everything a NumberField has. |
| `Currency` | `string` | Currency is the ISO 4217 code shown in the field; "" shows none, for a field where the currency is already clear. |

Methods: `MinorUnits`.

*Sterling, yen and dinar*

```go
func moneyFieldCurrencies(ui *kvitui.UI) unison.Paneler {
    amount := func(text, currency string, minorDigits int) unison.Paneler {
        f := kvitui.NewMoneyField(ui, currency, minorDigits)
        f.Label = "Amount"
        f.SetText(text)
        return kvitui.Left(f)
    }
    return kvitui.Column(ui, kvitui.SizeSpaceLoose,
        amount("1284.50", "GBP", 2), amount("4200", "JPY", 0), amount("18.750", "BHD", 3))
}
```

### KvitDualList

Two lists with items moving between them: what is available, and what is chosen and in what order. Everything works from the keyboard, which most implementations of this shape do not, and an item can also be dragged to its place, from either list.

```go
func NewDualList(ui *UI, available, chosen []Option) *DualList
```

| Field | Type | |
|---|---|---|
| `Available` | `[]Option` | Available and Chosen are the two lists; Chosen is in order. |
| `Chosen` | `[]Option` | Available and Chosen are the two lists; Chosen is in order. |
| `AvailableLabel` | `string` | AvailableLabel and ChosenLabel head the two lists. |
| `ChosenLabel` | `string` | AvailableLabel and ChosenLabel head the two lists. |
| `OnChange` | `func(available, chosen []Option)` | OnChange runs after an item moves, with both lists as they now are. |

*Choosing table columns*

```go
func dualListColumns(ui *kvitui.UI) unison.Paneler {
    columns := func(names ...string) []kvitui.Option {
        var out []kvitui.Option
        for _, n := range names {
            out = append(out, kvitui.Option{Value: n, Label: n})
        }
        return out
    }
    return kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(220), kvitui.NewDualList(ui,
        columns("Payee", "Account", "Tags", "Note"), columns("Date", "Description", "Amount", "Balance"))))
}
```

### KvitSpotlight

Darken everything except one region and say something about it — the primitive under a guided tour, and deliberately only the primitive: what drives the stepping differs between the two applications that want one.

```go
func NewSpotlight(ui *UI, target unison.Paneler, title, detail string) *Spotlight
```

| Field | Type | |
|---|---|---|
| `Target` | `unison.Paneler` | Target is the part left lit; nil darkens everything, the state before the first step. |
| `Title` | `string` | Title and Detail are what is said about it. |
| `Detail` | `string` | Title and Detail are what is said about it. |
| `Padding` | `Measure` | Padding is the room around the target inside the lit hole; a space unless set. |
| `OnDismiss` | `func()` | OnDismiss runs when the reader asks to leave, by Escape or a press. |

Methods: `Close`, `Open`, `Opened`.

*Focusing a button*

```go
func spotlightOnButton(ui *kvitui.UI) unison.Paneler {
    target := kvitui.NewButton(ui, "Import statement")
    target.Form = kvitui.ButtonPrimary
    stage := kvitui.FullWidth(kvitui.At(ui, kvitui.Px(40), kvitui.Px(20), kvitui.Px(160), target))
    spot := kvitui.NewSpotlight(ui, target, "Start here", "Import a statement and the dashboard fills itself in.")
    spot.OnDismiss = spot.Close
    whenShown(stage, func() { spot.Open(stage) })
    return stage
}
```
