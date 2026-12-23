package platform

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math/rand/v2"
	"slices"
	"testing"
)

// dib builds a DIB with a header of headerSize bytes, the masks inside it
// when it is larger than 40 bytes, then tail (masks after a 40-byte header,
// or a palette) and the pixel rows.
func dib(headerSize int, width, height int32, depth uint16, compression uint32, colorsUsed uint32,
	masks []uint32, tail, pixels []byte) []byte {
	header := make([]byte, headerSize)
	le := binary.LittleEndian
	le.PutUint32(header[0:], uint32(headerSize))
	le.PutUint32(header[4:], uint32(width))
	le.PutUint32(header[8:], uint32(height))
	le.PutUint16(header[12:], 1)
	le.PutUint16(header[14:], depth)
	le.PutUint32(header[16:], compression)
	le.PutUint32(header[32:], colorsUsed)
	for i, mask := range masks {
		le.PutUint32(header[40+4*i:], mask)
	}
	return append(append(header, tail...), pixels...)
}

func words(values ...uint32) []byte {
	out := make([]byte, 4*len(values))
	for i, v := range values {
		binary.LittleEndian.PutUint32(out[4*i:], v)
	}
	return out
}

func wantPixels(t *testing.T, got image.Image, want [][]color.NRGBA) {
	t.Helper()
	if size := got.Bounds().Size(); size.Y != len(want) || size.X != len(want[0]) {
		t.Fatalf("size %v, want %dx%d", size, len(want[0]), len(want))
	}
	for y, row := range want {
		for x, w := range row {
			if c := color.NRGBAModel.Convert(got.At(x, y)).(color.NRGBA); c != w {
				t.Errorf("pixel %d,%d is %v, want %v", x, y, c, w)
			}
		}
	}
}

var (
	red   = color.NRGBA{0xff, 0, 0, 0xff}
	green = color.NRGBA{0, 0xff, 0, 0xff}
	blue  = color.NRGBA{0, 0, 0xff, 0xff}
	white = color.NRGBA{0xff, 0xff, 0xff, 0xff}
)

// A 24-bit bitmap's rows run from the bottom up, each padded to four bytes,
// and its pixels are blue, green, red.
func TestA24BitBitmapIsReadBottomUp(t *testing.T) {
	pixels := []byte{
		0xff, 0, 0, 0xff, 0xff, 0xff, 0, 0, // bottom row: blue, white, padding
		0, 0, 0xff, 0, 0xff, 0, 0, 0, // top row: red, green, padding
	}
	got, err := decodeDIB(dib(40, 2, 2, 24, biRGB, 0, nil, nil, pixels))
	if err != nil {
		t.Fatal(err)
	}
	wantPixels(t, got, [][]color.NRGBA{{red, green}, {blue, white}})
}

// A screenshot is 32 bits a pixel with the colour masks after a 40-byte
// header and the fourth byte 0 throughout, which is an opaque picture.
func TestAScreenshotsUnusedFourthByteIsOpaque(t *testing.T) {
	masks := words(0xff0000, 0xff00, 0xff)
	pixels := words(0x00ff0000, 0x0000ff00)
	png, ok := dibPNG(dib(40, 2, 1, 32, biBitfields, 0, nil, masks, pixels))
	if !ok {
		t.Fatal("not read")
	}
	got, err := pngDecode(png)
	if err != nil {
		t.Fatal(err)
	}
	wantPixels(t, got, [][]color.NRGBA{{red, green}})
}

// A version 5 header holds its masks, transparency's among them, and a
// negative height runs the rows from the top down.
func TestAV5BitmapKeepsItsTransparency(t *testing.T) {
	masks := []uint32{0xff0000, 0xff00, 0xff, 0xff000000}
	pixels := words(0x80ff0000, 0x000000ff, 0xff00ff00, 0xffffffff)
	got, err := decodeDIB(dib(124, 2, -2, 32, biBitfields, 0, masks, nil, pixels))
	if err != nil {
		t.Fatal(err)
	}
	wantPixels(t, got, [][]color.NRGBA{{{0xff, 0, 0, 0x80}, {0, 0, 0xff, 0}}, {green, white}})
}

// A 32-bit bitmap without masks takes the fourth byte as transparency once
// any pixel has some.
func TestA32BitBitmapWithAlphaKeepsIt(t *testing.T) {
	got, err := decodeDIB(dib(40, 2, 1, 32, biRGB, 0, nil, nil, words(0x40ff0000, 0x00000000)))
	if err != nil {
		t.Fatal(err)
	}
	wantPixels(t, got, [][]color.NRGBA{{{0xff, 0, 0, 0x40}, {}}})
}

// An 8-bit bitmap names a colour of its palette for each pixel, and a 1-bit
// one packs eight pixels into a byte from the highest bit down.
func TestPalettedBitmapsAreRead(t *testing.T) {
	palette := words(0x00ff0000, 0x000000ff)
	got, err := decodeDIB(dib(40, 3, 1, 8, biRGB, 2, nil, palette, []byte{1, 0, 1, 0}))
	if err != nil {
		t.Fatal(err)
	}
	wantPixels(t, got, [][]color.NRGBA{{blue, red, blue}})

	got, err = decodeDIB(dib(40, 3, 1, 1, biRGB, 0, nil, palette, []byte{0b10100000, 0, 0, 0}))
	if err != nil {
		t.Fatal(err)
	}
	wantPixels(t, got, [][]color.NRGBA{{blue, red, blue}})
}

// A 16-bit bitmap without masks is five bits of each colour.
func TestA16BitBitmapIsFiveBitsAColour(t *testing.T) {
	pixels := []byte{0x00, 0x7c, 0x1f, 0x00} // 0x7c00 red, 0x001f blue
	got, err := decodeDIB(dib(40, 2, 1, 16, biRGB, 0, nil, nil, pixels))
	if err != nil {
		t.Fatal(err)
	}
	wantPixels(t, got, [][]color.NRGBA{{red, blue}})
}

// The layouts nearly every program uses have a quick reader of their own, and
// it gives the pixels the reader of every layout gives: from the bottom up and
// from the top down, with a fourth byte that is 0 throughout, that is
// transparency, and that is 0 in all pixels but one.
func TestTheQuickReadersGiveTheSamePixels(t *testing.T) {
	const width, height = 7, 5 // a 24-bit row of 7 pixels has padding
	colours := []uint32{0xff0000, 0xff00, 0xff}
	withAlpha := append(slices.Clone(colours), 0xff000000)
	layouts := []struct {
		name        string
		headerSize  int
		depth       uint16
		compression uint32
		masks       []uint32
		tail        []byte
		alpha       bool
	}{
		{"24 bits", 40, 24, biRGB, nil, nil, false},
		{"32 bits without masks", 40, 32, biRGB, nil, nil, true},
		{"32 bits, masks after the header", 40, 32, biBitfields, nil, words(colours...), false},
		{"32 bits, four masks after the header", 40, 32, biAlphaBitfields, nil, words(withAlpha...), true},
		{"version 5 without transparency", 124, 32, biBitfields, colours, nil, false},
		{"version 5 with transparency", 124, 32, biBitfields, withAlpha, nil, true},
	}
	fourthBytes := map[string]func(i int, random byte) byte{
		"0 throughout":   func(int, byte) byte { return 0 },
		"transparency":   func(_ int, random byte) byte { return random },
		"0 in all but 1": func(i int, _ byte) byte { return byte(i / (width*height - 1)) },
	}
	random := rand.New(rand.NewPCG(3, 4))
	for _, layout := range layouts {
		for fourth, byteAt := range fourthBytes {
			for _, rows := range []int32{height, -height} {
				name := fmt.Sprintf("%s, fourth byte %s, height %d", layout.name, fourth, rows)
				pixels := make([]byte, (width*int(layout.depth)+31)/32*4*height)
				for i := range pixels {
					pixels[i] = byte(random.Uint32())
					if layout.depth == 32 && i%4 == 3 {
						pixels[i] = byteAt(i/4, pixels[i])
					}
				}
				data := dib(layout.headerSize, width, rows, layout.depth, layout.compression, 0,
					layout.masks, layout.tail, pixels)
				d, err := readDIBHeader(data)
				if err != nil {
					t.Fatalf("%s: %v", name, err)
				}
				quick := d.quickRow()
				if quick == nil {
					t.Fatalf("%s: no quick reader", name)
				}
				want := d.picture(d.anyRow)
				if got := d.picture(quick); !bytes.Equal(got.Pix, want.Pix) {
					t.Errorf("%s: the quick reader gives\n%v, want\n%v", name, got.Pix, want.Pix)
				}
				got, err := decodeDIB(data)
				if err != nil || !bytes.Equal(got.Pix, want.Pix) {
					t.Errorf("%s: decodeDIB gives other pixels, or %v", name, err)
				}
				opaque := !layout.alpha || fourth == "0 throughout"
				if want.Opaque() != opaque {
					t.Errorf("%s: opaque is %v", name, want.Opaque())
				}
			}
		}
	}
}

// Colours in another order, or of other sizes, are for the reader of every
// layout.
func TestOtherLayoutsHaveNoQuickReader(t *testing.T) {
	for name, data := range map[string][]byte{
		"red first": dib(40, 1, 1, 32, biBitfields, 0, nil, words(0xff, 0xff00, 0xff0000), words(0x00332211)),
		"ten bits":  dib(40, 1, 1, 32, biBitfields, 0, nil, words(0x3ff00000, 0xffc00, 0x3ff), words(0)),
		"16 bits":   dib(40, 1, 1, 16, biRGB, 0, nil, nil, make([]byte, 4)),
		"8 bits":    dib(40, 1, 1, 8, biRGB, 1, nil, words(0), make([]byte, 4)),
	} {
		d, err := readDIBHeader(data)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if d.quickRow() != nil {
			t.Errorf("%s has a quick reader", name)
		}
	}
	got, err := decodeDIB(dib(40, 1, 1, 32, biBitfields, 0, nil, words(0xff, 0xff00, 0xff0000), words(0x00332211)))
	if err != nil {
		t.Fatal(err)
	}
	wantPixels(t, got, [][]color.NRGBA{{{0x11, 0x22, 0x33, 0xff}}})
}

// Too short, a header longer than the data, rows cut off, run-length
// compression and an impossible size are no picture.
func TestADamagedOrUnknownBitmapIsNoPicture(t *testing.T) {
	whole := dib(40, 2, 2, 24, biRGB, 0, nil, nil, make([]byte, 16))
	huge := dib(40, 1<<20, 1<<20, 24, biRGB, 0, nil, nil, nil)
	header := dib(40, 1, 1, 24, biRGB, 0, nil, nil, make([]byte, 4))
	binary.LittleEndian.PutUint32(header[0:], 200)
	for name, data := range map[string][]byte{
		"nothing":       nil,
		"short":         whole[:30],
		"header":        header,
		"rows cut off":  whole[:len(whole)-1],
		"run-length":    dib(40, 2, 2, 8, 1, 0, nil, make([]byte, 1024), make([]byte, 8)),
		"huge":          huge,
		"no width":      dib(40, 0, 2, 24, biRGB, 0, nil, nil, make([]byte, 16)),
		"alpha in a V2": dib(52, 1, 1, 32, biAlphaBitfields, 0, []uint32{0xff0000, 0xff00, 0xff}, nil, make([]byte, 4)),
	} {
		if _, ok := dibPNG(data); ok {
			t.Errorf("%s was read as a picture", name)
		}
	}
}

func pngDecode(data []byte) (image.Image, error) { return png.Decode(bytes.NewReader(data)) }

// screenPixels is a made-up screenshot of 32-bit pixels, the same each time:
// flat panels, rows of marks like text in most of them, and a part like a
// photo, whose neighbouring pixels all differ a little.
func screenPixels(width, height int) []byte {
	random := rand.New(rand.NewPCG(1, 2))
	panels := []uint32{0xf3f3f3, 0xffffff, 0xe8eef7, 0x202428}
	out := make([]byte, 4*width*height)
	marked := false
	for y := range height {
		for x := range width {
			panel := 4 * x / width
			value := panels[panel]
			switch {
			case panel == 1 && y > height/2:
				shade := uint32(x+y)/16%200 + random.Uint32N(24)
				value = shade<<16 | (shade+8)<<8 | (shade + 16)
			case y%20 >= 5 && y%20 < 15 && x%(width/4) > 20:
				// A mark is a few pixels long, and so is the gap after it.
				if random.Uint32N(3) == 0 {
					marked = !marked
				}
				if marked {
					value ^= 0xc0c0c0
				}
			}
			binary.LittleEndian.PutUint32(out[4*(y*width+x):], value)
		}
	}
	return out
}

// BenchmarkDIB times a screenshot of a whole screen, as Alt+PrintScreen
// leaves it on the clipboard: reading the bitmap alone, and turning it into a
// PNG, whose size it gives too.
func BenchmarkDIB(b *testing.B) {
	for _, size := range []image.Point{{1920, 1080}, {3840, 2160}} {
		data := dib(40, int32(size.X), int32(size.Y), 32, biBitfields, 0, nil,
			words(0xff0000, 0xff00, 0xff), screenPixels(size.X, size.Y))
		name := fmt.Sprintf("%dx%d", size.X, size.Y)
		b.Run("read/"+name, func(b *testing.B) {
			for b.Loop() {
				if _, err := decodeDIB(data); err != nil {
					b.Fatal(err)
				}
			}
		})
		b.Run("png/"+name, func(b *testing.B) {
			var picture []byte
			for b.Loop() {
				var ok bool
				if picture, ok = dibPNG(data); !ok {
					b.Fatal("not read")
				}
			}
			b.ReportMetric(float64(len(picture)), "png-bytes")
		})
	}
}
