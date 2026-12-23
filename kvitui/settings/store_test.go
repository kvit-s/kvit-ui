package settings_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/kvit-s/kvit-ui/kvitui/internal/filemove"
	"github.com/kvit-s/kvit-ui/kvitui/settings"
)

func open(t *testing.T, path string) *settings.Store {
	t.Helper()
	s := settings.New()
	if err := s.Open(path, false); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestUnknownKeysSurviveARoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte(`{"someone.else": [1, 2, 3], "theme.id": "dark"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	s := open(t, path)
	s.SetValue("theme.id", "sepia")
	if err := s.Flush(); err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	data, _ := os.ReadFile(path)
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if got["theme.id"] != "sepia" || len(got["someone.else"].([]any)) != 3 {
		t.Errorf("the file after a write: %s", data)
	}
}

func TestACorruptFileGivesDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte(`{not json`), 0o644); err != nil {
		t.Fatal(err)
	}
	s := open(t, path)
	if s.Contains("theme.id") {
		t.Error("a corrupt file produced values")
	}
	s.SetValue("theme.id", "dark")
	if err := s.Flush(); err != nil {
		t.Fatal(err)
	}
	if v, _ := open(t, path).Value("theme.id"); v != "dark" {
		t.Error("the file was not rewritten after a corrupt load")
	}
}

func TestWritesAreDelayedAndCoalesced(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	s := open(t, path)
	for i := 10; i <= 24; i++ {
		s.SetValue("interface.fontSize", i)
	}
	if _, err := os.Stat(path); err == nil {
		t.Error("the file was written before the delay")
	}
	deadline := time.Now().Add(5 * settings.WriteDelay)
	for time.Now().Before(deadline) {
		if data, err := os.ReadFile(path); err == nil {
			var got map[string]any
			if json.Unmarshal(data, &got) == nil && got["interface.fontSize"] == 24.0 {
				return
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Error("the last value never reached the file")
}

func TestUnchangedValuesDoNotNotify(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "settings.json"))
	n := 0
	s.OnValueChanged(func(string) { n++ })
	s.SetValue("theme.id", "dark")
	s.SetValue("theme.id", "dark")
	s.Remove("missing")
	s.Remove("theme.id")
	if n != 2 {
		t.Errorf("%d notifications, want 2", n)
	}
}

func TestAFailedWriteStaysPending(t *testing.T) {
	if runtime.GOOS == "windows" || os.Getuid() == 0 {
		t.Skip("needs a directory the test user cannot write")
	}
	dir := filepath.Join(t.TempDir(), "locked")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	s := open(t, filepath.Join(dir, "settings.json"))
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(dir, 0o755)
	s.SetValue("theme.id", "dark")
	if err := s.Flush(); err == nil {
		t.Fatal("a write into a read-only directory succeeded")
	}
	// Opening another file must refuse while the only copy is pending.
	if err := s.Open(filepath.Join(t.TempDir(), "other.json"), false); err == nil {
		t.Error("Open dropped a pending write")
	}
	if v, _ := s.Value("theme.id"); v != "dark" {
		t.Error("the pending value was lost")
	}
	os.Chmod(dir, 0o755)
	if err := s.Flush(); err != nil {
		t.Errorf("the retry failed: %v", err)
	}
}

// A byte order mark, which some Windows editors put at the start of a file,
// is passed over.
func TestAByteOrderMarkIsPassedOver(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte("\xef\xbb\xbf{\"theme.id\": \"dark\"}"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := open(t, path)
	if v, _ := s.Value("theme.id"); v != "dark" || s.Damaged() != nil {
		t.Errorf("the theme is %v, and the damage %v", v, s.Damaged())
	}
}

// keptCopies are the files kept beside a settings file.
func keptCopies(t *testing.T, path string) []string {
	t.Helper()
	found, err := filepath.Glob(path + ".damaged-*")
	if err != nil {
		t.Fatal(err)
	}
	return found
}

// A file that is there and cannot be read, cut short or emptied by a power
// cut or broken in editing, is kept beside itself before the store writes
// over it, and the app is told; read and left alone, it stays as it is.
func TestADamagedFileIsKeptBeforeTheFirstWrite(t *testing.T) {
	for name, held := range map[string]string{
		"cut short":     `{"machines": ["north", "south"], "limits": {"day": 4}`,
		"empty":         "",
		"not an object": "null",
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "settings.json")
			if err := os.WriteFile(path, []byte(held), 0o600); err != nil {
				t.Fatal(err)
			}
			s := open(t, path)
			d := s.Damaged()
			if d == nil || d.Path != path || d.Err == nil || d.Copy != "" {
				t.Fatalf("opened, the damage is %+v", d)
			}
			if data, _ := os.ReadFile(path); string(data) != held || len(keptCopies(t, path)) != 0 {
				t.Fatal("opening the store changed what is there")
			}
			for _, theme := range []string{"dark", "sepia"} {
				s.SetValue("theme.id", theme)
				if err := s.Flush(); err != nil {
					t.Fatal(err)
				}
			}
			kept := keptCopies(t, path)
			if len(kept) != 1 || s.Damaged().Copy != kept[0] {
				t.Fatalf("kept %q, and the damage says %q", kept, s.Damaged().Copy)
			}
			if data, _ := os.ReadFile(kept[0]); string(data) != held {
				t.Errorf("the copy holds %q, want %q", data, held)
			}
			if info, _ := os.Stat(kept[0]); runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
				t.Errorf("the copy can be read by others: %v", info.Mode())
			}
			again := open(t, path)
			if v, _ := again.Value("theme.id"); v != "sepia" || again.Damaged() != nil {
				t.Errorf("written, the theme is %v and the damage %v", v, again.Damaged())
			}
		})
	}
}

// Two damaged files kept in one second have a name each.
func TestEachDamagedFileIsKept(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	for _, held := range []string{"{one", "{two", "{three"} {
		if err := os.WriteFile(path, []byte(held), 0o644); err != nil {
			t.Fatal(err)
		}
		s := open(t, path)
		s.SetValue("theme.id", "dark")
		if err := s.Flush(); err != nil {
			t.Fatal(err)
		}
	}
	if kept := keptCopies(t, path); len(kept) != 3 {
		t.Errorf("kept %q", kept)
	}
}

// A file whose bytes cannot be read at all is kept by its name, and a store
// that can keep it nowhere writes nothing over it and says so.
func TestAFileThatCannotBeReadIsNotWrittenOver(t *testing.T) {
	if runtime.GOOS == "windows" || os.Getuid() == 0 {
		t.Skip("needs a file the test user cannot read")
	}
	dir := filepath.Join(t.TempDir(), "settings")
	path := filepath.Join(dir, "settings.json")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(`{"machines": ["north"]}`), 0o000); err != nil {
		t.Fatal(err)
	}
	s := open(t, path)
	if s.Damaged() == nil {
		t.Fatal("a file that cannot be read is no damage")
	}
	failed := make(chan error, 1)
	s.OnWriteFailed(func(_ string, err error) { failed <- err })
	os.Chmod(dir, 0o555)
	defer os.Chmod(dir, 0o755)
	s.SetValue("theme.id", "dark")
	if s.Flush() == nil {
		t.Fatal("a file that could not be kept was written over")
	}
	if err := <-failed; err == nil {
		t.Error("the failed write came with no reason")
	}
	os.Chmod(dir, 0o755)
	if err := s.Flush(); err != nil {
		t.Fatal(err)
	}
	kept := keptCopies(t, path)
	if len(kept) != 1 {
		t.Fatalf("kept %q", kept)
	}
	os.Chmod(kept[0], 0o600)
	if data, _ := os.ReadFile(kept[0]); string(data) != `{"machines": ["north"]}` {
		t.Errorf("the file kept holds %q", data)
	}
}

// A file that is not there yet is no damage.
func TestAMissingFileIsNoDamage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	s := open(t, path)
	s.SetValue("theme.id", "dark")
	if err := s.Flush(); err != nil || s.Damaged() != nil || len(keptCopies(t, path)) != 0 {
		t.Errorf("%v, %v, %q", err, s.Damaged(), keptCopies(t, path))
	}
}

// heldFor has the renames of a test fail as Windows' do while another
// program holds the file at path, for as long as given: a folder stands in
// its place, and a rename that fails for it counts as one of a held file.
func heldFor(t *testing.T, path string, long time.Duration) {
	t.Helper()
	filemove.SetHeldForTesting(func(error) bool { return true })
	t.Cleanup(func() { filemove.SetHeldForTesting(nil) })
	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatal(err)
	}
	time.AfterFunc(long, func() { os.Remove(path) })
}

// A save goes through when another program, such as a virus scanner, holds
// the file for a moment, and one held for longer ends soon, since the
// interface may be waiting for it, and stays pending.
func TestASaveWaitsForAFileHeldForAMoment(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	s := open(t, path)
	s.OnWriteFailed(func(_ string, err error) { t.Errorf("told of a failed write: %v", err) })
	heldFor(t, path, 60*time.Millisecond)
	s.SetValue("theme.id", "dark")
	if err := s.Flush(); err != nil {
		t.Fatal(err)
	}
	if v, _ := open(t, path).Value("theme.id"); v != "dark" {
		t.Errorf("the theme saved is %v", v)
	}

	path = filepath.Join(t.TempDir(), "settings.json")
	s = open(t, path)
	heldFor(t, path, time.Hour)
	s.SetValue("theme.id", "dark")
	began := time.Now()
	if s.Flush() == nil {
		t.Fatal("a file held all the while was written over")
	}
	if took := time.Since(began); took < filemove.Brief || took > filemove.Brief+time.Second {
		t.Errorf("the save was given up after %v", took)
	}
	if left, _ := filepath.Glob(filepath.Join(filepath.Dir(path), ".settings-*")); len(left) != 0 {
		t.Errorf("left behind %q", left)
	}
	os.Remove(path)
	if err := s.Flush(); err != nil {
		t.Errorf("the next save: %v", err)
	}
}
