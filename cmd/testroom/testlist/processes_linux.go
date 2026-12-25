package testlist

import (
	"os"
	"slices"
	"strconv"
	"strings"
)

// processes are a running program and all that it started. For the tests of a Go package
// the program itself is nearly everything, but npm starts a shell, which starts node, which
// starts one process per processor.
//
// Those that it has started since the last look are found by a goroutine of its own
// (search), since that opens files and so takes memory. When memory is short, that thread
// is held back for seconds and the look goes on without it (Entry.Look).
type processes struct {
	all []process
	// most is the most they held together at one look.
	most int64
	// ask gives the search the processes that are known, and found gives them back with
	// the new ones. searching says that the search has them.
	ask, found chan []process
	searching  bool
	buf        [statmSize]byte
}

type process struct {
	pid int
	// statm is its /proc/PID/statm, which stays open. There is nothing in it once the
	// process has ended, also when another process has the number by then.
	statm *os.File
}

// statmSize is more than the seven numbers of a statm take.
const statmSize = 256

func openStatm(pid int) *os.File {
	file, err := os.Open("/proc/" + strconv.Itoa(pid) + "/statm")
	if err != nil {
		return nil
	}
	return file
}

// follow forgets the processes before, and begins with another program.
func (p *processes) follow(pid int) {
	p.close()
	if statm := openStatm(pid); statm != nil {
		p.all = []process{{pid, statm}}
		p.ask, p.found = make(chan []process, 1), make(chan []process, 1)
		go search(p.ask, p.found)
	}
}

// look is what the processes hold together, in bytes. A new one counts from the look after
// the one that asked for it: until it runs a program of its own, it has all the memory of
// the one that started it, which would count twice.
//
// Memory that several of them share is mostly the file of the program that they all run, so
// of that only the most that one of them has is counted. When a process never runs a program
// of its own, what it still shares with the one that started it counts for both.
func (p *processes) look() int64 {
	if p.searching {
		select {
		case p.all = <-p.found:
			p.searching = false
			p.all = slices.DeleteFunc(p.all, func(one process) bool {
				ended := readAt(one.statm, p.buf[:]) == 0
				if ended {
					one.statm.Close()
				}
				return ended
			})
		default:
		}
	}
	var own, shared int64
	for _, one := range p.all {
		// The second number is all it has in memory, and the third what of that is shared.
		_, text := nextNumber(p.buf[:readAt(one.statm, p.buf[:])])
		all, text := nextNumber(text)
		common, _ := nextNumber(text)
		own += all - common
		shared = max(shared, common)
	}
	if p.ask != nil && !p.searching {
		p.ask <- p.all
		p.searching = true
	}
	holds := (own + shared) * int64(os.Getpagesize())
	p.most = max(p.most, holds)
	return holds
}

// close closes the files. When the search has them, it does that itself once it is done.
func (p *processes) close() {
	if p.ask != nil {
		close(p.ask)
	}
	if !p.searching {
		closeAll(p.all)
	}
	*p = processes{}
}

func closeAll(all []process) {
	for _, one := range all {
		one.statm.Close()
	}
}

// search adds to the processes it is given what those have started, until there is no more
// to come. One whose parent has ended stays.
func search(ask <-chan []process, found chan []process) {
	var buf [statmSize]byte
	for known := range ask {
		all := slices.Clip(known) // since the looks go on reading it
		for i := 0; i < len(all); i++ {
			started := startedBy(all[i].pid)
			if readAt(all[i].statm, buf[:]) == 0 {
				continue // They may be those of another process that has its number now.
			}
			for _, pid := range started {
				if slices.ContainsFunc(all, func(one process) bool { return one.pid == pid }) {
					continue
				}
				if statm := openStatm(pid); statm != nil {
					all = append(all, process{pid, statm})
				}
			}
		}
		found <- all
	}
	select {
	case all := <-found:
		closeAll(all)
	default:
	}
}

// nextNumber is the number a text starts with, and the text after it and one space.
func nextNumber(text []byte) (n int64, after []byte) {
	n, _ = number(text)
	for len(text) > 0 && text[0] != ' ' {
		text = text[1:]
	}
	return n, text[min(1, len(text)):]
}

// startedBy are the processes that a process has started and that have not been waited for,
// as Linux lists them for each of its threads.
func startedBy(pid int) (started []int) {
	threads := "/proc/" + strconv.Itoa(pid) + "/task/"
	entries, _ := os.ReadDir(threads)
	for _, thread := range entries {
		data, _ := os.ReadFile(threads + thread.Name() + "/children")
		for number := range strings.FieldsSeq(string(data)) {
			if child, err := strconv.Atoi(number); err == nil {
				started = append(started, child)
			}
		}
	}
	return started
}
