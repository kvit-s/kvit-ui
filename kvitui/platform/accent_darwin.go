package platform

import (
	"math"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

// readAccent asks AppKit for its control accent colour, in sRGB, in the
// light appearance and in the dark one (NSAppearanceNameAqua and
// NSAppearanceNameDarkAqua), whichever the Mac is showing. Compiled, not yet
// run on a Mac.
func readAccent() Accent {
	if _, err := purego.Dlopen(appKitPath, purego.RTLD_LAZY|purego.RTLD_GLOBAL); err != nil {
		return Accent{}
	}
	var a Accent
	withPool(func() {
		appearance := class("NSAppearance")
		was := appearance.Send(sel("currentAppearance"))
		defer appearance.Send(sel("setCurrentAppearance:"), was)
		srgb := class("NSColorSpace").Send(sel("sRGBColorSpace"))
		in := func(name string) (RGB, bool) {
			named := appearance.Send(sel("appearanceNamed:"), nsString(name))
			if named == 0 {
				return RGB{}, false
			}
			appearance.Send(sel("setCurrentAppearance:"), named)
			c := class("NSColor").Send(sel("controlAccentColor")).Send(sel("colorUsingColorSpace:"), srgb)
			if c == 0 {
				return RGB{}, false
			}
			channel := func(name string) uint8 {
				return uint8(math.Round(math.Max(0, math.Min(1, objc.Send[float64](c, sel(name)))) * 255))
			}
			return RGB{channel("redComponent"), channel("greenComponent"), channel("blueComponent")}, true
		}
		light, lightOK := in("NSAppearanceNameAqua")
		dark, darkOK := in("NSAppearanceNameDarkAqua")
		if lightOK && darkOK {
			a = Accent{Light: light, Dark: dark, Known: true}
		}
	})
	return a
}
