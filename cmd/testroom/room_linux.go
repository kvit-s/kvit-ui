package main

import (
	"bytes"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"github.com/kvit-s/kvit-ui/cmd/testroom/testlist"
)

// unknownNeeds is what the tests of a package are taken to need the first time. The largest
// packages of Kvit's apps held 0.8 to 1.4 GB, and too low a figure starts so many that
// memory runs short.
const unknownNeeds = 1000 << 20

// room is the memory for one test program.
type room struct {
	entry entry
	// needs is the most memory the package's tests held, peak the file that keeps it, and
	// whole says that this run has all of them.
	needs int64
	peak  string
	whole bool
	// process is Linux's handle of the test program, which can be waited for with a time
	// limit.
	process pollFd
}

// entry is the test program's place on the list of all that run or wait on the machine: a
// testlist.Entry, or a made-up one in the tests.
type entry interface {
	TryStart(now time.Time) bool
	Follow(pid int)
	Look(now time.Time) (giveBack bool)
	WasShort(now time.Time) bool
	NeedsAtLeast(bytes int64)
	Close()
}

func openMemory(folder string, args []string) (memory, error) {
	r := newRoom(folder, args)
	on, err := testlist.Join(folder, testlist.Tests{Name: testsName(args[0]), Needs: r.needs, Stays: printsAsItGoes(args)})
	if on == nil {
		return nil, err
	}
	r.entry = on
	return r, nil
}

// newRoom is a room that is not on the list yet.
func newRoom(folder string, args []string) *room {
	r := &room{needs: unknownNeeds, peak: filepath.Join(folder, "peak-"+url.PathEscape(testsName(args[0]))), whole: wholePackage(args)}
	if peak := r.remembered(); peak > 0 {
		r.needs = peak
	}
	return r
}

func (r *room) enter(stop <-chan os.Signal, until time.Time) error {
	began := time.Now()
	for {
		now := time.Now()
		if r.entry.TryStart(now) {
			return nil
		}
		if !until.IsZero() && now.After(until) {
			return fmt.Errorf("the tests waited %s for memory, which is all the time go test gives them; give it a longer -timeout", short(now.Sub(began)))
		}
		select {
		case s := <-stop:
			return fmt.Errorf("the tests were still waiting for memory when testroom was ended by a signal: %v", s)
		case <-time.After(testlist.LookEvery):
		}
	}
}

// watch looks at the memory every so often until the test program ends, and ends it when it
// has to give its memory back. It stays on one thread and takes no memory in between, for
// the reason that testlist.Entry's Look gives.
func (r *room) watch(process *os.Process) (gaveBack bool) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := r.follow(process); err != nil {
		return false
	}
	defer func() { _ = syscall.Close(int(r.process.fd)) }()
	for !r.process.ready(testlist.LookEvery) {
		if r.entry.Look(time.Now()) {
			// What the tests started comes to testroom when they end (endLeftovers).
			adoptOrphans(true)
			r.process.kill()
			return true
		}
	}
	return false
}

// follow opens the handle of the test program, and says which process it is.
func (r *room) follow(process *os.Process) error {
	r.process.fd = -1
	failed := process.WithHandle(func(handle uintptr) {
		if fd, err := syscall.Dup(int(handle)); err == nil {
			syscall.CloseOnExec(fd)
			r.process.fd = int32(fd)
		}
	})
	if failed == nil && r.process.fd < 0 {
		failed = errors.New("no handle of the test program")
	}
	r.entry.Follow(process.Pid)
	return failed
}

func (r *room) wasShort(now time.Time) bool { return r.entry.WasShort(now) }

// ended remembers the most the test program held. What a package's whole tests held when
// they passed is what they need, also when that is less than before. Some of them say only
// that the package needs at least that, but a project may always run a large package in
// parts. So each part that passes and held less brings the figure down by a tenth. Tests
// that failed may have ended early, and only bring it up.
func (r *room) ended(state *os.ProcessState, passed bool) {
	usage, ok := state.SysUsage().(*syscall.Rusage)
	if !ok {
		return
	}
	peak, before := usage.Maxrss*1024, r.remembered()
	r.entry.NeedsAtLeast(peak)
	switch {
	case passed && r.whole:
	case passed:
		peak = max(peak, before-before/10)
	default:
		peak = max(peak, before)
	}
	if peak != before {
		r.remember(peak)
	}
}

// remembered is the most memory the package's tests held, 0 when nothing is known.
func (r *room) remembered() int64 {
	data, _ := os.ReadFile(r.peak)
	peak, _ := strconv.ParseInt(strings.TrimSpace(string(data)), 10, 64)
	return peak
}

// remember writes a file of another name first, so that nobody reads half of one.
func (r *room) remember(peak int64) {
	file, err := os.CreateTemp(filepath.Dir(r.peak), "new-*")
	if err != nil {
		return
	}
	_, err = fmt.Fprintln(file, peak)
	if errors.Join(err, file.Close()) != nil || os.Rename(file.Name(), r.peak) != nil {
		_ = os.Remove(file.Name())
	}
}

func (r *room) close() { r.entry.Close() }

// pollFd is what ppoll(2) waits for: here the handle of a process, which is ready once
// the process has ended.
type pollFd struct {
	fd              int32
	events, revents int16
}

// ready waits until the process has ended, or for that long.
func (p *pollFd) ready(within time.Duration) bool {
	const in = 1 // POLLIN
	p.events, p.revents = in, 0
	wait := syscall.NsecToTimespec(within.Nanoseconds())
	n, _, _ := syscall.Syscall6(syscall.SYS_PPOLL, uintptr(unsafe.Pointer(p)), 1, uintptr(unsafe.Pointer(&wait)), 0, 0, 0)
	return n == 1
}

// kill ends the process at once.
func (p *pollFd) kill() {
	const sendSignal = 424 // pidfd_send_signal(2), the same on every processor
	_, _, _ = syscall.Syscall6(sendSignal, uintptr(p.fd), uintptr(syscall.SIGKILL), 0, 0, 0, 0)
}

// attributes are what the test program is started with: it ends when testroom is ended by
// a signal that testroom cannot pass on.
func attributes() *syscall.SysProcAttr { return &syscall.SysProcAttr{Pdeathsig: syscall.SIGKILL} }

func (r *room) endLeftovers() { endLeftovers(time.Now()) }

// endMarked ends the programs that have a mark in their environment: all that the tests
// started, since testroom gave it to them. It is for tests that a signal ended, which may
// have come to them before testroom could ask for what they started (adoptOrphans).
func endMarked(mark string) {
	for range 100 {
		left := false
		environments, _ := filepath.Glob("/proc/[0-9]*/environ")
		for _, name := range environments {
			data, _ := os.ReadFile(name)
			if pid, _ := strconv.Atoi(filepath.Base(filepath.Dir(name))); bytes.Contains(data, []byte(mark)) {
				left = true
				_ = syscall.Kill(pid, syscall.SIGKILL)
			}
		}
		if !left {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// endLeftovers ends the programs that came to testroom because it asked for them
// (adoptOrphans): those that the test program or the go command had started when testroom
// ended it, which would go on and keep their memory. They are asked to end until a time,
// and ended after it.
func endLeftovers(until time.Time) {
	asked := map[int]bool{}
	for time.Now().Before(until.Add(2 * time.Second)) {
		left := children()
		if len(left) == 0 {
			break
		}
		late := !time.Now().Before(until)
		for _, pid := range left {
			if late {
				_ = syscall.Kill(pid, syscall.SIGKILL)
			} else if !asked[pid] {
				_ = syscall.Kill(pid, syscall.SIGTERM)
				asked[pid] = true
			}
			_, _ = syscall.Wait4(pid, nil, syscall.WNOHANG, nil)
		}
		time.Sleep(20 * time.Millisecond)
	}
	adoptOrphans(false)
}

// adoptOrphans has Linux give testroom the programs whose parent has ended, among those it
// started and those they did (prctl(2), PR_SET_CHILD_SUBREAPER). testroom asks only once it
// ends them, so that during the tests such a program is given to the process it would be
// given to without testroom.
func adoptOrphans(adopt bool) {
	const setChildSubreaper = 36
	on := uintptr(0)
	if adopt {
		on = 1
	}
	_, _, _ = syscall.RawSyscall(syscall.SYS_PRCTL, setChildSubreaper, on, 0)
}

// tookOver reports whether testroom's parent is not the program that started it, but the one
// Linux gave testroom to when that ended before testroom could ask for its number. A
// process is in the session of the one that started it, unless it began one of its own.
func tookOver(parent int) bool {
	session := func(pid int) uintptr {
		id, _, _ := syscall.RawSyscall(syscall.SYS_GETSID, uintptr(pid), 0, 0)
		return id
	}
	own := session(0)
	return own != uintptr(os.Getpid()) && session(parent) != own
}

// ignoresHangup reports whether a process ignores SIGHUP, the lowest bit of its SigIgn.
func ignoresHangup(pid int) bool {
	status, _ := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/status")
	_, ignored, _ := strings.Cut(string(status), "SigIgn:")
	ignored, _, _ = strings.Cut(ignored, "\n")
	signals, _ := strconv.ParseUint(strings.TrimSpace(ignored), 16, 64)
	return signals&1 != 0
}

// children are the processes this one has started or been given that have not been waited
// for, as Linux lists them for each of its threads.
func children() []int {
	var all []int
	lists, _ := filepath.Glob("/proc/self/task/*/children")
	for _, list := range lists {
		data, _ := os.ReadFile(list)
		for _, field := range strings.Fields(string(data)) {
			if pid, err := strconv.Atoi(field); err == nil {
				all = append(all, pid)
			}
		}
	}
	return all
}
