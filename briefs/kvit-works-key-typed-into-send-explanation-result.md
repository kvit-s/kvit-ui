# Result of kvit-works-key-typed-into-send-explanation.md

Project kvit-works, track key-in-send-explanation. On its main branch as commit ca5923869cc19bc1f03e14b2e8f5f29789f8eed6, 2026-12-11T08:12:55.185Z.

# Send explanation uses the form's key writing

## What was done
`ui/conversation/composer.go` in `composerStatus.syncSend` now builds the Send explanation with kvit-ui instead of typed words:

```go
newLine := s.ui.ShortcutText(kvitui.Keys(unison.KeyReturn, kvitui.ModShift))
s.button.setSymbol("arrow-up", "Send", newLine+" starts a new line.")
```

This gives `Shift+Enter starts a new line.` on the Windows form and `⇧↩ starts a new line.` on the macOS form.

## Done differently from the brief
Added `TestSendWritesTheNewLineKeyInTheFormsWay` in `ui/conversation/composer_test.go`, plus an explanatory comment above the changed line. The brief only showed the code change; no existing test read the button's `Explanation`, so a test that sets `FormWindows` and `FormMac` in turn and checks `status.button.Explanation` was added to pin the behaviour. `ui/conversation` tests were reported passing.

## Not done
No other hard-coded key strings were changed. The reserved shortcuts in `ui/detail/terminalsurface.go` and the screen-capture shortcut in `ui/screencapture/` were left as-is as outside this request. Nothing was run on a Windows PC; verification was through `UI.SetForm`.

## To use the work
No new functions, commands, or settings for callers. The relevant names are `UI.ShortcutText`, `kvitui.Keys(unison.KeyReturn, kvitui.ModShift)`, and the test `TestSendWritesTheNewLineKeyInTheFormsWay`. A `views/reader` cleanup failure seen during `build.sh --quick` is unrelated to this change.
