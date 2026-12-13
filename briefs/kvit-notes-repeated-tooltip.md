# Request to Kvit Notes: a button no longer repeats its label on hover

This request comes from kvit-ui, the component library Kvit Notes draws with.

kvit-ui's command `Button` (`kvitui.NewCommandButton`) used to show a tooltip
even when the tooltip only said again the words the button draws: for a
command with no shortcut, and for every command on the macOS form, which
writes no shortcut in a tooltip. Kvit's wording guide counts a tooltip that
repeats a label as a fault, so kvit-ui's main now shows no tooltip then. On the
Windows form a command with a shortcut keeps "Link (Ctrl+K)". A symbol button
(`IconButton`), which draws no words, keeps its tooltip on both forms.

kvit-ui's `SectionHeading` also now tells a screen reader its count when the
count is a plain number, in the description ("Expanded, 4 projects"); nothing
in Kvit Notes' tests was seen to depend on that.

## What this changes in Kvit Notes

With kvit-ui's new main, `TestIconButtonKeysByForm/macOS` in
`app/buttonkeys_test.go` fails:

    buttonkeys_test.go:84: Link's tooltip is "", want "Link"

The toolbar's Link button (`app/toolbar.go`, `kvitui.NewCommandButton` with
`Name: "Link"`) draws the word "Link", so on the macOS form its tooltip only
repeated it. That is the intended change; every other test of the `app`
package passes.

## Asked for

1. Run `./build.sh --update-gh` to move `go.mod` to kvit-ui's latest main.
2. In `checkButtonKeys` (`app/buttonkeys_test.go`), expect no tooltip on the
   macOS form for a button that draws its name, as Link does. The other
   buttons the test lists keep their tooltips; only Link's changed. Update
   the comment above `TestIconButtonKeysByForm` and the one above the Link
   button in `app/toolbar.go`, which say the macOS form shows "Link".
3. Run `./build.sh --test` and say whether anything else changed.

## Done when

The tests pass with kvit-ui's new main.
