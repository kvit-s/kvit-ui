# Words on screen

This file is about the words in a Kvit app's interface: labels, buttons,
menu lines, tooltips, status lines, headings, messages and figures. Coding
agents choose these words badly in a consistent way. They describe what the
program does, use the code's own names, invent phrases nobody says, and
explain what needs no explanation. The owner has had to correct this more
than anything else: 51 of the 223 critiques the owner made of the Kvit apps'
screens between September and November 2026 were about words. In the first
round of interface work (Kvit Works, December 2026), a reviewer marked 36 of
a task's 137 strings to change or remove.

`SKILL.md`'s section "Words, symbols, commands and shortcuts" gives the rules
for the form of interface text, taken from Apple's and Microsoft's
guidelines: a command starts with its verb, has one to three words, and has
no articles. This file is about choosing the words themselves. It holds the
principles the owner's corrections follow, then the corrections, as pairs of
what an agent wrote and what the app was changed to, each with the reason.
Read the pairs before writing any words for a screen. A new label is right
when it would sit comfortably among the "changed to" column.

The owner's rules for writing documents ask for whole sentences and no
compressed labels, and those two do not apply to a label. Their rules about
words do apply, more strictly than in prose, because a label has only two or
three words and every one of them is read:

- no internal names;
- no invented names;
- literal meaning;
- no cute or inflated phrasing;
- consequences stated at their actual size.

Words only a screen reader hears, such as the name of a symbol button or of
a mark, are words too, and the same principles apply to them: in that first
round, 13 of them were wrong ("Needs you" on marks where nothing waited).

## Principles

**1. The user's words, never the code's.** A word from the code (surface,
target, artifact, revision, stage, promote, provenance, plan, records,
modes) never reaches the screen, and neither does a raw marker such as
"[dictated:" or a model's identifier. When the code's word is the only one
that comes to mind, ask what the user calls the thing. The app's `UX.md`
lists the words the user uses and the internal names to avoid.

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

**4. The program's own work is worded as activity.** Steps the program
carries out, shown as progress, read as what it is doing ("Saving",
"Merging"). Worded as commands ("Save outstanding work"), they read as tasks
for the user.

**5. The specific word.** A status gives the actual outcome ("accepted",
"rejected"), not a word that only says something happened ("decided"). A
heading agrees with the items under it, and a status line names what is
actually running. When an action's target depends on what is selected, the
target is named ("Ship main to this PC"). When a list has checkboxes, read
the action's label with only one of its rows ticked: "them" then seems to
mean the whole list, and "selected files" says what the action takes. Two
things that share a name are told apart wherever they appear. No label,
hint or tooltip is built as "X's own": the owner knows no desktop app that
uses the phrase, and it leaves the reader asking whose and what. The thing
is named instead, as a default, a protocol or plain text: "The program's
own" became "GitHub Copilot's default", and "Copilot's own" became "Copilot
SDK protocol". An app's `uitest.CheckRules` test reports the phrase where the
source gives it to a kvit-ui component's words, explanation or hint, and
`uitest.Labels` reports it on each screen a test opens, however the words
reached the component.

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
("4.18M tokens"), never raw ("646 min", "4176550 tokens"). Every time and
figure on an app's screens takes one form, which the app's `UX.md` sets:
Kvit Works writes "6s · 2h · 3d · 1 Mar", with no space before the unit,
while the Kvit Hub pairs below write "10 h" and "18 h / 6 wk". A time
something happened is shown as its age ("3m"), with the clock time in a
tooltip. Their explanation goes in a tooltip. A button has no count, date
or name; those go beside it.

**9. Errors name the cause and the way out.** An error names the cause that
applies to this user, in the user's terms, and offers a button that fixes
it. It never shows a raw network error, an exit code or whichever line a
program printed first. It never gives a list of causes that might apply, or
a terse order ("Check the machine again.") the user has to decode. It never
reports a failure the app has not confirmed.

## Pairs

"Written" is what an agent put on screen; "changed to" is the wording the
app took after the owner's critique. Most of these changes the owner
accepted outright; in a few the owner asked for more change to the same
thing. Names of the owner's machines are written as `{pc}`, and of the
owner's projects as `{project}`. Rows marked "(reader)" are words only a
screen reader hears.

### Code words and generated phrases

| Written | Changed to | Why |
|---|---|---|
| "This saved surface is unavailable. The saved target no longer exists." | "This view is unavailable" | "surface" and "target" are the code's words |
| "artifact", "revision" | "file", "version" | the code's words |
| "Pause after the current stage" | "Pause after this step" | "stage" is the code's word |
| "Promote tree to main" | "Put the work on main" | "promote" and "tree" are the code's words |
| "provenance" | "project history" | the code's word |
| "tool default" (a model setting) | "agent default" | the user chooses agents, not tools |
| "At once" (a limit on instances) | "Max instances" | names what the setting limits |
| "Reads session instructions" | "Reads standing instructions" | the user's name for them |
| "Writing what you decided…" | "Saving your answers to the project files…" | the everyday word for what is happening |
| "written", "decided", "Write now" | "saved", "not yet saved", "Save now" | the same, for each state |
| "Runs by itself" | "Automatic" | a generated phrase; "by itself" became "automatically" across the app |
| "No order yet: most worked first" | "Most active first" | awkward and self-contradicting |
| "When things should land" | "ETA" | a generated phrase where a short word exists |
| "Used Search: /home/…/views/ui" | "Searched for …" | one verb pattern for every step, and no raw path |
| An agent named by the raw start of its first message, "[dictated: …" | a short summarised name | a raw marker on screen, and a name the user has to read |
| "Untitled 3" | a short title from the item's content | a numbered placeholder tells items apart by nothing |
| "Home and this track already include current main" | "Up to date with main" | "Home" is the code's name for main |
| "Open urgent item in {project}", "1 need attention" (reader) | "Open what waits in {project}", "1 needs you" | "urgent item" and "attention" are invented words |
| "Working" in one place and "Running" in another, for one state (reader) | "Running" | one word for one state |
| "Conversation transcript" as the name of each message (reader) | "Message" | one name used for many things |
| "The program's own" (grey hint of an empty Model box) | "GitHub Copilot's default", naming the program that chooses the model | "own" without its noun leaves the reader asking whose and what |
| "Copilot's own" (a choice of the Interface drop-down) | "Copilot SDK protocol", beside the other choice, "Agent Client Protocol (ACP)" | "own" without its noun leaves the reader asking whose and what |
| "The file's own text." (hover of a file view's Source tab) | "The file as plain text." | "own" without its noun leaves the reader asking whose and what |

### Buttons and menu lines

| Written | Changed to | Why |
|---|---|---|
| "Rebuild" | "Update" | the mechanism, not the outcome the user wants |
| "Discuss" (starts planning) | "Plan", and the other planning button "Plan tasks" | the label names the action it starts |
| "Measure all 60", "Measure 2026-06-05" | "Measure all", with the count beside the step's name | no counts or dates on a button |
| "Close these 42" | "Close", under "42 of 44 old decisions can be closed without you" | the bar says what was found; the button says what it does |
| "Show more" that cannot be undone | "Show more", then "Show fewer" | what opens can be closed again |
| A square "End turn" on a question card that closed the agent | a ✕ "Dismiss question" | drawn like the message box's Stop, it acted like the title bar's close |

### Text that describes the program

| Written | Changed to | Why |
|---|---|---|
| "Counts each day's activity. No agent; about a minute a day." | "Collect each day's activity." | an instruction, not a narration of the program |
| "An agent writes each measured day's report." | "Write each day's report by agent." | the same |
| "Kvit leaves the rail. Its folder and everything in it stay on disk." | "Kvit is removed from the rail. Its folder stays intact." | one plain sentence with the action's own verb |
| Tooltip "Close agent" with "Nothing is deleted; the transcript stays readable." | "Close agent" | no reassurance line |
| Tooltip "Starts an agent on this track that Claude Cloud runs. Nothing happens until you send its first message." | "Starts Claude Cloud on this track." | one short phrase; no sentence about what will not happen |
| Push steps "Save outstanding work", "Merge main into track", "Draft push subject" | "Saving", "Merging", "Drafting" | the program's work as activity, not as commands to the user |
| A banner: "Some decisions may be missing from this list until it answers…" | removed; a notice shows only when the service is not answering | a notice the user can neither act on nor needs |
| "Downloading the Nemotron model: 115 of 728 MB. You can keep using this dialog." | a progress bar | progress is a bar, and the reassurance goes |
| "You decide which changes to apply before the track starts." (the line under the option "Ask an agent first") | "Review the plan before starting." | the owner found it too much prose; the user accepts or refuses one whole plan, not each change |
| Tooltip "Runs a one-off command in this track." | removed | narrates the program |
| Tooltip "A shell in this track's folder." | removed | explains the obvious |
| Tooltip "What it wrote so far stays." on Stop | removed | reassurance |
| Tooltip "Shift+Enter starts a new line." on Send | removed | tells how to work the control |
| Tooltip "Nothing to push; archives the track" on Archive | "Nothing to push" | the second half repeats the button |

### Status lines

| Written | Changed to | Why |
|---|---|---|
| "Agent running · Catch up", while no agent ran | "Running · Catch up" | names what is actually running |
| Closing question "An agent is still running" | "Catch up is still running" | the same |
| "decided" on an answered decision | "accepted", "rejected" or "edited" | the specific outcome |
| "Waiting for you" counting 4 where the sidebar said 2 | sub-headings "Decisions 2", "Follow-ups 3" | the same count everywhere |
| "Waiting for your answer" above the question card | removed | the card under it says the same |
| "working" or "Failed" at a pane's top left | removed | the marks already say it |
| "Needs you" on marks where nothing waited (reader) | no name | said something waits when nothing did |

### Messages and errors

| Written | Changed to | Why |
|---|---|---|
| "127.0.0.1:47202: dial tcp 127.0.0.1:47202: connectex: No connection could be made…" | "Ubuntu (WSL) coordinator not running" | what is wrong and what it affects, not the raw error |
| "Starting new session: …" in a failed turn's error box | the reason the agent sent back ("API error 401: This API key has expired…") | the actual cause, not the first line printed |
| "The track could not start." after the track had started | "No answer came from the coordinator. Press Start again to check whether the track started." | never report a failure the app has not confirmed |
| "Main is in use: 1 conversation" | the conversation's name, with a Stop or End turn button | name what blocks, and offer what clears it |
| "a start has words, a picture or a page" | "Nothing to start: write a message, or add a picture or a page." | written for a person: what is missing and what to do |
| "18 are outdated, 24 are routine" | "42 of 44 old decisions can be closed without you" | says what the check found, in the user's terms |
| "API Error: 529 {"type":"error","error":{"type":"overloaded_error",…}}", shown twice | "Anthropic's servers are overloaded.", once, with Retry | the cause in the user's terms, once, with the way on |

### Names and figures

| Written | Changed to | Why |
|---|---|---|
| "{pc}" and "{pc}" for two coordinators on one PC | "{pc} · Windows" and "{pc} · WSL Ubuntu" | two things with one name are told apart |
| A ship button that names no track | "Ship main to this PC" | names the target that depends on what is selected |
| "Commit them to main first" (an option over a list of files with checkboxes) | "Commit selected files to main" | with one of two files ticked, "them" said both; only ticked files are committed |
| "21 weeks worked", "18 h of yours · 6 weeks left" | "104 h / 21 wk", "18 h / 6 wk", explained in a tooltip | short figures, with the explanation on hover |
| "646 min" | "10 h" | the largest sensible unit |
| "4176550 tokens · 359.6 s" | "4.18M tokens · 6.0 min" | the same |
| "Most worked: … of yours", "Good to do today", "more that can wait" | a reason line such as "7.7 h a week over the last 56 days"; headings "To do", "Show 24 more" | short ordinary words instead of phrases that explain the obvious |
| "Your work today" | "Next up" | the heading said something the list did not hold |
| Empty "Overdue" and "Due soon" sections with zero counts | hidden | an empty section says nothing |
| "05:33" under a message | "3m", with "Sent 05:33" in a tooltip | an age, in the form every time on screen takes |
| "\`Commit the change\` running" on a step line | "Commit the change · running" | raw Markdown in plain text |

### Faults with no accepted wording yet

Each of these was flagged and has no wording the owner accepted. They show
what to avoid.

| Written | Why it fails |
|---|---|
| "Unavailable in this desktop session" | says neither what the setting is for nor why it is unavailable |
| "Check {pc} again." | an order the user has to decode: what is wrong, why, where to check |
| "too old" beside a coordinator | no cause and no way to fix it |
| "Fix 1 problem" | a count, without the problem or what pressing does |
| "Interrupted before completion; reopen the plan to continue." | "plan" is the code's word, and there is no button to resume |
| "Measure 7 Nov: Exit code 1." | an exit code, and the details lost after a restart |
| A heading "Behind" over items marked "Up to date" and "Nothing to do" | the heading disagrees with its items |
| A connection error that lists an outdated system as a possible cause, when the system was current | a list of possible causes, one of them false for this user |
| An "Add agent" menu offering only "Claude Code" where one already exists | reads as adding the same agent again; "New Claude Code agent" would say what it makes |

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
   renamed between the two screens, as an agent's turn is when it ends, is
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
   an agent's question, its options and a branch's name, with
   `Session.TestData`, so they get no place from a literal that spells them
   the same way; an app names the files that never hold a screen's words,
   such as a screenshot tool's script, in `uitest.SourceWithoutWords`.
2. An agent that did not write the strings goes through the list screen by
   screen, with the pictures, against this file. For each string it marks
   keep, change (with the proposed words and the principle) or remove. It
   also reports words that disagree with each other across the task.
3. The owner sees only the strings marked change or remove, each on its
   screen's picture, as a short choice between the current and the proposed
   words.

What the table does not yet give is listed under "Lessons from rounds" in
`ux-process.md`; until then the reviewer reads it from the picture and the
source.

## Adding pairs

Each app keeps `ux/wording-pairs.md`. Whenever an agent changes on-screen
words because the owner corrected them, in a round or in any other session,
it adds one line there: what was written, what it was changed to, and why,
in a few words. Words that belong only to that app go into the glossary in
its `UX.md`. At the end of a round, the pairs that apply to every app go to
kvit-ui with the round's log and are added here, under the kind of text they
belong to. A principle above changes only when several pairs show it is
wrong or missing.
