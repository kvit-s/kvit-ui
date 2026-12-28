package kvitui_test

import (
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
	"weak"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/thememode"
)

func TestTheThemeReachesUnison(t *testing.T) {
	ui, err := kvitui.New(kvitui.Options{IgnoreDesktop: true, Fonts: sharedFonts(t)})
	if err != nil {
		t.Fatal(err)
	}
	screen, err := unison.StartHeadless(unison.HeadlessConfig{Width: 200, Height: 100})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(screen.Stop)
	for _, id := range tokens.BuiltInThemes() {
		screen.Do(func() { ui.Theme.SetThemeID(id) })
		tk := tokens.TokensFor(id)
		var surface, focus unison.Color
		var mode thememode.Enum
		screen.Do(func() {
			surface, focus = unison.ThemeSurface.GetColor(), unison.ThemeFocus.GetColor()
			mode = unison.CurrentThemeMode()
		})
		if surface != kvitui.Color(tk.WindowBackground) || focus != kvitui.Color(tk.Accent) {
			t.Errorf("%s: unison's surface and focus are not the theme's window background and accent", id)
		}
		wantDark := id == tokens.Dark || id == tokens.HighContrast
		if (mode == thememode.Dark) != wantDark {
			t.Errorf("%s: unison is in mode %v", id, mode)
		}
	}
}

// An interface made for drawing pages off the screen, in the light theme
// while the windows' interface is dark, leaves what the windows share alone
// when it is made and when it changes: unison's colours, its menu themes and
// its dark mode stay the windows', and no window is laid out again. Its own
// listeners are still told, it draws with the windows' fonts, and its tokens
// are the light theme's.
func TestADetachedInterfaceLeavesTheWindowsAlone(t *testing.T) {
	ui, err := kvitui.New(kvitui.Options{IgnoreDesktop: true, Fonts: sharedFonts(t)})
	if err != nil {
		t.Fatal(err)
	}
	screen, err := unison.StartHeadless(unison.HeadlessConfig{Width: 400, Height: 300})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(screen.Stop)
	var content *unison.Panel
	var button *kvitui.Button
	screen.Do(func() {
		ui.Theme.SetThemeID(tokens.Dark)
		w, err := unison.NewWindow("Pages")
		if err != nil {
			t.Error(err)
			return
		}
		content = w.Content()
		content.SetLayout(&unison.FlexLayout{Columns: 1})
		button = kvitui.NewButton(ui, "Print")
		content.AddChild(button)
		w.Pack()
		w.ToFront()
	})
	screen.Sync()

	type shared struct {
		surface, banding, focus, tooltip, danger, warning unison.ThemeColor
		item                                              unison.MenuItemTheme
		menu                                              unison.MenuTheme
		mode                                              thememode.Enum
	}
	read := func() shared {
		return shared{
			surface: *unison.ThemeSurface, banding: *unison.ThemeBanding, focus: *unison.ThemeFocus,
			tooltip: *unison.ThemeTooltip, danger: *unison.ThemeError, warning: *unison.ThemeWarning,
			item: unison.DefaultMenuItemTheme, menu: unison.DefaultMenuTheme, mode: unison.CurrentThemeMode(),
		}
	}
	var before, after shared
	var laidOut bool
	var pages *kvitui.UI
	told := 0
	screen.Do(func() {
		before = read()
		pages, err = kvitui.New(kvitui.Options{IgnoreDesktop: true, Detached: true, Fonts: ui.Fonts})
		if err != nil {
			t.Error(err)
			return
		}
		pages.OnChanged(func() { told++ })
		pages.SetLook(kvitui.LookWindows)
		pages.SetForm(kvitui.FormMac)
		pages.Interface.SetFontSize(16)
		pages.Typography.SetBaseSize(18)
		pages.Typography.SetLineHeight(1.6)
		pages.Theme.SetThemeID(tokens.Sepia)
		pages.Theme.SetThemeID(tokens.Light)
		after = read()
		laidOut = content.NeedsLayout || button.NeedsLayout
	})
	if pages == nil {
		t.FailNow()
	}
	if after != before {
		t.Errorf("making and changing a detached interface changed unison's shared colours, menu themes or mode:\nbefore %+v\nafter  %+v", before, after)
	}
	if after.mode != thememode.Dark || after.surface.Light != kvitui.Color(tokens.TokensFor(tokens.Dark).WindowBackground) {
		t.Errorf("unison is no longer in the windows' dark theme: mode %v", after.mode)
	}
	if laidOut {
		t.Error("a change to a detached interface marked the window for layout")
	}
	if told != 7 {
		t.Errorf("the detached interface's listeners were told %d times for 7 changes", told)
	}
	if !pages.Detached() || ui.Detached() {
		t.Error("Detached does not report how each interface was made")
	}
	if pages.Fonts != ui.Fonts {
		t.Error("the detached interface read the PC's fonts again rather than taking the windows'")
	}
	if pages.Theme.ResolvedTheme() != tokens.Light || !reflect.DeepEqual(pages.Theme.Tokens(), lightIn(kvitui.LookWindows)) {
		t.Error("the detached interface's tokens are not the light theme's in the Windows look")
	}
	if ui.Theme.ResolvedTheme() != tokens.Dark {
		t.Error("the windows' interface is no longer in the dark theme")
	}
	// The windows' own interface still reaches unison when it changes.
	var surface unison.Color
	screen.Do(func() {
		ui.Theme.SetThemeID(tokens.Light)
		surface = unison.ThemeSurface.GetColor()
	})
	if surface != kvitui.Color(tokens.TokensFor(tokens.Light).WindowBackground) {
		t.Error("the windows' interface no longer reaches unison after a detached one was made")
	}
}

func TestChoicesPersistAcrossRuns(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ui.json")
	{
		ui, err := kvitui.New(kvitui.Options{SettingsPath: path, IgnoreDesktop: true, Fonts: sharedFonts(t)})
		if err != nil {
			t.Fatal(err)
		}
		ui.Theme.SetThemeID(tokens.Sepia)
		ui.Interface.SetFontSize(15)
		ui.Typography.SetBaseSize(17)
		if err := ui.Settings.Flush(); err != nil {
			t.Fatal(err)
		}
	}
	ui, err := kvitui.New(kvitui.Options{SettingsPath: path, IgnoreDesktop: true, Fonts: sharedFonts(t)})
	if err != nil {
		t.Fatal(err)
	}
	if ui.Theme.ThemeID() != tokens.Sepia || ui.Interface.FontSize() != 15 || ui.Typography.BaseSize() != 17 {
		t.Errorf("reopened as %s, %d px, base %d", ui.Theme.ThemeID(), ui.Interface.FontSize(), ui.Typography.BaseSize())
	}
}

// A window a Kvit control was shown in, once closed, is not kept by the UI:
// menus, popovers and dialogs are windows too, and a UI that kept each one
// it had drawn a focus ring in held every one of them, with all its panels,
// for the life of the program.
func TestAClosedWindowIsNotKeptByTheUI(t *testing.T) {
	ui, err := kvitui.New(kvitui.Options{IgnoreDesktop: true, Fonts: sharedFonts(t)})
	if err != nil {
		t.Fatal(err)
	}
	screen, err := unison.StartHeadless(unison.HeadlessConfig{Width: 400, Height: 300})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(screen.Stop)
	// The UI outlives the window, as it does in an application.
	defer runtime.KeepAlive(ui)
	var closed weak.Pointer[unison.Window]
	var watched bool
	screen.Do(func() {
		w, err := unison.NewWindow("Closing")
		if err != nil {
			t.Error(err)
			return
		}
		w.Content().SetLayout(&unison.FlexLayout{Columns: 1})
		w.Content().AddChild(kvitui.NewButton(ui, "Press"))
		w.Pack()
		w.ToFront()
		closed = weak.Make(w)
	})
	screen.Sync()
	screen.Do(func() {
		w := closed.Value()
		// Watched: the window's key presses go through the UI's watch.
		watched = w != nil && w.KeyDownCallback != nil
		w.Dispose()
	})
	screen.Sync()
	if !watched {
		t.Fatal("the window was not watched")
	}
	// A control whose ground is fading keeps its window for the frame it has
	// asked for.
	for start := time.Now(); time.Since(start) < 2*time.Second; time.Sleep(5 * time.Millisecond) {
		runtime.GC()
		if closed.Value() == nil {
			return
		}
		screen.Sync()
	}
	t.Error("a closed window is still held")
}

// A Kvit window, once closed, is not kept by the UI: the panels it draws
// its components' spills in go with it. Its body is a label rather than a
// control: closing the only window ends the headless session, and a
// control under the pointer has a tooltip task waiting that would then
// never run, holding the control until the process ends.
func TestAClosedKvitWindowIsNotKeptByTheUI(t *testing.T) {
	ui, err := kvitui.New(kvitui.Options{IgnoreDesktop: true, Fonts: sharedFonts(t)})
	if err != nil {
		t.Fatal(err)
	}
	screen, err := unison.StartHeadless(unison.HeadlessConfig{Width: 800, Height: 600})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(screen.Stop)
	defer runtime.KeepAlive(ui)
	// Nothing eases, so no frame of the sidebar's easing is still waiting
	// to run when the window closes.
	ui.Theme.SetReducedMotion(true)
	var closed weak.Pointer[unison.Window]
	screen.Do(func() {
		w, err := kvitui.NewWindow(ui, "Closing")
		if err != nil {
			t.Error(err)
			return
		}
		w.SetBody(kvitui.NewLabel(ui, "Closing"))
		w.ToFront()
		closed = weak.Make(w.Window)
	})
	screen.Sync()
	screen.Do(func() { closed.Value().AttemptClose() })
	screen.Sync()
	for range 10 {
		runtime.GC()
		if closed.Value() == nil {
			return
		}
		screen.Sync()
	}
	t.Error("a closed Kvit window is still held")
}

// A disclosure that is no longer used is not kept by the UI for its body,
// which clips the spills of what is inside it.
func TestADisclosureNoLongerUsedIsNotKeptByTheUI(t *testing.T) {
	ui, err := kvitui.New(kvitui.Options{IgnoreDesktop: true, Fonts: sharedFonts(t)})
	if err != nil {
		t.Fatal(err)
	}
	defer runtime.KeepAlive(ui)
	gone := weak.Make(kvitui.NewDisclosure(ui, "Details", kvitui.NewLabel(ui, "inside")))
	for range 10 {
		runtime.GC()
		if gone.Value() == nil {
			return
		}
	}
	t.Error("a disclosure no longer used is still held")
}

// A hook given to OnChangedWhile is called after each change while its owner
// is in use, and once it is not, is called no more and is let go of with
// what it holds; one given to OnChanged is kept. An editor drawing one turn
// of a conversation is made and thrown away many times over the UI's life,
// and a UI that kept a hook holding each one held every editor ever made.
func TestAHookWhoseOwnerHasGoneIsNotKeptByTheUI(t *testing.T) {
	ui, err := kvitui.New(kvitui.Options{IgnoreDesktop: true, Fonts: sharedFonts(t)})
	if err != nil {
		t.Fatal(err)
	}
	screen, err := unison.StartHeadless(unison.HeadlessConfig{Width: 200, Height: 100})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(screen.Stop)
	defer runtime.KeepAlive(ui)
	inUse := true
	calls, kept := 0, 0
	var held weak.Pointer[[4096]byte]
	screen.Do(func() {
		owned := new([4096]byte)
		held = weak.Make(owned)
		ui.OnChangedWhile(func() bool { return inUse }, func() { calls++; owned[0]++ })
		ui.OnChanged(func() { kept++ })
	})
	first := ui.Theme.ThemeID()
	other := tokens.Dark
	if first == other {
		other = tokens.Light
	}
	screen.Do(func() { ui.Theme.SetThemeID(other) })
	if calls != 1 || kept != 1 {
		t.Fatalf("after a change the hook in use was called %d times and the kept one %d", calls, kept)
	}
	inUse = false
	screen.Do(func() { ui.Theme.SetThemeID(first) })
	if calls != 1 || kept != 2 {
		t.Errorf("after its owner went the hook was called %d times in all and the kept one %d", calls, kept)
	}
	for range 10 {
		runtime.GC()
		if held.Value() == nil {
			return
		}
	}
	t.Error("a hook whose owner has gone is still held")
}

// Hooks whose owner has gone are let go of as others are added, with no
// change of theme or size between: a person may never change either while
// a long session makes and throws away thousands of editors.
func TestHooksWhoseOwnerHasGoneAreLetGoWithoutAChange(t *testing.T) {
	ui, err := kvitui.New(kvitui.Options{IgnoreDesktop: true, Fonts: sharedFonts(t)})
	if err != nil {
		t.Fatal(err)
	}
	defer runtime.KeepAlive(ui)
	var first weak.Pointer[[4096]byte]
	for i := range 1000 {
		owned := new([4096]byte)
		if i == 0 {
			first = weak.Make(owned)
		}
		ui.OnChangedWhile(func() bool { return false }, func() { owned[0]++ })
	}
	for range 10 {
		runtime.GC()
		if first.Value() == nil {
			return
		}
	}
	t.Error("the first of a thousand hooks whose owner has gone is still held")
}
