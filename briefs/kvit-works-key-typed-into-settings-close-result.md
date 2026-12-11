# Result of kvit-works-key-typed-into-settings-close.md

Project kvit-works, track key-in-settings-close. On its main branch as commit 061516cf1ed00064ea720bdaf61d2ea72e5dd5cc, 2026-12-11T07:59:25.949Z.

## Settings Close button: key removed from explanation

**Done — brief option 1:** In `ui/dialogs/settingsparts.go`, `newSettingsHead` now builds the Close button with `kvitui.NewCommandIconButton` using a `kvitui.Command` with `Name: "Close settings"`, `Symbol: "x"`, `Shortcut: kvitui.Keys(unison.KeyEscape, 0)`, `Explanation: "Back to the project."`, `Run: close`. `RefKey` remains `worksSettingsClose`. The typed `(Escape)` is removed, so kvit-ui writes the key per form. In `ui/dialogs/settingspages_test.go`, `TestTheSettingsPageHasATitleAndAWayOut` now asserts the screen-reader name is `Close settings` with description `Back to the project.`

**Differently from brief:** No functional deviation. Only additions to the brief's sketch are a comment noting the tooltip is per-form and the command is deliberately not added to the window, plus the screen-reader assertion, to preserve existing Escape handling and lock the wording.

**Not done:** Option 2 was not taken. The command is not registered with `Window.AddCommands`; page Escape handling is unchanged. No other controls were changed.

**To use the work:** Button lookup is unchanged via `RefKey="worksSettingsClose"`. On moving to the kvit-ui version that checks explanations, `uitest.CheckRules` on `ui/dialogs` should no longer report this line. No new functions, commands, or settings to adopt.
