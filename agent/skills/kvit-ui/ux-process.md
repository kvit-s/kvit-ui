# Interface review

Review a task from start to finish. A single screenshot can show a clipped
button, but only a replay can tell you whether that button saves a change
to the right account. Compare the pictures, the screen reader's view and
the requests the app sends. Use fictional data in any examples you share.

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
  F --> G["8. Record test results"]
```

**1. Read or write `UX.md`.** If the app has none, write it first, as above.

**2. Choose the tasks.** For each task, list the screens it passes through in
order, including its empty, failed and still-running states.

**3. Replay each task, capture its screens and run the checks.** Replay the
task headless with the app's own test data and stand-in programs, pressing
what the user presses, in a window of the user's usual size. Screens set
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
| `Session.CheckReach` | anything cut off at the window's smallest size where nothing scrolls it into view (R06). Confirm each report on the picture |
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
and changed.

**4. Check the test data.** A program that responds immediately may skip
a waiting state. An empty result may hide an important action. Compare the
captured state with the code, adjust the test data and repeat the replay
before reporting a problem.

**5. Fresh reviewers.** The review is done by agents that did not build the
screens, started with nothing but these inputs:

- `UX.md`;
- the review checklist below;
- each task's pictures in order, with their screen-reader trees;
- the previous version of each picture, when the screen has changed.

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
beside the affected screen. Group related choices together. Where the
choice depends on the layout, show both versions at the same size.

**7. Apply and verify the fixes.** Use the library's components. Repeat
the task, compare the updated pictures and screen-reader output, and
check the requests again. Mention any decisions made during implementation.

**8. Record test results.** Keep the task, the findings, the decisions
and the checks with the app. Keep private feedback, real user data and
pictures of personal work outside public repositories. For a reusable
library fix, reproduce the problem with a small fictional example.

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
the user rarely takes are folded away. A screen put to the user for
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
closing it clears the selection. *Caught by:* a check on the screen-reader
tree (not built yet).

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
descriptions of how the system works inside never appear. *Caught by:* a
list of the app's internal words in `UX.md`, checked against visible text
(check not built yet; `CheckRules` takes no app word list today).

**R11 Errors that say what to do.** A message that refuses an action or
reports a failure names the actual cause in the user's terms and offers a
button that fixes it. It never shows a raw network error or a bare exit
code, and never reports a failure that did not happen. It names the one
cause that applies rather than a list of possible ones, and it stays
explained after a restart. *Caught by:* a reviewer for whether the cause is
the right one; raw error text and error notices without an action next to
them could be found on screen (check not built yet).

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
status word gives the specific outcome ("accepted", not "decided").
*Caught by:* a reviewer given the whole task; counts that must match can be
asserted in a replayed task.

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
An action whose effect happens elsewhere says plainly whether it arrived.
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

### Reaching the next step

**R20 A way forward from every state.** Every held, failed or skipped
item has a button on its own row that resumes it or runs it again, and its
error stays in view until it succeeds. The action that starts the whole job
stays beside a failure, and a conversation pane has a way to start a new
conversation. Finished work offers the next steps, and a dashboard answers
how much is done and what to do next. *Caught by:* a replayed task that
makes a job fail and checks the failed row has an enabled action (not built
yet); a reviewer for the rest.

**R21 The thing being decided is on screen.** When the user is asked to
approve or choose, the thing itself (the document, the pictures, the
command) is on screen beside the question. A message that refers to a
picture, file or command shows it. *Caught by:* a reviewer.

**R22 The app does not decide for the user.** The app does not apply a
change on the user's behalf without the user confirming it. It does not ask
again what the user has already decided. A form fills in what the app can
work out, and an empty field's hint says what leaving it empty does, rather
than showing an example that looks like a default. *Caught by:* a reviewer.

### Controls

**R23 Links open everywhere.** Every file name, path, picture reference
or link shown as text opens the same way wherever it appears: Ctrl+click on
the desktop, a tap on the phone. It shows that it can be clicked, and a name
that refers to something is itself the link. *Caught by:* the component
that draws text, so every place finds paths and links by the same rule.

**R24 Desktop basics.** Text the user may need, such as logs and output,
can be selected and copied. Pressing the control that opened a dropdown
closes it, and Enter presses the primary button. A hover card opens anywhere
over its control, and a tooltip never covers the control it describes. Every
overlay and panel has a close button and closes on Esc. A picture viewer
opens at 100% with a way to fit the picture to the window. *Caught by:*
kvit-ui's components, each with a behaviour test.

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
each open in the same place. Where kvit-ui has a control, the app uses it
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
a status mark sits inside its tile's corner. *Caught by:* `CheckRules` and
`CheckGeometry` for sizes (built); a reviewer for the rest.

**R31 Drawn cleanly.** Controls are drawn whole and sharp: lines inside
their outlines and on whole pixels, round marks round at every scale,
nothing clipped. A page appears complete at once, and a popup for a
selection stays next to that selection. *Caught by:* kvit-ui's drawing, with
picture tests at several interface sizes.
