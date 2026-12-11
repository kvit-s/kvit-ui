# Result of kvit-notes-menu-bar-functions.md

Project kvit-notes, track menu-bar-functions. On its main branch as commit ea139411845ae83bfd4317c89782b94d9dc1e654, 2026-12-11T05:59:30.710Z.

## Done for kvit-ui `dynamic-menu-bar` (`4ca0d7d`, taken here as `cead0f4`)

- Moved `go.mod` past `ae883a8` to kvit-ui `cead0f4` (includes `4ca0d7d`; also unison `v0.126.0`). Full suite (`./build.sh --test`) passes headless on Linux; builds pass for macOS and Windows.
- Added `InstallMenuBar(ui, win, settings, file, view)` in `app/menus.go`. On `FormMac` only it builds `kvitui.NewMenuBar` with `AddToFunc(MenuFile, file)`, `AddToFunc(MenuView, view)` where needed, and Edit with `StdUndo/StdRedo/StdCut/StdCopy/StdPaste/StdSelectAll`; otherwise no bar. Each vault and single-file window gets its own bar, so Open Recent and New from template follow the front window's folder.
- Editor handles Edit commands in `editor/keys.go` via `InstallCmdHandlers` with `unison.Cut/Copy/Paste/SelectAllItemID` and `kvitui.Undo/RedoItemID`, replaying the editor's own keys; `unison.Field` behaviour kept. `Delete` omitted as advised.
- Removed side effect from `fileMenu`: built-ins are seeded when a folder with no templates opens, not when File opens. Settings/About run the front window's own commands.
- Tests in `app/macmenu_test.go`: `TestMacMenuBar`, `TestMacMenuBarEditCommands`, `TestNoMenuBarOnWindowsForm`, plus settings/quit and File-follows-vault checks.

## Differently and why

- `InstallMenuBar` and `macmenu_test.go` did not exist, so both were written.
- Moved to `cead0f4` for its stricter wording check: dialog lines now use `Asks: true`, six icon buttons use `NewCommandIconButton` with `Shortcut`, tooltips per form. Toolbar hides File/View on `FormMac`; first group renamed `History`.

## Not done / not verified on a Mac

- System bar following the front window; `Cmd+Shift+B`, `F11`, `Cmd+Opt+N` double-handling; real-Mac drawing and shortcuts.

## To use it

- Call `InstallMenuBar`; `file`/`view` must only read — kvit-ui also calls them from `SetMenuBar`, `Commands`/`Menus`, and shortcut lookup. Create keyed `Command`s once and return them each call.
