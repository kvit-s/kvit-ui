# kvit-ui

kvit-ui: the component library and design values the Kvit desktop apps draw
with, built on the unison toolkit.

It builds with cgo off and cross-compiles to Windows, macOS and Linux.
Building needs Go 1.27; with an older Go installed, the `toolchain` line in
`go.mod` makes Go fetch 1.27 by itself.

```sh
./build.sh --test        # build, check formatting, vet, run the headless tests
./build.sh --win         # start the gallery on the Windows desktop (from WSL)
./build.sh --help        # every option
```

**What it holds:** four themes (light, dark, sepia and high contrast), an
interface size from 10 to 24 px that every size and spacing follows, and
document typography; settings shared across the apps; the Phosphor icons,
named by what they mean; a text package that shapes text (kerning, emoji
sequences, other scripts); the desktop's tray icon, notifications and file
dialog; the pages an app serves to the owner's iPhone over Tailscale
(`phone`, `docs/phone-pages.md`); and the components, from labels and buttons to tables, charts, menus,
trees and split views. Kvit Notes, Kvit Works, Kvit Cash, Kvit Hub and the
kvit-term terminal are built on it.

Each app follows the conventions of the system it runs on, where Apple's and
Microsoft's guidelines differ: Windows' on Windows and Linux, the Mac's on a
Mac. Commands are made once and shown on the menu bar, toolbars, buttons and
keys alike; dialogs, labels, shortcuts and access keys take each system's
form. `docs/ui-guidelines/` holds the rules, and `uitest` checks a screen
and an app against them.

The gallery (`cmd/kvit-ui-gallery`) shows every component with its states in
each theme and interface size, in either system's form, and
`agent/skills/kvit-ui/catalog.md` describes each one with a working code
sample.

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

**Licence:** MPL-2.0.
