package kvitui

import (
	"runtime"
	"testing"
	"time"
	"weak"

	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
)

// A window that told a tooltip with Whole the pointer is on its panel does
// not keep the panel once nothing else does. The panel is never put in the
// window, since unison keeps one taken out of an open window for a while, and
// the tooltip is told through the window's own list, which is what could keep
// it; so this test is inside the package.
func TestAWindowDoesNotKeepAWholeTooltip(t *testing.T) {
	ui, err := New(Options{IgnoreDesktop: true})
	if err != nil {
		t.Fatal(err)
	}
	screen, err := unison.StartHeadless(unison.HeadlessConfig{Width: 400, Height: 300})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(screen.Stop)
	var w *Window
	var gone weak.Pointer[unison.Panel]
	screen.Do(func() {
		if w, err = NewWindow(ui, "Cards"); err != nil {
			t.Error(err)
			return
		}
		w.ToFront()
		panel := unison.NewPanel()
		tip := AddTooltip(ui, panel, func() string { return "" })
		tip.Whole = true
		w.tips.told = append(w.tips.told, weak.Make(tip))
		gone = weak.Make(panel)
	})
	if w == nil {
		t.Fatal("no window")
	}
	for range 20 {
		runtime.GC()
		if gone.Value() == nil {
			// The next move passes over the tooltip that is gone.
			screen.MouseMove(geom.NewPoint(20, 20), 0)
			screen.Sync()
			screen.Do(func() {
				if len(w.tips.told) != 0 {
					t.Error("the window still lists a tooltip that is gone")
				}
			})
			return
		}
		time.Sleep(20 * time.Millisecond)
		screen.Sync()
	}
	t.Error("a panel nothing else holds is kept by the window's list of tooltips")
}
