package kvitui_test

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/icons"
	"github.com/kvit-s/kvit-ui/kvitui/palette"
	"github.com/kvit-s/kvit-ui/kvitui/platform"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/accessibility"
	"github.com/richardwilkes/unison/enums/align"
	"github.com/richardwilkes/unison/enums/role"
	"golang.org/x/text/language"
)

// The view head's count is grouped by the reader's locale and uses a real
// plural.
func TestTheViewHeadCountsInTheReadersLocale(t *testing.T) {
	ui, err := kvitui.New(kvitui.Options{IgnoreDesktop: true, Fonts: sharedFonts(t)})
	if err != nil {
		t.Fatal(err)
	}
	ui.Locale = language.AmericanEnglish
	h := kvitui.NewViewHead(ui, "Transactions")
	h.Counted = "transaction"
	for _, c := range []struct {
		count  int
		plural string
		want   string
	}{
		{1, "", "1 transaction"},
		{250000, "", "250,000 transactions"},
		{250000, "entries", "250,000 entries"},
		{-1, "", ""},
	} {
		h.Count, h.CountedPlural = c.count, c.plural
		if got := h.CountPhrase(); got != c.want {
			t.Errorf("count %d, plural %q: %q, want %q", c.count, c.plural, got, c.want)
		}
	}
	for tag, want := range map[language.Tag]string{language.German: "250.000", language.Und: "250000"} {
		ui.Locale = tag
		if got := ui.Number(250000); got != want {
			t.Errorf("%v writes %q, want %q", tag, got, want)
		}
	}
}

func TestTheViewHeadIsARowTallWithItsControlsAtTheRight(t *testing.T) {
	var plain, full *kvitui.ViewHead
	var export *kvitui.IconButton
	screen, ui := session(t, func(ui *kvitui.UI) []unison.Paneler {
		plain = kvitui.NewViewHead(ui, "Accounts")
		export = kvitui.NewIconButton(ui, "export", "Export")
		full = kvitui.NewViewHead(ui, "Transactions", export)
		full.Count, full.Counted = 1284, "transaction"
		full.Subtitle = "Everything since the account was opened, including the transfers between your own accounts."
		for _, h := range []*kvitui.ViewHead{plain, full} {
			h.SetLayoutData(&unison.FlexLayoutData{HAlign: align.Fill, HGrab: true, SizeHint: geom.NewSize(360, 0)})
		}
		return []unison.Paneler{plain, full}
	})
	screen.Do(func() {
		row := float32(ui.Interface.RowHeight())
		if h := plain.FrameRect().Height; h != row {
			t.Errorf("a head with only a title is %.1f tall, want a row, %.1f", h, row)
		}
		// Only the parts with something to say are there for a screen reader.
		if n := len(plain.Children()); n != 1 {
			t.Errorf("a head with only a title has %d children", n)
		}
		if n := len(full.Children()); n != 4 {
			t.Errorf("a head with every part has %d children", n)
		}
		// Narrow, the subtitle runs onto more lines, and the head grows to hold
		// them rather than letting them spill out of it.
		_, narrow, _ := full.Sizes(geom.NewSize(220, 0))
		if narrow.Height <= row {
			t.Errorf("at 220 wide the head is %.1f tall, no taller than a row", narrow.Height)
		}
		head := full.FrameRect()
		b := full.RectFromRoot(export.RectToRoot(export.ContentRect(true)))
		// The head keeps the view margin inside its own edges, as the rest of
		// a region does.
		if right, want := b.Right(), head.Width-float32(ui.Interface.ViewMargin()); right < want-0.5 || right > want+0.5 {
			t.Errorf("the control ends at %.1f, want the view margin in from the right edge, %.1f", right, want)
		}
		if mid := b.CenterY(); mid < head.Height/2-1 || mid > head.Height/2+1 {
			t.Errorf("the control is centred at %.1f, not on the head's middle %.1f", mid, head.Height/2)
		}
	})
}

// told is a role and a name a screen reader is given.
type told struct {
	role role.Enum
	name string
}

// toldIn is what a screen reader is told of what a panel's node holds, in
// reading order and without the nodes it passes over.
func toldIn(t *testing.T, screen *unison.HeadlessScreen, p unison.Paneler) []told {
	t.Helper()
	top := screen.AccessibilityNodeFor(p)
	if top == nil {
		t.Fatal("the panel has no node")
	}
	tree := screen.AccessibilityTree(p.AsPanel().Window())
	var out []told
	var walk func(id accessibility.NodeID)
	walk = func(id accessibility.NodeID) {
		n := tree.Node(id)
		if !n.Ignored {
			out = append(out, told{n.Role, n.Name})
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	for _, c := range top.Children {
		walk(c)
	}
	return out
}

// Only the title is the heading: unison leaves out what a heading holds, so
// the strip itself is passed over and each thing in it is announced.
func TestTheViewHeadAnnouncesItsTitleAndWhatIsBesideIt(t *testing.T) {
	var plain, full, grouped *kvitui.ViewHead
	var all, off *kvitui.Button
	pressed := 0
	screen, _ := session(t, func(ui *kvitui.UI) []unison.Paneler {
		ui.Locale = language.AmericanEnglish
		plain = kvitui.NewViewHead(ui, "Accounts")
		all = kvitui.NewButton(ui, "Select all")
		all.OnClick = func() { pressed++ }
		off = kvitui.NewButton(ui, "Export")
		off.SetEnabled(false)
		full = kvitui.NewViewHead(ui, "Transactions", all, off)
		full.Count, full.Counted, full.Subtitle = 250000, "transaction", "All history"
		grouped = kvitui.NewViewHead(ui, "Review", kvitui.NewButton(ui, "Update all"))
		grouped.Accessibility.Role = role.Group
		return []unison.Paneler{plain, full, grouped}
	})
	for _, c := range []struct {
		head *kvitui.ViewHead
		want []told
	}{
		{plain, []told{{role.Heading, "Accounts"}}},
		{full, []told{
			{role.Heading, "Transactions"}, {role.Label, "250,000 transactions"}, {role.Label, "All history"},
			{role.Button, "Select all"}, {role.Button, "Export"},
		}},
		{grouped, []told{{role.Heading, "Review"}, {role.Button, "Update all"}}},
	} {
		if got := toldIn(t, screen, c.head); !slices.Equal(got, c.want) {
			t.Errorf("the head %q holds %v, want %v", c.head.Title, got, c.want)
		}
	}
	for _, h := range []*kvitui.ViewHead{plain, full} {
		if n := screen.AccessibilityNodeFor(h); !n.Ignored || n.Name != "" {
			t.Errorf("the strip of %q is announced itself: %+v", h.Title, n)
		}
	}
	// A role the application sets is kept, under the title's name.
	if n := screen.AccessibilityNodeFor(grouped); n.Role != role.Group || n.Name != "Review" || n.Ignored {
		t.Errorf("the head made a group is %+v", n)
	}
	if n := screen.AccessibilityNodeFor(off); n == nil || !n.Disabled {
		t.Errorf("the disabled button's node: %+v", n)
	}
	n := screen.AccessibilityNodeFor(all)
	if n == nil || n.Disabled || !n.Focusable {
		t.Fatalf("the button's node: %+v", n)
	}
	screen.PerformAccessibilityAction(accessibility.ActionRequest{Node: n.ID, Action: accessibility.Press})
	screen.Sync()
	if pressed != 1 {
		t.Errorf("a screen reader's press made %d presses", pressed)
	}
}

func TestTheBreadcrumbLinksBackAndCutsTheMiddle(t *testing.T) {
	var short, long *kvitui.Breadcrumb
	var followed []string
	screen, ui := session(t, func(ui *kvitui.UI) []unison.Paneler {
		short = kvitui.NewBreadcrumb(ui, kvitui.Crumb{Label: "Projects", ID: "p"}, kvitui.Crumb{Label: "kvit-ui", ID: "u"})
		short.OnActivate = func(c kvitui.Crumb) { followed = append(followed, c.ID) }
		long = kvitui.NewBreadcrumb(ui,
			kvitui.Crumb{Label: "Projects", ID: "p"}, kvitui.Crumb{Label: "kvit", ID: "k"},
			kvitui.Crumb{Label: "Wave 1", ID: "w"}, kvitui.Crumb{Label: "Tokens", ID: "t"},
			kvitui.Crumb{Label: "Theme", ID: "h"})
		return []unison.Paneler{short, long}
	})
	var labels []string
	for _, c := range long.Shown() {
		labels = append(labels, c.Label)
	}
	if got := strings.Join(labels, " / "); got != "Projects / … / Tokens / Theme" {
		t.Errorf("the long trail shows %q", got)
	}
	screen.Do(func() {
		if h := short.FrameRect().Height; h != float32(ui.Interface.BreadcrumbHeight()) {
			t.Errorf("the breadcrumb is %.1f tall", h)
		}
	})
	// Crumb, chevron, crumb: the first is a link and the last is not.
	kids := short.Children()
	if len(kids) != 3 {
		t.Fatalf("a two-crumb trail has %d children", len(kids))
	}
	first, last := screen.AccessibilityNodeFor(kids[0]), screen.AccessibilityNodeFor(kids[2])
	if first == nil || first.Role != role.Link || last == nil || last.Role != role.Label {
		t.Fatalf("first crumb %+v, last crumb %+v", first, last)
	}
	if !screen.PerformAccessibilityAction(accessibility.ActionRequest{Node: first.ID, Action: accessibility.Press}) {
		t.Fatal("the first crumb did not take a press")
	}
	screen.Sync()
	if len(followed) != 1 || followed[0] != "p" {
		t.Errorf("following the first crumb reported %v", followed)
	}
	// The "…" stands for several places, and lists them when followed
	// (LAY-10).
	if n := screen.AccessibilityNodeFor(long.Children()[2]); n == nil || n.Role != role.Link || n.Name != "…" ||
		!strings.HasSuffix(n.Description, "places between") {
		t.Errorf("the elided crumb is %+v", n)
	}
	if n := screen.AccessibilityNodeFor(short); n == nil || n.Role != role.Group || n.Name != "Breadcrumb" {
		t.Errorf("the trail's node: %+v", n)
	}
}

func TestTheHeaderKeepsItsThreePlaces(t *testing.T) {
	var h *kvitui.Header
	var today *kvitui.Tab
	var settings *kvitui.IconButton
	screen, ui := session(t, func(ui *kvitui.UI) []unison.Paneler {
		today = kvitui.NewTab(ui, "Today")
		settings = kvitui.NewIconButton(ui, "settings", "Settings")
		h = kvitui.NewHeader(ui, "kvit", kvitui.Row(ui, kvitui.SizeSpace, today), settings)
		h.SetLayoutData(&unison.FlexLayoutData{HAlign: align.Fill, HGrab: true})
		return []unison.Paneler{h}
	})
	screen.Do(func() {
		m := ui.Interface
		box := h.FrameRect()
		if box.Height != float32(m.HeaderHeight()) {
			t.Errorf("the header is %.1f tall, want %d", box.Height, m.HeaderHeight())
		}
		in := func(p unison.Paneler) geom.Rect {
			return h.RectFromRoot(p.AsPanel().RectToRoot(p.AsPanel().ContentRect(true)))
		}
		margin := float32(m.ViewMargin())
		mark := h.Children()[0].FrameRect()
		if mark.X != margin {
			t.Errorf("the wordmark starts at %.1f, want the view margin %.1f", mark.X, margin)
		}
		if tab := in(today); tab.X < mark.Right()+float32(m.ColumnGap())-0.5 {
			t.Errorf("the navigation starts at %.1f, inside the wordmark's gap", tab.X)
		}
		if right := in(settings).Right(); right < box.Width-margin-0.5 || right > box.Width-margin+0.5 {
			t.Errorf("the actions end at %.1f, want %.1f", right, box.Width-margin)
		}
	})
}

// The header is a group whatever it was given, and the tabs in it, where it
// has any, sit in a tab list of their own.
func TestTheHeaderIsAGroupAndItsTabsAreATabList(t *testing.T) {
	var bare, buttons, tabs, own, hidden, set *kvitui.Header
	screen, _ := session(t, func(ui *kvitui.UI) []unison.Paneler {
		row := func(children ...unison.Paneler) *unison.Panel { return kvitui.Row(ui, kvitui.SizeSpace, children...) }
		bare = kvitui.NewHeader(ui, "Ledger", nil)
		buttons = kvitui.NewHeader(ui, "", row(kvitui.NewButton(ui, "Back"), kvitui.NewButton(ui, "Forward")))
		tabs = kvitui.NewHeader(ui, "", kvitui.FullWidth(row(row(kvitui.NewTab(ui, "Today"), kvitui.NewTab(ui, "Projects")))),
			kvitui.NewButton(ui, "Sync"))
		named := row(kvitui.NewTab(ui, "Today"))
		named.Accessibility.Role, named.Accessibility.Name = role.TabList, "Places"
		own = kvitui.NewHeader(ui, "", named)
		gone := kvitui.NewTab(ui, "Today")
		gone.Hidden = true
		hidden = kvitui.NewHeader(ui, "", row(gone))
		set = kvitui.NewHeader(ui, "", row(kvitui.NewTab(ui, "Today")))
		set.Accessibility.Role = role.TabList
		return []unison.Paneler{bare, buttons, tabs, own, hidden, set}
	})
	for _, c := range []struct {
		what   string
		header *kvitui.Header
		role   role.Enum
		want   []told
	}{
		{"no navigation", bare, role.Group, []told{{role.Label, "Ledger"}}},
		{"buttons", buttons, role.Group, []told{{role.Button, "Back"}, {role.Button, "Forward"}}},
		{"tabs", tabs, role.Group, []told{
			{role.TabList, "Navigation"}, {role.Tab, "Today"}, {role.Tab, "Projects"}, {role.Button, "Sync"},
		}},
		{"a tab list of the application's", own, role.Group, []told{{role.TabList, "Places"}, {role.Tab, "Today"}}},
		{"a hidden tab", hidden, role.Group, nil},
		{"tabs, and made a tab list", set, role.TabList, []told{{role.Tab, "Today"}}},
	} {
		if n := screen.AccessibilityNodeFor(c.header); n == nil || n.Role != c.role || n.Name != "Application header" {
			t.Errorf("the header with %s is %+v", c.what, n)
		}
		if got := toldIn(t, screen, c.header); !slices.Equal(got, c.want) {
			t.Errorf("the header with %s holds %v, want %v", c.what, got, c.want)
		}
	}
}

func TestASidebarItemSaysWhereItGoesAndHowMuchIsThere(t *testing.T) {
	var inbox, review *kvitui.SidebarItem
	var rail *kvitui.Sidebar
	pressed := 0
	screen, ui := session(t, func(ui *kvitui.UI) []unison.Paneler {
		ui.Locale = language.AmericanEnglish
		inbox = kvitui.NewSidebarItem(ui, "Inbox", "note")
		inbox.Selected, inbox.Count, inbox.Counted = true, 12, "message"
		inbox.OnClick = func() { pressed++ }
		review = kvitui.NewSidebarItem(ui, "Review", "question")
		review.Count = 214
		rail = kvitui.NewSidebar(ui, review)
		rail.Collapsed = true
		return []unison.Paneler{kvitui.NewSidebar(ui, inbox), rail}
	})
	n := screen.AccessibilityNodeFor(inbox)
	if n == nil || n.Role != role.ListItem || n.Name != "Inbox, 12 messages" || !n.Selected {
		t.Fatalf("the selected item's node: %+v", n)
	}
	screen.PerformAccessibilityAction(accessibility.ActionRequest{Node: n.ID, Action: accessibility.Press})
	screen.Sync()
	if pressed != 1 {
		t.Errorf("a screen reader's press made %d presses", pressed)
	}
	badgeOf := func(it *kvitui.SidebarItem) *kvitui.Badge { return it.Children()[0].Self.(*kvitui.Badge) }
	screen.Do(func() {
		m := ui.Interface
		if !review.Collapsed {
			t.Error("an item in a collapsed sidebar is not collapsed")
		}
		if w := rail.FrameRect().Width; w != float32(m.RailWidth()) {
			t.Errorf("the rail is %.1f wide, want %d", w, m.RailWidth())
		}
		if h := inbox.FrameRect().Height; h != float32(m.RowHeightSlim()) {
			t.Errorf("an item is %.1f tall, want %d", h, m.RowHeightSlim())
		}
		// The rail keeps its count behind unless asked to show it.
		if !badgeOf(inbox).Shows() || badgeOf(review).Shows() {
			t.Error("the badge shows in the rail, or not in the expanded sidebar")
		}
		review.CountInRail = true
		rail.MarkForLayoutRecursively()
		rail.ValidateLayout()
		if !badgeOf(review).Shows() || badgeOf(review).Text() != "99+" {
			t.Errorf("CountInRail shows %q", badgeOf(review).Text())
		}
	})
	if n := screen.AccessibilityNodeFor(rail); n == nil || n.Role != role.List || n.Name != "Navigation" {
		t.Errorf("the sidebar's node: %+v", n)
	}
}

// A sidebar's places sit under headings and hold places inside them: the
// folders of a notes app. The rows shown are the sidebar's children, a closed
// item's places are not among them, and the mark, the arrow keys and a screen
// reader open and close an item.
func TestASidebarGroupsItsPlacesAndOpensTheOnesThatHoldPlaces(t *testing.T) {
	var side *kvitui.Sidebar
	var all, work, clients, acme, home, trash *kvitui.SidebarItem
	var folders *kvitui.SidebarHeading
	chosen, toggled := "", 0
	place := func(ui *kvitui.UI, label, symbol string) *kvitui.SidebarItem {
		it := kvitui.NewSidebarItem(ui, label, symbol)
		it.OnClick = func() { chosen = label }
		return it
	}
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		all = place(ui, "All Notes", "note")
		all.Selected = true
		folders = kvitui.NewSidebarHeading(ui, "Folders")
		work, clients, acme, home = place(ui, "Work", "folder"), place(ui, "Clients", "folder"), place(ui, "Acme", "folder"), place(ui, "Home", "folder")
		clients.Add(acme)
		work.Add(clients)
		work.OnToggle = func(bool) { toggled++ }
		trash = place(ui, "Trash", "trash")
		side = kvitui.NewSidebar(ui, all, folders, work, home)
		side.AddFooter(trash)
		return side
	})
	screen, ui := s.Screen, s.UI
	rows := func() string {
		var names []string
		screen.Do(func() {
			side.MarkForLayoutRecursively()
			side.ValidateLayout()
			foot := side.Children()[2:] // after the bar and the places
			for _, c := range append(side.Rows(), foot...) {
				switch row := c.Self.(type) {
				case *kvitui.SidebarItem:
					names = append(names, row.Text)
				case *kvitui.SidebarHeading:
					names = append(names, "["+row.Text+"]")
				}
			}
		})
		return strings.Join(names, " ")
	}
	want := func(when, shown string) {
		t.Helper()
		screen.Sync()
		if got := rows(); got != shown {
			t.Errorf("%s: the rows are %q, want %q", when, got, shown)
		}
	}
	want("closed", "All Notes [Folders] Work Home Trash")
	if n := screen.AccessibilityNodeFor(side); n == nil || n.Role != role.Tree {
		t.Errorf("a sidebar whose places hold places: %+v", n)
	}
	if n := screen.AccessibilityNodeFor(folders); n == nil || n.Role != role.Heading || n.Name != "Folders" {
		t.Errorf("the heading's node: %+v", n)
	}
	n := screen.AccessibilityNodeFor(work)
	if n == nil || n.Role != role.Row || n.Level != 1 || !n.Expandable || n.Expanded {
		t.Fatalf("a closed folder's node: %+v", n)
	}

	// A press on the mark opens the item and goes nowhere; a press on its
	// words goes there and leaves it as it is.
	lines := drawn(s)
	g, _ := icons.Glyph("chevron-right")
	mark := lines[string(g)]
	if mark.Empty() || mark.X <= lines["Work"].Right() {
		t.Fatalf("expected the mark %v after Work %v", mark, lines["Work"])
	}
	screen.Click(screen.PanelPoint(work, mark.Center().Sub(rootRect(work).Point)))
	want("the mark pressed", "All Notes [Folders] Work Clients Home Trash")
	if chosen != "" || toggled != 1 {
		t.Errorf("a press on the mark chose %q and told OnToggle %d times", chosen, toggled)
	}
	name := drawn(s)["Clients"]
	screen.Click(screen.PanelPoint(clients, name.Center().Sub(rootRect(clients).Point)))
	want("a place pressed", "All Notes [Folders] Work Clients Home Trash")
	if chosen != "Clients" {
		t.Errorf("a press on a place chose %q", chosen)
	}

	// Right opens the item the keyboard is on, then steps into it; Left steps
	// out to the item a place is inside, then closes that.
	focused := func() string {
		name := ""
		screen.Do(func() {
			for _, it := range []*kvitui.SidebarItem{all, work, clients, acme, home, trash} {
				if it.Focused() {
					name = it.Text
				}
			}
		})
		return name
	}
	screen.KeyPress(unison.KeyRight, 0)
	want("Right on a closed item", "All Notes [Folders] Work Clients Acme Home Trash")
	screen.KeyPress(unison.KeyRight, 0)
	screen.Sync()
	if got := focused(); got != "Acme" {
		t.Errorf("Right on an open item put the keyboard on %q", got)
	}
	screen.Do(func() {
		m := ui.Interface
		if got, want := acme.Depth(), 2; got != want {
			t.Errorf("a place two items in is at depth %d", got)
		}
		if h := folders.FrameRect().Height; h != float32(m.RowHeightSlim()) {
			t.Errorf("the heading is %.1f tall, want %d", h, m.RowHeightSlim())
		}
		// The foot keeps its place under the rows that came.
		if bottom := trash.FrameRect().Bottom(); bottom != side.ContentRect(false).Bottom() {
			t.Errorf("the foot's item ends at %.1f, the sidebar at %.1f", bottom, side.ContentRect(false).Bottom())
		}
	})
	screen.KeyPress(unison.KeyLeft, 0)
	screen.Sync()
	if got := focused(); got != "Clients" {
		t.Errorf("Left on a place put the keyboard on %q", got)
	}
	screen.KeyPress(unison.KeyLeft, 0)
	want("Left on an open item", "All Notes [Folders] Work Clients Home Trash")
	if got := focused(); got != "Clients" {
		t.Errorf("an item that closed lost the keyboard to %q", got)
	}
	screen.KeyPress(unison.KeyDown, 0)
	screen.Sync()
	if got := focused(); got != "Home" {
		t.Errorf("Down from the last place inside went to %q", got)
	}

	// A screen reader closes an item, and the keyboard inside it moves out.
	screen.Do(func() { clients.SetExpanded(true) })
	screen.Sync()
	screen.Do(func() { acme.Focus() })
	screen.Sync()
	n = screen.AccessibilityNodeFor(work)
	screen.PerformAccessibilityAction(accessibility.ActionRequest{Node: n.ID, Action: accessibility.Collapse})
	want("a screen reader's collapse", "All Notes [Folders] Work Home Trash")
	if got := focused(); got != "Work" {
		t.Errorf("the keyboard inside an item that closed went to %q", got)
	}

	// The rail is the top level alone, without the headings.
	screen.Do(func() { work.SetExpanded(true); side.Collapsed = true })
	want("the rail", "All Notes Work Home Trash")
	screen.Do(func() { side.Collapsed = false })
	want("the sidebar again", "All Notes [Folders] Work Clients Acme Home Trash")
}

// A sidebar with more places than fit scrolls them above its foot, which
// stays where it is, and brings the place the keyboard reaches into view.
func TestASidebarScrollsItsPlacesAboveItsFoot(t *testing.T) {
	var side *kvitui.Sidebar
	var places []*kvitui.SidebarItem
	var trash *kvitui.SidebarItem
	screen, ui := session(t, func(ui *kvitui.UI) []unison.Paneler {
		ui.Theme.SetReducedMotion(true)
		var rows []unison.Paneler
		for i := range 20 {
			it := kvitui.NewSidebarItem(ui, "Folder "+strconv.Itoa(i+1), "folder")
			places = append(places, it)
			rows = append(rows, it)
		}
		places[0].Selected = true
		side = kvitui.NewSidebar(ui, rows...)
		trash = kvitui.NewSidebarItem(ui, "Trash", "trash")
		side.AddFooter(trash)
		return []unison.Paneler{kvitui.Height(ui, kvitui.Px(240), side)}
	})
	row := float32(ui.Interface.RowHeightSlim())
	// inView reports whether a place is wholly in sight, above the foot.
	inView := func(it *kvitui.SidebarItem) bool {
		var in bool
		screen.Do(func() {
			box, foot := rootRect(it), rootRect(trash)
			in = box.Y >= rootRect(side).Y && box.Bottom() <= foot.Y
		})
		return in
	}
	check := func(when string, position float32, first, last int) {
		t.Helper()
		screen.Sync()
		screen.Do(func() {
			if got := side.Position(); got != position {
				t.Errorf("%s: scrolled to %.1f, want %.1f", when, got, position)
			}
			if bottom := trash.FrameRect().Bottom(); bottom != side.ContentRect(false).Bottom() || side.FrameRect().Height != float32(ui.Interface.Px(240)) {
				t.Errorf("%s: the foot's item ends at %.1f in a sidebar %.1f tall", when, bottom, side.FrameRect().Height)
			}
		})
		for i, it := range places {
			if got, want := inView(it), i >= first && i <= last; got != want {
				t.Errorf("%s: place %d in view is %v, want %v", when, i+1, got, want)
			}
		}
	}
	// 240 less the foot's row leaves room for seven rows.
	check("at first", 0, 0, 6)
	bar := func() *unison.Panel { return side.Children()[0] }
	screen.Do(func() {
		if bar().Hidden {
			t.Error("there is no bar while places are out of sight")
		}
	})
	screen.Wheel(screen.PanelCenter(places[2]), geom.NewPoint(0, -1), 0)
	screen.Sync()
	var turned float32
	screen.Do(func() { turned = side.Position() })
	if turned <= 0 || turned > 20*row {
		t.Errorf("a notch of the wheel scrolled to %.1f", turned)
	}
	// End goes to the last item, which is the foot's; Up from it reaches the
	// last place, scrolled into view.
	screen.Do(func() { side.ScrollTo(0); places[0].Focus() })
	screen.Sync()
	screen.KeyPress(unison.KeyEnd, 0)
	screen.KeyPress(unison.KeyUp, 0)
	check("the keyboard on the last place", 20*row-7*row, 13, 19)
	screen.KeyPress(unison.KeyHome, 0)
	check("the keyboard on the first place", 0, 0, 6)
	// A sidebar whose places fit has no bar and does not scroll.
	screen.Do(func() {
		for _, it := range places[3:] {
			it.Hidden = true
		}
		side.MarkForLayoutRecursively()
		side.ValidateLayout()
		if !bar().Hidden || side.Position() != 0 {
			t.Errorf("three places that fit: the bar is hidden %v, scrolled to %.1f", bar().Hidden, side.Position())
		}
	})
}

func TestARegionScrollsBesideItsBarAndAnswersTheWheelAndKeys(t *testing.T) {
	var region *kvitui.Region
	var first, last *kvitui.ListRow
	var rows []*kvitui.SlimRow
	screen, ui := session(t, func(ui *kvitui.UI) []unison.Paneler {
		// The wheel eases in over a few frames; with motion reduced it
		// arrives at once, which is what a test can measure.
		ui.Theme.SetReducedMotion(true)
		first = kvitui.NewListRow(ui, kvitui.NewLabel(ui, "First"))
		first.Interactive = true
		last = kvitui.NewListRow(ui, kvitui.NewLabel(ui, "Last"))
		last.Interactive = true
		parts := []unison.Paneler{first}
		for i := range 12 {
			r := kvitui.NewSlimRow(ui, "Row "+strconv.Itoa(i+1))
			rows = append(rows, r)
			parts = append(parts, r)
		}
		parts = append(parts, last)
		region = kvitui.NewRegion(ui, kvitui.Column(ui, kvitui.Px(0), parts...))
		region.SetLayoutData(&unison.FlexLayoutData{SizeHint: geom.NewSize(480, 140)})
		return []unison.Paneler{region}
	})
	m := ui.Interface
	screen.Do(func() {
		if !region.Scrolls() {
			t.Fatal("fourteen rows in 140 px do not scroll")
		}
		// The bar has a strip of its own at the right, and the rows stop at
		// the padding before it.
		box := region.FrameRect()
		bar := region.Children()[1].FrameRect()
		if bar.X != box.Width-float32(m.SpaceWide()) || bar.Width != float32(m.SpaceWide()) {
			t.Errorf("the bar's strip is %v in a region %.1f wide", bar, box.Width)
		}
		want := box.Width - float32(m.SpaceWide()) - 2*float32(m.ViewMargin())
		if w := rows[0].FrameRect().Width; w != want {
			t.Errorf("a row is %.1f wide, want %.1f", w, want)
		}
	})
	position := func() (y float32) {
		screen.Do(func() { _, y = region.Position() })
		return y
	}
	// One notch travels the desktop's lines per notch, of a slim row each.
	screen.Wheel(screen.PanelCenter(region), geom.NewPoint(0, -1), 0)
	screen.Sync()
	if y, want := position(), float32(platform.WheelScrollLines()*m.RowHeightSlim()); y != want {
		t.Errorf("a notch scrolled %.1f, want %.1f", y, want)
	}
	// Keys nothing inside wanted scroll the region.
	screen.Do(func() { region.ScrollTo(0) })
	screen.Click(screen.PanelCenter(first))
	screen.KeyPress(unison.KeyEnd, 0)
	var end float32
	screen.Do(func() { end = region.Children()[1].Self.(*unison.ScrollBar).MaxValue() })
	if y := position(); y != end || end <= 0 {
		t.Errorf("End scrolled to %.1f, want the bottom, %.1f", y, end)
	}
	screen.KeyPress(unison.KeyHome, 0)
	if y := position(); y != 0 {
		t.Errorf("Home scrolled to %.1f", y)
	}
	// Tab to the last row, below the fold, brings it into view.
	screen.KeyPress(unison.KeyTab, 0)
	screen.Do(func() {
		if !last.Focused() {
			t.Fatal("Tab did not reach the last row")
		}
		_, y := region.Position()
		box := region.RectFromRoot(last.RectToRoot(last.ContentRect(true)))
		if box.Bottom() > region.FrameRect().Height {
			t.Errorf("the focused row ends at %.1f, below the region (scrolled to %.1f)", box.Bottom(), y)
		}
	})
}

// heldWithin is a layout that gives its one child a height, held between the
// least and the largest height the child reports at the width there is.
type heldWithin struct{ height float32 }

func (heldWithin) LayoutSizes(*unison.Panel, geom.Size) (minSize, prefSize, maxSize geom.Size) {
	size := geom.NewSize(300, 600)
	return size, size, size
}

func (l heldWithin) PerformLayout(target *unison.Panel) {
	r, c := target.ContentRect(false), target.Children()[0]
	least, _, most := c.Sizes(geom.NewSize(r.Width, 0))
	c.SetFrameRect(geom.NewRect(r.X, r.Y, r.Width, max(least.Height, min(most.Height, l.height))))
}

// cardRegion is a region set as one holding a card is, around a card of
// buttons, in a panel 300 px wide that gives the region the height the
// function sets.
type cardRegion struct {
	*kvitui.Region
	card    *kvitui.Card
	buttons []*kvitui.Button
	host    *unison.Panel
}

func newCardRegion(ui *kvitui.UI, buttons int) *cardRegion {
	c := &cardRegion{host: unison.NewPanel()}
	words := kvitui.NewLabel(ui, "A bank statement for March is already here. Which of the two should the ledger keep?")
	words.Wrap = true
	parts := []unison.Paneler{words}
	for i := range buttons {
		b := kvitui.NewButton(ui, "Answer "+strconv.Itoa(i+1))
		c.buttons = append(c.buttons, b)
		parts = append(parts, b)
	}
	c.card = kvitui.NewCard(ui, kvitui.Column(ui, kvitui.SizeSpace, parts...))
	c.Region = kvitui.NewRegion(ui, c.card)
	c.Padding, c.BarOverContent, c.FitContent, c.LeastHeight = kvitui.Px(0), true, true, kvitui.Px(96)
	c.host.SetLayout(heldWithin{unison.DefaultMaxSize})
	c.host.AddChild(c.Region)
	return c
}

// give lays the region out in a height, within the limits it reports. Call it
// on the interface's thread.
func (c *cardRegion) give(height float32) {
	c.host.SetLayout(heldWithin{height})
	c.host.MarkForLayoutRecursively()
	c.host.ValidateLayout()
}

// bar is the region's vertical bar, the first of its children while it lies
// over the content.
func (c *cardRegion) bar(t *testing.T) *unison.ScrollBar {
	t.Helper()
	// Not fatal: that would end the interface's thread, where this is called.
	b, ok := c.Region.Children()[0].Self.(*unison.ScrollBar)
	if !ok {
		t.Error("the bar is not in front of the content")
		return unison.NewScrollBar(false)
	}
	return b
}

// A region whose bar lies over its content gives the content the same width
// whether or not it scrolls, in every look and at every interface size. The
// bar is at the content's right edge while it scrolls and gone while it does
// not, so a press there reaches the content. Without the option the content
// gives up the bar's strip as it starts to scroll.
func TestARegionWithItsBarOverTheContentKeepsTheContentsWidth(t *testing.T) {
	for _, look := range threeLooks {
		t.Run(look.String(), func(t *testing.T) {
			var c *cardRegion
			s := uitest.Open(t, uitest.Options{Look: look}, func(ui *kvitui.UI) unison.Paneler {
				ui.Theme.SetReducedMotion(true)
				c = newCardRegion(ui, 8)
				return kvitui.Left(c.host)
			})
			strips := map[kvitui.Look]int{kvitui.LookKvit: 10, kvitui.LookWindows: 12, kvitui.LookMac: 15}
			for _, size := range []int{tokens.DefaultInterfaceSize, 20} {
				s.SetInterfaceSize(size)
				s.Do(func() {
					strip := float32(s.UI.Interface.Px(strips[look]))
					c.give(unison.DefaultMaxSize)
					full := c.FrameRect().Height
					if bar := c.bar(t); c.Scrolls() || !bar.Hidden {
						t.Errorf("at %d px, with room for all of it, it scrolls is %v and the bar is hidden %v", size, c.Scrolls(), bar.Hidden)
					}
					if w := c.card.FrameRect(); w.Width != 300 || w.Height != full {
						t.Errorf("at %d px the card is %v in a region 300 by %.1f", size, w, full)
					}
					c.give(full - 40)
					if w := c.card.FrameRect(); w.Width != 300 || w.Height != full {
						t.Errorf("at %d px the card is %v once it scrolls, and was 300 by %.1f", size, w, full)
					}
					bar := c.bar(t)
					if want := geom.NewRect(300-strip, 0, strip, full-40); !c.Scrolls() || bar.Hidden || bar.FrameRect() != want {
						t.Errorf("at %d px, 40 px short, it scrolls is %v; the bar is hidden %v at %v, want %v", size, c.Scrolls(), bar.Hidden, bar.FrameRect(), want)
					}
					// The other option gives the bar a strip as soon as the
					// content scrolls, unless both are set.
					c.StripWhenScrolling = true
					c.give(full - 40)
					if w := c.card.FrameRect().Width; w != 300 {
						t.Errorf("at %d px, with both options, the card is %.1f wide", size, w)
					}
					c.BarOverContent = false
					c.give(full - 40)
					if w := c.card.FrameRect().Width; w != 300-strip {
						t.Errorf("at %d px, with the bar beside it, the card is %.1f wide, want %.1f", size, w, 300-strip)
					}
					c.give(unison.DefaultMaxSize)
					if b := c.Children()[1].Self.(*unison.ScrollBar); b.Hidden {
						t.Errorf("at %d px the bar is still hidden in a strip of its own", size)
					}
					c.BarOverContent, c.StripWhenScrolling = true, false
				})
			}
		})
	}
}

// A region that scrolls sideways keeps its strips whatever BarOverContent
// says, and is as tall as its content and the strip under it.
func TestARegionThatScrollsSidewaysKeepsItsStrips(t *testing.T) {
	var region *kvitui.Region
	var host *unison.Panel
	screen, ui := session(t, func(ui *kvitui.UI) []unison.Paneler {
		region = kvitui.NewRegion(ui, kvitui.Sized(ui, kvitui.Px(500), kvitui.Px(120), unison.NewPanel()))
		region.Padding, region.Horizontal = kvitui.Px(0), true
		region.BarOverContent, region.FitContent, region.LeastHeight = true, true, kvitui.Px(96)
		host = unison.NewPanel()
		host.SetLayout(heldWithin{5000})
		host.AddChild(region)
		return []unison.Paneler{host}
	})
	strip := float32(ui.Interface.SpaceWide())
	screen.Do(func() {
		if h := region.FrameRect().Height; h != 120+strip {
			t.Errorf("the region is %.1f high around content 120 high and a strip of %.1f", h, strip)
		}
		host.SetLayout(heldWithin{1})
		host.MarkForLayoutRecursively()
		host.ValidateLayout()
		if h := region.FrameRect().Height; h != 96 {
			t.Errorf("squeezed, the region is %.1f high, want its least height, 96", h)
		}
		vertical, across := region.Children()[1].FrameRect(), region.Children()[2].FrameRect()
		if want := geom.NewRect(300-strip, 0, strip, 96-strip); vertical != want {
			t.Errorf("the vertical bar is at %v, want %v", vertical, want)
		}
		if want := geom.NewRect(0, 96-strip, 300-strip, strip); across != want {
			t.Errorf("the horizontal bar is at %v, want %v", across, want)
		}
	})
}

// With FitContent and LeastHeight a layout that reads a panel's limits
// neither stretches the region past its content nor squeezes it under its
// least height, which is the content's own when that is less. Both follow the
// interface size, and with neither set a region has no limits.
func TestARegionIsHeldBetweenItsLeastHeightAndItsContents(t *testing.T) {
	var long, short *cardRegion
	screen, ui := session(t, func(ui *kvitui.UI) []unison.Paneler {
		long, short = newCardRegion(ui, 8), newCardRegion(ui, 0)
		return []unison.Paneler{long.host, short.host}
	})
	for _, size := range []int{tokens.DefaultInterfaceSize, 20} {
		screen.Do(func() {
			ui.Interface.SetFontSize(size)
			least := float32(ui.Interface.Px(96))
			for _, c := range []struct {
				name        string
				region      *cardRegion
				least, most float32
			}{
				{"a tall card", long, least, height(long.card)},
				{"a card shorter than the least height", short, height(short.card), height(short.card)},
			} {
				c.region.give(5000)
				if h := c.region.FrameRect().Height; h != c.most {
					t.Errorf("at %d px, %s given 5000 px is %.1f high, want its content's %.1f", size, c.name, h, c.most)
				}
				c.region.give(1)
				if h := c.region.FrameRect().Height; h != c.least {
					t.Errorf("at %d px, %s given 1 px is %.1f high, want %.1f", size, c.name, h, c.least)
				}
			}
			if height(short.card) >= least || height(long.card) <= least {
				t.Errorf("the cards are %.1f and %.1f high, want one on each side of %.1f", height(short.card), height(long.card), least)
			}
		})
	}
	screen.Do(func() {
		long.FitContent, long.LeastHeight = false, nil
		if least, _, most := long.Sizes(geom.NewSize(300, 0)); least.Height != 0 || most.Height != unison.DefaultMaxSize {
			t.Errorf("with neither set the region reports from %.1f to %.1f", least.Height, most.Height)
		}
	})
}

// height is the height a panel asks for at 300 px wide.
func height(p unison.Paneler) float32 {
	_, pref, _ := p.AsPanel().Sizes(geom.NewSize(300, 0))
	return pref.Height
}

// The bar over the content takes the pointer: its handle is dragged, and the
// wheel turned over it scrolls. It leaves the card's outline in sight under
// it, and Tab brings the last button into view.
func TestABarOverTheContentIsWorkedWithThePointer(t *testing.T) {
	var c *cardRegion
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		ui.Theme.SetReducedMotion(true)
		c = newCardRegion(ui, 8)
		c.host.SetLayout(heldWithin{150})
		return kvitui.Left(c.host)
	})
	at := func() (y float32) { s.Do(func() { _, y = c.Position() }); return y }
	bar := c.bar(t)
	s.Screen.MouseDown(s.Screen.PanelPoint(bar, geom.NewPoint(5, 10)), unison.ButtonLeft, 0)
	s.Screen.MouseMove(s.Screen.PanelPoint(bar, geom.NewPoint(5, 40)), 0)
	s.Screen.MouseUp(s.Screen.PanelPoint(bar, geom.NewPoint(5, 40)), unison.ButtonLeft, 0)
	s.Sync()
	if y := at(); y <= 0 {
		t.Errorf("dragging the handle down left the view at %.1f", y)
	}
	s.Do(func() { c.ScrollTo(0) })
	s.Screen.Wheel(s.Screen.PanelPoint(bar, geom.NewPoint(5, 100)), geom.NewPoint(0, -1), 0)
	s.Sync()
	if y, want := at(), float32(platform.WheelScrollLines()*s.UI.Interface.RowHeightSlim()); y != want {
		t.Errorf("a notch of the wheel over the bar scrolled %.1f, want %.1f", y, want)
	}
	var edge palette.Color
	s.Do(func() { edge = s.UI.Theme.Tokens().Border })
	if got := colourAt(s, bar, 9, 100); !sameColour(got, edge) {
		t.Errorf("the card's edge under the bar is %s, want its outline, %s", got, edge)
	}
	last := c.buttons[len(c.buttons)-1]
	s.Do(func() {
		c.ScrollTo(0)
		c.buttons[0].RequestFocus()
	})
	for range len(c.buttons) - 1 {
		s.Screen.KeyPress(unison.KeyTab, 0)
	}
	s.Sync()
	s.Do(func() {
		if !last.Focused() {
			t.Error("Tab did not reach the last button")
		}
		box := c.RectFromRoot(rootRect(last))
		if box.Y < 0 || box.Bottom() > c.FrameRect().Height {
			t.Errorf("the last button is from %.1f to %.1f in a region %.1f high", box.Y, box.Bottom(), c.FrameRect().Height)
		}
	})
}

// framedOnly is a layout that places its one child over its whole content
// box and never asks the child its size, as many of the apps' own screens
// place their panels.
type framedOnly struct{ size geom.Size }

func (l framedOnly) LayoutSizes(*unison.Panel, geom.Size) (minSize, prefSize, maxSize geom.Size) {
	return l.size, l.size, l.size
}

func (framedOnly) PerformLayout(target *unison.Panel) {
	target.Children()[0].SetFrameRect(target.ContentRect(false))
}

// A region set to scroll sideways does so even when its parent places it
// without asking its size: content asking for 1000 px in a region 500 px
// wide is laid out 1000 px wide, the horizontal bar's range covers the part
// out of view, and a sideways turn of the wheel moves the view. Turned off
// after the first layout, the setting takes effect at the next one.
func TestARegionPlacedWithoutBeingMeasuredScrollsSideways(t *testing.T) {
	var region *kvitui.Region
	var content, host *unison.Panel
	screen, ui := session(t, func(ui *kvitui.UI) []unison.Paneler {
		ui.Theme.SetReducedMotion(true)
		content = unison.NewPanel()
		content.SetSizer(func(geom.Size) (minSize, prefSize, maxSize geom.Size) {
			return geom.NewSize(0, 100), geom.NewSize(1000, 100),
				geom.NewSize(unison.DefaultMaxSize, unison.DefaultMaxSize)
		})
		region = kvitui.NewRegion(ui, content)
		region.Padding, region.Horizontal = kvitui.Px(0), true
		host = unison.NewPanel()
		host.SetLayout(framedOnly{geom.NewSize(500, 200)})
		host.AddChild(region)
		return []unison.Paneler{host}
	})
	view := 500 - float32(ui.Interface.SpaceWide())
	hbar := func() (b *unison.ScrollBar) {
		screen.Do(func() { b = region.Children()[2].Self.(*unison.ScrollBar) })
		return b
	}()
	screen.Do(func() {
		if w := region.FrameRect().Width; w != 500 {
			t.Fatalf("the region is %.1f wide, want 500", w)
		}
		if w := content.FrameRect().Width; w != 1000 {
			t.Errorf("the content is laid out %.1f wide, want the 1000 it asks for", w)
		}
		if hbar.Hidden {
			t.Error("the horizontal bar is hidden")
		}
		if hidden := hbar.Max() - hbar.Extent(); hidden != 1000-view {
			t.Errorf("the horizontal bar's range leaves %.1f out of view, want %.1f", hidden, 1000-view)
		}
	})
	screen.Wheel(screen.PanelCenter(region), geom.NewPoint(-1, 0), 0)
	screen.Sync()
	var x float32
	screen.Do(func() { x, _ = region.Position() })
	if want := min(1000-view, float32(platform.WheelScrollLines()*ui.Interface.RowHeightSlim())); x != want {
		t.Errorf("a sideways notch scrolled %.1f, want %.1f", x, want)
	}
	screen.Do(func() {
		region.Horizontal = false
		region.MarkForLayoutRecursively()
		host.ValidateLayout()
		if w := content.FrameRect().Width; w != view {
			t.Errorf("with Horizontal off, the content is %.1f wide, want the view's %.1f", w, view)
		}
		if !hbar.Hidden {
			t.Error("with Horizontal off, the horizontal bar shows")
		}
	})
}

// lastWidth is content that, asked for its size with no width, answers with
// the width it last had and the height it has at a usual one, as an editor's
// document does: 20 px for every 1000 px of its width or part of them.
type lastWidth struct{ p *unison.Panel }

func (l lastWidth) LayoutSizes(_ *unison.Panel, hint geom.Size) (minSize, prefSize, maxSize geom.Size) {
	at, w := hint.Width, hint.Width
	if at <= 0 {
		at, w = 280, l.p.FrameRect().Width
	}
	h := float32(int((1000+at-1)/at)) * 20
	return geom.NewSize(0, h), geom.NewSize(w, h), geom.NewSize(unison.DefaultMaxSize, h)
}

func (l lastWidth) PerformLayout(*unison.Panel) {}

// regionContents are contents whose size asked with no width has a height
// that they do not have at the width in the same answer.
var regionContents = map[string]func(ui *kvitui.UI) *unison.Panel{
	"a row of a fixed width over wrapped words": func(ui *kvitui.UI) *unison.Panel {
		words := kvitui.NewLabel(ui, "The March statement is already here, and the one you dropped has two more transactions. Which of the two should the ledger keep?")
		words.Wrap = true
		return kvitui.Stack(ui, kvitui.Px(8), kvitui.Width(ui, kvitui.Px(300), kvitui.NewLabel(ui, "Statements")), words)
	},
	"content that answers its last width": func(*kvitui.UI) *unison.Panel {
		p := unison.NewPanel()
		p.SetLayout(lastWidth{p})
		return p
	},
}

// heightAt is the height a panel asks for at a width.
func heightAt(p unison.Paneler, width float32) float32 {
	_, pref, _ := p.AsPanel().Sizes(geom.NewSize(width, 0))
	return pref.Height
}

// A region reports the height its content has at the width the region gives
// it, and lays the content out at that height: with the bar over the content,
// with a strip only while it scrolls, and with a strip and padding.
func TestARegionMeasuresItsContentAtTheWidthItHas(t *testing.T) {
	for name, build := range regionContents {
		for way, set := range map[string]func(r *kvitui.Region){
			"bar over the content":   func(r *kvitui.Region) { r.Padding, r.BarOverContent = kvitui.Px(0), true },
			"strip when it scrolls":  func(r *kvitui.Region) { r.Padding, r.StripWhenScrolling = kvitui.Px(0), true },
			"strip and view margins": func(*kvitui.Region) {},
		} {
			t.Run(name+", "+way, func(t *testing.T) {
				var region *kvitui.Region
				var content *unison.Panel
				screen, ui := session(t, func(ui *kvitui.UI) []unison.Paneler {
					content = build(ui)
					region = kvitui.NewRegion(ui, content)
					region.FitContent = true
					set(region)
					return []unison.Paneler{region}
				})
				screen.Do(func() {
					var beside, around float32
					if !region.BarOverContent && !region.StripWhenScrolling {
						beside, around = float32(ui.Interface.SpaceWide()), 2*float32(ui.Interface.ViewMargin())
					}
					for _, inside := range []float32{300, 300, 400, 400, 300} {
						_, pref, most := region.Sizes(geom.NewSize(inside+beside+around, 0))
						want := heightAt(content, inside)
						if pref.Height != want+around || most.Height != want+around {
							t.Errorf("around content %v wide, the region asks for %v and at most %v, and needs %v",
								inside, pref.Height, most.Height, want+around)
						}
						region.SetFrameRect(geom.NewRect(0, 0, inside+beside+around, pref.Height))
						region.ValidateLayout()
						if box := content.FrameRect(); box.Width != inside || box.Height != want || region.Scrolls() {
							t.Errorf("the content is %v, want %v by %v, and the region scrolls is %v",
								box.Size, inside, want, region.Scrolls())
						}
						// Any shorter and there is something to scroll.
						region.SetFrameRect(geom.NewRect(0, 0, inside+beside+around, pref.Height-10))
						region.ValidateLayout()
						if !region.Scrolls() {
							t.Errorf("around content %v wide, a region 10 px short of %v does not scroll", inside, pref.Height)
						}
					}
				})
			})
		}
	}
}

// A region that scrolls sideways measures its content at the width it gives
// it, the content's own or the view's where that is wider, and says the
// height of that.
func TestARegionThatScrollsSidewaysMeasuresItsContentAtItsOwnWidth(t *testing.T) {
	for name, build := range regionContents {
		t.Run(name, func(t *testing.T) {
			var region *kvitui.Region
			var content *unison.Panel
			screen, ui := session(t, func(ui *kvitui.UI) []unison.Paneler {
				content = build(ui)
				region = kvitui.NewRegion(ui, content)
				region.Padding, region.Horizontal, region.FitContent = kvitui.Px(0), true, true
				return []unison.Paneler{region}
			})
			screen.Do(func() {
				strip := float32(ui.Interface.SpaceWide())
				// The content's own width, then the view's, which is wider.
				// Content that answers its last width has the widest it was
				// given from then on.
				content.SetFrameRect(geom.NewRect(0, 0, 300, 0))
				for _, c := range []struct{ view, across float32 }{{200, 300}, {200, 300}, {400, 400}} {
					_, pref, _ := region.Sizes(geom.NewSize(c.view+strip, 0))
					want := heightAt(content, c.across)
					if pref != geom.NewSize(c.view+strip, want+strip) {
						t.Errorf("in a view %v wide, the region asks for %v, want %v by %v", c.view, pref, c.view+strip, want+strip)
					}
					region.SetFrameRect(geom.NewRect(0, 0, c.view+strip, pref.Height))
					region.MarkForLayoutRecursively()
					region.ValidateLayout()
					if box := content.FrameRect(); box.Width != c.across || box.Height != want || region.Scrolls() {
						t.Errorf("in a view %v wide the content is %v, want %v by %v, and the region scrolls is %v",
							c.view, box.Size, c.across, want, region.Scrolls())
					}
				}
			})
		})
	}
}

// A region asked for its size with no width answers with its content's own
// width and the height at that width, so a column the content's width gives
// the region the height it needs. Neither the content's layout data nor its
// being hidden changes the room it gets.
func TestARegionAskedWithNoWidthAnswersTheHeightAtTheWidthItAnswers(t *testing.T) {
	var region *kvitui.Region
	var content, column *unison.Panel
	screen, _ := session(t, func(ui *kvitui.UI) []unison.Paneler {
		content = regionContents["a row of a fixed width over wrapped words"](ui)
		content.SetLayoutData(kvitui.StackData{Own: true, End: true, Left: kvitui.Px(20)})
		region = kvitui.NewRegion(ui, content)
		region.Padding, region.BarOverContent = kvitui.Px(0), true
		column = kvitui.Column(ui, kvitui.Px(0), region)
		return []unison.Paneler{column}
	})
	screen.Do(func() {
		for _, hidden := range []bool{false, true} {
			content.Hidden = hidden
			want := geom.NewSize(300, heightAt(content, 300))
			if _, pref, _ := region.Sizes(geom.Size{}); pref != want {
				t.Errorf("hidden %v: asked with no width, the region asks for %v, want %v", hidden, pref, want)
			}
			laid(column, 300, 500)
			if got := region.FrameRect().Size; got != want {
				t.Errorf("hidden %v: in a column 300 px wide the region is %v, want %v", hidden, got, want)
			}
			if got := content.FrameRect(); got != (geom.Rect{Size: want}) {
				t.Errorf("hidden %v: the content is at %v, want the region's whole box, %v", hidden, got, want)
			}
		}
	})
}

func TestAStatusBarKeepsWhatDoesNotFitBehindACount(t *testing.T) {
	groups := []kvitui.StatusGroup{
		{Label: "Waiting on you", Facts: []kvitui.StatusFact{{Text: "3 reviews", Symbol: "question"}, {Text: "1 conflict", Symbol: "warning"}}},
		{Label: "Running", Facts: []kvitui.StatusFact{{Text: "2 agents", Symbol: "robot"}}},
	}
	var wide, narrow, plain *kvitui.StatusBar
	var pressed [][2]int
	screen, ui := session(t, func(ui *kvitui.UI) []unison.Paneler {
		wide = kvitui.NewStatusBar(ui)
		wide.Activity, wide.Groups = "Indexing 4 of 26 working copies", groups
		wide.OnFact = func(g, f int) { pressed = append(pressed, [2]int{g, f}) }
		narrow = kvitui.NewStatusBar(ui)
		narrow.Activity, narrow.Groups = "Indexing", groups
		plain = kvitui.NewStatusBar(ui)
		plain.Facts = []string{"1,284 notes", "last synced 14:02"}
		return []unison.Paneler{
			kvitui.Column(ui, kvitui.SizeSpace, kvitui.Width(ui, kvitui.Px(700), wide),
				kvitui.Width(ui, kvitui.Px(420), narrow), kvitui.Width(ui, kvitui.Px(320), plain)),
		}
	})
	var overflow *kvitui.Link
	screen.Do(func() {
		if wide.Shown() != 2 || narrow.Shown() != 1 {
			t.Errorf("the wide bar shows %d groups and the narrow one %d", wide.Shown(), narrow.Shown())
		}
		if h := plain.FrameRect().Height; h != float32(ui.Interface.StatusBarHeight()) {
			t.Errorf("a bar of plain facts is %.1f tall, want %d", h, ui.Interface.StatusBarHeight())
		}
		for _, c := range narrow.Children() {
			if l, ok := c.Self.(*kvitui.Link); ok && l.Symbol == "more" {
				overflow = l
			}
		}
	})
	if overflow == nil {
		t.Fatal("the narrow bar has no overflow link")
	}
	if n := screen.AccessibilityNodeFor(overflow); n == nil || n.Name != "1 more" || n.Description != "Running" {
		t.Errorf("the overflow link's node: %+v", n)
	}
	// The dot between plain facts only separates them, and a screen reader,
	// which reads each fact as a label of its own, does not hear it.
	var heard []string
	screen.Do(func() {
		for _, c := range plain.Children() {
			if n := screen.AccessibilityNodeFor(c); n != nil && !n.Ignored && n.Name != "" {
				heard = append(heard, n.Name)
			}
		}
	})
	if !slices.Equal(heard, plain.Facts) {
		t.Errorf("a screen reader hears the plain bar as %q, want its facts %q", heard, plain.Facts)
	}
	// A fact on the bar is a link that reports which fact it is.
	var conflict *kvitui.Link
	screen.Do(func() {
		var find func(p *unison.Panel)
		find = func(p *unison.Panel) {
			for _, c := range p.Children() {
				if l, ok := c.Self.(*kvitui.Link); ok && l.Text == "1 conflict" {
					conflict = l
				}
				find(c)
			}
		}
		find(wide.AsPanel())
	})
	if conflict == nil {
		t.Fatal("the wide bar has no link for the conflict")
	}
	screen.Click(screen.PanelCenter(conflict))
	if len(pressed) != 1 || pressed[0] != [2]int{0, 1} {
		t.Errorf("pressing the conflict reported %v", pressed)
	}
}

func TestTheWindowCollapsesItsSidebarAndOpensTheRailOverTheBody(t *testing.T) {
	ui, err := kvitui.New(kvitui.Options{IgnoreDesktop: true, Fonts: sharedFonts(t)})
	if err != nil {
		t.Fatal(err)
	}
	ui.Theme.SetReducedMotion(true) // the sidebar's width then changes at once
	var w *kvitui.Window
	var side *kvitui.Sidebar
	var body *kvitui.Region
	screen, err := unison.StartHeadless(unison.HeadlessConfig{Width: 1600, Height: 1000},
		unison.StartupFinishedCallback(func() {
			if w, err = kvitui.NewWindow(ui, "shell"); err != nil {
				t.Error(err)
				return
			}
			side = kvitui.NewSidebar(ui, kvitui.NewSidebarItem(ui, "Everyday", "wallet"), kvitui.NewSidebarItem(ui, "Savings", "bank"))
			body = kvitui.NewRegion(ui, kvitui.NewSlimRow(ui, "Checking"))
			w.SetHeader(kvitui.NewHeader(ui, "kvit", nil))
			w.SetSidebar(side)
			w.SetBody(body)
			w.SetStatusBar(kvitui.NewStatusBar(ui))
			w.ToFront()
		}))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(screen.Stop)
	screen.Sync()
	m := ui.Interface
	resize := func(width float32) {
		screen.Do(func() {
			w.SetContentRect(geom.NewRect(0, 0, width, 900))
			w.Content().MarkForLayoutRecursively()
			w.ValidateLayout()
		})
		screen.Sync()
	}
	check := func(when string, collapsed bool, sidebar, bodyLeft int) {
		screen.Do(func() {
			if side.Collapsed != collapsed {
				t.Errorf("%s: the sidebar's Collapsed is %v", when, side.Collapsed)
			}
			if got := side.Parent().FrameRect().Width; got != float32(sidebar) {
				t.Errorf("%s: the sidebar is %.1f wide, want %d", when, got, sidebar)
			}
			if got := body.RectToRoot(body.ContentRect(true)).X; got != float32(bodyLeft) {
				t.Errorf("%s: the body starts at %.1f, want %d", when, got, bodyLeft)
			}
		})
	}
	resize(float32(m.WidthDrawn()))
	check("wide", false, m.SidebarWidth(), m.SidebarWidth())
	resize(float32(m.WidthLaptop() - 100))
	check("narrow", true, m.RailWidth(), m.RailWidth())
	// The pointer on the rail opens it over the body, which stays put.
	screen.MouseMove(geom.NewPoint(float32(m.RailWidth())/2, 200), 0)
	screen.Sync()
	check("rail under the pointer", false, m.SidebarWidth(), m.RailWidth())
	screen.MouseMove(geom.NewPoint(600, 200), 0)
	screen.Sync()
	check("pointer gone", true, m.RailWidth(), m.RailWidth())
	// The keyboard inside the rail opens it as well: the items are one stop
	// in the Tab order, and Down moves between them. The focus the window
	// handed its first item when it opened did not open it, as the narrow
	// check above shows.
	screen.KeyPress(unison.KeyDown, 0)
	check("keyboard in the rail", false, m.SidebarWidth(), m.RailWidth())
	// Never smaller than the floor.
	screen.Do(func() { w.SetContentRect(geom.NewRect(0, 0, 400, 300)) })
	screen.Sync()
	screen.Do(func() {
		if r := w.ContentRect(); r.Width < float32(m.WidthFloor()) || r.Height < float32(m.HeightFloor()) {
			t.Errorf("the window was made %v, below the floor", r.Size)
		}
	})
}

func TestTheStatusBarMenuHoldsWhatDidNotFit(t *testing.T) {
	var bar *kvitui.StatusBar
	var pressed [][2]int
	screen, _ := session(t, func(ui *kvitui.UI) []unison.Paneler {
		bar = kvitui.NewStatusBar(ui)
		bar.Activity = "Indexing"
		bar.Groups = []kvitui.StatusGroup{
			{Label: "Waiting on you", Facts: []kvitui.StatusFact{{Text: "3 reviews", Symbol: "question"}, {Text: "1 conflict", Symbol: "warning"}}},
			{Label: "Running", Facts: []kvitui.StatusFact{{Text: "2 agents", Symbol: "robot"}}},
		}
		bar.OnFact = func(g, f int) { pressed = append(pressed, [2]int{g, f}) }
		return []unison.Paneler{kvitui.Width(ui, kvitui.Px(420), bar)}
	})
	var more *kvitui.Link
	screen.Do(func() {
		for _, c := range bar.Children() {
			if l, ok := c.Self.(*kvitui.Link); ok && l.Symbol == "more" && !l.Hidden {
				more = l
			}
		}
	})
	if more == nil {
		t.Fatal("no overflow link")
	}
	screen.Click(screen.PanelCenter(more))
	screen.Sync()
	var w *unison.Window
	screen.Do(func() { w = bar.Window() })
	var entry *accessibility.Node
	for _, n := range screen.AccessibilityTree(w).Nodes {
		if n.Role == role.MenuItem && n.Name == "Running — 2 agents" {
			entry = n
		}
	}
	if entry == nil {
		t.Fatal("the menu has no entry for the hidden fact")
	}
	screen.PerformAccessibilityAction(accessibility.ActionRequest{Node: entry.ID, Action: accessibility.Press})
	screen.Sync()
	if len(pressed) != 1 || pressed[0] != [2]int{1, 0} {
		t.Errorf("choosing the entry reported %v", pressed)
	}
}

// A fact can carry the application's own mark in place of its symbol: the
// mark sits where the symbol would, is part of the fact's link, and a press
// on it follows the fact.
func TestAStatusFactsMarkIsPartOfItsLink(t *testing.T) {
	var bar *kvitui.StatusBar
	var dot *kvitui.Dot
	var pressed [][2]int
	screen, ui := session(t, func(ui *kvitui.UI) []unison.Paneler {
		bar = kvitui.NewStatusBar(ui)
		dot = kvitui.NewDot(ui)
		dot.Ink, dot.Label = kvitui.InkSuccess, "Running"
		bar.GroupsFirst = true
		bar.Groups = []kvitui.StatusGroup{{Facts: []kvitui.StatusFact{{Text: "2 agents", Symbol: "robot", Mark: dot}}}}
		bar.OnFact = func(g, f int) { pressed = append(pressed, [2]int{g, f}) }
		return []unison.Paneler{kvitui.Width(ui, kvitui.Px(600), bar)}
	})
	var link *kvitui.Link
	var dotBox, linkBox geom.Rect
	screen.Do(func() {
		if l, ok := dot.Parent().Self.(*kvitui.Link); ok {
			link = l
		}
		dotBox = dot.RectToRoot(dot.ContentRect(true))
		if link != nil {
			linkBox = link.RectToRoot(link.ContentRect(true))
		}
	})
	if link == nil || link.Lead() != unison.Paneler(dot) || link.Text != "2 agents" {
		t.Fatalf("the mark is not in the fact's link: %v", link)
	}
	// At the link's left, centred on its height, with the words a near
	// space after it.
	if dotBox.X != linkBox.X || dotBox.Y+dotBox.Height/2 != linkBox.Y+linkBox.Height/2 {
		t.Errorf("the mark is at %v in a link at %v", dotBox, linkBox)
	}
	var pref geom.Size
	screen.Do(func() { _, pref, _ = link.Sizes(geom.Size{}) })
	if pref.Width <= dotBox.Width+float32(ui.Interface.SpaceNear()) {
		t.Errorf("the link is %v wide beside a mark %v wide", pref.Width, dotBox.Width)
	}
	if n := screen.AccessibilityNodeFor(link); n == nil || n.Role != role.Link || n.Name != "2 agents" {
		t.Errorf("the link's node: %+v", n)
	}
	screen.Click(screen.PanelCenter(dot))
	screen.Sync()
	if len(pressed) != 1 || pressed[0] != [2]int{0, 0} {
		t.Errorf("pressing the mark reported %v", pressed)
	}
}
