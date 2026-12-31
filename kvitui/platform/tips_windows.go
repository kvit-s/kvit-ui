package platform

import (
	"time"
	"unsafe"
)

const (
	spiGetMouseHoverTime  = 0x0066 // answers in milliseconds
	spiGetMessageDuration = 0x2016 // answers in seconds
)

func hoverTime() (time.Duration, bool) { return systemTime(spiGetMouseHoverTime, time.Millisecond) }

func messageDuration() (time.Duration, bool) { return systemTime(spiGetMessageDuration, time.Second) }

// systemTime asks Windows for a time it gives as a whole number of a unit.
func systemTime(which uintptr, unit time.Duration) (time.Duration, bool) {
	var n uint32
	r, _, _ := procSystemParametersInfo.Call(which, 0, uintptr(unsafe.Pointer(&n)), 0)
	return time.Duration(n) * unit, r != 0 && n > 0
}
