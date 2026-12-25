# The functions with which a bash script builds testroom and then builds programs through it.
# kvit-ui's build.sh loads this file, and so do the scripts of other projects, each from the
# kvit-ui that its go.mod names (CLAUDE.md, "Another project uses it"). They call the
# functions from the project's top folder.
#
# go works in folders in build/ whose names start with a dot, since the searches of go build
# ./..., go vet ./... and go list ./... pass over those. In a folder with another name, such
# a search beside the build now and then finds a folder that is gone a moment later, and the
# command fails.

# build_testroom builds build/testroom from the kvit-ui that go.mod names at that moment, so
# a script that moves go.mod to another kvit-ui calls it again. When it is stopped, it leaves
# no files in /tmp and no unfinished folder in build/.
#
# The testroom of the last run builds the new one. When that is stopped, it ends go and
# removes its files. Its errors are kept off the screen, because the second command follows
# when it fails, and prints what is wrong with the code.
#
# In the second command go builds testroom alone: there is none yet, as in a new copy of the
# project, or it does not work. go ends at once with Ctrl+C and leaves its folder behind, so
# it gets one in build/, and the trap removes that:
#
#   - The trap is set before the folder is made, and a further Ctrl+C does not stop rm.
#   - When the terminal is closed, bash does not always run the trap. So this build ignores
#     that signal and goes on to its end, which takes some seconds. It also goes on when the
#     script is ended alone.
#   - The round brackets keep the traps to this command, away from those of the script.
#   - SIGKILL still leaves the folder, and Ctrl+C in the instant it is made can leave it
#     empty.
#
# [ -s … ] and rm -f are for a run that was stopped while go copied the new testroom into
# place, as it does when /tmp is on another disk than the project. That leaves half a file or
# an empty one. go would take half a file for up to date and not build it again. The shell
# runs an empty one as a script without commands, so every later command, go test too, would
# seem to succeed without doing anything.
#
# -buildvcs=false is for kvit-ui itself, where go would ask git for the version, and git
# status then changes the time of .git. In another project it makes no difference.
build_testroom() {
    local package=github.com/kvit-s/kvit-ui/cmd/testroom
    [ -s build/testroom ] && build/testroom go build -buildvcs=false -o build/testroom $package 2>/dev/null || (
        trap '' HUP
        tmp=$PWD/build/.new.$$
        trap 'trap "" INT TERM; rm -rf "$tmp"' EXIT
        rm -f build/testroom
        mkdir -p "$tmp"
        GOTMPDIR=$tmp go build -buildvcs=false -o build/testroom $package
    )
}

# build_program is go build for a program, such as build_program -o build/app ./cmd/app, and
# needs build_testroom first. go works on the program in build/.go rather than in /tmp, which
# can be on another disk. From there it would copy the finished file, and take the half that a
# stop leaves for up to date in every later run. Within one disk it renames the file. So a
# program for a folder on another disk is built in build/ too, and the script then copies it.
#
# The folder is made each time, because go fails when it is missing. It stays afterwards, with
# an empty folder of testroom's in it.
build_program() {
    mkdir -p build/.go
    GOTMPDIR=$PWD/build/.go build/testroom go build "$@"
}

# build_test_program is go test -c, which builds the tests of a package into a program and
# does not run them, such as build_test_program -o build/pty.test ./pty. With GOOS=windows
# GOARCH=amd64 in front, the program is for Windows. It works as build_program does, and for
# the same reasons. Setting GOTMPDIR is wrong for go test, which keeps the tests' results
# under it, but go test -c runs no tests and keeps no result.
build_test_program() {
    mkdir -p build/.go
    GOTMPDIR=$PWD/build/.go build/testroom go test -c "$@"
}
