# Result of kvit-works-new-word-table.md

Project kvit-works, track new-word-table. On its main branch as commit 684c57070a486cdbda1885a490ab2bc09e5b517f, 2026-12-13T19:23:39.158Z.

## Took kvit-ui corrected word table
- Ran `./build.sh --update-gh`: `go.mod` now `kvit-ui 44a1d0b`, which holds `d7ec782`. Skill copies in `.claude/skills/kvit-ui/` refreshed with it.
- `ui/shell/tracklist_test.go` in `TestTrackListGroupsHomeActiveAndArchivedTracks` now expects `Collapsed, 2`.
- Added `sourceWithoutWords` in `internal/testenv/words.go`, appended to `uitest.SourceWithoutWords`: `cmd/kvit-works/shot*.go` and `shots.go`, `fixture.go`, `check.go`, console/file reports including `ui/clientlog/usage/report.go`, `cmd/stub-claude`, `cmd/stub-copilot`, `internal/stubbin`, test helpers, `tools/`.
- Re-ran `TestCaptureAnsweringAQuestion` with `KVIT_UX_ROUND=<folder>`; seven tables rewritten. Results in `ux/word-table-recheck-2026-12-13.md`: 0 of 174 rows marked wrongly, `Set at` right 89 of 112.
- Added `TooltipWords() string` to `exchangesLabel` in `ui/conversation/actions.go`; `1 turn` is now `on hover`.

## Differed
- Listed more than the brief's minimum, to stop test data matching app text by chance.
- Added `TestTheSourceWithoutWordsIsThere` and extended `TestARowsAndTextsOwnCardsAreListedAsShownOnHover`; they fail without the lists.
- Wrote `briefs/kvit-ui-word-table-fixes.md` requesting kvit-ui's next fixes, because the asking track is archived and cannot read a reply.

## Not done
- Hovers compared via `TooltipWordsOf` in a scratch copy, not by resting the pointer on each control.
- `./build.sh --test`: 4300 tests, 2 failed but pass alone: `TestAnAgentsRequestForAProjectIsAnsweredAsItsTurn`, `TestTwoClientsOnOneShellFollowAndTakeIt`.

## To use
- Set `uitest.SourceWithoutWords`; folder covers subtree. Set `TooltipWords()` on self-drawn hover cards. Replay: `KVIT_UX_ROUND=/some/folder go test ./ui/window -run '^TestCaptureAnsweringAQuestion$' -count=1`. Still wrong: 22 `Set at` wrong, 12 missing, 1 hover missing on 6 screens, 7 of 121 `Gone` still shown.
