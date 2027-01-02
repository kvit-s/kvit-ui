# Reviewer checklist

For a reviewer agent that looks at screenshots of a Kvit screen together with the screen reader's list of its controls (role, name, description, state). Each item names its rules (rules.md) and says what a failure looks like.

One screenshot of a screen at rest does not settle every item. Some need more:

- a screenshot with the menu open: items 7, 8 and 15 to 20;
- the tooltip, shown by hovering over the control: items 3, 9, 13 and 47;
- a press, and what it does: items 5, 7, 8, 20, 27, 32 and 47;
- the screen as it is just after opening, before any key or click: item 36;
- Alt held down on the Windows form: item 35;
- the app's other screens: items 15, 44 and 45.

When the evidence for an item is missing, report the item as undecided and say what is needed; do not pass or fail it. In a test, `Session.WriteWords` writes a picture of the screen with its words numbered, and a list saying for each whether it is drawn or shown on hover, its state and what it does.

`uitest` checks what can be counted or looked up, so an app whose tests call these needs a reviewer only for the rest of each item:

- `Session.CheckLabels`: a command's first word, length, articles and capitals, a dialog's title, button words and safe button, the length and nesting of menus, access keys, and the length of a macOS tooltip;
- `Session.CheckNamed`: a control with no role or name;
- `Session.CheckReach`: what is cut off in the smallest window;
- `uitest.CheckApp`, over all screens: one command under two names, one symbol for two meanings, and a command on no visible command surface.

What is left is whether the words are true, specific and clear, and whether things are where people look for them.

Before starting, note which platform form the screenshot is in (Windows and Linux, or macOS): items marked **[form]** differ between the two, and rules.md gives both.

Report each failure as: item number, the control (its name from the list), what is wrong, and the fix in the screen's own words.

## Labels

1. **Every command label is a verb that names its result.** WRD-1. Fails: a button or menu item that is a statement or a description ("The data is right", "Rows shown"), or a generic verb where a specific one exists ("Manage", "Configure", "Do it"). Standard verbless labels (Settings, About, New, Next) are fine.
2. **Command labels are one to three words.** WRD-2. Fails: any button or menu item with four or more words, or a button over 26 characters ("Take the new default", "Save to the workspace"), or a sentence on a button. A toolbar button's label is preferably one word.
3. **No articles or possessives on labels, menu items or tooltips.** WRD-3. Fails: "Close the preview", "Add the rows shown", "Use the shipped default", "Your settings".
4. **Confirming buttons name the action.** WRD-7 **[form]**. Fails: OK, Confirm or Yes on a button that inserts, imports, deletes or sends. On the Windows form, OK is right only on a properties dialog of one object, and Yes/No only as a pair where no specific answer is possible. On the macOS form a properties dialog has Save.
5. **The abandoning button is Cancel, and Cancel undoes nothing that already happened.** WRD-8 **[form]**. Fails: "Never mind", "Go back", "Dismiss" on a dialog's abandoning button; Cancel shown after the work is done (it should read Close, or Done where a flow, sheet or popover ends on the macOS form); Cancel on running work that can no longer be undone (it should read Stop).
6. **Capitalisation follows the form and is the same for every label of a kind.** WRD-6 **[form]**. Fails on Windows and Linux: Title Case anywhere, window and dialog titles included. Fails on macOS: sentence case on a menu item or button. Fails everywhere: a menu that mixes the two ("Quick Capture…" beside "Quick capture note…").
7. **Ellipsis exactly where the command asks for more.** WRD-4 **[form]**. Fails: a command that needs an answer in a dialog, chooser or confirmation without "…"; a command that acts at once with one; on the Windows form, a command that only shows a window (About, Settings, Properties) with one; three full stops instead of the ellipsis character.
8. **The label fits what the control does.** WRD-10, WRD-1 **[form]**. Fails: on the macOS form, "Delete…" that moves to the trash (it should read "Move to Trash…"); on the Windows form, "Delete…" that does so when neither its confirmation nor its undo says where the item went; on both, "Close agent" that opens a browser, "Add the rows shown" that selects all.
9. **Tooltips say what the control does, briefly.** WRD-13, WRD-30, HLP-2 **[form]**. Fails: a tooltip that repeats a visible label, narrates ("Opens every changed file" for "Open every changed file"), explains how to operate the control ("Click to…"), or, on the macOS form, has a first line over about 60 characters or ending with a full stop. A second line that explains more is fine. On the Windows form the tooltip of a symbol-only control is its name, with the shortcut in parentheses.
10. **No implementation words.** WRD-23. Fails: "popover", "modal", "pane", "list view", "text box", "agent session object" in visible text.
11. **Plain, calm words.** WRD-14, WRD-15, WRD-28. Fails: "we" or "you" as the subject of a problem ("We couldn't…", "You entered…"), "Oops", exclamation marks, italics for emphasis, "invalid", "illegal", "fatal", "abort", "failed to", jargon without a definition; a passive that hides what the reader must do ("The file must be saved first" for "Save the file first"); a thing given a person's or a figurative verb to avoid a passive ("Kvit leaves the rail" for "Kvit is removed from the rail").

## Symbols and text

12. **Symbols for familiar actions, words for the rest.** CMD-22. Fails: a text button made of letters or punctuation standing in for a symbol ("B", "I", "U", "S", "<>", "H", "+ Insert"); an unfamiliar symbol with no words where one or two words would say it.
13. **Every symbol-only control has a name and a tooltip.** A11Y-1, HLP-1. Fails: in the controls list, a button whose name is empty, a symbol name ("x", "chevron"), or a different word from its tooltip.
14. **One symbol, one meaning.** CON-2. Fails: the same symbol on two controls on this screen that do different things (an X that archives beside an X that closes); a standard action with a non-standard symbol (a trash can that archives).

## Commands and menus

15. **Every command on the screen is also on a visible command surface.** CMD-1 **[form]**. Fails on macOS: a button or context-menu command with no menu-bar item. Fails on Windows and Linux: a command reachable only from a context menu or a hover button, in neither the menu bar nor the toolbar and its More menu.
16. **Menus show their shortcuts.** KEY-14, KEY-2. Fails: Save, New, Find, Close, Undo or Copy in a menu with no shortcut beside it; a context menu showing shortcuts on the macOS form (CMD-11).
17. **Standard menus in the standard order, standard items where people look.** CMD-2, CMD-3, CMD-4, CMD-5, WIN-16 **[form]**. Fails on Windows and Linux: "Options" or "Preferences" instead of Settings; Settings opening a dialog with OK and Cancel instead of a page that applies at once; Settings anywhere but last in the sidebar, last in the More menu, on the toolbar, or last in Tools where there is a menu bar and no sidebar; About in the Help menu instead of as the last page of Settings; Quit instead of Exit. Fails on macOS: Settings or About outside the app menu, "Preferences" instead of "Settings…", Exit instead of Quit.
18. **Menus are grouped and short.** CMD-10, CMD-12, CMD-13 **[form]**. Fails: a context menu over about 15 lines or four groups; a submenu inside a submenu; unrelated commands in one group.
19. **A destructive item is last, after a separator.** CMD-23. Fails: Delete in the middle of a menu, or directly under an ordinary item with no separator.
20. **A toggle says what it does in each state.** WRD-12 **[form]**. Fails on macOS: a menu item reading "Sidebar" that hides it. Fails on Windows: "Show status bar" that becomes "Hide status bar" instead of keeping its name and a tick.
21. **The screen's main actions are visible, one of them primary.** CTL-1, CMD-17. Fails: two or more primary (accent) buttons in one region; the main action hidden in a "More" menu; a menu button with one or two items.

## Dialogs

22. **Buttons in the platform's order.** WIN-1 **[form]**. Fails on Windows and Linux: the safe button (Cancel, Close) anywhere but the right end, or the main action not first (in a properties dialog, Apply comes after Cancel). Fails on macOS: the default button not at the trailing end.
23. **A default only where one answer is clearly likely and safe.** KEY-6 **[form]**. Fails: a destructive button drawn as the default; on macOS, an informing or confirming dialog whose likely answer is not the default.
24. **A dialog asks one thing, in its title.** WRD-26, MSG-4, WIN-6, WIN-2 **[form]**. Fails: a title that is "Error", "Warning", "Confirm", the app's name or the command's name; a question buried in the detail; two questions in one dialog; on the Windows form, a dialog with no body text.
25. **Detail adds something and does not describe the buttons.** MSG-5. Fails: detail that restates the title, or says "Click OK to continue".
26. **A destructive dialog has Cancel, and says what will be lost.** WIN-3, MSG-3. Fails: a delete confirmation with no Cancel, or one that does not name what is deleted or say it cannot be undone.
27. **No dialog for something that can be undone.** MSG-3. Fails: "Are you sure?" before an action the app could undo with a toast or ConfirmInPlace.
28. **Informing dialogs have one way to close.** WRD-7, WRD-8 **[form]**. Fails: OK and Cancel on a dialog that only informs (Close on Windows, OK on macOS).

## Messages and feedback

29. **Errors sit next to their cause and say how to fix it.** MSG-6. Fails: an error at the top of a form about one field; "Invalid input" with no hint of what is valid; an error shown in a toast that disappears.
30. **Progress says what is happening.** WRD-25, FDB-2, FDB-10. Fails: "Working…" or "Please wait" alone; "Loading…" on a button, or beside a bar when the screen does not make clear what is loading; a percentage beside a bar that already shows it; a spinner where the length is known.
31. **Empty views say what would be there and how to fill it.** MSG-9. Fails: a blank area, or an axis drawn around zeros, where a list or chart has no data.
32. **Nothing needed vanishes on a timer.** MSG-8. Fails: an undo, an error or a result shown only in a toast that times out.
33. **Status is brief and next to what it describes.** FDB-5. Fails: sentences in the status bar; a selection count far from the list it counts.

## Keyboard (from the controls list)

34. **Every control can be reached and named.** KEY-1, A11Y-1. Fails: a control in the screenshot missing from the list, or listed without a role or with a role that does not match what it looks like (a "group" that is pressable).
35. **Access keys on the Windows form.** KEY-15 **[form]**. Fails: an eligible control without an underlined letter while Alt is held; two controls on one screen with the same underlined letter when one of them has another letter free; a menu or menu item with none.
36. **Focus is visible and sensible.** KEY-8. Fails: the screenshot's focused control (ring) is not the one people would use first; in a dialog with a field, focus on a button.

## Layout

37. **Fields have visible labels.** WRD-19, LAY-6 **[form]**. Fails: a field whose only label is its placeholder where its purpose is not obvious (a search field, a toolbar field or a sign-in pair may do without); a label far from its field; a label ending in a colon; on the Windows form, a label beside its field rather than above it, except in a settings or expander row, which has the label beside the control on both forms.
38. **Settings explain in a line, not a paragraph.** WRD-22, WRD-30. Fails: more than one short line of permanent text under a setting (the 50-word paragraph); a line that narrates ("Shows a code" for "Show a code") or adds an aside about cost, timing or how the system works inside; explanations on options that need none.
39. **Option labels are parallel and say only what differs.** WRD-29. Fails: radio options of very different length or grammar; shared words repeated in every option; a label that is half a sentence finished by a field.
40. **Nothing needed is cut short where there is room.** LAY-9, PTR-12. Fails: an ellipsis on a label, column or button with space beside it; a cut-short name with no way to see the rest.
41. **The most important thing is at the top leading corner.** LAY-1. Fails: the main content or action below or behind secondary material.
42. **Related things together, at most about seven groups.** LAY-2. Fails: a control far from what it acts on; a group inside a group; a page of more than about seven sections without disclosure.
43. **Advanced options hidden, common ones shown.** CTL-16. Fails: a long page of rarely used settings in full view; a "More options" that hides something everyone needs.

## Consistency across screens

When the reviewer has several screens of one app:

44. **One name per command.** CON-1. Fails: the same command named differently on two screens, in the tray or in a tooltip. A macOS menu item whose words follow its state (Show Sidebar, Hide Sidebar) is one command.
45. **The same thing done the same way.** CON-4. Fails: two similar choices made with different controls (a switch here, a checkbox there); a field that moves or changes its label between screens.
## Settings and links

46. **Settings apply at once.** WIN-16, WIN-23, WRD-22 **[form]**. On both forms they take the place of the sidebar and the body of the app's window, with a list of pages under a search field at the left and the page chosen at the right (`SettingsView`). Fails: tabs, a dialog, a window of their own or one long page; settings the search does not find; OK, Cancel or Apply on an app's settings; a checkbox on the Windows form for a setting that applies at once (it should be a switch); a setting without a one-line description where its label is not enough.
47. **Links go somewhere; buttons act.** CTL-26. Fails: a link that deletes, sends or saves; a link with no tooltip saying where it leads; an action written as a link inside a sentence.
