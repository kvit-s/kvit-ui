package kvitui_test

import (
	"strings"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/icons"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/accessibility"
	"github.com/richardwilkes/unison/enums/role"
)

func TestDisclosureNameKeepsLinkAndRowPressesSeparate(t *testing.T) {
	var row *kvitui.ListRow
	var name *kvitui.DisclosureName
	var link *kvitui.Link
	followed := 0
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		link = kvitui.NewLink(ui, "Correspondence about the spring exhibition")
		link.Symbol = "folder"
		link.OnActivate = func() { followed++ }
		name = kvitui.NewDisclosureName(ui, link)
		row = kvitui.NewListRow(ui)
		row.Label, row.Title, row.Trailing = "Letters", name, kvitui.NewLabel(ui, "27")
		row.Interactive, row.Expandable, row.NoOpensMark = true, true, true
		row.OnActivate = func() {
			row.Expanded = !row.Expanded
			name.Mark.SetExpanded(row.Expanded)
		}
		return kvitui.Width(ui, kvitui.Px(180), row)
	})
	right, _ := icons.Glyph("chevron-right")
	down, _ := icons.Glyph("chevron-down")
	for _, size := range leadSizes {
		s.SetInterfaceSize(size)
		lines := drawn(s)
		var words geom.Rect
		for text, at := range lines {
			if strings.HasSuffix(text, "…") {
				words = at
			}
		}
		box := rootRect(name.Mark)
		if words.Empty() || box.X-words.Right() != float32(s.UI.Interface.SpaceSnug()) ||
			box.Center() != lines[string(right)].Center() || box.Right() >= lines["27"].X {
			t.Fatalf("%d px: misplaced chevron %v, drew %v", size, box, lines)
		}
		if n := s.Node(link); n == nil || n.Role != role.Link || n.Name != link.Text ||
			s.Node(name.Mark) != nil || name.Mark.Focusable() {
			t.Fatalf("%d px: expected just the link, got link %+v and mark %+v", size, n, s.Node(name.Mark))
		}
		s.Screen.Click(s.Screen.PanelCenter(link))
		s.Sync()
		if followed != 1 || row.Expanded {
			t.Fatalf("%d px: pressing the link followed it %d times, expanded %t", size, followed, row.Expanded)
		}
		s.Screen.Click(s.Screen.PanelCenter(name.Mark))
		s.Sync()
		if n := s.Node(row); n == nil || !n.Expandable || !n.Expanded || followed != 1 ||
			!name.Mark.Expanded() || drawn(s)[string(down)].Center() != box.Center() {
			t.Fatalf("%d px: pressing the mark gave %+v, link followed %d times", size, n, followed)
		}
		s.Screen.PerformAccessibilityAction(accessibility.ActionRequest{Node: s.Node(row).ID, Action: accessibility.Press})
		s.Sync()
		if s.Node(row).Expanded || name.Mark.Expanded() || drawn(s)[string(right)].Center() != box.Center() {
			t.Fatalf("%d px: the screen reader's press didn't close the row", size)
		}
		followed = 0
	}
	s.CheckNamed()
}

func TestDisclosureNameGivesBackTheHiddenMarkAndGap(t *testing.T) {
	var label *kvitui.Label
	var name *kvitui.DisclosureName
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		label = kvitui.NewLabel(ui, "Correspondence about the spring exhibition")
		name = kvitui.NewDisclosureName(ui, label)
		return kvitui.Width(ui, kvitui.Px(132), name)
	})
	for _, size := range leadSizes {
		s.SetInterfaceSize(size)
		column := rootRect(name)
		room := s.UI.DisclosureMarkRoom()
		side := float32(s.UI.Interface.IconSize() + s.UI.Interface.SpaceTight())
		if room != side+float32(s.UI.Interface.SpaceSnug()) {
			t.Fatalf("%d px: incorrect room for the chevron and gap: %v", size, room)
		}
		short := label.Layout(column.Width - room)
		line := drawn(s)[short.Text()]
		want := s.UI.DisclosureMarkBox(column, line.Right())
		if line.Empty() || !strings.HasSuffix(short.Text(), "…") || want != rootRect(name.Mark) || want.Width != side {
			t.Fatalf("%d px: %q at %v, mark %v, want %v", size, short.Text(), line, rootRect(name.Mark), want)
		}
		s.Do(func() { name.Mark.SetHidden(true) })
		s.Sync()
		more := label.Layout(column.Width)
		if rootRect(label).Width != column.Width || !rootRect(name.Mark).Empty() ||
			more.Text() == short.Text() || drawn(s)[more.Text()].Empty() {
			t.Fatalf("%d px: hiding the mark didn't give the name its space back: %v", size, drawn(s))
		}
		s.Do(func() { name.Mark.SetHidden(false) })
		s.Sync()
		if rootRect(name.Mark) != want {
			t.Fatalf("%d px: showing the mark again moved it", size)
		}
	}
}

// Compare the whole tinted box, including the pixels along each edge.
// The heading draws it directly, while unison clips the separate panel.
func TestDisclosureMarkMatchesTheHeading(t *testing.T) {
	var heading, row *unison.Panel
	var mark *kvitui.DisclosureMark
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		section := kvitui.NewDisclosure(ui, "Winter")
		heading = section.Children()[0]
		name := kvitui.NewDisclosureName(ui, kvitui.NewLabel(ui, section.Title))
		mark = name.Mark
		item := kvitui.NewListRow(ui)
		item.Title, item.Rule = name, false
		item.Margins = kvitui.Insets(ui, nil, kvitui.SizeSpace, nil, kvitui.SizeSpace)
		row = item.AsPanel()
		return kvitui.Stack(ui, kvitui.Px(0), section, item)
	})
	for _, size := range leadSizes {
		s.SetInterfaceSize(size)
		box := rootRect(mark)
		dy := int(rootRect(row).Y - rootRect(heading).Y)
		img := s.Capture()
		for y := int(box.Y); y <= int(box.Bottom()); y++ {
			for x := int(box.X); x <= int(box.Right()); x++ {
				if !samePixel(img.At(x, y), img.At(x, y-dy)) {
					t.Fatalf("%d px: the mark differs from the heading at %d,%d", size, x, y)
				}
			}
		}
	}
}
