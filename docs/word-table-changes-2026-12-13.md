# The word table after Kvit Works' check

*kvit-ui, 2026-12-13. Answers Kvit Works' report `ux/word-table-check-2026-12-13.md`
(Kvit Works track `word-table`), written from kvit-ui's brief `briefs/kvit-works-word-table.md`.*

## Context

kvit-ui's test package `uitest` writes, for a window a test drives, a table of
every piece of text the window shows (`Session.WriteWords`): how each string is
shown, its kind, where it sits, its state, what pressing it does and where the
source sets it. An agent reviewing a screen's wording reads it beside a picture
of the screen with each row's number drawn on it.

Kvit Works ran the table on round 1's replay of answering an agent's question
(`TestCaptureAnsweringAQuestion` in Kvit Works' `ui/window/uxround_test.go`,
seven screens) and checked every row by hand. It found 11 of 183 rows marked
wrongly, 52 of 89 "Set at" places wrong, every row of the "drawn, not told to a
screen reader" list a mistake of the table or of another module, and the
comparison between screens inflated by place names. It asked for seven changes.
All seven are made, and this paper says what each does now and what the same
replay shows with it.

## How the numbers were taken

Kvit Works' code as its track left it was rebuilt from the track's changes in
a scratch copy and run against this kvit-ui with a `replace` line in a copied
`go.mod`, once with kvit-ui's previous commit
(`37d71b8`) and once with this change. Counts are of distinct rows across the
seven screens, as in Kvit Works' paper (the same text, way shown and kind count
once).

| | Before | After |
|---|---|---|
| Distinct rows | 195 | 176 |
| Distinct strings | 171 | 158 |
| Strings with a "Set at" place | 90 | 115 |
| Rows "drawn, not told to a screen reader" | 11 | 0 |
| Strings listed twice, as a control and as the label inside it | 12 | 0 |
| Rows of a key digit or of "Agent and model", which a screen reader skips, over the seven screens | 24 | 0 |

## The seven changes

**1. Set at.** A word is looked up case and all, with a capital allowed only
where the literal starts with one (the macOS form writes labels in title case),
so `"more"` no longer places "More". A string of digits, or of fewer than three
characters, gets no place. A chain built with `+`, such as `row.Title + " is
running"`, is read as a pattern, as a format string is. The "…" and the
"(Ctrl+…)" kvit-ui adds to a label are taken off when the label without them is
found nearer the word. A literal written with kvit-ui's access-key marker
(`"&File"`) is read without it. The places are ranked: first the packages of
the app's components the word sits in, nearest first, then its handler's, then
kvit-ui's, then the packages of the window's other components, then the rest.
The packages of components from another module, such as kvit-notes' editor,
are read too, and named from that module's root (`kvit-notes/editor/access.go:77`).
An app names files whose literals never reach a screen, such as a screenshot
tool's script, in `uitest.SourceWithoutWords`.

On the replay, "File" now points to `kvit-ui/menubar.go:264` (`"&File"`), "Push
and archive" and "Commit…" to `ui/shell/overviewcard.go`, "Your message, turn
1" to `ui/conversation/turnparts.go:360 (formatted)`, "Sidebar width 340
pixels" to `ui/window/sidebar.go:230 (formatted)`, and "AT", "1" to "5" and
"More" no longer get a place from a chance match. Words of the test data that
match a literal of the same spelling ("Next", "Stop here", "main") still get a
place by chance; most of those are in `cmd/kvit-works/shots*.go`, which Kvit
Works can list in `SourceWithoutWords`. The 115 places were not checked one by
one as Kvit Works checked its 89.

**2. Hovers.** A tooltip added with `kvitui.AddTooltip` is kept on its panel,
and `kvitui.TooltipWordsOf` reads it, a control's own tooltip, or a cut-short
label's whole text. A tooltip line already said elsewhere on the screen is
listed under its own control; one that only repeats what the control draws is
listed as "on hover, repeats what is drawn" (with the previous kvit-ui, Pull,
Push to GitHub and Commit…, whose tooltips kvit-ui now drops, as below).
On the replay, the rail tile's "atlas", the project's folder path, the inbox
button's "1 unread (Ctrl+Shift+I)", the agent's question on the rail badge,
"Question" and "Failed" on the track's row, "New track (Ctrl+N)", and
"Anthropic's servers are overloaded." on the failure marks are now on hover.

**3. Nodes a screen reader skips** are left out, and the lines they draw are
not listed as untold: an option's label and key digit in the question card, the
composer's "Agent and model". A label inside a control with the control's name
is one row with it.

**4. Drawn, not told.** A drawn line counts as told when the node holding it,
or the nearest named node above it, has it in its name, description, value or
state as whole words, or its name starts with it (a monogram). The node holding
a line is found with unison's hit test, so a row reaching past its list is
found. On the replay the list is empty. The cells of a table in an agent's
reply now count as told, since the screen reader is given the table's raw
Markdown as the block's value; that raw Markdown stays in the table as "value,
screen reader only", which is where a reviewer sees the fault.

**5. Matching drawn text.** A word is drawn only when whole drawn lines, one
after another, make it up, so "Message" is no longer drawn because a sentence
holds "message". "Cut short" needs an ellipsis. Lines of symbols only, such as
"·", are matched but never listed as untold. A word told one way and drawn
another is "drawn in other words": "Edited 2 files, 4 lines added, 0 removed"
over "Edited 2 files +4 −0", the inbox badge's "1 unread" over "1", the
composer's "Agent for the next turn: Claude". A description drawn whole, such
as a section heading's written count, is drawn.

**6. Changes since the previous screen.** A word's place and heading are left
out of what makes it the same word. A word whose only change is its place is
listed in short with what moved ("was Group "The agent's turn, running", now
Group "Agent, turn 2""), not in full and again as gone. "Under" stops at the
edge of a named part, a list, a dialog, a menu, a scrolling Region or the
status bar.

| Screen | In full before | In full after | Gone before | Gone after |
|---|---|---|---|---|
| 2 | 93 | 72 | 19 | 18 |
| 3 | 27 | 25 | 40 | 29 |
| 4 | 39 | 30 | 22 | 21 |
| 5 | 12 | 9 | 27 | 16 |
| 6 | 28 | 16 | 12 | 9 |
| 7 | 59 | 34 | 68 | 33 |

**7. Smaller things.** A handler in another module is named from that module's
root (`kvit-ui/sectionheading.go:106`), not by its path in Go's module cache.
Two nodes join into one row only when one is a label and the other a control,
so two "Paragraph block" text areas stay two rows.

The status bar's separator dot is no longer told to a screen reader
(`statusbar.go`).

## Two faults of kvit-ui the table found

- A `SectionHeading` with a plain `Count` drew the number without telling a
  screen reader; only a count written out in `CountText` or `CountParts` was
  told. The count is now told in the description either way: "Expanded, 4
  projects" (`sectionheading.go`).
- A command `Button` showed a tooltip that only repeated its drawn label when
  the command had no shortcut to add, or on the macOS form, which writes none
  there. It now shows none then (`button.go`). A symbol button, which draws no
  words, keeps its tooltip.

Both change what apps' tests see. In Kvit Works, `ui/shell/tracklist_test.go`
expects the Archived heading's description to be "Collapsed", and it is now
"Collapsed, 2". In Kvit Notes, `app/buttonkeys_test.go` expects the toolbar's
Link button, which draws "Link", to show the tooltip "Link" on the macOS form,
and it now shows none.

Kvit Works' `TestAQueuedMarkIsARingOfDashes/highContrast` (`ui/statemark`)
fails about one run in three with this kvit-ui and with the previous one.

## Tests

`TestWordsMarkHowEachStringIsShown`, `TestWordsTableListsAWordThatMovedInShort`,
`TestSetAtFindsWhereTheAppWritesAWord` and
`TestSourcePlaceNamesAnotherModulesFileFromItsRoot` in `uitest`;
`TestTooltipWordsOfReadsEveryKindOfTooltip` and the status bar check in
`TestAStatusBarKeepsWhatDoesNotFitBehindACount`, which fails with the dot
told; the button's tooltip in `TestACommandLooksTheSameEverywhere`, and the
heading's count in `TestAScreenReaderHearsACountPartsWordsJoined` and
`TestASectionHeadingOpensAndItsActionStaysItsOwn`.

`./build.sh --test` passes. Kvit Works' eleven test packages that use `uitest`
were run against this kvit-ui in the scratch copy. Eight pass. `ui/shell`
fails only in the track list test named above. `ui/statemark` has the
intermittent failure above. In `ui/window`, 14 tests timed out waiting for the
stand-in agent when the whole package ran, a slightly different 14 in each of
two runs. Each passes when run alone, with this kvit-ui and with the previous
one, except `TestAPushAndArchiveSendsTheResultBackBesideTheBrief`, which fails
in the same way with both. Kvit Notes' `app` package fails only in
the Link button test named above.
