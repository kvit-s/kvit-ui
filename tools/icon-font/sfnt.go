package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"maps"
	"math/bits"
	"slices"
)

// sfnt is a TrueType font cut into its tables, enough of it understood to
// remove glyphs from the end, add glyphs there and map characters to them.
// Every other table is carried through byte for byte.
type sfnt struct {
	version uint32
	// order is the tables' order in the file, which writing keeps.
	order  []string
	tables map[string][]byte

	// glyphs is each glyph's bytes in glyf, by glyph ID; advances and lsbs
	// its horizontal metrics.
	glyphs   [][]byte
	advances []uint16
	lsbs     []int16
	// cmap maps each character to its glyph, from the format 4 subtable.
	cmap map[rune]uint16
}

var be = binary.BigEndian

func parseSfnt(b []byte) (*sfnt, error) {
	if len(b) < 12 {
		return nil, errors.New("too short for a font")
	}
	f := &sfnt{version: be.Uint32(b), tables: map[string][]byte{}}
	if f.version != 0x00010000 {
		return nil, fmt.Errorf("not a TrueType font (version %08x)", f.version)
	}
	n := int(be.Uint16(b[4:]))
	type rec struct {
		tag      string
		off, len int
	}
	var recs []rec
	for i := range n {
		r := b[12+16*i:]
		off, ln := int(be.Uint32(r[8:])), int(be.Uint32(r[12:]))
		if off+ln > len(b) {
			return nil, fmt.Errorf("table %q runs past the end", r[:4])
		}
		recs = append(recs, rec{string(r[:4]), off, ln})
		f.tables[string(r[:4])] = b[off : off+ln]
	}
	slices.SortFunc(recs, func(a, b rec) int { return a.off - b.off })
	for _, r := range recs {
		f.order = append(f.order, r.tag)
	}
	for _, t := range []string{"head", "hhea", "maxp", "loca", "glyf", "hmtx", "cmap", "OS/2"} {
		if f.tables[t] == nil {
			return nil, fmt.Errorf("no %s table", t)
		}
	}
	if err := f.readGlyphs(); err != nil {
		return nil, err
	}
	return f, f.readCmap()
}

func (f *sfnt) readGlyphs() error {
	if be.Uint16(f.tables["head"][50:]) != 1 {
		return errors.New("the loca table is not in its long format")
	}
	n := int(be.Uint16(f.tables["maxp"][4:]))
	if int(be.Uint16(f.tables["hhea"][34:])) != n {
		return errors.New("not every glyph has its own advance in hmtx")
	}
	loca, glyf, hmtx := f.tables["loca"], f.tables["glyf"], f.tables["hmtx"]
	if len(loca) < 4*(n+1) || len(hmtx) < 4*n {
		return errors.New("loca or hmtx is shorter than the glyph count")
	}
	for i := range n {
		a, z := be.Uint32(loca[4*i:]), be.Uint32(loca[4*i+4:])
		if a > z || int(z) > len(glyf) {
			return fmt.Errorf("glyph %d lies outside glyf", i)
		}
		f.glyphs = append(f.glyphs, glyf[a:z])
		f.advances = append(f.advances, be.Uint16(hmtx[4*i:]))
		f.lsbs = append(f.lsbs, int16(be.Uint16(hmtx[4*i+2:])))
	}
	return nil
}

// readCmap reads the one format 4 subtable every encoding record points at.
func (f *sfnt) readCmap() error {
	c := f.tables["cmap"]
	n := int(be.Uint16(c[2:]))
	off := -1
	for i := range n {
		o := int(be.Uint32(c[4+8*i+4:]))
		if off >= 0 && o != off {
			return errors.New("the cmap's encodings do not share one subtable")
		}
		off = o
	}
	s := c[off:]
	if be.Uint16(s) != 4 {
		return errors.New("the cmap's subtable is not format 4")
	}
	segs := int(be.Uint16(s[6:])) / 2
	ends := s[14:]
	starts := ends[2*segs+2:]
	deltas := starts[2*segs:]
	ranges := deltas[2*segs:]
	f.cmap = map[rune]uint16{}
	for i := range segs {
		if be.Uint16(ranges[2*i:]) != 0 {
			return errors.New("the cmap uses glyph ID arrays")
		}
		start, end, delta := be.Uint16(starts[2*i:]), be.Uint16(ends[2*i:]), be.Uint16(deltas[2*i:])
		for ch := uint32(start); ch <= uint32(end) && ch != 0xffff; ch++ {
			f.cmap[rune(ch)] = uint16(ch) + delta
		}
	}
	return nil
}

// truncate drops the glyphs from ID n on, and every character mapped to one.
func (f *sfnt) truncate(n int) {
	f.glyphs, f.advances, f.lsbs = f.glyphs[:n], f.advances[:n], f.lsbs[:n]
	for ch, g := range f.cmap {
		if int(g) >= n {
			delete(f.cmap, ch)
		}
	}
}

// add appends a glyph and maps ch to it.
func (f *sfnt) add(ch rune, glyph []byte, advance uint16, lsb int16) {
	f.cmap[ch] = uint16(len(f.glyphs))
	f.glyphs = append(f.glyphs, glyph)
	f.advances = append(f.advances, advance)
	f.lsbs = append(f.lsbs, lsb)
}

// bytes writes the font, rebuilding the tables the glyphs and the cmap live
// in and the fields that count or bound them.
func (f *sfnt) bytes() ([]byte, error) {
	t := maps.Clone(f.tables)
	n := len(f.glyphs)

	var glyf, loca, hmtx []byte
	maxPoints, maxContours := 0, 0
	for i, g := range f.glyphs {
		loca = be.AppendUint32(loca, uint32(len(glyf)))
		glyf = append(glyf, g...)
		hmtx = be.AppendUint16(hmtx, f.advances[i])
		hmtx = be.AppendUint16(hmtx, uint16(f.lsbs[i]))
		if len(g) >= 10 {
			c := int(int16(be.Uint16(g)))
			if c < 0 {
				return nil, fmt.Errorf("glyph %d is a composite, which this tool cannot count", i)
			}
			if c > 0 {
				maxPoints = max(maxPoints, int(be.Uint16(g[10+2*(c-1):]))+1)
			}
			maxContours = max(maxContours, c)
		}
	}
	loca = be.AppendUint32(loca, uint32(len(glyf)))
	t["glyf"], t["loca"], t["hmtx"] = glyf, loca, hmtx

	maxp := slices.Clone(t["maxp"])
	be.PutUint16(maxp[4:], uint16(n))
	if len(maxp) >= 10 {
		be.PutUint16(maxp[6:], uint16(maxPoints))
		be.PutUint16(maxp[8:], uint16(maxContours))
	}
	t["maxp"] = maxp
	hhea := slices.Clone(t["hhea"])
	be.PutUint16(hhea[34:], uint16(n))
	t["hhea"] = hhea

	cmap, last, err := f.writeCmap()
	if err != nil {
		return nil, err
	}
	t["cmap"] = cmap
	os2 := slices.Clone(t["OS/2"])
	be.PutUint16(os2[66:], last)
	t["OS/2"] = os2

	return f.assemble(t), nil
}

// writeCmap writes the cmap with its encoding records as they were, all
// pointing at one format 4 subtable rebuilt from the mapping, and returns
// the last character it maps, for OS/2's usLastCharIndex.
func (f *sfnt) writeCmap() ([]byte, uint16, error) {
	chars := make([]rune, 0, len(f.cmap))
	for ch := range f.cmap {
		if ch > 0xffff {
			return nil, 0, fmt.Errorf("U+%X is outside the format 4 subtable's plane", ch)
		}
		chars = append(chars, ch)
	}
	slices.Sort(chars)
	type seg struct{ start, end, delta uint16 }
	var segs []seg
	var last uint16
	for _, ch := range chars {
		c, d := uint16(ch), f.cmap[ch]-uint16(ch)
		if f.cmap[ch] != 0 {
			last = max(last, c)
		}
		if k := len(segs) - 1; k >= 0 && segs[k].end+1 == c && segs[k].delta == d {
			segs[k].end = c
			continue
		}
		segs = append(segs, seg{c, c, d})
	}
	segs = append(segs, seg{0xffff, 0xffff, 1})

	k := len(segs)
	sr := 2 << (bits.Len(uint(k)) - 1)
	sub := be.AppendUint16(nil, 4)
	sub = be.AppendUint16(sub, uint16(16+8*k))
	sub = be.AppendUint16(sub, 0)
	sub = be.AppendUint16(sub, uint16(2*k))
	sub = be.AppendUint16(sub, uint16(sr))
	sub = be.AppendUint16(sub, uint16(bits.Len(uint(sr/2))-1))
	sub = be.AppendUint16(sub, uint16(2*k-sr))
	for _, s := range segs {
		sub = be.AppendUint16(sub, s.end)
	}
	sub = be.AppendUint16(sub, 0)
	for _, s := range segs {
		sub = be.AppendUint16(sub, s.start)
	}
	for _, s := range segs {
		sub = be.AppendUint16(sub, s.delta)
	}
	for range segs {
		sub = be.AppendUint16(sub, 0)
	}

	old := f.tables["cmap"]
	recs := int(be.Uint16(old[2:]))
	head := slices.Clone(old[:4+8*recs])
	for i := range recs {
		be.PutUint32(head[4+8*i+4:], uint32(len(head)))
	}
	return append(head, sub...), last, nil
}

// assemble lays the tables out in their old order, each on a four byte
// boundary, with the table directory's checksums and head's adjustment.
func (f *sfnt) assemble(t map[string][]byte) []byte {
	head := slices.Clone(t["head"])
	be.PutUint32(head[8:], 0)
	t["head"] = head

	n := len(f.order)
	tags := slices.Sorted(slices.Values(f.order))
	sr := 16 << (bits.Len(uint(n)) - 1)
	out := be.AppendUint32(nil, f.version)
	out = be.AppendUint16(out, uint16(n))
	out = be.AppendUint16(out, uint16(sr))
	out = be.AppendUint16(out, uint16(bits.Len(uint(sr/16))-1))
	out = be.AppendUint16(out, uint16(16*n-sr))
	dir := len(out)
	out = append(out, make([]byte, 16*n)...)

	offsets := map[string]int{}
	for _, tag := range f.order {
		offsets[tag] = len(out)
		out = append(out, t[tag]...)
		for len(out)%4 != 0 {
			out = append(out, 0)
		}
	}
	for i, tag := range tags {
		r := out[dir+16*i:]
		copy(r, tag)
		be.PutUint32(r[4:], checksum(t[tag]))
		be.PutUint32(r[8:], uint32(offsets[tag]))
		be.PutUint32(r[12:], uint32(len(t[tag])))
	}
	be.PutUint32(out[offsets["head"]+8:], 0xb1b0afba-checksum(out))
	return out
}

func checksum(b []byte) uint32 {
	var sum uint32
	for i := 0; i < len(b); i += 4 {
		var w [4]byte
		copy(w[:], b[i:])
		sum += be.Uint32(w[:])
	}
	return sum
}
