package kvitui

import (
	"strings"
	"testing"
	"time"
)

// A tooltip's times are Kvit's own where the desktop has none, and follow the
// desktop's hover time and message duration where it has.
func TestATooltipsTimesFollowTheDesktops(t *testing.T) {
	long := strings.Repeat("a", 100)
	for _, c := range []struct {
		name                 string
		hover, message       time.Duration
		wait, short, forLong time.Duration
	}{
		{"no answer", 0, 0, 500 * time.Millisecond, 3 * time.Second, 6 * time.Second},
		{"Windows as installed", 400 * time.Millisecond, 5 * time.Second, 500 * time.Millisecond, 5 * time.Second, 6 * time.Second},
		{"twice the time", 800 * time.Millisecond, 10 * time.Second, time.Second, 10 * time.Second, 12 * time.Second},
	} {
		got := tipTimesFor(c.hover, c.message)
		if got.wait != c.wait || got.stay("Edit") != c.short || got.stay(long) != c.forLong {
			t.Errorf("%s: waits %v, a word stays %v and 100 characters %v; want %v, %v and %v",
				c.name, got.wait, got.stay("Edit"), got.stay(long), c.wait, c.short, c.forLong)
		}
	}
}
