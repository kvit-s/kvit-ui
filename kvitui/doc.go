// Package kvitui is a library of desktop interface components for Go
// programs, built on the unison toolkit and compiled with cgo off: labels,
// buttons, fields, menus, tables, charts, dialogs and the window that holds
// them, in four colour themes and at an interface size from 10 to 24 px that
// every size and spacing follows.
//
// One UI, made with New, holds the theme, the interface size and the fonts
// for the whole program. Windows are made with NewWindow once unison has
// started:
//
//	ui, err := kvitui.New(kvitui.Options{})
//	if err != nil {
//		panic(err)
//	}
//	unison.Start(unison.StartupFinishedCallback(func() {
//		w, _ := kvitui.NewWindow(ui, "Hello")
//		w.SetBody(kvitui.NewRegion(ui, kvitui.NewLabel(ui, "Hello from kvit-ui.")))
//		w.ToFront()
//	}))
//
// A program follows Windows' conventions on Windows and Linux and the Mac's
// on a Mac (see Form): the order of a dialog's buttons, the case of labels,
// the shortcuts and access keys. Every control gives screen readers a role
// and a name. Colours and sizes are named rather than written as numbers
// (InkTextMuted, SizeSpace) and are read each time a component lays out and
// draws, so a change of theme or interface size reaches every component.
//
// The uitest package opens a program's screens in its own tests, without a
// display, and fails where their wording, buttons or keys break the rules in
// docs/ui-guidelines/rules.md. The command cmd/kvit-ui-gallery shows every
// component in its states:
//
//	go run github.com/kvit-s/kvit-ui/cmd/kvit-ui-gallery@latest
package kvitui
