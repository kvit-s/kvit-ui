package main

import (
	"errors"
	"fmt"
	"hash/fnv"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"time"
)

const (
	// wholeLimit is the -timeout go test gets, which the wait for memory counts toward.
	wholeLimit = 3 * time.Hour
	// usualLimit is the tests' own limit when none is given, the same as go test's.
	usualLimit = 10 * time.Minute
)

// goEndsWithin is how long after a signal the go command may take to end by itself, and the
// programs it started as long again. The testrooms among those need killAfter for their
// tests, and a moment to remove their files.
var goEndsWithin = 5 * time.Second

// goCommand is a go command that testroom runs, such as go test or go vet.
type goCommand struct {
	// args are its command line, from "go" on, and limit the time limit of each package's
	// tests.
	args  []string
	limit time.Duration
	stop  chan os.Signal
	notes io.Writer
}

// run runs the go command to its end. stopped is the signal that ended it before, nil when
// none did. By then what the go command built is removed, and on Linux all it started has
// ended. On macOS its testrooms end their tests soon after (stopSignals).
func (g *goCommand) run() (code int, stopped os.Signal) {
	self, err := os.Executable()
	if err != nil {
		return g.fail(err), nil
	}
	goProgram, builds, project, err := goSettings()
	if err != nil {
		if s := g.lastSignal(); s != nil {
			return signalCode(s), s
		}
		return g.fail(err), nil
	}
	if ended := removeKilled(builds); ended > 0 {
		fmt.Fprintf(g.notes, "testroom: %s\n", endedKilled(ended))
	}
	args := throughTestroom(g.args, self, g.limit)
	cmd := exec.Command(goProgram, args[1:]...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	// go build and go list ask git for the version, and git status then writes a lock file
	// in .git. That changes the time of .git, and with it the result of each test that
	// lists the project's top folder.
	cmd.Env = append(os.Environ(), "GIT_OPTIONAL_LOCKS=0")
	if folder := openBuildFolder(builds, project); folder != nil {
		defer folder.leave()
		cmd.Env = append(cmd.Env, "GOTMPDIR="+folder.path)
	}
	cmd.SysProcAttr = attributes()

	// On Linux the go command ends when the thread that started it does (attributes).
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := cmd.Start(); err != nil {
		return g.fail(err), nil
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	var kill <-chan time.Time
	for running := true; running; {
		select {
		case <-done:
			running = false
		case s := <-g.stop:
			if stopped == nil {
				stopped, kill = s, time.After(goEndsWithin)
				adoptOrphans(true)
			}
			// SIGTERM ends the go command at once. After SIGINT it would wait for the tests.
			// SIGQUIT is for finding out what they are doing, which it then prints.
			if s != syscall.SIGQUIT {
				s = syscall.SIGTERM
			}
			_ = cmd.Process.Signal(s)
		case <-kill:
			_ = cmd.Process.Kill()
		}
	}
	if stopped == nil {
		stopped = g.lastSignal()
	}
	if stopped != nil {
		endLeftovers(time.Now().Add(goEndsWithin))
		return signalCode(stopped), stopped
	}
	if s := endedBy(cmd.ProcessState); s != 0 {
		_ = g.fail(fmt.Errorf("the go command was ended by a signal: %v", s))
		return signalCode(s), nil
	}
	return cmd.ProcessState.ExitCode(), nil
}

// lastSignal is the signal that came as a go command ended, nil for none. Ctrl+C reaches both
// at once, or comes when the go command is done, and a script would go on if testroom kept
// it to itself. A later one ends testroom.
func (g *goCommand) lastSignal() os.Signal {
	signal.Stop(g.stop)
	select {
	case s := <-g.stop:
		return s
	default:
		return nil
	}
}

func (g *goCommand) fail(err error) (code int) {
	fmt.Fprintf(g.notes, "testroom: %v\n", err)
	return 1
}

// goSettings are the go program that the project's go.mod asks for, the folder that it makes
// its build folder in, which can be set in go's own settings file too, and the path of the
// go.mod. The go on the path may be an earlier one that starts the right one in its place,
// and Linux then no longer ends that with testroom (attributes).
func goSettings() (program, builds, project string, err error) {
	said, err := exec.Command("go", "env", "GOROOT", "GOTMPDIR", "GOMOD").Output()
	if err != nil {
		return "", "", "", fmt.Errorf("go env: %w", err)
	}
	lines := strings.Split(strings.ReplaceAll(string(said), "\r", ""), "\n")
	if len(lines) < 3 {
		return "", "", "", fmt.Errorf("go env said %q", said)
	}
	program, builds, project = filepath.Join(lines[0], "bin", "go"), lines[1], lines[2]
	if _, err := exec.LookPath(program); err != nil {
		program = "go"
	}
	if builds == "" {
		builds = os.TempDir()
	}
	return program, builds, project, nil
}

// throughTestroom is a go command line that starts test programs through testroom, when it
// is one of go test. The text after -exec is part of what go test keeps a result under, so
// it is the same in every run.
func throughTestroom(args []string, testroom string, limit time.Duration) []string {
	if len(args) < 2 || args[1] != "test" {
		return args
	}
	if limit <= 0 {
		limit = usualLimit
	}
	return slices.Insert(slices.Clone(args), 2, "-timeout", wholeLimit.String(), "-exec", fmt.Sprintf("'%s' -timeout %s", testroom, limit))
}

// buildFolderName is how the names begin of the folders that testroom has go commands build
// in.
const buildFolderName = "testroom-"

// buildFolder is the folder that the go commands of a project build in, each in a folder of
// its own there. testroom can empty it however they end. go test keeps the results of tests
// that ask for a temporary folder under the value of GOTMPDIR, so the name is the same in
// every run, and runs that go on at once share the folder. The last of them empties it.
type buildFolder struct {
	path string
	lock *os.File
}

// openBuildFolder is a project's build folder, without what killed runs left there. It is
// nil where folders cannot be locked, and the go command then builds where it would without
// testroom.
func openBuildFolder(in, project string) *buildFolder {
	name := fnv.New32a()
	_, _ = io.WriteString(name, project)
	path := filepath.Join(in, fmt.Sprintf("%s%08x", buildFolderName, name.Sum32()))
	if err := os.Mkdir(path, 0o700); err != nil && !errors.Is(err, os.ErrExist) {
		return nil
	}
	lock := openOwn(path)
	if lock == nil {
		return nil
	}
	f := &buildFolder{path: path, lock: lock}
	f.emptyIfAlone()
	lockShared(lock)
	return f
}

func (f *buildFolder) emptyIfAlone() {
	if !lockAlone(f.lock) {
		return
	}
	left, _ := os.ReadDir(f.path)
	for _, entry := range left {
		_ = os.RemoveAll(filepath.Join(f.path, entry.Name()))
	}
}

// leave says that the go command has ended. The folder itself stays, since another testroom
// may be about to lock it.
func (f *buildFolder) leave() {
	f.emptyIfAlone()
	f.lock.Close()
}

// testsFilesIn is the folder for the tests' temporary files: the one go builds in, or the
// one above when that is testroom's own, which is emptied after the run, while what failed
// tests left stays.
func testsFilesIn() string {
	folder := os.Getenv("GOTMPDIR")
	switch {
	case folder == "":
		return os.TempDir()
	case strings.HasPrefix(filepath.Base(folder), buildFolderName):
		return filepath.Dir(folder)
	}
	return folder
}
