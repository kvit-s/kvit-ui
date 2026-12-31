# go-text's fontscan package, v0.3.5, with one change

This folder is a copy of one package of go-text/typesetting v0.3.5
(`github.com/go-text/typesetting`): `fontscan`, which keeps a list of the
fonts installed on the system and chooses which of them draws each
character, falling back to another font if a character isn't available in
the requested one. It contains the package's Go source without go-text's
tests and test data, go-text's `LICENSE`, and one test of its own. kvit-ui's
`text` package imports it as
`github.com/kvit-s/kvit-ui/kvitui/text/internal/fontscan`.

Everything else that kvit-ui gets from go-text (font parsing, shaping, line
breaking, bidirectional text) is go-text's own v0.3.5 release, required in
`go.mod` like any other module, and this copy imports go-text's own `font`,
`font/opentype` and `language` packages. A program that uses kvit-ui doesn't
need a `replace` line for go-text.

## The change

`FontMap` now has `SetFaceLoader`, with which a caller specifies how a
system font is loaded once `FontMap` has chosen it. The diff is
`face-loader.patch` in this folder, written against go-text's own layout
(`fontscan/fontmap.go` and the new `fontscan/faceloader_test.go`). The copy
is otherwise identical to v0.3.5. `kvitui/text/fonts.go` sets the loader in
`NewFonts` (`fm.SetFaceLoader(f.shapingFace)`).

## Why the change

go-text parses each font file completely, including the glyph outlines and
colour tables, and keeps it for the lifetime of the face. Kvit's `text`
package only shapes text with these faces. It draws the glyphs through
canvas, which parses its own copy of each font. Without the change, every
font in use was parsed in full twice, and on Windows the kvit-ui gallery
held 130 MB of parsed fonts (2026-09-26).

With the change, the `text` package gives the map faces parsed from copies
of the fonts without their outline, bitmap and colour tables. These take
80–97% less memory. Shaping with them picks the same glyphs with the same
advances, but every glyph has an ink width of zero, and that is how
go-text's line wrapper recognises a space at the end of a line. So `markInk`
in `kvitui/text/layout.go` gives every glyph that is not a space an ink
width before the lines are broken.

## Why a copy inside kvit-ui

Go applies `replace` lines only from the `go.mod` of the program you're
building, and ignores them in the `go.mod` of every module that program
depends on. So a patched go-text reached through a `replace` line in
kvit-ui's `go.mod` would only reach kvit-ui's own builds and tests. An app
without the same line would compile against go-text's release and fail at
`fm.SetFaceLoader undefined`. Because the patched `fontscan` is under
kvit-ui's own import path, it is part of kvit-ui itself, and every program
that imports kvit-ui gets it.

Only the `fontscan` package is copied, because it is the only package the
patch touches. The faces it returns are go-text's own `*font.Face` values,
the same Go type canvas and unison use. It is in `internal`, so an app can't
import it in place of go-text's.

Two other approaches were considered and set aside. go-text's API doesn't
let a caller supply the face for a font `FontMap` has chosen: the map loads
and parses the whole file itself. The only way to avoid that without
modifying go-text is to overwrite the parsed font in place after the map has
loaded it. This depends on the layout of go-text's unexported fields, and it
still parses each chosen font in full first, so it doesn't reduce the time
taken or the peak memory.

Contributing the change to go-text is the lasting solution (below), but it
only makes this folder unnecessary once a go-text release has the change.
The latest release is v0.3.5 as of 2026-12-03.

## What the copy costs

- **A second list of the system fonts.** go-text keeps the list of system
  fonts, with each font's character coverage, in one variable per copy of
  the package. When a program starts, unison picks its default fonts through
  canvas's font manager, which fills the list of go-text's own `fontscan`.
  This copy fills its own list when the `text` package's `NewFonts` runs, so
  a running app holds the list twice. In a benchmark on Ubuntu with 404
  fonts, one list took 0.9 MB of memory and 12 ms to read back from its
  index file. The copy writes its index file, `font_index_v6.cache`, to the
  folder that the app specifies in `kvitui.Options.FontCacheDir`. If the app
  doesn't specify one, the folder is `kvit/fontscan` under the user's cache
  directory (`%LocalAppData%` on Windows), or under the temporary directory
  if the user has no cache directory.
- **A second compiled copy of the package** in every program, because canvas
  uses go-text's own. The gallery's Linux executable got 0.24 MB larger
  (from 34.18 MB to 34.42 MB).
- **The copy is compiled against the go-text version the program's build
  chooses.** If an app requires a later go-text than kvit-ui does, it gets
  that later version. A 0.x release of go-text may change the `font` package
  so that this copy no longer compiles against it. In that case, update the
  copy as described in "Updating go-text".

## Upstream

The change is written so that go-text could take it as it stands.
`face-loader.patch` applies to go-text's main branch as of 2026-12-03 (commit
`a3a51fe`), with line offsets only, and go-text's own `fontscan` tests pass
with it applied.

When a go-text release has this change (or an equivalent), delete this
folder, import `github.com/go-text/typesetting/fontscan` again in
`kvitui/text/fonts.go` and `kvitui/text/layout.go`, and require that release
in `go.mod`.

## Test

`faceloader_test.go` is the only test file here, and it is part of the
patch. It checks that the loader is called once for each chosen font and is
not called again once the loader is removed. It doesn't check that a font
then loads from disk. `go test ./...` runs it with kvit-ui's other tests.

## Updating go-text

When you move `go.mod` to another go-text release, delete the `.go` files in
this folder, copy in that release's `fontscan/*.go` files that aren't tests,
run `patch -p2 < face-loader.patch` in this folder (which also recreates
`faceloader_test.go`), and run `./build.sh --test` from the root of the
repository.
