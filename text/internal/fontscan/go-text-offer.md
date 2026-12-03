# The change, as offered to go-text

This is the text of a pull request to github.com/go-text/typesetting that
offers the change in `face-loader.patch` (this folder), so that a later
go-text release has it and kvit-ui's copy of `fontscan` can be deleted
(see `KVIT-PATCH.md`). Not sent yet.

To send it as a pull request: fork go-text/typesetting, apply the patch to
its main branch with `git apply face-loader.patch` from the repository's
root, commit, push, and open the pull request with the title and body
below. To send it as an issue instead, use the same title and body and
paste the patch after the body as a `diff` code block.

The patch was checked against go-text's main branch at commit `a3a51fe`
(2026-12-03): it applies with line offsets only, and `go test ./fontscan`
passes.

---

**Title:** fontscan: let the caller load the faces a FontMap chooses

**Body:**

`FontMap` always loads a system font it has chosen by reading and parsing
the whole file (`Footprint.loadFromDisk`). An application that uses the map
only to pick fonts for shaping, and draws glyphs with a separate rasterizer
that holds its own parse of each font, pays for every font twice. go-text
parses glyph outlines and colour tables eagerly and keeps them for the life
of the face, so the cost is large. In our case, a desktop toolkit drawing
through a Skia-like rasterizer, a single window on Windows held 130 MB of
parsed fonts, most of it Segoe UI Emoji's COLRv1 paint tables and glyph
outlines that shaping never reads.

This adds `FontMap.SetFaceLoader(func(Location) (*font.Face, error))`. When
a loader is set, the map calls it instead of loading from disk once it has
chosen a font. Faces are still cached per location as before, fonts added
with `AddFont` or `AddFace` are unaffected, and passing nil restores the
default. With a loader that parses a copy of the font without
`glyf`/`loca`/`CFF `/`COLR`/`CPAL`/`CBDT`/`CBLC`/`sbix`/`SVG `, the memory
per face fell by 80–97% (DejaVu Sans 2.6 MB → 0.5 MB, Noto Color Emoji
9.6 MB → 0.3 MB), with identical shaping output.

The change is additive: no existing behaviour changes unless a loader is
set. `fontscan/faceloader_test.go` checks that the loader is called once
per chosen font and that nil restores loading from disk.

One thing a caller doing this has to know, which could be documented with
the option: `LineWrapper` decides that a glyph at the end of a line is a
space by its ink width (`Glyph.Width == 0`). Faces without outlines report
zero ink width for every glyph, so such a caller has to set a width on
non-space glyphs after shaping, or the last glyph of a line loses its
advance.

We have used this change in our own copy of go-text since September
2026, and would rather depend on a go-text release than keep that copy.
Happy to rename the option or reshape it (for example as a field of a
`FontMap` constructor option) if you prefer another form.
