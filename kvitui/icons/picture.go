package icons

import (
	"image"
	"image/color"
	"math"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"
)

const (
	// discShare is how much of a disc's width the symbol on it takes: its
	// square then stays inside the circle.
	discShare = 0.66
	// arcHandle is how far along the tangent a cubic curve's control points
	// lie for a quarter of a circle of radius 1.
	arcHandle = 0.5522847498
)

var parsed = sync.OnceValues(func() (*sfnt.Font, error) { return sfnt.Parse(Font) })

// Picture draws a symbol into a picture size pixels square, without a window,
// for what the desktop shows outside one, such as a notification
// (platform.Notification.Icon). The name is a meaning name or a Phosphor name,
// as for Glyph, and the result is nil and false when it is neither.
//
// The symbol is drawn in ink on a disc filled with ground, so it can be read
// whatever is behind the picture. With a nil ground there is no disc, and the
// symbol takes the whole picture. Draw each size needed rather than scaling
// one, since the strokes are thin.
func Picture(name string, size int, ink, ground color.Color) (image.Image, bool) {
	r, ok := Glyph(name)
	if !ok || size <= 0 {
		return nil, false
	}
	f, err := parsed()
	if err != nil {
		return nil, false
	}
	var b sfnt.Buffer
	glyph, err := f.GlyphIndex(&b, r)
	if err != nil || glyph == 0 {
		return nil, false
	}
	side := size
	if ground != nil {
		// As even or odd as the picture, so that its margins are whole pixels.
		side = int(math.Round(float64(size) * discShare))
		side += (size - side) % 2
	}
	em := fixed.I(side)
	metrics, err := f.Metrics(&b, em, font.HintingNone)
	if err != nil {
		return nil, false
	}
	outline, err := f.LoadGlyph(&b, glyph, em, nil)
	if err != nil {
		return nil, false
	}

	out := image.NewRGBA(image.Rect(0, 0, size, size))
	z := vector.NewRasterizer(size, size)
	if ground != nil {
		disc(z, float32(size)/2)
		z.Draw(out, out.Bounds(), image.NewUniform(ground), image.Point{})
		z.Reset(size, size)
	}
	// The font's em box is its ascent and descent together, and every symbol
	// is drawn to fill it.
	left := float32(size-side) / 2
	baseline := left + units(metrics.Ascent)
	at := func(p fixed.Point26_6) (x, y float32) { return left + units(p.X), baseline + units(p.Y) }
	for i, s := range outline {
		x, y := at(s.Args[0])
		switch s.Op {
		case sfnt.SegmentOpMoveTo:
			if i > 0 {
				z.ClosePath()
			}
			z.MoveTo(x, y)
		case sfnt.SegmentOpLineTo:
			z.LineTo(x, y)
		case sfnt.SegmentOpQuadTo:
			x1, y1 := at(s.Args[1])
			z.QuadTo(x, y, x1, y1)
		case sfnt.SegmentOpCubeTo:
			x1, y1 := at(s.Args[1])
			x2, y2 := at(s.Args[2])
			z.CubeTo(x, y, x1, y1, x2, y2)
		}
	}
	z.ClosePath()
	z.Draw(out, out.Bounds(), image.NewUniform(ink), image.Point{})
	return out, true
}

func units(v fixed.Int26_6) float32 { return float32(v) / 64 }

// disc draws a circle that fills a picture twice r wide.
func disc(z *vector.Rasterizer, r float32) {
	near, far := r-r*arcHandle, r+r*arcHandle
	z.MoveTo(2*r, r)
	z.CubeTo(2*r, far, far, 2*r, r, 2*r)
	z.CubeTo(near, 2*r, 0, far, 0, r)
	z.CubeTo(0, near, near, 0, r, 0)
	z.CubeTo(far, 0, 2*r, near, 2*r, r)
	z.ClosePath()
}
