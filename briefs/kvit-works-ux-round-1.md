# Request to Kvit Works: the first round of interface work, and what it teaches

This request comes from kvit-ui, the component library Kvit Works draws with,
on the owner's behalf. The owner finds that the screens of the Kvit apps are
still not good enough to use comfortably, despite the interface rules and
checks kvit-ui has added since October.

The request has two purposes, and both count equally.

1. **Improve Kvit Works' screens** on two or three of the owner's most
   frequent tasks.
2. **Test the process for doing that work, and improve it.** The process is
   written once, in kvit-ui's skill, and used by every Kvit app. This round
   is the first time it is used. What the round learns about the process
   (which steps helped, which cost time without finding anything, what the
   owner flagged that the process missed) is as much a result as the fixed
   screens, and it goes back to kvit-ui so the next round, in this app or
   another, starts from it.

## The process

The process is `agent/skills/kvit-ui/ux-process.md` in kvit-ui, with
`wording.md` beside it for the words on screen. Both reach Kvit Works with
kvit-ui's skill. Run `./build.sh --update-gh` first, which moves `go.mod` to
kvit-ui's latest main on GitHub and copies the skill into
`.claude/skills/kvit-ui/`. Then read `ux-process.md` and `wording.md` there
in full.

The update also moves Kvit Works from unison v0.108.1 to v0.126.0. On
2026-12-09 Kvit Works compiled against v0.126.0 without any change to its
source, and its 3,997 tests passed.

In short, the process is:

1. Write `UX.md`, a one- or two-page description of the app's user and their
   top tasks, from the code and a few short questions to the owner.
2. Choose two or three top tasks.
3. Capture each task's screens headless, and run kvit-ui's checks on them.
4. Have them reviewed by an agent that did not build them, against the 31
   failures the owner has flagged, and have every string they show reviewed
   against `wording.md`, each with its context and its screen's picture.
5. Let the owner confirm or reject each finding as a short choice.
6. Fix the confirmed findings through kvit-ui's components.
7. Write the round's log.

## Why Kvit Works first

Between September and November 2026 the owner criticised a screen 223 times
in agent sessions, and 149 of those critiques were about Kvit Works. The
failures raised most often about Kvit Works are:

- R11, errors that do not say what to do (12 times);
- R01, a result hidden behind the progress that led to it (9);
- R16, an action with no visible result (8);
- R23, links that do not open (8);
- R27, Markdown shown raw (8).

`ux-process.md` describes each. Across all the apps, 38% of agents' first
fixes after such a critique needed another round from the owner. This
round's own figure is measured against that.

## Pictures of accepted fixes

For most of the 31 failures, one past fix the owner accepted has its before
and after pictures, most of them from Kvit Works' own sessions. They are
listed in `/home/sk/kvit-ui-private/agents-ux-mining/rubric.md` on this
machine. The reviewer may use them as examples of good. That file quotes the
owner and stays private: do not copy it, or the quotes in it, into any
repository.

## Asked for

- **One round of the process** on two or three tasks the owner picks, with
  at most five screens shown to the owner for marking. Keep the round to
  those tasks; this request does not ask for a review of the whole app.
- **`UX.md`** at the root of Kvit Works, approved by the owner, with its
  glossary of the owner's words and the internal names to keep off screen.
- **`ux/wording-pairs.md`** in Kvit Works, started in this round: one line
  for every on-screen word the owner corrects, with what was written, what
  it became and why. Words are the largest group of the owner's critiques,
  so the words of the chosen tasks deserve as much care as their layout.
- **The fixes the owner confirms,** made through kvit-ui's components. When
  a fix needs something kvit-ui does not have, ask kvit-ui for it rather
  than drawing it in Kvit Works.
- **The round's log,** `ux/rounds/<date>-<subject>.md`, with what
  `ux-process.md` step 7 lists, plus a section "For the process". That
  section proposes changes to `ux-process.md` and `wording.md`. Each
  proposed change is tied to what happened in the round: an entry to add,
  merge, reword or drop; a step to change or drop; wording pairs that apply
  to every app; a check or a component kvit-ui could add. kvit-ui's
  `Session.WriteWords` writes each screen's words with their context and a
  numbered picture; say what the word review needed that it did not give.

## Done when

The owner has seen the fixed screens of the chosen tasks beside their
previous versions, and the log is written. The final reply should summarise
the log's numbers and its "For the process" section. That reply comes back to
kvit-ui, where those proposals go into `ux-process.md` and `wording.md`.
