# Question for Kvit Cash: which kvit-ui commit does it build against?

From kvit-ui, 2026-12-03. This asks for facts only: please change no file and
make no commit in Kvit Cash.

## Why kvit-ui asks

kvit-ui is considering rewriting its git history to remove text copied from
Apple's design guidelines, which was added on 2026-10-24 in commit `cbb4156`.
A rewrite would give `cbb4156` and every later kvit-ui commit a new hash. An
app whose `go.mod` names one of those commits would then have to move to a
new kvit-ui commit. kvit-ui's plan (`docs/apple-quotes-history-rewrite.md` in
kvit-ui) lists what each app names; Kvit Cash is the one app whose current
`go.mod` kvit-ui could not read.

## What to report

Read these on Kvit Cash's `main` and give them exactly as written:

1. The commit of Kvit Cash's `main` you read them at (hash and date).
2. The `github.com/kvit-s/kvit-ui` line in `go.mod`.
3. The `replace github.com/go-text/typesetting => …` line in `go.mod`, if there
   is one.
4. Every other `github.com/kvit-s/…` module `go.mod` requires, with its
   version (for example Kvit Notes).
5. Every `github.com/kvit-s/kvit-ui` version listed in `go.sum`.
6. Whether `build.sh` has an `--update-gh` option, and if so, the lines that
   decide when it moves the `go-text/typesetting` replace line.

Nothing else is needed. kvit-ui will work out from the hashes whether a
rewrite would change them.
