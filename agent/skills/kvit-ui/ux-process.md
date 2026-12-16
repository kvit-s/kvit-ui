# Interface work on a Kvit app

This file describes how to improve the screens of a Kvit app: the steps of a
round of work, what each step produces, and the list of failures the owner has
flagged in the Kvit apps so far. `SKILL.md` beside it says which component to
use and how to word things; this file says how to find out what is wrong with
a screen and how to check that a fix is right.

The process is written in kvit-ui and used in the apps. Each round of work in
an app ends with a log of what it learned. The lessons that apply to every
app come back here, as a request to kvit-ui in the same way as a request for
a missing component, so the next round in any app starts from them. The file
grows only from rounds that have been run. A step or rule that no round has
needed does not belong in it.

## Why the process has this shape

The owner builds the Kvit apps with coding agents and is their one expert
user. Two earlier ways of improving the screens did not do much.

- **General rules.** `docs/ui-guidelines/` merges about 200 rules from
  Apple's and Microsoft's guidelines, and the "Words, symbols, commands and
  shortcuts" section of `SKILL.md` holds the ones agents need most.
  Reviews of agents' screens against these rules improved them only a
  little.
- **Walking the agent through each screen.** A skill wrote out the user's
  flows and took the agent through every screen. It cost many tokens and
  constant review by the owner, and the rules it accumulated were general,
  so agents then applied them everywhere.

Published work on agents building interfaces (surveyed in November 2026)
agrees with this. A list of general best practice leaves agents' output
unchanged. Three things helped:

- the agent seeing its own rendered screen;
- a list of failures already seen in the same product;
- examples of screens the user approved.

Models judge a visible problem on one screen reasonably well. They miss
problems that span several screens, break a convention the user expects, or
slow down an expert. An agent reviewing the screen it just built is the
weakest reviewer of all. Comparing two versions is much more reliable than
scoring one.

The owner's own critiques point the same way. Between September and November
2026 the owner criticised a screen 223 times in agent sessions. About half
of those critiques (107) concern whole screens: what a screen shows first,
how it is organised, what state it reports, and where the user goes next.
Apart from the reviewers in step 5 below, nothing checks any of that before
the owner sees it. Of the
agents' first fixes the owner judged, 37 of 97 (38%) needed another round.
That 38% is the figure a round of this process is measured against.

## The app's user description

Each app keeps a file, `UX.md`, at the root of its repository. It is one or
two pages, and it is the context a reviewer and a builder need and cannot
get from code:

- who uses the app and what they already know (for the Kvit apps, mostly the
  owner, at a desktop, in long sessions, often by keyboard);
- the products the user already knows for the same job, and which of their
  conventions the app should follow (where the list sits, what a
  double-click does, how search behaves);
- the top tasks, ranked by how often they happen and by what a mistake in
  them costs, with the screens each task passes through;
- what the user watches all the time and what they only look up now and
  then, and how dense the screens should be;
- how each kind of information is drawn (progress, a status, a missing
  value, a date, a count), so the same kind looks the same on every screen;
- when the app asks for confirmation and when it offers undo instead;
- the words the user uses for the app's things, and the internal names that
  must never reach the screen.

The agent drafts the file by reading the app (menus, commands, settings,
screens) and asking the owner a few short multiple-choice questions. The
owner corrects the draft once. Facts about other products come from their
documentation or screenshots, because a model's memory of a product is
reliable about its general shape and unreliable about its details.

## A round

A round takes one to three of the top tasks in `UX.md`, as the owner
chooses, or the screen the owner asked about, through the steps below.

```mermaid
flowchart TD
  A["1. Read or write UX.md"] --> B["2. Choose the tasks"]
  B --> C["3. Replay each task, capture its screens, run the checks"]
  C --> H["4. Correct the test data, capture again"]
  H --> D["5. Fresh reviewers: screens and words"]
  D --> E["6. The owner picks the fixes"]
  E --> F["7. Fix through kvit-ui's components"]
  F --> C
  F --> G["8. Write the round's log"]
```

**1. Read or write `UX.md`.** If the app has none, write it first, as above.

**2. Choose the tasks.** For each task, list the screens it passes through in
order, including its empty, failed and still-running states.

**3. Replay each task, capture its screens and run the checks.** Replay the
task headless with the app's own test data and stand-in programs, pressing
what the owner presses, in a window of the owner's usual size. Screens set
up directly in a chosen state (an app's screenshot mode) do not serve: they
are set up rather than reached, and they miss the states between, such as
work running, failing, or just answered. A `Session` over the app's own
window comes from `uitest.Attach`. At each step, save the picture
(`Session.Capture`) and what a screen reader is told (`Session.Tree`), at
the app's usual window size and at its smallest. Move the pointer off every
control first, so no hover or tooltip is in the picture. On every screen a
task passes through, run the checks below. A new problem a
check finds is a finding like any other. A problem it already knows about
stays on that check's list of known problems until it is fixed.

| Check | What it catches |
|---|---|
| `Session.CheckLabels` | wording, dialogs, menus, tooltips, access keys, Tab order, disabled buttons that do not say why (R19), and a select, radio group or segmented control with the same value on two options |
| `Session.CheckReach` | anything cut off at the window's smallest size where nothing scrolls it into view (R06); in round 1 it also reported a tile drawn whole as cut off, so confirm each report on the picture |
| `Session.CheckResponds` | an action that changes nothing a screen reader is told about (R16); it says that something changed, not where, so whether the result shows where the user looks is the reviewer's to judge, and whether the right project changed takes the recorded requests described below |
| `uitest.CheckApp` over `Collect`ed screens | one name, symbol and key per command across the app |
| `uitest.CheckRules`, `uitest.CheckGeometry` | colour literals, numeric font sizes, unnamed sizes and forbidden wording in the source |

At each step, also call `Session.WriteWords`, which writes the screen's
picture with its words numbered and a table of the words with their
context, for the word review in step 5.

The label checks read the app's own verbs from `uitest.Verbs` and its
names from `uitest.ProperNouns`. Set them in a package every test of the app imports,
since a list set in one test package's `init` is missing from the others,
and the checks then report the app's verbs ("Commit…", "Answer") as words
that are not verbs.

Where a control chooses among items from different projects, machines or
accounts, put two items with the same name in the test data, and with the same
path where they have one. Have the stand-in programs record every request they
get, and replay three things:

1. Choose one of the two and change something. The read that fills the screen
   and the write that saves the change both go to the item chosen, and the
   other item gets neither.
2. Switch to the other item and do the same.
3. Switch again while a reply is still on its way, and deliver that earlier
   reply late. The screen keeps showing the item chosen last.

Only the recorded requests show a mistake here. The picture and the
screen-reader tree show the name the user expects, and a press that changes
the screen passes `Session.CheckResponds`, while a different project is read
and changed. Round 2 below has the example this comes from.

**4. Correct the test data, and capture again.** Test data and stand-in
programs often differ from real use in ways that change the screens. In
round 1, the stand-in agent changed no files (so a different button stood
where it normally is), asked its question within milliseconds (so a
question was drawn as already read) and failed with an error unlike the
real program's. The reviewer lists what may come from the test data rather
than the app; correct the data and capture again before anything reaches
the owner. Reading the app's source lets a reviewer tell the two apart.

**5. Fresh reviewers.** The review is done by agents that did not build the
screens, started with nothing but these inputs:

- `UX.md`;
- the failure list below;
- each task's pictures in order, with their screen-reader trees;
- the previous version of each picture, when the screen has changed.

The reviewer goes through each task in order, because the failures models
miss span several screens. It compares each new screen with its previous
version rather than giving it a score. For each finding it gives:

- the failure's number (or "new", for something the list does not cover);
- the screen and the place on it;
- what is wrong, in the user's terms;
- the fix it proposes.

It then picks the screens the owner should see, at most five. These are
screens on the top tasks that changed, screens it is unsure about, and
screens near earlier findings.

The words get a review of their own, by a second agent. Every string the
task's screens show is read against `wording.md` by an agent that did not
write them, each string with its context: the screen's picture, where the
string sits, what it does and the state it describes. Words only a screen
reader hears are words too: in round 1, 13 of them were wrong. `wording.md`
says how. In round 1 each review took about 10 minutes and 230,000 to
260,000 tokens.

**6. The owner picks the fixes.** Merge the two reviews, drop what came
from the test data, and show the owner the picked screens with the findings
marked and numbered on them. The report before the questions keeps within
the owner's limit of 500 words. Ask in a few multiple-choice questions, one
per screen or group of findings, each option a finding worded as its fix;
an option left unpicked is a rejected finding. Worded as fixes, the options
let the owner answer with a design of their own instead, as happened in
round 1. Do not ask the owner to read a report to find the findings. Where
the owner is unsure, build two versions of that spot and let the owner pick
one.

**7. Fix through kvit-ui's components.** Fix a picked finding with the
components, never by drawing in the app. When a fix needs something kvit-ui
does not have, ask kvit-ui for it. Show the owner each fixed screen beside
its previous version, and list beside the pictures the choices the builder
made alone while fixing (what a new button sends, a word chosen for a
state), so the owner judges them with the fixes.

**8. Write the round's log.** Write it in the app as
`ux/rounds/<date>-<subject>.md`. It records:

- each finding, by failure number: whether the owner confirmed or rejected
  it, and whether the first fix was accepted or sent back;
- what the owner flagged that no entry in the failure list covers, in a
  sentence a reviewer could check;
- the words the owner corrected, as pairs of what was written, what it was
  changed to and why (the app's `ux/wording-pairs.md` collects them between
  rounds);
- which steps helped and which cost time without finding anything;
- any finding that a program or a single kvit-ui component could catch or
  fix for every app;
- the numbers: findings confirmed and rejected, and fixes sent back,
  against the 38% above.

Send the lessons that apply to every app to kvit-ui: changes to this file
(new entries, entries to merge or reword, steps to change or drop), wording
pairs for `wording.md`, checks to add, and components to add or fix.

## Failures the owner has flagged

R01 to R31 are the failures the owner raised most often about the Kvit
apps' screens between September and November 2026, and later entries come
from rounds. Each is written as a rule a reviewer can hold a screen
against. The number in brackets is how many of the owner's critiques fall
under it. "Caught by" says what can find it
before the owner does:

- a reviewer;
- a check (a test in the build), marked built or not built yet;
- one component in kvit-ui or in the app, which, once fixed, fixes every
  screen that uses it.

### What a screen leads with

**R01 Result before progress (9).** When a piece of work finishes, its
result is what the screen shows first. The steps and history that led to it
fold behind one summary line. Anything written to the user, such as a report
or a summary before a question, is never folded away with that activity.
*Caught by:* a reviewer, looking at the end of each task.

**R02 Only what needs the user (5).** A list of things to act on holds only
items that need the user now. Handled, finished, outdated or unactionable
items leave the list or fold away at its end, while failures stay in view.
*Caught by:* a reviewer; a replayed task can check that an item leaves the
list once acted on.

**R03 Each thing once (8).** Each piece of information appears once on a
screen and each action has one control. There is no second view of what is
already shown, and no repeated button on every row when each opens the same
thing. A question answered in one place is cleared everywhere. *Caught by:*
a reviewer; two visible controls that run the same command could be found
from the screen-reader tree (check not built yet).

**R04 Only the choices that apply (6).** A card, dialog or page offers only
the actions that mean something for the item in its current state. Actions
the user rarely takes are folded away. A screen put to the owner for
approval is shown in the state it will normally be seen in. *Caught by:* a
reviewer.

### How a screen is organised

**R05 Separate subjects, separate places (7).** A separate subject gets its
own tab or page. A settings page shows only settings, and the output of
running work appears where that work is started or followed. A setting lives
where its scope is: per project with the project, and once for everything in
one general place. *Caught by:* a reviewer.

**R06 Fits the desktop window (5).** A screen larger than its window is
divided into panes that each scroll with a visible scroll bar. Content wider
than its pane can be reached. A dialog holding a list of unknown length
keeps its buttons on screen, and a long menu has a maximum height and
scrolls. *Caught by:* `Session.CheckReach` (built); a reviewer for a page
that scrolls as a whole where panes would serve better.

**R07 Panes and selection (5).** Whatever fills the main pane has a visibly
selected row in the navigation. A pane is named once, in its own title bar,
with its actions and its close button at the right end of that bar, and
closing it clears the selection. *Caught by:* a check on the screen-reader
tree (not built yet).

**R08 Like items together (7).** Items of one kind appear in one list, each
with its state and its own action, rather than split between a list and a
dropdown. Stages that run in order are numbered steps. A long list is
grouped (by month, by folder), a list that mixes kinds marks each kind, and
a group heading is visibly tied to the items under it. *Caught by:* a
reviewer.

**R09 Who said what (4).** In an agent's conversation, messages the app
sends to the agent by itself are drawn as part of the agent's work, never as
if the user wrote them. Everything the user said is drawn in the user's own
colour. An answer given through a question card is a band in the user's
colour within the agent's turn, the form the owner accepted, rather than a
separate message bubble. An agent's progress looks the same whichever agent
produced it. *Caught by:* the
component that draws the conversation.

### Words on screen

`wording.md` has the principles behind these five entries and the owner's
corrections as pairs.

**R10 No internal names (10).** On-screen text uses the words the user would
use. The code's own names, raw markers left in text, model identifiers and
descriptions of how the system works inside never appear. *Caught by:* a
list of the app's internal words in `UX.md`, checked against visible text
(check not built yet; `CheckRules` takes no app word list today).

**R11 Errors that say what to do (15).** A message that refuses an action or
reports a failure names the actual cause in the user's terms and offers a
button that fixes it. It never shows a raw network error or a bare exit
code, and never reports a failure that did not happen. It names the one
cause that applies rather than a list of possible ones, and it stays
explained after a restart. *Caught by:* a reviewer for whether the cause is
the right one; raw error text and error notices without an action next to
them could be found on screen (check not built yet).

**R12 Short plain labels (15).** Labels are short ordinary words. A button is
a verb for the outcome the user wants, without counts, dates or names. A
tooltip is a few words and a confirmation one sentence. On-screen text tells
the user what to do rather than narrating what the program does. Empty
sections and obvious empty states are left out. Figures are short numbers
in the largest sensible unit (18 h, 4.2M), with the explanation in a
tooltip. *Caught by:* `Session.CheckLabels` for length and form (built); a
reviewer for tone, since text that reads as machine-written is the owner's
most frequent complaint about wording.

**R13 Labels that agree with the screen (9).** A button says exactly what it
will do and matches what the screen shows. A heading agrees with the states
listed under it, and a count of the same thing is the same everywhere. A
name means one thing, two things that share a name can be told apart, and a
status word gives the specific outcome ("accepted", not "decided").
*Caught by:* a reviewer given the whole task; counts that must match can be
asserted in a replayed task.

**R14 Names from content (2).** An item the app names by itself is named
after what it contains, with a short summary, not "Untitled 3" or the first
characters of the user's text. *Caught by:* a reviewer.

### State and response

**R15 Background work in view (7).** While work runs in the background, the
screen's most prominent line says what is running, how far it has got, what
it is waiting for and whether the user needs to do anything. Starting long
work does not block the screen, and closing the window while work runs
warns first. *Caught by:* a reviewer for what the line says; a replayed task
can check the screen stays usable while the work runs.

**R16 Visible result of every action (12).** After the user acts, the screen
shows the result where they are looking. An answered item leaves the to-do
list at once. A sent message shows whether it is waiting, sent or read. A
toggle shows its state, Copy confirms, and a step shows what it produced.
An action whose effect happens elsewhere says plainly whether it arrived.
*Caught by:* `Session.CheckResponds` (built) for whether anything changed;
a reviewer for whether it is the right change in the right place; a replayed
task that records its requests for whether the right project, machine or
account got them (step 3).

**R17 Marks that lead somewhere (6).** A summary mark, such as a dot on a
tile or a badge on a tab, follows the same rule as the marks on the items it
summarises. It appears only for something that waits for the user and shows
on hover what it stands for. Following it leads, step by step, to the exact
view that needs the user. Whether something counts as read is part of this
entry: an item that arrives on the screen the user is looking at counts as
read at once, and one that arrives elsewhere stays unread until seen. A
pane's title mark agrees with the mark on the row of the same item.
*Caught by:* a test in the app that the summary mark is computed from the
item marks, and a replayed task that follows a mark to its item and
compares a pane's title mark with its row's (not built yet).

**R18 Alarms only when true (6).** Warning colours, error marks and warnings
about losing work appear only when they are true. An outcome the user chose,
such as closing or stopping, is never an error, and "nothing to do" is not a
warning. A reading that is missing or out of date says so. A label beside a
setting describes the current choice. A failure has one colour, the
failure colour, wherever it is marked. (Read and unread marks are R17.)
*Caught by:* a reviewer.

**R19 Disabled controls explain themselves (4).** A disabled control says
on screen, without hovering, why it is disabled. When the main action does
not apply, the screen offers the action that does, for example Archive when
there is nothing to push. A fresh install does not leave a feature greyed
out. *Caught by:* `Session.CheckLabels` for kvit-ui's buttons, which must
have an explanation when disabled (built), though it accepts the reason in
a tooltip, where this entry asks for it on screen; the reviewer checks the
rest. Other disabled controls are not checked.

### Reaching the next step

**R20 A way forward from every state (8).** Every held, failed or skipped
item has a button on its own row that resumes it or runs it again, and its
error stays in view until it succeeds. The action that starts the whole job
stays beside a failure, and a conversation pane has a way to start a new
conversation. Finished work offers the next steps, and a dashboard answers
how much is done and what to do next. *Caught by:* a replayed task that
makes a job fail and checks the failed row has an enabled action (not built
yet); a reviewer for the rest.

**R21 The thing being decided is on screen (4).** When the user is asked to
approve or choose, the thing itself (the document, the pictures, the
command) is on screen beside the question. A message that refers to a
picture, file or command shows it. *Caught by:* a reviewer.

**R22 The app does not decide for the user (4).** The app does not apply a
change on the user's behalf without the user confirming it. It does not ask
again what the user has already decided. A form fills in what the app can
work out, and an empty field's hint says what leaving it empty does, rather
than showing an example that looks like a default. *Caught by:* a reviewer.

### Controls

**R23 Links open everywhere (8).** Every file name, path, picture reference
or link shown as text opens the same way wherever it appears: Ctrl+click on
the desktop, a tap on the phone. It shows that it can be clicked, and a name
that refers to something is itself the link. *Caught by:* the component
that draws text, so every place finds paths and links by the same rule.

**R24 Desktop basics (8).** Text the user may need, such as logs and output,
can be selected and copied. Pressing the control that opened a dropdown
closes it, and Enter presses the primary button. A hover card opens anywhere
over its control, and a tooltip never covers the control it describes. Every
overlay and panel has a close button and closes on Esc. A picture viewer
opens at 100% with a way to fit the picture to the window. *Caught by:*
kvit-ui's components, each with a behaviour test.

**R25 Actions keep working (3).** An action stays available while
background work runs unless it depends on that work's result, and a button
that is shown always does what it says. Choosing "stop" stops at once. A
failed action does not put text the user already sent back into the input.
*Caught by:* a replayed task that presses each visible control while a job
runs (not built yet); a reviewer.

**R26 One text editor (6).** Every box where the user writes free text uses
the same editor as the app's main text box, with the same formatting, pasted
pictures and keys. It grows up to a limit, then scrolls with the caret kept
in view. *Caught by:* one editor component for free text, with tests for
growth, scrolling and the caret.

**R32 A card in the input's place can be put aside (1).** When a card,
such as an agent's question, takes the place of the ordinary input, a ✕ on
it dismisses it and brings the ordinary input back, and a button above the
input brings the card back. There is never a second input that sends the
same answer. Added from the owner's own design in round 1. *Caught by:* a
reviewer.

### Drawing and likeness

**R27 Rendered content (10).** Markdown is rendered everywhere it appears:
tables as tables, formulas typeset, diagrams drawn, pictures shown at their
own size up to a maximum. Raw `#`, `|` or TeX, a "!" in place of a picture,
or a tab drawn as an empty box are defects. *Caught by:* the component that
draws Markdown, with rendering tests; visible text could be scanned for raw
Markdown (check not built yet).

**R28 Same thing, same look (9).** One kind of thing looks and behaves alike
everywhere: annotations, charts side by side, status marks, the icons for
row actions. Sidebar items each open a page, none a dialog, and documents
each open in the same place. Where kvit-ui has a control, the app uses it
rather than drawing its own. *Caught by:* a reviewer across screens; a
source check for panels with their own drawing or pointer handling outside
an allow-list (not built yet).

**R29 Like the product the user knows (3).** Where the user already knows a
product for the same job and points to it, the screen follows that product's
layout. For example, agent conversations follow Claude's web and phone apps,
in the question card and in a reading column of about 90 characters.
*Caught by:* a reviewer given screenshots of the products `UX.md` names.

**R30 Size, spacing and alignment (8).** Body text has one size and colour
across the window, including embedded documents and summaries. Row height
fits the content, and list items sit closer together than paragraphs. Icons
are no larger than the text they sit in, things in a row share a line, and
a status mark sits inside its tile's corner. *Caught by:* `CheckRules` and
`CheckGeometry` for sizes (built); a reviewer for the rest.

**R31 Drawn cleanly (10).** Controls are drawn whole and sharp: lines inside
their outlines and on whole pixels, round marks round at every scale,
nothing clipped. A page appears complete at once, and a popup for a
selection stays next to that selection. *Caught by:* kvit-ui's drawing, with
picture tests at several interface sizes.

## Lessons from rounds

Each round's lessons are added here, each tied to what happened in that
round. The steps above already include them; this section keeps the
evidence and what is still open.

### Round 1: Kvit Works, answering an agent's question (2026-12-11)

The owner chose one task, the most frequent in Kvit Works' `UX.md` (897
answers in 28 days of recorded use). A replay with the app's stand-in agent
captured six screens. One reviewer held them against the failure list (15
findings), and another read all 137 strings against `wording.md` (36 marked
change or remove). Merged, and without what came from the test data, 17
findings went to the owner in four questions. The owner picked 16 and
rejected 1, and accepted all 16 fixes at their first showing, so none of 16
fixes was sent back, against 38% before. That figure rests on headless
pictures over a stand-in agent: none of the fixes had been tried in the
real app on the owner's PC when the round ended. The round's log is
`ux/rounds/2026-12-11-answering-a-question.md` in Kvit Works.

What the round changed in the steps above: a replay rather than screens set
up in a state (step 3); correcting the test data before review (step 4);
words only a screen reader hears reviewed too (step 5); findings asked as
fixes, grouped by screen, within 500 words (step 6); the builder's own
choices listed beside the fixed pictures (step 7). It added R32 and
sharpened R09, R17, R18 and R19.

Still open after round 1:

- **Pictures of accepted fixes.** The before and after pictures of the
  owner's past corrections sit in each app's `.kvit/` folder, which an
  agent working in Kvit Works cannot open; they need a place every agent can
  read. They helped even unseen: their descriptions kept the reviewer from
  two false findings.
- **The word table** (`Session.WriteWords`) says how each string is shown
  (`wording.md` lists the ways), lists drawn text a screen reader is not
  told, names each control's component and symbol, says where the source
  sets each string, and puts first what changed since the screen before.
  Kvit Works' checks of it on round 1's seven screens are
  `ux/word-table-check-2026-12-13.md` and
  `ux/word-table-recheck-2026-12-13.md` in Kvit Works. It does not yet name the kind of text as
  `wording.md` does (status line, error, empty state, figure), it lists the
  words of a menu or popover only while the replay has it open, a hover
  card an app draws itself is read only when the panel says its words with
  a `TooltipWords` method, and a word of the test data that an app's
  literal spells the same way gets a wrong "Set at" place unless the replay
  names it with `Session.TestData`. The
  number tags keep off the words where there is room within 48 pixels;
  where there is none, a tag still covers the fewest letters it can.
- **Checks proposed:** raw Markdown markers, API errors or JSON in visible
  text; an internal name from `UX.md` in a label or hover; two controls with
  the same symbol and different commands; a pane's title mark disagreeing
  with its row's mark; a failure shown with no enabled action beside it.
- **A component proposed:** an age label that writes itself again each
  minute in the app's form of time ("3m", "2h"), which Kvit Works now does
  by hand under each message.

### Round 2: Kvit Works, six frequent tasks and the phone pages (2026-12-16)

Four replays with stand-in projects and agents went through the six frequent
tasks in `UX.md` at 1675 × 1534 and at the smallest size, 880 × 600. A wider
run checked 137 desktop states in both forms and drew 55 phone pages. The
owner picked seven findings to fix. After seeing the fixes, the owner kept
four as shown, asked for a shorter line of text in one and reverted two, so
three of seven were sent back (43%, against 38% before the rounds). Seven are
too few to show a trend. The owner gave no reason for the two reverts, so they
add no rule here. The round's log is `ux/rounds/2026-12-16-desktop-and-phone.md`
in Kvit Works.

**The picker that changed another project.** Project settings said
"atlas · North". Two machines, North and South, each had a project called atlas
at the same folder path, and each option of the `Select` had the folder alone
as its value. A test that recorded the requests showed that South got the read
and the write and North got neither. Once the app matched both the machine and
the folder, the same press read and wrote North alone. The picture and the
screen-reader tree looked right before and after, so neither reviewer could
have found it from them.

What the round changed above: the repeated name, the recorded requests and the
late reply (step 3); `Session.CheckLabels` reports a select, radio group or
segmented control with the same value on two options; R16 names the replay as
what finds a change made to the wrong item. `wording.md` gained two pairs, on
naming which ticked files an action takes and on the line under an option.
