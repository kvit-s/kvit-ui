# kvit-ui

A Go component library for desktop apps on Windows, Linux and macOS: windows,
menus, forms, tables, charts and more.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/gallery/pictures/dark-sample.png">
  <img src="docs/gallery/pictures/light-sample.png" alt="A sample accounts app: menu bar, sidebar, figures, charts and a table of transactions">
</picture>

Everything in this window is a kvit-ui component, from the menu bar to the
charts. It is a sample with made-up figures, and its code is in
[sample.go](cmd/kvit-ui-gallery/sample.go).

**[See pictures of every component](docs/gallery/README.md)**

## Features

- **No C compiler.** cgo is off, so any computer can build your app for Windows,
  Linux and macOS. On Linux, for example, `GOOS=windows go build` builds the
  Windows version.
- **Each system's conventions.** The same code uses Windows' button order,
  shortcuts and access keys on Windows and Linux, and the Mac's on a Mac.
- **Four themes.** Light, dark, sepia and high contrast.
- **One size setting.** It goes from 10 to 24 px, and text, controls and spacing
  all follow it while the app runs.
- **List changes.** [Transition](docs/gallery/README.md#transition) shows the user
  where the items of a list went when you change it, such as a row that becomes a
  card. When reduced motion is on, the new list appears at once.
- **Screen readers.** The controls describe themselves to Windows' UI
  Automation, VoiceOver on a Mac and Orca on Linux. A test finds the controls you
  left unnamed.
- **Emoji and right-to-left text.** Both work, and letters are kerned, except in
  text the user types into a field, which is drawn by unison.
- **Checks for your own screens.** A test package finds unclear button names,
  clashing shortcuts and similar mistakes.

kvit-ui is built on the [unison](https://github.com/richardwilkes/unison)
toolkit. [Kvit Notes](https://github.com/kvit-s/kvit-notes) is an app built with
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

You can try them yourself in the gallery app. It shows each component next to the
code that draws it, and you can change the theme and the size as you go. Add
`--sample` to open the window at the top of this page.

```sh
go run github.com/kvit-s/kvit-ui/cmd/kvit-ui-gallery@latest
```

You need Go 1.27.3 or later, which Go 1.21 and later download for you. Windows
(10 or later) and macOS don't need anything else. Linux needs X11 or XWayland,
`libX11.so.6` and `libGL.so.1`.

## Windows and macOS looks

Components have kvit-ui's own look unless you ask for the system's:

```go
ui.SetLook(kvitui.SystemLook())
```

`kvitui.NewLookSetting(ui)` makes a settings row where people on Windows and macOS
can choose between the two. Your app then uses their choice instead of yours. It
is saved in the settings file, if the app has one (`Options.SettingsPath`).

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/gallery/pictures/dark-looks.png">
  <img src="docs/gallery/pictures/light-looks.png" alt="The same dialog, buttons, lists and switches in kvit-ui's own look, the Windows look and the macOS look">
</picture>

The dialog's buttons change order on a Mac in either look. Most controls have a
system look, as do dialogs, menus, lists, tables, sidebars and toolbars. So do
the window's backgrounds in the light and dark themes. Unless reduced motion is
on, dialogs, menus and switches also move like the system's. The other
components, such as chips, badges and charts, keep kvit-ui's shapes but use the
system's font and accent colour.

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
	ui, err := kvitui.New(kvitui.Options{SettingsPath: kvitui.DefaultSettingsPath("Hello")})
	if err != nil {
		panic(err)
	}
	unison.Start(unison.StartupFinishedCallback(func() {
		w, err := kvitui.NewWindow(ui, "Hello")
		if err != nil {
			panic(err)
		}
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
checks it against rules from Apple's and Microsoft's interface guidelines:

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

It checks the rules a program can check. All 200 rules are in
[docs/ui-guidelines/rules.md](docs/ui-guidelines/rules.md).

## Showing HTML

kvit-ui has no HTML viewer, and unison doesn't have one either. If your app needs
to show HTML, such as an email, use
[onerender](https://github.com/recursive-ai-oss/onerender-go). It's a Go library
that lays out the HTML for your app to draw. [docs/showing-html.md](docs/showing-html.md)
has an example, along with what your app has to do.

## Status

kvit-ui is new and still changing.

- **It hasn't been tried on a Mac.** The macOS version compiles, but the pictures
  of it here were drawn on Linux.
- **Names and behaviour change without notice.** There is no tagged version, so
  `@latest` is the most recent commit. If you want to stay on one commit, use
  `go get github.com/kvit-s/kvit-ui@<commit>`.
- **It needs one exact version of unison,** the one in its `go.mod`. Don't
  upgrade unison separately.

## kvit-ui and unison

unison opens the windows, reads the keyboard and mouse, draws, and talks to
screen readers. kvit-ui uses it unchanged and adds its own components, themes,
text layout and keyboard handling.

## Licence

kvit-ui is under the [Mozilla Public License 2.0](LICENSE). It includes:

- the Phosphor icon font, under the [MIT licence](kvitui/icons/Phosphor-LICENSE.txt),
  with one symbol added;
- the shape of one Heroicons symbol, under the
  [MIT licence](kvitui/icons/Heroicons-LICENSE.txt);
- a copy of go-text's `fontscan` package, in `kvitui/text/internal/fontscan/`, under
  the Unlicense or BSD-3-Clause.
