package filemove

import (
	"errors"

	"golang.org/x/sys/windows"
)

func held(err error) bool {
	for _, code := range []error{windows.ERROR_ACCESS_DENIED, windows.ERROR_SHARING_VIOLATION,
		windows.ERROR_LOCK_VIOLATION, windows.ERROR_USER_MAPPED_FILE, windows.ERROR_DELETE_PENDING} {
		if errors.Is(err, code) {
			return true
		}
	}
	return false
}
