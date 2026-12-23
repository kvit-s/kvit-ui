// Package filemove renames a file that another program may have open for a
// moment. On Windows a virus scanner, the search index or a backup opens a
// file just after it was written, and until it lets go the system refuses to
// rename the file, or to rename another over it. Elsewhere an open file can
// be renamed, and a rename is tried once.
package filemove

import (
	"os"
	"sync/atomic"
	"time"
)

// Brief is how long Rename tries again. A save may be made on the
// interface's goroutine, which draws nothing meanwhile, and a scanner lets a
// small file go within some milliseconds.
const Brief = 400 * time.Millisecond

// Rename renames from to to, trying again for up to Brief while another
// program holds either. The first tries come quickly, since most programs
// let go at once.
func Rename(from, to string) error {
	pause, left := 5*time.Millisecond, Brief
	for {
		err := os.Rename(from, to)
		if err == nil || left <= 0 || !isHeld(err) {
			return err
		}
		pause = min(2*pause, left)
		time.Sleep(pause)
		left -= pause
	}
}

// heldForTesting stands in for the system's own answer in a test.
var heldForTesting atomic.Pointer[func(error) bool]

// SetHeldForTesting has f say whether a rename failed for a file that is
// held, so that a test goes the way Windows does; nil ends it.
func SetHeldForTesting(f func(error) bool) {
	if f == nil {
		heldForTesting.Store(nil)
		return
	}
	heldForTesting.Store(&f)
}

// isHeld is whether a rename failed because a program has the file open,
// which may pass. Windows answers the same for a file nobody may write, so
// it can also be one that does not.
func isHeld(err error) bool {
	if f := heldForTesting.Load(); f != nil {
		return (*f)(err)
	}
	return held(err)
}
