# The word table after Kvit Works' second check

*kvit-ui, 2026-12-13. Answers Kvit Works' paper
`ux/word-table-recheck-2026-12-13.md` (Kvit Works commit `684c5707`), sent as
the brief `briefs/kvit-ui-word-table-fixes.md` from Kvit Works' track
`new-word-table`.*

## Context

kvit-ui's test package `uitest` writes, for a window a test drives, a table of
every piece of text the window shows (`Session.WriteWords`), beside a picture
of the window with each row's number drawn on it. For each string the table
says how it is shown (drawn, cut short, on hover, only told to a screen reader
and so on), its kind, where it sits, its state, what pressing it does, and
where in the source it is set ("Set at"). From the second screen of a task on,
it lists first what changed since the screen before and then what has gone.
An agent reviewing a screen's wording reads the table instead of guessing
from the picture.

Kvit Works checked the table a second time, with kvit-ui `44a1d0b`, on the
replay of answering an agent's question (`TestCaptureAnsweringAQuestion` in
Kvit Works' `ui/window/uxround_test.go`, seven screens), and asked for seven
changes. All seven are made. This paper gives the counts the brief asked for,
says what the table does now for each change, and lists what is still wrong.
Two rules beyond the seven changes, described under "Two further rules", put
right most of what the seven left wrong.

## Results

Kvit Works' code at `684c5707` was run against this working copy of kvit-ui
(see "How the numbers were taken"), with Kvit Works' folders that build words
listed and the replay's own data named, as Kvit Works is asked to do (see
"Kvit Works' part"). Each "Set at" place was judged against the right places
Kvit Works' paper names; the strings it does not discuss were taken as right
where they were right before and their first place did not change.

| | Kvit Works' paper (`44a1d0b`) | Now |
|---|---|---|
| Distinct rows (same text, way shown and kind count once) | 174 | 167 |
| String-and-place pairs | 112 | 118 |
| Right place listed first | 73 | 113 |
| Right place among the first two | 89 of 112 | 116 of 118 |
| Right place among all listed (now up to three) | 89 of 112 | 117 of 118 |
| Kvit Works' or kvit-ui's own words with no place | 12 | 0 |
| Words of the test data given a place | 3 | 0 |
| Controls whose own hover the table leaves out | 1 control, on 6 screens | none |
| "Gone" entries for something still on the screen | 7 | 0 |
| "Gone" entries over screens 2 to 7 | 121 | 83 |
| Rows marked "on hover, repeats what is drawn" | 2 | 0 |

The 118 pairs are more than 112 because twelve strings that had no place
now have one, while "Attach files", "Search" and "Settings" are now one row
with their tooltips, and "Committing.", "main", "Next" and "Commit
(Recommended)", words of the test data, rightly have none. The same text can
also get different places on different rows, since the places now depend on
the components around each row: "New agent" on the empty state points to
`ui/window/stageblank.go:68`, and the Agents heading's "New agent" to
`views/ui/sections.go:307`.

Without the replay naming its data, "main", "Next" and "Commit
(Recommended)" keep a place from a literal that spells them the same way
(`views/ui/briefresult.go:443`; and `ui/window/scheduledtaskdialog.go:309` and
`ui/mailpages/work.go:211`, both marked "(a guess)"), which makes 121 pairs
with 117 right among those listed.

One pair is still wrong, and four list the right place second:

| String | Listed | Right |
|---|---|---|
| "Question" on the track row's hover | `views/ui/agentstate.go:111`, `views/ui/olditems.go:106` | `views/ui/text.go:274`, not listed |
| "Failed" on the track row's hover | `views/ui/agentstate.go:96`, `:117`, `views/ui/projection.go:938` | third |
| "Running" (the detail header's mark) | `ui/statemark/statemark.go:101`, `ui/shell/detailheader.go:201` | second |
| "Kvit Works" (the window title) | `ui/window/capture.go:139`, `ui/window/shell.go:36` | second |
| "Detail" (the detail pane's name) | `ui/window/focus.go:83`, `ui/window/stage.go:258` | second |

The two hovers have no signal the table can read. The track row's hover
words reach the row as plain strings from the view model
(`views/ui/projection.go:930`–`942`, "Failed" there and "Question" through
`waitingPhrase` in `views/ui/text.go`), and three files of `views/ui` spell
both words the same way for other things: an agent's state in
`agentstate.go` and an old item's reason in `olditems.go`. Neither the
words of the row, of its mark nor of the rows beside it are set in
`projection.go` or `text.go`, so they rank by file name. "Running" is first
placed in the file of its own component, the state mark, which writes the
same word as its default; the detail header sets it again. "Kvit Works" is
the window's title, which has no component around it to rank by. "Detail"
first points to the words spoken when the pane takes the focus, which are
not the pane's name.

## The seven changes

### 1. Set at within one folder

The places of a word are ranked in these tiers, best first:

1. the file that declares the word's own component, which for a kvit-ui
   component's own words, such as a `SectionHeading`'s "Expanded", is that
   component's file (`kvit-ui/sectionheading.go:464`);
2. the files where the other words of its node and the nodes around it are
   set (see "Two further rules");
3. the files that declare the app's components around the word, nearest
   first, with the nearest one's file first, then the files holding their
   handlers;
4. the folders the app lists in `uitest.SourceBuildingWords` (change 2);
5. the rest of the folders of those components and handlers;
6. kvit-ui's folder;
7. the folders of the window's other components;
8. everything else.

Within a tier, a place ranks higher when more of the words related to it
(see "Two further rules") have their first place in the same file, then
when its fixed text is longer, then by file name, then by how near it is to
those words' places in the file, and then by line number (as a number, so
`:76` comes before `:228`). A place in tier 7 or 8, or in tier 5 outside the
folders of the nearest component and its handler, is marked "(a guess)".

The listing shows up to two lines of the first file, then the first line of
the next file, then "and N more", so a word set in two places of one file
does not push the next file out of view.

On the replay, "atlas is running" now points to `ui/shell/rail.go:833`,
"Question keys is running" and "Question keys needs you" to
`ui/shell/tracklist.go:880`, "Nothing open" to `ui/window/stageblank.go:46`,
the question card's "Review" to `ui/conversation/questionbox.go:2142`,
"Expanded" and "Collapsed" to `kvit-ui/sectionheading.go:464` and `:462`, and
"New track", "Add project", "Your message, turn 1", "Show inbox", "More
actions" and "2 changes" have their right place first. "Reply…" lists
`ui/conversation/view.go:690` and `:1209`, both of which set the placeholder.

### 2. Folders that build words

`uitest.SourceBuildingWords` is a list of folders, from the app module's
root, whose code builds the words its components show without being a
component's or a handler's folder, such as a view model's. Their places rank
after the files of the word's components and handlers and before the rest.
An app fills it in a test package's `init`, as it fills `SourceWithoutWords`.

With Kvit Works' `views/ui`, `views/rows` and `ui/workstokens` listed, the
Agents, Files and More headings point first to `views/ui/sections.go:312`,
`:360` and `views/ui/projection.go:1029`, and the menu's "Project" to
`ui/window/menubar.go:266`. With the words set beside them (see "Two
further rules"), Changes, Terminal and the heading's "New agent" come first
too; the track row's "Failed" hover lists the right place third and its
"Question" not at all (see Results). Without the list, the same words are
marked "(a guess)" and Agents, Changes, Files, More and the "Failed" hover
lose their right place again.

Kvit Works has not listed them yet; a request to do so is sent to Kvit
Works (see "Kvit Works' part").

### 3. Strings built over several statements, counts, and patterns

The source is now read for strings a function builds from literals and
values:

- `x = "…"` or `x := "…"` followed by `x += …` is one string, placed at the
  line of the last `+=`. `:=` starts a variable afresh and `=` adds a second
  way it can be set, up to twelve ways per variable. A struct field set in
  one function and added to in another is read the same way.
- `strconv.Itoa`, `FormatInt`, `FormatUint` and `FormatFloat` give a number,
  so `strconv.Itoa(n) + " " + word` matches "1 needs you".
- A pattern's fixed text must still make up a third of the word, unless
  every value it leaves is shown elsewhere on the screen (or is one part of
  such a string between " · " or ", "), is a literal of the pattern's own
  folder, or is under three characters. A track's title shown in the track
  list therefore lets "Question keys failed" match `"… failed"`.
- A pattern whose values are all numbers wins over one whose values are
  words, and a space next to a value stays part of the fixed text, so
  `"Commit " + x` does not match "Committing.".
- A word under three characters is placed only through a literal with
  kvit-ui's access-key marker, such as `"&Go"`.

Newly placed on the replay: "Expanded, 1" and "Collapsed, 2 · +4 −0"
(`kvit-ui/sectionheading.go:472`), "Edited 2 files, 4 lines added, 0
removed" (`ui/conversation/foldline.go:143`), "⟲ Commit the change · 0s"
(`ui/conversation/activityline.go:160`), "1 needs you", "1 waits for you"
and "1 failed" (`ui/workstokens/workstokens.go:140`), "Commit the change ·
running" (`core/turnwork/summary.go:100`), the overview row's three marks
(`ui/shell/overviewsection.go:795`–`797`), "Question keys failed"
(`ui/shell/tracklist.go:882`), "Your own answer to Digits pick only…"
(`ui/conversation/questionbox.go:2032`), "Detail, Number keys pick…"
(`ui/shell/detailheader.go:441`), "Bulleted list block"
(`kvit-notes/editor/access.go:77`) and the "Go" menu
(`ui/window/menubar.go:262`).

"(a guess)" also marks three right places outside the folders of the word's
components: "Anthropic's servers are overloaded."
(`agent/stream/failure.go:94`), "Commit the change · running" and "Detail".
When a test does not name its data, it marks two of the three places that
words of the replay's data get by chance; "main" is not marked, because
`views/ui` is a folder that builds words.

### 4. A hover under every control

Whether a control's hover is already in the table is decided per control:
a tooltip line is left out only when the same control already lists it. A
control that shows a hover and has no words of its own, such as the track
row's mark (`ui/shell/tracklist.go:806`) and the rail tile's dot, gets its
own row "on hover". On the replay, a check comparing each visible control's
`kvitui.TooltipWordsOf` with the table finds no hover missing on any of the
seven screens; with `44a1d0b` it found these two controls on six screens.

### 5. What has gone, and what changed

The table matches a string to the screen before first by the screen-reader
node that holds it, so a control whose words or state changed is one
changed row rather than a new row and a gone one. A new column, "Change",
says what changed: "new", `was "1 needs you"`, "was selected", "now
disabled", "was a Label", what pressing did, or where it moved. A gone entry
names where it was ("in WorksDetailHost › … › AgentQuestionBox") when another
string with the same words and kind is on either screen.

None of the seven entries Kvit Works found ("main", "Question keys",
"Question" on screen 2, "Show inbox" on screens 3, 4 and 7, "Pull" on screen
7) is listed as gone any more. Eight gone entries share their words with a
string still on the screen, and each is a different thing that did go: the
question card's "Review" option beside the track card's "Review", the empty
state's "New agent" beside the Agents heading's, the answer box's
paragraph, and the status bar's "main" beside the track list's "main"
row.

### 6. Fewer rows

- A symbol button's name and a tooltip that starts with it are one row "on
  hover": "Settings (Ctrl+,)", "Search… (Ctrl+K)", "Attach files…", and the
  inbox button's "Show inbox (Ctrl+Shift+I)" on screens 3 and 7. Where the
  inbox's tooltip is "1 unread (Ctrl+Shift+I)", its name "Show inbox" stays
  a row of its own, "screen reader only", since the hover does not say it.
- An editor with one paragraph is one row: the question's text, "Committed as
  4f2a9c1. What next?" and "Reply…" are listed once.
- A disabled button's tooltip, which kvit-ui writes as the label above the
  reason, is no longer marked "on hover, repeats what is drawn"; the table
  marks a tooltip so only when every line of it repeats what is drawn.

The agent's row under Agents is still three rows (the row, its title and
its age); the brief did not ask to change that.

### 7. Smaller things

- A section heading's description whose count is drawn and whose "Expanded"
  or "Collapsed" is only heard is "description, partly drawn".
- "Does" follows an action the app gave a kvit-ui component: a
  `SectionHeading`'s or `EmptyState`'s action, and a `Notice`'s, reads "runs
  ui/shell/overviewsection.go:144 (shell.newOverviewSection.func2), the
  action given to kvit-ui's SectionHeading". All four of the overview's
  heading actions name that one function, which Kvit Works uses for every
  heading's action.
- The numbers on the picture keep off drawn text: when the eight usual spots
  around a row's box all cover text or another number, the number is placed
  at the nearest free spot within 48 pixels, and only where there is none at
  the spot covering the least text. On the replay the menu titles, the rail's
  "atlas" and its "AT" monogram are no longer covered.

## Two further rules

**The words set with a word.** Words shown together are most often set
together: a heading's action beside its title, a disabled button's reason
beside its label. A word's places now rank, right after the file of its own
component, in the files where the other words of its node, of the node
above it and of the nodes inside it are first placed (unless that place is
itself a guess). Among places as near as each other, a file ranks higher
when more of those words, of the words of the nodes beside it and of the
three words before and after it in the table, are first placed there; and
within one file, a line ranks higher the nearer it is to where the words of
its node, of the node above and of the nodes inside are placed, leaving out
the word's own words with what kvit-ui adds ("New track (Ctrl+N)" for "New
track"). On the replay this puts first "Changes" (`views/ui/sections.go:352`,
beside its action "Review all" at `:350`), "Terminal" (`:424`, beside "Open
terminal" at `:416`) and the Agents heading's "New agent" (`:307`, beside
"Agents" at `:312`). "Commit…" now points first to
`views/ui/projection.go:1657`, where the view model sets the label, beside
its reason "Nothing to commit" at `:1665`, rather than to the button's
fallback in `ui/shell/overviewcard.go`.

**The test's own data.** A test names the words it put into the app's data
with `Session.TestData`, and those words get no place. A word that holds
one among the app's own words, such as "Question keys failed", is still
placed, and the data counts as a value shown elsewhere for the patterns.

## Kvit Works' part

Kvit Works needs three changes to see this: to take this kvit-ui commit once
it is on GitHub; to list its folders that build words in
`internal/testenv/words.go`:

```go
uitest.SourceBuildingWords = append(uitest.SourceBuildingWords,
	"views/ui", "views/rows", "ui/workstokens")
```

and to name the replay's data in `ui/window/uxround_test.go`, where the
session is made:

```go
session.TestData("atlas", "Question keys", "main", "Next", "Commit (Recommended)",
	"Run the full suite", "Stop here", "Picture of the card (Recommended)")
```

The request was sent to Kvit Works as a track of its own that starts once
this work is pushed to GitHub.

### Kvit Works' tests with this kvit-ui

None of Kvit Works' tests reads `Session.Words` outside the replay, which
runs only when `KVIT_UX_ROUND` names a folder. All of Kvit Works' tests at
`684c5707` were run against this kvit-ui, with the list above filled. Of 127
packages, 122 passed in one `go test ./...` run, and the other five pass when
each is run on its own, except two failures that also happen with kvit-ui
`44a1d0b`:

| Package | Run together | Run on its own |
|---|---|---|
| `agent/cluster`, `ui/statemark`, `ui/window/joinedtest` | one test each failed | pass |
| `cmd/kvit-works` | `TestTheWindowsStatesFollowTheInterfaceRules` reports KEY-9 for the `old-item-why` state ("Tab goes back up, from symbol button "Go to end"") | fails in 2 of 7 runs with this kvit-ui and 1 of 5 with `44a1d0b`; the check that reports it does not run the code this change touched |
| `ui/window` | the 10-minute limit stopped the package | as a whole package, 17 tests with this kvit-ui and 14 with `44a1d0b` wait 30 s for the stand-in agent and fail ("waited 30s for the question"); each of the 17 passes alone |

## How the numbers were taken

Kvit Works at `684c5707` was copied out of its repository (`git archive`) into
a scratch folder, with a copy of its `go.mod` that points
`github.com/kvit-s/kvit-ui` at this working copy, and the replay was run with
Go's `-overlay` replacing two files: `internal/testenv/words.go`, filling
`SourceBuildingWords` as above, and `ui/window/uxround_test.go`, naming the
replay's data as above and, on each screen, listing every visible control
whose `kvitui.TooltipWordsOf` holds a line the table does not list under that
control. The same run with kvit-ui `44a1d0b` gave the
"paper" column, which matches Kvit Works' counts. Places were compared pair
by pair between the two runs, and every pair that changed was checked in the
source.

## Tests

In `uitest`: `TestSetAtRanksTheFilesOfTheWordsComponentsFirst` (the tiers,
the component's own file, building folders, "(a guess)");
`TestSetAtReadsStringsTheSourceBuilds` (`+=` chains, counts, the share rule
with values known, test data that must not match, the access-key "Go", and
a method value's handler); `TestSetAtRanksByTheWordsSetWithIt`, which fails
for all three of its words when the words around them are not read;
`TestWordsGiveTheTestsDataNoPlace`; `TestPlaceTagKeepsOffText`;
`TestWordsListAHoverUnderEachControlThatShowsIt`;
`TestWordsJoinWhatSaysTheSameThing`;
`TestWordsMarkAHeadingsCountAndFollowItsAction`; and
`TestWordsTableSaysWhatChangedInAWord`. The four `TestWords…` tests fail with
kvit-ui `44a1d0b`'s `uitest` for the faults they cover. `./build.sh --test`
passes.
