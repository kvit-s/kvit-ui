package platform

import (
	"image"
	"image/color"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// The Windows Runtime takes the toast and the handlers, whose interfaces are
// written here by hand. The toast is not shown: tests put nothing on the
// desktop.
func TestWindowsTakesTheToast(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	w := winToasts{do: func(f func()) { f() }, clicked: func(string) {}, failed: func(Notification) {}}
	if err := w.start(); err != nil {
		t.Fatal(err)
	}
	defer w.close()
	for _, n := range []Notification{
		{Title: "The backup must start by 12:15", Message: "It waits for the disk.", ID: "backup", Urgent: true},
		{Title: `A < B & "C"`, Message: "A control\x01character", Urgent: true},
	} {
		object, err := newToast(n, "")
		if err != nil {
			t.Fatalf("%q: %v", n.Title, err)
		}
		toast := &winToast{id: n.ID, object: object}
		if err := w.listen(toast, n); err != nil {
			t.Errorf("%q: %v", n.Title, err)
		}
		toast.release()
	}
	toastHandlers.Range(func(any, any) bool {
		t.Error("a toast let go of still holds a handler")
		return false
	})
	notifier, err := newToastNotifier("Kvit.test")
	if err != nil {
		t.Fatal(err)
	}
	notifier.release()
}

// A toast Windows refuses after taking it becomes a balloon, unless the app
// has withdrawn it by then; one that is clicked reports its ID once and is
// let go of.
func TestARefusedToastBecomesABalloonWhileItIsWanted(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	var clicked, balloons []string
	w := winToasts{do: func(f func()) { f() }, clicked: func(id string) { clicked = append(clicked, id) },
		failed: func(n Notification) { balloons = append(balloons, n.ID) }}
	if err := w.start(); err != nil {
		t.Fatal(err)
	}
	defer w.close()
	// raise calls the handlers the toast was given, as Windows does.
	raise := func(iid *windows.GUID) {
		toastHandlers.Range(func(h, _ any) bool {
			if h := h.(*toastHandler); h.iid == iid {
				h.invoke(nil)
			}
			return true
		})
	}
	hold := func(id string) {
		n := Notification{Title: "The backup must start by 12:15", ID: id, Urgent: true}
		object, err := newToast(n, "")
		if err != nil {
			t.Fatal(err)
		}
		toast := &winToast{id: id, object: object}
		if err := w.listen(toast, n); err != nil {
			t.Fatal(err)
		}
		w.shown = append(w.shown, toast)
	}
	hold("refused")
	raise(&iidToastFailedEvent)
	raise(&iidToastFailedEvent)
	if len(balloons) != 1 || balloons[0] != "refused" || len(w.shown) != 0 {
		t.Errorf("balloons %q and %d toasts held; want the refused one's balloon alone", balloons, len(w.shown))
	}
	hold("clicked")
	raise(&iidToastActivatedEvent)
	if len(clicked) != 1 || clicked[0] != "clicked" || len(w.shown) != 0 {
		t.Errorf("clicks %q and %d toasts held", clicked, len(w.shown))
	}
}

// A handler answers for its own interface, calls back with what Windows
// gives it, and is let go of with its last reference.
func TestTheToastHandlerIsAComObject(t *testing.T) {
	called := 0
	h := newToastHandler(&iidToastActivatedEvent, func(*comObject) { called++ })
	object := (*comObject)(unsafe.Pointer(h))
	for _, c := range []struct {
		iid  windows.GUID
		want bool
	}{{iidUnknown, true}, {iidAgileObject, true}, {iidToastActivatedEvent, true}, {iidToastFailedEvent, false}} {
		other, err := object.as(&c.iid)
		if (err == nil) != c.want || (other != nil) != c.want {
			t.Errorf("asked for %v: %v, %v", c.iid, other, err)
		}
		if other != nil {
			other.release()
		}
	}
	const invoke = 3
	object.call(invoke, 0, 0)
	if called != 1 {
		t.Errorf("called %d times", called)
	}
	if _, held := toastHandlers.Load(h); !held {
		t.Error("a handler still referred to was let go of")
	}
	object.release()
	if _, held := toastHandlers.Load(h); held {
		t.Error("a handler with no references is still held")
	}
}

// A toast's picture is one file however often it is posted, and those no
// toast can still be showing are deleted.
func TestAToastsPictureIsKeptWhileItIsNeeded(t *testing.T) {
	t.Setenv("LocalAppData", t.TempDir())
	picture := func(c color.Color) []image.Image { return []image.Image{square(48, c)} }
	if path := saveToastPicture("Kvit.test", nil); path != "" {
		t.Errorf("no picture was saved as %s", path)
	}
	old := saveToastPicture("Kvit.test", picture(color.White))
	if again := saveToastPicture("Kvit.test", picture(color.White)); old == "" || again != old {
		t.Fatalf("the same picture is %q and %q", old, again)
	}
	past := time.Now().Add(-toastPictureAge - time.Hour)
	if err := os.Chtimes(old, past, past); err != nil {
		t.Fatal(err)
	}
	current := saveToastPicture("Kvit.test", picture(color.Black))
	files, err := os.ReadDir(filepath.Dir(current))
	if err != nil || len(files) != 1 || files[0].Name() != filepath.Base(current) {
		t.Errorf("the folder has %v (%v), want %s alone", files, err, filepath.Base(current))
	}
}
