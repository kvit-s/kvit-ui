# Result of drop-go-text-replace-kvit-hub.md

Project kvit-hub, track drop-go-text-replace. On its main branch as commit 55771e75c56f50e1eb65ff69aaedcf92665074df, 2026-12-03T18:34:58.741Z.

## kvit-hub: go-text `replace` line removed

**Done**
- `go.mod`: deleted `replace github.com/go-text/typesetting => github.com/kvit-s/kvit-ui/third_party/typesetting …`; now requires `github.com/kvit-s/kvit-ui v0.0.0-20261203171925-ae883a83ba99`. `go.sum` drops the `third_party/typesetting` entries and adds `github.com/go-text/typesetting v0.3.5`.
- `build.sh`: deleted the update-step block and comment that compared the patched copy and ran `go mod edit -replace …third_party/typesetting@…`.
- Verified from the changes: `go.mod` has no go-text `replace`; the update step no longer refers to `third_party/typesetting`.

**Differently from the brief**
- Also updated the “Module path” note in `CLAUDE.md`: it still described keeping the `replace` line, so it now states `go.mod` has none, go-text is v0.3.5, and kvit-ui keeps its changed `fontscan` at `text/internal/fontscan` under go-text’s licence with `KVIT-PATCH.md`. No other behaviour changed.
- `kvit-notes` was not moved; it was already at current `main`.
- Licence/SBOM item: no change made — kvit-hub has no third-party notices or SBOM and ships no licence files.

**Not done**
- `update.md` left as a past-record, as instructed; likewise the October work order mentioning `third_party/typesetting`.
- The one transient failure reported during verification (`TestAReadKeepsTheBoardsAndTheConnection`, a record-keeping service connection test) was rerun, not investigated, as unrelated to go-text.

**To use it**
- No new function, command, or setting. Apps need no go-text `replace` line; `go list -m github.com/go-text/typesetting` is `v0.3.5` with no `=>`.
- The update also brought kvit-ui’s unrelated “system look drawing button, field and switch” change and a guidelines edit; reported as breaking nothing. Update with `./build.sh --update-gh`; test with `./build.sh --test`, including the cgo-off Windows build.
