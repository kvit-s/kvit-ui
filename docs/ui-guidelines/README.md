# Desktop interface guidelines

This folder condenses the desktop interface guidelines published by Apple and Microsoft (Apple's Human Interface Guidelines, Microsoft's Windows 7 UX guide, and Microsoft's current Fluent and WinUI guidance) into rules for the Kvit apps. Each rule links to its sources. The rules are implemented in kvit-ui's components, its automated tests (`uitest`), a section of the kvit-ui skill and a reviewer's checklist.

The library follows these conventions.

- The apps behave as close to each platform's defaults as possible. Where Apple and Microsoft differ, a rule has a Windows form and a macOS form, and the app uses the one for the system it runs on.
- The rules cover behaviour, wording, keyboard shortcuts, commands, windows, dialogs, feedback and layout. The guidelines about visual appearance are left out.
- Menus are the system's own on macOS and Kvit-drawn on Windows and Linux.
- Linux takes the Windows form. `rules.md` marks the Windows form of each rule that has one.

## The files

| File | What it holds |
|---|---|
| `rules.md` | The 200 rules, grouped by topic, each with its Windows and macOS forms and its sources. |
| `checklist.md` | 47 judgment items for a reviewer agent looking at a screenshot and the screen reader's list of controls. |

The rules reach code through kvit-ui's components and `uitest`, review through the checklist, and agents through the section "Words, symbols, commands and shortcuts" of `agent/skills/kvit-ui/SKILL.md`.

## Tests

The package `uitest` has the checks that an app's own tests call. They see only the screens a test opens, and what a program can't judge is left to the checklist.

- `Session.CheckLabels` reads one screen in both forms and fails the test for every problem `uitest.Labels` finds.
- `Session.CheckNamed` does the same for what a screen reader is told about the screen.
- `uitest.CheckApp` reads the screens of an app together, each read with `Session.Collect`, and fails the test for every problem `uitest.App` finds.
- `uitest.CheckRules` reads the Go source of a folder.

`uitest.Labels` leaves out some words when it reads commands (WRD-1 to WRD-3, CMD-22, CTL-26):

- A busy button is checked for its busy words alone (WRD-25).
- When a button or menu line is marked `Verbatim`, its words are a name the reader gave, and they are not checked.
- A dialog's buttons are checked for their capitals, for the 26 characters and by CMD-22 and the dialog rules, but not for a verb, for three words or for articles.
- The line that opens a submenu is checked for its capitals and for an ellipsis.
- A standard command, and a button or menu line that turns something on and off, need not start with a verb.

## Sources

### Apple Human Interface Guidelines

75 pages were fetched on 2026-10-23 as JSON from `https://developer.apple.com/tutorials/data/design/human-interface-guidelines/<page>.json` (the website draws its pages with JavaScript). The general rules and the macOS subsection of each page were taken. Rules under other platforms' subsections were left out. The second column shows the latest date in the page's change log; 21 pages have no change log.

| Page | Latest change |
|---|---|
| [Accessibility](https://developer.apple.com/design/human-interface-guidelines/accessibility) | 2025-06-09 |
| [Alerts](https://developer.apple.com/design/human-interface-guidelines/alerts) | 2024-02-02 |
| [Boxes](https://developer.apple.com/design/human-interface-guidelines/boxes) | (no change log) |
| [Buttons](https://developer.apple.com/design/human-interface-guidelines/buttons) | 2025-12-16 |
| [Charting data](https://developer.apple.com/design/human-interface-guidelines/charting-data) | 2022-09-23 |
| [Charts](https://developer.apple.com/design/human-interface-guidelines/charts) | 2022-09-23 |
| [Collections](https://developer.apple.com/design/human-interface-guidelines/collections) | (no change log) |
| [Color](https://developer.apple.com/design/human-interface-guidelines/color) | 2025-12-16 |
| [Color wells](https://developer.apple.com/design/human-interface-guidelines/color-wells) | (no change log) |
| [Column views](https://developer.apple.com/design/human-interface-guidelines/column-views) | (no change log) |
| [Combo boxes](https://developer.apple.com/design/human-interface-guidelines/combo-boxes) | (no change log) |
| [Context menus](https://developer.apple.com/design/human-interface-guidelines/context-menus) | 2023-12-05 |
| [Dark Mode](https://developer.apple.com/design/human-interface-guidelines/dark-mode) | 2024-08-06 |
| [Design principles](https://developer.apple.com/design/human-interface-guidelines/design-principles) | 2026-06-08 |
| [Designing for macOS](https://developer.apple.com/design/human-interface-guidelines/designing-for-macos) | (no change log) |
| [Disclosure controls](https://developer.apple.com/design/human-interface-guidelines/disclosure-controls) | (no change log) |
| [Dock menus](https://developer.apple.com/design/human-interface-guidelines/dock-menus) | (no change log) |
| [Drag and drop](https://developer.apple.com/design/human-interface-guidelines/drag-and-drop) | 2023-10-24 |
| [Edit menus](https://developer.apple.com/design/human-interface-guidelines/edit-menus) | 2023-06-21 |
| [Entering data](https://developer.apple.com/design/human-interface-guidelines/entering-data) | 2023-06-21 |
| [Feedback](https://developer.apple.com/design/human-interface-guidelines/feedback) | (no change log) |
| [File management](https://developer.apple.com/design/human-interface-guidelines/file-management) | 2024-06-10 |
| [Focus and selection](https://developer.apple.com/design/human-interface-guidelines/focus-and-selection) | 2023-10-24 |
| [Gauges](https://developer.apple.com/design/human-interface-guidelines/gauges) | 2022-09-23 |
| [Going full screen](https://developer.apple.com/design/human-interface-guidelines/going-full-screen) | 2025-06-09 |
| [Icons](https://developer.apple.com/design/human-interface-guidelines/icons) | 2025-06-09 |
| [Image wells](https://developer.apple.com/design/human-interface-guidelines/image-wells) | (no change log) |
| [Inclusion](https://developer.apple.com/design/human-interface-guidelines/inclusion) | (no change log) |
| [Keyboards](https://developer.apple.com/design/human-interface-guidelines/keyboards) | 2025-06-09 |
| [Labels](https://developer.apple.com/design/human-interface-guidelines/labels) | 2023-06-05 |
| [Launching](https://developer.apple.com/design/human-interface-guidelines/launching) | 2024-06-10 |
| [Layout](https://developer.apple.com/design/human-interface-guidelines/layout) | 2026-09-09 |
| [Lists and tables](https://developer.apple.com/design/human-interface-guidelines/lists-and-tables) | 2023-06-21 |
| [Loading](https://developer.apple.com/design/human-interface-guidelines/loading) | 2025-06-09 |
| [Managing notifications](https://developer.apple.com/design/human-interface-guidelines/managing-notifications) | (no change log) |
| [Menus](https://developer.apple.com/design/human-interface-guidelines/menus) | 2026-06-08 |
| [Modality](https://developer.apple.com/design/human-interface-guidelines/modality) | 2023-12-05 |
| [Motion](https://developer.apple.com/design/human-interface-guidelines/motion) | 2025-09-09 |
| [Multitasking](https://developer.apple.com/design/human-interface-guidelines/multitasking) | 2025-06-09 |
| [Notifications](https://developer.apple.com/design/human-interface-guidelines/notifications) | 2023-10-24 |
| [Offering help](https://developer.apple.com/design/human-interface-guidelines/offering-help) | 2023-12-05 |
| [Onboarding](https://developer.apple.com/design/human-interface-guidelines/onboarding) | 2024-06-10 |
| [Outline views](https://developer.apple.com/design/human-interface-guidelines/outline-views) | (no change log) |
| [Panels](https://developer.apple.com/design/human-interface-guidelines/panels) | (no change log) |
| [Path controls](https://developer.apple.com/design/human-interface-guidelines/path-controls) | (no change log) |
| [Pickers](https://developer.apple.com/design/human-interface-guidelines/pickers) | 2023-06-05 |
| [Pointing devices](https://developer.apple.com/design/human-interface-guidelines/pointing-devices) | 2023-06-21 |
| [Pop-up buttons](https://developer.apple.com/design/human-interface-guidelines/pop-up-buttons) | 2023-10-24 |
| [Popovers](https://developer.apple.com/design/human-interface-guidelines/popovers) | (no change log) |
| [Printing](https://developer.apple.com/design/human-interface-guidelines/printing) | (no change log) |
| [Progress indicators](https://developer.apple.com/design/human-interface-guidelines/progress-indicators) | 2023-09-12 |
| [Pull-down buttons](https://developer.apple.com/design/human-interface-guidelines/pull-down-buttons) | 2022-09-14 |
| [Rating indicators](https://developer.apple.com/design/human-interface-guidelines/rating-indicators) | 2022-09-23 |
| [Right to left](https://developer.apple.com/design/human-interface-guidelines/right-to-left) | (no change log) |
| [Scroll views](https://developer.apple.com/design/human-interface-guidelines/scroll-views) | 2026-06-08 |
| [Search fields](https://developer.apple.com/design/human-interface-guidelines/search-fields) | 2026-06-08 |
| [Searching](https://developer.apple.com/design/human-interface-guidelines/searching) | 2026-06-08 |
| [Segmented controls](https://developer.apple.com/design/human-interface-guidelines/segmented-controls) | 2023-06-21 |
| [Settings](https://developer.apple.com/design/human-interface-guidelines/settings) | 2024-06-10 |
| [Sheets](https://developer.apple.com/design/human-interface-guidelines/sheets) | 2026-03-24 |
| [Sidebars](https://developer.apple.com/design/human-interface-guidelines/sidebars) | 2026-06-08 |
| [Sliders](https://developer.apple.com/design/human-interface-guidelines/sliders) | 2023-06-21 |
| [Split views](https://developer.apple.com/design/human-interface-guidelines/split-views) | 2025-06-09 |
| [Steppers](https://developer.apple.com/design/human-interface-guidelines/steppers) | (no change log) |
| [Tab views](https://developer.apple.com/design/human-interface-guidelines/tab-views) | 2023-06-05 |
| [Text fields](https://developer.apple.com/design/human-interface-guidelines/text-fields) | 2023-06-05 |
| [Text views](https://developer.apple.com/design/human-interface-guidelines/text-views) | 2023-06-05 |
| [The menu bar](https://developer.apple.com/design/human-interface-guidelines/the-menu-bar) | 2025-06-09 |
| [Toggles](https://developer.apple.com/design/human-interface-guidelines/toggles) | 2024-03-29 |
| [Token fields](https://developer.apple.com/design/human-interface-guidelines/token-fields) | (no change log) |
| [Toolbars](https://developer.apple.com/design/human-interface-guidelines/toolbars) | 2025-12-16 |
| [Typography](https://developer.apple.com/design/human-interface-guidelines/typography) | 2025-12-16 |
| [Undo and redo](https://developer.apple.com/design/human-interface-guidelines/undo-and-redo) | (no change log) |
| [Windows](https://developer.apple.com/design/human-interface-guidelines/windows) | 2025-06-09 |
| [Writing](https://developer.apple.com/design/human-interface-guidelines/writing) | 2025-12-16 |

### Microsoft Windows 7 UX guide

The 46 pages include the UX checklist (top-violations), Microsoft's own selection of its most important rules. The guide says it "was created for Windows 7 and has not been updated"; its behaviour and wording guidance is used, and its look is not.

The review used two EPUB files from the MicrosoftDocs/win32 source (CC BY 4.0) on 2026-10-23. The files have no per-page dates. The page addresses use anchors derived from the headings, which were not checked against the live site.

Pages: how-to-design-desktop-ux, top-violations, ctrl-balloons, ctrl-check-boxes, ctrl-command-buttons, ctrl-command-links, ctrl-drop, ctrl-group-boxes, ctrl-links, ctrl-list-boxes, ctrl-list-views, progress-bars, ctrl-progressive-disclosure-controls, ctrl-radio-buttons, ctrl-search-boxes, ctrl-sliders, ctrl-spin-controls, ctrl-status-bars, ctrl-tabs, ctrl-text-boxes, ctrl-tooltips-and-infotips, ctrl-tree-views, cmd-menus, cmd-toolbars, text-ui, text-style-tone, mess-error, mess-warn, mess-confirm, mess-notif, inter-keyboard, inter-mouse, inter-accessibility, win-window-mgt, win-window-frames, win-dialog-box, win-wizards, win-property-win, vis-layout, vis-fonts, vis-color, vis-std-icons, exper-first-exper, exper-printing, winenv-help, winenv-notification. All under `https://learn.microsoft.com/en-us/windows/win32/uxguide/`.

### Microsoft's current guidance (Fluent and WinUI)

The review used two EPUB files from MicrosoftDocs/windows-dev-docs (CC BY 4.0) on 2026-10-23, “Windows App Design Guidance (Fluent, Windows 11)” and “WinUI Controls and Patterns Library (Fluent, Windows 11)”. They have no per-page dates. The page addresses under `https://learn.microsoft.com/en-us/windows/apps/design/` and their anchors come from the file names and headings. Neither was checked against the live site.

83 pages were read: the 31 design pages that state behaviour or wording (design principles, guidelines overview, commanding, navigation, content and app silhouette, title bar, layout and responsive design, usability, accessibility, app settings, bidirectional text, in-app help, writing style, and the colour, typography, motion, materials and iconography overviews, whose visual rules were left out), and the 52 WinUI control pages for the controls kvit-ui has or the rules name. Left unread: app-icon construction, icon fonts, widgets and downloads (appearance or not applicable), and the control pages for media, images, shapes, date and time pickers, flip view, pips pager, swipe, pull to refresh, inverted lists, semantic zoom, two-pane view, item templates and item repeaters.

The copy omitted six pages on keyboard accessibility, keyboard interactions, access keys, keyboard accelerators, focus navigation, and guidelines for visual feedback. The keyboard rules that depend on them still rest on the Windows 7 guide.

MSG-11 also rests on one page outside those files, [App notification content](https://learn.microsoft.com/en-us/windows/apps/develop/notifications/app-notifications/app-notifications-content), read on the live site on 2027-01-02.

Where the current guidance and the Windows 7 guide disagree on behaviour, the Windows form follows the current guidance.

### Other sources

WRD-28 also cites the Apple Style Guide, Microsoft Writing Style Guide and Google developer documentation style guide on the passive voice. These additional sources appear in `rules.md` under **Other sources**. WRD-30 (as little prose as possible) comes from none of these guidelines: it is the Kvit apps' own rule.

### Licence of Microsoft's text

The sentence quoted above from the Windows 7 guide is from Microsoft's documentation, © Microsoft Corporation and the contributors to its documentation repositories. Microsoft publishes that documentation under the [Creative Commons Attribution 4.0 International licence](https://creativecommons.org/licenses/by/4.0/) (CC BY 4.0), as the LICENSE file of each repository states:

- the Windows 7 UX guide: [MicrosoftDocs/win32](https://github.com/MicrosoftDocs/win32), folder `desktop-src/uxguide`;
- the current design guidance and the WinUI control pages: [MicrosoftDocs/windows-dev-docs](https://github.com/MicrosoftDocs/windows-dev-docs), folders `hub/apps/design` and `hub/apps/develop/ui/controls`.

The rules in this folder are our rewording of the guidance, adapted for the Kvit apps. They are not Microsoft's text, and Microsoft has not reviewed or endorsed them. As section 5 of the licence says, Microsoft provides the material as it is, without warranties.
