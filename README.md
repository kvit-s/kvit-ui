# kvit-ui

kvit-ui is a Go library for desktop applications: 94 interface components,
from labels and buttons to tables, charts, menus and split views, drawn in
four colour themes (light, dark, sepia and high contrast) and at an
interface size from 10 to 24 px that every size and spacing follows. It is
built on the [unison](https://github.com/richardwilkes/unison) toolkit and
lays out its own text, with kerning, emoji sequences and right-to-left
scripts. Four things set it apart:

- **It builds with cgo off.** Nothing needs a C compiler, so
  `GOOS=windows go build` and `GOOS=darwin go build` work from any system.
- **One codebase follows each system's ways.** The same program follows
  Microsoft's conventions on Windows and Linux and Apple's on a Mac: the
  order of a dialog's buttons, title case on the Mac, Ctrl or Cmd and the
  standard shortcuts, where Settings and Quit go, underlined access keys on
  Windows, and the Mac's own menu bar. A command is written once and shows
  up on the menu bar, a toolbar, a button and its keys alike.
- **Screen readers can read it.** Every control gives a screen reader a
  role and a name, and unison hands them to UI Automation on Windows,
  NSAccessibility (VoiceOver) on the Mac and AT-SPI2 (Orca) on Linux.
- **`uitest` checks an app's screens in the app's own tests.** It opens a
  screen without a display, reads it as a screen reader would, and fails
  the test where the app's wording, buttons or keys break one of the 199
  rules in `docs/ui-guidelines/rules.md`, which merge Apple's and
  Microsoft's interface guidelines. Some of what it reports:

  ```
  WRD-3 (Windows form): button "Delete the file": an article or possessive in a command's words
  CTL-8 (macOS form): button "Archive": disabled without an explanation saying why
  KEY-5: Windows Ctrl+Shift+J: one key for erase and export
  KEY-2: command "Copy": a standard command made by hand; give it its Std so it has the standard name and keys
  ```

kvit-ui was written for the Kvit desktop apps (Kvit Notes, Kvit Works, Kvit
Cash and Kvit Hub), which are built on it.

## The gallery

```sh
go run github.com/kvit-s/kvit-ui/cmd/kvit-ui-gallery@latest
```

This opens a window with every component in its states, each beside the
code that draws it. The View menu switches the theme, the interface size,
whose conventions to follow and how the controls are drawn.

It needs Go 1.27; an older `go` downloads 1.27 by itself unless
`GOTOOLCHAIN` says otherwise. On Linux it needs X11 or XWayland and
`libGL.so.1`, as unison does; Windows and macOS need nothing installed.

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
	kvitui "github.com/kvit-s/kvit-ui"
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
		w.SetBody(kvitui.NewRegion(ui, kvitui.Column(ui, kvitui.SizeSpace, greeting, kvitui.Left(hello))))
		w.ToFront()
	}))
}
```

```sh
go mod tidy
go run .
```

Run `go get` before `go mod tidy`, so that unison starts at the version
kvit-ui is built against rather than the newest one, which kvit-ui may not
compile with yet. Every component is listed, with a working sample, in
`agent/skills/kvit-ui/catalog.md`.

## What is missing

- **It has never run on a Mac.** The macOS builds compile, and tests draw
  the Mac's conventions on Linux, but no kvit-ui program has been started
  on a Mac. The parts that call macOS itself (the menu bar, the tray icon
  and notifications, the file dialog, the unsaved-changes dot in the close
  button, the desktop's accent colour) have only been compiled.
- **Each system's look is only begun.** Components draw in kvit-ui's own
  look unless the app calls `ui.SetLook(kvitui.SystemLook())`. Then all
  text is in the system's font and type sizes, but only the button, the
  text fields, the switch, the check box, the radio button, the select,
  the segmented control and the menu, split and choice buttons are drawn
  as Windows 11 or macOS draw theirs; the other components keep kvit-ui's
  own look. The Mac look's sizes and colours have not been compared with
  a Mac's (`docs/system-look-plan.md`).
- **There is no tagged version.** `@latest` is the newest commit on `main`.
  To stay on one, require it by commit:
  `go get github.com/kvit-s/kvit-ui@<commit>`.
- **The interface still changes.** Names, fields and behaviour change from
  one commit to the next without notice. kvit-ui also requires one exact
  version of unison (in `go.mod`), itself a 0.x series, so an app should
  not move unison past the version kvit-ui names.

## Why it is a library of its own

The Kvit apps are meant to look and behave as one product, so the themes,
sizes, settings, icons and components they share are in one library that
each app takes from GitHub.

unison provides the engine: windows, drawing, layout, keyboard and mouse
input, and the connection to screen readers on each system. kvit-ui uses
all of it and leaves unison unmodified. Of unison's ready-made widgets it
uses the text field, the scroll bars and scrolling areas, the window, and
the system menus on macOS. It draws its other components itself, because
unison's widgets:

- draw text one character at a time, without kerning, emoji sequences or
  right-to-left text;
- have no access keys;
- answer fewer keys than the Windows and Mac conventions expect: a button
  answers Space only, and each radio button is a Tab stop of its own;
- keep the margins and other sizes they were built with, where kvit-ui's
  follow the interface size while the app runs.

`docs/unison-overlap.md` compares each component with unison's nearest
widget.

kvit-ui is not a fork of unison. Making unison's widgets behave as kvit-ui's
do means replacing their drawing, keys and screen-reader descriptions, which
in a fork is the same code inside a copy of unison that has to take in each
new unison release by hand. Improvements that would help any unison program,
such as shaped text and access keys, belong in unison itself, whose README
welcomes pull requests with fixes or features.

### History

kvit-ui began on 2026-08-27 as a Qt and QML library, because four Qt desktop
apps were meant to look like one product and did not. On 2026-09-26 it was
rewritten in Go on unison, rebuilding the Qt library's components, and the
Go version replaced the Qt one.

## Licence

Mozilla Public License 2.0 (`LICENSE`). The Phosphor icon font in `icons/`
is under the MIT licence (`icons/Phosphor-LICENSE.txt`), with Kvit's own
symbols added to it by `tools/icon-font`; the inbox among them takes its
shape from Heroicons' `inbox-arrow-down`, also under the MIT licence
(`icons/Heroicons-LICENSE.txt`). The copy of go-text's `fontscan` package
in `text/internal/fontscan/` is under go-text's Unlicense or BSD-3-Clause.
