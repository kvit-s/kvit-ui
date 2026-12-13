# Result of kvit-works-word-table.md

Project kvit-works, track word-table. On its main branch as commit a386cb6640668c0f4231baf0c4c67f486fe6df4b, 2026-12-13T09:48:43.679Z.

# Word table check — Kvit Works, 2026-12-13

**Done.** Updated to kvit-ui 37d71b8; `ui/window/uxround_test.go` now uses one `uitest.Attach(t,screen,ui,window)` Session for all screens, reflection helper removed; re-ran `TestCaptureAnsweringAQuestion` with new `Session.WriteWords` tables; fixed small own faults; moved `uitest.Verbs`/`ProperNouns` to `internal/testenv/words.go`, removing three per-package copies.

**Findings (7 screens, 195 rows, 171 strings).** Screen-reader-only: all round-1 strings so marked; all 24 “on hover” rows correct. Missed: `AddTooltip` and `Label` tooltips (rail name, project path, inbox count, question over marks, “New track (Ctrl+N)”), and “Pull” repeating its label. Wrong marks: 11/183 — 8 hovers as screen-reader-only; “Message” as drawn from inside a sentence; status “·” as screen-reader-only; “Edited 2 files…” as cut short; plus skipped nodes listed and 12 controls doubled with inner label. Set-at: 89 have one, 52 wrong — 15 words not in source, 37 path-order collisions; 46 of 82 without one are app words (`+` chains, kvit-ui “…”/shortcuts, kvit-notes blocks). Drawn-not-told: 13 lines, none ours — 6 kvit-notes Markdown-table cells (real kvit-notes fault), 7 table mistakes (counts in names, “AT”, agent name, typed answer). Deltas: screens 3–6 full rows 122–140 → 12–39, keeping all round-1 strings; screen 7 churned 25/59 rows on group rename, re-listed as gone.

**Different.** `build/ux/round1/review/words.md` is gone; compared against round record + `ux/wording-pairs.md`.

**Not done.** No failure-list review or owner questions per brief; unfixed: kvit-notes table, rest listed in report.

**To use.** See `ux/word-table-check-2026-12-13.md`; new `TooltipWords()` on `words`/`pressRow` (`ui/conversation/convparts.go`); `go.mod` pins 37d71b8. For kvit-ui: rank Set-at by component package, case-sensitive, follow `+`/“…”/shortcuts; read `AddTooltip`/`Label` tips; drop skipped nodes; count enclosing names as told; require whole lines for drawn, ellipsis for cut-short; ignore place names in deltas; status “·” is told as label.
