# The word table after Kvit Works' third check

*kvit-ui, 2026-12-13. Answers the request `briefs/kvit-ui-word-table-third-check.md`
from Kvit Works' track `source-building-words`, which checked the word table a
third time in Kvit Works' `ux/word-table-third-check-2026-12-13.md`
(Kvit Works commit `a4795287`), against kvit-ui `5a4a75e`.*

## Context

kvit-ui's test package `uitest` writes, for a window a test drives, a table of
every piece of text the window shows (`Session.WriteWords`) beside a picture of
the window with each row's number drawn on it. For each string the table says
how it is shown, its kind, where it sits ("Where"), its state, what pressing
it does and where in the source it is set ("Set at"). From the second screen of
a task on, it lists first what is new or changed since the screen before, then
in short the strings as they were (section "As on …", with a column "Moved"),
then what has gone. An agent reviewing a screen's wording reads the table
beside the picture.

Kvit Works checks the table on the replay of answering an agent's question,
`TestCaptureAnsweringAQuestion` in its `ui/window/uxround_test.go`, which drives
the whole window through seven screens. Its third check found the counts of
the second round still held, and three things a reviewer would trip on: a
renamed group read as a move of every word inside it, numbers on the picture
drawn beside another row's words, and rows of the "As on …" section that
nothing told apart. All three are changed in `uitest/words.go`, together with
two faults of the same kind found while checking them: rows of the full table
alike in every column, and the words of one editor taken for those of
another that moved.

## Results

Kvit Works at `a4795287` was run against this working copy of kvit-ui, once
with kvit-ui `5a4a75e` and once with the change (see "How the numbers were
taken").

| | kvit-ui `5a4a75e` | Now |
|---|---|---|
| Screen 7: rows saying a word moved from `agentPart "The agent's turn, running"` to `agentPart "Agent, turn 2"` | 22 | 0 |
| Screen 7: the turn's group listed as changed, `was "The agent's turn, running"` | yes | yes |
| Screens 3 to 7: rows saying a "Paragraph block" moved from one editor to another | 6 | 0 |
| Screen 2: numbers of File, Edit, View and the "main" row drawn on or beside another thing | 4 of 4 | 0 of 4 |
| Screens 2, 5 and 6: the question's three "on hover" rows under "As on …" saying whose each is | no | yes |
| Screen 7: the two rows of "Anthropic's servers are overloaded." in the rail's tile told apart | no | yes |
| "Gone" entries over screens 2 to 7 | 83 | 89 |
| New or changed rows, per screen 2 to 7 | 71, 22, 30, 7, 14, 32 | 71, 24, 31, 8, 15, 33 |
| Text-and-kind pairs whose "Set at" places differ between the two runs | | 0 of 166 |

The 22 rows on screen 7 were in the "As on …" section, each with the move in its
"Moved" column; the request describes them as under "New or changed". The six
more "Gone" entries and the six more new rows are the editors' paragraphs of
the third row of the table: each is now a paragraph that went and another that
came, rather than one that moved (see "Two further changes"). On screen 4 the
question's three hover rows are new, since the next question has other words,
so they are listed in full with their kind and place rather than under "As on
…". Since no "Set at" place changed, the counts of the third check hold: the
right place first for 116 of 121 string-and-place pairs and among the first
two for 119.

On screen 2, the numbers are now drawn as follows (numbers as on that screen):

| Row | Before | Now |
|---|---|---|
| 3, the File menu | under the menu bar, over the inbox button | inside File's box, before the word |
| 4, the Edit menu | under the menu bar, over the inbox button | under the word "Edit" |
| 5, the View menu | between "File" and "Edit" | under the word "View" |
| 27, the "main" row | at the start of the "New track" row | inside the row, at its empty right end |
| 15, the rail tile mark's hover | at the start of the "main" row | above the mark, inside the tile |

## The three changes

### 1. A renamed thing is not a move of what is inside it

Each word now keeps the screen-reader node of each part of "Where", with its
kind, and the node of the heading it sits under. When the table compares a
word with the same word on the screen before, it first renames the parts of
the old "Where" that are the same thing as a part of the new one: the same
node, or two nodes whose own words the table matched as one word, as a group
made again with a new name is. Only what differs after that is a move.

On screen 7, the turn's group is one changed row, `Agent, turn 2` with
`was "The agent's turn, running"`, and the agent's report, its earlier
answers, "Worked for 1s" and the editors' "Message" and "Paragraph block"
names are listed as they were, with nothing in "Moved". A heading renamed
between two screens works the same way for the words under it. A word that
did move into another group is still listed with where it moved.

### 2. A number reads as its own row's

The number of each thing marked on the picture is placed at the first of
these that is free: beside its outline at the usual places (left at the top,
above, right, below), off every other thing's box; inside its own box over
empty space, from the right end, as at the end of a list row; along the sides
of its outline, off every other thing's box; and beside its outline over
another thing's box, as under a menu title over the top of a heading. A place
is free when it is in the picture, keeps two pixels from every number already
drawn, covers no text, and does not read as another thing's number. A place
reads as another thing's when it is within four pixels of that thing's text,
on a thing with no text of its own (a symbol button, a state's dot), on a
thing inside the marked one, or at the height of another row (half the number
or more within that row's height) on that row's box or within four pixels of
its ends. What holds what is read from the screen-reader tree as well as from
the boxes, since the rail's tile is wider than the list of projects that holds
it.

Where none of these is free, the number goes at the nearest place within 48
pixels that does not read as another thing's, and a line in the mark's colour
ties it to its outline, choosing the place whose line crosses the least text
and the fewest other things. Over the seven screens, 20 numbers are tied by a
line. Numbers are one pixel narrower on each side than before, which lets a
one-digit number fit before a menu title.

### 3. Rows alike under "As on …"

Where two rows of the "As on …" section have the same words, shown the same
way, the section gets a column "Which", explained in a line above the table,
saying whose each row is: its kind, the name of its control where the row is
another of the control's texts (its hover), and the nearest named thing it
sits in. On screen 2 the question's three rows read:

| # | Which |
|---|---|
| 15 | `Label (Mark), in railTile "atlas"` |
| 17 | `Button (railBadge) "Open what waits in atlas", in railTile "atlas"` |
| 31 | `Label (Mark) "Question keys waits for you", in ListRow "Question keys"` |

Where two rows are alike in that too, "Which" gives where each sits from the
first thing they do not all sit in, such as `Group (Editor), in personPart
"Your message, turn 1" › … › Document` for the owner's message beside the
agent's; and where they are alike in all of "Where", it is left empty, since
only their numbers on the picture tell them apart. The four "Collapsed"
descriptions of the section headings, the two "atlas" hovers and the two
"Question keys" also get it. A section with no alike rows keeps its four
columns.

## Two further changes

**Rows alike in the full table.** Where two rows of the full table read the
same in the Text, Shown, Kind and Where columns, the Kind of a row that is
another text of a named control, such as its hover, adds the control's name.
On screen 7 the failure "Anthropic's servers are overloaded." is shown on
hover by two things in the rail's tile, the "1 failed" mark and the tile's
dot; their rows now read `Label (Mark) "1 failed"` and `Label (Mark)`.

**A word made again elsewhere.** When a word's node is not on the screen
before, the table looks for the same word elsewhere on that screen, since a
part of the window made again gets new nodes: on screen 7 every word of the
agent's turn is made again when the turn ends. Such a word is now one word
on both screens only when it sits alike in the nearest thing both sit in:
below that thing, the things around each are of the same kinds in the same
order. The words of the turn on screen 7 sit alike in the conversation and
stay one word each. The "Paragraph block" of the question card's editor and
that of the message box sit in different things (`questionHolder ›
AgentQuestionBox › AgentReadOnlyDocument › Document › Editor` against
`GrowingInput › boxFrame › Compact › Editor`), so where the card closes and the
message box opens, as on screen 7, one is gone and the other new.

## Still to look at

The rail is crowded: six marked things in a column 52 pixels wide, so the
numbers of the inbox button and of the tile's badge sit on the button's symbol
or are tied by a line.

## Tests

- `TestWordsTableTellsARenamedGroupFromAMove` renames a group and a heading
  and moves a button into the renamed group: the group and the heading are
  changed rows with their old names, the words inside or under them are as
  they were, and the button is listed with where it moved.
- `TestWordsTableTellsAlikeRowsApart` shows one question on hover from three
  things and checks the "Which" column for each, and that the full table names
  the control of a hover alike in every column with another.
- `TestWordsTableMatchesAWordMadeAgainOnlyWhereItSitsAlike` makes a turn again
  under a new name, and replaces one editor with another of a different
  build: the turn's words are as they were, the first editor's paragraph is
  gone and the second's is new.
- `TestTagsReadAsTheirOwnRows` places the numbers of screen 2's menu titles,
  rail, heading and track list, and checks each touches its own outline, covers
  no text and does not read as another's, and where the menus' and the "main"
  row's numbers go.

Each fails with kvit-ui `5a4a75e`'s `uitest`, the last with its way of placing
numbers, for each fault named in the request and above. The test
`TestWordsTableListsAWordThatMovedInShort`, which held that a renamed group
moved the words inside it, is replaced by the first. `./build.sh --test`
passes.

## How the numbers were taken

Kvit Works at `a4795287` was copied out of its repository (`git archive`) into
a scratch folder, and a copy of its `go.mod` was pointed at this working copy
with `go mod edit -replace`. The replay was run with

```sh
KVIT_UX_ROUND=/some/folder go test -mod=mod -modfile=/tmp/app.mod ./ui/window \
  -run '^TestCaptureAnsweringAQuestion$' -count=1
```

once with kvit-ui `5a4a75e` and once with the change. The tables of the two
runs were compared screen by screen: the count line of each, the "Gone"
entries, and each row's "Set at" by its text and kind (rows whose text holds
the test's temporary folder differ between runs and were left out). The
placement of the numbers was read from the pictures. All of Kvit Works' test
packages compile against this working copy.
