package kvitui

import (
	"github.com/kvit-s/kvit-ui/kvitui/icons"
	"github.com/kvit-s/kvit-ui/kvitui/text"
	"github.com/richardwilkes/toolbox/v2/geom"
)

// disclosureLabel places the chevron just after the name, including when
// the name ends in an ellipsis. The sidebar uses the same box for a press.
type disclosureLabel struct {
	line *text.Layout
	at   geom.Point
	mark geom.Rect
	end  float32
}

// disclosureMarkRoom includes the gap between the last letter and the chevron.
func (u *UI) disclosureMarkRoom() float32 {
	m := u.Interface
	return float32(m.SpaceSnug() + m.IconSize() + m.SpaceTight())
}

func (u *UI) disclosureLabel(row geom.Rect, left, right float32, words []text.Span, opens bool) disclosureLabel {
	m := u.Interface
	out := disclosureLabel{end: left}
	room := right - left
	if opens {
		room -= u.disclosureMarkRoom()
	}
	// Zero means unlimited to Layout. Even a positive width can be
	// narrower than the ellipsis itself.
	if room > 0 {
		line := u.Fonts.Layout(words, text.Options{MaxWidth: room, Elide: true})
		if w, h := line.Size(); w <= room {
			out.line = line
			out.at = geom.NewPoint(left, row.CenterY()-h/2)
			out.end += w
		}
	}
	if opens {
		side := min(float32(m.IconSize()+m.SpaceTight()), row.Height, max(0, right-left))
		x := min(out.end+float32(m.SpaceSnug()), right-side)
		out.mark = geom.NewRect(x, row.CenterY()-side/2, side, side)
		out.end = out.mark.Right()
	}
	return out
}

func (l disclosureLabel) shortened(words string) bool {
	return words != "" && (l.line == nil || l.line.Text() != words)
}

func (l disclosureLabel) draw(p painter, open float32) {
	if l.line != nil {
		l.line.Draw(p.gc, l.at.X, l.at.Y)
	}
	if l.mark.Empty() {
		return
	}
	t, m := p.ui.Theme.Tokens(), p.ui.Interface
	p.roundTint(l.mark, float32(m.RadiusControl()), t.TextPrimary, 0.09)
	size := min(float32(m.IconSizeSmall()), l.mark.Width)
	name := "chevron-right"
	if open == 1 {
		name = "chevron-down"
	}
	if g, ok := icons.Glyph(name); ok {
		box := l.mark
		if open > 0 && open < 1 {
			p.gc.Save()
			defer p.gc.Restore()
			p.gc.Translate(box.Center())
			p.gc.Rotate(90 * open)
			box.X, box.Y = -box.Width/2, -box.Height/2
		}
		drawGlyph(p.gc, p.ui, g, size, t.TextSecondary, box)
	}
}

func disclosureOpen(expanded bool) float32 {
	if expanded {
		return 1
	}
	return 0
}
