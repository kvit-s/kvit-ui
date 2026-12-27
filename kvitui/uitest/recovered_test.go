package uitest_test

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
)

// trial stands in for a test that is expected to fail: it keeps what the
// failures say and runs its own cleanups.
type trial struct {
	recorder
	cleanups []func()
}

func (r *trial) Fatal(args ...any)                 { r.Error(args...); runtime.Goexit() }
func (r *trial) Fatalf(format string, args ...any) { r.Errorf(format, args...); runtime.Goexit() }
func (r *trial) Cleanup(f func())                  { r.cleanups = append(r.cleanups, f) }

// failures runs a test to its end, cleanups included, and returns what it
// failed with.
func failures(t *testing.T, test func(t testing.TB)) []string {
	t.Helper()
	r := &trial{recorder: recorder{TB: t}}
	in := func(f func()) {
		done := make(chan struct{})
		go func() {
			defer close(done)
			f()
		}()
		<-done
	}
	in(func() { test(r) })
	for i := len(r.cleanups) - 1; i >= 0; i-- {
		in(r.cleanups[i])
	}
	return r.errors
}

// centred places a popup in the middle of the window.
func centred(bounds geom.Rect, size geom.Size) geom.Rect {
	return geom.NewRect(bounds.CenterX()-size.Width/2, bounds.CenterY()-size.Height/2, size.Width, size.Height)
}

func label(ui *kvitui.UI) unison.Paneler { return kvitui.NewLabel(ui, "Beds") }

// plantDialog is a dialog that asks the app's model for the beds a plant can go
// in while it is built, and says how many there are. beds calls back at once,
// or later. safe builds the line the answer is written to before asking, which
// is the order a dialog needs.
func plantDialog(ui *kvitui.UI, beds func(func([]string)), safe bool) *kvitui.Dialog {
	var summary *kvitui.Label
	bed := kvitui.NewSelect(ui, "Bed")
	ask := func() {
		beds(func(names []string) {
			for _, n := range names {
				bed.Options = append(bed.Options, kvitui.Option{Value: n, Label: n})
			}
			summary.SetText(fmt.Sprintf("%d beds to choose from", len(names)))
		})
	}
	if !safe {
		ask()
	}
	summary = kvitui.NewLabel(ui, "")
	if safe {
		ask()
	}
	d := kvitui.NewDialog(ui, "New plant", bed, summary)
	d.ConfirmText = "Add plant"
	return d
}

func answerAtOnce(answer func([]string)) { answer([]string{"North", "South"}) }

// A dialog that asks for choices while it is built is opened over a model that
// answers at once. One that asks before it has built the line the answer is
// written to panics there, and only there: over a model that answers later it
// opens, so the check has to use the one that answers at once.
func TestTheOpeningCheckFindsADialogThatAsksTooEarly(t *testing.T) {
	later := func(answer func([]string)) { unison.InvokeTask(func() { answerAtOnce(answer) }) }
	for _, c := range []struct {
		name string
		beds func(func([]string))
		safe bool
		want string // in the failure, "" for none
	}{
		{"asks too early, answered at once", answerAtOnce, false, "the New plant dialog did not open properly"},
		{"asks too early, answered later", later, false, ""},
		{"asks last, answered at once", answerAtOnce, true, ""},
		{"asks last, answered later", later, true, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := failures(t, func(t testing.TB) {
				s := uitest.Open(t, uitest.Options{}, label)
				s.CheckOpens("the New plant dialog", func() {
					s.Do(func() { plantDialog(s.UI, c.beds, c.safe).Open(s.Window) })
				})
			})
			if c.want == "" && len(got) > 0 {
				t.Errorf("failed with %v", got)
			}
			if c.want != "" && (len(got) != 1 || !strings.Contains(got[0], c.want) || !strings.Contains(got[0], "plantDialog")) {
				t.Errorf("failed with %v, want one failure with %q and the function that panicked", got, c.want)
			}
		})
	}
}

// The opening check finds an action that opens nothing, and takes a dialog, a
// popover and another window for opened.
func TestTheOpeningCheckFindsWhatOpensNothing(t *testing.T) {
	for name, c := range map[string]struct {
		act    func(s *uitest.Session)
		opened bool
	}{
		"nothing": {func(*uitest.Session) {}, false},
		"a dialog already open": {func(s *uitest.Session) {
			// Refused, since another dialog is open (WIN-7).
			d := kvitui.NewMessage(s.UI, "Bed removed", "")
			d.Kind, d.ConfirmText = kvitui.DialogAsk, "Remove"
			d.Open(s.Window)
		}, false},
		"a popover": {func(s *uitest.Session) {
			s.Window.Show(&kvitui.Popup{Panel: kvitui.NewLabel(s.UI, "Beds"), Place: centred})
		}, true},
		"a tooltip": {func(s *uitest.Session) {
			s.Window.Show(&kvitui.Popup{Panel: kvitui.NewLabel(s.UI, "Beds"), Place: centred, Passive: true})
		}, false},
		"a window": {func(s *uitest.Session) {
			if w, err := kvitui.NewWindow(s.UI, "Beds"); err == nil {
				w.ToFront()
			}
		}, true},
	} {
		t.Run(name, func(t *testing.T) {
			got := failures(t, func(t testing.TB) {
				s := uitest.Open(t, uitest.Options{}, label)
				if name == "a dialog already open" {
					s.Do(func() { plantDialog(s.UI, answerAtOnce, true).Open(s.Window) })
				}
				s.CheckOpens("the bed list", func() { s.Do(func() { c.act(s) }) })
			})
			if c.opened && len(got) > 0 {
				t.Errorf("failed with %v", got)
			}
			if !c.opened && (len(got) != 1 || !strings.Contains(got[0], "the bed list did not open")) {
				t.Errorf("failed with %v, want that nothing opened", got)
			}
		})
	}
}

// A panic that unison recovers fails the test, once: where the window is built,
// at the picture or the words after it, and at the end of a test that takes
// neither. One that the test asked for with Recovered does not.
func TestARecoveredPanicFailsTheTest(t *testing.T) {
	dir := t.TempDir()
	open := func(t testing.TB) *uitest.Session {
		s := uitest.Open(t, uitest.Options{}, label)
		s.Do(func() { panic("no such bed") })
		return s
	}
	for name, c := range map[string]struct {
		test func(t testing.TB)
		says string // "" for a test that passes
	}{
		"while the window is built": {func(t testing.TB) {
			uitest.Open(t, uitest.Options{}, func(*kvitui.UI) unison.Paneler { panic("no such bed") })
			t.Error("the test went on")
		}, "the window does not show what the test built"},
		"before a picture": {func(t testing.TB) {
			open(t).Capture()
			t.Error("the test went on")
		}, "a picture of the window would not show what the test set up"},
		"before the words are written": {func(t testing.TB) {
			open(t).WriteWords(dir, "beds")
			t.Error("the test went on")
		}, "the window's words would not be those of what the test set up"},
		"and nothing is asked": {func(t testing.TB) { open(t) }, "unison recovered a panic and went on"},
		"in a window the app opened": {func(t testing.TB) {
			s := uitest.Open(t, uitest.Options{}, label)
			attached := uitest.Attach(t, s.Screen, s.UI, s.Window)
			attached.Do(func() { panic("no such bed") })
		}, "unison recovered a panic and went on"},
		"and the test expects it": {func(t testing.TB) {
			s := open(t)
			if got := s.Recovered(); len(got) != 1 || !strings.Contains(got[0].Error(), "no such bed") {
				t.Errorf("Recovered returned %v", got)
			}
			s.Capture()
		}, ""},
	} {
		t.Run(name, func(t *testing.T) {
			got := failures(t, c.test)
			if c.says == "" {
				if len(got) > 0 {
					t.Errorf("failed with %v", got)
				}
				return
			}
			if len(got) != 1 || !strings.Contains(got[0], c.says) || !strings.Contains(got[0], "no such bed") {
				t.Errorf("failed with %v, want one failure saying %q and what the panic was", got, c.says)
			}
		})
	}
	if files, err := os.ReadDir(dir); err != nil || len(files) != 0 {
		t.Errorf("words were written after a panic: %v, %v", files, err)
	}
}
