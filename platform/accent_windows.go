package platform

import "golang.org/x/sys/windows/registry"

const (
	accentKey          = `Software\Microsoft\Windows\CurrentVersion\Explorer\Accent`
	accentPaletteValue = "AccentPalette"
)

// readAccent reads the shades of the accent colour Windows derives from the
// one the reader chose in Settings, from the registry.
func readAccent() Accent {
	k, err := registry.OpenKey(registry.CURRENT_USER, accentKey, registry.QUERY_VALUE)
	if err != nil {
		return Accent{}
	}
	defer k.Close()
	b, _, err := k.GetBinaryValue(accentPaletteValue)
	if err != nil {
		return Accent{}
	}
	return accentFromPalette(b)
}
