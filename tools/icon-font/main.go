// Command icon-font adds Kvit's own symbols to the embedded Phosphor font,
// kvitui/icons/Phosphor.ttf, for a symbol the Kvit apps need that Phosphor
// does not draw. Each is drawn in symbols.go as lines on Phosphor's grid,
// stroked as Phosphor strokes its regular weight, and added as a glyph at the
// end of the font with a character from U+F800, so every component draws it
// as it draws Phosphor's own.
//
//	go run ./tools/icon-font
//
// It first takes out the symbols an earlier run added, so it can be run
// again after editing a drawing, and after copying in a new Phosphor
// release. Everything else in the font is written back byte for byte. A
// test fails when the font is not what the tool writes.
package main

import (
	"fmt"
	"os"
	"path/filepath"
)

// fontFile is the font, from the repository's root.
const fontFile = "kvitui/icons/Phosphor.ttf"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "icon-font:", err)
		os.Exit(1)
	}
}

func run() error {
	b, err := os.ReadFile(filepath.FromSlash(fontFile))
	if err != nil {
		return err
	}
	out, err := build(b)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.FromSlash(fontFile), out, 0o644)
}

// build is the font b with Kvit's symbols as they are drawn now, in place
// of any it held.
func build(b []byte) ([]byte, error) {
	f, err := parseSfnt(b)
	if err != nil {
		return nil, err
	}
	first := len(f.glyphs)
	for ch, g := range f.cmap {
		if ch >= firstChar && ch <= lastChar {
			first = min(first, int(g))
		}
	}
	for ch, g := range f.cmap {
		if int(g) >= first && (ch < firstChar || ch > lastChar) {
			return nil, fmt.Errorf("U+%04X is Phosphor's, yet its glyph %d lies among Kvit's symbols", ch, g)
		}
	}
	f.truncate(first)
	for _, s := range symbols {
		if s.char < firstChar || s.char > lastChar {
			return nil, fmt.Errorf("%s: U+%04X is outside Kvit's U+%04X to U+%04X", s.name, s.char, firstChar, lastChar)
		}
		if _, taken := f.cmap[s.char]; taken {
			return nil, fmt.Errorf("%s: U+%04X is already in the font", s.name, s.char)
		}
		contours, err := outline(s.lines)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", s.name, err)
		}
		g, lsb, err := encodeGlyph(contours)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", s.name, err)
		}
		f.add(s.char, g, unitsPerEm, lsb)
	}
	return f.bytes()
}
