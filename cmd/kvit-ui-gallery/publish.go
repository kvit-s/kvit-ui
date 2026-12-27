package main

// The gallery published in the repository, for somebody reading it on
// GitHub: docs/gallery, with a picture of every component in the light and
// the dark theme and a README.md that shows them in groups with a line about
// each. --publish writes the folder. The words and the order are in
// publishtext.go.

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/kvit-s/kvit-ui/kvitui/uitest/capture"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
)

const (
	// publishPath is where the published gallery lives, from the module's root.
	publishPath = "docs/gallery"
	// publishScale draws two pixels for each point, so the pictures stay
	// sharp on a high-resolution screen.
	publishScale = 2
	// publishWidth is a component picture's width in design pixels: the
	// narrowest a window may be (Interface.WidthFloor), and about the width
	// of GitHub's column, so the text in it is read near its own size.
	publishWidth = 880
)

// publishThemes are the themes each component is pictured in. GitHub shows
// the one that matches the reader's own setting.
var publishThemes = []string{tokens.Light, tokens.Dark}

// publicName is a component's name without the Kvit in front: the name of
// its Go type.
func publicName(component string) string { return strings.TrimPrefix(component, "Kvit") }

// pictureFile names a picture in the gallery's pictures folder.
func pictureFile(theme, name string) string { return theme + "-" + name + ".png" }

// publishedPictures are the names of every picture the gallery has.
func publishedPictures() []string {
	var out []string
	for _, theme := range tokens.BuiltInThemes() {
		out = append(out, pictureFile(theme, "sample"))
	}
	for _, theme := range publishThemes {
		out = append(out, pictureFile(theme, "looks"))
		for _, g := range publicGroups {
			for _, c := range g.components {
				if c.name != "KvitWindow" { // the sample window is its picture
					out = append(out, pictureFile(theme, publicName(c.name)))
				}
			}
		}
	}
	return out
}

// publish writes the gallery into dir, replacing the pictures that were
// there.
func publish(dir string, out io.Writer) error {
	pictures := filepath.Join(dir, "pictures")
	if err := os.RemoveAll(pictures); err != nil {
		return err
	}
	if err := os.MkdirAll(pictures, 0o755); err != nil {
		return err
	}
	ui, err := kvitui.New(kvitui.Options{IgnoreDesktop: true})
	if err != nil {
		return err
	}
	ui.Theme.SetReducedMotion(true)
	screen, err := unison.StartHeadless(unison.HeadlessConfig{Width: windowWidth, Height: shotScreenHeight / publishScale, Scale: publishScale},
		unison.QuitAfterLastWindowClosedCallback(func() bool { return false }))
	if err != nil {
		return err
	}
	defer screen.Stop()
	screen.Sync()
	run := capture.New(screen, out)
	// save writes one picture. One that could not be drawn is left out, and
	// run.Err names it at the end.
	save := func(theme, name string, set func() (image.Image, error)) error {
		file := pictureFile(theme, name)
		img, err := run.Take(file, set)
		if err != nil {
			return nil
		}
		return saveSmallPNG(filepath.Join(pictures, file), img)
	}
	for _, theme := range tokens.BuiltInThemes() {
		if err := save(theme, "sample", func() (image.Image, error) {
			img, err := samplePicture(screen, ui, theme, lookColumns[0])
			if err != nil {
				return nil, err
			}
			var line unison.Color
			screen.Do(func() { line = kvitui.Color(ui.Theme.Tokens().BorderStrong) })
			outline(img, line)
			return img, nil
		}); err != nil {
			return err
		}
	}
	for _, theme := range publishThemes {
		for _, g := range publicGroups {
			for _, c := range g.components {
				if c.name == "KvitWindow" {
					continue
				}
				if err := save(theme, publicName(c.name), func() (image.Image, error) {
					return componentPicture(screen, ui, theme, c)
				}); err != nil {
					return err
				}
			}
		}
		if err := save(theme, "looks", func() (image.Image, error) {
			return lookPicture(screen, ui, theme, publishLookRows)
		}); err != nil {
			return err
		}
	}
	if err := run.Err(); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "README.md"), []byte(renderGallery()), 0o644)
}

// componentPicture draws the specimens a component is pictured with, each in
// its frame, one above the other.
func componentPicture(screen *unison.HeadlessScreen, ui *kvitui.UI, theme string, c publicComponent) (image.Image, error) {
	e, ok := entryNamed(c.name)
	if !ok {
		return nil, fmt.Errorf("no component %q in the catalogue", c.name)
	}
	var page *unison.Panel
	return windowPicture(screen, ui, theme, lookColumns[0], func(ui *kvitui.UI) (*kvitui.Window, error) {
		w, err := kvitui.NewWindow(ui, e.name)
		if err != nil {
			return nil, err
		}
		var parts []unison.Paneler
		for _, s := range c.specimens(e) {
			parts = append(parts, kvitui.FullWidth(specimenFrame(ui, s.build(ui))))
		}
		page = kvitui.Column(ui, kvitui.SizeSpaceLoose, parts...)
		page.SetBorder(kvitui.Padding(ui, kvitui.SizeSpaceLoose))
		w.SetBody(page)
		return w, nil
	}, func() geom.Size {
		_, pref, _ := page.Sizes(geom.NewSize(publishWidth, 0))
		return geom.NewSize(publishWidth, pref.Height)
	})
}

// outline draws a line one design pixel wide inside a picture's edges, so a
// light window has an edge on a white page.
func outline(img *image.NRGBA, line unison.Color) {
	b, fill := img.Bounds(), image.NewUniform(line)
	for _, edge := range []image.Rectangle{
		image.Rect(b.Min.X, b.Min.Y, b.Max.X, b.Min.Y+publishScale), image.Rect(b.Min.X, b.Max.Y-publishScale, b.Max.X, b.Max.Y),
		image.Rect(b.Min.X, b.Min.Y, b.Min.X+publishScale, b.Max.Y), image.Rect(b.Max.X-publishScale, b.Min.Y, b.Max.X, b.Max.Y),
	} {
		draw.Draw(img, edge, fill, image.Point{}, draw.Src)
	}
}

// samplePicture draws the sample app's window in a theme and a look.
func samplePicture(screen *unison.HeadlessScreen, ui *kvitui.UI, theme string, col lookColumn) (*image.NRGBA, error) {
	return windowPicture(screen, ui, theme, col, newSampleWindow, func() geom.Size {
		return geom.NewSize(sampleWidth, sampleHeight)
	})
}

// windowPicture opens a window in a theme and a look, gives it the size asked
// for, and captures it once what it opens when shown, such as a menu, is open. A window is
// never smaller than its floor, so the picture is cut down to the size asked
// for.
func windowPicture(screen *unison.HeadlessScreen, ui *kvitui.UI, theme string, col lookColumn,
	open func(ui *kvitui.UI) (*kvitui.Window, error), size func() geom.Size) (*image.NRGBA, error) {
	var w *kvitui.Window
	var err error
	var asked geom.Size
	screen.Do(func() {
		ui.Theme.SetThemeID(theme)
		ui.SetForm(col.form)
		ui.SetLook(col.look)
		if w, err = open(ui); err != nil {
			return
		}
		asked = size()
		w.SetContentRect(geom.Rect{Size: asked})
		w.ValidateLayout()
		w.ToFront()
		w.MarkForRedraw()
	})
	if err != nil {
		return nil, err
	}
	screen.Sync()
	// A window gives its first control the focus when it opens, and a text
	// field shows that; no picture is about where the focus starts.
	screen.Do(func() {
		if f := w.Focus(); f != nil {
			if _, ok := f.Self.(*unison.Field); ok {
				w.SetFocus(nil)
			}
		}
	})
	screen.Sync()
	img := screen.CaptureWindow(w.Window)
	screen.Do(w.Dispose)
	screen.Sync()
	asked = asked.Mul(screen.Scale())
	return img.SubImage(image.Rect(0, 0, int(asked.Width), int(asked.Height))).(*image.NRGBA), nil
}

// saveSmallPNG writes a picture compressed as far as PNG goes: its colours
// are kept exactly, and one with few enough of them is written with a
// palette.
func saveSmallPNG(path string, img image.Image) error {
	if few, ok := paletted(img); ok {
		img = few
	}
	var b bytes.Buffer
	encoder := png.Encoder{CompressionLevel: png.BestCompression}
	if err := encoder.Encode(&b, img); err != nil {
		return err
	}
	return os.WriteFile(path, b.Bytes(), 0o644)
}

// paletted is the picture with a palette, and false where it has more
// colours than a palette holds.
func paletted(img image.Image) (*image.Paletted, bool) {
	const most = 256
	b := img.Bounds()
	index := map[color.NRGBA]uint8{}
	out := image.NewPaletted(b, nil)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
			i, seen := index[c]
			if !seen {
				if len(index) == most {
					return nil, false
				}
				i = uint8(len(index))
				index[c] = i
				out.Palette = append(out.Palette, c)
			}
			out.SetColorIndex(x, y, i)
		}
	}
	return out, true
}

// publishLookRows are the rows of the published picture comparing the looks.
var publishLookRows = []func(ui *kvitui.UI) (unison.Paneler, func()){
	lookDialog, lookChoices, lookSwitches,
}

// lookDialog is a dialog with three answers, which each system puts in an
// order of its own.
func lookDialog(ui *kvitui.UI) (unison.Paneler, func()) {
	save := kvitui.NewDialog(ui, "Save changes?")
	save.Detail = "Your changes are lost if you don't save them."
	save.ConfirmText, save.OtherText = "Save", "Don't save"
	return kvitui.Width(ui, kvitui.Px(352), save), func() {}
}
