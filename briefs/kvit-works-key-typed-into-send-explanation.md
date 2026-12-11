# Request to Kvit Works: a key typed into the composer's Send explanation

This request comes from kvit-ui, the component library Kvit Works draws with.
It follows kvit-ui's earlier request about the settings page's Close button
(`briefs/kvit-works-key-typed-into-settings-close.md`, done on Kvit Works'
track `key-in-settings-close`, commit `061516cf`).

## The finding

The conversation composer's Send button has this explanation, in
`ui/conversation/composer.go:226`, in `composerStatus.syncSend`:

```go
s.button.setSymbol("arrow-up", "Send", "Shift+Enter starts a new line.")
```

`setSymbol` (`composer.go:60`) copies the third argument into the icon
button's `Explanation`. An explanation is the second line of the button's
tooltip and the description a screen reader is told. "Shift+Enter" is how
Windows writes the key. On the macOS form kvit-ui writes it "⇧↩", so the
typed words are wrong there. Shortcuts are written in each system's own way
(rule WRD-24 in kvit-ui's `docs/ui-guidelines/rules.md`).

kvit-ui's source check (`uitest.CheckRules`) does not report this line. The
words reach the button's `Explanation` through Kvit Works' own `setSymbol`,
and a check that reads source without type information cannot follow them
there. A plain text search found it.

## Asked for

Write the key with kvit-ui, which writes it in the form's way:

```go
newLine := ui.ShortcutText(kvitui.Keys(unison.KeyReturn, kvitui.ModShift))
s.button.setSymbol("arrow-up", "Send", newLine+" starts a new line.")
```

`ui` is the `*kvitui.UI` the composer already has; `roundButton` keeps one as
`b.ui`. kvit-ui gives "Shift+Enter" on the Windows form and "⇧↩" on the
macOS form (checked against kvit-ui's `ShortcutTextIn`). Everything this
uses is in the kvit-ui version Kvit Works requires now (`ae883a8`):
`UI.ShortcutText`, `Keys` and `ModShift`.

If a test reads the Send button's description, it needs the form's words:
"Shift+Enter starts a new line." on the Windows form.

## Reply wanted

That the explanation is written with `ShortcutText`, and that
`ui/conversation`'s tests pass.
