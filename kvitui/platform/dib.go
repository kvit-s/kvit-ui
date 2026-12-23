package platform

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/png"
	"math/bits"
)

// A picture on Windows' clipboard is always there as a device-independent
// bitmap (DIB), the formats CF_DIB and CF_DIBV5, whatever else it is there
// as, since Windows makes each of them from the other or from CF_BITMAP. A
// DIB is a BMP file without its 14-byte file header: a BITMAPINFOHEADER (40
// bytes) or a larger header up to BITMAPV5HEADER (124 bytes), the colour
// masks or the palette, then the rows of pixels. Go's BMP decoder reads only
// some of the layouts programs put there (no colour masks after a 40-byte
// header, and none but its own inside a larger one), and takes a 32-bit
// pixel's fourth byte as its transparency where a screenshot leaves that
// byte 0 throughout, so the DIB is read here.

const (
	biRGB            = 0
	biBitfields      = 3
	biAlphaBitfields = 6
	dibHeaderSize    = 40
	// dibMaxPixels bounds the size a DIB may claim, 256 megapixels, so a
	// damaged header cannot ask for gigabytes.
	dibMaxPixels = 1 << 28
)

var errDIB = errors.New("platform: not a bitmap this reads")

// dibPNG turns a DIB into PNG bytes; false for anything it cannot read. The
// caller's window waits for it, so the PNG is compressed for speed, at the cost
// of a somewhat larger file.
func dibPNG(dib []byte) ([]byte, bool) {
	picture, err := decodeDIB(dib)
	if err != nil {
		return nil, false
	}
	var out bytes.Buffer
	encoder := png.Encoder{CompressionLevel: png.BestSpeed}
	if err = encoder.Encode(&out, picture); err != nil {
		return nil, false
	}
	return out.Bytes(), true
}

// decodeDIB reads a DIB of 1, 4 or 8 bits a pixel with a palette, of 24 bits,
// or of 16 or 32 bits with the default colour masks or its own. A 32-bit
// picture whose every pixel has transparency 0 is taken as opaque: that byte
// is unused in a screenshot.
func decodeDIB(dib []byte) (*image.NRGBA, error) {
	d, err := readDIBHeader(dib)
	if err != nil {
		return nil, err
	}
	read := d.quickRow()
	if read == nil {
		read = d.anyRow
	}
	return d.picture(read), nil
}

// dibRows is a DIB's header read and checked, and its rows of pixels.
type dibRows struct {
	width, height int
	// Rows run from the bottom up unless topDown.
	topDown bool
	depth   uint16
	// The masks of red, green, blue and transparency, for more than 8 bits a
	// pixel, and the palette for 8 and fewer.
	masks   [4]uint32
	palette [][4]byte
	// rows is every row, each stride bytes long.
	rows   []byte
	stride int
}

// A rowReader reads one row of a DIB into a picture's line, four bytes a
// pixel, and answers the bits set in any of its pixels' transparency.
type rowReader func(line, row []byte) byte

// readDIBHeader reads what comes before a DIB's pixels, and refuses one that
// is damaged, claims too large a size or is of a kind not read here.
func readDIBHeader(dib []byte) (*dibRows, error) {
	if len(dib) < dibHeaderSize {
		return nil, errDIB
	}
	le := binary.LittleEndian
	headerSize := int64(le.Uint32(dib[0:]))
	width := int64(int32(le.Uint32(dib[4:])))
	height := int64(int32(le.Uint32(dib[8:])))
	planes, depth := le.Uint16(dib[12:]), le.Uint16(dib[14:])
	compression, colorsUsed := le.Uint32(dib[16:]), int64(le.Uint32(dib[32:]))
	if headerSize < dibHeaderSize || headerSize > int64(len(dib)) || planes != 1 {
		return nil, errDIB
	}
	// Rows run from the bottom up, or from the top down when the height is
	// negative.
	topDown := height < 0
	if topDown {
		height = -height
	}
	if width <= 0 || height <= 0 || width*height > dibMaxPixels {
		return nil, errDIB
	}
	offset := headerSize
	// The masks of red, green, blue and transparency.
	var masks [4]uint32
	var palette [][4]byte
	switch {
	case compression == biRGB && (depth == 1 || depth == 4 || depth == 8):
		if colorsUsed == 0 || colorsUsed > 1<<depth {
			colorsUsed = 1 << depth
		}
		if offset+4*colorsUsed > int64(len(dib)) {
			return nil, errDIB
		}
		// An index past the colours used is black.
		palette = make([][4]byte, 1<<depth)
		for i := range palette {
			palette[i][3] = 0xff
		}
		for i := range colorsUsed {
			entry := dib[offset+4*i:]
			palette[i] = [4]byte{entry[2], entry[1], entry[0], 0xff}
		}
		offset += 4 * colorsUsed
	case compression == biRGB && (depth == 16 || depth == 24 || depth == 32):
		masks = [4]uint32{0xff0000, 0xff00, 0xff, 0xff000000}
		if depth == 16 {
			masks = [4]uint32{0x7c00, 0x03e0, 0x001f, 0}
		}
	case (compression == biBitfields || compression == biAlphaBitfields) && (depth == 16 || depth == 32):
		count := int64(3)
		if compression == biAlphaBitfields {
			count = 4
		}
		// The masks follow a 40-byte header and are inside a larger one,
		// which has room for the transparency mask from 56 bytes on.
		if headerSize == dibHeaderSize {
			offset += 4 * count
		} else if headerSize >= 56 {
			count = 4
		} else if headerSize < dibHeaderSize+4*count {
			return nil, errDIB
		}
		if dibHeaderSize+4*count > int64(len(dib)) {
			return nil, errDIB
		}
		for i := range count {
			masks[i] = le.Uint32(dib[dibHeaderSize+4*i:])
		}
	default:
		return nil, errDIB
	}
	// A bitmap of more than 8 bits a pixel may still carry a palette, for
	// drawing on a screen of fewer colours, which goes before the pixels.
	if palette == nil {
		offset += 4 * min(colorsUsed, int64(len(dib)))
	}
	stride := (width*int64(depth) + 31) / 32 * 4
	if offset+stride*height > int64(len(dib)) {
		return nil, errDIB
	}
	return &dibRows{width: int(width), height: int(height), topDown: topDown, depth: depth, masks: masks,
		palette: palette, rows: dib[offset : offset+stride*height], stride: int(stride)}, nil
}

// picture reads every row with read.
func (d *dibRows) picture(read rowReader) *image.NRGBA {
	picture := image.NewNRGBA(image.Rect(0, 0, d.width, d.height))
	var alpha byte
	for y := range d.height {
		target := d.height - 1 - y
		if d.topDown {
			target = y
		}
		alpha |= read(picture.Pix[target*picture.Stride:][:picture.Stride], d.rows[y*d.stride:][:d.stride])
	}
	if alpha == 0 {
		for i := 3; i < len(picture.Pix); i += 4 {
			picture.Pix[i] = 0xff
		}
	}
	return picture
}

// quickRow is the reader for the layouts nearly every program uses, whose
// pixels are blue, green, red and perhaps transparency, a byte each: they need
// their bytes put in another order and nothing worked out. It is nil for any
// other layout, which anyRow reads.
func (d *dibRows) quickRow() rowReader {
	switch {
	case d.depth == 24:
		return bgrRow
	case d.depth == 32 && d.masks == [4]uint32{0xff0000, 0xff00, 0xff, 0xff000000}:
		return bgraRow
	case d.depth == 32 && d.masks == [4]uint32{0xff0000, 0xff00, 0xff, 0}:
		return bgrxRow
	}
	return nil
}

// bgrRow reads 24 bits a pixel, all of them opaque.
func bgrRow(line, row []byte) byte {
	for ; len(line) >= 4 && len(row) >= 3; line, row = line[4:], row[3:] {
		line[0], line[1], line[2], line[3] = row[2], row[1], row[0], 0xff
	}
	return 0xff
}

// bgraRow reads 32 bits a pixel, the fourth byte transparency.
func bgraRow(line, row []byte) byte {
	le := binary.LittleEndian
	var all uint32
	for ; len(line) >= 4 && len(row) >= 4; line, row = line[4:], row[4:] {
		value := le.Uint32(row)
		all |= value
		le.PutUint32(line, value&0xff00ff00|value>>16&0xff|value&0xff<<16)
	}
	return byte(all >> 24)
}

// bgrxRow reads 32 bits a pixel, all of them opaque and the fourth byte unused.
func bgrxRow(line, row []byte) byte {
	le := binary.LittleEndian
	for ; len(line) >= 4 && len(row) >= 4; line, row = line[4:], row[4:] {
		value := le.Uint32(row)
		le.PutUint32(line, 0xff000000|value&0xff00|value>>16&0xff|value&0xff<<16)
	}
	return 0xff
}

// anyRow reads a row of any layout.
func (d *dibRows) anyRow(line, row []byte) byte {
	le := binary.LittleEndian
	depth := int(d.depth)
	var alpha byte
	for x := range d.width {
		var pixel [4]byte
		switch depth {
		case 1, 4, 8:
			at := x * depth
			index := row[at/8] >> (8 - depth - at%8) & (1<<depth - 1)
			pixel = d.palette[index]
		case 24:
			pixel = [4]byte{row[3*x+2], row[3*x+1], row[3*x], 0xff}
		default:
			var value uint32
			if depth == 16 {
				value = uint32(le.Uint16(row[2*x:]))
			} else {
				value = le.Uint32(row[4*x:])
			}
			pixel = [4]byte{maskedChannel(value, d.masks[0]), maskedChannel(value, d.masks[1]),
				maskedChannel(value, d.masks[2]), 0xff}
			if d.masks[3] != 0 {
				pixel[3] = maskedChannel(value, d.masks[3])
			}
		}
		alpha |= pixel[3]
		copy(line[4*x:], pixel[:])
	}
	return alpha
}

// maskedChannel is the bits of value under mask, scaled to 0 to 255.
func maskedChannel(value, mask uint32) byte {
	if mask == 0 {
		return 0
	}
	shift := bits.TrailingZeros32(mask)
	largest := uint64(mask >> shift)
	return byte((uint64((value&mask)>>shift)*255 + largest/2) / largest)
}
