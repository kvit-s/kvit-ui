# Result of drop-go-text-replace-kvit-cash.md

Project kvit-cash, track drop-go-text-replace. On its main branch as commit 723a47dac293898cfc342aae62095f93561083b9, 2026-12-03T18:59:20.750Z.

## Drop go-text `replace` — done in kvit-cash

### Done
- `build.sh`: deleted the `--update-gh` block that moved the go-text `replace` to `$module/third_party/typesetting@main`. The update step now runs end-to-end with no reference to `third_party/typesetting`.
- `go.mod` / `go.sum`: moved kvit-ui `2a4ecabec00e` → `ae883a83ba99`, which has `text/internal/fontscan`, deleted the line `replace github.com/go-text/typesetting => github.com/kvit-s/kvit-ui/third_party/typesetting ...`, ran `go mod tidy`. `go list -m github.com/go-text/typesetting` prints `github.com/go-text/typesetting v0.3.5` with no `=>`.
- `packaging/notices/main.go` and `main_test.go`: removed the replaced-go-text case; go-text is an ordinary module with its own `LICENSE`, and kvit-ui's embedded copy is listed in the README as `github.com/kvit-s/kvit-ui/text/internal/fontscan/ — a modified copy of go-text's fontscan package, under go-text's licence`.
- `CLAUDE.md` no longer mentions the `replace` line; refreshed `.claude/skills/kvit-ui/`; no non-history text describes the old patched module.

### Differed from brief
- Notices change was generalised: any compiled-in folder with its own licence file is now shipped, not only go-text. This also adds go-text's `harfbuzz/LICENSE` (MIT), missing from earlier packages.
- The kvit-ui move also brought `rsc.io/qr v0.2.0`, as the brief warned current `main` would.

### Not done
- `./build.sh --test` is not green: `engine/ledger`, `engine/scale`, `engine/selection` 100 ms limits (105–138 ms here, 142–362 ms on clean old commit) and `views/overview` year-view fail identically without this change, so left alone per the brief's stop rule.
- App not run on Windows hardware.

### To use it
- No `replace` line needed; require kvit-ui ≥ `ae883a83` and go-text `v0.3.5`. Use `./build.sh --update-gh` as before. Shipped licences now include the `text/internal/fontscan/` entry and `harfbuzz/LICENSE`.
