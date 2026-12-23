// Package settings keeps per-user application settings in one JSON file:
// theme, interface size, typography, option states. It writes a single
// indented JSON object, the format the Kvit versions built with Qt saved, so
// their settings are read.
package settings

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"sync"
	"time"

	"github.com/kvit-s/kvit-ui/kvitui/internal/filemove"
)

// WriteDelay coalesces a burst of changes, such as a slider drag, into one
// write.
const WriteDelay = 500 * time.Millisecond

// Store holds the settings in memory and writes them to its file shortly
// after each change. Unknown keys survive a round trip, because the whole
// object is held and written back. A Store is safe for use from several
// goroutines.
type Store struct {
	mu          sync.Mutex
	path        string
	values      map[string]any
	dirty       bool
	timer       *time.Timer
	onChange    []func(key string)
	onWriteFail []func(path string, err error)
	// damage is the file as Open found it, nil when it was read or missing;
	// kept is set once it is out of the way of the first write.
	damage *Damage
	kept   bool
}

// Damage is a settings file that was there and could not be read: cut short
// by a power cut or a full disk, or broken by a slip in editing it by hand.
// The store then starts empty, and before its first write it keeps the file
// as it was beside itself, so that it can be repaired.
type Damage struct {
	// Path is the settings file.
	Path string
	// Err says why it could not be read.
	Err error
	// Copy is where the file is kept as it was,
	// "<Path>.damaged-<date>-<time>"; "" until the store first writes.
	Copy string
}

func (d Damage) Error() string {
	return "settings file " + d.Path + " could not be read: " + d.Err.Error()
}

// Unwrap is why the file could not be read.
func (d Damage) Unwrap() error { return d.Err }

// New returns an empty store bound to no file; values set on it are held
// until Open binds it to one.
func New() *Store { return &Store{values: map[string]any{}} }

// Open binds the store to a file and loads it. A missing file gives an empty
// store, and is created on the first write. A file that is there and cannot
// be read gives an empty store as well, and no error, so that the app still
// starts; Damaged then says so.
//
// If a write to the previous file is pending and fails, Open refuses and the
// store stays bound to the previous file with its values, since those values
// are then the only copy; discardPending gives them up instead. Open also
// refuses when the file's directory cannot be created.
func (s *Store) Open(path string, discardPending bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.dirty {
		if err := s.writeLocked(); err != nil && !discardPending {
			return err
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	s.stopTimerLocked()
	s.path = path
	s.values = map[string]any{}
	s.dirty = false
	s.damage, s.kept = nil, false
	values, err := read(path)
	switch {
	case err == nil:
		s.values = values
	case !errors.Is(err, fs.ErrNotExist):
		s.damage = &Damage{Path: path, Err: err}
	}
	return nil
}

// byteOrderMark is what some Windows editors put at the start of a file in
// UTF-8.
var byteOrderMark = []byte("\xef\xbb\xbf")

// read is the settings a file holds.
func read(path string) (map[string]any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var values map[string]any
	if err = json.Unmarshal(bytes.TrimPrefix(data, byteOrderMark), &values); err != nil {
		return nil, err
	}
	if values == nil {
		return nil, errors.New("it holds no settings")
	}
	return values, nil
}

// Damaged is what was wrong with the file the store was opened on, nil when
// it was read or was not there. An app asks after Open, since a store that
// starts empty otherwise looks like one never written, and shows the reader
// what it says. It names the copy of the file once the store has written.
func (s *Store) Damaged() *Damage {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.damage == nil {
		return nil
	}
	d := *s.damage
	return &d
}

// keepDamagedLocked puts the file Open could not read out of the way of the
// store's first write, beside it: a copy, or the file itself, renamed, where
// its bytes cannot be read.
func (s *Store) keepDamagedLocked() error {
	if s.damage == nil || s.kept {
		return nil
	}
	info, err := os.Stat(s.path)
	if errors.Is(err, fs.ErrNotExist) {
		s.kept = true
		return nil
	}
	if err != nil {
		return err
	}
	first := s.path + ".damaged-" + time.Now().Format("20060102-150405")
	name := first
	for n := 2; ; n++ {
		if _, err = os.Lstat(name); errors.Is(err, fs.ErrNotExist) {
			break
		}
		if err != nil {
			return err
		}
		name = first + "-" + strconv.Itoa(n)
	}
	if data, unread := os.ReadFile(s.path); unread != nil {
		if !info.Mode().IsRegular() {
			return unread
		}
		err = filemove.Rename(s.path, name)
	} else if err = os.WriteFile(name, data, info.Mode().Perm()); err != nil {
		os.Remove(name)
	}
	if err != nil {
		return err
	}
	s.kept, s.damage.Copy = true, name
	return nil
}

// Path is the file the store is bound to.
func (s *Store) Path() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.path
}

// Value returns a stored value as JSON decodes it (string, float64, bool,
// []any, map[string]any) and whether it was there.
func (s *Store) Value(key string) (any, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.values[key]
	return v, ok
}

// Contains reports whether a key is stored.
func (s *Store) Contains(key string) bool {
	_, ok := s.Value(key)
	return ok
}

// SetValue stores a value and schedules a write. Setting the value a key
// already has does nothing. The value is normalised through JSON, so an int
// reads back as float64, as it would after a restart.
func (s *Store) SetValue(key string, value any) {
	norm := normalise(value)
	s.mu.Lock()
	if old, ok := s.values[key]; ok && reflect.DeepEqual(old, norm) {
		s.mu.Unlock()
		return
	}
	s.values[key] = norm
	s.scheduleLocked()
	fns := append([]func(string){}, s.onChange...)
	s.mu.Unlock()
	for _, fn := range fns {
		fn(key)
	}
}

// Remove deletes a key and schedules a write.
func (s *Store) Remove(key string) {
	s.mu.Lock()
	if _, ok := s.values[key]; !ok {
		s.mu.Unlock()
		return
	}
	delete(s.values, key)
	s.scheduleLocked()
	fns := append([]func(string){}, s.onChange...)
	s.mu.Unlock()
	for _, fn := range fns {
		fn(key)
	}
}

// Flush writes now if anything is pending, for quitting and for tests.
func (s *Store) Flush() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.dirty {
		return nil
	}
	return s.writeLocked()
}

// OnValueChanged calls fn with the key after every real change.
func (s *Store) OnValueChanged(fn func(key string)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.onChange = append(s.onChange, fn)
}

// OnWriteFailed calls fn when a write does not reach disk. The values stay
// pending and are written by the next flush or change, so this is a warning
// the user can act on rather than a report of lost data.
func (s *Store) OnWriteFailed(fn func(path string, err error)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.onWriteFail = append(s.onWriteFail, fn)
}

func (s *Store) scheduleLocked() {
	s.dirty = true
	s.stopTimerLocked()
	s.timer = time.AfterFunc(WriteDelay, func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.dirty {
			_ = s.writeLocked()
		}
	})
}

func (s *Store) stopTimerLocked() {
	if s.timer != nil {
		s.timer.Stop()
		s.timer = nil
	}
}

// writeLocked writes the whole object through a temporary file renamed into
// place once its bytes are on the disk, so a crash or a power cut leaves the
// old file or the new one. The rename is tried again for a moment while
// another program holds the old file, as a virus scanner does on Windows. A
// file Open could not read is kept beside it first, and while it cannot be,
// nothing is written over it. The dirty flag is cleared only once the bytes
// are there.
func (s *Store) writeLocked() error {
	s.stopTimerLocked()
	if s.path == "" {
		s.dirty = false // nowhere to write: nothing is being lost
		return nil
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "    ")
	if err := enc.Encode(s.values); err != nil {
		return s.failLocked(err)
	}
	if err := s.keepDamagedLocked(); err != nil {
		return s.failLocked(err)
	}
	tmp, err := os.CreateTemp(filepath.Dir(s.path), ".settings-*")
	if err != nil {
		return s.failLocked(err)
	}
	_, werr := tmp.Write(buf.Bytes())
	serr := tmp.Sync()
	cerr := tmp.Close()
	if err = errors.Join(werr, serr, cerr); err == nil {
		err = filemove.Rename(tmp.Name(), s.path)
	}
	if err != nil {
		os.Remove(tmp.Name())
		return s.failLocked(err)
	}
	s.dirty = false
	return nil
}

func (s *Store) failLocked(err error) error {
	// The change stays pending for the next flush or change. No timer is
	// restarted: a location that cannot be written usually stays that way.
	s.dirty = true
	path := s.path
	for _, fn := range s.onWriteFail {
		go fn(path, err)
	}
	return err
}

func normalise(v any) any {
	data, err := json.Marshal(v)
	if err != nil {
		return v
	}
	var out any
	if json.Unmarshal(data, &out) != nil {
		return v
	}
	return out
}
