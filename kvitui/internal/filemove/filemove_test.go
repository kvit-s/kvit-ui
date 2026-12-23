package filemove_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/kvit-s/kvit-ui/kvitui/internal/filemove"
)

// A rename is tried again only while a file is held: one that fails for
// another reason ends at once.
func TestARenameThatFailsForAnotherReasonIsNotTriedAgain(t *testing.T) {
	asked := 0
	filemove.SetHeldForTesting(func(error) bool { asked++; return asked < 3 })
	t.Cleanup(func() { filemove.SetHeldForTesting(nil) })
	folder := t.TempDir()
	began := time.Now()
	err := filemove.Rename(filepath.Join(folder, "gone"), filepath.Join(folder, "to"))
	if !errors.Is(err, os.ErrNotExist) || asked != 3 {
		t.Errorf("ended with %v after %d tries", err, asked)
	}
	if took := time.Since(began); took > filemove.Brief {
		t.Errorf("took %v", took)
	}
}
