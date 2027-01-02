package kvitui

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/kvit-s/kvit-ui/kvitui/icons"
	"github.com/kvit-s/kvit-ui/kvitui/internal/faultguard"
	"github.com/kvit-s/kvit-ui/kvitui/palette"
	"github.com/kvit-s/kvit-ui/kvitui/platform"
	"github.com/kvit-s/kvit-ui/kvitui/settings"
	"github.com/kvit-s/kvit-ui/kvitui/text"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/thememode"
	"golang.org/x/text/language"
)

// UI is one application's design values and fonts: the theme, the
// interface metrics and the document typography, read from and saved to the
// settings file, following the desktop's appearance, and applied to unison so
// its own widgets draw in the same colours.
type UI struct {
	Theme      *tokens.Theme
	Interface  *tokens.Interface
	Typography *tokens.Typography
	Fonts      *text.Fonts
	Settings   *settings.Store      // nil when Options.SettingsPath is empty
	Appearance *platform.Appearance // what the desktop says
	// Locale is the language and region numbers are written for; see
	// Number. language.Und groups no digits, as the C locale does.
	Locale language.Tag
	// AppName is the app's short name, as About, Help and the macOS form's
	// Quit name it: "Kvit Notes". "" leaves the name out.
	AppName string
	// HelpRoot is the folder holding the app's help pages, the HTML files
	// HelpLink opens.
	HelpRoot string
	// FullKeyboardAccess says Tab reaches every control on the macOS form;
	// false keeps it to text fields and lists, as the Mac does with its
	// Keyboard navigation setting off (KEY-10). It is read
	// from the Mac, and true elsewhere and with IgnoreDesktop.
	FullKeyboardAccess bool

	tips tipTimes // how long tooltips wait and stay
	// UnderlineAccessKeys underlines the access keys on the Windows form at
	// all times, rather than only while Alt is held, as Windows does with
	// its "Underline access keys" setting on (KEY-15). It is read from
	// Windows, and false elsewhere and with IgnoreDesktop.
	UnderlineAccessKeys bool
	onChange            []changeHook
	// checkHooksAt is how many hooks there are when the next one added
	// first drops those whose owner has gone (addChangeHook).
	checkHooksAt int
	// windows are the open Kvit windows, by the unison window they wrap.
	windows map[*unison.Window]*Window
	// keyTurn is set while a window is handling a key press, so focus that
	// moves then came from the keyboard.
	keyTurn bool
	// pressed is the panel a press of the pointer is giving the focus now; see
	// FocusPressed.
	pressed *unison.Panel
	// form is the system whose conventions the windows follow; see Form.
	form Form
	// look is how the components are drawn; see Look. appLook is the look
	// the app set, and lookChoice the one the reader chose, which wins over
	// it (wantedLook).
	look       Look
	appLook    Look
	lookChoice LookChoice
	// toneInks are the colours Tone.words last worked out.
	toneInks map[Tone]toneInk
	// ignoreDesktop is set for an interface made with Options.IgnoreDesktop.
	ignoreDesktop bool
	// clock, when set by a test, is the time the movements go by.
	clock func() time.Time
	// tipsSeen are the tips closed this run, without a settings file.
	tipsSeen map[string]bool
	// nativeBar is the system's menu bar on a Mac, made once for the app,
	// and nativeShown the menus it shows after the app menu (syncNativeBar).
	nativeBar   unison.Menu
	nativeShown []barKey
	// detached is set for an interface made with Options.Detached.
	detached bool
}

// Options configure New.
type Options struct {
	// SettingsPath is the settings file; "" keeps every choice for this run
	// only, which is what a test wants.
	SettingsPath string
	// FontCacheDir is where the index of system fonts is kept; "" uses the
	// user cache directory.
	FontCacheDir string
	// IgnoreDesktop leaves the desktop's appearance and locale out, so
	// "system" is light, motion is on, numbers are written as under the C
	// locale, with no digit grouping, the form is the Windows form on
	// every system, a system look keeps the system's default blue rather
	// than the desktop's accent, and the look NewLookSetting offers beside
	// Kvit's own is the one that goes with the form. Screenshots and tests
	// want the same result on every machine.
	IgnoreDesktop bool
	// Detached makes an interface for drawing off the screen, such as the
	// pages of a printout or a PDF, which keep a theme and type of their own
	// whatever the windows have. It leaves alone what the windows share: it
	// never writes unison's theme colours, its menu themes or its light or
	// dark mode, and a change to it tells its own OnChanged listeners and
	// lays out and draws no window again. unison's own widgets keep the
	// windows' colours, so such an interface is for Kvit's components and
	// the text package, and is never shown in a window.
	Detached bool
	// Fonts are another interface's fonts to draw with, usually the
	// windows' (UI.Fonts), so that New does not read the PC's fonts a
	// second time; FontCacheDir is then unused. nil reads them.
	Fonts *text.Fonts
}

// DefaultSettingsPath is where an application keeps kvit-ui's settings:
// ui.json in the app's folder under the user's configuration directory, the
// file the Kvit versions built with Qt saved them in.
func DefaultSettingsPath(app string) string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, app, "ui.json")
}

// New sets up the design values and fonts. It can be called before
// unison.Start; the theme is applied to unison's colours straight away and
// again whenever it changes, unless Options.Detached is set.
//
// On Windows it also keeps another program's add-on from ending this one, for
// as long as the program runs: a right click in an open or save dialog loads
// such add-ons into the program (package faultguard).
func New(opt Options) (*UI, error) {
	// The program works without the guard, so it starts all the same.
	if err := faultguard.Install(); err != nil {
		slog.Warn("kvitui: a right click in a file dialog may end the program", "error", err)
	}
	fonts := opt.Fonts
	if fonts == nil {
		var err error
		if fonts, err = text.NewFonts(opt.FontCacheDir); err != nil {
			return nil, err
		}
	}
	// Fonts given by another interface have the icon font already, and
	// adding it again changes nothing.
	if err := fonts.AddFont(icons.Font, icons.FontFamily); err != nil {
		return nil, fmt.Errorf("kvitui: loading the icon font: %w", err)
	}
	u := &UI{
		Theme:      tokens.NewTheme(),
		Interface:  tokens.NewInterface(),
		Typography: tokens.NewTypography(),
		Fonts:      fonts,
		Appearance: platform.NewAppearance(),
		form:       SystemForm(),
		detached:   opt.Detached,

		ignoreDesktop: opt.IgnoreDesktop,
		// Read from the system below unless the desktop is ignored.
		FullKeyboardAccess: true,
		tips:               ownTipTimes,
	}
	if opt.IgnoreDesktop {
		u.Appearance.Set(false, false, false)
		u.Appearance.SetAccent(platform.Accent{})
		u.Locale = language.Und
		u.form = FormWindows
	} else {
		u.FullKeyboardAccess = platform.FullKeyboardAccess()
		u.UnderlineAccessKeys = platform.UnderlineAccessKeys()
		u.tips = systemTipTimes()
		if tag, err := language.Parse(platform.Locale()); err == nil {
			u.Locale = tag
		}
	}
	u.Theme.SetAppearance(u.Appearance)
	if opt.SettingsPath != "" {
		u.Settings = settings.New()
		if err := u.Settings.Open(opt.SettingsPath, false); err != nil {
			return nil, err
		}
		u.Theme.SetSettings(u.Settings)
		u.Interface.SetSettings(u.Settings)
		u.Typography.SetSettings(u.Settings)
		u.readLookChoice()
	}
	u.Theme.OnChanged(u.changed)
	u.Interface.OnChanged(u.changed)
	u.Typography.OnChanged(u.changed)
	if !u.detached {
		u.applyColors()
	}
	return u, nil
}

// Detached reports whether the interface was made with Options.Detached, for
// drawing off the screen without touching what the windows share.
func (u *UI) Detached() bool { return u.detached }

// OnChanged calls fn after the theme, the interface size or the typography
// changed and unison has been told (a detached interface tells only its own
// listeners); a component that caches anything derived
// from them drops it here. fn is kept for as long as the UI, and with it
// whatever it holds, so a component made and thrown away many times over the
// UI's life uses OnChangedWhile.
func (u *UI) OnChanged(fn func()) { u.addChangeHook(changeHook{fn: fn}) }

// OnChangedWhile calls fn after the theme, the interface size or the
// typography changed, as OnChanged does, for as long as alive reports true,
// and then lets go of both. It is for a component made and thrown away many
// times over the UI's life, such as an editor drawing one turn of a
// conversation: the component holds itself weakly in fn and reports in alive
// whether it is still in use.
func (u *UI) OnChangedWhile(alive func() bool, fn func()) {
	u.addChangeHook(changeHook{fn: fn, alive: alive})
}

// changeHook is one function given to OnChanged or OnChangedWhile; alive is
// nil for one kept for the life of the UI.
type changeHook struct {
	fn    func()
	alive func() bool
}

// fewestHooksChecked is how many hooks there are when those whose owner has
// gone are first dropped as another is added.
const fewestHooksChecked = 64

// addChangeHook adds a hook. Each time the hooks have doubled since they were
// last checked, those whose owner has gone are dropped first, so the list
// stays within twice the hooks in use whether or not anything changes, at
// the cost of a few checks for each hook added.
func (u *UI) addChangeHook(h changeHook) {
	if len(u.onChange) >= u.checkHooksAt {
		u.onChange = liveHooks(u.onChange)
		u.checkHooksAt = max(fewestHooksChecked, 2*len(u.onChange))
	}
	u.onChange = append(u.onChange, h)
}

// liveHooks are the hooks whose owner is still in use, in a slice of their
// own, so that a call of the hooks going through the old one, which may add
// hooks as it goes, goes through each of them once.
func liveHooks(hooks []changeHook) []changeHook {
	kept := make([]changeHook, 0, len(hooks))
	for _, h := range hooks {
		if h.alive == nil || h.alive() {
			kept = append(kept, h)
		}
	}
	return kept
}

// changed tells unison and the windows that the theme, the interface size,
// the typography, the look or the form changed, and then the OnChanged
// listeners. A detached interface tells only its listeners.
func (u *UI) changed() {
	if !u.detached {
		u.applyColors()
	}
	u.onChange = liveHooks(u.onChange)
	for _, h := range u.onChange {
		if h.alive == nil || h.alive() {
			h.fn()
		}
	}
	if u.detached {
		return
	}
	// Relayout and redraw every window: sizes as well as colours may have moved.
	for _, w := range unison.Windows() {
		w.Content().MarkForLayoutRecursively()
		w.MarkForRedraw()
	}
	unison.ThemeChanged()
}

// applyColors writes the theme into unison's theme colours, so unison's own
// fields, menus, dialogs and scroll bars draw in the Kvit theme. unison keeps
// a light and a dark value for each; both get the current theme's value, and
// unison's mode is set to the side whose derived shades suit the ground.
func (u *UI) applyColors() {
	t := u.Theme.Tokens()
	set := func(c *unison.ThemeColor, v palette.Color) { c.Light, c.Dark = Color(v), Color(v) }
	set(unison.ThemeSurface, t.WindowBackground)
	set(unison.ThemeBanding, t.ListBackground)
	set(unison.ThemeFocus, t.Accent)
	set(unison.ThemeTooltip, t.PopupBackground)
	set(unison.ThemeError, t.Danger)
	set(unison.ThemeWarning, t.Warning)
	u.applyMenuTheme()
	switch u.Theme.ResolvedTheme() {
	case tokens.Dark, tokens.HighContrast:
		unison.SetThemeMode(thememode.Dark)
	default:
		unison.SetThemeMode(thememode.Light)
	}
}

// Color converts a design colour for unison.
func Color(c palette.Color) unison.Color {
	r, g, b := c.RGBA8()
	return unison.RGB(int(r), int(g), int(b))
}

// opaque is a colour's alpha with nothing showing through.
const opaque = 255

// TextColor converts a design colour for the text package.
func TextColor(c palette.Color) text.Color {
	r, g, b := c.RGBA8()
	return text.Color{R: r, G: g, B: b, A: opaque}
}

// Chrome is the style of the interface's text at a size in pixels, in the
// chrome's family, a weight and a colour. Text in one of the type roles
// takes Type, which gives the role's size and, in a system look, the
// system's weights. In a look whose font is drawn only at its regular
// weight, a heavier weight takes the look's other family (familyFor), so
// bold is drawn bold.
func (u *UI) Chrome(size int, weight int, color palette.Color) text.Style {
	return text.Style{Family: u.familyFor(weight, false), Size: float32(size), Weight: weight, Color: TextColor(color)}
}

// Mono is the chrome's fixed-pitch style for identifiers.
func (u *UI) Mono(size int, color palette.Color) text.Style {
	return text.Style{Family: u.Interface.MonoFamily(), Size: float32(size), Color: TextColor(color)}
}

// Icon is the style an icon glyph is drawn in, at a size in pixels.
func (u *UI) Icon(size int, color palette.Color) text.Style {
	return text.Style{Family: icons.FontFamily, Size: float32(size), Color: TextColor(color)}
}
