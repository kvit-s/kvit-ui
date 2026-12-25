package testlist

import (
	"os"
	"strings"
	"time"
)

// Entry is a test program's place on the list. With a nil one the program may start at
// once and never has to give its memory back.
type Entry struct {
	register *register
	limits   []shortage
	me       program
	// running is the program with all that it started, once Follow has said which it is.
	running processes
	// lastShort is when memory was last seen short.
	lastShort time.Time
}

// shortage is a limit, and since when memory has been short under it.
type shortage struct {
	limit
	since time.Time
	// place is the program's place among those that are ended (placeToEnd). It is settled
	// in the first moments of the shortage (settleWithin): once the first has been ended
	// the next would have its place, and would be ended at once too.
	place int
	// waited is how long processes had waited for memory at the last look, looked when
	// that was, and eased when they last hardly waited although memory still counted as
	// short: the pressure is an average, which falls for seconds after a shortage.
	waited time.Duration
	looked time.Time
	eased  time.Time
}

// goesOn reports whether processes wait for memory now, rather than that they did.
func (s *shortage) goesOn(r reading, now time.Time) bool {
	if r.room >= shortRoom && float64(r.waited-s.waited)*100 < shortPressure*float64(now.Sub(s.looked)) {
		s.eased = now
	}
	s.waited, s.looked = r.waited, now
	return now.Sub(s.eased) >= settleWithin
}

// settleWithin is how long after memory ran short all agree on which program is ended
// first. Each is looked at every half a second, so by then it is known what all hold.
const settleWithin = 2 * time.Second

// Join puts a test program on the list in a folder, as one that waits. The Entry is nil
// where nothing limits the memory or its limits cannot be read, inside the tests of
// another program on the list (Inside), and with an error.
func Join(folder string, tests Tests) (*Entry, error) {
	if os.Getenv(Inside) != "" {
		return nil, nil
	}
	return join(folder, tests, limits("/proc", "/sys/fs/cgroup"))
}

// join puts a test program on the list, under limits that the Entry closes. When there is
// no Entry, join closes them itself.
func join(folder string, tests Tests, under []limit) (*Entry, error) {
	if len(under) == 0 {
		return nil, nil
	}
	register, err := openRegister(folder)
	if err != nil {
		for _, l := range under {
			l.close()
		}
		return nil, err
	}
	e := &Entry{register: register, me: program{
		Tests: strings.ReplaceAll(tests.Name, "\n", " "), Group: under[0].group,
		Needs: tests.Needs, Stays: tests.Stays, Came: time.Now().UnixMilli(),
	}}
	for _, l := range under {
		e.limits = append(e.limits, shortage{limit: l})
	}
	return e, nil
}

// TryStart notes the program as running when it may start, and otherwise as waiting. When
// it ran before, it waits again from the first call on.
func (e *Entry) TryStart(now time.Time) bool {
	if e == nil {
		return true
	}
	defer e.register.lock()()
	if e.me.running() {
		e.running.close()
		e.me.Started, e.me.Holds, e.me.Noted = 0, 0, 0
		for i := range e.limits {
			e.limits[i].since, e.limits[i].place = time.Time{}, 0
		}
	}
	others := e.register.others()
	for i := range e.limits {
		l := &e.limits[i]
		if !fits(e.me, others, l.group, l.read(), now) {
			if now.UnixMilli()-e.me.Noted >= noteEvery.Milliseconds() {
				e.note(now)
			}
			return false
		}
	}
	// No two have the same time, so that all agree on which one started first.
	e.me.Started = now.UnixMilli()
	for _, p := range others {
		e.me.Started = max(e.me.Started, p.Started+1)
	}
	e.note(now)
	return true
}

// note tells the others about the program. When it cannot, as on a full disk, the tests
// run all the same, and the others do not reckon with them.
func (e *Entry) note(now time.Time) {
	e.me.Noted = now.UnixMilli()
	_ = e.register.note(e.me)
}

// Follow says which process the test program became. Look reads what that one holds, and all
// that it has started.
func (e *Entry) Follow(pid int) {
	if e != nil {
		e.running.follow(pid)
	}
}

// Look looks at the memory once while the program runs, and reports whether the program
// has to give its memory back. It goes on saying so until the program is ended or memory
// is no longer short.
//
// Once a memory group is over its limit, the kernel stops a thread for up to two seconds
// when it needs more memory, and whoever looks is in that group as well. So Look needs
// none: it reads and writes files that are open already, in memory it has already. With
// 128 KB of new memory at each look, looks came up to 2.6 s late in a shortage of a
// minute, and an earlier program, which opened its files at each look, stood still with
// the tests. What the program has started since the look before is found by a goroutine that
// Look never waits for.
func (e *Entry) Look(now time.Time) (giveBack bool) {
	if e == nil {
		return false
	}
	isShort, settling := false, false
	for i := range e.limits {
		l := &e.limits[i]
		reading := l.read()
		goesOn := l.goesOn(reading, now)
		if !reading.short() {
			l.since = time.Time{}
			continue
		}
		if l.since.IsZero() {
			l.since = now
		}
		lasted := now.Sub(l.since)
		isShort = true
		settling = settling || lasted < settleWithin
		giveBack = giveBack || goesOn && l.place > 0 && lasted >= giveBackAfter+time.Duration(l.place-1)*nextAfter
	}
	holds := e.running.look()
	if isShort {
		e.lastShort = now
	}
	if isShort && !settling {
		return giveBack
	}
	if holds/mb != e.me.Holds/mb {
		e.me.Holds = holds
		e.note(now)
	}
	if settling {
		others := e.register.others()
		for i := range e.limits {
			if l := &e.limits[i]; now.Sub(l.since) < settleWithin {
				l.place = placeToEnd(e.me, others, l.group)
			}
		}
	}
	return false
}

// Most is the most memory, in bytes, that the program and all it started held together at a
// look since Follow. The first look sees nothing of what it started.
func (e *Entry) Most() int64 {
	if e == nil {
		return 0
	}
	return e.running.most
}

// WasShort reports whether memory was short a moment ago.
func (e *Entry) WasShort(now time.Time) bool {
	return e != nil && !e.lastShort.IsZero() && now.Sub(e.lastShort) < giveBackAfter
}

// NeedsAtLeast says how much the program held after all, for when it starts again.
func (e *Entry) NeedsAtLeast(bytes int64) {
	if e != nil {
		e.me.Needs = max(e.me.Needs, bytes)
	}
}

// Close takes the program off the list, and closes the files that the Entry read.
func (e *Entry) Close() {
	if e != nil {
		e.running.close()
		for i := range e.limits {
			e.limits[i].close()
		}
		e.register.close()
	}
}
