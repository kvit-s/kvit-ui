package uitest_test

import (
	"reflect"
	"runtime"
	"testing"
	"weak"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
)

// A window read with Collect is let go of once it is closed, while its
// Screens are still held: an app's test collects every window it opens and
// compares them at the end, and Screens that kept their windows held every
// one of them, with all its panels, until then. The checks find the same in
// the Screens once the window is gone, and still know its commands from one
// Screen to the next whatever their names and keys were.
func TestAScreenDoesNotKeepItsWindow(t *testing.T) {
	// The session's own window stays open, so that the headless screen goes
	// on running once the other is closed.
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		return kvitui.NewLabel(ui, "Staying")
	})
	// The pointer rests in the screen's bottom right corner, outside the
	// window: over a button, the tooltip waiting to open would hold the
	// window for half a second after it closes.
	size := s.Screen.Size()
	s.Screen.MouseMove(geom.Point{X: size.Width - 1, Y: size.Height - 1}, 0)
	var closed weak.Pointer[unison.Window]
	var command weak.Pointer[kvitui.Command]
	var screens []uitest.Screen
	s.Do(func() {
		w, err := kvitui.NewWindow(s.UI, "Closing")
		if err != nil {
			t.Error(err)
			return
		}
		// The commands act on their window, as an app's do, and hand a key
		// from one to the other.
		key := kvitui.Keys(unison.KeyU, kvitui.ModPrimary|kvitui.ModShift)
		publish := &kvitui.Command{Name: "Publish and close", Shortcut: key, Run: func() { w.AttemptClose() }}
		result := &kvitui.Command{Name: "Show result", Run: func() { w.ToFront() }, Enabled: func() bool { return w.IsVisible() }}
		w.SetBody(kvitui.Column(s.UI, kvitui.SizeSpace, kvitui.NewCommandButton(s.UI, publish), kvitui.NewCommandButton(s.UI, result)))
		w.ToFront()
		screens = append(screens, uitest.Collect("ready", w))
		publish.Name = "Close"
		screens = append(screens, uitest.Collect("nothing to publish", w))
		publish.Shortcut, result.Shortcut = kvitui.Shortcut{}, key
		screens = append(screens, uitest.Collect("published", w))
		closed, command = weak.Make(w.Window), weak.Make(publish)
	})
	if t.Failed() {
		return
	}
	s.Sync()
	before := uitest.App(screens...)
	if found(before, "KEY-5", "Ctrl+Shift+U") {
		t.Fatalf("a key handed from one command to another was reported with the window open: %v", before)
	}
	s.Do(func() { closed.Value().AttemptClose() })
	s.Sync()
	s.WaitFor("a closed window and its command to be let go of while its Screens are held", func() bool {
		runtime.GC()
		return closed.Value() == nil && command.Value() == nil
	})
	if after := uitest.App(screens...); !reflect.DeepEqual(after, before) {
		t.Errorf("with the window gone the checks report %v, and with it open %v", after, before)
	}
}
