# kvit-ui

A Go library of 101 components for desktop apps on Windows, Linux and macOS.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/gallery/pictures/dark-sample.png">
  <img src="docs/gallery/pictures/light-sample.png" alt="A sample accounts app: menu bar, sidebar, figures, charts and a table of transactions">
</picture>

Everything in this window is a kvit-ui component, from the menu bar to the
charts. It is a sample with made-up figures, and its code is in
[sample.go](cmd/kvit-ui-gallery/sample.go).

**[See pictures of all 101 components](docs/gallery/README.md)**

## Features

- **No C compiler.** cgo is off, so any computer can build your app for Windows,
  Linux and macOS. On Linux, for example, `GOOS=windows go build` makes the
  Windows version.
- **Each system's conventions.** The same code uses Windows' button order,
  shortcuts and access keys on Windows and Linux, and the Mac's on a Mac.
- **Four themes.** Light, dark, sepia and high contrast.
- **One size setting.** It goes from 10 to 24 px, and text, controls and spacing
  all follow it while the app runs.
- **List changes.** Wrap a list in [Transition](docs/gallery/README.md#transition)
  to show a row moving into a card or a card fading when you dismiss it.
  With reduced motion, the new list appears at once.
- **Screen readers.** Every control has a role and a name for Windows' UI
  Automation, VoiceOver on a Mac and Orca on Linux.
- **Emoji and right-to-left text.** Both work, and letters are kerned.
- **Checks for your own screens.** A test package finds unclear button names,
  clashing shortcuts and similar mistakes.

kvit-ui is built on the [unison](https://github.com/richardwilkes/unison)
toolkit. [Kvit Notes](https://github.com/kvit-s/kvit-notes) is an app made with
it.

## Themes

| Light | Dark |
|---|---|
| ![The sample app in the light theme](docs/gallery/pictures/light-sample.png) | ![The sample app in the dark theme](docs/gallery/pictures/dark-sample.png) |
| **Sepia** | **High contrast** |
| ![The sample app in the sepia theme](docs/gallery/pictures/sepia-sample.png) | ![The sample app in the high contrast theme](docs/gallery/pictures/highContrast-sample.png) |

## Components

| Group | Examples |
|---|---|
| [Windows and navigation](docs/gallery/README.md#windows-and-navigation) | Window, sidebar, tabs, breadcrumb, status bar |
| [Layout](docs/gallery/README.md#layout) | Split view, side pane, card, scrolling area |
| [Buttons, menus and commands](docs/gallery/README.md#buttons-menus-and-commands) | Button, split button, menu, menu bar, toolbar, undo |
| [Fields and choices](docs/gallery/README.md#fields-and-choices) | Text, number and money fields, drop-down list, switch, slider |
| [Tables and lists](docs/gallery/README.md#tables-and-lists) | Table, tree, timeline, empty page |
| [Charts and figures](docs/gallery/README.md#charts-and-figures) | Line chart, cash flow, budget gauge, figure with its history |
| [Text, symbols and labels](docs/gallery/README.md#text-symbols-and-labels) | Text, icon, link, chip, tag, badge |
| [Messages, help and progress](docs/gallery/README.md#messages-help-and-progress) | Dialog, toast, tooltip, progress bar, guided tour |

To try them yourself, run the gallery app. It shows each component beside the
code that draws it, and you can switch the theme and the size as you look. Add
`--sample` to open the window at the top of this page.

```sh
go run github.com/kvit-s/kvit-ui/cmd/kvit-ui-gallery@latest
```

You need Go 1.27, which older versions of Go download by themselves. Windows and
macOS need nothing else. Linux needs X11 or XWayland, and `libGL.so.1`.

## Windows and macOS looks

Components have kvit-ui's own look unless you ask for the system's:

```go
ui.SetLook(kvitui.SystemLook())
```

`kvitui.NewLookSetting(ui)` makes a settings row that lets people choose between
the two on Windows and macOS. Their choice is saved, and the app uses it instead
of yours from then on.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/gallery/pictures/dark-looks.png">
  <img src="docs/gallery/pictures/light-looks.png" alt="The same dialog, buttons, lists and switches in kvit-ui's own look, the Windows look and the macOS look">
</picture>

The dialog's buttons change order on a Mac in either look. So far buttons,
fields, drop-down lists, segmented controls, switches, check boxes, radio
buttons, sliders, steppers, progress bars, progress rings, menus, menu bars,
tooltips, popovers, hover cards, lists, tables, trees, sidebars, tabs, toolbars,
buttons with only a symbol, headers, status bars, breadcrumbs, scroll bars,
dialogs, toasts, notices and cards have a system look, and in the light and dark
themes so do the window's backgrounds. Dialogs, menus, switches and the rest open
and move as the system's do, unless reduced motion is on. The other components, such as chips,
badges and charts, keep kvit-ui's shapes, in the system's font and accent colour.

## A first program

```sh
mkdir hello && cd hello
go mod init hello
go get github.com/kvit-s/kvit-ui@latest
```

Save this as `main.go`:

```go
package main

import (
	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/richardwilkes/unison"
)

func main() {
	ui, err := kvitui.New(kvitui.Options{})
	if err != nil {
		panic(err)
	}
	unison.Start(unison.StartupFinishedCallback(func() {
		w, _ := kvitui.NewWindow(ui, "Hello")
		greeting := kvitui.NewLabel(ui, "No greeting yet.")
		hello := kvitui.NewButton(ui, "Show greeting")
		hello.Form = kvitui.ButtonPrimary
		hello.OnClick = func() { greeting.SetText("Hello from kvit-ui.") }
		content := kvitui.Column(ui, kvitui.SizeSpace, greeting, kvitui.Left(hello))
		w.SetBody(kvitui.NewRegion(ui, content))
		w.ToFront()
	}))
}
```

Then run it:

```sh
go mod tidy
go run .
```

Run `go get` before `go mod tidy`. Otherwise Go picks the newest unison, which
kvit-ui may not work with yet.

The [component catalogue](agent/skills/kvit-ui/catalog.md) has the fields and
working samples of every component.

## Checks for your screens

The `uitest` package opens a screen in an ordinary Go test, with no display, and
checks it against rules taken from Apple's and Microsoft's interface guidelines:

```go
func TestFileScreen(t *testing.T) {
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		return kvitui.NewButton(ui, "Delete the file")
	})
	s.CheckLabels()
}
```

This test fails on "the". A button's name leaves out such words, so it should be
"Delete file":

```
WRD-3 (Windows form): button "Delete the file": an article or possessive in a command's words
WRD-3 (macOS form): button "Delete the File": an article or possessive in a command's words
```

It checks the rules a program can check. All 199 of them are in
[docs/ui-guidelines/rules.md](docs/ui-guidelines/rules.md).

## Showing HTML

kvit-ui has no HTML viewer, and neither has unison. When your app has to show
HTML, such as an email, use
[onerender](https://github.com/recursive-ai-oss/onerender-go). It lays out HTML
and stylesheets in Go, without cgo, and returns a list of rectangles, borders,
pictures and positioned letters for your app to draw. It doesn't run scripts or
download anything.

We compared version 1.6.0 with Chromium on nine emails, on Linux, and all nine
came out close to Chromium's with the style rule below.

```sh
go get recursiveai.org/go/onerender@v1.6.0
```

```go
// Browsers don't centre the text of a table inside a centred part.
const tableRule = `<style>:where(center, [align=center]) :where(table) { text-align: start }</style>`

func loadPage(source string, width, height, scale float64) (*onerender.Page, error) {
	doc, err := onehtml.Parse(strings.NewReader(source + tableRule))
	if err != nil {
		return nil, err
	}
	page := onerender.NewPage(onerender.Options{
		Width: width, Height: height, DevicePixelRatio: scale,
		Fonts: onerender.NewFonts(defaultfonts.Package()),
		// Called for each picture and stylesheet that the HTML links to.
		Resources: func(address string) ([]byte, bool) { return nil, false },
	})
	if err := page.LoadDocument(doc); err != nil {
		return nil, err
	}
	page.Layout()
	return page, nil
}
```

`onehtml` is `recursiveai.org/go/onehtml`, and `defaultfonts` is in onerender.
`page.Paint` then fills the list to draw. Your app has to do the rest:

- **Draw the list** on unison's canvas. The nine emails needed only filled
  rectangles, borders, shadows, pictures, clipping and letters.
- **Pass on the mouse and keyboard,** and handle scrolling. The page finds what
  is under the pointer (`HitTest`), selects and copies text, and searches it.
- **Block remote pictures** in emails until the reader allows them, since they
  tell the sender that the email was opened. The function above blocks them all.
- **Connect the installed fonts** with `Fonts.SetSystemFonts`. onerender's own
  fonts have no Chinese characters and no colour emoji.
- **Tell screen readers** what the page says. onerender's `accessibility` package
  lists the text of a page and where it is, but doesn't pass it to the system.

onerender is new: its public repository dates from December 2026. Stay on one
version, and keep the code that uses it in a package of its own, so that you can
replace it. It adds up to about 19 MB to a program, and its own fonts, which the
example uses, about 7 MB more.

## Status

kvit-ui is new and still changing.

- **It has not been tried on a Mac.** The macOS version compiles, and the
  pictures of it here were drawn on Linux.
- **Names and behaviour change without notice.** There is no tagged version, so
  `@latest` is the newest commit. To stay on one commit, use
  `go get github.com/kvit-s/kvit-ui@<commit>`.
- **It needs one exact version of unison,** the one in its `go.mod`. Do not
  upgrade unison separately.

## kvit-ui and unison

unison opens the windows, reads the keyboard and mouse, draws, and talks to
screen readers. kvit-ui uses it unchanged and adds its own components, themes,
text layout and keyboard handling.
[docs/unison-overlap.md](docs/unison-overlap.md) compares the two libraries'
components one by one.

## Licence

kvit-ui is under the [Mozilla Public License 2.0](LICENSE). It includes:

- the Phosphor icon font, under the [MIT licence](kvitui/icons/Phosphor-LICENSE.txt),
  with a few symbols added;
- the shape of one Heroicons symbol, under the
  [MIT licence](kvitui/icons/Heroicons-LICENSE.txt);
- a copy of go-text's `fontscan` package, in `kvitui/text/internal/fontscan/`, under
  the Unlicense or BSD-3-Clause.
