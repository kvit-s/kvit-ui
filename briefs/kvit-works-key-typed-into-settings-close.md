# Request to Kvit Works: a key typed into the settings page's Close explanation

This request comes from kvit-ui, the component library Kvit Works draws with.
kvit-ui's source check, which Kvit Works runs over its own code through
`uitest.CheckRules`, now also reads a control's explanation for a key typed
into it. Run over Kvit Works' main (`f6e8916c`), it reports one place.

## The finding

`ui/dialogs/settingsparts.go:404`, in `newSettingsHead`:

```go
shut := kvitui.NewIconButton(ui, "x", "Close settings")
shut.RefKey = "worksSettingsClose"
shut.Explanation = "Back to the project (Escape)."
shut.OnClick = close
```

An explanation is the second line of a control's tooltip and the description
a screen reader is told. A key typed into it is written one system's way
only. Shortcuts are written in each system's own way (rule WRD-24 in kvit-ui's
`docs/ui-guidelines/rules.md`): "Esc" in Windows' key names, and "⎋" on the
macOS form. So "(Escape)" is wrong on both forms.

The check reports it as:

```
ui/dialogs/settingsparts.go:404:21: a shortcut typed into an explanation; write another command's key with UI.ShortcutText, and leave an access key out, since the Windows form underlines its letter (WRD-24)
```

## Why now

Kvit Works' `ui/dialogs` tests run the check (`ui/dialogs/helpers_test.go:75`,
`uitest.CheckRules(t, ".")`). The kvit-ui version Kvit Works requires today
(`ae883a8`) does not read explanations. The next kvit-ui version will, and
that test will fail on this line as soon as Kvit Works moves to it. Fixing it
first keeps that move clean.

## Asked for

Take the key out of the explanation's words and let kvit-ui write it in each
form's way. Everything this needs is in the kvit-ui version Kvit Works
requires now. Two ways, Kvit Works' choice:

1. **Make Close a command with Escape as its shortcut** (the way Kvit Notes'
   find bar writes its Close button):

   ```go
   shut := kvitui.NewCommandIconButton(ui, &kvitui.Command{
   	Name: "Close settings", Symbol: "x",
   	Shortcut: kvitui.Keys(unison.KeyEscape, 0),
   	Explanation: "Back to the project.",
   	Run: close,
   })
   ```

   On the Windows form the tooltip then reads "Close settings (Esc)" with
   "Back to the project." below it. On the macOS form it reads "Close
   settings" alone, as Mac apps show a button's tooltip. A screen reader hears
   the name alone on both. Do not add this command to the window with
   `Window.AddCommands` unless the window should answer Escape with it
   everywhere. The key is there for the tooltip, while the page goes on
   answering Escape as it does now.

2. **Keep the explanation and write the key with kvit-ui:**
   `"Back to the project (" + ui.ShortcutText(kvitui.Keys(unison.KeyEscape, 0)) + ")."`
   gives "(Esc)" on the Windows form and "(⎋)" on the macOS form. The words
   are fixed when the explanation is set, so the form they follow is the one
   in effect when the settings page is built.

Keep `RefKey` and anything else the tests look the button up by.

## Reply wanted

Which way was taken, and that `ui/dialogs`' tests pass.
