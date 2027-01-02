package kvitui_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
)

// A pane taller than the screen scrolls in the settings window, which stays on
// the screen whole, and the window follows a pane that grows or shrinks while
// it is shown.
func TestTheSettingsWindowStaysOnTheScreen(t *testing.T) {
	for _, look := range []kvitui.Look{kvitui.LookKvit, kvitui.LookMac} {
		t.Run(look.String(), func(t *testing.T) {
			const screenHeight = 600
			var settings *kvitui.SettingsWindow
			var column *unison.Panel
			var rows []*kvitui.SettingRow
			s := uitest.Open(t, uitest.Options{Form: kvitui.FormMac, Look: look, Width: 1000, Height: screenHeight}, func(ui *kvitui.UI) unison.Paneler {
				var all []unison.Paneler
				for i := range 30 {
					name := fmt.Sprintf("Setting %d", i+1)
					row := kvitui.NewSettingRow(ui, name, "", kvitui.NewSwitch(ui, ""))
					rows = append(rows, row)
					all = append(all, kvitui.FullWidth(row))
				}
				column = kvitui.Stack(ui, kvitui.SizeSpace, all...)
				settings = kvitui.NewSettingsWindow(ui,
					kvitui.SettingsPane{Name: "General", Symbol: "settings", Content: column},
					kvitui.SettingsPane{Name: "Privacy", Symbol: "lock", Content: kvitui.NewLabel(ui, "Nothing to set")})
				return kvitui.NewLabel(ui, "The app")
			})
			s.Do(func() {
				if err := settings.Open(); err != nil {
					t.Fatal(err)
				}
			})
			s.Sync()
			frame := func() (r geom.Rect) {
				s.Sync()
				s.Do(func() { r = settings.Window().FrameRect() })
				return r
			}
			bottom := func(row int) (y float32) {
				s.Do(func() { y = rows[row].RectToRoot(rows[row].ContentRect(true)).Bottom() })
				return y
			}
			r := frame()
			if r.Y < 0 || r.Bottom() > screenHeight {
				t.Fatalf("the window is at %v on a screen %d tall", r, screenHeight)
			}
			last := len(rows) - 1
			if bottom(last) <= r.Height {
				t.Fatal("the pane fits, so nothing here scrolls")
			}
			for range 40 {
				s.Screen.Wheel(r.Center(), geom.NewPoint(0, -1), 0)
			}
			s.Sync()
			if y := bottom(last); y > r.Height {
				t.Errorf("scrolled to its end, the last setting ends at %.0f in a window %.0f tall", y, r.Height)
			}
			// Another pane and back: the pane starts at its top.
			s.Do(func() { settings.Panes.Show(1) })
			if small := frame(); small.Height >= r.Height {
				t.Errorf("on a short pane the window is still %.0f tall", small.Height)
			}
			s.Do(func() { settings.Panes.Show(0) })
			if again := frame(); again.Height != r.Height || bottom(last) <= r.Height {
				t.Errorf("shown again, the window is %.0f tall and the last setting ends at %.0f", again.Height, bottom(last))
			}
			// A pane that shrinks and grows takes the window with it.
			hide := func(hidden bool) {
				s.Do(func() {
					for _, row := range rows[5:] {
						row.Hidden = hidden
					}
					column.MarkForLayoutRecursively()
					kvitui.Relayout(column, false)
				})
			}
			hide(true)
			short := frame()
			if short.Height >= r.Height || bottom(4) > short.Height {
				t.Errorf("with five settings the window is %.0f tall and the last ends at %.0f", short.Height, bottom(4))
			}
			hide(false)
			if tall := frame(); tall.Height != r.Height || tall.Y < 0 || tall.Bottom() > screenHeight {
				t.Errorf("with every setting back the window is at %v", tall)
			}
			// The keyboard reaches a setting below the fold, which scrolls into view.
			for range len(rows) {
				s.Screen.KeyPress(unison.KeyTab, 0)
			}
			s.Sync()
			if n := focusedNode(s.Screen, settings.Window()); n == nil || n.Name != "Setting 30" {
				t.Errorf("Tab through every setting ends on %v", n)
			} else if n.Bounds.Bottom() > r.Height {
				t.Errorf("with the keyboard on it, the last switch ends at %.0f in a window %.0f tall", n.Bounds.Bottom(), r.Height)
			}
			// Closed and opened again, it is on the screen and at its top.
			s.Do(func() {
				settings.Close()
				if err := settings.Open(); err != nil {
					t.Fatal(err)
				}
			})
			if again := frame(); again.Height != r.Height || again.Y < 0 || again.Bottom() > screenHeight || bottom(last) <= r.Height {
				t.Errorf("opened again, the window is at %v and the last setting ends at %.0f", again, bottom(last))
			}
		})
	}
}

// Moved to a screen with less room, the settings window shrinks to it, and
// moved back, it grows again. A headless session has one screen, so the test
// changes how much of it is usable and then moves the window.
func TestTheSettingsWindowFitsTheScreenItIsMovedTo(t *testing.T) {
	var settings *kvitui.SettingsWindow
	s := uitest.Open(t, uitest.Options{Form: kvitui.FormMac, Width: 1000, Height: 900}, func(ui *kvitui.UI) unison.Paneler {
		var all []unison.Paneler
		for i := range 30 {
			all = append(all, kvitui.FullWidth(kvitui.NewSettingRow(ui, fmt.Sprintf("Setting %d", i+1), "", kvitui.NewSwitch(ui, ""))))
		}
		settings = kvitui.NewSettingsWindow(ui, kvitui.SettingsPane{Name: "General", Symbol: "settings", Content: kvitui.Stack(ui, kvitui.SizeSpace, all...)})
		return kvitui.NewLabel(ui, "The app")
	})
	s.Do(func() {
		if err := settings.Open(); err != nil {
			t.Fatal(err)
		}
	})
	frame := func() (r geom.Rect) {
		s.Do(func() { r = settings.Window().FrameRect() })
		return r
	}
	// The move is only reported, as a drag is, since placing the window here
	// would also apply its largest size.
	moveTo := func(room geom.Rect) {
		s.Do(func() {
			unison.PrimaryDisplay().Usable = room
			settings.Window().MovedCallback()
		})
		s.WaitFor(fmt.Sprintf("the window to fill the height of %v", room), func() bool {
			r := settings.Window().FrameRect()
			return r.Y == room.Y && r.Height == room.Height
		})
	}
	moveTo(geom.NewRect(0, 25, 1000, 575))
	moveTo(geom.NewRect(0, 0, 1000, 900))
	// A move that leaves the room as it was leaves the window where it was put,
	// also partly off the screen.
	s.Do(func() {
		r := settings.Window().ContentRect()
		r.X = -200
		settings.Window().SetContentRect(r)
	})
	put := frame()
	time.Sleep(400 * time.Millisecond)
	if r := frame(); r != put || put.X != -200 {
		t.Errorf("put at %v, the window went to %v", put, r)
	}
}
