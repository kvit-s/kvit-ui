package main

// The Flow group's specimens.

import (
	"fmt"
	"math"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
)

func scrollBarBesideColumn(ui *kvitui.UI) unison.Paneler {
	rows := make([]unison.Paneler, 10)
	for i := range rows {
		rows[i] = kvitui.NewSlimRow(ui, fmt.Sprintf("Row %d", i+1))
	}
	region := kvitui.NewRegion(ui, kvitui.Column(ui, kvitui.Px(0), rows...))
	return kvitui.Sized(ui, kvitui.Px(480), kvitui.Px(120), region)
}

func segmentedPeriod(ui *kvitui.UI) unison.Paneler {
	period := kvitui.NewSegmented(ui, "Period",
		kvitui.Option{Value: "week", Label: "Week"}, kvitui.Option{Value: "month", Label: "Month"},
		kvitui.Option{Value: "quarter", Label: "Quarter"}, kvitui.Option{Value: "year", Label: "Year"})
	period.Current = "month"
	whose := kvitui.NewSegmented(ui, "",
		kvitui.Option{Value: "All", Label: "All"}, kvitui.Option{Value: "Mine", Label: "Mine"})
	return kvitui.Column(ui, kvitui.SizeSpace, kvitui.Left(period), kvitui.Left(whose))
}

func segmentedPictures(ui *kvitui.UI) unison.Paneler {
	// A choice of things the reader knows by their pictures. The first segment
	// stands for all of them and has none. A logo in one colour goes through
	// InkPicture, which draws it in the colour of its segment's words; the
	// others keep their own colours, on a box of their own while chosen.
	choice := func(current string) *kvitui.Segmented {
		c := kvitui.NewSegmented(ui, "Notes about",
			kvitui.Option{Value: "all", Label: "Every project"},
			kvitui.Option{Value: "photo-sync", Label: "photo-sync", Picture: svgPicture()},
			kvitui.Option{Value: "recipes", Label: "recipes", Picture: widePicture()},
			kvitui.Option{Value: "orbit", Label: "Orbit", Picture: kvitui.InkPicture(logoPicture(), kvitui.InkTextPrimary)})
		c.Current = current
		return c
	}
	return kvitui.Column(ui, kvitui.SizeSpace,
		kvitui.Left(choice("photo-sync")), kvitui.Left(choice("recipes")), kvitui.Left(choice("orbit")))
}

func segmentedDisabled(ui *kvitui.UI) unison.Paneler {
	// A choice that cannot be changed now still shows what is chosen, and says
	// why with the pointer over any segment. It is set once: it shows only while
	// the control is disabled.
	notes := kvitui.NewSegmented(ui, "Notes about",
		kvitui.Option{Value: "all", Label: "Every project"},
		kvitui.Option{Value: "photo-sync", Label: "photo-sync", Picture: svgPicture()},
		kvitui.Option{Value: "orbit", Label: "Orbit", Picture: kvitui.InkPicture(logoPicture(), kvitui.InkTextPrimary)})
	notes.Current = "photo-sync"
	notes.UnavailableReason = "The notes are being imported."
	notes.SetEnabled(false)
	return kvitui.Left(notes)
}

// whenShown runs f once, the first time a panel is laid out in a window.
func whenShown(p *unison.Panel, f func()) {
	done := false
	p.FrameChangeCallback = func() {
		if !done && p.Window() != nil {
			done = true
			unison.InvokeTask(f)
		}
	}
}

// command is a shortcut on the command key: Ctrl on Windows and Linux,
// Command on a Mac.
func command(key unison.KeyCode) kvitui.Shortcut { return kvitui.Keys(key, kvitui.ModPrimary) }

func menuOpened(ui *kvitui.UI) unison.Paneler {
	stage := kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(170), unison.NewPanel()))
	// Opened at the stage's top left once it is in a window.
	whenShown(stage, func() {
		ui.ShowMenuAt(stage, geom.Rect{}, "", []kvitui.MenuItem{
			{Text: "Open", Symbol: "file", Shortcut: command(unison.KeyO)},
			{Text: "Duplicate", Symbol: "copy", Shortcut: command(unison.KeyD)},
			{Text: "Archive", Symbol: "archive"},
			{Separator: true},
			{Text: "Delete", Symbol: "trash", Danger: true},
		})
	})
	return stage
}

func menuLong(ui *kvitui.UI) unison.Paneler {
	stage := kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(170), unison.NewPanel()))
	// A menu of twenty-one projects in three groups of seven, capped at
	// fifteen lines with a handle for the rest: the lines scroll under the
	// wheel and the arrow keys. The groups keep the seven-to-a-group rule.
	whenShown(stage, func() {
		var items []kvitui.MenuItem
		for i := 1; i <= 21; i++ {
			if i == 8 || i == 15 {
				items = append(items, kvitui.MenuItem{Separator: true})
			}
			items = append(items, kvitui.MenuItem{Text: fmt.Sprintf("Project %02d", i), Verbatim: true})
		}
		ui.ShowMenuAt(stage, geom.Rect{}, "Projects", items)
	})
	return stage
}

func menuSplit(ui *kvitui.UI) unison.Paneler {
	stage := kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(290), unison.NewPanel()))
	// Thirty projects, more than a menu should list in one go: the current one
	// and those worked on lately stand first, and the others are in submenus
	// of seven, each called by its first and last name.
	projects := []string{"almanac", "atlas", "beehive", "birdsong", "chess-club", "compost", "darkroom", "field-notes",
		"garden", "harbour", "herbarium", "invoices", "kiln", "ledger", "lighthouse", "maps", "night-sky", "orchard",
		"photo-sync", "pottery", "quilts", "r&d", "recipes", "sailing", "seed-swap", "tide-tables", "trail-log",
		"violin", "weather", "workshop"}
	current := "recipes"
	recent := []string{current, "photo-sync", "garden"}
	whenShown(stage, func() {
		ui.ShowMenuAt(stage, geom.Rect{}, "Move into", kvitui.SplitMenu(projects, recent, func(name string) kvitui.MenuItem {
			return kvitui.MenuItem{Text: kvitui.PlainMenuText(name), Verbatim: true, Radio: true, Checked: name == current,
				OnSelect: func() {}}
		}))
	})
	return stage
}

func menuItemForms(ui *kvitui.UI) unison.Paneler {
	stage := kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(110), unison.NewPanel()))
	whenShown(stage, func() {
		ui.ShowMenuAt(stage, geom.Rect{}, "", []kvitui.MenuItem{
			{Text: "Reconcile", Symbol: "check", Shortcut: command(unison.KeyR)},
			{Text: "Split", Symbol: "split", Disabled: true},
			{Text: "Delete", Symbol: "trash", Danger: true},
		})
	})
	return stage
}

func switchForms(ui *kvitui.UI) unison.Paneler {
	follow := kvitui.NewSwitch(ui, "Follow the system theme")
	follow.Checked = true
	cellular := kvitui.NewSwitch(ui, "Sync over cellular")
	cellular.SetEnabled(false)
	return kvitui.Column(ui, kvitui.SizeSpaceNear,
		kvitui.Left(follow), kvitui.Left(kvitui.NewSwitch(ui, "Reduce motion")), kvitui.Left(cellular))
}

func switchSmallScope(ui *kvitui.UI) unison.Paneler {
	// Whether one account syncs governs one thing; the macOS form draws it
	// as a checkbox, the Windows form as a switch.
	savings := kvitui.NewSwitch(ui, "Sync savings account")
	savings.SmallScope, savings.Checked = true, true
	cards := kvitui.NewSwitch(ui, "Sync credit card")
	cards.SmallScope = true
	return kvitui.Column(ui, kvitui.SizeSpaceNear, kvitui.Left(savings), kvitui.Left(cards))
}

func switchOwnWords(ui *kvitui.UI) unison.Paneler {
	// Two budgets read this account's spending, so it cannot be turned off:
	// in place of On the switch says why, and its tooltip says it in full.
	checking := kvitui.NewSwitch(ui, "Sync checking account")
	checking.SmallScope, checking.Checked = true, true
	checking.OnText = "Needed for budgets"
	checking.SetEnabled(false)
	checking.SetTooltip(func() string {
		return "Groceries and Travel use this account."
	})
	savings := kvitui.NewSwitch(ui, "Sync savings account")
	savings.SmallScope = true
	return kvitui.Column(ui, kvitui.SizeSpaceNear, kvitui.Left(checking), kvitui.Left(savings))
}

func radioAppearance(ui *kvitui.UI) unison.Paneler {
	appearance := kvitui.NewRadioGroup(ui, "Appearance",
		kvitui.RadioOption{Value: "system", Label: "Follow the system",
			Detail: "Light or dark, whichever the desktop is set to."},
		kvitui.RadioOption{Value: "light", Label: "Always light"},
		kvitui.RadioOption{Value: "dark", Label: "Always dark"})
	appearance.Current = "system"
	return kvitui.FullWidth(appearance)
}

func progressForms(ui *kvitui.UI) unison.Paneler {
	reconciling := kvitui.NewProgress(ui, "Reconciling", 0)
	reconciling.Determinate = false
	return kvitui.FullWidth(kvitui.Column(ui, kvitui.SizeSpaceLoose,
		kvitui.FullWidth(kvitui.NewProgress(ui, "Importing statement", 0.47)), kvitui.FullWidth(reconciling)))
}

func progressStopped(ui *kvitui.UI) unison.Paneler {
	// Work the reader paused and work a problem holds up each show it on the
	// bar itself, by colour, symbol and words. The message saying how to fix
	// the problem is the app's, in a notice beside the bar.
	paused := kvitui.NewProgress(ui, "Importing statement", 0.47)
	paused.Pausable, paused.Paused = true, true
	blocked := kvitui.NewProgress(ui, "Syncing accounts", 0.62)
	blocked.Problem = "Can't reach the bank"
	return kvitui.Width(ui, kvitui.Px(480), kvitui.Column(ui, kvitui.SizeSpaceLoose, kvitui.FullWidth(paused), kvitui.FullWidth(blocked)))
}

func progressRingBesideWords(ui *kvitui.UI) unison.Paneler {
	// The ring stands in front of the line saying what is under way, and a
	// screen reader is told the same words.
	words := "Reading the May statement…"
	return kvitui.Row(ui, kvitui.SizeSpaceSnug, kvitui.NewProgressRing(ui, words), kvitui.NewLabel(ui, words))
}

func progressRingInPlace(ui *kvitui.UI) unison.Paneler {
	// Work that holds up a whole pane shows a larger ring in the middle of
	// where its result will appear, over the words of what it waits for.
	words := "Fetching the accounts from the bank…"
	ring := kvitui.NewProgressRing(ui, words)
	ring.Diameter = kvitui.Px(32)
	waiting := kvitui.Column(ui, kvitui.SizeSpace, kvitui.Centred(ring), kvitui.Centred(kvitui.NewLabel(ui, words)))
	pane := kvitui.NewPanel(ui)
	pane.SetLayout(&unison.FlexLayout{Columns: 1})
	pane.AddChild(kvitui.Centred(waiting))
	return kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(160), pane))
}

func sliderWithValue(ui *kvitui.UI) unison.Paneler {
	opacity := kvitui.NewSlider(ui, "Opacity", 60)
	opacity.To, opacity.Unit = 100, "%"
	return kvitui.Width(ui, kvitui.Px(200), opacity)
}

func splitTwoPanes(ui *kvitui.UI) unison.Paneler {
	pane := func(words string) unison.Paneler {
		p := kvitui.NewPanel(ui)
		p.SetLayout(&unison.FlexLayout{Columns: 1})
		p.AddChild(kvitui.Centred(kvitui.NewLabel(ui, words)))
		return p
	}
	split := kvitui.NewSplitView(ui, pane("left"), pane("right"))
	split.SetSize(0, kvitui.Px(160))
	return kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(120), split))
}

func numberFieldForms(ui *kvitui.UI) unison.Paneler {
	field := func(label, text string, minimum, maximum float64, decimals int) unison.Paneler {
		f := kvitui.NewNumberField(ui)
		f.Label, f.Minimum, f.Maximum, f.Decimals = label, minimum, maximum, decimals
		f.SetText(text)
		return kvitui.Left(f)
	}
	unbounded := math.Inf(1)
	return kvitui.Column(ui, kvitui.SizeSpaceLoose,
		field("Days", "14", 1, 365, 0),
		field("Rate", "4.25", -unbounded, unbounded, 2),
		field("Days", "999", 1, 365, 0))
}

func moneyFieldCurrencies(ui *kvitui.UI) unison.Paneler {
	amount := func(text, currency string, minorDigits int) unison.Paneler {
		f := kvitui.NewMoneyField(ui, currency, minorDigits)
		f.Label = "Amount"
		f.SetText(text)
		return kvitui.Left(f)
	}
	return kvitui.Column(ui, kvitui.SizeSpaceLoose,
		amount("1284.50", "GBP", 2), amount("4200", "JPY", 0), amount("18.750", "BHD", 3))
}

func confirmAfterBulkEdit(ui *kvitui.UI) unison.Paneler {
	done := kvitui.NewConfirmInPlace(ui, "Recategorised as Groceries")
	done.Shown, done.Affected = true, 40
	return kvitui.FullWidth(done)
}

func timelineHistory(ui *kvitui.UI) unison.Paneler {
	return kvitui.FullWidth(kvitui.NewTimeline(ui, "Account history",
		kvitui.TimelineEntry{When: "14:02", What: "Statement imported", Who: "agent",
			Detail: "412 transactions, 8 unmatched", Tone: kvitui.ToneSuccess},
		kvitui.TimelineEntry{When: "11:20", What: "Two rows disputed", Who: "you", Tone: kvitui.ToneWarning},
		kvitui.TimelineEntry{When: "Yesterday", What: "Account opened", Who: "you"}))
}

func spotlightOnButton(ui *kvitui.UI) unison.Paneler {
	target := kvitui.NewButton(ui, "Import statement")
	target.Form = kvitui.ButtonPrimary
	stage := kvitui.FullWidth(kvitui.At(ui, kvitui.Px(40), kvitui.Px(20), kvitui.Px(160), target))
	spot := kvitui.NewSpotlight(ui, target, "Start here", "Import a statement and the dashboard fills itself in.")
	spot.OnDismiss = spot.Close
	whenShown(stage, func() { spot.Open(stage) })
	return stage
}

func beforeAfterForms(ui *kvitui.UI) unison.Paneler {
	amount := kvitui.NewBeforeAfter(ui, "Amount", "42.00", "44.50")
	amount.Unit = "GBP"
	category := kvitui.NewBeforeAfter(ui, "Category", "", "Groceries")
	category.BeforeMeasured = false
	payee := kvitui.NewBeforeAfter(ui, "Payee", "TESCO 4471", "")
	payee.AfterMeasured = false
	date := kvitui.NewBeforeAfter(ui, "Date", "2026-08-14", "2026-08-14")
	balance := kvitui.NewBeforeAfter(ui, "", "1,284.50", "1,301.75")
	balance.Unit, balance.Role = "GBP", kvitui.RoleStrong
	return kvitui.Column(ui, kvitui.SizeSpaceNear,
		kvitui.Left(amount), kvitui.Left(category), kvitui.Left(payee), kvitui.Left(date), kvitui.Left(balance))
}

func treeAccounts(ui *kvitui.UI) unison.Paneler {
	leaf := func(label string) kvitui.TreeNode { return kvitui.TreeNode{Label: label} }
	accounts := kvitui.NewTree(ui, "Accounts",
		kvitui.TreeNode{Label: "Everyday", Children: []kvitui.TreeNode{leaf("Checking"), leaf("Joint checking"), leaf("Cash")}},
		kvitui.TreeNode{Label: "Savings", Children: []kvitui.TreeNode{
			leaf("Emergency fund"),
			{Label: "Certificates", Children: []kvitui.TreeNode{leaf("18 months"), leaf("3 years")}}}},
		leaf("Credit card"))
	// The top level open, and everything under it closed.
	accounts.ExpandTo(1)
	return kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(250), accounts))
}

func treeFolders(ui *kvitui.UI) unison.Paneler {
	leaf := func(label string) kvitui.TreeNode { return kvitui.TreeNode{Label: label} }
	folders := kvitui.TreeNodes{
		{Label: "Recipes", Children: []kvitui.TreeNode{leaf("Bread"), leaf("Soup"), leaf("Lentil stew")}},
		{Label: "Travel", Children: []kvitui.TreeNode{leaf("Packing list"), leaf("Train times")}},
		{Label: "Garden", Children: []kvitui.TreeNode{leaf("Seeds")}}}
	tree := kvitui.NewTree(ui, "Notes", folders...)
	tree.ExpandTo(1)
	// The reader drags a node to its place, or presses Alt with an arrow key.
	tree.OnNodeMoved = func(from, to []int) {
		folders = folders.Moved(from, to)
		tree.Model = folders
	}
	// A folder stays at the top, and a note goes into a folder.
	tree.CanMove = func(node, into []int) bool { return len(node) == 2 && len(into) == 1 }
	return kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(280), tree))
}

func typeAheadCategory(ui *kvitui.UI) unison.Paneler {
	var categories []kvitui.Suggestion
	for _, c := range []string{"Groceries", "Transport", "Utilities", "Rent", "Leisure", "Health", "Savings", "Income"} {
		categories = append(categories, kvitui.Suggestion{Value: c})
	}
	// A category picker that will not invent categories: a typo would make
	// a second category beside the right one.
	category := kvitui.NewTypeAhead(ui, "Category", false, categories...)
	category.Placeholder = "Start typing"
	return kvitui.Width(ui, kvitui.Px(240), category)
}

func dualListColumns(ui *kvitui.UI) unison.Paneler {
	columns := func(names ...string) []kvitui.Option {
		var out []kvitui.Option
		for _, n := range names {
			out = append(out, kvitui.Option{Value: n, Label: n})
		}
		return out
	}
	return kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(220), kvitui.NewDualList(ui,
		columns("Payee", "Account", "Tags", "Note"), columns("Date", "Description", "Amount", "Balance"))))
}

func menuItemPictures(ui *kvitui.UI) unison.Paneler {
	stage := kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(330), unison.NewPanel()))
	// A line naming something with a picture of its own: the picture stands in
	// the symbol's column, fitted inside it with its shape kept, and the words
	// line up. Words that are not the app's own are Verbatim. A tick, and the
	// bullet of the chosen one of a set of options, stand in a column of their
	// own before the pictures, so a marked line keeps its picture or symbol. A
	// line that cannot act dims its picture. A logo in
	// one colour goes through InkPicture, which draws it in the colour of the
	// words in every theme, and in white on the line the Mac look lights.
	whenShown(stage, func() {
		ui.ShowMenuAt(stage, geom.Rect{}, "Add to project", []kvitui.MenuItem{
			{Text: "An SVG picture", Verbatim: true, Picture: svgPicture()},
			{Text: "A PNG picture", Verbatim: true, Picture: pngPicture()},
			{Text: "A wide PNG picture", Verbatim: true, Picture: widePicture()},
			{Text: "A logo in one colour", Verbatim: true, Picture: kvitui.InkPicture(logoPicture(), kvitui.InkTextPrimary)},
			{Text: "The folder symbol", Verbatim: true, Symbol: "folder"},
			{Text: "A picture, ticked", Verbatim: true, Picture: pngPicture(), Checked: true},
			{Text: "A picture, disabled", Verbatim: true, Picture: pngPicture(), Disabled: true},
			{Separator: true},
			{Text: "An option with a picture", Verbatim: true, Radio: true, Picture: svgPicture()},
			{Text: "An option with a symbol", Verbatim: true, Radio: true, Symbol: "folder"},
			{Text: "An option chosen", Verbatim: true, Radio: true, Checked: true, Picture: pngPicture()},
		})
	})
	return stage
}

func menuItemSubmenu(ui *kvitui.UI) unison.Paneler {
	stage := kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(80), unison.NewPanel()))
	// A line with items of its own opens them beside it, and draws a
	// chevron where a shortcut would go.
	whenShown(stage, func() {
		ui.ShowMenuAt(stage, geom.Rect{}, "", []kvitui.MenuItem{
			{Text: "Turn into", Symbol: "rename", Items: []kvitui.MenuItem{{Text: "Heading"}, {Text: "Quote"}}},
			{Text: "Copy as", Symbol: "copy", Items: []kvitui.MenuItem{{Text: "Markdown"}, {Text: "Plain text"}}},
		})
	})
	return stage
}
