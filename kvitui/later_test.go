package kvitui_test

import (
	"runtime"
	"strings"
	"testing"
	"time"
	"weak"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/phone"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/unison"
)

// letGoWithin is how soon after its window is gone an interface has to be let
// go of: well over unison's own blink of 560 ms and the half second before a
// tooltip shows, which may still be waiting then, and well under every wait of
// TestAWaitingTaskDoesNotKeepTheInterface, the shortest of which is 12 s.
const letGoWithin = 6 * time.Second

// An interface whose window is gone is let go of soon after, though something
// in the window asked for a task many seconds ahead: a field's caret coming to
// rest, a toast or a tooltip going away, a pairing code's minutes counted
// down. An application has one interface and would not notice, but a test run
// makes one for each test, with its window, and all those of the last seconds
// would be in memory together.
func TestAWaitingTaskDoesNotKeepTheInterface(t *testing.T) {
	t.Cleanup(kvitui.SetCaretRestAfter(time.Minute))
	// A tooltip stays 60 ms for each character, so this one stays 12 s.
	long := strings.Repeat("A long tip. ", 17)[:200]
	hover := func(s *uitest.Session, p unison.Paneler) {
		s.Screen.MouseMove(s.Screen.PanelCenter(p), 0)
		s.WaitFor("the tooltip", func() bool { return len(s.Window.Popups()) == 1 })
	}
	for _, c := range []struct {
		name string
		// use shows something in a window of its own and has it ask for its
		// task.
		use func(t *testing.T) *uitest.Session
	}{
		{"nothing waiting", func(t *testing.T) *uitest.Session {
			// Not a field, which would have the keyboard: a window gives it to
			// its first control as it opens.
			return uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler { return kvitui.NewButton(ui, "Import") })
		}},
		{"a field with the keyboard", func(t *testing.T) *uitest.Session {
			var f *kvitui.Field
			s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
				f = kvitui.NewField(ui)
				return f
			})
			s.Do(func() { f.Edit().RequestFocus() })
			s.WaitFor("the field to have the keyboard", func() bool { return f.Edit().Focused() })
			return s
		}},
		{"a toast", func(t *testing.T) *uitest.Session {
			var toast *kvitui.Toast
			s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
				toast = kvitui.NewToast(ui, "Copied")
				toast.Timeout = time.Minute
				return toast
			})
			s.Do(toast.Shown)
			return s
		}},
		{"a control's tooltip", func(t *testing.T) *uitest.Session {
			var b *kvitui.Button
			s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
				b = kvitui.NewButton(ui, "Import")
				b.Explanation = long
				return kvitui.Left(b)
			})
			hover(s, b)
			return s
		}},
		{"a panel's tooltip", func(t *testing.T) *uitest.Session {
			owner := box(120, 30)
			s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
				kvitui.AddTooltip(ui, owner, func() string { return long })
				return kvitui.Left(owner)
			})
			hover(s, owner)
			return s
		}},
		{"a cell's tooltip", func(t *testing.T) *uitest.Session {
			var cell *kvitui.Cell
			s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
				cell = kvitui.NewCell(ui, kvitui.CellText, kvitui.CellValue{Text: long})
				return kvitui.Width(ui, kvitui.Px(120), cell)
			})
			hover(s, cell)
			return s
		}},
		{"a pairing code", func(t *testing.T) *uitest.Session {
			return uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
				return kvitui.NewPhoneSettings(ui, codeWaiting{}, "phone.pages")
			})
		}},
	} {
		var ui weak.Pointer[kvitui.UI]
		// The window goes as the inner test ends.
		if !t.Run(c.name, func(t *testing.T) { ui = weak.Make(c.use(t).UI) }) {
			continue
		}
		gone := time.Now()
		for runtime.GC(); ui.Value() != nil; runtime.GC() {
			if time.Since(gone) > letGoWithin {
				t.Errorf("%s: the interface is still held %v after its window went", c.name, letGoWithin)
				break
			}
			time.Sleep(50 * time.Millisecond)
		}
	}
}

// A task asked for with Later runs with what it was asked for while that is in
// use, and is dropped, without keeping it, once it is not.
func TestLaterRunsOnlyForWhatIsStillInUse(t *testing.T) {
	const wait = 200 * time.Millisecond
	type owner struct{ held [64]byte }
	var ran []*owner
	note := func(o *owner) { ran = append(ran, o) }
	kept := &owner{}
	var gone weak.Pointer[owner]
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler { return kvitui.NewLabel(ui, "Rent") })
	s.Do(func() {
		dropped := &owner{}
		gone = weak.Make(dropped)
		kvitui.Later(dropped, wait, note)
		// Asked for after the other, so it has had its turn when this ran.
		kvitui.Later(kept, wait+50*time.Millisecond, note)
	})
	runtime.GC()
	if gone.Value() != nil {
		t.Error("a task that waits keeps what it was asked for")
	}
	s.WaitFor("the task to run", func() bool { return len(ran) > 0 })
	s.Do(func() {
		if len(ran) != 1 || ran[0] != kept {
			t.Errorf("%d tasks ran, want the one whose owner is in use", len(ran))
		}
	})
}

// codeWaiting is an app's pages with a pairing code that waits for a phone.
type codeWaiting struct{}

func (codeWaiting) Status() phone.Status {
	return phone.Status{On: true, Code: "482 913", Expires: time.Now().Add(10 * time.Minute)}
}
func (codeWaiting) NewCode() (string, time.Time, error) { return "", time.Time{}, nil }
func (codeWaiting) Unpair(string) error                 { return nil }
func (codeWaiting) SetUpTailscale(func(error))          {}
func (codeWaiting) RefreshTailscale()                   {}
