package kvitui

import (
	"cmp"
	"slices"

	"github.com/kvit-s/kvit-ui/kvitui/text"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/role"
)

// SettingsSection is a group of settings on a pane: its title, its rows on a
// card with a line between each two, and, where the rows need it, a line under
// the card saying what goes for all of them. Its rows are SettingRows, rows that
// open a page (NewSettingPageLink), and anything else the pane holds, such as a list. A row that is
// Hidden takes no room; mark the section for layout after hiding or showing
// one.
type SettingsSection struct {
	unison.Panel
	ui *UI
	// Title names the group; "" has none, for a pane's only group.
	Title string
	// Foot is the line under the card, "" for none.
	Foot string

	rows        []unison.Paneler
	boxes       []*settingsBox  // what holds each row on the card
	lines       []*unison.Panel // the lines between the rows, as many as have been needed
	title, foot *unison.Panel
	titleWords  *Label
	footWords   *Label
	card        *Card
	column      *unison.Panel // the rows on the card
}

// NewSettingsSection returns a group of settings with rows, top to bottom.
func NewSettingsSection(ui *UI, title, foot string, rows ...unison.Paneler) *SettingsSection {
	s := &SettingsSection{ui: ui, Title: title, Foot: foot}
	s.Self = s
	s.titleWords = NewLabel(ui, "")
	s.titleWords.Role, s.titleWords.Weight, s.titleWords.Heading = RoleStrong, text.Semibold, true
	s.title = s.beside(s.titleWords)
	s.footWords = NewLabel(ui, "")
	s.footWords.Role, s.footWords.Ink, s.footWords.Wrap = RoleSmall, InkTextMuted, true
	s.foot = s.beside(s.footWords)
	s.column = unison.NewPanel()
	s.column.SetLayout(oneColumn())
	s.card = NewCard(ui, s.column)
	// The rows reach the card's edges, so that the tint of one that is pressed
	// does.
	s.card.Padding = SizeSpaceTight
	s.card.SetBorder(Insets(ui, SizeSpaceTight, nil, SizeSpaceTight, nil))
	s.SetLayout(syncing{Layout: &spaced{FlexLayout: unison.FlexLayout{Columns: 1}, ui: ui, gap: SizeSpaceNear}, sync: s.sync})
	s.SetRows(rows...)
	return s
}

// SettingsColumn stacks a pane's sections, and whatever else it holds, the same
// space apart in every app.
func SettingsColumn(ui *UI, sections ...unison.Paneler) *unison.Panel {
	return Column(ui, SizeViewMargin, sections...)
}

// beside holds p clear of the card's edges, where the words of its rows start.
func (s *SettingsSection) beside(p unison.Paneler) *unison.Panel {
	box := Column(s.ui, Px(0), p)
	box.SetBorder(Insets(s.ui, nil, SizeSpaceLoose, nil, SizeSpaceLoose))
	return FullWidth(box)
}

// Rows are the section's rows, the hidden ones included.
func (s *SettingsSection) Rows() []unison.Paneler { return slices.Clone(s.rows) }

// SetRows gives the section other rows.
func (s *SettingsSection) SetRows(rows ...unison.Paneler) {
	s.rows, s.boxes = slices.Clone(rows), nil
	for _, r := range s.rows {
		s.boxes = append(s.boxes, newSettingsBox(s.ui, r))
	}
	s.sync()
	s.MarkForLayoutAndRedraw()
}

func (s *SettingsSection) sync() {
	s.titleWords.Text, s.footWords.Text = s.Title, s.Foot
	var on []unison.Paneler
	for i, r := range s.rows {
		if r.AsPanel().Hidden {
			continue
		}
		if n := len(on) / 2; len(on) > 0 {
			if n == len(s.lines) {
				s.lines = append(s.lines, s.beside(FullWidth(NewDivider(s.ui))))
			}
			on = append(on, s.lines[n])
		}
		on = append(on, s.boxes[i])
	}
	showOnly(s.column, on...)
	var parts []unison.Paneler
	if s.Title != "" {
		parts = append(parts, s.title)
	}
	if len(on) > 0 {
		parts = append(parts, FullWidth(s.card))
	}
	if s.Foot != "" {
		parts = append(parts, s.foot)
	}
	showOnly(s.AsPanel(), parts...)
}

// settingsBox holds one row on the card. It marks a row the search found, with
// a tint and a bar at its leading edge, as the line of the page shown is marked
// in the list, and tells a screen reader that it was found.
type settingsBox struct {
	unison.Panel
	ui    *UI
	found bool
}

func newSettingsBox(ui *UI, row unison.Paneler) *settingsBox {
	b := &settingsBox{ui: ui}
	b.Self = b
	if _, ok := row.AsPanel().Self.(*ListRow); !ok {
		// A ListRow's own margins hold its words clear of the edges.
		b.SetBorder(Insets(ui, nil, SizeSpaceLoose, nil, SizeSpaceLoose))
	}
	b.SetLayout(oneColumn())
	b.AddChild(FullWidth(row))
	b.DrawCallback = b.draw
	return FullWidth(b)
}

func (b *settingsBox) draw(gc *unison.Canvas, _ geom.Rect) {
	if !b.found {
		return
	}
	m, t, p := b.ui.Interface, b.ui.Theme.Tokens(), painterFor(gc, b.ui)
	tight := float32(m.SpaceTight())
	r := b.ContentRect(true).Inset(geom.NewSymmetricInsets(tight, 0))
	p.round(r, float32(m.RadiusControl()), t.SelectionTint)
	near := float32(m.SpaceNear())
	p.round(geom.NewRect(r.X, r.Y+near, tight, max(0, r.Height-2*near)), tight/2, t.Accent)
}

// setFound marks the row or takes the mark away.
func (b *settingsBox) setFound(found bool) {
	if b.found != found {
		b.found = found
		b.MarkForRedraw()
	}
}

// ProvideAccessibility says that the row was found, and leaves the box out
// otherwise.
func (b *settingsBox) ProvideAccessibility(bl *unison.AccessibilityBuilder) {
	n := bl.Node()
	n.Role = role.None
	if b.found {
		n.Role, n.Name = role.Group, "Search match"
	}
}

// ProvideAccessibility makes the section a group named by its title.
func (s *SettingsSection) ProvideAccessibility(b *unison.AccessibilityBuilder) {
	n := b.Node()
	if n.Role == role.Auto {
		n.Role = role.Group
	}
	n.Name = s.Title
}

// NewSettingPageLink returns a row that opens a further page of the settings,
// such as one account's: its name, one short line, a value or a mark at the
// trailing edge, nil for none, and the chevron of a row that opens. The whole
// row is pressed, and the SettingsView it is in shows what page returns, under
// label where that has no Name.
//
// The search finds what is on the page too, and the row then names the settings
// found there. So page runs each time the row is pressed, and once for each
// search, when the reader starts to type: it makes the page and changes nothing.
// What it reads later, or slowly, goes in the page's Find.
func NewSettingPageLink(ui *UI, label, description string, value unison.Paneler, page func() SettingsPane) *ListRow {
	r := NewSettingLink(ui, label, description, value, nil)
	r.page = func() SettingsPane {
		p := page()
		p.Name = cmp.Or(p.Name, label)
		return p
	}
	r.OnActivate = func() {
		for p := r.Parent(); p != nil; p = p.Parent() {
			if holder, ok := p.Self.(*settingsPagePanel); ok {
				holder.v.OpenSubpage(r.page())
				return
			}
		}
	}
	return r
}

// NewSettingLink returns the same row for something else it opens, such as a
// dialog: open runs when it is pressed. The search finds the row by its own words
// alone.
func NewSettingLink(ui *UI, label, description string, value unison.Paneler, open func()) *ListRow {
	if value == nil {
		value = NewLabel(ui, "")
	}
	words := NewSettingRow(ui, label, description, value)
	words.Accessibility.Role = role.None
	r := NewListRow(ui, FullWidth(words))
	r.Label, r.Interactive, r.OnActivate = label, true, open
	r.Rule, r.FitContent = false, true
	r.HoverWhole, r.opensInside, r.setting = true, true, words
	r.Margins = Insets(ui, nil, SizeSpaceLoose, nil, SizeSpaceLoose)
	return r
}
