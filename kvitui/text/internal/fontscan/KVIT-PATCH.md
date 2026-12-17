# go-text's fontscan package, v0.3.5, with one change

This folder is a copy of one package of go-text/typesetting v0.3.5
(`github.com/go-text/typesetting`): `fontscan`, the package that keeps a
list of the fonts installed on the system and picks which of them draws
each character, falling back to another font for characters the requested
one lacks. It holds the package's Go source without go-text's tests and test
data, go-text's `LICENSE`, and one test of its own. kvit-ui's `text`
package imports it as
`github.com/kvit-s/kvit-ui/kvitui/text/internal/fontscan`.

Everything else kvit-ui uses from go-text (font parsing, shaping, line
breaking, bidirectional text) is go-text's own v0.3.5 release, required in
`go.mod` like any other module, and this copy imports go-text's own `font`,
`font/opentype` and `language` packages. A program that uses kvit-ui needs
no `replace` line for go-text.

## The change

`FontMap` gains `SetFaceLoader`, which lets a caller decide how a system
font is loaded once the map has chosen it. The diff is `face-loader.patch`
in this folder, written against go-text's own layout (`fontscan/fontmap.go`
and the new `fontscan/faceloader_test.go`); nothing else differs from
v0.3.5. `kvitui/text/fonts.go` sets the loader in `NewFonts`
(`fm.SetFaceLoader(f.shapingFace)`).

## Why the change

go-text parses a font file in full, glyph outlines and colour tables
included, and keeps it all for the life of the face. Kvit's `text` package
only shapes with these faces and draws glyphs through canvas, which parses
its own copy of each font. Without the change, every font in use was parsed
in full twice. On Windows the kvit-ui gallery held 130 MB of parsed fonts
(2026-09-26). With it, the `text` package gives the map faces parsed from
copies of the fonts without their outline, bitmap and colour tables, which
cost 80–97% less memory and shape identically.

## Why a copy inside kvit-ui

Go applies `replace` lines only from the main module's `go.mod`, the one of
the program being built, and ignores them in the `go.mod` of every module
it depends on. A patched go-text reached through a `replace` line in
kvit-ui's `go.mod` therefore reaches kvit-ui's own builds and tests but not
an app's: an app without the same line compiles against go-text's release,
and its build stops at `fm.SetFaceLoader undefined`. Keeping the patched
package under kvit-ui's own import path makes it part of kvit-ui itself,
which every program that imports kvit-ui receives.

Only `fontscan` is copied because it is the only package the change
touches, and because the faces it returns are then go-text's own
`*font.Face` values, the same Go types canvas and unison use. It sits under
`internal` so that apps cannot import it in place of go-text's.

Two other ways were set aside. go-text's API offers no point where a
caller can supply the face for a font `FontMap` has chosen: the map reads
and parses the whole file itself. The only way around that without changing
go-text is to overwrite the parsed font in place after the map has loaded
it, which depends on the layout of go-text's unexported fields and still
parses every chosen font in full first, so the time and the peak memory of
that parse remain. Offering the change to go-text is the lasting
solution (below), but it removes the need for this folder only once a
go-text release has it, and v0.3.5 is go-text's latest release as of
2026-12-03.

## What the copy costs

- **A second list of the system fonts.** go-text keeps the list of system
  fonts, with each font's character coverage, in one variable per copy of
  the package. When a program starts, unison chooses its own default fonts
  through canvas's font manager, which fills the list of go-text's own
  `fontscan`. This copy fills its own when the `text` package's `NewFonts`
  runs, so a running app holds the list twice.
  On the Ubuntu development machine, with 404 installed fonts, one list
  takes 0.9 MB of memory and 12 ms to read back from its index file;
  Windows 11 has about 750 font files, so expect a few megabytes there. The
  copy writes its index file to `kvit/fontscan/font_index_v6.cache` under
  the user's cache directory (`%LocalAppData%` on Windows).
- **A second compiled copy of the package** in every program, since
  canvas uses go-text's own. The gallery's Linux executable grew by 0.24 MB,
  from 34.18 MB to 34.42 MB.
- **The copy is compiled against whichever go-text the program's build
  selects.** An app that requires a later go-text than kvit-ui does gets
  that later version, and a 0.x release of go-text may change the `font`
  package in a way this copy no longer compiles against. When that happens,
  update the copy as described under "Updating go-text".

## Upstream

The change is written to be offered to go-text as it stands, and the text
to send is `go-text-offer.md` in this folder. `face-loader.patch` applies
to go-text's main branch as of 2026-12-03 (commit `a3a51fe`), with line
offsets only, and go-text's own `fontscan` tests pass with it applied.

When a go-text release has the change (or something equivalent), delete
this folder, import `github.com/go-text/typesetting/fontscan` again in
`kvitui/text/fonts.go` and `kvitui/text/layout.go`, and require that release
in `go.mod`.

## Test

`faceloader_test.go` is the one test file kept here, and is part of the
patch: the loader is used once per font chosen, and removing it restores
loading from disk. `go test ./...` runs it with kvit-ui's other tests.

## Updating go-text

When `go.mod` moves to another go-text release, delete the `.go` files
here, copy in that release's `fontscan/*.go` files that are not tests, run
`patch -p2 < face-loader.patch` in this folder (which also writes
`faceloader_test.go` back), and run `tools/check-all.sh`.
