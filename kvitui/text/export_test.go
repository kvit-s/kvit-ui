package text

// KeptLayouts is how many layouts the store behind Fonts.Layout holds, for
// tests outside the package.
func (f *Fonts) KeptLayouts() int {
	f.cacheMu.Lock()
	defer f.cacheMu.Unlock()
	return len(f.cache)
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
