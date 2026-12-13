# Result of kvit-notes-repeated-tooltip.md

Project kvit-notes, track repeated-tooltip. On its main branch as commit 161bbd241ffcbe25fd3b9b58ee3d461f785eb57b, 2026-12-13T19:19:25.721Z.

## Kvit Notes accepts kvit-ui repeated-tooltip change

**Done**
- Ran `./build.sh --update-gh`: `go.mod` moved from `08707440e7c5` to `v0.0.0-20261213175423-44a1d0bd660d`, with mechanical bumps in `go.sum`, `packaging/sbom.yaml` and `packaging/THIRD-PARTY-NOTICES.md`.
- In `checkButtonKeys` in `app/buttonkeys_test.go`, macOS now expects `""` for a button that draws its name as words. The test detects this by type: `_, words = b.Self.(*kvitui.Button)`; Windows still expects `name + " (" + key + ")"`, e.g. `Link (Ctrl+K)`. Among the checked buttons only Link changed.
- Updated the comment above `TestIconButtonKeysByForm` and the comment above the Link button in `app/toolbar.go` to no longer say macOS shows `Link`, but that it has no tooltip there because macOS writes no key in tooltips.
- Ran `./build.sh --test`: all packages pass. No other `app` test needed changing, including for the `SectionHeading` screen-reader count.

**Differently**
- `go.mod` is one commit newer than the `d7ec782a` named in the brief, because `--update-gh` takes latest main. The test generalises the rule by button kind `*kvitui.Button` versus symbol buttons, rather than special-casing `Link` by name.

**Not done**
- Nothing asked was left undone. No production button logic changed.

**To use it**
- kvit-ui needs no new function, command or setting: there is no new API to call. To reproduce: use kvit-ui `44a1d0bd660d`, see `app/buttonkeys_test.go:checkButtonKeys` and `TestIconButtonKeysByForm`, and `app/toolbar.go:NewToolbar` Link comment.
