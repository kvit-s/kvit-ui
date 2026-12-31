package kvitui

import (
	"time"

	"github.com/kvit-s/kvit-ui/kvitui/platform"
)

// tipTimes are how long a tooltip waits before it shows and how long it
// stays: the desktop's own times where it has them, so a reader who asked
// Windows for more time has it here too (CON-5).
type tipTimes struct {
	wait  time.Duration // the pointer or the keyboard rests this long first
	least time.Duration // the shortest a tooltip stays
	each  time.Duration // what each character adds, once that is longer
}

// ownTipTimes are the times where the desktop has none: half a second, and
// then at least three.
var ownTipTimes = tipTimes{wait: 500 * time.Millisecond, least: 3 * time.Second, each: 60 * time.Millisecond}

// usualHover and usualMessage are Windows' times when nobody changed them.
const (
	usualHover   = 400 * time.Millisecond
	usualMessage = 5 * time.Second
)

// tipTimesFor are the times for a desktop's hover time and message duration,
// 0 for one it does not say. A tooltip waits a quarter longer than the hover
// time, which is half a second at Windows' usual one. It stays at least as
// long as a message, and the time for each character grows with that.
func tipTimesFor(hover, message time.Duration) tipTimes {
	t := ownTipTimes
	if hover > 0 {
		t.wait = t.wait * hover / usualHover
	}
	if message > 0 {
		t.least = message
		t.each = t.each * message / usualMessage
	}
	return t
}

// systemTipTimes are the times this desktop asks for.
func systemTipTimes() tipTimes {
	hover, _ := platform.HoverTime()
	message, _ := platform.MessageDuration()
	return tipTimesFor(hover, message)
}

// stay is how long a tooltip of these words stays: long enough to read.
func (t tipTimes) stay(words string) time.Duration {
	return max(t.least, time.Duration(len([]rune(words)))*t.each)
}
