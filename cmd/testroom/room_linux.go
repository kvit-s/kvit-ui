package main

import (
	"bytes"
	"errors"
	"fmt"
	"hash/fnv"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"github.com/kvit-s/kvit-ui/cmd/testroom/testlist"
)

// unknownNeeds is what the tests of a package, or another program, are taken to need the
// first time. The largest packages of Kvit's apps held 0.8 to 1.4 GB, and too low a figure
// starts so many that memory runs short.
const unknownNeeds = 1000 << 20

// room is the memory for one test program.
type room struct {
	entry entry
	// needs is the most memory the package's tests held, peak the file that keeps it, and
	// whole says that this run has all of them. Of another program nobody knows whether it
	// has as much to do in every run.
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
	Most() int64
	WasShort(now time.Time) bool
	NeedsAtLeast(bytes int64)
	Close()
}

func openMemory(folder string, args []string) (memory, error) {
	r := newRoom(folder, args)
	on, err := testlist.Join(folder, testlist.Tests{Name: nameOf(args), Needs: r.needs, Stays: printsAsItGoes(args)})
	if on == nil {
		return nil, err
	}
	r.entry = on
	return r, nil
}

// newRoom is a room that is not on the list yet.
func newRoom(folder string, args []string) *room {
	r := &room{needs: unknownNeeds, peak: filepath.Join(folder, peakFile(nameOf(args))), whole: isTests(args) && wholePackage(args)}
	if peak := r.remembered(); peak > 0 {
		r.needs = peak
	}
	return r
}

// peakFile is the name of the file that keeps the most memory a program held. A command line
// can be longer than the name of a file may be, so a long one ends in a checksum.
func peakFile(name string) string {
	const longest = 200
	file := "peak-" + url.PathEscape(name)
	if len(file) <= longest {
		return file
	}
	sum := fnv.New32a()
	_, _ = io.WriteString(sum, name)
	return fmt.Sprintf("%s-%08x", file[:longest], sum.Sum32())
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
			return stoppedWaiting{s}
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

// ended remembers the most the program held. Linux says exactly what the largest process
// held, and the looks, twice a second, what all of them held together.
//
// What a package's whole tests held when they passed is what they need, also when that is
// less than before. Some of them say only that the package needs at least that, but a
// project may always run a large package in parts. So each part that passes and held less
// brings the figure down by a tenth, and so does another program, which may have found most
// of its work done. A program that failed may have ended early, and only brings it up.
func (r *room) ended(state *os.ProcessState, passed bool) {
	usage, ok := state.SysUsage().(*syscall.Rusage)
	if !ok {
		return
	}
	peak, before := max(usage.Maxrss*1024, r.entry.Most()), r.remembered()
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

// endStarted ends what the tests started, for tests that testroom or a signal ended, and
// returns once it has ended: a program that goes on, as headless Chrome does for a moment,
// would make the tests' folder again after testroom removed it. Most of it has come to
// testroom (adoptOrphans). The tests may have ended before testroom asked for it, as Ctrl+C
// reaches both at once, and the rest is found by what it shows (startedWith).
func endStarted(mark, folder string) {
	defer adoptOrphans(false)
	endAll(func() []int { return append(children(), startedWith(mark, folder)...) })
}

// endMarked ends the processes that have a mark in their environment, for those of a testroom
// that was killed, and returns how many it ended. One of those may have started this testroom,
// which then ends once that one has (stopSignals).
func endMarked(mark string) int {
	return endAll(func() []int { return startedWith(mark, "") })
}

// endAll ends processes until there are no more of them, or for two seconds, and returns how
// many it ended.
func endAll(find func() []int) int {
	ended := map[int]bool{}
	for range 100 {
		left := find()
		if len(left) == 0 {
			break
		}
		for _, pid := range left {
			if syscall.Kill(pid, syscall.SIGKILL) == nil {
				ended[pid] = true
			}
			_, _ = syscall.Wait4(pid, nil, syscall.WNOHANG, nil)
		}
		time.Sleep(20 * time.Millisecond)
	}
	return len(ended)
}

// hasMark reports whether an environment has a mark among its marks. None has an empty one.
func hasMark(environment []byte, mark string) bool {
	for variable := range bytes.SplitSeq(environment, []byte{0}) {
		if marks, ok := bytes.CutPrefix(variable, []byte(markVariable+"=")); ok && slices.Contains(strings.Fields(string(marks)), mark) {
			return true
		}
	}
	return false
}

// markAttribute is the extended attribute in which a folder for temporary files has the mark
// of the programs that use it. The tests do not see it when they list the folder. Where the
// file system has no such attributes, nothing is known of what a killed testroom left.
const markAttribute = "user.testroom.mark"

func putMark(folder, mark string) { _ = syscall.Setxattr(folder, markAttribute, []byte(mark), 0) }

// markOn is the mark on a folder, "" for none.
func markOn(folder string) string {
	var buf [64]byte
	n, _ := syscall.Getxattr(folder, markAttribute, buf[:])
	return string(buf[:max(0, n)])
}

// startedWith are the processes other than testroom that have a mark in their environment,
// which testroom gave the tests, or that use the tests' folder, "" for none. Chrome writes
// over the memory that its environment is read from, so only the folder tells it.
func startedWith(mark, folder string) []int {
	var found []int
	processes, _ := filepath.Glob("/proc/[0-9]*")
	for _, process := range processes {
		pid, _ := strconv.Atoi(filepath.Base(process))
		environment, _ := os.ReadFile(process + "/environ")
		if pid != os.Getpid() && hasMark(environment, mark) || uses(pid, folder) {
			found = append(found, pid)
		}
	}
	return found
}

// uses reports whether a process names something in a folder in its command line, works in
// the folder or has a file open there. It has to be in testroom's session, as what the tests
// start is, unless it began one of its own: somebody may look at the files from another
// terminal. testroom has the folder open itself.
func uses(pid int, folder string) bool {
	if folder == "" || pid == os.Getpid() || session(pid) != session(0) {
		return false
	}
	process := "/proc/" + strconv.Itoa(pid)
	if line, _ := os.ReadFile(process + "/cmdline"); bytes.Contains(line, []byte(folder+"/")) {
		return true
	}
	links, _ := filepath.Glob(process + "/fd/*")
	return slices.ContainsFunc(append(links, process+"/cwd"), func(link string) bool {
		to, _ := os.Readlink(link)
		return to == folder || strings.HasPrefix(to, folder+"/")
	})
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
	own := session(0)
	return own != uintptr(os.Getpid()) && session(parent) != own
}

// session is the session a process is in, testroom's own for 0.
func session(pid int) uintptr {
	id, _, _ := syscall.RawSyscall(syscall.SYS_GETSID, uintptr(pid), 0, 0)
	return id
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
