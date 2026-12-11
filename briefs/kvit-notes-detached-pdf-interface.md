# kvit-notes: draw the PDF export's pages with a detached kvit-ui interface

This is a request from the kvit-ui project to the kvit-notes project. It reads
on its own.

## Context

kvit-notes' Export as PDF draws the note onto A4 pages in the light theme,
whatever theme the window has. To do that, `writePDF` in `app/pdf.go` makes a
second kvit-ui interface for the pages each time it exports:

```go
ui, err := kvitui.New(kvitui.Options{IgnoreDesktop: true})
...
ui.Typography.SetBaseSize(w.ui.Typography.BaseSize())
ui.Typography.SetFontFamily(w.ui.Typography.FontFamily())
```

That interface is never shown in a window; the editor draws the pages with it
through unison's PDF writer.

## The fault

In the kvit-ui release kvit-notes builds against now, making an interface and
changing it reach beyond it:

1. `kvitui.New` writes the new interface's theme into unison's shared
   colours (`unison.ThemeSurface`, `ThemeBanding`, `ThemeFocus`,
   `ThemeTooltip`, `ThemeError`, `ThemeWarning`), into
   `unison.DefaultMenuItemTheme` and `unison.DefaultMenuTheme`, and sets
   unison's light or dark mode (`unison.SetThemeMode`). Every window uses
   those. So when a note is exported from a window in the dark theme, unison
   is left in the light theme with light colours until the window's own
   interface next changes.
2. Each of the two typography setters above writes those colours again,
   marks every window of the program for layout and redraw, and calls
   `unison.ThemeChanged`.
3. `kvitui.New` reads the PC's fonts again (`text.NewFonts`), though the
   window's interface already has them.

## What kvit-ui now offers

kvit-ui has two new fields in `kvitui.Options`:

- `Detached bool`: an interface for drawing off the screen. It never writes
  unison's shared colours, menu themes or light or dark mode, neither when it
  is made nor when it changes, and its changes lay out and redraw no window
  and do not call `unison.ThemeChanged`. Its own `OnChanged` listeners are
  still called. Everything a component reads from it (tokens, typography,
  look, `Chrome`, `Type`, inks) is the same as for any other interface.
- `Fonts *text.Fonts`: another interface's fonts to draw with, so `New` does
  not read the PC's fonts a second time. Adding the icon font to fonts that
  already hold it changes nothing.

kvit-ui's test for this is `TestADetachedInterfaceLeavesTheWindowsAlone` in
its `ui_test.go`.

## What is asked

1. Move kvit-notes' `go.mod` to the kvit-ui commit on GitHub that has
   `Options.Detached` (`./build.sh --update-gh`; `go doc
   github.com/kvit-s/kvit-ui Options` lists the field once it is there).
2. In `writePDF`, make the page interface detached and give it the window's
   fonts:

   ```go
   ui, err := kvitui.New(kvitui.Options{IgnoreDesktop: true, Detached: true, Fonts: w.ui.Fonts})
   ```

3. Add a headless test next to the existing PDF export tests in
   `app/features_test.go` that shows the fault is gone: with the window's
   interface in the dark theme, export a note with `writePDF`, then check
   that `*unison.ThemeSurface`, `unison.DefaultMenuItemTheme`,
   `unison.DefaultMenuTheme` and `unison.CurrentThemeMode()` are what they
   were before the export. The test should fail on the current `writePDF`
   and pass after step 2.

## How to check

- `./build.sh --test` passes in kvit-notes.
- The new test fails with `Detached: true` removed from `writePDF` and
  passes with it.
- The existing PDF export tests still pass, so the pages are drawn as
  before.
