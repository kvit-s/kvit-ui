package main

import (
	"errors"
	"fmt"
	"math"

	"github.com/richardwilkes/canvas/geom"
	"github.com/richardwilkes/canvas/path"
	"github.com/richardwilkes/canvas/pathops"
	"github.com/richardwilkes/canvas/stroke"
)

// Phosphor's grid: a symbol is drawn on 256 units, y down, with 16 unit
// strokes with round caps and joins (its regular weight). The font has 1,024
// units to the em with the baseline 64 units up from the em's bottom, so a
// grid unit is four font units and the grid's top is the ascender.
const (
	grid        = 256
	strokeWidth = 16
	unitsPerEm  = 1024
	ascender    = 960
	scale       = unitsPerEm / grid
	// conicTolerance is how far, in font units, the quadratic curves the
	// font holds may stray from the circles the stroke's round parts are.
	conicTolerance = 0.25
)

// pt is a point in Phosphor's grid.
type pt struct{ x, y float32 }

// line is one stroke: a polyline through its points, each corner rounded to
// its radius (0 leaves the corner to the round join).
type line struct {
	points []pt
	radius []float32
}

// open is a stroke through points with every corner rounded to r.
func open(r float32, points ...pt) line {
	l := line{points: points}
	for range points {
		l.radius = append(l.radius, r)
	}
	return l
}

// toFont maps a grid point to the font's units: four to a grid unit, y up.
func toFont(p pt) (float32, float32) {
	return p.x * scale, ascender - p.y*scale
}

// centreLine is the drawing's lines as a path in font units.
func centreLine(lines []line) *path.Path {
	p := path.New()
	for _, l := range lines {
		p.MoveTo(toFont(l.points[0]))
		for i := 1; i < len(l.points)-1; i++ {
			x1, y1 := toFont(l.points[i])
			x2, y2 := toFont(l.points[i+1])
			p.ArcToTangent(x1, y1, x2, y2, l.radius[i]*scale)
		}
		p.LineTo(toFont(l.points[len(l.points)-1]))
	}
	return p
}

// outline strokes the lines and merges what the strokes cover into contours
// that do not overlap, each a list of TrueType points.
func outline(lines []line) ([][]ttPoint, error) {
	s := stroke.NewStroke()
	s.SetWidth(strokeWidth * scale)
	s.SetCap(stroke.CapRound)
	s.SetJoin(stroke.JoinRound)
	stroked := path.New()
	s.StrokePath(centreLine(lines), stroked)
	merged, ok := pathops.Simplify(stroked)
	if !ok {
		return nil, errors.New("the strokes could not be merged")
	}

	var contours [][]ttPoint
	var c []ttPoint
	on := func(p geom.Point) { c = append(c, ttPoint{round(p.X), round(p.Y), true}) }
	off := func(p geom.Point) { c = append(c, ttPoint{round(p.X), round(p.Y), false}) }
	it := path.NewIter(merged, true)
	for {
		verb, pts, ok := it.Next()
		if !ok {
			break
		}
		switch verb {
		case path.VerbMove:
			c = nil
			on(pts[0])
		case path.VerbLine:
			on(pts[1])
		case path.VerbQuad:
			off(pts[1])
			on(pts[2])
		case path.VerbConic:
			q, n := path.ConicToQuads(pts[:3], it.ConicWeight(), conicTolerance)
			for i := range n {
				off(q[1+2*i])
				on(q[2+2*i])
			}
		case path.VerbCubic:
			return nil, errors.New("the merged outline has a cubic curve, which TrueType cannot hold")
		case path.VerbClose:
			if c = tidy(c); len(c) >= 3 {
				contours = append(contours, c)
			}
			c = nil
		}
	}
	return orient(contours), nil
}

func round(v float32) int16 { return int16(math.Round(float64(v))) }

// tidy drops a point that repeats the one before it, and the closing point
// that repeats the first, which rounding to whole units leaves behind.
func tidy(c []ttPoint) []ttPoint {
	var out []ttPoint
	for _, p := range c {
		if k := len(out) - 1; k >= 0 && out[k].x == p.x && out[k].y == p.y {
			out[k].on = out[k].on || p.on
			continue
		}
		out = append(out, p)
	}
	for len(out) > 1 && out[0].x == out[len(out)-1].x && out[0].y == out[len(out)-1].y {
		out[0].on = out[0].on || out[len(out)-1].on
		out = out[:len(out)-1]
	}
	return out
}

// orient turns the contours to Phosphor's direction: an outside contour
// anticlockwise with y up, a hole clockwise. A contour is a hole when an odd
// number of others hold it; merging leaves no two crossing, so one point
// says whether a contour lies in another.
func orient(contours [][]ttPoint) [][]ttPoint {
	for i, c := range contours {
		depth := 0
		for j, o := range contours {
			if i != j && inside(c[0], o) {
				depth++
			}
		}
		if hole := depth%2 == 1; (area(c) < 0) != hole {
			for a, z := 0, len(c)-1; a < z; a, z = a+1, z-1 {
				c[a], c[z] = c[z], c[a]
			}
		}
	}
	return contours
}

// inside says whether p lies in the polygon through c's points, its curves
// taken as their control polygons, near enough for contours that do not
// cross.
func inside(p ttPoint, c []ttPoint) bool {
	in := false
	for i, a := range c {
		b := c[(i+1)%len(c)]
		if (a.y > p.y) != (b.y > p.y) {
			x := float64(a.x) + float64(p.y-a.y)*float64(b.x-a.x)/float64(b.y-a.y)
			if float64(p.x) < x {
				in = !in
			}
		}
	}
	return in
}

// area is a contour's signed area through its points, positive when it runs
// anticlockwise with y up.
func area(c []ttPoint) float64 {
	var a float64
	for i, p := range c {
		q := c[(i+1)%len(c)]
		a += float64(p.x)*float64(q.y) - float64(q.x)*float64(p.y)
	}
	return a / 2
}

// ttPoint is a point of a TrueType contour, in font units, on the curve or
// the control point of a quadratic one.
type ttPoint struct {
	x, y int16
	on   bool
}

// encodeGlyph writes contours as a simple glyph with no instructions, padded
// to four bytes, and returns it with its left side bearing.
func encodeGlyph(contours [][]ttPoint) ([]byte, int16, error) {
	if len(contours) == 0 {
		return nil, 0, errors.New("no contours")
	}
	xMin, yMin, xMax, yMax := int16(math.MaxInt16), int16(math.MaxInt16), int16(math.MinInt16), int16(math.MinInt16)
	var pts []ttPoint
	g := be.AppendUint16(nil, uint16(len(contours)))
	g = append(g, make([]byte, 8)...)
	for _, c := range contours {
		pts = append(pts, c...)
		g = be.AppendUint16(g, uint16(len(pts)-1))
	}
	for _, p := range pts {
		xMin, xMax = min(xMin, p.x), max(xMax, p.x)
		yMin, yMax = min(yMin, p.y), max(yMax, p.y)
	}
	if xMin < 0 || xMax > unitsPerEm || yMin < ascender-unitsPerEm || yMax > ascender {
		return nil, 0, fmt.Errorf("the outline (%d,%d)-(%d,%d) leaves the em", xMin, yMin, xMax, yMax)
	}
	be.PutUint16(g[2:], uint16(xMin))
	be.PutUint16(g[4:], uint16(yMin))
	be.PutUint16(g[6:], uint16(xMax))
	be.PutUint16(g[8:], uint16(yMax))
	g = be.AppendUint16(g, 0) // no instructions

	const (
		onCurve  = 0x01
		xShort   = 0x02
		yShort   = 0x04
		xSamePos = 0x10
		ySamePos = 0x20
	)
	var flags, xs, ys []byte
	var px, py int16
	for _, p := range pts {
		var fl byte
		if p.on {
			fl |= onCurve
		}
		dx, dy := p.x-px, p.y-py
		px, py = p.x, p.y
		fl, xs = coord(fl, dx, xShort, xSamePos, xs)
		fl, ys = coord(fl, dy, yShort, ySamePos, ys)
		flags = append(flags, fl)
	}
	g = append(g, flags...)
	g = append(g, xs...)
	g = append(g, ys...)
	for len(g)%4 != 0 {
		g = append(g, 0)
	}
	return g, xMin, nil
}

// coord writes one coordinate's change in the shortest form TrueType has:
// nothing when it is zero, a byte and a sign flag when it fits one, two
// bytes otherwise.
func coord(fl byte, d int16, short, samePos byte, out []byte) (byte, []byte) {
	switch {
	case d == 0:
		return fl | samePos, out
	case d > -256 && d < 256:
		fl |= short
		if d > 0 {
			fl |= samePos
		} else {
			d = -d
		}
		return fl, append(out, byte(d))
	default:
		return fl, be.AppendUint16(out, uint16(d))
	}
}
