package main

import (
	"context"
	"fmt"
	"image/png"
	"log/slog"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/palette"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
)

// TestShots writes the whole screenshot set headlessly, one image per page,
// theme and shot size, and checks each is at least the window's size and is
// not blank. KVIT_SHOTS keeps the images in a directory of your choosing.
//
// It is also the check that every page opens in all four themes with no
// warning: anything logged at warning level or above while the set is
// written fails it, and so does a panic, since writeShots returns an error for
// it. The one warning expected is the icon page's own, which shows
// the mark an unknown symbol name draws.
func TestShots(t *testing.T) {
	dir := os.Getenv("KVIT_SHOTS")
	if dir == "" {
		dir = t.TempDir()
	}
	logged := newWarnings()
	previous := slog.Default()
	slog.SetDefault(slog.New(logged))
	written, err := writeShots(dir, t.Output())
	slog.SetDefault(previous)
	if err != nil {
		t.Fatal(err)
	}
	expected := 0
	for _, w := range logged.lines() {
		if strings.Contains(w, "no symbol with this name") && strings.Contains(w, "not-a-symbol") {
			expected++
			continue
		}
		t.Errorf("warned while writing the set: %s", w)
	}
	if expected == 0 {
		t.Error("the icon page's warning about an unknown symbol was not seen, so warnings are not being caught")
	}
	want := len(pageNames()) * len(pageShots())
	if len(written) != want {
		t.Fatalf("wrote %d screenshots, want %d", len(written), want)
	}
	for _, name := range written {
		f, err := os.Open(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		img, err := png.Decode(f)
		f.Close()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		// As wide as the design width at the shot's interface size, and at
		// least the gallery's usual height.
		m := tokens.NewInterface()
		for _, size := range shotSizes {
			if strings.Contains(name, fmt.Sprintf("-%dpx-", size)) {
				m.SetFontSize(size)
			}
		}
		b := img.Bounds()
		if b.Dx() != m.WidthDrawn() || b.Dy() < windowHeight {
			t.Errorf("%s is %d × %d, want %d wide and at least %d tall", name, b.Dx(), b.Dy(), m.WidthDrawn(), windowHeight)
		}
		// Blank would be one colour throughout; count a sample of distinct ones.
		seen := map[uint32]bool{}
		for y := b.Min.Y; y < b.Max.Y; y += 7 {
			for x := b.Min.X; x < b.Max.X; x += 7 {
				r, g, bl, _ := img.At(x, y).RGBA()
				seen[r>>8<<16|g>>8<<8|bl>>8] = true
			}
		}
		if len(seen) < 50 {
			t.Errorf("%s has only %d colours: nothing was drawn", name, len(seen))
		}
	}
}

// A page that panics while it is built gets no picture, the output names it, and the run ends with an error the program exits with. The pages
// around it are still written.
func TestAPageThatPanicsFailsTheShots(t *testing.T) {
	was := catalog
	defer func() { catalog = was }()
	catalog = append(slices.Clone(was), entry{name: "Broken", specimens: []specimen{{
		caption: "One that cannot be built",
		build:   func(*kvitui.UI) unison.Paneler { panic("nothing to show") },
	}}})
	dir := t.TempDir()
	stale := filepath.Join(dir, "light-Broken.png")
	if err := os.WriteFile(stale, []byte("from an earlier run"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	written, err := writeShotsOf(dir, &out, []string{"KvitLabel", "Broken", "KvitIcon"},
		[]shot{{kvitui.FormWindows, kvitui.LookKvit, tokens.Light, tokens.DefaultInterfaceSize}})
	if err == nil || err.Error() != "1 of 3 pictures were not taken: light-Broken.png" {
		t.Errorf("the run ended with %v", err)
	}
	if want := []string{"light-KvitLabel.png", "light-KvitIcon.png"}; !slices.Equal(written, want) {
		t.Errorf("wrote %v, want %v", written, want)
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Errorf("the page has a picture: %v", err)
	}
	for _, want := range []string{"FAILED light-Broken.png: ", "nothing to show"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("the output does not have %q:\n%s", want, out.String())
		}
	}
}

// A page built at one interface size and shown at another is laid out as if
// it had been built at the second: every gap, padding and size follows the
// interface size, none keeps the value it had when the page was built. Every
// page is read in each look, since a system look sets all text in its own
// type ramp.
func TestPagesFollowTheInterfaceSize(t *testing.T) {
	ui, err := kvitui.New(kvitui.Options{IgnoreDesktop: true})
	if err != nil {
		t.Fatal(err)
	}
	var g *gallery
	screen, err := unison.StartHeadless(unison.HeadlessConfig{Width: windowWidth, Height: windowHeight},
		unison.StartupFinishedCallback(func() { g, _ = newGallery(ui, "Foundations", nil) }))
	if err != nil {
		t.Fatal(err)
	}
	defer screen.Stop()
	screen.Sync()
	width := float32(windowWidth - ui.Interface.SidebarWidth())
	for _, name := range pageNames() {
		for _, look := range []kvitui.Look{kvitui.LookKvit, kvitui.LookWindows, kvitui.LookMac} {
			var builtAt12, builtAt24 float32
			screen.Do(func() {
				ui.SetLook(look)
				ui.Interface.SetFontSize(12)
				g.setPage(name)
				builtAt12 = g.pageHeight(width)
				ui.Interface.SetFontSize(24)
				g.setPage(name)
				ui.Interface.SetFontSize(12)
				builtAt24 = g.pageHeight(width)
			})
			if builtAt12 != builtAt24 {
				t.Errorf("%s in the %s look at 12 px is %.1f tall when built at 12 and %.1f when built at 24", name, look, builtAt12, builtAt24)
			}
		}
	}
}

// The pictures comparing the looks are written, two per theme, and each has
// something drawn in it.
func TestTheLookPicturesAreDrawn(t *testing.T) {
	dir := t.TempDir()
	written, err := writeLooks(dir, false, t.Output())
	if err != nil {
		t.Fatal(err)
	}
	if len(written) != 2*len(tokens.BuiltInThemes()) {
		t.Fatalf("wrote %d pictures, want two for each of the %d themes", len(written), len(tokens.BuiltInThemes()))
	}
	for _, name := range written {
		f, err := os.Open(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		img, err := png.Decode(f)
		f.Close()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		seen := map[uint32]bool{}
		b := img.Bounds()
		for y := b.Min.Y; y < b.Max.Y; y += 3 {
			for x := b.Min.X; x < b.Max.X; x += 3 {
				r, g, bl, _ := img.At(x, y).RGBA()
				seen[r>>8<<16|g>>8<<8|bl>>8] = true
			}
		}
		if len(seen) < 50 {
			t.Errorf("%s has only %d colours: nothing was drawn", name, len(seen))
		}
	}
}

// A sample the gallery only shows is still run, so it cannot drift from
// what compiles and works.
func TestTheSourceOnlySamplesRun(t *testing.T) {
	ui, err := kvitui.New(kvitui.Options{IgnoreDesktop: true})
	if err != nil {
		t.Fatal(err)
	}
	var ran int
	screen, err := unison.StartHeadless(unison.HeadlessConfig{Width: 1600, Height: 1000},
		unison.StartupFinishedCallback(func() {
			for _, e := range catalog {
				for _, s := range e.specimens {
					if s.sourceOnly {
						before := len(unison.Windows())
						s.build(ui)
						if len(unison.Windows()) <= before {
							t.Errorf("%s: %q opened no window", e.name, s.caption)
						}
						ran++
					}
				}
			}
		}))
	if err != nil {
		t.Fatal(err)
	}
	defer screen.Stop()
	screen.Sync()
	if ran == 0 {
		t.Error("no source-only sample was run")
	}
	for _, e := range screen.Errors() {
		t.Error(e)
	}
}

// The sidebar's filter keeps the pages whose name or group has the words in
// it, and says how many it kept.
func TestTheSidebarFilters(t *testing.T) {
	ui, err := kvitui.New(kvitui.Options{IgnoreDesktop: true})
	if err != nil {
		t.Fatal(err)
	}
	var g *gallery
	screen, err := unison.StartHeadless(unison.HeadlessConfig{Width: windowWidth, Height: windowHeight},
		unison.StartupFinishedCallback(func() { g, _ = newGallery(ui, "KvitIcon", nil) }))
	if err != nil {
		t.Fatal(err)
	}
	defer screen.Stop()
	screen.Sync()
	screen.Do(func() { g.search.SetText("row") })
	screen.Sync()
	screen.Do(func() {
		if _, ok := g.rows["KvitSlimRow"]; !ok {
			t.Error("filtering for row dropped KvitSlimRow")
		}
		if _, ok := g.rows["KvitLabel"]; ok {
			t.Error("filtering for row kept KvitLabel")
		}
		if g.search.Matches != len(g.rows) {
			t.Errorf("the filter says %d matches and shows %d", g.search.Matches, len(g.rows))
		}
	})
	// A page row opens its page.
	screen.Click(screen.PanelCenter(g.rows["KvitSlimRow"]))
	if g.page != "KvitSlimRow" {
		t.Errorf("clicking the KvitSlimRow row opened %q", g.page)
	}
}

func TestTheSidebarFindsTheCalendars(t *testing.T) {
	ui, err := kvitui.New(kvitui.Options{IgnoreDesktop: true})
	if err != nil {
		t.Fatal(err)
	}
	var g *gallery
	screen, err := unison.StartHeadless(unison.HeadlessConfig{Width: windowWidth, Height: windowHeight},
		unison.StartupFinishedCallback(func() { g, _ = newGallery(ui, "KvitIcon", nil) }))
	if err != nil {
		t.Fatal(err)
	}
	defer screen.Stop()
	screen.Sync()
	screen.Do(func() { g.search.SetText("calendar") })
	screen.Sync()
	screen.Do(func() {
		for _, name := range []string{"KvitCalendar", "KvitCalendarPicker"} {
			if _, ok := g.rows[name]; !ok {
				t.Errorf("searching for calendar did not find %s", name)
			}
		}
	})
}

// A look picked in the Look menu or with --look is drawn though another was
// chosen on the setting row's page, whose choice wins over the app's look.
func TestTheLookMenuReplacesTheChosenLook(t *testing.T) {
	ui, err := kvitui.New(kvitui.Options{IgnoreDesktop: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, chosen := range []kvitui.LookChoice{kvitui.LookChoiceKvit, kvitui.LookChoiceSystem} {
		for _, l := range []kvitui.Look{kvitui.LookMac, kvitui.LookWindows, kvitui.LookKvit} {
			ui.SetLookChoice(chosen)
			drawIn(ui, l)
			if ui.Look() != l || ui.LookChoice() != kvitui.LookNotChosen {
				t.Errorf("after %q the %s look gave the %s look and the choice %q", chosen, l, ui.Look(), ui.LookChoice())
			}
		}
	}
}

// TestEveryControlSaysWhatItIs opens every page, in both forms, and checks
// that everything a reader can reach or press tells a screen reader what
// kind of thing it is and what it is called: a control with no name is read
// as "button" and nothing else, and one inside a heading or a line of text is
// not read at all.
func TestEveryControlSaysWhatItIs(t *testing.T) {
	ui, err := kvitui.New(kvitui.Options{IgnoreDesktop: true})
	if err != nil {
		t.Fatal(err)
	}
	ui.Theme.SetReducedMotion(true)
	var g *gallery
	screen, err := unison.StartHeadless(unison.HeadlessConfig{Width: windowWidth, Height: windowHeight},
		unison.StartupFinishedCallback(func() { g, _ = newGallery(ui, "Foundations", nil) }))
	if err != nil {
		t.Fatal(err)
	}
	defer screen.Stop()
	screen.EnableAccessibility()
	screen.Sync()
	unsaid := func() []string {
		return append(uitest.Unnamed(screen.AccessibilityTree(g.wnd.Window)), uitest.Unannounced(screen, g.wnd)...)
	}
	for _, form := range []kvitui.Form{kvitui.FormWindows, kvitui.FormMac} {
		for _, page := range pageNames() {
			screen.Do(func() {
				ui.SetForm(form)
				g.setPage(page)
			})
			screen.Sync()
			for _, problem := range unsaid() {
				t.Errorf("%s, %s form: %s", page, form, problem)
			}
			screen.KeyPress(unison.KeyEscape, 0)
		}
	}
	// Every page says the same in a system look, in the form of the same
	// system.
	for _, l := range []struct {
		look kvitui.Look
		form kvitui.Form
	}{{kvitui.LookWindows, kvitui.FormWindows}, {kvitui.LookMac, kvitui.FormMac}} {
		for _, page := range pageNames() {
			screen.Do(func() {
				ui.SetForm(l.form)
				ui.SetLook(l.look)
				g.setPage(page)
			})
			screen.Sync()
			for _, problem := range unsaid() {
				t.Errorf("%s, %s look: %s", page, l.look, problem)
			}
		}
	}
	screen.Do(func() { ui.SetLook(kvitui.LookKvit) })
}

// warnings keeps what is logged at warning level or above, through the
// default logger and every logger derived from it.
type warnings struct {
	kept  *kept
	attrs []slog.Attr
}

type kept struct {
	mu    sync.Mutex
	lines []string
}

func newWarnings() *warnings { return &warnings{kept: &kept{}} }

func (w *warnings) lines() []string {
	w.kept.mu.Lock()
	defer w.kept.mu.Unlock()
	return append([]string(nil), w.kept.lines...)
}

func (w *warnings) Enabled(_ context.Context, l slog.Level) bool { return l >= slog.LevelWarn }

func (w *warnings) Handle(_ context.Context, r slog.Record) error {
	line := r.Message
	for _, a := range w.attrs {
		line += " " + a.String()
	}
	r.Attrs(func(a slog.Attr) bool {
		line += " " + a.String()
		return true
	})
	w.kept.mu.Lock()
	w.kept.lines = append(w.kept.lines, line)
	w.kept.mu.Unlock()
	return nil
}

func (w *warnings) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &warnings{kept: w.kept, attrs: append(append([]slog.Attr(nil), w.attrs...), attrs...)}
}

func (w *warnings) WithGroup(string) slog.Handler { return w }

// The skill's catalogue is what --catalog writes, so it describes what the
// repository contains.
func TestTheCatalogueIsCurrent(t *testing.T) {
	root, err := moduleRoot()
	if err != nil {
		t.Fatal(err)
	}
	want, err := renderCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(root, catalogPath))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Errorf("%s is not what --catalog writes; run go run ./cmd/kvit-ui-gallery --catalog %s", catalogPath, catalogPath)
	}
}

// TestEveryPageFollowsTheLabelRules reads every page, in both forms, with
// the checks on words, dialogs, menus and tooltips, and the gallery's own
// screens together with the whole-app checks.
func TestEveryPageFollowsTheLabelRules(t *testing.T) {
	ui, err := kvitui.New(kvitui.Options{IgnoreDesktop: true})
	if err != nil {
		t.Fatal(err)
	}
	ui.Theme.SetReducedMotion(true)
	var g *gallery
	screen, err := unison.StartHeadless(unison.HeadlessConfig{Width: windowWidth, Height: windowHeight},
		unison.StartupFinishedCallback(func() { g, _ = newGallery(ui, "Foundations", nil) }))
	if err != nil {
		t.Fatal(err)
	}
	defer screen.Stop()
	screen.Sync()
	var problems []uitest.Problem
	for _, form := range []kvitui.Form{kvitui.FormWindows, kvitui.FormMac} {
		for _, page := range pageNames() {
			screen.Do(func() {
				ui.SetForm(form)
				g.setPage(page)
			})
			screen.Sync()
			screen.Do(func() {
				for _, p := range uitest.Labels(g.wnd) {
					p.Where = page + ": " + p.Where
					problems = append(problems, p)
				}
			})
			screen.KeyPress(unison.KeyEscape, 0)
		}
	}
	uitest.Report(t, problems, labelExceptions...)
	// The gallery as an app: its own window, with the pages' specimens out of
	// it, in each form.
	var screens []uitest.Screen
	for _, form := range []kvitui.Form{kvitui.FormWindows, kvitui.FormMac} {
		screen.Do(func() {
			ui.SetForm(form)
			g.setPage("Foundations")
		})
		screen.Sync()
		screen.Do(func() { screens = append(screens, uitest.Collect("gallery, "+form.String()+" form", g.wnd)) })
	}
	uitest.CheckApp(t, screens)
}

// TestEveryPageFitsTheSmallestWindow opens every page with the window at the
// smallest size it allows and checks that nothing on it is cut off where
// nothing scrolls it into view (LAY-3), as an app's tests do with
// Session.CheckReach. The menus several pages show open beside their samples
// are read only while their samples are in sight, and are closed before the
// next page, so each page is read on its own. Every page is read in each
// look, a system look in the form of its own system, since a system look
// sets all text in its own type ramp.
func TestEveryPageFitsTheSmallestWindow(t *testing.T) {
	ui, err := kvitui.New(kvitui.Options{IgnoreDesktop: true})
	if err != nil {
		t.Fatal(err)
	}
	ui.Theme.SetReducedMotion(true)
	var g *gallery
	screen, err := unison.StartHeadless(unison.HeadlessConfig{Width: windowWidth, Height: windowHeight},
		unison.StartupFinishedCallback(func() { g, _ = newGallery(ui, "Foundations", nil) }))
	if err != nil {
		t.Fatal(err)
	}
	defer screen.Stop()
	screen.Sync()
	screen.Do(func() {
		was := g.wnd.ContentRect()
		g.wnd.SetContentRect(geom.NewRect(was.X, was.Y, float32(ui.Interface.WidthFloor()), float32(ui.Interface.HeightFloor())))
	})
	screen.Sync()
	var problems []uitest.Problem
	for _, l := range []struct {
		look kvitui.Look
		form kvitui.Form
	}{{kvitui.LookKvit, ui.Form()}, {kvitui.LookWindows, kvitui.FormWindows}, {kvitui.LookMac, kvitui.FormMac}} {
		for _, page := range pageNames() {
			screen.Do(func() {
				ui.SetForm(l.form)
				ui.SetLook(l.look)
				g.setPage(page)
			})
			screen.Sync()
			screen.Do(func() {
				where := page
				if l.look != kvitui.LookKvit {
					where += ", " + l.look.String() + " look"
				}
				for _, p := range uitest.Reach(g.wnd) {
					p.Where = where + ": " + p.Where
					problems = append(problems, p)
				}
			})
			for range 5 {
				open := 0
				screen.Do(func() { open = len(g.wnd.Popups()) })
				if open == 0 {
					break
				}
				screen.KeyPress(unison.KeyEscape, 0)
				screen.Sync()
			}
		}
	}
	uitest.Report(t, problems)
}

// labelExceptions are the pages' known breaks of the label rules, each for a
// reason the page gives.
var labelExceptions = []string{
	// The button page shows the primary form beside the others, three in
	// one specimen, to compare them.
	"KvitButton: a region: 3 primary buttons",
	// A tag is 16 design pixels tall, and its remove button fits inside it.
	`KvitTag: symbol button "Remove removable": smaller than 20 design pixels square`,
}

// TestEveryPageWorksFromTheKeyboard tabs through every page, in both forms,
// and checks that Tab reaches every control on it that takes the keyboard
// (KEY-1). A group that is one stop, such as a row of tabs, is reached
// through its one stop, and the arrow keys move inside it.
func TestEveryPageWorksFromTheKeyboard(t *testing.T) {
	ui, err := kvitui.New(kvitui.Options{IgnoreDesktop: true})
	if err != nil {
		t.Fatal(err)
	}
	ui.Theme.SetReducedMotion(true)
	var g *gallery
	screen, err := unison.StartHeadless(unison.HeadlessConfig{Width: windowWidth, Height: windowHeight},
		unison.StartupFinishedCallback(func() { g, _ = newGallery(ui, "Foundations", nil) }))
	if err != nil {
		t.Fatal(err)
	}
	defer screen.Stop()
	screen.Sync()
	for _, form := range []kvitui.Form{kvitui.FormWindows, kvitui.FormMac} {
		for _, page := range pageNames() {
			screen.Do(func() {
				ui.SetForm(form)
				g.setPage(page)
			})
			screen.Sync()
			// A specimen that opens a menu or a popover when shown has it
			// closed first; the page is what is tabbed through.
			for range 3 {
				screen.KeyPress(unison.KeyEscape, 0)
			}
			var targets []*unison.Panel
			screen.Do(func() {
				var walk func(p *unison.Panel)
				walk = func(p *unison.Panel) {
					if p.Hidden || !p.Enabled() {
						return
					}
					if p.Focusable() {
						targets = append(targets, p)
					}
					for _, c := range p.Children() {
						walk(c)
					}
				}
				walk(g.pages)
				if len(targets) > 0 {
					targets[0].RequestFocus()
				}
			})
			if len(targets) == 0 {
				continue
			}
			// From the page's first control, Tab until the keyboard leaves
			// the page.
			reached := map[*unison.Panel]bool{}
			for range 2*len(targets) + 4 {
				inside := false
				screen.Do(func() {
					f := g.wnd.CurrentFocus()
					reached[f] = true
					for p := f; p != nil; p = p.Parent() {
						inside = inside || p == g.pages
					}
				})
				if !inside {
					break
				}
				screen.KeyPress(unison.KeyTab, 0)
			}
			for _, p := range targets {
				if !reached[p] {
					name := ""
					if n := screen.AccessibilityNodeFor(p); n != nil {
						name = n.Role.String() + " " + n.Name
					}
					t.Errorf("%s, %s form: Tab never reached %s (%T)", page, form, name, p.Self)
				}
			}
		}
	}
}

// The Foundations page lists every colour of a theme once, under the heading
// of the group the Tokens struct has it in.
func TestFoundationsListsEveryColourInItsGroup(t *testing.T) {
	groups := colorsByGroup(tokens.TokensFor(tokens.Light))
	under := map[string]string{}
	for i, g := range colorGroups {
		if len(groups[i]) == 0 || groups[i][0].name != g.first {
			t.Errorf("the group %q does not start with %s: %v", g.name, g.first, groups[i])
		}
		for _, s := range groups[i] {
			if had, twice := under[s.name]; twice {
				t.Errorf("%s is under %q and %q", s.name, had, g.name)
			}
			under[s.name] = g.name
		}
	}
	// The last colour of a group, which a count that is out of date would put
	// under the next heading, or leave out.
	for name, want := range map[string]string{"CodePanelBackground": "Surfaces", "PinColor": "Accent and meaning",
		"RemovedText": "Inline styling", "CodeNumber": "Code", "CalloutTip": "Callout", "HatchAlt": "Dashboard"} {
		if got := under[name]; got != want {
			t.Errorf("%s is under %q, want %q", name, got, want)
		}
	}
	colours, v := 0, reflect.TypeOf(tokens.Tokens{})
	for i := range v.NumField() {
		if v.Field(i).Type == reflect.TypeOf(palette.Color{}) {
			colours++
		}
	}
	if len(under) != colours {
		t.Errorf("the page lists %d colours, and a theme has %d", len(under), colours)
	}
}
