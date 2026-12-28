package kvitui

import (
	"cmp"
	"math"
	"slices"
	"strconv"
	"time"

	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/pathop"
)

// rowMoves moves the rows of a component that draws all its rows in one panel
// to their new places when their order changes, as a Transition does for rows
// that are panels of their own. It knows a row by its key, remembers where each
// one was last drawn, and draws it from there to where it belongs. A new row
// fades in, and one that was removed shrinks a little and fades before the
// others close the gap. Only the drawing moves: a row takes the pointer and the
// keyboard in its new place from the start.
//
// It looks at the rows in view and at as many again above and below them, so
// it costs a table of a quarter of a million rows what it costs a short one.
type rowMoves struct {
	seen     map[string]seenRow
	from, to int // the rows seen were these, to not included
	count    int // of this many
	rowH     float32

	started time.Time
	how     tokens.Motion      // of the rows that go to other places
	enter   tokens.Motion      // of the new ones, which wait until those removed are gone
	away    map[string]offset  // how far each row set out from its place, nil while none is on its way
	fresh   map[string]bool    // the new rows
	gone    map[string]goneRow // the rows removed, while they fade
	waiting bool               // another frame is asked for
	// again sets the rows out for their places though their order is the same,
	// as when a row that was dragged is let go.
	again bool
}

// offset is how far a row is from its place, across the view and down it.
type offset struct{ x, y float32 }

type seenRow struct {
	row    int
	at     offset // where it was drawn, from the top left of the view
	inView bool
	kept   any
}

// goneRow is a row that was removed.
type goneRow struct {
	seenRow
	top  float32 // from the top of the first row, so that it scrolls with the others
	left time.Time
}

// rowView is the rows as they stand now.
type rowView struct {
	height, scroll float32 // the view's height, and how far it is scrolled
	rowH           float32
	count          int
	key            func(row int) string
	// keep gives what it takes to draw a row in view once it is removed.
	keep func(row int) any
	// lifted is the row under the pointer in a drag, or -1, and at where it is.
	lifted int
	at     offset
	// taken is the key of the row being dragged, which is not removed where it
	// is missing.
	taken string
}

// movingRow is how one row is drawn on its way.
type movingRow struct {
	row    int
	by     offset  // how far it is from its place
	share  float32 // how much of a row there is that comes or goes
	lifted bool
	gone   any // what the component kept of a row that was removed
}

// places are the rows to draw now, the lowest first, or nil while they all
// stand in their places. It is asked once a frame.
func (m *rowMoves) places(ui *UI, p *unison.Panel, v rowView, how tokens.Motion) []movingRow {
	if v.rowH <= 0 || v.height <= 0 || v.lifted < 0 && (ui.Theme.MotionScale() == 0 || p.Window() == nil) {
		*m = rowMoves{waiting: m.waiting}
		return nil
	}
	span := int(math.Ceil(float64(v.height / v.rowH)))
	first := int(v.scroll / v.rowH)
	from, to := max(0, first-span), min(v.count, first+2*span+1)
	keys := make([]string, 0, max(0, to-from))
	used := make(map[string]int, max(0, to-from))
	for row := from; row < to; row++ {
		key := v.key(row)
		used[key]++
		if n := used[key]; n > 1 {
			key += "\x00" + strconv.Itoa(n)
		}
		keys = append(keys, key)
	}
	rest := func(row int) float32 { return float32(row)*v.rowH - v.scroll }
	now := ui.now()

	switch {
	case m.rowH != v.rowH || ui.Theme.MotionScale() == 0:
		m.away, m.fresh, m.gone = nil, nil, nil
	case len(m.seen) > 0:
		removed := m.removed(keys, v)
		if m.changed(keys, from, v.count, len(removed) > 0) {
			m.set(keys, removed, v, from, rest, now)
			m.how, m.enter = how, how
			// What was removed is seen to go before the gap closes, and
			// before something new stands there.
			for _, g := range m.gone {
				m.how.Wait = max(m.how.Wait, how.Wait+gapWait-now.Sub(g.left))
				m.enter.Wait = max(m.enter.Wait, how.Wait+leaveLength-now.Sub(g.left))
			}
		}
	}
	m.again = false
	at, entered := float32(1), float32(1)
	if m.away != nil {
		since := now.Sub(m.started)
		at, entered = float32(m.how.At(since)), float32(m.enter.At(since))
		if at >= 1 && (entered >= 1 || len(m.fresh) == 0) {
			m.away, m.fresh = nil, nil
		}
	}

	seen := make(map[string]seenRow, len(keys))
	var out []movingRow
	for i, key := range keys {
		row := from + i
		by := m.away[key]
		place := movingRow{row: row, by: offset{by.x * (1 - at), by.y * (1 - at)}, share: 1}
		if m.fresh[key] {
			place.share = entered
		}
		if row == v.lifted {
			place = movingRow{row: row, by: offset{v.at.x, v.at.y - rest(row)}, share: 1, lifted: true}
		}
		top := rest(row) + place.by.y
		old := seenRow{row: row, at: offset{place.by.x, top}, inView: top < v.height && top+v.rowH > 0}
		if old.inView {
			if v.keep != nil {
				old.kept = v.keep(row)
			}
			if place.share > 0 {
				out = append(out, place)
			}
		}
		seen[key] = old
	}
	for key, g := range m.gone {
		share := 1 - float32(now.Sub(g.left))/float32(leaveLength)
		if share <= 0 {
			delete(m.gone, key)
			continue
		}
		out = append(out, movingRow{row: g.row, by: offset{g.at.x, g.top - float32(g.row)*v.rowH}, share: min(1, share), gone: g.kept})
	}
	m.seen, m.from, m.to, m.count, m.rowH = seen, from, to, v.count, v.rowH
	if m.away != nil || len(m.gone) > 0 {
		m.nextFrame(p)
	} else if v.lifted < 0 {
		return nil
	}
	// What goes, then what stays, then what is new, then what moves, the
	// farthest on top, and the row in the reader's hand over all of them.
	order := func(p movingRow) float32 {
		switch {
		case p.gone != nil:
			return -1
		case p.lifted:
			return float32(math.Inf(1))
		case p.by != offset{}:
			return 1 + float32(math.Abs(float64(p.by.y)))
		case p.share < 1:
			return 1
		}
		return 0
	}
	slices.SortStableFunc(out, func(a, b movingRow) int {
		return cmp.Or(cmp.Compare(order(a), order(b)), cmp.Compare(a.row, b.row))
	})
	return out
}

// removed are the rows that were in view and are no longer among the rows. When
// there are as many rows as before, as after a sort, a row that is missing has
// gone out of view.
func (m *rowMoves) removed(keys []string, v rowView) map[string]seenRow {
	if v.count >= m.count || v.keep == nil {
		return nil
	}
	out := map[string]seenRow{}
	for key, old := range m.seen {
		if old.inView && key != v.taken && !slices.Contains(keys, key) {
			out[key] = old
		}
	}
	return out
}

// set sets the rows out from where they were drawn.
func (m *rowMoves) set(keys []string, removed map[string]seenRow, v rowView, from int, rest func(row int) float32, now time.Time) {
	m.away, m.fresh, m.started = map[string]offset{}, map[string]bool{}, now
	for i, key := range keys {
		if old, ok := m.seen[key]; !ok {
			m.fresh[key] = true
		} else if by := (offset{old.at.x, old.at.y - rest(from+i)}); by != (offset{}) {
			m.away[key] = by
		}
		delete(m.gone, key)
	}
	if m.gone == nil {
		m.gone = map[string]goneRow{}
	}
	for key, old := range removed {
		m.gone[key] = goneRow{seenRow: old, top: old.at.y + v.scroll, left: now}
	}
}

// rename gives a row another key, so that it is still the row that was seen.
func (m *rowMoves) rename(from, to string) {
	if row, ok := m.seen[from]; ok && from != to {
		delete(m.seen, from)
		m.seen[to] = row
	}
}

// nextFrame has p drawn again, unless a request for that waits already.
func (m *rowMoves) nextFrame(p *unison.Panel) {
	if m.waiting {
		return
	}
	m.waiting = true
	unison.InvokeTaskAfter(func() {
		m.waiting = false
		if p.Window() != nil {
			p.MarkForRedraw()
		}
	}, frameTime)
}

// changed reports whether the rows are in another order than they were seen
// in, or are not the same ones. Rows that only come into view are no change,
// and neither is a view none of whose rows is left while there are others, as
// when a table shows something else altogether.
func (m *rowMoves) changed(keys []string, from, count int, removed bool) bool {
	changed, stays := m.again || removed, m.again || count == 0
	for i, key := range keys {
		row := from + i
		old, ok := m.seen[key]
		switch {
		case ok:
			changed = changed || old.row != row
			stays = stays || old.inView
		case row >= m.from && row < m.to, row >= m.count && count > m.count:
			changed = true
		}
	}
	return changed && stays
}

// drawRows draws the rows on their way. view is where they show, box a row's
// place in it, ground draws a share of what the rows stand on, which keeps the
// words of a row from showing through one that passes over it, and draw draws a
// row in its place.
func (u *UI) drawRows(gc *unison.Canvas, view geom.Rect, places []movingRow, box func(row int) geom.Rect,
	ground func(box geom.Rect, share float32), draw func(p movingRow)) {
	gc.Save()
	defer gc.Restore()
	gc.ClipRect(view, pathop.Intersect, false)
	for _, p := range places {
		at := box(p.row)
		gc.Save()
		gc.Translate(geom.NewPoint(p.by.x, p.by.y))
		if p.by != (offset{}) && !p.lifted {
			ground(at, 1)
		}
		gc.Save()
		if p.gone != nil {
			less := min(1-leaveScale, 2*leaveMost*float32(u.Interface.Scale())/at.Width)
			size := 1 - less*(1-p.share)
			gc.Translate(at.Center())
			gc.Scale(geom.NewPoint(size, size))
			gc.Translate(geom.Point{}.Sub(at.Center()))
		}
		draw(p)
		gc.Restore()
		if p.share < 1 {
			ground(at, 1-p.share)
		}
		gc.Restore()
	}
}

// groundUnder is the ground a panel stands on, as the panels around it say. A
// sidebar's own changes when the rail opens over the page.
func groundUnder(p *unison.Panel) Ink {
	for a := p.Parent(); a != nil; a = a.Parent() {
		if p, ok := a.Self.(interface{ standsOn() Ink }); ok {
			if ink := p.standsOn(); ink != nil {
				return ink
			}
		}
	}
	return InkWindowBackground
}

// drawUnder draws a share of a ground in a box of a panel, leaving out the
// outline of the layer a look sets the window's body on.
func (u *UI) drawUnder(gc *unison.Canvas, p *unison.Panel, box geom.Rect, ground Ink, share float32) {
	w := u.windowOf(p)
	gc.Save()
	defer gc.Restore()
	if w != nil && within(p, w.stage) {
		if layer, radius, ok := w.layer(); ok {
			layer.Point = p.PointFromRoot(w.Content().PointToRoot(layer.Point))
			gc.ClipRect(layer.Inset(geom.NewUniformInsets(float32(u.Interface.Hairline()))), pathop.Intersect, false)
			// Only the corner beside the sidebar is inside the window.
			gc.ClipRect(geom.Rect{Point: layer.Point, Size: geom.NewSize(radius, radius)}, pathop.Difference, false)
		}
	}
	painterFor(gc, u).fillTint(box, ground.Of(u), share)
}
