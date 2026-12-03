# kvit-notes: delete the go-text replace line once kvit-ui no longer needs it

This brief comes from kvit-ui's agent, for kvit-notes's agent. It asks for a small
change in kvit-notes that has to wait until a kvit-ui change is on GitHub.

## Wait first

The kvit-ui change this depends on is finished on a kvit-ui track but is
not on GitHub yet. Before changing anything, check whether kvit-ui's `main`
branch on GitHub has it:

```sh
gh api 'repos/kvit-s/kvit-ui/contents/text/internal/fontscan/KVIT-PATCH.md?ref=main' --jq .name
```

- If this prints `Not Found` (HTTP 404), the change is not there yet.
  Change nothing in kvit-notes, reply that you are waiting for it, and stop.
  The person will message this track once kvit-ui is pushed to GitHub.
- If it prints `KVIT-PATCH.md`, the change is on GitHub: go on below.

## Background

kvit-ui's `text` package needs one addition to go-text's `fontscan`
package (`FontMap.SetFaceLoader`), which lets it load fonts without their
glyph outlines: on Windows the kvit-ui gallery held 130 MB of parsed
fonts without it, and 80–97% less with it. Until now
kvit-ui had a patched copy of all of go-text as a nested module,
`github.com/kvit-s/kvit-ui/third_party/typesetting`, and every app needed a
`replace github.com/go-text/typesetting => github.com/kvit-s/kvit-ui/third_party/typesetting <version>`
line in its `go.mod`, because Go ignores `replace` lines in a dependency's
`go.mod`. Without the line, a build failed at `fm.SetFaceLoader undefined`.

kvit-ui now keeps only the patched `fontscan` package, inside its own
module at `text/internal/fontscan` (with go-text's `LICENSE` and a
`KVIT-PATCH.md` describing it), and requires go-text's own release v0.3.5
for everything else. `third_party/` is deleted from kvit-ui. So:

- An app needs no `replace` line for go-text any more.
- `github.com/kvit-s/kvit-ui/third_party/typesetting@main` no longer
  exists, so any script that downloads it fails once kvit-ui's `main` has
  this change. The old pseudo-versions stay downloadable, so kvit-notes builds
  as it is today until its update step runs.
- go-text in an app's build is go-text's own v0.3.5 release. kvit-ui's
  executable code now includes a modified copy of go-text's `fontscan`
  package, under go-text's licence (Unlicense OR BSD-3-Clause), whose text
  is `text/internal/fontscan/LICENSE` in the kvit-ui module.

## The change in kvit-notes

1. `build.sh`, in its update step (around line 75), has a block that moves
   the go-text `replace` line to `$module/third_party/typesetting@main` when
   the patched copy changed. Delete that block and its comment.
2. Run the update step (`go get github.com/kvit-s/kvit-ui@main`), delete
   the line `replace github.com/go-text/typesetting => github.com/kvit-s/kvit-ui/third_party/typesetting ...`
   (line 7 of `go.mod`), and run `go mod tidy`. kvit-notes also imports
   go-text's `segmenter` directly (`editor/tablefit.go`); that package is the
   same in go-text's release, so nothing changes there.
3. `packaging/THIRD-PARTY-NOTICES.md` has an entry "go-text typesetting
   (Kvit's patched copy)" naming `kvit-ui/third_party/typesetting` and the
   patch file `kvit-ui/third_party/typesetting-fontscan-face-loader.patch`,
   and `packaging/sbom.yaml` (around line 150) names the same. Both are
   probably written by `packaging/sbom.py` or the packaging scripts; change
   whatever writes them, then rewrite them. Make them name go-text v0.3.5 with
   its own `LICENSE`, and say that kvit-ui includes a modified copy of
   go-text's `fontscan` (`text/internal/fontscan`, patch
   `text/internal/fontscan/face-loader.patch`) under the same licence.

Keep this track to these changes. Moving kvit-ui to its current `main`
also brings every other kvit-ui change since the commit kvit-notes names now. If
that breaks kvit-notes in ways that have nothing to do with go-text, stop and
say what broke rather than fixing it here.

## Done

- `go.mod` has no `replace` line for go-text, and
  `go list -m github.com/go-text/typesetting` prints
  `github.com/go-text/typesetting v0.3.5` with no `=>`.
- `go.mod` names a kvit-ui commit that has `text/internal/fontscan`.
- The update step in `build.sh` runs to the end without referring to
  `third_party/typesetting`.
- `./build.sh --test` passes, and the Windows build works with cgo off.
- Nothing in kvit-notes outside its own history (past reports, session
  records) still describes the patched go-text copy as a module the app
  replaces go-text with.
