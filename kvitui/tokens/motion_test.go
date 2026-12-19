package tokens

import (
	"math"
	"testing"
	"time"
)

// A curve starts at 0, ends at 1 and never turns back on the curves the looks
// use, and passes where CSS's cubic-bezier of the same points does.
func TestCurvesGoFromStartToEnd(t *testing.T) {
	for _, c := range []struct {
		curve Curve
		half  float64
	}{
		{Curve{}, 0.5},
		{Curve{0.25, 0.1, 0.25, 1}, 0.8024},
		{Curve{0, 0, 0, 1}, 0.8899},
		{Curve{0.1, 0.9, 0.2, 1}, 0.9662},
	} {
		if c.curve.At(0) != 0 || c.curve.At(1) != 1 {
			t.Errorf("%v goes from %v to %v", c.curve, c.curve.At(0), c.curve.At(1))
		}
		if got := c.curve.At(0.5); math.Abs(got-c.half) > 0.0005 {
			t.Errorf("%v is %.4f of the way at half its time, want %.4f", c.curve, got, c.half)
		}
		last := 0.0
		for i := range 101 {
			at := c.curve.At(float64(i) / 100)
			if at < last {
				t.Errorf("%v turns back at %d %%", c.curve, i)
			}
			last = at
		}
	}
}

// A motion does nothing while it waits and is over after its length, and one
// without a length is over as it starts.
func TestAMotionWaitsThenMoves(t *testing.T) {
	m := Motion{Wait: 400 * time.Millisecond, Length: 100 * time.Millisecond}
	for _, c := range []struct {
		since time.Duration
		at    float64
	}{{0, 0}, {400 * time.Millisecond, 0}, {450 * time.Millisecond, 0.5}, {500 * time.Millisecond, 1}, {time.Second, 1}} {
		if got := m.At(c.since); got != c.at {
			t.Errorf("after %v it is at %v, want %v", c.since, got, c.at)
		}
	}
	if got := (Motion{}).At(0); got != 1 {
		t.Errorf("a motion without a length starts at %v, want 1", got)
	}
}
