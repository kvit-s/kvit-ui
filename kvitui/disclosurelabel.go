package kvitui

import (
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

func (u *UI) disclosureLabel(row geom.Rect, left, right float32, words []text.Span, opens bool) disclosureLabel {
	out := disclosureLabel{end: left}
	room := right - left
	if opens {
		room -= u.DisclosureMarkRoom()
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
		row.X, row.Width = left, right-left
		out.mark = u.DisclosureMarkBox(row, out.end)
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
	p.ui.DrawDisclosureMark(p.gc, l.mark, open)
}
