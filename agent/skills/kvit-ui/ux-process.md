# Interface review

Review a task from start to finish. A single screenshot can show a clipped
button, but only a replay can tell you whether that button saves a change
to the right account. Compare the pictures, the screen reader's view and
the requests the app sends. Use fictional data in any examples you share.

A review ends with a log of what it found and what it taught (step 8).
Lessons that apply to more than one app are sent to kvit-ui and added to
this file or to `wording.md`, so the next review in any app starts from
them.

## The app's user description

Use `UX.md` to describe the app's audience and tasks in one or two pages.
In a public repository, describe groups of users and use fictional examples.
Keep interviews, personal settings and usage records outside the repository.

Cover the following topics.

- who uses the app, what they already know and how they use the keyboard,
  pointer or assistive technology;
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

Start with the app's menus, commands, settings and screens. Ask users
about any gaps and confirm the draft with them. Check other products'
conventions against their documentation or screenshots.

## A round

A round takes one to three of the top tasks in `UX.md`, as the user
chooses, or the screen the user asked about, through the steps below.

```mermaid
flowchart TD
  A["1. Read or write UX.md"] --> B["2. Choose the tasks"]
  B --> C["3. Replay each task, capture its screens, run the checks"]
  C --> H["4. Correct the test data, capture again"]
  H --> D["5. Review screens and words separately"]
  D --> E["6. The user picks the fixes"]
  E --> F["7. Fix through kvit-ui's components"]
  F --> C
  F --> G["8. Write the log, send the lessons to kvit-ui"]
```

**1. Read or write `UX.md`.** If the app has none, write it first, as above.

**2. Choose the tasks.** For each task, list the screens it passes through in
order, including its empty, failed and still-running states. Read the logs of
earlier reviews too, and take up the findings they left open.

**3. Replay each task, capture its screens and run the checks.** Replay the
task headless with the app's own test data and stand-in programs, pressing
what the user presses, in a window of the user's usual size. Screens set
up directly in a chosen state (an app's screenshot mode) do not serve: they
are set up rather than reached, and they miss the states between, such as
work running, failing, or just answered. A `Session` over the app's own
window comes from `uitest.Attach`. Where the app's test helper calls
`kvitui.New`, give it the fonts of `uitest.SharedFonts` as `Options.Fonts`,
so that a run of many windows loads the PC's fonts once. At each step, save the picture
(`Session.Capture`) and what a screen reader is told (`Session.Tree`), at
the app's usual window size and at its smallest. Move the pointer off every
control first, so no hover or tooltip is in the picture. When a step
panics, unison recovers it and the window goes on showing the screen before, so
`Session.Capture` and `Session.WriteWords` fail the test instead of writing that
screen under the wrong name. They learn of the panic only when the headless
screen was started without a `unison.RecoveryCallback`, which would get it
instead. Both also fail on a screen drawn below full size, so leave
`KVIT_UITEST_SCALE` at 1 for a replay that takes pictures. Leave a screen that
was not captured out of the review, and say that it was. On every screen a task
passes through, run the checks below. A new problem a check finds is a finding
like any other. A problem it already knows about stays on that check's list of
known problems until it is fixed.

| Check | What it catches |
|---|---|
| `Session.CheckLabels` | wording, dialogs, menus, tooltips, access keys, Tab order, disabled buttons that do not say why (R19), and a select, radio group or segmented control with the same value on two options. A capitalised name from the test data inside a label ("Keep Garden") can be reported as wrong capitals |
| `Session.CheckNamed` | a control without a role or a name, and one that a screen reader is not told about |
| `Session.CheckReach` | anything cut off at the window's smallest size where nothing scrolls it into view (R06). A control whose cut-off part is blank is not reported. A scroll view is always reported when it is cut, so where the app hides a scroll view's margin on purpose, look at the picture once and list the report as known. When the app has a panel that scrolls one of its children itself, controls scrolled out of sight in it are reported until the panel names that child with a `ScrolledChild` method (`kvitui.Scroller`, described in `SKILL.md`); add the method rather than listing them as known. It does not find a floating button that covers text (R31) |
| `Session.CheckResponds` | an action that changes nothing a screen reader is told about (R16); it says that something changed, not where, so whether the result shows where the user looks is the reviewer's to judge, and whether the right project changed takes the recorded requests described below |
| `Session.CheckOpens` | a dialog, popover, menu or window that does not open, or that panics while it is built. It passes when anything opens, so check the title too where the wrong one could. Use it for every dialog that asks the app for choices ("Choices a dialog asks for" in `SKILL.md`) |
| `uitest.CheckApp` over `Collect`ed screens | one name, symbol and key per command across the app. It reads each screen in the form it was collected in, so collect every screen in the Windows form and in the macOS form (`UI.SetForm`); `CheckLabels` does both by itself. A command whose name follows its state, "Publish and close" that reads "Close" with nothing to publish, counts as one. Two commands on different screens with one key are reported and are a fault: a key means one thing across the app. A key that the app takes from one command and gives to another while both are on the screen is not reported, so ask whether a reader would expect what it does in each state |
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
and changed.

Compare the saved files as well as the screens in these cases:

- **A decision that can be made in two places,** such as on a summary page
  and on the item's own page. Give the same earlier answers on separate
  copies of the test data, finish in each place, and compare what was saved.
  In one app, two buttons both called Accept saved different things: one
  respected an item the user had skipped and the other added it.
- **A setting.** Restart the app with the saved file, and check that the work
  the setting is for uses the choice shown.
- **A job that fails partway.** Check what the earlier steps already changed
  against what the message says.

**4. Check the test data.** A program that responds immediately may skip
a waiting state. An empty result may hide an important action. Compare the
captured state with the code, adjust the test data and repeat the replay
before reporting a problem. Other test data that has misled reviewers:

- a stand-in program that changes no files, so a different button is shown;
- one that fails with an error unlike the real program's;
- a test clock set earlier than the dates of the sample files, so an item is
  marked as updated when it is not.

Put awkward values in the test data as well: a very long name, a very large
amount, and an item without its optional values. Look at each on every screen
that shows it, at the window's smallest size too. A name may be cut short only
where the whole of it can still be read, and two long names that differ only at
the end can still be told apart.

When a problem is found only by reading the code, replay it before showing it
to the user.

**5. Fresh reviewers.** The review is done by agents that did not build the
screens, started with nothing but these inputs:

- `UX.md`;
- the review checklist below;
- each task's pictures in order, with their screen-reader trees;
- the previous version of each picture, when the screen has changed;
- what the recorded requests and the saved files showed, where step 3 compares
  them;
- screenshots of the products `UX.md` names, for R29;
- the decisions in the logs of earlier reviews, so that a finding the user
  turned down is not raised again unless the screen has changed since.

The reviewer goes through each task in order, because the failures models
miss span several screens. It compares each new screen with its previous
version rather than giving it a score. For each finding it gives:

- the failure's number (or "new", for something the list does not cover);
- the screen and the place on it;
- what is wrong, in the user's terms;
- the fix it proposes.

It then picks the screens the user should see, at most five. These are
screens on the top tasks that changed, screens it is unsure about, and
screens near earlier findings.

The words get a review of their own, by a second agent. Every string the
task's screens show is read against `wording.md` by an agent that did not
write them, each string with its context: the screen's picture, where the
string sits, what it does and the state it describes. Include text that only a
screen reader announces, such as the name of an icon button.

**6. Choose the fixes.** Combine the two reviews and show each finding
beside the affected screen. Ask in a few multiple-choice questions, one per
screen or group of findings, with each option worded as the fix. The user can
then decide without reading the whole review, or answer with a design of
their own. When the user was shown a finding's fix and did not pick it, the
finding is turned down. When the user put it off or was not asked about it, it
stays open, and the log says so. Where the choice
depends on the layout, show both versions at the same size.

**7. Apply and verify the fixes.** Use the library's components. Repeat
the task, compare the updated pictures and screen-reader output, and
check the requests and saved files again. Show the user each fixed screen
beside its previous version, and list the choices made while fixing it, such
as the word for a state or what a new button sends.

**8. Write the log and send the lessons.** Write the log in the app, as
`ux/rounds/<date>-<subject>.md`. When the app's repository is public, use
fictional examples in the log and in `ux/wording-pairs.md`, and keep names,
quotations, usage figures and pictures of real work outside the repository. The
log records:

- each finding by its number in the checklist, and whether the user picked it,
  turned it down or left it open;
- for each fix, whether the user kept the first version, asked for a change or
  had it undone, with the reason if they gave one. Without a reason, do not
  make a rule of it;
- how many first versions were kept and how many were not, so that reviews can
  be compared;
- what the user pointed out that no entry in the checklist covers, as a
  sentence a reviewer could check;
- which checks reported a problem that was not there, and which problems no
  check found;
- which steps helped, and which took time and found nothing.

Add the words the user corrected to the app's `ux/wording-pairs.md`, one line
for each: what was written, what it was changed to and why. Mark the lines
sent to kvit-ui, so the next review starts after them.

Then send kvit-ui the lessons that apply to more than one app, as a request to
the kvit-ui project or as an issue on GitHub:

- entries to add to the checklist, or to change;
- steps of this process to change;
- examples for `wording.md`;
- checks to add, and checks that gave false reports;
- components that are missing or need a change.

Describe each one with a small fictional example that shows the problem.
kvit-ui is public, so leave names, quotations, usage figures and pictures of
real work out of what you send. End the log with a section "Sent to kvit-ui"
that lists what was sent, or says that nothing applied to other apps. The
review is finished once that section is written.

In kvit-ui, put a lesson into the step, entry or example it changes, rather
than in a list of its own. Add a new entry only when no existing one covers
the problem.

## Review checklist

Use the numbers below to refer to the same issue across screens. Each
entry describes a problem to look for and how a reviewer, test or shared
component can catch it.

### What a screen leads with

**R01 Result before progress.** When a piece of work finishes, its
result is what the screen shows first. The steps and history that led to it
fold behind one summary line. Anything written to the user, such as a report
or a summary before a question, is never folded away with that activity.
*Caught by:* a reviewer, looking at the end of each task.

**R02 Only what needs the user.** A list of things to act on holds only
items that need the user now. Handled, finished, outdated or unactionable
items leave the list or fold away at its end, while failures stay in view.
*Caught by:* a reviewer; a replayed task can check that an item leaves the
list once acted on.

**R03 Each thing once.** Each piece of information appears once on a
screen and each action has one control. There is no second view of what is
already shown, and no repeated button on every row when each opens the same
thing. A question answered in one place is cleared everywhere. *Caught by:*
a reviewer; two visible controls that run the same command could be found
from the screen-reader tree (check not built yet).

**R04 Only the choices that apply.** A card, dialog or page offers only
the actions that mean something for the item in its current state. Actions
the user rarely takes are folded away. When a second start would be refused,
the button opens the run already in progress. The filled button is the next
step the screen calls for: Retry after a failure, and never "finish" while the
same screen lists problems to fix. A screen put to the user for
approval is shown in the state it will normally be seen in. *Caught by:* a
reviewer.

### How a screen is organised

**R05 Separate subjects, separate places.** A separate subject gets its
own tab or page. A settings page shows only settings, and the output of
running work appears where that work is started or followed. A setting lives
where its scope is: per project with the project, and once for everything in
one general place. *Caught by:* a reviewer.

**R06 Fits the desktop window.** A screen larger than its window is
divided into panes that each scroll with a visible scroll bar. Content wider
than its pane can be reached. A dialog holding a list of unknown length
keeps its buttons on screen, and a long menu has a maximum height and
scrolls. *Caught by:* `Session.CheckReach` (built); a reviewer for a page
that scrolls as a whole where panes would serve better.

**R07 Panes and selection.** Whatever fills the main pane has a visibly
selected row in the navigation. A pane is named once, in its own title bar,
with its actions and its close button at the right end of that bar, and
closing it clears the selection. When a filter or search hides the selected
item, its details and its actions go too, so that nobody deletes or reverts
something they cannot see. *Caught by:* a check on the screen-reader
tree (not built yet); a replay that selects an item and then filters it out.

**R08 Like items together.** Items of one kind appear in one list, each
with its state and its own action, rather than split between a list and a
dropdown. Stages that run in order are numbered steps. A long list is
grouped (by month, by folder), a list that mixes kinds marks each kind, and
a group heading is visibly tied to the items under it. *Caught by:* a
reviewer.

**R09 Message authors.** Make it clear who wrote each message, including
answers sent from a form. Keep automatic updates separate from user input.
Use consistent labels for progress regardless of which service produced it.
*Caught by:* a reviewer checking the conversation in order.

### Words on screen

`wording.md` has the principles behind these five entries and examples of revised
labels.

**R10 No internal names.** On-screen text uses the words the user would
use. The code's own names, raw markers left in text, model identifiers and
descriptions of how the system works inside never appear. A search or filter
finds an item by the words shown on its row, not by its internal name.
*Caught by:* a
list of the app's internal words in `UX.md`, checked against visible text
(check not built yet; `CheckRules` takes no app word list today).

**R11 Errors that say what to do.** A message that refuses an action or
reports a failure names the actual cause in the user's terms and offers a
button that fixes it. It never shows a raw network error or a bare exit
code, and never reports a failure that did not happen. It names the one
cause that applies rather than a list of possible ones, and it stays
explained after a restart. When a job fails partway, the message says which
steps already took effect ("March.csv was saved; the upload failed"). When the
connection is lost after a request was sent, the action may have worked. The
message then says that this is not known, and offers a way to find out before
Retry, wherever doing it twice would do harm, as with a payment or a sent
message ("The connection was lost. The payment may have been sent.", with
Check status). The
cause can be read before the user has to choose between trying again and
going on regardless. *Caught by:* a reviewer for whether the cause is
the right one; raw error text and error notices without an action next to
them could be found on screen (check not built yet); a replayed task whose
stand-in program does what it is asked and then drops the connection.

**R12 Short plain labels.** Labels are short ordinary words. A button is
a verb for the outcome the user wants, without counts, dates or names. A
tooltip is a few words and a confirmation one sentence. On-screen text tells
the user what to do rather than narrating what the program does. Empty
sections and obvious empty states are left out. Figures are short numbers
in the largest sensible unit (18 h, 4.2M), with the explanation in a
tooltip. *Caught by:* `Session.CheckLabels` for length and form (built); a
reviewer for tone and clarity.

**R13 Labels that agree with the screen.** A button says exactly what it
will do and matches what the screen shows. A heading agrees with the states
listed under it, and a count of the same thing is the same everywhere. A
name means one thing, two things that share a name can be told apart, and a
status word gives the specific outcome ("accepted", not "decided"). Two
buttons with the same label do the same thing. A summary of values that differ
says that they differ ("Varies by computer") rather than showing the first. A
total says what it covers when that is not everything: beside a filtered list,
whether it is for the rows shown or for all of them, and after a source could
not be read, which one is missing ("2 of 3 accounts, Savings could not be
read"). A preview keeps what will happen apart from what has already happened. The line
under a setting describes what the job does, checked against the code or the
instructions the job runs with.
*Caught by:* a reviewer given the whole task; counts that must match can be
asserted in a replayed task, and so can a total with a filter on and with one
source failing.

**R14 Names from content.** An item the app names by itself is named
after what it contains, with a short summary, not "Untitled 3" or the first
characters of the user's text. *Caught by:* a reviewer.

### State and response

**R15 Background work in view.** While work runs in the background, the
screen's most prominent line says what is running, how far it has got, what
it is waiting for and whether the user needs to do anything. Starting long
work does not block the screen, and closing the window while work runs
warns first. *Caught by:* a reviewer for what the line says; a replayed task
can check the screen stays usable while the work runs.

**R16 Visible result of every action.** After the user acts, the screen
shows the result where they are looking. An answered item leaves the to-do
list at once. A sent message shows whether it is waiting, sent or read. A
toggle shows its state, Copy confirms, and a step shows what it produced.
An action whose effect happens elsewhere says plainly whether it arrived. An
edit button beside one section opens that section, not the start of the
document.
*Caught by:* `Session.CheckResponds` (built) for whether anything changed;
a reviewer for whether it is the right change in the right place; a replayed
task that records its requests for whether the right project, machine or
account got them (step 3).

**R17 Marks that lead somewhere.** A summary mark, such as a dot on a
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

**R18 Alarms only when true.** Warning colours, error marks and warnings
about losing work appear only when they are true. An outcome the user chose,
such as closing or stopping, is never an error, and "nothing to do" is not a
warning. A reading that is missing or out of date says so. A label beside a
setting describes the current choice. A failure has one colour, the
failure colour, wherever it is marked. (Read and unread marks are R17.)
*Caught by:* a reviewer.

**R19 Disabled controls explain themselves.** A disabled control says
on screen, without hovering, why it is disabled. When the main action does
not apply, the screen offers the action that does, for example Archive when
there is nothing to push. A fresh install does not leave a feature greyed
out. *Caught by:* `Session.CheckLabels` for kvit-ui's buttons, which must
have an explanation when disabled (built), though it accepts the reason in
a tooltip, where this entry asks for it on screen; the reviewer checks the
rest. Other disabled controls are not checked.

**R33 The screen reader agrees with the screen.** What a screen reader is
told matches what is drawn: the same state (waiting, not running, while a
question is open), the same numbers, and no "needs you" where nothing waits.
A pane covered by another page is not announced. A table is given as headings
and cells and a picture by its description, without raw Markdown or file
paths. *Caught by:* the word table from `Session.WriteWords`, which marks text
that is only told to a screen reader or is drawn in other words, and a
reviewer who compares it with the picture.

### Reaching the next step

**R20 A way forward from every state.** Every held, failed or skipped
item has a button on its own row that resumes it or runs it again, and its
error stays in view until it succeeds. The action that starts the whole job
stays beside a failure, and a conversation pane has a way to start a new
conversation. A list the user can change shows how to add an item and how to
remove one. Finished work offers the next steps, and a dashboard answers
how much is done and what to do next. *Caught by:* a replayed task that
makes a job fail and checks the failed row has an enabled action (not built
yet); a reviewer for the rest.

**R21 The thing being decided is on screen.** When the user is asked to
approve or choose, the thing itself (the document, the pictures, the
command) is on screen beside the question. A message that refers to a
picture, file or command shows it. *Caught by:* a reviewer.

**R22 The app does not decide for the user.** The app does not apply a
change on the user's behalf without the user confirming it. It does not ask
again what the user has already decided, and does not reverse it: once some
items of a group are answered, the group's button applies only to the rest
("Accept remaining"), and a skipped item stays visible with a way to undo the
skip. A form fills in what the app can
work out, and an empty field's hint says what leaving it empty does, rather
than showing an example that looks like a default. *Caught by:* a reviewer.

### Controls

**R23 Links open everywhere.** Every file name, path, picture reference
or link shown as text opens the same way wherever it appears: a click on the
desktop, as on a kvit-ui `Link`, or Ctrl+click in text where a click places the
caret, and a tap on the phone. It shows that it can be clicked, and a name
that refers to something is itself the link. *Caught by:* the component
that draws text, so every place finds paths and links by the same rule.

**R24 Desktop basics.** Text the user may need, such as logs and output,
can be selected and copied. Pressing the control that opened a dropdown
closes it, and Enter presses the default button of a dialog that has one. On
Windows and Linux an asking dialog has one only with `DefaultConfirm`, and one
with a destructive action never has. A hover card or tooltip opens
anywhere over its control, including over the symbol drawn in it, and a
tooltip never covers the control it describes. Every
overlay and panel has a close button and closes on Esc. A picture viewer
opens at 100% with a way to fit the picture to the window. *Caught by:*
kvit-ui's components for menus, dialogs, tooltips and hover cards; a reviewer
for the rest, such as a picture viewer, which kvit-ui does not have.

**R25 Actions keep working.** An action stays available while
background work runs unless it depends on that work's result, and a button
that is shown always does what it says. Choosing "stop" stops at once. A
failed action does not put text the user already sent back into the input.
*Caught by:* a replayed task that presses each visible control while a job
runs (not built yet); a reviewer.

**R26 One text editor.** Every box where the user writes free text uses
the same editor as the app's main text box, with the same formatting, pasted
pictures and keys. It grows up to a limit, then scrolls with the caret kept
in view. *Caught by:* one editor component for free text, with tests for
growth, scrolling and the caret.

**R32 A card in the input's place can be put aside.** When a card,
such as an agent's question, takes the place of the ordinary input, a ✕ on
it dismisses it and brings the ordinary input back, and a button above the
input brings the card back. There is never a second input that sends the
same answer. *Caught by:* a
reviewer.

**R34 The keyboard keeps its place.** When the item with the keyboard leaves
the list, because it was deleted, archived or no longer matches the filter, the
keyboard goes to the item now in its place, or to the last one when there is
none after it. It does not go back to the top of the list or of the window. An
item that only moves to another group on the screen keeps the keyboard when
commands act on the current item, so that an undo such as Reopen still finds
it. After the last item is gone it goes to a control that is still there, such
as the one that adds an item. In a row of tabs it goes to the tab now selected.
kvit-ui does this for the rows of a `Table` after `Reset`, for a `Tree`, and
for `ListRow`s, `SidebarItem`s and `Tab`s (a list that is rebuilt gives each a
`RefKey`), but not for a list that has become empty. *Caught by:* a replayed
task that removes an item in the middle of a list and the last one, with the
keys alone, and then presses Down or Tab.

### Drawing and likeness

**R27 Rendered content.** Markdown is rendered everywhere it appears:
tables as tables, formulas typeset, diagrams drawn, pictures shown at their
own size up to a maximum. Raw `#`, `|` or TeX, a "!" in place of a picture,
or a tab drawn as an empty box are defects. *Caught by:* the component that
draws Markdown, with rendering tests; visible text could be scanned for raw
Markdown (check not built yet).

**R28 Same thing, same look.** One kind of thing looks and behaves alike
everywhere: annotations, charts side by side, status marks, the icons for
row actions. Sidebar items each open a page, none a dialog, and documents
each open in the same place. The phone gives the same cause and the same way
forward as the desktop. Where kvit-ui has a control, the app uses it
rather than drawing its own. *Caught by:* a reviewer across screens; a
source check for panels with their own drawing or pointer handling outside
an allow-list (not built yet).

**R29 Like the product the user knows.** Where the user already knows a
product for the same job and points to it, the screen follows that product's
layout for familiar tasks. For example, check where users expect to find
the search box and how they return to a list after opening a result.
*Caught by:* a reviewer given screenshots of the products `UX.md` names.

**R30 Size, spacing and alignment.** Body text has one size and colour
across the window, including embedded documents and summaries. Row height
fits the content, and list items sit closer together than paragraphs. Icons
are no larger than the text they sit in, things in a row share a line, and
a status mark sits inside its tile's corner. In a table, each value stays
under its own heading at every width, also in a row that has an extra button.
*Caught by:* `CheckRules` and
`CheckGeometry` for sizes (built); a check that compares the position of each
table cell with its heading's (not built yet); a reviewer for the rest.

**R31 Drawn cleanly.** Controls are drawn whole and sharp: lines inside
their outlines and on whole pixels, round marks round at every scale,
nothing clipped. A floating button stays clear of text and of other buttons at
the smallest window size. A page appears complete at once, and a popup for a
selection stays next to that selection. *Caught by:* kvit-ui's drawing, with
picture tests at several interface sizes.
