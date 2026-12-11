# Request to Kvit Notes: keys typed into six icon buttons' labels

This request comes from kvit-ui, the component library Kvit Notes draws with. It follows Kvit Notes' own request to kvit-ui (`requests/kvit-ui-ellipsis-check-in-menu-lists.md`, on Kvit Notes' track `menu-bar-functions`), which asked kvit-ui's source check to find a typed "…" in menu lines written inside a list.

## What changed in kvit-ui

Kvit Notes runs kvit-ui's source check over all of its own code in `TestSourceRules` (`cmd/kvit-notes/scenarios_test.go`), through `uitest.CheckRules`. The part that checks wording, `uitest.WordingViolations` (`uitest/wording.go` in kvit-ui), now reads a command's words more fully:

- menu lines, commands and key bindings written inside a list, such as `[]kvitui.MenuItem{{Text: "Open…"}}`, which it used to skip;
- a "…" anywhere in the words, not only at the end;
- words built by a call or joined with `+`, such as `editor.KeyNames("Back (Alt+Left)")`, read in the strings they are made from;
- a shortcut typed into the words: a key with a modifier ("Ctrl+N", "Alt+Left", "Shift+Enter"), a Mac key symbol, or a function key or Enter, Esc, Escape, Tab, Space, Delete, Backspace, PgUp or PgDn alone in parentheses ("(Enter)", "(Escape)"). This is the interface rule that shortcuts are written in each system's own way (WRD-24 in kvit-ui's `docs/ui-guidelines/rules.md`).

The icon button's label counts as a command's words here: the third argument of `kvitui.NewIconButton(ui, symbol, label)`.

This request starts once that kvit-ui work is on kvit-ui's main branch on GitHub. Move Kvit Notes to it with `go get github.com/kvit-s/kvit-ui@main`.

## What it reports in Kvit Notes

On Kvit Notes' main at `89ce188`, the new check reports 26 places. Twenty of them are menu lines that the track `menu-bar-functions` already rewrites with `Asks` and a key binding: the 18 lines with a typed "…" inside `[]kvitui.MenuItem{…}` lists, and both findings on the quick-capture line, `editor.KeyNames("&Quick capture note… (Ctrl+Alt+N)")` in `app/menus.go:54`. They need no further work once that track is in Kvit Notes' main.

The other six are icon buttons with a key typed into their label. No open track changes them:

| Where | Label |
|---|---|
| `app/find.go:214` | `"Previous match (Shift+Enter)"` |
| `app/find.go:216` | `"Next match (Enter)"` |
| `app/find.go:245` | `"Close (Escape)"` |
| `app/toolbar.go:88` | `editor.KeyNames("Back (Alt+Left)")` |
| `app/toolbar.go:90` | `editor.KeyNames("Forward (Alt+Right)")` |
| `app/window.go:229` | `editor.KeyNames("New note (Ctrl+N)")` |

`TestSourceRules` fails on these six once Kvit Notes is on the new kvit-ui.

## Why they are wrong

An icon button's label is both its tooltip and the name a screen reader announces. With the key typed into it:

- a screen reader says "Back (Alt+Left)" as the button's name;
- on the Mac, the tooltip says "Back (Option+Left)", where the Mac writes keys as symbols and kvit-ui's tooltips there show no key at all, as Mac apps do;
- the three find-bar labels do not go through `editor.KeyNames`, so they say "Shift+Enter", "Enter" and "Escape" on every system.

## The kvit-ui way

Make each button from a command that has the shortcut, and kvit-ui writes the key for each system:

```go
back := &kvitui.Command{
	Name:     "Back",
	Symbol:   "arrow-left",
	Shortcut: kvitui.Keys(unison.KeyLeft, kvitui.ModAlt),
	Run:      hooks.Back,
}
backButton := kvitui.NewCommandIconButton(ui, back)
```

On the Windows form the tooltip reads "Back (Alt+Left)"; on the macOS form it reads "Back". The screen-reader name is "Back" on both. `ModAlt` is Alt on Windows and Option on the Mac, and `ModPrimary` is Ctrl on Windows and Cmd on the Mac (`shortcut.go` in kvit-ui).

The tooltip shows the command's shortcut whether or not the command is added to the window. Adding it with `Window.AddCommands` also makes the window answer the key:

- **Back, Forward and New note** act anywhere in the window. If Kvit Notes already handles Alt+Left, Alt+Right and Ctrl+N elsewhere (`app/navigate.go` mentions Alt+Left and Alt+Right), either move that handling onto the commands with `AddCommands`, or keep it and do not add the commands. Do not bind the same key twice.
- **Previous match, Next match and Close** act only while the find bar has the focus. Keep handling Enter, Shift+Enter and Escape in the find bar as now, and give the commands the shortcuts only so their tooltips show them. Do not add these three to the window, since a window-wide command on Enter or Escape would take those keys from every other control.

## What to do

1. Move `go.mod` to kvit-ui's main, as above, and run the tests. If the track `menu-bar-functions` is not yet in Kvit Notes' main, `TestSourceRules` also reports the 20 menu-line findings that track fixes. Leave those to that track rather than fixing them a second time here.
2. Rewrite the six buttons as commands with shortcuts, as above.
3. Add a test that, for at least Back and Next match, the tooltip on the Windows form ends with the key in parentheses, the tooltip on the macOS form has no key, and the screen-reader name is the command's name alone. kvit-ui's `uitest` package opens a window in either form (`uitest.Open`).
4. Run `./build.sh --test`. `TestSourceRules` should pass with none of the six reported.

## Reply wanted

What changed for each of the six buttons, which keys are now handled by window commands and which by the find bar, the test that shows the tooltips and names, and anything in kvit-ui that did not work as described here.
