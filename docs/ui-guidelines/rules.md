# Interface rules

The rules Kvit apps follow for wording, commands, keyboard, pointer, windows and dialogs, messages, controls, feedback, layout and consistency, merged from Apple's Human Interface Guidelines, Microsoft's Windows 7 UX guide and Microsoft's current Fluent and WinUI guidance. [README.md](README.md) says where they come from.

How to read a rule:

- **Windows** and **macOS** give the two forms where the platforms differ. The app uses the form for the system it runs on, and Linux uses the Windows form. Where no forms are given, the rule is the same everywhere.
- **Sources** links the pages of the three guidelines that the rule comes from. **Other sources** links other style guides.

The number of a rule never changes. WRD-5 and WIN-21 were merged into other rules, and their numbers are not used again. Where the Windows 7 guide and the current guidance disagree on behaviour, the Windows form follows the current guidance.

## Contents

- [Wording](#wording) (WRD, 29)
- [Commands: menus, toolbars, buttons](#commands-menus-toolbars-buttons) (CMD, 25)
- [Keyboard](#keyboard) (KEY, 15)
- [Pointer](#pointer) (PTR, 15)
- [Windows and dialogs](#windows-and-dialogs) (WIN, 24)
- [Messages](#messages) (MSG, 17)
- [Controls](#controls) (CTL, 26)
- [Feedback](#feedback) (FDB, 10)
- [Layout](#layout) (LAY, 10)
- [Accessibility](#accessibility) (A11Y, 8)
- [Consistency](#consistency) (CON, 8)
- [Help](#help) (HLP, 8)
- [Other](#other) (OTH, 5)

## Wording

### WRD-1

A button or menu item is a command: it starts with a specific verb that names what happens (connect, install; not configure, manage or set), named for what the reader wants done, not the technology. Its words tell it apart from its neighbours: paired opposites (Add and Remove, Show and Hide), a modifier for similar commands (Insert row above, Insert row below), the object it acts on (Open Windows Defender), singular or plural by how many things it acts on.

- **Windows:** Standard labels without a verb are accepted: OK, Yes, No, About, Advanced, Back, Details, Forward, Full screen, Less, More, New, Next, Personalize, Previous, Properties, Settings. A noun stands alone where the verb would be Create, Show, View or Manage (Tools, Page, Status bar). A verb that repeats the menu title is dropped (Insert > Table). When every answer in a set starts with the same words, they are dropped from all. Background work is Suspend/Resume, anything else Enable/Disable.
- **macOS:** The verb stays where Windows drops it (Show Toolbar, Enter Full Screen); verbless labels only for the standard noun commands (Settings…, About <App>, Bold).
- **Sources:**
  - Apple: [alerts](https://developer.apple.com/design/human-interface-guidelines/alerts), [writing](https://developer.apple.com/design/human-interface-guidelines/writing), [menus](https://developer.apple.com/design/human-interface-guidelines/menus), [edit-menus](https://developer.apple.com/design/human-interface-guidelines/edit-menus), [buttons](https://developer.apple.com/design/human-interface-guidelines/buttons)
  - Windows 7: [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [win-wizards](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-wizards), [cmd-toolbars](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-toolbars), [ctrl-command-buttons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-command-buttons), [cmd-menus](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-menus), [ctrl-command-links](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-command-links), [win-property-win](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-property-win), [text-ui](https://learn.microsoft.com/en-us/windows/win32/uxguide/text-ui), [winenv-notification](https://learn.microsoft.com/en-us/windows/win32/uxguide/winenv-notification), [ctrl-links](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-links)
  - Fluent: [ui-controls-buttons](https://learn.microsoft.com/en-us/windows/apps/design/controls/buttons), [style-writing-style](https://learn.microsoft.com/en-us/windows/apps/design/style/writing-style)

### WRD-2

Keep a command label to one to three words, using only the words the command needs, and button text within about 26 characters; a word more is better than a separate explanation. When specific answers cannot be that short, offer them as radio buttons, each with one line of explanation, committed by one button with a specific verb (WIN-2), never as command links; Yes and No only where no specific answer is possible (WRD-7).

- **Windows:** A toolbar button's label is preferably one word.
- **Sources:**
  - Apple: [design-principles](https://developer.apple.com/design/human-interface-guidelines/design-principles), [writing](https://developer.apple.com/design/human-interface-guidelines/writing), [alerts](https://developer.apple.com/design/human-interface-guidelines/alerts), [the-menu-bar](https://developer.apple.com/design/human-interface-guidelines/the-menu-bar)
  - Windows 7: [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [cmd-toolbars](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-toolbars), [text-ui](https://learn.microsoft.com/en-us/windows/win32/uxguide/text-ui), [ctrl-command-buttons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-command-buttons)
  - Fluent: [ui-controls-dialogs-and-flyouts-dialogs](https://learn.microsoft.com/en-us/windows/apps/design/controls/dialogs-and-flyouts/dialogs), [ui-controls-command-bar](https://learn.microsoft.com/en-us/windows/apps/design/controls/command-bar), [ui-controls-buttons](https://learn.microsoft.com/en-us/windows/apps/design/controls/buttons), [style-writing-style](https://learn.microsoft.com/en-us/windows/apps/design/style/writing-style)

### WRD-3

Leave articles and possessives off labels, menu items and tooltips.

- **Sources:**
  - Apple: [menus](https://developer.apple.com/design/human-interface-guidelines/menus), [writing](https://developer.apple.com/design/human-interface-guidelines/writing), [offering-help](https://developer.apple.com/design/human-interface-guidelines/offering-help)

### WRD-4

A command that needs more input before it acts (a dialog that asks, a chooser, a confirmation) ends with an ellipsis (…); one that acts at once, or opens a submenu, has none.

- **Windows:** A command whose whole job is to show a window has no ellipsis, even if that window holds settings: About, Advanced, Help, Options, Properties, Settings, Sharing settings. A command followed only by a confirmation has one. An icon-only toolbar button that asks for more has the ellipsis in its tooltip (Print…); toolbar commands should mostly act at once. Help links never end in an ellipsis.
- **macOS:** Ellipsis character U+2026, not three full stops. Settings… and other commands that open a window to collect input take it.
- **Sources:**
  - Apple: [buttons](https://developer.apple.com/design/human-interface-guidelines/buttons), [menus](https://developer.apple.com/design/human-interface-guidelines/menus), [the-menu-bar](https://developer.apple.com/design/human-interface-guidelines/the-menu-bar)
  - Windows 7: [win-property-win](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-property-win), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations), [cmd-toolbars](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-toolbars), [ctrl-command-buttons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-command-buttons), [ctrl-links](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-links), [text-ui](https://learn.microsoft.com/en-us/windows/win32/uxguide/text-ui), [winenv-help](https://learn.microsoft.com/en-us/windows/win32/uxguide/winenv-help), [cmd-menus](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-menus), [ctrl-tooltips-and-infotips](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-tooltips-and-infotips), [ctrl-command-links](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-command-links)

### WRD-6

Capitalise each kind of text in the platform's style, and give every label of one kind the same style across the app. The app writes every label once, in sentence case, and kvit-ui converts it to title case where the macOS form asks for it, with an exception list; labels never contain user data. Capitalise feature names sparingly and consistently; generic words (toolbar, menu, button, icon) stay lower case.

- **Windows:** Sentence case for all text, titles included: window and dialog titles, a guided flow's name, menu titles and items, buttons, tabs, column headings, field, check box, radio, list and slider labels, list options and data, prompts, links, tooltips, toolbar labels, main instructions, supplemental text and progress text. Title case nowhere. Titles have no ending punctuation.
- **macOS:** Title case: menu items, the titles of a menu bar's menus, buttons, tabs, segment labels, column headings, panel titles, notification titles and buttons. Sentence case: tooltips, alert body text, box titles, field and slider labels, notification body. Alert buttons are title case.
- **Sources:**
  - Apple: [menus](https://developer.apple.com/design/human-interface-guidelines/menus), [buttons](https://developer.apple.com/design/human-interface-guidelines/buttons), [tab-views](https://developer.apple.com/design/human-interface-guidelines/tab-views), [the-menu-bar](https://developer.apple.com/design/human-interface-guidelines/the-menu-bar), [segmented-controls](https://developer.apple.com/design/human-interface-guidelines/segmented-controls), [lists-and-tables](https://developer.apple.com/design/human-interface-guidelines/lists-and-tables), [outline-views](https://developer.apple.com/design/human-interface-guidelines/outline-views), [panels](https://developer.apple.com/design/human-interface-guidelines/panels), [notifications](https://developer.apple.com/design/human-interface-guidelines/notifications), [alerts](https://developer.apple.com/design/human-interface-guidelines/alerts), [offering-help](https://developer.apple.com/design/human-interface-guidelines/offering-help), [boxes](https://developer.apple.com/design/human-interface-guidelines/boxes), [sliders](https://developer.apple.com/design/human-interface-guidelines/sliders), [combo-boxes](https://developer.apple.com/design/human-interface-guidelines/combo-boxes), [writing](https://developer.apple.com/design/human-interface-guidelines/writing)
  - Windows 7: [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [mess-warn](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-warn), [ctrl-check-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-check-boxes), [progress-bars](https://learn.microsoft.com/en-us/windows/win32/uxguide/progress-bars), [ctrl-list-views](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-views), [ctrl-tabs](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-tabs), [mess-error](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-error), [mess-confirm](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-confirm), [ctrl-text-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-text-boxes), [win-wizards](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-wizards), [win-property-win](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-property-win), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations), [cmd-toolbars](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-toolbars), [ctrl-command-buttons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-command-buttons), [ctrl-links](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-links), [text-ui](https://learn.microsoft.com/en-us/windows/win32/uxguide/text-ui), [ctrl-drop](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-drop), [ctrl-radio-buttons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-radio-buttons), [cmd-menus](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-menus), [ctrl-command-links](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-command-links), [ctrl-balloons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-balloons), [ctrl-search-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-search-boxes), [ctrl-tooltips-and-infotips](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-tooltips-and-infotips), [ctrl-group-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-group-boxes), [ctrl-list-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-boxes), [ctrl-progressive-disclosure-controls](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-progressive-disclosure-controls), [ctrl-tree-views](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-tree-views), [mess-notif](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-notif), [ctrl-sliders](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-sliders)
  - Fluent: [signature-experiences-typography](https://learn.microsoft.com/en-us/windows/apps/design/signature-experiences/typography), [style-writing-style](https://learn.microsoft.com/en-us/windows/apps/design/style/writing-style)

### WRD-7

A confirming button names the action it confirms (Insert, Import), never a generic word such as Confirm; what people must notice about the action goes on the button itself (Format disk, not OK under a paragraph about formatting). When the dialog gives a reason not to go ahead, the button adds anyway (Install anyway). Now and later appear only to tell doing it at once from doing it later.

- **Windows:** Specific answers are preferred. A message that only needs dismissing has a single Close button, never OK. OK, Cancel and Apply appear only on a properties dialog of one object, spelled OK (never Ok or Okay). Yes and No only where no specific answer is possible, always as a pair, never replaced by OK and Cancel. When an error ends the program the button is Exit program.
- **macOS:** Never OK, Yes or No on a confirming button, so a properties dialog has Save; an informing alert has a single OK.
- **Sources:**
  - Apple: [alerts](https://developer.apple.com/design/human-interface-guidelines/alerts), [file-management](https://developer.apple.com/design/human-interface-guidelines/file-management)
  - Windows 7: [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [mess-warn](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-warn), [mess-error](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-error), [mess-confirm](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-confirm), [win-property-win](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-property-win), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations), [ctrl-command-buttons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-command-buttons), [text-ui](https://learn.microsoft.com/en-us/windows/win32/uxguide/text-ui)
  - Fluent: [ui-controls-dialogs-and-flyouts-dialogs](https://learn.microsoft.com/en-us/windows/apps/design/controls/dialogs-and-flyouts/dialogs), [style-writing-style](https://learn.microsoft.com/en-us/windows/apps/design/style/writing-style), [ui-controls-buttons](https://learn.microsoft.com/en-us/windows/apps/design/controls/buttons)

### WRD-8

The button that abandons the action is Cancel, and Cancel leaves no trace. Once something cannot be undone it becomes Close (the work is done, or the window only shows things) or Stop (work is running and what is done is kept); Escape presses it.

- **Windows:** Cancel turns into Close once a step has run or applied changes that cannot be undone (and back to Cancel after Apply), and into Stop once going back is no longer possible mid-operation. A modeless dialog has Close, never Cancel. A finished flow, sheet or popover ends with Close. Yes never pairs with Cancel alone (Yes/No/Cancel is allowed). When several pending actions make it unclear what Cancel would cancel, or only the dialog itself can be declined, a specific negative answer replaces it (Don't run, Not now).
- **macOS:** Cancel is never renamed; a specific negative answer (Don't Save) sits beside Cancel, not in its place. A finished flow, sheet or popover ends with Done.
- **Sources:**
  - Apple: [alerts](https://developer.apple.com/design/human-interface-guidelines/alerts), [sheets](https://developer.apple.com/design/human-interface-guidelines/sheets)
  - Windows 7: [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [progress-bars](https://learn.microsoft.com/en-us/windows/win32/uxguide/progress-bars), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations), [ctrl-command-buttons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-command-buttons), [win-wizards](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-wizards), [win-property-win](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-property-win), [text-ui](https://learn.microsoft.com/en-us/windows/win32/uxguide/text-ui), [ctrl-command-links](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-command-links)
  - Fluent: [ui-controls-dialogs-and-flyouts-dialogs](https://learn.microsoft.com/en-us/windows/apps/design/controls/dialogs-and-flyouts/dialogs)

### WRD-9

A New command names the kind of thing it makes.

- **Sources:**
  - Apple: [the-menu-bar](https://developer.apple.com/design/human-interface-guidelines/the-menu-bar)

### WRD-10

Delete removes without touching the clipboard and matches the Delete key; Cut copies then removes. Do not call removal Erase or Clear, and do not call a move to the trash Delete without saying so.

- **Windows:** A move to the Recycle Bin (or trash) is Delete…, and its confirmation or undo says where the item went.
- **macOS:** A move to the trash is Move to Trash….
- **Sources:**
  - Apple: [the-menu-bar](https://developer.apple.com/design/human-interface-guidelines/the-menu-bar), [edit-menus](https://developer.apple.com/design/human-interface-guidelines/edit-menus)

### WRD-11

Undo and Redo name the action they reverse.

- **Sources:**
  - Apple: [undo-and-redo](https://developer.apple.com/design/human-interface-guidelines/undo-and-redo), [the-menu-bar](https://developer.apple.com/design/human-interface-guidelines/the-menu-bar)

### WRD-12

A command that switches a state says unmistakably what it does in each state.

- **Windows:** A menu item keeps its name whatever the state and shows the state with a tick (on or off) or a bullet (one of several modes): "Status bar" with a tick, not "Show status bar" turning into "Hide status bar". Items named after objects (recent files, open windows) may change. A tray menu item stays enabled and shows its state with a tick.
- **macOS:** The words change with the state: Show Sidebar / Hide Sidebar; a tick only for attributes (CMD-15).
- **Sources:**
  - Apple: [menus](https://developer.apple.com/design/human-interface-guidelines/menus), [the-menu-bar](https://developer.apple.com/design/human-interface-guidelines/the-menu-bar), [panels](https://developer.apple.com/design/human-interface-guidelines/panels)
  - Windows 7: [winenv-notification](https://learn.microsoft.com/en-us/windows/win32/uxguide/winenv-notification), [cmd-menus](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-menus), [ctrl-progressive-disclosure-controls](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-progressive-disclosure-controls)

### WRD-13

A tooltip is short, concerns only its control, does not repeat a visible label, and never says how to operate the control (right-click to…). Each control has one tooltip string: its verb-led name, plus an optional Explanation line, which is an imperative where it says what the control does (WRD-30).

- **Windows:** A tooltip on an unlabelled control is its label: the command name in sentence case, plus the shortcut and any default in parentheses (Bold (Ctrl+B)), and an ellipsis when the command asks for more. A descriptive tip on an item (infotip) is complete sentences in the present tense, with full stops, in short parts. A notification-area icon's tip gives the program's name and, if useful, a short status, without version numbers. The Start menu description is at most 25 words, starts with a specific verb, lists the main tasks in the words people search for, without catch-alls or marketing, in sentence case.
- **macOS:** A fragment starting with a verb that says what the control does: no articles, no full stop, sentence case, within about 60 characters.
- **Sources:**
  - Apple: [offering-help](https://developer.apple.com/design/human-interface-guidelines/offering-help)
  - Windows 7: [ctrl-tooltips-and-infotips](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-tooltips-and-infotips), [ctrl-list-views](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-views), [cmd-toolbars](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-toolbars), [winenv-notification](https://learn.microsoft.com/en-us/windows/win32/uxguide/winenv-notification), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations), [ctrl-links](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-links)
  - Fluent: [ui-controls-tooltips](https://learn.microsoft.com/en-us/windows/apps/design/controls/tooltips)

### WRD-14

Speak to the reader as you; never call them the user; say you can, not the app lets you. The app never speaks of itself as I, me or we. Write a problem message in a form that suits every system, leaving out the subject where the active voice would blame (Couldn't save the file), and never make the reader the culprit.

- **Windows:** An option the reader picks may speak as the reader in the first person, and is then exempt from WRD-3 (Print the photos on my camera).
- **Sources:**
  - Apple: [inclusion](https://developer.apple.com/design/human-interface-guidelines/inclusion), [writing](https://developer.apple.com/design/human-interface-guidelines/writing)
  - Windows 7: [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [mess-error](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-error), [text-style-tone](https://learn.microsoft.com/en-us/windows/win32/uxguide/text-style-tone), [win-wizards](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-wizards), [text-ui](https://learn.microsoft.com/en-us/windows/win32/uxguide/text-ui)
  - Fluent: [style-writing-style](https://learn.microsoft.com/en-us/windows/apps/design/style/writing-style)

### WRD-15

Use words the reader knows. Describe the task in plain language and define unfamiliar terms when they first appear. Prefer short, distinct names. Avoid idioms, jokes, slang, unnecessary trademarks and exclamations such as “Oops”. Short fragments are fine where they read naturally.

For labels, hints and tooltips, kvit-ui also checks for “X's own”. Name the choice directly. For example, use “Printer default” for a paper size or “The file as plain text” for a tab's description.

- **Sources:**
  - Apple: [inclusion](https://developer.apple.com/design/human-interface-guidelines/inclusion), [writing](https://developer.apple.com/design/human-interface-guidelines/writing)
  - Windows 7: [text-style-tone](https://learn.microsoft.com/en-us/windows/win32/uxguide/text-style-tone), [text-ui](https://learn.microsoft.com/en-us/windows/win32/uxguide/text-ui), [how-to-design-desktop-ux](https://learn.microsoft.com/en-us/windows/win32/uxguide/how-to-design-desktop-ux), [mess-error](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-error), [exper-first-exper](https://learn.microsoft.com/en-us/windows/win32/uxguide/exper-first-exper), [win-property-win](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-property-win), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations), [mess-notif](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-notif), [exper-printing](https://learn.microsoft.com/en-us/windows/win32/uxguide/exper-printing), [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [ctrl-tooltips-and-infotips](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-tooltips-and-infotips)
  - Fluent: [ui-controls-dialogs-and-flyouts-dialogs](https://learn.microsoft.com/en-us/windows/apps/design/controls/dialogs-and-flyouts/dialogs), [style-writing-style](https://learn.microsoft.com/en-us/windows/apps/design/style/writing-style)

### WRD-16

Write without gender where it is irrelevant, never use a disability as a metaphor, and never word text as if every reader can see, hear or use a mouse.

- **Sources:**
  - Apple: [inclusion](https://developer.apple.com/design/human-interface-guidelines/inclusion)
  - Windows 7: [inter-accessibility](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-accessibility)
  - Fluent: [style-writing-style](https://learn.microsoft.com/en-us/windows/apps/design/style/writing-style)

### WRD-17

Name the action in words that fit the input: never tap on the desktop; press a key, type text, hold a key kept down, use the arrow keys; select an item in a list or a check box and clear it to uncheck. Call them keyboard shortcuts, never accelerators, mnemonics or hot keys; tab alone means a tab, otherwise the Tab key or a tab stop.

- **Windows:** Select is the input-neutral verb for buttons and commands as well as list items and check boxes (Select Save); click is allowed but not required; never choose or pick. Enter for a value that can also be chosen from a list.
- **macOS:** Choose for menu items (choose File > Save), click for buttons.
- **Sources:**
  - Apple: [offering-help](https://developer.apple.com/design/human-interface-guidelines/offering-help), [writing](https://developer.apple.com/design/human-interface-guidelines/writing)
  - Windows 7: [ctrl-list-views](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-views), [cmd-toolbars](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-toolbars), [cmd-menus](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-menus), [ctrl-tabs](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-tabs), [inter-keyboard](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-keyboard), [ctrl-tooltips-and-infotips](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-tooltips-and-infotips), [ctrl-progressive-disclosure-controls](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-progressive-disclosure-controls), [ctrl-command-buttons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-command-buttons), [mess-notif](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-notif), [ctrl-links](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-links)
  - Fluent: [style-writing-style](https://learn.microsoft.com/en-us/windows/apps/design/style/writing-style)

### WRD-18

Link text says what is behind it, in words that tell the screen's links apart; never "click here". A help link is the question its topic answers (How do I add exceptions?), the whole sentence is the link. A link that opens the web says so and carries the external-link symbol. A generic More information is acceptable only right after an instruction already on screen. An inline link keeps its sentence's capitalisation, with the full stop outside it. Links only navigate (CTL-26).

- **Sources:**
  - Apple: [writing](https://developer.apple.com/design/human-interface-guidelines/writing)
  - Windows 7: [winenv-help](https://learn.microsoft.com/en-us/windows/win32/uxguide/winenv-help), [ctrl-links](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-links), [text-ui](https://learn.microsoft.com/en-us/windows/win32/uxguide/text-ui), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations)
  - Fluent: [app-settings-guidelines-for-app-settings](https://learn.microsoft.com/en-us/windows/apps/design/app-settings/guidelines-for-app-settings)

### WRD-19

Every field, list, tree, slider and group of controls has a visible label: a noun or short noun phrase naming what it holds, not how to operate it, with no colon or other ending punctuation, saying when several may be chosen or how to separate them; instructions go above the label in full sentences and may be punctuated. A control that completes a check box or radio option uses that option's label. A prompt (placeholder) names the purpose or gives an example of the format; it stays while the field is empty, focused or not, goes at the first character and returns when the field is emptied. A prompt may stand in for the label only where the purpose is obvious from context (a search field, a toolbar field, a sign-in pair), and never holds information needed while typing.

- **Windows:** The prompt is a sentence-case fragment without ending punctuation or ellipsis.
- **Sources:**
  - Apple: [entering-data](https://developer.apple.com/design/human-interface-guidelines/entering-data), [text-fields](https://developer.apple.com/design/human-interface-guidelines/text-fields), [writing](https://developer.apple.com/design/human-interface-guidelines/writing), [combo-boxes](https://developer.apple.com/design/human-interface-guidelines/combo-boxes), [pop-up-buttons](https://developer.apple.com/design/human-interface-guidelines/pop-up-buttons)
  - Windows 7: [ctrl-tooltips-and-infotips](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-tooltips-and-infotips), [ctrl-list-views](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-views), [ctrl-text-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-text-boxes), [ctrl-list-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-boxes), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations), [cmd-toolbars](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-toolbars), [inter-accessibility](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-accessibility), [ctrl-tree-views](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-tree-views), [ctrl-sliders](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-sliders), [text-ui](https://learn.microsoft.com/en-us/windows/win32/uxguide/text-ui), [ctrl-drop](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-drop), [ctrl-search-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-search-boxes), [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box)
  - Fluent: [ui-controls-labels](https://learn.microsoft.com/en-us/windows/apps/design/controls/labels), [ui-controls-text-box](https://learn.microsoft.com/en-us/windows/apps/design/controls/text-box), [ui-controls-slider](https://learn.microsoft.com/en-us/windows/apps/design/controls/slider), [ui-controls-number-box](https://learn.microsoft.com/en-us/windows/apps/design/controls/number-box), [ui-controls-password-box](https://learn.microsoft.com/en-us/windows/apps/design/controls/password-box), [ui-controls-forms](https://learn.microsoft.com/en-us/windows/apps/design/controls/forms)

### WRD-20

Name what a group of things is with a specific noun: column headings, tabs, segments, panel titles, settings sections, sidebar groups, submenus, and menu titles (one word each in a menu bar). No catch-all such as General, Advanced or Settings unless the page really holds common or expert-only items that fit nowhere else; a settings section is one word where possible and never contains the word settings (Accounts, not Account settings); a tab for a document or view carries its name. No colon or other ending punctuation. A group label says what the choice is for, and that at least one is needed when it is, not how to choose.

- **Windows:** A menu title may be a verb (Insert, Format), and is a noun when the verb would be Create, Show, View or Manage. List groups by date use Today, Yesterday, Last week, Earlier this year, A long time ago.
- **Sources:**
  - Apple: [lists-and-tables](https://developer.apple.com/design/human-interface-guidelines/lists-and-tables), [outline-views](https://developer.apple.com/design/human-interface-guidelines/outline-views), [tab-views](https://developer.apple.com/design/human-interface-guidelines/tab-views), [segmented-controls](https://developer.apple.com/design/human-interface-guidelines/segmented-controls), [sidebars](https://developer.apple.com/design/human-interface-guidelines/sidebars), [boxes](https://developer.apple.com/design/human-interface-guidelines/boxes), [context-menus](https://developer.apple.com/design/human-interface-guidelines/context-menus)
  - Windows 7: [ctrl-check-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-check-boxes), [ctrl-radio-buttons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-radio-buttons), [cmd-menus](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-menus), [ctrl-list-views](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-views), [ctrl-tabs](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-tabs), [win-property-win](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-property-win), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations), [ctrl-command-buttons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-command-buttons), [ctrl-group-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-group-boxes), [cmd-toolbars](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-toolbars)
  - Fluent: [ui-controls-tab-view](https://learn.microsoft.com/en-us/windows/apps/design/controls/tab-view), [app-settings-guidelines-for-app-settings](https://learn.microsoft.com/en-us/windows/apps/design/app-settings/guidelines-for-app-settings), [ui-controls-labels](https://learn.microsoft.com/en-us/windows/apps/design/controls/labels), [ui-controls-radio-button](https://learn.microsoft.com/en-us/windows/apps/design/controls/radio-button), [basics-navigation-basics](https://learn.microsoft.com/en-us/windows/apps/design/basics/navigation-basics)

### WRD-21

A multi-step flow is named by its task (Connect to a network), never with the word wizard; every page has a main instruction (WRD-26); one advancing word is used throughout, and the flow can always be left (WIN-22).

- **Windows:** Next only while Back or Cancel can still undo the step. The step that commits has a specific verb answering the page's instruction (Print, Connect); Finish only when that verb would be generic (Save, Choose) or the flow only changes settings. Pages after the work is done end with Close, never Done or Cancel. Back is a button labelled Back beside Next among the bottom buttons.
- **macOS:** Continue (or Next) advances throughout and Done ends the flow.
- **Sources:**
  - Apple: [writing](https://developer.apple.com/design/human-interface-guidelines/writing)
  - Windows 7: [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [win-wizards](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-wizards), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations), [text-ui](https://learn.microsoft.com/en-us/windows/win32/uxguide/text-ui)
  - Fluent: [ui-controls-buttons](https://learn.microsoft.com/en-us/windows/apps/design/controls/buttons)

### WRD-22

A setting has a plain label and at most one short line saying what it does; anything longer goes behind a Hint. Explain only the options that need it, never restating a label; a short note may sit in parentheses after the label or below the control; say when a choice becomes the default for next time. The line says what the setting does, as an imperative (WRD-30), or what the choice affects; it never tells the reader which choice to make. Skippable detail goes in a footnote or behind Help.

- **Windows:** On a page of Settings each setting is a row: its label and an optional one-line description at the leading side, its control at the trailing side.
- **Sources:**
  - Apple: [writing](https://developer.apple.com/design/human-interface-guidelines/writing), [offering-help](https://developer.apple.com/design/human-interface-guidelines/offering-help)
  - Windows 7: [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [ctrl-list-views](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-views), [ctrl-text-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-text-boxes), [win-property-win](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-property-win), [ctrl-list-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-boxes), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations), [ctrl-tree-views](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-tree-views), [text-ui](https://learn.microsoft.com/en-us/windows/win32/uxguide/text-ui), [ctrl-drop](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-drop), [ctrl-radio-buttons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-radio-buttons), [ctrl-command-links](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-command-links), [ctrl-check-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-check-boxes)
  - Fluent: [app-settings-guidelines-for-app-settings](https://learn.microsoft.com/en-us/windows/apps/design/app-settings/guidelines-for-app-settings)

### WRD-23

Call things by what the reader sees, never by implementation words (popover, pane, scene, modal, list view, text box). Help names a control by its exact label, without colon or access-key mark.

- **Windows:** Help adds the plain kind after the label: the Password box, the Programs list, the Underline check box, the View tab, the Screen resolution slider, the Network icon in the notification area. Settings is the Settings page; a flow may be called the <Name> wizard. A group is named only to tell apart options with the same name (Under Effects, select Hidden). The area beside the clock is the notification area, never the system tray.
- **macOS:** Help refers to the control by its label or to the task, without the kind.
- **Sources:**
  - Apple: [windows](https://developer.apple.com/design/human-interface-guidelines/windows), [panels](https://developer.apple.com/design/human-interface-guidelines/panels), [popovers](https://developer.apple.com/design/human-interface-guidelines/popovers)
  - Windows 7: [ctrl-check-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-check-boxes), [ctrl-list-views](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-views), [ctrl-tabs](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-tabs), [ctrl-group-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-group-boxes), [ctrl-text-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-text-boxes), [win-wizards](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-wizards), [win-property-win](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-property-win), [ctrl-list-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-boxes), [ctrl-progressive-disclosure-controls](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-progressive-disclosure-controls), [mess-notif](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-notif), [ctrl-sliders](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-sliders), [winenv-notification](https://learn.microsoft.com/en-us/windows/win32/uxguide/winenv-notification), [ctrl-drop](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-drop), [ctrl-radio-buttons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-radio-buttons), [ctrl-status-bars](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-status-bars), [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [mess-warn](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-warn), [ctrl-spin-controls](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-spin-controls), [cmd-toolbars](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-toolbars), [ctrl-tree-views](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-tree-views), [vis-color](https://learn.microsoft.com/en-us/windows/win32/uxguide/vis-color)

### WRD-24

Write shortcuts in the platform's form.

- **Windows:** Key names as printed (Ctrl, Alt, Shift, Enter, Page Up, Tab), letters in capitals, joined with + and no spaces (Ctrl+Shift+N), modifiers in the order Windows logo, Ctrl, Alt, Shift. A shifted punctuation key is written with Shift and the shifted character (Ctrl+Shift+?). In running text, punctuation and arrows are spelled out (Ctrl+plus sign, left arrow); never glyphs or all capitals.
- **macOS:** Glyphs ⌃⌥⇧⌘ in that order, and the shifted symbol itself (⌘?).
- **Sources:**
  - Apple: [keyboards](https://developer.apple.com/design/human-interface-guidelines/keyboards)
  - Windows 7: [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations), [inter-keyboard](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-keyboard), [text-ui](https://learn.microsoft.com/en-us/windows/win32/uxguide/text-ui)

### WRD-25

A progress description says exactly what is happening, never just Working… or Please wait: an -ing phrase naming the operation, ending in an ellipsis (Printing your pictures…, Copying…). Loading… alone is allowed only beside a bar where what is loading is obvious from the screen (Fluent's own examples show it). Work the reader did not start says why they wait (Please wait while …). Time remaining runs from the largest unit down, two units at most, no more precise than the estimate (hours and minutes, no seconds), singular for one (1 minute). Each progress detail has a label and a unit (Speed: 2 MB/s).

- **Sources:**
  - Apple: [progress-indicators](https://developer.apple.com/design/human-interface-guidelines/progress-indicators)
  - Windows 7: [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [text-ui](https://learn.microsoft.com/en-us/windows/win32/uxguide/text-ui), [ctrl-status-bars](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-status-bars), [progress-bars](https://learn.microsoft.com/en-us/windows/win32/uxguide/progress-bars), [win-wizards](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-wizards), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations)
  - Fluent: [ui-controls-progress-controls](https://learn.microsoft.com/en-us/windows/apps/design/controls/progress-controls)

### WRD-26

Each dialog, page or message leads with one main instruction: what the reader should do or decide, as an imperative or a specific question in terms of their goal, in one sentence, essentials first. Leave it out where the purpose is obvious (Open, Save). Supplemental text only adds context, in short sentences, with detail behind Help; a dialog the app opened by itself says why. The buttons answer the instruction directly. Say each thing once across title, instruction, text and buttons, keeping the full words in the instruction and on the controls; a control label that only repeats the instruction is dropped. A confirmation asks Are you sure you want to… only for the direct result of a request and Do you want to… for a side effect, says permanently when it cannot be undone, and never writes Warning or Caution.

- **Sources:**
  - Windows 7: [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [mess-warn](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-warn), [vis-layout](https://learn.microsoft.com/en-us/windows/win32/uxguide/vis-layout), [mess-error](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-error), [mess-confirm](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-confirm), [ctrl-text-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-text-boxes), [text-style-tone](https://learn.microsoft.com/en-us/windows/win32/uxguide/text-style-tone), [win-wizards](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-wizards), [win-property-win](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-property-win), [ctrl-list-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-boxes), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations), [inter-accessibility](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-accessibility), [text-ui](https://learn.microsoft.com/en-us/windows/win32/uxguide/text-ui), [ctrl-radio-buttons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-radio-buttons), [ctrl-command-links](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-command-links)
  - Fluent: [ui-controls-dialogs-and-flyouts-dialogs](https://learn.microsoft.com/en-us/windows/apps/design/controls/dialogs-and-flyouts/dialogs), [style-writing-style](https://learn.microsoft.com/en-us/windows/apps/design/style/writing-style)

### WRD-27

Labels, buttons, menu items, tabs, titles, list items, prompts and main instructions end without a full stop; a question ends with a question mark wherever it is. Complete sentences in supplemental text and explanations end with a full stop (tooltips: WRD-13); status text is short fragments without one. One space between sentences. Double quotation marks around object names such as file names, not around paths, web addresses or names obvious from context. A colon introduces a list; use the serial comma; write and, or and number in words, not &, +, / or #. Emphasis only for what must not be missed: semibold rarely, never capitals; no italics in interface text (they read poorly for people with dyslexia), so a word mentioned as a word goes in quotation marks.

- **Sources:**
  - Windows 7: [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [ctrl-check-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-check-boxes), [mess-error](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-error), [text-style-tone](https://learn.microsoft.com/en-us/windows/win32/uxguide/text-style-tone), [win-wizards](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-wizards), [win-property-win](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-property-win), [ctrl-list-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-boxes), [ctrl-progressive-disclosure-controls](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-progressive-disclosure-controls), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations), [mess-notif](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-notif), [vis-fonts](https://learn.microsoft.com/en-us/windows/win32/uxguide/vis-fonts), [text-ui](https://learn.microsoft.com/en-us/windows/win32/uxguide/text-ui), [ctrl-drop](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-drop), [ctrl-radio-buttons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-radio-buttons), [ctrl-status-bars](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-status-bars), [ctrl-command-links](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-command-links), [ctrl-balloons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-balloons), [ctrl-search-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-search-boxes)
  - Fluent: [ui-controls-slider](https://learn.microsoft.com/en-us/windows/apps/design/controls/slider), [style-writing-style](https://learn.microsoft.com/en-us/windows/apps/design/style/writing-style), [signature-experiences-typography](https://learn.microsoft.com/en-us/windows/apps/design/signature-experiences/typography)

### WRD-28

Be polite, calm and positive; never blame, talk down to or alarm the reader. In messages say problem, not error or failure; unable to or can't, not failed to; incorrect or not valid, not illegal, invalid or bad; stop, not abort, kill or terminate; serious, not fatal or catastrophic. Say please only when asking the reader to put up with something, sorry only for serious problems such as lost data, now or immediately only when it is urgent. Write in the present tense, and choose the voice by who acts. Use the active voice where the reader or a named program acts and the reader needs to know which, with the doer as the subject (You can arrange the columns, not The columns can be arranged; Save the file first, not The file must be saved first). Use the passive where the doer is obvious, unknown or does not matter (The file was moved or deleted), where the active would blame the reader (WRD-14), and where the active would make a thing act like a person: never give a thing a person's verb (knows, wants, hears) or a figurative one (carries, drives) to avoid a passive, but say what the thing does, name who acts, or use the passive (for example, Atlas was removed from the sidebar). Use contractions where they read naturally, but not with names and never forced to save space, and say what the reader can do rather than what they cannot.

- **Sources:**
  - Windows 7: [mess-warn](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-warn), [mess-error](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-error), [text-style-tone](https://learn.microsoft.com/en-us/windows/win32/uxguide/text-style-tone), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations)
  - Fluent: [style-writing-style](https://learn.microsoft.com/en-us/windows/apps/design/style/writing-style)
- **Other sources** (for the voice):
  - Apple Style Guide, [entries under P](https://support.apple.com/guide/applestyleguide/p-apsg4473eab0/web): "passive voice" prefers the active voice and allows the passive where the active would need a convoluted sentence or would make a device or an app act like a person; "prompt" says not to make hardware or software the actor and to use the passive instead (you're prompted to select a file, not the app prompts you).
  - Microsoft Writing Style Guide, [verbs](https://learn.microsoft.com/en-us/style-guide/grammar/verbs#active-and-passive-voice): the active voice wherever possible, the passive to avoid blaming or talking down to the reader, to avoid an awkward sentence, and to put the receiver of the action first.
  - Google developer documentation style guide, [voice](https://developers.google.com/style/voice#exceptions): the passive to put an object before an action, to play down the doer, and where the reader does not need to know who acts.

### WRD-29

Labels of the options in one group (check boxes, radio buttons, list options, slider ends, answers) are parallel in form and similar in length, each distinct, and state only what differs: shared words go in the group label. Choosing an option turns something on (Don't show again is the accepted exception). A choice meaning none or all is in parentheses ((None)); a strongly recommended one adds (recommended) to its own label, an expert one (advanced); a unit goes in parentheses after the label (Size (MB)). A check box label is at most two lines, a radio button label one line, and each slider end label one word where possible. Answers too long for buttons are radio buttons, each with one line of explanation, never command links. A label is never half a sentence completed by a control (Remind me [5] minutes before), and text is never assembled from pieces at run time.

- **Sources:**
  - Windows 7: [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [ctrl-check-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-check-boxes), [ctrl-list-views](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-views), [ctrl-group-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-group-boxes), [ctrl-text-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-text-boxes), [text-style-tone](https://learn.microsoft.com/en-us/windows/win32/uxguide/text-style-tone), [exper-first-exper](https://learn.microsoft.com/en-us/windows/win32/uxguide/exper-first-exper), [win-property-win](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-property-win), [ctrl-list-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-boxes), [ctrl-sliders](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-sliders), [text-ui](https://learn.microsoft.com/en-us/windows/win32/uxguide/text-ui), [ctrl-drop](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-drop), [ctrl-radio-buttons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-radio-buttons), [ctrl-command-links](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-command-links)
  - Fluent: [ui-controls-checkbox](https://learn.microsoft.com/en-us/windows/apps/design/controls/checkbox), [ui-controls-slider](https://learn.microsoft.com/en-us/windows/apps/design/controls/slider), [ui-controls-radio-button](https://learn.microsoft.com/en-us/windows/apps/design/controls/radio-button)

### WRD-30

Put as little prose on screen as possible. The line under a step, a job, a setting or a row, and a tooltip's Explanation, is one short line. Where it says what something does, it is an imperative (Open every changed file as one diff; Show a code to type on the phone), never a narrator's third person (Opens every changed file as one diff; An agent writes each summary). Where it gives a state, the reason a control is disabled or what a choice affects, it is a few words (Nothing waiting; Only a closed account can be archived), and a state that is an action starts with the verb's base form (Wait for the export). It has no aside about cost, timing, which program does the work or how the system works inside (No agent; about a minute a day). Leave out a line or a tooltip that only repeats what the screen already says. Work running now keeps its -ing description (WRD-25), and a warning that something cannot be undone stays, in a few words (This can't be undone).

- **Sources:** none of the three sets; the Kvit apps' own rule. The Windows 7 guide asks for the opposite form on property windows.

## Commands: menus, toolbars, buttons

### CMD-1

Every command the app has is on a visible command surface (the menu bar, or where the platform allows, a toolbar and its More menu), including ones also on buttons and context menus, never only in a context menu, so every task can be found on screen rather than remembered.

- **Windows:** A menu bar (Kvit-drawn, in the main window) is for an app with many commands in several categories, such as an editing app (Notepad). Another main window may use a toolbar (command bar) with a More menu as its command surface instead. Either way every command is reachable from the menu bar, or from the toolbar and its More menu. Offer each command on as many surfaces as fit: menu bar or toolbar, and the context menu.
- **macOS:** Required: the system menu bar, always present.
- **Sources:**
  - Apple: [designing-for-macos](https://developer.apple.com/design/human-interface-guidelines/designing-for-macos), [the-menu-bar](https://developer.apple.com/design/human-interface-guidelines/the-menu-bar), [toolbars](https://developer.apple.com/design/human-interface-guidelines/toolbars), [context-menus](https://developer.apple.com/design/human-interface-guidelines/context-menus), [dock-menus](https://developer.apple.com/design/human-interface-guidelines/dock-menus), [split-views](https://developer.apple.com/design/human-interface-guidelines/split-views)
  - Windows 7: [how-to-design-desktop-ux](https://learn.microsoft.com/en-us/windows/win32/uxguide/how-to-design-desktop-ux), [cmd-toolbars](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-toolbars), [cmd-menus](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-menus), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations), [inter-accessibility](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-accessibility)
  - Fluent: [ui-controls-menus-and-context-menus](https://learn.microsoft.com/en-us/windows/apps/design/controls/menus-and-context-menus), [basics-commanding-basics](https://learn.microsoft.com/en-us/windows/apps/design/basics/commanding-basics), [ui-controls-menus](https://learn.microsoft.com/en-us/windows/apps/design/controls/menus), [ui-controls-commanding](https://learn.microsoft.com/en-us/windows/apps/design/controls/commanding), [basics-app-silhouette](https://learn.microsoft.com/en-us/windows/apps/design/basics/app-silhouette)

### CMD-2

Put the platform's standard menus in its standard order, leave out only the ones the app has no use for, and keep to at most ten menus, none holding only one or two items.

- **Windows:** File, Edit, View, the app's own menus, Tools, Help; no app menu and no Window menu; Settings is the last item of Tools when the window has no sidebar (WIN-16). A program that does not create or view documents may name and group its menus by its readers' tasks (Play, Library, Rip) instead. unison's per-window bar has File, Edit, Window, Help, with Exit in File and Preferences in Edit (unison's `menu_bar.go`), so kvit-ui builds its own on Windows and Linux.
- **macOS:** App, File, Edit, Format, View, app menus, Window, Help.
- **Sources:**
  - Apple: [the-menu-bar](https://developer.apple.com/design/human-interface-guidelines/the-menu-bar)
  - Windows 7: [cmd-menus](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-menus)

### CMD-3

About, the settings command and Quit or Exit sit where the platform puts them, with the same short app name; About holds the app's own facts, such as its version.

- **Windows:** No app menu. Settings (named Settings, not Options) is the last item of the navigation sidebar, or the last item of the toolbar's More menu or on the toolbar; with a menu bar and no sidebar, the last item of Tools (WIN-16). About is the last page of Settings, not a Help menu item: the app's name, icon and version, and links to its website, a place to report problems or ask for features, the third-party notices and the legal terms. Exit is the last item of File, its Alt+F4 usually not shown.
- **macOS:** The app menu holds About, Settings…, app-level configuration, Services, Hide, Hide Others, Show All and Quit, in that order. About is the last page of Settings too.
- **Sources:**
  - Apple: [the-menu-bar](https://developer.apple.com/design/human-interface-guidelines/the-menu-bar), [settings](https://developer.apple.com/design/human-interface-guidelines/settings)
  - Windows 7: [win-property-win](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-property-win), [cmd-menus](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-menus)
  - Fluent: [app-settings-guidelines-for-app-settings](https://learn.microsoft.com/en-us/windows/apps/design/app-settings/guidelines-for-app-settings)

### CMD-4

The File menu holds the document commands in the platform's standard order, as the app needs them.

- **Windows:** New, Open…, Close; Save, Save as…; Send to; Print…, Print preview, Page setup; the numbered recent files inline; Exit (Alt+F4). Save as… saves under a name the reader gives, where the Mac offers Duplicate.
- **macOS:** New, Open, Open Recent, Close, Save, Duplicate, Rename…, Move To…, Export As…, Print…; Duplicate rather than Save As.
- **Sources:**
  - Apple: [the-menu-bar](https://developer.apple.com/design/human-interface-guidelines/the-menu-bar), [file-management](https://developer.apple.com/design/human-interface-guidelines/file-management), [printing](https://developer.apple.com/design/human-interface-guidelines/printing), [settings](https://developer.apple.com/design/human-interface-guidelines/settings), [windows](https://developer.apple.com/design/human-interface-guidelines/windows)
  - Windows 7: [cmd-toolbars](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-toolbars), [ctrl-command-buttons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-command-buttons), [cmd-menus](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-menus)

### CMD-5

The Edit menu starts with Undo and Redo, then Cut, Copy and Paste, Select all and Delete, then Find, in the platform's order; app-specific edit commands sit beside the standard ones they relate to.

- **Windows:** Undo, Redo (Ctrl+Y and Ctrl+Shift+Z); Cut, Copy, Paste; Select all; Delete, Rename…; Find… (Ctrl+F), Find next (F3), Replace… (Ctrl+H), Go to… (Ctrl+G).
- **macOS:** Undo, Redo; Cut, Copy, Paste, Delete, Select All; Find; ending with the system's Dictation and Emoji items.
- **Sources:**
  - Apple: [the-menu-bar](https://developer.apple.com/design/human-interface-guidelines/the-menu-bar), [edit-menus](https://developer.apple.com/design/human-interface-guidelines/edit-menus), [undo-and-redo](https://developer.apple.com/design/human-interface-guidelines/undo-and-redo), [image-wells](https://developer.apple.com/design/human-interface-guidelines/image-wells)
  - Windows 7: [cmd-toolbars](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-toolbars), [cmd-menus](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-menus)

### CMD-6

The View menu holds the show and hide commands for the window's parts, zoom and full screen.

- **Windows:** Check items for the toolbars, panes and the status bar; then Zoom in (Ctrl++), Zoom out (Ctrl+-), Text size; then Full screen (F11) and Refresh (F5).
- **macOS:** Show/Hide items and Enter Full Screen; window switching goes in the Window menu.
- **Sources:**
  - Apple: [the-menu-bar](https://developer.apple.com/design/human-interface-guidelines/the-menu-bar), [sidebars](https://developer.apple.com/design/human-interface-guidelines/sidebars), [going-full-screen](https://developer.apple.com/design/human-interface-guidelines/going-full-screen)
  - Windows 7: [cmd-toolbars](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-toolbars), [cmd-menus](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-menus), [ctrl-status-bars](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-status-bars)

### CMD-7

On a Mac every app has a Window menu with Minimize, Zoom, the panels' show and hide items and the list of open windows.

- **Windows:** No Window menu: the standard Windows menus have none, and the taskbar switches windows.
- **macOS:** As stated.
- **Sources:**
  - Apple: [the-menu-bar](https://developer.apple.com/design/human-interface-guidelines/the-menu-bar), [panels](https://developer.apple.com/design/human-interface-guidelines/panels)

### CMD-8

The Help menu is last; its first item opens the app's help, set apart from release notes and the like, and it stays short.

- **Windows:** <App> help (F1) first; links to report a problem, give feedback or read the terms may follow, below the help. About is not in the Help menu: it is the last page of Settings (CMD-3). Product registration, if any, is a Help command and a link in About, never a step at first start.
- **macOS:** First item "<App> Help"; About is in the app menu.
- **Sources:**
  - Apple: [the-menu-bar](https://developer.apple.com/design/human-interface-guidelines/the-menu-bar)
  - Windows 7: [exper-first-exper](https://learn.microsoft.com/en-us/windows/win32/uxguide/exper-first-exper), [cmd-toolbars](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-toolbars), [cmd-menus](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-menus), [winenv-help](https://learn.microsoft.com/en-us/windows/win32/uxguide/winenv-help)
  - Fluent: [app-settings-guidelines-for-app-settings](https://learn.microsoft.com/en-us/windows/apps/design/app-settings/guidelines-for-app-settings), [in-app-help-guidelines-for-app-help](https://learn.microsoft.com/en-us/windows/apps/design/in-app-help/guidelines-for-app-help)

### CMD-9

A main-menu item or toolbar button that cannot act now stays in place, disabled, and a menu whose items are all disabled still opens; only a menu that exists for one mode or selection drops the items that do not apply. Where working out whether an item can act would make the app noticeably slow, it stays enabled and says why when chosen.

- **Sources:**
  - Apple: [menus](https://developer.apple.com/design/human-interface-guidelines/menus), [the-menu-bar](https://developer.apple.com/design/human-interface-guidelines/the-menu-bar), [edit-menus](https://developer.apple.com/design/human-interface-guidelines/edit-menus), [printing](https://developer.apple.com/design/human-interface-guidelines/printing)
  - Windows 7: [cmd-toolbars](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-toolbars), [cmd-menus](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-menus), [ctrl-links](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-links)

### CMD-10

Every object and region with commands of its own has a context menu holding the commands for what was clicked, in at most about four groups and 15 lines, leaving out those that do not apply (the platform form says whether the clipboard commands stay); commands that everyone must find are also visible in the window or behind a visible menu button.

- **Windows:** The context menu holds every command that acts on the item, since it is the route that works with every input. The common commands (Cut, Copy, Paste, Delete, Rename, Share) come first, drawn as a row of symbols with tooltips above the other commands, as in Windows 11; the item's other commands follow. The default command (what double-click or Enter does) is bold; a checked line keeps its tick and is not bold. Commands that do not apply are left out, not disabled. In a text field's menu, Cut and Copy appear only with a selection, Paste only with text on the clipboard, Undo only after a change and Select all only when there is text; it adds spelling suggestions on a misspelt word, and Bold, Italic and Underline in rich text. Selecting text may also show a small bar of these commands beside it, which takes no focus, starts with the most important few and goes away if unused. A list whose view, sorting or grouping can change offers View, Sort by and Group by submenus.
- **macOS:** Only Cut, Copy and Paste stay when they do not apply; no default item is marked.
- **Sources:**
  - Apple: [context-menus](https://developer.apple.com/design/human-interface-guidelines/context-menus), [token-fields](https://developer.apple.com/design/human-interface-guidelines/token-fields)
  - Windows 7: [ctrl-list-views](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-views), [cmd-menus](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-menus), [ctrl-tree-views](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-tree-views), [ctrl-links](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-links), [winenv-notification](https://learn.microsoft.com/en-us/windows/win32/uxguide/winenv-notification)
  - Fluent: [ui-controls-tab-view](https://learn.microsoft.com/en-us/windows/apps/design/controls/tab-view), [ui-controls-menus-and-context-menus](https://learn.microsoft.com/en-us/windows/apps/design/controls/menus-and-context-menus), [ui-controls-collection-commanding](https://learn.microsoft.com/en-us/windows/apps/design/controls/collection-commanding), [ui-controls-text-box](https://learn.microsoft.com/en-us/windows/apps/design/controls/text-box), [basics-commanding-basics](https://learn.microsoft.com/en-us/windows/apps/design/basics/commanding-basics), [ui-controls-command-bar-flyout](https://learn.microsoft.com/en-us/windows/apps/design/controls/command-bar-flyout), [ui-controls-dialogs-and-flyouts-flyouts](https://learn.microsoft.com/en-us/windows/apps/design/controls/dialogs-and-flyouts/flyouts), [ui-controls-commanding](https://learn.microsoft.com/en-us/windows/apps/design/controls/commanding), [ui-controls-nested-ui](https://learn.microsoft.com/en-us/windows/apps/design/controls/nested-ui)

### CMD-11

On a Mac a context menu shows no shortcuts; the main menus teach them.

- **Windows:** Shown, as in the other menus (the Windows 7 records say nothing against it; Kvit's field menu shows them, `field.go`).
- **macOS:** No shortcuts in context menus.
- **Sources:**
  - Apple: [context-menus](https://developer.apple.com/design/human-interface-guidelines/context-menus)

### CMD-12

Submenus only where they clearly help, one level deep, about five items at most, in context menus as in other menus; three or more items sharing a leading word become one submenu.

- **Windows:** Windows 7 allows a rare second level in the main menus; Kvit keeps one level.
- **Sources:**
  - Apple: [context-menus](https://developer.apple.com/design/human-interface-guidelines/context-menus), [menus](https://developer.apple.com/design/human-interface-guidelines/menus)
  - Windows 7: [cmd-menus](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-menus), [cmd-toolbars](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-toolbars)

### CMD-13

Order a menu by its natural sequence where it has one (steps of a task, numbers in numeric order), otherwise most used first; group related items between separators, at most seven to a group (a submenu counts as one) and about 25 to a level; a rare command stays in its group, and a command sits in one menu only unless it truly belongs in two.

- **Sources:**
  - Apple: [menus](https://developer.apple.com/design/human-interface-guidelines/menus), [the-menu-bar](https://developer.apple.com/design/human-interface-guidelines/the-menu-bar)
  - Windows 7: [cmd-menus](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-menus), [cmd-toolbars](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-toolbars)

### CMD-14

Give a menu item a symbol only when it clarifies the item, mainly for the most used commands and those with a standard, well-known symbol, and then the same symbol everywhere the command appears; never an invented, cryptic one.

- **Sources:**
  - Apple: [menus](https://developer.apple.com/design/human-interface-guidelines/menus), [pull-down-buttons](https://developer.apple.com/design/human-interface-guidelines/pull-down-buttons)
  - Windows 7: [cmd-menus](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-menus)
  - Fluent: [ui-controls-command-bar-flyout](https://learn.microsoft.com/en-us/windows/apps/design/controls/command-bar-flyout), [ui-controls-menus](https://learn.microsoft.com/en-us/windows/apps/design/controls/menus)

### CMD-15

Mark an option that is on; mark the chosen one of exclusive options in the platform's way; where attributes combine, one item clears them all.

- **Windows:** A tick for an independent on/off option, its words not bold; a bullet for the chosen one of a set of mutually exclusive options (at least two in the set); no mark when the option is on for only part of the selection.
- **macOS:** A tick for both; a dash when the option is on for only part of the selection.
- **Sources:**
  - Apple: [menus](https://developer.apple.com/design/human-interface-guidelines/menus)
  - Windows 7: [cmd-menus](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-menus)
  - Fluent: [ui-controls-menus](https://learn.microsoft.com/en-us/windows/apps/design/controls/menus)

### CMD-16

Holding a modifier never silently changes what a dialog button does. In a Mac menu a modifier may reveal an alternate command, which then also exists another way, uses one modifier, and never appears in a context or tray menu.

- **Windows:** No alternates revealed by a modifier, in menus or dialogs: they cannot be discovered (XP's Yes to All turning into No to All). Offer the variant as its own item.
- **macOS:** Alternates in the menu bar's menus, as stated.
- **Sources:**
  - Apple: [the-menu-bar](https://developer.apple.com/design/human-interface-guidelines/the-menu-bar)
  - Windows 7: [inter-keyboard](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-keyboard)

### CMD-17

A menu holds only commands and options; a notification or confirmation goes in a dialog or popover. A menu button shows a down-arrow and lists at least three commands that refine its own action; variants of one command go in a split button whose main part runs a variant marked in its menu (the platform form says which); a feature that is on or off and comes in styles is a toggle split button, its main part turning it on or off and its menu picking the style; one or two commands are buttons, and a view's main actions are visible, not in a menu. Simple choices (check or radio items, a short list) may sit in a menu rather than a dialog.

- **Windows:** A split button's main part runs the variant last chosen.
- **macOS:** The main part runs the likeliest variant, or the last one chosen when people repeat it.
- **Sources:**
  - Apple: [pull-down-buttons](https://developer.apple.com/design/human-interface-guidelines/pull-down-buttons)
  - Windows 7: [ctrl-command-buttons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-command-buttons), [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [ctrl-radio-buttons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-radio-buttons), [cmd-menus](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-menus)
  - Fluent: [ui-controls-menus-and-context-menus](https://learn.microsoft.com/en-us/windows/apps/design/controls/menus-and-context-menus), [ui-controls-command-bar](https://learn.microsoft.com/en-us/windows/apps/design/controls/command-bar), [ui-controls-buttons](https://learn.microsoft.com/en-us/windows/apps/design/controls/buttons), [basics-commanding-basics](https://learn.microsoft.com/en-us/windows/apps/design/basics/commanding-basics), [ui-controls-menus](https://learn.microsoft.com/en-us/windows/apps/design/controls/menus)

### CMD-18

Toolbars, menu bars and status bars belong to main windows; dialogs have none. The toolbar sits at the top of the window and holds the commands for the main tasks, mostly single-click buttons that act at once, each recognisable at a glance and shown once, in at most three groups; a command needed on several pages sits once on the toolbar rather than on each page; property buttons show and change the state of the selection; commands or a whole toolbar for one mode or selection show only while it is active, but a view's commands are never all hidden; a button's words never change while the app runs, only its symbol may show state.

- **Windows:** Commands start at the leading edge; the More button, Help, and the standard Settings and View commands sit at the trailing end. Beside a menu bar a toolbar button takes the immediate form of a command (Print prints at once) and leaves the asking form (Print…) to the menu; a toolbar standing in for the menu bar takes the asking form.
- **macOS:** At most one primary action, at the trailing end; navigation and critical actions get their own group.
- **Sources:**
  - Apple: [toolbars](https://developer.apple.com/design/human-interface-guidelines/toolbars)
  - Windows 7: [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [ctrl-progressive-disclosure-controls](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-progressive-disclosure-controls), [cmd-toolbars](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-toolbars), [inter-keyboard](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-keyboard), [ctrl-status-bars](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-status-bars)
  - Fluent: [ui-controls-command-bar](https://learn.microsoft.com/en-us/windows/apps/design/controls/command-bar), [ui-controls-buttons](https://learn.microsoft.com/en-us/windows/apps/design/controls/buttons)

### CMD-19

When a toolbar does not fit, its commands, added in order of importance, move from the least important into a More menu that exists only then, before any other content on the bar (a title, a status) is cut; every command stays reachable.

- **Sources:**
  - Apple: [toolbars](https://developer.apple.com/design/human-interface-guidelines/toolbars), [layout](https://developer.apple.com/design/human-interface-guidelines/layout)
  - Windows 7: [cmd-toolbars](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-toolbars)
  - Fluent: [ui-controls-command-bar](https://learn.microsoft.com/en-us/windows/apps/design/controls/command-bar)

### CMD-20

Let people choose which toolbar items show when there are many or the app is used for long sessions; customisation starts locked and can be reset to the original.

- **Windows:** No Customize command beside Settings: customisation is reached from Settings. A customisable toolbar starts locked; its context menu lists the toolbars as check items, Lock the toolbars, and Customize…; the customisation window has Reset. The settings command may itself be a toolbar item (CMD-3).
- **macOS:** View > Customize Toolbar…, the system's customisation sheet; the settings command is not a toolbar item.
- **Sources:**
  - Apple: [toolbars](https://developer.apple.com/design/human-interface-guidelines/toolbars), [designing-for-macos](https://developer.apple.com/design/human-interface-guidelines/designing-for-macos), [printing](https://developer.apple.com/design/human-interface-guidelines/printing), [settings](https://developer.apple.com/design/human-interface-guidelines/settings)
  - Windows 7: [cmd-toolbars](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-toolbars)
  - Fluent: [app-settings-guidelines-for-app-settings](https://learn.microsoft.com/en-us/windows/apps/design/app-settings/guidelines-for-app-settings)

### CMD-21

No on-screen buttons for Cut, Copy and Paste; undo and redo buttons only where they are really needed, with the standard symbols.

- **Sources:**
  - Apple: [edit-menus](https://developer.apple.com/design/human-interface-guidelines/edit-menus), [undo-and-redo](https://developer.apple.com/design/human-interface-guidelines/undo-and-redo)

### CMD-22

Show text on a button when a word or two says more than a symbol; use a symbol for a familiar action; never type letters or punctuation as a stand-in for a symbol.

- **Windows:** On a wide window a toolbar button shows its words beside its symbol; on a narrow one they move to its tooltip.
- **macOS:** As stated.
- **Sources:**
  - Apple: [buttons](https://developer.apple.com/design/human-interface-guidelines/buttons), [toolbars](https://developer.apple.com/design/human-interface-guidelines/toolbars), [icons](https://developer.apple.com/design/human-interface-guidelines/icons)
  - Windows 7: [ctrl-command-buttons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-command-buttons), [ctrl-tabs](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-tabs), [win-wizards](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-wizards), [cmd-toolbars](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-toolbars), [inter-accessibility](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-accessibility)
  - Fluent: [ui-controls-command-bar](https://learn.microsoft.com/en-us/windows/apps/design/controls/command-bar), [ui-controls-icons](https://learn.microsoft.com/en-us/windows/apps/design/controls/icons)

### CMD-23

A destructive command in a menu sits last, after a separator, marked as destructive, and asks before running unless it can be undone (MSG-3).

- **Sources:**
  - Apple: [pull-down-buttons](https://developer.apple.com/design/human-interface-guidelines/pull-down-buttons), [notifications](https://developer.apple.com/design/human-interface-guidelines/notifications)
  - Windows 7: [mess-confirm](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-confirm), [cmd-toolbars](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-toolbars)

### CMD-24

A tray icon (Windows, Linux) or Dock menu (macOS) serves an app that works in the background: the icon shows its status and is not a launcher, and its menu lists the open windows and a few actions useful with no window open, each also in the menu bar or a window.

- **Windows:** The menu opens at the icon: Open (the default, bold) and Run; a separator; ticked toggles (Suspend and Resume for background work, Minimize to tray, notification opt-ins, Display icon in notification area); a separator; Settings and Exit. Exit quits for this session and removes the icon; no About unless the app has no window. A click on the icon may open a light flyout: a summary matching the tooltip, the common tasks and settings applied at once, closed by a click outside. Minimise to the tray only when the reader opts in, for a long-running single-instance app, and only through Minimize, never Close. A hidden icon comes back only from Settings.
- **macOS:** The Dock menu; a menu bar extra, where there is one, opens its menu on any click (`Tray.OnClick` in `platform/tray.go`).
- **Sources:**
  - Apple: [dock-menus](https://developer.apple.com/design/human-interface-guidelines/dock-menus), [the-menu-bar](https://developer.apple.com/design/human-interface-guidelines/the-menu-bar)
  - Windows 7: [winenv-notification](https://learn.microsoft.com/en-us/windows/win32/uxguide/winenv-notification)

### CMD-25

Offer printing as deep as the kind of app needs: Print… in the File menu only when there is something to print, through the system's print dialog, showing only the options that apply; a document editor also offers a preview. Deferred: printing is left out until an app needs it.

- **Windows:** Print… opens the dialog; a toolbar Print button beside a menu bar prints one copy at once to the default printer, named in its tooltip; without a menu bar Print is a split button offering Print…, Print preview and Page setup. Print preview shows margins, page breaks, orientation, headers and footers, pages through the document and prints from it. Within a session the next job keeps the printer and paper size but not the copies or page range.
- **macOS:** Print… opens the system print panel, whose preview serves; no separate preview command is needed.
- **Sources:**
  - Apple: [printing](https://developer.apple.com/design/human-interface-guidelines/printing), [the-menu-bar](https://developer.apple.com/design/human-interface-guidelines/the-menu-bar)
  - Windows 7: [exper-printing](https://learn.microsoft.com/en-us/windows/win32/uxguide/exper-printing), [cmd-toolbars](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-toolbars)

## Keyboard

### KEY-1

Everything can be done with the keyboard alone, everything the keyboard does the pointer can do too (typing aside), and the result is the same either way.

- **Sources:**
  - Apple: [accessibility](https://developer.apple.com/design/human-interface-guidelines/accessibility), [keyboards](https://developer.apple.com/design/human-interface-guidelines/keyboards), [designing-for-macos](https://developer.apple.com/design/human-interface-guidelines/designing-for-macos), [pointing-devices](https://developer.apple.com/design/human-interface-guidelines/pointing-devices), [design-principles](https://developer.apple.com/design/human-interface-guidelines/design-principles)
  - Windows 7: [inter-mouse](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-mouse), [ctrl-tooltips-and-infotips](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-tooltips-and-infotips), [ctrl-list-views](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-views), [inter-accessibility](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-accessibility), [inter-keyboard](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-keyboard), [winenv-help](https://learn.microsoft.com/en-us/windows/win32/uxguide/winenv-help)
  - Fluent: [ui-controls-collection-commanding](https://learn.microsoft.com/en-us/windows/apps/design/controls/collection-commanding), [basics-commanding-basics](https://learn.microsoft.com/en-us/windows/apps/design/basics/commanding-basics), [accessibility-accessibility-overview](https://learn.microsoft.com/en-us/windows/apps/design/accessibility/accessibility-overview)

### KEY-2

Every standard command the app has answers to the platform's standard shortcut for it, wherever the app's window has focus; when the command does not apply at the moment, the key does nothing, silently.

- **Windows:** Ctrl+N, O, S, P, Z, Ctrl+Y and Ctrl+Shift+Z for Redo, Ctrl+X, C, V, A, F; F3 Find next, Ctrl+H Replace, Ctrl+G Go to, F1 Help (contextual help optional), F2 Rename the selection, F5 Refresh, Delete deletes the selected items, F11 Full screen, Alt+Enter Properties of the focused object, Shift+F10 and the Menu key open the focused item's context menu, Ctrl+W closes the tab or document window, Alt+F4 closes the window; Ctrl+Q is never bound to an app command. With document tabs: Ctrl+T opens a new tab, Ctrl+W or Ctrl+F4 closes the current tab, Ctrl+Shift+T reopens closed tabs, most recent first, Ctrl+1 to Ctrl+8 go to the tab in that place and Ctrl+9 to the last. A shortcut acts when its key goes down, not on release.
- **macOS:** Cmd-N, O, S, W, P, Q, Z, Shift-Cmd-Z, X, C, V, A, F, G, comma, ?.
- **Sources:**
  - Apple: [the-menu-bar](https://developer.apple.com/design/human-interface-guidelines/the-menu-bar), [keyboards](https://developer.apple.com/design/human-interface-guidelines/keyboards), [file-management](https://developer.apple.com/design/human-interface-guidelines/file-management), [undo-and-redo](https://developer.apple.com/design/human-interface-guidelines/undo-and-redo), [settings](https://developer.apple.com/design/human-interface-guidelines/settings)
  - Windows 7: [winenv-help](https://learn.microsoft.com/en-us/windows/win32/uxguide/winenv-help), [cmd-menus](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-menus), [inter-keyboard](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-keyboard), [win-property-win](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-property-win)
  - Fluent: [ui-controls-tab-view](https://learn.microsoft.com/en-us/windows/apps/design/controls/tab-view), [ui-controls-collection-commanding](https://learn.microsoft.com/en-us/windows/apps/design/controls/collection-commanding), [ui-controls-commanding](https://learn.microsoft.com/en-us/windows/apps/design/controls/commanding)

### KEY-3

The command modifier is Command on a Mac and Control elsewhere; Shift adds a related variant; the left and right modifier keys, and the keypad keys, mean the same as their twins.

- **Windows:** Control. Alt+letter and Alt+digit belong to access keys (KEY-15) and are never shortcuts; never Ctrl+Alt, which some layouts read as AltGr for typing characters.
- **macOS:** Command; Option for rare commands; Control avoided.
- **Sources:**
  - Apple: [keyboards](https://developer.apple.com/design/human-interface-guidelines/keyboards)
  - Windows 7: [inter-keyboard](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-keyboard), [cmd-menus](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-menus)

### KEY-4

An app's shortcuts act only while its window has focus: never register a system-wide hotkey, and never take a shortcut or gesture the system or its accessibility features own.

- **Windows:** Every Windows-logo-key combination, including ones the system does not use yet; the Application (menu) key is never a modifier.
- **macOS:** Cmd-Space, Cmd-Tab, Ctrl-F1 to F7, Shift-Cmd-3/4, Opt-Cmd-Esc, Opt-Cmd-D, Ctrl-Space and Cmd-Left/Right for input sources.
- **Sources:**
  - Apple: [accessibility](https://developer.apple.com/design/human-interface-guidelines/accessibility), [keyboards](https://developer.apple.com/design/human-interface-guidelines/keyboards), [pointing-devices](https://developer.apple.com/design/human-interface-guidelines/pointing-devices)
  - Windows 7: [inter-keyboard](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-keyboard), [cmd-menus](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-menus), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations)

### KEY-5

Give new shortcuts only to the few frequent app commands: a simple combination (not three keys at once, not keys far apart) on a letter that recalls the command's name, free rather than borrowed from a known meaning, never on punctuation that sits on different keys in other layouts (@ $ { } [ ] \ ~ | ^ ' < >). A shortcut means one thing across the whole app, and an app with many shortcuts lets people reassign them.

- **Windows:** Free for frequent commands: Ctrl+J, K, L, M, R, T, Ctrl+digit, F7–F9, F12, Shift+F2–F5, F7–F9, F11, F12, and Alt+function keys except F4 (not Ctrl+G, which is Go to, nor Ctrl+Q, never bound to an app command). In an app with document tabs, Ctrl+T, Ctrl+W, Ctrl+Shift+T and Ctrl+1 to Ctrl+9 belong to the tabs (KEY-2) and are not free. For rarer commands: Ctrl+function key (not F4 or F6) and Ctrl+Shift+letter or digit. Commands on the selection take function keys (F2 renames); commands on the whole document take Ctrl combinations (Ctrl+S).
- **macOS:** The general rule, with the modifiers of KEY-3.
- **Sources:**
  - Apple: [keyboards](https://developer.apple.com/design/human-interface-guidelines/keyboards), [the-menu-bar](https://developer.apple.com/design/human-interface-guidelines/the-menu-bar)
  - Windows 7: [inter-keyboard](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-keyboard), [cmd-menus](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-menus), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations)
  - Fluent: [ui-controls-tab-view](https://learn.microsoft.com/en-us/windows/apps/design/controls/tab-view), [ui-controls-collection-commanding](https://learn.microsoft.com/en-us/windows/apps/design/controls/collection-commanding), [ui-controls-commanding](https://learn.microsoft.com/en-us/windows/apps/design/controls/commanding)

### KEY-6

Return or Enter presses the dialog's default button, when it has one, which is drawn as the default; the default is never an action that loses what cannot easily be got back.

- **Windows:** A dialog need not have a default button: give one only when one answer is clearly the likely and safe one. Without one, Enter presses only the focused button. A focused button takes Enter and Space; a focused control that uses Enter itself keeps it. A destructive button may be the default only when its action is easy to undo. A window that appears unprompted has no default button and no access keys, and its initial focus is off the commit buttons. A disclosure opens with Space, a drop-down arrow with Space on its own or Alt+Down inside another control (Windows 7 guide). Enter presses a focused button on this form only.
- **macOS:** Return presses only the default button, never a focused one; a destructive button is never the default; a dialog that must be read has no default.
- **Sources:**
  - Apple: [buttons](https://developer.apple.com/design/human-interface-guidelines/buttons), [alerts](https://developer.apple.com/design/human-interface-guidelines/alerts)
  - Windows 7: [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [mess-confirm](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-confirm), [ctrl-command-buttons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-command-buttons), [inter-keyboard](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-keyboard), [ctrl-command-links](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-command-links), [ctrl-progressive-disclosure-controls](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-progressive-disclosure-controls), [mess-warn](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-warn), [mess-error](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-error), [inter-accessibility](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-accessibility)
  - Fluent: [ui-controls-dialogs-and-flyouts-dialogs](https://learn.microsoft.com/en-us/windows/apps/design/controls/dialogs-and-flyouts/dialogs), [ui-controls-buttons](https://learn.microsoft.com/en-us/windows/apps/design/controls/buttons), [accessibility-accessibility-overview](https://learn.microsoft.com/en-us/windows/apps/design/accessibility/accessibility-overview)

### KEY-7

Escape cancels a dialog, popover or menu, and abandons a drag, move, resize or split in progress, putting things back; on a Mac Command-period cancels too.

- **Windows:** Escape.
- **macOS:** Escape and Command-period.
- **Sources:**
  - Apple: [alerts](https://developer.apple.com/design/human-interface-guidelines/alerts)
  - Windows 7: [inter-mouse](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-mouse), [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [inter-keyboard](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-keyboard)
  - Fluent: [ui-controls-dialogs-and-flyouts-dialogs](https://learn.microsoft.com/en-us/windows/apps/design/controls/dialogs-and-flyouts/dialogs)

### KEY-8

Focus starts on the control people will most likely use first, never a Help link (in a dialog, the first control of its content, else its default button), and then moves only when the reader acts: when the focused item goes away it moves to a neighbour, a closed dialog or popover gives it back to where it was, and after an input error it goes to the first field in error, scrolled into view with its text selected. While a popover is open, the keyboard stays in it until it closes; Tab closes an open menu. Moving focus never changes a value or raises an error, a window never takes focus it was not given, and keyboard focus is always visible.

- **Sources:**
  - Apple: [focus-and-selection](https://developer.apple.com/design/human-interface-guidelines/focus-and-selection)
  - Windows 7: [inter-mouse](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-mouse), [inter-keyboard](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-keyboard), [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [mess-error](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-error), [vis-layout](https://learn.microsoft.com/en-us/windows/win32/uxguide/vis-layout), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations), [progress-bars](https://learn.microsoft.com/en-us/windows/win32/uxguide/progress-bars), [ctrl-text-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-text-boxes), [win-window-mgt](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-window-mgt)
  - Fluent: [ui-controls-dialogs-and-flyouts-dialogs](https://learn.microsoft.com/en-us/windows/apps/design/controls/dialogs-and-flyouts/dialogs), [ui-controls-item-containers-templates](https://learn.microsoft.com/en-us/windows/apps/design/controls/item-containers-templates), [ui-controls-buttons](https://learn.microsoft.com/en-us/windows/apps/design/controls/buttons), [ui-controls-command-bar-flyout](https://learn.microsoft.com/en-us/windows/apps/design/controls/command-bar-flyout), [ui-controls-menus](https://learn.microsoft.com/en-us/windows/apps/design/controls/menus)

### KEY-9

Tab moves through controls in reading order; inside a group (radio group, tabs, segmented, list) the arrow keys move and Tab leaves; in a list, tree or table, typing the start of a name jumps to it. Ctrl+Tab and Ctrl+Shift+Tab switch tabs on every system.

- **Windows:** A frequently used control may come earlier in the order, and Help links come after the commit buttons. Ctrl+Tab or Ctrl+Page Down goes to the next tab and Ctrl+Shift+Tab or Ctrl+Page Up to the previous, from anywhere in the tabbed view, wrapping at the ends. In a document tab strip the arrows move focus only, without wrapping, and Space or Enter selects; in a view selector row the arrows choose as they move. Radio group: Tab lands on the chosen option, or on the first without choosing it; the arrows choose as they move and stop at the ends; Up and Down go by order, Left and Right by position; Ctrl+arrow moves without choosing and Space chooses. Navigation sidebar: the arrows move as in a tree; Space or Enter selects the item and opens or closes its group without moving focus. List: Ctrl+arrow moves focus without selecting, Ctrl+Space toggles the focused item, Shift+arrow extends from the anchor. A row holding buttons: Tab goes through its buttons and then out of the list; Down goes to the next row. A select, open or closed, jumps to the typed letters, ignoring case.
- **macOS:** The general rule.
- **Sources:**
  - Apple: [text-fields](https://developer.apple.com/design/human-interface-guidelines/text-fields), [focus-and-selection](https://developer.apple.com/design/human-interface-guidelines/focus-and-selection)
  - Windows 7: [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [ctrl-tabs](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-tabs), [inter-keyboard](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-keyboard), [ctrl-drop](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-drop), [ctrl-check-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-check-boxes), [ctrl-progressive-disclosure-controls](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-progressive-disclosure-controls), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations)
  - Fluent: [ui-controls-navigationview](https://learn.microsoft.com/en-us/windows/apps/design/controls/navigationview), [ui-controls-tab-view](https://learn.microsoft.com/en-us/windows/apps/design/controls/tab-view), [ui-controls-combo-box](https://learn.microsoft.com/en-us/windows/apps/design/controls/combo-box), [ui-controls-radio-button](https://learn.microsoft.com/en-us/windows/apps/design/controls/radio-button), [ui-controls-itemsview](https://learn.microsoft.com/en-us/windows/apps/design/controls/itemsview), [ui-controls-selector-bar](https://learn.microsoft.com/en-us/windows/apps/design/controls/selector-bar), [ui-controls-forms](https://learn.microsoft.com/en-us/windows/apps/design/controls/forms), [accessibility-accessibility-overview](https://learn.microsoft.com/en-us/windows/apps/design/accessibility/accessibility-overview), [ui-controls-nested-ui](https://learn.microsoft.com/en-us/windows/apps/design/controls/nested-ui)

### KEY-10

Which controls take Tab focus follows the platform: on Windows and Linux every interactive control, read-only fields included; on a Mac it follows the system's full-keyboard-access setting, text fields and lists only when it is off.

- **Windows:** Every interactive control is a Tab stop, read-only fields included, and a group that acts as one control is one stop (Microsoft's checklist).
- **macOS:** Follows the system's full-keyboard-access setting: every control when it is on, text fields and lists only when it is off.
- **Sources:**
  - Apple: [focus-and-selection](https://developer.apple.com/design/human-interface-guidelines/focus-and-selection)
  - Windows 7: [ctrl-text-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-text-boxes), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations), [inter-keyboard](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-keyboard)

### KEY-11

A scrolling view answers to the wheel, the trackpad and the standard keys (arrows, Page Up and Down, Home, End, Space), paging with a small overlap. The wheel scrolls the innermost scrollable view under the pointer, vertically, without a click and without moving focus, faster as it turns faster; tilting scrolls across. A zoomable picture opens at 100%, with a way to fit it to the view.

- **Windows:** Ctrl+wheel zooms a zoomable view, up to zoom in; a zoomable view without scroll bars zooms with the wheel alone; over a tab row the wheel may switch tabs; a wheel-button click may start autoscroll.
- **macOS:** The general rule; the trackpad scrolls both ways and pinch zooms.
- **Sources:**
  - Apple: [scroll-views](https://developer.apple.com/design/human-interface-guidelines/scroll-views)
  - Windows 7: [inter-mouse](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-mouse)
  - Fluent: [ui-controls-scroll-controls](https://learn.microsoft.com/en-us/windows/apps/design/controls/scroll-controls)

### KEY-12

Modifiers keep their usual meaning during direct manipulation: the copy modifier while dragging, Shift to keep proportions or constrain, Shift-click for a larger step. No interaction needs two modifiers held together, a drag started by a double-click, or two mouse buttons at once.

- **Windows:** Ctrl copies while dragging; Ctrl+arrow moves or resizes in finer steps; Shift-click opens a link in a new window and Ctrl-click in a new tab; Alt is never a pointer modifier, since it belongs to access keys.
- **macOS:** Option copies while dragging.
- **Sources:**
  - Apple: [keyboards](https://developer.apple.com/design/human-interface-guidelines/keyboards), [drag-and-drop](https://developer.apple.com/design/human-interface-guidelines/drag-and-drop), [pointing-devices](https://developer.apple.com/design/human-interface-guidelines/pointing-devices), [steppers](https://developer.apple.com/design/human-interface-guidelines/steppers)
  - Windows 7: [inter-keyboard](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-keyboard), [inter-mouse](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-mouse)

### KEY-13

Going to a search area puts the keyboard in its search field, with its earlier text selected so typing replaces it; Find focuses the window's search field; where the window has a separate find bar, Find opens it.

- **Windows:** Ctrl+F and Ctrl+E both go to the window's search field when there is one; where there is a separate find bar, Ctrl+F opens it and Ctrl+E goes to the search field. A control that uses one of these keys for an editing command of its own, as a text editor uses Ctrl+E for inline code, keeps it while the keyboard is in it.
- **macOS:** Cmd-F.
- **Sources:**
  - Apple: [search-fields](https://developer.apple.com/design/human-interface-guidelines/search-fields)
  - Windows 7: [ctrl-search-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-search-boxes)

### KEY-14

A shortcut is taught where its command appears: every menu-bar item with a shortcut shows it; context menus show none on the macOS form (CMD-11). A control's tooltip is one string, its verb-led name, with the shortcut added on the Windows form.

- **Windows:** All the shortcuts are also listed together on one help page. Every control with a shortcut shows it in its tooltip, in parentheses after the name ("Save (Ctrl+S)"), and a shortcut for a command on a list item is taught in the tooltip of the item or its hover button.
- **macOS:** The general rule (CMD-11); tooltips carry no shortcut.
- **Sources:**
  - Apple: [the-menu-bar](https://developer.apple.com/design/human-interface-guidelines/the-menu-bar), [keyboards](https://developer.apple.com/design/human-interface-guidelines/keyboards)
  - Windows 7: [inter-keyboard](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-keyboard), [cmd-menus](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-menus)
  - Fluent: [ui-controls-collection-commanding](https://learn.microsoft.com/en-us/windows/apps/design/controls/collection-commanding), [ui-controls-tooltips](https://learn.microsoft.com/en-us/windows/apps/design/controls/tooltips)

### KEY-15

On Windows and Linux every interactive control has an access key: Alt and a letter underlined in its words or its label, unique in the window, which operates the control at once (only focuses it when shared). Every menu and menu item has one, unique within its level. Access keys and shortcuts are separate things.

- **Windows:** None on OK, Cancel and Close (Enter and Escape serve them; a button that means OK or Cancel under other words does get one), links, tabs (Ctrl+Tab), a plain Help button (F1), an ellipsis-only browse button, controls without words, toolbar items, group titles (unless keys run short) or static text. Commit buttons are assigned first with the standard letters (Y, N, the n of Don't, A for Apply), then the first letter or an early, wide, distinctive one (w, m, capitals; x in Exit), avoiding i, l and letters with or beside descenders. About 20 at most per dialog, leaving room for translation. Underlines show while Alt is held, or always when the system asks; Alt alone shows and focuses a hidden menu bar.
- **macOS:** None: macOS has no access keys, and the words are drawn without the marker, as Kvit's menus already do (`MenuItem.Text` in `menu.go`).
- **Sources:**
  - Windows 7: [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [ctrl-check-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-check-boxes), [progress-bars](https://learn.microsoft.com/en-us/windows/win32/uxguide/progress-bars), [ctrl-list-views](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-views), [ctrl-group-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-group-boxes), [ctrl-text-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-text-boxes), [win-property-win](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-property-win), [ctrl-list-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-boxes), [ctrl-progressive-disclosure-controls](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-progressive-disclosure-controls), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations), [cmd-toolbars](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-toolbars), [inter-accessibility](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-accessibility), [ctrl-command-buttons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-command-buttons), [ctrl-tree-views](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-tree-views), [inter-keyboard](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-keyboard), [ctrl-links](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-links), [ctrl-sliders](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-sliders), [text-ui](https://learn.microsoft.com/en-us/windows/win32/uxguide/text-ui), [ctrl-drop](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-drop), [ctrl-radio-buttons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-radio-buttons), [cmd-menus](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-menus), [ctrl-command-links](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-command-links)

## Pointer

### PTR-1

Clicks mean what they mean everywhere: a primary click selects or activates when the button is released over the target, so moving off abandons it; a secondary click opens the context menu; the wheel scrolls. A double-click is told from two clicks by the system's double-click speed, a double-click where only single clicks make sense counts as one, and clicks made while the app is busy count once.

- **Windows:** Only a customisable toolbar has a context menu, opened on right mouse down; a status-bar area answers only to a single left click and opens its menu on press. Tray icon: acts on release; a left click shows the likeliest view (a flyout, the settings or the main window), a right click the menu with its default command in bold, a double click runs that default. Timeouts scale from the system's double-click speed.
- **macOS:** The status-item menu opens on any click (`Tray.OnClick` in `platform/tray.go`).
- **Sources:**
  - Apple: [pointing-devices](https://developer.apple.com/design/human-interface-guidelines/pointing-devices), [edit-menus](https://developer.apple.com/design/human-interface-guidelines/edit-menus)
  - Windows 7: [cmd-toolbars](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-toolbars), [winenv-notification](https://learn.microsoft.com/en-us/windows/win32/uxguide/winenv-notification), [inter-mouse](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-mouse), [inter-accessibility](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-accessibility), [ctrl-status-bars](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-status-bars), [ctrl-list-views](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-views)
  - Fluent: [ui-controls-buttons](https://learn.microsoft.com/en-us/windows/apps/design/controls/buttons), [basics-commanding-basics](https://learn.microsoft.com/en-us/windows/apps/design/basics/commanding-basics), [ui-controls-command-bar-flyout](https://learn.microsoft.com/en-us/windows/apps/design/controls/command-bar-flyout)

### PTR-2

The pointer shape says what will happen: arrow, I-beam over text, pointing hand over links, resize arrows over edges, not-allowed where a drop is refused. The pointer is never hidden, except in full-screen presentation, where it comes back as soon as the mouse moves.

- **Sources:**
  - Apple: [pointing-devices](https://developer.apple.com/design/human-interface-guidelines/pointing-devices), [drag-and-drop](https://developer.apple.com/design/human-interface-guidelines/drag-and-drop)
  - Windows 7: [inter-mouse](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-mouse), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations), [cmd-toolbars](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-toolbars), [vis-fonts](https://learn.microsoft.com/en-us/windows/win32/uxguide/vis-fonts)

### PTR-3

Support drag and drop where people will try it. Basic tasks never need a drag, double-click, right-click, modifier-click or hover: each has a visible command as well. Buttons that appear only while the pointer is over a row are a shortcut: the same commands are in the row's context menu, reachable by keyboard.

- **Sources:**
  - Apple: [drag-and-drop](https://developer.apple.com/design/human-interface-guidelines/drag-and-drop), [accessibility](https://developer.apple.com/design/human-interface-guidelines/accessibility), [split-views](https://developer.apple.com/design/human-interface-guidelines/split-views)
  - Windows 7: [inter-mouse](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-mouse), [inter-accessibility](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-accessibility)
  - Fluent: [ui-controls-listview-and-gridview](https://learn.microsoft.com/en-us/windows/apps/design/controls/listview-and-gridview), [ui-controls-collection-commanding](https://learn.microsoft.com/en-us/windows/apps/design/controls/collection-commanding), [basics-commanding-basics](https://learn.microsoft.com/en-us/windows/apps/design/basics/commanding-basics), [ui-controls-nested-ui](https://learn.microsoft.com/en-us/windows/apps/design/controls/nested-ui)

### PTR-4

A drop moves what is dragged when it stays in the app, within a container or into another one, such as a folder; a drop into another app copies. When unsure, take the outcome that loses nothing.

- **Sources:**
  - Apple: [drag-and-drop](https://developer.apple.com/design/human-interface-guidelines/drag-and-drop)

### PTR-5

While dragging, show what is dragged and how many, keep the pointer captured even outside the object, highlight only the target under the pointer that accepts it, and show a refused drop going back.

- **Sources:**
  - Apple: [drag-and-drop](https://developer.apple.com/design/human-interface-guidelines/drag-and-drop), [scroll-views](https://developer.apple.com/design/human-interface-guidelines/scroll-views)
  - Windows 7: [inter-mouse](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-mouse), [mess-error](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-error)

### PTR-6

After a drop, the dropped items are selected where they landed and the drop can be undone; a drop that cannot be undone asks first.

- **Sources:**
  - Apple: [drag-and-drop](https://developer.apple.com/design/human-interface-guidelines/drag-and-drop)
  - Windows 7: [mess-confirm](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-confirm)

### PTR-7

Several selected items drag as one; one press-and-drag both selects and drags; dragging from an inactive window leaves its selection alone.

- **Sources:**
  - Apple: [drag-and-drop](https://developer.apple.com/design/human-interface-guidelines/drag-and-drop)

### PTR-8

Fields accept typed, pasted and dropped input; a drop offers and takes the richest format both sides understand.

- **Sources:**
  - Apple: [entering-data](https://developer.apple.com/design/human-interface-guidelines/entering-data), [drag-and-drop](https://developer.apple.com/design/human-interface-guidelines/drag-and-drop)

### PTR-9

Clicking a column heading sorts by it and clicking again reverses; columns can be resized by dragging their dividers.

- **Sources:**
  - Apple: [lists-and-tables](https://developer.apple.com/design/human-interface-guidelines/lists-and-tables), [outline-views](https://developer.apple.com/design/human-interface-guidelines/outline-views), [column-views](https://developer.apple.com/design/human-interface-guidelines/column-views)
  - Windows 7: [ctrl-list-views](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-views)

### PTR-10

Only a node that has, or may have, children shows a disclosure triangle. Clicking it opens that node only; with the modifier it opens all below; a click on a selected name in an editable tree renames, a double click opens.

- **Sources:**
  - Apple: [outline-views](https://developer.apple.com/design/human-interface-guidelines/outline-views)
  - Windows 7: [ctrl-progressive-disclosure-controls](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-progressive-disclosure-controls)
  - Fluent: [ui-controls-tree-view](https://learn.microsoft.com/en-us/windows/apps/design/controls/tree-view)

### PTR-11

Controls that hide themselves come back when the pointer moves over their area.

- **Sources:**
  - Apple: [pointing-devices](https://developer.apple.com/design/human-interface-guidelines/pointing-devices), [going-full-screen](https://developer.apple.com/design/human-interface-guidelines/going-full-screen)

### PTR-12

Hovering over text that is cut short shows the whole text.

- **Sources:**
  - Apple: [entering-data](https://developer.apple.com/design/human-interface-guidelines/entering-data), [text-fields](https://developer.apple.com/design/human-interface-guidelines/text-fields), [typography](https://developer.apple.com/design/human-interface-guidelines/typography)
  - Windows 7: [ctrl-tooltips-and-infotips](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-tooltips-and-infotips), [text-ui](https://learn.microsoft.com/en-us/windows/win32/uxguide/text-ui)

### PTR-13

A click outside an open popover closes it and goes no further, except on a control that opens another popover, which opens in the same click; so that click never presses a button.

- **Sources:**
  - Apple: [popovers](https://developer.apple.com/design/human-interface-guidelines/popovers)
  - Fluent: [ui-controls-dialogs-and-flyouts-flyouts](https://learn.microsoft.com/en-us/windows/apps/design/controls/dialogs-and-flyouts/flyouts)

### PTR-14

The whole visible target is clickable, its symbol and its words alike, and it sits near where it is used; a button only the pointer uses (one shown on hover) is at least 20 by 20 px at 100 % scale; when marks are too small to hit, the whole plot is the target and moving across it reads values.

- **Sources:**
  - Apple: [charts](https://developer.apple.com/design/human-interface-guidelines/charts)
  - Windows 7: [ctrl-links](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-links), [inter-mouse](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-mouse)
  - Fluent: [app-settings-guidelines-for-app-settings](https://learn.microsoft.com/en-us/windows/apps/design/app-settings/guidelines-for-app-settings), [ui-controls-collection-commanding](https://learn.microsoft.com/en-us/windows/apps/design/controls/collection-commanding)

### PTR-15

In a list, table or tree that allows several, a click selects one item, Shift-click extends to a range and the toggle modifier adds or removes one item. A double-click selects the item and runs its default command, which is also on a button or in the context menu.

- **Windows:** Ctrl-click toggles; Shift and Ctrl select the same way with the right button; a Shift- or Ctrl-double-click adjusts the selection and runs the default on all of it. In a single-selection list Ctrl-click or Ctrl+Space clears the selection. The keyboard matches the pointer: Shift+arrow extends from the anchor, Ctrl+Space toggles the focused item, Ctrl+arrow moves focus without selecting (KEY-9). In text a double click selects a word and a triple click the paragraph.
- **macOS:** Command-click toggles.
- **Sources:**
  - Windows 7: [ctrl-list-views](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-views), [ctrl-list-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-boxes), [ctrl-tree-views](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-tree-views), [inter-mouse](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-mouse)
  - Fluent: [ui-controls-listview-and-gridview](https://learn.microsoft.com/en-us/windows/apps/design/controls/listview-and-gridview), [ui-controls-itemsview](https://learn.microsoft.com/en-us/windows/apps/design/controls/itemsview), [ui-controls-selection-modes](https://learn.microsoft.com/en-us/windows/apps/design/controls/selection-modes)

## Windows and dialogs

### WIN-1

Dialog buttons follow the platform's order and placement.

- **Windows:** Commit buttons form one right-aligned row at the bottom, even a lone button, never centred. Left to right: the main action, an optional second action (a neutral alternative, such as Try it), then the safe button (Cancel, Close or a specific negative) at the right end; a properties dialog adds Apply after Cancel. Help, where a dialog has one, is a link at the bottom of the content, above the buttons (HLP-6), and Tab reaches it after them (KEY-9).
- **macOS:** Default button at the trailing end, Cancel just before it (leading side of the pair).
- **Sources:**
  - Apple: [alerts](https://developer.apple.com/design/human-interface-guidelines/alerts)
  - Windows 7: [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [win-property-win](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-property-win), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations), [inter-keyboard](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-keyboard)
  - Fluent: [ui-controls-dialogs-and-flyouts-dialogs](https://learn.microsoft.com/en-us/windows/apps/design/controls/dialogs-and-flyouts/dialogs), [ui-controls-command-bar](https://learn.microsoft.com/en-us/windows/apps/design/controls/command-bar), [ui-controls-buttons](https://learn.microsoft.com/en-us/windows/apps/design/controls/buttons)

### WIN-2

An alert asks one question, with a specific title and at most three buttons; a routine or informational message that can recur offers a don't-show-again option, while an error or a necessary warning never does: if it seems to need one, it should not be shown.

- **Windows:** A dialog always has body text under its title (every dialog has a title). One or two buttons for a decision; a third only sparingly, its action clearly different from the safe one; further choices become checkboxes or radio buttons committed by one button. The suppression option is worded "Don't show this <item> again" (Don't show this reminder again), or "Don't show this message again" for a dialog in general.
- **macOS:** Explanatory text only when it adds something. The alert's suppression checkbox, "Do not show this message again" unless the app words it.
- **Sources:**
  - Apple: [alerts](https://developer.apple.com/design/human-interface-guidelines/alerts)
  - Windows 7: [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [mess-warn](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-warn), [mess-error](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-error), [mess-confirm](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-confirm), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations), [ctrl-check-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-check-boxes)
  - Fluent: [ui-controls-dialogs-and-flyouts-dialogs](https://learn.microsoft.com/en-us/windows/apps/design/controls/dialogs-and-flyouts/dialogs), [ui-controls-buttons](https://learn.microsoft.com/en-us/windows/apps/design/controls/buttons)

### WIN-3

Every dialog has a safe button that leaves without acting (Cancel, Close, or a specific one such as Not now), and a dialog with one button has only that one; Cancel is never the default; a sheet or step with a finishing button (Done on macOS, Close on Windows and Linux) also has Cancel or Back.

- **Sources:**
  - Apple: [alerts](https://developer.apple.com/design/human-interface-guidelines/alerts), [sheets](https://developer.apple.com/design/human-interface-guidelines/sheets)
  - Windows 7: [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box)
  - Fluent: [ui-controls-dialogs-and-flyouts-dialogs](https://learn.microsoft.com/en-us/windows/apps/design/controls/dialogs-and-flyouts/dialogs), [ui-controls-buttons](https://learn.microsoft.com/en-us/windows/apps/design/controls/buttons)

### WIN-4

Mark a confirming button as destructive only when the destruction is a side effect the reader may not expect; a deliberate Empty Trash or Overwrite is not marked.

- **Sources:**
  - Apple: [alerts](https://developer.apple.com/design/human-interface-guidelines/alerts)

### WIN-5

Use a modal dialog only for a short task that must be answered first; long work, tools used alongside the window and find-and-replace go in a window, a panel or a popover, and a little input an action needs before it runs may be asked in a popover beside its command.

- **Sources:**
  - Apple: [modality](https://developer.apple.com/design/human-interface-guidelines/modality), [sheets](https://developer.apple.com/design/human-interface-guidelines/sheets), [popovers](https://developer.apple.com/design/human-interface-guidelines/popovers)
  - Windows 7: [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations)
  - Fluent: [ui-controls-dialogs-and-flyouts-dialogs](https://learn.microsoft.com/en-us/windows/apps/design/controls/dialogs-and-flyouts/dialogs), [ui-controls-dialogs-and-flyouts-index](https://learn.microsoft.com/en-us/windows/apps/design/controls/dialogs-and-flyouts/), [basics-commanding-basics](https://learn.microsoft.com/en-us/windows/apps/design/basics/commanding-basics)

### WIN-6

A modal view has a title naming its task and an obvious way out inside it, with nothing else looking like the close control; the close control means Cancel or Close, never OK.

- **Windows:** Every dialog has the title bar's close symbol (Kvit draws it beside the title), never disabled except in a progress dialog that must finish to avoid losing data. A dialog with settings also has Cancel in its body, a modeless one Close. The title is the main instruction, a short statement of what to do or decide (a progress dialog's names the operation); it does not name the command, feature or program.
- **macOS:** No dialog, alert or sheet has a close symbol; the way out is Cancel or Escape.
- **Sources:**
  - Apple: [modality](https://developer.apple.com/design/human-interface-guidelines/modality)
  - Windows 7: [win-window-mgt](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-window-mgt), [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [mess-warn](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-warn), [progress-bars](https://learn.microsoft.com/en-us/windows/win32/uxguide/progress-bars), [exper-printing](https://learn.microsoft.com/en-us/windows/win32/uxguide/exper-printing)
  - Fluent: [ui-controls-dialogs-and-flyouts-dialogs](https://learn.microsoft.com/en-us/windows/apps/design/controls/dialogs-and-flyouts/dialogs)

### WIN-7

One modal at a time: close a dialog before opening another, except that an alert may sit over a dialog, and on Windows a helper dialog over its owner; at most one popover, none opened from inside another.

- **Windows:** A dialog may open a helper over itself (a chooser, a settings window it owns); the owner stays open underneath and the helper closes first.
- **macOS:** As stated.
- **Sources:**
  - Apple: [modality](https://developer.apple.com/design/human-interface-guidelines/modality), [sheets](https://developer.apple.com/design/human-interface-guidelines/sheets), [popovers](https://developer.apple.com/design/human-interface-guidelines/popovers)
  - Windows 7: [win-property-win](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-property-win), [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box)

### WIN-8

Cancel discards a dialog's or flow's input without asking; closing it would throw away significant effort, or by a route people may take for OK (the close control after many changes), first says so and offers to keep it.

- **Sources:**
  - Apple: [modality](https://developer.apple.com/design/human-interface-guidelines/modality), [progress-indicators](https://developer.apple.com/design/human-interface-guidelines/progress-indicators)
  - Windows 7: [mess-confirm](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-confirm), [win-wizards](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-wizards), [win-property-win](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-property-win)

### WIN-9

A dialog that belongs to one window blocks only that window and stays with it; the app's other windows stay usable, and bringing a window forward raises only it and the windows it owns, which restore with it.

- **Sources:**
  - Apple: [sheets](https://developer.apple.com/design/human-interface-guidelines/sheets)
  - Windows 7: [win-window-mgt](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-window-mgt)

### WIN-10

A popover closes on a click outside it, on Escape and when its window is resized, and the click that closes it does not reach the control under it except on a control that opens another popover, which opens in the same click; a single-choice popover closes when the choice is made; Cancel and a finishing button appear only when they clarify whether changes are kept; a tray icon's popup applies its settings at once; a popover never stands in for a tooltip or a context menu.

- **Windows:** A popover with commit and Cancel buttons discards its changes on a click outside; one without them keeps what was entered. The finishing button is Close.
- **macOS:** A click outside keeps what was entered. The finishing button is Done.
- **Sources:**
  - Apple: [popovers](https://developer.apple.com/design/human-interface-guidelines/popovers)
  - Windows 7: [winenv-notification](https://learn.microsoft.com/en-us/windows/win32/uxguide/winenv-notification)
  - Fluent: [ui-controls-color-picker](https://learn.microsoft.com/en-us/windows/apps/design/controls/color-picker), [ui-controls-dialogs-and-flyouts-index](https://learn.microsoft.com/en-us/windows/apps/design/controls/dialogs-and-flyouts/), [ui-controls-command-bar](https://learn.microsoft.com/en-us/windows/apps/design/controls/command-bar), [basics-commanding-basics](https://learn.microsoft.com/en-us/windows/apps/design/basics/commanding-basics), [ui-controls-command-bar-flyout](https://learn.microsoft.com/en-us/windows/apps/design/controls/command-bar-flyout), [ui-controls-dialogs-and-flyouts-flyouts](https://learn.microsoft.com/en-us/windows/apps/design/controls/dialogs-and-flyouts/flyouts)

### WIN-11

Every main window can be resized, moved and minimised in the system's frame, which shows whether it is active and holds no app controls: Back, the sidebar toggle, search and tabs sit in the window's own header below it. It opens at a size that shows its typical content, has a minimum size where its content stops working (Kvit's floor is Px(880) by Px(600); the Windows 7 800×600 floor is not followed), drops optional parts below that rather than squeezing them, and its layout works at every size above it.

- **Windows:** Every resizable window can be maximised and restored, to its largest useful size when it gains nothing from more; its default layout aims at 1024×768.
- **macOS:** Zoom and the system's full-screen mode (WIN-15).
- **Sources:**
  - Apple: [designing-for-macos](https://developer.apple.com/design/human-interface-guidelines/designing-for-macos), [windows](https://developer.apple.com/design/human-interface-guidelines/windows), [layout](https://developer.apple.com/design/human-interface-guidelines/layout)
  - Windows 7: [vis-layout](https://learn.microsoft.com/en-us/windows/win32/uxguide/vis-layout), [win-window-mgt](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-window-mgt), [win-window-frames](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-window-frames), [cmd-toolbars](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-toolbars), [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [ctrl-list-views](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-views), [win-wizards](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-wizards), [ctrl-list-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-boxes), [ctrl-tree-views](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-tree-views)
  - Fluent: [ui-controls-navigationview](https://learn.microsoft.com/en-us/windows/apps/design/controls/navigationview), [basics-titlebar-design](https://learn.microsoft.com/en-us/windows/apps/design/basics/titlebar-design), [ui-controls-tab-view](https://learn.microsoft.com/en-us/windows/apps/design/controls/tab-view), [layout-responsive-design](https://learn.microsoft.com/en-us/windows/apps/design/layout/responsive-design), [ui-controls-title-bar](https://learn.microsoft.com/en-us/windows/apps/design/controls/title-bar), [basics-app-silhouette](https://learn.microsoft.com/en-us/windows/apps/design/basics/app-silhouette)

### WIN-12

A window's title names its content and tells it apart from the app's other windows; a new document is Untitled until named.

- **Windows:** A document window: "document name - program name", with an asterisk before the name while it has unsaved changes (*Report - Ledger, WIN-20); another main window: the program name; a dialog: its main instruction (WIN-6); a properties window "<name> Properties" ("<first>, … Properties", or Selection Properties, for several). A window on the taskbar puts what tells it apart first (66% Complete, 3 Reminders). A window that shows its name prominently inside may hide the caption, but still sets the title.
- **macOS:** The document or place, without the app's name.
- **Sources:**
  - Apple: [toolbars](https://developer.apple.com/design/human-interface-guidelines/toolbars), [file-management](https://developer.apple.com/design/human-interface-guidelines/file-management)
  - Windows 7: [cmd-toolbars](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-toolbars), [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [progress-bars](https://learn.microsoft.com/en-us/windows/win32/uxguide/progress-bars), [win-property-win](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-property-win), [text-ui](https://learn.microsoft.com/en-us/windows/win32/uxguide/text-ui), [inter-accessibility](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-accessibility)
  - Fluent: [ui-controls-title-bar](https://learn.microsoft.com/en-us/windows/apps/design/controls/title-bar)

### WIN-13

Open a new window only when seeing two things at once helps; offer Open in New Window where that is useful.

- **Sources:**
  - Apple: [windows](https://developer.apple.com/design/human-interface-guidelines/windows)

### WIN-14

Bring back the windows, their sizes, positions, views, scroll positions, expanded tree nodes and the last settings pane when the app starts again.

- **Sources:**
  - Apple: [launching](https://developer.apple.com/design/human-interface-guidelines/launching), [multitasking](https://developer.apple.com/design/human-interface-guidelines/multitasking), [outline-views](https://developer.apple.com/design/human-interface-guidelines/outline-views), [settings](https://developer.apple.com/design/human-interface-guidelines/settings)
  - Windows 7: [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [ctrl-list-views](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-views), [ctrl-tabs](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-tabs), [win-property-win](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-property-win), [ctrl-progressive-disclosure-controls](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-progressive-disclosure-controls), [win-window-mgt](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-window-mgt), [cmd-toolbars](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-toolbars), [ctrl-tree-views](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-tree-views)

### WIN-15

Offer full screen where people view, present or work in depth; it starts and ends only on the reader's request, never changes the display mode, and keeps the task's controls one pointer move away.

- **Windows:** Full screen is a toggle in View (and on a toolbar) shown checked while on; F11 enters and leaves it, and Esc also leaves when it has no other use. A window that gains nothing from full screen only maximises.
- **macOS:** The system's full-screen mode, Ctrl-Cmd-F.
- **Sources:**
  - Apple: [going-full-screen](https://developer.apple.com/design/human-interface-guidelines/going-full-screen), [the-menu-bar](https://developer.apple.com/design/human-interface-guidelines/the-menu-bar), [layout](https://developer.apple.com/design/human-interface-guidelines/layout)
  - Windows 7: [win-window-frames](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-window-frames), [exper-first-exper](https://learn.microsoft.com/en-us/windows/win32/uxguide/exper-first-exper)

### WIN-16

Settings hold app-wide options people seldom change, and every app setting can be reached from them; everyday commands stay in the working view, options for one view live in that view and options for one document in the File menu; settings that are complex or break things when wrong offer Restore defaults.

- **Windows:** Settings (never Options or Preferences) opens in the app's window rather than in a dialog, in place of the sidebar and the body: at the left a list of pages, in groups, under a search field and over the way back, and at the right the page chosen, under its name. The list, the search and the way back are Kvit's own choice, the same in every app; Fluent's guideline asks only for a page in the window. Each change applies at once, with no OK, Cancel or Apply (WIN-23). Its command is the last item of the navigation sidebar, below footer items such as Help; or the last item of the toolbar's More menu, or on the toolbar; with a menu bar and no sidebar, the last item of Tools. About is its last page (CMD-3). There is no separate Customize command; an object's attributes are its Properties (WIN-17). Every option of a tray app not on its tray menu is in Settings, including Display icon in notification area.
- **macOS:** Settings… in the app menu opens them in the app's window, arranged as on Windows, changes taking effect at once. This is Kvit's own choice, so that an app's settings are the same on every system and can be searched; Apple's guideline asks for a window with a toolbar of panes. An app that has not moved to this yet keeps such a window (`SettingsWindow`): it is as tall as the pane shown and never taller than the screen's usable area, and a longer pane scrolls under the toolbar, which stays in place.
- **Sources:**
  - Apple: [settings](https://developer.apple.com/design/human-interface-guidelines/settings), [the-menu-bar](https://developer.apple.com/design/human-interface-guidelines/the-menu-bar)
  - Windows 7: [win-property-win](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-property-win), [winenv-notification](https://learn.microsoft.com/en-us/windows/win32/uxguide/winenv-notification), [cmd-toolbars](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-toolbars), [ctrl-command-buttons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-command-buttons), [cmd-menus](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-menus)
  - Fluent: [ui-controls-navigationview](https://learn.microsoft.com/en-us/windows/apps/design/controls/navigationview), [app-settings-guidelines-for-app-settings](https://learn.microsoft.com/en-us/windows/apps/design/app-settings/guidelines-for-app-settings), [ui-controls-forms](https://learn.microsoft.com/en-us/windows/apps/design/controls/forms)

### WIN-17

An inspector that follows the selection is a pane or panel with direct-adjustment controls that apply at once; panels are small, never cover what they adjust, and come and go with the app; an object's own properties window holds mostly its settings, shows its name first, and for a container shows the container's own properties.

- **Windows:** The inspector pane is titled Properties; an object's properties window is modeless; a modeless tool window may dock into the main window.
- **macOS:** An inspector panel or pane.
- **Sources:**
  - Apple: [panels](https://developer.apple.com/design/human-interface-guidelines/panels)
  - Windows 7: [win-property-win](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-property-win), [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box)

### WIN-18

Open and save files through the system's dialogs, which bring name, folder, format and search; start in a sensible folder.

- **Sources:**
  - Apple: [file-management](https://developer.apple.com/design/human-interface-guidelines/file-management), [searching](https://developer.apple.com/design/human-interface-guidelines/searching), [the-menu-bar](https://developer.apple.com/design/human-interface-guidelines/the-menu-bar)
  - Windows 7: [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box)

### WIN-19

Save notes automatically. If a save commits a ledger, give Save its standard shortcut. Before closing a window or quitting with unsaved changes, offer Save, Don't save and Cancel. Cancel leaves the window open.

- **Sources:**
  - Apple: [file-management](https://developer.apple.com/design/human-interface-guidelines/file-management), [the-menu-bar](https://developer.apple.com/design/human-interface-guidelines/the-menu-bar), [multitasking](https://developer.apple.com/design/human-interface-guidelines/multitasking)
  - Windows 7: [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [mess-confirm](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-confirm)
  - Fluent: [ui-controls-buttons](https://learn.microsoft.com/en-us/windows/apps/design/controls/buttons), [basics-commanding-basics](https://learn.microsoft.com/en-us/windows/apps/design/basics/commanding-basics)

### WIN-20

Mark a document with unsaved changes through `Window.SetEdited`, and clear the mark when saved.

- **Windows:** An asterisk before the document name in the window title (*Report - Ledger).
- **macOS:** The system's dot in the close button.
- **Sources:**
  - Apple: [file-management](https://developer.apple.com/design/human-interface-guidelines/file-management)

### WIN-22

A guided flow can always be skipped, cancelled or left, and started again; Back returns to the page last viewed, stays available unless repeating a step would cause harm, never closes the flow and keeps everything entered; moving forward never needs Back, and going Back after committing lets the reader review, committing again only if something changed.

- **Sources:**
  - Apple: [design-principles](https://developer.apple.com/design/human-interface-guidelines/design-principles), [sheets](https://developer.apple.com/design/human-interface-guidelines/sheets), [onboarding](https://developer.apple.com/design/human-interface-guidelines/onboarding)
  - Windows 7: [win-wizards](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-wizards), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations)

### WIN-23

The confirming button applies the dialog's changes, does its task and closes; Cancel, Escape and the close control discard every change, nested dialogs' included, and leave no trace; settings, a modeless window and an inspector apply each change at once and have no OK or Cancel (a modeless window has Close); Apply is left out, not disabled, wherever the platform form does not give it.

- **Windows:** OK, Cancel and Apply remain only for a properties dialog of one object, Apply enabled once something changed so the changes can be seen before closing. A properties dialog opened from another keeps its changes on OK but they take effect only when the owner is confirmed, and the owner's Cancel undoes them. A dialog of input, progress and results pages offers Cancel on the first two and Close on the last.
- **macOS:** Settings and inspectors apply each change at once; there is no Apply.
- **Sources:**
  - Windows 7: [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [win-property-win](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-property-win), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations), [text-ui](https://learn.microsoft.com/en-us/windows/win32/uxguide/text-ui)
  - Fluent: [app-settings-guidelines-for-app-settings](https://learn.microsoft.com/en-us/windows/apps/design/app-settings/guidelines-for-app-settings), [ui-controls-forms](https://learn.microsoft.com/en-us/windows/apps/design/controls/forms)

### WIN-24

Use a guided flow only for one task whose steps must come in order and that a dialog, a pane or a single page cannot carry. Keep only pages that ask for real decisions (no welcome page), branch little, put the steps on pages and only helpers such as choosers in dialogs, commit once on a page whose button names the task, and show a summary only for risky or complex input and a follow-up only for likely next tasks. One input step with progress and results is a dialog of up to three pages without Back and Next; a one-page flow is a dialog.

- **Sources:**
  - Windows 7: [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [win-wizards](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-wizards), [win-property-win](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-property-win), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations)

### WIN-25

A window or dialog opens wholly on screen, inside the area the taskbar or Dock leaves, shrunk to fit a smaller screen: a dialog centred over its owner and always above it, a window opened from an object or the tray next to it without covering it, a new main window cascaded from the top leading corner. A window that appears unasked opens away from the pointer and takes no keyboard focus, and no window stays always on top.

- **Windows:** A window needing attention flashes its taskbar button three times and stays highlighted, with no sound; a progress window goes to the bottom trailing corner; a stand-alone utility opens centred; a saved position that no longer fits uses the last monitor, shrunk and shifted, else the default placement.
- **macOS:** The system places windows and draws attention through the Dock icon.
- **Sources:**
  - Windows 7: [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [vis-layout](https://learn.microsoft.com/en-us/windows/win32/uxguide/vis-layout), [win-window-mgt](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-window-mgt), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations), [inter-accessibility](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-accessibility), [inter-keyboard](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-keyboard), [winenv-notification](https://learn.microsoft.com/en-us/windows/win32/uxguide/winenv-notification)

## Messages

### MSG-1

Show a message only when the reader will act on it or must know it now; otherwise fix the problem silently, give the nearest result, or write it to a log. Background work the reader did not start needs no message. What is shown goes where its urgency puts it: inline, then a notice, then a dialog, escalating only as a condition becomes urgent, once per condition; information shown every few minutes gets its own place in the window. A notice (an in-window bar) carries long-lived app-wide status without interrupting: it takes its own space and covers nothing, has at most one action, closes when its condition is resolved or by the reader (no close control while it must stay until resolved), is never shown and withdrawn in rapid turns, and is announced to screen readers when it appears. A notice never confirms an action that changed nothing; success the reader just caused is a toast, and a success notice is only for background work that ended while the reader was elsewhere. Messages make no sound unless the reader must respond at once.

- **Windows:** A dialog that needs attention while the app is in the background flashes the app's taskbar button three times and leaves it highlighted, without taking focus or making a sound.
- **macOS:** A background app bounces its Dock icon once for a dialog that needs attention (critical: until the app is active).
- **Sources:**
  - Apple: [alerts](https://developer.apple.com/design/human-interface-guidelines/alerts), [feedback](https://developer.apple.com/design/human-interface-guidelines/feedback), [writing](https://developer.apple.com/design/human-interface-guidelines/writing), [popovers](https://developer.apple.com/design/human-interface-guidelines/popovers), [design-principles](https://developer.apple.com/design/human-interface-guidelines/design-principles)
  - Windows 7: [mess-notif](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-notif), [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [mess-warn](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-warn), [mess-error](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-error), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations), [winenv-notification](https://learn.microsoft.com/en-us/windows/win32/uxguide/winenv-notification), [ctrl-balloons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-balloons)
  - Fluent: [ui-controls-infobar](https://learn.microsoft.com/en-us/windows/apps/design/controls/infobar), [ui-controls-dialogs-and-flyouts-index](https://learn.microsoft.com/en-us/windows/apps/design/controls/dialogs-and-flyouts/), [ui-controls-progress-controls](https://learn.microsoft.com/en-us/windows/apps/design/controls/progress-controls), [basics-commanding-basics](https://learn.microsoft.com/en-us/windows/apps/design/basics/commanding-basics), [ui-controls-forms](https://learn.microsoft.com/en-us/windows/apps/design/controls/forms)

### MSG-2

Show no dialog when the app starts; news found at start goes in the window.

- **Sources:**
  - Apple: [alerts](https://developer.apple.com/design/human-interface-guidelines/alerts), [onboarding](https://developer.apple.com/design/human-interface-guidelines/onboarding)

### MSG-3

Do not ask before an action that can be undone, is frequent, or whose loss is the obvious point; take the likely safe choice and make it easy to reverse. Ask only when going on needs a choice with no good default, the consequences may be unknown to the reader, the action is probably a mistake in its context, or it is a rare action that loses data for good, has security consequences, spends money (unless the reader has turned that confirmation off), or commits the reader, such as submitting a sign-up. A confirmation people always answer the same way is removed, not given a hide option; it never teaches or promotes.

- **Sources:**
  - Apple: [alerts](https://developer.apple.com/design/human-interface-guidelines/alerts), [feedback](https://developer.apple.com/design/human-interface-guidelines/feedback), [edit-menus](https://developer.apple.com/design/human-interface-guidelines/edit-menus), [drag-and-drop](https://developer.apple.com/design/human-interface-guidelines/drag-and-drop)
  - Windows 7: [mess-confirm](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-confirm), [win-property-win](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-property-win), [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [mess-warn](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-warn), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations)
  - Fluent: [ui-controls-dialogs-and-flyouts-index](https://learn.microsoft.com/en-us/windows/apps/design/controls/dialogs-and-flyouts/), [basics-commanding-basics](https://learn.microsoft.com/en-us/windows/apps/design/basics/commanding-basics), [ui-controls-selection-modes](https://learn.microsoft.com/en-us/windows/apps/design/controls/selection-modes)

### MSG-4

A message's title (its main instruction) says what happened, or asks the one question, specifically, in at most two lines; never a bare Error or a code; calm, and never making the reader the subject of a mistake. Every dialog has a title on every system, and no caption names the command, feature or program. Problem messages are worded to suit every system ("Couldn't save the file"), never with "we". An error code appears only when the message cannot be specific or the code helps a search, in the details, as "Error code: 0x80070005".

- **Sources:**
  - Apple: [alerts](https://developer.apple.com/design/human-interface-guidelines/alerts)
  - Windows 7: [mess-error](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-error), [mess-confirm](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-confirm), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations), [mess-warn](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-warn), [mess-notif](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-notif), [ctrl-balloons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-balloons)
  - Fluent: [ui-controls-dialogs-and-flyouts-dialogs](https://learn.microsoft.com/en-us/windows/apps/design/controls/dialogs-and-flyouts/dialogs)

### MSG-5

Explanatory text adds what the title does not: for a problem, the likely cause, what happens next, and what the reader can do, in two or three steps at most (longer procedures go to help); for a warning, also what happens if nothing is done; for a question, what is needed to choose each answer. Say only what is likely true, and plainly say when the cause is unknown. One message per detectable cause. Never tell the reader to contact support, and an administrator only when only one can fix it. Name a file by its short name in the title and give the full path here. A details disclosure only when it reveals something new. The text does not describe the buttons; when it must name one, it uses the button's exact words.

- **Sources:**
  - Apple: [alerts](https://developer.apple.com/design/human-interface-guidelines/alerts)
  - Windows 7: [mess-warn](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-warn), [mess-error](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-error), [mess-confirm](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-confirm), [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [mess-notif](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-notif), [text-ui](https://learn.microsoft.com/en-us/windows/win32/uxguide/text-ui), [ctrl-balloons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-balloons)
  - Fluent: [ui-controls-dialogs-and-flyouts-dialogs](https://learn.microsoft.com/en-us/windows/apps/design/controls/dialogs-and-flyouts/dialogs), [style-writing-style](https://learn.microsoft.com/en-us/windows/apps/design/style/writing-style)

### MSG-6

Report an input problem next to its cause, saying how to put it right: a character or length problem as it is typed, a problem with the whole value (including a required field left empty) when the field is left, one message at a time, at the field only when that field alone is the cause. Warn as it happens of a probably unintended state, such as Caps Lock on in a password field or typing past the length limit. Problems found when a form is submitted are marked at each field in error, in words, and the form stays open to be corrected and submitted again; a problem tied to no field (a lost connection) gets its own message, never a dialog for a field's problem; a guided flow that cannot finish ends on a page saying why and what to do.

- **Sources:**
  - Apple: [writing](https://developer.apple.com/design/human-interface-guidelines/writing), [entering-data](https://developer.apple.com/design/human-interface-guidelines/entering-data), [text-fields](https://developer.apple.com/design/human-interface-guidelines/text-fields), [feedback](https://developer.apple.com/design/human-interface-guidelines/feedback), [progress-indicators](https://developer.apple.com/design/human-interface-guidelines/progress-indicators)
  - Windows 7: [progress-bars](https://learn.microsoft.com/en-us/windows/win32/uxguide/progress-bars), [mess-error](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-error), [ctrl-text-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-text-boxes), [ctrl-balloons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-balloons), [win-wizards](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-wizards), [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [mess-warn](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-warn), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations), [winenv-help](https://learn.microsoft.com/en-us/windows/win32/uxguide/winenv-help)
  - Fluent: [ui-controls-dialogs-and-flyouts-dialogs](https://learn.microsoft.com/en-us/windows/apps/design/controls/dialogs-and-flyouts/dialogs), [ui-controls-text-box](https://learn.microsoft.com/en-us/windows/apps/design/controls/text-box), [ui-controls-forms](https://learn.microsoft.com/en-us/windows/apps/design/controls/forms)

### MSG-7

Confirm success only for significant tasks, by a toast when the reader just caused it; report ordinary actions only when they fail. Background work longer than about two minutes whose end matters more than its progress reports its end by a notification, and a guided flow ends on a completion page. A completion sound only for rare, important work long enough for people to walk away.

- **Windows:** Windows may give on-demand success feedback through a tray icon shown only while the work runs (MSG-17).
- **Sources:**
  - Apple: [feedback](https://developer.apple.com/design/human-interface-guidelines/feedback), [multitasking](https://developer.apple.com/design/human-interface-guidelines/multitasking)
  - Windows 7: [mess-notif](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-notif), [progress-bars](https://learn.microsoft.com/en-us/windows/win32/uxguide/progress-bars), [win-wizards](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-wizards), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations), [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box)
  - Fluent: [ui-controls-progress-controls](https://learn.microsoft.com/en-us/windows/apps/design/controls/progress-controls), [basics-commanding-basics](https://learn.microsoft.com/en-us/windows/apps/design/basics/commanding-basics)

### MSG-8

Nothing the reader needs closes itself on a timer: a toast closes after 4 s only when it acknowledges something nothing later needs, and a field's message stays until the value is fixed. Tooltip timing comes from the system where it has a setting (Windows), Kvit's own formula elsewhere; a tooltip is never the only place a control's meaning lives (HLP-1).

- **Sources:**
  - Apple: [accessibility](https://developer.apple.com/design/human-interface-guidelines/accessibility)
  - Windows 7: [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [ctrl-tooltips-and-infotips](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-tooltips-and-infotips), [mess-error](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-error), [ctrl-balloons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-balloons)
  - Fluent: [ui-controls-infobar](https://learn.microsoft.com/en-us/windows/apps/design/controls/infobar)

### MSG-9

An empty view says what would be there and gives the action that fills it; it is never the only place for information needed later.

- **Sources:**
  - Apple: [writing](https://developer.apple.com/design/human-interface-guidelines/writing)
  - Windows 7: [ctrl-list-views](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-views), [ctrl-tree-views](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-tree-views)

### MSG-10

A desktop notification is for something that happened in the background, not the result of what the reader just did: one fact, once, silently, never private data, never continuously changing information such as progress, never an advertisement on any system, and none while the app's window is in front. Notify only what may change what the reader does. The one exception is an urgent notification (MSG-12): it has a sound, stays on the screen until the reader closes it, and comes even while the app's window is in front, since a window in front does not say that anybody is at the screen. Assume that any notification may go unseen: nothing, first-run information included, depends on it, and what must not be ignored is not left to a notification alone. An urgent one is shown in the app's window as well, because the reader's own settings can hold it back.

- **Windows:** An ignorable failure of background work unrelated to the current task (a sync that failed) may be an action-failure notification with the error symbol, and a problem that matters while other programs are in use is shown on the tray icon (MSG-17). Windows holds notifications back for a new system's first hours.
- **macOS:** No errors in notifications; a failure is shown in the window and, if needed, as a badge (MSG-14).
- **Sources:**
  - Apple: [notifications](https://developer.apple.com/design/human-interface-guidelines/notifications)
  - Windows 7: [mess-error](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-error), [exper-first-exper](https://learn.microsoft.com/en-us/windows/win32/uxguide/exper-first-exper), [vis-std-icons](https://learn.microsoft.com/en-us/windows/win32/uxguide/vis-std-icons), [mess-notif](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-notif), [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations)

### MSG-11

A notification's title is short and specific without the app's name; the body is complete sentences; the system shortens it, not the app.

A notification gets a picture when the picture shows what it is about: the one the app's own window shows for that account, project or person, so the reader recognises it at a glance. It is never the app's icon, which the system shows already, and never decoration. The words name the subject too, since a picture is not read aloud and some systems leave it out. The picture is readable on a light and on a dark notification, as a symbol on a filled disc is.

- **Windows:** Title in sentence case, within 48 English characters (Windows cuts it at 63) and a body within 200 (cut at 255), so translations fit. A picture takes the place of Windows' symbol, so a notification of a failure or a problem is shown without one and keeps the error or warning symbol, which kvit-ui sees to; any other is better with a picture than with the information symbol, which says nothing.
- **macOS:** Title in title case.
- **Sources:**
  - Apple: [notifications](https://developer.apple.com/design/human-interface-guidelines/notifications)
  - Fluent: [app-notifications-content](https://learn.microsoft.com/en-us/windows/apps/develop/notifications/app-notifications/app-notifications-content)
  - Windows 7: [mess-notif](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-notif), [inter-accessibility](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-accessibility)

### MSG-12

Give each notification the kind and urgency that match what happened, and the timing that goes with it: success, failure and information once, when the work ends, and dropped if it cannot be shown then; a problem the reader must solve when it starts, then at most daily, withdrawn once fixed; an optional task at most once a day, three times in all. Hold back a failure that may fix itself within seconds, and avoid the burst at logon. People choose which kinds they get. Never advertise features or offers in a notification, on any system.

A notification is urgent only when the reader must act by a set time and something is lost if they do not, such as a run that will be skipped unless it starts by 12:15. It says the time and what is lost. A failure, a problem without a time, or news that merely matters is not urgent and stays silent. The app withdraws an urgent notification as soon as it no longer applies, because the reader has acted or the time has passed: nothing else takes it off the screen. Any other notification of a problem goes by itself, and is still withdrawn once the problem is solved, for the desktop's list of past notifications.

- **Windows:** Informational (FYI) notifications stay off until the reader turns them on, from the tray icon's menu. An urgent notification is a toast of the "reminder" kind, which Windows keeps on the screen; the reader can turn off these toasts, their sound, or reminders during Do Not Disturb in Windows' notification settings.
- **macOS:** An urgent notification has a sound; whether it stays is the reader's choice in System Settings (Alerts stay, Banners go).
- **Sources:**
  - Apple: [managing-notifications](https://developer.apple.com/design/human-interface-guidelines/managing-notifications)
  - Windows 7: [exper-first-exper](https://learn.microsoft.com/en-us/windows/win32/uxguide/exper-first-exper), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations), [mess-notif](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-notif), [winenv-notification](https://learn.microsoft.com/en-us/windows/win32/uxguide/winenv-notification)

### MSG-13

Clicking a notification opens the window where the reader acts or reads more, and shows more than the notification said. Notification buttons, where the platform has them, offer quick common tasks, never Open, and avoid destructive ones.

- **Windows:** No buttons: the notification is clicked as a whole and opens a window for the action, never performing it; a clickable one ends its body with "Click to <do something>." or "Click for more information." An urgent notification (MSG-12) has Windows' own Dismiss button, since Windows keeps a toast on the screen only when it has a button.
- **macOS:** Buttons for quick tasks may act without opening the app.
- **Sources:**
  - Apple: [notifications](https://developer.apple.com/design/human-interface-guidelines/notifications)
  - Windows 7: [mess-notif](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-notif)

### MSG-14

A badge on the app's icon counts only unread items, falls as they are read, and its news is also in the window. Inside the window a badge on a control (a sidebar item, a tab, a button) draws attention there without interrupting: a count of items needing attention, or a dot or symbol for new or changed status. It is announced by the control it sits on, has a stated rule for when it appears and goes, and clears when seen. Never a badge for a critical error or anything needing action now (a dialog), for an alert that cannot be dismissed (a notice), or as a plain symbol. One kind of badge throughout a sidebar; a collapsed parent item shows the sum of its children's counts.

- **Sources:**
  - Apple: [notifications](https://developer.apple.com/design/human-interface-guidelines/notifications)
  - Fluent: [ui-controls-info-badge](https://learn.microsoft.com/en-us/windows/apps/design/controls/info-badge)

### MSG-15

Ask for access to private data at the first use that needs it, saying why; do not ask for what the app can find itself.

- **Sources:**
  - Apple: [design-principles](https://developer.apple.com/design/human-interface-guidelines/design-principles), [entering-data](https://developer.apple.com/design/human-interface-guidelines/entering-data)
  - Windows 7: [exper-first-exper](https://learn.microsoft.com/en-us/windows/win32/uxguide/exper-first-exper)

### MSG-16

Choose a message's type by what the reader must do: an error for a problem that has happened and blocks them, a warning for a condition that may cause trouble later and lets them go on, information otherwise; success the reader just caused is a toast, and an in-window notice is a success only for background work that ended while the reader was elsewhere. Its symbol and words agree with that type: never an error softened into a warning, a question with the warning symbol only when its answer risks losing data, money, access or much time, no symbol on routine questions, minor input problems or ordinary information. An error shown in place beside a field does carry the error symbol so it is not overlooked; a minor problem at the end of a flow is one more task, without error words.

- **Windows:** A notification's symbol follows its kind: error for an action failure, warning for a system event, the subject's own symbol otherwise, never the information symbol (MSG-10).
- **Sources:**
  - Windows 7: [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [mess-warn](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-warn), [mess-error](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-error), [mess-confirm](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-confirm), [win-wizards](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-wizards), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations), [vis-std-icons](https://learn.microsoft.com/en-us/windows/win32/uxguide/vis-std-icons), [mess-notif](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-notif), [ctrl-balloons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-balloons)
  - Fluent: [ui-controls-infobar](https://learn.microsoft.com/en-us/windows/apps/design/controls/infobar)

### MSG-17

A tray icon (notification area on Windows and Linux, menu bar extra on macOS) is for what has no window, or status that matters while people work in other programs. An app has at most one; it shows only while it has something to show (a running task or event, a notification's source, or a background feature people turned on) and goes when that ends, unless the reader keeps it. Status shows on the icon by a variation or one standard overlay and in its tooltip, changing calmly, never animated for ongoing activity, never drawn disabled. An app with a window shows its own status in the window.

- **Windows:** On Windows notifications come from the tray icon, so an app with no permanent icon shows one only for the task or event behind its notification.
- **macOS:** A menu bar extra only for a feature people use when the app is not in front; people can remove it; notifications come from the app, not the extra.
- **Sources:**
  - Windows 7: [ctrl-tooltips-and-infotips](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-tooltips-and-infotips), [mess-notif](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-notif), [winenv-notification](https://learn.microsoft.com/en-us/windows/win32/uxguide/winenv-notification), [ctrl-status-bars](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-status-bars)

## Controls

### CTL-1

One primary button per view, for the action the view is for; alternatives offered together are the same size and differ only in style.

- **Sources:**
  - Apple: [buttons](https://developer.apple.com/design/human-interface-guidelines/buttons)

### CTL-2

Choose the control by the choice: a checkbox for one on/off option whose off state is obvious, or for picking several; radio buttons (stacked) for one of two to five options worth the space, a select beyond that or to play a choice down; segmented for two to five short options. A single on/off choice is one checkbox or switch, never two radio buttons and never a slider; a three-valued choice is a radio group, never a checkbox's mixed state. Evenly spaced steps of a range, four or more, are a slider; fewer are radio buttons. Values from data, numbers and choices changed often while working go in a list, select or number field, not radio buttons or checkboxes. A group holds at most ten checkboxes; when at least one must be ticked, an error says so.

- **Windows:** An on/off setting that applies at once is a switch, never a checkbox; a checkbox is for a choice committed later with its form (OK, Next, Submit), or for picking several. A toggle button only where a button fits, such as a toolbar's Bold.
- **macOS:** A switch is for a setting with large scope that acts at once; otherwise an on/off option is a checkbox.
- **Sources:**
  - Apple: [toggles](https://developer.apple.com/design/human-interface-guidelines/toggles), [pop-up-buttons](https://developer.apple.com/design/human-interface-guidelines/pop-up-buttons), [pickers](https://developer.apple.com/design/human-interface-guidelines/pickers), [pull-down-buttons](https://developer.apple.com/design/human-interface-guidelines/pull-down-buttons)
  - Windows 7: [ctrl-check-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-check-boxes), [ctrl-radio-buttons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-radio-buttons), [ctrl-list-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-boxes), [ctrl-drop](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-drop), [ctrl-spin-controls](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-spin-controls), [ctrl-list-views](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-views), [how-to-design-desktop-ux](https://learn.microsoft.com/en-us/windows/win32/uxguide/how-to-design-desktop-ux), [ctrl-tabs](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-tabs), [ctrl-command-buttons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-command-buttons), [ctrl-sliders](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-sliders)
  - Fluent: [ui-controls-checkbox](https://learn.microsoft.com/en-us/windows/apps/design/controls/checkbox), [app-settings-guidelines-for-app-settings](https://learn.microsoft.com/en-us/windows/apps/design/app-settings/guidelines-for-app-settings), [ui-controls-buttons](https://learn.microsoft.com/en-us/windows/apps/design/controls/buttons), [ui-controls-toggles](https://learn.microsoft.com/en-us/windows/apps/design/controls/toggles), [ui-controls-combo-box](https://learn.microsoft.com/en-us/windows/apps/design/controls/combo-box), [ui-controls-slider](https://learn.microsoft.com/en-us/windows/apps/design/controls/slider), [ui-controls-radio-button](https://learn.microsoft.com/en-us/windows/apps/design/controls/radio-button), [ui-controls-forms](https://learn.microsoft.com/en-us/windows/apps/design/controls/forms), [ui-controls-text-controls](https://learn.microsoft.com/en-us/windows/apps/design/controls/text-controls)

### CTL-3

A segmented control either selects or acts, never both; its segments are all text or all symbols, equal in width, five to seven at most, each with a tooltip when symbols.

- **Sources:**
  - Apple: [segmented-controls](https://developer.apple.com/design/human-interface-guidelines/segmented-controls)

### CTL-4

A choice starts on its safest value, or where safety is not at stake on the one most people want, and shows the value in effect, never a recommended one that is not. Options go in a logical order (related together, the default and the common first), alphabetical only from about twelve; All and None come first, and an explicit (None) replaces a blank item. A select holds values, with commands only as its last lines, after a separator, for what the list does not have (Add account…). It shows the chosen value, lists the likely values and puts rare extra choices behind Custom…; it takes typing only when people may need a value it does not list, takes a typed value on Enter or when focus leaves, and puts back the last valid value, saying why, when the typed one is not valid. A radio group starts with one option chosen, unless the choice must be explicit (safety, law, no value set yet), and then committing without one is an error; once chosen it cannot be cleared again, so a none answer is its own option.

- **Sources:**
  - Apple: [pop-up-buttons](https://developer.apple.com/design/human-interface-guidelines/pop-up-buttons), [combo-boxes](https://developer.apple.com/design/human-interface-guidelines/combo-boxes), [pickers](https://developer.apple.com/design/human-interface-guidelines/pickers), [entering-data](https://developer.apple.com/design/human-interface-guidelines/entering-data), [text-fields](https://developer.apple.com/design/human-interface-guidelines/text-fields)
  - Windows 7: [ctrl-check-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-check-boxes), [ctrl-radio-buttons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-radio-buttons), [win-property-win](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-property-win), [ctrl-list-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-boxes), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations), [ctrl-drop](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-drop), [ctrl-command-links](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-command-links), [cmd-toolbars](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-toolbars)
  - Fluent: [ui-controls-combo-box](https://learn.microsoft.com/en-us/windows/apps/design/controls/combo-box), [ui-controls-radio-button](https://learn.microsoft.com/en-us/windows/apps/design/controls/radio-button)

### CTL-5

A checkbox that governs others shows a mixed state when they differ; a click on a mixed checkbox turns all on and the next turns all off, never back to the mix, and people never set the mix directly. In a tree with checkboxes, a parent's box governs its children: ticking it ticks all below, including children loaded later, and ticking every child ticks the parent. A control that belongs to an option sits to its right or indented under it and shares its label, with no colon after the label; typing or pasting into it chooses the option. Keep choices at one level where possible; nested ones are disabled until their parent is chosen. A group's title holds no control except a checkbox that turns the whole group on or off.

- **Windows:** The dependent control shares its option's access key (Windows 7 guide; Fluent's keyboard pages were not read).
- **macOS:** As stated.
- **Sources:**
  - Apple: [toggles](https://developer.apple.com/design/human-interface-guidelines/toggles)
  - Windows 7: [ctrl-check-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-check-boxes), [ctrl-radio-buttons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-radio-buttons), [ctrl-group-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-group-boxes), [ctrl-list-views](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-views), [win-property-win](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-property-win), [ctrl-list-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-boxes), [ctrl-tree-views](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-tree-views)
  - Fluent: [ui-controls-checkbox](https://learn.microsoft.com/en-us/windows/apps/design/controls/checkbox), [app-settings-guidelines-for-app-settings](https://learn.microsoft.com/en-us/windows/apps/design/app-settings/guidelines-for-app-settings), [ui-controls-tree-view](https://learn.microsoft.com/en-us/windows/apps/design/controls/tree-view)

### CTL-6

Make on and off differ by more than colour, and say what a toggle turns on; a switch's label is one or two words, preferably a noun naming what it controls (Wi-Fi).

- **Windows:** A switch shows On or Off beside it.
- **macOS:** As stated.
- **Sources:**
  - Apple: [toggles](https://developer.apple.com/design/human-interface-guidelines/toggles)
  - Windows 7: [ctrl-check-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-check-boxes)
  - Fluent: [ui-controls-checkbox](https://learn.microsoft.com/en-us/windows/apps/design/controls/checkbox), [ui-controls-toggles](https://learn.microsoft.com/en-us/windows/apps/design/controls/toggles)

### CTL-7

Prefer a control that accepts only valid values (select, list, slider, stepper) to free text; a text field is for values limited only by length or kind of character. Use a single-line field, with no scroll bar, for short entries and a wrapping text area of set height, which scrolls rather than grows, for long ones; plain text unless formatting is needed, and a rich text editor comes with working formatting commands. A field accepts the common ways a value is written, limits its length to the longest valid form, states the format when it cannot accept them all, and uses the unit that spares people decimals, labelled; long text with a limit shows a live count of what remains. Pasted text is fitted to the field: a single-line field drops line breaks, and a paste past the limit is reported, not silently cut. Number fields take only numbers and show them formatted, and an emptied one holds no value, never zero; a special case such as Unlimited is its own option, never a magic number. On focus a field selects its whole value when people usually replace it. Spell checking is on where people type words and sentences, even in a language the app does not support, and off for names, numbers and codes; it corrects only when sure and otherwise underlines the word and offers alternatives in its context menu. Secrets are masked and a password field opens empty; a reveal button, clear of other controls, shows the password only while held, or a Show password checkbox switches it. A new password is typed twice; signing in asks once.

- **Windows:** A focused single-line field holding text shows a clear button.
- **macOS:** As stated.
- **Sources:**
  - Apple: [text-fields](https://developer.apple.com/design/human-interface-guidelines/text-fields), [entering-data](https://developer.apple.com/design/human-interface-guidelines/entering-data), [text-views](https://developer.apple.com/design/human-interface-guidelines/text-views), [labels](https://developer.apple.com/design/human-interface-guidelines/labels), [image-wells](https://developer.apple.com/design/human-interface-guidelines/image-wells)
  - Windows 7: [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [ctrl-text-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-text-boxes), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations), [how-to-design-desktop-ux](https://learn.microsoft.com/en-us/windows/win32/uxguide/how-to-design-desktop-ux), [mess-error](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-error), [ctrl-drop](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-drop)
  - Fluent: [app-settings-guidelines-for-app-settings](https://learn.microsoft.com/en-us/windows/apps/design/app-settings/guidelines-for-app-settings), [ui-controls-text-box](https://learn.microsoft.com/en-us/windows/apps/design/controls/text-box), [ui-controls-number-box](https://learn.microsoft.com/en-us/windows/apps/design/controls/number-box), [ui-controls-password-box](https://learn.microsoft.com/en-us/windows/apps/design/controls/password-box), [ui-controls-forms](https://learn.microsoft.com/en-us/windows/apps/design/controls/forms), [ui-controls-text-controls](https://learn.microsoft.com/en-us/windows/apps/design/controls/text-controls)

### CTL-8

A control that cannot act now is removed when people cannot make it work or would not expect it; disabled, with its label and the buttons that serve it, when they expect it and can see why; and otherwise left enabled, saying what is wrong when it is used. A disabled control shows the state that actually applies, and a button that acts on a selection waits for one. A submit button (Save, Next, Continue) may stay disabled until every required field is filled, with the required fields marked and the reason shown; otherwise it stays enabled and pressing it reports what is missing beside the field.

- **Sources:**
  - Apple: [entering-data](https://developer.apple.com/design/human-interface-guidelines/entering-data)
  - Windows 7: [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations), [ctrl-spin-controls](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-spin-controls), [ctrl-check-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-check-boxes), [ctrl-list-views](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-views), [ctrl-text-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-text-boxes), [ctrl-list-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-boxes), [ctrl-tree-views](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-tree-views), [ctrl-sliders](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-sliders), [ctrl-drop](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-drop), [ctrl-group-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-group-boxes), [ctrl-command-buttons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-command-buttons), [mess-error](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-error), [win-wizards](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-wizards)
  - Fluent: [app-settings-guidelines-for-app-settings](https://learn.microsoft.com/en-us/windows/apps/design/app-settings/guidelines-for-app-settings), [ui-controls-slider](https://learn.microsoft.com/en-us/windows/apps/design/controls/slider), [ui-controls-forms](https://learn.microsoft.com/en-us/windows/apps/design/controls/forms), [ui-controls-selection-modes](https://learn.microsoft.com/en-us/windows/apps/design/controls/selection-modes)

### CTL-9

A stepper is for small numbers changed by small amounts: each press moves by the smallest common step, holding a button repeats it, it never yields an invalid value, special values are words people can step to (Never), and the value can also be typed. Its buttons sit beside the value; stepping stops at the limits, and the button that would pass one is disabled. A slider is for a quantity judged by feel or effect (volume, brightness), oriented as the quantity usually is (a vertical one has its largest value at the top in every language), long enough to hit every value, non-linear over a very wide range or snapping only to a few representative values, with tick marks where it snaps and a value label with its unit, or a sample of the effect, when the value matters; whole units snap to whole steps and the last step lands on the maximum. It applies while dragged and labels its ends, one word each; where the slider's label sits is appearance, not a rule. An exact, known number is a number field, a value that cannot change is text, and a slider never shows progress.

- **Windows:** The Up and Down keys step a focused number field or stepper, Page Up and Page Down by a large step. A slider gets a number field beside it only when both instant feedback and exact entry are needed; a number field alone where space is tight or the keyboard is likely.
- **macOS:** A slider over a wide range comes with a number field.
- **Sources:**
  - Apple: [steppers](https://developer.apple.com/design/human-interface-guidelines/steppers), [sliders](https://developer.apple.com/design/human-interface-guidelines/sliders)
  - Windows 7: [ctrl-spin-controls](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-spin-controls), [ctrl-sliders](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-sliders), [ctrl-text-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-text-boxes), [ctrl-list-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-boxes)
  - Fluent: [ui-controls-buttons](https://learn.microsoft.com/en-us/windows/apps/design/controls/buttons), [ui-controls-combo-box](https://learn.microsoft.com/en-us/windows/apps/design/controls/combo-box), [ui-controls-slider](https://learn.microsoft.com/en-us/windows/apps/design/controls/slider), [ui-controls-number-box](https://learn.microsoft.com/en-us/windows/apps/design/controls/number-box), [ui-controls-forms](https://learn.microsoft.com/en-us/windows/apps/design/controls/forms), [ui-controls-text-controls](https://learn.microsoft.com/en-us/windows/apps/design/controls/text-controls)

### CTL-10

Static tabs hold peer pages of one thing; a control on a page changes only that page, and switching tabs only moves: it applies nothing, shows no error, and the last tab open is not a setting. They carry text, never nest, never scroll sideways and are not the steps of a task; beyond a few static pages, use a navigation sidebar rather than a tab row. A window with one page has no tab; a tab that does not apply and that nobody would look for is removed, and one people might look for stays, its controls disabled and the reason said on the page. Pages run general first, advanced last. A short row of view selectors may switch between a few views or filters of the same data (All, Unread, Flagged), always with one chosen; many views switch with a select or split button, and a choice that is not navigation is radio buttons. The tab row is visible unless the app alone switches pages. Document tabs, which people open, close, reorder and drag between windows, are a separate case: one is always active, and closing it activates a neighbour; each closable tab has its own close button; a new-tab button and Ctrl+T open one, Ctrl+W closes one, Ctrl+Shift+T reopens the last closed and Ctrl+1 to Ctrl+9 go to a tab (Command on macOS); tabs reorder by dragging and tear off into a new window; a strip that overflows scrolls with buttons at its ends; closing the last tab may close the window.

- **Windows:** Up to seven static tabs in one row that fits even when translated. A narrow inspector chooses its page with a select.
- **macOS:** At most six tabs.
- **Sources:**
  - Apple: [tab-views](https://developer.apple.com/design/human-interface-guidelines/tab-views)
  - Windows 7: [ctrl-list-views](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-views), [ctrl-tabs](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-tabs), [ctrl-drop](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-drop), [win-property-win](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-property-win), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations), [ctrl-progressive-disclosure-controls](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-progressive-disclosure-controls)
  - Fluent: [ui-controls-tab-view](https://learn.microsoft.com/en-us/windows/apps/design/controls/tab-view), [ui-controls-pivot](https://learn.microsoft.com/en-us/windows/apps/design/controls/pivot), [basics-navigation-basics](https://learn.microsoft.com/en-us/windows/apps/design/basics/navigation-basics), [ui-controls-selector-bar](https://learn.microsoft.com/en-us/windows/apps/design/controls/selector-bar)

### CTL-11

Use a list or table for text items, a preview list where pictures choose better than words, and a tree only for real hierarchy: broad rather than deep (at most four levels, the most used in the first two), ordered so people can predict where things are, with search or a filter when it is large, a root node only when the whole tree needs commands, headings when it has columns, and detail for a separate task shown beside it. The items of one list share one structure and one click behaviour. Columns start with the name, then what tells items apart, long text last; the most useful show by default and people can add, remove and reorder them. Sort by default as the data suggests: names alphabetically, numbers by value, dates by time. A long grouped list keeps the current group's heading at the top while it scrolls, and a collection switched between list and grid keeps its selection.

- **Windows:** A tree only when seeing the hierarchy matters; otherwise people drill down level by level through lists. No column browser.
- **macOS:** A column browser for deep hierarchies that need no sorting.
- **Sources:**
  - Apple: [lists-and-tables](https://developer.apple.com/design/human-interface-guidelines/lists-and-tables), [outline-views](https://developer.apple.com/design/human-interface-guidelines/outline-views), [column-views](https://developer.apple.com/design/human-interface-guidelines/column-views), [collections](https://developer.apple.com/design/human-interface-guidelines/collections)
  - Windows 7: [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [ctrl-list-views](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-views), [ctrl-tree-views](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-tree-views), [ctrl-list-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-boxes), [ctrl-drop](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-drop)
  - Fluent: [ui-controls-listview-and-gridview](https://learn.microsoft.com/en-us/windows/apps/design/controls/listview-and-gridview), [ui-controls-item-containers-templates](https://learn.microsoft.com/en-us/windows/apps/design/controls/item-containers-templates), [ui-controls-tree-view](https://learn.microsoft.com/en-us/windows/apps/design/controls/tree-view), [ui-controls-annotated-scrollbar](https://learn.microsoft.com/en-us/windows/apps/design/controls/annotated-scrollbar), [ui-controls-combo-box](https://learn.microsoft.com/en-us/windows/apps/design/controls/combo-box), [ui-controls-listview-filtering](https://learn.microsoft.com/en-us/windows/apps/design/controls/listview-filtering), [ui-controls-radio-button](https://learn.microsoft.com/en-us/windows/apps/design/controls/radio-button), [ui-controls-itemsview](https://learn.microsoft.com/en-us/windows/apps/design/controls/itemsview), [ui-controls-lists](https://learn.microsoft.com/en-us/windows/apps/design/controls/lists), [ui-controls-selector-bar](https://learn.microsoft.com/en-us/windows/apps/design/controls/selector-bar), [ui-controls-forms](https://learn.microsoft.com/en-us/windows/apps/design/controls/forms)

### CTL-12

Text cut short ends in an ellipsis, never a bare clip, and where there is room for more lines it wraps instead. In a narrow column, shorten text in the middle when its start and end both identify it, such as file names.

- **Sources:**
  - Apple: [lists-and-tables](https://developer.apple.com/design/human-interface-guidelines/lists-and-tables), [outline-views](https://developer.apple.com/design/human-interface-guidelines/outline-views)
  - Windows 7: [ctrl-tabs](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-tabs), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations), [mess-notif](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-notif)
  - Fluent: [signature-experiences-typography](https://learn.microsoft.com/en-us/windows/apps/design/signature-experiences/typography)

### CTL-13

Let people reorder, add and remove items where order matters, by dragging with commands kept for the keyboard, and change values such as ratings in place. To build a short list people must review, use a list builder (available and chosen lists with Add, Remove, Move Up and Move Down), or, where space is short or values come from outside the list, an add and remove list whose Add opens a chooser. A row has one primary action, what pressing it does, at its leading side; buttons for other actions sit at its trailing end only when every input must reach them at all times, and otherwise on the page the row opens; either way they are also in the row's context menu, reachable by keyboard.

- **Sources:**
  - Apple: [lists-and-tables](https://developer.apple.com/design/human-interface-guidelines/lists-and-tables), [outline-views](https://developer.apple.com/design/human-interface-guidelines/outline-views), [rating-indicators](https://developer.apple.com/design/human-interface-guidelines/rating-indicators), [collections](https://developer.apple.com/design/human-interface-guidelines/collections)
  - Windows 7: [ctrl-list-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-boxes)
  - Fluent: [basics-commanding-basics](https://learn.microsoft.com/en-us/windows/apps/design/basics/commanding-basics), [ui-controls-nested-ui](https://learn.microsoft.com/en-us/windows/apps/design/controls/nested-ui)

### CTL-14

Choosing a value in a select, radio group, checkbox or list only sets it: it never runs a command, opens a window or shows or hides other controls. A row that navigates (a sidebar, a master list) stays highlighted while its content shows beside it, and the path to the detail stays highlighted in every pane; a selected item inside a collapsed group marks the group until it opens; a row that picks an option shows a tick instead. Selection covers the whole row and stays visible when the list loses focus; a list nothing acts on selects nothing, and a collection of destinations may open an item on one click instead. A click outside a list never clears its selection; a selection belongs to its own view, and its commands touch nothing elsewhere. Where choosing several is common or losing the set would hurt, rows have checkboxes, so one click or Space changes one item and the arrow keys move without changing the set, with Select all and Clear all on long lists, and Select all only where several may be chosen.

- **Sources:**
  - Apple: [lists-and-tables](https://developer.apple.com/design/human-interface-guidelines/lists-and-tables), [split-views](https://developer.apple.com/design/human-interface-guidelines/split-views)
  - Windows 7: [ctrl-check-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-check-boxes), [ctrl-list-views](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-views), [ctrl-list-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-boxes), [ctrl-tree-views](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-tree-views), [ctrl-drop](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-drop), [ctrl-radio-buttons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-radio-buttons)
  - Fluent: [ui-controls-navigationview](https://learn.microsoft.com/en-us/windows/apps/design/controls/navigationview), [ui-controls-checkbox](https://learn.microsoft.com/en-us/windows/apps/design/controls/checkbox), [ui-controls-listview-and-gridview](https://learn.microsoft.com/en-us/windows/apps/design/controls/listview-and-gridview), [ui-controls-item-containers-templates](https://learn.microsoft.com/en-us/windows/apps/design/controls/item-containers-templates), [ui-controls-tree-view](https://learn.microsoft.com/en-us/windows/apps/design/controls/tree-view), [ui-controls-combo-box](https://learn.microsoft.com/en-us/windows/apps/design/controls/combo-box), [ui-controls-itemsview](https://learn.microsoft.com/en-us/windows/apps/design/controls/itemsview), [ui-controls-lists](https://learn.microsoft.com/en-us/windows/apps/design/controls/lists), [basics-navigation-basics](https://learn.microsoft.com/en-us/windows/apps/design/basics/navigation-basics), [ui-controls-selection-modes](https://learn.microsoft.com/en-us/windows/apps/design/controls/selection-modes), [ui-controls-list-details](https://learn.microsoft.com/en-us/windows/apps/design/controls/list-details), [ui-controls-text-box](https://learn.microsoft.com/en-us/windows/apps/design/controls/text-box)

### CTL-15

A search field says what it searches, updates results as the reader types, starts with the widest scope, offers recent searches and narrows by scope or token; once text is typed it has a clear button, and clearing it restores the original view; one place searches everything. A filter over a list keeps the items that contain the typed text anywhere; a search across the app ranks matches at the start of a word first. A search that finds nothing says No results where the results would be.

- **Windows:** App-wide search is a box centred in the window's own header, below the system's title bar; a search of one view sits at that view's top trailing corner. The clear button also stops a slow search; many results are ranked by relevance, and the results are one step in the Back history.
- **macOS:** Window search at the trailing end of the toolbar; sidebar filter at the top of the sidebar.
- **Sources:**
  - Apple: [search-fields](https://developer.apple.com/design/human-interface-guidelines/search-fields), [searching](https://developer.apple.com/design/human-interface-guidelines/searching), [outline-views](https://developer.apple.com/design/human-interface-guidelines/outline-views), [token-fields](https://developer.apple.com/design/human-interface-guidelines/token-fields)
  - Windows 7: [ctrl-search-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-search-boxes)
  - Fluent: [basics-titlebar-design](https://learn.microsoft.com/en-us/windows/apps/design/basics/titlebar-design), [ui-controls-auto-suggest-box](https://learn.microsoft.com/en-us/windows/apps/design/controls/auto-suggest-box), [ui-controls-listview-filtering](https://learn.microsoft.com/en-us/windows/apps/design/controls/listview-filtering), [ui-controls-text-controls](https://learn.microsoft.com/en-us/windows/apps/design/controls/text-controls)

### CTL-16

Show the common options and hide advanced ones behind a labelled disclosure beside what it expands, at most one advanced-options disclosure per view; several independent expandable sections may stack in one view, and opening one closes no other unless the reader chose that. The same control closes it again, it goes away when there is nothing more to show, it pushes what follows down rather than covering it, and a closed section's header sums up the values chosen inside it. Never hide what people need: an option everyone understands is not advanced because its technology is. Bulky detail or a separate task opens in its own window, and hiding items to narrow a list is a filter, not a disclosure.

- **Windows:** Label it More options and Fewer options (or commands, details); in a message, Show details and Hide details.
- **macOS:** A disclosure triangle or button beside a label naming what it reveals.
- **Sources:**
  - Apple: [disclosure-controls](https://developer.apple.com/design/human-interface-guidelines/disclosure-controls), [layout](https://developer.apple.com/design/human-interface-guidelines/layout)
  - Windows 7: [ctrl-progressive-disclosure-controls](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-progressive-disclosure-controls), [win-property-win](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-property-win), [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [mess-warn](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-warn), [mess-error](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-error), [mess-confirm](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-confirm), [vis-layout](https://learn.microsoft.com/en-us/windows/win32/uxguide/vis-layout), [how-to-design-desktop-ux](https://learn.microsoft.com/en-us/windows/win32/uxguide/how-to-design-desktop-ux), [win-wizards](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-wizards), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations), [inter-accessibility](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-accessibility), [ctrl-command-buttons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-command-buttons)
  - Fluent: [app-settings-guidelines-for-app-settings](https://learn.microsoft.com/en-us/windows/apps/design/app-settings/guidelines-for-app-settings), [ui-controls-listview-filtering](https://learn.microsoft.com/en-us/windows/apps/design/controls/listview-filtering), [ui-controls-expander](https://learn.microsoft.com/en-us/windows/apps/design/controls/expander)

### CTL-17

Show the sidebar by default, let it be hidden and shown by a command and shortcut, keep it to two levels, and group long lists under headings. On a narrow window it shrinks to a rail of symbols, each with a tooltip, when every section has a clear symbol, and otherwise to one button that opens it over the content; the content stays visible. A group with no page of its own only opens and closes and is never shown selected; a group with a page opens it on a click, and its arrow only opens and closes.

- **Sources:**
  - Apple: [sidebars](https://developer.apple.com/design/human-interface-guidelines/sidebars), [split-views](https://developer.apple.com/design/human-interface-guidelines/split-views)
  - Fluent: [ui-controls-navigationview](https://learn.microsoft.com/en-us/windows/apps/design/controls/navigationview), [ui-controls-split-view](https://learn.microsoft.com/en-us/windows/apps/design/controls/split-view), [layout-responsive-design](https://learn.microsoft.com/en-us/windows/apps/design/layout/responsive-design), [basics-navigation-basics](https://learn.microsoft.com/en-us/windows/apps/design/basics/navigation-basics), [ui-controls-selector-bar](https://learn.microsoft.com/en-us/windows/apps/design/controls/selector-bar), [basics-app-silhouette](https://learn.microsoft.com/en-us/windows/apps/design/basics/app-silhouette)

### CTL-18

Content text people may want to reuse (messages, addresses, identifiers) can be selected and copied; control labels cannot; read-only text never looks disabled. A field is read-only only while it is for a time not editable; text that is never editable is plain, selectable text, not a field.

- **Sources:**
  - Apple: [edit-menus](https://developer.apple.com/design/human-interface-guidelines/edit-menus), [labels](https://developer.apple.com/design/human-interface-guidelines/labels), [text-views](https://developer.apple.com/design/human-interface-guidelines/text-views)
  - Windows 7: [vis-fonts](https://learn.microsoft.com/en-us/windows/win32/uxguide/vis-fonts), [ctrl-text-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-text-boxes), [ctrl-list-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-boxes)
  - Fluent: [ui-controls-text-box](https://learn.microsoft.com/en-us/windows/apps/design/controls/text-box), [ui-controls-text-controls](https://learn.microsoft.com/en-us/windows/apps/design/controls/text-controls)

### CTL-19

A field for values typed again and again (names, addresses, file names) completes them from a known set as people type, never secrets such as passwords, PINs or card numbers; moving through the suggestions puts each one's text, worded as in the list, into the field. A token field turns typed text into a token on comma or Return, each token has its own menu, and suggestions wait for a pause.

- **Sources:**
  - Apple: [token-fields](https://developer.apple.com/design/human-interface-guidelines/token-fields)
  - Windows 7: [ctrl-text-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-text-boxes), [inter-accessibility](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-accessibility), [ctrl-drop](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-drop)
  - Fluent: [ui-controls-text-box](https://learn.microsoft.com/en-us/windows/apps/design/controls/text-box), [ui-controls-auto-suggest-box](https://learn.microsoft.com/en-us/windows/apps/design/controls/auto-suggest-box)

### CTL-20

Show a picker in place, beside the field it edits or in a popover, with predictably ordered values. Readers pick colours only for their own categories (labels, tags), and only from the chart ramp's named steps; nowhere else does the app offer a colour choice. A file or folder field has a Browse… button beside it that opens the system's file dialog, and any field whose valid values can be looked up may have a button beside it that opens a chooser.

- **Sources:**
  - Apple: [pickers](https://developer.apple.com/design/human-interface-guidelines/pickers), [color](https://developer.apple.com/design/human-interface-guidelines/color), [color-wells](https://developer.apple.com/design/human-interface-guidelines/color-wells)
  - Windows 7: [ctrl-text-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-text-boxes), [ctrl-command-buttons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-command-buttons), [ctrl-drop](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-drop)
  - Fluent: [ui-controls-color-picker](https://learn.microsoft.com/en-us/windows/apps/design/controls/color-picker), [ui-controls-text-box](https://learn.microsoft.com/en-us/windows/apps/design/controls/text-box), [ui-controls-forms](https://learn.microsoft.com/en-us/windows/apps/design/controls/forms)

### CTL-21

Never nest scrolling in the same direction; prefer vertical scrolling to horizontal, and scroll only along the axes the content overflows (long text wraps and scrolls vertically); show that content continues; a scroll bar appears only when the content does not fit and never covers a control; bring into view whatever a command acts on or changes. A very long collection may have an annotated scroll bar: short category labels where they help (the first always kept when labels collide), a hover that previews the place, a click that jumps there and a drag that scrolls; short collections and short views keep the plain bar.

- **Sources:**
  - Apple: [scroll-views](https://developer.apple.com/design/human-interface-guidelines/scroll-views)
  - Windows 7: [ctrl-list-views](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-views), [ctrl-list-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-boxes)
  - Fluent: [ui-controls-annotated-scrollbar](https://learn.microsoft.com/en-us/windows/apps/design/controls/annotated-scrollbar), [ui-controls-scroll-controls](https://learn.microsoft.com/en-us/windows/apps/design/controls/scroll-controls)

### CTL-22

A control looks like a control and is never mistaken for the content it acts on. A link that stands on its own has the link colour, and is underlined while the pointer or the keyboard is on it. A link inside a sentence is underlined all the time, since only its colour would tell it from the words around it.

- **Sources:**
  - Apple: [layout](https://developer.apple.com/design/human-interface-guidelines/layout)
  - Windows 7: [ctrl-links](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-links), [vis-layout](https://learn.microsoft.com/en-us/windows/win32/uxguide/vis-layout), [ctrl-tabs](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-tabs), [ctrl-text-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-text-boxes), [ctrl-progressive-disclosure-controls](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-progressive-disclosure-controls), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations), [vis-fonts](https://learn.microsoft.com/en-us/windows/win32/uxguide/vis-fonts), [text-ui](https://learn.microsoft.com/en-us/windows/win32/uxguide/text-ui), [ctrl-status-bars](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-status-bars), [inter-mouse](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-mouse)
  - Fluent: [ui-controls-hyperlinks](https://learn.microsoft.com/en-us/windows/apps/design/controls/hyperlinks), [ui-controls-buttons](https://learn.microsoft.com/en-us/windows/apps/design/controls/buttons)

### CTL-23

A gauge or level gives its value and its limits in words; a level that is not progress, such as disk space used, is a gauge, never a progress bar; ratings use stars. A rating the reader cannot change is shown read-only; one may show the average until the reader sets their own, told apart by a caption.

- **Sources:**
  - Apple: [gauges](https://developer.apple.com/design/human-interface-guidelines/gauges), [rating-indicators](https://developer.apple.com/design/human-interface-guidelines/rating-indicators)
  - Windows 7: [progress-bars](https://learn.microsoft.com/en-us/windows/win32/uxguide/progress-bars)
  - Fluent: [ui-controls-rating](https://learn.microsoft.com/en-us/windows/apps/design/controls/rating)

### CTL-24

Never play audio or video without visible controls to stop it; the playback position is a horizontal slider, not a progress bar; media with speech offers captions or an alternative audio track.

- **Sources:**
  - Apple: [accessibility](https://developer.apple.com/design/human-interface-guidelines/accessibility)
  - Windows 7: [progress-bars](https://learn.microsoft.com/en-us/windows/win32/uxguide/progress-bars)
  - Fluent: [ui-controls-slider](https://learn.microsoft.com/en-us/windows/apps/design/controls/slider), [accessibility-accessibility-overview](https://learn.microsoft.com/en-us/windows/apps/design/accessibility/accessibility-overview)

### CTL-25

When a question's answers need more words than a button holds, each answer is a radio button with a short main line and, where needed, a line saying why one would pick it, and a specific commit button acts on the choice; there are no command links on any system. Offer two to five, the likeliest or the do-everything answer first; Cancel stays a separate button, never one of the choices. If only one answer would remain, add one worded by how it differs, or make the window a plain message. Up to three short answers are instead buttons with specific verbs.

- **Sources:**
  - Windows 7: [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [mess-confirm](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-confirm), [win-wizards](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-wizards), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations), [ctrl-radio-buttons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-radio-buttons), [ctrl-command-links](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-command-links), [ctrl-command-buttons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-command-buttons)

### CTL-26

A button starts an action at once, in one to three words; a link only goes somewhere (another page, window, help topic or website) and commits nothing. Every action, however light or wherever it stands, is a button; a destructive, irreversible or committing action is always a button. A secondary command unrelated to the window's purpose is a quiet button. The words people must not miss are on the control, not in text around it. Every link has a tooltip saying where it leads (for a website, its domain), and a web link opens in the default browser. A link is words, or a picture whose name says where it goes; separate links never touch; related ones are gathered in one place; links show that they were visited.

- **Sources:**
  - Windows 7: [vis-layout](https://learn.microsoft.com/en-us/windows/win32/uxguide/vis-layout), [ctrl-command-buttons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-command-buttons), [ctrl-links](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-links)
  - Fluent: [ui-controls-hyperlinks](https://learn.microsoft.com/en-us/windows/apps/design/controls/hyperlinks), [app-settings-guidelines-for-app-settings](https://learn.microsoft.com/en-us/windows/apps/design/app-settings/guidelines-for-app-settings), [ui-controls-buttons](https://learn.microsoft.com/en-us/windows/apps/design/controls/buttons), [basics-commanding-basics](https://learn.microsoft.com/en-us/windows/apps/design/basics/commanding-basics), [basics-navigation-basics](https://learn.microsoft.com/en-us/windows/apps/design/basics/navigation-basics)

## Feedback

### FDB-1

Every control shows that it is pressed while the button or key is held.

- **Sources:**
  - Apple: [buttons](https://developer.apple.com/design/human-interface-guidelines/buttons)
  - Fluent: [basics-titlebar-design](https://learn.microsoft.com/en-us/windows/apps/design/basics/titlebar-design)

### FDB-2

Show progress for the computer's work, never for steps the reader takes in the window, for anything longer than a moment, in the same place for the same kind of work (modeless progress in the window's status bar); a task whose progress is obvious needs none. While the app waits on a step the reader completes elsewhere (signing in through a browser), an indeterminate indicator may show. Work of unknown length that blocks the window, or a large part of it, shows an indeterminate ring where its result will appear; other work shows a bar. A list being filled shows one bar at its top, never one per item. Only one indicator at a time, never a busy pointer and a bar together. Start indeterminate and switch to determinate as soon as the total is known, never back. The bar is honest: it moves while work goes on and stops when none is done, only ever goes forward, does not race early or sit at 99 percent, and is full only when the work is done. A problem or a pause shows on the bar itself, by more than colour.

- **Windows:** Wait of one to five seconds with nothing else showing it: the busy pointer (or the working-in-background pointer when the app still responds); longer: a progress bar or progress dialog with Cancel or Stop. Windows marks a blocked bar red and a paused one yellow; Kvit adds a word and a symbol (A11Y-2).
- **macOS:** The app sets no wait pointer (the system shows its own only when the app stops responding); progress is always an indicator in the window.
- **Sources:**
  - Apple: [loading](https://developer.apple.com/design/human-interface-guidelines/loading), [progress-indicators](https://developer.apple.com/design/human-interface-guidelines/progress-indicators)
  - Windows 7: [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [progress-bars](https://learn.microsoft.com/en-us/windows/win32/uxguide/progress-bars), [ctrl-command-buttons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-command-buttons), [inter-mouse](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-mouse), [ctrl-command-links](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-command-links), [win-wizards](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-wizards), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations), [ctrl-search-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-search-boxes), [ctrl-check-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-check-boxes), [ctrl-links](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-links)
  - Fluent: [ui-controls-progress-controls](https://learn.microsoft.com/en-us/windows/apps/design/controls/progress-controls)

### FDB-3

A long operation can be cancelled when stopping is harmless, and paused as well when cancelling would throw work away; cancelling that loses progress asks first.

- **Windows:** The halt button reads Cancel when stopping leaves no trace and Stop when partial results remain, changing from Cancel to Stop once undoing is no longer possible; Pause becomes Resume while paused.
- **Sources:**
  - Apple: [progress-indicators](https://developer.apple.com/design/human-interface-guidelines/progress-indicators)
  - Windows 7: [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [progress-bars](https://learn.microsoft.com/en-us/windows/win32/uxguide/progress-bars), [win-wizards](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-wizards), [ctrl-command-buttons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-command-buttons)

### FDB-4

Show a usable window within a couple of seconds; load in the background with placeholders, never an empty window. A preview page appears within about a second, quick and adequate before slow and exact.

- **Sources:**
  - Apple: [loading](https://developer.apple.com/design/human-interface-guidelines/loading), [launching](https://developer.apple.com/design/human-interface-guidelines/launching), [onboarding](https://developer.apple.com/design/human-interface-guidelines/onboarding)
  - Windows 7: [exper-printing](https://learn.microsoft.com/en-us/windows/win32/uxguide/exper-printing), [ctrl-tree-views](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-tree-views)

### FDB-5

Put status next to what it describes, and only status people may act on. Background work of minor interest shows its status as text, not an indicator; brief status may also sit in the toolbar. A list with multiple selection says beneath it how many are selected (or what they add up to). The status bar holds only brief facts: mode indicators shown disabled when they do not apply, other items removed; important ones in words, not a symbol alone; changes infrequent and calm. Nothing essential lives only at the window's bottom edge.

- **Sources:**
  - Apple: [feedback](https://developer.apple.com/design/human-interface-guidelines/feedback), [windows](https://developer.apple.com/design/human-interface-guidelines/windows), [layout](https://developer.apple.com/design/human-interface-guidelines/layout), [sidebars](https://developer.apple.com/design/human-interface-guidelines/sidebars)
  - Windows 7: [ctrl-list-views](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-views), [ctrl-list-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-boxes), [ctrl-tree-views](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-tree-views), [winenv-notification](https://learn.microsoft.com/en-us/windows/win32/uxguide/winenv-notification), [ctrl-status-bars](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-status-bars), [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [mess-error](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-error), [mess-notif](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-notif)
  - Fluent: [ui-controls-progress-controls](https://learn.microsoft.com/en-us/windows/apps/design/controls/progress-controls), [basics-commanding-basics](https://learn.microsoft.com/en-us/windows/apps/design/basics/commanding-basics)

### FDB-6

Animate only to tell the reader something, briefly, without ever blocking input, and drop movement when reduced motion is asked for.

- **Sources:**
  - Apple: [motion](https://developer.apple.com/design/human-interface-guidelines/motion), [accessibility](https://developer.apple.com/design/human-interface-guidelines/accessibility)
  - Windows 7: [progress-bars](https://learn.microsoft.com/en-us/windows/win32/uxguide/progress-bars), [inter-accessibility](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-accessibility), [winenv-notification](https://learn.microsoft.com/en-us/windows/win32/uxguide/winenv-notification)
  - Fluent: [signature-experiences-motion](https://learn.microsoft.com/en-us/windows/apps/design/signature-experiences/motion), [ui-controls-combo-box](https://learn.microsoft.com/en-us/windows/apps/design/controls/combo-box), [accessibility-accessibility-overview](https://learn.microsoft.com/en-us/windows/apps/design/accessibility/accessibility-overview)

### FDB-7

Users can undo edits back to the last open or save. Group small related edits into one undo and show which change was undone. Save notes automatically. When a save commits a ledger, give Save its standard shortcut and ask before closing with unsaved changes.

- **Sources:**
  - Apple: [edit-menus](https://developer.apple.com/design/human-interface-guidelines/edit-menus), [design-principles](https://developer.apple.com/design/human-interface-guidelines/design-principles), [undo-and-redo](https://developer.apple.com/design/human-interface-guidelines/undo-and-redo), [drag-and-drop](https://developer.apple.com/design/human-interface-guidelines/drag-and-drop)
  - Windows 7: [inter-mouse](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-mouse)

### FDB-8

Mark items being inserted, removed or reordered so the change can be followed.

- **Sources:**
  - Apple: [collections](https://developer.apple.com/design/human-interface-guidelines/collections)
  - Fluent: [ui-controls-listview-filtering](https://learn.microsoft.com/en-us/windows/apps/design/controls/listview-filtering), [ui-controls-selection-modes](https://learn.microsoft.com/en-us/windows/apps/design/controls/selection-modes)

### FDB-9

Work the reader started keeps going: while the window is in the background, after the window that started it closes, and past recoverable problems, which are collected and shown together at the end. Ask for everything long work needs before it starts, and offer to apply an answer to all items when a bulk operation must ask. Long work shows its progress without blocking the app, disabling only what needs its result; never freeze waiting on a device or the network. Where possible show the result at once and finish the rest in the background. When the window loses focus, only what scores or times the reader pauses, resuming where it was; everything else keeps running.

- **Windows:** A modeless progress window can be minimised and has its taskbar button.
- **Sources:**
  - Apple: [multitasking](https://developer.apple.com/design/human-interface-guidelines/multitasking), [going-full-screen](https://developer.apple.com/design/human-interface-guidelines/going-full-screen)
  - Windows 7: [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [progress-bars](https://learn.microsoft.com/en-us/windows/win32/uxguide/progress-bars), [mess-confirm](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-confirm), [exper-printing](https://learn.microsoft.com/en-us/windows/win32/uxguide/exper-printing)
  - Fluent: [ui-controls-progress-controls](https://learn.microsoft.com/en-us/windows/apps/design/controls/progress-controls)

### FDB-10

Progress details only when the reader can use them: what is happening in words (WRD-25), time remaining once the estimate is steady, refreshed at least every five seconds, rather than elapsed time; no percentage text beside a bar that shows it; extra details such as a transfer rate only when people can act on them and left up long enough to read; identifiers and support detail go to a log. A wait of one to two minutes shows something useful; a longer one says how long and suggests doing something else.

- **Sources:**
  - Windows 7: [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [progress-bars](https://learn.microsoft.com/en-us/windows/win32/uxguide/progress-bars), [exper-first-exper](https://learn.microsoft.com/en-us/windows/win32/uxguide/exper-first-exper), [win-wizards](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-wizards), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations)

## Layout

### LAY-1

Put the most important things at the top and the leading edge, in reading order, and keep them there at every size: when the window grows, content stays anchored at the top leading corner, never re-centred. Each window has one obvious place to look first, and emphasis goes only there. Everything a task needs is in one place, its required steps on the main path and optional ones off it, and each page serves one purpose.

- **Sources:**
  - Apple: [layout](https://developer.apple.com/design/human-interface-guidelines/layout), [writing](https://developer.apple.com/design/human-interface-guidelines/writing), [typography](https://developer.apple.com/design/human-interface-guidelines/typography), [design-principles](https://developer.apple.com/design/human-interface-guidelines/design-principles)
  - Windows 7: [vis-layout](https://learn.microsoft.com/en-us/windows/win32/uxguide/vis-layout), [how-to-design-desktop-ux](https://learn.microsoft.com/en-us/windows/win32/uxguide/how-to-design-desktop-ux), [win-wizards](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-wizards), [win-property-win](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-property-win)

### LAY-2

Keep related things together and set apart from others by space, a container or a separator, in at most about seven groups per window or page and never a group inside a group; two radio groups never sit side by side; align on shared edges and indent only what is subordinate.

- **Sources:**
  - Apple: [layout](https://developer.apple.com/design/human-interface-guidelines/layout), [boxes](https://developer.apple.com/design/human-interface-guidelines/boxes), [design-principles](https://developer.apple.com/design/human-interface-guidelines/design-principles), [buttons](https://developer.apple.com/design/human-interface-guidelines/buttons)
  - Windows 7: [vis-layout](https://learn.microsoft.com/en-us/windows/win32/uxguide/vis-layout), [ctrl-group-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-group-boxes), [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [ctrl-check-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-check-boxes), [ctrl-progressive-disclosure-controls](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-progressive-disclosure-controls), [ctrl-radio-buttons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-radio-buttons)
  - Fluent: [ui-controls-checkbox](https://learn.microsoft.com/en-us/windows/apps/design/controls/checkbox), [app-settings-guidelines-for-app-settings](https://learn.microsoft.com/en-us/windows/apps/design/app-settings/guidelines-for-app-settings), [basics-content-basics](https://learn.microsoft.com/en-us/windows/apps/design/basics/content-basics), [ui-controls-text-box](https://learn.microsoft.com/en-us/windows/apps/design/controls/text-box), [ui-controls-radio-button](https://learn.microsoft.com/en-us/windows/apps/design/controls/radio-button), [ui-controls-forms](https://learn.microsoft.com/en-us/windows/apps/design/controls/forms)

### LAY-3

Lay out by the space the window has, never by which system or screen it is, designing for a few width classes rather than each screen; every function stays reachable at every size. A window fits the screen's work area, has a minimum size at which it still works, and shows more when enlarged: a narrow window shows the least metadata and a list-and-details view one pane at a time, list first; a wide one adds columns and shows both side by side. A long form may take columns on a wide window but is split into pages rather than crowding one. Kvit's window floor is Px(880) by Px(600) on every system; the Windows 7 800 × 600 screen floor is not followed.

- **Sources:**
  - Apple: [layout](https://developer.apple.com/design/human-interface-guidelines/layout), [designing-for-macos](https://developer.apple.com/design/human-interface-guidelines/designing-for-macos), [sidebars](https://developer.apple.com/design/human-interface-guidelines/sidebars)
  - Windows 7: [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [win-window-mgt](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-window-mgt), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations), [vis-layout](https://learn.microsoft.com/en-us/windows/win32/uxguide/vis-layout)
  - Fluent: [basics-titlebar-design](https://learn.microsoft.com/en-us/windows/apps/design/basics/titlebar-design), [layout-responsive-design](https://learn.microsoft.com/en-us/windows/apps/design/layout/responsive-design), [layout-index](https://learn.microsoft.com/en-us/windows/apps/design/layout/), [ui-controls-forms](https://learn.microsoft.com/en-us/windows/apps/design/controls/forms), [ui-controls-list-details](https://learn.microsoft.com/en-us/windows/apps/design/controls/list-details), [layout-screen-sizes-and-breakpoints-for-responsive-design](https://learn.microsoft.com/en-us/windows/apps/design/layout/screen-sizes-and-breakpoints-for-responsive-design)

### LAY-4

Mirror the layout for right-to-left languages: leading and trailing swap, direction-bound symbols mirror, numbers and logos do not, nor do a media seek bar and playback controls. Text aligns by its own direction, so a block of more than two or three lines in the other direction keeps its own alignment; a string running against the interface gets direction marks so the punctuation at its ends stays put, and paired brackets show correctly. People can type in either direction, and stored text keeps its direction.

- **Sources:**
  - Apple: [layout](https://developer.apple.com/design/human-interface-guidelines/layout), [right-to-left](https://developer.apple.com/design/human-interface-guidelines/right-to-left), [keyboards](https://developer.apple.com/design/human-interface-guidelines/keyboards)
  - Windows 7: [ctrl-sliders](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-sliders)
  - Fluent: [ui-controls-infobar](https://learn.microsoft.com/en-us/windows/apps/design/controls/infobar), [usability-index](https://learn.microsoft.com/en-us/windows/apps/design/usability/), [ui-controls-command-bar](https://learn.microsoft.com/en-us/windows/apps/design/controls/command-bar), [ui-controls-slider](https://learn.microsoft.com/en-us/windows/apps/design/controls/slider), [ui-controls-title-bar](https://learn.microsoft.com/en-us/windows/apps/design/controls/title-bar), [globalizing-design-for-bidi-text](https://learn.microsoft.com/en-us/windows/apps/design/globalizing/design-for-bidi-text)

### LAY-5

Buttons that act on one view sit inside or under it; the buttons that finish a task sit at the bottom trailing corner, in the same place on every page of a flow; switches, checkboxes, radio buttons, path bars and help buttons belong in the content, not in a toolbar or status bar.

- **Windows:** A single button on a page in the window (not a dialog) aligns at the leading edge with the page's content; a lone button in a popover, notification or list row sits at its trailing end; a dialog's buttons stay at the bottom trailing corner.
- **macOS:** As stated.
- **Sources:**
  - Apple: [buttons](https://developer.apple.com/design/human-interface-guidelines/buttons), [path-controls](https://developer.apple.com/design/human-interface-guidelines/path-controls), [toggles](https://developer.apple.com/design/human-interface-guidelines/toggles)
  - Windows 7: [vis-layout](https://learn.microsoft.com/en-us/windows/win32/uxguide/vis-layout), [win-wizards](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-wizards), [win-property-win](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-property-win), [ctrl-command-buttons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-command-buttons)
  - Fluent: [ui-controls-buttons](https://learn.microsoft.com/en-us/windows/apps/design/controls/buttons), [ui-controls-selection-modes](https://learn.microsoft.com/en-us/windows/apps/design/controls/selection-modes)

### LAY-6

A field's width matches what it expects; stack fields and radio buttons in a column, related ones the same width, each label clearly with its field and on its text baseline when beside it. In a settings or expander row the label is at the leading side and the control at the trailing edge. Numbers, money and times align to the trailing edge, in fields and columns alike; text, identifiers and dates to the leading edge; a column heading aligns like its data.

- **Windows:** A field's label sits above it, aligned with its leading edge; a list's label sits above it too.
- **macOS:** As stated.
- **Sources:**
  - Apple: [text-fields](https://developer.apple.com/design/human-interface-guidelines/text-fields), [toggles](https://developer.apple.com/design/human-interface-guidelines/toggles)
  - Windows 7: [vis-layout](https://learn.microsoft.com/en-us/windows/win32/uxguide/vis-layout), [ctrl-list-views](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-views), [ctrl-text-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-text-boxes), [ctrl-drop](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-drop), [ctrl-radio-buttons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-radio-buttons), [ctrl-check-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-check-boxes), [ctrl-list-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-boxes), [inter-accessibility](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-accessibility), [ctrl-tree-views](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-tree-views), [ctrl-sliders](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-sliders), [text-ui](https://learn.microsoft.com/en-us/windows/win32/uxguide/text-ui)
  - Fluent: [basics-content-basics](https://learn.microsoft.com/en-us/windows/apps/design/basics/content-basics), [ui-controls-text-box](https://learn.microsoft.com/en-us/windows/apps/design/controls/text-box), [ui-controls-slider](https://learn.microsoft.com/en-us/windows/apps/design/controls/slider), [ui-controls-radio-button](https://learn.microsoft.com/en-us/windows/apps/design/controls/radio-button), [ui-controls-password-box](https://learn.microsoft.com/en-us/windows/apps/design/controls/password-box), [ui-controls-forms](https://learn.microsoft.com/en-us/windows/apps/design/controls/forms), [ui-controls-list-details](https://learn.microsoft.com/en-us/windows/apps/design/controls/list-details), [signature-experiences-typography](https://learn.microsoft.com/en-us/windows/apps/design/signature-experiences/typography)

### LAY-7

Content needed now and then goes in a popover beside its control, sized to its content; a dialog about one object opens near it.

- **Windows:** A dialog about one object opens beside it, offset down and to the right so the object stays visible.
- **macOS:** Content about one object is a popover pointing at it.
- **Sources:**
  - Apple: [popovers](https://developer.apple.com/design/human-interface-guidelines/popovers)
  - Windows 7: [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box)
  - Fluent: [ui-controls-infobar](https://learn.microsoft.com/en-us/windows/apps/design/controls/infobar), [ui-controls-dialogs-and-flyouts-index](https://learn.microsoft.com/en-us/windows/apps/design/controls/dialogs-and-flyouts/)

### LAY-8

Show a chart only when it makes a point, chosen by the question it answers, with its takeaway in words, honest axes and round ticks; show the data as a table when people only need the values.

- **Sources:**
  - Apple: [charts](https://developer.apple.com/design/human-interface-guidelines/charts), [charting-data](https://developer.apple.com/design/human-interface-guidelines/charting-data)

### LAY-9

Size controls, columns, lists and windows for their usual content: nothing people need is cut short where there is room, a button's words are never cut (it grows, wraps or its row stacks), a slightly larger control is better than a scroll bar, and running text keeps to 50 to 60 characters a line, never under 20. Leave a third more room (up to double for short words) for translated text, none for numbers, and size line and row heights for non-Latin scripts too. A window opens at the size its typical content needs, not near full screen; a dialog or a page of a flow never scrolls as a whole, and a flow keeps one page size. A list shows whole rows, three to about twenty.

- **Sources:**
  - Windows 7: [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [win-wizards](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-wizards), [win-window-mgt](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-window-mgt), [vis-layout](https://learn.microsoft.com/en-us/windows/win32/uxguide/vis-layout), [ctrl-list-views](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-views), [ctrl-text-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-text-boxes), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations), [ctrl-tree-views](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-tree-views), [text-ui](https://learn.microsoft.com/en-us/windows/win32/uxguide/text-ui), [vis-fonts](https://learn.microsoft.com/en-us/windows/win32/uxguide/vis-fonts), [win-property-win](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-property-win), [ctrl-list-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-boxes), [ctrl-drop](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-drop)
  - Fluent: [ui-controls-infobar](https://learn.microsoft.com/en-us/windows/apps/design/controls/infobar), [ui-controls-checkbox](https://learn.microsoft.com/en-us/windows/apps/design/controls/checkbox), [app-settings-guidelines-for-app-settings](https://learn.microsoft.com/en-us/windows/apps/design/app-settings/guidelines-for-app-settings), [ui-controls-buttons](https://learn.microsoft.com/en-us/windows/apps/design/controls/buttons), [ui-controls-text-box](https://learn.microsoft.com/en-us/windows/apps/design/controls/text-box), [ui-controls-combo-box](https://learn.microsoft.com/en-us/windows/apps/design/controls/combo-box), [ui-controls-radio-button](https://learn.microsoft.com/en-us/windows/apps/design/controls/radio-button), [ui-controls-lists](https://learn.microsoft.com/en-us/windows/apps/design/controls/lists), [signature-experiences-typography](https://learn.microsoft.com/en-us/windows/apps/design/signature-experiences/typography)

### LAY-10

Choose a flat or hierarchical structure by the content: fewer than eight pages viewed in any order, with no parent and child, are peers; more pages, a set order or a parent and child make a hierarchy, and peer links stay within one branch. Top-level sections go in a sidebar, or a row along the top for five or fewer, and the content is headed by the selected section's name. Back follows the reader's own history within the window, sits at the top leading corner, is disabled when there is nothing to go back to, and is never the only way to a place. Choosing the section already shown, switching between peers in one navigation element, moving through a list-and-details page and opening a dialog or popup are not history steps; Back first closes an open dialog, popup or a sidebar open over the content. A hierarchy deeper than two levels shows a breadcrumb: the path from the root, every crumb but the last navigates, the last does nothing, and crumbs that do not fit collapse into an ellipsis that lists them; two levels need only Back. Related pages link to each other directly, not only through their parent.

- **Sources:**
  - Fluent: [ui-controls-navigationview](https://learn.microsoft.com/en-us/windows/apps/design/controls/navigationview), [basics-titlebar-design](https://learn.microsoft.com/en-us/windows/apps/design/basics/titlebar-design), [ui-controls-buttons](https://learn.microsoft.com/en-us/windows/apps/design/controls/buttons), [ui-controls-breadcrumbbar](https://learn.microsoft.com/en-us/windows/apps/design/controls/breadcrumbbar), [basics-navigation-basics](https://learn.microsoft.com/en-us/windows/apps/design/basics/navigation-basics), [basics-app-silhouette](https://learn.microsoft.com/en-us/windows/apps/design/basics/app-silhouette), [layout-responsive-design](https://learn.microsoft.com/en-us/windows/apps/design/layout/responsive-design)

## Accessibility

### A11Y-1

Every element has a name a screen reader says, and the name is the words on screen, so voice control can use them. A control without words is named by what it does, in at most 150 characters, without "Click to": the role is spoken already.

- **Sources:**
  - Apple: [accessibility](https://developer.apple.com/design/human-interface-guidelines/accessibility), [icons](https://developer.apple.com/design/human-interface-guidelines/icons)
  - Windows 7: [inter-accessibility](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-accessibility), [ctrl-tooltips-and-infotips](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-tooltips-and-infotips), [ctrl-check-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-check-boxes), [ctrl-spin-controls](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-spin-controls), [ctrl-command-buttons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-command-buttons), [ctrl-radio-buttons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-radio-buttons)
  - Fluent: [accessibility-accessibility-overview](https://learn.microsoft.com/en-us/windows/apps/design/accessibility/accessibility-overview)

### A11Y-2

No distinction rests on colour alone, nor on bold or italic alone: the words make sense in plain type. Colour pairs, decorative ones included, stay distinguishable under common colour-vision deficiencies.

- **Sources:**
  - Apple: [accessibility](https://developer.apple.com/design/human-interface-guidelines/accessibility), [color](https://developer.apple.com/design/human-interface-guidelines/color), [toggles](https://developer.apple.com/design/human-interface-guidelines/toggles), [charts](https://developer.apple.com/design/human-interface-guidelines/charts)
  - Windows 7: [vis-fonts](https://learn.microsoft.com/en-us/windows/win32/uxguide/vis-fonts), [text-ui](https://learn.microsoft.com/en-us/windows/win32/uxguide/text-ui), [inter-accessibility](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-accessibility), [vis-color](https://learn.microsoft.com/en-us/windows/win32/uxguide/vis-color)
  - Fluent: [ui-controls-infobar](https://learn.microsoft.com/en-us/windows/apps/design/controls/infobar), [accessibility-designing-inclusive-software](https://learn.microsoft.com/en-us/windows/apps/design/accessibility/designing-inclusive-software), [signature-experiences-color](https://learn.microsoft.com/en-us/windows/apps/design/signature-experiences/color), [accessibility-accessibility-overview](https://learn.microsoft.com/en-us/windows/apps/design/accessibility/accessibility-overview)

### A11Y-3

Text and controls meet contrast minimums in every theme: text at least 5:1 wherever the palette tests show it costs little, else 4.5:1, and 3:1 for large text (18 pt, or 14 pt bold). High contrast is Kvit's own high-contrast table, switched on by the desktop's high-contrast setting; the title bar follows high contrast and light or dark.

- **Sources:**
  - Apple: [accessibility](https://developer.apple.com/design/human-interface-guidelines/accessibility), [color](https://developer.apple.com/design/human-interface-guidelines/color), [dark-mode](https://developer.apple.com/design/human-interface-guidelines/dark-mode)
  - Windows 7: [cmd-toolbars](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-toolbars), [inter-accessibility](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-accessibility), [ctrl-links](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-links), [vis-color](https://learn.microsoft.com/en-us/windows/win32/uxguide/vis-color)
  - Fluent: [basics-titlebar-design](https://learn.microsoft.com/en-us/windows/apps/design/basics/titlebar-design), [accessibility-designing-inclusive-software](https://learn.microsoft.com/en-us/windows/apps/design/accessibility/designing-inclusive-software), [signature-experiences-color](https://learn.microsoft.com/en-us/windows/apps/design/signature-experiences/color), [style-acrylic](https://learn.microsoft.com/en-us/windows/apps/design/style/acrylic), [accessibility-accessibility-overview](https://learn.microsoft.com/en-us/windows/apps/design/accessibility/accessibility-overview)

### A11Y-4

The interface works at every interface size: headings stay above body text, layouts reflow rather than clip, and information-carrying symbols grow with text.

- **Windows:** Also test at 100, 125 and 150 percent display scaling for clipped controls and text and stretched images. The interface, title bar included, also follows the system's text-size setting.
- **macOS:** The general rule.
- **Sources:**
  - Apple: [accessibility](https://developer.apple.com/design/human-interface-guidelines/accessibility), [typography](https://developer.apple.com/design/human-interface-guidelines/typography), [layout](https://developer.apple.com/design/human-interface-guidelines/layout), [text-views](https://developer.apple.com/design/human-interface-guidelines/text-views)
  - Windows 7: [vis-layout](https://learn.microsoft.com/en-us/windows/win32/uxguide/vis-layout), [win-window-mgt](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-window-mgt), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations), [inter-accessibility](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-accessibility), [vis-fonts](https://learn.microsoft.com/en-us/windows/win32/uxguide/vis-fonts)
  - Fluent: [basics-titlebar-design](https://learn.microsoft.com/en-us/windows/apps/design/basics/titlebar-design), [accessibility-designing-inclusive-software](https://learn.microsoft.com/en-us/windows/apps/design/accessibility/designing-inclusive-software), [accessibility-accessibility-overview](https://learn.microsoft.com/en-us/windows/apps/design/accessibility/accessibility-overview)

### A11Y-5

Never carry meaning by sound or animation alone. Nothing flashes between 2 and 55 times a second; the app's sounds stay between 500 and 3000 Hz and follow the system's volume.

- **Sources:**
  - Apple: [accessibility](https://developer.apple.com/design/human-interface-guidelines/accessibility), [feedback](https://developer.apple.com/design/human-interface-guidelines/feedback), [notifications](https://developer.apple.com/design/human-interface-guidelines/notifications), [charts](https://developer.apple.com/design/human-interface-guidelines/charts)
  - Windows 7: [inter-accessibility](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-accessibility)

### A11Y-6

Charts are readable by a screen reader: an overview of kind and axes, each mark named context first, series named by meaning, a sensible keyboard route through values.

- **Sources:**
  - Apple: [charting-data](https://developer.apple.com/design/human-interface-guidelines/charting-data), [charts](https://developer.apple.com/design/human-interface-guidelines/charts)

### A11Y-7

Treat accessibility as a requirement from the start: run the automated checks on every build, and test the core tasks by hand with a screen reader, keyboard only and the system's accommodations, and with people who rely on them.

- **Sources:**
  - Apple: [accessibility](https://developer.apple.com/design/human-interface-guidelines/accessibility), [inclusion](https://developer.apple.com/design/human-interface-guidelines/inclusion), [design-principles](https://developer.apple.com/design/human-interface-guidelines/design-principles)
  - Windows 7: [inter-accessibility](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-accessibility), [vis-color](https://learn.microsoft.com/en-us/windows/win32/uxguide/vis-color)
  - Fluent: [usability-index](https://learn.microsoft.com/en-us/windows/apps/design/usability/), [accessibility-designing-inclusive-software](https://learn.microsoft.com/en-us/windows/apps/design/accessibility/designing-inclusive-software), [accessibility-accessibility-overview](https://learn.microsoft.com/en-us/windows/apps/design/accessibility/accessibility-overview)

### A11Y-8

What the screen shows, the screen reader gets: text is drawn as text (never inside a picture, built from characters or drawn over a progress bar); each label is tied to its control and never wraps around it as a sentence; a group shown by placement is declared as a group; each option in a group reports whether it is chosen and its place (2 of 5); a notice or badge that appears or changes is announced, a badge as part of the focusable control it sits on; and every focus change raises the event screen readers follow.

- **Sources:**
  - Windows 7: [inter-accessibility](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-accessibility), [progress-bars](https://learn.microsoft.com/en-us/windows/win32/uxguide/progress-bars), [vis-layout](https://learn.microsoft.com/en-us/windows/win32/uxguide/vis-layout)
  - Fluent: [ui-controls-infobar](https://learn.microsoft.com/en-us/windows/apps/design/controls/infobar), [ui-controls-info-badge](https://learn.microsoft.com/en-us/windows/apps/design/controls/info-badge), [accessibility-designing-inclusive-software](https://learn.microsoft.com/en-us/windows/apps/design/accessibility/designing-inclusive-software), [ui-controls-radio-button](https://learn.microsoft.com/en-us/windows/apps/design/controls/radio-button), [ui-controls-forms](https://learn.microsoft.com/en-us/windows/apps/design/controls/forms), [accessibility-accessibility-overview](https://learn.microsoft.com/en-us/windows/apps/design/accessibility/accessibility-overview)

## Consistency

### CON-1

One command or feature has one name, symbol and shortcut, spelled and capitalised the same, everywhere it appears: menu, button, tooltip, tray, shortcut list, help. Two different commands never share a name. A window a command opens is titled with the command's words; on Windows a dialog's title is its main instruction (WIN-6), which uses the command's verb where it names the action.

- **Sources:**
  - Apple: [writing](https://developer.apple.com/design/human-interface-guidelines/writing), [menus](https://developer.apple.com/design/human-interface-guidelines/menus)
  - Windows 7: [cmd-menus](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-menus), [text-ui](https://learn.microsoft.com/en-us/windows/win32/uxguide/text-ui), [ctrl-command-buttons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-command-buttons), [text-style-tone](https://learn.microsoft.com/en-us/windows/win32/uxguide/text-style-tone), [cmd-toolbars](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-toolbars), [winenv-help](https://learn.microsoft.com/en-us/windows/win32/uxguide/winenv-help)
  - Fluent: [ui-controls-commanding](https://learn.microsoft.com/en-us/windows/apps/design/controls/commanding)

### CON-2

One symbol has one meaning in an app, and a standard action uses its standard symbol.

- **Sources:**
  - Apple: [buttons](https://developer.apple.com/design/human-interface-guidelines/buttons), [menus](https://developer.apple.com/design/human-interface-guidelines/menus), [context-menus](https://developer.apple.com/design/human-interface-guidelines/context-menus), [icons](https://developer.apple.com/design/human-interface-guidelines/icons), [rating-indicators](https://developer.apple.com/design/human-interface-guidelines/rating-indicators), [toolbars](https://developer.apple.com/design/human-interface-guidelines/toolbars)
  - Windows 7: [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [mess-warn](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-warn), [ctrl-progressive-disclosure-controls](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-progressive-disclosure-controls), [vis-std-icons](https://learn.microsoft.com/en-us/windows/win32/uxguide/vis-std-icons), [ctrl-links](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-links)
  - Fluent: [ui-controls-infobar](https://learn.microsoft.com/en-us/windows/apps/design/controls/infobar)

### CON-3

A component behaves the same everywhere; a custom-drawn control (such as the Kvit menu) answers to the same keys and clicks as the system's.

- **Sources:**
  - Apple: [design-principles](https://developer.apple.com/design/human-interface-guidelines/design-principles), [menus](https://developer.apple.com/design/human-interface-guidelines/menus), [color-wells](https://developer.apple.com/design/human-interface-guidelines/color-wells), [context-menus](https://developer.apple.com/design/human-interface-guidelines/context-menus), [inclusion](https://developer.apple.com/design/human-interface-guidelines/inclusion)
  - Windows 7: [ctrl-list-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-boxes), [ctrl-progressive-disclosure-controls](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-progressive-disclosure-controls), [inter-accessibility](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-accessibility)
  - Fluent: [accessibility-designing-inclusive-software](https://learn.microsoft.com/en-us/windows/apps/design/accessibility/designing-inclusive-software)

### CON-4

Feel native on each platform. Keep content and controls in the same places across platforms, sizes and similar windows. Do similar things the same way: a recurring field keeps its label and place, a similar choice uses the kind of control its neighbours use, required fields are marked one way, with an asterisk after the label on every system, and similar objects all have descriptive tips or none do.

- **Sources:**
  - Apple: [design-principles](https://developer.apple.com/design/human-interface-guidelines/design-principles), [toolbars](https://developer.apple.com/design/human-interface-guidelines/toolbars), [search-fields](https://developer.apple.com/design/human-interface-guidelines/search-fields)
  - Windows 7: [ctrl-command-links](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-command-links), [ctrl-drop](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-drop), [ctrl-radio-buttons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-radio-buttons), [ctrl-check-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-check-boxes), [ctrl-spin-controls](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-spin-controls), [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [win-property-win](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-property-win), [vis-layout](https://learn.microsoft.com/en-us/windows/win32/uxguide/vis-layout), [ctrl-tooltips-and-infotips](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-tooltips-and-infotips), [ctrl-search-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-search-boxes)
  - Fluent: [ui-controls-command-bar](https://learn.microsoft.com/en-us/windows/apps/design/controls/command-bar), [basics-navigation-basics](https://learn.microsoft.com/en-us/windows/apps/design/basics/navigation-basics), [ui-controls-forms](https://learn.microsoft.com/en-us/windows/apps/design/controls/forms), [design-principles](https://learn.microsoft.com/en-us/windows/apps/design/design-principles)

### CON-5

Follow the desktop's settings (appearance, contrast, motion, scrolling, hover and message timing) by default and do not copy them into app settings.

- **Windows:** Tooltip delay and display time are multiples of the system's hover time and message duration (SPI_GETMOUSEHOVERTIME, SPI_GETMESSAGEDURATION), not fixed times.
- **Sources:**
  - Apple: [dark-mode](https://developer.apple.com/design/human-interface-guidelines/dark-mode), [settings](https://developer.apple.com/design/human-interface-guidelines/settings)
  - Windows 7: [ctrl-tooltips-and-infotips](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-tooltips-and-infotips), [inter-accessibility](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-accessibility), [vis-color](https://learn.microsoft.com/en-us/windows/win32/uxguide/vis-color), [inter-mouse](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-mouse)
  - Fluent: [style-mica](https://learn.microsoft.com/en-us/windows/apps/design/style/mica), [accessibility-designing-inclusive-software](https://learn.microsoft.com/en-us/windows/apps/design/accessibility/designing-inclusive-software), [design-principles](https://learn.microsoft.com/en-us/windows/apps/design/design-principles), [app-settings-guidelines-for-app-settings](https://learn.microsoft.com/en-us/windows/apps/design/app-settings/guidelines-for-app-settings), [signature-experiences-color](https://learn.microsoft.com/en-us/windows/apps/design/signature-experiences/color)

### CON-6

A colour has one meaning across the app, one colour marks what can be acted on, and a colour given to data stays with that data when the theme changes. Readers may colour their own categories (labels, tags) from the chart ramp's named steps, and choose colours nowhere else.

- **Sources:**
  - Apple: [color](https://developer.apple.com/design/human-interface-guidelines/color), [inclusion](https://developer.apple.com/design/human-interface-guidelines/inclusion)
  - Windows 7: [vis-color](https://learn.microsoft.com/en-us/windows/win32/uxguide/vis-color), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations), [winenv-notification](https://learn.microsoft.com/en-us/windows/win32/uxguide/winenv-notification), [ctrl-status-bars](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-status-bars)
  - Fluent: [signature-experiences-color](https://learn.microsoft.com/en-us/windows/apps/design/signature-experiences/color)

### CON-7

Charts with the same purpose use the same type and wording across the app; familiar chart forms first.

- **Sources:**
  - Apple: [charting-data](https://developer.apple.com/design/human-interface-guidelines/charting-data), [charts](https://developer.apple.com/design/human-interface-guidelines/charts)

### CON-8

File names are shown without extensions unless the reader chose otherwise.

- **Sources:**
  - Apple: [file-management](https://developer.apple.com/design/human-interface-guidelines/file-management), [icons](https://developer.apple.com/design/human-interface-guidelines/icons)
  - Windows 7: [exper-printing](https://learn.microsoft.com/en-us/windows/win32/uxguide/exper-printing)

## Help

### HLP-1

Every symbol-only control shows a short tooltip on hover and on keyboard focus: one string, its verb-led name plus the optional Explanation line. It stays while the pointer moves onto it, goes when pointer and focus have left, and Escape dismisses it without moving focus when no popup is open; with a popup open, Escape closes the popup.

- **Windows:** Ctrl also dismisses an open tooltip (Windows 11). The tooltip adds the control's shortcut in parentheses after its name.
- **Sources:**
  - Apple: [buttons](https://developer.apple.com/design/human-interface-guidelines/buttons), [segmented-controls](https://developer.apple.com/design/human-interface-guidelines/segmented-controls), [sliders](https://developer.apple.com/design/human-interface-guidelines/sliders)
  - Windows 7: [ctrl-tooltips-and-infotips](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-tooltips-and-infotips), [ctrl-progressive-disclosure-controls](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-progressive-disclosure-controls), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations), [cmd-toolbars](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-toolbars), [winenv-notification](https://learn.microsoft.com/en-us/windows/win32/uxguide/winenv-notification), [ctrl-status-bars](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-status-bars)
  - Fluent: [ui-controls-tooltips](https://learn.microsoft.com/en-us/windows/apps/design/controls/tooltips), [ui-controls-command-bar-flyout](https://learn.microsoft.com/en-us/windows/apps/design/controls/command-bar-flyout)

### HLP-2

A tooltip is short, static, supplemental text beside what it explains, shown only when the reader hovers, focuses or presses, never on its own (UI.ShowTooltip is for the gallery and tests only): never over it, nor over the next item in its row or column. Its text wraps, never cut short. Nothing in it can be clicked or looks clickable, and it holds no error or changing status (a tray icon's tip excepted) and nothing essential or worth printing. A control that needs a long tooltip needs redesigning; a longer explanation goes in a Hint the reader opens. A link's tooltip says where it leads (CTL-26); any further explanation goes beside the link or in that tooltip, not both.

- **Windows:** Objects such as files and list items may also show a longer infotip describing them on hover; it is supplemental, never essential, and where such tips could distract the reader can turn them off.
- **Sources:**
  - Apple: [offering-help](https://developer.apple.com/design/human-interface-guidelines/offering-help)
  - Windows 7: [ctrl-tooltips-and-infotips](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-tooltips-and-infotips), [ctrl-links](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-links), [winenv-notification](https://learn.microsoft.com/en-us/windows/win32/uxguide/winenv-notification), [ctrl-balloons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-balloons), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations), [ctrl-tree-views](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-tree-views), [ctrl-progressive-disclosure-controls](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-progressive-disclosure-controls)
  - Fluent: [ui-controls-annotated-scrollbar](https://learn.microsoft.com/en-us/windows/apps/design/controls/annotated-scrollbar), [in-app-help-in-app-help](https://learn.microsoft.com/en-us/windows/apps/design/in-app-help/in-app-help), [ui-controls-tooltips](https://learn.microsoft.com/en-us/windows/apps/design/controls/tooltips), [ui-controls-dialogs-and-flyouts-flyouts](https://learn.microsoft.com/en-us/windows/apps/design/controls/dialogs-and-flyouts/flyouts)

### HLP-3

Put what people need in the window itself: explain with clear labels first, then a short line of text, and a help link last; a page or message is complete without help. Help in the window concerns what the reader is doing now, matches the input they use, explains what a control does in this app, and closes in one step.

- **Sources:**
  - Apple: [offering-help](https://developer.apple.com/design/human-interface-guidelines/offering-help)
  - Windows 7: [winenv-help](https://learn.microsoft.com/en-us/windows/win32/uxguide/winenv-help), [win-property-win](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-property-win), [mess-error](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-error), [win-wizards](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-wizards), [how-to-design-desktop-ux](https://learn.microsoft.com/en-us/windows/win32/uxguide/how-to-design-desktop-ux), [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations)
  - Fluent: [in-app-help-guidelines-for-app-help](https://learn.microsoft.com/en-us/windows/apps/design/in-app-help/guidelines-for-app-help), [in-app-help-external-help](https://learn.microsoft.com/en-us/windows/apps/design/in-app-help/external-help), [in-app-help-in-app-help](https://learn.microsoft.com/en-us/windows/apps/design/in-app-help/in-app-help), [in-app-help-instructional-ui](https://learn.microsoft.com/en-us/windows/apps/design/in-app-help/instructional-ui)

### HLP-4

Teaching tips use a Tip (anchored, non-blocking, dismissable); Spotlight stays for tours. Tips are few and short, shown near what they explain, only to people who have not used the feature, at most one at a time and spread across sessions, never selling anything. A tip points out a feature that is not obvious, or a new or changed one; never the basics, what people work out alone, or a complex feature, which help covers. It holds nothing needed that is not also elsewhere, no error or status, and no video, audio or large picture. It covers and blocks nothing and can be ignored; once shown it is not shown again, and a setting can bring tips back. In an area that scrolls a tip has no close button, and closes on a scroll or any other use. Anywhere else it has one, and a tip whose close button cannot be shown is not shown.

- **Windows:** A tip about one element points at it from above where it fits; a tip about nothing in particular sits centred at the bottom of the window, pointing at nothing. It has a close button (an X by its title, or a worded Close at the bottom) and at most one action button.
- **Sources:**
  - Apple: [offering-help](https://developer.apple.com/design/human-interface-guidelines/offering-help), [onboarding](https://developer.apple.com/design/human-interface-guidelines/onboarding)
  - Windows 7: [exper-first-exper](https://learn.microsoft.com/en-us/windows/win32/uxguide/exper-first-exper)
  - Fluent: [ui-controls-infobar](https://learn.microsoft.com/en-us/windows/apps/design/controls/infobar), [in-app-help-guidelines-for-app-help](https://learn.microsoft.com/en-us/windows/apps/design/in-app-help/guidelines-for-app-help), [ui-controls-dialogs-and-flyouts-teaching-tip](https://learn.microsoft.com/en-us/windows/apps/design/controls/dialogs-and-flyouts/teaching-tip), [in-app-help-in-app-help](https://learn.microsoft.com/en-us/windows/apps/design/in-app-help/in-app-help), [in-app-help-instructional-ui](https://learn.microsoft.com/en-us/windows/apps/design/in-app-help/instructional-ui)

### HLP-5

First run asks only what is required and has no safe default; everything else starts from good defaults that can be changed in settings, and a feature is set up in context when first used. An introduction is short, lets people try the thing, can be skipped, stays reachable later, explains the app not the system, goes from simple personal choices to technical ones, and shows one surface at a time.

- **Sources:**
  - Apple: [onboarding](https://developer.apple.com/design/human-interface-guidelines/onboarding), [inclusion](https://developer.apple.com/design/human-interface-guidelines/inclusion), [charting-data](https://developer.apple.com/design/human-interface-guidelines/charting-data)
  - Windows 7: [exper-first-exper](https://learn.microsoft.com/en-us/windows/win32/uxguide/exper-first-exper), [inter-accessibility](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-accessibility)

### HLP-6

Help is reached from where it is needed, the same way throughout the app, and opens the one topic for that place, leaving the window open. Add it only where a topic says something the window cannot: never a search, a list of links or an FAQ, and never a generic Help or Troubleshoot button. Help topics are HTML pages shipped with the app and opened in the system browser at the topic; help on the web is only for detailed tutorials and topics too large for the app, and a link to it says it goes online.

- **Windows:** A text link worded as the question it answers, a complete sentence ending only in a question mark, saying when it goes online; at the bottom of the content area, or under the group it concerns; never a button, a disclosure, a "Learn more" link or a title-bar question mark. Where no topic exists for the place, a link to a help home organised by categories is acceptable.
- **macOS:** The round question-mark button, uncaptioned, one per window, opening the topic for that window.
- **Sources:**
  - Apple: [buttons](https://developer.apple.com/design/human-interface-guidelines/buttons), [alerts](https://developer.apple.com/design/human-interface-guidelines/alerts)
  - Windows 7: [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [win-wizards](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-wizards), [win-property-win](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-property-win), [winenv-help](https://learn.microsoft.com/en-us/windows/win32/uxguide/winenv-help), [mess-error](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-error), [ctrl-command-buttons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-command-buttons), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations), [ctrl-links](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-links)
  - Fluent: [in-app-help-guidelines-for-app-help](https://learn.microsoft.com/en-us/windows/apps/design/in-app-help/guidelines-for-app-help), [usability-index](https://learn.microsoft.com/en-us/windows/apps/design/usability/), [in-app-help-external-help](https://learn.microsoft.com/en-us/windows/apps/design/in-app-help/external-help), [in-app-help-in-app-help](https://learn.microsoft.com/en-us/windows/apps/design/in-app-help/in-app-help)

### HLP-7

When text points to a setting, give a link that opens it rather than describing the path.

- **Sources:**
  - Apple: [writing](https://developer.apple.com/design/human-interface-guidelines/writing)
  - Fluent: [app-settings-guidelines-for-app-settings](https://learn.microsoft.com/en-us/windows/apps/design/app-settings/guidelines-for-app-settings), [in-app-help-instructional-ui](https://learn.microsoft.com/en-us/windows/apps/design/in-app-help/instructional-ui)

### HLP-8

Help topics are HTML pages shipped with the app (HLP-6). They cover the top tasks in normal use, the way most people do them, not every feature or what the window already says. Each topic leads to something people can do and is written for scanning: numbered steps, tables for reference, subheadings, short lists. It names interface items by their exact words in bold, and messages by their main instruction. Topics are found through contents, an index and search under everyday words, are as accessible as the app, and one topic lists every keyboard shortcut and accessibility option. Tutorials cover only advanced work, are kept apart from task topics, and are linked from a list of tutorials and from the topics they relate to.

- **Windows:** Help names the kind of control with its words (the **Export** button, the **File** menu) and uses Windows terms: select for buttons, commands and list items whatever the input (click, double-click, right-click and drag only where the action needs a mouse); select and clear a check box; context menu (not shortcut menu); unavailable (not dimmed or greyed); access keys (not mnemonics); pointer (not cursor); the menu bar; a tip (not tool tip); a message (not error message). Apart from select, the terms come from the Windows 7 guide.
- **macOS:** Help names an item by its words without naming its kind of control. Apple's help-writing terms were not among the sources; use Apple's own terms for the same items.
- **Sources:**
  - Windows 7: [inter-accessibility](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-accessibility), [ctrl-text-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-text-boxes), [winenv-help](https://learn.microsoft.com/en-us/windows/win32/uxguide/winenv-help), [mess-error](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-error), [mess-confirm](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-confirm), [mess-notif](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-notif), [ctrl-balloons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-balloons), [exper-printing](https://learn.microsoft.com/en-us/windows/win32/uxguide/exper-printing), [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [mess-warn](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-warn), [ctrl-check-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-check-boxes), [win-property-win](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-property-win), [ctrl-list-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-boxes), [ctrl-progressive-disclosure-controls](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-progressive-disclosure-controls), [cmd-toolbars](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-toolbars), [ctrl-command-buttons](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-command-buttons), [ctrl-tree-views](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-tree-views), [ctrl-links](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-links), [ctrl-sliders](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-sliders), [cmd-menus](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-menus), [ctrl-command-links](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-command-links), [ctrl-list-views](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-views), [ctrl-tooltips-and-infotips](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-tooltips-and-infotips), [inter-mouse](https://learn.microsoft.com/en-us/windows/win32/uxguide/inter-mouse), [ctrl-search-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-search-boxes)
  - Fluent: [in-app-help-guidelines-for-app-help](https://learn.microsoft.com/en-us/windows/apps/design/in-app-help/guidelines-for-app-help), [in-app-help-external-help](https://learn.microsoft.com/en-us/windows/apps/design/in-app-help/external-help), [in-app-help-in-app-help](https://learn.microsoft.com/en-us/windows/apps/design/in-app-help/in-app-help)

## Other

### OTH-1

Examples, pictures and features suit everyone: varied people, everyday settings, no gendered figures for unspecified people, no assumptions about shared experiences. Colours and symbols are checked for what they mean in the cultures the app serves.

- **Sources:**
  - Apple: [inclusion](https://developer.apple.com/design/human-interface-guidelines/inclusion), [icons](https://developer.apple.com/design/human-interface-guidelines/icons)
  - Fluent: [signature-experiences-color](https://learn.microsoft.com/en-us/windows/apps/design/signature-experiences/color), [iconography-index](https://learn.microsoft.com/en-us/windows/apps/design/iconography/)

### OTH-2

Numbers, dates, times and money follow the reader's locale, with the long date form where the detail helps (a deadline) and the short one where space is tight; descriptions use real numbers and spelled-out dates and units.

- **Sources:**
  - Apple: [inclusion](https://developer.apple.com/design/human-interface-guidelines/inclusion), [text-fields](https://developer.apple.com/design/human-interface-guidelines/text-fields), [right-to-left](https://developer.apple.com/design/human-interface-guidelines/right-to-left)
  - Windows 7: [text-ui](https://learn.microsoft.com/en-us/windows/win32/uxguide/text-ui), [ctrl-text-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-text-boxes)

### OTH-3

Collect only what is needed and keep private things off screens others may see.

- **Sources:**
  - Apple: [design-principles](https://developer.apple.com/design/human-interface-guidelines/design-principles), [searching](https://developer.apple.com/design/human-interface-guidelines/searching)

### OTH-4

Choose defaults that are safe, secure and private first and otherwise suit most people. Keep settings few, about four or five where possible: only the properties people need, meaningful bundles (a theme) rather than many single settings, and nothing that can be detected. Anything that shares information, changes the system or desktop, adds software or accepts legal terms is opt-in, with nothing preselected.

- **Sources:**
  - Apple: [settings](https://developer.apple.com/design/human-interface-guidelines/settings)
  - Windows 7: [exper-first-exper](https://learn.microsoft.com/en-us/windows/win32/uxguide/exper-first-exper), [how-to-design-desktop-ux](https://learn.microsoft.com/en-us/windows/win32/uxguide/how-to-design-desktop-ux), [win-property-win](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-property-win), [top-violations](https://learn.microsoft.com/en-us/windows/win32/uxguide/top-violations), [win-dialog-box](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-dialog-box), [ctrl-check-boxes](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-check-boxes), [ctrl-list-views](https://learn.microsoft.com/en-us/windows/win32/uxguide/ctrl-list-views), [mess-confirm](https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-confirm), [win-wizards](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-wizards), [cmd-toolbars](https://learn.microsoft.com/en-us/windows/win32/uxguide/cmd-toolbars), [winenv-notification](https://learn.microsoft.com/en-us/windows/win32/uxguide/winenv-notification)
  - Fluent: [app-settings-guidelines-for-app-settings](https://learn.microsoft.com/en-us/windows/apps/design/app-settings/guidelines-for-app-settings)

### OTH-5

Design judgment: serve the product's purpose, make the few common features excellent, let people move freely, and let nothing slow the task. Start with the simplest design that works and remove every element and word the main tasks do not need; fix a confusing feature by redesigning it, not by putting a guided flow in front of it; a simple task that needs a deeply nested or very wide structure is redesigned.

- **Sources:**
  - Apple: [design-principles](https://developer.apple.com/design/human-interface-guidelines/design-principles), [designing-for-macos](https://developer.apple.com/design/human-interface-guidelines/designing-for-macos)
  - Windows 7: [win-wizards](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-wizards), [vis-layout](https://learn.microsoft.com/en-us/windows/win32/uxguide/vis-layout), [how-to-design-desktop-ux](https://learn.microsoft.com/en-us/windows/win32/uxguide/how-to-design-desktop-ux), [win-property-win](https://learn.microsoft.com/en-us/windows/win32/uxguide/win-property-win), [text-ui](https://learn.microsoft.com/en-us/windows/win32/uxguide/text-ui)
  - Fluent: [accessibility-designing-inclusive-software](https://learn.microsoft.com/en-us/windows/apps/design/accessibility/designing-inclusive-software), [basics-navigation-basics](https://learn.microsoft.com/en-us/windows/apps/design/basics/navigation-basics), [in-app-help-instructional-ui](https://learn.microsoft.com/en-us/windows/apps/design/in-app-help/instructional-ui), [design-principles](https://learn.microsoft.com/en-us/windows/apps/design/design-principles)
