# Result of kvit-notes-keys-typed-into-button-labels.md

Project kvit-notes, track keys-in-button-labels. On its main branch as commit fa86297f4749f7ec6eca51668901d561f2bc2731, 2026-12-11T07:39:35.468Z.

Six buttons are now `kvitui.NewCommandIconButton` controls made from `kvitui.Command` with `Shortcut`: Back (`Keys(KeyLeft, ModAlt)`) and Forward (`Keys(KeyRight, ModAlt)`) in `app/toolbar.go`; New note (`Keys(KeyN, ModPrimary)`) in `app/window.go`; Previous match (`Keys(KeyReturn, ModShift)`), Next match (`Keys(KeyReturn)`) and Close in `app/find.go`. None was added with `Window.AddCommands`.

Back, Forward and New note stay handled by `Window.keyDown`; Previous match, Next match and Close stay handled in the find bar. No key is bound twice. On the Windows form the tooltip is `Name (Key)`; on the macOS form it is `Name`; the screen-reader name is `Name` on both.

### Differently from the brief
Link in `app/toolbar.go` was also converted, to `kvitui.NewCommandButton` with `Keys(KeyK, ModPrimary)`. The note-list button now switches between `newNoteCmd` and `emptyTrashCmd` instead of reassigning `addButton.Label`; a seventh typed label in `refreshList`, `New note (Ctrl+N)`, is thus gone. Close shows as `Close (Esc)` on Windows because kvit-ui writes `Esc`.

### Not done
The 20 menu-line `…`/key findings were left to track `menu-bar-functions`, as requested.

### For kvit-ui
Tests in `app/buttonkeys_test.go`: `TestIconButtonKeysByForm` with `checkButtonKeys` and `commandButton`, plus `TestIconButtonsShowTheirKeysInTheFormsWay`, verify tooltips and screen-reader names in `FormWindows` and `FormMac`; `TestAddButtonInTheTrash` covers New note / Empty the trash; `TestLinkButtonOpensTheLinkDialog` covers Link. Follow-up is in `requests/kvit-ui-keys-in-words-set-later.md`: the check misses `Label` assigned after construction and does not read `Explanation` (File/View access keys, task-card delete text).
