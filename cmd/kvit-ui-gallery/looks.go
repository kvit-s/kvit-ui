package main

// The pictures comparing the looks: for each theme, one picture with the
// type roles and the components that have a system look drawn in Kvit's own
// look, Windows' look and the Mac's, side by side, each row of controls with
// one control holding the keyboard focus. A look is the UI's, not a panel's, so each part of the picture is
// drawn in a window of its own and the parts are put together here.

import (
	"fmt"
	"image"
	"image/draw"
	"math"
	"os"
	"path/filepath"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/platform"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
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

// lookRows are the rows of a comparison picture, the type roles and then one
// per component: what the row shows, built afresh in each look, and what
// gives a control in it the keyboard focus.
var lookRows = []func(ui *kvitui.UI) (unison.Paneler, func()){
	lookType, lookButtons, lookFields, lookFieldFamily, lookChoices, lookSwitches, lookChecks, lookRadios,
}

// lookChoices is the controls that choose among options or open a menu: a
// select and a disabled one, a segmented control, a menu button, a split
// button, a primary split button and a choice button.
func lookChoices(ui *kvitui.UI) (unison.Paneler, func()) {
	currency := kvitui.NewSelect(ui, "Currency",
		kvitui.Option{Value: "gbp", Label: "Pound sterling"}, kvitui.Option{Value: "eur", Label: "Euro"})
	locked := kvitui.NewSelect(ui, "Account", kvitui.Option{Value: "main", Label: "Main account"})
	locked.SetEnabled(false)
	period := kvitui.NewSegmented(ui, "Period",
		kvitui.Option{Value: "week", Label: "Week"}, kvitui.Option{Value: "month", Label: "Month"},
		kvitui.Option{Value: "year", Label: "Year"})
	period.Current = "month"
	run := func() {}
	sort := kvitui.NewMenuButton(ui, "Sort",
		kvitui.MenuItem{Text: "By date", OnSelect: run}, kvitui.MenuItem{Text: "By payee", OnSelect: run},
		kvitui.MenuItem{Text: "By amount", OnSelect: run})
	export := kvitui.NewSplitButton(ui, &kvitui.Command{Name: "Export as CSV", Run: run},
		&kvitui.Command{Name: "Export as PDF", Run: run})
	imports := kvitui.NewSplitButton(ui, &kvitui.Command{Name: "Import", Run: run},
		&kvitui.Command{Name: "Import from file", Run: run})
	imports.Form = kvitui.ButtonPrimary
	measure := kvitui.NewChoiceButton(ui, "Measure", "How many",
		kvitui.Option{Value: "all", Label: "All"}, kvitui.Option{Value: "10", Label: "10"})
	return kvitui.Column(ui, kvitui.SizeSpaceLoose,
		kvitui.Width(ui, kvitui.Px(220), currency), kvitui.Width(ui, kvitui.Px(220), locked), kvitui.Left(period),
		kvitui.Row(ui, kvitui.SizeSpace, sort, export),
		kvitui.Row(ui, kvitui.SizeSpace, imports, measure)), currency.Focus
}

// lookType is the seven type roles, each naming the system's text style it
// is drawn in.
func lookType(ui *kvitui.UI) (unison.Paneler, func()) {
	role := func(r kvitui.TypeRole, words string) *kvitui.Label {
		l := kvitui.NewLabel(ui, words)
		l.Role = r
		return l
	}
	return kvitui.Column(ui, kvitui.SizeSpaceSnug,
		role(kvitui.RoleDisplay, "Display: a page title"),
		role(kvitui.RoleHeadline, "Headline: a pane title"),
		role(kvitui.RoleTitle, "Title: a section heading"),
		role(kvitui.RoleStrong, "Strong: a name"),
		role(kvitui.RoleBody, "Body: row text and prose"),
		role(kvitui.RoleSmall, "Small: chip labels and sub-lines"),
		role(kvitui.RoleCaption, "Caption: kind tags and counts")), func() {}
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

// lookFieldFamily is the fields built on the text field: two search fields,
// one filtering, a number, an amount of money and a text area.
func lookFieldFamily(ui *kvitui.UI) (unison.Paneler, func()) {
	payees := kvitui.NewSearchField(ui)
	payees.Label = "Filter payees"
	accounts := kvitui.NewSearchField(ui)
	accounts.Label = "Filter accounts"
	accounts.SetText("savings")
	copies := kvitui.NewNumberField(ui)
	copies.Label = "Copies"
	copies.SetText("12")
	amount := kvitui.NewMoneyField(ui, "GBP", 2)
	amount.Label = "Amount"
	amount.SetText("1250.00")
	note := kvitui.NewTextArea(ui)
	note.Label = "Note"
	note.SetText("Paid in two parts: the deposit in March,\nthe rest on delivery.")
	return kvitui.Width(ui, kvitui.Px(220), kvitui.Column(ui, kvitui.SizeSpaceLoose,
		payees, accounts, copies, amount, kvitui.Height(ui, kvitui.Px(72), note))), accounts.Focus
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
	// An option of small scope, which the macOS form draws as a check box.
	menuBar := kvitui.NewSwitch(ui, "Show in the menu bar")
	menuBar.SmallScope, menuBar.Checked = true, true
	return kvitui.Column(ui, kvitui.SizeSpaceNear,
		kvitui.Left(follow), kvitui.Left(motion), kvitui.Left(cellular), kvitui.Left(on), kvitui.Left(menuBar)), follow.Focus
}

func lookChecks(ui *kvitui.UI) (unison.Paneler, func()) {
	archived := kvitui.NewCheck(ui, "Include archived")
	drafts := kvitui.NewCheck(ui, "Include drafts")
	drafts.Checked = true
	some := kvitui.NewCheck(ui, "Some of these")
	some.Partial = true
	unavailable := kvitui.NewCheck(ui, "Not available")
	unavailable.SetEnabled(false)
	locked := kvitui.NewCheck(ui, "Always included")
	locked.Checked = true
	locked.SetEnabled(false)
	return kvitui.Column(ui, kvitui.SizeSpaceNear, kvitui.Left(archived), kvitui.Left(drafts), kvitui.Left(some),
		kvitui.Left(unavailable), kvitui.Left(locked)), drafts.Focus
}

func lookRadios(ui *kvitui.UI) (unison.Paneler, func()) {
	appearance := kvitui.NewRadioGroup(ui, "Appearance",
		kvitui.RadioOption{Value: "system", Label: "Follow the system", Detail: "Light or dark as the desktop is."},
		kvitui.RadioOption{Value: "light", Label: "Always light"},
		kvitui.RadioOption{Value: "dark", Label: "Always dark"},
		kvitui.RadioOption{Value: "sepia", Label: "Sepia, not offered here"})
	appearance.Current = "system"
	options := appearance.AsPanel().Children()
	options[3].SetEnabled(false)
	// The chosen option is the group's stop in the tab order.
	focus := func() { options[0].Self.(interface{ Focus() }).Focus() }
	return kvitui.Width(ui, kvitui.Px(260), appearance), focus
}

// lookPictureName names the comparison picture of a theme.
func lookPictureName(theme string) string { return fmt.Sprintf("looks-%s.png", theme) }

// writeLooks draws the comparison pictures headlessly, one per theme at the
// default interface size, into dir. The system looks are in the system's
// default blue, so the pictures are the same on every machine, unless
// desktopAccent asks for the accent colour the desktop is set to. It
// returns the files written.
func writeLooks(dir string, desktopAccent bool) ([]string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	ui, err := kvitui.New(kvitui.Options{IgnoreDesktop: true})
	if err != nil {
		return nil, err
	}
	if desktopAccent {
		ui.Appearance.SetAccent(platform.NewAppearance().Accent())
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
		img, err := lookPicture(screen, ui, theme, lookRows)
		if err != nil {
			return written, err
		}
		name := lookPictureName(theme)
		if err := savePNG(filepath.Join(dir, name), img); err != nil {
			return written, err
		}
		written = append(written, name)
	}
	for _, e := range screen.Errors() {
		return written, e
	}
	return written, nil
}

// lookPicture draws rows in each look, side by side, in a theme.
func lookPicture(screen *unison.HeadlessScreen, ui *kvitui.UI, theme string, rows []func(ui *kvitui.UI) (unison.Paneler, func())) (image.Image, error) {
	cells := make([][]image.Image, len(rows))
	var ground unison.Color
	for _, col := range lookColumns {
		for i, row := range rows {
			img, err := lookCell(screen, ui, theme, col, i == 0, row)
			if err != nil {
				return nil, err
			}
			cells[i] = append(cells[i], img)
		}
		screen.Do(func() { ground = kvitui.Color(ui.Theme.Tokens().WindowBackground) })
	}
	return joinCells(cells, ground), nil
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
	// The window gives its first control the focus when it opens, which
	// shows no ring, and asking a control that already has the focus for it
	// changes nothing; so the focus is taken away first, and the row's
	// control asks for it.
	screen.Do(func() {
		w.SetFocus(nil)
		focus()
	})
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
