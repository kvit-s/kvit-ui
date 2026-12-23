//go:build !windows

package filemove

func held(error) bool { return false }
