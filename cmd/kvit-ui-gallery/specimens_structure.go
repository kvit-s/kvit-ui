package main

// The Structure group's specimens.

import (
	"fmt"
	"github.com/kvit-s/kvit-ui/kvitui/text"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/align"
)

func breadcrumbTrails(ui *kvitui.UI) unison.Paneler {
	short := kvitui.NewBreadcrumb(ui,
		kvitui.Crumb{Label: "Projects", ID: "p"},
		kvitui.Crumb{Label: "kvit-ui", ID: "u"})
	long := kvitui.NewBreadcrumb(ui,
		kvitui.Crumb{Label: "Projects", ID: "p"}, kvitui.Crumb{Label: "kvit", ID: "k"},
		kvitui.Crumb{Label: "Wave 1", ID: "w"}, kvitui.Crumb{Label: "Tokens", ID: "t"},
		kvitui.Crumb{Label: "Theme", ID: "h"})
	return kvitui.Column(ui, kvitui.SizeSpace, short, long)
}

func headerWithNavigation(ui *kvitui.UI) unison.Paneler {
	today := kvitui.NewTab(ui, "Today")
	today.Selected = true
	projects := kvitui.NewTab(ui, "Projects")
	projects.Count = 26
	decisions := kvitui.NewTab(ui, "Decisions")
	decisions.Count = 4
	return kvitui.FullWidth(kvitui.NewHeader(ui, "kvit",
		kvitui.Row(ui, kvitui.SizeSpace, today, projects, decisions),
		kvitui.NewIconButton(ui, "settings", "Settings")))
}

func sidebarExpandedAndCollapsed(ui *kvitui.UI) unison.Paneler {
	today := kvitui.NewSidebarItem(ui, "Today", "calendar")
	today.Selected = true
	projects := kvitui.NewSidebarItem(ui, "Projects", "folder")
	projects.Count = 26
	decisions := kvitui.NewSidebarItem(ui, "Decisions", "question")
	decisions.Count = 4
	expanded := kvitui.NewSidebar(ui, today, projects, decisions)

	railToday := kvitui.NewSidebarItem(ui, "Today", "calendar")
	railToday.Selected = true
	rail := kvitui.NewSidebar(ui, railToday,
		kvitui.NewSidebarItem(ui, "Projects", "folder"),
		kvitui.NewSidebarItem(ui, "Decisions", "question"))
	rail.Collapsed = true
	return kvitui.Row(ui, kvitui.SizeColumnGap, expanded, rail)
}

func sidebarSectionsAndFolders(ui *kvitui.UI) unison.Paneler {
	// A notes app's places: two at the top, the folders under a heading, each
	// folder holding its own, the tags under another, and the trash at the
	// foot. The selected place is inside "Archive", which is closed, so
	// "Archive" takes its bar.
	places := func(collapsed bool) unison.Paneler {
		folder := func(label string, count int, inside ...*kvitui.SidebarItem) *kvitui.SidebarItem {
			it := kvitui.NewSidebarItem(ui, label, "folder")
			it.Count, it.Counted = count, "note"
			it.Add(inside...)
			return it
		}
		all := kvitui.NewSidebarItem(ui, "All Notes", "note")
		all.Count, all.Counted = 148, "note"
		work := folder("Work", 41, folder("Clients", 17, folder("Acme", 9), folder("Globex", 8)), folder("Meetings", 24))
		work.Expanded = true
		work.Items()[0].Expanded = true
		old := folder("2024", 12)
		old.Selected = true
		tag := kvitui.NewSidebarItem(ui, "urgent", "tag")
		tag.Count, tag.Counted = 6, "note"
		sidebar := kvitui.NewSidebar(ui, all, kvitui.NewSidebarItem(ui, "Favorites", "star"),
			kvitui.NewSidebarHeading(ui, "Folders"), work, folder("Home", 30), folder("Archive", 12, old),
			kvitui.NewSidebarHeading(ui, "Tags"), tag, kvitui.NewSidebarItem(ui, "reading", "tag"))
		sidebar.AddFooter(kvitui.NewSidebarItem(ui, "Trash", "trash"))
		sidebar.Collapsed = collapsed
		return kvitui.Height(ui, kvitui.Px(420), sidebar)
	}
	return kvitui.Row(ui, kvitui.SizeColumnGap, places(false), places(true))
}

func sidebarScrolling(ui *kvitui.UI) unison.Paneler {
	// Twelve folders in room for five: the wheel, the bar and the arrow keys
	// scroll them, and the trash keeps its place at the foot.
	accounts := kvitui.NewSidebarItem(ui, "Accounts", "folder")
	accounts.Selected, accounts.Count, accounts.Counted = true, 27, "note"
	rows := []unison.Paneler{kvitui.NewSidebarHeading(ui, "Folders"), accounts}
	for _, name := range []string{"Budget", "Clients", "Drafts", "Events", "Finance", "Garden", "Health", "Ideas", "Journal", "Kitchen", "Letters"} {
		rows = append(rows, kvitui.NewSidebarItem(ui, name, "folder"))
	}
	sidebar := kvitui.NewSidebar(ui, rows...)
	sidebar.AddFooter(kvitui.NewSidebarItem(ui, "Trash", "trash"))
	return kvitui.Height(ui, kvitui.Px(220), sidebar)
}

func sidebarHeadings(ui *kvitui.UI) unison.Paneler {
	checking := kvitui.NewSidebarItem(ui, "Checking", "bank")
	checking.Selected = true
	return kvitui.NewSidebar(ui,
		kvitui.NewSidebarHeading(ui, "Accounts"), checking, kvitui.NewSidebarItem(ui, "Savings", "wallet"),
		kvitui.NewSidebarHeading(ui, "Reports"), kvitui.NewSidebarItem(ui, "Spending", "chart"))
}

func sidebarItemStates(ui *kvitui.UI) unison.Paneler {
	inbox := kvitui.NewSidebarItem(ui, "Inbox", "note")
	inbox.Selected = true
	inbox.Count, inbox.Counted = 12, "message"
	archive := kvitui.NewSidebarItem(ui, "Archive", "archive")
	return kvitui.Width(ui, kvitui.SizeSidebarWidth, kvitui.Column(ui, kvitui.Px(0), inbox, archive))
}

func sidebarItemRail(ui *kvitui.UI) unison.Paneler {
	// The default: a rail is a strip of symbols, and the count stays behind
	// with the label.
	review := kvitui.NewSidebarItem(ui, "Review", "question")
	review.Count = 214
	plain := kvitui.NewSidebar(ui, review, kvitui.NewSidebarItem(ui, "Accounts", "bank"))
	plain.Collapsed = true

	// A rail that has to keep the backlog in front of the reader. The badge
	// moves onto the symbol's upper corner, and CountMax is raised past the
	// badge's default of 99 because the screen this points at states the
	// true number, and a badge reading "99+" beside it disagrees with it.
	backlog := kvitui.NewSidebarItem(ui, "Review", "question")
	backlog.Count, backlog.CountInRail, backlog.CountMax = 214, true, 999
	counted := kvitui.NewSidebar(ui, backlog, kvitui.NewSidebarItem(ui, "Accounts", "bank"))
	counted.Collapsed = true
	return kvitui.Row(ui, kvitui.SizeColumnGap, plain, counted)
}

func sidebarItemPictures(ui *kvitui.UI) unison.Paneler {
	// A place with a picture of its own: the picture stands where the symbol
	// stands, larger than the symbol or not, and the labels line up. The
	// symbol is what the item goes back to without one.
	places := func(collapsed bool) *kvitui.Sidebar {
		svg := kvitui.NewSidebarItem(ui, "An SVG picture", "folder")
		svg.SetLead(pictureLead(ui, svgPicture()))
		svg.Selected = true
		png := kvitui.NewSidebarItem(ui, "A PNG picture", "folder")
		png.SetLead(pictureLead(ui, pngPicture()))
		png.Count, png.CountInRail = 3, true
		sidebar := kvitui.NewSidebar(ui, svg, png, kvitui.NewSidebarItem(ui, "The folder symbol", "folder"))
		sidebar.Collapsed = collapsed
		return sidebar
	}
	return kvitui.Row(ui, kvitui.SizeColumnGap, places(false), places(true))
}

func regionScrolling(ui *kvitui.UI) unison.Paneler {
	rows := make([]unison.Paneler, 12)
	for i := range rows {
		rows[i] = kvitui.NewSlimRow(ui, fmt.Sprintf("Row %d", i+1))
	}
	region := kvitui.NewRegion(ui, kvitui.Column(ui, kvitui.Px(0), rows...))
	return kvitui.Sized(ui, kvitui.Px(480), kvitui.Px(140), region)
}

func regionAroundCard(ui *kvitui.UI) unison.Paneler {
	// One card twice: with room for all of it, and in a height too short for
	// it. The bar lies over the card's own padding, so the card's words wrap
	// at the same places in both.
	question := func() *kvitui.Region {
		words := kvitui.NewLabel(ui, "The March statement is already here. Which of the two should the ledger keep?")
		words.Wrap = true
		answers := kvitui.NewRadioGroup(ui, "Statement to keep",
			kvitui.RadioOption{Value: "new", Label: "The new one", Detail: "Replace the 40 already here with its 42."},
			kvitui.RadioOption{Value: "old", Label: "The one already here"},
			kvitui.RadioOption{Value: "both", Label: "Both"})
		answers.Current = "new"
		card := kvitui.NewCard(ui, kvitui.Column(ui, kvitui.SizeSpace, words, answers))
		card.Padding = kvitui.SizeViewMargin // room for the bar in every look
		region := kvitui.NewRegion(ui, card)
		region.Padding = kvitui.Px(0)
		region.BarOverContent = true
		region.FitContent = true
		region.LeastHeight = kvitui.Px(96)
		return region
	}
	whole := kvitui.Width(ui, kvitui.Px(300), question())
	short := kvitui.Sized(ui, kvitui.Px(300), kvitui.Px(120), question())
	short.SetLayoutData(&unison.FlexLayoutData{VAlign: align.Start})
	return kvitui.Row(ui, kvitui.SizeColumnGap, whole, short)
}

func viewHeadWithControls(ui *kvitui.UI) unison.Paneler {
	search := kvitui.NewSearchField(ui)
	search.Placeholder = "Search transactions"
	head := kvitui.NewViewHead(ui, "Transactions", kvitui.Width(ui, kvitui.Px(180), search), kvitui.NewButton(ui, "Export"))
	head.Count, head.Counted = 1284, "transaction"
	head.Subtitle = "Everything since the account was opened"
	return kvitui.FullWidth(head)
}

func statusBarWorking(ui *kvitui.UI) unison.Paneler {
	bar := kvitui.NewStatusBar(ui)
	bar.Activity = "Reindexing 4 of 26 projects"
	bar.Facts = []string{"1,284 notes", "last synced 14:02"}
	return kvitui.FullWidth(bar)
}

func statusBarGroups(ui *kvitui.UI) unison.Paneler {
	// Each fact is a control: it takes tab focus, says its own name to a
	// screen reader and answers Return and Space. The bar keeps none of the
	// caller's state: it is handed words and hands back which one was
	// pressed.
	bar := kvitui.NewStatusBar(ui)
	bar.Activity = "Indexing 4 of 26 working copies"
	bar.Groups = []kvitui.StatusGroup{
		{Label: "Waiting on you", Facts: []kvitui.StatusFact{
			{Text: "3 reviews", Symbol: "question"}, {Text: "1 conflict", Symbol: "warning"}}},
		{Label: "Running", Facts: []kvitui.StatusFact{{Text: "2 agents", Symbol: "robot"}}},
	}
	bar.OnFact = func(group, fact int) {
		bar.Activity = fmt.Sprintf("Pressed fact %d of group %d", fact, group)
		bar.MarkForLayoutAndRedraw()
	}
	return kvitui.FullWidth(bar)
}

func statusBarNarrow(ui *kvitui.UI) unison.Paneler {
	// The same two groups in a bar too narrow for them. The groups that fit
	// are drawn left to right; the rest are behind the count of what is not
	// there, which is a link: Tab reaches it, Return opens the menu, and the
	// arrow keys move through it. Nothing is dropped, and nothing is silent
	// about it.
	narrow := kvitui.NewStatusBar(ui)
	narrow.Activity = "Indexing"
	narrow.Groups = []kvitui.StatusGroup{
		{Label: "Waiting on you", Facts: []kvitui.StatusFact{
			{Text: "3 reviews", Symbol: "question"}, {Text: "1 conflict", Symbol: "warning"}}},
		{Label: "Running", Facts: []kvitui.StatusFact{{Text: "2 agents", Symbol: "robot"}}},
	}
	// The resting height is unchanged: a bar holding only text is as tall as
	// the text, and only a control in the slot at the end makes it grow.
	plain := kvitui.NewStatusBar(ui)
	plain.Facts = []string{"1,284 notes", "last synced 14:02"}
	return kvitui.Column(ui, kvitui.SizeColumnGap,
		kvitui.Width(ui, kvitui.Px(420), narrow), kvitui.Width(ui, kvitui.Px(320), plain))
}

func statusBarGroupsFirst(ui *kvitui.UI) unison.Paneler {
	// A bar whose left end is the work rather than a sentence about it: what
	// is waiting and what is running, each item something to press, with
	// the standing facts at the right. GroupsFirst is the whole of the
	// difference.
	bar := kvitui.NewStatusBar(ui)
	bar.GroupsFirst = true
	bar.Activity = "Fetching origin"
	bar.Groups = []kvitui.StatusGroup{
		{Label: "Waiting on you", Facts: []kvitui.StatusFact{
			{Text: "3 reviews", Symbol: "question"}, {Text: "1 conflict", Symbol: "warning"}}},
		{Label: "Running", Facts: []kvitui.StatusFact{{Text: "2 agents", Symbol: "robot"}}},
	}
	bar.Facts = []string{"7 changes", "main, 2 ahead"}
	return kvitui.FullWidth(bar)
}

func statusBarMarks(ui *kvitui.UI) unison.Paneler {
	// An application with marks of its own for what waits and what runs
	// hands the bar one panel per fact, drawn where the symbol would be. It
	// is part of the fact's link: pressing it follows the fact, and hover
	// over it is hover over the link.
	mark := func(ink kvitui.Ink, label string) *kvitui.Dot {
		d := kvitui.NewDot(ui)
		d.Ink, d.Label, d.Size = ink, label, kvitui.SizeIconSizeSmall
		return d
	}
	bar := kvitui.NewStatusBar(ui)
	bar.GroupsFirst = true
	bar.Groups = []kvitui.StatusGroup{
		{Facts: []kvitui.StatusFact{{Text: "Scout", Mark: mark(kvitui.InkAccent, "Waiting")}}},
		{Facts: []kvitui.StatusFact{{Text: "Verify", Mark: mark(kvitui.InkSuccess, "Running")}}},
	}
	bar.Facts = []string{"7 changes", "main, 2 ahead"}
	return kvitui.FullWidth(bar)
}

func windowShell(ui *kvitui.UI) unison.Paneler {
	// Source only: a window has no place inside another window, so this is
	// the one page that shows a sample without drawing it. The gallery's
	// tests build and run it like every other sample.
	window, err := kvitui.NewWindow(ui, "ledger")
	if err != nil {
		return nil
	}
	accounts := kvitui.NewTab(ui, "Accounts")
	accounts.Selected = true
	window.SetHeader(kvitui.NewHeader(ui, "kvit",
		kvitui.Row(ui, kvitui.SizeSpace, accounts, kvitui.NewTab(ui, "Budget"))))

	// The window says when it is narrow, and a Sidebar in it is drawn as a
	// rail when it is.
	everyday := kvitui.NewSidebarItem(ui, "Everyday", "wallet")
	everyday.Selected = true
	window.SetSidebar(kvitui.NewSidebar(ui, everyday,
		kvitui.NewSidebarItem(ui, "Savings", "bank"), kvitui.NewSidebarItem(ui, "Budget", "chart-line")))

	window.SetBody(kvitui.NewRegion(ui, kvitui.Column(ui, kvitui.Px(0),
		kvitui.NewSlimRow(ui, "Checking"), kvitui.NewSlimRow(ui, "Joint checking"), kvitui.NewSlimRow(ui, "Emergency fund"))))

	status := kvitui.NewStatusBar(ui)
	status.Activity = "Matching 4 of 26 statements"
	status.Facts = []string{"1,284 transactions", "last synced 14:02"}
	window.SetStatusBar(status)
	window.ToFront()
	return nil
}

func stackShownAndHidden(ui *kvitui.UI) unison.Paneler {
	note := func(words string) *kvitui.Label {
		l := kvitui.NewLabel(ui, words)
		l.Ink, l.Wrap = kvitui.InkTextSecondary, true
		return l
	}
	// The middle part is hidden, and takes no room and no gap: a part comes
	// and goes by its Hidden field alone.
	gone := note("Hidden, so not here")
	gone.Hidden = true
	return kvitui.Width(ui, kvitui.Px(360), kvitui.Stack(ui, kvitui.SizeSpace,
		note("Every part is as wide as the stack, unless it keeps its own width at the start or at the end"),
		gone,
		kvitui.OwnWidth(kvitui.NewButton(ui, "Add account")),
		kvitui.OwnWidthEnd(kvitui.NewButton(ui, "Save changes"))))
}

func stackReadingColumn(ui *kvitui.UI) unison.Paneler {
	held := kvitui.NewLabel(ui, "A part held to the stack's width limit wraps inside it, however wide the stack is.")
	held.Wrap = true
	wide := kvitui.NewLabel(ui, "A part marked Wide reaches as far right as the stack does.")
	wide.Wrap = true
	wide.SetLayoutData(kvitui.StackData{Wide: true})
	stack := kvitui.NewStackLayout(ui, kvitui.SizeSpace)
	stack.MaxWidth = kvitui.Px(240)
	column := unison.NewPanel()
	column.SetLayout(stack)
	column.AddChild(held)
	column.AddChild(wide)
	return kvitui.Width(ui, kvitui.Px(520), column)
}

func lineGrowAndFixed(ui *kvitui.UI) unison.Paneler {
	name := kvitui.NewLabel(ui, "quarterly-report-final.pdf")
	name.Middle = true
	size := kvitui.NewLabel(ui, "2.4 MB")
	size.Ink, size.Align = kvitui.InkTextMuted, text.AlignEnd
	// The name takes the width the others leave; the size is held to a
	// width; the button keeps its own.
	return kvitui.Width(ui, kvitui.Px(360), kvitui.Line(ui, kvitui.SizeSpace,
		kvitui.Grow(name), kvitui.FixedWidth(size, kvitui.Px(64)), kvitui.NewButton(ui, "Open")))
}

func lineShares(ui *kvitui.UI) unison.Paneler {
	part := func(words string) *kvitui.Button { return kvitui.NewButton(ui, words) }
	return kvitui.Width(ui, kvitui.Px(360), kvitui.Line(ui, kvitui.SizeSpace,
		kvitui.GrowShare(part("Import file"), 1), kvitui.GrowShare(part("Export ledger"), 2)))
}

func lineAlignTop(ui *kvitui.UI) unison.Paneler {
	path := kvitui.NewField(ui)
	path.Label, path.Placeholder = "Project folder", "Project folder"
	path.Error = "No folder of that name"
	line := kvitui.NewLineLayout(ui, kvitui.SizeSpaceSnug)
	// The button stays level with the field's line as the error under the
	// field makes it taller.
	line.AlignTop = true
	browse := kvitui.NewButton(ui, "Browse")
	browse.Asks = true
	row := unison.NewPanel()
	row.SetLayout(line)
	row.AddChild(kvitui.Grow(path))
	row.AddChild(browse)
	return kvitui.Width(ui, kvitui.Px(360), row)
}

func flowWraps(ui *kvitui.UI) unison.Paneler {
	flow := unison.NewPanel()
	flow.SetLayout(kvitui.NewFlowLayout(ui, kvitui.SizeSpaceNear))
	for _, verb := range []string{"Import", "Export", "Reconcile", "Archive", "Duplicate", "Rename", "Share"} {
		flow.AddChild(kvitui.NewButton(ui, verb))
	}
	return kvitui.Width(ui, kvitui.Px(300), flow)
}

func flowEqualBoxes(ui *kvitui.UI) unison.Paneler {
	layout := kvitui.NewFlowLayout(ui, kvitui.SizeSpaceNear)
	// Two to a line, whatever each would ask for.
	layout.ItemWidth = func(lineWidth float32) float32 {
		return (lineWidth - float32(kvitui.SizeSpaceNear.Of(ui))) / 2
	}
	flow := unison.NewPanel()
	flow.SetLayout(layout)
	for _, name := range []string{"Open ledger", "Close month", "Print report"} {
		flow.AddChild(kvitui.NewButton(ui, name))
	}
	return kvitui.Width(ui, kvitui.Px(300), flow)
}

func heightLimit(ui *kvitui.UI) unison.Paneler {
	lines := kvitui.NewLabel(ui, "As tall as what it holds,\nup to the limit,\nand no taller:\nthe rest is cut off here,\nwhere a scrolling region would scroll.")
	lines.Wrap, lines.Top = true, true
	capped := unison.NewPanel()
	capped.AddChild(lines)
	capped.SetLayout(kvitui.AtMost(ui, kvitui.Px(56), kvitui.OwnSizeLayout{}))
	return kvitui.Width(ui, kvitui.Px(300), capped)
}

func transitionTasks(ui *kvitui.UI) unison.Paneler {
	type task struct{ id, name, detail string }
	tasks := []task{
		{"proof", "Check the print proof", "Compare the colours on the cover with the original."},
		{"poster", "Hang the posters", "Put one by each entrance to the hall."},
		{"chairs", "Set out the chairs", "Leave a wide aisle down the middle."},
		{"doors", "Open the doors", "Welcome visitors and hand out programmes."},
	}
	list := kvitui.Stack(ui, kvitui.SizeSpaceLoose)
	view := kvitui.NewTransition(ui, list)
	view.Ground = kvitui.InkListBackground // the box this example stands in
	var finished []task
	var show func()
	show = func() {
		list.RemoveAllChildren()
		if n := len(finished); n > 0 {
			last := finished[n-1]
			notice := kvitui.NewNotice(ui, "Done · "+last.name)
			notice.RefKey, notice.Tone, notice.Action = "done-"+last.id, kvitui.ToneSuccess, "Undo"
			notice.OnAction = func() {
				finished = finished[:n-1]
				tasks = append([]task{last}, tasks...)
				view.Change(show)
			}
			list.AddChild(notice)
		}
		if len(tasks) == 0 {
			list.RequestFocus() // Undo
			return
		}
		first := tasks[0]
		title := kvitui.NewLabel(ui, first.name)
		title.Role, title.Weight = kvitui.RoleHeadline, text.Bold
		detail := kvitui.NewLabel(ui, first.detail)
		detail.Ink, detail.Wrap = kvitui.InkTextSecondary, true
		done := kvitui.NewButton(ui, "Done")
		done.Form, done.Symbol = kvitui.ButtonPrimary, "check"
		done.OnClick = func() {
			finished, tasks = append(finished, first), tasks[1:]
			view.Change(show)
		}
		card := kvitui.NewCard(ui, kvitui.Stack(ui, kvitui.SizeSpace, title, detail, kvitui.OwnWidth(done)))
		card.RefKey = first.id
		list.AddChild(card)
		done.RequestFocus()
		if len(tasks) > 1 {
			rows := kvitui.Stack(ui, kvitui.Px(0))
			heading := kvitui.NewSectionHeading(ui, "Up next")
			heading.RefKey = "next"
			rows.AddChild(heading)
			for i, next := range tasks[1:] {
				row := kvitui.NewSlimRow(ui, next.name)
				row.RefKey, row.Interactive, row.OpensLabel = next.id, true, "Show task"
				row.OnActivate = func() {
					copy(tasks[1:i+2], tasks[:i+1])
					tasks[0] = next
					view.Change(show)
				}
				rows.AddChild(row)
			}
			list.AddChild(rows)
		}
	}
	show()
	return kvitui.Width(ui, kvitui.Px(480), view)
}
