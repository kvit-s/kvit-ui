# Result of drop-go-text-replace-kvit-works.md

Project kvit-works, track drop-go-text-replace. On its main branch as commit 466dc5ce5cbbbee71d734e42191f5fe11c4e4a20, 2026-12-03T17:51:31.474Z.

## go-text `replace` removed

kvit-works now builds against go-text's own `v0.3.5` with no `replace` line, and kvit-ui `ae883a83` (current `main`), which holds the patched `fontscan` inside kvit-ui at `text/internal/fontscan`.

**Done**
- `build.sh`: deleted the `--update-gh` block that moved `github.com/go-text/typesetting` to `github.com/kvit-s/kvit-ui/third_party/typesetting@main`. It now only runs `go get …@main` + `go mod tidy`.
- `go.mod` / `go.sum`: `replace` line deleted; kvit-ui `54fc62e5` → `ae883a83`; go-text `v0.3.5` added. `go list -m github.com/go-text/typesetting` prints `v0.3.5` with no `=>`.
- `CLAUDE.md`, `docs/architecture.md`: now state there is no `replace`; go-text is its own release, kvit-ui's patched `fontscan` copy is in its own module under go-text's licence.
- Verified: `./build.sh --update-gh` runs without `third_party/typesetting`; `./build.sh --test` 3,823 tests, 0 failed; `--cross` builds for Windows, macOS (Intel/Arm) and Linux with cgo off; `kvit-works.exe` lists go-text `v0.3.5`, no replaced modules.

**Different from brief**
- Brief said stop if the kvit-ui move broke unrelated code. `TestAConversationComesBackWhereItWasLeft` did fail, but on your later instruction to investigate, the test was fixed too (`ui/window/joinedtest/conversationplace_test.go`): fixed 500px scroll replaced by halfway to the prefetch point, plus a check that 20 turns are still held.

**Not done**
- No third-party notices/SBOM update: kvit-works has no notices or licence file listing dependencies.

**To use it**
- Apps need no go-text `replace`; require go-text `v0.3.5`. No new functions, commands or settings.
