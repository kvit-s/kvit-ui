package text_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui/text"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
)

// A long layout drawn through a small clip, as a text in a scrolling region
// is, draws the lines in view alone, and they look as they do in a picture
// of all of it.
func TestALongLayoutDrawsTheLinesInView(t *testing.T) {
	const lines, width, height = 300, 260, 90
	f := sharedFonts(t)
	var b strings.Builder
	for i := range lines {
		fmt.Fprintf(&b, "%d gÅjy ", i)
		if i%5 == 0 {
			b.WriteString("🙂 日本語 ")
		}
		b.WriteString("\n")
	}
	black := text.Color{A: 255}
	l := f.Layout([]text.Span{
		{Text: b.String(), Style: text.Style{Size: 14, Color: black, Underline: true}},
		{Text: "raised", Style: text.Style{Size: 9, Color: black, Rise: 12}},
	}, text.Options{})
	_, tall := l.Size()
	picture := func(height int, top float32) []byte {
		img, err := unison.NewImageFromDrawing(width, height, 72, func(gc *unison.Canvas) {
			gc.DrawPaint(unison.White.Paint(gc, geom.Rect{}, 0))
			l.Draw(gc, 3, -top)
		})
		if err != nil {
			t.Fatal(err)
		}
		shown, err := img.ToNRGBA()
		if err != nil {
			t.Fatal(err)
		}
		return shown.Pix
	}
	whole := picture(int(tall)+1, 0)
	const row = width * 4
	for _, top := range []int{0, 1, 7, 1000, 1009, 2503, int(tall) - height} {
		if !bytes.Equal(picture(height, float32(top)), whole[top*row:(top+height)*row]) {
			t.Errorf("the part %d pixels down looks different drawn by itself", top)
		}
	}
	if _, err := unison.NewImageFromDrawing(width, height, 72, func(gc *unison.Canvas) {
		if made := testing.AllocsPerRun(3, func() { l.Draw(gc, 3, -1000) }); made > lines {
			t.Errorf("drawing the lines in view allocated %.0f times, more than once for each of the text's %d lines", made, lines)
		}
	}); err != nil {
		t.Fatal(err)
	}
}
