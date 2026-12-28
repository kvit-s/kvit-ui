package main

// The Controls group's specimens.

import (
	"time"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/accessibility"
	"github.com/richardwilkes/unison/enums/paintstyle"
)

func tabForms(ui *kvitui.UI) unison.Paneler {
	all := kvitui.NewTab(ui, "All")
	all.Selected, all.Count = true, 1284
	uncategorised := kvitui.NewTab(ui, "Uncategorised")
	uncategorised.Count = 47
	return kvitui.Row(ui, kvitui.Px(0), all, uncategorised, kvitui.NewTab(ui, "Disputed"))
}

func tabExplanations(ui *kvitui.UI) unison.Paneler {
	changes := kvitui.NewTab(ui, "Changes")
	changes.Selected = true
	changes.Explanation = "What this version changed."
	source := kvitui.NewTab(ui, "Source")
	source.Explanation = "The file as plain text."
	history := kvitui.NewTab(ui, "History")
	history.Explanation = "Every version and who wrote it."
	return kvitui.Row(ui, kvitui.Px(0), changes, source, history)
}

func buttonForms(ui *kvitui.UI) unison.Paneler {
	row := func(label, symbol string, busy bool) *unison.Panel {
		var buttons []unison.Paneler
		for _, form := range []kvitui.ButtonForm{kvitui.ButtonPrimary, kvitui.ButtonOrdinary, kvitui.ButtonQuiet} {
			b := kvitui.NewButton(ui, label)
			b.Form, b.Symbol, b.Busy = form, symbol, busy
			b.BusyText = "Saving…"
			buttons = append(buttons, b)
		}
		return kvitui.Row(ui, kvitui.SizeSpace, buttons...)
	}
	return kvitui.Column(ui, kvitui.SizeSpace, row("Save", "", false), row("Schedule", "calendar", false), row("Save", "", true))
}

func buttonDanger(ui *kvitui.UI) unison.Paneler {
	primary := kvitui.NewButton(ui, "Delete")
	primary.Form, primary.Danger = kvitui.ButtonPrimary, true
	ordinary := kvitui.NewButton(ui, "Delete")
	ordinary.Danger, ordinary.Symbol = true, "trash"
	disabled := kvitui.NewButton(ui, "Archive")
	disabled.Explanation = "Only a closed account can be archived."
	disabled.SetEnabled(false)
	return kvitui.Row(ui, kvitui.SizeSpace, primary, ordinary, disabled)
}

func buttonChecked(ui *kvitui.UI) unison.Paneler {
	on := kvitui.NewButton(ui, "Select region")
	on.Checkable, on.Checked = true, true
	off := kvitui.NewButton(ui, "Select region")
	off.Checkable = true
	return kvitui.Row(ui, kvitui.SizeSpace, on, off)
}

func buttonVerbatim(ui *kvitui.UI) unison.Paneler {
	// The columns a card can move to, named by the reader. Verbatim keeps
	// each name as they typed it, where the Mac's title case would make the
	// first two look the same, and PlainMenuText keeps the "&" of the last.
	var columns []unison.Paneler
	for _, name := range []string{"in review", "In Review", "R&D"} {
		b := kvitui.NewButton(ui, kvitui.PlainMenuText(name))
		b.Verbatim = true
		columns = append(columns, b)
	}
	return kvitui.Row(ui, kvitui.SizeSpace, columns...)
}

func buttonExplanations(ui *kvitui.UI) unison.Paneler {
	// The reason a control is in the state it is in often lives somewhere the
	// reader cannot see. A disabled button with nothing to say about itself
	// is a grey rectangle and no account of it; Explanation is where that
	// sentence goes, shown on hover and announced as the accessible
	// description. It is read on a disabled button too, which is the case it
	// exists for.
	pull := kvitui.NewButton(ui, "Pull")
	pull.Explanation = "Bring the remote’s 2 commits into this branch."
	push := kvitui.NewButton(ui, "Push")
	push.SetEnabled(false)
	push.Explanation = "Nothing here has been committed yet."
	archive := kvitui.NewButton(ui, "Archive")
	archive.SetEnabled(false)
	archive.Danger = true
	archive.Explanation = "The branch has work that has not been pushed."
	return kvitui.Row(ui, kvitui.SizeSpace, pull, push, archive)
}

func fieldStates(ui *kvitui.UI) unison.Paneler {
	payee := kvitui.NewField(ui)
	payee.Label, payee.Placeholder = "Payee", "Who was paid"
	reference := kvitui.NewField(ui)
	reference.Label = "Reference"
	reference.SetText("TX-00173404")
	amount := kvitui.NewField(ui)
	amount.Label, amount.Error = "Amount", "Not a number"
	amount.SetText("twelve")
	locked := kvitui.NewField(ui)
	locked.Label = "Locked"
	locked.SetText("read only")
	locked.SetEnabled(false)
	return kvitui.Width(ui, kvitui.Px(200), kvitui.Column(ui, kvitui.SizeSpaceLoose, payee, reference, amount, locked))
}

func searchFieldStates(ui *kvitui.UI) unison.Paneler {
	empty := kvitui.NewSearchField(ui)
	empty.Placeholder = "Search transactions"
	filtering := kvitui.NewSearchField(ui)
	filtering.Placeholder = "Search transactions"
	filtering.SetText("harlow")
	filtering.Matches, filtering.MatchedNoun = 47, "transaction"
	// What a screen reader is told is a sentence: the digits grouped by the
	// reader's locale and the plural a word, so "250,000 entries" rather than
	// "250000 entry(s)". A noun that does not take an s says its own plural.
	year := kvitui.NewSearchField(ui)
	year.Placeholder = "Search entries"
	year.SetText("2026")
	year.Matches, year.MatchedNoun, year.MatchedNounPlural = 250000, "entry", "entries"
	return kvitui.Width(ui, kvitui.Px(220), kvitui.Column(ui, kvitui.SizeSpaceLoose, empty, filtering, year))
}

func stepperInterfaceSize(ui *kvitui.UI) unison.Paneler {
	size := kvitui.NewStepper(ui, "Interface size", tokens.MinInterfaceSize, tokens.MaxInterfaceSize)
	size.Unit = "px"
	size.Follow = ui.Interface.FontSize
	size.OnChange = ui.Interface.SetFontSize
	return size
}

func chipButtonTones(ui *kvitui.UI) unison.Paneler {
	chip := func(words string, tone kvitui.Tone) *kvitui.ChipButton {
		c := kvitui.NewChipButton(ui, words)
		c.Tone = tone
		return c
	}
	settled := chip("settled", kvitui.ToneSuccess)
	settled.Strong = true
	disputed := chip("disputed", kvitui.ToneDanger)
	disputed.Strong, disputed.Symbol = true, "warning"
	focused := chip("keyboard focus", kvitui.ToneNeutral)
	focused.Focus()
	return kvitui.Column(ui, kvitui.SizeSpace,
		kvitui.Left(kvitui.Row(ui, kvitui.SizeSpaceNear, chip("neutral", kvitui.ToneNeutral), chip("accent", kvitui.ToneAccent),
			chip("success", kvitui.ToneSuccess), chip("warning", kvitui.ToneWarning), chip("danger", kvitui.ToneDanger),
			chip("info", kvitui.ToneInfo))),
		kvitui.Left(kvitui.Row(ui, kvitui.SizeSpaceNear, settled, disputed, focused)))
}

func chipButtonLeadsTo(ui *kvitui.UI) unison.Paneler {
	// No chevron is drawn for a chip that acts. Whether pressing it discloses
	// a list under the row, leaves the view or opens another window belongs
	// to the destination, which is why the symbol is the caller's to name.
	changes := kvitui.NewChipButton(ui, "3 changes")
	changes.Symbol = "file"
	ahead := kvitui.NewChipButton(ui, "1 ahead")
	ahead.TrailingSymbol = "chevron-right"
	behind := kvitui.NewChipButton(ui, "2 behind")
	behind.TrailingSymbol = "chevron-right"
	browser := kvitui.NewChipButton(ui, "Open in browser")
	browser.TrailingSymbol = "external"
	return kvitui.Row(ui, kvitui.SizeSpaceNear, changes, ahead, behind, browser)
}

func chipButtonUnavailable(ui *kvitui.UI) unison.Paneler {
	// A chip with a reason keeps its place in the tab order, still shows the
	// words in its tooltip and its accessible description, and does nothing
	// when pressed. The fill going away rather than changing hue is what a
	// reader who cannot separate the tones still sees.
	behind := kvitui.NewChipButton(ui, "2 behind")
	behind.UnavailableReason = "The other branch has not been fetched yet."
	inSync := kvitui.NewChipButton(ui, "in sync")
	inSync.Tone, inSync.UnavailableReason = kvitui.ToneSuccess, "There is nothing on either side to compare."
	return kvitui.Row(ui, kvitui.SizeSpaceNear, kvitui.NewChipButton(ui, "1 ahead"), behind, inSync)
}

func chipButtonElided(ui *kvitui.UI) unison.Paneler {
	// The label gives way and the symbols keep their size: a symbol at half
	// width is a smudge, and the trailing one says where pressing this goes.
	// The whole label is in the tooltip once it no longer fits.
	long := kvitui.NewChipButton(ui, "A fact whose whole phrase does not fit in this column")
	long.Symbol, long.TrailingSymbol = "warning", "chevron-right"
	short := kvitui.NewChipButton(ui, "A fact whose whole phrase does not fit in this column")
	return kvitui.Column(ui, kvitui.SizeSpaceSnug,
		kvitui.Width(ui, kvitui.Px(150), long), kvitui.Width(ui, kvitui.Px(90), short))
}

func chipButtonCurrent(ui *kvitui.UI) unison.Paneler {
	// One chip in a row of places to go is where the reader already is:
	// the selection tint under it, the accent on its edge, and bold words,
	// since the tints are nothing in a grayscale screenshot.
	changes := kvitui.NewChipButton(ui, "3 changes")
	changes.Symbol = "diff"
	ahead := kvitui.NewChipButton(ui, "1 ahead")
	ahead.Current, ahead.TrailingSymbol = true, "chevron-right"
	behind := kvitui.NewChipButton(ui, "2 behind")
	behind.TrailingSymbol = "chevron-right"
	return kvitui.Row(ui, kvitui.SizeSpaceNear, changes, ahead, behind)
}

func chipButtonExplanation(ui *kvitui.UI) unison.Paneler {
	// "1 ahead" is a count; what it opens is the one commit. Explanation is
	// that sentence; UnavailableReason is the other one, about a chip that
	// cannot be pressed at all.
	ahead := kvitui.NewChipButton(ui, "1 ahead")
	ahead.TrailingSymbol = "chevron-right"
	ahead.Explanation = "Open the commit the remote does not have."
	ahead.Focus()
	behind := kvitui.NewChipButton(ui, "2 behind")
	behind.UnavailableReason = "The remote has not been fetched yet."
	return kvitui.Row(ui, kvitui.SizeSpaceNear, ahead, behind)
}

func textAreaStates(ui *kvitui.UI) unison.Paneler {
	message := kvitui.NewTextArea(ui)
	message.Label, message.Placeholder = "Message", "What happened"
	source := kvitui.NewTextArea(ui)
	source.Label, source.Mono, source.ReadOnly = "Source", true, true
	source.SetText("# Notes\n\nThe file as it stands.")
	summary := kvitui.NewTextArea(ui)
	summary.Label, summary.Error = "Summary", "Say what changed"
	summary.SetText("Fixed")
	return kvitui.Width(ui, kvitui.Px(280), kvitui.Column(ui, kvitui.SizeSpaceLoose, message, source, summary))
}

func textAreaPlain(ui *kvitui.UI) unison.Paneler {
	source := kvitui.NewTextArea(ui)
	source.Label, source.Plain, source.Mono, source.ReadOnly = "Source", true, true, true
	source.SetText("# Notes\n\nA document has no edges to find:\nthe pane is its edge.")
	return kvitui.Width(ui, kvitui.Px(280), source)
}

func textAreaUnderlay(ui *kvitui.UI) unison.Paneler {
	marked := kvitui.NewTextArea(ui)
	marked.Label, marked.Mono, marked.ReadOnly = "Reviewed source", true, true
	marked.SetText("one\ntwo\nthree")
	// A wash behind the second line, placed where the text says the fifth
	// character is.
	marked.Underlay = func(gc *unison.Canvas, at func(index int) geom.Rect) {
		box := at(4)
		box.Width = float32(ui.Interface.Px(40))
		gc.DrawRect(box, kvitui.Color(ui.Theme.Tokens().SelectionTint).Paint(gc, box, paintstyle.Fill))
	}
	return kvitui.Width(ui, kvitui.Px(280), marked)
}

func checkStates(ui *kvitui.UI) unison.Paneler {
	drafts := kvitui.NewCheck(ui, "Include drafts")
	drafts.Checked = true
	some := kvitui.NewCheck(ui, "Some of these")
	some.Partial = true
	unavailable := kvitui.NewCheck(ui, "Not available")
	unavailable.SetEnabled(false)
	return kvitui.Column(ui, kvitui.SizeSpaceNear,
		kvitui.Left(kvitui.NewCheck(ui, "Include archived")), kvitui.Left(drafts), kvitui.Left(some), kvitui.Left(unavailable))
}

func selectCurrency(ui *kvitui.UI) unison.Paneler {
	var options []kvitui.Option
	for _, code := range []string{"GBP", "EUR", "USD", "JPY", "CHF", "SEK"} {
		options = append(options, kvitui.Option{Value: code, Label: code})
	}
	return kvitui.NewSelect(ui, "Currency", options...)
}

func selectCompact(ui *kvitui.UI) unison.Paneler {
	// A filter that states its value: the quiet button with the calendar
	// before the period in force, opening the same list as the field form.
	period := kvitui.NewSelect(ui, "Period",
		kvitui.Option{Value: "all", Label: "All history"},
		kvitui.Option{Value: "month", Label: "Month"},
		kvitui.Option{Value: "custom", Label: "1–31 Jan 2026"})
	period.Symbol, period.Compact = "calendar", true
	return kvitui.Left(period)
}

func selectPlainRows(ui *kvitui.UI) unison.Paneler {
	// One value repeated down a list: each row reads along as a sentence, the
	// arrow says a press opens the list, and a press anywhere in the cell does.
	// The name of the column stands over the words, inset by as much as they
	// are. Words too long for the cell are cut, with the arrow still shown.
	options := []kvitui.Option{
		{Value: "project", Label: "Project"},
		{Value: "none", Label: "Not a project"},
		{Value: "home", Label: "Part of home-auto"},
		{Value: "accounts", Label: "Part of the household accounts archive"},
	}
	cell := kvitui.Px(160)
	row := func(name, current string) *kvitui.ListRow {
		what := kvitui.NewSelect(ui, name, options...)
		what.Plain, what.Current = true, current
		r := kvitui.NewListRow(ui, kvitui.FullWidth(kvitui.NewLabel(ui, name)), kvitui.Width(ui, cell, what))
		r.Label = name
		return r
	}
	heading := func(words string) *kvitui.Label {
		l := kvitui.NewLabel(ui, words)
		l.Role, l.Ink = kvitui.RoleSmall, kvitui.InkTextMuted
		return l
	}
	whatItIs := heading("What it is")
	whatItIs.SetBorder(kvitui.Insets(ui, nil, kvitui.PlainSelectInset, nil, nil))
	head := kvitui.NewListRow(ui, kvitui.FullWidth(heading("Folder")), kvitui.Width(ui, cell, whatItIs))
	head.Label = "Folder, What it is"
	return kvitui.Width(ui, kvitui.Px(420), kvitui.Column(ui, kvitui.Px(0), head,
		row("photo-sync", "project"), row("recipes", "project"), row("old-backups", "none"),
		row("thermostat-logs", "home"), row("ledger-exports", "accounts")))
}

func selectPictures(ui *kvitui.UI) unison.Paneler {
	// A choice of things with pictures of their own, such as projects: each
	// line of the list has the option's picture before its words, or its
	// symbol where it has none, and the chosen line has its mark in a column
	// before them. The closed select says the chosen option's words alone, unless
	// it is told to show the picture too.
	return kvitui.NewSelect(ui, "Move to",
		kvitui.Option{Value: "photo-sync", Label: "photo-sync", Picture: svgPicture()},
		kvitui.Option{Value: "recipes", Label: "recipes", Picture: pngPicture()},
		kvitui.Option{Value: "old-backups", Label: "old-backups", Symbol: "folder"})
}

func selectShowPicture(ui *kvitui.UI) unison.Paneler {
	// The same choice with the chosen option's picture before its words in
	// the closed select, for things the reader knows by their pictures: as a
	// field, disabled, as a quiet button and as plain words in a row of a
	// list. The last option has no picture, so its words stand where they
	// would without one.
	choice := func(current string) *kvitui.Select {
		c := kvitui.NewSelect(ui, "Move to",
			kvitui.Option{Value: "photo-sync", Label: "photo-sync", Picture: svgPicture()},
			kvitui.Option{Value: "recipes", Label: "recipes", Picture: widePicture()},
			kvitui.Option{Value: "old-backups", Label: "old-backups", Symbol: "folder"})
		c.ShowPicture, c.Current = true, current
		return c
	}
	field, off, compact, plain, none := choice("photo-sync"), choice("photo-sync"), choice("photo-sync"), choice("recipes"), choice("old-backups")
	off.SetEnabled(false)
	off.SetTooltip(func() string { return "The project is being moved." })
	compact.Compact = true
	plain.Plain, none.Plain = true, true
	width := kvitui.Px(180)
	return kvitui.Column(ui, kvitui.SizeSpace,
		kvitui.Row(ui, kvitui.SizeSpace, kvitui.Width(ui, width, field), kvitui.Width(ui, width, off)),
		kvitui.Row(ui, kvitui.SizeSpace, compact, kvitui.Width(ui, width, plain), kvitui.Width(ui, width, none)))
}

func selectMarks(ui *kvitui.UI) unison.Paneler {
	// Two things about each option help to choose it: its picture before the
	// words, and a letter at the end of its line, here the size of an agent.
	// MarkWords says the letter in full to a screen reader. The marks stand in a
	// column, the chosen line's too, and an option may have none. The closed
	// select never draws one.
	agent := kvitui.NewSelect(ui, "Agent",
		kvitui.Option{Value: "orbit", Label: "Orbit", Picture: svgPicture(), Mark: "L", MarkWords: "Large agent"},
		kvitui.Option{Value: "comet", Label: "Comet", Picture: kvitui.InkPicture(logoPicture(), nil), Mark: "M", MarkWords: "Medium agent"},
		kvitui.Option{Value: "comet-mini", Label: "Comet Mini", Picture: kvitui.InkPicture(logoPicture(), nil), Mark: "S", MarkWords: "Small agent"},
		kvitui.Option{Value: "ask", Label: "Ask each time", Symbol: "question"})
	agent.Current, agent.ShowPicture = "comet", true
	// The list, opened as a press on the select opens it, with room below for
	// it to open in.
	room := kvitui.Height(ui, kvitui.Px(160), unison.NewPanel())
	whenShown(room, func() {
		agent.PerformAccessibilityAction(accessibility.ActionRequest{Action: accessibility.Expand})
	})
	return kvitui.Width(ui, kvitui.Px(240), kvitui.Column(ui, kvitui.Px(0), agent, room))
}

func selectCommand(ui *kvitui.UI) unison.Paneler {
	// A choice whose list may lack the option the reader wants: one line
	// after the options, below a separator, runs a command rather than
	// choosing, here opening the form to add an account. It leaves the
	// chosen option as it was, and Up and Down on the closed select pass
	// over it.
	account := kvitui.NewSelect(ui, "Account",
		kvitui.Option{Value: "everyday", Label: "Everyday"},
		kvitui.Option{Value: "savings", Label: "Savings"})
	account.Commands = []kvitui.MenuItem{{Text: "Add account", Asks: true, OnSelect: func() {}}}
	return account
}

func textAreaFitted(ui *kvitui.UI) unison.Paneler {
	// Read-only text shown whole: the area is exactly as tall as its text at
	// the width it is given, for a scrolling region around it to scroll.
	output := kvitui.NewTextArea(ui)
	output.Label, output.Plain, output.Mono, output.ReadOnly = "Output", true, true, true
	output.Fit = kvitui.FitText
	output.SetText("ok   ledger   0.412s\nok   export   1.038s\nok   import   0.277s\nok   rules    0.090s\nok   report   0.731s")
	return kvitui.Width(ui, kvitui.Px(280), output)
}

func calendarSingle(ui *kvitui.UI) unison.Paneler {
	cal := kvitui.NewCalendar(ui, "Start date")
	cal.Date = time.Date(2026, time.December, 15, 0, 0, 0, 0, time.Local)
	return kvitui.Left(cal)
}

func calendarRange(ui *kvitui.UI) unison.Paneler {
	cal := kvitui.NewCalendar(ui, "Stay")
	cal.Mode = kvitui.CalendarRange
	cal.Start = time.Date(2026, time.December, 16, 0, 0, 0, 0, time.Local)
	cal.End = time.Date(2026, time.December, 20, 0, 0, 0, 0, time.Local)
	return kvitui.Left(cal)
}

func calendarBounds(ui *kvitui.UI) unison.Paneler {
	cal := kvitui.NewCalendar(ui, "Start date")
	cal.Min = time.Date(2026, time.December, 10, 0, 0, 0, 0, time.Local)
	cal.Max = time.Date(2026, time.December, 20, 0, 0, 0, 0, time.Local)
	cal.Date = time.Date(2026, time.December, 15, 0, 0, 0, 0, time.Local)
	return kvitui.Left(cal)
}

func calendarPickerDate(ui *kvitui.UI) unison.Paneler {
	picker := kvitui.NewCalendarPicker(ui, "Start date")
	picker.Date = time.Date(2026, time.December, 15, 0, 0, 0, 0, time.Local)
	return kvitui.Width(ui, kvitui.Px(220), picker)
}

func calendarPickerRange(ui *kvitui.UI) unison.Paneler {
	picker := kvitui.NewCalendarPicker(ui, "Stay")
	picker.Mode = kvitui.CalendarRange
	picker.Start = time.Date(2026, time.December, 16, 0, 0, 0, 0, time.Local)
	picker.End = time.Date(2026, time.December, 20, 0, 0, 0, 0, time.Local)
	return kvitui.Width(ui, kvitui.Px(280), picker)
}

func calendarPickerEmpty(ui *kvitui.UI) unison.Paneler {
	empty := kvitui.NewCalendarPicker(ui, "Start date")
	disabled := kvitui.NewCalendarPicker(ui, "End date")
	disabled.Date = time.Date(2026, time.December, 20, 0, 0, 0, 0, time.Local)
	disabled.SetEnabled(false)
	return kvitui.Column(ui, kvitui.SizeSpace,
		kvitui.Width(ui, kvitui.Px(220), empty),
		kvitui.Width(ui, kvitui.Px(220), disabled))
}

func calendarPickerTyped(ui *kvitui.UI) unison.Paneler {
	// Words typed and not yet taken stand as typed; words that are not a
	// date become the field's error when the field is left, leaving the
	// choice it held before them.
	typed := kvitui.NewCalendarPicker(ui, "Start date")
	typed.SetText("2026-12-15")
	bad := kvitui.NewCalendarPicker(ui, "End date")
	bad.SetText("tomorrow")
	bad.Error = "Enter a date such as Dec 15, 2026, or 2026-12-15."
	return kvitui.Column(ui, kvitui.SizeSpace,
		kvitui.Width(ui, kvitui.Px(220), typed),
		kvitui.Width(ui, kvitui.Px(220), bad))
}

func calendarWeekNumbers(ui *kvitui.UI) unison.Paneler {
	cal := kvitui.NewCalendar(ui, "Start date")
	cal.WeekNumbers = true
	cal.Date = time.Date(2026, time.December, 15, 0, 0, 0, 0, time.Local)
	return kvitui.Left(cal)
}

func calendarTwoMonths(ui *kvitui.UI) unison.Paneler {
	cal := kvitui.NewCalendar(ui, "Stay")
	cal.Mode = kvitui.CalendarRange
	cal.TwoMonths = true
	cal.Start = time.Date(2026, time.December, 30, 0, 0, 0, 0, time.Local)
	cal.End = time.Date(2027, time.January, 2, 0, 0, 0, 0, time.Local)
	return kvitui.Left(cal)
}

func calendarPresets(ui *kvitui.UI) unison.Paneler {
	today := time.Now()
	cal := kvitui.NewCalendar(ui, "Stay")
	cal.Mode = kvitui.CalendarRange
	cal.ShowPresets = true
	cal.Start = today.AddDate(0, 0, -29)
	cal.End = today
	return kvitui.Left(cal)
}

func calendarPickerTwoMonths(ui *kvitui.UI) unison.Paneler {
	picker := kvitui.NewCalendarPicker(ui, "Stay")
	picker.Mode = kvitui.CalendarRange
	picker.TwoMonths = true
	picker.Start = time.Date(2026, time.December, 30, 0, 0, 0, 0, time.Local)
	picker.End = time.Date(2027, time.January, 2, 0, 0, 0, 0, time.Local)
	return kvitui.Width(ui, kvitui.Px(320), picker)
}

func calendarPickerPresets(ui *kvitui.UI) unison.Paneler {
	today := time.Now()
	picker := kvitui.NewCalendarPicker(ui, "Stay")
	picker.Mode = kvitui.CalendarRange
	picker.ShowPresets = true
	picker.Start = today.AddDate(0, 0, -6)
	picker.End = today
	return kvitui.Width(ui, kvitui.Px(320), picker)
}

func calendarPickerDateTime(ui *kvitui.UI) unison.Paneler {
	// A date and its time together: the field shows both, and typed
	// words may carry the time after the date.
	chosen := kvitui.NewCalendarPicker(ui, "Appointment")
	chosen.ShowTime = true
	chosen.Date = time.Date(2026, time.December, 15, 14, 30, 0, 0, time.Local)
	typed := kvitui.NewCalendarPicker(ui, "Departure")
	typed.ShowTime = true
	typed.SetText("2026-12-15 14:30")
	return kvitui.Column(ui, kvitui.SizeSpace,
		kvitui.Width(ui, kvitui.Px(280), chosen),
		kvitui.Width(ui, kvitui.Px(280), typed))
}

func calendarMarks(ui *kvitui.UI) unison.Paneler {
	// Days that stand apart: weekends, and the holiday between them. A
	// marked day's number is bold with a dot beside it, and a screen
	// reader is told the mark after the date.
	cal := kvitui.NewCalendar(ui, "Start date")
	cal.ShowMarkLegend = true
	cal.Date = time.Date(2026, time.December, 15, 0, 0, 0, 0, time.Local)
	cal.MarkDay = func(day time.Time) string {
		switch {
		case day.Month() == time.December && day.Day() == 25:
			return "Holiday"
		case day.Weekday() == time.Saturday || day.Weekday() == time.Sunday:
			return "Weekend"
		default:
			return ""
		}
	}
	return kvitui.Left(cal)
}

func calendarCustomPresets(ui *kvitui.UI) unison.Paneler {
	// The app's own ranges after the built-in ones, in the same row. The
	// one matching the choice is marked.
	cal := kvitui.NewCalendar(ui, "Stay")
	cal.Mode = kvitui.CalendarRange
	cal.ShowPresets = true
	cal.CustomPresets = []kvitui.CalendarPreset{
		{Label: "Pay period", Start: time.Date(2026, time.December, 16, 0, 0, 0, 0, time.Local),
			End: time.Date(2026, time.December, 20, 0, 0, 0, 0, time.Local)},
	}
	cal.Start = time.Date(2026, time.December, 16, 0, 0, 0, 0, time.Local)
	cal.End = time.Date(2026, time.December, 20, 0, 0, 0, 0, time.Local)
	return kvitui.Left(cal)
}

func calendarPickerQuarterHour(ui *kvitui.UI) unison.Paneler {
	// The minute steppers in its popover step by the quarter hour, and
	// stand on the nearest quarter to the chosen time.
	picker := kvitui.NewCalendarPicker(ui, "Appointment")
	picker.ShowTime = true
	picker.MinuteStep = 15
	picker.Date = time.Date(2026, time.December, 15, 14, 30, 0, 0, time.Local)
	return kvitui.Width(ui, kvitui.Px(280), picker)
}

func calendarSundaysOff(ui *kvitui.UI) unison.Paneler {
	// Sundays cannot be chosen: drawn disabled, stepped past by the
	// arrow keys, and refused in typed words.
	cal := kvitui.NewCalendar(ui, "Start date")
	cal.DisabledWeekdays = []time.Weekday{time.Sunday}
	cal.Date = time.Date(2026, time.December, 19, 0, 0, 0, 0, time.Local)
	return kvitui.Left(cal)
}

func calendarPickerSeconds(ui *kvitui.UI) unison.Paneler {
	// A date and a full time: seconds stepped beside the minutes in its
	// popover, and carried in typed words.
	picker := kvitui.NewCalendarPicker(ui, "Departure")
	picker.ShowTime = true
	picker.ShowSeconds = true
	picker.Date = time.Date(2026, time.December, 15, 14, 30, 15, 0, time.Local)
	return kvitui.Width(ui, kvitui.Px(320), picker)
}

func calendarThisWeek(ui *kvitui.UI) unison.Paneler {
	// Today's week underlined: a hairline under each of its days, today
	// keeping its thicker bar over the line.
	cal := kvitui.NewCalendar(ui, "Start date")
	cal.HighlightThisWeek = true
	cal.Date = time.Now()
	return kvitui.Left(cal)
}

func calendarSpanMarks(ui *kvitui.UI) unison.Paneler {
	// A run of days marked alike: the span's label stands on each of
	// them, ahead of what MarkDay answers, and in the legend.
	cal := kvitui.NewCalendar(ui, "Start date")
	cal.ShowMarkLegend = true
	cal.Date = time.Date(2026, time.December, 15, 0, 0, 0, 0, time.Local)
	cal.MarkedSpans = []kvitui.CalendarSpan{
		{Label: "Winter trip", Tone: kvitui.ToneWarning, Shape: kvitui.ShapeDiamond,
			Start: time.Date(2026, time.December, 24, 0, 0, 0, 0, time.Local),
			End:   time.Date(2026, time.December, 27, 0, 0, 0, 0, time.Local)},
	}
	cal.MarkDay = func(day time.Time) string {
		if day.Month() == time.December && day.Day() == 25 {
			return "Holiday"
		}
		return ""
	}
	return kvitui.Left(cal)
}

func calendarPickerCoarserSeconds(ui *kvitui.UI) unison.Paneler {
	// Its seconds steppers step by five seconds, standing on the
	// nearest five to the chosen time.
	picker := kvitui.NewCalendarPicker(ui, "Departure")
	picker.ShowTime = true
	picker.ShowSeconds = true
	picker.SecondStep = 5
	picker.Date = time.Date(2026, time.December, 15, 14, 30, 15, 0, time.Local)
	return kvitui.Width(ui, kvitui.Px(320), picker)
}

func calendarPickerDayOfYear(ui *kvitui.UI) unison.Paneler {
	// The chosen date's place in its year stands beside it in the
	// field, and the words are read back without it.
	picker := kvitui.NewCalendarPicker(ui, "Start date")
	picker.ShowDayOfYear = true
	picker.Date = time.Date(2026, time.December, 15, 0, 0, 0, 0, time.Local)
	return kvitui.Width(ui, kvitui.Px(320), picker)
}
