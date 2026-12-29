package kvitui_test

import (
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/accessibility"
	"github.com/richardwilkes/unison/enums/mod"
)

// RequestFocus on a search field puts the keyboard in its text, whether or not
// its clear button is shown, and also before the field has been laid out. The
// clear button is the field's first child, where unison would put it.
func TestRequestFocusOnASearchFieldGoesToItsText(t *testing.T) {
	for _, c := range []struct {
		name string
		// ready does what comes before RequestFocus, in the same task, so that
		// no layout runs in between. bar holds nothing yet.
		ready func(s *uitest.Session, bar *unison.Panel, search *kvitui.SearchField)
	}{
		{"new", func(_ *uitest.Session, bar *unison.Panel, search *kvitui.SearchField) {
			bar.AddChild(search)
		}},
		{"emptied and added again", func(s *uitest.Session, bar *unison.Panel, search *kvitui.SearchField) {
			search.SetText("rent")
			bar.AddChild(search)
			s.Window.ValidateLayout()
			if search.Children()[0].Hidden {
				t.Error("a search field with text does not show its clear button")
			}
			search.SetText("")
			search.RemoveFromParent()
			bar.AddChild(search)
		}},
		{"with text", func(s *uitest.Session, bar *unison.Panel, search *kvitui.SearchField) {
			search.SetText("rent")
			bar.AddChild(search)
			s.Window.ValidateLayout()
		}},
		{"with text, not laid out", func(_ *uitest.Session, bar *unison.Panel, search *kvitui.SearchField) {
			search.SetText("rent")
			bar.AddChild(search)
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			var bar *unison.Panel
			var search *kvitui.SearchField
			s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
				search = kvitui.NewSearchField(ui)
				bar = kvitui.Column(ui, kvitui.SizeSpace).AsPanel()
				return kvitui.Column(ui, kvitui.SizeSpace, kvitui.NewButton(ui, "Import"), bar)
			})
			s.Do(func() {
				c.ready(s, bar, search)
				search.RequestFocus()
				if !search.Edit().Focused() {
					t.Error("RequestFocus did not put the keyboard in the text")
				}
			})
			s.Sync()
			// The keyboard's arrival selects any text there is, as Focus does,
			// so what is typed takes its place.
			s.Screen.Type("ab")
			s.Sync()
			s.Do(func() {
				if got := search.Text(); got != "ab" {
					t.Errorf("typing ab after RequestFocus left %q in the field", got)
				}
			})
		})
	}
}

// The clear button is shown exactly while there is text, from the moment the
// field is made, without waiting for a layout.
func TestASearchFieldsClearButtonFollowsTheTextAtOnce(t *testing.T) {
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler { return kvitui.NewSearchField(ui) })
	s.Do(func() {
		search := kvitui.NewSearchField(s.UI)
		check := func(when string, shown bool) {
			t.Helper()
			if got := !search.Children()[0].Hidden; got != shown {
				t.Errorf("%s: the clear button is shown: %v, want %v", when, got, shown)
			}
		}
		check("new", false)
		var inOnChange bool
		search.OnChange = func(string) { inOnChange = !search.Children()[0].Hidden }
		search.SetText("rent")
		check("with text", true)
		if !inOnChange {
			t.Error("OnChange ran before the clear button was shown")
		}
		search.SetText("")
		check("emptied", false)
		// With the button hidden, unison too finds the text first.
		s.Window.Content().AddChild(search)
		s.Window.SetFocus(search)
		if !search.Edit().Focused() {
			t.Error("the window did not give an empty search field's text the keyboard")
		}
	})
}

// The clear button empties the field and gives its text the keyboard, whether
// the pointer, a key or a screen reader presses it. In the Tab order it comes
// just before the text.
func TestPressingASearchFieldsClearButton(t *testing.T) {
	var search *kvitui.SearchField
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		search = kvitui.NewSearchField(ui)
		return kvitui.Column(ui, kvitui.SizeSpace, kvitui.Left(search), kvitui.NewButton(ui, "Import"))
	})
	clearButton := search.Children()[0]
	for _, c := range []struct {
		name  string
		press func()
	}{
		{"pointer", func() { s.Screen.Click(s.Screen.PanelCenter(clearButton)) }},
		{"key", func() {
			s.Screen.KeyPress(unison.KeyTab, mod.Shift)
			s.Do(func() {
				if !clearButton.Focused() {
					t.Error("Shift+Tab from the text did not reach the clear button")
				}
			})
			s.Screen.KeyPress(unison.KeySpace, 0)
		}},
		{"screen reader", func() {
			n := s.Node(clearButton)
			if n == nil || n.Name != "Clear" {
				t.Fatalf("the clear button's node: %+v", n)
			}
			s.Screen.PerformAccessibilityAction(accessibility.ActionRequest{Node: n.ID, Action: accessibility.Press})
		}},
	} {
		s.Do(func() {
			search.SetText("rent")
			search.Focus()
		})
		s.Sync()
		c.press()
		s.Sync()
		s.Do(func() {
			if search.Text() != "" || !clearButton.Hidden || !search.Edit().Focused() {
				t.Errorf("%s: pressing Clear left %q, the button hidden: %v, the keyboard in the text: %v",
					c.name, search.Text(), clearButton.Hidden, search.Edit().Focused())
			}
		})
		if s.Node(clearButton) != nil {
			t.Errorf("%s: a screen reader still meets the clear button of an empty field", c.name)
		}
	}
}

// RequestFocus goes to the text of the other fields that hold a button too.
func TestRequestFocusOnAFieldHoldingAButtonGoesToItsText(t *testing.T) {
	var picker *kvitui.CalendarPicker
	var ahead *kvitui.TypeAhead
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Start date")
		ahead = kvitui.NewTypeAhead(ui, "Payee", true)
		ahead.SetTrailing(kvitui.NewIconButton(ui, "close", "Remove"))
		return kvitui.Column(ui, kvitui.SizeSpace, picker, ahead)
	})
	s.Do(func() {
		picker.RequestFocus()
		if !picker.Edit().Focused() {
			t.Error("a calendar picker's text did not get the keyboard")
		}
		if picker.Children()[0].Hidden {
			t.Error("a calendar picker's button is hidden")
		}
		ahead.RequestFocus()
		if !ahead.Edit().Focused() {
			t.Error("the text of a type-ahead with a button did not get the keyboard")
		}
	})
}

// A popover whose first control is a field opens with the keyboard in the
// field's text, not on a button inside the field, whether it finds the field
// itself or FirstFocus names it. A button FirstFocus names keeps it.
func TestAPopoverOpensInAFieldsText(t *testing.T) {
	for _, c := range []struct {
		name  string
		field func(ui *kvitui.UI) (unison.Paneler, *unison.Field)
	}{
		{"search field", func(ui *kvitui.UI) (unison.Paneler, *unison.Field) {
			f := kvitui.NewSearchField(ui)
			f.SetText("rent")
			return f, f.Edit()
		}},
		{"calendar picker", func(ui *kvitui.UI) (unison.Paneler, *unison.Field) {
			f := kvitui.NewCalendarPicker(ui, "Start date")
			return f, f.Edit()
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			var anchor *kvitui.Button
			s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
				anchor = kvitui.NewButton(ui, "Filter")
				return kvitui.Left(anchor)
			})
			var field unison.Paneler
			var edit *unison.Field
			var pop *kvitui.Popover
			open := func(first func() *unison.Panel) {
				s.Do(func() {
					field, edit = c.field(s.UI)
					pop = kvitui.NewPopover(s.UI, "Filter", kvitui.Left(field), kvitui.NewButton(s.UI, "Apply"))
					pop.FirstFocus = first
					pop.Open(anchor, kvitui.PlaceBeside(s.UI, anchor))
				})
				s.Sync()
			}
			inText := func(how string, want bool) {
				t.Helper()
				s.Do(func() {
					if got := edit.Focused(); got != want {
						t.Errorf("%s: the keyboard is in the text: %v, want %v", how, got, want)
					}
					pop.Close()
				})
				s.Sync()
			}
			open(nil)
			inText("first control", true)
			open(func() *unison.Panel { return field.AsPanel() })
			inText("FirstFocus names the field", true)
			open(func() *unison.Panel { return field.AsPanel().Children()[0] })
			s.Do(func() {
				if !field.AsPanel().Children()[0].Focused() {
					t.Error("the button FirstFocus names does not have the keyboard")
				}
			})
			inText("FirstFocus names the button", false)
		})
	}
}

// A form row's access key puts the keyboard in the text of a field that
// stands inside another panel, not on a button inside the field.
func TestAFormRowsAccessKeyGoesToAWrappedFieldsText(t *testing.T) {
	var search *kvitui.SearchField
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{Form: kvitui.FormWindows}, func(ui *kvitui.UI) unison.Paneler {
		search = kvitui.NewSearchField(ui)
		search.SetText("rent")
		picker = kvitui.NewCalendarPicker(ui, "Start date")
		return kvitui.Column(ui, kvitui.SizeSpace, kvitui.NewButton(ui, "Import"),
			kvitui.NewFormRow(ui, "&Payee", kvitui.Column(ui, kvitui.SizeSpace, search)),
			kvitui.NewFormRow(ui, "&Start date", kvitui.Column(ui, kvitui.SizeSpace, picker)))
	})
	for _, c := range []struct {
		name string
		key  unison.KeyCode
		edit *unison.Field
	}{
		{"search field", unison.KeyP, search.Edit()},
		{"calendar picker", unison.KeyS, picker.Edit()},
	} {
		s.Screen.KeyPress(c.key, mod.Option)
		s.Sync()
		s.Do(func() {
			if !c.edit.Focused() {
				t.Errorf("%s: the access key did not put the keyboard in the text", c.name)
			}
		})
	}
}

// When a row that has the keyboard is removed and the next holds a field, the
// keyboard goes to the field's text, not to a button inside the field.
func TestTheKeyboardGoesToAFieldsTextInTheNextRow(t *testing.T) {
	for _, c := range []struct {
		name  string
		field func(ui *kvitui.UI) (unison.Paneler, *unison.Field)
	}{
		{"search field", func(ui *kvitui.UI) (unison.Paneler, *unison.Field) {
			f := kvitui.NewSearchField(ui)
			f.SetText("rent")
			return f, f.Edit()
		}},
		{"calendar picker", func(ui *kvitui.UI) (unison.Paneler, *unison.Field) {
			f := kvitui.NewCalendarPicker(ui, "Start date")
			return f, f.Edit()
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			var gone *kvitui.ListRow
			var button *kvitui.Button
			var edit *unison.Field
			s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
				button = kvitui.NewButton(ui, "Archive")
				gone = kvitui.NewListRow(ui, button)
				var field unison.Paneler
				field, edit = c.field(ui)
				return kvitui.Column(ui, kvitui.SizeSpace, gone, kvitui.NewListRow(ui, field))
			})
			s.Do(func() { button.Focus() })
			s.Sync()
			s.Do(func() { remove(gone) })
			s.Sync()
			s.Do(func() {
				if !edit.Focused() {
					t.Error("the keyboard did not go to the text of the field in the next row")
				}
			})
		})
	}
}
