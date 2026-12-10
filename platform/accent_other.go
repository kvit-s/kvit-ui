//go:build !windows && !darwin

package platform

// readAccent has nothing to read: Linux draws in Kvit's own look, and its
// desktops keep their accent colours each in their own place.
func readAccent() Accent { return Accent{} }
