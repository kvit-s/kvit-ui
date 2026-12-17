//go:build !windows

package platform

import "time"

func idle() (time.Duration, bool) { return 0, false }
