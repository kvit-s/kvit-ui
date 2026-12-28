# kvit-ui

This repository is kvit-ui, the component library and design values that every
Kvit desktop app draws with. It is built on the unison toolkit
(`github.com/richardwilkes/unison`).

## What is where

The library's source is in `kvitui/`: the components are its Go files, and the
packages they use are its subfolders. GitHub lists every file of the root folder
above the README and its pictures, so nothing goes into the root that could go
into a folder. Files of the library are named from `kvitui/` in this document,
so `form.go` is `kvitui/form.go`.

| Folder | What it holds |
|---|---|
| `kvitui/palette` | Colours and the colour science the design values are checked with: OKLab/OKLCH, perceptual distance, colour-vision simulation, WCAG contrast, chart-ramp rules |
| `kvitui/tokens` | `Theme` (four colour tables, overrides, reduced motion, following the desktop), `Interface` (everything derived from the 10–24 px interface size), `Typography` (document text). `tables_gen.go` holds the four colour tables and is edited by hand, and `look.go` the system looks' sizes and colours and the grounds and the accent they put in place of the theme's, also by hand, as is `motion.go`, how long they take to move things and along which curves |
| `kvitui/settings` | The settings file (`ui.json`) |
| `kvitui/platform` | What the desktop says about dark mode, high contrast and reduced motion, its accent colour (`accent.go`: the registry's `AccentPalette` on Windows, AppKit's control accent colour on macOS, compiled but not yet run on a Mac), and about the keyboard (the Mac's full keyboard access, Windows' "Underline access keys"; `keyboard.go`); the dot in a macOS window's close button for unsaved changes (`document.go`, compiled but not yet run on a Mac); the tray icon, its menu and notifications (`tray.go`, with a backend per system: Shell_NotifyIcon on Windows, StatusNotifierItem and dbusmenu over D-Bus on Linux, NSStatusItem and UNUserNotificationCenter on macOS through purego, compiled but not yet run on a Mac; a notification with `Urgent` set has a sound and stays on the screen, which on Windows takes a toast of the app's own instead of the icon's balloon: `toast_windows.go`); the file dialog with a title and named filters, which unison's `OpenDialog` cannot be given (`filedialog.go`: IFileOpenDialog on Windows, zenity or kdialog on Linux, NSOpenPanel on macOS, compiled but not yet run on a Mac); how long the PC has had no keyboard or mouse input (`idle.go`, Windows only) |
| `kvitui/icons` | The embedded Phosphor font and its names. `catalog_gen.go` holds the glyph and meaning tables and is edited by hand. Kvit's own symbols, for what Phosphor does not draw (so far the inbox), are drawn on Phosphor's grid in `tools/icon-font/symbols.go` and added to the end of `Phosphor.ttf` from U+F800 by that tool |
| `kvitui/text` | Font discovery and fallback, shaping, line breaking, caret and hit testing, drawing through unison's canvas, and room kept in a line for something the caller draws over the text, such as a typeset formula (`Style.Box`, placed with `CaretAt` and `Layout.LineBaseline`); `RecordLines` tells a test each line of text drawn and where, which `uitest`'s word table uses |
| `kvitui` | `UI`, which ties the above together and applies the theme to unison (one made with `Options.Detached`, for drawing pages off the screen, never writes unison's shared colours and lays out no window; `Options.Fonts` gives it another interface's fonts); the platform form (`form.go`: the Windows form, also Linux's, or the macOS form); the look (`look.go`: Kvit's own, the default, or Windows' or the Mac's, as the app sets it or as the reader chooses in its settings with the row in `looksetting.go`: in a system look all text is in the system's font and type ramp, and so far the button, the text field and the fields built on it, the switch, the check box, the radio button, the select, the segmented control, the menu, split and choice buttons, the slider, the stepper, the progress bar, the progress ring, the menu, the menu bar, the tooltip, the popover, the hover card, the rows of lists, tables, trees and the sidebar, the tab, the symbol button, the toolbar, the header, the status bar, the breadcrumb, the settings window's panes, the scroll bar, the dialog, the toast, the notice, the card and the parts of a window are drawn as the system draws them, on the system's grounds, and what neither system has keeps Kvit's shape in the system's accent; `docs/system-look-plan.md`); commands, their shortcuts and the window's shortcut registry (`command.go`, `shortcut.go`, `commandkeys.go`); access keys (`accesskey.go`); and the components, one file each (`label.go`, `sidebar.go`, `menubar.go`, …) |
| `kvitui/phone` | An app's pages for a paired iPhone, served over Tailscale (`docs/phone-pages.md`): the pairing file and codes, the gate (`ServeHTTP`), Tailscale's state and set-up, the layout with its bar, tabs and notices (`Render`), the shared stylesheet, script and service worker (`static/`), the manifest and home-screen icon, live updates (`Events`), pictures from the phone, notifications (`Notify`, with Web Push in `phone/webpush`), and `phone/phonetest` for an app's tests and pictures at an iPhone's size. It draws nothing with unison |
| `kvitui/uitest` | Headless test helpers for the library and the applications: a Kvit window in a chosen theme, interface size and form (`Open`), or a Session over an app's own window (`Attach`), a screen reader's view of it, the check that every control is announced and has a role and a name (`CheckNamed`), the interface rules of `docs/ui-guidelines` read from one screen (`Labels`, `Session.CheckLabels`) and from every screen of an app (`Collect`, `CheckApp`), what a reader cannot reach with the window at its smallest size (`Reach`, `Session.CheckReach`), whether an action changes anything a reader can see or hear (`Responses`, `Session.CheckResponds`), whether a dialog opens (`Session.CheckOpens`), the panics unison recovered, for which a Session fails the test (`Session.Recovered`), every string a screen shows with how it is shown (drawn, cut short, on hover, drawn in other words, screen reader only), its kind, place, state, action and where the source sets it, the text drawn without telling a screen reader, and a picture with each numbered, for reviewing the words (`Session.Words`, `Session.WriteWords`), and the checks on a program's source for colour literals, numeric font sizes and forbidden wording (`CheckRules`) and for unnamed geometry values (`CheckGeometry`) |
| `kvitui/uitest/capture` | Takes the pictures of a screenshot program, the gallery's and an app's: a screen whose setup panics gets no picture, is named in the output, and makes the program exit with an error. It does not import `testing` |
| `cmd/kvit-ui-gallery` | The gallery, its screenshot mode, `--catalog`, which writes the skill's component catalogue, `--publish`, which writes the gallery shown on GitHub (`docs/gallery`), the sample app window pictured at the top of the README (`sample.go`, opened with `--sample`), and its icon (`icons/kvit-ui-gallery.svg`, with the pictures drawn from it and the Windows resources in `winres/`) |
| `cmd/testroom` | Runs `go test` so that each test program starts once there is memory for it, and several projects can be tested on one machine at once ("Tests wait for memory" below). It runs any other go command too, and ends it with all it started when the script that called it is stopped (`gocommand.go`). It does both for a program other than go, such as npm (`run.go`). It uses only Go's standard library. `testroom.sh` has the bash functions with which `build.sh` and other projects' scripts build it. Its package `testlist` is the list through which the test programs of all projects see each other, and a project's own test runner can use it too: what may start and what is ended is decided in `decide.go`, the memory limits are read in `groups_linux.go`, and the file with the list is in `register_linux.go`. On Windows and macOS testroom does not look at the memory |
| `docs/gallery` | The gallery shown on GitHub: `README.md` with a picture of every component in the light and dark themes, and the sample app in all four. All of it is written by `./build.sh --publish`; the words, the order and which specimens are pictured are in `cmd/kvit-ui-gallery/publishtext.go`. Its own `go.mod` keeps the pictures out of what an app downloads |
| `agent/skills` | The `kvit-ui` guide to components, the generated `catalog.md`, the review checklist in `ux-process.md`, examples in `wording.md`, and the `kvit-preview` guide to screenshots |
| `ux` | The drawing layer for proposing a screen as HTML: `tokens.css`, written by `tools/tokens-to-css`, and the hand-written `frame.css`, `render.sh`, `PATTERN.md` and `visual-language.md` |
| `kvitui/internal/faultguard` | Keeps a right click in a Windows file dialog from ending the program: such a click loads other programs' menu add-ons into it, and the Go runtime ends the program over a fault that an add-on has already handled. `kvitui.New` turns it on for the whole process; Windows on amd64 only, in assembly. Its test runs only on Windows, and `./build.sh --test` elsewhere skips it: build it with `GOOS=windows go test -c` and run it there |
| `kvitui/internal/filemove` | Renames a file into place, as the settings and the pairing file are saved, trying again for up to 0.4 s while another program holds it, as a virus scanner does on Windows |
| `kvitui/text/internal/fontscan` | go-text's `fontscan` package (v0.3.5), which picks the installed font for each character, with one patch (see below) |

The generated files are rebuilt with:

```sh
go run ./tools/gen-names > kvitui/names_gen.go
go run ./tools/tokens-to-css > ux/tokens.css
go run ./cmd/kvit-ui-gallery --catalog agent/skills/kvit-ui/catalog.md
go run ./tools/icon-font    # Kvit's own symbols into kvitui/icons/Phosphor.ttf
./build.sh --publish        # docs/gallery, the gallery shown on GitHub
```

A test fails when any of them is out of date, except a picture in
`docs/gallery`: the test says when one is missing or left over, and not when its
component has come to look different. Run `./build.sh --publish` after changing
how a component looks; a picture that has not changed is written the same, byte
for byte, on the same machine.

The gallery's icon is drawn from `cmd/kvit-ui-gallery/icons/kvit-ui-gallery.svg`.
After editing it, rewrite the pictures and the Windows resource file, and
commit what they write; no test checks these against the SVG:

```sh
go run ./tools/appicon
cmd/kvit-ui-gallery/winres/make-syso.sh
```

**One go-text package is a patched copy.** `kvitui/text/internal/fontscan` is
go-text v0.3.5's `fontscan` package with one addition, `SetFaceLoader`, which
lets the `text` package give it fonts parsed without their glyph outlines.
`KVIT-PATCH.md` there says what, why, what the copy costs and when it goes
away. The copy sits under kvit-ui's own import path because Go ignores
`replace` lines in the `go.mod` of a dependency, so a patched go-text reached
through one would reach kvit-ui's own builds and not an app's. The rest of
go-text is its own v0.3.5 release, required in `go.mod`, and neither kvit-ui
nor an app needs a `replace` line for go-text. When `go.mod` moves to another
go-text release, copy that release's `fontscan` into the folder and reapply
`face-loader.patch`, as `KVIT-PATCH.md` describes.

**Draw text with the `text` package, never with unison's `Text` or
`Label`.** unison's own text draws one glyph per character, without
kerning, emoji sequences or right-to-left ordering.

**Screenshots.** `./build.sh --shots` writes the screenshot set to
`build/shots/`.

## Writing a component

- **Colours and sizes are functions, not values.** Take them as `Ink` and `Measure` (`InkTextMuted`, `SizeSpace`, `Px(22)`), and read them at layout
  and draw time. A value read when the component is built keeps the size it
  had then, and `TestPagesFollowTheInterfaceSize` fails.
- **Anything pressable embeds `control`** (`control.go`): hover and press, activation by pointer, keys and a screen reader's press, and the focus
  ring, drawn by the window outside the control. Focus counts as keyboard
  focus only when a key moved it or `Focus()` asked for it; the focus unison gives the first control when a window becomes active does not.
- **A group that is one Tab stop,** as a row of tabs is, calls `rove` on each member straight after `initControl`, with its `oneStop` (`roving.go`). A press on any member then gives it the keyboard, and Tab leaves the group from wherever the keyboard is in it.
- **A tooltip over a whole panel** (`Tooltip.Whole`) gives way to the parts inside that answer for themselves (`answersForItself` in `tooltip.go`). A component that embeds `control` but is pressed only when the app says so, as a `ListRow` is, answers `takesPress`, and one that shows a tooltip for its parts with `partTip` answers `disclosesAt`.
- **Fields drive children through a `syncing` layout,** which copies the fields into child panels before every size question and layout.
- **unison's layout rules:** a panel with a layout ignores its sizer, so a fixed size must be a layout (`Width`, `Sized`, `Height`, `AtLeast`); and a flex layout told to fill stretches a child past its maximum size, so a child that must keep its width says so (`Left`, or the wrappers above).
  A flex layout also gives a hidden child its room and its gap, so an optional part is taken out of the children (`showOnly`) rather than hidden.
  And it keeps the height a child answers when asked with no width, where the width in that answer is the width there is, which cuts off wrapped words under something of a fixed width. A component that holds an app's content is laid out by `oneColumn` or `spaced` instead (`flex.go`), which are unison's flex layout with that put right.
- **Drawing past the box.** unison clips each panel's drawing to its box.
  A component that has to, as a trend's axis values and a gauge's pace tick
  do, implements `drawSpill` and draws it itself only when `UI.spillHosted`
  says nothing above it will (`spill.go`).
- **A picture in front of the words.** `Link`, `SidebarItem` and `SectionHeading` take a panel with `SetLead`, and `lead.go` holds what they share: the panel's pointer callbacks pass to the component, so a press and the pointer resting on it count as being on the component. `MenuItem.Picture` is a `unison.Drawable`, since a menu's lines are drawn in one panel. Draw a picture with no paint, because a paint replaces an SVG's own colours with one.
- **A component that holds others and is marked under the pointer,** as a row and a card are, listens with `UI.OnPointer` and asks `ui.pointedAt` (`pointer.go`). unison tells only the innermost panel that the pointer arrived, so `hovered` is lost over the component's own words.
- **Many parts, one panel.** A component that draws many similar parts, such as a table's cells, draws them with detached components as stamps
  (`stampAt` in `cell.go`) rather than a panel per part, and shows a tooltip or hover card for the part under the pointer with `partTip`.
- **Screen readers:** unison folds the children of a text node (`Label`, `Heading`, `SpinButton`, `TextField` and the other roles
  `role.Enum.IsText` lists) into its name and leaves them out of the tree. A
  component that holds a control must not take one of those roles.
- **Text entry is unison's field** with the Kvit look drawn around it (`field.go`). **Menus are Kvit's** on Windows and Linux, drawn in the window's popup layer, and the system's
  own on macOS (`menu.go`).
- **Read the look like a colour,** at layout and draw time (`ui.systemLook()`, false in Kvit's own look). A component's code for Kvit's own look stays as it is, and the screenshot set's existing pictures stay byte for byte the same, when it gains a system look.
- **A task that waits seconds is asked for with `Later`** (`later.go`), here and in the apps, not `unison.InvokeTaskAfter`, which keeps the component, its window and the whole interface in memory until the task runs. `TestAWaitingTaskDoesNotKeepTheInterface` has a case for each.
- **A surface shown in the popup layer has the system's shadow** in a system look when its panel implements `floats` (`float.go`), which gives its corners and how high it stands. The window draws the shadow, around the popup, since a panel cannot draw outside its box.
- **What moves takes its time from `tokens/motion.go`,** which has Kvit's own look's lengths and each system's. A popup's panel says how it comes and goes by implementing `moves` (`passing.go`); the window draws it on its way, and the panel itself is in its place from the start. In Kvit's own look a menu, a popover and a tip grow out of what opened them (`Passage.Grow`). The ground of a control that is pressed fades in every look but the Mac's: ask a `fade` as it is drawn, with the ground as a `tokens.Tint`. The rows of a list, a table and a menu are marked at once. A size that changes under the pointer in a system look is asked of a `glide`, and a component whose own length Kvit's look uses, such as the sidebar, asks `ui.course` how far along it is (`motion.go`). `Pages` moves whole pages, `Transition` the items of a list that are panels of their own, and `rowMoves` (`rowmoves.go`) the rows a table, a tree and a two-list chooser draw in one panel; a table needs a model with `RowKey` for it. A component gives it what it takes to draw a row once it is removed (`rowView.keep`), since the model no longer has that row. Dragging a row shares `rowdrag.go` (`tabledrag.go`, `treedrag.go`, `dualdrag.go`), which tells a screen reader where the thing went with `sayPlace`. Dragging a table's rows into a tree is `tabledrop.go`; the window draws what is dragged over both (`Window.dragPicture`). Each is over at once with reduced motion on.
- **Take every ground from the theme's tokens** (`WindowBackground`, `PanelBackground`, `ListBackground`, `PopupBackground`), which a system look replaces in the light and dark themes (`Theme.SetLook`), and the accent, links and the focus ring from them too (`Accent`, `OnAccent`, `Link`, `FocusRing`), which it replaces in every theme but high contrast. Take the words on a fill from `ui.labelOn`, words in a tone from `Tone.words`, and the colours of selected text from `ui.selectedText`. Draw the line between two parts of a window with `ui.drawRule`, and a shade, a card's face or a notice's ground with the functions in `surfacelook.go`.
- **A row is marked by `rowlook.go`** in a system look: draw its ground with `drawRow` and its ring with `drawRowRing`, and take the colour of words and marks inside it from `wordInk` and `markInk`, since the Mac sets the words of a selected row in white.
- **One of a row of choices is marked by `barlook.go`** in a system look, as a tab and a settings pane are: draw its ground or its accent pill with `drawChoice` and take the colour of its words from `choiceInk`. A scroll bar's strip is `ui.scrollStrip()` wide, which differs per look.
- **Set text in a type role with `ui.Type(role, weight, ink)`,** which is the role's size in the chrome's family in Kvit's own look and the system's text style in a system look. `ui.Chrome(size, …)` is for a size that is not a role's, and `ui.ChromeFamily()` is the family to give anything else that sets the interface's text.
- **Read the platform form like a colour,** at layout and draw time
  (`ui.Form()`), never when the component is built. A label the macOS form
  writes in title case (a button, a menu line, a tab, a segment, a column
  heading) goes through `ui.CommandCase`; a control with words has an access
  key on the Windows form by implementing `accessWords` and `accessPress`
  (`accesskey.go`). `docs/ui-guidelines/rules.md` says what each form does.
- **Every component gets a gallery page** in `cmd/kvit-ui-gallery`: a catalogue entry in `catalog.go` and one Go function per specimen in `specimens_<group>.go`, whose source is the page's code sample. It also gets a line in `publishtext.go`, in plain words for a stranger, and its picture from `./build.sh --publish`. Name the test and the screenshot as the evidence.

## Building and checking

```sh
./build.sh               # build every package and build/kvit-ui-gallery
./build.sh --test        # also gofmt check, go vet and the headless tests
./build.sh --cross       # also the gallery for Windows, macOS (both) and Linux
./build.sh --win         # build and start the Windows gallery from WSL
./build.sh --win-smoke   # the same, closing after 6 s, with first-frame time and memory
./build.sh --shots       # the screenshot set into build/shots/
```

The git hook in `.githooks/pre-commit` checks the Go files a commit changes:
`gofmt` on them and `go vet` on their packages, in a few seconds. It does
not run the tests, so run `./build.sh --test` before committing work
(`git config core.hooksPath .githooks` enables the hook in a fresh clone).

- **Tests run headless.** They use `unison.StartHeadless`, which runs the real event loop against an in-memory screen, with input injection, screenshots and screen-reader assertions. Tests never open a window on the desktop.
- **Tests wait for memory.** Agents test several projects on one machine at once, and all share one memory limit. `./build.sh --test` starts each package's tests through `testroom`, which waits until the limit has room for them, so run the tests whenever you need them: nobody has to wait for a quiet machine.
  - It remembers how much memory each package's tests held. When memory runs short all the same, it ends the largest test program and starts it again later, and that package prints once. Tests that print as they go (`-v`, `-json`) are never ended early, so leave those flags out of a whole run.
  - The seconds beside a package have its wait in them. `~/.cache/kvit/budget/testroom/programs` lists what is running (a number under `started`) and what is waiting (0), and `log` beside it says which tests waited, for how long, and which were ended to start again: `go test` does not show that for tests that pass.
  - Stop a run with Ctrl+C or `kill`. The tests and all they started then end within about three seconds, and their temporary files are removed.
  - A package that has not changed is `(cached)`, as with plain `go test`. The two keep their results apart, so use plain `go test` for one package while you work on it, and `./build.sh --test` for all of them. `-count=1` runs the tests again.
- **Another project uses it** from its own `build.sh`, or another bash script, with a kvit-ui in `go.mod` that has `cmd/testroom/testroom.sh`:

  ```sh
  testroom=$(go list -f '{{.Dir}}' github.com/kvit-s/kvit-ui/cmd/testroom)
  . "$testroom/testroom.sh"
  build_testroom
  build/testroom go build ./...
  build/testroom go vet ./...
  build/testroom -timeout 20m go test ./...
  ```

  The first two lines load the file from the kvit-ui that `go.mod` names, so the project has no copy of what is in it. `build_testroom` then builds `build/testroom` from that same kvit-ui. Run the three lines in the project's top folder, and again after the script has moved `go.mod` to another kvit-ui.

  `-timeout` in front of `go test` is the limit for each package's tests, without their wait for memory: put the one `go test` had there, or leave it out for 10m, which is `go test`'s own. Give `go test` no `-timeout` or `-exec`, since testroom does. Tests get a temporary folder of their own (`TMPDIR`, such as `/tmp/room0`), which is removed when they pass or are stopped.

  **A stopped run ends completely** when the script calls every go command this way, `go build`, `go vet` and `go list` too. The script needs no other `trap`: when it gets a signal, or is ended alone, testroom ends the go command, the tests and what those started, with SIGKILL if they go on after two seconds, and removes their files. `go test` alone leaves `/tmp/go-build…` folders behind, and tests go on when their code takes SIGTERM itself. When everything is ended with SIGKILL, testroom's own commands included, the next run removes the files, and ends what the tests had started and is still running. To let a run go on after the shell that started it, put `nohup` in front of `build/testroom`. This was tried on Linux, and not on macOS or Windows.

  The three lines leave nothing either when they are stopped:

  - `go list` downloads kvit-ui when Go's module cache does not have it yet. The next run clears what a stop then leaves in the cache. Only when go fetches straight from GitHub, as `GOPROXY=direct` tells it to, can a stop leave a `/tmp/go-codehost-…` file. `go list -m -f '{{.Dir}}'` for the module is not enough: it does not download, and prints an empty line.
  - `build_testroom` has the testroom of the last run build the new one. When there is none that works, go builds it alone, in a folder that the function removes. The comments in `testroom.sh` say what each part of it is for. `TestAScriptStoppedWhileItBuildsTheFirstTestroomLeavesNothing` stops it there, and `TestAnotherProjectBuildsTheTestroomThatGoModNames` runs the three lines from here.

  When the script builds a program with `-o`, a stop can leave half of that file, which go takes for up to date in every later run. `build_program -o build/app ./cmd/app`, from the same file, is `go build` through testroom without that: go works on the program in `build/.go`, on the project's own disk, where it renames the finished file. The function makes that folder, which can stay: all that is left in it is an empty `testroom-…` folder. A `go vet ./...` or `go list ./...` can run at the same time, since go's searches pass over a folder whose name starts with a dot. The file is still copied when `-o` names a folder on another disk, as `KVIT_WIN_DIR` can here. The function sets `GOTMPDIR` for its own command alone. Do not set it for `go test`, whose results count it.

  `build_test_program` is the same for `go test -c`, which builds a package's tests into a program without running them, such as tests for Windows that are built on Linux and run there afterwards:

  ```sh
  GOOS=windows GOARCH=amd64 build_test_program -o build/windows-amd64/pty.test.exe ./pty
  ```

  It sets `GOTMPDIR` too. That does not matter for `go test -c`, which runs no tests and so keeps no result.

  **Programs other than go** can be run through testroom too, such as the checks of a part that is written in TypeScript:

  ```sh
  (cd web && exec ../build/testroom npm run build --silent)
  (cd web && exec ../build/testroom npx vitest run)
  ```

  - Such a program waits for memory as tests do, ends completely when the script is stopped, and gives its exit code to the script.
  - testroom may end it when memory runs short, and start it again. So use it for a program that ends by itself, reads no input, and can be ended at any moment and run again from the start. A server, a watch mode or a program that publishes something is not for testroom.
  - What it prints comes when it has ended, on standard output, errors too.
  - `-timeout 5m` in front of the program ends it after that time, without the wait for memory. It has no limit otherwise.
  - Its temporary folder is removed when it failed too.
  - When something ends testroom itself with SIGKILL, only the program's first process ends with it. The next testroom on the machine, of whatever project, ends the others and says how many they were.
  - testroom remembers how much memory the program and all that it started held together, for each command line and folder. Every copy of the project shares that figure, since the folder counts from the `go.mod` above it. `programs` and `log` show the command line, so leave passwords out of it.

  **In a subshell, write `exec`** and give each command a subshell of its own, for go commands too: `(cd tools && exec ../build/testroom go build ./...)`. testroom sees that the script has ended only when the script itself started it. A subshell in between goes on without the script. bash and dash often leave it out by themselves, but not when another command follows in it.

  **An unchanged package is `(cached)`** only when all that `go test` noted about its tests is the same as before. testroom sees to the folder that go builds in, the text after `-exec` and the time of `.git`. The script has to see to the rest:

  - Do not set `TMPDIR` or `GOTMPDIR` to a new folder in each run. Both count for every test that uses a temporary folder.
  - Write `git --no-optional-locks status`, or `export GIT_OPTIONAL_LOCKS=0` at the top. A plain `git status` changes the time of `.git`, and every test that lists the project's top folder then runs again, `uitest.CheckApp` among them. So do `go build` and `go list` without testroom.
  - When a script runs the same tests twice with another environment variable, write the `-run` pattern differently in one of them, such as in brackets. Go keeps one list of what the tests read for each command line, so the two would replace each other's.

  To find out why a package runs again, start both runs with `GODEBUG=gocachetest=1`, or with `GODEBUG=gocachehash=1` to see each value.

  A script that calls `go test -exec "'$PWD/build/testroom' -timeout 20m"` itself still works, with `-timeout 3h` for `go test`, which counts the wait. It then has to do the above for the go commands itself.

  When a project starts its test programs with a runner of its own instead of `go test`, the runner puts each on the same list with `cmd/testroom/testlist`, whose package comment shows how. Without that, the runner and the testrooms each give out the same free memory.
- **Tests share one set of fonts.** `uitest.Open` draws with `uitest.SharedFonts`. A test that calls `kvitui.New` itself gives it the same set as `Options.Fonts` (`sharedFonts(t)` in the tests of `kvitui`), since a set read for each window takes 10 to 16 MB. A test that adds a font, or checks that a closed window's fonts are let go of, makes its own set (`uitest.Options.Fonts`). The gallery's tests open few windows and each reads its own: sharing there raised the peak by about 50 to 100 MB and saved no time.
- **Gallery.** `./build.sh --run` opens a window on the current display.
  From WSL, `./build.sh --win` starts the Windows executable. Set
  `KVIT_WIN_DIR` to override its default directory, `build/windows-amd64/`.
  For a build without launching a window, use `./build.sh --cross`.
- **cgo is always off,** and every build must stay cross-compilable.

## Conventions

- **Module path.** It is `github.com/kvit-s/kvit-ui`, and the components are
  imported from `github.com/kvit-s/kvit-ui/kvitui`. Pin a
  revision with `go get github.com/kvit-s/kvit-ui@<commit>`.
- **unison version.** Check the release notes before updating the version
  in `go.mod`. Run the tests and cross builds after an update.
- **unison stays unmodified.** Anything unison lacks is written here or in the app, never patched into unison. Bugs in unison go upstream as issues
  with a test that reproduces them.
- **Public examples.** Use fictional names, accounts and data in tests,
  samples and screenshots. Keep project correspondence, usage records and
  personal settings outside this repository. Check generated files too.
- **The library's rules:**
  - no colour literal, numeric font size or unnamed geometry value outside
    the design values;
  - no distinction resting on hue alone;
  - every interactive component gives screen readers a role and a name.

  Each rule is enforced by a test once the code it governs exists.
