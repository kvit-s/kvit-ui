package kvitui_test

import (
	"slices"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
)

// hiddenFocus is a window with a card, whose line holds a field, over a
// message box, and what the window said of hidden controls.
type hiddenFocus struct {
	*uitest.Session
	note, message *kvitui.Field
	line, card    *unison.Panel
	told          []*unison.Panel
}

func openHiddenFocus(t *testing.T) *hiddenFocus {
	t.Helper()
	h := &hiddenFocus{}
	h.Session = uitest.Open(t, uitest.Options{Width: 1200, Height: 800}, func(ui *kvitui.UI) unison.Paneler {
		h.note, h.message = kvitui.NewField(ui), kvitui.NewField(ui)
		h.note.Label, h.message.Label = "What to change", "Message"
		h.line = kvitui.Column(ui, kvitui.SizeSpace, h.note).AsPanel()
		h.card = kvitui.Column(ui, kvitui.SizeSpace, h.line).AsPanel()
		return kvitui.Column(ui, kvitui.SizeSpace, h.card, h.message)
	})
	h.Do(func() {
		h.Window.OnFocusHidden = func(p *unison.Panel) { h.told = append(h.told, p) }
		h.note.Focus()
	})
	return h
}

// set hides or shows a panel and has the window drawn again.
func (h *hiddenFocus) set(p unison.Paneler, hidden bool) {
	h.Do(func() {
		p.AsPanel().Hidden = hidden
		p.AsPanel().MarkForLayoutAndRedraw()
	})
}

// takeTold is what the window said since it was last asked.
func (h *hiddenFocus) takeTold() (told []*unison.Panel) {
	h.Do(func() { told, h.told = h.told, nil })
	return told
}

// An application is told once that the control with the keyboard is no longer
// shown, whichever panel around it was hidden, and again when it is shown and
// hidden another time.
func TestTheWindowSaysWhenTheFocusIsHidden(t *testing.T) {
	h := openHiddenFocus(t)
	want := []*unison.Panel{h.note.Edit().AsPanel()}
	for _, c := range []struct {
		name string
		p    unison.Paneler
	}{{"its text", h.note.Edit()}, {"the field", h.note}, {"its line", h.line}, {"its card", h.card}} {
		h.set(c.p, true)
		if got := h.takeTold(); !slices.Equal(got, want) {
			t.Errorf("hiding %s told the application of %v, want the field's Edit once", c.name, got)
		}
		h.Do(func() { h.Window.MarkForRedraw() })
		if got := h.takeTold(); len(got) != 0 {
			t.Errorf("with %s still hidden, the next frame told it again", c.name)
		}
		h.set(c.p, false)
		if got := h.takeTold(); len(got) != 0 {
			t.Errorf("showing %s again told it of %v", c.name, got)
		}
	}
	h.set(h.message, true)
	if got := h.takeTold(); len(got) != 0 {
		t.Errorf("hiding a field without the keyboard told it of %v", got)
	}
}

// What the application does in answer is to give the keyboard to another
// control, which then gets what is typed.
func TestTheKeyboardCanLeaveAHiddenField(t *testing.T) {
	h := openHiddenFocus(t)
	h.Do(func() { h.Window.OnFocusHidden = func(*unison.Panel) { h.message.Focus() } })
	h.Screen.Type("one")
	h.set(h.card, true)
	h.Screen.Type("two")
	h.Sync()
	if note, message := h.note.Text(), h.message.Text(); note != "one" || message != "two" {
		t.Errorf("the hidden field has %q and the message box %q, want one and two", note, message)
	}
}

// An application that has already dealt with it, before the frame or before it
// would be told, hears nothing.
func TestTheWindowIsSilentOnceTheHiddenFocusIsDealtWith(t *testing.T) {
	for _, c := range []struct {
		name  string
		drawn bool // the frame without the field is drawn in between
		deal  func(h *hiddenFocus)
	}{
		{"moved before the frame", false, func(h *hiddenFocus) { h.message.Focus() }},
		{"shown before the frame", false, func(h *hiddenFocus) { h.card.Hidden = false }},
		{"moved after the frame", true, func(h *hiddenFocus) { h.message.Focus() }},
		{"shown after the frame", true, func(h *hiddenFocus) { h.card.Hidden = false }},
	} {
		t.Run(c.name, func(t *testing.T) {
			h := openHiddenFocus(t)
			h.Do(func() {
				h.card.Hidden = true
				h.card.MarkForLayoutAndRedraw()
				if c.drawn {
					h.Window.FlushDrawing()
				}
				c.deal(h)
				h.card.MarkForLayoutAndRedraw()
			})
			if got := h.takeTold(); len(got) != 0 {
				t.Errorf("it was told of %v", got)
			}
			// Hiding it later is another matter.
			h.set(h.card, false)
			h.Do(h.note.Focus)
			h.set(h.card, true)
			if got := h.takeTold(); len(got) != 1 {
				t.Errorf("hiding it afterwards told it %d times, want once", len(got))
			}
		})
	}
}

// The window hides its own sidebar when the application puts it away, and says
// so when the keyboard was in it.
func TestTheWindowSaysWhenItHidesTheSidebarWithTheFocus(t *testing.T) {
	h := openHiddenFocus(t)
	var item *kvitui.SidebarItem
	h.Do(func() {
		item = kvitui.NewSidebarItem(h.UI, "Home", "house")
		h.Window.SetSidebar(kvitui.NewSidebar(h.UI, item))
	})
	h.Do(item.Focus)
	h.takeTold()
	h.Do(func() {
		h.Window.SidebarVisible = false
		h.Window.Content().MarkForLayoutAndRedraw()
	})
	if got := h.takeTold(); !slices.Equal(got, []*unison.Panel{item.AsPanel()}) {
		t.Errorf("putting the sidebar away told it of %v, want the item with the keyboard", got)
	}
}

// The window hides a popup from unison while it draws the popup on its way in,
// which is not hiding the control with the keyboard in it.
func TestAPopupOnItsWayInDoesNotHideTheFocus(t *testing.T) {
	for _, look := range []kvitui.Look{kvitui.LookWindows, kvitui.LookMac} {
		t.Run(look.String(), func(t *testing.T) {
			s := uitest.Open(t, uitest.Options{Width: 640, Height: 480, Look: look, Motion: true}, func(ui *kvitui.UI) unison.Paneler {
				return kvitui.NewButton(ui, "Share")
			})
			told, frames := 0, 0
			s.Do(func() {
				s.Window.OnFocusHidden = func(*unison.Panel) { told++ }
				content := s.Window.Content()
				draw := content.DrawOverCallback
				content.DrawOverCallback = func(gc *unison.Canvas, r geom.Rect) {
					// The frames with the keyboard in the dialog and the
					// dialog kept from unison.
					for p := s.Window.CurrentFocus(); p != nil; p = p.Parent() {
						if p.Hidden {
							frames++
						}
					}
					draw(gc, r)
				}
				d := kvitui.NewDialog(s.UI, "Save changes?")
				d.ConfirmText = "Save"
				d.Open(s.Window)
			})
			s.WaitFor("the dialog to be in its place", func() bool { return kvitui.Passing(s.Window) == 0 })
			s.Do(func() {
				if frames == 0 {
					t.Error("no frame had the dialog on its way in with the keyboard in it, so this says nothing")
				}
				if told != 0 {
					t.Errorf("the dialog coming in told the application %d times that its control was hidden", told)
				}
			})
		})
	}
}
