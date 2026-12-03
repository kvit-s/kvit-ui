# Plan: removing Apple's quoted text from kvit-ui's git history

Written 2026-12-03. None of these steps has been done, and the owner has not
decided whether to do them.

## Why this exists

`docs/ui-guidelines/extracted.jsonl` lists every rule taken from Apple's and
Microsoft's design guidelines, one JSON record per line. Until the track
`remove-apple-quotes-fa1497`, each of its 1,267 Apple records had a `quote`
field holding up to 25 words copied word for word from Apple's Human Interface
Guidelines. Apple's terms do not allow republishing that text. The track
removed the field from the current file, but every earlier commit on GitHub
still has it. This plan says how to remove it from the history as well,
what that changes for the apps that name kvit-ui by commit, and what it
cannot remove.

## What a rewrite removes and what it leaves

A rewrite replaces one file version in old commits, which gives those commits
and every later one new hashes, and then force-pushes `main` to GitHub. After
that:

- **Removed:** the text from every branch on GitHub and from every new clone.
- **Left on GitHub until GitHub acts:** the old commits, which can still be
  opened by hash. Only GitHub Support can delete them. Its guide on removing
  sensitive data says it helps "only … in cases where we determine that the
  risk can't be mitigated by rotating affected credentials". It names
  intellectual property as a reason to rewrite history, but it decides each
  request itself.
- **Left on Go's public module mirror, permanently:** `go` downloads modules
  through proxy.golang.org by default. That mirror keeps a copy of every
  kvit-ui version it has served. Each copy holds the whole repository at that
  commit, including the old `extracted.jsonl`. The mirror's FAQ says: "We do not accept requests
  to remove cached modules or versions from proxy.golang.org." Copies expire
  only when the module's licence does not allow caching; kvit-ui is under the
  Mozilla Public License 2.0, which does. This machine's Go module cache
  holds seven such versions (36548a2, 3160d6a, 452dc37, bb47829, d6b38fc,
  e030e6f, 54fc62e), each with all 1,267 Apple quotes, and its Go settings
  send downloads through the mirror (`GOPROXY` is the default and `GOPRIVATE`
  is empty). Anyone can still fetch them with
  `go mod download github.com/kvit-s/kvit-ui@<version>`.
- **Left in every existing clone and fork,** which nobody but their owners can
  clean.

So the rewrite makes the text much harder to find on GitHub, but it does not
make it unavailable.

## Facts the plan rests on

**The text is in one file version.** A search of every file version in the
history (every blob reachable from any ref in the project's repository on
this machine) found Apple's quotes in exactly one:
`docs/ui-guidelines/extracted.jsonl` as added by commit `cbb4156`
(2026-10-24, "Push ui-ux-guidelines"). Its blob id is
`cfcdd20e9edc10036a39a326df057e9bf6db7138`. No later commit changed the file
until this track. No other file in the history has a run of eight or more
words from the quotes.

**Commits that get new hashes:** `cbb4156` and every commit after it. That
is 33 commits up to `54fc62e`, plus this track's commit and anything pushed
before the rewrite. No commit is signed, so no signatures are lost.

**What each app names.** Go writes a commit into `go.mod` as a pseudo-version:
`v0.0.0-<commit time>-<first 12 characters of the hash>`. The rewrite keeps
the commit times, so the new versions differ only in the hash.

| App | kvit-ui version it names | Rewritten? | Source of the fact |
|---|---|---|---|
| Kvit Works | kvit-ui `54fc62e`; text-shaping module (`third_party/typesetting`) `2ca216f` | kvit-ui yes; text-shaping module no | its `go.mod` in the project's repository on this machine |
| kvit-hub | kvit-ui `bb47829`; text-shaping module `1356758` | both | its `go.mod` there; the build installed on Aorus (2 Dec) uses `ea7cba6` and `1356758`, both rewritten |
| Kvit Notes | kvit-ui `5faae05`; text-shaping module `5faae05` | both | the `go.mod` of Kvit Notes `84ba56f` (26 Nov) in this machine's Go module cache |
| Kvit Cash | kvit-ui `2a4ecab`; text-shaping module `2a4ecab` | both | its `go.mod` on `main` at `b94c604` (2026-11-05), read by Kvit Cash's agent on 2026-12-03 (track `kvit-ui-commit-question-96dc13`); that checkout has no copy of GitHub's `main` to compare with. The build installed on Aorus (5 Nov) uses an older commit, `5968be9`, which is not rewritten |
| kvit-term | a placeholder version that its replace line points at a local folder | no | its `go.mod` in this machine's Go module cache |

Kvit Works and kvit-hub also require Kvit Notes. Their `go.sum` files list
only the kvit-ui version they use themselves, so Kvit Notes' older kvit-ui
version is not needed to build them.

**Hashes written in kvit-ui's own files** that will stop existing:
`agents-ux.md` (bb47829) and `docs/kvit-works-additions-report.md`,
`-report-2.md` and `-report-3.md` (bb47829, 5faae05, c28b8b5).

## Steps

### 1. Before the rewrite

1. Push this track to `main` on GitHub, so `main` has the file without the
   Apple quotes.
2. Merge or close every other kvit-ui track. A branch started from the old
   history must later be rebased onto the new one, and merging such a branch
   brings the whole old history back, quotes included.
3. Find out how the Kvit application takes a `main` that has been
   force-pushed. It keeps its own copy of each project (on this machine,
   `refs/kvit/base` and `refs/kvit/project/main` in the project's
   repository). Nobody has checked whether it accepts a `main` that is not a
   continuation of the old one, or whether its copy has to be re-created.
4. Install git-filter-repo 2.47 or later on the machine that pushes to
   GitHub. GitHub's guide requires that version for its
   `--sensitive-data-removal` option. It is not installed on this machine.

### 2. Rewrite a fresh clone

The commands have not been tried; try them on a throwaway clone first.

```sh
git clone https://github.com/kvit-s/kvit-ui kvit-ui-rewrite
cd kvit-ui-rewrite

# Confirm the facts above still hold on GitHub's copy: one version of the
# file before this track, with this blob id.
git rev-list --all --objects | grep 'docs/ui-guidelines/extracted.jsonl'

# The old file and the cleaned one, kept outside the clone.
git cat-file blob cfcdd20e9edc10036a39a326df057e9bf6db7138 > ../extracted-old.jsonl
git show main:docs/ui-guidelines/extracted.jsonl          > ../extracted-clean.jsonl

# Give every commit that had the old file the cleaned one instead.
git filter-repo --sensitive-data-removal --blob-callback '
if blob.data == open("../extracted-old.jsonl", "rb").read():
    blob.data = open("../extracted-clean.jsonl", "rb").read()
'
```

git-filter-repo also rewrites the abbreviated hashes written in commit
messages. It records each old and new hash in `.git/filter-repo/commit-map`,
and prints the first changed commit, which GitHub Support asks for.

### 3. Check the result before pushing

- `git diff <old main> main` must show no change: the tip of `main` already
  had the cleaned file. Get the old hash from `.git/filter-repo/commit-map`.
- `git cat-file -e cfcdd20e9edc10036a39a326df057e9bf6db7138` must fail, and
  the `git rev-list --all --objects` search above must list only file
  versions in which no Apple record has a `"quote"`.
- `./build.sh --test` passes on the new `main`.
- `grep -c '^refs/pull/.*/head$' .git/filter-repo/changed-refs` gives the
  number of pull requests whose diffs GitHub will stop showing.

### 4. Push and ask GitHub to drop the old commits

1. If `main` is protected against force-pushes, lift that protection for the
   push and restore it afterwards.
2. `git push --force --mirror origin`, as GitHub's guide gives it. Pushes to
   `refs/pull/*` fail; that is expected.
3. Open a request in the GitHub Support portal with the repository's name,
   the number of affected pull requests, and the first changed commit. Say the
   commits contain text whose owner does not allow republishing, without
   quoting any of it. GitHub may decline.

### 5. Move the apps

Each app is its own project; the work goes to that project's agent as a brief
from this project.

1. **Kvit Notes first,** because Kvit Works and kvit-hub require it. Move its
   `go.mod` to the new kvit-ui `main`, including the replace line for the
   text-shaping module, and push.
2. **Kvit Works and kvit-hub:** `./build.sh --update-gh`, then
   `./build.sh --test`. In both apps that script moves kvit-ui and Kvit Notes
   (and, in Kvit Works, kvit-term) to their `main`. It moves the
   text-shaping module's replace line only when that module's files changed,
   so in kvit-hub, whose line names the rewritten `1356758`, the line has to
   be moved by hand to a new commit's version. Kvit Works' line names
   `2ca216f`, which is not rewritten.
3. **Kvit Cash:** `./build.sh --update-gh`, then `./build.sh --test`. Kvit
   Cash requires no other Kvit module. Its script moves the text-shaping
   module's replace line when the module's checksum differs between the
   version it names and kvit-ui's `main`. Go's checksum of a module includes
   the version in each file's name, so it differs between any two versions,
   and the line will move. Check afterwards that it names the new commit.
4. Old commits of the apps keep building as long as Go downloads through the
   mirror, which still has the old versions. With `GOPROXY=direct` or no
   network access to the mirror they fail once GitHub no longer serves the
   old commits.

### 6. Tidy up

1. In kvit-ui, replace the hashes listed above with their new ones from
   `.git/filter-repo/commit-map` and commit.
2. Re-clone kvit-ui wherever a clone exists: the project folder, the Kvit
   application's copy, the PCs. Do not pull into an old clone and push from
   it, since that pushes the old history back to GitHub.
3. Optionally, `go clean -modcache` on each machine. The old copies in the
   module cache are not public, but they hold the text.

## Cost

The rewrite itself is quick: the repository has 128 commits and a 4.3 MB
pack. Most of the work is coordination: pausing kvit-ui tracks, one change
and one test run in each of the four apps (Kvit Notes, Kvit Works, kvit-hub
and Kvit Cash), re-cloning, and a GitHub
Support request whose outcome and timing GitHub decides.

## Sources

- GitHub, "Removing sensitive data from a repository":
  https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/removing-sensitive-data-from-a-repository
- Go module mirror FAQ: https://proxy.golang.org/
- git-filter-repo: https://github.com/newren/git-filter-repo
