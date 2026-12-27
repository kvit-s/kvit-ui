package uitest

import (
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/richardwilkes/unison"
)

// recovered is what a test has been told of the panics unison recovered on its
// headless screen. unison goes on after each, so a test that does not ask is
// told nothing. Every Session of a screen shares one, so each panic is reported
// once.
type recovered struct {
	screen *unison.HeadlessScreen
	lock   sync.Mutex
	seen   int
}

// watched are the screens with a Session, until their tests end.
var watched sync.Map // *unison.HeadlessScreen to *recovered

// watch returns what a screen's Sessions share, and fails the test when it ends
// for the panics nothing has reported by then.
func watch(t testing.TB, screen *unison.HeadlessScreen) *recovered {
	t.Helper()
	was, known := watched.LoadOrStore(screen, &recovered{screen: screen})
	r := was.(*recovered)
	if !known {
		t.Cleanup(func() {
			watched.Delete(screen)
			for _, err := range r.take() {
				t.Errorf("uitest: unison recovered a panic and went on: %v", err)
			}
		})
	}
	return r
}

// panicked is how the message of a recovered panic starts, which
// xos.PanicRecovery gives it. The screen's other errors are what it refused or
// gave up waiting for: a test that stops the clock halfway through a movement
// and draws the window there leaves such a wait behind, and nothing is wrong.
const panicked = "recovered from panic"

// take are the panics since it was last called.
func (r *recovered) take() []error {
	r.lock.Lock()
	defer r.lock.Unlock()
	all := r.screen.Errors()
	found := slices.DeleteFunc(all[r.seen:], func(err error) bool { return !strings.HasPrefix(err.Error(), panicked) })
	r.seen = len(all)
	return found
}

// Recovered returns the panics unison has recovered on the headless screen
// since they were last asked for or reported: in a function given to Do, a
// control's callback, a task or a drawing. unison goes on after each, so the
// Session fails the test for them: Open for a panic in build, Capture, Words
// and WriteWords for one before the picture or the list, CheckOpens for one
// while it opens something, and otherwise the end of the test. A test that
// panics on purpose calls Recovered and checks what it returns, which the
// Session then does not report. There are none when the app started the screen
// with a unison.RecoveryCallback of its own, which is given them instead.
func (s *Session) Recovered() []error { return s.recovered.take() }

// failRecovered ends the test when something has panicked since the last
// report. what says what it spoils.
func (s *Session) failRecovered(what string) {
	s.t.Helper()
	if found := s.Recovered(); len(found) > 0 {
		s.t.Fatalf("uitest: %s, since unison recovered a panic and went on: %v", what, errors.Join(found...))
	}
}
