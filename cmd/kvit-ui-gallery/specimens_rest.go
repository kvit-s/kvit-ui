package main

// The specimens of the settings, forms, tips, history, help and undo.

import (
	"time"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/phone"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/align"
)

func settingRows(ui *kvitui.UI) unison.Paneler {
	motion := kvitui.NewSwitch(ui, "")
	motion.Checked = true
	theme := kvitui.NewSelect(ui, "", kvitui.Option{Value: "system", Label: "Follow the system"},
		kvitui.Option{Value: "light", Label: "Light"}, kvitui.Option{Value: "dark", Label: "Dark"})
	size := kvitui.NewStepper(ui, "", 10, 24)
	size.Value, size.Unit = 13, "px"
	return kvitui.Width(ui, kvitui.Px(520), kvitui.Column(ui, kvitui.Px(0),
		kvitui.FullWidth(kvitui.NewSettingRow(ui, "Reduce motion", "Open panels without sliding.", motion)),
		kvitui.FullWidth(kvitui.NewSettingRow(ui, "Theme", "", theme)),
		kvitui.FullWidth(kvitui.NewSettingRow(ui, "Interface size", "Scale every part of the window.", size))))
}

func settingLook(ui *kvitui.UI) unison.Paneler {
	// The row works here: choosing a look draws the whole app in it and saves
	// it for the next start. Linux has no look of its own, so an app leaves
	// the row out there.
	row, ok := kvitui.NewLookSetting(ui)
	if !ok {
		return kvitui.NewLabel(ui, "Linux has no look of its own to choose, so an app leaves this row out.")
	}
	return kvitui.Width(ui, kvitui.Px(520), kvitui.Column(ui, kvitui.Px(0), kvitui.FullWidth(row)))
}

func settingsAbout(ui *kvitui.UI) unison.Paneler {
	// About is the last page of the settings (NewSettingsView), and on a Mac also
	// in the app menu, which opens the same section in a window.
	return kvitui.Width(ui, kvitui.Px(520), kvitui.NewAboutSection(ui, kvitui.About{
		Name: "Ledger", Version: "2.4.1", Details: []string{"Build 2026-10-24"},
		Links: []kvitui.AboutLink{{Text: "Report a problem"}, {Text: "Third-party notices"}, {Text: "Terms of use"}},
	}))
}

// settingsPanes are the panes of an app's settings, in their groups.
func settingsPanes(ui *kvitui.UI) []kvitui.SettingsPane {
	row := func(label, description string) unison.Paneler {
		return kvitui.NewSettingRow(ui, label, description, kvitui.NewSwitch(ui, ""))
	}
	theme := kvitui.NewSelect(ui, "", kvitui.Option{Value: "system", Label: "Follow system"},
		kvitui.Option{Value: "light", Label: "Light"}, kvitui.Option{Value: "dark", Label: "Dark"})
	// Each account has a page of its own, which the search reads too.
	account := func(name, about string) unison.Paneler {
		return kvitui.NewSettingPageLink(ui, name, about, nil, func() kvitui.SettingsPane {
			return kvitui.SettingsPane{Description: "Statements and alerts of this account.",
				Content: kvitui.SettingsColumn(ui, kvitui.NewSettingsSection(ui, "", "",
					row("Download statements", "On the first of each month"), row("Warn when low", "Under 100 in the account")))}
		})
	}
	return []kvitui.SettingsPane{
		{Name: "Appearance", Symbol: "eye", Group: "App", Description: "How Ledger looks on this computer.",
			Content: kvitui.SettingsColumn(ui,
				kvitui.NewSettingsSection(ui, "Look", "",
					kvitui.NewSettingRow(ui, "Theme", "", theme),
					row("Reduce motion", "Open panels without sliding")),
				kvitui.NewSettingsSection(ui, "Startup", "", row("Open last account", "")))},
		{Name: "Accounts", Symbol: "bank", Group: "App", Description: "How accounts are listed, and what each one does.",
			Content: kvitui.SettingsColumn(ui,
				kvitui.NewSettingsSection(ui, "Sidebar", "Closed accounts stay in reports.",
					row("Hide closed accounts", ""), row("Group by bank", ""), row("Show balances", "In the sidebar, beside each account")),
				kvitui.NewSettingsSection(ui, "Each account", "", account("Everyday", "Current account"), account("Savings", "Instant access")))},
		{Name: "Locking", Symbol: "lock", Group: "Privacy and security", Description: "When Ledger asks for your password.",
			Content: kvitui.SettingsColumn(ui, kvitui.NewSettingsSection(ui, "", "", row("Lock when idle", "After five minutes without input")))},
	}
}

func settingsSections(ui *kvitui.UI) unison.Paneler {
	// Related settings stand on one card under their title, with a line under
	// the card for what goes for all of them.
	value := func(words string) *kvitui.Label { return kvitui.NewLabel(ui, words) }
	// The page a row opens in the SettingsView around it, under the row's name.
	page := func() kvitui.SettingsPane {
		return kvitui.SettingsPane{Content: kvitui.NewSettingsSection(ui, "", "",
			kvitui.NewSettingRow(ui, "Download statements", "On the first of each month", kvitui.NewSwitch(ui, "")))}
	}
	return kvitui.Width(ui, kvitui.Px(560), kvitui.SettingsColumn(ui,
		kvitui.NewSettingsSection(ui, "Statements", "A statement removed here is kept by your bank.",
			kvitui.NewSettingPageLink(ui, "Everyday", "36 statements", value("48 MB"), page),
			kvitui.NewSettingPageLink(ui, "Savings", "12 statements", value("9 MB"), page)),
		kvitui.NewSettingsSection(ui, "Cleanup", "",
			kvitui.NewSettingRow(ui, "Remove old statements", "After seven years", kvitui.NewSwitch(ui, "")))))
}

func settingsViewOnPage(ui *kvitui.UI) unison.Paneler {
	// The list and the page as the app's window holds them, drawn on the page
	// in a ruled frame. An app calls OpenIn(w) instead.
	view := kvitui.NewSettingsView(ui, &kvitui.About{Name: "Ledger", Version: "2.4.1"}, settingsPanes(ui)...)
	view.Back = "Back to accounts"
	list, page := view.Parts()
	side := kvitui.NewPanel(ui)
	side.RuleRight = true
	side.SetLayout(&unison.FlexLayout{Columns: 1, HAlign: align.Fill, VAlign: align.Fill})
	list.SetLayoutData(&unison.FlexLayoutData{HAlign: align.Fill, VAlign: align.Fill, HGrab: true, VGrab: true})
	side.AddChild(list)
	frame := kvitui.NewPanel(ui)
	frame.RuleTop, frame.RuleBottom, frame.RuleLeft, frame.RuleRight = true, true, true, true
	frame.SetLayout(&unison.FlexLayout{Columns: 2, HAlign: align.Fill, VAlign: align.Fill})
	side.SetLayoutData(&unison.FlexLayoutData{HAlign: align.Fill, VAlign: align.Fill, VGrab: true})
	page.SetLayoutData(&unison.FlexLayoutData{HAlign: align.Fill, VAlign: align.Fill, HGrab: true, VGrab: true})
	frame.AddChild(side)
	frame.AddChild(page)
	return kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(440), frame))
}

func settingsViewOpen(ui *kvitui.UI) unison.Paneler {
	// The Settings command (view.Command(w)) opens the view in the app's window,
	// in place of its sidebar and body. This button opens it in the gallery's
	// own window.
	view := kvitui.NewSettingsView(ui, &kvitui.About{Name: "Ledger", Version: "2.4.1"}, settingsPanes(ui)...)
	view.Back = "Back to gallery"
	open := kvitui.NewButton(ui, "Show settings")
	open.OnClick = func() {
		if w := ui.WindowOf(open); w != nil {
			view.OpenIn(w)
		}
	}
	return kvitui.Left(open)
}

func phoneSettingsPairing(ui *kvitui.UI) unison.Paneler {
	// An app gives the section its *phone.Server; here, pages that stand still.
	pages := &galleryPhonePages{status: phone.Status{On: true, Address: "https://my-pc.example.ts.net:8443",
		Code: "K7QM-3RXA", Expires: time.Now().Add(9*time.Minute + 20*time.Second),
		Phones: []phone.Phone{
			{ID: "00000001", Name: "iPhone", PairedAt: time.Date(2026, 11, 2, 19, 4, 0, 0, time.UTC), Notifies: true},
			{ID: "00000002", Name: "iPad", PairedAt: time.Date(2026, 11, 20, 9, 30, 0, 0, time.UTC)},
		}}}
	return kvitui.Width(ui, kvitui.Px(560), kvitui.NewPhoneSettings(ui, pages, "phone.pages"))
}

func phoneSettingsSetUp(ui *kvitui.UI) unison.Paneler {
	pages := &galleryPhonePages{status: phone.Status{On: true, Listening: "127.0.0.1:47410", Tailscale: phone.MissingServe}}
	return kvitui.Width(ui, kvitui.Px(560), kvitui.NewPhoneSettings(ui, pages, "phone.pages"))
}

// galleryPhonePages are phone pages whose status stands still, for the
// gallery, which serves no pages.
type galleryPhonePages struct{ status phone.Status }

func (g *galleryPhonePages) Status() phone.Status { return g.status }
func (g *galleryPhonePages) NewCode() (string, time.Time, error) {
	g.status.Code, g.status.Expires = "K7QM-3RXA", time.Now().Add(phone.CodeLifetime)
	return g.status.Code, g.status.Expires, nil
}
func (g *galleryPhonePages) Unpair(string) error             { return nil }
func (g *galleryPhonePages) SetUpTailscale(done func(error)) { go done(nil) }
func (g *galleryPhonePages) RefreshTailscale()               {}

func sidebarFooter(ui *kvitui.UI) unison.Paneler {
	// Settings is the last item of the sidebar, at its foot, below Help; a
	// window whose sidebar holds it has no Settings in a Tools menu.
	accounts := kvitui.NewSidebarItem(ui, "Accounts", "wallet")
	accounts.Selected = true
	side := kvitui.NewSidebar(ui, accounts, kvitui.NewSidebarItem(ui, "Budgets", "chart"))
	run := func() {}
	side.AddFooter(kvitui.NewSidebarCommand(ui, &kvitui.Command{Std: kvitui.StdHelp, Run: run}),
		kvitui.NewSidebarCommand(ui, &kvitui.Command{Std: kvitui.StdSettings, Run: run}))
	return kvitui.Height(ui, kvitui.Px(220), side)
}

func formRows(ui *kvitui.UI) unison.Paneler {
	payee := kvitui.NewField(ui)
	payee.SetText("Harlow Market")
	payeeRow := kvitui.NewFormRow(ui, "&Payee", payee)
	payeeRow.Required = true
	memo := kvitui.NewFormRow(ui, "&Memo", kvitui.NewField(ui))
	return kvitui.Width(ui, kvitui.Px(320), kvitui.Column(ui, kvitui.SizeSpaceLoose, kvitui.FullWidth(payeeRow), kvitui.FullWidth(memo)))
}

func formRowFields(ui *kvitui.UI) unison.Paneler {
	// A secret is masked; a field past its limit keeps what was typed and
	// says by how much it is over, rather than cutting it.
	password := kvitui.NewField(ui)
	password.Masked = true
	password.SetText("correct horse")
	code := kvitui.NewField(ui)
	code.MaxLength = 6
	code.SetText("BUKB20201")
	return kvitui.Width(ui, kvitui.Px(320), kvitui.Column(ui, kvitui.SizeSpaceLoose,
		kvitui.FullWidth(kvitui.NewFormRow(ui, "Pass&word", password)),
		kvitui.FullWidth(kvitui.NewFormRow(ui, "Sort &code", code))))
}

func tipBeside(ui *kvitui.UI) unison.Paneler {
	split := kvitui.NewButton(ui, "Split")
	stage := kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(170), kvitui.Column(ui, kvitui.Px(0),
		kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(120), unison.NewPanel())), kvitui.Left(split))))
	tip := kvitui.NewTip(ui, "gallery.split", "Split a transaction", "Share one payment among several categories.")
	tip.Action = "Try it"
	whenShown(stage, func() {
		// The gallery shows the tip every time; an app shows it once.
		ui.ResetTips()
		tip.ShowBeside(split)
	})
	return stage
}

func historyBack(ui *kvitui.UI) unison.Paneler {
	var tabs []*kvitui.Tab
	var h *kvitui.History
	show := func(place any) {
		for _, t := range tabs {
			t.Selected = t.Text == place
			t.MarkForRedraw()
		}
	}
	h = kvitui.NewHistory(ui, "Accounts", show)
	for _, name := range []string{"Accounts", "Budgets", "Reports"} {
		t := kvitui.NewTab(ui, name)
		t.Selected = name == "Accounts"
		t.OnClick = func() {
			h.Visit(name)
			show(name)
		}
		tabs = append(tabs, t)
	}
	row := []unison.Paneler{kvitui.NewBackButton(ui, h)}
	for _, t := range tabs {
		row = append(row, t)
	}
	return kvitui.Row(ui, kvitui.SizeSpace, row...)
}

func helpLinkTopic(ui *kvitui.UI) unison.Paneler {
	// A link worded as the question its topic answers on Windows and Linux;
	// the round question-mark button on a Mac.
	return kvitui.NewHelpLink(ui, "budgets#rollover", "How does a budget roll over?")
}

func undoStackMenu(ui *kvitui.UI) unison.Paneler {
	stack := kvitui.NewUndoStack(ui)
	stack.Add("Delete transaction", func() {}, func() {})
	undo, redo := stack.Commands()
	stage := kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(80), unison.NewPanel()))
	whenShown(stage, func() {
		ui.ShowMenuAt(stage, geom.Rect{}, "Edit", []kvitui.MenuItem{{Command: undo}, {Command: redo}})
	})
	return stage
}

func progressHalt(ui *kvitui.UI) unison.Paneler {
	p := kvitui.NewProgress(ui, "Importing statement", 0.4)
	p.HaltText, p.OnHalt = "Stop", func() {}
	p.Pausable = true
	p.Remaining = 3 * time.Minute
	return kvitui.Width(ui, kvitui.Px(480), p)
}

func labelSelectable(ui *kvitui.UI) unison.Paneler {
	// Content the reader may want again can be selected and copied; a
	// control's label cannot.
	iban := kvitui.NewLabel(ui, "GB33 BUKB 2020 1555 5555 55")
	iban.Mono, iban.Selectable = true, true
	return iban
}

func windowBusy(ui *kvitui.UI) unison.Paneler {
	// Source only, as every window is. Short work that nothing else shows,
	// one to five seconds, turns the arrow into the busy arrow until it
	// ends; longer work shows a Progress instead. Here two seconds stand in
	// for the work.
	window, err := kvitui.NewWindow(ui, "")
	if err != nil {
		return nil
	}
	done := window.Busy()
	unison.InvokeTaskAfter(done, 2*time.Second)
	return nil
}

func windowDocument(ui *kvitui.UI) unison.Paneler {
	// Source only, as every window is. The title is the document and the
	// app on Windows and Linux, with an asterisk while there are unsaved
	// changes, and the document alone on a Mac; AllowClose asks before the
	// window closes; RememberFrame puts it back where it was left.
	ui.AppName = "Ledger"
	window, err := kvitui.NewWindow(ui, "")
	if err != nil {
		return nil
	}
	window.SetDocument("May budget")
	window.SetEdited(true)
	window.AllowClose = func() bool { return true }
	window.RememberFrame("window.budget")
	window.SetBody(kvitui.NewRegion(ui, kvitui.NewSlimRow(ui, "Groceries")))
	window.ToFront()
	return nil
}

func pagesTrips(ui *kvitui.UI) unison.Paneler {
	trips := []struct{ name, detail string }{
		{"Lisbon", "Four nights in May. The train tickets are booked."},
		{"Oslo", "A weekend in June. The hotel is not chosen yet."},
		{"Vienna", "Two concerts in October."},
	}
	// The title and Back are above the pages, so they stay still.
	title := kvitui.NewLabel(ui, "Trips")
	title.Role = kvitui.RoleTitle
	var pages *kvitui.Pages
	var history *kvitui.History
	list := kvitui.Stack(ui, kvitui.Px(0))
	history = kvitui.NewHistory(ui, "Trips", func(any) {
		title.SetText("Trips")
		pages.Back(list)
	})
	for _, trip := range trips {
		row := kvitui.NewSlimRow(ui, trip.name)
		row.Interactive, row.OpensLabel = true, "Show trip"
		row.OnActivate = func() {
			history.Visit(trip.name)
			title.SetText(trip.name)
			detail := kvitui.NewLabel(ui, trip.detail)
			detail.Wrap = true
			pages.Deeper(detail)
		}
		list.AddChild(row)
	}
	pages = kvitui.NewPages(ui, list)
	return kvitui.Width(ui, kvitui.Px(360), kvitui.Stack(ui, kvitui.SizeSpace,
		kvitui.Row(ui, kvitui.SizeSpace, kvitui.NewBackButton(ui, history), title),
		kvitui.Height(ui, kvitui.Px(110), pages)))
}
