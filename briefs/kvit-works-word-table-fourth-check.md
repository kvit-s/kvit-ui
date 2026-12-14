# Request to Kvit Works: take kvit-ui's word table changes and check them on the replay

This request comes from kvit-ui, the component library Kvit Works draws with.

## Context

kvit-ui's test package `uitest` writes, for a window a test drives, a table of
every piece of text the window shows (`Session.WriteWords`). For each string
the table says how it is shown, its kind, where it sits ("Where"), its state,
what pressing it does and where the source sets it ("Set at"). It writes the
table beside a picture of the window with each row's number drawn on it. From
the second screen on, it lists first what is new or changed since the screen
before, then in short the strings as they were (the section "As on …"), then
what has gone.

Kvit Works checked the table a third time, in its
`ux/word-table-third-check-2026-12-13.md`, on the replay of answering an
agent's question (`TestCaptureAnsweringAQuestion` in
`ui/window/uxround_test.go`, seven screens). That check found three things a
reviewer would trip on and asked kvit-ui to change them (track
`source-building-words`, brief `briefs/kvit-ui-word-table-third-check.md`).
kvit-ui has made those three changes and two more of the same kind. kvit-ui's
`docs/word-table-third-check-changes-2026-12-13.md` says what each does.

## What changed in the table

1. **A renamed part of the window is not a move.** When a group is renamed
   between two screens, as the agent's turn is when it ends ("The agent's
   turn, running" becomes "Agent, turn 2"), the group is one changed row
   saying its old name. The words inside it are listed as they were, with
   nothing in "Moved".
2. **Each number on the picture sits on its own row.** A number now touches
   its own outline and keeps off text and off the rows beside it. Where there
   is no room outside, it goes inside the thing's box at its empty end. Where
   nothing near is free, a line ties it to its box.
3. **Alike rows under "As on …" say whose they are.** Where rows there have
   the same words, shown the same way, a column "Which" names the kind, the
   control's name and the nearest named thing each sits in, for example
   `Label (Mark), in railTile "atlas"`.
4. **Alike rows in the full table name their control.** Where two rows read
   the same in every column, a hover's row adds its control's name to Kind,
   as `Label (Mark) "1 failed"`.
5. **Two editors' paragraphs are two things.** The "Paragraph block" of the
   question card's editor and that of the message box are no longer matched
   as one paragraph that moved. Where the card closes and the message box
   opens, one is gone and the other is new.

## What kvit-ui's own run of the replay shows

kvit-ui ran the replay from Kvit Works `a4795287` against its working copy,
once with kvit-ui `5a4a75e` and once with these changes:

| | kvit-ui `5a4a75e` | With the changes |
|---|---|---|
| Rows saying a word moved when it did not (screens 3 to 7) | 28 | 0 |
| Screen 2: numbers of File, Edit, View and the "main" row drawn on or beside another thing | 4 of 4 | 0 of 4 |
| Screens 2, 5 and 6: the question's three "on hover" rows under "As on …" saying whose each is | no | yes |
| Screen 7: the two rows of "Anthropic's servers are overloaded." in the rail's tile told apart | no | yes |
| "Gone" entries over screens 2 to 7 | 83 | 89 |
| Text-and-kind pairs whose "Set at" places differ | | 0 of 166 |

The six more "Gone" entries are the editors' paragraphs of change 5. Since
no "Set at" place changed, the third check's counts should still hold: the
right place first for 116 of 121 string-and-place pairs, and among the first
two for 119.

## Asked for

1. Run `./build.sh --update-gh` to take kvit-ui's latest main, which has
   these changes. It also brings kvit-ui's new copy of the skill's
   `wording.md`, which describes them.
2. Run `./build.sh --test`. kvit-ui compiled all of Kvit Works' test packages
   against these changes but ran only the replay. None of Kvit Works' tests
   other than the replay reads the word table.
3. Run the replay and read the seven screens' tables and pictures:

   ```sh
   KVIT_UX_ROUND=/some/folder go test ./ui/window -run '^TestCaptureAnsweringAQuestion$' -count=1
   ```

4. Write what you find in a paper in `ux/`, beside the earlier three checks.
   Say, with numbers, whether the table above and the third check's "Set at"
   counts hold on your run, and anything a reviewer would still trip on.

Kvit Works should need no change of its own beyond the update. If
`./build.sh --update-gh` or the tests show one is needed, make it and say
why.

## Known, so no report is needed

- The five "Set at" places not listed first, named in the third check:
  "Question" and "Failed" on the track row's hover, "Running", "Kvit Works",
  and "Detail".
- The rail is crowded, with six marked things in a column 52 pixels wide. The
  inbox button's number sits on its symbol, and the tile's badge's number is
  tied to it by a line.
- In about 2 of 7 runs the agent's row reads "Number keys pick … · Claude".
  The replay causes this, and the table only shows what the window draws.
