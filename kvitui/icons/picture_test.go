package icons

import (
	"image"
	"image/color"
	"testing"
)

// A picture with a ground is a filled disc with the symbol in its middle:
// its corners stay clear, and the symbol keeps inside the circle.
func TestThePictureIsTheSymbolOnADisc(t *testing.T) {
	ground := color.NRGBA{0, 0, 255, 255}
	for _, size := range []int{16, 32, 40, 41, 96} {
		img, ok := Picture("storefront", size, color.White, ground)
		if !ok || img.Bounds() != image.Rect(0, 0, size, size) {
			t.Fatalf("at %d: %v, %v", size, ok, img)
		}
		at := func(x, y int) color.NRGBA { return color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA) }
		last := size - 1
		for _, p := range []image.Point{{0, 0}, {last, 0}, {0, last}, {last, last}} {
			if at(p.X, p.Y).A != 0 {
				t.Errorf("at %d the corner %v is %v", size, p, at(p.X, p.Y))
			}
		}
		ink := 0
		for y := range size {
			for x := range size {
				c := at(x, y)
				if c.R == 0 {
					continue
				}
				ink++
				dx, dy := float64(2*x+1-size), float64(2*y+1-size)
				if dx*dx+dy*dy > float64(size*size) {
					t.Errorf("at %d the symbol leaves the disc at %d, %d", size, x, y)
				}
			}
		}
		if ink == 0 || ink > size*size/2 {
			t.Errorf("at %d the symbol marks %d pixels", size, ink)
		}
	}
}

// Without a ground the symbol alone is drawn, as large as the picture.
func TestAPictureWithoutAGroundIsTheSymbolAlone(t *testing.T) {
	const size = 64
	img, ok := Picture("storefront", size, color.White, nil)
	if !ok {
		t.Fatal("not drawn")
	}
	box := image.Rectangle{Min: image.Pt(size, size)}
	for y := range size {
		for x := range size {
			if _, _, _, a := img.At(x, y).RGBA(); a != 0 {
				box.Min.X, box.Min.Y = min(box.Min.X, x), min(box.Min.Y, y)
				box.Max.X, box.Max.Y = max(box.Max.X, x+1), max(box.Max.Y, y+1)
			}
		}
	}
	if box.Dx() < size*3/4 || box.Dx() == size || box.Min.X != size-box.Max.X {
		t.Errorf("the symbol takes %v of %d", box, size)
	}
}

// Every name the library has can be drawn, by its meaning too; any other is
// refused.
func TestEverySymbolHasAPicture(t *testing.T) {
	for _, name := range append(GlyphNames(), MeaningNames()...) {
		img, ok := Picture(name, 24, color.White, nil)
		if !ok {
			t.Errorf("%s is not drawn", name)
			continue
		}
		blank := true
		for i := range 24 * 24 {
			if _, _, _, a := img.At(i%24, i/24).RGBA(); a != 0 {
				blank = false
				break
			}
		}
		if blank {
			t.Errorf("%s is blank", name)
		}
	}
	if img, ok := Picture("no-such-symbol", 24, color.White, nil); ok || img != nil {
		t.Errorf("an unknown name drew %v", img)
	}
}
