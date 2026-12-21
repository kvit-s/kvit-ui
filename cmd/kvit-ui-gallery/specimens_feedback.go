package main

// The Feedback group's specimens.

import (
	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/text"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
)

func tooltipOnButton(ui *kvitui.UI) unison.Paneler {
	reconcile := kvitui.NewButton(ui, "Reconcile")
	// Shown here for good; a control shows its own on hover and on keyboard
	// focus.
	ui.ShowTooltip(reconcile, "Match these against the statement")
	return kvitui.FullWidth(kvitui.At(ui, kvitui.Px(60), kvitui.Px(40), kvitui.Px(80), reconcile))
}

func popoverWithForm(ui *kvitui.UI) unison.Paneler {
	settled := kvitui.NewCheck(ui, "Settled")
	settled.Checked = true
	filter := kvitui.NewPopover(ui, "Filter", settled, kvitui.NewCheck(ui, "Pending"), kvitui.NewCheck(ui, "Disputed"))
	filter.Width = kvitui.Px(240)
	stage := kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(150), unison.NewPanel()))
	filter.Open(stage, kvitui.PlaceOver(stage))
	return stage
}

func hintOpen(ui *kvitui.UI) unison.Paneler {
	hint := kvitui.NewHint(ui, "About automatic matching",
		"Automatic matching compares the date, amount and reference. It never changes the imported statement.")
	hint.Open()
	return kvitui.FullWidth(kvitui.At(ui, nil, nil, kvitui.Px(130), hint))
}

func hoverCardRow(ui *kvitui.UI) unison.Paneler {
	name := kvitui.NewLabel(ui, "Payment to Harlow depot")
	name.Role = kvitui.RoleStrong
	when := kvitui.NewLabel(ui, "17 March 2026 at 09:14")
	when.Role, when.Ink = kvitui.RoleSmall, kvitui.InkTextMuted
	return kvitui.NewHoverCard(ui, name, when, kvitui.NewFigure(ui, "1,284.50", "GBP"))
}

func toastTones(ui *kvitui.UI) unison.Paneler {
	toast := func(words string, tone kvitui.Tone, action string) unison.Paneler {
		t := kvitui.NewToast(ui, words)
		t.Tone, t.Action = tone, action
		return kvitui.Left(t)
	}
	return kvitui.Column(ui, kvitui.SizeSpace,
		toast("Copied to the clipboard", kvitui.ToneInfo, ""),
		toast("Statement imported", kvitui.ToneSuccess, ""),
		toast("Two rows could not be matched", kvitui.ToneWarning, ""),
		toast("The file could not be read", kvitui.ToneDanger, ""),
		toast("40 transactions archived", kvitui.ToneSuccess, "Undo"))
}

func noticeForms(ui *kvitui.UI) unison.Paneler {
	licence := kvitui.NewNotice(ui, "Your licence expires in three days")
	licence.Tone, licence.Detail = kvitui.ToneWarning, "Renew before 30 March to keep syncing."
	licence.Action, licence.Dismissible = "Renew", true
	vault := kvitui.NewNotice(ui, "This vault could not be saved")
	vault.Tone, vault.Detail = kvitui.ToneDanger, "The disk is full. Nothing has been lost; the changes are still held."
	return kvitui.FullWidth(kvitui.Column(ui, kvitui.SizeSpace, licence, vault))
}

func dialogDestructive(ui *kvitui.UI) unison.Paneler {
	// Shown here without its modality so it sits on the page. A real one is
	// opened with Open, modal and in the middle of the window.
	confirm := kvitui.NewDialog(ui, "Delete 40 transactions?")
	confirm.Detail = "They will be removed from every report. This cannot be undone."
	confirm.ConfirmText, confirm.Destructive = "Delete", true
	return kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(210), kvitui.Centred(kvitui.Width(ui, kvitui.Px(420), confirm))))
}

func dialogSecondAnswer(ui *kvitui.UI) unison.Paneler {
	// The buttons are in the form's order: Save, Don't save, Cancel from the
	// left on Windows and Linux; Don't Save apart, then Cancel and Save at
	// the trailing end on a Mac.
	save := kvitui.NewDialog(ui, "Save changes to the May budget?")
	save.Detail = "Your changes are lost if you don't save them."
	save.ConfirmText, save.OtherText = "Save", "Don't save"
	return kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(190), kvitui.Centred(kvitui.Width(ui, kvitui.Px(460), save))))
}

func dialogMessage(ui *kvitui.UI) unison.Paneler {
	// A message has one button: Close on Windows and Linux, OK on a Mac. A
	// routine one may offer not to show it again; an error never does.
	done := kvitui.NewMessage(ui, "Import finished", "212 transactions were added. 3 were already in the ledger.")
	done.Suppressible = true
	return kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(220), kvitui.Centred(kvitui.Width(ui, kvitui.Px(420), done))))
}

func dialogProperties(ui *kvitui.UI) unison.Paneler {
	// The settings of one account: OK, Cancel and, on Windows and Linux,
	// Apply, which waits until something has changed. A Mac has no Apply.
	name := kvitui.NewField(ui)
	name.SetText("Joint checking")
	hidden := kvitui.NewCheck(ui, "Hide from reports")
	props := kvitui.NewDialog(ui, "Account properties",
		kvitui.FullWidth(kvitui.NewFormRow(ui, "Name", name)), hidden)
	props.Kind = kvitui.DialogProperties
	name.OnChange = func(string) { props.MarkChanged() }
	hidden.OnChange = func(bool) { props.MarkChanged() }
	return kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(260), kvitui.Centred(kvitui.Width(ui, kvitui.Px(420), props))))
}

func dialogHelp(ui *kvitui.UI) unison.Paneler {
	// The help is a question at the bottom of the content on Windows and
	// Linux, reached by Tab after the buttons, and the round help button at
	// the leading end of the buttons on a Mac.
	roll := kvitui.NewDialog(ui, "Roll the May budget over?")
	roll.Detail = "What is left in each category moves into June."
	roll.ConfirmText, roll.OtherText = "Roll over", "Start empty"
	roll.Help = kvitui.NewHelpLink(ui, "budgets#rollover", "How does a budget roll over?")
	return kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(220), kvitui.Centred(kvitui.Width(ui, kvitui.Px(460), roll))))
}

func dialogMoved(ui *kvitui.UI) unison.Paneler {
	// An application keeps where the reader left the dialog in its own
	// settings and gives it back the next time; this page keeps it for as
	// long as the gallery runs.
	var x, y int
	left := false
	export := kvitui.NewButton(ui, "Export ledger")
	export.Asks = true
	export.OnClick = func() {
		ask := kvitui.NewDialog(ui, "Export the ledger?")
		ask.Detail = "Drag this dialog by its title to move it. It opens again where you leave it."
		ask.ConfirmText = "Export"
		if left {
			ask.MoveTo(kvitui.Px(x), kvitui.Px(y))
		}
		ask.OnMove = func(nx, ny int) { x, y, left = nx, ny, true }
		ask.Open(ui.WindowOf(export))
	}
	return kvitui.Left(export)
}

func floatingRecord(ui *kvitui.UI) unison.Paneler {
	// Shown over a stand-in list, which is what a floating view is always
	// over: the card is centred on the region it floats in, and the region is
	// the list's, not the window's.
	row := func(name, figure string) unison.Paneler {
		r := kvitui.NewSlimRow(ui, name)
		r.Figure = figure
		return kvitui.FullWidth(r)
	}
	list := kvitui.Column(ui, kvitui.Px(0),
		row("Whole Foods", "-84.10"), row("Rent", "-1,850.00"), row("Payroll", "3,204.55"), row("Con Edison", "-96.22"))
	stage := kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(260), list))
	detail := func(name, phrase string) unison.Paneler {
		r := kvitui.NewSlimRow(ui, name)
		r.Phrase = phrase
		return kvitui.FullWidth(r)
	}
	body := kvitui.NewRegion(ui, kvitui.Column(ui, kvitui.SizeSpace,
		kvitui.FullWidth(kvitui.NewSectionHeading(ui, "Source record")),
		detail("Payee", "Whole Foods"), detail("Category", "Groceries")))
	record := kvitui.NewFloatingView(ui, "Whole Foods · 3 Sep", body)
	record.CloseLabel = "Close record"
	record.OnCloseRequested = record.Close
	whenShown(stage, func() { record.Open(stage) })
	return stage
}

func tooltipOnAnyPanel(ui *kvitui.UI) unison.Paneler {
	changed := kvitui.NewLabel(ui, "3 files changed")
	tip := kvitui.AddTooltip(ui, changed, func() string { return "ledger.go, export.go and export_test.go" })
	// Shown here for good, as the keyboard resting on the label would show
	// it; left alone, it shows half a second after the pointer comes to rest.
	tip.Focus, tip.FocusAtOnce, tip.Stays = kvitui.TipFocusTold, true, true
	tip.SetFocused(true)
	return kvitui.FullWidth(kvitui.At(ui, kvitui.Px(60), kvitui.Px(30), kvitui.Px(70), changed))
}

func tooltipOverAWholeCard(ui *kvitui.UI) unison.Paneler {
	name := kvitui.NewLabel(ui, "Harlow depot")
	name.Role = kvitui.RoleStrong
	when := kvitui.NewLabel(ui, "Last statement 17 March 2026")
	when.Role, when.Ink = kvitui.RoleSmall, kvitui.InkTextMuted
	stale := kvitui.NewChip(ui, "Stale")
	stale.Explanation = "Nothing was imported for 40 days."
	card := kvitui.NewCard(ui, name, when, kvitui.Left(stale))
	tip := kvitui.AddTooltip(ui, card, func() string { return "Counted from the last statement" })
	// Over the card's words as well as the gaps between them. The chip has a
	// tooltip of its own, which shows there instead.
	tip.Whole = true
	// Shown here for good, as in the example above.
	tip.Focus, tip.FocusAtOnce, tip.Stays = kvitui.TipFocusTold, true, true
	tip.SetFocused(true)
	return kvitui.Left(kvitui.Width(ui, kvitui.Px(240), card))
}

func tooltipBelowAMark(ui *kvitui.UI) unison.Paneler {
	agent := func(size, means, name string) (*kvitui.Tooltip, unison.Paneler) {
		chip := kvitui.NewChip(ui, size)
		chip.Explanation = means
		// The added tooltip in place of the chip's own.
		chip.UpdateTooltipCallback = nil
		tip := kvitui.AddTooltip(ui, chip, chip.TooltipWords)
		// Beside the chip it would cover the name.
		tip.Below = true
		row := kvitui.NewListRow(ui, chip, kvitui.NewLabel(ui, name))
		row.Label = name
		return tip, kvitui.FullWidth(row)
	}
	tip, ledger := agent("L", "Large agent", "Ledger")
	_, tidy := agent("S", "Small agent", "Tidy")
	_, search := agent("S", "Small agent", "Search")
	// Shown here for good, as in the examples above.
	tip.Focus, tip.FocusAtOnce, tip.Stays = kvitui.TipFocusTold, true, true
	tip.SetFocused(true)
	return kvitui.Left(kvitui.Width(ui, kvitui.Px(240), kvitui.Column(ui, kvitui.Px(0), ledger, tidy, search)))
}

func tooltipBeforeAMark(ui *kvitui.UI) unison.Paneler {
	size := kvitui.NewChip(ui, "L")
	size.Explanation = "Large depot"
	tip := kvitui.AddTooltip(ui, size, size.TooltipWords)
	// After the chip, where a tooltip goes otherwise, it would cover the name.
	tip.Leading = true
	// Shown here for good, as in the examples above.
	tip.Focus, tip.FocusAtOnce, tip.Stays = kvitui.TipFocusTold, true, true
	tip.SetFocused(true)
	named := kvitui.Row(ui, kvitui.SizeSpaceNear, size, kvitui.NewLabel(ui, "Harlow"))
	return kvitui.FullWidth(kvitui.At(ui, kvitui.Px(140), kvitui.Px(10), kvitui.Px(40), named))
}

func tooltipSetOnAControl(ui *kvitui.UI) unison.Paneler {
	wrap := kvitui.NewCheck(ui, "Wrap long lines")
	wrap.SetTooltip(func() string { return "Lines wider than the pane continue on the next line" })
	rename := kvitui.NewIconButton(ui, "pencil", "Edit")
	rename.SetTooltip(func() string { return "Rename the branch" })
	return kvitui.Row(ui, kvitui.SizeSpaceLoose, wrap, rename)
}

func popoverModalMoved(ui *kvitui.UI) unison.Paneler {
	open := kvitui.NewButton(ui, "Choose account")
	open.Asks = true
	title := kvitui.NewLabel(ui, "Choose an account")
	title.Role, title.Weight = kvitui.RoleStrong, text.Bold
	words := kvitui.NewLabel(ui, "Drag this surface by its title to move it. Nothing behind it can be used until it closes.")
	words.Wrap, words.Ink = true, kvitui.InkTextSecondary
	cancel, choose := kvitui.NewButton(ui, "Cancel"), kvitui.NewButton(ui, "Choose")
	// The buttons in the order the platform reads them.
	buttons := kvitui.OwnWidthEnd(kvitui.Line(ui, kvitui.SizeSpaceNear, kvitui.DialogButtonOrder(ui, cancel, choose)...))
	pop := kvitui.NewPopover(ui, "Choose an account", kvitui.Stack(ui, kvitui.SizeSpace, title, words, buttons))
	pop.Width = kvitui.Px(340)
	cancel.OnClick, choose.OnClick = pop.Close, pop.Close
	// The band a drag starts in: the padding and the title's line.
	mover := kvitui.NewMover(ui, pop, func() float32 {
		return float32(kvitui.SizeSpaceLoose.Of(ui)) + title.FrameRect().Height
	})
	open.OnClick = func() {
		pop.OpenModal(open, func(bounds geom.Rect, size geom.Size) geom.Rect {
			return mover.Place(bounds, kvitui.PlaceCentred(nil)(bounds, size))
		})
	}
	return kvitui.Left(open)
}

func surfaceGround(ui *kvitui.UI) unison.Paneler {
	surface := func(words string, radius kvitui.Measure) *unison.Panel {
		p := unison.NewPanel()
		p.AddChild(kvitui.NewLabel(ui, words))
		p.SetBorder(kvitui.Padding(ui, kvitui.SizeSpaceLoose))
		p.SetLayout(kvitui.OwnSizeLayout{CountInsets: true})
		p.DrawCallback = func(gc *unison.Canvas, _ geom.Rect) { kvitui.DrawSurface(gc, ui, p.ContentRect(true), radius) }
		return p
	}
	return kvitui.Line(ui, kvitui.SizeSpaceLoose, surface("A card's corners", nil), surface("Corners of its own", kvitui.SizeRadiusControl))
}
