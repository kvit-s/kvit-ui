package platform

import (
	"time"
	"unsafe"
)

var (
	procGetLastInputInfo = user32.NewProc("GetLastInputInfo")
	procGetTickCount     = kernel32.NewProc("GetTickCount")
)

// lastInputInfo is the LASTINPUTINFO Windows fills in.
type lastInputInfo struct {
	size uint32
	time uint32
}

func idle() (time.Duration, bool) {
	info := lastInputInfo{size: uint32(unsafe.Sizeof(lastInputInfo{}))}
	if ok, _, _ := procGetLastInputInfo.Call(uintptr(unsafe.Pointer(&info))); ok == 0 {
		return 0, false
	}
	now, _, _ := procGetTickCount.Call()
	// Both are milliseconds since Windows started, which wrap after 49 days;
	// their difference as unsigned 32-bit numbers does not.
	return time.Duration(uint32(now)-info.time) * time.Millisecond, true
}
