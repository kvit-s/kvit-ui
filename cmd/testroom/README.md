# testroom

testroom runs `go test` so that each test program starts once there is memory for it, and the tests of several projects can run on one machine at once. It also runs other go commands and programs other than go. When the script that called it is stopped, it ends the command with all it started. It uses only Go's standard library.

All of this is for Linux. On Windows and macOS testroom starts every program at once, passes on what it prints as it comes, and does not find what the tests had started. On Windows it also leaves go's build folder behind.

## Test runs

- It starts each package's tests once the memory limit that the projects share has room for them. Nobody has to wait for a quiet machine.
- It remembers how much memory each package's tests held. When memory runs short all the same, it ends the largest test program and starts it again later, and that package prints once. Tests that print as they go (`-v`, `-json`) are never ended early, so leave those flags out of a whole run.
- The seconds beside a package have its wait in them. `~/.cache/kvit/budget/testroom/programs` lists what is running (a number under `started`) and what is waiting (0). `log` beside it says which tests waited, for how long, and which were ended to start again: `go test` does not show that for tests that pass.
- Stop a run with Ctrl+C or `kill`. The tests and all they started then end within about three seconds, and their temporary files are removed.
- A package that has not changed is `(cached)`, as with plain `go test`. The two keep their results apart, so use plain `go test` for one package while you work on it, and testroom for all of them. `-count=1` runs the tests again.

## Use in a project

Call it from the project's `build.sh`, or another bash script, with a kvit-ui in `go.mod` that has `cmd/testroom/testroom.sh`:

```sh
testroom=$(go list -f '{{.Dir}}' github.com/kvit-s/kvit-ui/cmd/testroom)
. "$testroom/testroom.sh"
build_testroom
build/testroom go build ./...
build/testroom go vet ./...
build/testroom -timeout 20m go test ./...
```

The first two lines load the file from the kvit-ui that `go.mod` names, so the project has no copy of what is in it. `build_testroom` then builds `build/testroom` from that same kvit-ui. Run these first three lines in the project's top folder, and again after the script has moved `go.mod` to another kvit-ui.

`-timeout` in front of `go test` is the limit for each package's tests, without their wait for memory: put the one `go test` had there, or leave it out for 10m, which is `go test`'s own. Give `go test` no `-timeout` or `-exec`, since testroom does. Tests get a temporary folder of their own (`TMPDIR`, such as `/tmp/room0`), which is removed when they pass or are stopped.

## Stopped runs

A stopped run ends completely when the script calls every go command this way, `go build`, `go vet` and `go list` too. The script needs no other `trap`: when it gets a signal, or is ended alone, testroom ends the go command, the tests and what those started, with SIGKILL if they go on after two seconds, and removes their files. `go test` alone leaves `/tmp/go-build…` folders behind, and tests go on when their code takes SIGTERM itself. When everything is ended with SIGKILL, testroom's own commands included, the next run with the same folder for temporary files (`TMPDIR`) removes the files, and ends what the tests had started and is still running. To let a run go on after the shell that started it, put `nohup` in front of `build/testroom`. This holds on Linux. It was not tried on macOS or Windows, where testroom does not find what the tests had started.

The first three lines of the script leave nothing either when they are stopped, with these exceptions:

- `go list` downloads kvit-ui when Go's module cache does not have it yet. The next run clears what a stop then leaves in the cache. Only when go fetches straight from GitHub, as `GOPROXY=direct` tells it to, can a stop leave a `/tmp/go-codehost-…` file. `go list -m -f '{{.Dir}}'` for the module is not enough: it does not download, and prints an empty line.
- `build_testroom` has the testroom of the last run build the new one. When there is none that works, go builds it alone, in a folder in `build/` that the function removes. That one build goes on to its end, some seconds later, when the script is ended alone or the terminal is closed, and SIGKILL leaves the folder. The comments in `testroom.sh` say what each part of it is for. `TestAScriptStoppedWhileItBuildsTheFirstTestroomLeavesNothing` stops it there, and `TestAnotherProjectBuildsTheTestroomThatGoModNames` runs the first three lines of the script above from this file.

## Building a program

When the script builds a program with `-o`, a stop can leave half of that file, which go takes for up to date in every later run. `build_program -o build/app ./cmd/app`, from the same file, is `go build` through testroom without that: go works on the program in `build/.go`, on the project's own disk, where it renames the finished file. The function makes that folder, which can stay: all that is left in it is an empty `testroom-…` folder. A `go vet ./...` or `go list ./...` can run at the same time, since go's searches pass over a folder whose name starts with a dot. The file is still copied when `-o` names a folder on another disk, as `KVIT_WIN_DIR` can in kvit-ui's `build.sh`. The function sets `GOTMPDIR` for its own command alone. Do not set it for `go test`, whose results count it.

`build_test_program` is the same for `go test -c`, which builds a package's tests into a program without running them, such as tests for Windows that are built on Linux and run there afterwards:

```sh
GOOS=windows GOARCH=amd64 build_test_program -o build/windows-amd64/pty.test.exe ./pty
```

It sets `GOTMPDIR` too. That does not matter for `go test -c`, which runs no tests and so keeps no result.

## Programs other than go

Other programs can be run through testroom too, such as the checks of a part that is written in TypeScript:

```sh
(cd web && exec ../build/testroom npm run build --silent)
(cd web && exec ../build/testroom npx vitest run)
```

- Such a program waits for memory as tests do, ends completely when the script is stopped, and gives its exit code to the script.
- testroom may end it when memory runs short, and start it again. So use it for a program that ends by itself, reads no input, and can be ended at any moment and run again from the start. A server, a watch mode or a program that publishes something is not for testroom.
- What it prints comes when it has ended, on standard output, errors too.
- `-timeout 5m` in front of the program ends it after that time, without the wait for memory. It has no limit otherwise.
- Its temporary folder is removed when it failed too.
- When something ends testroom itself with SIGKILL, only the program's first process ends with it. The next testroom with the same folder for temporary files, of whatever project, ends the others and says how many they were.
- testroom remembers how much memory the program and all that it started held together, for each command line and folder. Every copy of the project shares that figure, since the folder counts from the `go.mod` above it. `programs` and `log` show the command line, so leave passwords out of it.

## Subshells

In a subshell, write `exec` and give each command a subshell of its own, for go commands too: `(cd tools && exec ../build/testroom go build ./...)`. testroom sees that the script has ended only when the script itself started it. A subshell in between goes on without the script. bash and dash often leave it out by themselves, but not when another command follows in it.

## Cached results

An unchanged package is `(cached)` only when all that `go test` noted about its tests is the same as before. testroom sees to the folder that go builds in, the text after `-exec` and the time of `.git`. The script has to see to the rest:

- Do not set `TMPDIR` or `GOTMPDIR` to a new folder in each run. Both count for every test that uses a temporary folder.
- Write `git --no-optional-locks status`, or `export GIT_OPTIONAL_LOCKS=0` at the top. A plain `git status` changes the time of `.git`, and every test that lists the project's top folder then runs again, `uitest.CheckApp` among them. So do `go build` and `go list` without testroom.
- When a script runs the same tests twice with another environment variable, write the `-run` pattern differently in one of them, such as in brackets. Go keeps one list of what the tests read for each command line, so the two would replace each other's.

To find out why a package runs again, start both runs with `GODEBUG=gocachetest=1`, or with `GODEBUG=gocachehash=1` to see each value.

## Other ways to start tests

A script that calls `go test -exec "'$PWD/build/testroom' -timeout 20m"` itself still works, with `-timeout 3h` for `go test`, which counts the wait. It then has to do the above for the go commands itself.

When a project starts its test programs with a runner of its own instead of `go test`, the runner puts each on the same list with `cmd/testroom/testlist`, whose package comment shows how. Without that, the runner and the testrooms each give out the same free memory.
