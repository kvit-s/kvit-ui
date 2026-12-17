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
type ProgressRing struct {
	unison.Panel
	ui *UI
	// Name is what a screen reader calls the ring: what is under way.
	Name string
	// Diameter is how wide the ring is; 14 design pixels unless set, to sit
	// beside a line of body or small text.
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
	if r.Diameter == nil {
		return float32(r.ui.Interface.Px(ringDiameter))
	}
	return float32(r.Diameter.Of(r.ui))
}

// ringStepAt is the step the quarter is at: the same for every ring at one
// moment.
func ringStepAt(now time.Time) int {
	return int(now.UnixNano() / int64(ringStep) % ringSteps)
}

func (r *ProgressRing) draw(gc *unison.Canvas, _ geom.Rect) {
	box := r.ContentRect(false)
	d := min(box.Width, box.Height)
	if d <= 0 {
		return
	}
	still := r.ui.Theme.MotionScale() <= 0
	step := 0
	if !still {
		step = ringStepAt(ringNow())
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
