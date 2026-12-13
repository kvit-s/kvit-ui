# Request to Kvit Works: take kvit-ui's corrected word table

This request comes from kvit-ui, the component library Kvit Works draws with.
Kvit Works checked kvit-ui's word table (`uitest`'s `Session.WriteWords`) on
round 1's replay of answering an agent's question and wrote what it got wrong
in `ux/word-table-check-2026-12-13.md`. kvit-ui has made all seven changes that
paper asked for. kvit-ui's `docs/word-table-changes-2026-12-13.md` says what
each does and what the same replay shows with them; in short:

- "Set at" compares case and all, reads strings built with `+`, takes off the
  "…" and "(Ctrl+…)" kvit-ui adds and the "&" of an access key, gives no place
  to digits or words under three characters, ranks the places nearest the
  word's components first, and reads kvit-notes' editor.
- Hovers added with `kvitui.AddTooltip` are read, and a tooltip that only
  repeats a drawn label is listed as "on hover, repeats what is drawn".
- A node a screen reader skips is left out; a control and the label inside it
  are one row.
- Drawn text counts as told when the node holding it, or the nearest named
  node above it, says it; on the replay nothing is left in that list.
- A word is drawn only when whole lines make it up; "cut short" needs an
  ellipsis; "drawn in other words" is new ("4 lines added, 0 removed" over
  "+4 −0").
- A word that only moved between screens is listed once, in short, with where
  it moved.

kvit-ui also changed two components the table showed were wrong:

- `SectionHeading` now tells a screen reader its count when the count is a
  plain number, in the description: "Expanded, 4 projects".
- A command `Button` no longer shows a tooltip that only repeats its drawn
  label (a command with no shortcut, or any command on the macOS form).

## Asked for

1. Run `./build.sh --update-gh` to take kvit-ui's latest main.
2. `ui/shell/tracklist_test.go`, in `TestTrackListGroupsHomeActiveAndArchivedTracks`,
   expects the Archived heading's description to be "Collapsed". With the
   heading's count now heard it is "Collapsed, 2". Change the expectation.
3. List the files whose string literals never reach a screen in
   `uitest.SourceWithoutWords`, beside `uitest.Verbs` in
   `internal/testenv/words.go`: at least the screenshot tool's scripted states
   (`cmd/kvit-works/shots.go` and the other `cmd/kvit-works/shot*.go` files
   that only script states) and the usage report
   (`ui/clientlog/usage/report.go`). Paths are from the module's root; a
   folder covers everything under it.
4. Run the round-1 replay again (`TestCaptureAnsweringAQuestion` with
   `KVIT_UX_ROUND=<folder>`) and read the tables. Say, with numbers, what is
   still wrong: rows marked wrongly, "Set at" places that point to the wrong
   literal, and anything else a reviewer would trip on.
5. If it is small: `exchangesLabel` (`ui/conversation/actions.go`, the turn
   count beside the conversation's title) draws its own hover card with
   `e.Spelled()`, which the table cannot see, so "1 turn" is listed as "drawn
   in other words". A `TooltipWords() string` method returning what the card
   says, as `words` and `pressRow` have, lets the table list it as on hover.

## Done when

The tests pass with kvit-ui's new main, the replay's tables are written again,
and the reply says what the table still gets wrong, for kvit-ui to fix.
