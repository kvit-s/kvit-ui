package kvitui

import (
	_ "embed"

	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
)

// busyPointerSVG is the busy pointer's picture: the arrow, with a ring below
// its right that says the window is at work, as Windows' pointer for work in
// the background has. unison draws every pointer from a picture of its own
// and can show none of the system's, so the ring stands still where the
// system's turns.
//
//go:embed busypointer.svg
var busyPointerSVG string

// busyHotX and busyHotY are the arrow's tip, as shares of the picture's
// width and height: where unison's own arrow points.
const busyHotX, busyHotY = 8.0 / 24, 4.0 / 24

var (
	busyDrawing  *unison.SVG
	busyArrowNow *unison.Cursor // built when first asked for
	busyWatching bool           // told when the reader's pointer size or colours change
)

// busyArrow is the busy pointer, in the pointer size and colours the reader
// chose, built again once they change.
func busyArrow() *unison.Cursor {
	if busyArrowNow == nil {
		if busyDrawing == nil {
			busyDrawing = unison.MustSVGFromContentString(busyPointerSVG)
		}
		busyArrowNow = unison.NewThemedCursorFromSVG(busyDrawing, geom.NewPoint(busyHotX, busyHotY))
		if !busyWatching {
			busyWatching = true
			unison.CursorChangedCallback(func() {
				if busyArrowNow != nil {
					busyArrowNow.Destroy()
					busyArrowNow = nil
				}
			})
		}
	}
	return busyArrowNow
}

// Busy shows the busy pointer, the arrow with a ring below it, over the
// window while short work goes on that nothing else shows, one to five
// seconds (FDB-2), and returns what puts the arrow back, to call once the
// work ends; calls may overlap, and the arrow comes back with the last. The
// window still answers the reader meanwhile, so the pointer is the one
// Windows shows for work in the background rather than its wait pointer.
// Over a control with a pointer of its own, a field's I-beam or a link's
// hand, that pointer stays, since it says what a press there does.
//
// Longer work shows a Progress, or a ProgressRing where its result will
// appear, and only one indicator shows at a time: the busy pointer does not
// show while either is in the window. Nor does it on the macOS form, since a
// Mac app sets no wait pointer and the system shows its own only when the
// app stops answering.
func (w *Window) Busy() (done func()) {
	w.busy++
	w.UpdateCursorNow()
	ended := false
	return func() {
		if ended {
			return
		}
		ended = true
		w.busy--
		if w.IsValid() {
			w.UpdateCursorNow()
		}
	}
}

// busyPointer is the pointer where nothing under it sets another: the busy
// arrow while Busy holds the window, and nil, unison's arrow, otherwise. It
// is read each time the pointer is asked for, as a colour is read at draw
// time, so the form and any progress indicator are those of the moment.
func (w *Window) busyPointer() *unison.Cursor {
	if w.busy == 0 || w.ui.Form() == FormMac || w.showsProgress() {
		return nil
	}
	return busyArrow()
}

// showsProgress says whether a Progress or a ProgressRing is in the window,
// not hidden.
func (w *Window) showsProgress() bool {
	var shows func(p *unison.Panel) bool
	shows = func(p *unison.Panel) bool {
		if p.Hidden {
			return false
		}
		switch p.Self.(type) {
		case *Progress, *ProgressRing:
			return true
		}
		for _, c := range p.Children() {
			if shows(c) {
				return true
			}
		}
		return false
	}
	return shows(w.Content())
}

// arrow is the pointer for a part of p where a press does nothing of its
// own: the busy arrow while p's window is busy, unison's arrow otherwise.
func (u *UI) arrow(p unison.Paneler) *unison.Cursor {
	if w := u.windowOf(p); w != nil {
		if c := w.busyPointer(); c != nil {
			return c
		}
	}
	return unison.ArrowCursor()
}
