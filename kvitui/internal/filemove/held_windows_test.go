package filemove_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/sys/windows"

	"github.com/kvit-s/kvit-ui/kvitui/internal/filemove"
)

// hold opens a file as a program does that lets others read it and neither
// replace nor rename it, and answers what lets it go.
func hold(t *testing.T, path string) func() {
	t.Helper()
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal(err)
	}
	handle, err := windows.CreateFile(name, windows.GENERIC_READ, windows.FILE_SHARE_READ, nil, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	return func() { windows.CloseHandle(handle) }
}

// A file another program has open, either of the two, is renamed once it is
// let go, and given up when it is not.
func TestAHeldFileIsRenamedOnceItIsLetGo(t *testing.T) {
	for _, held := range []string{"from", "to"} {
		folder := t.TempDir()
		from, to := filepath.Join(folder, "from"), filepath.Join(folder, "to")
		os.WriteFile(from, []byte("new"), 0o644)
		os.WriteFile(to, []byte("old"), 0o644)

		letGo := hold(t, filepath.Join(folder, held))
		if err := os.Rename(from, to); err == nil {
			t.Fatalf("%s is held and was renamed at once", held)
		}
		began := time.Now()
		if err := filemove.Rename(from, to); err == nil {
			t.Fatalf("%s is held and was renamed", held)
		}
		if took := time.Since(began); took < filemove.Brief || took > filemove.Brief+time.Second {
			t.Errorf("%s is held, and the rename was given up after %v", held, took)
		}
		time.AfterFunc(100*time.Millisecond, letGo)
		if err := filemove.Rename(from, to); err != nil {
			t.Fatalf("%s was let go: %v", held, err)
		}
		if data, _ := os.ReadFile(to); string(data) != "new" {
			t.Errorf("%s was let go, and the file holds %q", held, data)
		}
	}
}
