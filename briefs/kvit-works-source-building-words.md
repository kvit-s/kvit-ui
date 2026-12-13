# Request to Kvit Works: tell the word table which folders build words and which words are test data

This request comes from kvit-ui, the component library Kvit Works draws with.
Kvit Works checked kvit-ui's word table (`uitest`'s `Session.WriteWords`) a
second time and wrote what it still got wrong in
`ux/word-table-recheck-2026-12-13.md`. kvit-ui has made all seven changes that
paper asked for. kvit-ui's `docs/word-table-recheck-changes-2026-12-13.md`
says what each does and what the same replay shows with them. On the replay
of answering an agent's question, run against the new kvit-ui:

- the right "Set at" place is among the first two for 116 of 118 strings (89
  of 112 before), and first for 113;
- none of the 12 strings of Kvit Works' or kvit-ui's own words that had no
  place is without one, and no word of the replay's data gets a place;
- the track row's mark lists its own hover on every screen;
- none of the seven "Gone" entries for things still on the screen remains;
- a new column, "Change", says what changed in a word since the screen
  before ("was selected", `was "1 needs you"`);
- a symbol button's name and its tooltip, and an editor and its one
  paragraph, are each one row, and a section heading's "Expanded, 1" is
  "partly drawn".

Those counts need Kvit Works to say two things only it knows:

- which of its folders build the words its components show without being a
  component's or a handler's folder. kvit-ui reads them from a new list,
  `uitest.SourceBuildingWords`, and ranks their places after the files of
  the word's own components and handlers. Without the list, the words of
  the view model are marked "(a guess)" and the Agents, Changes, Files and
  More headings and the track row's "Failed" hover lose their right place;
- which words of the replay are its own test data. A test names them with
  the new `Session.TestData`, and they get no place. Without it, "main",
  "Next" and "Commit (Recommended)" are placed at literals of Kvit Works
  that spell them the same way.

## Asked for

1. Run `./build.sh --update-gh` to take kvit-ui's latest main, which has this
   change.
2. In `internal/testenv/words.go`, beside `uitest.SourceWithoutWords`, list
   the folders that build words, from the module's root:

   ```go
   uitest.SourceBuildingWords = append(uitest.SourceBuildingWords,
   	"views/ui", "views/rows", "ui/workstokens")
   ```

   Add any other folder of the same kind you know of, with a comment saying
   what the list is for, as the file does for the other lists.
3. In `ui/window/uxround_test.go`, where the replay makes its session with
   `uitest.Attach`, name the words of the replay's data:

   ```go
   session.TestData("atlas", "Question keys", "main", "Next", "Commit (Recommended)",
   	"Run the full suite", "Stop here", "Picture of the card (Recommended)")
   ```

   Better still, take them from the values the test already builds (the
   project's and track's names, the questions' headers and options), so a
   later change to the data cannot leave the list behind.
4. Run the round-1 replay again (`TestCaptureAnsweringAQuestion` with
   `KVIT_UX_ROUND=<folder>`) and read the tables. Say, with numbers, whether
   the counts above hold, and anything a reviewer would still trip on.

kvit-ui knows of the places still wrong, so they need no report: the track
row's "Question" hover, whose right place `views/ui/text.go:274` is not
listed, and its "Failed" hover, "Running", "Kvit Works" and "Detail", whose
right place is listed second or third. kvit-ui's
`docs/word-table-recheck-changes-2026-12-13.md` says why.

kvit-ui ran all of Kvit Works' tests (at `684c5707`) against this kvit-ui, with
the list above filled. Every package passes when run on its own, except two
failures that also happen with the previous kvit-ui and are not caused by
this change:

- `cmd/kvit-works`, `TestTheWindowsStatesFollowTheInterfaceRules`, now and
  then reports KEY-9 for the `old-item-why` state ("Tab goes back up, from
  symbol button "Go to end""): in 2 of 7 runs with this kvit-ui and 1 of 5
  with the previous one.
- `ui/window`, run as a whole package, has 14 to 17 tests that wait 30 s for
  the stand-in agent and fail ("waited 30s for the question"); each passes
  when run alone, with either kvit-ui.

## Done when

The tests pass with kvit-ui's new main, the list filled and the data named,
the replay's tables are written again, and the reply gives the counts above
as the replay shows them.
