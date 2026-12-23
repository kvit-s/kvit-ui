package text

import (
	"fmt"
	"reflect"
	"slices"
)

// KeptLayouts is how many layouts the store behind Fonts.Layout holds, for
// tests outside the package.
func (f *Fonts) KeptLayouts() int {
	f.cacheMu.Lock()
	defer f.cacheMu.Unlock()
	return len(f.cache) + len(f.long)
}

// RunFonts is the family of the font each run of the first line is drawn
// with, from left to right, spelled as fontscan holds it ("notosans"), for
// tests outside the package.
func (l *Layout) RunFonts() []string {
	l.fonts.mu.Lock()
	defer l.fonts.mu.Unlock()
	var out []string
	for _, r := range l.lines[0].runs {
		family, _ := l.fonts.fm.FontMetadata(r.out.Face.Font)
		out = append(out, family)
	}
	return out
}

// Differ is how two layouts of the same text differ, "" when each line is in
// the same place with the same glyphs, caret stops and styles.
func Differ(a, b *Layout) string {
	if a.width != b.width || a.height != b.height || len(a.lines) != len(b.lines) {
		return fmt.Sprintf("%d lines in %v × %v, and %d in %v × %v", len(a.lines), a.width, a.height, len(b.lines), b.width, b.height)
	}
	if !slices.Equal(a.runes, b.runes) || !slices.Equal(a.starts, b.starts) || !slices.Equal(a.styles, b.styles) {
		return "another text, or other styles"
	}
	for i := range a.lines {
		if !reflect.DeepEqual(a.lines[i], b.lines[i]) {
			return fmt.Sprintf("line %d, %q, is\n%+v\nand\n%+v", i, string(a.runes[a.lines[i].start:a.lines[i].end]), a.lines[i], b.lines[i])
		}
	}
	return ""
}

// Taken is how many of a layout's lines are those of another, taken from it
// rather than laid out again.
func (l *Layout) Taken(from *Layout) int {
	had := map[*stop]bool{}
	for i := range from.lines {
		had[&from.lines[i].stops[0]] = true
	}
	n := 0
	for i := range l.lines {
		if had[&l.lines[i].stops[0]] {
			n++
		}
	}
	return n
}
