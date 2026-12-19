package kvitui

import (
	"time"

	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/paintstyle"
	"github.com/richardwilkes/unison/enums/role"
	"github.com/richardwilkes/unison/enums/strokecap"
)

// ProgressRing says that work of unknown length is under way where its result
// will appear (FDB-2): a faint circle in the accent, with a quarter of it at
// full strength going round it clockwise. It is a component of its own rather
// than a form of Progress, since it draws no words and has no buttons and is a
// square of one size, where a Progress is a bar across a width under its
// label. The words saying what is under way are the caller's, beside the ring
// or under it, and Name tells them to a screen reader.
//
// The quarter moves in steps of a twelfth of a turn, ten a second, rather than
// smoothly at sixty frames a second: a ring can show for the many minutes an
// agent's turn takes, and each frame redraws the whole window, on the
// processor unless the reader has turned on the graphics card. The step is
// read from the clock, so every ring on the screen turns together and their
// redraws fall at the same moment and are drawn as one. With motion reduced
// the quarter stands still at the top right, and still reads as a ring at
// work.
//
// In a system look it is drawn as the system draws its own, in the accent and
// at the same ten steps a second: on Windows an arc with no circle behind it,
// which grows to half a turn and shrinks again as it goes round, and on the
// Mac eight spokes, each fainter than the one before it. Neither is drawn
// smaller than 20 design pixels across.
type ProgressRing struct {
	unison.Panel
	ui *UI
	// Name is what a screen reader calls the ring: what is under way.
	Name string
	// Diameter is how wide the ring is; 14 design pixels unless set, to sit
	// beside a line of body or small text. A system look draws a ring of
	// less than 20 at 20.
	Diameter Measure

	waiting bool // a redraw for the next step is asked for and has not come
}

const (
	ringSteps = 12                     // steps in a turn
	ringStep  = 100 * time.Millisecond // how long the quarter stays at each
	// ringTrack is the faint circle's share of the accent's strength.
	ringTrack = 0.25
	// ringStroke is the stroke's width as a share of the diameter.
	ringStroke = 0.15
	// ringDiameter is the ring's diameter unless set, in design pixels.
	ringDiameter = 14
	// arcSteps is the steps in which Windows' arc grows, shrinks and comes
	// back to where it was: WinUI's loop of two seconds, in which it makes
	// two and a half turns.
	arcSteps = 20
	arcTurns = 2.5
	// arcPath and arcStroke are the diameter of the circle Windows' arc is
	// drawn along and the arc's thickness, as shares of the ring's: WinUI
	// draws a circle of radius 7 with a stroke of 1.5 in a square of 16.
	arcPath   = 14.0 / 16
	arcStroke = 1.5 / 16
	// spokeInner is how far from the middle a spoke of the Mac's ring starts
	// and spokeWidth how thick it is, as shares of the diameter; it ends at
	// the ring's edge. spokeLeast is the strength of the faintest spoke.
	spokeInner = 0.25
	spokeWidth = 0.1
	spokeLeast = 0.2
)

// ringNow is the clock the ring reads its step from, and redrawAfter how a
// ring or a progress bar asks to be drawn again later; a test replaces them
// (export_test.go).
var (
	ringNow     = time.Now
	redrawAfter = unison.InvokeTaskAfter
)

// NewProgressRing returns a ring of the size to sit beside a line of words,
// which a screen reader calls name.
func NewProgressRing(ui *UI, name string) *ProgressRing {
	r := &ProgressRing{ui: ui, Name: name}
	r.Self = r
	r.SetSizer(func(geom.Size) (minSize, prefSize, maxSize geom.Size) {
		d := r.side()
		size := geom.NewSize(d, d)
		return size, size, size
	})
	r.DrawCallback = r.draw
	return r
}

// side is the ring's diameter in pixels now.
func (r *ProgressRing) side() float32 {
	d := float32(r.ui.Interface.Px(ringDiameter))
	if r.Diameter != nil {
		d = float32(r.Diameter.Of(r.ui))
	}
	if m, ok := r.ui.lookMetrics(); ok {
		d = max(d, float32(r.ui.Interface.Px(m.RingLeast)))
	}
	return d
}

// ringStepAt is the step a ring that comes back to where it was after a
// number of steps is at: the same for every ring at one moment.
func ringStepAt(now time.Time, steps int) int {
	return int(now.UnixNano() / int64(ringStep) % int64(steps))
}

func (r *ProgressRing) draw(gc *unison.Canvas, _ geom.Rect) {
	box := r.ContentRect(false)
	d := min(box.Width, box.Height)
	if d <= 0 {
		return
	}
	still := r.ui.Theme.MotionScale() <= 0
	if l, ok := r.ui.systemLook(); ok {
		square := geom.NewRect(box.X+(box.Width-d)/2, box.Y+(box.Height-d)/2, d, d)
		if l.m.RingSpokes > 0 {
			l.drawSpokes(gc, square, still)
		} else {
			l.drawArc(gc, square, still)
		}
		if !still {
			r.nextStep()
		}
		return
	}
	step := 0
	if !still {
		step = ringStepAt(ringNow(), ringSteps)
	}
	width := max(1, d*ringStroke)
	// A stroke is drawn centred on its path, so the circle's path runs half
	// a stroke inside the square the ring fills.
	circle := geom.NewRect(box.X+(box.Width-d+width)/2, box.Y+(box.Height-d+width)/2, d-width, d-width)
	accent := Color(r.ui.Theme.Tokens().Accent)
	track := accent.SetAlphaIntensity(ringTrack).Paint(gc, box, paintstyle.Stroke)
	track.SetStrokeWidth(width)
	gc.DrawArc(circle, 0, 360, track, false)
	quarter := accent.Paint(gc, box, paintstyle.Stroke)
	quarter.SetStrokeWidth(width)
	quarter.SetStrokeCap(strokecap.Round)
	// Degrees run clockwise from three o'clock, so -90 is twelve o'clock,
	// where the quarter starts.
	gc.DrawArc(circle, -90+float32(step)*360/ringSteps, 90, quarter, false)
	if !still {
		r.nextStep()
	}
}

// drawArc draws Windows' progress ring in a square: an arc with round ends
// that grows from nothing to half a turn and shrinks to nothing again while it
// goes round, drawn at the middle of each step, where it is never nothing.
// With motion reduced it stands still at its longest, down the right side.
func (s systemLook) drawArc(gc *unison.Canvas, square geom.Rect, still bool) {
	start, sweep := float32(0), float32(180)
	if !still {
		share := (float32(ringStepAt(ringNow(), arcSteps)) + 0.5) / arcSteps
		start, sweep = share*arcTurns*360, share*360
		if share > 0.5 {
			// The arc's far end stays and its near end catches up with it.
			start += (share - 0.5) * 360
			sweep = (1 - share) * 360
		}
	}
	path := square.Inset(geom.NewUniformInsets(square.Width * (1 - arcPath) / 2))
	paint := Color(s.c.Accent.Color).SetAlphaIntensity(float32(s.c.Accent.Share)).Paint(gc, square, paintstyle.Stroke)
	paint.SetStrokeWidth(max(1, square.Width*arcStroke))
	paint.SetStrokeCap(strokecap.Round)
	gc.DrawArc(path, start-90, sweep, paint, false)
}

// drawSpokes draws the Mac's progress ring in a square: spokes with round
// ends, the strongest one step further round at each step and each of the
// others fainter the further behind it is. With motion reduced the strongest
// stands at the top.
func (s systemLook) drawSpokes(gc *unison.Canvas, square geom.Rect, still bool) {
	n := s.m.RingSpokes
	first := 0
	if !still {
		first = ringStepAt(ringNow(), n)
	}
	d := square.Width
	width := max(1, d*spokeWidth)
	p := painterFor(gc, s.ui)
	// Straight up from the middle, which the canvas is turned round.
	spoke := geom.NewRect(-width/2, -d/2, width, d/2-d*spokeInner)
	for i := range n {
		gc.Save()
		gc.Translate(geom.NewPoint(square.X+d/2, square.Y+d/2))
		gc.Rotate(float32(first-i) * 360 / float32(n))
		share := 1 - (1-spokeLeast)*float32(i)/float32(n-1)
		p.roundTint(spoke, width/2, s.c.Accent.Color, float32(s.c.Accent.Share)*share)
		gc.Restore()
	}
}

// nextStep asks for the ring to be drawn again when the quarter next moves.
// It is asked only from a draw and only while no request is waiting, so a
// ring has at most one at a time, and one that is hidden, removed or out of
// its window's view stops asking once its last request comes.
func (r *ProgressRing) nextStep() {
	if r.waiting {
		return
	}
	r.waiting = true
	wait := ringStep - time.Duration(ringNow().UnixNano()%int64(ringStep))
	redrawAfter(func() {
		r.waiting = false
		if r.Window() != nil && !r.Hidden {
			r.MarkForRedraw()
		}
	}, wait)
}

// ProvideAccessibility reads the ring as a busy progress bar named for what
// is under way, as an indeterminate Progress reads.
func (r *ProgressRing) ProvideAccessibility(b *unison.AccessibilityBuilder) {
	n := b.Node()
	if n.Role == role.Auto {
		n.Role = role.ProgressBar
	}
	n.Name = r.Name
	n.Description = "in progress"
	n.Busy = true
}
