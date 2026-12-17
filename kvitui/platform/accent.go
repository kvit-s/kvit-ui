package platform

// RGB is a colour as the desktop gives it, eight bits to a channel.
type RGB struct{ R, G, B uint8 }

// Accent is the accent colour the desktop is set to, as the system fills a
// control with it: Light in its light appearance and Dark in its dark one.
// Windows derives both from the colour the reader chose, a darker shade of
// it on light and a lighter one on dark (WinUI's SystemAccentColorDark1 and
// SystemAccentColorLight2); the Mac gives its control accent colour in each
// appearance. Known is false where the desktop says nothing, and a system
// look then keeps the system's default blue.
type Accent struct {
	Light, Dark RGB
	Known       bool
}

// accentFromPalette reads Windows' AccentPalette registry value: eight
// colours of four bytes each (red, green, blue and one unused): the
// accent's three lighter shades, lightest first, the accent itself, its
// three darker shades, and one more Windows does not describe.
func accentFromPalette(b []byte) Accent {
	const colours, size = 8, 4
	if len(b) < colours*size {
		return Accent{}
	}
	at := func(i int) RGB { return RGB{b[size*i], b[size*i+1], b[size*i+2]} }
	// Light2 is the second colour, Dark1 the fifth.
	return Accent{Light: at(4), Dark: at(1), Known: true}
}
