package platform

import (
	"image"
	"image/color"
	"syscall"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

// uxIsDarkModeAllowedForApp is uxtheme.dll's IsDarkModeAllowedForApp, from
// Windows 10 1903 (build 18362), which says whether SetPreferredAppMode let
// the process be drawn dark.
const uxIsDarkModeAllowedForApp = 139

// On Windows 10 1809 and later the tray finds uxtheme's functions for dark
// menus, and from 1903 Windows reports that the process may be drawn dark
// once the tray has asked, so its menu follows Windows' app mode.
func TestTheTrayMenuIsAllowedToBeDark(t *testing.T) {
	v := windows.RtlGetVersion()
	if v.MajorVersion < 10 || v.BuildNumber < darkMenuBuild {
		t.Skipf("Windows %d.%d build %d has no dark menus", v.MajorVersion, v.MinorVersion, v.BuildNumber)
	}
	p := menuTheme()
	if p.refresh == 0 || p.flush == 0 {
		t.Fatalf("uxtheme's functions were not found: %+v", p)
	}
	followMenuTheme()
	if v.BuildNumber < 18362 {
		return
	}
	allowed, err := windows.GetProcAddressByOrdinal(windows.Handle(uxtheme.Handle()), uxIsDarkModeAllowedForApp)
	if allowed == 0 {
		t.Fatalf("IsDarkModeAllowedForApp was not found: %v", err)
	}
	if r, _, _ := syscall.SyscallN(allowed); r&0xFF == 0 {
		t.Error("Windows does not let the process be drawn dark after the tray asked")
	}
}

// A balloon is silent unless the notification is urgent, which is one only
// where Windows will not show its toast.
func TestOnlyAnUrgentBalloonHasASound(t *testing.T) {
	for _, c := range []struct {
		n    Notification
		want uint32
	}{
		{Notification{}, niifInfo | niifNoSound},
		{Notification{Kind: NotifyFailure}, niifError | niifNoSound},
		{Notification{Kind: NotifyProblem}, niifWarning | niifNoSound},
		{Notification{Kind: NotifyProblem, Urgent: true}, niifWarning},
	} {
		if got := balloonFlags(c.n); got != c.want {
			t.Errorf("%+v: flags %#x, want %#x", c.n, got, c.want)
		}
	}
}

// The app's picture takes the place of the information symbol, and a silent
// balloon stays silent. A failure and a problem are shown without it, and keep
// Windows' symbol (MSG-11).
func TestAPictureNeverReplacesTheErrorOrWarningSymbol(t *testing.T) {
	icon := []image.Image{square(40, color.White)}
	for _, c := range []struct {
		kind  NotificationKind
		shown bool
	}{{NotifyInformation, true}, {NotifySuccess, true}, {NotifyTask, true}, {NotifyFailure, false}, {NotifyProblem, false}} {
		for _, urgent := range []bool{false, true} {
			if got := windowsPicture(Notification{Kind: c.kind, Urgent: urgent, Icon: icon}); (got != nil) != c.shown {
				t.Errorf("kind %d, urgent %v: the picture is shown: %v, want %v", c.kind, urgent, got != nil, c.shown)
			}
		}
	}
	for _, urgent := range []bool{false, true} {
		want := uint32(niifUser | niifLargeIcon)
		if !urgent {
			want |= niifNoSound
		}
		if got := pictureFlags(balloonFlags(Notification{Urgent: urgent})); got != want {
			t.Errorf("urgent %v: flags %#x, want %#x", urgent, got, want)
		}
	}
}

// Each balloon's picture is let go of when the next one comes, when the
// balloon is withdrawn and when the tray closes. Nothing is shown: the tray
// has no icon in the notification area, so Windows refuses the balloons.
func TestABalloonsPictureIsLetGoOf(t *testing.T) {
	getIconInfo := user32.NewProc("GetIconInfo")
	// Windows answers for an icon only until it is destroyed.
	exists := func(icon uintptr) bool {
		var info iconInfo
		if r, _, _ := getIconInfo.Call(icon, uintptr(unsafe.Pointer(&info))); r == 0 {
			return false
		}
		procDeleteObject.Call(info.Mask)
		procDeleteObject.Call(info.Color)
		return true
	}
	backend, ok := newTrayBackend(newTray(&testBackend{}, func(f func()) { f() })).(*winTray)
	if !ok {
		t.Fatal("no notification area")
	}
	onTray := func(f func()) {
		done := make(chan struct{})
		backend.do(func() { f(); close(done) })
		<-done
	}
	n := Notification{Title: "Corner Shop", ID: "shop", Icon: []image.Image{square(40, color.White)}}
	// show posts a balloon and returns its picture, which has to be there.
	show := func() (icon uintptr) {
		onTray(func() { backend.showBalloon(n); icon = backend.picture })
		if !exists(icon) {
			t.Fatal("a balloon has no picture")
		}
		return icon
	}
	onTray(func() { backend.added = true })
	first := show()
	second := show()
	if exists(first) {
		t.Error("the next balloon left the picture of the one before")
	}
	onTray(func() { backend.showBalloon(Notification{Title: "Sync stopped", Kind: NotifyProblem, Icon: n.Icon}) })
	if backend.picture != 0 {
		t.Error("a problem's balloon was given the app's picture")
	}
	if exists(second) {
		t.Error("a balloon without a picture left the picture of the one before")
	}
	third := show()
	backend.withdraw("shop")
	onTray(func() {})
	if exists(third) {
		t.Error("a withdrawn balloon left its picture")
	}
	last := show()
	onTray(func() { backend.added = false })
	backend.close()
	if exists(last) {
		t.Error("a closed tray left a balloon's picture")
	}
}
