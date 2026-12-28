package kvitui

import (
	"math"
	"time"

	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/pathop"
	"github.com/richardwilkes/unison/enums/role"
)

// Pages shows one page at a time, and shows the reader which way they went
// when it changes. A page further in, such as the details of a list's row,
// comes in from the right, and the page before it from the left on the way
// back. Both pages move the same short way, and one fades as the other comes.
//
// Keep what is the same on both pages outside, as a header and a sidebar are,
// so that it stays still. Put a scrolling Region inside each page rather than
// around the Pages. Call Visit of a History beside Deeper, and Back where the
// History's OnGo runs.
//
// The new page has the pointer, the keyboard and the screen reader from the
// start. The page that left is gone from the window, and only a picture of it
// is drawn on its way. With reduced motion the change appears at once.
type Pages struct {
	unison.Panel
	ui      *UI
	page    unison.Paneler
	run     *pageRun
	waiting bool
}

// pageRun is one change of page while it is on its way.
type pageRun struct {
	// from is the side the new page comes from: 1 for the right, -1 for the
	// left.
	from   float32
	motion tokens.Motion
	// asked is when the page changed, and begun when it was first drawn
	// after that, from which the time counts.
	asked, begun time.Time
	picture      *unison.Image // the page that left, as it was drawn last
	at           geom.Point    // where the picture's corner was
	height       float32       // how tall the page that left was
	resizing     bool          // the pages take the height of the one shown, which is less
}

// pageTravel is how far a page moves as it comes or goes, in design pixels.
const pageTravel = 72

// The page that leaves has faded once pageGone of the time is over, and the
// one that comes starts to be seen after pageSeen of it.
const pageGone, pageSeen = 2.0 / 3, 1.0 / 3

// NewPages returns a Pages that shows page.
func NewPages(ui *UI, page unison.Paneler) *Pages {
	v := &Pages{ui: ui}
	v.Self = v
	v.Accessibility.Role = role.None
	v.SetLayout(pagesLayout{v: v})
	v.DrawCallback = func(*unison.Canvas, geom.Rect) { v.prepare() }
	v.DrawOverCallback = func(gc *unison.Canvas, _ geom.Rect) { v.draw(gc) }
	v.put(page)
	return v
}

// Page is the page shown.
func (v *Pages) Page() unison.Paneler { return v.page }

// Deeper shows a page the reader went further into. It comes from the right.
func (v *Pages) Deeper(page unison.Paneler) { v.change(page, 1) }

// Back shows a page the reader went back to. It comes from the left.
func (v *Pages) Back(page unison.Paneler) { v.change(page, -1) }

// Replace shows a page at once. Use it for a page beside the one shown, as
// another tab's is, and to show the same page with new content.
func (v *Pages) Replace(page unison.Paneler) {
	v.run = nil
	v.put(page)
}

func (v *Pages) put(page unison.Paneler) {
	v.RemoveAllChildren()
	v.page = page
	if page != nil {
		v.AddChild(page)
	}
	Relayout(v, true)
}

func (v *Pages) change(page unison.Paneler, from float32) {
	// The picture is of what is drawn now, so a change on the way of another
	// goes on from there.
	picture, at := v.picture()
	height := v.FrameRect().Height
	v.Replace(page)
	if picture == nil {
		return
	}
	v.run = &pageRun{from: from, motion: v.ui.motion().Page, asked: v.ui.now(), picture: picture, at: at, height: height}
	v.nextFrame()
}

// picture is what can be seen of the pages now and where that is, or nil when
// a change is to appear at once.
func (v *Pages) picture() (*unison.Image, geom.Point) {
	w := v.Window()
	if w == nil || !allShown(v.AsPanel()) || v.ui.Theme.ReducedMotion() {
		return nil, geom.Point{}
	}
	seen := seenPart(v.AsPanel())
	if seen.Empty() {
		return nil, geom.Point{}
	}
	const points = 72 // the dots per inch unison counts as one pixel to one
	scale := w.BackingScale()
	size := seen.Size.Ceil()
	img, err := unison.NewImageFromDrawing(int(size.Width), int(size.Height),
		int(math.Round(points*float64(max(1, scale.X, scale.Y)))), func(gc *unison.Canvas) {
			gc.Translate(geom.Point{}.Sub(seen.Point))
			v.Draw(gc, v.ContentRect(true))
			if v.run == nil {
				v.drawSpills(gc)
			}
		})
	if err != nil {
		return nil, geom.Point{}
	}
	return img, seen.Point
}

// drawSpills draws what the page's components draw past their boxes. The
// window does it for a page in its place.
func (v *Pages) drawSpills(gc *unison.Canvas) {
	if w := v.ui.windowOf(v); w != nil && v.ui.spillHosted(v.AsPanel()) {
		drawSpills(gc, w.spillHosts, v.AsPanel(), geom.Point{}, v.ContentRect(true))
	}
}

func (v *Pages) nextFrame() {
	if !v.waiting {
		v.waiting = true
		Later(v, frameTime, (*Pages).step)
	}
}

func (v *Pages) step() {
	v.waiting = false
	if v.run == nil {
		return
	}
	resizing := v.run.resizing
	if v.over() {
		v.run = nil
	} else {
		v.nextFrame()
	}
	if resizing {
		Relayout(v, false)
	}
	v.MarkForRedraw()
}

// pagesLayout gives the page all the room there is. Where the pages are only as
// tall as the one shown, as in a dialog, and that is less tall than the one
// that leaves, they keep the height until that has faded, and then close up.
type pagesLayout struct {
	OwnSizeLayout
	v *Pages
}

func (l pagesLayout) LayoutSizes(target *unison.Panel, hint geom.Size) (lo, pref, hi geom.Size) {
	lo, pref, hi = l.OwnSizeLayout.LayoutSizes(target, hint)
	if r := l.v.run; r != nil && lo.Height == hi.Height && pref.Height < r.height {
		r.resizing = true
		h := r.height + (pref.Height-r.height)*partWay(l.v.share(), pageGone, 1)
		lo.Height, pref.Height, hi.Height = h, h, h
	}
	return lo, pref, hi
}

func (l pagesLayout) PerformLayout(target *unison.Panel) {
	l.OwnSizeLayout.PerformLayout(target)
	if r := l.v.run; r != nil && r.resizing && l.v.page != nil {
		// The page has its own height from the start.
		p := l.v.page.AsPanel()
		f := p.FrameRect()
		_, pref, _ := p.Sizes(geom.NewSize(f.Width, 0))
		f.Height = min(f.Height, pref.Height)
		p.SetFrameRect(f)
	}
}

// share is how much of the time of the change is over, from 0 to 1.
func (v *Pages) share() float32 {
	r := v.run
	switch {
	case r.begun.IsZero():
		return 0
	case r.motion.End() <= 0:
		return 1
	}
	return min(1, float32(v.ui.now().Sub(r.begun))/float32(r.motion.End()))
}

// over reports whether the change of page has come to its end. One that is
// never drawn, as in a minimized window, ends too.
func (v *Pages) over() bool {
	r, now := v.run, v.ui.now()
	switch {
	case v.ui.Theme.ReducedMotion(), v.Window() == nil, !allShown(v.AsPanel()):
		return true
	case r.begun.IsZero():
		return now.Sub(r.asked) > r.motion.End()+time.Second
	}
	return now.Sub(r.begun) >= r.motion.End()
}

// prepare keeps unison from drawing the page itself while it is on its way.
// draw puts it back within the same frame.
func (v *Pages) prepare() {
	if v.run != nil && v.page != nil {
		if v.run.begun.IsZero() {
			v.run.begun = v.ui.now()
		}
		v.page.AsPanel().Hidden = true
	}
}

// way is how far the page that comes and the one that leaves are from their
// places now, and how much of each is seen.
func (v *Pages) way() (comes, leaves, seen, left float32) {
	r := v.run
	far := float32(pageTravel*v.ui.Interface.Scale()) * r.from
	at, share := float32(r.motion.At(v.ui.now().Sub(r.begun))), v.share()
	return far * (1 - at), -far * at, partWay(share, pageSeen, 1), 1 - partWay(share, 0, pageGone)
}

func (v *Pages) draw(gc *unison.Canvas) {
	r := v.run
	if r == nil {
		return
	}
	comes, leaves, seen, left := v.way()
	gc.Save()
	defer gc.Restore()
	gc.ClipRect(v.ContentRect(true), pathop.Intersect, false)
	faded(gc, left, func() {
		gc.DrawImage(r.picture, r.at.Add(geom.NewPoint(leaves, 0)), pictureSampling, nil)
	})
	if v.page == nil {
		return
	}
	p := v.page.AsPanel()
	p.Hidden = false
	faded(gc, seen, func() {
		gc.Save()
		gc.Translate(geom.NewPoint(comes, 0))
		gc.Save()
		gc.Translate(p.FrameRect().Point)
		drawItem(gc, p, p.FrameRect())
		gc.Restore()
		v.drawSpills(gc)
		gc.Restore()
	})
}

// moveRing implements ringMover: the ring goes with the page, and is not
// drawn before most of the page can be seen.
func (v *Pages) moveRing(content, _ *unison.Panel, box, clip geom.Rect, _ float32) (geom.Rect, geom.Rect) {
	if v.run == nil {
		return box, clip
	}
	const most = 0.5
	comes, _, seen, _ := v.way()
	if seen < most {
		return box, geom.Rect{}
	}
	by := v.PointTo(geom.NewPoint(comes, 0), content).Sub(v.PointTo(geom.Point{}, content))
	box.Point, clip.Point = box.Point.Add(by), clip.Point.Add(by)
	return box, clip
}
