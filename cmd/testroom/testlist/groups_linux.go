package testlist

import (
	"bytes"
	"io/fs"
	"math"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// limit is the memory of the machine, or the limit of a memory group this program is in.
type limit struct {
	// group is the path of the group, "" for the machine.
	group string
	read  func() reading
	// files are what read reads. They stay open until close.
	files []*readAgain
}

func (l limit) close() {
	for _, file := range l.files {
		file.close()
	}
}

// limits are what limits this program's memory, the innermost group first and the machine
// last. There are none where the machine's memory cannot be read. proc and cgroups are
// /proc and /sys/fs/cgroup.
func limits(proc, cgroups string) []limit {
	memory, pressure := open(proc+"/meminfo"), open(proc+"/pressure/memory")
	machine := limit{files: []*readAgain{memory, pressure}, read: func() reading {
		kb, ok := memory.value("MemAvailable:")
		if !ok {
			return reading{room: math.MaxInt64}
		}
		percent, waited := pressure.stalled()
		return reading{room: kb * 1024, pressure: percent, waited: waited}
	}}
	if _, ok := memory.value("MemAvailable:"); !ok {
		machine.close()
		return nil
	}
	group, found := ownGroup(proc, cgroups)
	if !found {
		return []limit{machine}
	}
	var all []limit
	for ; ; group = path.Dir(group) {
		if l, ok := groupLimit(cgroups, group); ok {
			all = append(all, l)
		}
		if group == "/" {
			return append(all, machine)
		}
	}
}

// groupLimit reads what the limits of a memory group leave it, and reports false for a
// group without one. Above memory.high the kernel holds the group's processes back, and at
// memory.max it ends one. What the group keeps of files' contents counts as room, since
// the kernel drops that first; files in a folder in memory (shmem) stay, and are in
// neither figure.
func groupLimit(cgroups, group string) (limit, bool) {
	folder := filepath.Join(cgroups, group)
	high, highest := open(folder+"/memory.high"), open(folder+"/memory.max")
	allowed := func() int64 { return min(high.number(), highest.number()) }
	if allowed() == math.MaxInt64 {
		high.close()
		highest.close()
		return limit{}, false
	}
	current, stat, pressure := open(folder+"/memory.current"), open(folder+"/memory.stat"), open(folder+"/memory.pressure")
	read := func() reading {
		used := current.number()
		if used == math.MaxInt64 {
			return reading{room: math.MaxInt64}
		}
		inactive, _ := stat.value("inactive_file")
		active, _ := stat.value("active_file")
		percent, waited := pressure.stalled()
		return reading{room: allowed() - used + inactive + active, pressure: percent, waited: waited}
	}
	return limit{group: group, read: read, files: []*readAgain{high, highest, current, stat, pressure}}, true
}

// lastFound is the group that ownGroup found last, below cgroups. The lock is held while
// it looks, so that entries made at once wait for one search rather than all make it.
var lastFound struct {
	sync.Mutex
	cgroups, group string
}

// ownGroup is the path of the memory group this program is in, below cgroups. A search
// can go through a hundred groups and more, so a program makes it once, and again only
// when the group it found no longer lists the program.
func ownGroup(proc, cgroups string) (string, bool) {
	lastFound.Lock()
	defer lastFound.Unlock()
	if lastFound.cgroups == cgroups && lists(filepath.Join(cgroups, lastFound.group), os.Getpid()) {
		return lastFound.group, true
	}
	group, found := searchGroup(proc, cgroups)
	if found {
		lastFound.cgroups, lastFound.group = cgroups, group
	}
	return group, found
}

// searchGroup looks for the memory group this program is in. In a sandbox,
// /proc/self/cgroup gives a path that starts at the sandbox's own group, while
// /sys/fs/cgroup can still have the groups of the whole machine; the group is then the
// one that lists this program.
func searchGroup(proc, cgroups string) (string, bool) {
	data, _ := os.ReadFile(proc + "/self/cgroup")
	for line := range strings.Lines(string(data)) {
		if group, ok := strings.CutPrefix(line, "0::"); ok {
			group = path.Clean("/" + strings.TrimSpace(group))
			if lists(filepath.Join(cgroups, group), os.Getpid()) {
				return group, true
			}
		}
	}
	found := ""
	_ = filepath.WalkDir(cgroups, func(folder string, entry fs.DirEntry, err error) error {
		if err != nil || !entry.IsDir() {
			return nil
		}
		if lists(folder, os.Getpid()) {
			found = folder
			return filepath.SkipAll
		}
		return nil
	})
	if found == "" {
		return "", false
	}
	group, err := filepath.Rel(cgroups, found)
	return path.Clean("/" + group), err == nil
}

// lists reports whether a process is in a group itself. A group lists a process of
// another sandbox as 0.
func lists(folder string, pid int) bool {
	data, _ := os.ReadFile(folder + "/cgroup.procs")
	for line := range strings.Lines(string(data)) {
		if strings.TrimSpace(line) == strconv.Itoa(pid) {
			return true
		}
	}
	return false
}

// readAgain is a file of the kernel's that is read again and again, nil when there is
// none. It stays open, and reading it takes no memory (Entry.Look says why).
type readAgain struct {
	file *os.File
	buf  []byte
}

func open(name string) *readAgain {
	file, err := os.Open(name)
	if err != nil {
		return nil
	}
	return &readAgain{file: file, buf: make([]byte, 16<<10)}
}

func (r *readAgain) close() {
	if r != nil {
		r.file.Close()
	}
}

// text is what the file says now, until it is read again.
func (r *readAgain) text() []byte {
	if r == nil {
		return nil
	}
	return r.buf[:readAt(r.file, r.buf)]
}

// readAt reads a file from its start in one call, and returns how much there was.
func readAt(file *os.File, buf []byte) int {
	n, _ := syscall.Pread(int(file.Fd()), buf, 0)
	return max(0, n)
}

// number is the one number in the file, and math.MaxInt64 for "max" or no number.
func (r *readAgain) number() int64 {
	if n, ok := number(r.text()); ok {
		return n
	}
	return math.MaxInt64
}

// value is the number after a name at the start of a line.
func (r *readAgain) value(name string) (int64, bool) {
	for text := r.text(); len(text) > 0; {
		line := text
		if end := bytes.IndexByte(text, '\n'); end >= 0 {
			line, text = text[:end], text[end+1:]
		} else {
			text = nil
		}
		if len(line) > len(name) && string(line[:len(name)]) == name && line[len(name)] == ' ' {
			return number(line[len(name):])
		}
	}
	return 0, false
}

// stalled reads the "full" line of a pressure file, such as "full avg10=1.81 avg60=0.32
// avg300=0.08 total=233049": the percentage for the last ten seconds, and the total, in
// microseconds.
func (r *readAgain) stalled() (percent float64, total time.Duration) {
	text := r.text()
	after := func(name string) int64 {
		at := bytes.Index(text, []byte(name))
		if at < 0 {
			return 0
		}
		text = text[at+len(name):]
		n, _ := number(text)
		return n
	}
	percent = float64(after("full avg10="))
	return percent, time.Duration(after("total=")) * time.Microsecond
}

// number is the number a text starts with, after any spaces. Unlike strconv's functions
// it takes no memory.
func number(text []byte) (n int64, ok bool) {
	for len(text) > 0 && text[0] == ' ' {
		text = text[1:]
	}
	for _, c := range text {
		if c < '0' || c > '9' {
			break
		}
		n, ok = 10*n+int64(c-'0'), true
	}
	return n, ok
}
