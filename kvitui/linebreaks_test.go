package kvitui_test

import (
	"slices"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/accessibility"
	"github.com/richardwilkes/unison/enums/mod"
)

// progress is a program's progress output copied from a terminal, with a
// break Unicode has beside it.
const progress = "10%\r20%\u0085100%"

// A label draws a text with carriage returns in it, a line for each, where a
// screen reader reads the window as well; kept to one line it draws them as
// spaces.
func TestALabelDrawsCarriageReturnsAsLines(t *testing.T) {
	screen, _, w := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		wrapped, line, short := kvitui.NewLabel(ui, progress), kvitui.NewLabel(ui, progress), kvitui.NewLabel(ui, progress)
		wrapped.Wrap = true
		short.Wrap, short.MaxLines = true, 2
		return []unison.Paneler{kvitui.Width(ui, kvitui.Px(300), wrapped), kvitui.Width(ui, kvitui.Px(301), line),
			kvitui.Width(ui, kvitui.Px(302), short)}
	})
	// The panels are drawn from the last to the first.
	want := []string{"10%", "20% 100%", "10% 20% 100%", "10%", "20%", "100%"}
	if got := drawnLines(screen, w); !slices.Equal(got, want) {
		t.Errorf("the lines drawn are %q, want %q", got, want)
	}
}

// What is set, pasted or put into a text area by a dictation program has line
// feeds for its breaks: unison's field dropped the carriage returns, which
// ran "10%" and "20%" together, and drew U+0085 as a character.
func TestATextAreaHasLineFeedsForItsBreaks(t *testing.T) {
	const want = "10%\n20%\n100%"
	var area *kvitui.TextArea
	var changes []string
	screen, _ := session(t, func(ui *kvitui.UI) []unison.Paneler {
		area = kvitui.NewTextArea(ui)
		area.OnChange = func(s string) { changes = append(changes, s) }
		return []unison.Paneler{area}
	})
	check := func(how, want string) {
		t.Helper()
		screen.Sync()
		if got := area.Text(); got != want {
			t.Errorf("%s, the area holds %q, want %q", how, got, want)
		}
		if len(changes) != 1 || changes[0] != want {
			t.Errorf("%s, OnChange was told %q, want %q once", how, changes, want)
		}
		screen.Do(func() { area.SetText("") })
		changes = nil
	}
	screen.Do(func() { area.SetText(progress) })
	check("set", want)

	screen.Do(func() { unison.ClipboardSetText(progress) })
	screen.Click(screen.PanelCenter(area.Edit()))
	screen.KeyPress(unison.KeyV, mod.Control)
	check("pasted with the keys", want)

	screen.Do(area.Paste)
	check("pasted by the app", want)

	n := screen.AccessibilityNodeFor(area.Edit())
	if n == nil || !screen.PerformAccessibilityAction(accessibility.ActionRequest{Node: n.ID, Action: accessibility.SetValue, Value: progress}) {
		t.Fatal("the area takes no value from a screen reader")
	}
	check("set by a screen reader", want)

	// A paste replaces the selection, and leaves the caret after what it put in.
	screen.Do(func() {
		area.SetText("before and after")
		area.Edit().SetSelection(7, 10)
		changes = nil
	})
	screen.Do(area.Paste)
	screen.Do(func() {
		if start, end := area.Edit().Selection(); start != end || start != len("before "+want) {
			t.Errorf("the caret is at %d-%d, want after what was pasted, %d", start, end, len("before "+want))
		}
	})
	check("pasted over a selection", "before "+want+" after")
}

// The keys neither paste into a read-only field nor cut from it, and neither
// copy nor cut a secret; unison's field did each of these where no menu had
// taken the key.
func TestTheClipboardKeysKeepToWhatAFieldAllows(t *testing.T) {
	var fixed *kvitui.TextArea
	var secret *kvitui.Field
	screen, _ := session(t, func(ui *kvitui.UI) []unison.Paneler {
		fixed, secret = kvitui.NewTextArea(ui), kvitui.NewField(ui)
		fixed.ReadOnly, secret.Masked = true, true
		fixed.SetText("one\ntwo")
		secret.SetText("hunter2")
		return []unison.Paneler{fixed, secret}
	})
	clipboard := func() (s string) {
		screen.Do(func() { s = unison.ClipboardGetText() })
		return s
	}
	press := func(at *unison.Field, keys ...unison.KeyCode) {
		screen.Click(screen.PanelPoint(at, geom.NewPoint(4, 4)))
		for _, key := range append([]unison.KeyCode{unison.KeyA}, keys...) {
			screen.KeyPress(key, mod.Control)
		}
		screen.Sync()
	}
	screen.Do(func() { unison.ClipboardSetText("kept") })
	press(fixed.Edit(), unison.KeyV, unison.KeyX)
	if got := fixed.Text(); got != "one\ntwo" {
		t.Errorf("the read-only area holds %q", got)
	}
	press(secret.Edit(), unison.KeyC, unison.KeyX)
	if got := clipboard(); got != "kept" {
		t.Errorf("the clipboard holds %q", got)
	}
	if got := secret.Text(); got != "hunter2" {
		t.Errorf("the secret is %q", got)
	}
	press(fixed.Edit(), unison.KeyC)
	if got := clipboard(); got != "one\ntwo" {
		t.Errorf("copying a read-only area's text put %q on the clipboard", got)
	}
}
