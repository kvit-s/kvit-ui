// Command kvit-ui-gallery shows every kvit-ui component with its states, in
// each theme and at each interface size.
// Pages not built yet are listed greyed.
//
//	kvit-ui-gallery                                   browse
//	kvit-ui-gallery --page Foundations --theme dark   one page, one theme
//	kvit-ui-gallery --interface-size 16               at a chosen size
//	kvit-ui-gallery --form mac                        in the macOS form on any system
//	kvit-ui-gallery --look windows                    in Windows' look (or mac, or kvit) on any system
//	kvit-ui-gallery --shots DIR                       write the screenshot set and exit
//	kvit-ui-gallery --sample                          the sample app window, the README's picture
//	kvit-ui-gallery --publish DIR                     write the gallery shown on GitHub (docs/gallery) and exit
//	kvit-ui-gallery --looks DIR                       write the pictures comparing the looks and exit
//	kvit-ui-gallery --looks DIR --desktop-accent      the same, in the desktop's accent colour
//	kvit-ui-gallery --smoke 3s                        close after 3 s, printing when the first frame was drawn
//
// In the window, Ctrl+1 to Ctrl+4 (Cmd on a Mac) choose a theme, Ctrl+Plus,
// Ctrl+Minus and Ctrl+0 change the interface size, and Ctrl+F goes to the
// sidebar's filter; the View menu has the same, the form and the look.
package main

import (
	"flag"
	"fmt"
	"os"
	"runtime"
	"runtime/pprof"
	"slices"
	"time"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/richardwilkes/unison"
)

var started = time.Now()

func main() {
	page := flag.String("page", "Foundations", "the page to open")
	theme := flag.String("theme", "", "light, dark, sepia, highContrast or system (default: the saved choice)")
	size := flag.Int("interface-size", 0, "the interface size in pixels, 10 to 24 (default: the saved choice)")
	form := flag.String("form", "", "windows or mac: whose conventions to follow (default: the system's; Linux takes windows)")
	look := flag.String("look", "", "kvit, windows or mac: how the components are drawn (default: the look chosen on the setting row's page, or Kvit's own)")
	shots := flag.String("shots", "", "write the screenshot set into this directory and exit")
	looksDir := flag.String("looks", "", "write the pictures comparing Kvit's own look with the system looks into this directory and exit")
	publishDir := flag.String("publish", "", "write the gallery shown on GitHub into this directory and exit, replacing its pictures ("+publishPath+" in a checkout)")
	sample := flag.Bool("sample", false, "open the sample app window instead of the gallery")
	desktopAccent := flag.Bool("desktop-accent", false, "with --looks, draw the system looks in the desktop's accent colour rather than the system's default blue")
	smoke := flag.Duration("smoke", 0, "close the window after this long, printing when its first frame was drawn")
	heapProfile := flag.String("heap-profile", "", "with --smoke: write a heap profile to this file halfway through")
	catalogFile := flag.String("catalog", "", "write the vocabulary skill's component catalogue to this file and exit, from a checkout of the library ("+catalogPath+" there)")
	flag.Parse()

	if *catalogFile != "" {
		if err := writeCatalog(*catalogFile); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	if *publishDir != "" {
		if err := publish(*publishDir, os.Stderr); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf("wrote %d pictures and README.md to %s\n", len(publishedPictures()), *publishDir)
		return
	}

	if *looksDir != "" {
		written, err := writeLooks(*looksDir, *desktopAccent, os.Stderr)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf("wrote %d pictures to %s\n", len(written), *looksDir)
		return
	}

	if *shots != "" {
		written, err := writeShots(*shots, os.Stderr)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf("wrote %d screenshots to %s\n", len(written), *shots)
		return
	}

	ui, err := kvitui.New(kvitui.Options{SettingsPath: kvitui.DefaultSettingsPath("kvit-ui-gallery")})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if *theme != "" {
		if !slices.Contains(tokens.AvailableThemes(), *theme) {
			fmt.Fprintf(os.Stderr, "unknown theme %q\n", *theme)
			os.Exit(2)
		}
		ui.Theme.SetThemeID(*theme)
	}
	if *size != 0 {
		ui.Interface.SetFontSize(*size)
	}
	switch *form {
	case "":
	case "windows":
		ui.SetForm(kvitui.FormWindows)
	case "mac", "macos":
		ui.SetForm(kvitui.FormMac)
	default:
		fmt.Fprintf(os.Stderr, "unknown form %q: windows or mac\n", *form)
		os.Exit(2)
	}
	if *look != "" {
		l, ok := lookNamed(*look)
		if !ok {
			fmt.Fprintf(os.Stderr, "unknown look %q: kvit, windows or mac\n", *look)
			os.Exit(2)
		}
		drawIn(ui, l)
	}
	unison.Start(
		unison.ThemeChangedCallback(ui.Appearance.Refresh),
		unison.StartupFinishedCallback(func() {
			setTitleIcons()
			if *sample {
				w, err := newSampleWindow(ui)
				if err != nil {
					fmt.Fprintln(os.Stderr, err)
					os.Exit(1)
				}
				w.ToFront()
				return
			}
			var g *gallery
			var err error
			g, err = newGallery(ui, *page, func() {
				if *smoke > 0 {
					r := g.wnd.ContentRect()
					fmt.Printf("first frame after %d ms, %s/%s, window %.0f x %.0f at scale %.2f\n",
						time.Since(started).Milliseconds(), runtime.GOOS, runtime.GOARCH, r.Width, r.Height, g.wnd.BackingScale().X)
					unison.InvokeTaskAfter(func() {
						// What Go itself holds, to set against the process's memory.
						runtime.GC()
						var ms runtime.MemStats
						runtime.ReadMemStats(&ms)
						fmt.Printf("Go heap in use %d MB, Go memory from the system %d MB\n", ms.HeapInuse>>20, ms.Sys>>20)
						if *heapProfile != "" {
							if f, err := os.Create(*heapProfile); err == nil {
								_ = pprof.WriteHeapProfile(f)
								f.Close()
							}
						}
					}, *smoke/2)
					unison.InvokeTaskAfter(g.wnd.Dispose, *smoke)
				}
			})
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(2)
			}
		}))
}
