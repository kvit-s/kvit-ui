package kvitui_test

import (
	"strings"
	"testing"
	"time"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/accessibility"
	"github.com/richardwilkes/unison/enums/check"
	"github.com/richardwilkes/unison/enums/role"
	"golang.org/x/text/language"
)

func calendarDate(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 0, 0, 0, 0, time.Local)
}

func sameDay(a, b time.Time) bool {
	return a.Year() == b.Year() && a.Month() == b.Month() && a.Day() == b.Day()
}

// dayNode is the node of the day a screen reader is told by its whole date.
func dayNode(t *testing.T, s *uitest.Session, name string) *accessibility.Node {
	t.Helper()
	n := s.Named(name)
	if n == nil {
		t.Fatalf("no day named %q", name)
	}
	return n
}

func clickNode(s *uitest.Session, n *accessibility.Node) {
	s.Screen.Click(n.Bounds.Center())
	s.Sync()
}

func TestACalendarChoosesADayByPointerAndKeys(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var cal *kvitui.Calendar
	chosen := 0
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		cal = kvitui.NewCalendar(ui, "Start date")
		cal.Date = calendarDate(2026, time.December, 15)
		cal.OnChoose = func() { chosen++ }
		return cal
	})
	s.CheckNamed()

	// A press on a day chooses it, and a screen reader is told the choice
	// as a checked radio button.
	clickNode(s, dayNode(t, s, "Friday, December 18, 2026"))
	s.Do(func() {
		if !sameDay(cal.Date, calendarDate(2026, time.December, 18)) || chosen != 1 {
			t.Errorf("choosing December 18 by press: Date is %v, OnChoose ran %d times", cal.Date, chosen)
		}
	})
	n := dayNode(t, s, "Friday, December 18, 2026")
	if n.Role != role.RadioButton || !n.HasCheck || n.Checked != check.On {
		t.Errorf("the chosen day's node is %+v", n)
	}

	// The arrow keys move the keyboard, Return chooses, and Page Down
	// takes the keyboard a month on.
	s.Screen.KeyPress(unison.KeyRight, 0)
	if f := s.Focused(); f == nil || f.Name != "Saturday, December 19, 2026" {
		t.Errorf("Right from December 18 put the keyboard on %+v", f)
	}
	s.Screen.KeyPress(unison.KeyReturn, 0)
	s.Screen.KeyPress(unison.KeyPageDown, 0)
	if f := s.Focused(); f == nil || f.Name != "Tuesday, January 19, 2027" {
		t.Errorf("Page Down put the keyboard on %+v", f)
	}
	s.Screen.KeyPress(unison.KeyReturn, 0)
	s.Sync()
	s.Do(func() {
		if !sameDay(cal.Date, calendarDate(2027, time.January, 19)) {
			t.Errorf("Return after Page Down: Date is %v", cal.Date)
		}
		if !sameDay(cal.ShownMonth(), calendarDate(2027, time.January, 1)) {
			t.Errorf("the month shown is %v, want January 2027", cal.ShownMonth())
		}
	})
}

func TestACalendarChoosesARangeInEitherOrder(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var cal *kvitui.Calendar
	chosen := 0
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		cal = kvitui.NewCalendar(ui, "Stay")
		cal.Mode = kvitui.CalendarRange
		cal.Start, cal.End = calendarDate(2026, time.December, 20), calendarDate(2026, time.December, 24)
		cal.OnChoose = func() { chosen++ }
		return cal
	})
	if n := dayNode(t, s, "Sunday, December 20, 2026, start of range"); n.Role != role.Button {
		t.Errorf("the range start's node is %+v", n)
	}
	if n := dayNode(t, s, "Thursday, December 24, 2026, end of range"); n.Name == "" {
		t.Errorf("the range end has no node")
	}

	// A first press starts a new range, however the old one stood.
	clickNode(s, dayNode(t, s, "Sunday, December 20, 2026, start of range"))
	s.Do(func() {
		if !sameDay(cal.Start, calendarDate(2026, time.December, 20)) || !cal.End.IsZero() {
			t.Errorf("after the first press: Start %v, End %v", cal.Start, cal.End)
		}
	})
	// An earlier second press still makes a range, put in order.
	clickNode(s, dayNode(t, s, "Wednesday, December 16, 2026"))
	s.Do(func() {
		if !sameDay(cal.Start, calendarDate(2026, time.December, 16)) ||
			!sameDay(cal.End, calendarDate(2026, time.December, 20)) {
			t.Errorf("after the second press: Start %v, End %v", cal.Start, cal.End)
		}
		if chosen != 2 {
			t.Errorf("OnChoose ran %d times, want 2", chosen)
		}
	})
}

func TestACalendarStaysWithinItsBounds(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var cal *kvitui.Calendar
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		cal = kvitui.NewCalendar(ui, "Start date")
		cal.Min = calendarDate(2026, time.December, 10)
		cal.Max = calendarDate(2026, time.December, 20)
		cal.Date = calendarDate(2026, time.December, 10)
		return cal
	})

	before := dayNode(t, s, "Thursday, December 10, 2026")
	if n := dayNode(t, s, "Wednesday, December 9, 2026"); !n.Disabled {
		t.Errorf("December 9, before Min, is not disabled: %+v", n)
	}
	clickNode(s, dayNode(t, s, "Wednesday, December 9, 2026"))
	clickNode(s, before)
	s.Screen.KeyPress(unison.KeyLeft, 0)
	s.Screen.KeyPress(unison.KeyPageUp, 0)
	s.Sync()
	s.Do(func() {
		if !sameDay(cal.Date, calendarDate(2026, time.December, 10)) {
			t.Errorf("a day before Min was chosen, or the arrows left it: Date is %v", cal.Date)
		}
		if cal.ActiveDay().Before(cal.Min) {
			t.Errorf("the keyboard is on %v, before Min", cal.ActiveDay())
		}
	})
}

func TestACalendarMovesBetweenMonthsAndToToday(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var cal *kvitui.Calendar
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		cal = kvitui.NewCalendar(ui, "Start date")
		cal.Date = calendarDate(2026, time.December, 15)
		return cal
	})
	clickNode(s, s.Named("Next month"))
	s.Do(func() {
		if !sameDay(cal.ShownMonth(), calendarDate(2027, time.January, 1)) {
			t.Errorf("Next month showed %v", cal.ShownMonth())
		}
	})
	// The grid carries the days of the month it shows.
	dayNode(t, s, "Tuesday, January 19, 2027")

	clickNode(s, s.Named("Choose today"))
	s.Do(func() {
		if !sameDay(cal.Date, calendarDate(2026, time.December, 27)) {
			t.Errorf("Today chose %v, want the pinned today, December 27 2026", cal.Date)
		}
	})
}

func openPicker(t *testing.T, s *uitest.Session, picker *kvitui.CalendarPicker) {
	t.Helper()
	clickNode(s, dayNode(t, s, "Open calendar"))
	s.WaitFor("the calendar to open", func() bool { return picker.Opened() })
}

func TestACalendarPickerOpensChoosesAndCloses(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	chosen := 0
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Start date")
		picker.Date = calendarDate(2026, time.December, 15)
		picker.OnChoose = func() { chosen++ }
		return kvitui.Width(ui, kvitui.Px(220), picker)
	})
	openPicker(t, s, picker)
	s.CheckNamed()

	clickNode(s, dayNode(t, s, "Sunday, December 20, 2026"))
	s.Do(func() {
		if !sameDay(picker.Date, calendarDate(2026, time.December, 20)) || picker.Opened() || chosen != 1 {
			t.Errorf("after choosing: Date %v, open %v, OnChoose %d times", picker.Date, picker.Opened(), chosen)
		}
		if n := s.Named("Start date"); n == nil || n.Value != "Dec 20, 2026" {
			t.Errorf("the picker's node is %+v", n)
		}
	})
}

func TestACalendarPickerRangeStaysOpenForItsSecondDay(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Stay")
		picker.Mode = kvitui.CalendarRange
		return kvitui.Width(ui, kvitui.Px(280), picker)
	})
	openPicker(t, s, picker)

	clickNode(s, dayNode(t, s, "Wednesday, December 16, 2026"))
	s.Do(func() {
		if !picker.Opened() || !sameDay(picker.Start, calendarDate(2026, time.December, 16)) || !picker.End.IsZero() {
			t.Errorf("after the first day: open %v, Start %v, End %v", picker.Opened(), picker.Start, picker.End)
		}
	})
	clickNode(s, dayNode(t, s, "Sunday, December 20, 2026"))
	s.Do(func() {
		if picker.Opened() || !sameDay(picker.End, calendarDate(2026, time.December, 20)) {
			t.Errorf("after the second day: open %v, End %v", picker.Opened(), picker.End)
		}
		if n := s.Named("Stay"); n == nil || n.Value != "Dec 16, 2026 – Dec 20, 2026" {
			t.Errorf("the picker's node is %+v", n)
		}
	})
}

func TestACalendarPickerReadsTypedWords(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	chosen := 0
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Start date")
		picker.Date = calendarDate(2026, time.December, 15)
		picker.Max = calendarDate(2026, time.December, 20)
		picker.OnChoose = func() { chosen++ }
		return kvitui.Width(ui, kvitui.Px(280), picker)
	})
	s.Sync()

	// Year-first words, taken on Return, are shown back in the field's
	// own form.
	s.Screen.Click(dayNode(t, s, "Start date").Bounds.Center())
	s.Do(func() { picker.SetText("") })
	s.Screen.Type("2026-12-18")
	s.Screen.KeyPress(unison.KeyReturn, 0)
	s.Sync()
	s.Do(func() {
		if !sameDay(picker.Date, calendarDate(2026, time.December, 18)) || chosen != 1 {
			t.Errorf("after typing: Date %v, OnChoose %d times", picker.Date, chosen)
		}
		if words := picker.Text(); words != "Dec 18, 2026" {
			t.Errorf("the field shows %q, want the date in its own form", words)
		}
	})

	// Words that are not a date become the field's error and leave the
	// choice as it was.
	s.Do(func() { picker.SetText("tomorrow") })
	s.Screen.KeyPress(unison.KeyReturn, 0)
	s.Sync()
	s.Do(func() {
		if picker.Error == "" || !sameDay(picker.Date, calendarDate(2026, time.December, 18)) {
			t.Errorf("after bad words: error %q, Date %v", picker.Error, picker.Date)
		}
	})

	// A date past the bound is refused in words naming the bound, and
	// empty words clear the choice.
	s.Do(func() { picker.SetText("2026-12-25") })
	s.Screen.KeyPress(unison.KeyReturn, 0)
	s.Sync()
	s.Do(func() {
		if picker.Error != "Enter a date on or before Dec 20, 2026." {
			t.Errorf("past the bound, the error is %q", picker.Error)
		}
		picker.SetText("")
	})
	s.Screen.KeyPress(unison.KeyReturn, 0)
	s.Sync()
	s.Do(func() {
		if !picker.Date.IsZero() || picker.Error != "" {
			t.Errorf("empty words: Date %v, error %q", picker.Date, picker.Error)
		}
	})
}

func TestACalendarClearsItsChoice(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var cal *kvitui.Calendar
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		cal = kvitui.NewCalendar(ui, "Start date")
		cal.Date = calendarDate(2026, time.December, 15)
		return cal
	})
	clickNode(s, s.Named("Clear date"))
	s.Do(func() {
		if !cal.Date.IsZero() {
			t.Errorf("Clear date left Date at %v", cal.Date)
		}
		if n := s.Named("Clear date"); n == nil || !n.Disabled {
			t.Errorf("with nothing chosen, Clear date is not disabled: %+v", n)
		}
	})

}
func TestACalendarPickerClearsItsRange(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s2 := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Stay")
		picker.Mode = kvitui.CalendarRange
		picker.Start = calendarDate(2026, time.December, 16)
		picker.End = calendarDate(2026, time.December, 20)
		return kvitui.Width(ui, kvitui.Px(280), picker)
	})
	openPicker(t, s2, picker)
	clickNode(s2, s2.Named("Clear range"))
	s2.Do(func() {
		if !picker.Start.IsZero() || !picker.End.IsZero() || picker.Opened() {
			t.Errorf("after Clear range: Start %v, End %v, open %v", picker.Start, picker.End, picker.Opened())
		}
		if words := picker.Text(); words != "" {
			t.Errorf("the field still shows %q", words)
		}
	})
}

func TestACalendarJumpsToAMonthAndYear(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var cal *kvitui.Calendar
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		cal = kvitui.NewCalendar(ui, "Start date")
		cal.Date = calendarDate(2026, time.December, 15)
		return cal
	})

	// The month heading opens the months; its buttons step the year.
	clickNode(s, dayNode(t, s, "December 2026"))
	january := dayNode(t, s, "January")
	if january == nil {
		t.Fatal("no January button in the month view")
	}
	clickNode(s, s.Named("Next year"))
	clickNode(s, january)
	s.Do(func() {
		if !sameDay(cal.ShownMonth(), calendarDate(2027, time.January, 1)) {
			t.Errorf("after jumping: the month shown is %v, want January 2027", cal.ShownMonth())
		}
		if !sameDay(cal.ActiveDay(), calendarDate(2027, time.January, 15)) {
			t.Errorf("the keyboard is on %v, want January 15 2027", cal.ActiveDay())
		}
	})
	if f := s.Focused(); f == nil || f.Name != "Friday, January 15, 2027" {
		t.Errorf("the keyboard is on %+v", f)
	}

	// Escape in the months returns to the days with nothing chosen anew.
	clickNode(s, dayNode(t, s, "January 2027"))
	s.Screen.KeyPress(unison.KeyEscape, 0)
	s.Sync()
	s.Do(func() {
		if !sameDay(cal.ShownMonth(), calendarDate(2027, time.January, 1)) {
			t.Errorf("Escape changed the month shown to %v", cal.ShownMonth())
		}
	})
	dayNode(t, s, "Friday, January 15, 2027")
}

func TestACalendarInGermanWritesAndReadsGermanDates(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		ui.Locale = language.German
		picker = kvitui.NewCalendarPicker(ui, "Start date")
		picker.Date = calendarDate(2026, time.December, 15)
		return kvitui.Column(ui, kvitui.SizeSpace,
			kvitui.Width(ui, kvitui.Px(280), picker),
			kvitui.NewCalendar(ui, "Start date"))
	})
	// Tuesday, December 15 2026, by its whole German date; the field
	// shows the short German form.
	dayNode(t, s, "Dienstag, 15. Dezember 2026")
	dayNode(t, s, "Dezember 2026")
	s.Do(func() {
		var field *accessibility.Node
		for _, n := range s.Nodes(role.TextField) {
			if n.Name == "Start date" {
				field = n
			}
		}
		if field == nil || field.Value != "15. Dez 2026" {
			t.Errorf("the field's node is %+v", field)
		}
	})

	// Typed German words, named and numeric, are read. The click goes to
	// the field itself, found by its role: the calendar under it carries
	// the same name here.
	var fieldNode *accessibility.Node
	for _, n := range s.Nodes(role.TextField) {
		if n.Name == "Start date" {
			fieldNode = n
		}
	}
	if fieldNode == nil {
		t.Fatal("no text field named Start date")
	}
	s.Screen.Click(fieldNode.Bounds.Center())
	s.Do(func() { picker.SetText("") })
	s.Screen.Type("20. Dezember 2026")
	s.Screen.KeyPress(unison.KeyReturn, 0)
	s.Sync()
	s.Do(func() {
		if !sameDay(picker.Date, calendarDate(2026, time.December, 20)) {
			t.Errorf("after German words: Date is %v", picker.Date)
		}
		picker.SetText("")
	})
	s.Screen.Type("21.12.2026")
	s.Screen.KeyPress(unison.KeyReturn, 0)
	s.Sync()
	s.Do(func() {
		if !sameDay(picker.Date, calendarDate(2026, time.December, 21)) {
			t.Errorf("after numeric German words: Date is %v, error %q", picker.Date, picker.Error)
		}
	})
}

func TestACalendarShowsWeekNumbers(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var cal *kvitui.Calendar
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		cal = kvitui.NewCalendar(ui, "Start date")
		cal.WeekNumbers = true
		cal.Date = calendarDate(2026, time.December, 15)
		return cal
	})
	// December 2026 begins in ISO week 49; the row holding December 15
	// is week 51, and its number stands at the row's head.
	words := map[string]bool{}
	for _, n := range s.Tree().Nodes {
		words[n.Name] = true
	}
	for _, want := range []string{"49", "51", "53"} {
		if !words[want] {
			t.Errorf("no week number %s shown yet; words have %v", want, words)
		}
	}
	dayNode(t, s, "Tuesday, December 15, 2026")
	s.Do(func() {
		if !cal.WeekNumbers {
			t.Errorf("week numbers were turned off")
		}
	})
}

func TestACalendarShowsTwoMonthsAndPicksAcrossThem(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var cal *kvitui.Calendar
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		cal = kvitui.NewCalendar(ui, "Stay")
		cal.Mode = kvitui.CalendarRange
		cal.TwoMonths = true
		cal.Date = calendarDate(2026, time.December, 15)
		cal.Start = calendarDate(2026, time.December, 30)
		cal.End = calendarDate(2027, time.January, 2)
		return cal
	})
	// Both months stand together, each titled, and the boundary days
	// appear once: January 2 in its own month, not muted in December's.
	dayNode(t, s, "December 2026")
	dayNode(t, s, "January 2027")
	dayNode(t, s, "Saturday, January 2, 2027, end of range")
	clickNode(s, dayNode(t, s, "Wednesday, December 30, 2026, start of range"))
	clickNode(s, dayNode(t, s, "Saturday, January 2, 2027"))
	s.Do(func() {
		if !sameDay(cal.Start, calendarDate(2026, time.December, 30)) ||
			!sameDay(cal.End, calendarDate(2027, time.January, 2)) {
			t.Errorf("range across the pair: Start %v, End %v", cal.Start, cal.End)
		}
		if !sameDay(cal.ShownMonth(), calendarDate(2026, time.December, 1)) {
			t.Errorf("the pair shifted to %v", cal.ShownMonth())
		}
	})
}

func TestACalendarPresetsChooseTheirRanges(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Stay")
		picker.Mode = kvitui.CalendarRange
		picker.ShowPresets = true
		return kvitui.Width(ui, kvitui.Px(320), picker)
	})
	openPicker(t, s, picker)
	clickNode(s, s.Named("Last 7 days"))
	now := calendarDate(2026, time.December, 27)
	s.Do(func() {
		if picker.Opened() {
			t.Errorf("the popover stayed open after a preset")
		}
		if !sameDay(picker.Start, now.AddDate(0, 0, -6)) || !sameDay(picker.End, now) {
			t.Errorf("Last 7 days chose %v to %v, today is %v", picker.Start, picker.End, now)
		}
	})

	// This week follows the week's first day, Sunday here.
	openPicker(t, s, picker)
	clickNode(s, s.Named("This week"))
	back := (int(now.Weekday()) - int(time.Sunday) + 7) % 7
	s.Do(func() {
		if !sameDay(picker.Start, now.AddDate(0, 0, -back)) ||
			!sameDay(picker.End, now.AddDate(0, 0, -back+6)) {
			t.Errorf("This week chose %v to %v", picker.Start, picker.End)
		}
		if n := s.Named("This week"); n != nil && n.Checked != check.On {
			// The popover is closed; checked state is read on reopening.
			_ = n
		}
	})
	openPicker(t, s, picker)
	if n := s.Named("This week"); n == nil || n.Checked != check.On {
		t.Errorf("the chosen preset is not marked: %+v", n)
	}
	s.Do(func() { picker.Close() })
}

func TestACalendarPickerCarriesATimeOfDay(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	chosen := 0
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Appointment")
		picker.ShowTime = true
		picker.Date = time.Date(2026, time.December, 15, 14, 30, 0, 0, time.Local)
		picker.OnChoose = func() { chosen++ }
		return kvitui.Width(ui, kvitui.Px(320), picker)
	})
	s.Do(func() {
		if n := s.Named("Appointment"); n == nil || n.Value != "Dec 15, 2026 2:30 PM" {
			t.Errorf("the field's node is %+v", n)
		}
	})

	// Typed words with a time are taken, and shown in the field's form.
	s.Screen.Click(dayNode(t, s, "Appointment").Bounds.Center())
	s.Do(func() { picker.SetText("") })
	s.Screen.Type("2026-12-18 9:05")
	s.Screen.KeyPress(unison.KeyReturn, 0)
	s.Sync()
	s.Do(func() {
		want := time.Date(2026, time.December, 18, 9, 5, 0, 0, time.Local)
		if !picker.Date.Equal(want) || chosen != 1 {
			t.Errorf("after typed time: Date is %v, OnChoose %d times", picker.Date, chosen)
		}
		if words := picker.Text(); words != "Dec 18, 2026 9:05 AM" {
			t.Errorf("the field shows %q", words)
		}
	})

	// In the popover a day can be picked without losing the time, the
	// minute stepped, and Done closes it.
	openPicker(t, s, picker)
	clickNode(s, dayNode(t, s, "Sunday, December 20, 2026"))
	s.Do(func() {
		if !picker.Opened() {
			t.Fatal("the popover closed on the day, where the time is still to set")
		}
		if !sameDay(picker.Date, calendarDate(2026, time.December, 20)) || picker.Date.Hour() != 9 || picker.Date.Minute() != 5 {
			t.Errorf("the picked day lost its time: %v", picker.Date)
		}
	})
	clickNode(s, s.Named("Increase minute"))
	s.Do(func() {
		if picker.Date.Minute() != 6 {
			t.Errorf("stepping the minute gave %v", picker.Date)
		}
	})
	clickNode(s, s.Named("Done"))
	s.Do(func() {
		if picker.Opened() {
			t.Errorf("Done left the popover open")
		}
	})
}

func TestACalendarPickerRangeCarriesTwoTimes(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Stay")
		picker.Mode = kvitui.CalendarRange
		picker.ShowTime = true
		return kvitui.Width(ui, kvitui.Px(380), picker)
	})
	s.Screen.Click(dayNode(t, s, "Stay").Bounds.Center())
	s.Screen.Type("Dec 16, 2026 9:00 AM – Dec 20, 2026 5:30 PM")
	s.Screen.KeyPress(unison.KeyReturn, 0)
	s.Sync()
	s.Do(func() {
		if picker.Start.Hour() != 9 || picker.End.Hour() != 17 || picker.End.Minute() != 30 {
			t.Errorf("typed range times: Start %v, End %v", picker.Start, picker.End)
		}
		if words := picker.Text(); words != "Dec 16, 2026 9:00 AM – Dec 20, 2026 5:30 PM" {
			t.Errorf("the field shows %q", words)
		}
	})
}

func TestACalendarMarksDays(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	mark := func(day time.Time) string {
		switch {
		case day.Month() == time.December && day.Day() == 25:
			return "Holiday"
		case day.Weekday() == time.Saturday || day.Weekday() == time.Sunday:
			return "Weekend"
		default:
			return ""
		}
	}
	var cal *kvitui.Calendar
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		cal = kvitui.NewCalendar(ui, "Start date")
		cal.Date = calendarDate(2026, time.December, 15)
		cal.MarkDay = mark
		return cal
	})
	dayNode(t, s, "Friday, December 25, 2026, Holiday")
	dayNode(t, s, "Saturday, December 19, 2026, Weekend")

	// A change in what MarkDay answers is picked up at the next layout.
	s.Do(func() {
		cal.MarkDay = func(day time.Time) string {
			if day.Month() == time.December && day.Day() == 18 {
				return "Deadline"
			}
			return ""
		}
		cal.MarkForLayoutAndRedraw()
	})
	s.Sync()
	dayNode(t, s, "Friday, December 18, 2026, Deadline")
}

func TestACalendarPickerMarksDaysInItsCalendar(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Start date")
		picker.Date = calendarDate(2026, time.December, 15)
		picker.MarkDay = func(day time.Time) string {
			if day.Weekday() == time.Sunday {
				return "Weekend"
			}
			return ""
		}
		return kvitui.Width(ui, kvitui.Px(240), picker)
	})
	openPicker(t, s, picker)
	dayNode(t, s, "Sunday, December 20, 2026, Weekend")
	s.Do(func() { picker.Close() })
}

func TestACalendarShowsCustomPresets(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var cal *kvitui.Calendar
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		cal = kvitui.NewCalendar(ui, "Stay")
		cal.Mode = kvitui.CalendarRange
		cal.CustomPresets = []kvitui.CalendarPreset{
			{Label: "Pay period", Start: calendarDate(2026, time.December, 16), End: calendarDate(2026, time.December, 20)},
			{Label: "New year break", Start: calendarDate(2027, time.January, 1), End: calendarDate(2027, time.January, 3)},
		}
		return cal
	})
	// Custom presets stand without ShowPresets, and choose their ranges.
	clickNode(s, s.Named("Pay period"))
	s.Do(func() {
		if !sameDay(cal.Start, calendarDate(2026, time.December, 16)) ||
			!sameDay(cal.End, calendarDate(2026, time.December, 20)) {
			t.Errorf("Pay period chose %v to %v", cal.Start, cal.End)
		}
	})

	// Changing the presets afterwards rebuilds the row.
	s.Do(func() {
		cal.CustomPresets = []kvitui.CalendarPreset{
			{Label: "Ski week", Start: calendarDate(2027, time.February, 8), End: calendarDate(2027, time.February, 12)},
		}
		cal.MarkForLayoutAndRedraw()
	})
	s.Sync()
	if n := s.Named("Pay period"); n != nil {
		t.Errorf("Pay period is still shown after the presets changed")
	}
	clickNode(s, s.Named("Ski week"))
	s.Do(func() {
		if !sameDay(cal.Start, calendarDate(2027, time.February, 8)) ||
			!sameDay(cal.End, calendarDate(2027, time.February, 12)) {
			t.Errorf("Ski week chose %v to %v", cal.Start, cal.End)
		}
	})
}

func TestACalendarPickerStepsTimeByTheQuarterHour(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Appointment")
		picker.ShowTime = true
		picker.MinuteStep = 15
		picker.Date = time.Date(2026, time.December, 18, 9, 7, 0, 0, time.Local)
		return kvitui.Width(ui, kvitui.Px(320), picker)
	})
	openPicker(t, s, picker)
	// The minute stepper stands on the nearest quarter, 9:00 for 9:07;
	// stepping from there goes by quarters.
	clickNode(s, s.Named("Increase minute"))
	s.Do(func() {
		if picker.Date.Hour() != 9 || picker.Date.Minute() != 15 {
			t.Errorf("one step from 9:07 gave %v, want 9:15", picker.Date)
		}
	})
	clickNode(s, s.Named("Increase minute"))
	clickNode(s, s.Named("Increase minute"))
	clickNode(s, s.Named("Increase minute"))
	// The third of those steps carried past the last quarter into the
	// next hour at its start.
	s.Do(func() {
		if picker.Date.Hour() != 10 || picker.Date.Minute() != 0 {
			t.Errorf("three more steps gave %v, want 10:00", picker.Date)
		}
	})
	clickNode(s, s.Named("Decrease minute"))
	s.Do(func() {
		if picker.Date.Hour() != 9 || picker.Date.Minute() != 45 {
			t.Errorf("stepping back from 10:00 gave %v, want 9:45", picker.Date)
		}
	})
	s.Do(func() { picker.Close() })
}

func TestACalendarPickerMinuteStepThatDoesNotDivideTheHourStepsByOne(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Appointment")
		picker.ShowTime = true
		picker.MinuteStep = 7
		picker.Date = time.Date(2026, time.December, 18, 9, 5, 0, 0, time.Local)
		return kvitui.Width(ui, kvitui.Px(320), picker)
	})
	openPicker(t, s, picker)
	clickNode(s, s.Named("Increase minute"))
	s.Do(func() {
		if picker.Date.Minute() != 6 {
			t.Errorf("a step of 7 minutes gave %v, want 9:06", picker.Date)
		}
	})
	s.Do(func() { picker.Close() })
}

func TestACalendarWithSundaysOff(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var cal *kvitui.Calendar
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		cal = kvitui.NewCalendar(ui, "Start date")
		cal.DisabledWeekdays = []time.Weekday{time.Sunday}
		cal.Date = calendarDate(2026, time.December, 19) // a Saturday
		return cal
	})
	sunday := dayNode(t, s, "Sunday, December 20, 2026")
	if !sunday.Disabled {
		t.Errorf("Sunday is not disabled: %+v", sunday)
	}
	clickNode(s, sunday)
	s.Do(func() {
		if !sameDay(cal.Date, calendarDate(2026, time.December, 19)) {
			t.Errorf("Sunday was chosen: %v", cal.Date)
		}
	})

	// Right from Saturday steps past Sunday to Monday.
	clickNode(s, dayNode(t, s, "Saturday, December 19, 2026"))
	s.Screen.KeyPress(unison.KeyRight, 0)
	if f := s.Focused(); f == nil || f.Name != "Monday, December 21, 2026" {
		t.Errorf("Right from Saturday put the keyboard on %+v", f)
	}
	s.Screen.KeyPress(unison.KeyReturn, 0)
	s.Sync()
	s.Do(func() {
		if !sameDay(cal.Date, calendarDate(2026, time.December, 21)) {
			t.Errorf("Return chose %v, want Monday December 21", cal.Date)
		}
	})

	// A range whose ends fall on Sundays lands on Mondays and Saturdays.
	s.Do(func() {
		cal.Mode = kvitui.CalendarRange
		cal.ChooseRange(calendarDate(2026, time.December, 20), calendarDate(2026, time.December, 27))
	})
	s.Do(func() {
		if !sameDay(cal.Start, calendarDate(2026, time.December, 21)) ||
			!sameDay(cal.End, calendarDate(2026, time.December, 26)) {
			t.Errorf("range ends landed on %v to %v", cal.Start, cal.End)
		}
	})
}

func TestACalendarPickerRefusesATypedWeekdayOff(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Start date")
		picker.DisabledWeekdays = []time.Weekday{time.Sunday}
		picker.Date = calendarDate(2026, time.December, 19)
		return kvitui.Width(ui, kvitui.Px(280), picker)
	})
	s.Screen.Click(dayNode(t, s, "Start date").Bounds.Center())
	s.Do(func() { picker.SetText("") })
	s.Screen.Type("Dec 20, 2026") // a Sunday
	s.Screen.KeyPress(unison.KeyReturn, 0)
	s.Sync()
	s.Do(func() {
		if picker.Error != "Sundays cannot be chosen." {
			t.Errorf("the error is %q", picker.Error)
		}
		if !sameDay(picker.Date, calendarDate(2026, time.December, 19)) {
			t.Errorf("the choice changed to %v", picker.Date)
		}
	})
}

func TestACalendarShowsAMarksLegend(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var cal *kvitui.Calendar
	weekends := true
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		cal = kvitui.NewCalendar(ui, "Start date")
		cal.ShowMarkLegend = true
		cal.Date = calendarDate(2026, time.December, 15)
		cal.MarkDay = func(day time.Time) string {
			switch {
			case day.Month() == time.December && day.Day() == 25:
				return "Holiday"
			case weekends && (day.Weekday() == time.Saturday || day.Weekday() == time.Sunday):
				return "Weekend"
			default:
				return ""
			}
		}
		return cal
	})
	// The legend names each mark on show, in words.
	found := map[string]bool{}
	for _, n := range s.Nodes(role.Label) {
		found[n.Name] = true
	}
	if !found["Weekend"] || !found["Holiday"] {
		t.Errorf("the legend does not name both marks: %v", found)
	}

	// A month with no marks shows no legend row.
	s.Do(func() {
		weekends = false
		cal.MarkDay = func(time.Time) string { return "" }
		cal.MarkForLayoutAndRedraw()
	})
	s.Sync()
	for _, n := range s.Nodes(role.Label) {
		if n.Name == "Weekend" {
			t.Errorf("the legend still stands with nothing marked")
		}
	}
}

func TestACalendarPickerCarriesSeconds(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Departure")
		picker.ShowTime = true
		picker.ShowSeconds = true
		picker.Date = time.Date(2026, time.December, 15, 14, 30, 15, 0, time.Local)
		return kvitui.Width(ui, kvitui.Px(380), picker)
	})
	s.Do(func() {
		if n := s.Named("Departure"); n == nil || n.Value != "Dec 15, 2026 2:30:15 PM" {
			t.Errorf("the field's node is %+v", n)
		}
	})

	// Typed seconds are kept, and the seconds stepper steps them.
	s.Screen.Click(dayNode(t, s, "Departure").Bounds.Center())
	s.Do(func() { picker.SetText("") })
	s.Screen.Type("2026-12-18 9:05:40")
	s.Screen.KeyPress(unison.KeyReturn, 0)
	s.Sync()
	s.Do(func() {
		if picker.Date.Second() != 40 {
			t.Errorf("typed seconds: Date is %v", picker.Date)
		}
	})
	openPicker(t, s, picker)
	clickNode(s, s.Named("Increase second"))
	s.Do(func() {
		if picker.Date.Second() != 41 || picker.Date.Minute() != 5 {
			t.Errorf("stepping seconds gave %v", picker.Date)
		}
	})
	s.Do(func() { picker.Close() })
}

func TestACalendarPickerLetsSecondsGoWithoutShowSeconds(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var plain *kvitui.CalendarPicker
	s2 := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		plain = kvitui.NewCalendarPicker(ui, "Departure")
		plain.ShowTime = true
		return kvitui.Width(ui, kvitui.Px(320), plain)
	})
	s2.Screen.Click(dayNode(t, s2, "Departure").Bounds.Center())
	s2.Screen.Type("2026-12-18 9:05:40")
	s2.Screen.KeyPress(unison.KeyReturn, 0)
	s2.Sync()
	s2.Do(func() {
		if plain.Date.Second() != 0 {
			t.Errorf("seconds without ShowSeconds: Date is %v", plain.Date)
		}
	})
}

func TestACalendarPickerStepsSecondsByFive(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Departure")
		picker.ShowTime = true
		picker.ShowSeconds = true
		picker.SecondStep = 5
		picker.Date = time.Date(2026, time.December, 18, 9, 5, 37, 0, time.Local)
		return kvitui.Width(ui, kvitui.Px(380), picker)
	})
	openPicker(t, s, picker)
	// The seconds stepper stands on the nearest five, 35 for 37;
	// stepping goes by fives.
	clickNode(s, s.Named("Increase second"))
	s.Do(func() {
		if picker.Date.Second() != 40 {
			t.Errorf("one step from :37 gave %v, want :40", picker.Date)
		}
	})
	clickNode(s, s.Named("Decrease second"))
	s.Do(func() {
		if picker.Date.Second() != 35 {
			t.Errorf("stepping back gave %v, want :35", picker.Date)
		}
	})
	s.Do(func() { picker.Close() })
}

func TestACalendarHighlightsThisWeek(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	now := calendarDate(2026, time.December, 27)
	today := calendarDate(now.Year(), now.Month(), now.Day())
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		cal := kvitui.NewCalendar(ui, "Start date")
		cal.HighlightThisWeek = true
		cal.Date = today
		return cal
	})
	// Today is named today, the rest of its week this week, and the
	// next week is neither.
	dayNode(t, s, today.Format("Monday, January 2, 2006")+", today")
	nextWeek := today.AddDate(0, 0, 7)
	// Fails the test if the day is told it stands in this week.
	if n := dayNode(t, s, nextWeek.Format("Monday, January 2, 2006")); strings.Contains(n.Name, "this week") {
		t.Errorf("next week's day is told this week: %q", n.Name)
	}
	// The week start (Sunday here) is in it, unless it is today itself.
	if today.Weekday() != time.Sunday {
		back := (int(today.Weekday()) - int(time.Sunday) + 7) % 7
		dayNode(t, s, today.AddDate(0, 0, -back).Format("Monday, January 2, 2006")+", this week")
	}
}

func TestACalendarMarksASpanOfDays(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var cal *kvitui.Calendar
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		cal = kvitui.NewCalendar(ui, "Start date")
		cal.ShowMarkLegend = true
		cal.Date = calendarDate(2026, time.December, 15)
		// Ends the wrong way round, as an app's stored trip may hold them.
		cal.MarkedSpans = []kvitui.CalendarSpan{
			{Label: "Winter trip", Start: calendarDate(2026, time.December, 27), End: calendarDate(2026, time.December, 24)},
		}
		cal.MarkDay = func(day time.Time) string {
			if day.Month() == time.December && day.Day() == 25 {
				return "Holiday"
			}
			return ""
		}
		return cal
	})
	// Every day of the span takes the span's label, ahead of MarkDay's
	// Holiday on the 25th, and the legend names it.
	dayNode(t, s, "Thursday, December 24, 2026, Winter trip")
	dayNode(t, s, "Friday, December 25, 2026, Winter trip")
	dayNode(t, s, "Sunday, December 27, 2026, Winter trip, today")
	found := false
	for _, n := range s.Nodes(role.Label) {
		if n.Name == "Winter trip" {
			found = true
		}
	}
	if !found {
		t.Errorf("the legend does not name the span")
	}
	_ = cal
}

func TestACalendarSpansCarryTheirToneAndShape(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		cal := kvitui.NewCalendar(ui, "Start date")
		cal.ShowMarkLegend = true
		cal.Date = calendarDate(2026, time.December, 15)
		cal.MarkedSpans = []kvitui.CalendarSpan{
			{Label: "Winter trip", Tone: kvitui.ToneWarning, Shape: kvitui.ShapeDiamond,
				Start: calendarDate(2026, time.December, 24), End: calendarDate(2026, time.December, 27)},
			{Label: "On call", Tone: kvitui.ToneInfo, Shape: kvitui.ShapeSquare,
				Start: calendarDate(2026, time.December, 14), End: calendarDate(2026, time.December, 18)},
		}
		return cal
	})
	dayNode(t, s, "Friday, December 25, 2026, Winter trip")
	dayNode(t, s, "Tuesday, December 15, 2026, On call")
	labels := map[string]bool{}
	for _, n := range s.Nodes(role.Label) {
		labels[n.Name] = true
	}
	if !labels["Winter trip"] || !labels["On call"] {
		t.Errorf("the legend does not name both spans: %v", labels)
	}
}

func TestACalendarPickerStepsMinutesByTenAndTogglesAMPM(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Appointment")
		picker.ShowTime = true
		picker.MinuteStep = 10
		picker.Date = time.Date(2026, time.December, 18, 9, 5, 0, 0, time.Local)
		return kvitui.Width(ui, kvitui.Px(360), picker)
	})
	openPicker(t, s, picker)
	clickNode(s, s.Named("Increase minute"))
	s.Do(func() {
		if picker.Date.Hour() != 9 || picker.Date.Minute() != 20 {
			t.Errorf("one step of ten from 9:05 gave %v, want 9:20", picker.Date)
		}
	})

	// The AM button is a toggle: pressing it sets the afternoon.
	am := s.Named("AM")
	if am == nil || am.Checked != check.Off {
		t.Fatalf("the AM toggle's node is %+v", am)
	}
	clickNode(s, am)
	s.Do(func() {
		if picker.Date.Hour() != 21 || picker.Date.Minute() != 20 {
			t.Errorf("after the toggle: %v, want 21:20", picker.Date)
		}
	})
	if pm := s.Named("PM"); pm == nil || pm.Checked != check.On {
		t.Errorf("the PM toggle's node is %+v", pm)
	}
	s.Do(func() { picker.Close() })
}

func TestACalendarAndItsPickerShowTheDayOfYear(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Start date")
		picker.ShowDayOfYear = true
		picker.Date = calendarDate(2026, time.December, 15)
		return kvitui.Width(ui, kvitui.Px(320), picker)
	})
	s.Do(func() {
		if n := s.Named("Start date"); n == nil || n.Value != "Dec 15, 2026 · day 349" {
			t.Errorf("the field's node is %+v", n)
		}
	})
	// The field's own words, taken again, are read without an error.
	s.Screen.Click(dayNode(t, s, "Start date").Bounds.Center())
	s.Screen.KeyPress(unison.KeyReturn, 0)
	s.Sync()
	s.Do(func() {
		if picker.Error != "" || !sameDay(picker.Date, calendarDate(2026, time.December, 15)) {
			t.Errorf("retaking the shown words: error %q, Date %v", picker.Error, picker.Date)
		}
	})
}

func TestACalendarStatesTheChosenDaysOfTheYear(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		cal := kvitui.NewCalendar(ui, "Stay")
		cal.Mode = kvitui.CalendarRange
		cal.ShowDayOfYear = true
		cal.Start = calendarDate(2026, time.December, 16)
		cal.End = calendarDate(2026, time.December, 20)
		return cal
	})
	found := false
	for _, n := range s.Nodes(role.Label) {
		if n.Name == "Days 350–354" {
			found = true
		}
	}
	if !found {
		t.Errorf("no Days 350–354 in the footer")
	}
}

func TestACalendarPageDownFromJanuary31LandsInFebruary(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var cal *kvitui.Calendar
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		cal = kvitui.NewCalendar(ui, "Start date")
		cal.Date = calendarDate(2027, time.January, 31)
		return cal
	})
	clickNode(s, dayNode(t, s, "Sunday, January 31, 2027"))
	s.Screen.KeyPress(unison.KeyPageDown, 0)
	if f := s.Focused(); f == nil || f.Name != "Sunday, February 28, 2027" {
		t.Errorf("Page Down from January 31 put the keyboard on %+v", f)
	}
	s.Screen.KeyPress(unison.KeyReturn, 0)
	s.Sync()
	s.Do(func() {
		if !sameDay(cal.Date, calendarDate(2027, time.February, 28)) {
			t.Errorf("Date is %v, want February 28 2027", cal.Date)
		}
	})
}

func TestACalendarPickerSnappedStepsDoNotMoveBackwards(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Appointment")
		picker.ShowTime = true
		picker.MinuteStep = 15
		picker.Date = time.Date(2026, time.December, 18, 9, 58, 0, 0, time.Local)
		return kvitui.Width(ui, kvitui.Px(360), picker)
	})
	openPicker(t, s, picker)
	// The stepper stands on the last quarter of the hour; one more
	// step carries into the next hour at its start, never backwards.
	clickNode(s, s.Named("Increase minute"))
	s.Do(func() {
		if picker.Date.Hour() != 10 || picker.Date.Minute() != 0 {
			t.Errorf("one step up from 9:58 gave %v, want 10:00", picker.Date)
		}
	})
	clickNode(s, s.Named("Decrease minute"))
	s.Do(func() {
		if picker.Date.Hour() != 9 || picker.Date.Minute() != 45 {
			t.Errorf("one step down from 10:00 gave %v, want 9:45", picker.Date)
		}
	})
	s.Do(func() { picker.Close() })
}

func TestACalendarPickerSnappedSecondsDoNotMoveBackwards(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Appointment")
		picker.ShowTime = true
		picker.ShowSeconds = true
		picker.SecondStep = 15
		picker.Date = time.Date(2026, time.December, 18, 9, 5, 58, 0, time.Local)
		return kvitui.Width(ui, kvitui.Px(420), picker)
	})
	openPicker(t, s, picker)
	// One more step carries into the next minute at its start.
	clickNode(s, s.Named("Increase second"))
	s.Do(func() {
		if picker.Date.Hour() != 9 || picker.Date.Minute() != 6 || picker.Date.Second() != 0 {
			t.Errorf("one step up from 9:05:58 gave %v, want 9:06:00", picker.Date)
		}
	})
	clickNode(s, s.Named("Decrease second"))
	s.Do(func() {
		if picker.Date.Hour() != 9 || picker.Date.Minute() != 5 || picker.Date.Second() != 45 {
			t.Errorf("one step down from 9:06:00 gave %v, want 9:05:45", picker.Date)
		}
	})
	s.Do(func() { picker.Close() })
}

func TestACalendarReversedCustomPresetKeepsItsRange(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var cal *kvitui.Calendar
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		cal = kvitui.NewCalendar(ui, "Stay")
		cal.Mode = kvitui.CalendarRange
		cal.CustomPresets = []kvitui.CalendarPreset{
			{Label: "Backwards", Start: calendarDate(2026, time.December, 20), End: calendarDate(2026, time.December, 16)},
		}
		return cal
	})
	clickNode(s, s.Named("Backwards"))
	s.Do(func() {
		if !sameDay(cal.Start, calendarDate(2026, time.December, 16)) ||
			!sameDay(cal.End, calendarDate(2026, time.December, 20)) {
			t.Errorf("reversed preset chose %v to %v", cal.Start, cal.End)
		}
	})
}

func TestPresetsWithNoChoosableDayAreDisabled(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) })) // a Sunday
	var cal *kvitui.Calendar
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		cal = kvitui.NewCalendar(ui, "Stay")
		cal.Mode = kvitui.CalendarRange
		cal.ShowPresets = true
		cal.DisabledWeekdays = []time.Weekday{time.Sunday}
		return cal
	})
	if n := s.Named("Today"); n == nil || !n.Disabled {
		t.Errorf("the Today preset on a Sunday off is not disabled: %+v", n)
	}
	// With every weekday off, ChooseRange chooses nothing.
	s.Do(func() {
		cal.DisabledWeekdays = []time.Weekday{time.Sunday, time.Monday, time.Tuesday, time.Wednesday, time.Thursday, time.Friday, time.Saturday}
		cal.ChooseRange(calendarDate(2026, time.December, 16), calendarDate(2026, time.December, 20))
	})
	s.Do(func() {
		if !cal.Start.IsZero() || !cal.End.IsZero() {
			t.Errorf("a range with every weekday off chose %v to %v", cal.Start, cal.End)
		}
	})
}

func TestACalendarBoundsCompareDaysAcrossZones(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Start date")
		picker.Max = time.Date(2026, time.December, 20, 0, 0, 0, 0, time.UTC)
		picker.Date = calendarDate(2026, time.December, 15)
		return kvitui.Width(ui, kvitui.Px(280), picker)
	})
	openPicker(t, s, picker)
	n := dayNode(t, s, "Sunday, December 20, 2026")
	if n.Disabled {
		t.Errorf("December 20 local is disabled by a UTC latest date of December 20")
	}
	clickNode(s, n)
	s.Do(func() {
		if !sameDay(picker.Date, calendarDate(2026, time.December, 20)) {
			t.Errorf("choosing December 20 gave %v", picker.Date)
		}
	})
}

func TestACalendarWithOnlyADistantMonthAvailableOpensThere(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var cal *kvitui.Calendar
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		cal = kvitui.NewCalendar(ui, "Start date")
		cal.Min = calendarDate(2028, time.December, 1)
		cal.Max = calendarDate(2028, time.December, 31)
		return cal
	})
	s.Do(func() {
		if !sameDay(cal.ShownMonth(), calendarDate(2028, time.December, 1)) {
			t.Errorf("the month shown is %v, want December 2028", cal.ShownMonth())
		}
	})
	// December 2028 is the only month there is: both steps are dimmed,
	// and its days can be chosen.
	if n := s.Named("Next month"); n == nil || !n.Disabled {
		t.Errorf("Next month from the only available month is not disabled: %+v", n)
	}
	dayNode(t, s, "Friday, December 15, 2028")
}

func TestAReenabledCalendarKeepsItsRestrictions(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var cal *kvitui.Calendar
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		cal = kvitui.NewCalendar(ui, "Stay")
		cal.Mode = kvitui.CalendarRange
		cal.Min = calendarDate(2026, time.December, 10)
		cal.DisabledWeekdays = []time.Weekday{time.Sunday}
		cal.CustomPresets = []kvitui.CalendarPreset{
			{Label: "Early", Start: calendarDate(2026, time.November, 1), End: calendarDate(2026, time.November, 5)},
		}
		cal.Start = calendarDate(2026, time.December, 15)
		return cal
	})
	s.Do(func() { cal.SetEnabled(false) })
	s.Sync()
	if n := s.Named("December 2026"); n == nil || !n.Disabled {
		t.Errorf("the month heading is not disabled while the calendar is: %+v", n)
	}
	s.Do(func() { cal.SetEnabled(true) })
	s.Sync()
	if n := dayNode(t, s, "Sunday, December 20, 2026"); !n.Disabled {
		t.Errorf("Sunday is choosable again after re-enabling")
	}
	if n := s.Named("Previous month"); n == nil || !n.Disabled {
		// Min is in the shown month, so stepping back is impossible.
		t.Errorf("Previous month is not disabled at the earliest month: %+v", n)
	}
	if n := s.Named("Early"); n == nil || !n.Disabled {
		t.Errorf("the wholly-outside preset is not disabled after re-enabling: %+v", n)
	}
}

func TestChooseTodaySaysWhyTodayCannotBeChosen(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) })) // a Sunday
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		cal := kvitui.NewCalendar(ui, "Start date")
		cal.DisabledWeekdays = []time.Weekday{time.Sunday}
		return cal
	})
	n := s.Named("Choose today")
	if n == nil || !n.Disabled {
		t.Fatalf("Choose today on a Sunday off is not disabled: %+v", n)
	}
	if !strings.Contains(n.Description, "Sunday") {
		t.Errorf("its description %q does not say why", n.Description)
	}
}

func TestACalendarSpanWithoutAnEndMarksItsStartDay(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		cal := kvitui.NewCalendar(ui, "Start date")
		cal.Date = calendarDate(2026, time.December, 15)
		cal.MarkedSpans = []kvitui.CalendarSpan{{Label: "Dentist", Start: calendarDate(2026, time.December, 18)}}
		return cal
	})
	dayNode(t, s, "Friday, December 18, 2026, Dentist")
	dayNode(t, s, "Thursday, December 17, 2026")
	dayNode(t, s, "Monday, December 14, 2026")
}

func TestADisabledPresetNeverAppearsChosen(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var cal *kvitui.Calendar
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		cal = kvitui.NewCalendar(ui, "Stay")
		cal.Mode = kvitui.CalendarRange
		cal.Min = calendarDate(2026, time.December, 15)
		cal.CustomPresets = []kvitui.CalendarPreset{
			{Label: "Early", Start: calendarDate(2026, time.December, 1), End: calendarDate(2026, time.December, 5)},
		}
		cal.Start = calendarDate(2026, time.December, 15)
		cal.End = calendarDate(2026, time.December, 15)
		return cal
	})
	_ = cal
	if n := s.Named("Early"); n == nil || n.Checked == check.On {
		t.Errorf("the disabled preset appears chosen: %+v", n)
	}
}

func TestAnOpenPickerFollowsLimitsChangedWhileOpen(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	calls := 0
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Stay")
		picker.Mode = kvitui.CalendarRange
		picker.OnChoose = func() {
			calls++
			if calls == 1 {
				picker.Max = calendarDate(2026, time.December, 20)
			}
		}
		return kvitui.Width(ui, kvitui.Px(320), picker)
	})
	openPicker(t, s, picker)
	clickNode(s, dayNode(t, s, "Wednesday, December 16, 2026"))
	clickNode(s, dayNode(t, s, "Wednesday, December 23, 2026"))
	s.Do(func() {
		if !picker.End.IsZero() {
			t.Errorf("December 23 was accepted after December 20 became the latest date: End %v", picker.End)
		}
		clickNode(s, dayNode(t, s, "Sunday, December 20, 2026"))
		_ = picker
	})
	s.Do(func() {
		if !sameDay(picker.End, calendarDate(2026, time.December, 20)) {
			t.Errorf("December 20, the new latest date, gave End %v", picker.End)
		}
	})
}

func TestDisablingAnOpenPickerClosesItsCalendar(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Start date")
		picker.Date = calendarDate(2026, time.December, 15)
		return kvitui.Width(ui, kvitui.Px(280), picker)
	})
	openPicker(t, s, picker)
	s.Do(func() { picker.SetEnabled(false) })
	s.Sync()
	s.Do(func() {
		if picker.Opened() {
			t.Errorf("the calendar stayed open after the picker was disabled")
		}
	})
}

func TestARangeCompletedOnOneDayDoesNotEndBeforeItStarts(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Stay")
		picker.Mode = kvitui.CalendarRange
		picker.ShowTime = true
		picker.Start = time.Date(2026, time.December, 16, 17, 0, 0, 0, time.Local)
		picker.End = time.Date(2026, time.December, 20, 9, 0, 0, 0, time.Local)
		return kvitui.Width(ui, kvitui.Px(380), picker)
	})
	openPicker(t, s, picker)
	clickNode(s, dayNode(t, s, "Wednesday, December 16, 2026, start of range"))
	s.Do(func() {
		if !picker.Start.IsZero() && !picker.End.IsZero() {
			t.Errorf("one press completed the range: %v to %v", picker.Start, picker.End)
		}
	})
	clickNode(s, dayNode(t, s, "Wednesday, December 16, 2026, start of range"))
	s.Do(func() {
		if !picker.End.Equal(picker.Start) {
			t.Errorf("choosing the start day again gave %v to %v", picker.Start, picker.End)
		}
	})
}

func TestOpeningAPickerKeepsTheAppsNewerDate(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Start date")
		picker.Date = calendarDate(2026, time.December, 15)
		return kvitui.Width(ui, kvitui.Px(280), picker)
	})
	s.Do(func() {
		picker.Date = calendarDate(2026, time.December, 16)
		s.Do(func() { picker.Open() })
	})
	s.Sync()
	s.Do(func() {
		if !sameDay(picker.Date, calendarDate(2026, time.December, 16)) {
			t.Errorf("opening restored Date to %v, want December 16", picker.Date)
		}
	})
	s.Do(func() { picker.Close() })
}

func TestATabThroughAnUnfinishedRangeIsNoError(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Stay")
		picker.Mode = kvitui.CalendarRange
		picker.Start = calendarDate(2026, time.December, 16)
		return kvitui.Width(ui, kvitui.Px(320), picker)
	})
	s.Screen.Click(dayNode(t, s, "Stay").Bounds.Center())
	s.Screen.KeyPress(unison.KeyTab, 0)
	s.Sync()
	s.Do(func() {
		if picker.Error != "" {
			t.Errorf("tabbing away from a half-chosen range: error %q", picker.Error)
		}
		if !sameDay(picker.Start, calendarDate(2026, time.December, 16)) {
			t.Errorf("Start changed to %v", picker.Start)
		}
	})
}

func TestChoosingANextMonthsDayKeepsTheKeyboardOnIt(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		cal := kvitui.NewCalendar(ui, "Start date")
		cal.Date = calendarDate(2026, time.December, 15)
		return cal
	})
	clickNode(s, dayNode(t, s, "Friday, January 1, 2027"))
	if f := s.Focused(); f == nil || f.Name != "Friday, January 1, 2027" {
		t.Errorf("the keyboard is on %+v, want January 1", f)
	}
	s.Screen.KeyPress(unison.KeyRight, 0)
	if f := s.Focused(); f == nil || f.Name != "Saturday, January 2, 2027" {
		t.Errorf("Right then put the keyboard on %+v, want January 2", f)
	}
}

func TestTypedNegativeAndNonexistentTimesAreRefused(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Appointment")
		picker.ShowTime = true
		return kvitui.Width(ui, kvitui.Px(340), picker)
	})
	s.Screen.Click(dayNode(t, s, "Appointment").Bounds.Center())
	s.Screen.Type("2026-12-15 00:-5")
	s.Screen.KeyPress(unison.KeyReturn, 0)
	s.Sync()
	s.Do(func() {
		if picker.Error == "" || !picker.Date.IsZero() {
			t.Errorf("negative minutes: error %q, Date %v", picker.Error, picker.Date)
		}
	})

	loc, err := time.LoadLocation("America/Chicago")
	if err != nil {
		t.Skip(err)
	}
	saved := time.Local
	time.Local = loc
	t.Cleanup(func() { time.Local = saved })
	s.Do(func() { picker.SetText("") })
	s.Screen.Type("March 8, 2026 2:30 AM")
	s.Screen.KeyPress(unison.KeyReturn, 0)
	s.Sync()
	s.Do(func() {
		if !strings.Contains(picker.Error, "does not exist") {
			t.Errorf("the nonexistent time: error %q", picker.Error)
		}
		if !picker.Date.IsZero() {
			t.Errorf("the nonexistent time chose %v", picker.Date)
		}
	})
}

func TestReopeningAPickerReturnsToItsDays(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Start date")
		picker.Date = calendarDate(2026, time.December, 15)
		return kvitui.Width(ui, kvitui.Px(300), picker)
	})
	openPicker(t, s, picker)
	clickNode(s, dayNode(t, s, "December 2026"))
	s.Screen.KeyPress(unison.KeyEscape, 0)
	s.Screen.KeyPress(unison.KeyEscape, 0)
	s.WaitFor("the calendar to close", func() bool { return !picker.Opened() })
	s.Do(func() { picker.Open() })
	s.WaitFor("the calendar to reopen", func() bool { return picker.Opened() })
	if f := s.Focused(); f == nil || !strings.Contains(f.Name, "December") {
		t.Errorf("on reopening the keyboard is on %+v, want a day of December", f)
	}
	dayNode(t, s, "Tuesday, December 15, 2026")
	s.Do(func() { picker.Close() })
}

func TestPressingTheCalendarButtonTwiceClosesIt(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Start date")
		return kvitui.Width(ui, kvitui.Px(280), picker)
	})
	openPicker(t, s, picker)
	clickNode(s, dayNode(t, s, "Open calendar"))
	s.Do(func() {
		if picker.Opened() {
			t.Errorf("the second press on the calendar button left it open")
		}
	})
	openPicker(t, s, picker)
	s.Do(func() { picker.Close() })
}

func TestTabbingThroughAPickerKeepsTheAppsError(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Arrival")
		picker.Error = "An arrival date is required."
		return kvitui.Width(ui, kvitui.Px(300), picker)
	})
	s.Screen.Click(dayNode(t, s, "Arrival").Bounds.Center())
	s.Screen.KeyPress(unison.KeyTab, 0)
	s.Sync()
	s.Do(func() {
		if picker.Error != "An arrival date is required." {
			t.Errorf("the app's error became %q", picker.Error)
		}
	})
}

func TestTheLegendNamesOnlyDaysOnShow(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		cal := kvitui.NewCalendar(ui, "Stay")
		cal.Mode = kvitui.CalendarRange
		cal.TwoMonths = true
		cal.ShowMarkLegend = true
		cal.Date = calendarDate(2026, time.December, 15)
		cal.MarkDay = func(day time.Time) string {
			switch {
			case day.Month() == time.February && day.Day() == 1:
				return "Groundhog day"
			case day.Month() == time.December && day.Day() == 25:
				return "Holiday"
			default:
				return ""
			}
		}
		return cal
	})
	labels := map[string]bool{}
	for _, n := range s.Nodes(role.Label) {
		labels[n.Name] = true
	}
	if labels["Groundhog day"] {
		t.Errorf("the legend names February 1, a day behind blank cells")
	}
	if !labels["Holiday"] {
		t.Errorf("the legend does not name December 25")
	}
}

func TestAPickerNearTheBottomOpensItsCalendarAbove(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Start date")
		picker.Date = calendarDate(2026, time.December, 15)
		return kvitui.Column(ui, kvitui.SizeSpace, kvitui.Height(ui, kvitui.Px(700), unison.NewPanel()), kvitui.Width(ui, kvitui.Px(260), picker))
	})
	openPicker(t, s, picker)
	var dlg *accessibility.Node
	for _, n := range s.Nodes(role.Dialog) {
		dlg = n
	}
	if dlg == nil {
		t.Fatal("no popover dialog node")
	}
	field := dayNode(t, s, "Start date")
	if dlg.Bounds.Y >= field.Bounds.Bottom() {
		t.Errorf("the popover stands at %v, below the field ending at %v, not above it", dlg.Bounds.Y, field.Bounds.Bottom())
	}
	content := s.Window.Window.Content().FrameRect()
	if dlg.Bounds.Y < content.Y || dlg.Bounds.Bottom() > content.Bottom() {
		t.Errorf("the popover stands outside the window content %v", content)
	}
	s.Do(func() { picker.Close() })
}

func TestManyPresetsWrapInsideThePopover(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{Width: 520, Height: 760}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Stay")
		picker.Mode = kvitui.CalendarRange
		picker.ShowPresets = true
		for _, label := range []string{"Alpha stretch", "Beta stretch", "Gamma stretch", "Delta stretch", "Epsilon", "Zeta"} {
			picker.CustomPresets = append(picker.CustomPresets, kvitui.CalendarPreset{
				Label: label, Start: calendarDate(2026, time.December, 1), End: calendarDate(2026, time.December, 5)})
		}
		return kvitui.Width(ui, kvitui.Px(280), picker)
	})
	s.Do(func() { s.Window.Window.SetContentRect(geom.NewRect(0, 0, 880, 600)) })
	s.Sync()
	s.Do(func() { s.Window.Window.SetContentRect(geom.NewRect(0, 0, 880, 600)) })
	s.Sync()
	openPicker(t, s, picker)
	var dlg *accessibility.Node
	for _, n := range s.Nodes(role.Dialog) {
		dlg = n
	}
	if dlg == nil {
		t.Fatal("no popover dialog")
	}
	for _, label := range []string{"Alpha stretch", "Zeta"} {
		n := s.Named(label)
		if n == nil {
			t.Fatalf("no preset named %q", label)
		}
		if n.Bounds.X < dlg.Bounds.X-1 || n.Bounds.Right() > dlg.Bounds.Right()+1 {
			t.Errorf("preset %q stands at %v to %v, outside the popover %v to %v",
				label, n.Bounds.X, n.Bounds.Right(), dlg.Bounds.X, dlg.Bounds.Right())
		}
	}
	s.Do(func() { picker.Close() })
}

func centralTime(t *testing.T) func() {
	t.Helper()
	loc, err := time.LoadLocation("America/Chicago")
	if err != nil {
		t.Skip(err)
	}
	saved := time.Local
	time.Local = loc
	return func() { time.Local = saved }
}

func TestHourSteppingPreservesMinutesAndSeconds(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Appointment")
		picker.ShowTime = true
		picker.ShowSeconds = true
		picker.MinuteStep = 15
		picker.SecondStep = 5
		picker.Date = time.Date(2026, time.December, 18, 9, 7, 37, 0, time.Local)
		return kvitui.Width(ui, kvitui.Px(420), picker)
	})
	openPicker(t, s, picker)
	clickNode(s, s.Named("Increase hour"))
	s.Do(func() {
		if picker.Date.Hour() != 10 || picker.Date.Minute() != 7 || picker.Date.Second() != 37 {
			t.Errorf("Increase hour from 9:07:37 gave %v", picker.Date)
		}
	})
	clickNode(s, s.Named("Increase second"))
	s.Do(func() {
		if picker.Date.Minute() != 7 || picker.Date.Second() != 40 {
			t.Errorf("Increase second gave %v, want 9:07:40 with minutes kept", picker.Date)
		}
	})
	s.Do(func() { picker.Close() })
}

func TestHourSteppingCrossesTwelveIntoTheOtherHalf(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Appointment")
		picker.ShowTime = true
		picker.Date = time.Date(2026, time.December, 18, 11, 30, 0, 0, time.Local)
		return kvitui.Width(ui, kvitui.Px(380), picker)
	})
	openPicker(t, s, picker)
	clickNode(s, s.Named("Increase hour"))
	s.Do(func() {
		if picker.Date.Hour() != 12 || picker.Date.Minute() != 30 {
			t.Errorf("Increase hour from 11:30 AM gave %v, want 12:30 PM", picker.Date)
		}
	})
	s.Do(func() { picker.Close() })
}

func TestHourSteppingAtMidnightCrossesConsistently(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Appointment")
		picker.ShowTime = true
		picker.Date = time.Date(2026, time.December, 18, 0, 30, 0, 0, time.Local)
		return kvitui.Width(ui, kvitui.Px(380), picker)
	})
	openPicker(t, s, picker)
	clickNode(s, s.Named("Increase hour"))
	s.Do(func() {
		if picker.Date.Hour() != 1 || picker.Date.Minute() != 30 {
			t.Errorf("Increase hour from 12:30 AM gave %v, want 1:30 AM", picker.Date)
		}
	})
	s.Do(func() { picker.Close() })
}

func TestRoundedControlsAgreeOnAMPM(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Appointment")
		picker.ShowTime = true
		picker.MinuteStep = 15
		picker.Date = time.Date(2026, time.December, 18, 11, 58, 0, 0, time.Local)
		return kvitui.Width(ui, kvitui.Px(380), picker)
	})
	openPicker(t, s, picker)
	// The controls stand at 11:45 AM: the hour stepper clamped, the
	// toggle in the morning they all show.
	if pm := s.Named("PM"); pm != nil {
		t.Errorf("the toggle reads PM for an 11:58 AM time: %+v", pm)
	}
	if am := s.Named("AM"); am == nil || am.Checked == check.On {
		t.Errorf("the AM toggle's node is %+v", am)
	}
	s.Do(func() { picker.Close() })
}

func TestCombinedStepsStayOnTheirSteps(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Appointment")
		picker.ShowTime = true
		picker.ShowSeconds = true
		picker.MinuteStep = 15
		picker.SecondStep = 5
		picker.Date = time.Date(2026, time.December, 18, 9, 15, 59, 0, time.Local)
		return kvitui.Width(ui, kvitui.Px(440), picker)
	})
	openPicker(t, s, picker)
	clickNode(s, s.Named("Increase minute"))
	s.Do(func() {
		if picker.Date.Minute() != 30 || picker.Date.Minute()%15 != 0 {
			t.Errorf("Increase minute from 9:15:59 gave %v, want a quarter hour", picker.Date)
		}
	})
	s.Do(func() { picker.Close() })
}

func TestSantiagoKeepsTheDayWhoseMidnightIsSkipped(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	loc, err := time.LoadLocation("America/Santiago")
	if err != nil {
		t.Skip(err)
	}
	saved := time.Local
	time.Local = loc
	t.Cleanup(func() { time.Local = saved })
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Start date")
		picker.ShowTime = true
		return kvitui.Width(ui, kvitui.Px(340), picker)
	})
	s.Screen.Click(dayNode(t, s, "Start date").Bounds.Center())
	s.Screen.Type("September 6, 2026 12:15 PM")
	s.Screen.KeyPress(unison.KeyReturn, 0)
	s.Sync()
	s.Do(func() {
		if picker.Date.Month() != time.September || picker.Date.Day() != 6 {
			t.Errorf("typed September 6 in Santiago gave %v, error %q", picker.Date, picker.Error)
		}
	})
	openPicker(t, s, picker)
	dayNode(t, s, "Sunday, September 6, 2026")
	s.Do(func() { picker.Close() })
}

func TestChoosingIntoTheSkippedHourIsRefused(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	restore := centralTime(t)
	t.Cleanup(restore)
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Appointment")
		picker.ShowTime = true
		picker.Date = time.Date(2026, time.March, 7, 2, 30, 0, 0, time.Local)
		return kvitui.Width(ui, kvitui.Px(360), picker)
	})
	openPicker(t, s, picker)
	clickNode(s, dayNode(t, s, "Sunday, March 8, 2026"))
	s.Do(func() {
		if !sameDay(picker.Date, calendarDate(2026, time.March, 7)) {
			t.Errorf("choosing into the skipped hour gave %v, want March 7 kept", picker.Date)
		}
		if picker.Date.Hour() != 2 || picker.Date.Minute() != 30 {
			t.Errorf("the time changed to %v", picker.Date)
		}
		if !strings.Contains(picker.Error, "does not exist") {
			t.Errorf("no explanation: error %q", picker.Error)
		}
	})
	s.Do(func() { picker.Close() })
}

func TestHourSteppingSkipsTheMissingHour(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	restore := centralTime(t)
	t.Cleanup(restore)
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Appointment")
		picker.ShowTime = true
		picker.Date = time.Date(2026, time.March, 8, 1, 30, 0, 0, time.Local)
		return kvitui.Width(ui, kvitui.Px(360), picker)
	})
	openPicker(t, s, picker)
	clickNode(s, s.Named("Increase hour"))
	s.Do(func() {
		if picker.Date.Hour() != 3 || picker.Date.Minute() != 30 {
			t.Errorf("Increase hour into the skipped hour gave %v, want 3:30 AM", picker.Date)
		}
	})
	s.Do(func() { picker.Close() })
}

func TestMovingARangeKeepsTheEndTime(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Stay")
		picker.Mode = kvitui.CalendarRange
		picker.ShowTime = true
		picker.Start = time.Date(2026, time.December, 16, 9, 0, 0, 0, time.Local)
		picker.End = time.Date(2026, time.December, 20, 17, 30, 0, 0, time.Local)
		return kvitui.Width(ui, kvitui.Px(400), picker)
	})
	openPicker(t, s, picker)
	clickNode(s, dayNode(t, s, "Thursday, December 17, 2026"))
	clickNode(s, dayNode(t, s, "Friday, December 18, 2026"))
	s.Do(func() {
		if !sameDay(picker.Start, calendarDate(2026, time.December, 17)) || picker.Start.Hour() != 9 {
			t.Errorf("the moved start is %v", picker.Start)
		}
		if !sameDay(picker.End, calendarDate(2026, time.December, 18)) || picker.End.Hour() != 17 || picker.End.Minute() != 30 {
			t.Errorf("the moved end lost its time: %v", picker.End)
		}
	})
}

func TestOpenPickerFollowsTheAppsUpdatedChoice(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Stay")
		picker.Mode = kvitui.CalendarRange
		picker.Start = time.Date(2026, time.December, 16, 9, 0, 0, 0, time.Local)
		return kvitui.Width(ui, kvitui.Px(360), picker)
	})
	openPicker(t, s, picker)
	s.Do(func() {
		picker.Start = time.Date(2026, time.December, 18, 10, 0, 0, 0, time.Local)
		picker.MarkForLayoutAndRedraw()
	})
	s.Sync()
	clickNode(s, dayNode(t, s, "Sunday, December 20, 2026"))
	s.Do(func() {
		if !sameDay(picker.Start, calendarDate(2026, time.December, 18)) || picker.Start.Hour() != 10 {
			t.Errorf("completing gave start %v, want the app's December 18 at 10", picker.Start)
		}
	})
}

func TestAdisablingInsideOnChooseStopsThePicker(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Appointment")
		picker.ShowTime = true
		picker.Date = time.Date(2026, time.December, 15, 9, 0, 0, 0, time.Local)
		picker.OnChoose = func() { picker.SetEnabled(false) }
		return kvitui.Width(ui, kvitui.Px(360), picker)
	})
	s.Screen.Click(dayNode(t, s, "Appointment").Bounds.Center())
	s.Do(func() { picker.SetText("") })
	s.Screen.Type("2026-12-18 10:00")
	s.Screen.KeyPress(unison.KeyReturn, 0)
	s.Sync()
	s.Do(func() {
		if picker.Opened() {
			t.Errorf("the calendar opened on a picker disabled by its own callback")
		}
	})
	s.Screen.KeyPress(unison.KeyDown, 0)
	s.Sync()
	s.Do(func() {
		if picker.Opened() {
			t.Errorf("Down opened the calendar of a disabled picker")
		}
	})
}

func TestUnfinishedTypingSurvivesALimitsChange(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Start date")
		picker.Date = calendarDate(2026, time.December, 16)
		return kvitui.Width(ui, kvitui.Px(320), picker)
	})
	s.Screen.Click(dayNode(t, s, "Start date").Bounds.Center())
	s.Do(func() { picker.SetText("") })
	s.Screen.Type("Dec 18, 2026")
	s.Do(func() {
		picker.Max = calendarDate(2026, time.December, 20)
		picker.MarkForLayoutAndRedraw()
	})
	s.Sync()
	s.Do(func() {
		if picker.Text() != "Dec 18, 2026" {
			t.Errorf("the typed words became %q after a limits change", picker.Text())
		}
	})
	s.Screen.KeyPress(unison.KeyReturn, 0)
	s.Sync()
	s.Do(func() {
		if !sameDay(picker.Date, calendarDate(2026, time.December, 18)) {
			t.Errorf("taking the typed words gave %v", picker.Date)
		}
	})
}

func TestReversedPresetWithLimitsKeepsItsRange(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var cal *kvitui.Calendar
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		cal = kvitui.NewCalendar(ui, "Stay")
		cal.Mode = kvitui.CalendarRange
		cal.Min = calendarDate(2026, time.December, 18)
		cal.CustomPresets = []kvitui.CalendarPreset{
			{Label: "Backwards", Start: calendarDate(2026, time.December, 20), End: calendarDate(2026, time.December, 16)},
		}
		return cal
	})
	if n := s.Named("Backwards"); n == nil || n.Disabled {
		t.Fatalf("the reversed preset inside the limits is disabled: %+v", n)
	}
	clickNode(s, s.Named("Backwards"))
	s.Do(func() {
		if !sameDay(cal.Start, calendarDate(2026, time.December, 18)) || !sameDay(cal.End, calendarDate(2026, time.December, 20)) {
			t.Errorf("chose %v to %v, want December 18 to 20", cal.Start, cal.End)
		}
	})
}

func TestChooseRangeOutsideTheLimitsChoosesNothing(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var cal *kvitui.Calendar
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		cal = kvitui.NewCalendar(ui, "Stay")
		cal.Mode = kvitui.CalendarRange
		cal.Min = calendarDate(2026, time.December, 18)
		return cal
	})
	s.Do(func() {
		cal.ChooseRange(calendarDate(2026, time.October, 1), calendarDate(2026, time.October, 7))
	})
	s.Do(func() {
		if !cal.Start.IsZero() || !cal.End.IsZero() {
			t.Errorf("an outside range chose %v to %v", cal.Start, cal.End)
		}
	})
}

func TestMonthSteppingFindsAChoosableDayInTheMonth(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var cal *kvitui.Calendar
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		cal = kvitui.NewCalendar(ui, "Start date")
		cal.DisabledWeekdays = []time.Weekday{time.Sunday}
		cal.Date = calendarDate(2027, time.March, 31)
		return cal
	})
	clickNode(s, s.Named("Previous month"))
	s.Do(func() {
		if !sameDay(cal.ShownMonth(), calendarMonthOf(cal.ActiveDay())) {
			t.Errorf("the month shown %v does not hold the active day %v", cal.ShownMonth(), cal.ActiveDay())
		}
		if cal.ActiveDay().Weekday() == time.Sunday {
			t.Errorf("the active day is a Sunday: %v", cal.ActiveDay())
		}
		if cal.ActiveDay().Month() != time.February {
			t.Errorf("Previous month from March 31 put the active day in %v, want February", cal.ActiveDay())
		}
	})
}

func calendarMonthOf(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), 1, 12, 0, 0, 0, t.Location())
}

func TestAChangedDateMovesTheKeyboardWithIt(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var cal *kvitui.Calendar
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		cal = kvitui.NewCalendar(ui, "Start date")
		cal.Date = calendarDate(2026, time.December, 15)
		return cal
	})
	clickNode(s, dayNode(t, s, "Tuesday, December 15, 2026"))
	s.Do(func() {
		cal.Date = calendarDate(2027, time.January, 26)
		cal.MarkForLayoutAndRedraw()
	})
	s.Sync()
	if f := s.Focused(); f == nil || f.Name != "Tuesday, January 26, 2027" {
		t.Errorf("after the app changed the date the keyboard is on %+v, want January 26", f)
	}
}

func TestChooseTodayRecoversAfterMidnight(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	today := calendarDate(2026, time.December, 27) // a Sunday
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return today }))
	var cal *kvitui.Calendar
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		cal = kvitui.NewCalendar(ui, "Start date")
		cal.DisabledWeekdays = []time.Weekday{time.Sunday}
		return cal
	})
	if n := s.Named("Choose today"); n == nil || !n.Disabled {
		t.Fatalf("on a Sunday off, Choose today is not disabled: %+v", n)
	}
	s.Do(func() {
		today = calendarDate(2026, time.December, 28) // Monday
		cal.MarkForLayoutAndRedraw()
	})
	s.Sync()
	if n := s.Named("Choose today"); n == nil || n.Disabled {
		t.Errorf("after midnight into Monday, Choose today is still disabled: %+v", n)
	}
}

func TestTypedSecondsLetGoAreReformatted(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Appointment")
		picker.ShowTime = true
		picker.Date = time.Date(2026, time.December, 15, 9, 30, 0, 0, time.Local)
		return kvitui.Width(ui, kvitui.Px(340), picker)
	})
	s.Screen.Click(dayNode(t, s, "Appointment").Bounds.Center())
	s.Do(func() { picker.SetText("") })
	s.Screen.Type("Dec 15, 2026 9:30:45")
	s.Screen.KeyPress(unison.KeyReturn, 0)
	s.Sync()
	s.Do(func() {
		if picker.Text() != "Dec 15, 2026 9:30 AM" {
			t.Errorf("the field shows %q, want the accepted time without seconds", picker.Text())
		}
	})
}

func TestTheWeekTestChecksMonday(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		cal := kvitui.NewCalendar(ui, "Start date")
		cal.HighlightThisWeek = true
		cal.Date = calendarDate(2026, time.December, 27)
		return cal
	})
	dayNode(t, s, "Monday, December 28, 2026, this week")
	dayNode(t, s, "Saturday, January 2, 2027, this week")
	dayNode(t, s, "Sunday, January 3, 2027")
}

func TestSpanShapesAreDrawnDifferently(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	s := uitest.Open(t, uitest.Options{InterfaceSize: 24}, func(ui *kvitui.UI) unison.Paneler {
		cal := kvitui.NewCalendar(ui, "Start date")
		cal.Date = calendarDate(2026, time.December, 15)
		cal.MarkedSpans = []kvitui.CalendarSpan{
			{Label: "Trip", Tone: kvitui.ToneWarning, Shape: kvitui.ShapeDiamond,
				Start: calendarDate(2026, time.December, 17), End: calendarDate(2026, time.December, 17)},
			{Label: "Call", Tone: kvitui.ToneInfo, Shape: kvitui.ShapeSquare,
				Start: calendarDate(2026, time.December, 18), End: calendarDate(2026, time.December, 18)},
		}
		return cal
	})
	img := s.Capture()
	win := s.Window.Window.FrameRect()
	scale := float64(img.Bounds().Dx()) / float64(win.Width)
	content := s.Window.Window.Content().FrameRect()
	tk := s.UI.Theme.Tokens()
	near := func(x, y int, want [3]int) bool {
		if x < 0 || y < 0 || x >= img.Bounds().Dx() || y >= img.Bounds().Dy() {
			return false
		}
		r, g, b, _ := img.At(x, y).RGBA()
		dr := int(r>>8) - want[0]
		dg := int(g>>8) - want[1]
		db := int(b>>8) - want[2]
		return dr*dr+dg*dg+db*db < 3000
	}
	// topFraction is the share of a mark dot's bounding box's top rows
	// drawn in its colour: a square is wide at its top, a diamond comes
	// to a point there.
	topFraction := func(name string, want [3]int) (float64, bool) {
		n := s.Named(name)
		if n == nil {
			t.Fatalf("no day named %q", name)
		}
		x0 := int((content.X + n.Bounds.X) * float32(scale))
		x1 := int((content.X + n.Bounds.Right()) * float32(scale))
		y0 := int((content.Y + n.Bounds.Y) * float32(scale))
		y1 := int((content.Y + n.Bounds.Bottom()) * float32(scale))
		minX, minY, maxX, maxY, found := x1, y1, -1, -1, false
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				if near(x, y, want) {
					found = true
					minX = min(minX, x)
					maxX = max(maxX, x)
					minY = min(minY, y)
					maxY = max(maxY, y)
				}
			}
		}
		if !found {
			return 0, false
		}
		colored, total := 0, 0
		y := minY + (maxY-minY)/4
		for x := minX; x <= maxX; x++ {
			total++
			if near(x, y, want) {
				colored++
			}
		}
		return float64(colored) / float64(total), true
	}
	tripTop, wok := topFraction("Thursday, December 17, 2026, Trip", [3]int{int(tk.Warning.R), int(tk.Warning.G), int(tk.Warning.B)})
	callTop, sok := topFraction("Friday, December 18, 2026, Call", [3]int{int(tk.Link.R), int(tk.Link.G), int(tk.Link.B)})
	if !wok || !sok {
		t.Fatalf("span colours not drawn: trip %v, call %v", wok, sok)
	}
	if callTop <= tripTop+0.08 {
		t.Errorf("the square a quarter down is %.2f coloured, the diamond %.2f: shapes look the same", callTop, tripTop)
	}
}

func TestCompletingARangeRechecksItsStart(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Stay")
		picker.Mode = kvitui.CalendarRange
		return kvitui.Width(ui, kvitui.Px(360), picker)
	})
	openPicker(t, s, picker)
	clickNode(s, dayNode(t, s, "Wednesday, December 16, 2026"))
	s.Do(func() {
		picker.Min = calendarDate(2026, time.December, 18)
	})
	clickNode(s, dayNode(t, s, "Sunday, December 20, 2026"))
	s.Do(func() {
		if sameDay(picker.Start, calendarDate(2026, time.December, 16)) {
			t.Errorf("the completed range kept the forbidden start %v", picker.Start)
		}
		if picker.Start.IsZero() || !sameDay(picker.Start, calendarDate(2026, time.December, 20)) || !picker.End.IsZero() {
			t.Errorf("expected a half-chosen range restarted at December 20, got %v to %v", picker.Start, picker.End)
		}
	})
}

func TestTypedLimitsCompareDaysAcrossZones(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	restore := centralTime(t)
	t.Cleanup(restore)
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Start date")
		picker.Max = time.Date(2026, time.December, 20, 0, 0, 0, 0, time.UTC)
		return kvitui.Width(ui, kvitui.Px(300), picker)
	})
	s.Screen.Click(dayNode(t, s, "Start date").Bounds.Center())
	s.Screen.Type("Dec 20, 2026")
	s.Screen.KeyPress(unison.KeyReturn, 0)
	s.Sync()
	s.Do(func() {
		if picker.Error != "" || !sameDay(picker.Date, calendarDate(2026, time.December, 20)) {
			t.Errorf("typing December 20 Central against a UTC latest of December 20: error %q, Date %v", picker.Error, picker.Date)
		}
	})
}

func TestOpenPickerRejectsDaysPastANewLimitBeforeLayout(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Stay")
		picker.Mode = kvitui.CalendarRange
		return kvitui.Width(ui, kvitui.Px(340), picker)
	})
	openPicker(t, s, picker)
	clickNode(s, dayNode(t, s, "Wednesday, December 16, 2026"))
	s.Do(func() {
		picker.Max = calendarDate(2026, time.December, 20)
	})
	clickNode(s, dayNode(t, s, "Wednesday, December 23, 2026"))
	s.Do(func() {
		if !picker.End.IsZero() {
			t.Errorf("December 23 accepted after the latest date moved to December 20: End %v", picker.End)
		}
	})
}

func TestMarksAndTodayCompareDaysAcrossZones(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	restore := centralTime(t)
	t.Cleanup(restore)
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time {
		return time.Date(2026, time.December, 27, 12, 0, 0, 0, time.UTC)
	}))
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		cal := kvitui.NewCalendar(ui, "Start date")
		cal.Date = calendarDate(2026, time.December, 15)
		cal.MarkedSpans = []kvitui.CalendarSpan{
			{Label: "Trip", Start: time.Date(2026, time.December, 16, 0, 0, 0, 0, time.UTC),
				End: time.Date(2026, time.December, 16, 0, 0, 0, 0, time.UTC)},
		}
		return cal
	})
	dayNode(t, s, "Wednesday, December 16, 2026, Trip")
	dayNode(t, s, "Sunday, December 27, 2026, today")
}

func TestManyPresetsFitTheWindow(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{Width: 880, Height: 760}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Stay")
		picker.Mode = kvitui.CalendarRange
		picker.ShowPresets = true
		for _, label := range []string{"Alpha stretch", "Beta stretch", "Gamma stretch", "Delta stretch", "Epsilon", "Zeta"} {
			picker.CustomPresets = append(picker.CustomPresets, kvitui.CalendarPreset{
				Label: label, Start: calendarDate(2026, time.December, 1), End: calendarDate(2026, time.December, 5)})
		}
		return kvitui.Width(ui, kvitui.Px(280), picker)
	})
	openPicker(t, s, picker)
	var dlg *accessibility.Node
	for _, n := range s.Nodes(role.Dialog) {
		dlg = n
	}
	if dlg == nil {
		t.Fatal("no popover dialog")
	}
	content := s.Window.Window.Content().FrameRect()
	if dlg.Bounds.Right() > content.Right() {
		t.Errorf("the popover ends at %v, outside the window content ending %v", dlg.Bounds.Right(), content.Right())
	}
	for _, label := range []string{"Alpha stretch", "Zeta"} {
		n := s.Named(label)
		if n == nil {
			t.Fatalf("no preset named %q", label)
		}
		if n.Bounds.Right() > dlg.Bounds.Right()+1 {
			t.Errorf("preset %q ends at %v, outside the popover ending %v", label, n.Bounds.Right(), dlg.Bounds.Right())
		}
	}
	s.Do(func() { picker.Close() })
}

func TestSecondPressOnAnotherButtonStillWorks(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var pop *kvitui.Popover
	var trigger, other *kvitui.Button
	pressed := 0
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		other = kvitui.NewButton(ui, "Apply")
		other.OnClick = func() { pressed++ }
		trigger = kvitui.NewButton(ui, "Open popover")
		pop = kvitui.NewPopover(ui, "Choices", kvitui.NewLabel(ui, "Pick one"))
		pop.ModalPress = kvitui.ModalPressPasses
		pop.Opener = trigger
		trigger.OnClick = func() {
			if pop.Opened() {
				pop.Close()
			} else {
				pop.OpenModal(trigger, kvitui.PlaceBelow(ui, trigger))
			}
		}
		return kvitui.Row(ui, kvitui.SizeSpace, trigger, other)
	})
	clickNode(s, s.Named("Open popover"))
	s.WaitFor("the popover to open", func() bool { return pop.Opened() })

	// A press on the other button closes the popover and reaches it.
	clickNode(s, s.Named("Apply"))
	s.Do(func() {
		if pressed != 1 || pop.Opened() {
			t.Errorf("other button: pressed %d times, popover open %v", pressed, pop.Opened())
		}
	})

	// A press on the opener itself closes it once and stays closed.
	clickNode(s, s.Named("Open popover"))
	s.WaitFor("the popover to reopen", func() bool { return pop.Opened() })
	clickNode(s, s.Named("Open popover"))
	s.Do(func() {
		if pop.Opened() {
			t.Errorf("a second press on the opener left the popover open")
		}
		if pressed != 1 {
			t.Errorf("the opener press reached the other button")
		}
	})
}

func TestHourSteppingPastMidnightAdvancesTheDate(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Appointment")
		picker.ShowTime = true
		picker.Date = time.Date(2026, time.December, 18, 23, 30, 0, 0, time.Local)
		return kvitui.Width(ui, kvitui.Px(380), picker)
	})
	openPicker(t, s, picker)
	clickNode(s, s.Named("Increase hour"))
	s.Do(func() {
		if !sameDay(picker.Date, calendarDate(2026, time.December, 19)) || picker.Date.Hour() != 0 || picker.Date.Minute() != 30 {
			t.Errorf("Increase hour at 11:30 PM gave %v, want next day 12:30 AM", picker.Date)
		}
	})
	s.Do(func() { picker.Close() })
}

func TestHourSteppingPastTheLatestDayDoesNothing(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Appointment")
		picker.ShowTime = true
		picker.Max = calendarDate(2026, time.December, 18)
		picker.Date = time.Date(2026, time.December, 18, 23, 30, 0, 0, time.Local)
		return kvitui.Width(ui, kvitui.Px(380), picker)
	})
	openPicker(t, s, picker)
	clickNode(s, s.Named("Increase hour"))
	s.Do(func() {
		if picker.Date.Hour() != 23 || !sameDay(picker.Date, calendarDate(2026, time.December, 18)) {
			t.Errorf("Increase hour past the latest day gave %v", picker.Date)
		}
		if picker.Error == "" {
			t.Errorf("no explanation for refusing to step past the latest day")
		}
	})
	s.Do(func() { picker.Close() })
}

func TestTypedDateAloneIsTakenAtMidnight(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Appointment")
		picker.ShowTime = true
		return kvitui.Width(ui, kvitui.Px(340), picker)
	})
	s.Screen.Click(dayNode(t, s, "Appointment").Bounds.Center())
	s.Screen.Type("2026-12-18")
	s.Screen.KeyPress(unison.KeyReturn, 0)
	s.Sync()
	s.Do(func() {
		if picker.Date.IsZero() || !sameDay(picker.Date, calendarDate(2026, time.December, 18)) {
			t.Errorf("a typed date alone gave %v, want December 18 accepted", picker.Date)
		}
		if picker.Date.Hour() != 0 || picker.Date.Minute() != 0 {
			t.Errorf("a typed date alone gave %v, want midnight", picker.Date)
		}
		if picker.Error != "" {
			t.Errorf("accepting it left error %q", picker.Error)
		}
	})
}

func TestAStandaloneCalendarRejectsAForbiddenRangeStart(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var cal *kvitui.Calendar
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		cal = kvitui.NewCalendar(ui, "Stay")
		cal.Mode = kvitui.CalendarRange
		return cal
	})
	clickNode(s, dayNode(t, s, "Wednesday, December 16, 2026"))
	s.Do(func() {
		cal.Min = calendarDate(2026, time.December, 18)
		cal.MarkForLayoutAndRedraw()
	})
	s.Sync()
	clickNode(s, dayNode(t, s, "Sunday, December 20, 2026"))
	s.Do(func() {
		if !sameDay(cal.Start, calendarDate(2026, time.December, 20)) || !cal.End.IsZero() {
			t.Errorf("completing against a forbidden start gave %v to %v, want a new range at December 20", cal.Start, cal.End)
		}
	})
}

func TestSantiagoPageDownKeepsSeptember6(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	loc, err := time.LoadLocation("America/Santiago")
	if err != nil {
		t.Skip(err)
	}
	saved := time.Local
	time.Local = loc
	t.Cleanup(func() { time.Local = saved })
	var cal *kvitui.Calendar
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		cal = kvitui.NewCalendar(ui, "Start date")
		cal.Date = time.Date(2026, time.August, 6, 12, 0, 0, 0, loc)
		return cal
	})
	dayNode(t, s, "Thursday, August 6, 2026")
	clickNode(s, dayNode(t, s, "Thursday, August 6, 2026"))
	s.Screen.KeyPress(unison.KeyPageDown, 0)
	if f := s.Focused(); f == nil || f.Name != "Sunday, September 6, 2026" {
		t.Errorf("Page Down from August 6 in Santiago put the keyboard on %+v, want September 6", f)
	}
}

func TestShowAndChooseMoveTheKeyboardWithThem(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var cal *kvitui.Calendar
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		cal = kvitui.NewCalendar(ui, "Start date")
		cal.Date = calendarDate(2026, time.December, 15)
		return cal
	})
	clickNode(s, dayNode(t, s, "Wednesday, December 16, 2026"))
	s.Do(func() { cal.Show(calendarDate(2026, time.December, 22)) })
	if f := s.Focused(); f == nil || f.Name != "Tuesday, December 22, 2026" {
		t.Errorf("after Show the keyboard is on %+v, want December 22", f)
	}
	s.Do(func() { cal.Choose(calendarDate(2026, time.December, 28)) })
	if f := s.Focused(); f == nil || f.Name != "Monday, December 28, 2026" {
		t.Errorf("after Choose the keyboard is on %+v, want December 28", f)
	}
}

func TestTheHighlightedWeekComparesDaysAcrossZones(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	restore := centralTime(t)
	t.Cleanup(restore)
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time {
		return time.Date(2026, time.December, 30, 12, 0, 0, 0, time.UTC)
	}))
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		cal := kvitui.NewCalendar(ui, "Start date")
		cal.HighlightThisWeek = true
		cal.Date = calendarDate(2026, time.December, 30)
		return cal
	})
	dayNode(t, s, "Sunday, December 27, 2026, this week")
}

func TestTwoDigitYearsAreRefused(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Start date")
		return kvitui.Width(ui, kvitui.Px(300), picker)
	})
	s.Screen.Click(dayNode(t, s, "Start date").Bounds.Center())
	s.Screen.Type("12/18/26")
	s.Screen.KeyPress(unison.KeyReturn, 0)
	s.Sync()
	s.Do(func() {
		if picker.Error == "" || !picker.Date.IsZero() {
			t.Errorf("a two-digit year: error %q, Date %v", picker.Error, picker.Date)
		}
		picker.SetText("")
	})
	s.Screen.Type("12/18/2026")
	s.Screen.KeyPress(unison.KeyReturn, 0)
	s.Sync()
	s.Do(func() {
		if picker.Error != "" || !sameDay(picker.Date, calendarDate(2026, time.December, 18)) {
			t.Errorf("a four-digit year: error %q, Date %v", picker.Error, picker.Date)
		}
		if picker.Text() != "Dec 18, 2026" {
			t.Errorf("the field shows %q, want the date readable back as Dec 18, 2026", picker.Text())
		}
	})
}

func TestChooseRangeReversedWithLimits(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var cal *kvitui.Calendar
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		cal = kvitui.NewCalendar(ui, "Stay")
		cal.Mode = kvitui.CalendarRange
		cal.Min = calendarDate(2026, time.December, 18)
		return cal
	})
	s.Do(func() {
		cal.ChooseRange(calendarDate(2026, time.December, 20), calendarDate(2026, time.December, 16))
	})
	s.Do(func() {
		if !sameDay(cal.Start, calendarDate(2026, time.December, 18)) || !sameDay(cal.End, calendarDate(2026, time.December, 20)) {
			t.Errorf("reversed ChooseRange with limits gave %v to %v", cal.Start, cal.End)
		}
	})
}

func TestDownAcceptingTextThatDisablesThePickerDoesNotOpen(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Appointment")
		picker.ShowTime = true
		picker.Date = time.Date(2026, time.December, 15, 9, 0, 0, 0, time.Local)
		picker.OnChoose = func() { picker.SetEnabled(false) }
		return kvitui.Width(ui, kvitui.Px(360), picker)
	})
	s.Screen.Click(dayNode(t, s, "Appointment").Bounds.Center())
	s.Do(func() { picker.SetText("") })
	s.Screen.Type("2026-12-18 10:00")
	s.Screen.KeyPress(unison.KeyDown, 0)
	s.Sync()
	s.Do(func() {
		if picker.Enabled() {
			t.Errorf("accepting the typed date did not disable the picker, as its OnChoose asked")
		}
		if picker.Opened() {
			t.Errorf("Down opened the calendar after its callback disabled the picker")
		}
	})
}

func TestHourSteppingPastMidnightDoesNotReverseARange(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Stay")
		picker.Mode = kvitui.CalendarRange
		picker.ShowTime = true
		picker.Start = time.Date(2026, time.December, 18, 23, 15, 0, 0, time.Local)
		picker.End = time.Date(2026, time.December, 18, 23, 30, 0, 0, time.Local)
		return kvitui.Width(ui, kvitui.Px(420), picker)
	})
	openPicker(t, s, picker)
	clickNode(s, s.Named("Increase start hour"))
	s.Do(func() {
		if picker.Start.After(picker.End) {
			t.Errorf("increasing the start hour reversed the range: %v to %v", picker.Start, picker.End)
		}
		if !sameDay(picker.Start, calendarDate(2026, time.December, 18)) || picker.Start.Hour() != 23 {
			t.Errorf("the refused step still applied: start %v", picker.Start)
		}
	})
	s.Do(func() { picker.Close() })
}

func TestMidnightAdvanceReachesTheAppAtOnce(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	chosen := 0
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Appointment")
		picker.ShowTime = true
		picker.Date = time.Date(2026, time.December, 18, 23, 30, 0, 0, time.Local)
		picker.OnChoose = func() { chosen++ }
		return kvitui.Width(ui, kvitui.Px(380), picker)
	})
	openPicker(t, s, picker)
	clickNode(s, s.Named("Increase hour"))
	s.Do(func() {
		if chosen != 1 {
			t.Errorf("OnChoose ran %d times, want 1", chosen)
		}
		if !sameDay(picker.Date, calendarDate(2026, time.December, 19)) || picker.Date.Hour() != 0 {
			t.Errorf("Date is %v, want December 19 12:30 AM", picker.Date)
		}
		if picker.Text() != "Dec 19, 2026 12:30 AM" {
			t.Errorf("the field shows %q at once, want the new date and time", picker.Text())
		}
	})
	s.Do(func() { picker.Close() })
}

func TestTimeButtonsUseTheAppsUpdatedTime(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Appointment")
		picker.ShowTime = true
		picker.Date = time.Date(2026, time.December, 18, 9, 0, 0, 0, time.Local)
		return kvitui.Width(ui, kvitui.Px(380), picker)
	})
	openPicker(t, s, picker)
	s.Do(func() {
		picker.Date = time.Date(2026, time.December, 18, 17, 40, 0, 0, time.Local)
		picker.MarkForLayoutAndRedraw()
	})
	s.Sync()
	clickNode(s, s.Named("Increase minute"))
	s.Do(func() {
		if picker.Date.Hour() != 17 || picker.Date.Minute() != 41 {
			t.Errorf("Increase minute after the app set 5:40 PM gave %v, want 5:41 PM", picker.Date)
		}
	})
	s.Do(func() { picker.Close() })
}

func TestSantiagoDecreasingTheHourDoesNotSkipADay(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	loc, err := time.LoadLocation("America/Santiago")
	if err != nil {
		t.Skip(err)
	}
	saved := time.Local
	time.Local = loc
	t.Cleanup(func() { time.Local = saved })
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Appointment")
		picker.ShowTime = true
		picker.Date = time.Date(2026, time.September, 7, 3, 30, 0, 0, time.UTC).In(loc)
		return kvitui.Width(ui, kvitui.Px(380), picker)
	})
	openPicker(t, s, picker)
	clickNode(s, s.Named("Decrease hour"))
	s.Do(func() {
		if !sameDay(picker.Date, time.Date(2026, time.September, 6, 12, 0, 0, 0, loc)) || picker.Date.Hour() != 23 || picker.Date.Minute() != 30 {
			t.Errorf("decreasing from September 7 12:30 AM gave %v, want September 6 11:30 PM", picker.Date)
		}
	})
	s.Do(func() { picker.Close() })
}

func TestCompletingARangeUsesTheAppsNewerStart(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Stay")
		picker.Mode = kvitui.CalendarRange
		picker.ShowTime = true
		picker.Start = time.Date(2026, time.December, 16, 9, 0, 0, 0, time.Local)
		return kvitui.Width(ui, kvitui.Px(400), picker)
	})
	openPicker(t, s, picker)
	s.Do(func() {
		picker.Start = time.Date(2026, time.December, 18, 10, 0, 0, 0, time.Local)
	})
	clickNode(s, dayNode(t, s, "Sunday, December 20, 2026"))
	s.Do(func() {
		if !sameDay(picker.Start, calendarDate(2026, time.December, 18)) || picker.Start.Hour() != 10 {
			t.Errorf("completing gave start %v, want the app's December 18 at 10 AM", picker.Start)
		}
		if !sameDay(picker.End, calendarDate(2026, time.December, 20)) {
			t.Errorf("end is %v", picker.End)
		}
	})
}

func TestMarksFollowRemovedData(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	closed := false
	var cal *kvitui.Calendar
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		cal = kvitui.NewCalendar(ui, "Start date")
		cal.ShowMarkLegend = true
		cal.Date = calendarDate(2026, time.December, 15)
		cal.MarkDay = func(day time.Time) string {
			if !closed && day.Month() == time.December && day.Day() == 25 {
				return "Holiday"
			}
			return ""
		}
		return cal
	})
	dayNode(t, s, "Friday, December 25, 2026, Holiday")
	s.Do(func() {
		closed = true
		cal.MarkForLayoutAndRedraw()
	})
	s.Sync()
	dayNode(t, s, "Friday, December 25, 2026")
	for _, n := range s.Nodes(role.Label) {
		if n.Name == "Holiday" {
			t.Errorf("the removed mark still stands in the legend")
		}
	}
}

func TestSamoaSkippedDayDoesNotFreezeRangeChoice(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	loc, err := time.LoadLocation("Pacific/Apia")
	if err != nil {
		t.Skip(err)
	}
	saved := time.Local
	time.Local = loc
	t.Cleanup(func() { time.Local = saved })
	var cal *kvitui.Calendar
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		cal = kvitui.NewCalendar(ui, "Stay")
		cal.Mode = kvitui.CalendarRange
		cal.DisabledWeekdays = []time.Weekday{time.Saturday}
		cal.Date = time.Date(2011, time.December, 27, 12, 0, 0, 0, loc)
		return cal
	})
	done := make(chan struct{})
	go func() {
		defer close(done)
		s.Do(func() {
			cal.ChooseRange(time.Date(2011, time.December, 27, 12, 0, 0, 0, loc),
				time.Date(2011, time.December, 31, 12, 0, 0, 0, loc))
		})
	}()
	select {
	case <-done:
	case <-time.After(20 * time.Second):
		t.Fatal("choosing the Samoa range froze")
	}
	s.Do(func() {
		if !sameDay(cal.Start, time.Date(2011, time.December, 27, 12, 0, 0, 0, loc)) {
			t.Errorf("start is %v, want December 27 2011", cal.Start)
		}
		if !sameDay(cal.End, time.Date(2011, time.December, 29, 12, 0, 0, 0, loc)) {
			t.Errorf("end is %v, want December 29 2011 (December 30 was skipped, 31 a Saturday)", cal.End)
		}
	})
}

func TestHourSteppingPastMidnightKeepsTheRangeInOrder(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Stay")
		picker.Mode = kvitui.CalendarRange
		picker.ShowTime = true
		picker.Start = time.Date(2026, time.December, 18, 23, 15, 0, 0, time.Local)
		picker.End = time.Date(2026, time.December, 18, 23, 30, 0, 0, time.Local)
		return kvitui.Width(ui, kvitui.Px(420), picker)
	})
	openPicker(t, s, picker)
	clickNode(s, s.Named("Increase start hour"))
	s.Do(func() {
		if picker.Start.After(picker.End) {
			t.Errorf("the range reversed: %v to %v", picker.Start, picker.End)
		}
	})
	s.Do(func() { picker.Close() })
}

func TestDecreasingEndHourInSantiagoKeepsTheRangeInOrder(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	loc, err := time.LoadLocation("America/Santiago")
	if err != nil {
		t.Skip(err)
	}
	saved := time.Local
	time.Local = loc
	t.Cleanup(func() { time.Local = saved })
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Stay")
		picker.Mode = kvitui.CalendarRange
		picker.ShowTime = true
		picker.Start = time.Date(2026, time.September, 6, 1, 0, 0, 0, loc)
		picker.End = time.Date(2026, time.September, 6, 1, 30, 0, 0, loc)
		return kvitui.Width(ui, kvitui.Px(420), picker)
	})
	openPicker(t, s, picker)
	clickNode(s, s.Named("Decrease end hour"))
	s.Do(func() {
		if picker.End.Before(picker.Start) {
			t.Errorf("the range reversed: %v to %v", picker.Start, picker.End)
		}
	})
	s.Do(func() { picker.Close() })
}

func TestRepeatedHourSteppingStaysInTheSecondOccurrence(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	restore := centralTime(t)
	t.Cleanup(restore)
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Appointment")
		picker.ShowTime = true
		// The second 1:30 AM on November 1, 2026 in Chicago (CST).
		picker.Date = time.Date(2026, time.November, 1, 7, 30, 0, 0, time.UTC).In(time.Local)
		return kvitui.Width(ui, kvitui.Px(380), picker)
	})
	if picker.Date.Hour() != 1 || picker.Date.Minute() != 30 {
		t.Skipf("setup: %v is not a repeated 1:30", picker.Date)
	}
	openPicker(t, s, picker)
	clickNode(s, s.Named("Increase minute"))
	s.Do(func() {
		if picker.Date.Hour() != 1 || picker.Date.Minute() != 31 {
			t.Errorf("one minute on from the second 1:30 gave %v", picker.Date)
		}
		if picker.Date.Sub(time.Date(2026, time.November, 1, 7, 30, 0, 0, time.UTC)) != time.Minute {
			t.Errorf("the instant moved by %v, want one minute", picker.Date.Sub(time.Date(2026, time.November, 1, 7, 30, 0, 0, time.UTC)))
		}
		if _, off := picker.Date.Zone(); off != -6*3600 {
			t.Errorf("the offset is %d, want CST -6h (the second occurrence)", off)
		}
	})
	s.Do(func() { picker.Close() })
}

func TestCompletingAfterTheAppMovedTheStart(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Stay")
		picker.Mode = kvitui.CalendarRange
		return kvitui.Width(ui, kvitui.Px(360), picker)
	})
	openPicker(t, s, picker)
	clickNode(s, dayNode(t, s, "Wednesday, December 16, 2026"))
	s.Do(func() {
		picker.Start = calendarDate(2026, time.December, 21)
	})
	clickNode(s, dayNode(t, s, "Sunday, December 20, 2026"))
	s.Do(func() {
		if picker.Start.After(picker.End) {
			t.Errorf("the app got a reversed range %v to %v", picker.Start, picker.End)
		}
		if !sameDay(picker.Start, calendarDate(2026, time.December, 20)) || !sameDay(picker.End, calendarDate(2026, time.December, 21)) {
			t.Errorf("range is %v to %v, want December 20 to 21 in order", picker.Start, picker.End)
		}
	})
}

func TestSamoaCalendarHasNoRepeatedDay(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	loc, err := time.LoadLocation("Pacific/Apia")
	if err != nil {
		t.Skip(err)
	}
	saved := time.Local
	time.Local = loc
	t.Cleanup(func() { time.Local = saved })
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		cal := kvitui.NewCalendar(ui, "Start date")
		cal.Date = time.Date(2011, time.December, 31, 12, 0, 0, 0, loc)
		return cal
	})
	dayNode(t, s, "Saturday, December 31, 2011")
	// The Friday column of that week has no December 30: no node for it.
	if n := s.Named("Friday, December 30, 2011"); n != nil {
		t.Errorf("December 30, which Samoa skipped, is shown: %+v", n)
	}
	clickNode(s, dayNode(t, s, "Saturday, December 31, 2011"))
	s.Screen.KeyPress(unison.KeyLeft, 0)
	if f := s.Focused(); f == nil || f.Name != "Thursday, December 29, 2011" {
		t.Errorf("Left from December 31 put the keyboard on %+v, want December 29", f)
	}
}

func TestBritishHourSteppingCrossesMidnight(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		ui.Locale = language.BritishEnglish
		picker = kvitui.NewCalendarPicker(ui, "Appointment")
		picker.ShowTime = true
		picker.Date = time.Date(2026, time.December, 18, 23, 59, 0, 0, time.Local)
		return kvitui.Width(ui, kvitui.Px(380), picker)
	})
	openPicker(t, s, picker)
	clickNode(s, s.Named("Increase minute"))
	s.Do(func() {
		if !sameDay(picker.Date, calendarDate(2026, time.December, 19)) || picker.Date.Hour() != 0 || picker.Date.Minute() != 0 {
			t.Errorf("Increase minute at 23:59 gave %v, want next day 00:00", picker.Date)
		}
	})
	// The announced limits are the day's hours, not the crossing values.
	if n := s.Named("Hour"); n != nil && (n.Min != 0 || n.Max != 23) {
		t.Errorf("the hour stepper announces %v to %v, want 0 to 23", n.Min, n.Max)
	}
	s.Do(func() { picker.Close() })
}

func TestLongLegendScrollsInsideTheWindow(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Start date")
		picker.ShowMarkLegend = true
		picker.Date = calendarDate(2026, time.December, 15)
		picker.MarkDay = func(day time.Time) string {
			return "Mark " + day.Format("2006-01-02")
		}
		return kvitui.Width(ui, kvitui.Px(300), picker)
	})
	s.Do(func() { s.Window.Window.SetContentRect(geom.NewRect(0, 0, 880, 600)) })
	s.Sync()
	openPicker(t, s, picker)
	var dlg *accessibility.Node
	for _, n := range s.Nodes(role.Dialog) {
		dlg = n
	}
	if dlg == nil {
		t.Fatal("no popover dialog")
	}
	content := s.Window.Window.Content().FrameRect()
	if dlg.Bounds.Bottom() > content.Bottom() || dlg.Bounds.Right() > content.Right() {
		t.Fatalf("the popover stands %v..%v, outside the window content %v", dlg.Bounds.Y, dlg.Bounds.Bottom(), content)
	}
	// The footer is reachable by scrolling the popover's region to it.
	footer := s.Named("Clear date")
	if footer == nil {
		t.Fatal("no Clear date button")
	}
	s.Screen.PerformAccessibilityAction(accessibility.ActionRequest{Node: footer.ID, Action: accessibility.ScrollIntoView})
	s.Sync()
	again := s.Named("Clear date")
	if again == nil || again.Bounds.Bottom() > content.Bottom() || again.Bounds.Y < content.Y {
		t.Errorf("after scrolling, Clear date stands at %+v, window content %v", again, content)
	}
	s.Do(func() { picker.Close() })
}

func TestPageDownPastTheLatestDayKeepsFocusOnAnAvailableDay(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		cal := kvitui.NewCalendar(ui, "Start date")
		cal.DisabledWeekdays = []time.Weekday{time.Sunday}
		cal.Max = calendarDate(2026, time.December, 27)
		cal.Date = calendarDate(2026, time.December, 15)
		return cal
	})
	clickNode(s, dayNode(t, s, "Tuesday, December 15, 2026"))
	s.Screen.KeyPress(unison.KeyPageDown, 0)
	if f := s.Focused(); f == nil || f.Name != "Saturday, December 26, 2026" {
		t.Errorf("Page Down past the latest date left the keyboard on %+v, want December 26", f)
	}
	s.Screen.KeyPress(unison.KeyReturn, 0)
	s.Sync()
}

func systemLookPopupKeepsLastColumn(t *testing.T, look kvitui.Look) {
	t.Helper()
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{Look: look}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Start date")
		picker.Date = calendarDate(2026, time.December, 15)
		picker.MarkDay = func(day time.Time) string {
			if day.Day() == 19 {
				return "Saturday mark"
			}
			return ""
		}
		return kvitui.Width(ui, kvitui.Px(300), picker)
	})
	openPicker(t, s, picker)
	var dlg *accessibility.Node
	for _, n := range s.Nodes(role.Dialog) {
		dlg = n
	}
	if dlg == nil {
		t.Fatal("no popover dialog")
	}
	sat := dayNode(t, s, "Saturday, December 19, 2026, Saturday mark")
	// The visible area inside the popup: its scrolling region, inset
	// by the popover's padding and without the scroll bar's strip.
	visibleRight := dlg.Bounds.Right()
	for _, n := range s.Nodes(role.ScrollArea) {
		if n.Bounds.X >= dlg.Bounds.X && n.Bounds.Right() <= dlg.Bounds.Right() {
			visibleRight = n.Bounds.Right()
		}
	}
	if sat.Bounds.Right() > visibleRight {
		t.Errorf("look %v: Saturday's cell ends at %v, outside the visible area ending %v (popup ends %v)", look, sat.Bounds.Right(), visibleRight, dlg.Bounds.Right())
	}
	s.Do(func() { picker.Close() })
}

func TestWindowsLookPopupKeepsTheLastColumnInside(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	systemLookPopupKeepsLastColumn(t, kvitui.LookWindows)
}

func TestMacLookPopupKeepsTheLastColumnInside(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	systemLookPopupKeepsLastColumn(t, kvitui.LookMac)
}

func TestRowAnchoredModalPopoverPassesToOtherButtons(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var pop *kvitui.Popover
	var other *kvitui.Button
	pressed := 0
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		other = kvitui.NewButton(ui, "Apply")
		other.OnClick = func() { pressed++ }
		trigger := kvitui.NewButton(ui, "Open popover")
		pop = kvitui.NewPopover(ui, "Choices", kvitui.NewLabel(ui, "Pick one"))
		pop.ModalPress = kvitui.ModalPressPasses
		row := kvitui.Row(ui, kvitui.SizeSpace, trigger, other)
		trigger.OnClick = func() {
			if pop.Opened() {
				pop.Close()
			} else {
				pop.OpenModal(row, kvitui.PlaceBelow(ui, row))
			}
		}
		return row
	})
	clickNode(s, s.Named("Open popover"))
	s.WaitFor("the popover to open", func() bool { return pop.Opened() })
	clickNode(s, s.Named("Apply"))
	s.Do(func() {
		if pressed != 1 {
			t.Errorf("Apply in the anchor row was pressed %d times, want 1", pressed)
		}
		if pop.Opened() {
			t.Errorf("the popover stayed open")
		}
	})
}

func TestSkipPastMidnightIntoForbiddenDayIsRefused(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	loc, err := time.LoadLocation("America/Santiago")
	if err != nil {
		t.Skip(err)
	}
	saved := time.Local
	time.Local = loc
	t.Cleanup(func() { time.Local = saved })
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Appointment")
		picker.ShowTime = true
		picker.Min = time.Date(2026, time.September, 6, 12, 0, 0, 0, loc)
		picker.Date = time.Date(2026, time.September, 6, 4, 30, 0, 0, time.UTC).In(loc)
		return kvitui.Width(ui, kvitui.Px(380), picker)
	})
	openPicker(t, s, picker)
	clickNode(s, s.Named("Decrease hour"))
	s.Do(func() {
		if !sameDay(picker.Date, time.Date(2026, time.September, 6, 12, 0, 0, 0, loc)) || picker.Date.Hour() != 1 || picker.Date.Minute() != 30 {
			t.Errorf("decreasing into September 5 (before the earliest date) changed the time to %v, want September 6 1:30 AM kept", picker.Date)
		}
	})
	s.Do(func() { picker.Close() })
}

func TestLordHoweRepeatedHourStepping(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	loc, err := time.LoadLocation("Australia/Lord_Howe")
	if err != nil {
		t.Skip(err)
	}
	saved := time.Local
	time.Local = loc
	t.Cleanup(func() { time.Local = saved })
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Appointment")
		picker.ShowTime = true
		// The first 1:45 AM on April 5, 2026: 14:45 UTC, at +11 before
		// the half-hour fall-back to +10:30.
		picker.Date = time.Date(2026, time.April, 4, 14, 45, 0, 0, time.UTC).In(loc)
		return kvitui.Width(ui, kvitui.Px(380), picker)
	})
	if picker.Date.Hour() != 1 {
		t.Skipf("setup: %v is not a repeated 1:45", picker.Date)
	}
	before := picker.Date
	openPicker(t, s, picker)
	clickNode(s, s.Named("Decrease minute"))
	s.Do(func() {
		if picker.Date.Sub(before) != -time.Minute {
			t.Errorf("decreasing the minute moved the instant by %v, want -1m (%v -> %v)", picker.Date.Sub(before), before, picker.Date)
		}
		if _, off := picker.Date.Zone(); off != 39600 {
			t.Errorf("the offset is %d, want +11 (the first occurrence)", off)
		}
	})
	s.Do(func() { picker.Close() })
}

func TestRepeatedHourRangeStaysInOrder(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	restore := centralTime(t)
	t.Cleanup(restore)
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Stay")
		picker.Mode = kvitui.CalendarRange
		picker.ShowTime = true
		// First 1:50 AM to second 1:10 AM on November 1, 2026.
		picker.Start = time.Date(2026, time.November, 1, 6, 50, 0, 0, time.UTC).In(time.Local)
		picker.End = time.Date(2026, time.November, 1, 7, 10, 0, 0, time.UTC).In(time.Local)
		return kvitui.Width(ui, kvitui.Px(420), picker)
	})
	if picker.Start.Hour() != 1 || picker.End.Hour() != 1 {
		t.Skipf("setup: %v to %v", picker.Start, picker.End)
	}
	openPicker(t, s, picker)
	clickNode(s, s.Named("Increase start minute"))
	s.Do(func() {
		if picker.Start.After(picker.End) {
			t.Errorf("the range reversed: %v to %v", picker.Start, picker.End)
		}
		wantStart := time.Date(2026, time.November, 1, 6, 51, 0, 0, time.UTC)
		wantEnd := time.Date(2026, time.November, 1, 7, 10, 0, 0, time.UTC)
		if !picker.Start.Equal(wantStart) {
			t.Errorf("the start is %v (%v), want 06:51 UTC advanced one minute from the first 1:50", picker.Start, picker.Start.UTC())
		}
		if !picker.End.Equal(wantEnd) {
			t.Errorf("the end changed to %v, want unchanged at 07:10 UTC", picker.End)
		}
	})
	s.Do(func() { picker.Close() })
}

func TestUnfinishedRangeStartCanBeEdited(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Stay")
		picker.Mode = kvitui.CalendarRange
		picker.Start = calendarDate(2026, time.December, 18)
		return kvitui.Width(ui, kvitui.Px(360), picker)
	})
	s.Screen.Click(dayNode(t, s, "Stay").Bounds.Center())
	s.Do(func() { picker.SetText("Dec 19, 2026 – …") })
	s.Screen.KeyPress(unison.KeyReturn, 0)
	s.Sync()
	s.Do(func() {
		if picker.Error != "" {
			t.Errorf("editing the unfinished range: error %q", picker.Error)
		}
		if !sameDay(picker.Start, calendarDate(2026, time.December, 19)) || !picker.End.IsZero() {
			t.Errorf("start %v end %v, want December 19 half-chosen", picker.Start, picker.End)
		}
	})
}

func TestReopeningShowsTheChosenMonthAgain(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Start date")
		picker.Date = calendarDate(2026, time.December, 18)
		return kvitui.Width(ui, kvitui.Px(300), picker)
	})
	openPicker(t, s, picker)
	clickNode(s, s.Named("Next month"))
	s.Screen.KeyPress(unison.KeyEscape, 0)
	s.WaitFor("the calendar to close", func() bool { return !picker.Opened() })
	s.Do(func() { picker.Open() })
	s.WaitFor("the calendar to reopen", func() bool { return picker.Opened() })
	if f := s.Focused(); f == nil || f.Name != "Friday, December 18, 2026" {
		t.Errorf("on reopening the keyboard is on %+v, want the chosen December 18", f)
	}
	s.Do(func() { picker.Close() })
}

func TestStandaloneCalendarStaysInTheWindow(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var cal *kvitui.Calendar
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		cal = kvitui.NewCalendar(ui, "Stay")
		cal.Mode = kvitui.CalendarRange
		cal.ShowPresets = true
		cal.ShowMarkLegend = true
		for _, label := range []string{"Alpha stretch", "Beta stretch", "Gamma stretch", "Delta stretch", "Epsilon", "Zeta"} {
			cal.CustomPresets = append(cal.CustomPresets, kvitui.CalendarPreset{
				Label: label, Start: calendarDate(2026, time.December, 1), End: calendarDate(2026, time.December, 5)})
		}
		cal.MarkDay = func(day time.Time) string { return "Mark " + day.Format("2006-01-02") }
		cal.Date = calendarDate(2026, time.December, 15)
		return cal
	})
	s.Do(func() { s.Window.Window.SetContentRect(geom.NewRect(0, 0, 880, 600)) })
	s.Sync()
	s.Do(func() {
		content := s.Window.Window.Content().FrameRect()
		frame := cal.FrameRect()
		if frame.Right() > content.Right() {
			t.Errorf("the calendar ends at %v, outside the window content ending %v", frame.Right(), content.Right())
		}
	})
	for _, label := range []string{"Alpha stretch", "Zeta"} {
		n := s.Named(label)
		if n == nil {
			t.Fatalf("no preset named %q", label)
		}
		if n.Bounds.Right() > cal.FrameRect().Right()+32 {
			t.Errorf("preset %q ends at %v, well outside the calendar ending %v", label, n.Bounds.Right(), cal.FrameRect().Right())
		}
	}
}

func TestClearedStartDoesNotReappearAsEnd(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Stay")
		picker.Mode = kvitui.CalendarRange
		picker.Start = calendarDate(2026, time.December, 18)
		return kvitui.Width(ui, kvitui.Px(360), picker)
	})
	openPicker(t, s, picker)
	s.Do(func() { picker.Start = time.Time{} })
	clickNode(s, dayNode(t, s, "Wednesday, December 16, 2026"))
	s.Do(func() {
		if !sameDay(picker.Start, calendarDate(2026, time.December, 16)) || !picker.End.IsZero() {
			t.Errorf("after clearing then clicking: %v to %v, want a half-chosen December 16", picker.Start, picker.End)
		}
	})
	s.Do(picker.Close)
}

func TestModeSwitchAppliesToTheNextClick(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Appointment")
		picker.Mode = kvitui.CalendarRange
		picker.Start = calendarDate(2026, time.December, 15)
		return kvitui.Width(ui, kvitui.Px(340), picker)
	})
	openPicker(t, s, picker)
	s.Do(func() {
		picker.Mode = kvitui.CalendarSingle
		picker.Date = calendarDate(2026, time.December, 21)
	})
	clickNode(s, dayNode(t, s, "Wednesday, December 16, 2026"))
	s.Do(func() {
		if !sameDay(picker.Date, calendarDate(2026, time.December, 16)) {
			t.Errorf("after switching to single and clicking: Date %v, want December 16", picker.Date)
		}
	})
}

func TestTurningOffTimeStopsStepping(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Appointment")
		picker.ShowTime = true
		picker.Date = time.Date(2026, time.December, 18, 23, 59, 0, 0, time.Local)
		return kvitui.Width(ui, kvitui.Px(380), picker)
	})
	openPicker(t, s, picker)
	s.Do(func() { picker.ShowTime = false })
	clickNode(s, s.Named("Increase minute"))
	s.Do(func() {
		if !sameDay(picker.Date, calendarDate(2026, time.December, 18)) || picker.Date.Hour() != 23 {
			t.Errorf("with time turned off, Increase minute gave %v", picker.Date)
		}
	})
	s.Do(picker.Close)
}

func TestOldSingleDateDoesNotBlockRangeTimeChanges(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Stay")
		picker.Mode = kvitui.CalendarRange
		picker.ShowTime = true
		picker.Min = calendarDate(2026, time.December, 18)
		picker.Date = calendarDate(2026, time.December, 10) // unused in range mode, before Min
		picker.Start = time.Date(2026, time.December, 19, 9, 0, 0, 0, time.Local)
		picker.End = time.Date(2026, time.December, 20, 17, 0, 0, 0, time.Local)
		return kvitui.Width(ui, kvitui.Px(420), picker)
	})
	openPicker(t, s, picker)
	clickNode(s, s.Named("Increase end minute"))
	s.Do(func() {
		if picker.End.Minute() != 1 {
			t.Errorf("end minute is %v, want 17:01", picker.End)
		}
	})
	s.Do(picker.Close)
}

func TestRejectedEndAdvanceRestoresBothDates(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Stay")
		picker.Mode = kvitui.CalendarRange
		picker.ShowTime = true
		picker.ShowSeconds = true
		picker.Start = time.Date(2026, time.December, 16, 9, 0, 0, 0, time.Local)
		picker.End = time.Date(2026, time.December, 20, 23, 59, 59, 0, time.Local)
		return kvitui.Width(ui, kvitui.Px(460), picker)
	})
	openPicker(t, s, picker)
	s.Do(func() {
		picker.Min = calendarDate(2026, time.December, 18)
	})
	clickNode(s, s.Named("Increase end second"))
	s.Do(func() {
		if !sameDay(picker.End, calendarDate(2026, time.December, 20)) || picker.End.Hour() != 23 {
			t.Errorf("the refused end advance changed the end to %v", picker.End)
		}
		if !sameDay(picker.Start, calendarDate(2026, time.December, 16)) {
			t.Errorf("the refused step changed the start (saved polluted) to %v", picker.Start)
		}
	})
	s.Do(picker.Close)
}

func TestLordHoweDecreaseMinuteAcrossTheGap(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	loc, err := time.LoadLocation("Australia/Lord_Howe")
	if err != nil {
		t.Skip(err)
	}
	saved := time.Local
	time.Local = loc
	t.Cleanup(func() { time.Local = saved })
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Appointment")
		picker.ShowTime = true
		// 2:30 AM on October 4, 2026: the first valid time after the
		// half-hour jump (2:00 clocks became 2:30).
		picker.Date = time.Date(2026, time.October, 4, 2, 30, 0, 0, loc)
		return kvitui.Width(ui, kvitui.Px(380), picker)
	})
	before := picker.Date
	openPicker(t, s, picker)
	clickNode(s, s.Named("Decrease minute"))
	s.Do(func() {
		if picker.Date.Sub(before) != -time.Minute {
			t.Errorf("decreasing from 2:30 moved the instant by %v (%v -> %v), want -1m to 1:59", picker.Date.Sub(before), before, picker.Date)
		}
		if picker.Date.Hour() != 1 || picker.Date.Minute() != 59 {
			t.Errorf("decreasing from 2:30 gave %v, want 1:59", picker.Date)
		}
	})
	s.Do(picker.Close)
}

func TestChicagoIncreaseMinuteAcrossTheGap(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	restore := centralTime(t)
	t.Cleanup(restore)
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Appointment")
		picker.ShowTime = true
		picker.Date = time.Date(2026, time.March, 8, 1, 59, 0, 0, time.Local)
		return kvitui.Width(ui, kvitui.Px(380), picker)
	})
	openPicker(t, s, picker)
	clickNode(s, s.Named("Increase minute"))
	s.Do(func() {
		if picker.Date.Hour() != 3 || picker.Date.Minute() != 0 {
			t.Errorf("increasing from 1:59 AM on March 8 gave %v, want 3:00 AM", picker.Date)
		}
		if picker.Error != "" {
			t.Errorf("error %q", picker.Error)
		}
	})
	s.Do(picker.Close)
}

func TestSamoaWeekdayColumnsStartOnFriday(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	loc, err := time.LoadLocation("Pacific/Apia")
	if err != nil {
		t.Skip(err)
	}
	saved := time.Local
	time.Local = loc
	t.Cleanup(func() { time.Local = saved })
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		cal := kvitui.NewCalendar(ui, "Start date")
		cal.Date = time.Date(2012, time.January, 1, 12, 0, 0, 0, loc)
		cal.WeekStartsOn = time.Friday
		return cal
	})
	jan1 := dayNode(t, s, "Sunday, January 1, 2012")
	// Columns run Friday first. The week holding January 1 starts on
	// the skipped Friday December 30, which stands blank: December 31
	// (Saturday) is in the second column and January 1 (Sunday) in the
	// third, a day apart, on the same row. December 29 belongs to the
	// week before and is not on show.
	dec31 := dayNode(t, s, "Saturday, December 31, 2011")
	if jan1.Bounds.Y != dec31.Bounds.Y || jan1.Bounds.X != dec31.Bounds.X+32 {
		t.Errorf("columns misplaced: Dec31 %v, Jan1 %v, want Jan1 one column after Dec31 on their row", dec31.Bounds, jan1.Bounds)
	}
	if n := s.Named("Thursday, December 29, 2011"); n != nil {
		t.Errorf("December 29, in the previous week, is shown in this month grid")
	}
	if n := s.Named("Friday, December 30, 2011"); n != nil {
		t.Errorf("the skipped December 30 is shown: %+v", n)
	}
}

func TestCaseyRepeatedHourDecrease(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	loc, err := time.LoadLocation("Antarctica/Casey")
	if err != nil {
		t.Skip(err)
	}
	saved := time.Local
	time.Local = loc
	t.Cleanup(func() { time.Local = saved })
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Appointment")
		picker.ShowTime = true
		// The first 1:45 AM on March 8, 2020 at Casey (17:45 UTC March 7).
		picker.Date = time.Date(2020, time.March, 7, 14, 45, 0, 0, time.UTC).In(loc)
		return kvitui.Width(ui, kvitui.Px(380), picker)
	})
	if picker.Date.Hour() != 1 || picker.Date.Minute() != 45 {
		t.Skipf("setup: %v is not a repeated 1:45", picker.Date)
	}
	before := picker.Date
	openPicker(t, s, picker)
	clickNode(s, s.Named("Decrease minute"))
	s.Do(func() {
		if picker.Date.Sub(before) != -time.Minute {
			t.Errorf("decreasing moved the instant by %v, want -1m (%v -> %v)", picker.Date.Sub(before), before, picker.Date)
		}
	})
	s.Do(picker.Close)
}

func TestRejectedClickKeepsTheAppsNewerStart(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Stay")
		picker.Mode = kvitui.CalendarRange
		picker.Start = calendarDate(2026, time.December, 18)
		return kvitui.Width(ui, kvitui.Px(360), picker)
	})
	openPicker(t, s, picker)
	s.Do(func() {
		picker.Start = calendarDate(2026, time.December, 22)
		picker.Min = calendarDate(2026, time.December, 20)
	})
	clickNode(s, dayNode(t, s, "Wednesday, December 16, 2026"))
	s.Do(func() {
		if !sameDay(picker.Start, calendarDate(2026, time.December, 22)) {
			t.Errorf("the rejected click restored the start to %v, want the app's December 22", picker.Start)
		}
	})
	s.Do(picker.Close)
}

func TestCompletingWithAClearedStart(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Stay")
		picker.Mode = kvitui.CalendarRange
		picker.Start = calendarDate(2026, time.December, 18)
		return kvitui.Width(ui, kvitui.Px(360), picker)
	})
	openPicker(t, s, picker)
	s.Do(func() { picker.Start = time.Time{} })
	clickNode(s, dayNode(t, s, "Wednesday, December 16, 2026"))
	s.Do(func() {
		if !sameDay(picker.Start, calendarDate(2026, time.December, 16)) || !picker.End.IsZero() {
			t.Errorf("after clearing then clicking: %v to %v, want a half-chosen December 16", picker.Start, picker.End)
		}
	})
	s.Do(picker.Close)
}

func TestPresetAfterLimitsChangeKeepsItsDays(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Stay")
		picker.Mode = kvitui.CalendarRange
		picker.CustomPresets = []kvitui.CalendarPreset{
			{Label: "Trip", Start: calendarDate(2026, time.December, 16), End: calendarDate(2026, time.December, 20)},
		}
		return kvitui.Width(ui, kvitui.Px(340), picker)
	})
	openPicker(t, s, picker)
	s.Do(func() { picker.Min = calendarDate(2026, time.December, 17) })
	clickNode(s, s.Named("Trip"))
	s.Do(func() {
		if !sameDay(picker.Start, calendarDate(2026, time.December, 17)) || !sameDay(picker.End, calendarDate(2026, time.December, 20)) {
			t.Errorf("preset after the limit move gave %v to %v, want December 17–20", picker.Start, picker.End)
		}
	})
}

func TestSwitchingToSingleIgnoresEndSteppers(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Appointment")
		picker.Mode = kvitui.CalendarRange
		picker.ShowTime = true
		picker.Start = time.Date(2026, time.December, 18, 9, 0, 0, 0, time.Local)
		picker.End = time.Date(2026, time.December, 20, 17, 0, 0, 0, time.Local)
		return kvitui.Width(ui, kvitui.Px(400), picker)
	})
	openPicker(t, s, picker)
	s.Do(func() {
		picker.Mode = kvitui.CalendarSingle
		picker.Date = time.Date(2026, time.December, 21, 23, 59, 0, 0, time.Local)
	})
	// The end minute stepper from the range mode, pressed by its node.
	if n := s.Named("Increase end minute"); n != nil {
		s.Screen.PerformAccessibilityAction(accessibility.ActionRequest{Node: n.ID, Action: accessibility.Press})
		s.Sync()
	}
	s.Do(func() {
		if !sameDay(picker.Date, calendarDate(2026, time.December, 21)) || picker.Date.Hour() != 23 || picker.Date.Minute() != 59 {
			t.Errorf("the obsolete end button changed the appointment to %v", picker.Date)
		}
	})
	s.Do(picker.Close)
}

// The arrow keys step the time as the buttons do, past the hour's end too.
func TestTheArrowKeysStepAPickersTime(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Appointment")
		picker.ShowTime = true
		picker.Date = time.Date(2026, time.December, 18, 9, 58, 0, 0, time.Local)
		return kvitui.Width(ui, kvitui.Px(380), picker)
	})
	openPicker(t, s, picker)
	onMinute := func() (on bool) {
		s.Do(func() {
			if f := s.Window.CurrentFocus(); f != nil && f.Parent() != nil {
				st, ok := f.Parent().Self.(*kvitui.Stepper)
				on = ok && st.Label == "Minute"
			}
		})
		return on
	}
	for range 40 {
		if onMinute() {
			break
		}
		s.Screen.KeyPress(unison.KeyTab, 0)
	}
	if !onMinute() {
		t.Fatal("Tab does not reach the minute")
	}
	for _, step := range []struct {
		key  unison.KeyCode
		want string
	}{{unison.KeyUp, "09:59"}, {unison.KeyUp, "10:00"}, {unison.KeyDown, "09:59"}, {unison.KeyPageUp, "09:59"}} {
		s.Screen.KeyPress(step.key, 0)
		s.Sync()
		if got := picker.Date.Format("15:04"); got != step.want {
			t.Errorf("the key made the time %s, want %s", got, step.want)
		}
	}
	s.Do(picker.Close)
}

// Holding a time stepper's button goes on past the end of the hour, and stops
// where the next step would be on a day that cannot be chosen.
func TestHoldingATimeStepperStopsAtADayThatCannotBeChosen(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Appointment")
		picker.ShowTime = true
		picker.Max = calendarDate(2026, time.December, 18)
		picker.Date = time.Date(2026, time.December, 18, 22, 58, 0, 0, time.Local)
		return kvitui.Width(ui, kvitui.Px(380), picker)
	})
	hold := func(button string, until func() bool) {
		t.Helper()
		openPicker(t, s, picker)
		n := s.Named(button)
		if n == nil {
			t.Fatalf("there is no %q", button)
		}
		at := n.Bounds.Center()
		s.Screen.MouseDown(at, unison.ButtonLeft, 0)
		s.WaitFor(button, until)
		s.Screen.MouseUp(at, unison.ButtonLeft, 0)
		s.Sync()
	}
	hold("Increase minute", func() bool { return picker.Date.Hour() == 23 && picker.Date.Minute() == 1 })
	s.Do(picker.Close)
	hold("Increase hour", func() bool { return picker.Error != "" })
	s.Do(func() {
		if d := picker.Date; d.Day() != 18 || d.Hour() != 23 {
			t.Errorf("the date is %v, want the last hour of the last day", d)
		}
	})
}

func TestSteppingBeforeRedrawUsesTheLatestTime(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Appointment")
		picker.ShowTime = true
		picker.MinuteStep = 15
		picker.Date = time.Date(2026, time.December, 18, 9, 0, 0, 0, time.Local)
		return kvitui.Width(ui, kvitui.Px(380), picker)
	})
	openPicker(t, s, picker)
	s.Do(func() {
		picker.Date = time.Date(2026, time.December, 18, 17, 58, 0, 0, time.Local)
	})
	// No layout between the app's change and the press.
	clickNode(s, s.Named("Increase minute"))
	s.Do(func() {
		if picker.Date.Hour() != 18 || picker.Date.Minute() != 0 {
			t.Errorf("one quarter step from the new 5:58 PM gave %v, want 6:00 PM", picker.Date)
		}
	})
	s.Do(picker.Close)
}

func TestCaseyFirstRepeatedHourDecrease(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	loc, err := time.LoadLocation("Antarctica/Casey")
	if err != nil {
		t.Skip(err)
	}
	saved := time.Local
	time.Local = loc
	t.Cleanup(func() { time.Local = saved })
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Appointment")
		picker.ShowTime = true
		// The first 1:45 AM on March 8, 2020 at Casey: 16:45 UTC March 7.
		picker.Date = time.Date(2020, time.March, 7, 14, 45, 0, 0, time.UTC).In(loc)
		return kvitui.Width(ui, kvitui.Px(380), picker)
	})
	if _, off := picker.Date.Zone(); off != 39600 {
		t.Skipf("setup: %v has offset %d, want the first occurrence at +11", picker.Date, off)
	}
	before := picker.Date
	openPicker(t, s, picker)
	clickNode(s, s.Named("Decrease minute"))
	s.Do(func() {
		if picker.Date.Sub(before) != -time.Minute {
			t.Errorf("decreasing moved the instant by %v, want -1m", picker.Date.Sub(before))
		}
	})
	s.Do(picker.Close)
}

func TestRejectedEndAdvanceKeepsBothDates(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Stay")
		picker.Mode = kvitui.CalendarRange
		picker.ShowTime = true
		picker.ShowSeconds = true
		picker.Start = time.Date(2026, time.December, 16, 9, 0, 0, 0, time.Local)
		picker.End = time.Date(2026, time.December, 20, 23, 59, 59, 0, time.Local)
		return kvitui.Width(ui, kvitui.Px(460), picker)
	})
	openPicker(t, s, picker)
	s.Do(func() { picker.Min = calendarDate(2026, time.December, 18) })
	clickNode(s, s.Named("Increase end second"))
	s.Do(func() {
		if !sameDay(picker.Start, calendarDate(2026, time.December, 16)) {
			t.Errorf("start changed to %v on a refused step", picker.Start)
		}
		if !sameDay(picker.End, calendarDate(2026, time.December, 20)) || picker.End.Hour() != 23 {
			t.Errorf("end changed to %v on a refused step", picker.End)
		}
	})
	s.Do(picker.Close)
}

func TestDecreasingEndMinuteDoesNotReverseRangeBySeconds(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Stay")
		picker.Mode = kvitui.CalendarRange
		picker.ShowTime = true
		picker.Start = time.Date(2026, time.December, 18, 9, 40, 57, 0, time.Local)
		picker.End = time.Date(2026, time.December, 18, 9, 41, 0, 0, time.Local)
		return kvitui.Width(ui, kvitui.Px(420), picker)
	})
	openPicker(t, s, picker)
	clickNode(s, s.Named("Decrease end minute"))
	s.Do(func() {
		if picker.End.Before(picker.Start) {
			t.Errorf("the range reversed: %v to %v", picker.Start, picker.End)
		}
		if picker.Start.Second() != 57 {
			t.Errorf("the start's seconds changed to %v", picker.Start)
		}
	})
	s.Do(picker.Close)
}

func TestPresetKeepsItsDaysWhenLimitsMove(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var picker *kvitui.CalendarPicker
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		picker = kvitui.NewCalendarPicker(ui, "Stay")
		picker.Mode = kvitui.CalendarRange
		picker.CustomPresets = []kvitui.CalendarPreset{
			{Label: "Trip", Start: calendarDate(2026, time.December, 16), End: calendarDate(2026, time.December, 20)},
		}
		return kvitui.Width(ui, kvitui.Px(340), picker)
	})
	openPicker(t, s, picker)
	s.Do(func() { picker.Min = calendarDate(2026, time.December, 17) })
	clickNode(s, s.Named("Trip"))
	s.Do(func() {
		if !sameDay(picker.Start, calendarDate(2026, time.December, 17)) || !sameDay(picker.End, calendarDate(2026, time.December, 20)) {
			t.Errorf("preset gave %v to %v, want December 17–20", picker.Start, picker.End)
		}
	})
}

func TestDuplicatePresetNamesKeepTheirOwnDates(t *testing.T) {
	t.Cleanup(kvitui.SetCalendarNow(func() time.Time { return calendarDate(2026, time.December, 27) }))
	var cal *kvitui.Calendar
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		cal = kvitui.NewCalendar(ui, "Stay")
		cal.Mode = kvitui.CalendarRange
		cal.CustomPresets = []kvitui.CalendarPreset{
			{Label: "Trip", Start: calendarDate(2026, time.December, 16), End: calendarDate(2026, time.December, 18)},
			{Label: "Trip", Start: calendarDate(2026, time.December, 22), End: calendarDate(2026, time.December, 24)},
		}
		return cal
	})
	nodes := s.Nodes(role.Button)
	var second *accessibility.Node
	count := 0
	for _, n := range nodes {
		if n.Name == "Trip" {
			count++
			if second == nil || n.Bounds.X > second.Bounds.X {
				second = n
			}
		}
	}
	if count != 2 || second == nil {
		t.Fatalf("found %d Trip buttons", count)
	}
	clickNode(s, second)
	s.Do(func() {
		if !sameDay(cal.Start, calendarDate(2026, time.December, 22)) || !sameDay(cal.End, calendarDate(2026, time.December, 24)) {
			t.Errorf("the second Trip chose %v to %v, want its own December 22–24", cal.Start, cal.End)
		}
	})
}
