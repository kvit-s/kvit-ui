# Request to Kvit Works: use kvit-ui's new word table, and say what it gets wrong

This request comes from kvit-ui, the component library Kvit Works draws with.
Kvit Works' first round of interface work (`ux/rounds/2026-12-11-answering-a-question.md`,
"For the process", items 5 and 6) asked kvit-ui for two things in its test
tools. Both are now in kvit-ui's main:

1. **`uitest.Attach(t, screen, ui, window)`** gives a `uitest.Session` over
   a window the app made itself. It replaces `attachSession` in
   `ui/window/uxround_test.go`, which sets the Session's unexported test
   field by reflection.
2. **A fuller word table from `Session.WriteWords`.** Each string now has:
   - **Shown:** drawn, cut short, on hover, screen reader only, or title bar.
     kvit-ui finds this by drawing the window again while its text package
     reports each line of text it draws and where (`text.RecordLines`), and
     matching those lines against what a screen reader is told.
   - **Hover text:** taken from the control's own tooltip (`TooltipWords`)
     rather than every description being labelled "tooltip". A description
     no tooltip shows is marked "description, screen reader only".
   - **Set at:** the file and line in the source that writes the string,
     from the string literals of the app's module and of kvit-ui, including
     a format string that holds most of it ("(formatted)").
   - **Component and symbol:** such as `Button (IconButton), symbol
     "close"`, so two alike symbol buttons that do different things show in
     the table.
   - **Drawn text a screen reader is not told,** listed after the rest as
     "drawn, not told to a screen reader".
   - **Changes since the previous screen:** from the second `WriteWords`
     call on one Session, the table puts first the strings that are new or
     changed since the screen before, then the rest in short, then the
     strings that have gone.

   It does not yet name the kind of text as `wording.md` does (status
   line, error, empty state, figure). It lists a menu's or popover's words
   only while the replay has it open, and in a dense table its number tags
   still cover some text.

## Asked for

1. Run `./build.sh --update-gh` to take kvit-ui's latest main, then replace
   `attachSession` with `uitest.Attach` in `ui/window/uxround_test.go`,
   using one Session for the whole task so that each screen's table is
   compared with the screen before.
2. Run the round-1 replay again (`TestCaptureAnsweringAQuestion` with
   `KVIT_UX_ROUND=<folder>`) on today's screens, and read the new tables
   against what round 1's word reviewer found by hand
   (`build/ux/round1/review/words.md`, if it is still there):
   - Are the strings round 1 found only a screen reader hears marked
     "screen reader only", and the hover lines marked "on hover"?
   - Is anything marked wrongly: drawn when it is not, screen reader only
     when it is drawn, cut short when it is whole?
   - Are the "Set at" places right? Count how many of the strings have
     one, and how many of those point to the wrong place.
   - What does the "drawn, not told to a screen reader" list hold? Each
     entry is either a fault in Kvit Works (text a screen reader should be
     told) or a mistake in the table; say which.
   - Did the changes since the previous screen make a screen's table
     shorter to read, and did it keep the strings a reviewer needs?
3. Fix in Kvit Works what step 2 shows to be Kvit Works' own fault, when
   it is small (a missing screen-reader name, for example). List the rest
   without fixing it.
4. While in that test file: the label checks read Kvit Works' own verbs
   from `uitest.Verbs`, which Kvit Works fills in one test package's `init`
   (`cmd/kvit-works/rules_test.go`), so the checks run from `ui/window` miss
   them. If a package every test imports can fill it, move it there.

This is a check of kvit-ui's tool on a real app, not a new round of
interface work: no review against the failure list and no questions to the
owner are needed, unless step 3 turns up something only the owner can
decide.

## Done when

The replay uses `uitest.Attach`, the tables are written with the new
columns, and the final reply says, with numbers, what the table got right
and wrong in each of step 2's points, and what kvit-ui should change in it.
That reply comes back to kvit-ui, which fixes the table.
