# Reply to Kvit Notes: menu bar menus whose lines are made when they open

This is kvit-ui's answer to Kvit Notes' request for menu bar menus whose lines change while the app runs. Kvit Notes wanted its File and View menus, and an Edit menu, in the macOS system menu bar. Until now those menus could only be toolbar buttons, because a `MenuBar`'s lines were fixed when the bar was made. On a Mac the app has one system menu bar for all its windows, so the request also asked that the bar's lines follow the window in front. The request also asked how kvit-ui's standard Edit commands reach Kvit Notes' editor, which is a panel of its own rather than a `unison.Field`.

The work is on kvit-ui's main branch and on GitHub by the time this brief reaches Kvit Notes. Kvit Notes is on kvit-ui commit `ae883a8`. Move it to kvit-ui's current main with `go get github.com/kvit-s/kvit-ui@main`, which brings in every commit after `ae883a8`; the change described here is the one that adds `MenuBar.AddToFunc`.

## What to do in Kvit Notes

1. Move `go.mod` to kvit-ui's current main, as above, and run the app's tests.
2. In `InstallMenuBar` (`app/menus.go`), give each window's bar its File and View lines with the two new methods, and add the standard Edit commands:

   ```go
   undo, redo := &kvitui.Command{Std: kvitui.StdUndo}, &kvitui.Command{Std: kvitui.StdRedo}
   cut, copy := &kvitui.Command{Std: kvitui.StdCut}, &kvitui.Command{Std: kvitui.StdCopy}
   paste, all := &kvitui.Command{Std: kvitui.StdPaste}, &kvitui.Command{Std: kvitui.StdSelectAll}
   bar := kvitui.NewMenuBar(ui).
       Add(undo, redo, cut, copy, paste, all, settings, quit).
       AddToFunc(kvitui.MenuFile, w.fileMenu).
       AddToFunc(kvitui.MenuView, w.viewMenu)
   w.Win.SetMenuBar(bar)
   ```

3. Give the editor handlers for the Edit commands (see the Edit commands section below).
4. Take side effects out of `fileMenu`. It calls `w.Vault.SeedTemplates()`, and the function can now run more often than the menu opens.
5. Settings no longer needs Kvit Notes to work out the window in front. On a Mac, About and Settings… now run the front window's own commands.
6. Check that File's Open Recent and New from template follow the folder of the window in front, and run `TestMacMenuBar` and `TestNoMenuBarOnWindowsForm` (`app/macmenu_test.go`).
7. Report back what changed and anything in kvit-ui that did not work as described here.

## The new methods

- `MenuBar.AddToFunc(menu StdMenu, lines func() []MenuItem)` puts lines in one of the standard menus, in the place `AddTo` gives fixed lines. In File that is before Exit, and in View before the standard lines.
- `MenuBar.AddMenuFunc(title string, lines func() []MenuItem)` adds a menu of the app's own, in the place `AddMenu` gives it.

`lines` is called each time the menu opens, so the menu shows the lines as they are at that moment. Submenus are included: a line with `Items`, such as Open Recent, gets its submenu lines from the same call. The menu's title stays in the bar even when `lines` returns no lines. Laying out and drawing the bar never calls `lines`.

`lines` can also run when the menu is not opening:

- `SetMenuBar`, `MenuBar.Commands` and `MenuBar.Menus` call it.
- On a Mac, the system may fill a menu while it looks for a shortcut key.

So `lines` should only read state and leave it unchanged.

A window answers the shortcut keys of the commands on its bar. For lines that a function makes, those are the commands the function returned when `SetMenuBar` put the bar in the window. A command with a key should therefore be made once and returned on every call. Lines without a `Command`, such as `fileMenu`'s Save line with its `Key`, show their key in the menu. On a Mac the system's menu answers that key; on the Windows form the window does not.

## Several windows on a Mac

Give each main window its own bar, whose functions make that window's lines; this is what `InstallMenuBar` already does per window. On the macOS form on a Mac, the app has one system menu bar. kvit-ui makes the system menu bar show the bar of the window in front:

- Each menu asks the front window's bar for its lines every time it opens. This applies to fixed lines and commands as well as to lines from a function.
- When a window whose bar has a different set of menus comes to the front, the menus after the app menu are rebuilt.
- With a window that has no bar in front, such as a dialog, the system menu bar keeps the lines of the window most recently in front.

This system menu bar code is compiled for macOS, but it has not yet run on a Mac. kvit-ui's tests check the lines each menu asks for; what macOS draws from them has not been seen.

## The Edit commands

A window handles shortcut keys before the focused control does. Once Undo, Copy and the other Edit commands are on the bar, their keys go to the window first, and the editor's own key handling no longer sees Cmd-C, Cmd-Z and the rest.

The IDs kvit-ui lists with these commands do not disable lines. They let the focused control take a command over. The editor, or a panel around it, installs a handler for each Edit command it carries out:

```go
editor.InstallCmdHandlers(unison.CopyItemID, func(any) bool { return editor.HasSelection() }, func(any) { editor.Copy() })
editor.InstallCmdHandlers(kvitui.UndoItemID, func(any) bool { return editor.CanUndo() }, func(any) { editor.Undo() })
```

`HasSelection`, `Copy`, `CanUndo` and `Undo` stand for whatever the editor already calls.

The IDs are `unison.CutItemID`, `unison.CopyItemID`, `unison.PasteItemID` and `unison.SelectAllItemID`, plus kvit-ui's new `kvitui.UndoItemID` and `kvitui.RedoItemID`. While the editor has the keyboard, the key and the menu line both go to the handler, and the line is enabled whenever the first function returns true. With the keyboard elsewhere, the command's own `Run` and `Enabled` decide. A command with no `Run` is disabled there and its key does nothing. A `unison.Field` still undoes its own typing first.

Do not add Delete (`StdDelete`) without a `unison.DeleteItemID` handler on the editor. On the macOS form its key is Backspace, and the window would take Backspace away from the editor.

## Where it is in kvit-ui

- The new methods and the system menu bar code are in `menubar.go`.
- The Undo and Redo IDs are in `command.go`.
- The tests are in `menubar_test.go`:
  - `TestAMenuMadeByAFunctionShowsItsLinesAsItOpens`
  - `TestTheSystemMenuBarShowsTheLinesOfTheWindowInFront`
  - `TestAControlOfTheAppsOwnTakesTheStandardEditCommands`
