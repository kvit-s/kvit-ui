package kvitui

import (
	"math"
	"time"

	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/richardwilkes/unison"
)

// frameTime is how long one step of a movement is shown.
const frameTime = 16 * time.Millisecond

// now is the time the movements go by. A test sets its own.
func (u *UI) now() time.Time {
	if u.clock != nil {
		return u.clock()
	}
	return time.Now()
}

// lookMotion is how the system look moves things, or false in Kvit's own look.
func (u *UI) lookMotion() (tokens.LookMotion, bool) {
	switch u.look {
	case LookWindows:
		return tokens.WindowsMotion(), true
	case LookMac:
		return tokens.MacMotion(), true
	}
	return tokens.LookMotion{}, false
}

// motion is how the look moves popups, the grounds of controls and the items of
// a list, which Kvit's own look moves too.
func (u *UI) motion() tokens.LookMotion {
	if m, ok := u.lookMotion(); ok {
		return m
	}
	return tokens.KvitMotion()
}

// course is how far along a movement is, from 0 to 1, a time after it
// started: in Kvit's own look one that takes the time own and slows towards
// its end, and in a system look the look's. With motion reduced it is over as
// it starts.
func (u *UI) course(own time.Duration, of func(m tokens.LookMotion) tokens.Motion) func(since time.Duration) float64 {
	if u.Theme.MotionScale() == 0 {
		return func(time.Duration) float64 { return 1 }
	}
	if m, ok := u.lookMotion(); ok {
		return of(m).At
	}
	return func(since time.Duration) float64 {
		return 1 - math.Pow(1-min(1, float64(since)/float64(own)), 3)
	}
}

// glide is a size that moves to where it should be when that changes, for a
// part a system look does not change at once. It is asked as the part is
// drawn.
type glide struct {
	at, from, want float32
	started        time.Time
	how            tokens.Motion
	begun, waiting bool
}

// to is the size to draw now, on its way to want. The first size asked for is
// drawn at once, and so is every other with motion reduced and on a panel that
// is in no window.
func (g *glide) to(ui *UI, p *unison.Panel, want float32, how tokens.Motion) float32 {
	if !g.begun || ui.Theme.MotionScale() == 0 || p.Window() == nil {
		g.at, g.want, g.begun = want, want, true
		return want
	}
	now := ui.now()
	if want != g.want {
		g.from, g.want, g.started, g.how = g.at, want, now, how
	}
	if g.at == g.want {
		return g.at
	}
	since := now.Sub(g.started)
	along := g.how.At(since)
	if along >= 1 {
		g.at = g.want
		return g.at
	}
	g.at = g.from + (g.want-g.from)*float32(along)
	// Asked for only while no other request waits, as Progress.nextFrame does.
	if !g.waiting {
		g.waiting = true
		unison.InvokeTaskAfter(func() {
			g.waiting = false
			if p.Window() != nil {
				p.MarkForRedraw()
			}
		}, max(frameTime, g.how.Wait-since))
	}
	return g.at
}

// restart sets out again for 1, which it is the share of a movement to.
func (g *glide) restart() { *g = glide{begun: true, waiting: g.waiting} }

// grounding is what the colour of a control's ground follows from.
type grounding struct{ enabled, pressed, hovered, on bool }

// fade is a ground that changes its colour over a moment when the control's
// state does. It is asked as the ground is drawn.
type fade struct {
	state    grounding
	from, at tokens.Tint
	along    glide // from 0 at from to 1 at the state's own ground
	begun    bool
}

// to is the ground to draw now, on its way to want, the ground of a state. A
// ground that changes for another reason, as with the theme, changes at once.
func (f *fade) to(ui *UI, p *unison.Panel, state grounding, want tokens.Tint) tokens.Tint {
	if f.begun && state != f.state && want != f.at {
		f.from = f.at
		f.along.restart()
	}
	f.begun, f.state = true, state
	f.at = f.from.Toward(want, float64(f.along.to(ui, p, 1, ui.motion().Ground)))
	return f.at
}

// way is the motion of a sidebar or a pane that opens, or closes.
func way(open bool) func(m tokens.LookMotion) tokens.Motion {
	return func(m tokens.LookMotion) tokens.Motion {
		if open {
			return m.Open
		}
		return m.Close
	}
}

// fold is the motion of a section that opens, or closes.
func fold(open bool) func(m tokens.LookMotion) tokens.Motion {
	return func(m tokens.LookMotion) tokens.Motion {
		if open {
			return m.Unfold
		}
		return m.Fold
	}
}
