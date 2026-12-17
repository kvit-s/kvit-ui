# System looks: the plan and what is built

kvit-ui draws every Kvit desktop app. Until now it has drawn them in one look of its own on every system. The next milestone lets an app choose between that look and the look of the system it runs on: on Windows, the controls drawn as Microsoft's current guidance and its WinUI 3 toolkit draw them; on a Mac, as Apple's guidance and AppKit draw them.

This replaces one of the owner's decisions of 2026-10-23, recorded in `docs/ui-guidelines/README.md`: "visual appearance is not [taken] (Kvit has its own look)". That decision left 334 extracted guideline records out with the reason `visual` in `docs/ui-guidelines/extracted.jsonl`. This document sorts all 334 into groups and says which become rules of the system looks.

Built so far: the choice of look; all the interface's text in the look's font and type ramp (step 1 of the order below); and these components drawn in the Windows look and the Mac look: the button, the text field and the switch (the first trial), the check box and the radio button (step 2), the fields built on the text field, the search, number and money fields, the type-ahead and the text area (step 3), and the select, the segmented control and the buttons with a joined part, the menu, split and choice buttons (step 4). An app that does not choose draws exactly as before: the 1,235 screenshots of the gallery's screenshot set in Kvit's own look are byte for byte the same as before any system look was built.

The document covers, in order: how an app chooses a look; what a look changes and what stays the theme's; how the four themes and the interface size apply; what is built and where it stops; which of the 334 visual rules become rules; the order to bring the other components into the looks; how the gallery and the screenshot set show the looks; and the decisions the owner has to make. The library's files are named from its folder, `kvitui/`.

## How an app chooses a look

A look is chosen beside the form. The form (`Form` in `form.go`) says whose conventions an app follows: the order of a dialog's buttons, the case of labels, the shortcuts, access keys. The look (`Look` in `look.go`) says how the controls are drawn, and never changes what a control does or says. The two are separate settings so that a test can draw any combination on any machine; an app running on a system normally uses that system's form and look together.

```go
ui, _ := kvitui.New(kvitui.Options{SettingsPath: kvitui.DefaultSettingsPath("kvit-notes")})
ui.SetLook(kvitui.SystemLook()) // the Windows look on Windows, the Mac look on a Mac
```

| Value | What it draws |
|---|---|
| `LookKvit` | Kvit's own look. The default: an app that never calls `SetLook` draws as it always has. |
| `LookWindows` | Windows 11's look, from WinUI 3's own theme values. |
| `LookMac` | The Mac's look, as AppKit draws its regular-size controls. |

`SystemLook()` returns `LookWindows` on Windows and `LookMac` on macOS. On Linux it returns `LookKvit`: Linux draws in Kvit's own look (the owner's decision L-1, 2026-12-04), because Linux desktops have no one system look and have neither Segoe UI nor SF Pro installed. `ui.Look()` is read by components at layout and draw time, as colours, sizes and the form are, and `SetLook` lays out and redraws every window. A headless test opens a window in a look with `uitest.Options{Look: kvitui.LookMac}` or switches with `Session.SetLook`.

The look is not stored in the settings file (`ui.json`) yet. Whether a reader can choose it in an app's settings, or the app decides, is question L-7.

## What a look changes and what stays the theme's

A look changes the font and size of all the interface's text, how the controls that have a system look are drawn, and the focus ring of every control. The theme keeps the window's surfaces and all text colours.

| The look changes | The theme keeps |
|---|---|
| A control's ground and outline in each state (rest, pointer over, pressed, disabled), including Windows' darker bottom edge and the Mac's shadow under a button | The window's surfaces: window, panel, list and popup grounds |
| The accent on controls (the colour the desktop is set to, or the system's blue where it says nothing) and the colour of words and knobs on it | Every text colour, including a placeholder's and a disabled control's words |
| Corner radius: 4 px on Windows, 5 on the Mac | The meaning colours of Kvit's own components: danger, success, warning |
| Control heights and padding: a 32 px button and text box on Windows, 22 px on the Mac | Selection and hover tints of components still in Kvit's look |
| The switch's track and knob, and the space between it and its words | Chart and data colours |
| The text field's family: its ground under the pointer, its clear button, where a search field's magnifier and clear button sit (the end on Windows, the start and a round clear button on the Mac), and a text area's ground, outline and padding | A plain text area, a document filling a pane, which has no ground or outline in any look |
| The select (WinUI's combo box on Windows, the pop-up button with its arrows in an accent box on the Mac), the segmented control's strip and its chosen segment, and the arrows of menu, split and choice buttons | The compact and plain forms of the select, which are Kvit's own |
| The check box's box and the radio button's circle: their size (20 px on Windows, 14 on the Mac), corners, ground and outline in each state, the tick, dash and dot, and the space to the words | Document text (`Typography`), which stays the reader's own family and size |
| The focus ring, for every control: two strokes 3 px outside the control on Windows, one 3 px accent halo on the Mac; a Windows text box has none, and marks the caret's field with a 2 px accent line along its bottom | The theme chosen, following the desktop's dark mode and high contrast, and reduced motion |
| The font and type ramp of all the interface's text, Kvit's own components' included: Segoe UI Variable in Microsoft's type ramp on Windows, SF Pro in Apple's text styles on the Mac (the table under "The four themes and the interface size") | |
| The system's red on its own controls, for an error and a destructive button | |

Keeping the surfaces and text colours the theme's has two effects. Components not yet drawn in the look still sit correctly on the window, and every contrast the theme is held to (`tokens/theme_test.go`) still holds. Windows' translucent control fills (white at 70 %, black at 6 %) take on whatever surface they are drawn over, as they do over Windows' own window material. Once the components that sit directly on the window (rows, cards, the sidebar, the header, the status bar) are in the look, the look should also take over the surfaces in the light and dark themes: Windows' solid stand-in for its Mica material, `#F3F3F3` on light and `#202020` on dark, with cards above it, and the Mac's window background. That is step 9 of the order below, and question L-8.

## The four themes and the interface size

| Theme | Windows look | Mac look |
|---|---|---|
| Light | WinUI's light colours | macOS's light colours |
| Dark | WinUI's dark colours | macOS's dark colours |
| Sepia | WinUI's light colours over the sepia surfaces; the translucent fills take on the sepia ground | macOS's light colours over the sepia surfaces |
| High contrast | The look's shapes and sizes in the theme's own colours, placed as Windows places its contrast-theme colours: the window colour as a button's face, the strong border as its outline, the accent for what is on, the focus ring colour for the ring's outer stroke and the window colour for its inner one | The look's shapes and sizes in the theme's own colours, with dark outlines as the Mac draws them with Increase contrast on |
| System | Follows the desktop's dark mode and high contrast, as it does now | The same |

High contrast takes the theme's own table rather than the system's contrast colours so that the contrasts `tokens/theme_test.go` checks for that theme hold in a system look too (`TestTheHighContrastThemeKeepsItsOwnColoursInALook`).

**Interface size.** A look's sizes are written in the system's own pixels at the default interface size of 12, and `Interface.Px` scales them as it scales every Kvit value:

$$
\text{drawn size} = \operatorname{round}\left(v \times \frac{\text{interface size}}{12}\right)
$$

So at the default size the Windows look draws Windows' own sizes (a 32 px button with 14 px words) and the Mac look the Mac's (22 px, 13 px), and at 24 everything is twice that (`TestEachLookDrawsItsOwnSizes`). The consequence is that in a system look the interface size no longer equals the size of body text: at 12 the Windows look's words are 14 px. So in a system look the interface size is shown as a percentage of the system's own size, 100 % at 12, 83 % at 10 and 200 % at 24, while Kvit's own look keeps showing it in pixels (the owner's decision L-6, 2026-12-04). A new settings file starts at 12 in every look, which in a system look is 100 %, the system's own sizes.

**Type ramp.** In a system look all the interface's text follows the look: Kvit's seven type roles map onto each system's text styles. The Windows sizes are Microsoft's type ramp; the Mac sizes are the "macOS built-in text styles" table of Apple's typography page, read on 2026-12-04.

| Kvit role (px at 12) | Windows look | Mac look |
|---|---|---|
| Caption (10) | Caption, 12 | Caption 1, 10 |
| Small (11) | Caption, 12 | Subheadline, 11 |
| Body (12) | Body, 14 | Body, 13 |
| Strong (13) | Body Strong, 14 semibold | Headline, 13 bold |
| Title (15) | Body Large, 18 | Title 3, 15 |
| Headline (17) | Subtitle, 20 semibold | Title 2, 17 |
| Display (20) | Title, 28 semibold | Title 1, 22 |

A component sets text in a role with `ui.Type(role, weight, ink)`. In Kvit's own look that is the role's size in the chrome's family, as before. In a system look it is the system's size for the role, in the system's font, and the weight is the heavier of the one the component asks for and the style's own, so the strong role, which both systems set at the body's size, is still told from the body by its weight. Microsoft's ramp has no bold, so the Windows look draws bold as semibold. A family the reader chose in the settings stays their choice in every look (`ui.ChromeFamily()`). Kvit's caption and small roles both take Windows' Caption, the smallest text Windows draws, so the Windows look does not tell them apart.

## What is built

Six pieces of work are built: the first trial (the choice of look, the button, the text field and the switch), step 1 (the type ramp and font for all text), step 2 (the check box and the radio button), step 3 (the rest of the field family), the desktop's accent colour (decision L-4), and step 4 (the select, the segmented control and the buttons with a joined part).

| File | What it holds |
|---|---|
| `look.go` | `Look`, `SystemLook`, `UI.Look`, `UI.SetLook`; the look's values in the current theme; `UI.Type`, the style of text in a type role, and `UI.ChromeFamily`; `UI.InterfaceSizeShown`; drawing a control's face (ground, outline, edge line, shadow), the check box's box and the radio button's circle, and the look's focus ring |
| `tokens/look.go` | The look values, edited by hand: `LookMetrics` (sizes, font, type ramp) and `LookColors` (colours, most as a colour and the share of it drawn over what is below, `Tint`) for Windows' light and dark and the Mac's light and dark, and the high-contrast colours derived from the theme |
| `control.go`, `ui.go` | `UI.Size` gives a role's size in the look; `UI.Chrome` sets text in the look's font; the window draws the look's focus ring, round part of a control where the control says so (a Windows check box's box and words) |
| `button.go`, `field.go`, `switch.go`, `check.go`, `radiogroup.go` | Each draws in the system looks when one is chosen; the code for Kvit's own look computes the same values as before. A switch the Mac form draws as a check box draws the look's check box. `field.go` also draws a text area, the field's ground under the pointer and the look's clear button |
| `select.go`, `segmented.go`, `menubutton.go`, `iconbutton.go` | The select drawn as the system's combo box or pop-up button; the segmented strip and its chosen segment; a menu button's arrow and a split button's arrow part at the system's sizes |
| `searchfield.go`, `numberfield.go`, `typeahead.go` | The search field's magnifier and clear button where the look puts them; the money field's currency code and the type-ahead's end with the look's padding |
| `label.go` and every component that sets text | Text in a type role goes through `UI.Type` (62 places), so it takes the look's font and size |
| `stepper.go` | `Stepper.Shown`, and `NewInterfaceSizeStepper`, which shows the interface size in pixels in Kvit's own look and as a percentage in a system look |
| `toolbar.go` | A toolbar is as tall as the look's buttons |
| `platform/accent*.go`, `platform/appearance.go` | The accent colour the desktop is set to, as `Appearance.Accent`: on Windows from the registry's `AccentPalette`, on the Mac from AppKit; `SetAccent` for tests and pictures |
| `text/fonts.go` | A font family may be a list separated by commas, tried in order, so the Windows look asks for Segoe UI Variable and falls back to Segoe UI |
| `uitest/uitest.go` | `Options.Look` and `Session.SetLook` |
| `cmd/kvit-ui-gallery` | The look switch in the View menu, `--look`, the look shots and the comparison pictures (see "The gallery and the screenshot set"); the Foundations page shows the look's type ramp |

**Values.** The Windows values are WinUI 3's own, read from Microsoft's theme files in the `microsoft/microsoft-ui-xaml` repository (`controls/dev/CommonStyles/`: `Common_themeresources_any.xaml`, `Button_themeresources.xaml`, `TextBox_themeresources.xaml`, `ToggleSwitch_themeresources.xaml`, `CheckBox_themeresources.xaml`, `RadioButton_themeresources.xaml`), and `tokens/look.go` names the WinUI resource beside each. The check box is a 20 px square with 4 px corners and a 12 px tick, 8 px from its words, in a 32 px line; the radio button a 20 px circle whose dot is 12 px at rest, 14 under the pointer and 10 while pressed, with a 10 px dot shown in an option not chosen while it is pressed; an option that is off is filled with `ControlAltFillColorSecondary` and outlined with `ControlStrongStrokeColorDefault`, and one that is on is filled with the accent and marked in the colour of words on it. Windows draws the focus ring of both round the box and the words, 7 px out at the sides and 3 px above and below (`CheckBoxFocusVisualMargin`). The text box's ground under the pointer is `ControlFillColorSecondary`, and a text area's padding is `TextControlThemePadding`, 10, 5, 6 and 6 px inside a 1 px border. The text box's clear button is 30 px wide, its ground (`SubtleFillColorSecondary` under the pointer, `SubtleFillColorTertiary` pressed, with 4 px corners) kept 4 px from the field's top, bottom and end, and its symbol 12 px (`TextBoxInnerButtonMargin`, `TextBoxIconFontSize`). The search box (`AutoSuggestBox_themeresources.xaml`) puts a 32 px clear button, 2 px of space and a 32 px part holding the 12 px magnifier at its end, 4 px from the edge. The combo box (`ComboBox_themeresources.xaml`), which the select is drawn as, has a button's grounds and outline, its words 12 px from its start (`ComboBoxPadding`) and a 12 px down-chevron 14 px from its end in `TextFillColorSecondary`. The drop-down and split buttons (`DropDownButton.xaml`, `SplitButton.xaml`) draw an 8 px chevron, 8 px after a drop-down button's words and centred in a split button's 35 px arrow part (`SplitButtonSecondaryButtonSize`), in the same colour. WinUI has no segmented control; the one Microsoft's Windows Community Toolkit draws (`components/Segmented`) is the model: a strip in `ControlAltFillColorSecondary` with a `ControlStrokeColorDefault` outline and 4 px corners, the chosen segment raised in `ControlFillColorDefault` with a button's outline and a 16 × 3 px accent pill under its words, and the others with a `SubtleFillColorSecondary` ground under the pointer. Four values were not read in those files: Windows 11's default accent shades (`#005FB8` on light, `#60CDFF` on dark), the toggle switch's 40 × 20 track, its 12-pixel gap to the words, and the focus ring's stroke widths of 2 and 1 pixels. They are the values WinUI is known to use, and what the files do give fits them: the knob's sizes (12, 14, and 17 × 14 with a 3-pixel margin) fit a 20-pixel track.

The Mac's control values are not from a published source. Apple's guidelines give no control sizes, corner radii or control colours; they say to read the system's colours at run time and that the documented values "may fluctuate from release to release". The looks use macOS 15's regular-size controls as AppKit draws them (the owner's decision L-2, for now): a white push button with a faint outline and a one-pixel shadow, Apple's blue `#007AFF` (dark `#0A84FF`) for the default button, a bezelled text field with 5 px corners, a 38 × 22 switch with a white knob, a 14 px check box with 3 px corners and a 14 px radio button with a 6 px dot, both with the text field's outline and the push button's ground and shadow, a search field with its magnifier in a 20 px part at its start and a round 14 px clear button with an 8 px symbol, a text area with 4 px above and below its text, a pop-up button drawn as the push button with its up-and-down arrows (10 px) in a box of the accent 2 px in from its end, a segmented control whose strip is the switch's grey track and whose chosen segment is the push button's bezel, a 9 px arrow on menu and split buttons, and a one-stroke focus ring of the accent at half strength. They have to be checked against screenshots taken on a Mac before the Mac look is used. The Mac's type ramp is Apple's published table.

**The accent.** A system look fills its controls with the accent colour the desktop is set to (the owner's decision L-4). Windows keeps, in the registry value `HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Accent\AccentPalette`, the colour the reader chose and the three lighter and three darker shades it derives; WinUI fills controls with the first darker shade (`SystemAccentColorDark1`) on light and the second lighter one (`SystemAccentColorLight2`) on dark, and so does the Windows look. The Mac's accent is its control accent colour in each appearance. `LookColors.WithAccent` puts the colour in every fill drawn in the system's default accent, at the same strength (a Windows button under the pointer is the accent at 90 %, pressed at 80 %). The words and the switch's knob on the Windows accent are white or black, whichever contrasts more, which always reaches 4.5:1; the Mac keeps white words (L-3). The sepia theme takes the light shade, and the high-contrast theme keeps its own accent. Where the desktop says nothing (Linux), and in tests and pictures made with `IgnoreDesktop`, the looks keep the system's default blue. The gallery's `--looks DIR --desktop-accent` draws the comparison pictures in the desktop's accent: on a PC whose accent is orange, `#DA3B01`, the Windows look's buttons, boxes and switches are `#C53201` on light and `#FE7E34` on dark.

**Checks.** `./build.sh --test` passes. The tests:

- `TestAnAppThatDoesNotChooseDrawsInKvitsOwnLook` and `TestChoosingALookTellsWhatFollowsTheDesignValues` (`look_test.go`).
- `TestEachLookDrawsItsOwnSizes`: the button, the text field and the switch are 28, 32 and 22 px tall in Kvit's, Windows' and the Mac's look at 12 px, twice that at 24, and every control still has a screen-reader name.
- `TestEachLookSetsTextInItsOwnTypeRamp`: the caption, body and display roles are 10, 12 and 20 px in Kvit's own look, 12, 14 and 28 in Windows' and 10, 13 and 22 in the Mac's, twice that at 24; the strong role is regular, semibold and bold; bold is semibold in the Windows look; text is in the look's font, Segoe UI for the Windows look's heavier text (text at a size of its own included), and in the reader's own family when they chose one.
- `TestTheInterfaceSizeIsShownAsTheLookShowsIt`: "12 px" in Kvit's own look, "100 %" at 12, "83 %" at 10 and "200 %" at 24 in a system look, and a screen reader hears the same.
- `TestACheckBoxAndARadioButtonAreTheLooksOwnSize`: the box and the circle are 16, 20 and 14 px and the check box's line 28, 32 and 22 px in the three looks, twice that at 24.
- `TestTheFocusRingGoesRoundACheckBoxAsTheLookDrawsIt`: the ring is beside the box in Kvit's own look and the Mac's, and six pixels before it, round the words too, in Windows'. `TestASwitchFillingItsRowIsRingedRoundItsWords`: in the Windows look a switch, or one of small scope drawn as a check box, that fills its row is ringed round its mark and words and not across the row.
- `TestACountBadgeFollowsTheLooksCaption`: a count badge is 14 px tall in Kvit's own look and the Mac's and 16 in Windows', as tall as the look's caption digits with a snug space; the symbols beside caption text (a chip's, a tag's remove button, a change's arrow) take the look's caption size too.
- `TestAFieldHoldingTheCaretIsMarkedAsTheLookMarksIt`: a ring beside the field in Kvit's look and the Mac's, none in Windows', where the field's bottom row is the accent instead.
- `TestASystemLookTakesTheDesktopsAccent`: a primary button in the Windows look is drawn in the desktop's accent, on light and on dark, while Kvit's own look and the high-contrast theme keep their own; `TestALookTakesTheDesktopsAccent` and `TestWordsOnAnyWindowsAccentCanBeRead` (`tokens`): the fills keep their strengths, white words on orange and black on light yellow, 4.5:1 or more on 120 accents round the colour wheel; `TestWindowsAccentPaletteIsReadAsWinUIsShades` (`platform`), with the registry bytes of a PC set to orange.
- `TestASelectAndASegmentedControlAreDrawnAsTheLookDrawsThem`: a select is 28, 32 and 22 px tall and a segmented strip 30, 32 and 22 in Kvit's, Windows' and the Mac's look; the Mac's select has its accent box at its end, and Windows marks the chosen segment with the accent pill. `TestASplitButtonsArrowPartIsTheLooksWidth`: 35 px in the Windows look.
- `TestAFieldUnderThePointerIsDrawnAsTheLookDrawsIt`: the Windows look changes a field's ground under the pointer, and Kvit's own look and the Mac's do not.
- `TestASearchFieldsMagnifierIsWhereTheLookPutsIt`: the magnifier is at the start in Kvit's own look and the Mac's, and at the end in Windows'.
- `tokens/look_test.go`: words on Windows' accent reach 4.5:1 in every theme; a Windows text box's bottom line, a switch's outline and its knob, and a check box's outline reach 3:1 against the window; the high-contrast theme keeps its own colours in a look.
- `TestAListOfFamiliesIsTriedInOrder` (`text`).
- In the gallery: every page fits the smallest window (`TestEveryPageFitsTheSmallestWindow`) and follows the interface size (`TestPagesFollowTheInterfaceSize`) in each of the three looks, a system look in its own system's form; the look pages name every control in each look; the screenshot count includes the look shots; and the comparison pictures are drawn.

The 1,235 screenshots of the set in Kvit's own look were written before steps 1 to 3 and after them, and compared byte for byte: none differ. The 24 look shots the trial wrote did change, as they should: their text is now in the look's type ramp.

**Where it stops.**

1. On a machine without Segoe UI Variable or SF Pro the next family in the list, then the desktop's own face, is used, so the Mac look is drawn in SF Pro only where a font of that name is installed. Whether a Mac finds its system font under that name is unchecked.
2. Segoe UI Variable is one variable font (a single file holding every weight), and unison's canvas draws a variable font only at its default instance, regular and upright. So the Windows look sets text in any other weight, and italic text, in Segoe UI, whose semibold, bold and italic are files of their own (`StaticFamily` in `tokens/look.go`); its shapes are close to Segoe UI Variable's but not the same. SF Pro's tracking per size is not applied. Drawing a variable font at any weight needs the canvas library to set a font's variation axes, which it cannot yet.
3. Below the default interface size, the Windows look's smallest text is under Microsoft's 12 px minimum (10 px at 10), since the reader chose the smaller size.
4. The check box's tick and dash are Phosphor's `check` and `minus`, not Segoe Fluent Icons' animated tick, since a system look uses Phosphor's icons (L-5). WinUI's 120 px least width of a check box and a radio button is not applied, so the ring hugs the words. WinUI's dot in a disabled chosen radio button is `TextOnAccentFillColorPrimary`, black on dark; here it is the disabled colour the check box's tick takes, which stays visible in the high-contrast theme. The radio dot's thin elevation border is not drawn. The space between the options of a Windows radio group was not read; each option's line is 32 px, and Kvit's 6 px gap between options is kept.
5. A check box in a table cell is the look's check box at the look's size, while the row keeps Kvit's height until step 7.
6. In the field family: the number and money fields keep Kvit's right alignment, so a column of amounts compares down the units digit, where WinUI's number box is left-aligned; the money field's currency code inside its end is a Kvit addition, placed with the look's padding; the type-ahead's list of suggestions is Kvit's until step 6. A search field's magnifier is a symbol, not a button as WinUI's search box has, since a Kvit filter applies as it is typed. The clear button's symbol is in the theme's secondary text colour, and muted while pressed, where WinUI uses its own text colours; the Mac's round clear button is a circle in the theme's faint text colour. The Mac search field's shape is the text field's, unchecked against a Mac.
7. Every other component keeps Kvit's shapes and colours, with the look's font and focus ring. In step 4: the select's compact and plain forms are Kvit's own and keep Kvit's shapes; the menus that the select and the menu, split and choice buttons open are Kvit's until step 6; a choice button's joined value keeps Kvit's padding around its words, with the look's arrow; the Mac's segmented control draws no lines between the segments that are not chosen, and its values, like the pop-up button's, are unchecked against a Mac.
8. The Mac's accent is read through AppKit (`NSColor.controlAccentColor` in the light and the dark appearance), compiled but not yet run on a Mac. On Windows the desktop's accent applies to the Mac look as well, since a look and a system can be combined in any way. The pressed shade of the Mac's accent is derived, keeping the lightness step Apple's pressed blue has from its blue, and is unchecked against a Mac.
9. Neither system has a red push button in its guidance. A primary danger button is filled with the system's red and an ordinary danger button's words written in it; this is a Kvit addition. A checked (toggle) button is filled with the accent, as Windows draws a toggle button that is on; the Mac look does the same, unchecked against a Mac.
10. The words on the Mac's blue are white, 4.0:1 on light and 3.7:1 on dark, below the 4.5:1 Kvit holds its own words to. They stay so by the owner's decision L-3: it is the blue every Mac button uses, and a reader who needs more contrast uses the high-contrast theme, which keeps Kvit's own colours.

## Visual rules from the guidelines

Each of the 334 records is in exactly one group; Appendix A lists the record ids of each. Twelve groups (177 records) become rules of the system looks, LOOK-1 to LOOK-12. The other 157 do not: 78 already hold in Kvit's own look and so in every look, 16 are Windows 7's look, which Microsoft's current guidance replaces, and 63 concern things a component library does not draw.

| Group | Records | Apple | Windows 7 | Fluent and WinUI |
|---|---|---|---|---|
| LOOK-1 The system's look as a whole | 3 | 0 | 2 | 1 |
| LOOK-2 System colours | 14 | 9 | 2 | 3 |
| LOOK-3 The accent | 9 | 6 | 0 | 3 |
| LOOK-4 Sizes, corners and spacing | 23 | 6 | 3 | 14 |
| LOOK-5 The focus ring | 1 | 1 | 0 | 0 |
| LOOK-6 Fonts and the type ramp | 28 | 8 | 2 | 18 |
| LOOK-7 Particular controls | 27 | 10 | 2 | 15 |
| LOOK-8 Shadows and layers | 4 | 0 | 0 | 4 |
| LOOK-9 Materials | 24 | 9 | 0 | 15 |
| LOOK-10 Motion | 14 | 1 | 0 | 13 |
| LOOK-11 Icons | 15 | 6 | 3 | 6 |
| LOOK-12 Title bars, frames and the tray | 15 | 1 | 8 | 6 |
| Already Kvit's rules | 78 | 23 | 46 | 9 |
| Windows 7's look, replaced | 16 | 0 | 16 | 0 |
| Not for a component library | 63 | 36 | 24 | 3 |
| **All** | **334** | **116** | **108** | **110** |

**LOOK-1 The system's look as a whole.** In a system look, a component draws with the system's colours, fonts, sizes and shapes; a component not yet in the look draws in Kvit's. Enforced by the components; the gallery's look shots and comparison pictures show it.

**LOOK-2 System colours.** A control's colours are the system's: WinUI's named colours on Windows, AppKit's named colours on the Mac, each in light, dark and high contrast. Where the system says a colour at run time (Windows' accent and contrast-theme colours, the Mac's accent and Increase contrast), it is read from the system through `platform`; otherwise the tables in `tokens/look.go` stand in. Links take the system's link colour and a destructive action the system's red. Darker surfaces are the less important ones on Windows. Enforced in `tokens/look.go` with tests of contrast where the system's own colours allow (`tokens/look_test.go`).

**LOOK-3 The accent.** The accent is the system's, or the accent the reader set on the desktop, and is used sparingly: one filled control in a group, the action the screen is for; progress, links and the icons of the selected sidebar item in the accent; controls over colourful content without it. Kvit's rule of one primary button per region already says the first part.

**LOOK-4 Sizes, corners and spacing.** Windows: 4 px corners on controls and 8 on windows, dialogs and popups, square where two edges meet or a window is maximised, the side of a flyout joined to what opened it left square, sizes and gaps on a 4 px grid, 8 px between buttons, 120 px as the least width of a dialog's command buttons, and at most two button widths in one window. Mac: regular-size controls, a 28 × 28 pt target, about 12 pt around a bezelled control and 24 around a borderless one, 10 px inside an image button. Enforced in `tokens/look.go` and by a check like `uitest.CheckLabels` reading the widths of a dialog's buttons.

**LOOK-5 The focus ring.** The system's own focus indicator: on Windows two strokes outside the control (2 px in the text colour, 1 px in the window colour, 3 px out), none on a text box, which shows the caret's field by its accent bottom line; on the Mac one halo of the accent. Built for every control; a Windows check box and radio button are ringed round their words as well.

**LOOK-6 Fonts and the type ramp.** Segoe UI Variable on Windows, with the Windows font for each script for other scripts, Segoe UI for right-to-left text; SF Pro on the Mac with its tracking per size. The type ramp of the table above; regular weight for most text and semibold for titles; nothing under 12 px regular or 14 px semibold on Windows, nothing under 10 pt on the Mac. A conflict to note: Kvit's interface size reaches down to 10, where Windows' smallest text would be 10 px. Built in step 1, without SF Pro's tracking and with Segoe UI standing in for Segoe UI Variable's heavier weights ("Where it stops", items 1 to 3).

**LOOK-7 Particular controls.** Rules that belong to one control each: list and tree selection in the accent with white words when focused and grey when not, alternating row grounds in wide tables and trees on the Mac, hover and selection drawn as a ground behind a list item on Windows, thin scroll indicators that widen under the pointer on Windows and small scroll bars in tight Mac panels, the slider's thumb at its standard size, a progress ring at least 20 px, the search field's symbol at its trailing end on Windows, chevrons for tree nodes and breadcrumbs, toolbars without tinted controls, the Mac's mini switch in a settings row, the info badge inside its control. Each is done when its component is (the order below).

**LOOK-8 Shadows and layers.** Elevation shown by shadow and outline per surface; a control's elevation changing with rest, pointer and press; shadows only for elevation; the window dimmed under a modal dialog. Done with menus, popovers and dialogs (steps 6 and 9).

**LOOK-9 Materials.** Windows' Mica and Acrylic and the Mac's translucent sidebars, Liquid Glass and scroll edge effects show what is behind the window or behind a bar, which unison's opaque window cannot do. The rule taken is the systems' own fallback for when the material is off: the solid colours each system draws instead (Mica's `#F3F3F3` and `#202020`, Acrylic's solid fallback for menus and popups). Done with the surfaces (step 9).

**LOOK-10 Motion.** In a system look, transitions use the system's durations and easing: on Windows 83, 167 and 250 ms, entering objects slowing down and leaving ones speeding up, back navigation quicker than forward. Kvit's reduced-motion setting applies in every look. A small change to the components that animate (the switch, the sidebar, popovers).

**LOOK-11 Icons.** SF Symbols on the Mac, Segoe Fluent Icons on Windows. Apple licenses SF Symbols for use on Apple platforms through the system, so they cannot be drawn off a Mac or embedded in the app; Segoe Fluent Icons is installed only on Windows 11. Kvit's Phosphor icons stay in every look, the marks inside controls included, by the owner's decision L-5.

**LOOK-12 Title bars, frames and the tray.** The window frame and title bar are the system's own, drawn by the system for every Kvit window, so most of these hold already. What is left applies whatever the look: no icon in a dialog's or message's title bar, the tray icon at 16, 20 and 24 px on Windows and as a template image the Mac can recolour (`platform/tray.go`).

**Already Kvit's rules (78).** Readable sizes, few typefaces, a fixed set of type roles, colour picked by purpose and paired with its own ground, meanings of red, yellow, green and blue, no bold italic, no logos on tabs, targets of at least 16 × 16 px, the top of a multi-line label aligned with its box, and the rest of Appendix A's list. They hold in Kvit's own look and stay true in every look; nothing new is built for them.

**Windows 7's look, replaced (16).** The Aero icon style, glass, 9 pt Segoe UI and the blue main instruction, italic grey placeholders, the 75 × 23 button and spacing in dialog units. Microsoft's current guidance replaces each; LOOK-4 and LOOK-6 hold the current values.

**Not for a component library (63).** App and document icons, images and their colour profiles, right-to-left variants of pictures, games and media apps, the Mac's HUD panels, command links (kvit-ui has none), notification icons and help pages.

## Components in order

The order puts first what every screen has, and what changes the layout of every screen, and leaves the window's surfaces until the components on them are in the look.

1. **The type ramp and font for all text.** Built. Every label, heading and caption takes the look's font and the role sizes of the table above. It changes the layout of every screen, so it comes before more components are drawn, and the gallery's checks of the smallest window (`TestEveryPageFitsTheSmallestWindow`) and of the interface size are run in each look. A new settings file starts at 12, which a system look shows as 100 % (L-6).
2. **Check box and radio button.** Built. The Mac form draws a switch of small scope as a check box, which is the look's check box too. Both are on most settings screens.
3. **The rest of the field family.** Built. The text field's hover state, the search field (its symbol at the trailing end on Windows), number, money and type-ahead fields, the text area, and the clear button as WinUI's.
4. **Select, segmented control and the buttons with a fused part** (choice button, split button, menu button). Built. The menus they open come with step 6.
5. **Slider, stepper and progress.**
6. **Menus, tooltips, popovers and hover cards** on Windows and Linux (the Mac's menus are the system's own), with LOOK-8's shadows and the 8 px overlay corners.
7. **Lists, tables, trees and the sidebar's rows:** selection, hover and alternating rows (LOOK-7).
8. **Tabs, the header and toolbar, the status bar and scroll bars.**
9. **The window's surfaces and dialogs:** the look takes over the surfaces in the light and dark themes (LOOK-9's solid stand-ins), and dialogs take their corners, shadow and the dimmed window behind them.
10. **Kvit's own components** that have no system counterpart (chips, tags, badges, figures and the data marks) keep Kvit's shapes in every look and take the look's font and accent. Whether they should is part of question L-8.

Each step adds the components' pages to the look shots (`looks: true` in `cmd/kvit-ui-gallery/catalog.go`) and their rows to the comparison pictures.

## The gallery and the screenshot set

**Built.**

- The gallery's View menu has a Look submenu (Kvit's own look, Windows look, macOS look), and `kvit-ui-gallery --look windows` (or `mac`, `kvit`) opens in a look. The status bar adds "Windows look" or "macOS look" while one is chosen. The switch is in the menu rather than in the header because a new control in the header would have changed every existing screenshot.
- The header's interface size is `NewInterfaceSizeStepper`: "12 px" in Kvit's own look and "100 %" in a system look. The stepper page's own sample still builds the stepper by hand, so that page's pictures stay as they were.
- The Foundations page lists the look's type roles and their sizes in its font.
- The screenshot set (`./build.sh --shots`, `build/shots/`) adds each page whose component has a system look in each system look, in that system's form, in the four themes at the default size: `look-windows-light-KvitButton.png`, `look-mac-dark-KvitCheck.png` and so on, 128 shots for sixteen pages (`KvitLabel`, `KvitButton`, `KvitField`, `KvitTextArea`, `KvitSearchField`, `KvitNumberField`, `KvitMoneyField`, `KvitTypeAhead`, `KvitCheck`, `KvitSelect`, `KvitMenuButton`, `KvitSplitButton`, `KvitChoiceButton`, `KvitSwitch`, `KvitRadioGroup`, `KvitSegmented`), 1,363 in all. Every other name and picture is unchanged.
- `kvit-ui-gallery --looks DIR` (with `--desktop-accent`, in the desktop's accent colour) writes one picture per theme (`looks-light.png` and so on) with eight rows in the three looks side by side: the seven type roles, then the buttons, text fields, the field family (two search fields, one filtering, a number, an amount and a text area), the choices (two selects, one disabled, a segmented control, menu, split and choice buttons), switches (one of small scope, a check box in the Mac form), check boxes and radio buttons, each row with one control holding the keyboard focus. `./build.sh --shots` writes them to `build/shots/looks/`. Run on Windows, the pictures use Windows' own fonts.

**To come.**

- When the trial is accepted, the look switch moves into the gallery's header beside the form; that changes every screenshot once, in the header only.
- Look shots at the smallest and largest interface size (10 and 24) in the light theme, as Kvit's own look has.
- Reference screenshots of each system's own controls, kept in `docs/system-look/reference/`: WinUI 3's controls from Microsoft's WinUI 3 Gallery app on Windows, and AppKit's from a Mac, beside the comparison pictures at the same size, so a difference can be measured rather than judged by eye.

## Owner decisions

Seven of the eight are decided: L-1, L-2 (for now), L-6 and the part of L-8 that step 1 depends on, on 2026-12-04 before steps 1 and 2 were built, and L-3, L-4 and L-5 on 2026-12-09. L-7 and the rest of L-8 are open.

| | Question | Options | Recommendation | Decision |
|---|---|---|---|---|
| L-1 | Which look does Linux draw in? | Kvit's own look; the Windows look, as Linux takes the Windows form; a GNOME look drawn from GNOME's guidelines | Kvit's own look: Linux has no one system look, and neither Segoe UI nor SF Pro is installed there | Kvit's own look. `SystemLook()` returns `LookKvit` on Linux |
| L-2 | Which macOS does the Mac look follow? | macOS 15, as drawn now; macOS 26, whose controls are taller and rounder. Either way it is checked against a Mac's screenshots | macOS 15 for now, so the check box and radio button match the button, field and switch already drawn | macOS 15 for now. Every Mac value is still to be checked against a Mac's screenshots before the Mac look is used |
| L-3 | Keep Apple's blue with white words (4.0:1 light, 3.7:1 dark)? | Keep it, as the Mac draws it; darken it to reach 4.5:1 | Keep it, as the system's own colour; the reader who needs more contrast uses the high-contrast theme | Keep Apple's blue with white words (2026-12-09). Darkening it to reach 4.5:1 would have given `#0072EE` on light and `#0975E2` on dark |
| L-4 | Where does the accent come from in a system look? | The desktop's accent colour, read at run time; the system's default blue; Kvit's own accent setting | The desktop's accent, with the default blue when the system does not say | The desktop's accent, read at run time, with the system's default blue when it cannot be read (2026-12-09). Built: see "The accent" under "What is built" |
| L-5 | Which icons in a system look? | Phosphor in every look; Segoe Fluent Icons on Windows, Phosphor elsewhere | Phosphor in every look | Phosphor in every look (2026-12-09), the marks inside controls included, such as the check box's tick and dash (`check` and `minus`) |
| L-6 | How is the interface size shown in a system look, where 12 draws Windows' 14 px text? | Keep "12 px"; show it as a percentage of the system's size; show the body text's size | A percentage, with 100 % the system's own size | A percentage in a system look, 100 % the system's own size; pixels in Kvit's own look. A new settings file starts at 12, which is 100 % |
| L-7 | Can the reader choose the look? | The app decides; a setting in `ui.json` the app may offer | A setting the app may offer, defaulting to what the app chose | Open |
| L-8 | Does a system look take over the window's surfaces and Kvit's own components? | Surfaces and Kvit components stay Kvit's; the look takes the surfaces in light and dark and Kvit's components take its font and accent | The second, at step 9 | Decided in part: all text, Kvit's own components' included (chips, tags, badges, tables), takes the look's font from step 1, while their shapes and colours stay Kvit's. The surfaces and the accent on Kvit's components are open |

## Sources

- Microsoft's WinUI 3 theme files, `https://github.com/microsoft/microsoft-ui-xaml/tree/main/controls/dev/CommonStyles`, read on 2026-12-03: the colours, corner radii, padding, knob sizes, focus-ring margin and state-by-state resources of the button, text box and toggle switch; and on 2026-12-04 those of the check box and radio button (`CheckBox_themeresources.xaml`, `RadioButton_themeresources.xaml`), the text box's pointer-over ground, padding and clear button (`TextBox_themeresources.xaml`, `Common_themeresources.xaml`), and the search box's buttons (`controls/dev/AutoSuggestBox/AutoSuggestBox_themeresources.xaml`); on 2026-12-10 the combo box, drop-down button and split button (`controls/dev/ComboBox/ComboBox_themeresources.xaml`, `controls/dev/DropDownButton/DropDownButton.xaml`, `controls/dev/SplitButton/SplitButton.xaml` and its theme resources).
- Microsoft's Windows Community Toolkit, `https://github.com/CommunityToolkit/Windows`, `components/Segmented/src/Segmented/Segmented.xaml` and `SegmentedItem/SegmentedItem.xaml`, read on 2026-12-10: the segmented control's strip, chosen segment and accent pill.
- Apple's Human Interface Guidelines pages Color, Buttons, Toggles, Text fields, Typography, Layout and Focus and selection, read as JSON on 2026-12-03. They give the Mac's default text size (13 pt) and minimum (10 pt), and no control sizes or control colours. The Typography page's "macOS built-in text styles" table, read again on 2026-12-04, gives the Mac look's type ramp.
- The 334 records and their sources: `docs/ui-guidelines/README.md` and `extracted.jsonl`.

## Appendix A: records by group

The record ids of `docs/ui-guidelines/extracted.jsonl`, by group. `apple-` records are from Apple's guidelines, `fluent-` from Microsoft's current guidance and `win7-` from the Windows 7 guide.

**LOOK-1 The system's look as a whole** (3): `win7-inter-accessibility-18`, `win7-inter-accessibility-23`, `fluent-design-principles-06`.

**LOOK-2 System colours** (14): `apple-pull-down-buttons-09`, `apple-color-03`, `apple-color-11`, `apple-color-22`, `apple-color-23`, `apple-accessibility-09`, `apple-dark-mode-05`, `apple-dark-mode-11`, `apple-labels-03`, `win7-ctrl-links-04`, `win7-vis-color-05`, `fluent-ui-controls-hyperlinks-08`, `fluent-signature-experiences-color-02`, `fluent-signature-experiences-color-06`.

**LOOK-3 The accent** (9): `apple-toolbars-18`, `apple-color-14`, `apple-color-15`, `apple-color-16`, `apple-sidebars-09`, `apple-buttons-07`, `fluent-ui-controls-hyperlinks-13`, `fluent-signature-experiences-color-03`, `fluent-ui-controls-progress-controls-18`.

**LOOK-4 Sizes, corners and spacing** (23): `apple-toolbars-08`, `apple-accessibility-16`, `apple-accessibility-17`, `apple-buttons-02`, `apple-buttons-17`, `apple-buttons-31`, `win7-ctrl-command-buttons-18`, `win7-ctrl-command-buttons-19`, `win7-ctrl-command-buttons-23`, `fluent-ui-controls-navigationview-09`, `fluent-signature-experiences-geometry-01`, `fluent-signature-experiences-geometry-02`, `fluent-signature-experiences-geometry-03`, `fluent-signature-experiences-geometry-04`, `fluent-signature-experiences-geometry-05`, `fluent-ui-controls-buttons-16`, `fluent-basics-content-basics-01`, `fluent-ui-controls-radio-button-26`, `fluent-ui-controls-forms-14`, `fluent-basics-app-silhouette-02`, `fluent-basics-app-silhouette-05`, `fluent-basics-app-silhouette-07`, `fluent-layout-screen-sizes-and-breakpoints-for-responsive-design-05`.

**LOOK-5 The focus ring** (1): `apple-focus-and-selection-02`.

**LOOK-6 Fonts and the type ramp** (28): `apple-typography-02`, `apple-typography-14`, `apple-typography-24`, `apple-typography-30`, `apple-typography-33`, `apple-typography-38`, `apple-accessibility-04`, `apple-labels-02`, `win7-vis-fonts-04`, `win7-vis-fonts-08`, `fluent-ui-controls-checkbox-09`, `fluent-ui-controls-hyperlinks-05`, `fluent-ui-controls-buttons-15`, `fluent-accessibility-designing-inclusive-software-10`, `fluent-basics-content-basics-02`, `fluent-basics-content-basics-03`, `fluent-basics-content-basics-04`, `fluent-basics-content-basics-05`, `fluent-ui-controls-text-box-18`, `fluent-ui-controls-combo-box-18`, `fluent-ui-controls-radio-button-12`, `fluent-ui-controls-forms-12`, `fluent-signature-experiences-typography-01`, `fluent-signature-experiences-typography-03`, `fluent-signature-experiences-typography-06`, `fluent-signature-experiences-typography-08`, `fluent-signature-experiences-typography-15`, `fluent-globalizing-design-for-bidi-text-08`.

**LOOK-7 Particular controls** (27): `apple-toolbars-06`, `apple-toolbars-07`, `apple-lists-and-tables-08`, `apple-lists-and-tables-14`, `apple-split-views-08`, `apple-focus-and-selection-06`, `apple-toggles-11`, `apple-buttons-32`, `apple-scroll-views-16`, `apple-outline-views-09`, `win7-ctrl-sliders-21`, `win7-ctrl-search-boxes-07`, `fluent-ui-controls-info-badge-12`, `fluent-ui-controls-info-badge-16`, `fluent-ui-controls-info-badge-17`, `fluent-ui-controls-item-containers-templates-03`, `fluent-ui-controls-item-containers-templates-05`, `fluent-ui-controls-item-containers-templates-08`, `fluent-ui-controls-item-containers-templates-09`, `fluent-ui-controls-tree-view-01`, `fluent-ui-controls-auto-suggest-box-05`, `fluent-ui-controls-dialogs-and-flyouts-teaching-tip-12`, `fluent-ui-controls-breadcrumbbar-03`, `fluent-ui-controls-slider-14`, `fluent-ui-controls-progress-controls-17`, `fluent-ui-controls-scroll-controls-02`, `fluent-ui-controls-command-bar-flyout-12`.

**LOOK-8 Shadows and layers** (4): `fluent-signature-experiences-layering-01`, `fluent-signature-experiences-layering-02`, `fluent-signature-experiences-layering-04`, `fluent-signature-experiences-materials-03`.

**LOOK-9 Materials** (24): `apple-color-13`, `apple-sidebars-01`, `apple-scroll-views-12`, `apple-scroll-views-13`, `apple-scroll-views-14`, `apple-layout-07`, `apple-layout-08`, `apple-layout-09`, `apple-dark-mode-14`, `fluent-ui-controls-navigationview-24`, `fluent-style-mica-01`, `fluent-style-mica-03`, `fluent-style-mica-04`, `fluent-style-mica-05`, `fluent-style-mica-06`, `fluent-style-acrylic-01`, `fluent-style-acrylic-02`, `fluent-style-acrylic-03`, `fluent-style-acrylic-04`, `fluent-style-acrylic-07`, `fluent-style-acrylic-08`, `fluent-signature-experiences-layering-03`, `fluent-signature-experiences-materials-01`, `fluent-signature-experiences-materials-02`.

**LOOK-10 Motion** (14): `apple-accessibility-32`, `fluent-signature-experiences-motion-01`, `fluent-signature-experiences-motion-02`, `fluent-signature-experiences-motion-03`, `fluent-signature-experiences-motion-06`, `fluent-signature-experiences-motion-07`, `fluent-signature-experiences-motion-08`, `fluent-motion-timing-and-easing-01`, `fluent-motion-timing-and-easing-02`, `fluent-motion-timing-and-easing-03`, `fluent-motion-directionality-and-gravity-01`, `fluent-motion-directionality-and-gravity-02`, `fluent-motion-directionality-and-gravity-03`, `fluent-motion-directionality-and-gravity-04`.

**LOOK-11 Icons** (15): `apple-motion-08`, `apple-the-menu-bar-04`, `apple-toolbars-17`, `apple-sidebars-04`, `apple-buttons-11`, `apple-dark-mode-08`, `win7-cmd-toolbars-46`, `win7-vis-std-icons-07`, `win7-ctrl-status-bars-15`, `fluent-signature-experiences-motion-09`, `fluent-ui-controls-icons-05`, `fluent-ui-controls-icons-06`, `fluent-iconography-index-02`, `fluent-iconography-index-04`, `fluent-iconography-index-05`.

**LOOK-12 Title bars, frames and the tray** (15): `apple-the-menu-bar-65`, `win7-win-dialog-box-42`, `win7-mess-warn-20`, `win7-mess-error-35`, `win7-mess-confirm-22`, `win7-win-window-mgt-05`, `win7-win-window-frames-03`, `win7-winenv-notification-10`, `win7-winenv-notification-16`, `fluent-basics-titlebar-design-02`, `fluent-basics-titlebar-design-08`, `fluent-basics-titlebar-design-11`, `fluent-basics-titlebar-design-15`, `fluent-basics-titlebar-design-17`, `fluent-ui-controls-title-bar-04`.

**Already Kvit's rules** (78): `apple-typography-01`, `apple-typography-03`, `apple-typography-05`, `apple-typography-06`, `apple-typography-08`, `apple-typography-10`, `apple-typography-11`, `apple-typography-12`, `apple-typography-15`, `apple-text-views-02`, `apple-segmented-controls-07`, `apple-sliders-01`, `apple-color-02`, `apple-color-04`, `apple-color-05`, `apple-accessibility-05`, `apple-icons-01`, `apple-icons-02`, `apple-icons-03`, `apple-icons-04`, `apple-icons-05`, `apple-icons-08`, `apple-menus-10`, `win7-win-dialog-box-85`, `win7-ctrl-tooltips-and-infotips-59`, `win7-ctrl-tooltips-and-infotips-60`, `win7-ctrl-check-boxes-39`, `win7-vis-layout-06`, `win7-vis-layout-14`, `win7-vis-layout-17`, `win7-vis-layout-24`, `win7-vis-layout-26`, `win7-vis-layout-34`, `win7-progress-bars-19`, `win7-progress-bars-39`, `win7-ctrl-list-views-37`, `win7-ctrl-list-views-38`, `win7-ctrl-tabs-18`, `win7-ctrl-text-boxes-28`, `win7-ctrl-text-boxes-44`, `win7-win-property-win-42`, `win7-top-violations-10`, `win7-cmd-toolbars-76`, `win7-ctrl-command-buttons-48`, `win7-ctrl-tree-views-19`, `win7-ctrl-links-13`, `win7-vis-color-06`, `win7-vis-color-07`, `win7-vis-color-08`, `win7-vis-color-09`, `win7-vis-color-12`, `win7-vis-color-13`, `win7-vis-color-15`, `win7-vis-fonts-01`, `win7-vis-fonts-02`, `win7-vis-fonts-09`, `win7-vis-fonts-10`, `win7-vis-fonts-15`, `win7-ctrl-sliders-16`, `win7-ctrl-sliders-17`, `win7-ctrl-sliders-22`, `win7-text-ui-10`, `win7-text-ui-13`, `win7-text-ui-18`, `win7-text-ui-72`, `win7-ctrl-radio-buttons-36`, `win7-ctrl-status-bars-27`, `win7-inter-mouse-15`, `win7-inter-mouse-16`, `fluent-ui-controls-infobar-24`, `fluent-ui-controls-icons-01`, `fluent-ui-controls-icons-04`, `fluent-signature-experiences-color-04`, `fluent-signature-experiences-color-09`, `fluent-iconography-index-03`, `fluent-ui-controls-text-controls-13`, `fluent-design-principles-05`, `fluent-signature-experiences-typography-07`.

**Windows 7's look, replaced** (16): `win7-ctrl-tooltips-and-infotips-61`, `win7-vis-layout-40`, `win7-vis-layout-58`, `win7-vis-layout-59`, `win7-progress-bars-43`, `win7-ctrl-text-boxes-38`, `win7-top-violations-119`, `win7-cmd-toolbars-47`, `win7-win-window-frames-09`, `win7-win-window-frames-10`, `win7-vis-fonts-06`, `win7-vis-fonts-07`, `win7-text-ui-16`, `win7-winenv-notification-17`, `win7-ctrl-drop-29`, `win7-cmd-menus-49`.

**Not for a component library** (63): `apple-offering-help-15`, `apple-offering-help-16`, `apple-gauges-02`, `apple-gauges-04`, `apple-color-06`, `apple-color-17`, `apple-color-18`, `apple-color-19`, `apple-color-20`, `apple-inclusion-23`, `apple-collections-04`, `apple-drag-and-drop-11`, `apple-icons-10`, `apple-icons-20`, `apple-icons-21`, `apple-icons-22`, `apple-icons-23`, `apple-icons-24`, `apple-icons-25`, `apple-icons-26`, `apple-panels-11`, `apple-panels-12`, `apple-panels-13`, `apple-notifications-19`, `apple-layout-14`, `apple-menus-27`, `apple-right-to-left-10`, `apple-right-to-left-14`, `apple-right-to-left-15`, `apple-right-to-left-19`, `apple-right-to-left-20`, `apple-right-to-left-21`, `apple-dark-mode-04`, `apple-dark-mode-07`, `apple-dark-mode-09`, `apple-dark-mode-10`, `win7-win-dialog-box-90`, `win7-win-dialog-box-91`, `win7-win-dialog-box-92`, `win7-win-dialog-box-93`, `win7-win-dialog-box-150`, `win7-mess-warn-22`, `win7-progress-bars-13`, `win7-mess-error-37`, `win7-win-property-win-22`, `win7-cmd-toolbars-12`, `win7-cmd-toolbars-56`, `win7-mess-notif-31`, `win7-mess-notif-32`, `win7-mess-notif-34`, `win7-ctrl-links-11`, `win7-text-ui-11`, `win7-winenv-notification-45`, `win7-winenv-help-27`, `win7-winenv-help-39`, `win7-ctrl-command-links-19`, `win7-ctrl-command-links-20`, `win7-ctrl-command-links-22`, `win7-ctrl-command-links-23`, `win7-ctrl-command-links-24`, `fluent-ui-controls-color-picker-09`, `fluent-iconography-index-01`, `fluent-ui-controls-slider-39`.
