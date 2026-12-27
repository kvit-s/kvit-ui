package main

import (
	"fmt"
	"image"
	"io"
	"os"
	"path/filepath"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/kvit-s/kvit-ui/kvitui/uitest/capture"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
)

// shotSizes are the interface sizes the set is written at: the default, and
// the two ends of the range.
var shotSizes = []int{tokens.DefaultInterfaceSize, tokens.MinInterfaceSize, tokens.MaxInterfaceSize}

// shotName names a screenshot: "<theme>-<page>.png"
// at the default size, "<theme>-<size>px-<page>.png" otherwise, and
// "mac-<theme>-<page>.png" for the macOS form. A page in a system look is
// "look-windows-<theme>-<page>.png" or "look-mac-<theme>-<page>.png", in the
// form of the same system.
func shotName(form kvitui.Form, look kvitui.Look, theme string, size int, page string) string {
	prefix := ""
	switch {
	case look == kvitui.LookWindows:
		prefix = "look-windows-"
	case look == kvitui.LookMac:
		prefix = "look-mac-"
	case form == kvitui.FormMac:
		prefix = "mac-"
	}
	if size == tokens.DefaultInterfaceSize {
		return fmt.Sprintf("%s%s-%s.png", prefix, theme, page)
	}
	return fmt.Sprintf("%s%s-%dpx-%s.png", prefix, theme, size, page)
}

// shot is one screenshot in the set: a form, a look, a theme and an
// interface size.
type shot struct {
	form  kvitui.Form
	look  kvitui.Look
	theme string
	size  int
}

// shots are the screenshots taken of every page in Kvit's own look: the Windows form (also
// Linux's) in every theme at each shot size, and the macOS form once, in the
// light theme at the default size, since the form changes words, order and
// keys rather than colours or sizes.
func shots() []shot {
	var out []shot
	for _, theme := range tokens.BuiltInThemes() {
		for _, size := range shotSizes {
			out = append(out, shot{kvitui.FormWindows, kvitui.LookKvit, theme, size})
		}
	}
	return append(out, shot{kvitui.FormMac, kvitui.LookKvit, tokens.Light, tokens.DefaultInterfaceSize})
}

// lookShots are the screenshots taken of every page in the system looks: each
// look, in the form of the same system, in every theme at the default size.
func lookShots() []shot {
	var out []shot
	for _, l := range []struct {
		look kvitui.Look
		form kvitui.Form
	}{{kvitui.LookWindows, kvitui.FormWindows}, {kvitui.LookMac, kvitui.FormMac}} {
		for _, theme := range tokens.BuiltInThemes() {
			out = append(out, shot{l.form, l.look, theme, tokens.DefaultInterfaceSize})
		}
	}
	return out
}

// pageShots are the screenshots taken of a page.
func pageShots() []shot { return append(shots(), lookShots()...) }

// shotScreenHeight is the height of the headless screen the shots are drawn
// on, in pixels: a screen rather than anything in a layout, tall enough for
// the longest page at the largest interface size to be drawn whole.
const shotScreenHeight = 16000

// writeShots draws every page in every theme at each shot size, headlessly,
// into dir. It returns the files written. A page that panics is named on out
// with what went wrong and gets no picture; the others are still written, and
// the error at the end says which are missing.
func writeShots(dir string, out io.Writer) ([]string, error) {
	return writeShotsOf(dir, out, pageNames(), pageShots())
}

// writeShotsOf is writeShots for some of the pages and shots.
func writeShotsOf(dir string, out io.Writer, pages []string, each []shot) ([]string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	ui, err := kvitui.New(kvitui.Options{IgnoreDesktop: true})
	if err != nil {
		return nil, err
	}
	// Motion is stilled for the run: a shot is taken as soon as the page is
	// laid out, and anything that eases, such as the sidebar's width after a
	// size change, would be caught partway.
	ui.Theme.SetReducedMotion(true)
	var g *gallery
	var startErr error
	widest := tokens.NewInterface()
	widest.SetFontSize(tokens.MaxInterfaceSize)
	screen, err := unison.StartHeadless(unison.HeadlessConfig{Width: float32(widest.WidthDrawn()), Height: shotScreenHeight},
		unison.StartupFinishedCallback(func() {
			g, startErr = newGallery(ui, "Foundations", nil)
		}))
	if err != nil {
		return nil, err
	}
	defer screen.Stop()
	screen.Sync()
	if startErr != nil {
		return nil, startErr
	}
	var written []string
	run := capture.New(screen, out)
	for _, page := range pages {
		for _, sh := range each {
			name := shotName(sh.form, sh.look, sh.theme, sh.size, page)
			err := run.Save(filepath.Join(dir, name), func() (image.Image, error) {
				// Make the window tall enough to show the whole page without
				// scrolling, then capture it.
				screen.Do(func() {
					ui.SetForm(sh.form)
					ui.SetLook(sh.look)
					// Built again for every shot, so a specimen that opens a
					// menu once it is shown opens it for each one.
					g.setPage(page)
					ui.Theme.SetThemeID(sh.theme)
					ui.Interface.SetFontSize(sh.size)
					// The status bar says which shot is being written.
					g.activity = fmt.Sprintf("Writing screenshots: %s / %s / %d px / %s", sh.form, sh.theme, sh.size, page)
					if sh.look != kvitui.LookKvit {
						g.activity = fmt.Sprintf("Writing screenshots: %s look / %s / %d px / %s", sh.look, sh.theme, sh.size, page)
					}
					g.sync()
					g.fit()
				})
				screen.Sync()
				screen.Do(g.fit)
				screen.Sync()
				return screen.CaptureWindow(g.wnd.Window), nil
			})
			if err == nil {
				written = append(written, name)
			}
			// Escape closes a menu a specimen opened.
			screen.KeyPress(unison.KeyEscape, 0)
		}
	}
	return written, run.Err()
}

// fit sizes the window so the page shows in full: as wide as the design
// width at the current interface size, which is the width the gallery's
// window takes and so where its pages wrap, and at least 960 tall, taller
// when the page needs it.
func (g *gallery) fit() {
	m := g.ui.Interface
	width := float32(m.WidthDrawn())
	need := float32(m.HeaderHeight()+m.StatusBarHeight()) + g.pageHeight(width-float32(m.SidebarWidth()))
	if bar := g.wnd.MenuBar(); bar != nil {
		_, p, _ := bar.Sizes(geom.Size{})
		need += p.Height
	}
	h := max(float32(windowHeight), need)
	g.wnd.SetContentRect(geom.NewRect(0, 0, width, h))
	g.wnd.Content().MarkForLayoutRecursively()
	g.wnd.ValidateLayout()
	g.wnd.MarkForRedraw()
}
