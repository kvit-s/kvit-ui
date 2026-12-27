package capture_test

import (
	"errors"
	"image"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/kvit-s/kvit-ui/kvitui/uitest/capture"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
)

// screens is a screenshot program over one window: what each of its screens
// does to it.
type screens struct {
	*unison.HeadlessScreen
	w *kvitui.Window
}

func start(t *testing.T) screens {
	t.Helper()
	fonts, err := uitest.SharedFonts()
	if err != nil {
		t.Fatal(err)
	}
	ui, err := kvitui.New(kvitui.Options{IgnoreDesktop: true, Fonts: fonts})
	if err != nil {
		t.Fatal(err)
	}
	var s screens
	s.HeadlessScreen, err = unison.StartHeadless(unison.HeadlessConfig{Width: 900, Height: 700},
		unison.StartupFinishedCallback(func() {
			if s.w, err = kvitui.NewWindow(ui, "Garden"); err == nil {
				s.w.SetBody(kvitui.NewLabel(ui, "Beds"))
				s.w.ToFront()
			}
		}))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Stop)
	return s
}

// after returns the function that sets a screen up with step, on the
// interface's thread, and captures the window.
func (s screens) after(step func()) func() (image.Image, error) {
	return func() (image.Image, error) {
		s.Do(step)
		return s.CaptureWindow(s.w.Window), nil
	}
}

// When the step that sets a screen up panics, no picture is written under its
// name, the run's output says which screen and what went wrong, and the run
// ends with an error, while the other screens are still captured. An old
// picture of the failed screen does not stay either.
func TestAScreenWhoseSetupPanicsIsNotCaptured(t *testing.T) {
	s := start(t)
	dir := t.TempDir()
	old := filepath.Join(dir, "new-plant.png")
	if err := os.WriteFile(old, []byte("from an earlier run"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	run := capture.New(s.HeadlessScreen, &out)
	if err := run.Save(filepath.Join(dir, "beds.png"), s.after(func() {})); err != nil {
		t.Errorf("a screen that was set up failed: %v", err)
	}
	if err := run.Save(old, s.after(func() {
		var summary *kvitui.Label
		summary.Text = "Two beds"
	})); err == nil {
		t.Error("a screen whose setup panicked was captured")
	}
	if err := run.Save(filepath.Join(dir, "tools.png"), s.after(func() {})); err != nil {
		t.Errorf("the screen after a failed one failed too: %v", err)
	}
	var files []string
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		files = append(files, e.Name())
	}
	if want := []string{"beds.png", "tools.png"}; !slices.Equal(files, want) {
		t.Errorf("the run left %v, want %v", files, want)
	}
	// The output also says where it panicked.
	for _, want := range []string{"FAILED new-plant.png: ", "nil pointer dereference", "capture_test.go"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("the run's output does not have %q:\n%s", want, out.String())
		}
	}
	if err := run.Err(); err == nil || err.Error() != "1 of 3 pictures were not taken: new-plant.png" {
		t.Errorf("the run ended with %v", err)
	}
}

// Everything that leaves a screen other than it should be is a failure of that
// screen: a panic on the program's own goroutine, in work the step leaves
// behind or in a drawing, an error of the step's own, and a window that shows
// nothing.
func TestEveryWayAScreenIsNotSetUpFailsIt(t *testing.T) {
	for name, c := range map[string]struct {
		set  func(s screens) func() (image.Image, error)
		says string
	}{
		"a panic outside the interface's thread": {func(screens) func() (image.Image, error) {
			return func() (image.Image, error) { panic("no such row") }
		}, "no such row"},
		"a panic in a task the step queued": {func(s screens) func() (image.Image, error) {
			return func() (image.Image, error) {
				img := s.CaptureWindow(s.w.Window)
				s.Post(func() { panic("the answer came too early") })
				return img, nil
			}
		}, "the answer came too early"},
		"a panic while drawing": {func(s screens) func() (image.Image, error) {
			return s.after(func() {
				p := unison.NewPanel()
				p.DrawCallback = func(*unison.Canvas, geom.Rect) { panic("nothing to draw") }
				s.w.SetBody(p)
			})
		}, "nothing to draw"},
		"an error": {func(screens) func() (image.Image, error) {
			return func() (image.Image, error) { return nil, errors.New("no button named Add") }
		}, "no button named Add"},
		"a window that is not open": {func(s screens) func() (image.Image, error) {
			return func() (image.Image, error) { return s.CaptureWindow(nil), nil }
		}, "there is no picture"},
	} {
		t.Run(name, func(t *testing.T) {
			s := start(t)
			var out strings.Builder
			run := capture.New(s.HeadlessScreen, &out)
			if img, err := run.Take("new-plant", c.set(s)); err == nil || img != nil {
				t.Errorf("Take returned the picture %v and the error %v", img != nil, err)
			}
			if !strings.Contains(out.String(), "FAILED new-plant: ") || !strings.Contains(out.String(), c.says) {
				t.Errorf("the run's output is\n%s", out.String())
			}
			if err := run.Err(); err == nil || !strings.Contains(err.Error(), "1 of 1 pictures were not taken: new-plant") {
				t.Errorf("the run ended with %v", err)
			}
		})
	}
}

// A panic outside any screen, while the app starts or between two screens,
// fails the run and says where it was, and no picture is blamed for it.
func TestAPanicBetweenPicturesFailsTheRun(t *testing.T) {
	s := start(t)
	var out strings.Builder
	run := capture.New(s.HeadlessScreen, &out)
	s.Do(func() { panic("while starting") })
	if _, err := run.Take("beds", s.after(func() {})); err != nil {
		t.Errorf("the picture after it failed: %v", err)
	}
	s.Do(func() { panic("while closing") })
	err := run.Err()
	if want := "something went wrong before the first picture, after beds"; err == nil || err.Error() != want {
		t.Errorf("the run ended with %v, want %s", err, want)
	}
	for _, want := range []string{"FAILED before the first picture: ", "while starting", "FAILED after beds: ", "while closing"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("the run's output does not have %q:\n%s", want, out.String())
		}
	}
}
