# Words on screen

Choose words that help someone recognise a choice, understand the result
of a command or recover from an error. The same guidance applies to text
that only a screen reader announces, such as the name of a symbol button.

The section “Words, symbols, commands and shortcuts” in `SKILL.md` covers
platform conventions and the form of a command. The examples below focus
on meaning. Use the reader's terms, describe consequences accurately and
leave out implementation details.

## Principles

**1. Use the reader's words.** Keep internal identifiers, raw input
markers and storage details out of labels. If the only term you know
comes from the code, look up the term users know in the app's glossary
or ask someone who uses it.

**2. The outcome the user wants, never the mechanism.** A button says what
the user gets ("Update"), not how the program gets there ("Rebuild"). One
action has one name everywhere in the window, and one name is never used
for two actions.

**3. Text says something the user needs.** On-screen text tells the user
what to do, what happened, or what something is. It does not describe what
the program does, in the third person, as a narrator would ("Counts each
day's activity"). It also does not reassure ("Nothing is deleted"), explain
how the system works inside, say what will not happen, or tell how to work
a control ("Shift+Enter starts a new line"). A status line does not repeat
what the thing under it already shows. A line under an option is one short
line that names the decision or the next action ("Review the plan before
starting."), and it promises only the decision the user will be asked for:
"which changes to apply" is wrong where the user accepts or refuses one whole
plan.

**4. Describe progress as activity.** Use “Saving” or “Merging” when the
program is already doing the work. A command such as “Save outstanding
work” suggests the reader still needs to act.

**5. The specific word.** A status gives the actual outcome ("accepted",
"rejected"), not a word that only says something happened ("decided"). A
heading agrees with the items under it, and a status line names what is
actually running. When an action's target depends on what is selected, the
target is named ("Export to USB drive"). When a list has checkboxes, read
the action's label with only one of its rows ticked: "them" then seems to
mean the whole list, and "selected files" says what the action takes. Two
things that share a name are told apart wherever they appear.

In a label, hint or tooltip, name the setting or choice directly. “The
printer's own” leaves the reader guessing which setting applies. For a
paper size, “Printer default” tells them which size the app will use.

`uitest.CheckRules` checks the wording in Go source. When a test opens a
screen, `uitest.Labels` can also find “X's own” in text that reached a
control through an app's helper function or data type. Both checks
report this as WRD-15.

**6. Leave it out.** The first edit to consider is removing the words. An
empty section, a notice the user can neither act on nor needs, a second line
in a tooltip and an explanation of the obvious all go. A long task shows its
progress as a progress bar rather than in a sentence.

**7. Plain words a person would say.** A label is ordinary words in their
ordinary sense: "Automatic", not "Runs by itself"; "Most active first", not
"No order yet: most worked first". Phrases that sound generated ("When
things should land", "Good to do today") are replaced by the plain short
word ("ETA", "To do").

**8. Short figures.** Numbers are short, in the largest sensible unit
("4.18M tokens"), never raw ("646 min", "4176550 tokens"). Use the same
format throughout an app. If a list shows the age of a message as “3m”,
give the exact time in a tooltip. Put a count, date or name beside a
button when it would make the label hard to scan.

**9. Errors name the cause and the way out.** An error names the cause that
applies to this user, in the user's terms, and offers a button that fixes
it. It never shows a raw network error, an exit code or whichever line a
program printed first. It never gives a list of causes that might apply, or
a terse order ("Check the machine again.") the user has to decode. It never
reports a failure the app has not confirmed.

## Examples

The same principles apply to menus, fields, notifications and text that
only a screen reader announces.

### Names and commands

| Written | Suggested wording | Reason |
|---|---|---|
| This saved surface is unavailable | This view is unavailable | Use the name shown in the app. |
| Artifact, revision | File, version | Use terms familiar to the reader. |
| At once | Max downloads | Say what the setting limits. |
| The printer's own | Printer default | Say which setting applies when the reader leaves the field empty. |
| The file’s own text | The file as plain text | Describe the view the reader will see. |
| Runs by itself | Automatic | Keep a choice short. |
| No order yet, most worked first | Most active first | Name the order directly. |
| Untitled 3 | March statement | Use the contents to distinguish items. |
| Rebuild | Update | Name the result the user wants. |
| Close these 42 | Close | Show the count beside the command. |
| Show more | Show more, then Show fewer | Give the reader a way back. |
| End session on a question card | Dismiss question | Say which part will close. |
| Save them | Save selected files | Specify what happens when only one file is selected. |
| Local, Local | Local · Windows, Local · Linux | Make the two options distinguishable. |
| Conversation transcript on every message | Message | A screen reader announces one item at a time. |

### Status and progress

| Written | Suggested wording | Reason |
|---|---|---|
| Writing what you decided… | Saving your answers… | Say what is being saved. |
| Atlas leaves the sidebar | Atlas is removed from the sidebar | The project cannot perform the action. |
| Save files, merge changes | Saving, merging | Distinguish automatic steps from commands. |
| A task is still running | Export is still running | Identify the work that would stop. |
| Decided | Accepted, rejected or edited | Give the result. |
| Open, on a label that does nothing | Unanswered, Not started | A label worded as a command is taken for a button. |
| 115 of 728 MB downloaded. You can keep using this window. | A progress bar showing 115 of 728 MB | Show progress without narrating the window's behaviour. |
| Needs you on an informational badge | Omit the announcement | The message asks for no action. |
| An empty Overdue section with a zero count | Omit the section | In a list of tasks, show only groups with work to do. |
| 4176550 tokens · 359.6 s | 4.18M tokens · 6.0 min | Use readable units and precision. |
| 05:33 under a recent message | 3m, with Sent 05:33 on hover | Keep the exact time available. |

### Messages and errors

| Written | Suggested wording | Reason |
|---|---|---|
| Connection refused | Couldn’t connect to the local server | Name the affected service without guessing why it failed. |
| Starting export… in an error box | The destination folder is full | Report the confirmed cause of failure. |
| Upload failed after a timeout | No response from the server. Check upload status. | A timeout alone cannot establish whether the file arrived. |
| File in use | Close March.csv in the editor and try again. | When the app knows the file and program, name both. |
| Exit code 1 | The file could not be opened. | Explain the effect and keep technical details available separately. |
| Two copies of an overload error | The service is busy. | Show one message with a Retry button. |

## Reviewing the words

A word can be judged only with what surrounds it. "Close" is right on a
button that closes and wrong on one that archives. The heading "Behind" was
wrong because the items under it said "Up to date". "decided" was wrong
because the screen could have said which answer was given. So the review
goes through a screen's strings one by one, which makes sure none is
skipped, and gives each string its context:

| Context | Why the reviewer needs it | Where it comes from |
|---|---|---|
| The screen and the task's step, and the screen's picture with the string's place marked | a word is read on a screen, beside other words | the task's replay: `Session.Capture`, and the string's bounds in `Session.Tree` |
| The kind of text: button, menu line, heading, status line, tooltip, error, empty state, figure | each kind has its own rules: a button is a verb, a status gives the outcome | the role in the screen-reader tree |
| Where it sits: its pane, section, list and row, and the heading above it | a heading must agree with its items, and a row's button acts on that row | the parents in the screen-reader tree |
| Its state: disabled with its explanation, selected, busy, and the state of the item it describes | a status word must match the state, and a disabled control explains itself | the states and description in the screen-reader tree |
| For a control, what it does: the command it runs, and what the replay showed after it was pressed | a label must say exactly what happens | the control's `Command`, its handler in the source, and the replay's next step |
| The other strings, on this screen and on the task's other screens, that name the same thing | one thing has one name, and two things with one name are told apart | the whole list |
| The app's glossary | the user's words for the app's things | `UX.md` |

In a round of interface work (`ux-process.md`):

1. For each screen a task passes through, call `Session.WriteWords(dir,
   name)` in the task's replay. It writes `name.png`, the screen's picture
   with each thing that has words outlined and numbered, each number
   touching its own outline and kept off text and off the rows beside it
   (inside the thing's box, at its empty end, where there is no room
   outside, and tied to the outline by a line where it has to go further),
   and `name.md`, a
   table of every string by those numbers with how it is shown, its kind,
   where it sits, its state, what it does and where the source sets it
   (`Session.Words` gives the same list to a test). How a string is shown
   is one of: drawn; cut short (drawn with an ellipsis); on hover; on
   hover, repeating what is drawn (a tooltip that adds nothing); drawn in
   other words (a screen reader hears "4 lines added, 0 removed" where
   "+4 −0" is drawn); partly drawn (a heading's "Expanded, 1", whose count
   is drawn and whose "Expanded" is only heard); only told to a screen
   reader; or the title bar. Text the window draws without telling a
   screen reader in any form is listed after the rest, since it is a fault
   of its own. A node a screen reader skips is left out, and a control and
   the label inside it are one row, as are a symbol button's name and the
   tooltip that starts with it ("Settings (Ctrl+,)"), and an editor and
   its one paragraph. Each control's own hover is listed under it, even
   when another control shows the same words. A disabled button's tooltip,
   its label above the reason, is not marked as repeating what is drawn.
   From the second screen of a task on, the table puts first the strings
   that are new or changed since the screen before, with a column saying
   what changed ("new", `was "Commit"`, "was selected"), lists in short
   the ones as they were, with where a string moved when only its place
   changed, and lists the ones that have gone, with where each was when
   another string on either screen has the same words and kind. A thing
   renamed between the two screens, as a download is when it ends, is
   one changed row saying its old name, and the strings inside it are as
   they were rather than moved; a string made again in a part of the window
   built differently, as a paragraph of another editor, is new rather than
   moved. Where two of the strings as they were have the same words, shown
   the same way, as one question shown on hover by three controls, a column
   "Which" says whose each is: its kind, the control's name, and the nearest
   named thing it sits in. In the full table, a hover alike in every column
   with another names its control in the Kind column.
   What a control does is its command, or the place in the source of its
   handler. Where that handler is kvit-ui's own and the app gave the
   component an action, as a `SectionHeading`'s or an `EmptyState`'s, the
   table names the app's function instead.
   Where the source sets a string is found from a literal holding it
   whole, a format string, or a string built from literals and values,
   with `+` and `+=` over several statements, `strconv.Itoa` for a count.
   A format string's fixed text must be a third of the string unless each
   value it leaves is shown elsewhere on the screen, is a word of the same
   folder or is under three characters. The places are ranked: the file of
   the string's own component; then the files where the other words of its
   node, of the node above it and of the nodes inside it are set, as a
   heading's action is set beside its title; then the files that declare
   the app's components around it and hold their handlers, nearest first;
   then the folders the app names in `uitest.SourceBuildingWords`, such as
   a view model's, that build words without being a component's; then the
   rest of the components' folders, kvit-ui's, and the rest. Within one
   file, the line nearest the other words of its node comes first. A place
   outside all of those is marked "(a guess)". A string of digits gets no
   place, nor does one under three characters unless an access-key label
   holds it (`"&Go"`). The replay names the words of its own data, such as
   a file name, an account name or a transaction amount, with
   `Session.TestData`, so they get no place from a literal that spells them
   the same way; an app names the files that never hold a screen's words,
   such as a screenshot tool's script, in `uitest.SourceWithoutWords`.
2. An agent that did not write the strings goes through the list screen by
   screen, with the pictures, against this file. For each string it marks
   keep, change (with the proposed words and the principle) or remove. It
   also reports words that disagree with each other across the task.
3. Show the user only the strings marked change or remove, each on its
   screen's picture, as a short choice between the current and the proposed
   words.

If the table leaves a label's meaning unclear, check the picture and the
source code before recommending a change.

## New examples

Keep each app's terminology in its own glossary. For a reusable example,
describe the original wording, the revision and the reason for it. Use
fictional data and omit identifying details and private conversations.
