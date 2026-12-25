#!/usr/bin/env bash
# Builds kvit-ui: every package, and the gallery into build/.
#
#   ./build.sh               build
#   ./build.sh --test        also check formatting, run go vet and the headless tests
#   ./build.sh --cross       also build the gallery for windows/amd64, darwin/arm64,
#                            darwin/amd64 and linux/amd64 into build/<os>-<arch>/
#   ./build.sh --win         build and start the Windows gallery from WSL
#   ./build.sh --win-smoke   the same, but it closes itself after 6 s; prints when it
#                            drew its first frame and how much memory Windows gave it
#   ./build.sh --shots       write the gallery's screenshot set into build/shots, and
#                            the pictures comparing the looks into build/shots/looks
#   ./build.sh --publish     redraw the gallery shown on GitHub, docs/gallery: its
#                            pictures and its README.md
#   ./build.sh --run         start the gallery here (needs a display)
#
# Everything builds with cgo off. KVIT_WIN_DIR overrides where Windows builds go
# (default build/windows-amd64 for --win and --win-smoke).
set -euo pipefail
cd "$(dirname "$0")"
export CGO_ENABLED=0
test=0 cross=0 win=0 smoke=0 run=0 shots=0 publish=0
for a in "$@"; do
    case $a in
        --test) test=1 ;;
        --cross) cross=1 ;;
        --win) win=1 ;;
        --win-smoke) win=1 smoke=1 ;;
        --shots) shots=1 ;;
        --publish) publish=1 ;;
        --run) run=1 ;;
        -h|--help) sed -n '2,18p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
        *) echo "unknown option: $a" >&2; exit 2 ;;
    esac
done

mkdir -p build
# testroom runs the go commands below. When this script is stopped, it ends them with all
# they started and removes their files. It also keeps git status, which they run for the
# version, from changing .git: tests that list this folder would run again.
# The testroom of the last run builds the new one, so that a stop during this line leaves
# nothing either. go builds it alone when there is none yet, or when that one does not work,
# and then also says what is wrong with the code. A stop while go copies the file can leave
# half of it, which go would take for up to date, so the old one goes first. An empty one
# would do nothing and report success for every command below. go alone leaves its folder
# behind when it is stopped, so it gets one that the trap removes (CLAUDE.md).
[ -s build/testroom ] && build/testroom go build -buildvcs=false -o build/testroom ./cmd/testroom 2>/dev/null || (
    trap '' HUP
    tmp=$PWD/build/new.$$
    trap 'trap "" INT TERM; rm -rf "$tmp"' EXIT
    rm -f build/testroom
    mkdir -p "$tmp"
    GOTMPDIR=$tmp go build -buildvcs=false -o build/testroom ./cmd/testroom
)

# gallery FILE builds the gallery. go works on it in build/ rather than in /tmp, which can
# be on another disk. From there it would copy the finished file, and take the half that a
# stop leaves for up to date in every later run. Within one disk it renames the file.
gallery() {
    GOTMPDIR=$PWD/build build/testroom go build -o "$1" ./cmd/kvit-ui-gallery
}

build/testroom go build ./...
gallery build/kvit-ui-gallery

if [ $test = 1 ]; then
    # gofmt does not read the ignore line of go.mod, which leaves private/, a
    # folder that is not published, out of ./...
    unformatted=$(find . -path ./private -prune -o -name '*.go' -type f -print0 | xargs -0 gofmt -l)
    if [ -n "$unformatted" ]; then
        echo "not formatted with gofmt:" >&2
        echo "$unformatted" >&2
        exit 1
    fi
    build/testroom go vet ./...
    # testroom starts each package's tests once the memory that all projects' tests
    # share has room for them. The limit is for the tests, without that wait: the
    # gallery's draw every screenshot and take five to eight minutes, longer on a busy
    # machine.
    build/testroom -timeout 25m go test ./...
fi

if [ $cross = 1 ]; then
    for target in windows/amd64 darwin/arm64 darwin/amd64 linux/amd64; do
        os=${target%/*} arch=${target#*/} ext=
        [ "$os" = windows ] && ext=.exe
        GOOS=$os GOARCH=$arch gallery "build/$os-$arch/kvit-ui-gallery$ext"
    done
fi

if [ $win = 1 ]; then
    dest=${KVIT_WIN_DIR:-build/windows-amd64}
    mkdir -p "$dest"
    GOOS=windows GOARCH=amd64 gallery "$dest/kvit-ui-gallery.exe"
    if [ $smoke = 0 ]; then
        "$dest/kvit-ui-gallery.exe" &
        disown
    else
        "$dest/kvit-ui-gallery.exe" --smoke 6s &
        pid=$!
        sleep 3
        # The working set includes pages shared with system libraries (the
        # OpenGL driver among them); the private working set is the column
        # Task Manager shows as memory.
        powershell.exe -NoProfile -Command '
            $p = Get-Process kvit-ui-gallery
            $c = (Get-Counter "\Process(kvit-ui-gallery)\Working Set - Private").CounterSamples[0].CookedValue
            "Windows memory: working set {0:N0} MB, private working set {1:N0} MB, private bytes {2:N0} MB" -f ($p.WorkingSet64 / 1MB), ($c / 1MB), ($p.PrivateMemorySize64 / 1MB)' | tr -d '\r'
        wait $pid
    fi
fi

if [ $shots = 1 ]; then
    rm -rf build/shots
    build/kvit-ui-gallery --shots build/shots
    build/kvit-ui-gallery --looks build/shots/looks
fi

if [ $publish = 1 ]; then
    build/kvit-ui-gallery --publish docs/gallery
fi

if [ $run = 1 ]; then
    build/kvit-ui-gallery
fi
