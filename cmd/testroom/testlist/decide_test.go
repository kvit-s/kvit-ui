package testlist

import (
	"testing"
	"time"
)

// going is a program that started so many seconds ago and holds so many MB of what it
// needs.
func going(ago, needs, holds int64) program {
	return program{Group: "/agents", Started: now.UnixMilli() - ago*1000, Needs: needs * mb, Holds: holds * mb}
}

// waiting is a program that came so many seconds ago.
func waiting(ago, needs int64) program {
	return program{Group: "/agents", Came: now.UnixMilli() - ago*1000, Noted: now.UnixMilli(), Needs: needs * mb}
}

var now = time.Now()

func fitsNow(me program, room int64, others ...program) bool {
	return fits(me, others, "/agents", reading{room: room * mb}, now)
}

func TestOneAlwaysRunsHoweverShortMemoryIs(t *testing.T) {
	short := reading{room: -100 * mb, pressure: 90}
	if !fits(waiting(0, 5000), []program{waiting(300, 1)}, "/agents", short, now) {
		t.Fatal("it waits with none running")
	}
	elsewhere := going(10, 100, 100)
	elsewhere.Group = "/other"
	if !fits(waiting(0, 5000), []program{elsewhere}, "/agents", short, now) {
		t.Fatal("it waits for one under another limit")
	}
	if fits(waiting(0, 5000), []program{elsewhere}, "", short, now) {
		t.Fatal("it does not wait for one on the same machine")
	}
}

func TestAProgramStartsOnlyWhereThereIsRoomForIt(t *testing.T) {
	first := going(10, 300, 300)
	if !fitsNow(waiting(0, 600), 800, first) || fitsNow(waiting(0, 601), 800, first) {
		t.Fatal("the room is not what is left above the point where memory is short")
	}
	// What a running one has still to take is not there for another.
	growing := going(5, 500, 100)
	if !fitsNow(waiting(0, 200), 800, first, growing) || fitsNow(waiting(0, 201), 800, first, growing) {
		t.Fatal("what a running one has still to take is not set aside")
	}
	// One that took more than it was taken to need leaves no more than there is.
	if fitsNow(waiting(0, 700), 800, going(5, 100, 900)) {
		t.Fatal("room was made up")
	}
	if fits(waiting(0, 1), []program{first}, "/agents", reading{room: 5000 * mb, pressure: shortPressure + 1}, now) {
		t.Fatal("it starts under pressure")
	}
}

func TestSmallProgramsDoNotKeepALargeOneWaiting(t *testing.T) {
	small, first := waiting(0, 100), going(200, 300, 300)
	if !fitsNow(small, 1000, first, waiting(30, 5000)) {
		t.Error("a small one waits for a large one that has only just come")
	}
	if fitsNow(small, 1000, first, waiting(90, 5000)) {
		t.Error("a small one goes before a large one that has waited long")
	}
	if !fitsNow(waiting(100, 100), 1000, first, waiting(90, 5000)) {
		t.Error("one that came earlier waits for a later one")
	}
	// One stopped with Ctrl+Z no longer says that it waits.
	stopped := waiting(900, 5000)
	stopped.Noted -= 2 * forgotten.Milliseconds()
	if !fitsNow(small, 1000, first, stopped) {
		t.Error("a small one waits for one that was stopped")
	}
	elsewhere := waiting(90, 5000)
	elsewhere.Group = "/agents/one"
	if !fitsNow(small, 1000, first, elsewhere) {
		t.Error("a small one waits for one that has a limit of its own")
	}
}

func TestTheLargestGivesItsMemoryBackFirstAndTheFirstNever(t *testing.T) {
	first, small, large, printing := going(40, 900, 900), going(30, 100, 100), going(20, 500, 500), going(10, 800, 800)
	printing.Stays = true
	elsewhere := going(50, 700, 700)
	elsewhere.Group = "/other"
	all := []program{first, small, large, printing, elsewhere, waiting(60, 2000)}
	for i, want := range []int{0, 2, 1, 0} {
		others := append(append([]program{}, all[:i]...), all[i+1:]...)
		if got := placeToEnd(all[i], others, "/agents"); got != want {
			t.Errorf("program %d is at place %d, want %d", i, got, want)
		}
	}
	// Of two that hold the same, the one that has done less goes first.
	if a, b := going(9, 10, 10), going(8, 10, 10); placeToEnd(a, []program{first, b}, "/agents") != 2 || placeToEnd(b, []program{first, a}, "/agents") != 1 {
		t.Error("two of one size have no order")
	}
	if placeToEnd(large, nil, "/agents") != 0 {
		t.Error("one alone is ended")
	}
}

func TestAProgramCountsTowardTheLimitsOfTheGroupsAroundIt(t *testing.T) {
	p := program{Group: "/agents/one"}
	for group, want := range map[string]bool{"": true, "/": true, "/agents": true, "/agents/one": true, "/agents/one/two": false, "/agent": false} {
		if p.within(group) != want {
			t.Errorf("within %q: %v", group, !want)
		}
	}
	if (program{}).within("/agents") || !(program{}).within("") {
		t.Error("one that only the machine limits")
	}
}
