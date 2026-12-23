package text

import (
	"math"
	"strings"
	"sync/atomic"

	gfont "github.com/go-text/typesetting/font"
	cfont "github.com/richardwilkes/canvas/font"
	"github.com/richardwilkes/canvas/textblob"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/paintstyle"
)

// Unison converts a colour for drawing.
func (c Color) Unison() unison.Color {
	return unison.ARGB(float32(c.A)/255, int(c.R), int(c.G), int(c.B))
}

type fontKey struct {
	loc  gfont.FontID
	size float32
}

// font returns the canvas font for a face at a size, from a cache.
func (f *Fonts) font(face *gfont.Face, size float32) *cfont.Font {
	if f.sized == nil {
		f.sized = map[fontKey]*cfont.Font{}
	}
	key := fontKey{f.fm.FontLocation(face.Font), size}
	if cf, ok := f.sized[key]; ok {
		return cf
	}
	tf, err := f.typeface(face)
	if err != nil {
		return nil
	}
	cf := cfont.NewFont(tf, size, 1, 0)
	cf.SetSubpixel(true)
	cf.SetForceAutoHinting(true)
	cf.SetHinting(cfont.HintingNone)
	f.sized[key] = cf
	return cf
}

// DrawnLine is one line of text a Layout drew: its words, and where they are
// in the canvas's device coordinates, cut to the part its clip lets show.
type DrawnLine struct {
	Words string
	Where geom.Rect
}

// lineRecorder, when set, is told of every line of text a Layout draws.
var lineRecorder atomic.Pointer[func(DrawnLine)]

// RecordLines has every line of text a Layout draws from now on told to f,
// until RecordLines(nil). A test uses it to learn which words a window draws
// and where; drawing does not depend on it. A line wholly clipped away is
// not told.
func RecordLines(f func(DrawnLine)) {
	if f == nil {
		lineRecorder.Store(nil)
		return
	}
	lineRecorder.Store(&f)
}

// recordLine tells the line recorder, when there is one, of a line drawn
// with its top-left corner at (x, y).
func (l *Layout) recordLine(gc *unison.Canvas, ln *line, x, y float32) {
	rec := lineRecorder.Load()
	if rec == nil || len(ln.runs) == 0 {
		return
	}
	words := strings.TrimSpace(string(l.runes[ln.start:ln.end]))
	if words == "" {
		return
	}
	left, right := ln.runs[0].x, ln.runs[0].x+ln.runs[0].width
	for _, r := range ln.runs[1:] {
		left, right = min(left, r.x), max(right, r.x+r.width)
	}
	local := geom.NewRect(x+left, y+ln.top, right-left, ln.height).Intersect(gc.ClipBounds())
	if local.Empty() {
		return
	}
	m := gc.Matrix()
	a := m.TransformPoint(local.Point)
	b := m.TransformPoint(geom.NewPoint(local.X+local.Width, local.Y+local.Height))
	(*rec)(DrawnLine{Words: words, Where: geom.NewRect(min(a.X, b.X), min(a.Y, b.Y), max(a.X, b.X)-min(a.X, b.X),
		max(a.Y, b.Y)-min(a.Y, b.Y))})
}

// reach is further than any glyph of the layout reaches out of its line: two
// ems of the largest text in it, and as far as text is raised or lowered.
func (l *Layout) reach() float32 {
	var most float32
	for _, st := range l.styles {
		most = max(most, 2*st.Size+max(st.Rise, -st.Rise))
	}
	return most
}

// Draw draws the layout with its top-left corner at (x, y). Of a layout of
// several lines it draws those the canvas's clip lets show, so a long text
// inside a scrolling region costs what the lines in view cost.
func (l *Layout) Draw(gc *unison.Canvas, x, y float32) {
	l.fonts.mu.Lock()
	defer l.fonts.mu.Unlock()
	top, bottom := float32(math.Inf(-1)), float32(math.Inf(1))
	if len(l.lines) > 1 {
		clip, reach := gc.ClipBounds(), l.reach()
		top, bottom = clip.Y-reach, clip.Bottom()+reach
	}
	for i := range l.lines {
		ln := &l.lines[i]
		if y+ln.top+ln.height < top || y+ln.top > bottom {
			continue
		}
		l.recordLine(gc, ln, x, y)
		for _, r := range ln.runs {
			if bg := l.styles[ln.span+r.style].Background; bg.A > 0 {
				rect := geom.NewRect(x+r.x, y+ln.top, r.width, ln.height)
				gc.DrawRect(rect, bg.Unison().Paint(gc, rect, paintstyle.Fill))
			}
		}
		for _, r := range ln.runs {
			st := l.styles[ln.span+r.style]
			origin := geom.NewPoint(x+r.x, y+ln.baseline-st.Rise)
			paint := st.Color.Unison().Paint(gc, geom.Rect{}, paintstyle.Fill)
			if len(r.out.Glyphs) > 0 && !st.Box.on() {
				if cf := l.fonts.font(r.out.Face, toF(r.out.Size)); cf != nil {
					b := textblob.NewBuilder()
					buf := b.AllocRunPos(cf, len(r.out.Glyphs), nil)
					var cx float32
					for i, g := range r.out.Glyphs {
						buf.Glyphs[i] = uint16(g.GlyphID)
						buf.Pos[2*i] = cx + toF(g.XOffset)
						buf.Pos[2*i+1] = -toF(g.YOffset)
						cx += toF(g.XAdvance)
					}
					if blob := b.Make(); blob != nil {
						gc.DrawTextBlob(blob, origin, paint)
					}
				}
			}
			if (st.Underline || st.Strike) && !st.Box.on() {
				thick := max(1, st.Size/14)
				line := st.Color.Unison().Paint(gc, geom.Rect{}, paintstyle.Stroke)
				line.SetStrokeWidth(thick)
				if st.Underline {
					uy := origin.Y + max(thick, st.Size*0.1)
					gc.DrawLine(geom.NewPoint(origin.X, uy), geom.NewPoint(origin.X+r.width, uy), line)
				}
				if st.Strike {
					sy := origin.Y - st.Size*0.28
					gc.DrawLine(geom.NewPoint(origin.X, sy), geom.NewPoint(origin.X+r.width, sy), line)
				}
			}
		}
	}
}
