package platform

// An urgent notification on Windows is a toast of the app's own
// (Windows.UI.Notifications), because the tray icon's balloon cannot be kept
// on the screen. The Windows Runtime is called through its COM interfaces
// without cgo, as the file dialog is.
//
// Windows shows a toast only for an application ID it knows. A program that
// is not installed as a package gets one from its Start menu shortcut or
// from a key under HKEY_CURRENT_USER\Software\Classes\AppUserModelId with the
// name and the icon to show, which registerToastApp writes before the first
// urgent notification. It is a name for notifications alone: the process
// does not take it on, since that would part its windows from the program's
// button on the taskbar. In Windows' notification settings the app therefore
// has a line for its urgent notifications beside the one Windows makes for
// its balloons.
//
// A click comes back as the toast's Activated event, which Windows raises in
// the process that posted it, on a thread of its own.
//
// Everything but the events runs on the tray's thread, and nothing here is
// loaded or written before the first urgent notification.

import (
	"bytes"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf16"
	"unsafe"

	"github.com/richardwilkes/toolbox/v2/errs"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

var (
	combase = windows.NewLazySystemDLL("combase.dll")

	procRoInitialize           = combase.NewProc("RoInitialize")
	procRoUninitialize         = combase.NewProc("RoUninitialize")
	procRoActivateInstance     = combase.NewProc("RoActivateInstance")
	procRoGetActivationFactory = combase.NewProc("RoGetActivationFactory")
	procWindowsCreateString    = combase.NewProc("WindowsCreateString")
	procWindowsDeleteString    = combase.NewProc("WindowsDeleteString")
	procGetExplicitAppID       = shell32.NewProc("GetCurrentProcessExplicitAppUserModelID")

	iidUnknown             = mustGUID("{00000000-0000-0000-C000-000000000046}")
	iidAgileObject         = mustGUID("{94EA2B94-E9CC-49E0-C0FF-EE64CA8F5B90}")
	iidXMLDocument         = mustGUID("{F7F3A506-1E87-42D6-BCFB-B8C809FA5494}")
	iidXMLDocumentIO       = mustGUID("{6CD0E74E-EE65-4489-9EBF-CA43E87BA637}")
	iidToastManager        = mustGUID("{50AC103F-D235-4598-BBEF-98FE4D1A3AD4}") // IToastNotificationManagerStatics
	iidToastManager2       = mustGUID("{7AB93C52-0E48-4750-BA9D-1A4113981847}") // IToastNotificationManagerStatics2
	iidToastFactory        = mustGUID("{04124B20-82C6-4229-B109-FD9ED4662B53}") // IToastNotificationFactory
	iidToast2              = mustGUID("{9DFB9FD1-143A-490E-90BF-B9FBA7132DE7}") // IToastNotification2
	iidToastActivatedEvent = mustGUID("{AB54DE2D-97D9-5528-B6AD-105AFE156530}") // TypedEventHandler<ToastNotification, Object>
	iidToastFailedEvent    = mustGUID("{95E3E803-C969-5E3A-9753-EA2AD22A9A33}") // TypedEventHandler<ToastNotification, ToastFailedEventArgs>
)

const (
	roInitMultithreaded = 1

	// The methods' places in the interfaces' tables: IUnknown's three, then
	// IInspectable's three, then the interface's own.
	comQueryInterface     = 0
	xmlLoad               = 6
	managerCreateNotifier = 7 // CreateToastNotifierWithId
	managerGetHistory     = 6
	factoryCreateToast    = 6
	notifierShow          = 6
	notifierHide          = 7
	notifierGetSetting    = 8
	historyRemove         = 8 // RemoveGroupedTagWithId
	toastAddActivated     = 11
	toastRemoveActivated  = 12
	toastAddFailed        = 13
	toastRemoveFailed     = 14
	toast2PutTag          = 6
	toast2PutGroup        = 8
	failedGetErrorCode    = 6

	settingEnabled = 0 // NotificationSetting.Enabled
	eNoInterface   = 0x80004002
	toastIconSide  = 48
	// toastPictureAge is how long a notification's picture is kept: Windows
	// reads the file again when it shows the toast in the notification
	// centre, which drops a toast after three days.
	toastPictureAge  = 7 * 24 * time.Hour
	toastAppIDs      = `Software\Classes\AppUserModelId\`
	toastDisplayName = "DisplayName"
	toastIcon        = "IconUri"
	// toastGroup is the group of every toast. One without a group is not
	// removed by its tag: RemoveGroupedTagWithId then answers E_INVALIDARG,
	// whatever its documentation says of an empty group.
	toastGroup        = "kvit"
	toastManagerClass = "Windows.UI.Notifications.ToastNotificationManager"
	toastClass        = "Windows.UI.Notifications.ToastNotification"
	xmlDocumentClass  = "Windows.Data.Xml.Dom.XmlDocument"
)

// hresult is a COM call's answer, as an error where it is a failure.
type hresult uint32

func (h hresult) Error() string { return fmt.Sprintf("HRESULT 0x%08X", uint32(h)) }

// failure is the error an HRESULT stands for, nil for a success. An HRESULT
// is 32 bits; the register it comes back in is wider.
func failure(what string, r uintptr) error {
	if uint32(r)&hresultFailureBitSet == 0 {
		return nil
	}
	return fmt.Errorf("%s: %w", what, hresult(r))
}

// winToasts shows the urgent notifications as toasts. Its fields belong to
// the tray's thread.
type winToasts struct {
	do      func(func())       // runs a function on the tray's thread
	clicked func(id string)    // called from Windows' thread
	failed  func(Notification) // called on the tray's thread

	appID    string
	started  bool // RoInitialize was called on the tray's thread
	notifier *comObject
	shown    []*winToast
}

// winToast is a toast Windows has been given, held until it is clicked,
// withdrawn or replaced. Closing it is no reason to let go of it: the toast's
// close button moves it to the notification centre, where it can still be
// clicked.
type winToast struct {
	id     string
	object *comObject // its IToastNotification
	events []toastEvent
}

// toastEvent is a handler a toast was given: the method that takes it back,
// and the token to name it by.
type toastEvent struct {
	remove int
	token  int64
}

// release lets go of the toast. A toast that still has a handler refers to
// itself, so the handlers are taken back first.
func (t *winToast) release() {
	for _, e := range t.events {
		t.object.call(e.remove, uintptr(e.token))
	}
	t.object.release()
}

// show posts the notification as a toast, in place of one with the same ID.
func (w *winToasts) show(n Notification, icons []image.Image) error {
	if err := w.start(); err != nil {
		return err
	}
	// Windows takes the toast of an application ID it does not know, shows
	// nothing and reports nothing, so without the key there is no toast.
	if err := registerToastApp(w.appID, toastAppName(), icons); err != nil {
		return fmt.Errorf("registering %s: %w", w.appID, err)
	}
	if w.notifier == nil {
		notifier, err := newToastNotifier(w.appID)
		if err != nil {
			return err
		}
		w.notifier = notifier
	}
	// Before a program's first toast the setting is an error, "not found",
	// so only a clear no counts.
	var setting int32
	if r := w.notifier.call(notifierGetSetting, uintptr(unsafe.Pointer(&setting))); failure("", r) == nil && setting != settingEnabled {
		return fmt.Errorf("notifications are turned off for %s (NotificationSetting %d)", w.appID, setting)
	}
	object, err := newToast(n, saveToastPicture(w.appID, windowsPicture(n)))
	if err != nil {
		return err
	}
	t := &winToast{id: n.ID, object: object}
	if err = w.listen(t, n); err == nil {
		err = failure("Show", w.notifier.call(notifierShow, uintptr(unsafe.Pointer(object))))
	}
	if err != nil {
		t.release()
		return err
	}
	if n.ID != "" {
		// Windows has put it in the place of the one with its tag.
		w.forget(func(old *winToast) bool { return old.id == n.ID })
	}
	w.shown = append(w.shown, t)
	return nil
}

// listen asks to be told when the toast is clicked, and when Windows could not
// show it.
func (w *winToasts) listen(t *winToast, n Notification) error {
	gone := func() bool { return w.forget(func(held *winToast) bool { return held == t }) }
	for _, event := range []struct {
		name        string
		add, remove int
		iid         *windows.GUID
		invoke      func(args *comObject)
	}{
		{"add_Activated", toastAddActivated, toastRemoveActivated, &iidToastActivatedEvent, func(*comObject) {
			w.clicked(n.ID)
			w.do(func() { gone() })
		}},
		{"add_Failed", toastAddFailed, toastRemoveFailed, &iidToastFailedEvent, func(args *comObject) {
			var code uint32
			if args != nil {
				args.call(failedGetErrorCode, uintptr(unsafe.Pointer(&code)))
			}
			errs.Log(errs.New("Windows did not show a toast; the tray icon's balloon is shown instead"), "reason", hresult(code))
			w.do(func() {
				// One withdrawn in the meantime is wanted no more.
				if gone() {
					w.failed(n)
				}
			})
		}},
	} {
		handler := newToastHandler(event.iid, event.invoke)
		var token int64
		r := t.object.call(event.add, uintptr(unsafe.Pointer(handler)), uintptr(unsafe.Pointer(&token)))
		handler.drop() // the toast holds it now, where it took it
		if err := failure(event.name, r); err != nil {
			return err
		}
		t.events = append(t.events, toastEvent{event.remove, token})
	}
	return nil
}

// withdraw takes the toasts with an ID off the screen and out of the
// notification centre, one posted by an earlier run of the app included.
func (w *winToasts) withdraw(id string) {
	if w.notifier != nil {
		for _, t := range w.shown {
			if t.id == id {
				w.notifier.call(notifierHide, uintptr(unsafe.Pointer(t.object)))
			}
		}
	}
	w.forget(func(t *winToast) bool { return t.id == id })
	// An app that never posted an urgent notification has no key, and is
	// spared the Windows Runtime here.
	if !w.started && !toastAppRegistered(toastAppID()) {
		return
	}
	if err := w.start(); err != nil {
		return
	}
	if err := removeToast(toastTag(id), w.appID); err != nil {
		errs.Log(errs.NewWithCause("a toast could not be withdrawn", err))
	}
}

// forget lets go of the toasts that match, and reports whether there were any.
func (w *winToasts) forget(match func(*winToast) bool) bool {
	before := len(w.shown)
	w.shown = slices.DeleteFunc(w.shown, func(t *winToast) bool {
		if !match(t) {
			return false
		}
		t.release()
		return true
	})
	return len(w.shown) < before
}

// start prepares the tray's thread for the Windows Runtime, the first time.
func (w *winToasts) start() error {
	if w.started {
		return nil
	}
	if err := combase.Load(); err != nil {
		return err
	}
	r, _, _ := procRoInitialize.Call(roInitMultithreaded)
	if err := failure("RoInitialize", r); err != nil {
		return err
	}
	w.started, w.appID = true, toastAppID()
	return nil
}

// close lets go of everything. The toasts still showing stay on the screen.
func (w *winToasts) close() {
	w.forget(func(*winToast) bool { return true })
	if w.notifier != nil {
		w.notifier.release()
		w.notifier = nil
	}
	if w.started {
		procRoUninitialize.Call()
		w.started = false
	}
}

// newToastNotifier is what shows the toasts of an app ID.
func newToastNotifier(appID string) (*comObject, error) {
	manager, err := activationFactory(toastManagerClass, &iidToastManager)
	if err != nil {
		return nil, err
	}
	defer manager.release()
	id, err := newHString(appID)
	if err != nil {
		return nil, err
	}
	defer id.free()
	var notifier *comObject
	return notifier, failure("CreateToastNotifierWithId",
		manager.call(managerCreateNotifier, uintptr(id), uintptr(unsafe.Pointer(&notifier))))
}

// removeToast takes the toast with a tag out of the notification centre, and
// off the screen.
func removeToast(tag, appID string) error {
	manager, err := activationFactory(toastManagerClass, &iidToastManager2)
	if err != nil {
		return err
	}
	defer manager.release()
	var history *comObject
	if err := failure("get_History", manager.call(managerGetHistory, uintptr(unsafe.Pointer(&history)))); err != nil {
		return err
	}
	defer history.release()
	name, err := newHString(tag)
	if err != nil {
		return err
	}
	defer name.free()
	id, err := newHString(appID)
	if err != nil {
		return err
	}
	defer id.free()
	group, err := newHString(toastGroup)
	if err != nil {
		return err
	}
	defer group.free()
	return failure("RemoveGroupedTagWithId", history.call(historyRemove, uintptr(name), uintptr(group), uintptr(id)))
}

// newToast makes the notification's IToastNotification, tagged with its ID,
// with the picture in the file at a path, or none for "".
func newToast(n Notification, picture string) (*comObject, error) {
	class, err := newHString(xmlDocumentClass)
	if err != nil {
		return nil, err
	}
	defer class.free()
	var instance *comObject
	r, _, _ := procRoActivateInstance.Call(uintptr(class), uintptr(unsafe.Pointer(&instance)))
	if err := failure("XmlDocument", r); err != nil {
		return nil, err
	}
	defer instance.release()
	loader, err := instance.as(&iidXMLDocumentIO)
	if err != nil {
		return nil, err
	}
	defer loader.release()
	content, err := newHString(toastXML(n, picture))
	if err != nil {
		return nil, err
	}
	defer content.free()
	if err := failure("LoadXml", loader.call(xmlLoad, uintptr(content))); err != nil {
		return nil, err
	}
	document, err := instance.as(&iidXMLDocument)
	if err != nil {
		return nil, err
	}
	defer document.release()

	factory, err := activationFactory(toastClass, &iidToastFactory)
	if err != nil {
		return nil, err
	}
	defer factory.release()
	var toast *comObject
	if err := failure("CreateToastNotification",
		factory.call(factoryCreateToast, uintptr(unsafe.Pointer(document)), uintptr(unsafe.Pointer(&toast)))); err != nil {
		return nil, err
	}
	if n.ID == "" {
		return toast, nil
	}
	if err := tagToast(toast, toastTag(n.ID)); err != nil {
		toast.release()
		return nil, err
	}
	return toast, nil
}

func tagToast(toast *comObject, tag string) error {
	tagged, err := toast.as(&iidToast2)
	if err != nil {
		return err
	}
	defer tagged.release()
	name, err := newHString(tag)
	if err != nil {
		return err
	}
	defer name.free()
	group, err := newHString(toastGroup)
	if err != nil {
		return err
	}
	defer group.free()
	if err := failure("put_Tag", tagged.call(toast2PutTag, uintptr(name))); err != nil {
		return err
	}
	return failure("put_Group", tagged.call(toast2PutGroup, uintptr(group)))
}

// as is another interface of the object, to be released.
func (o *comObject) as(iid *windows.GUID) (*comObject, error) {
	var other *comObject
	return other, failure("QueryInterface "+iid.String(),
		o.call(comQueryInterface, uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&other))))
}

// activationFactory is a Windows Runtime class's statics or constructors.
func activationFactory(class string, iid *windows.GUID) (*comObject, error) {
	name, err := newHString(class)
	if err != nil {
		return nil, err
	}
	defer name.free()
	var factory *comObject
	r, _, _ := procRoGetActivationFactory.Call(uintptr(name), uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&factory)))
	return factory, failure(class, r)
}

// hstring is the Windows Runtime's string; 0 is the empty one.
type hstring uintptr

func newHString(s string) (hstring, error) {
	if s == "" {
		return 0, nil
	}
	var h hstring
	u := utf16.Encode([]rune(s))
	r, _, _ := procWindowsCreateString.Call(uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)), uintptr(unsafe.Pointer(&h)))
	return h, failure("WindowsCreateString", r)
}

func (h hstring) free() { procWindowsDeleteString.Call(uintptr(h)) }

// toastHandler is a COM object of the library's own, which Windows calls
// when something happens to a toast. Like any COM object it begins with a
// pointer to its table of methods.
type toastHandler struct {
	methods *[4]uintptr
	iid     *windows.GUID
	refs    atomic.Int32
	invoke  func(args *comObject)
}

// toastHandlers holds the handlers Windows refers to, which Go's garbage
// collector cannot see.
var toastHandlers sync.Map

// toastHandlerMethods is every handler's table: IUnknown's three methods and
// the delegate's Invoke. A process has room for a limited number of callbacks
// and never gives one back, so they are made once.
var toastHandlerMethods = sync.OnceValue(func() *[4]uintptr {
	return &[4]uintptr{
		windows.NewCallback(func(h *toastHandler, iid *windows.GUID, out *uintptr) uintptr {
			// Agile: it may be called from any thread, as Windows does.
			if *iid != iidUnknown && *iid != iidAgileObject && *iid != *h.iid {
				*out = 0
				return eNoInterface
			}
			h.refs.Add(1)
			*out = uintptr(unsafe.Pointer(h))
			return 0
		}),
		windows.NewCallback(func(h *toastHandler) uintptr { return uintptr(h.refs.Add(1)) }),
		windows.NewCallback(func(h *toastHandler) uintptr { return uintptr(h.drop()) }),
		windows.NewCallback(func(h *toastHandler, _, args *comObject) uintptr {
			h.invoke(args)
			return 0
		}),
	}
})

// newToastHandler is a handler with one reference, the caller's.
func newToastHandler(iid *windows.GUID, invoke func(args *comObject)) *toastHandler {
	h := &toastHandler{methods: toastHandlerMethods(), iid: iid, invoke: invoke}
	h.refs.Store(1)
	toastHandlers.Store(h, struct{}{})
	return h
}

// drop gives up one reference, and is how many are left.
func (h *toastHandler) drop() int32 {
	left := h.refs.Add(-1)
	if left == 0 {
		toastHandlers.Delete(h)
	}
	return left
}

// toastAppID is the application ID the toasts are posted under: the one the
// app has given its process, or one made of the program's file name. An ID
// with a backslash, as Windows itself makes of a program's path, cannot name
// a registry key.
var toastAppID = sync.OnceValue(func() string {
	var id *uint16
	if procGetExplicitAppID.Find() == nil {
		if r, _, _ := procGetExplicitAppID.Call(uintptr(unsafe.Pointer(&id))); failure("", r) == nil && id != nil {
			defer windows.CoTaskMemFree(unsafe.Pointer(id))
			if own := windows.UTF16PtrToString(id); !strings.Contains(own, `\`) {
				return own
			}
		}
	}
	return "Kvit." + strings.ReplaceAll(programFile(), " ", "-")
})

// programFile is the program's file name without its extension.
func programFile() string {
	path, err := os.Executable()
	if err != nil {
		path = os.Args[0]
	}
	return strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
}

// toastAppName is the name over the notification: the description in the
// program's file, which is where Windows takes it from for a balloon, or the
// file's name.
var toastAppName = sync.OnceValue(func() string {
	if path, err := os.Executable(); err == nil {
		if name := fileDescription(path); name != "" {
			return name
		}
	}
	return programFile()
})

// fileDescription is a program file's FileDescription, "" without one.
func fileDescription(path string) string {
	size, err := windows.GetFileVersionInfoSize(path, nil)
	if err != nil || size == 0 {
		return ""
	}
	info := make([]byte, size)
	block := unsafe.Pointer(&info[0])
	if windows.GetFileVersionInfo(path, 0, size, block) != nil {
		return ""
	}
	// The strings are filed under the language and code page they are in.
	var language *[2]uint16
	var n uint32
	if windows.VerQueryValue(block, `\VarFileInfo\Translation`, unsafe.Pointer(&language), &n) != nil || n < 4 {
		return ""
	}
	var text *uint16
	key := fmt.Sprintf(`\StringFileInfo\%04x%04x\FileDescription`, language[0], language[1])
	if windows.VerQueryValue(block, key, unsafe.Pointer(&text), &n) != nil || n == 0 {
		return ""
	}
	return strings.TrimSpace(windows.UTF16PtrToString(text))
}

func toastAppRegistered(appID string) bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, toastAppIDs+appID, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	k.Close()
	return true
}

// registerToastApp tells Windows the name and the icon to show over the
// toasts of an app ID, writing only what has changed.
func registerToastApp(appID, name string, icons []image.Image) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, toastAppIDs+appID, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	values := map[string]string{toastDisplayName: name}
	if path := saveToastIcon(appID, icons); path != "" {
		values[toastIcon] = path
	}
	for key, want := range values {
		if have, _, err := k.GetStringValue(key); err == nil && have == want {
			continue
		}
		if err := k.SetStringValue(key, want); err != nil {
			return err
		}
	}
	return nil
}

// saveToastIcon keeps the tray icon's picture as a file, which is the only
// form Windows takes a toast's icon in, and returns its path, "" without one.
func saveToastIcon(appID string, icons []image.Image) string {
	content := pngAt(icons, toastIconSide)
	return saveToastFile(appID+".png", content)
}

// toastPictureSide is how many pixels wide a toast's picture is saved: twice
// the 48 Windows draws it at on a screen at 100 %, which it reduces sharply.
func toastPictureSide() int { return systemMetric(smCxIcon) * 3 }

// saveToastPicture keeps a notification's own picture as a file and returns
// its path, "" without one. The file is named by what is in it, so the same
// picture is one file however often it is posted; the app's others are
// deleted once they are toastPictureAge old.
func saveToastPicture(appID string, icons []image.Image) string {
	content := pngAt(icons, toastPictureSide())
	if content == nil {
		return ""
	}
	path := saveToastFile(filepath.Join(appID, toastTag(string(content))+".png"), content)
	if path == "" {
		return ""
	}
	now := time.Now()
	_ = os.Chtimes(path, now, now)
	files, _ := os.ReadDir(filepath.Dir(path))
	for _, f := range files {
		if info, err := f.Info(); err == nil && now.Sub(info.ModTime()) > toastPictureAge {
			_ = os.Remove(filepath.Join(filepath.Dir(path), f.Name()))
		}
	}
	return path
}

// saveToastFile writes a file for Windows to read a toast's pictures from,
// unless it is there already, and returns its path, "" if it could not.
func saveToastFile(name string, content []byte) string {
	base, err := os.UserCacheDir()
	if content == nil || err != nil {
		return ""
	}
	path := filepath.Join(base, "kvit", "notifications", name)
	if have, err := os.ReadFile(path); err == nil && bytes.Equal(have, content) {
		return path
	}
	if os.MkdirAll(filepath.Dir(path), 0o755) != nil || os.WriteFile(path, content, 0o644) != nil {
		return ""
	}
	return path
}
