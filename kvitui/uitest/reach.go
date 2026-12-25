package uitest

import (
	"fmt"
	"math"
	"strings"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
)

// Reach lists what a reader cannot get to on a window's screen as it is laid
// out now (LAY-3): a control, a scroll view or a popup that the panels around
// it, or the window's own edge, cut off where nothing scrolls it into view.
// Inside a scroll view, a Region's or the Sidebar's, a control may lie outside
// what is shown, since scrolling brings it in; the scroll view itself must not
// be cut off. A panel of an app's own that scrolls one of its children itself
// is read as a scroll view when it says which child, as a kvitui.Scroller. A
// popup that hangs from something in a scroll view that is out of sight, as a
// menu pinned beside a sample further down a page does, moves with it and
// comes into view as it is scrolled to, so it is read only while what it hangs
// from is in sight. A control cut off is reported once, not with every panel
// inside it, and not when the part cut off is blank, as it is of a tile whose
// row is wider than the strip it is in (cutBlank). Call it on the interface's
// thread, as Session.Do does.
func Reach(w *kvitui.Window) []Problem {
	c := &reachCheck{form: w.UI().Form().String(), popups: map[*unison.Panel]bool{}, viewports: map[*unison.Panel]bool{},
		moving: map[*unison.Panel]bool{}}
	root := w.Content()
	window := root.RectToRoot(root.ContentRect(false))
	for _, p := range w.Popups() {
		if a := p.Anchor; a != nil && scrolled(a.AsPanel()) && !inside(a.AsPanel().RectToRoot(a.AsPanel().ContentRect(true)), window) {
			c.moving[p.Panel.AsPanel()] = true
			continue
		}
		c.popups[p.Panel.AsPanel()] = true
	}
	c.walk(root, edges{box: window, by: root, window: true})
	return c.out
}

// scrolled reports whether a panel is inside a scroll view: a Region's or
// another unison scroll panel's content, a Sidebar's places, or the child a
// kvitui.Scroller scrolls.
func scrolled(p *unison.Panel) bool {
	for q := p; q != nil && q.Parent() != nil; q = q.Parent() {
		switch v := q.Parent().Self.(type) {
		case *unison.ScrollPanel:
			if q == v.ContentView() {
				return true
			}
		case *kvitui.Sidebar:
			if rows := v.Rows(); len(rows) > 0 && rows[0].Parent() == q {
				return true
			}
		case kvitui.Scroller:
			if q == v.ScrolledChild() {
				return true
			}
		}
	}
	return false
}

// scrolledChild is the child a panel says it scrolls itself, as a
// kvitui.Scroller does, or nil.
func scrolledChild(p *unison.Panel) *unison.Panel {
	if v, ok := p.Self.(kvitui.Scroller); ok {
		return v.ScrolledChild()
	}
	return nil
}

// edges are the bounds within which a panel can be seen: the box its
// ancestors leave, and the panel that last narrowed it.
type edges struct {
	box    geom.Rect
	by     *unison.Panel
	window bool // the window's own edge is what narrowed it
	open   bool // inside a scroll view: no bound but the panels below it
}

type reachCheck struct {
	form      string
	out       []Problem
	popups    map[*unison.Panel]bool
	viewports map[*unison.Panel]bool
	moving    map[*unison.Panel]bool // popups that come into view with what they hang from
}

// slack is how far, in logical pixels, a panel may pass its bounds before it
// counts as cut off, for the rounding of a layout to whole pixels.
const slack = 1

func (c *reachCheck) walk(p *unison.Panel, in edges) {
	if p.Hidden || c.moving[p] {
		return
	}
	box := p.RectToRoot(p.ContentRect(true))
	if box.Width <= 0 || box.Height <= 0 {
		// Folded away on purpose, as a closed disclosure's body is.
		return
	}
	switch v := p.Self.(type) {
	case *unison.ScrollPanel:
		c.viewports[v.ContentView()] = true
	case *kvitui.Sidebar:
		if rows := v.Rows(); len(rows) > 0 && rows[0].Parent() != nil {
			c.viewports[rows[0].Parent()] = true
		}
	}
	if c.reached(p) && !in.open && !inside(box, in.box) && !c.cutBlank(p, box, in.box) {
		c.out = append(c.out, Problem{Rule: "LAY-3", Where: reachName(p), What: cutWhere(box, in), Form: c.form})
		return
	}
	next := in
	switch {
	case c.viewports[p]:
		// What the scroll view holds may be anywhere: scrolling brings it in.
		next = edges{open: true}
	case in.open:
		next = edges{box: box, by: p}
	default:
		if cut := in.box.Intersect(box); cut != in.box {
			next = edges{box: cut, by: p}
		}
	}
	own := scrolledChild(p)
	for _, child := range p.Children() {
		if child == own {
			// The panel moves this child itself, so it may lie anywhere, and
			// what it holds is bounded by its own box. The panel's other
			// children, such as the bar, stay where they are.
			c.walk(child, edges{open: true})
			continue
		}
		c.walk(child, next)
	}
}

// reached reports whether a panel is something a reader must be able to get
// to: a control that takes the keyboard or a press, a scroll view, or a popup.
func (c *reachCheck) reached(p *unison.Panel) bool {
	return c.popups[p] || p.Focusable() || holdsMore(p)
}

// holdsMore reports whether a panel holds more than it draws now: a scroll
// view, a list that scrolls, a dialog, or a panel that scrolls a child itself.
func holdsMore(p *unison.Panel) bool {
	switch p.Self.(type) {
	case *unison.ScrollPanel, *kvitui.Region, *kvitui.Sidebar, *kvitui.Table, *kvitui.Tree, *kvitui.Dialog:
		return true
	}
	return scrolledChild(p) != nil
}

// maxBlankLook is the most pixels of a control cutBlank draws to look at.
const maxBlankLook = 16 << 20

// cutBlank reports whether the part of a control that its bounds cut off has
// nothing drawn in it, so that all there is to read and press is in sight. It
// draws the control by itself and looks. It never says so of what may show
// something there later:
//
//   - a scroll view, a table, a dialog or a popup, which hold more than they
//     draw now;
//   - a control that draws nothing at all now, as one shown only under the
//     pointer does;
//   - a control that the panels around it draw larger or smaller than it is,
//     which the picture made here would not show;
//   - the end or the bottom of a control that takes typing, which more text
//     would fill. The margin before its text stays blank.
func (c *reachCheck) cutBlank(p *unison.Panel, box, bounds geom.Rect) bool {
	if c.popups[p] || holdsMore(p) || box.Intersect(bounds).Empty() || scaledAround(p) {
		return false
	}
	if p.RuneTypedCallback != nil && (box.Right() > bounds.Right()+slack || box.Bottom() > bounds.Bottom()+slack) {
		return false
	}
	wide, high := int(math.Ceil(float64(box.Width))), int(math.Ceil(float64(box.Height)))
	if wide*high > maxBlankLook {
		return false
	}
	const points = 72 // the dots per inch unison counts as one pixel to one
	drawn, err := unison.NewImageFromDrawing(wide, high, points, func(gc *unison.Canvas) {
		// The box to draw is in the panel's own coordinates, before its
		// scale, so a panel drawn smaller needs more than its size in box.
		p.Draw(gc, p.ContentRect(true))
	})
	if err != nil {
		return false
	}
	pic, err := drawn.ToNRGBA()
	if err != nil {
		return false
	}
	seen := bounds
	seen.X -= box.X + slack
	seen.Y -= box.Y + slack
	seen.Width += 2 * slack
	seen.Height += 2 * slack
	some := false
	for y := range high {
		for x := range wide {
			if pic.NRGBAAt(x, y).A == 0 {
				continue
			}
			if !geom.NewPoint(float32(x)+0.5, float32(y)+0.5).In(seen) {
				return false
			}
			some = true
		}
	}
	return some
}

// scaledAround reports whether the panels around a panel draw it at another
// size than its frame's. It reads their scales: the size of the panel's box in
// the window differs from the frame's by a rounding error too, when the panel
// stands off a whole pixel, and the error grows with the distance from the
// window's corner.
func scaledAround(p *unison.Panel) bool {
	across, down := float32(1), float32(1)
	for q := p.Parent(); q != nil; q = q.Parent() {
		scale := q.Scale()
		across *= scale.X
		down *= scale.Y
	}
	return across != 1 || down != 1
}

// inside reports whether a box lies within bounds, give or take the slack.
func inside(box, bounds geom.Rect) bool {
	return box.X >= bounds.X-slack && box.Y >= bounds.Y-slack &&
		box.Right() <= bounds.Right()+slack && box.Bottom() <= bounds.Bottom()+slack
}

// cutWhere says how a box passes its bounds and what cuts it there.
func cutWhere(box geom.Rect, in edges) string {
	by := "the window's edge"
	if !in.window {
		by = "the " + panelKind(in.by) + " around it"
	}
	if box.Intersect(in.box).Empty() {
		return "out of sight, outside " + by + ", and nothing scrolls it into view"
	}
	var sides []string
	px := func(v float32) string { return fmt.Sprintf("%d px", int(math.Round(float64(v)))) }
	if d := box.Bottom() - in.box.Bottom(); d > slack {
		sides = append(sides, "its bottom "+px(d))
	}
	if d := in.box.Y - box.Y; d > slack {
		sides = append(sides, "its top "+px(d))
	}
	if d := box.Right() - in.box.Right(); d > slack {
		sides = append(sides, "its right "+px(d))
	}
	if d := in.box.X - box.X; d > slack {
		sides = append(sides, "its left "+px(d))
	}
	return strings.Join(sides, " and ") + " cut off by " + by + ", and nothing scrolls it into view"
}

// reachName names what is cut off in a problem: a control by its kind and
// words, as a Tab stop is named, and anything else by its kind.
func reachName(p *unison.Panel) string {
	switch v := p.Self.(type) {
	case *kvitui.Dialog:
		return "dialog " + quote(v.Title)
	case *kvitui.Region, *kvitui.Sidebar, *kvitui.Table, *kvitui.Tree, *unison.ScrollPanel:
		return panelKind(p)
	}
	return stopName(p)
}

// panelKind is the kind of a panel, the Kvit component it is or is part of:
// "Card", or "panel in Card" for a plain panel inside one.
func panelKind(p *unison.Panel) string {
	name := func(q *unison.Panel) (string, bool) {
		t := fmt.Sprintf("%T", q.Self)
		if strings.HasPrefix(t, "*kvitui.") {
			return strings.TrimPrefix(t, "*kvitui."), true
		}
		return t, false
	}
	if n, ok := name(p); ok {
		return n
	}
	for q := p.Parent(); q != nil; q = q.Parent() {
		if n, ok := name(q); ok {
			return "panel in " + n
		}
	}
	return "panel"
}

// CheckReach shrinks the window to the smallest size it allows, the
// interface's width and height floors (LAY-3), reads it there with Reach,
// and fails the test for every problem known does not list, as Report does.
// The window then has its size back. Call it on each screen of an app, after
// opening whatever the screen shows: a dialog, a menu, a pane.
func (s *Session) CheckReach(known ...string) {
	s.t.Helper()
	var was geom.Rect
	s.Do(func() {
		was = s.Window.ContentRect()
		m := s.UI.Interface
		s.Window.SetContentRect(geom.NewRect(was.X, was.Y, float32(m.WidthFloor()), float32(m.HeightFloor())))
	})
	s.Sync()
	var problems []Problem
	s.Do(func() {
		problems = Reach(s.Window)
		s.Window.SetContentRect(was)
	})
	s.Sync()
	Report(s.t, problems, known...)
}
