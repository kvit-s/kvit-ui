//go:build !windows

package platform

import "time"

func hoverTime() (time.Duration, bool) { return 0, false }

func messageDuration() (time.Duration, bool) { return 0, false }
