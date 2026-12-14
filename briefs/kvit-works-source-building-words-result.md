# Result of kvit-works-source-building-words.md

Project kvit-works, track source-building-words. On its main branch as commit a4795287c46e7669d7c9cfaab11f9b98fa2f704f, 2026-12-14T02:22:27.982Z.

## Word-table sources: done

Updated to kvit-ui `5a4a75e1b32f` (`go.mod`/`go.sum`) and re-ran `TestCaptureAnsweringAQuestion` (`KVIT_UX_ROUND=<folder> go test ./ui/window -run '^TestCaptureAnsweringAQuestion$' -count=1`).

Filled `uitest.SourceBuildingWords` in `internal/testenv/words.go` and named the replay's data with `c.session.TestData(...)` in `ui/window/uxround_test.go`. Results are in `ux/word-table-third-check-2026-12-13.md`.

Counts hold: right “Set at” first for 116/121 pairs (kvit-ui: 113/118), among first two for 119/121 (116/118), among all listed for 120/121 (117/118); 0 of the 12 own-words without a place; 0 test-data words placed; 0 “Gone” for things on screen; 83 “Gone” on screens 2–7. Mark hover, “Change” (`was "1 needs you"`, `was selected`), one-row symbol-button and editor rows also hold. Without the lists: 109 first, 113 among two, with `main`, `Next`, `Commit (Recommended)` misplaced. Remaining reviewer trips: 22 unchanged words listed as changed on screen 7 after the turn group rename; tag numbers beside neighbour rows (e.g. screen 2: `27`, `15`, `5`); question listed three times “on hover” without control identity; agent row sometimes `· Claude`.

### Differently and why
Listed `views/ui`, `views/rows`, `ui/workstokens` plus `core/turnwork`, which fixed `Commit the change · running` as a guess. Left `agent/stream` out: listing it pushed the window title’s right place to third. Built `TestData` from test values via new `roundData()` (project/track names, `main`, messages, question text/header/options/descriptions) so data changes cannot leave it stale. Extended `TestTheSourceWithoutWordsIsThere` to fail if a listed folder is renamed. Counted 121 pairs not 118, counting `Review`, `New agent`, `Failed` twice for different rows.

### Not done
`agent/stream` failure text stays “(a guess)”; flaky-test cause (`· Claude` row, `agent/machines`, 2 `ui/window` load failures) not investigated — all pass alone.

### To use
`sourceBuildingWords` in `internal/testenv/words.go`; `roundData()` + `TestData` in `ui/window/uxround_test.go`; follow-up request in `briefs/kvit-ui-word-table-third-check.md`.
