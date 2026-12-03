# System looks: the plan and the trial

kvit-ui draws every Kvit desktop app. Until now it has drawn them in one look of its own on every system. The next milestone lets an app choose between that look and the look of the system it runs on: on Windows, the controls drawn as Microsoft's current guidance and its WinUI 3 toolkit draw them; on a Mac, as Apple's guidance and AppKit draw them.

This replaces one of the owner's decisions of 2026-10-23, recorded in `docs/ui-guidelines/README.md`: "visual appearance is not [taken] (Kvit has its own look)". That decision left 334 extracted guideline records out with the reason `visual` in `docs/ui-guidelines/extracted.jsonl`. This document sorts all 334 into groups and says which become rules of the system looks.

A small trial is built: the choice of look, and three components (the button, the text field and the switch) drawn in the Windows look and the Mac look. An app that does not choose draws exactly as before: the 1,235 screenshots of the gallery's screenshot set are byte-for-byte the same as before the trial.

The document covers, in order: how an app chooses a look; what a look changes and what stays the theme's; how the four themes and the interface size apply; what the trial built and where it stops; which of the 334 visual rules become rules; the order to bring the other components into the looks; how the gallery and the screenshot set show the looks; and the decisions the owner has to make.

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

`SystemLook()` returns `LookWindows` on Windows and `LookMac` on macOS. On Linux it returns `LookKvit` until the owner decides which look Linux draws in (question L-1 below). `ui.Look()` is read by components at layout and draw time, as colours, sizes and the form are, and `SetLook` lays out and redraws every window. A headless test opens a window in a look with `uitest.Options{Look: kvitui.LookMac}` or switches with `Session.SetLook`.

The look is not stored in the settings file (`ui.json`) yet. Whether a reader can choose it in an app's settings, or the app decides, is question L-7.

## What a look changes and what stays the theme's

A look changes how the controls that have a system look are drawn, and the focus ring of every control. The theme keeps the window's surfaces and all text colours.

| The look changes | The theme keeps |
|---|---|
| A control's ground and outline in each state (rest, pointer over, pressed, disabled), including Windows' darker bottom edge and the Mac's shadow under a button | The window's surfaces: window, panel, list and popup grounds |
| The accent on controls (the system's blue) and the colour of words and knobs on it | Every text colour, including a placeholder's and a disabled control's words |
| Corner radius: 4 px on Windows, 5 on the Mac | The meaning colours of Kvit's own components: danger, success, warning |
| Control heights and padding: a 32 px button and text box on Windows, 22 px on the Mac | Selection and hover tints of components still in Kvit's look |
| The switch's track and knob, and the space between it and its words | Chart and data colours |
| The focus ring, for every control: two strokes 3 px outside the control on Windows, one 3 px accent halo on the Mac; a Windows text box has none, and marks the caret's field with a 2 px accent line along its bottom | The theme chosen, following the desktop's dark mode and high contrast, and reduced motion |
| The font family and size of the words on its controls: Segoe UI Variable at 14 px on Windows, SF Pro at 13 on the Mac | |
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

So at the default size the Windows look draws Windows' own sizes (a 32 px button with 14 px words) and the Mac look the Mac's (22 px, 13 px), and at 24 everything is twice that (`TestEachLookDrawsItsOwnSizes`). The consequence is that in a system look the interface size no longer equals the size of body text: at "12 px" the Windows look's words are 14 px. Question L-6 asks how the settings should show it.

When all text follows the look (step 1 of the order), Kvit's seven type roles map onto each system's text styles. The Windows sizes are Microsoft's type ramp; the Mac sizes are Apple's macOS text styles as a summary of Apple's typography page gave them, not yet read in Apple's own text.

| Kvit role (px at 12) | Windows look | Mac look |
|---|---|---|
| Caption (10) | Caption, 12 | Caption 1, 10 |
| Small (11) | Caption, 12 | Subheadline, 11 |
| Body (12) | Body, 14 | Body, 13 |
| Strong (13) | Body Strong, 14 semibold | Headline, 13 bold |
| Title (15) | Body Large, 18 | Title 3, 15 |
| Headline (17) | Subtitle, 20 semibold | Title 2, 17 |
| Display (20) | Title, 28 semibold | Title 1, 22 |

## The trial

**Built.**

| File | What it holds |
|---|---|
| `look.go` | `Look`, `SystemLook`, `UI.Look`, `UI.SetLook`; the look's values in the current theme; drawing a control's face (ground, outline, edge line, shadow) and the look's focus ring |
| `tokens/look.go` | The look values, edited by hand: `LookMetrics` (sizes, font) and `LookColors` (colours, most as a colour and the share of it drawn over what is below, `Tint`) for Windows' light and dark and the Mac's light and dark, and the high-contrast colours derived from the theme |
| `button.go`, `field.go`, `switch.go` | Each draws in the system looks when one is chosen; the code for Kvit's own look is unchanged |
| `control.go` | The window draws the look's focus ring |
| `text/fonts.go` | A font family may be a list separated by commas, tried in order, so the Windows look asks for Segoe UI Variable and falls back to Segoe UI |
| `uitest/uitest.go` | `Options.Look` and `Session.SetLook` |
| `cmd/kvit-ui-gallery` | The look switch in the View menu, `--look`, the look shots and the comparison pictures (see "The gallery and the screenshot set") |

**Values.** The Windows values are WinUI 3's own, read from Microsoft's theme files in the `microsoft/microsoft-ui-xaml` repository (`controls/dev/CommonStyles/`: `Common_themeresources_any.xaml`, `Button_themeresources.xaml`, `TextBox_themeresources.xaml`, `ToggleSwitch_themeresources.xaml`), and `tokens/look.go` names the WinUI resource beside each. Four values were not read in those files: Windows 11's default accent shades (`#005FB8` on light, `#60CDFF` on dark), the toggle switch's 40 × 20 track, its 12-pixel gap to the words, and the focus ring's stroke widths of 2 and 1 pixels. They are the values WinUI is known to use, and what the files do give fits them: the knob's sizes (12, 14, and 17 × 14 with a 3-pixel margin) fit a 20-pixel track.

The Mac values are not from a published source. Apple's guidelines give no control sizes, corner radii or control colours; they say to read the system's colours at run time and that the documented values "may fluctuate from release to release". The trial uses macOS 15's regular-size controls as AppKit draws them: a white push button with a faint outline and a one-pixel shadow, Apple's blue `#007AFF` (dark `#0A84FF`) for the default button, a bezelled text field with 5 px corners, a 38 × 22 switch with a white knob, and a one-stroke focus ring of the accent at half strength. They have to be checked against screenshots taken on a Mac before the Mac look is used (question L-2).

**Checks.** `./build.sh --test` passes. The tests added:

- `TestAnAppThatDoesNotChooseDrawsInKvitsOwnLook` and `TestChoosingALookTellsWhatFollowsTheDesignValues` (`look_test.go`).
- `TestEachLookDrawsItsOwnSizes`: the button, the text field and the switch are 28, 32 and 22 px tall in Kvit's, Windows' and the Mac's look at 12 px, twice that at 24, and every control still has a screen-reader name.
- `TestAFieldHoldingTheCaretIsMarkedAsTheLookMarksIt`: a ring beside the field in Kvit's look and the Mac's, none in Windows', where the field's bottom row is the accent instead.
- `tokens/look_test.go`: words on Windows' accent reach 4.5:1 in every theme; a Windows text box's bottom line, a switch's outline and its knob reach 3:1 against the window; the high-contrast theme keeps its own colours in a look.
- `TestAListOfFamiliesIsTriedInOrder` (`text`).
- In the gallery: the look pages follow the interface size and name every control in each look, the screenshot count includes the look shots, and the comparison pictures are drawn.

The 1,235 screenshots of the existing set were written before and after the trial and compared byte for byte: none differ.

**Where the trial stops.**

1. Only the words on the three controls use the look's font and size. Every other text (labels, captions, headings) stays in Kvit's type roles and the chrome's family until step 1. On a machine without Segoe UI Variable or SF Pro the next family in the list, then the desktop's own face, is used, so the Mac look is drawn in SF Pro only on a Mac.
2. The text field draws no state for the pointer over it. A text area keeps Kvit's look. The search, number, money and type-ahead fields take the field's ground, outline, height and font but keep Kvit's placement of their symbols and buttons, and the clear button is Kvit's icon button.
3. A switch the Mac form draws as a checkbox keeps Kvit's checkbox.
4. Every other component draws in Kvit's look, with the look's focus ring.
5. The accent is each system's default blue, not the accent colour the desktop is set to (question L-4).
6. Neither system has a red push button in its guidance. The trial fills a primary danger button with the system's red and writes an ordinary danger button's words in it; this is a Kvit addition. A checked (toggle) button is filled with the accent, as Windows draws a toggle button that is on; the Mac look does the same, unchecked against a Mac.
7. The words on the Mac's blue are white, 4.0:1 on light and 3.7:1 on dark, below the 4.5:1 Kvit holds its own words to (question L-3).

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

**LOOK-5 The focus ring.** The system's own focus indicator: on Windows two strokes outside the control (2 px in the text colour, 1 px in the window colour, 3 px out), none on a text box, which shows the caret's field by its accent bottom line; on the Mac one halo of the accent. Built in the trial for every control.

**LOOK-6 Fonts and the type ramp.** Segoe UI Variable on Windows, with the Windows font for each script for other scripts, Segoe UI for right-to-left text; SF Pro on the Mac with its tracking per size. The type ramp of the table above; regular weight for most text and semibold for titles; nothing under 12 px regular or 14 px semibold on Windows, nothing under 10 pt on the Mac. A conflict to note: Kvit's interface size reaches down to 10, where Windows' smallest text would be 10 px.

**LOOK-7 Particular controls.** Rules that belong to one control each: list and tree selection in the accent with white words when focused and grey when not, alternating row grounds in wide tables and trees on the Mac, hover and selection drawn as a ground behind a list item on Windows, thin scroll indicators that widen under the pointer on Windows and small scroll bars in tight Mac panels, the slider's thumb at its standard size, a progress ring at least 20 px, the search field's symbol at its trailing end on Windows, chevrons for tree nodes and breadcrumbs, toolbars without tinted controls, the Mac's mini switch in a settings row, the info badge inside its control. Each is done when its component is (the order below).

**LOOK-8 Shadows and layers.** Elevation shown by shadow and outline per surface; a control's elevation changing with rest, pointer and press; shadows only for elevation; the window dimmed under a modal dialog. Done with menus, popovers and dialogs (steps 6 and 9).

**LOOK-9 Materials.** Windows' Mica and Acrylic and the Mac's translucent sidebars, Liquid Glass and scroll edge effects show what is behind the window or behind a bar, which unison's opaque window cannot do. The rule taken is the systems' own fallback for when the material is off: the solid colours each system draws instead (Mica's `#F3F3F3` and `#202020`, Acrylic's solid fallback for menus and popups). Done with the surfaces (step 9).

**LOOK-10 Motion.** In a system look, transitions use the system's durations and easing: on Windows 83, 167 and 250 ms, entering objects slowing down and leaving ones speeding up, back navigation quicker than forward. Kvit's reduced-motion setting applies in every look. A small change to the components that animate (the switch, the sidebar, popovers).

**LOOK-11 Icons.** SF Symbols on the Mac, Segoe Fluent Icons on Windows. Apple licenses SF Symbols for use on Apple platforms through the system, so they cannot be drawn off a Mac or embedded in the app; Segoe Fluent Icons is installed only on Windows 11. Kvit's Phosphor icons stay in every look unless the owner decides otherwise (question L-5).

**LOOK-12 Title bars, frames and the tray.** The window frame and title bar are the system's own, drawn by the system for every Kvit window, so most of these hold already. What is left applies whatever the look: no icon in a dialog's or message's title bar, the tray icon at 16, 20 and 24 px on Windows and as a template image the Mac can recolour (`platform/tray.go`).

**Already Kvit's rules (78).** Readable sizes, few typefaces, a fixed set of type roles, colour picked by purpose and paired with its own ground, meanings of red, yellow, green and blue, no bold italic, no logos on tabs, targets of at least 16 × 16 px, the top of a multi-line label aligned with its box, and the rest of Appendix A's list. They hold in Kvit's own look and stay true in every look; nothing new is built for them.

**Windows 7's look, replaced (16).** The Aero icon style, glass, 9 pt Segoe UI and the blue main instruction, italic grey placeholders, the 75 × 23 button and spacing in dialog units. Microsoft's current guidance replaces each; LOOK-4 and LOOK-6 hold the current values.

**Not for a component library (63).** App and document icons, images and their colour profiles, right-to-left variants of pictures, games and media apps, the Mac's HUD panels, command links (kvit-ui has none), notification icons and help pages.

## Components in order

The order puts first what every screen has, and what changes the layout of every screen, and leaves the window's surfaces until the components on them are in the look.

1. **The type ramp and font for all text.** Every label, heading and caption takes the look's font and the role sizes of the table above. It changes the layout of every screen, so it comes before more components are drawn, and the gallery's checks of the smallest window (`TestEveryPageFitsTheSmallestWindow`) and of the interface size are run in each look. With it, the default interface size for a new settings file in a system look (question L-6).
2. **Check box and radio button.** The Mac form draws a switch of small scope as a check box, which today stays in Kvit's look beside a Mac switch. Both are on most settings screens.
3. **The rest of the field family.** The text field's hover state, the search field (its symbol at the trailing end on Windows), number, money and type-ahead fields, the text area, and the clear button as WinUI's.
4. **Select, segmented control and the buttons with a fused part** (choice button, split button, menu button). The fused part already draws in the look; their menus come with step 6.
5. **Slider, stepper and progress.**
6. **Menus, tooltips, popovers and hover cards** on Windows and Linux (the Mac's menus are the system's own), with LOOK-8's shadows and the 8 px overlay corners.
7. **Lists, tables, trees and the sidebar's rows:** selection, hover and alternating rows (LOOK-7).
8. **Tabs, the header and toolbar, the status bar and scroll bars.**
9. **The window's surfaces and dialogs:** the look takes over the surfaces in the light and dark themes (LOOK-9's solid stand-ins), and dialogs take their corners, shadow and the dimmed window behind them.
10. **Kvit's own components** that have no system counterpart (chips, tags, badges, figures and the data marks) keep Kvit's shapes in every look and take the look's font and accent. Whether they should is part of question L-8.

Each step adds the components' pages to the look shots (`looks: true` in `cmd/kvit-ui-gallery/catalog.go`) and their rows to the comparison pictures.

## The gallery and the screenshot set

**Built in the trial.**

- The gallery's View menu has a Look submenu (Kvit's own look, Windows look, macOS look), and `kvit-ui-gallery --look windows` (or `mac`, `kvit`) opens in a look. The status bar adds "Windows look" or "macOS look" while one is chosen. The switch is in the menu rather than in the header because a new control in the header would have changed every existing screenshot.
- The screenshot set (`./build.sh --shots`, `build/shots/`) adds each page whose component has a system look in each system look, in that system's form, in the four themes at the default size: `look-windows-light-KvitButton.png`, `look-mac-dark-KvitSwitch.png` and so on, 24 shots for the three pages. Every other name and picture is unchanged.
- `kvit-ui-gallery --looks DIR` writes one picture per theme (`looks-light.png` and so on) with the components that have a system look in the three looks side by side, each with one control holding the keyboard focus. `./build.sh --shots` writes them to `build/shots/looks/`. Run on Windows, the pictures use Windows' own fonts.

**To come.**

- When the trial is accepted, the look switch moves into the gallery's header beside the form; that changes every screenshot once, in the header only.
- Look shots at the smallest and largest interface size (10 and 24) in the light theme, as Kvit's own look has.
- Reference screenshots of each system's own controls, kept in `docs/system-look/reference/`: WinUI 3's controls from Microsoft's WinUI 3 Gallery app on Windows, and AppKit's from a Mac, beside the comparison pictures at the same size, so a difference can be measured rather than judged by eye.

## Owner decisions

| | Question | Options | Recommendation |
|---|---|---|---|
| L-1 | Which look does Linux draw in? | Kvit's own look; the Windows look, as Linux takes the Windows form; a GNOME look drawn from GNOME's guidelines | Asked now; Kvit's own look until then |
| L-2 | Which macOS does the Mac look follow? | macOS 15, as drawn now; macOS 26, whose controls are taller and rounder. Either way it is checked against a Mac's screenshots | The current macOS at the time the Mac look is first used, checked on a Mac |
| L-3 | Keep Apple's blue with white words (4.0:1 light, 3.7:1 dark)? | Keep it, as the Mac draws it; darken it to reach 4.5:1 | Keep it, as the system's own colour; the reader who needs more contrast uses the high-contrast theme |
| L-4 | Where does the accent come from in a system look? | The desktop's accent colour, read at run time; the system's default blue; Kvit's own accent setting | The desktop's accent, with the default blue when the system does not say |
| L-5 | Which icons in a system look? | Phosphor in every look; Segoe Fluent Icons on Windows, Phosphor elsewhere | Phosphor in every look |
| L-6 | How is the interface size shown in a system look, where 12 draws Windows' 14 px text? | Keep "12 px"; show it as a percentage of the system's size; show the body text's size | A percentage, with 100 % the system's own size |
| L-7 | Can the reader choose the look? | The app decides; a setting in `ui.json` the app may offer | A setting the app may offer, defaulting to what the app chose |
| L-8 | Does a system look take over the window's surfaces and Kvit's own components? | Surfaces and Kvit components stay Kvit's; the look takes the surfaces in light and dark and Kvit's components take its font and accent | The second, at step 9 |

## Sources

- Microsoft's WinUI 3 theme files, `https://github.com/microsoft/microsoft-ui-xaml/tree/main/controls/dev/CommonStyles`, read on 2026-12-03: the colours, corner radii, padding, knob sizes, focus-ring margin and state-by-state resources of the button, text box and toggle switch.
- Apple's Human Interface Guidelines pages Color, Buttons, Toggles, Text fields, Typography, Layout and Focus and selection, read as JSON on 2026-12-03. They give the Mac's default text size (13 pt) and minimum (10 pt), and no control sizes or control colours.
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
