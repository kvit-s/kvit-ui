package platform

import "testing"

// Windows' accent palette is read as the two shades WinUI fills controls
// with, the two it sets links in and the one it draws selected text on. These
// are the bytes Windows keeps for one of the colours it offers, the orange
// #DA3B01: the darker #C53201 fills controls on light, and the lighter #FE7E34
// on dark. A value too short to hold the palette says nothing.
func TestWindowsAccentPaletteIsReadAsWinUIsShades(t *testing.T) {
	b := []byte{
		0xFE, 0xB1, 0x6C, 0x00, 0xFE, 0x7E, 0x34, 0x00, 0xF4, 0x48, 0x01, 0x00, 0xDA, 0x3B, 0x01, 0x00,
		0xC5, 0x32, 0x01, 0x00, 0x93, 0x1E, 0x01, 0x00, 0x66, 0x0B, 0x00, 0x00, 0xFF, 0x8C, 0x00, 0x00,
	}
	a := accentFromPalette(b)
	if !a.Known || a.Light != (RGB{0xC5, 0x32, 0x01}) || a.Dark != (RGB{0xFE, 0x7E, 0x34}) {
		t.Errorf("read %+v, want #C53201 on light and #FE7E34 on dark", a)
	}
	if !a.Shades || a.LightWords != (RGB{0x93, 0x1E, 0x01}) || a.DarkWords != (RGB{0xFE, 0xB1, 0x6C}) || a.Lit != (RGB{0xDA, 0x3B, 0x01}) {
		t.Errorf("read %+v, want links in #931E01 on light and #FEB16C on dark, and selected text on #DA3B01", a)
	}
	if accentFromPalette(b[:20]).Known {
		t.Error("a palette cut short was read as an accent")
	}
}

// Setting the accent tells whoever listens, once for each change.
func TestSettingTheAccentTellsTheListeners(t *testing.T) {
	a := &Appearance{}
	told := 0
	a.OnChanged(func() { told++ })
	orange := Accent{Light: RGB{0xC5, 0x32, 0x01}, Dark: RGB{0xFE, 0x7E, 0x34}, Known: true}
	a.SetAccent(orange)
	a.SetAccent(orange)
	if told != 1 || a.Accent() != orange {
		t.Errorf("setting the same accent twice told %d times and left %+v", told, a.Accent())
	}
}
