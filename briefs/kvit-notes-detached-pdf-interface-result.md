# Result of kvit-notes-detached-pdf-interface.md

Project kvit-notes, track detached-pdf-interface. On its main branch as commit b1cf4b39f1439b3fba456a3f135397bf762af9a2, 2026-12-12T04:51:27.769Z.

## PDF export uses a detached interface

`writePDF` in `app/pdf.go` now creates its page interface with:

```go
kvitui.New(kvitui.Options{IgnoreDesktop: true, Detached: true, Fonts: w.ui.Fonts})
```

`go.mod` (and `go.sum`) is moved to kvit-ui commit `08707440e7c5`, the commit with `Options.Detached` and `Options.Fonts`. `packaging/sbom.yaml` and `packaging/THIRD-PARTY-NOTICES.md` were updated with that version by `./build.sh --update-gh`.

New headless test `TestPDFExportLeavesTheWindowsTheme` in `app/features_test.go`: puts the window in the dark theme, records unison's view colour, both menu themes and `CurrentThemeMode()`, runs `writePDF`, then checks all four are unchanged and the output is a PDF.

### Done differently

The new kvit-ui also enforces stricter tooltip-key checks, so `TestSourceRules` failed. As advised in `requests/kvit-ui-keys-in-words-set-later-result.md`:

- `app/toolbar.go`: File and View tooltips no longer hard-code `Alt+F`/`Alt+V`; the Windows form supplies F/V as access keys.
- `editor/boardmeta.go`: Delete-card tooltip now builds the undo key with `ShortcutText(StdKeys(StdUndo, ...))`.
- `app/keynames_test.go`: comment updated.

### Not done

Nothing asked for was left out. The Insert button's underlined access key (N) versus its `Alt+I` menu key was noticed but left unchanged as out of scope.

### Use and checks

No new API for kvit-ui to consume. For kvit-notes: `./build.sh --test` passes; the new test fails all four checks without `Detached: true` and passes with it; the three existing PDF tests pass. A deleted one-off check drew a rich note with old and detached interfaces and got byte-identical PNGs. Math library was not rebuilt (no zig); change touches no math code.
