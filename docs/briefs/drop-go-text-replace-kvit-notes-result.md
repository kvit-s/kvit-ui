# Result of drop-go-text-replace-kvit-notes.md

Project kvit-notes, track drop-go-text-replace. On its main branch as commit 9917da6c44df17a084b9ac270421d0c730942a02, 2026-12-03T17:52:35.252Z.

## kvit-notes: go-text `replace` removed

### Done
- Deleted the go-text `replace` block from the `--update-gh` step in `build.sh`; it now records kvit-ui and go-text versions from `go list -m` into `packaging/sbom.yaml`.
- `go.mod` has no `replace` for `github.com/go-text/typesetting`; `go list -m` reports `v0.3.5` with no `=>`. kvit-ui is `v0.0.0-20261203171925-ae883a83ba99`, which contains `text/internal/fontscan`. `go.sum` updated by `go mod tidy`.
- `packaging/sbom.yaml` and generated `packaging/THIRD-PARTY-NOTICES.md`: go-text entry is now unmodified `v0.3.5`; Kvit UI entry records the modified `fontscan` copy in `text/internal/fontscan`, patch `face-loader.patch`, described in `KVIT-PATCH.md`, under `Unlicense OR BSD-3-Clause`.
- Removed patched-copy wording from `CLAUDE.md` and `packaging/flatpak/make-sources.sh`, `org.kvit.Notes.yaml`.
- Verified `./build.sh --test` passes, update step runs twice to completion, and Windows/macOS/Linux builds work with cgo off.

### Differently from brief
- Also fixed packaging for kvit-ui's new `phone` feature brought in by the same kvit-ui move, per follow-up instruction: added `rsc.io/qr v0.2.0` entry, listed `phone/static/*` and `phone/templates/*.html` under Kvit UI, added its `LICENSE` to `packaging/manifests/*.txt`, and corrected unison `v0.108.0` to `v0.108.1`. Without this `packaging/sbom.py check` failed.

### Not done
- Full `packaging/build-all.sh` not run; `zig` is unavailable so the math library cannot build.
- Two Windows-only editor tests left failing; they fail identically before this change.

### Use
- Apps need no go-text `replace` line; build against go-text `v0.3.5` plus kvit-ui at or after `ae883a83ba99`.
