package testlist

import (
	"strings"
	"time"
)

const (
	mb = 1 << 20
	// shortRoom is the room below which memory is short, whatever the pressure says: with
	// none left, everything stood still at a pressure of 15%.
	shortRoom = 200 * mb
	// shortPressure is the memory pressure, in percent, above which memory is short.
	shortPressure = 20.0
	// giveBackAfter is how long memory is short before the largest test program is ended,
	// and nextAfter how much later each next one is while that has not helped. Linux's
	// watchdog (systemd-oomd) ends a whole group of programs after 20 seconds of a
	// pressure above 50%.
	giveBackAfter = 10 * time.Second
	nextAfter     = 5 * time.Second
	// patience is how long a test program waits before those that came after it let it go
	// first. Without that, small programs could keep a large one waiting for as long as
	// there are any.
	patience = time.Minute
	// noteEvery is how often a program that waits is noted as still waiting, and forgotten
	// how long after the last time the others stop letting it go first: it may have been
	// stopped with Ctrl+Z.
	noteEvery = 5 * time.Second
	forgotten = time.Minute
)

// program is one test program, running or waiting to start, as it is noted for the others.
// Times are in milliseconds since 1970.
type program struct {
	// Tests is the package it tests.
	Tests string
	// Group is the innermost memory group with a limit that it is in, "" when only the
	// machine's memory limits it.
	Group string
	// Needs is the most it is taken to hold, and Holds what it holds.
	Needs int64
	Holds int64
	// Came is when it was put on the list, and Started when it started, 0 while it waits.
	Came    int64
	Started int64
	// Noted is when this was written.
	Noted int64
	// Stays says that the program is never ended early, because what it printed is out.
	Stays bool
}

func (p program) running() bool { return p.Started != 0 }

// within reports whether p counts toward the limit of a memory group, which every group
// inside that one does too. "" is the machine.
func (p program) within(group string) bool {
	return group == "" || p.Group == group || strings.HasPrefix(p.Group, strings.TrimSuffix(group, "/")+"/")
}

// reading is what memory there is under one limit at one moment: how many bytes may still
// be taken, the share of the last ten seconds, in percent, in which every process that
// wanted memory waited for it, and all the time they have waited so far.
type reading struct {
	room     int64
	pressure float64
	waited   time.Duration
}

func (r reading) short() bool { return r.room < shortRoom || r.pressure > shortPressure }

// fits reports whether a waiting program may start beside the others under the limit of
// one group.
func fits(me program, others []program, group string, r reading, now time.Time) bool {
	alone := true
	room := r.room - me.Needs
	for _, p := range others {
		if p.running() && p.within(group) {
			alone = false
			room -= max(0, p.Needs-p.Holds)
		}
	}
	if alone {
		return true
	}
	if r.short() || room < shortRoom {
		return false
	}
	for _, p := range others {
		if !p.running() && p.goesBefore(me, now) {
			return false
		}
	}
	return true
}

// goesBefore reports whether a waiting program has waited so long that me, which came
// after it, lets it go first. One in another group may wait for a limit that me does not
// have, so that one is not waited for.
func (p program) goesBefore(me program, now time.Time) bool {
	return p.Group == me.Group && p.Came < me.Came &&
		now.UnixMilli()-p.Came > patience.Milliseconds() &&
		now.UnixMilli()-p.Noted < forgotten.Milliseconds()
}

// placeToEnd is when me is ended if memory stays short in a group: 1 for the largest
// program that can be ended, 2 for the next, and 0 for one that is never ended, which are
// the one that started first and those that print as they go.
func placeToEnd(me program, others []program, group string) int {
	first, place := true, 1
	for _, p := range others {
		if !p.running() || !p.within(group) {
			continue
		}
		first = first && me.Started < p.Started
	}
	if first || me.Stays {
		return 0
	}
	for _, p := range others {
		if !p.running() || !p.within(group) || p.Stays || p.startedFirst(me, others, group) {
			continue
		}
		if p.Holds > me.Holds || p.Holds == me.Holds && p.Started > me.Started {
			place++
		}
	}
	return place
}

// startedFirst reports whether p started before me and all the others in a group.
func (p program) startedFirst(me program, others []program, group string) bool {
	if me.Started < p.Started {
		return false
	}
	for _, o := range others {
		if o.running() && o.within(group) && o.Started < p.Started {
			return false
		}
	}
	return true
}
