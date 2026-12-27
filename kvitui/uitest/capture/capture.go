// Package capture takes the pictures of a screenshot run: the program that
// sets up an app's screens one after another on a headless screen and writes a
// picture of each. It is what notices that a screen was not set up.
//
// unison recovers a panic in anything it calls, a function given to
// HeadlessScreen.Do included, and goes on. The panic is then only in
// HeadlessScreen.Errors, and the window shows whatever it showed before: when
// the function that opens a dialog panics, the picture named after the dialog
// is a good one of the window behind it. A Run looks for such a panic after
// each screen, writes no picture of a screen that had one, says at once which
// screen it was and what went wrong, and gives an error at the end for the
// program to exit with:
//
//	run := capture.New(screen, os.Stderr)
//	for _, s := range screens {
//		run.Save(filepath.Join(dir, s.name+".png"), func() (image.Image, error) {
//			if err := s.setUp(screen); err != nil {
//				return nil, err
//			}
//			return screen.CaptureWindow(w.Window), nil
//		})
//	}
//	if err := run.Err(); err != nil {
//		fmt.Fprintln(os.Stderr, err)
//		os.Exit(1)
//	}
//
// Start the headless screen without unison.RecoveryCallback. With one, unison
// gives the panics to that function alone, and a Run sees nothing of them.
//
// The package does not import testing, so a program can have its screenshot
// run behind a flag. A test takes its pictures with uitest.Session.Capture,
// which looks for the same panics.
package capture

import (
	"errors"
	"fmt"
	"image"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/richardwilkes/toolbox/v2/xos"
	"github.com/richardwilkes/unison"
)

// Run is one screenshot run on a headless screen. Its methods are called from
// the goroutine that drives the screen, not from the interface's thread.
type Run struct {
	screen *unison.HeadlessScreen
	out    io.Writer
	seen   int      // how many of the screen's errors have been reported
	asked  int      // how many pictures were asked for
	last   string   // the picture asked for last
	failed []string // the pictures that were not taken
	beside []string // where something went wrong outside a picture
}

// New starts a run on a headless screen. Failures are written to out as they
// happen: give it os.Stderr, or wherever the run's output is read.
func New(screen *unison.HeadlessScreen, out io.Writer) *Run {
	return &Run{screen: screen, out: out}
}

// Take sets up one screen and returns its picture. set does both, on the
// calling goroutine, so it can use the screen's Do, Click and CaptureWindow. It
// returns an error when it finds that the screen is not what name says, such as
// a button to press that is not there.
//
// When set returns an error or no picture, when it panics, or when unison
// recovered a panic by the time everything set started is done, Take writes
// name and the reason to the run's output and returns the error and no picture.
// The run can go on: set of the next screen should put the window back to a
// state it knows, since the failed one may have left it half set up.
func (r *Run) Take(name string, set func() (image.Image, error)) (image.Image, error) {
	r.between()
	r.asked++
	r.last = name
	var img image.Image
	var err error
	xos.SafeCall(func() { img, err = set() }, func(panicked error) { err = panicked })
	// What set left waiting to run, or to be drawn, can panic too.
	r.screen.Sync()
	// The recovered ones first: set can panic, or find something missing,
	// because of one.
	err = errors.Join(append(r.recovered(), err)...)
	if err == nil && none(img) {
		err = errors.New("there is no picture: the window was never drawn, or is not open")
	}
	if err != nil {
		return nil, r.fail(name, err)
	}
	return img, nil
}

// Save is Take with the picture written to a PNG file, which is named in the
// failure. A file of that name from an earlier run is removed first, so that
// after a failure there is no old picture to be taken for a new one.
func (r *Run) Save(path string, set func() (image.Image, error)) error {
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		r.asked++
		return r.fail(filepath.Base(path), err)
	}
	img, err := r.Take(filepath.Base(path), set)
	if err != nil {
		return err
	}
	if err = write(path, img); err != nil {
		os.Remove(path)
		return r.fail(filepath.Base(path), err)
	}
	return nil
}

// Err is nil when every picture was taken and nothing else went wrong, and
// otherwise says how many were not, and which. Ask it at the end of the run,
// after closing what the run opened, and make the program's exit status follow
// it.
func (r *Run) Err() error {
	r.screen.Sync()
	r.between()
	var parts []string
	if len(r.failed) > 0 {
		parts = append(parts, fmt.Sprintf("%d of %d pictures were not taken: %s", len(r.failed), r.asked, strings.Join(r.failed, ", ")))
	}
	if len(r.beside) > 0 {
		parts = append(parts, "something went wrong "+strings.Join(r.beside, ", "))
	}
	if len(parts) == 0 {
		return nil
	}
	return errors.New(strings.Join(parts, "; "))
}

// between reports what went wrong since the last picture and outside any, such
// as a panic while the app started or while a window was closed.
func (r *Run) between() {
	found := r.recovered()
	if len(found) == 0 {
		return
	}
	where := "before the first picture"
	if r.last != "" {
		where = "after " + r.last
	}
	r.beside = append(r.beside, where)
	fmt.Fprintf(r.out, "FAILED %s: %v\n", where, errors.Join(found...))
}

// recovered are the errors the screen has recorded since it was last asked.
func (r *Run) recovered() []error {
	all := r.screen.Errors()
	found := all[r.seen:]
	r.seen = len(all)
	return found
}

func (r *Run) fail(name string, err error) error {
	r.failed = append(r.failed, name)
	fmt.Fprintf(r.out, "FAILED %s: %v\n", name, err)
	return fmt.Errorf("%s: %w", name, err)
}

// none reports whether there is no picture, which from CaptureWindow is a nil
// *image.NRGBA rather than a nil image.Image.
func none(img image.Image) bool {
	p, ok := img.(*image.NRGBA)
	return img == nil || ok && p == nil
}

func write(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err = png.Encode(f, img); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
