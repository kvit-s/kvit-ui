package main

// The Content group's specimens.

import (
	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/align"
)

func dividerBothWays(ui *kvitui.UI) unison.Paneler {
	down := kvitui.NewDivider(ui)
	down.Vertical = true
	down.SetLayoutData(&unison.FlexLayoutData{VAlign: align.Fill, VGrab: true})
	beside := kvitui.Row(ui, kvitui.SizeSpace, kvitui.NewLabel(ui, "left"), down, kvitui.NewLabel(ui, "right"))
	beside.SetLayout(kvitui.AtLeast(ui, kvitui.Px(24), beside.Layout()))
	return kvitui.FullWidth(kvitui.Column(ui, kvitui.SizeSpace, kvitui.NewDivider(ui), beside))
}

func panelWithRules(ui *kvitui.UI) unison.Paneler {
	p := kvitui.NewPanel(ui)
	p.RuleTop, p.RuleBottom = true, true
	label := kvitui.NewLabel(ui, "A panel")
	label.SetLayoutData(&unison.FlexLayoutData{HAlign: align.Middle, VAlign: align.Middle, HGrab: true, VGrab: true})
	p.AddChild(label)
	p.SetLayout(kvitui.AtLeast(ui, kvitui.Px(60), &unison.FlexLayout{Columns: 1}))
	return kvitui.FullWidth(p)
}

func slimRowMeasured(ui *kvitui.UI) unison.Paneler {
	library := kvitui.NewSlimRow(ui, "kvit-ui")
	library.Symbol, library.Kind, library.Phrase = "folder", "library", "waiting on review"
	library.Figure, library.Unit = "3.5", "d"
	app := kvitui.NewSlimRow(ui, "ledger")
	app.Symbol, app.Kind, app.Phrase = "folder", "application", "not started"
	app.Measured = false
	return kvitui.FullWidth(kvitui.Column(ui, kvitui.Px(0), library, app))
}

func rowPressableAndStatic(ui *kvitui.UI) unison.Paneler {
	// A row that opens something is reachable by the keyboard, and takes the
	// hover tint, the press and the chevron with it.
	opens := kvitui.NewListRow(ui, kvitui.Centred(kvitui.NewLabel(ui, "opens the record")))
	opens.Interactive, opens.Label = true, "Groceries"
	// A field name beside its value declares nothing, draws no hover tint and
	// answers no press.
	static := kvitui.NewListRow(ui, kvitui.Centred(kvitui.NewLabel(ui, "layout only")))
	static.Label = "Amount"
	return kvitui.FullWidth(kvitui.Column(ui, kvitui.Px(0), opens, static))
}

func rowFromTheKeyboard(ui *kvitui.UI) unison.Paneler {
	// Tab reaches this row, the ring says which row the keyboard is on, and
	// Return, Enter or Space opens it. A screen reader's press action does
	// the same one thing.
	groceries := kvitui.NewListRow(ui, kvitui.NewLabel(ui, "keyboard focus — Return opens it"))
	groceries.Form, groceries.Interactive, groceries.Label = kvitui.RowSub, true, "Groceries"
	groceries.Focus()
	// A row is usually a container, and the key may be meant for something
	// inside it. The row answers only while the row itself has the keyboard,
	// so Space on this button presses the button and leaves the record shut.
	split := kvitui.NewButton(ui, "Split")
	split.Form = kvitui.ButtonQuiet
	rent := kvitui.NewListRow(ui, kvitui.FullWidth(kvitui.NewLabel(ui, "the button takes its own Space")), split)
	rent.Form, rent.Interactive, rent.Label = kvitui.RowSub, true, "Rent"
	return kvitui.FullWidth(kvitui.Column(ui, kvitui.Px(0), groceries, rent))
}

func rowHeights(ui *kvitui.UI) unison.Paneler {
	row := func(form kvitui.RowForm, label, note string) *kvitui.ListRow {
		r := kvitui.NewListRow(ui, kvitui.Centred(kvitui.NewLabel(ui, note)))
		r.Form, r.Label = form, label
		return r
	}
	slim := row(kvitui.RowSlim, "Slim", "slim — 30, selected")
	slim.Selected = true
	compact := row(kvitui.RowCompact, "Compact", "compact — 24, keyboard focus")
	compact.Current = true
	return kvitui.FullWidth(kvitui.Column(ui, kvitui.Px(0),
		row(kvitui.RowFull, "Full", "full — 56"), row(kvitui.RowSub, "Sub", "sub — 48"), slim, compact))
}

func sectionHeadingForms(ui *kvitui.UI) unison.Paneler {
	mine := kvitui.NewSectionHeading(ui, "Waiting on me")
	mine.Counted, mine.Count = "project", 4
	mine.Action, mine.Collapsible = "Hand all to an agent", true
	// A group of one is still counted. The count is drawn wherever the
	// caller gives one, so it does not come and go as the group changes size.
	sams := kvitui.NewSectionHeading(ui, "Waiting on Sam")
	sams.Counted, sams.Count = "project", 1
	archived := kvitui.NewSectionHeading(ui, "Archived")
	archived.Kind = "closed last quarter"
	archived.Collapsible, archived.Expanded, archived.Strong = true, false, true
	return kvitui.FullWidth(kvitui.Column(ui, kvitui.SizeSpace, mine, sams, archived))
}

func sectionHeadingPictures(ui *kvitui.UI) unison.Paneler {
	// Each picture comes before the name, even on a fixed heading.
	// Pressing the picture opens and closes the group, as pressing the bar
	// does, and a screen reader hears the name alone.
	svg := kvitui.NewSectionHeading(ui, "An SVG picture")
	svg.Counted, svg.Count, svg.Collapsible = "decision", 4, true
	svg.SetLead(pictureLead(ui, svgPicture()))
	png := kvitui.NewSectionHeading(ui, "A PNG picture")
	png.Counted, png.Count, png.Collapsible, png.Expanded = "decision", 1, true, false
	png.SetLead(pictureLead(ui, pngPicture()))
	fixed := kvitui.NewSectionHeading(ui, "A picture, and no chevron")
	fixed.SetLead(pictureLead(ui, pngPicture()))
	return kvitui.FullWidth(kvitui.Column(ui, kvitui.SizeSpace, svg, png, fixed))
}

func sectionHeadingKeyboard(ui *kvitui.UI) unison.Paneler {
	// The ring says the heading has the keyboard; Return, Enter and Space
	// open and close it. The action beside it is a Link, which takes its own
	// keys, so tabbing on to it and pressing Space runs the action and leaves
	// the group where it was.
	mine := kvitui.NewSectionHeading(ui, "Waiting on me")
	mine.Counted, mine.Count = "project", 4
	mine.Action, mine.Collapsible = "Hand all to an agent", true
	mine.Focus()
	archived := kvitui.NewSectionHeading(ui, "Archived")
	archived.Kind = "closed last quarter"
	archived.Collapsible, archived.Expanded = true, false
	return kvitui.FullWidth(kvitui.Column(ui, kvitui.SizeSpace, mine, archived))
}

func sectionHeadingWrittenCount(ui *kvitui.UI) unison.Paneler {
	// Some counts are not numbers. A Changes heading reads "1 · +0 −0": one
	// changed file, and the lines added and removed across it, which the
	// service hands over already written and which no integer expresses.
	// CountText is drawn exactly as given, beside the name rather than at the
	// right end where a number goes.
	//
	// ActionSymbol draws the hoisted action as a symbol. The words stay in
	// Action and become the button's accessible name and its tooltip.
	changes := kvitui.NewSectionHeading(ui, "Changes")
	changes.CountText, changes.Collapsible = "1 · +0 −0", true
	changes.Action, changes.ActionSymbol = "Open diff", "diff"
	agents := kvitui.NewSectionHeading(ui, "Agents")
	agents.CountText, agents.Collapsible = "2 running", true
	agents.Action, agents.ActionSymbol = "Start agent", "plus"
	terminal := kvitui.NewSectionHeading(ui, "Terminal")
	terminal.Action, terminal.ActionSymbol = "Open terminal", "terminal"
	return kvitui.FullWidth(kvitui.Column(ui, kvitui.SizeSpace, changes, agents, terminal))
}

func sectionHeadingCountParts(ui *kvitui.UI) unison.Paneler {
	// The heading shows the count beside the name when it fits in full.
	// A screen reader reads the parts together even when the bar is narrow.
	changes := kvitui.NewSectionHeading(ui, "Changes")
	changes.CountParts = []kvitui.CountPart{
		{Text: "3 · "},
		{Text: "+128", Ink: kvitui.InkAddedText},
		{Text: " "},
		{Text: "−24", Ink: kvitui.InkRemovedText},
	}
	changes.Collapsible = true
	changes.Action, changes.ActionSymbol = "Open diff", "diff"
	// Tab reaches the folder button before Open diff. The dot and the
	// button both take their space out of the room for the name and count.
	checking := kvitui.NewDot(ui)
	checking.Label = "Checking files"
	group := kvitui.NewIconButton(ui, "folder", "Group by folder")
	group.Checkable, group.Dense, group.Size = true, true, kvitui.Px(20)
	changes.SetControls(checking, group)
	added := kvitui.NewSectionHeading(ui, "Only added")
	added.CountParts = []kvitui.CountPart{
		{Text: "+5", Ink: kvitui.InkAddedText},
		{Text: " "},
		{Text: "−0"},
	}
	added.Kind = "one file"
	return kvitui.FullWidth(kvitui.Column(ui, kvitui.SizeSpace, changes, added))
}

func sectionHeadingExplanation(ui *kvitui.UI) unison.Paneler {
	// ActionExplanation is the sentence beside the action's name, on the
	// action rather than on the heading: a heading is not something a reader
	// presses. Hover either action, or tab to it, to read it; it is the
	// accessible description too.
	agents := kvitui.NewSectionHeading(ui, "Agents")
	agents.CountText, agents.Collapsible = "2 running", true
	agents.Action, agents.ActionSymbol = "Start agent", "plus"
	agents.ActionExplanation = "Create an agent at this project’s root."
	changes := kvitui.NewSectionHeading(ui, "Changes")
	changes.CountText, changes.Collapsible = "1 · +0 −0", true
	changes.Action = "Review all"
	changes.ActionExplanation = "Open every changed file as one diff."
	return kvitui.FullWidth(kvitui.Column(ui, kvitui.SizeSpace, agents, changes))
}

func sectionHeadingUnavailable(ui *kvitui.UI) unison.Paneler {
	// An action that cannot be taken now stays where it is, drawn disabled,
	// and ActionUnavailableReason says why. Hover the symbol for its words
	// with the reason under them; hover the words for the reason alone, since
	// a tooltip does not repeat what is already on screen. A screen reader
	// hears the reason as the action's description. A press or a key on the
	// action does nothing, and the heading still opens and closes.
	terminal := kvitui.NewSectionHeading(ui, "Terminal")
	terminal.Collapsible = true
	terminal.Action, terminal.ActionSymbol = "Open terminal", "terminal"
	terminal.ActionUnavailableReason = "A Push of Notes into main is running"
	changes := kvitui.NewSectionHeading(ui, "Changes")
	changes.CountText, changes.Collapsible = "0 · +0 −0", true
	changes.Action = "Review all"
	changes.ActionUnavailableReason = "Nothing has changed since main"
	return kvitui.FullWidth(kvitui.Column(ui, kvitui.SizeSpace, terminal, changes))
}

func cardForms(ui *kvitui.UI) unison.Paneler {
	interactive := kvitui.NewCard(ui, kvitui.NewLabel(ui, "Interactive"))
	interactive.Interactive = true
	selected := kvitui.NewCard(ui, kvitui.NewLabel(ui, "Selected"))
	selected.Selected = true
	return kvitui.Row(ui, kvitui.SizeColumnGap, kvitui.NewCard(ui, kvitui.NewLabel(ui, "A card")), interactive, selected)
}

func paneOpen(ui *kvitui.UI) unison.Paneler {
	pane := kvitui.NewPane(ui, "Transaction", kvitui.Centred(kvitui.NewLabel(ui, "Detail goes here")))
	return kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(160), kvitui.WithPane(ui, nil, pane)))
}

func disclosureMailboxes(ui *kvitui.UI) unison.Paneler {
	account := func(name string, count int) *kvitui.ListRow {
		row := kvitui.NewListRow(ui)
		row.Rule = false
		row.Label = name + ", " + ui.CountPhrase(count, "message", "")
		row.Leading, row.Title = kvitui.NewIcon(ui, "envelope"), kvitui.NewLabel(ui, name)
		number := kvitui.NewLabel(ui, ui.Number(count))
		number.Role, number.Tabular, number.Ink = kvitui.RoleCaption, true, kvitui.InkTextMuted
		row.Trailing = number
		return row
	}
	all := kvitui.NewDisclosure(ui, "All inboxes",
		account("alex@example.com", 1268), account("orders@northwind.example", 46))
	all.SetLead(kvitui.NewIcon(ui, "inbox"))
	all.Count = 1314
	all.SetExpanded(true)
	sent := kvitui.NewDisclosure(ui, "Sent", account("alex@example.com", 135), account("orders@northwind.example", 52))
	sent.SetLead(kvitui.NewIcon(ui, "send"))
	sent.Count = 187
	return kvitui.Width(ui, kvitui.SizeSidebarWidth, kvitui.Column(ui, kvitui.Px(0), all, sent))
}

func disclosureOpenAndClosed(ui *kvitui.UI) unison.Paneler {
	changed := kvitui.NewDisclosure(ui, "Edited files")
	changed.AddChild(kvitui.NewLabel(ui, "Costs.csv"))
	changed.AddChild(kvitui.NewLabel(ui, "Orders.csv"))
	changed.Count = 2
	changed.SetExpanded(true)
	unchanged := kvitui.NewDisclosure(ui, "Unchanged files", kvitui.NewLabel(ui, "Suppliers.csv"))
	unchanged.Count = 1
	return kvitui.FullWidth(kvitui.Column(ui, kvitui.SizeSpace, changed, unchanged))
}

func disclosureMarkPlacement(ui *kvitui.UI) unison.Paneler {
	name := kvitui.NewLabel(ui, "Travel expenses")
	mark := kvitui.NewDisclosureMark(ui)
	row := kvitui.NewListRow(ui, name, mark)
	row.Label = name.Text
	row.Interactive, row.Expandable, row.NoOpensMark = true, true, true
	row.Place = func(column geom.Rect) {
		room := max(0, column.Width-ui.DisclosureMarkRoom())
		w, _ := name.Layout(room).Size()
		if w > room {
			w = 0
		}
		name.SetFrameRect(geom.NewRect(column.X, column.Y, w, column.Height))
		mark.SetFrameRect(ui.DisclosureMarkBox(column, column.X+w))
	}
	detail := kvitui.NewListRow(ui)
	detail.Form, detail.Height = kvitui.RowSub, kvitui.SizeRowHeightSlim
	detail.Label = "Train tickets, £48.00"
	detail.Title = kvitui.NewLabel(ui, "Train tickets")
	detail.Trailing = kvitui.NewLabel(ui, "£48.00")
	list := kvitui.Stack(ui, kvitui.Px(0), row, detail)
	setOpen := func(open bool) {
		row.Expanded, detail.Hidden = open, !open
		mark.SetExpanded(open)
		kvitui.Relayout(list, false)
	}
	setOpen(true)
	row.OnActivate = func() { setOpen(!row.Expanded) }
	return kvitui.Width(ui, kvitui.SizeSidebarWidth, list)
}

func disclosureNameProjects(ui *kvitui.UI) unison.Paneler {
	list := kvitui.Stack(ui, kvitui.Px(0))
	view := kvitui.NewTransition(ui, list)
	view.Ground = kvitui.InkListBackground
	project := func(title, stage, progress, task string, open bool) {
		link := kvitui.NewLink(ui, title)
		link.OnActivate = func() {
			info := kvitui.NewPopover(ui, title, kvitui.NewLabel(ui, title),
				kvitui.NewLabel(ui, stage+" · "+progress))
			info.Open(link, kvitui.PlaceBelow(ui, link))
		}
		name := kvitui.NewDisclosureName(ui, link)
		row := kvitui.NewListRow(ui)
		row.RefKey, row.Label = title, title+", "+stage+", "+progress
		row.Title = kvitui.Line(ui, kvitui.SizeSpace, kvitui.Grow(name),
			kvitui.FixedWidth(kvitui.NewLabel(ui, stage), kvitui.Px(110)))
		row.Trailing = kvitui.NewLabel(ui, progress)
		row.Interactive, row.Expandable, row.NoOpensMark = task != "", task != "", true
		list.AddChild(row)
		if !row.Expandable {
			name.Mark.SetHidden(true)
			return
		}
		next := kvitui.NewListRow(ui)
		next.Form, next.Height = kvitui.RowSub, kvitui.SizeRowHeightSlim
		next.RefKey, next.Label, next.Title = task, task, kvitui.NewLabel(ui, task)
		list.AddChild(next)
		setOpen := func(open bool) {
			row.Expanded, next.Hidden = open, !open
			name.Mark.SetExpanded(open)
		}
		setOpen(open)
		row.OnActivate = func() {
			view.Change(func() { setOpen(!row.Expanded) })
		}
	}
	project("Town map", "Printing", "3 of 4 tasks done", "Approve the proof", true)
	project("Walking routes along the northern coast", "Editing", "5 of 6 tasks done", "Check the distances", false)
	project("Station signs", "Installed", "8 of 8 tasks done", "", false)
	return kvitui.Width(ui, kvitui.Px(440), view)
}

func emptyStateWithAction(ui *kvitui.UI) unison.Paneler {
	empty := kvitui.NewEmptyState(ui, "No transactions yet")
	empty.Symbol = "wallet"
	empty.Detail = "Import a statement or add one by hand."
	empty.Action = "Import statement"
	return kvitui.FullWidth(empty)
}

func emptyStateDropTarget(ui *kvitui.UI) unison.Paneler {
	drop := kvitui.NewEmptyState(ui, "Drop a statement here")
	drop.Dashed, drop.Symbol = true, "file-arrow-down"
	drop.Detail = "CSV, OFX or QIF."
	drop.Action = "Choose file"
	return kvitui.FullWidth(drop)
}

func emptyStateCompact(ui *kvitui.UI) unison.Paneler {
	// A column of sections, each of which may have nothing in it. The full
	// block is several times taller than the rows it stands in for, so a
	// stack of them uses the one-line form; the words are the same words.
	changes := kvitui.NewSectionHeading(ui, "Changes")
	changes.Count, changes.Counted = 0, "change"
	noChanges := kvitui.NewEmptyState(ui, "No changes")
	noChanges.Form = kvitui.EmptyCompact
	agents := kvitui.NewSectionHeading(ui, "Agents")
	agents.Count, agents.Counted = 0, "agent"
	noAgents := kvitui.NewEmptyState(ui, "No agents")
	noAgents.Form, noAgents.Symbol = kvitui.EmptyCompact, "robot"
	noAgents.Detail, noAgents.Action = "none started here yet", "Start one"
	return kvitui.FullWidth(kvitui.Column(ui, kvitui.SizeSpaceSnug, changes, noChanges, agents, noAgents))
}

func rowSlots(ui *kvitui.UI) unison.Paneler {
	row := func(symbol, name, about, when string) *kvitui.ListRow {
		title := kvitui.NewLabel(ui, name)
		title.Role = kvitui.RoleStrong
		subtitle := kvitui.NewLabel(ui, about)
		subtitle.Role, subtitle.Ink = kvitui.RoleSmall, kvitui.InkTextMuted
		trailing := kvitui.NewLabel(ui, when)
		trailing.Role, trailing.Ink = kvitui.RoleSmall, kvitui.InkTextMuted
		r := kvitui.NewListRow(ui)
		r.Leading, r.Title, r.Subtitle, r.Trailing = kvitui.NewIcon(ui, symbol), title, subtitle, trailing
		r.Label, r.Interactive, r.NoOpensMark = name+", "+about, true, true
		// As tall as the two lines, inside margins of its own.
		r.FitContent, r.Margins = true, kvitui.Insets(ui, kvitui.SizeSpaceNear, kvitui.SizeSpace, kvitui.SizeSpaceNear, kvitui.SizeSpace)
		return r
	}
	return kvitui.Width(ui, kvitui.Px(380), kvitui.Stack(ui, nil,
		row("folder", "Ledger", "Reconcile March against the statement", "2 min ago"),
		row("folder", "Website", "Waiting on you: approve the new header", "Yesterday")))
}

func rowBarAndRing(ui *kvitui.UI) unison.Paneler {
	row := func(words string) *kvitui.ListRow {
		r := kvitui.NewListRow(ui, kvitui.NewLabel(ui, words))
		r.Label, r.Interactive, r.NoOpensMark, r.Rule = words, true, true, false
		r.Margins = kvitui.Insets(ui, nil, kvitui.SizeSpace, nil, kvitui.SizeSpace)
		return r
	}
	// Selection said twice, with a bar as well as a tint; rounded tints; and
	// the cursor's ring at the row's edge.
	barred := row("Selected, with a bar down its edge")
	barred.Bar, barred.Selected = kvitui.Px(3), true
	round := row("Selected, with rounded corners")
	round.Radius, round.Selected = kvitui.SizeRadiusControl, true
	edge := row("The cursor's ring at the row's edge")
	edge.RingAtEdge, edge.Radius, edge.Current = true, kvitui.SizeRadiusControl, true
	half := row("The cursor's ring half its width in")
	half.RingHalfIn, half.Current = true, true
	return kvitui.Width(ui, kvitui.Px(380), kvitui.Stack(ui, kvitui.SizeSpaceTight, barred, round, edge, half))
}

func rowHoveredWhole(ui *kvitui.UI) unison.Paneler {
	said := kvitui.NewLabel(ui, "Move the pointer over the row's words")
	said.Ink = kvitui.InkTextMuted
	name := kvitui.NewLabel(ui, "A row full of words stays tinted over them")
	r := kvitui.NewListRow(ui, kvitui.FullWidth(name), kvitui.NewIcon(ui, "folder"))
	r.Label, r.Interactive, r.NoOpensMark, r.HoverWhole = name.Text, true, true, true
	r.OnHover = func(over bool) {
		if over {
			said.SetText("The pointer is on the row")
		} else {
			said.SetText("The pointer has left the row")
		}
	}
	return kvitui.Width(ui, kvitui.Px(380), kvitui.Stack(ui, kvitui.SizeSpaceTight, r, said))
}
