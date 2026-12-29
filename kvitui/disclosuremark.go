package kvitui

import (
	"time"

	"github.com/kvit-s/kvit-ui/kvitui/icons"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/pathop"
	"github.com/richardwilkes/unison/enums/role"
)

// DisclosureMark is the turning chevron of a Disclosure, for a row that
// opens in place. The row takes the press and tells a screen reader whether
// it is expanded. Use DisclosureName to put the mark after a label or link.
type DisclosureMark struct {
	unison.Panel
	ui *UI
	disclosureMotion
}

// NewDisclosureMark returns a closed chevron.
func NewDisclosureMark(ui *UI) *DisclosureMark {
	m := &DisclosureMark{ui: ui}
	m.Self = m
	m.Accessibility.Role = role.None
	m.SetSizer(func(geom.Size) (geom.Size, geom.Size, geom.Size) {
		side := ui.disclosureMarkSide()
		if m.Hidden {
			side = 0
		}
		size := geom.NewSize(side, side)
		return size, size, size
	})
	m.DrawCallback = func(gc *unison.Canvas, _ geom.Rect) {
		r := m.ContentRect(false)
		side := min(ui.disclosureMarkSide(), r.Width, r.Height)
		ui.DrawDisclosureMark(gc, geom.NewRect(r.CenterX()-side/2, r.CenterY()-side/2, side, side), m.open)
	}
	return m
}

// Expanded reports the row's state even while the chevron is turning.
func (m *DisclosureMark) Expanded() bool { return m.expanded }

// SetExpanded turns the chevron down when open and right when closed.
// With reduced motion the change is immediate.
func (m *DisclosureMark) SetExpanded(expanded bool) {
	if m.expanded != expanded {
		m.expanded = expanded
		m.animate(m.ui, m.AsPanel(), m.MarkForRedraw)
	}
}

// SetHidden hides or shows the mark and lays out the row again.
// In a DisclosureName the gap disappears with the mark.
func (m *DisclosureMark) SetHidden(hidden bool) {
	if m.Hidden != hidden {
		m.Hidden = hidden
		Relayout(m, false)
	}
}

func (u *UI) disclosureMarkSide() float32 {
	return float32(u.Interface.IconSize() + u.Interface.SpaceTight())
}

// DisclosureMarkRoom is the width to reserve after a name for the gap
// and the chevron together.
func (u *UI) DisclosureMarkRoom() float32 {
	return float32(u.Interface.SpaceSnug()) + u.disclosureMarkSide()
}

// DisclosureMarkBox places the chevron after the name's last visible
// character at x = nameEnd. Give it the bounds of the name column including
// the mark. The box stays inside the column even on a very narrow row.
func (u *UI) DisclosureMarkBox(column geom.Rect, nameEnd float32) geom.Rect {
	side := max(0, min(u.disclosureMarkSide(), column.Width, column.Height))
	x := max(column.X, min(nameEnd+float32(u.Interface.SpaceSnug()), column.Right()-side))
	return geom.NewRect(x, column.CenterY()-side/2, side, side)
}

// DrawDisclosureMark draws the chevron in a DisclosureMarkBox for a row
// painted by the app. Pass 0 when closed, 1 when open, or the fraction
// shown during the row's own animation.
func (u *UI) DrawDisclosureMark(gc *unison.Canvas, box geom.Rect, open float32) {
	if box.Empty() {
		return
	}
	gc.Save()
	defer gc.Restore()
	// Match the panel's clip even when the last letter ends between pixels.
	gc.ClipRect(box, pathop.Intersect, false)
	t, m := u.Theme.Tokens(), u.Interface
	painterFor(gc, u).roundTint(box, float32(m.RadiusControl()), t.TextPrimary, 0.09)
	size := min(float32(m.IconSizeSmall()), box.Width)
	name := "chevron-right"
	if open >= 1 {
		name = "chevron-down"
	}
	if g, ok := icons.Glyph(name); ok {
		if open > 0 && open < 1 {
			gc.Translate(box.Center())
			gc.Rotate(90 * open)
			box.X, box.Y = -box.Width/2, -box.Height/2
		}
		drawGlyph(gc, u, g, size, t.TextSecondary, box)
	}
}

// disclosureMotion keeps a separate mark on the same timing as a section.
// A section changes height on each frame. A mark only needs a redraw.
type disclosureMotion struct {
	expanded, moving bool
	open, from       float32
	start            time.Time
}

func disclosureOpen(expanded bool) float32 {
	if expanded {
		return 1
	}
	return 0
}

func (d *disclosureMotion) animate(ui *UI, p *unison.Panel, update func()) {
	// Reverse from the last frame drawn, even if a frame is pending.
	d.from, d.start = d.open, ui.now()
	if ui.Theme.MotionScale() == 0 || p.Window() == nil || p.Hidden {
		d.open = disclosureOpen(d.expanded)
		update()
		return
	}
	if d.moving {
		return
	}
	d.moving = true
	var step func()
	step = func() {
		target := disclosureOpen(d.expanded)
		t := ui.course(140*time.Millisecond, fold(d.expanded))(ui.now().Sub(d.start))
		if t >= 1 || p.Window() == nil || p.Hidden {
			d.open, d.moving = target, false
		} else {
			d.open = d.from + (target-d.from)*float32(t)
			unison.InvokeTaskAfter(step, frameTime)
		}
		update()
	}
	unison.InvokeTaskAfter(step, frameTime)
}
