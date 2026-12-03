package main

// The pictures comparing the looks: for each theme, one picture with the
// components that have a system look drawn in Kvit's own look, Windows' look
// and the Mac's, side by side, each with one control holding the keyboard
// focus. A look is the UI's, not a panel's, so each part of the picture is
// drawn in a window of its own and the parts are put together here.

import (
	"fmt"
	"image"
	"image/draw"
	"math"
	"os"
	"path/filepath"

	kvitui "github.com/kvit-s/kvit-ui"
	"github.com/kvit-s/kvit-ui/tokens"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
)

// lookColumn is one column of a comparison picture: a look, in the form of
// the same system, under a title.
type lookColumn struct {
	look  kvitui.Look
	form  kvitui.Form
	title string
}

var lookColumns = []lookColumn{
	{kvitui.LookKvit, kvitui.FormWindows, "Kvit's own look"},
	{kvitui.LookWindows, kvitui.FormWindows, "Windows look"},
	{kvitui.LookMac, kvitui.FormMac, "macOS look"},
}

// lookRows are the rows of a comparison picture, one per component: what the
// row shows, built afresh in each look, and the control in it given the
// keyboard focus.
var lookRows = []func(ui *kvitui.UI) (unison.Paneler, func()){
	lookButtons, lookFields, lookSwitches,
}

func lookButtons(ui *kvitui.UI) (unison.Paneler, func()) {
	save := kvitui.NewButton(ui, "Save")
	save.Form = kvitui.ButtonPrimary
	cancel := kvitui.NewButton(ui, "Cancel")
	schedule := kvitui.NewButton(ui, "Schedule")
	schedule.Symbol = "calendar"
	remove := kvitui.NewButton(ui, "Delete")
	remove.Form, remove.Danger = kvitui.ButtonPrimary, true
	archive := kvitui.NewButton(ui, "Archive")
	archive.SetEnabled(false)
	region := kvitui.NewButton(ui, "Select region")
	region.Checkable, region.Checked = true, true
	return kvitui.Column(ui, kvitui.SizeSpaceLoose,
		kvitui.Row(ui, kvitui.SizeSpace, save, cancel, schedule),
		kvitui.Row(ui, kvitui.SizeSpace, remove, archive, region)), cancel.Focus
}

func lookFields(ui *kvitui.UI) (unison.Paneler, func()) {
	payee := kvitui.NewField(ui)
	payee.Label, payee.Placeholder = "Payee", "Who was paid"
	reference := kvitui.NewField(ui)
	reference.Label = "Reference"
	reference.SetText("TX-00173404")
	amount := kvitui.NewField(ui)
	amount.Label, amount.Error = "Amount", "Not a number"
	amount.SetText("twelve")
	locked := kvitui.NewField(ui)
	locked.Label = "Locked"
	locked.SetText("read only")
	locked.SetEnabled(false)
	return kvitui.Width(ui, kvitui.Px(220), kvitui.Column(ui, kvitui.SizeSpaceLoose, payee, reference, amount, locked)), reference.Focus
}

func lookSwitches(ui *kvitui.UI) (unison.Paneler, func()) {
	follow := kvitui.NewSwitch(ui, "Follow the system theme")
	follow.Checked = true
	motion := kvitui.NewSwitch(ui, "Reduce motion")
	cellular := kvitui.NewSwitch(ui, "Sync over cellular")
	cellular.SetEnabled(false)
	on := kvitui.NewSwitch(ui, "Sync over cellular")
	on.Checked = true
	on.SetEnabled(false)
	return kvitui.Column(ui, kvitui.SizeSpaceNear,
		kvitui.Left(follow), kvitui.Left(motion), kvitui.Left(cellular), kvitui.Left(on)), follow.Focus
}

// lookPictureName names the comparison picture of a theme.
func lookPictureName(theme string) string { return fmt.Sprintf("looks-%s.png", theme) }

// writeLooks draws the comparison pictures headlessly, one per theme at the
// default interface size, into dir. It returns the files written.
func writeLooks(dir string) ([]string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	ui, err := kvitui.New(kvitui.Options{IgnoreDesktop: true})
	if err != nil {
		return nil, err
	}
	ui.Theme.SetReducedMotion(true)
	// Each part's window is closed once it is captured, and the next one
	// opened after it, so closing the last window open must not end the run.
	screen, err := unison.StartHeadless(unison.HeadlessConfig{Width: windowWidth, Height: windowHeight},
		unison.QuitAfterLastWindowClosedCallback(func() bool { return false }))
	if err != nil {
		return nil, err
	}
	defer screen.Stop()
	screen.Sync()
	var written []string
	for _, theme := range tokens.BuiltInThemes() {
		cells := make([][]image.Image, len(lookRows))
		var ground unison.Color
		for _, col := range lookColumns {
			for i, row := range lookRows {
				img, err := lookCell(screen, ui, theme, col, i == 0, row)
				if err != nil {
					return written, err
				}
				cells[i] = append(cells[i], img)
			}
			screen.Do(func() { ground = kvitui.Color(ui.Theme.Tokens().WindowBackground) })
		}
		name := lookPictureName(theme)
		if err := savePNG(filepath.Join(dir, name), joinCells(cells, ground)); err != nil {
			return written, err
		}
		written = append(written, name)
	}
	for _, e := range screen.Errors() {
		return written, e
	}
	return written, nil
}

// lookCell draws one row of a comparison picture in a column's look, in a
// window of its own sized to it, with the row's control holding the
// keyboard focus, and captures it. The first row has the column's title
// above it.
func lookCell(screen *unison.HeadlessScreen, ui *kvitui.UI, theme string, col lookColumn, titled bool,
	row func(ui *kvitui.UI) (unison.Paneler, func())) (image.Image, error) {
	var w *unison.Window
	var focus func()
	var err error
	screen.Do(func() {
		ui.Theme.SetThemeID(theme)
		ui.SetForm(col.form)
		ui.SetLook(col.look)
		if w, err = unison.NewWindow(col.title); err != nil {
			return
		}
		var shown unison.Paneler
		shown, focus = row(ui)
		content := w.Content()
		content.SetLayout(&unison.FlexLayout{Columns: 1, VSpacing: float32(ui.Interface.SpaceLoose())})
		content.SetBorder(kvitui.Padding(ui, kvitui.SizeViewMargin))
		if titled {
			title := kvitui.NewLabel(ui, col.title)
			title.Role = kvitui.RoleStrong
			content.AddChild(title)
		}
		content.AddChild(shown)
		_, pref, _ := content.Sizes(geom.Size{})
		// Whole pixels, as a window on a screen has.
		w.SetContentRect(geom.NewRect(0, 0, float32(math.Ceil(float64(pref.Width))), float32(math.Ceil(float64(pref.Height)))))
		w.ToFront()
		w.MarkForRedraw()
	})
	if err != nil {
		return nil, err
	}
	screen.Sync()
	screen.Do(focus)
	screen.Sync()
	img := screen.CaptureWindow(w)
	screen.Do(w.Dispose)
	return img, nil
}

// joinCells puts the cells together, rows down and columns across, each
// column as wide as its widest cell and each row as tall as its tallest, on
// the window's ground.
func joinCells(cells [][]image.Image, ground unison.Color) image.Image {
	var widths, heights []int
	for i, row := range cells {
		heights = append(heights, 0)
		for j, c := range row {
			if j >= len(widths) {
				widths = append(widths, 0)
			}
			widths[j] = max(widths[j], c.Bounds().Dx())
			heights[i] = max(heights[i], c.Bounds().Dy())
		}
	}
	total := func(v []int) int {
		n := 0
		for _, x := range v {
			n += x
		}
		return n
	}
	out := image.NewNRGBA(image.Rect(0, 0, total(widths), total(heights)))
	draw.Draw(out, out.Bounds(), image.NewUniform(ground), image.Point{}, draw.Src)
	top := 0
	for i, row := range cells {
		left := 0
		for j, c := range row {
			at := image.Pt(left, top)
			draw.Draw(out, c.Bounds().Sub(c.Bounds().Min).Add(at), c, c.Bounds().Min, draw.Src)
			left += widths[j]
		}
		top += heights[i]
	}
	return out
}
