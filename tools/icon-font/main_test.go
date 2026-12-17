package main

import (
	"bytes"
	"testing"

	"github.com/go-text/typesetting/font"
	"github.com/go-text/typesetting/font/opentype"
	"github.com/kvit-s/kvit-ui/kvitui/icons"
)

// The embedded font holds Kvit's symbols as they are drawn now; rerun the
// tool if not.
func TestTheFontIsWhatTheToolWrites(t *testing.T) {
	want, err := build(icons.Font)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(icons.Font, want) {
		t.Error("kvitui/icons/Phosphor.ttf does not hold Kvit's symbols as tools/icon-font/symbols.go draws them: go run ./tools/icon-font")
	}
}

// Reading the font and writing it back changes nothing, and taking Kvit's
// symbols out leaves a font that reads and writes back unchanged too, so the
// tool touches nothing of Phosphor's.
func TestWritingKeepsEverythingElse(t *testing.T) {
	f, err := parseSfnt(icons.Font)
	if err != nil {
		t.Fatal(err)
	}
	same, err := f.bytes()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(same, icons.Font) {
		t.Fatal("the font read and written back is not the font")
	}
	f.truncate(len(f.glyphs) - len(symbols))
	for ch := range f.cmap {
		if ch >= firstChar && ch <= lastChar {
			t.Errorf("U+%04X is still mapped once Kvit's symbols are out", ch)
		}
	}
	phosphor, err := f.bytes()
	if err != nil {
		t.Fatal(err)
	}
	g, err := parseSfnt(phosphor)
	if err != nil {
		t.Fatal(err)
	}
	again, err := g.bytes()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(again, phosphor) {
		t.Error("Phosphor's font without Kvit's symbols does not write back unchanged")
	}
	if len(g.glyphs) != 1544 {
		t.Errorf("Phosphor 2.1 has 1,544 glyphs; without Kvit's symbols the font has %d", len(g.glyphs))
	}
}

// Every symbol is in the catalogue under its name, at its character, and
// the catalogue names no character of Kvit's that the tool does not draw.
func TestEverySymbolIsCatalogued(t *testing.T) {
	drawn := map[rune]bool{}
	for _, s := range symbols {
		drawn[s.char] = true
		if g, ok := icons.Glyph(s.name); !ok || g != s.char {
			t.Errorf("icons.Glyph(%q) is U+%04X, %v; the tool draws it at U+%04X", s.name, g, ok, s.char)
		}
	}
	for _, n := range icons.GlyphNames() {
		if g, _ := icons.Glyph(n); g >= firstChar && g <= lastChar && !drawn[g] {
			t.Errorf("the catalogue's %s is U+%04X, which the tool does not draw", n, g)
		}
	}
}

// The inbox takes the box Phosphor's tray and tray-arrow-down take, so it
// neither grows nor shrinks where it replaces them.
func TestTheInboxIsTheTraysSize(t *testing.T) {
	face, err := font.ParseTTF(bytes.NewReader(icons.Font))
	if err != nil {
		t.Fatal(err)
	}
	extent := func(name string) [4]float32 {
		r, _ := icons.Glyph(name)
		g, ok := face.NominalGlyph(r)
		if !ok {
			t.Fatalf("the font has no glyph for %s", name)
		}
		o, ok := face.GlyphData(g).(font.GlyphOutline)
		if !ok || len(o.Segments) == 0 {
			t.Fatalf("%s has no outline", name)
		}
		e := [4]float32{1e9, 1e9, -1e9, -1e9}
		for _, s := range o.Segments {
			n := 1
			switch s.Op {
			case opentype.SegmentOpQuadTo:
				n = 2
			case opentype.SegmentOpCubeTo:
				n = 3
			}
			for _, p := range s.Args[:n] {
				e = [4]float32{min(e[0], p.X), min(e[1], p.Y), max(e[2], p.X), max(e[3], p.Y)}
			}
		}
		return e
	}
	tray := extent("tray")
	for _, n := range []string{"tray-arrow-down", "inbox"} {
		if got := extent(n); got != tray {
			t.Errorf("%s spans %v; tray spans %v", n, got, tray)
		}
	}
}
