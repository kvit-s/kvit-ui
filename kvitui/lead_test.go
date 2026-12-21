package kvitui_test

import (
	"cmp"
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/palette"
	"github.com/kvit-s/kvit-ui/kvitui/text"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/accessibility"
	"github.com/richardwilkes/unison/enums/check"
	"github.com/richardwilkes/unison/enums/paintstyle"
	"github.com/richardwilkes/unison/enums/role"
)

// leadColour is what the pictures in these tests draw, a colour no theme uses.
var leadColour = unison.RGB(250, 20, 200)

// leadPanel is a picture held to a size in design pixels the way an application
// holds one, with Sized: outer is what is handed to SetLead and inner, inside
// it, is what the pointer lands on.
func leadPanel(ui *kvitui.UI, px int) (outer, inner *unison.Panel) {
	inner = unison.NewPanel()
	inner.DrawCallback = func(gc *unison.Canvas, _ geom.Rect) {
		r := inner.ContentRect(false)
		gc.DrawRect(r, leadColour.Paint(gc, r, paintstyle.Fill))
	}
	return kvitui.Sized(ui, kvitui.Px(px), kvitui.Px(px), inner), inner
}

func rootRect(p unison.Paneler) geom.Rect {
	return p.AsPanel().RectToRoot(p.AsPanel().ContentRect(true))
}

func samePixel(a, b color.Color) bool {
	ar, ag, ab, _ := a.RGBA()
	br, bg, bb, _ := b.RGBA()
	return ar == br && ag == bg && ab == bb
}

func isLeadColour(c color.Color) bool {
	return samePixel(c, color.NRGBA{R: 250, G: 20, B: 200, A: 255})
}

// sameStretch compares two boxes of pixels of one size, and reports how many
// pixels differ and how many of a's are not its corner's colour, so a test can
// tell two matching stretches of words from two matching stretches of nothing.
func sameStretch(img image.Image, a, b image.Point, size image.Point) (differ, drawn int) {
	ground := img.At(a.X, a.Y)
	for y := range size.Y {
		for x := range size.X {
			pa := img.At(a.X+x, a.Y+y)
			if !samePixel(pa, img.At(b.X+x, b.Y+y)) {
				differ++
			}
			if !samePixel(pa, ground) {
				drawn++
			}
		}
	}
	return differ, drawn
}

func wholePixels(r geom.Rect) bool {
	return r.X == float32(math.Round(float64(r.X))) && r.Y == float32(math.Round(float64(r.Y)))
}

var leadSizes = []int{tokens.MinInterfaceSize, tokens.DefaultInterfaceSize, tokens.MaxInterfaceSize}

// A lead stands centred on where the symbol stands, a larger one no less, and
// the label stays where it is, in the sidebar at the smallest and largest
// interface sizes. In the rail it is centred as the symbol is.
func TestASidebarItemsLeadStandsWhereItsSymbolDoes(t *testing.T) {
	for _, size := range leadSizes {
		t.Run(fmt.Sprintf("%dpx", size), func(t *testing.T) {
			var picture, symbol, tiny, tinyAlone, huge, railed *kvitui.SidebarItem
			var lead, hugeLead, railLead *unison.Panel
			s := uitest.Open(t, uitest.Options{InterfaceSize: size}, func(ui *kvitui.UI) unison.Paneler {
				picture = kvitui.NewSidebarItem(ui, "The same words", "folder")
				outer, inner := leadPanel(ui, 16)
				picture.SetLead(outer)
				lead = inner
				symbol = kvitui.NewSidebarItem(ui, "The same words", "folder")
				// A small lead leaves the symbol's place in view, to show that the
				// symbol is not drawn behind it.
				tiny = kvitui.NewSidebarItem(ui, "Tiny", "folder")
				outer, _ = leadPanel(ui, 4)
				tiny.SetLead(outer)
				tinyAlone = kvitui.NewSidebarItem(ui, "Tiny", "")
				outer, _ = leadPanel(ui, 4)
				tinyAlone.SetLead(outer)
				huge = kvitui.NewSidebarItem(ui, "The same words", "folder")
				outer, inner = leadPanel(ui, 200)
				huge.SetLead(outer)
				hugeLead = inner
				railed = kvitui.NewSidebarItem(ui, "In the rail", "folder")
				outer, inner = leadPanel(ui, 16)
				railed.SetLead(outer)
				railLead = inner
				rail := kvitui.NewSidebar(ui, railed)
				rail.Collapsed = true
				return kvitui.Row(ui, kvitui.SizeColumnGap, kvitui.NewSidebar(ui, picture, symbol, tiny, tinyAlone, huge), rail)
			})
			img := s.Capture()
			s.Do(func() {
				m := s.UI.Interface
				iconSize := float32(m.IconSizeSmall())
				item := rootRect(picture)
				box := rootRect(lead)
				if box.Width != float32(m.Px(16)) || box.Height != float32(m.Px(16)) {
					t.Errorf("%d px: the lead is %v, want %d square", size, box.Size, m.Px(16))
				}
				if !wholePixels(box) {
					t.Errorf("%d px: the lead is at %v, between pixels", size, box.Point)
				}
				if d := box.CenterX() - (item.X + float32(m.SpaceLoose()) + iconSize/2); d < -0.5 || d > 0.5 {
					t.Errorf("%d px: the lead's middle is %v off the symbol's", size, d)
				}
				if d := box.CenterY() - item.CenterY(); d < -0.5 || d > 0.5 {
					t.Errorf("%d px: the lead's middle is %v off the row's", size, d)
				}
				if !isLeadColour(img.At(int(box.CenterX()), int(box.CenterY()))) {
					t.Errorf("%d px: the lead is not drawn", size)
				}
				// From where the label starts to the end of the row, the two items
				// match pixel for pixel, and there are words there to match.
				left := int(item.X) + m.SpaceLoose() + m.IconSizeSmall() + m.Space()
				stretch := image.Pt(int(item.Right())-left, int(item.Height))
				at := func(p *kvitui.SidebarItem) image.Point { return image.Pt(left, int(rootRect(p).Y)) }
				if differ, drawn := sameStretch(img, at(picture), at(symbol), stretch); differ != 0 || drawn == 0 {
					t.Errorf("%d px: the labels differ in %d pixels, with %d drawn", size, differ, drawn)
				}
				if differ, drawn := sameStretch(img, at(huge), at(symbol), stretch); differ != 0 || drawn == 0 {
					t.Errorf("%d px: a huge lead moved the label: %d pixels differ, with %d drawn", size, differ, drawn)
				}
				// A lead takes the symbol's place: with one, the symbol set or not
				// makes no difference to the whole row.
				if differ, drawn := sameStretch(img, image.Pt(int(item.X), int(rootRect(tiny).Y)), image.Pt(int(item.X), int(rootRect(tinyAlone).Y)),
					image.Pt(int(item.Width), int(item.Height))); differ != 0 || drawn == 0 {
					t.Errorf("%d px: the symbol is drawn behind the lead: %d pixels differ", size, differ)
				}
				// A lead too large for the place is drawn smaller, square still,
				// short of the label and inside the row.
				big := rootRect(hugeLead)
				if big.Right() >= float32(left) || big.Height >= item.Height || big.Width != big.Height {
					t.Errorf("%d px: a huge lead is %v, with the label at %d in a row %v tall", size, big, left, item.Height)
				}
				// In the rail, in the middle.
				rr := rootRect(railed)
				rb := rootRect(railLead)
				if d := rb.CenterX() - rr.CenterX(); d < -0.5 || d > 0.5 {
					t.Errorf("%d px: the lead's middle is %v off the rail's", size, d)
				}
				if d := rb.CenterY() - rr.CenterY(); d < -0.5 || d > 0.5 {
					t.Errorf("%d px: the lead's middle is %v off the row's in the rail", size, d)
				}
			})
		})
	}
}

// A lead given, replaced and taken away leaves the rest of the item alone, and
// the badge draws over it.
func TestASidebarItemsLeadComesAndGoes(t *testing.T) {
	var item *kvitui.SidebarItem
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		item = kvitui.NewSidebarItem(ui, "Inbox", "note")
		item.Count = 3
		return kvitui.NewSidebar(ui, item)
	})
	s.Do(func() {
		badge := item.Children()[0]
		first, _ := leadPanel(s.UI, 16)
		item.SetLead(first)
		if item.Lead() != unison.Paneler(first) || item.Children()[0] != first || item.Children()[1] != badge {
			t.Errorf("with a lead the children are %v", item.Children())
		}
		second, _ := leadPanel(s.UI, 16)
		item.SetLead(second)
		if first.Parent() != nil || len(item.Children()) != 2 || item.Children()[0] != second {
			t.Errorf("replacing the lead left %v", item.Children())
		}
		item.SetLead(nil)
		if item.Lead() != nil || len(item.Children()) != 1 || item.Children()[0] != badge {
			t.Errorf("taking the lead away left %v", item.Children())
		}
	})
}

// A press on a lead presses what it stands in, the pointer resting on it rests
// on what it stands in, and the panel inside a lead held with Sized behaves the
// same as the lead.
func TestALeadIsPartOfWhatItStandsIn(t *testing.T) {
	var item, railed *kvitui.SidebarItem
	var heading *kvitui.SectionHeading
	var link *kvitui.Link
	var itemLead, railLead, headingLead, linkLead *unison.Panel
	var pressed, railPressed, followed, toggled int
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		var outer *unison.Panel
		item = kvitui.NewSidebarItem(ui, "An item", "folder")
		item.OnClick = func() { pressed++ }
		outer, itemLead = leadPanel(ui, 16)
		item.SetLead(outer)
		railed = kvitui.NewSidebarItem(ui, "In the rail", "folder")
		railed.OnClick = func() { railPressed++ }
		outer, railLead = leadPanel(ui, 16)
		railed.SetLead(outer)
		rail := kvitui.NewSidebar(ui, railed)
		rail.Collapsed = true
		heading = kvitui.NewSectionHeading(ui, "A heading")
		heading.Collapsible = true
		heading.OnToggle = func(bool) { toggled++ }
		outer, headingLead = leadPanel(ui, 16)
		heading.SetLead(outer)
		link = kvitui.NewLink(ui, "A link")
		link.OnActivate = func() { followed++ }
		outer, linkLead = leadPanel(ui, 16)
		link.SetLead(outer)
		return kvitui.Column(ui, kvitui.SizeSpace,
			kvitui.Row(ui, kvitui.SizeColumnGap, kvitui.NewSidebar(ui, item), rail),
			kvitui.FullWidth(heading), kvitui.Left(link))
	})
	for _, c := range []struct {
		name  string
		lead  *unison.Panel
		hover func() bool
		count func() int
	}{
		{"a sidebar item", itemLead, item.Hovered, func() int { return pressed }},
		{"a sidebar item in the rail", railLead, railed.Hovered, func() int { return railPressed }},
		{"a section heading", headingLead, heading.Hovered, func() int { return toggled }},
		{"a link", linkLead, link.Hovered, func() int { return followed }},
	} {
		s.Screen.MouseMove(s.Screen.PanelCenter(c.lead), 0)
		s.Sync()
		if !c.hover() {
			t.Errorf("the pointer on the lead of %s does not rest on it", c.name)
		}
		s.Screen.MouseMove(geom.NewPoint(1, 1), 0)
		s.Sync()
		if c.hover() {
			t.Errorf("the pointer off the lead of %s still rests on it", c.name)
		}
		s.Screen.Click(s.Screen.PanelCenter(c.lead))
		s.Sync()
		if c.count() != 1 {
			t.Errorf("a press on the lead of %s pressed it %d times", c.name, c.count())
		}
	}
	// In the rail the tooltip is the only thing that says where an item goes,
	// and it shows for the pointer resting on the lead.
	s.Screen.MouseMove(geom.NewPoint(1, 1), 0)
	s.Sync()
	s.Screen.MouseMove(s.Screen.PanelCenter(railLead), 0)
	s.WaitFor("the rail item's tooltip", func() bool {
		for _, n := range s.Nodes(role.Tooltip) {
			if n.Name == "In the rail" {
				return true
			}
		}
		return false
	})
}

// The count at the end of a sidebar item is part of the item too: with the
// pointer on it the row keeps the ground it has under the pointer, a press on
// it presses the item, and in the rail the item's tooltip shows.
func TestASidebarItemsCountIsPartOfTheItem(t *testing.T) {
	var item, railed *kvitui.SidebarItem
	pressed := 0
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		item = kvitui.NewSidebarItem(ui, "Inbox", "folder")
		item.Count = 12
		item.OnClick = func() { pressed++ }
		railed = kvitui.NewSidebarItem(ui, "In the rail", "folder")
		railed.Count, railed.CountInRail = 3, true
		rail := kvitui.NewSidebar(ui, railed)
		rail.Collapsed = true
		return kvitui.Row(ui, kvitui.SizeColumnGap, kvitui.NewSidebar(ui, item), rail)
	})
	var badge, railBadge *unison.Panel
	var row geom.Rect
	s.Do(func() {
		badge, railBadge = item.Children()[0], railed.Children()[0]
		row = item.RectToRoot(item.ContentRect(false))
	})
	// ground is the row's, at a point clear of its words and its count, with
	// the pointer at a point.
	ground := func(pointer geom.Point) palette.Color {
		s.Screen.MouseMove(pointer, 0)
		s.Sync()
		return pixel(s.Capture(), int(row.X+row.Width/2), int(row.Y)+3)
	}
	away, words := ground(geom.NewPoint(1, 1)), ground(s.Screen.PanelCenter(item))
	if words.Equal(away) {
		t.Fatalf("the pointer on the row leaves its ground %s, as it is with the pointer away", away)
	}
	if count := ground(s.Screen.PanelCenter(badge)); !count.Equal(words) {
		t.Errorf("the pointer on the count makes the row's ground %s, want %s as on the rest of the row", count, words)
	}
	s.Screen.Click(s.Screen.PanelCenter(badge))
	s.Sync()
	if pressed != 1 {
		t.Errorf("a press on the count pressed the item %d times", pressed)
	}
	s.Screen.MouseMove(s.Screen.PanelCenter(railBadge), 0)
	s.WaitFor("the rail item's tooltip", func() bool {
		for _, n := range s.Nodes(role.Tooltip) {
			if n.Name == "In the rail" {
				return true
			}
		}
		return false
	})
}

// What a screen reader hears is the name, whatever the lead calls itself, in
// each form a heading takes, and in every theme CheckNamed accepts them.
func TestAScreenReaderHearsTheNameAndNothingOfALead(t *testing.T) {
	for _, theme := range tokens.BuiltInThemes() {
		t.Run(theme, func(t *testing.T) {
			var item *kvitui.SidebarItem
			var collapsible, withAction, fixed *kvitui.SectionHeading
			s := uitest.Open(t, uitest.Options{Theme: theme}, func(ui *kvitui.UI) unison.Paneler {
				named := func() unison.Paneler {
					outer, inner := leadPanel(ui, 16)
					outer.Accessibility.Role, outer.Accessibility.Name = role.Image, "Not heard"
					inner.Accessibility.Role, inner.Accessibility.Name = role.Image, "Not heard"
					return outer
				}
				item = kvitui.NewSidebarItem(ui, "Inbox", "note")
				item.Count, item.Counted = 12, "message"
				item.SetLead(named())
				collapsible = kvitui.NewSectionHeading(ui, "Opens")
				collapsible.Collapsible = true
				collapsible.SetLead(named())
				withAction = kvitui.NewSectionHeading(ui, "Holds an action")
				withAction.Action = "Run it"
				withAction.SetLead(named())
				fixed = kvitui.NewSectionHeading(ui, "Fixed")
				fixed.SetLead(named())
				return kvitui.Column(ui, kvitui.SizeSpace, kvitui.NewSidebar(ui, item),
					kvitui.FullWidth(collapsible), kvitui.FullWidth(withAction), kvitui.FullWidth(fixed))
			})
			for _, c := range []struct {
				p    unison.Paneler
				role role.Enum
				name string
			}{
				{item, role.ListItem, "Inbox, 12 messages"},
				{collapsible, role.Button, "Opens"},
				{withAction, role.Group, "Holds an action"},
				{fixed, role.Heading, "Fixed"},
			} {
				if n := s.Node(c.p); n == nil || n.Role != c.role || n.Name != c.name {
					t.Errorf("%s: the node for %q is %+v", theme, c.name, n)
				}
			}
			for _, n := range s.Tree().Nodes {
				if n.Name == "Not heard" {
					t.Errorf("%s: a screen reader is told the lead's own name: %+v", theme, n)
				}
			}
			s.CheckNamed()
		})
	}
}

// A heading's lead stands after the chevron and before the name, at a stack gap
// from each, at the smallest and largest interface sizes, and the name is the
// same pixels moved along by the lead.
func TestASectionHeadingsLeadStandsBeforeItsName(t *testing.T) {
	for _, size := range leadSizes {
		t.Run(fmt.Sprintf("%dpx", size), func(t *testing.T) {
			var open, fixed, plain, tall *kvitui.SectionHeading
			var openLead, fixedLead, tallLead *unison.Panel
			s := uitest.Open(t, uitest.Options{InterfaceSize: size}, func(ui *kvitui.UI) unison.Paneler {
				var outer *unison.Panel
				open = kvitui.NewSectionHeading(ui, "The same words")
				open.Collapsible = true
				outer, openLead = leadPanel(ui, 16)
				open.SetLead(outer)
				fixed = kvitui.NewSectionHeading(ui, "The same words")
				outer, fixedLead = leadPanel(ui, 16)
				fixed.SetLead(outer)
				plain = kvitui.NewSectionHeading(ui, "The same words")
				tall = kvitui.NewSectionHeading(ui, "The same words")
				outer, tallLead = leadPanel(ui, 200)
				tall.SetLead(outer)
				return kvitui.Column(ui, kvitui.SizeSpace, kvitui.FullWidth(open), kvitui.FullWidth(fixed), kvitui.FullWidth(plain), kvitui.FullWidth(tall))
			})
			img := s.Capture()
			s.Do(func() {
				m := s.UI.Interface
				px16 := m.Px(16)
				box := rootRect(fixedLead)
				bar := rootRect(fixed)
				if want := bar.X + float32(m.Space()); box.X != want {
					t.Errorf("%d px: the lead of a heading with no chevron is at %v, want %v", size, box.X, want)
				}
				if d := box.CenterY() - bar.CenterY(); d < -0.5 || d > 0.5 || !wholePixels(box) {
					t.Errorf("%d px: the lead is at %v in a bar at %v", size, box, bar)
				}
				if want := rootRect(open).X + float32(m.Space()+m.IconSizeSmall()+m.StackGap()); rootRect(openLead).X != want {
					t.Errorf("%d px: the lead after a chevron is at %v, want %v", size, rootRect(openLead).X, want)
				}
				if !isLeadColour(img.At(int(box.CenterX()), int(box.CenterY()))) {
					t.Errorf("%d px: the lead is not drawn", size)
				}
				// The name is the plain heading's, moved along by the lead and a gap.
				words := image.Pt(int(bar.Width)-m.Space()-px16-m.StackGap()-m.Space(), int(bar.Height)-2)
				with := image.Pt(int(bar.X)+m.Space()+px16+m.StackGap(), int(bar.Y)+1)
				without := image.Pt(int(bar.X)+m.Space(), int(rootRect(plain).Y)+1)
				if differ, drawn := sameStretch(img, with, without, words); differ != 0 || drawn == 0 {
					t.Errorf("%d px: the name differs in %d pixels, with %d drawn", size, differ, drawn)
				}
				// One taller than the bar is drawn smaller, square still.
				big := rootRect(tallLead)
				if big.Height > bar.Height || big.Width != big.Height {
					t.Errorf("%d px: a tall lead is %v in a bar %v tall", size, big.Size, bar.Height)
				}
			})
		})
	}
}

// recordedPicture is a picture that says where it was drawn, and fills what it
// was given in one colour.
type recordedPicture struct {
	natural geom.Size
	at      []geom.Rect
	painted bool
}

func (p *recordedPicture) LogicalSize() geom.Size { return p.natural }

func (p *recordedPicture) DrawInRect(gc *unison.Canvas, r geom.Rect, _ *unison.SamplingOptions, paint *unison.Paint) {
	p.at = append(p.at, r)
	p.painted = p.painted || paint != nil
	gc.DrawRect(r, leadColour.Paint(gc, r, paintstyle.Fill))
}

// A menu line's picture goes in the symbol's column, fitted inside it with its
// shape kept, in place of the symbol, and the words stay where they are, at the
// smallest and largest interface sizes. A destructive line leaves its colours
// alone, a disabled one dims it, and a nil image counts as no picture. A menu
// that has marks too is TestAMarkedLineKeepsItsPicture's.
func TestAMenuLinesPictureStandsInTheSymbolsColumn(t *testing.T) {
	for _, size := range leadSizes {
		t.Run(fmt.Sprintf("%dpx", size), func(t *testing.T) {
			wide := &recordedPicture{natural: geom.NewSize(40, 20)}
			tall := &recordedPicture{natural: geom.NewSize(20, 40)}
			large := &recordedPicture{natural: geom.NewSize(256, 256)}
			same := &recordedPicture{natural: geom.NewSize(16, 16)}
			both := &recordedPicture{natural: geom.NewSize(16, 16)}
			danger := &recordedPicture{natural: geom.NewSize(16, 16)}
			dimmed := &recordedPicture{natural: geom.NewSize(16, 16)}
			var nilImage *unison.Image
			var button *kvitui.Button
			s := uitest.Open(t, uitest.Options{InterfaceSize: size}, func(ui *kvitui.UI) unison.Paneler {
				button = kvitui.NewButton(ui, "Add to project")
				return kvitui.Left(button)
			})
			lines := []kvitui.MenuItem{
				{Text: "Wide", Verbatim: true, Picture: wide},
				{Text: "Tall", Verbatim: true, Picture: tall},
				{Text: "Large", Verbatim: true, Picture: large},
				{Text: "The same words", Verbatim: true, Picture: same},
				{Text: "The same words", Verbatim: true, Symbol: "folder"},
				{Text: "The same words", Verbatim: true, Symbol: "folder", Picture: both},
				{Text: "No image", Verbatim: true, Picture: nilImage, Symbol: "folder"},
				{Text: "Dimmed", Verbatim: true, Picture: dimmed, Disabled: true},
				{Separator: true},
				{Text: "Danger", Verbatim: true, Picture: danger, Danger: true},
			}
			s.Do(func() { s.UI.ShowMenu(button, "Add to project", lines) })
			s.WaitFor("the menu's lines", func() bool { return len(s.Nodes(role.MenuItem)) == len(lines)-1 })
			items := s.Nodes(role.MenuItem)
			slices.SortFunc(items, func(a, b *accessibility.Node) int { return cmp.Compare(a.Bounds.Y, b.Bounds.Y) })
			img := s.Capture()
			s.Do(func() {
				m := s.UI.Interface
				iconSize := float32(m.IconSizeSmall())
				if len(wide.at) == 0 {
					t.Fatalf("%d px: the picture was not drawn", size)
				}
				// The column, from the first line's left edge in the menu's own
				// coordinates: the recorded rectangles are in those.
				columnX := wide.at[len(wide.at)-1].X
				for _, c := range []struct {
					name string
					p    *recordedPicture
					w, h float32
				}{
					{"wide", wide, iconSize, iconSize / 2},
					{"tall", tall, iconSize / 2, iconSize},
					{"large", large, iconSize, iconSize},
					{"the same size as a symbol's", same, iconSize, iconSize},
					{"with a symbol", both, iconSize, iconSize},
					{"disabled", dimmed, iconSize, iconSize},
					{"destructive", danger, iconSize, iconSize},
				} {
					if len(c.p.at) == 0 {
						t.Errorf("%d px: the %s picture was not drawn", size, c.name)
						continue
					}
					r := c.p.at[len(c.p.at)-1]
					if d := r.Width - c.w; d < -0.01 || d > 0.01 {
						t.Errorf("%d px: the %s picture is %v wide, want %v", size, c.name, r.Width, c.w)
					}
					if d := r.Height - c.h; d < -0.01 || d > 0.01 {
						t.Errorf("%d px: the %s picture is %v tall, want %v", size, c.name, r.Height, c.h)
					}
					if c.p.painted {
						t.Errorf("%d px: the %s picture was given a paint, which would replace an SVG's colours", size, c.name)
					}
					if !wholePixels(r) {
						t.Errorf("%d px: the %s picture is at %v, between pixels", size, c.name, r.Point)
					}
				}
				if d := tall.at[len(tall.at)-1].X - (columnX + iconSize/4); d < -1 || d > 1 {
					t.Errorf("%d px: a tall picture is %v off the column's middle", size, d)
				}
				// The words of the line with a picture and the line with a symbol
				// match pixel for pixel.
				line := func(i int) geom.Rect { return items[i].Bounds }
				lineOf := func(i int) image.Point {
					return image.Pt(int(line(i).X)+m.Space()+m.IconSizeSmall()+1, int(line(i).Y))
				}
				stretch := image.Pt(int(line(3).Width)-m.Space()-m.IconSizeSmall()-1, int(line(3).Height))
				if differ, drawn := sameStretch(img, lineOf(3), lineOf(4), stretch); differ != 0 || drawn == 0 {
					t.Errorf("%d px: the words of a picture's line and a symbol's differ in %d pixels, with %d drawn", size, differ, drawn)
				}
				// With both set, the line is the picture's alone.
				if differ, drawn := sameStretch(img, image.Pt(int(line(3).X), int(line(3).Y)), image.Pt(int(line(5).X), int(line(5).Y)),
					image.Pt(int(line(3).Width), int(line(3).Height))); differ != 0 || drawn == 0 {
					t.Errorf("%d px: a line with a symbol and a picture differs from one with the picture in %d pixels", size, differ)
				}
				// A destructive line leaves the picture's colours alone; a disabled
				// one dims them.
				middle := func(i int) color.Color {
					return img.At(int(line(i).X)+m.Space()+int(iconSize)/2, int(line(i).Y)+int(line(i).Height)/2)
				}
				if c := middle(8); !isLeadColour(c) {
					t.Errorf("%d px: the destructive line's picture is %v", size, c)
				}
				if c := middle(7); isLeadColour(c) {
					t.Errorf("%d px: the disabled line's picture is not dimmed: %v", size, c)
				}
				// A nil image leaves the symbol.
				r := line(6)
				noImage := 0
				for y := int(r.Y); y < int(r.Bottom()); y++ {
					for x := int(r.X) + m.Space(); x < int(r.X)+m.Space()+m.IconSizeSmall(); x++ {
						if !samePixel(img.At(x, y), img.At(int(r.X), y)) {
							noImage++
						}
					}
				}
				if noImage == 0 {
					t.Errorf("%d px: a line with a nil image drew no symbol", size)
				}
				// The screen reader hears the words.
				if items[3].Name != "The same words" {
					t.Errorf("%d px: a picture's line is read as %q", size, items[3].Name)
				}
			})
			s.CheckNamed()
		})
	}
}

// In a menu with no pictures, an option of a set draws its own symbol until it
// is chosen, when its mark takes the column: a bullet on the Windows form and a
// tick on the macOS form. It takes no symbol from its command, so a set of
// options made from commands stays as plain as its neighbours, whereas an
// ordinary line does. A line on for part of the selection draws no symbol on
// either form, and a screen reader is told the same in every case.
func TestAnOptionLineDrawsItsSymbolUntilItIsChosen(t *testing.T) {
	for _, form := range []kvitui.Form{kvitui.FormWindows, kvitui.FormMac} {
		t.Run(form.String(), func(t *testing.T) {
			run := func() {}
			var button *kvitui.Button
			s := uitest.Open(t, uitest.Options{Form: form}, func(ui *kvitui.UI) unison.Paneler {
				button = kvitui.NewButton(ui, "Move into")
				return kvitui.Left(button)
			})
			const (
				plain = iota
				ordinarySymbol
				optionSymbol
				chosenSymbol
				chosenBare
				ticked
				mixedSymbol
				mixedBare
				optionCommand
				optionCommandOwn
				ordinaryCommand
			)
			lines := []kvitui.MenuItem{
				plain:            {Text: "Words", Verbatim: true},
				ordinarySymbol:   {Text: "Words", Verbatim: true, Symbol: "folder"},
				optionSymbol:     {Text: "Words", Verbatim: true, Radio: true, Symbol: "folder"},
				chosenSymbol:     {Text: "Words", Verbatim: true, Radio: true, Checked: true, Symbol: "folder"},
				chosenBare:       {Text: "Words", Verbatim: true, Radio: true, Checked: true},
				ticked:           {Text: "Words", Verbatim: true, Checked: true},
				mixedSymbol:      {Text: "Words", Verbatim: true, Mixed: true, Symbol: "folder"},
				mixedBare:        {Text: "Words", Verbatim: true, Mixed: true},
				optionCommand:    {Radio: true, Command: &kvitui.Command{Name: "Words", Symbol: "folder", Run: run}},
				optionCommandOwn: {Radio: true, Symbol: "folder", Command: &kvitui.Command{Name: "Words", Symbol: "search", Run: run}},
				ordinaryCommand:  {Command: &kvitui.Command{Name: "Words", Symbol: "folder", Run: run}},
			}
			s.Do(func() { s.UI.ShowMenu(button, "Move into", lines) })
			s.WaitFor("the menu's lines", func() bool { return len(s.Nodes(role.MenuItem)) == len(lines) })
			items := s.Nodes(role.MenuItem)
			slices.SortFunc(items, func(a, b *accessibility.Node) int { return cmp.Compare(a.Bounds.Y, b.Bounds.Y) })
			img := s.Capture()
			s.Do(func() {
				m := s.UI.Interface
				column := func(i int) image.Point {
					return image.Pt(int(items[i].Bounds.X)+m.Space(), int(items[i].Bounds.Y))
				}
				size := image.Pt(m.IconSizeSmall(), int(items[plain].Bounds.Height))
				same := func(what string, a, b int) {
					t.Helper()
					if differ, drawn := sameStretch(img, column(a), column(b), size); differ != 0 || drawn == 0 {
						t.Errorf("%s: %d pixels differ from what it should match, with %d drawn", what, differ, drawn)
					}
				}
				blank := func(what string, i int) {
					t.Helper()
					if _, drawn := sameStretch(img, column(i), column(plain), size); drawn != 0 {
						t.Errorf("%s: the column has %d pixels drawn, want none", what, drawn)
					}
				}
				blank("a line with nothing to draw", plain)
				same("an unchosen option's symbol", optionSymbol, ordinarySymbol)
				same("the chosen option in place of a symbol", chosenSymbol, chosenBare)
				differ, drawn := sameStretch(img, column(chosenBare), column(ticked), size)
				if form == kvitui.FormMac && (differ != 0 || drawn == 0) {
					t.Errorf("the chosen option differs from a tick in %d pixels on the macOS form, with %d drawn", differ, drawn)
				}
				if form == kvitui.FormWindows && (differ == 0 || drawn == 0) {
					t.Errorf("the chosen option differs from a tick in %d pixels on the Windows form, with %d drawn", differ, drawn)
				}
				if form == kvitui.FormMac {
					same("a dash in place of a mixed line's symbol", mixedSymbol, mixedBare)
				} else {
					blank("a mixed line on the Windows form", mixedSymbol)
				}
				blank("an option made from a command with a symbol", optionCommand)
				same("an option's own symbol over its command's", optionCommandOwn, ordinarySymbol)
				same("an ordinary line made from a command with a symbol", ordinaryCommand, ordinarySymbol)
				for _, c := range []struct {
					name     string
					i        int
					hasCheck bool
					checked  check.Enum
				}{
					{"an unchosen option", optionSymbol, true, check.Off},
					{"the chosen option", chosenSymbol, true, check.On},
					{"a mixed line", mixedSymbol, true, check.Mixed},
					{"a plain line", plain, false, check.Off},
				} {
					if n := items[c.i]; n.Name != "Words" || n.HasCheck != c.hasCheck || n.Checked != c.checked {
						t.Errorf("%s is told to a screen reader as %+v", c.name, n)
					}
				}
			})
			s.CheckNamed()
		})
	}
}

// looksAndForms are Kvit's own look in each form and each system's look in the
// form of the same system.
var looksAndForms = []struct {
	look kvitui.Look
	form kvitui.Form
}{{kvitui.LookKvit, kvitui.FormWindows}, {kvitui.LookKvit, kvitui.FormMac},
	{kvitui.LookWindows, kvitui.FormWindows}, {kvitui.LookMac, kvitui.FormMac}}

// A menu with both a line with a picture and one that can have a mark has a
// column for each, so a marked line keeps its picture beside its mark: a ticked
// line, the chosen one of a set of options and one on for part of the selection.
// Every line's picture or symbol stands under the others' and its words under
// theirs, whatever its state, in every look and form and at every interface
// size. The mark is the one a menu with no pictures draws, in the same place, and
// the menu is as much wider as the words have moved.
func TestAMarkedLineKeepsItsPicture(t *testing.T) {
	const (
		plain = iota
		option
		chosen
		ticked
		mixed
		symbol
		chosenSymbol
		nothing
		chosenBare
		count
	)
	const words = "The same words, longer than the least width of a menu"
	for _, c := range looksAndForms {
		for _, size := range leadSizes {
			t.Run(fmt.Sprintf("%s look, %s form, %dpx", c.look, c.form, size), func(t *testing.T) {
				var button *kvitui.Button
				s := uitest.Open(t, uitest.Options{Look: c.look, Form: c.form, InterfaceSize: size}, func(ui *kvitui.UI) unison.Paneler {
					button = kvitui.NewButton(ui, "Show")
					return kvitui.Left(button)
				})
				// show opens the menu with its pictures, its marks or both, and
				// gives what it looks like, its box and its lines from the top.
				pictures := map[int]*recordedPicture{}
				show := func(pictured, marked bool) (image.Image, geom.Rect, []*accessibility.Node) {
					lines := make([]kvitui.MenuItem, count)
					for i := range lines {
						lines[i] = kvitui.MenuItem{Text: words, Verbatim: true}
						switch i {
						case plain, option, chosen, ticked, mixed:
							if pictured {
								pictures[i] = &recordedPicture{natural: geom.NewSize(16, 16)}
								lines[i].Picture = pictures[i]
							}
						case symbol, chosenSymbol:
							lines[i].Symbol = "folder"
						}
						if marked {
							lines[i].Radio = i == option || i == chosen || i == chosenSymbol || i == chosenBare
							lines[i].Checked = i == chosen || i == ticked || i == chosenSymbol || i == chosenBare
							lines[i].Mixed = i == mixed
						}
					}
					var hide func()
					s.Do(func() { hide = s.UI.ShowMenu(button, "Show", lines) })
					s.WaitFor("the menu's lines", func() bool { return len(s.Nodes(role.MenuItem)) == count })
					s.CheckNamed()
					items := s.Nodes(role.MenuItem)
					slices.SortFunc(items, func(a, b *accessibility.Node) int { return cmp.Compare(a.Bounds.Y, b.Bounds.Y) })
					img, box := s.Capture(), popupBox(s, 0)
					s.Do(hide)
					s.WaitFor("the menu to close", func() bool { return len(s.Nodes(role.MenuItem)) == 0 })
					return img, box, items
				}
				// at is where line i's picture was last drawn, from the menu's
				// left edge.
				at := func(i int) geom.Rect {
					if len(pictures[i].at) == 0 {
						t.Fatalf("line %d did not draw its picture", i)
					}
					return pictures[i].at[len(pictures[i].at)-1]
				}

				_, unmarkedBox, _ := show(true, false)
				alone := at(plain)
				bareImg, _, bareItems := show(false, true)
				img, box, items := show(true, true)

				column := at(plain)
				for _, i := range []int{option, chosen, ticked, mixed} {
					if got := at(i); got.X != column.X || got.Size != column.Size {
						t.Errorf("line %d's picture is at %v, %v, want %v, %v", i, got.X, got.Size, column.X, column.Size)
					}
				}
				moved := column.X - alone.X
				if moved < column.Width {
					t.Errorf("the marks move the pictures by %v, less than a picture's %v", moved, column.Width)
				}
				if got := box.Width - unmarkedBox.Width; got != moved {
					t.Errorf("the marks make the menu %v wider and move its words by %v", got, moved)
				}

				// The rest of a line, from its picture on, is the same whatever
				// its state, up to the menu's round corners.
				start := func(i int, x float32) image.Point { return image.Pt(int(box.X+x), int(items[i].Bounds.Y)) }
				rest := image.Pt(int(box.Width-column.X)-s.UI.Interface.Px(10), int(items[plain].Bounds.Height))
				for _, p := range [][2]int{{plain, option}, {plain, chosen}, {plain, ticked}, {plain, mixed}, {symbol, chosenSymbol}, {nothing, chosenBare}} {
					if differ, drawn := sameStretch(img, start(p[0], column.X), start(p[1], column.X), rest); differ != 0 || drawn == 0 {
						t.Errorf("line %d differs from line %d in %d pixels after its mark, with %d drawn", p[1], p[0], differ, drawn)
					}
				}

				// The mark's column, as far as a picture reaches where there is
				// no mark, against that of the menu with no pictures.
				mark := image.Pt(int(alone.Width), rest.Y)
				for i := range int(count) {
					a, b := start(i, alone.X), image.Pt(int(box.X+alone.X), int(bareItems[i].Bounds.Y))
					ground, differ, drawn := img.At(a.X, a.Y), 0, 0
					for y := range mark.Y {
						for x := range mark.X {
							pixel := img.At(a.X+x, a.Y+y)
							if !samePixel(pixel, bareImg.At(b.X+x, b.Y+y)) {
								differ++
							}
							if !samePixel(pixel, ground) {
								drawn++
							}
						}
					}
					has := i == chosen || i == ticked || i == chosenSymbol || i == chosenBare || i == mixed && c.form == kvitui.FormMac
					if (drawn > 0) != has {
						t.Errorf("line %d has %d pixels drawn in the marks' column, and a mark is wanted there: %v", i, drawn, has)
					}
					if has && differ != 0 {
						t.Errorf("line %d's mark differs in %d pixels from that of a menu with no pictures", i, differ)
					}
				}
				bullet, _ := sameStretch(img, start(chosen, alone.X), start(ticked, alone.X), mark)
				if (bullet > 0) != (c.form == kvitui.FormWindows) {
					t.Errorf("the chosen option's mark and a tick differ in %d pixels", bullet)
				}
				if n := items[chosen]; n.Name != words || !n.HasCheck || n.Checked != check.On {
					t.Errorf("the chosen option is told to a screen reader as %+v", n)
				}
			})
		}
	}
}

// An opened select draws the chosen option's picture under the others' and
// beside its mark, in every look and form and in the light and dark themes. A
// switch whose words say its state on the macOS form keeps no column for a tick
// it never has there.
func TestAnOpenedSelectKeepsTheChosenOptionsPicture(t *testing.T) {
	for _, c := range looksAndForms {
		for _, theme := range []string{tokens.Light, tokens.Dark} {
			t.Run(fmt.Sprintf("%s look, %s form, %s", c.look, c.form, theme), func(t *testing.T) {
				first, chosen := &recordedPicture{natural: geom.NewSize(16, 16)}, &recordedPicture{natural: geom.NewSize(16, 16)}
				var sel *kvitui.Select
				s := uitest.Open(t, uitest.Options{Look: c.look, Form: c.form, Theme: theme}, func(ui *kvitui.UI) unison.Paneler {
					sel = kvitui.NewSelect(ui, "Project",
						kvitui.Option{Value: "photo-sync", Label: "photo-sync", Picture: first},
						kvitui.Option{Value: "recipes", Label: "recipes", Picture: chosen})
					sel.Current = "recipes"
					return kvitui.Width(ui, kvitui.Px(260), sel)
				})
				s.Do(sel.Focus)
				s.Screen.KeyPress(unison.KeySpace, 0)
				s.WaitFor("the select's list", func() bool { return len(s.Nodes(role.MenuItem)) == 2 })
				img, box := s.Capture(), popupBox(s, 0)
				if len(first.at) == 0 || len(chosen.at) == 0 {
					t.Fatalf("the list drew the pictures %d and %d times", len(first.at), len(chosen.at))
				}
				a, b := first.at[len(first.at)-1], chosen.at[len(chosen.at)-1]
				if a.X != b.X || a.Size != b.Size {
					t.Errorf("the chosen option's picture is at %v and the other's at %v", b, a)
				}
				// Between the list's edge and the pictures, the chosen line has
				// its mark and the other has nothing.
				marks := func(r geom.Rect) (drawn int) {
					y0, y1 := int(box.Y+r.Y), int(box.Y+r.Bottom())
					for y := y0; y < y1; y++ {
						// The ground beside the picture, which a chosen line may have
						// of its own.
						ground := img.At(int(box.X+r.X)-1, y)
						for x := int(box.X) + 7; x < int(box.X+r.X); x++ {
							if !samePixel(img.At(x, y), ground) {
								drawn++
							}
						}
					}
					return drawn
				}
				if n := marks(b); n == 0 {
					t.Error("the chosen option has no mark beside its picture")
				}
				if n := marks(a); n != 0 {
					t.Errorf("the option not chosen has %d pixels drawn beside its picture", n)
				}
				s.Screen.KeyPress(unison.KeyEscape, 0)
				s.WaitFor("the list to close", func() bool { return len(s.Nodes(role.MenuItem)) == 0 })

				var widths [2]float32
				for i, line := range []kvitui.MenuItem{{Text: "Hide the archive"}, {TurnOn: "Show the archive", TurnOff: "Hide the archive", Text: "Archive", Checked: true}} {
					lines := []kvitui.MenuItem{line, {Text: "A project with a name of some length", Verbatim: true, Picture: first}}
					var hide func()
					s.Do(func() { hide = s.UI.ShowMenu(sel, "Project", lines) })
					s.Sync()
					widths[i] = popupBox(s, 0).Width
					s.Do(hide)
					s.Sync()
				}
				if wider := widths[1] > widths[0]; wider != (c.form == kvitui.FormWindows) {
					t.Errorf("with a switch the menu is %v wide, and %v without", widths[1], widths[0])
				}
			})
		}
	}
}

// On the Windows form the chosen option's bullet is a solid dot in the accent,
// large enough to find while scanning the column of marks: at least half the
// column's width at every interface size, round, and in the column's middle.
func TestTheChosenOptionsBulletIsLargeEnoughToSee(t *testing.T) {
	for _, theme := range tokens.BuiltInThemes() {
		for _, size := range []int{tokens.MinInterfaceSize, tokens.DefaultInterfaceSize, tokens.MaxInterfaceSize} {
			t.Run(fmt.Sprintf("%s-%d", theme, size), func(t *testing.T) {
				var button *kvitui.Button
				s := uitest.Open(t, uitest.Options{Theme: theme, InterfaceSize: size}, func(ui *kvitui.UI) unison.Paneler {
					button = kvitui.NewButton(ui, "Move into")
					return kvitui.Left(button)
				})
				lines := []kvitui.MenuItem{
					{Text: "Chosen", Verbatim: true, Radio: true, Checked: true},
					{Text: "Other", Verbatim: true, Radio: true},
				}
				s.Do(func() { s.UI.ShowMenu(button, "Move into", lines) })
				s.WaitFor("the menu's lines", func() bool { return len(s.Nodes(role.MenuItem)) == len(lines) })
				items := s.Nodes(role.MenuItem)
				slices.SortFunc(items, func(a, b *accessibility.Node) int { return cmp.Compare(a.Bounds.Y, b.Bounds.Y) })
				img := s.Capture()
				s.Do(func() {
					m, line := s.UI.Interface, items[0].Bounds
					column := m.IconSizeSmall()
					x0 := int(line.X) + m.Space()
					ground := img.At(x0, int(line.Y)+1)
					left, right, top, bottom := math.MaxInt, -1, math.MaxInt, -1
					// Across the column and past it, up to where the words start,
					// and the line's whole height.
					for y := int(line.Y); y < int(line.Bottom()); y++ {
						for x := int(line.X); x < x0+column+m.Space(); x++ {
							if !samePixel(img.At(x, y), ground) {
								left, right = min(left, x), max(right, x)
								top, bottom = min(top, y), max(bottom, y)
							}
						}
					}
					if right < 0 {
						t.Fatal("the chosen line has no bullet")
					}
					wide, high := right-left+1, bottom-top+1
					if wide*2 < column || high*2 < column {
						t.Errorf("the bullet is %d by %d in a column %d wide", wide, high, column)
					}
					if wide != high {
						t.Errorf("the bullet is %d by %d, not round", wide, high)
					}
					middleX, middleY := float64(left+right+1)/2, float64(top+bottom+1)/2
					if want := float64(x0) + float64(column)/2; math.Abs(middleX-want) > 1 {
						t.Errorf("the bullet's middle is at x %v, the column's at %v", middleX, want)
					}
					if want := float64(line.Y) + float64(line.Height)/2; math.Abs(middleY-want) > 1 {
						t.Errorf("the bullet's middle is at y %v, the line's at %v", middleY, want)
					}
					accent := kvitui.Color(s.UI.Theme.Tokens().Accent)
					if c := img.At((left+right)/2, (top+bottom)/2); !samePixel(c, accent) {
						t.Errorf("the bullet's middle is %v, the accent is %v", c, accent)
					}
				})
				s.CheckNamed()
			})
		}
	}
}

// A select's options draw their pictures and symbols on their lines in its
// list, as a set of options in a menu does: an option its picture or its symbol,
// one with neither nothing, and the chosen option its bullet on the Windows form
// and its tick on the macOS form in the column before its picture. A screen
// reader is told each line's words alone. The closed select, in its field,
// compact, plain and fused forms, draws the same pixels as one whose options
// have neither, so its words stand where a plain select's always have.
func TestASelectsOptionsDrawTheirPicturesInItsList(t *testing.T) {
	for _, form := range []kvitui.Form{kvitui.FormWindows, kvitui.FormMac} {
		t.Run(form.String(), func(t *testing.T) {
			picture := &recordedPicture{natural: geom.NewSize(16, 16)}
			chosen := &recordedPicture{natural: geom.NewSize(16, 16)}
			const (
				hasPicture = iota
				hasSymbol
				hasNeither
				isChosen
			)
			decorated := []kvitui.Option{
				hasPicture: {Value: "picture", Label: "Has a picture", Picture: picture},
				hasSymbol:  {Value: "symbol", Label: "Has a symbol", Symbol: "folder"},
				hasNeither: {Value: "neither", Label: "Has neither"},
				isChosen:   {Value: "chosen", Label: "Chosen", Picture: chosen, Symbol: "folder"},
			}
			bare := make([]kvitui.Option, len(decorated))
			for i, o := range decorated {
				bare[i] = kvitui.Option{Value: o.Value, Label: o.Label}
			}
			type pair struct {
				form          string
				with, without unison.Paneler
			}
			var pairs []pair
			var field *kvitui.Select
			s := uitest.Open(t, uitest.Options{Form: form}, func(ui *kvitui.UI) unison.Paneler {
				choice := func(options []kvitui.Option, how func(*kvitui.Select)) *kvitui.Select {
					c := kvitui.NewSelect(ui, "Move to", options...)
					c.Current = "chosen"
					how(c)
					return c
				}
				fused := func(options []kvitui.Option) *kvitui.ChoiceButton {
					c := kvitui.NewChoiceButton(ui, "Move", "Where to", options...)
					c.Current = "chosen"
					return c
				}
				asField := func(*kvitui.Select) {}
				compact := func(c *kvitui.Select) { c.Compact, c.Symbol = true, "calendar" }
				plain := func(c *kvitui.Select) { c.Plain = true }
				field = choice(decorated, asField)
				pairs = []pair{
					{"field", kvitui.Width(ui, kvitui.Px(200), field), kvitui.Width(ui, kvitui.Px(200), choice(bare, asField))},
					{"compact", kvitui.Left(choice(decorated, compact)), kvitui.Left(choice(bare, compact))},
					{"plain", kvitui.Width(ui, kvitui.Px(200), choice(decorated, plain)), kvitui.Width(ui, kvitui.Px(200), choice(bare, plain))},
					{"fused", kvitui.Left(fused(decorated)), kvitui.Left(fused(bare))},
				}
				// A button first takes the focus the window gives its first
				// control, which a field select would draw as its edge.
				children := []unison.Paneler{kvitui.Left(kvitui.NewButton(ui, "First"))}
				for _, p := range pairs {
					children = append(children, p.with, p.without)
				}
				return kvitui.Column(ui, kvitui.Px(12), children...)
			})
			s.Screen.MouseMove(geom.NewPoint(1400, 900), 0)
			s.Sync()

			img := s.Capture()
			for _, p := range pairs {
				a, b := rootRect(p.with), rootRect(p.without)
				if a.Size != b.Size {
					t.Errorf("the closed %s select is %v with pictures and %v without", p.form, a.Size, b.Size)
					continue
				}
				size := image.Pt(int(a.Width), int(a.Height))
				if differ, drawn := sameStretch(img, image.Pt(int(a.X), int(a.Y)), image.Pt(int(b.X), int(b.Y)), size); differ != 0 || drawn == 0 {
					t.Errorf("the closed %s select differs in %d pixels from one with no pictures, with %d drawn", p.form, differ, drawn)
				}
			}
			if len(picture.at) != 0 || len(chosen.at) != 0 {
				t.Errorf("the closed selects drew their options' pictures %d and %d times", len(picture.at), len(chosen.at))
			}
			if n := s.Node(field); n == nil || n.Name != "Move to" || n.Value != "Chosen" {
				t.Errorf("the closed select is told to a screen reader as %+v", n)
			}

			// The list, and what the menu was given for each line.
			box := rootRect(field)
			s.Screen.Click(geom.NewPoint(box.X+box.Width/2, box.Y+box.Height/2))
			s.WaitFor("the select's list", func() bool { return len(s.Nodes(role.MenuItem)) == len(decorated) })
			s.Do(func() {
				menus := s.Window.ShownMenus()
				if len(menus) != 1 || len(menus[0].Items) != len(decorated) {
					t.Fatalf("the select opened %+v", menus)
				}
				for i, it := range menus[0].Items {
					o := decorated[i]
					if it.Symbol != o.Symbol || it.Picture != o.Picture || !it.Radio || it.Checked != (i == isChosen) {
						t.Errorf("the line for %q is %+v", o.Label, it)
					}
				}
			})
			lines := s.Nodes(role.MenuItem)
			slices.SortFunc(lines, func(a, b *accessibility.Node) int { return cmp.Compare(a.Bounds.Y, b.Bounds.Y) })
			for i, n := range lines {
				want := check.Off
				if i == isChosen {
					want = check.On
				}
				if n.Name != decorated[i].Label || !n.HasCheck || n.Checked != want {
					t.Errorf("the line for %q is told to a screen reader as %+v", decorated[i].Label, n)
				}
			}
			list := s.Capture()

			// What the same lines draw in a menu of MenuItems, to hold the
			// select's lines against.
			s.Screen.KeyPress(unison.KeyEscape, 0)
			s.WaitFor("the list to close", func() bool { return len(s.Nodes(role.MenuItem)) == 0 })
			const (
				refSymbol = iota
				refChosen
				refTick
			)
			reference := []kvitui.MenuItem{
				refSymbol: {Text: "Has a symbol", Verbatim: true, Symbol: "folder"},
				refChosen: {Text: "Chosen", Verbatim: true, Radio: true, Checked: true},
				refTick:   {Text: "Chosen", Verbatim: true, Checked: true},
			}
			s.Do(func() { s.UI.ShowMenu(field, "Move to", reference) })
			s.WaitFor("the reference menu", func() bool { return len(s.Nodes(role.MenuItem)) == len(reference) })
			refLines := s.Nodes(role.MenuItem)
			slices.SortFunc(refLines, func(a, b *accessibility.Node) int { return cmp.Compare(a.Bounds.Y, b.Bounds.Y) })
			ref := s.Capture()

			s.Do(func() {
				m := s.UI.Interface
				column := func(n *accessibility.Node) image.Point {
					return image.Pt(int(n.Bounds.X)+m.Space(), int(n.Bounds.Y))
				}
				size := image.Pt(m.IconSizeSmall(), int(lines[0].Bounds.Height))
				// The list has a column for marks, and the one for pictures and
				// symbols comes after it. The reference menu has the one column.
				afterMarks := image.Pt(m.Px(30)-m.Space(), 0)
				// across compares a column of the select's list with that of the
				// reference menu.
				across := func(what string, a image.Point, refLine int) {
					t.Helper()
					b := column(refLines[refLine])
					differ, drawn := 0, 0
					ground := list.At(a.X, a.Y)
					for y := range size.Y {
						for x := range size.X {
							pa := list.At(a.X+x, a.Y+y)
							if !samePixel(pa, ref.At(b.X+x, b.Y+y)) {
								differ++
							}
							if !samePixel(pa, ground) {
								drawn++
							}
						}
					}
					if differ != 0 || drawn == 0 {
						t.Errorf("%s: %d pixels differ from what it should match, with %d drawn", what, differ, drawn)
					}
				}
				for _, i := range []int{hasPicture, isChosen} {
					middle := column(lines[i]).Add(afterMarks).Add(image.Pt(m.IconSizeSmall()/2, int(lines[i].Bounds.Height)/2))
					if c := list.At(middle.X, middle.Y); !isLeadColour(c) {
						t.Errorf("the middle of the picture's column is %v on the line for %q", c, decorated[i].Label)
					}
				}
				across("the unchosen option's symbol", column(lines[hasSymbol]).Add(afterMarks), refSymbol)
				blank := func(what string, a image.Point) {
					t.Helper()
					if _, drawn := sameStretch(list, a, a, size); drawn != 0 {
						t.Errorf("%s has %d pixels drawn in its column, want none", what, drawn)
					}
				}
				blank("the option with neither", column(lines[hasNeither]).Add(afterMarks))
				for _, i := range []int{hasPicture, hasSymbol, hasNeither} {
					blank("the mark of an unchosen option", column(lines[i]))
				}
				across("the chosen option's mark", column(lines[isChosen]), refChosen)
				differ, drawn := sameStretch(ref, column(refLines[refChosen]), column(refLines[refTick]), size)
				if form == kvitui.FormWindows && (differ == 0 || drawn == 0) {
					t.Errorf("the chosen option's mark differs from a tick in %d pixels on the Windows form, with %d drawn", differ, drawn)
				}
				if form == kvitui.FormMac && (differ != 0 || drawn == 0) {
					t.Errorf("the chosen option's mark differs from a tick in %d pixels on the macOS form, with %d drawn", differ, drawn)
				}
			})
			s.CheckNamed()
		})
	}
}

// With ShowPicture, the closed select draws the chosen option's picture before
// its words in the field, the compact and the plain form, in every look and at
// the smallest and largest interface sizes: where the words would start, halfway
// down, at the size of a symbol beside words with its shape kept, and the words
// after it, drawn as they are without it. The compact form is wider by it, or
// draws it in place of its Symbol. A chosen option with no picture is drawn
// pixel for pixel as without ShowPicture, a disabled select dims the picture,
// and a screen reader is told the same.
func TestAClosedSelectDrawsItsChosenOptionsPicture(t *testing.T) {
	forms := []struct {
		name string
		how  func(*kvitui.Select)
	}{
		{"field", func(*kvitui.Select) {}},
		{"compact", func(c *kvitui.Select) { c.Compact = true }},
		{"compact with a symbol", func(c *kvitui.Select) { c.Compact, c.Symbol = true, "calendar" }},
		{"plain", func(c *kvitui.Select) { c.Plain = true }},
	}
	for _, look := range []kvitui.Look{kvitui.LookKvit, kvitui.LookWindows, kvitui.LookMac} {
		for _, size := range leadSizes {
			t.Run(fmt.Sprintf("%s look at %d", look, size), func(t *testing.T) {
				type drawing struct {
					pictured, dimmed        *kvitui.Select
					bare, unset, unsetBare  *kvitui.Select
					picture, tall, dimmedBy *recordedPicture
				}
				drawings := make([]drawing, len(forms))
				s := uitest.Open(t, uitest.Options{Look: look, InterfaceSize: size, Height: 2600}, func(ui *kvitui.UI) unison.Paneler {
					// A button first takes the focus the window gives its first
					// control, which a field select would draw as its edge.
					children := []unison.Paneler{kvitui.Left(kvitui.NewButton(ui, "First"))}
					for i, form := range forms {
						d := &drawings[i]
						choice := func(show bool, current string) (*kvitui.Select, *recordedPicture, *recordedPicture) {
							wide, tall := &recordedPicture{natural: geom.NewSize(64, 32)}, &recordedPicture{natural: geom.NewSize(20, 40)}
							c := kvitui.NewSelect(ui, "Run with",
								kvitui.Option{Value: "wide", Label: "claude-code", Picture: wide},
								kvitui.Option{Value: "tall", Label: "codex", Picture: tall},
								kvitui.Option{Value: "none", Label: "claude-code", Symbol: "folder"})
							c.ShowPicture, c.Current = show, current
							form.how(c)
							if c.Compact {
								children = append(children, kvitui.Left(c))
							} else {
								children = append(children, kvitui.Width(ui, kvitui.Px(200), c))
							}
							return c, wide, tall
						}
						d.pictured, d.picture, d.tall = choice(true, "wide")
						d.bare, _, _ = choice(false, "wide")
						d.unset, _, _ = choice(true, "none")
						d.unsetBare, _, _ = choice(false, "none")
						d.dimmed, d.dimmedBy, _ = choice(true, "wide")
						d.dimmed.SetEnabled(false)
					}
					return kvitui.Column(ui, kvitui.Px(4), children...)
				})
				s.Screen.MouseMove(geom.NewPoint(1490, 2590), 0)
				s.Sync()
				img := s.Capture()
				m := s.UI.Interface
				for i, form := range forms {
					d := drawings[i]
					side, gap, pad := m.IconSizeSmall(), m.SpaceNear(), m.SpaceNear()
					switch {
					case d.pictured.Compact:
						pad = m.SpaceLoose()
					case d.pictured.Plain:
						pad = kvitui.PlainSelectInset.Of(s.UI)
					case look != kvitui.LookKvit:
						l := tokens.WindowsMetrics()
						if look == kvitui.LookMac {
							l = tokens.MacMetrics()
						}
						side, gap, pad = m.Px(l.IconSize), m.Px(l.IconGap), m.Px(l.SelectPadding)
					}
					box, bare := rootRect(d.pictured), rootRect(d.bare)
					if len(d.picture.at) == 0 {
						t.Errorf("%s: the chosen option's picture is not drawn", form.name)
						continue
					}
					at := d.picture.at[0]
					if at.Width != float32(side) || math.Abs(float64(at.Height-at.Width/2)) > 1 || !wholePixels(at) {
						t.Errorf("%s: a picture twice as wide as tall is drawn in %v, want %d wide", form.name, at, side)
					}
					// A Windows or a Mac field stands above its shadow, by a pixel.
					if at.X != float32(pad) || math.Abs(float64(at.CenterY()-box.Height/2)) > float64(m.Px(1))+0.5 {
						t.Errorf("%s: the picture is drawn in %v of %v, want it %d in and halfway down", form.name, at, box.Size, pad)
					}
					if d.picture.painted {
						t.Errorf("%s: the picture is drawn with a paint, which replaces an SVG's colours", form.name)
					}
					if len(d.tall.at) != 0 {
						t.Errorf("%s: a picture of an option not chosen is drawn", form.name)
					}

					// The words are the ones without a picture, moved along.
					before := 0
					if form.name == "compact with a symbol" {
						before = side + gap
					}
					words := image.Pt(m.Px(36), int(box.Height)-2*m.Px(6))
					with := image.Pt(int(box.X)+pad+side+gap, int(box.Y)+m.Px(6))
					without := image.Pt(int(bare.X)+pad+before, int(bare.Y)+m.Px(6))
					if differ, drawn := sameStretch(img, with, without, words); differ != 0 || drawn == 0 {
						t.Errorf("%s: the words after the picture differ in %d pixels from those without, with %d drawn", form.name, differ, drawn)
					}
					if want := bare.Width + float32(side+gap-before); d.pictured.Compact && math.Abs(float64(box.Width-want)) > 0.01 {
						t.Errorf("%s: %v wide with a picture, want %v", form.name, box.Width, want)
					}

					unset, unsetBare := rootRect(d.unset), rootRect(d.unsetBare)
					if unset.Size != unsetBare.Size {
						t.Errorf("%s: with no picture to show it is %v, want %v", form.name, unset.Size, unsetBare.Size)
					} else if differ, drawn := sameStretch(img, image.Pt(int(unset.X), int(unset.Y)), image.Pt(int(unsetBare.X), int(unsetBare.Y)),
						image.Pt(int(unset.Width), int(unset.Height))); differ != 0 || drawn == 0 {
						t.Errorf("%s: with no picture to show it differs in %d pixels, with %d drawn", form.name, differ, drawn)
					}

					off := rootRect(d.dimmed)
					if len(d.dimmedBy.at) == 0 {
						t.Errorf("%s: a disabled select does not draw the picture", form.name)
					} else {
						in := d.dimmedBy.at[0].Center()
						if c := img.At(int(off.X+in.X), int(off.Y+in.Y)); isLeadColour(c) || samePixel(c, img.At(int(off.X)+pad/2, int(off.Y+off.Height/2))) {
							t.Errorf("%s: a disabled select's picture is %v", form.name, c)
						}
					}

					a, b := s.Node(d.pictured), s.Node(d.bare)
					if a == nil || b == nil || a.Role != b.Role || a.Name != b.Name || a.Value != b.Value || a.Description != b.Description {
						t.Errorf("%s: a screen reader is told %+v with a picture and %+v without", form.name, a, b)
					}
				}
				s.CheckNamed()
			})
		}
	}
}

// Words too long for the room a picture leaves them are cut short before the
// select's arrow, however narrow the select is made, and a plain select then
// shows them whole where the pointer rests.
func TestASelectsWordsAreCutToTheRoomAPictureLeaves(t *testing.T) {
	const long = "The household accounts archive"
	for _, look := range []kvitui.Look{kvitui.LookKvit, kvitui.LookWindows, kvitui.LookMac} {
		for _, plain := range []bool{false, true} {
			for _, width := range []int{120, 1} {
				t.Run(fmt.Sprintf("%s look, plain %v, %d wide", look, plain, width), func(t *testing.T) {
					var c *kvitui.Select
					s := uitest.Open(t, uitest.Options{Look: look}, func(ui *kvitui.UI) unison.Paneler {
						c = kvitui.NewSelect(ui, "Folder", kvitui.Option{Value: "long", Label: long, Picture: &recordedPicture{natural: geom.NewSize(16, 16)}})
						c.Plain, c.ShowPicture = plain, true
						// No wider than it has to be, where the width is 1.
						least, _, _ := c.Sizes(geom.Size{})
						return kvitui.Column(ui, kvitui.Px(4), kvitui.Left(kvitui.NewButton(ui, "First")),
							kvitui.Width(ui, kvitui.Px(max(width, int(least.Width))), c))
					})
					box := rootRect(c)
					var words string
					var where, arrow geom.Rect
					for w, r := range drawn(s) {
						if !r.Center().In(box) {
							continue
						}
						if arrow.Empty() || r.X > arrow.X {
							words, where, arrow = w, arrow, r
						} else {
							where = r
						}
					}
					if where.Empty() || arrow.Empty() {
						t.Fatalf("the select draws words in %v and an arrow in %v (%q)", where, arrow, words)
					}
					if where.Right() > arrow.X {
						t.Errorf("the words reach %v, past the arrow at %v", where.Right(), arrow.X)
					}
					if _, whole := drawn(s)[long]; whole {
						t.Error("the words are not cut")
					}
				})
			}
		}
	}
}

// A compact select is as wide as what it shows, so it is laid out again when
// another option is chosen, with a picture or without one.
func TestACompactSelectIsAsWideAsItsChoice(t *testing.T) {
	var c *kvitui.Select
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		c = kvitui.NewSelect(ui, "Run with",
			kvitui.Option{Value: "short", Label: "codex"},
			kvitui.Option{Value: "pictured", Label: "codex", Picture: &recordedPicture{natural: geom.NewSize(16, 16)}},
			kvitui.Option{Value: "long", Label: "codex on the build machine"})
		c.Compact, c.ShowPicture = true, true
		return kvitui.Column(ui, kvitui.Px(4), kvitui.Left(c))
	})
	width := func(value string) float32 {
		s.Do(func() { c.Choose(value) })
		s.Sync()
		var w float32
		s.Do(func() { w = c.FrameRect().Width })
		return w
	}
	short, pictured, long := width("short"), width("pictured"), width("long")
	if want := short + float32(s.UI.Interface.IconSizeSmall()+s.UI.Interface.SpaceNear()); math.Abs(float64(pictured-want)) > 0.01 {
		t.Errorf("with a picture the select is %v wide, want %v", pictured, want)
	}
	if long <= pictured || width("short") != short {
		t.Errorf("the select is %v wide with long words and %v with short ones", long, width("short"))
	}
}

// A picture given as InkPicture is drawn in the ink's colour in every theme and
// look, whatever colours it has itself, and in the colour of the words beside
// it where a look gives those one colour: on the Mac look's lit menu line, and
// in a plain select in a selected row until the select has a ground of its own.
// It is dimmed where a picture is, and a nil one counts as no picture.
func TestAPictureInOneInkFollowsTheWordsBesideIt(t *testing.T) {
	for _, look := range []kvitui.Look{kvitui.LookKvit, kvitui.LookWindows, kvitui.LookMac} {
		for _, theme := range []string{tokens.Light, tokens.Dark, tokens.HighContrast} {
			t.Run(fmt.Sprintf("%s look, %s", look, theme), func(t *testing.T) {
				square := func() *recordedPicture { return &recordedPicture{natural: geom.NewSize(16, 16)} }
				inField, inDanger, inRow, dimmed, onLine, onOther := square(), square(), square(), square(), square(), square()
				var field, danger, plain, off *kvitui.Select
				var row *kvitui.ListRow
				var button *kvitui.Button
				s := uitest.Open(t, uitest.Options{Look: look, Theme: theme}, func(ui *kvitui.UI) unison.Paneler {
					choice := func(p unison.Drawable, ink kvitui.Ink) *kvitui.Select {
						c := kvitui.NewSelect(ui, "Run with", kvitui.Option{Value: "orbit", Label: "Orbit", Picture: kvitui.InkPicture(p, ink)})
						c.ShowPicture = true
						return c
					}
					field, danger = choice(inField, nil), choice(inDanger, kvitui.InkDanger)
					plain, off = choice(inRow, kvitui.InkTextPrimary), choice(dimmed, kvitui.InkTextPrimary)
					plain.Plain, off.Plain = true, true
					off.SetEnabled(false)
					row = kvitui.NewListRow(ui, plain, off)
					row.Label, row.Interactive, row.Selected = "Codex", true, true
					button = kvitui.NewButton(ui, "Close")
					return kvitui.Width(ui, kvitui.Px(400), kvitui.Column(ui, kvitui.Px(4), button, field, danger, row))
				})
				tk := themeIn(look, theme)
				rowWords, lineWords := tk.TextPrimary, tk.TextPrimary
				if look != kvitui.LookKvit {
					c := tokens.WindowsColors(theme, tk)
					if look == kvitui.LookMac {
						c = tokens.MacColors(theme, tk)
					}
					if c.OnRowLit.Shown() {
						rowWords = c.OnRowLit.Color
					}
					if c.OnMenuLit.Shown() {
						lineWords = c.OnMenuLit.Color
					}
				}
				in := func(what string, c *kvitui.Select, p *recordedPicture, want palette.Color) {
					t.Helper()
					s.Sync()
					if len(p.at) == 0 || p.painted {
						t.Fatalf("%s: drawn %d times, with a paint: %v", what, len(p.at), p.painted)
					}
					at := p.at[len(p.at)-1].Center()
					if got := colourAt(s, c, at.X, at.Y); !sameColour(got, want) {
						t.Errorf("%s: the picture is %s, want %s", what, got, want)
					}
				}
				in("a field", field, inField, tk.TextPrimary)
				in("a field in another ink", danger, inDanger, tk.Danger)
				s.Do(row.Focus)
				in("a plain select in the selected row", plain, inRow, rowWords)
				s.Sync()
				at := dimmed.at[len(dimmed.at)-1]
				ground := colourAt(s, off, at.X-2, at.CenterY())
				want := tokens.Tint{Color: rowWords, Share: 0.4}.Over(ground)
				if got := colourAt(s, off, at.CenterX(), at.CenterY()); palette.DeltaE(got, want) > 1.5 {
					t.Errorf("a disabled select in the selected row: the picture is %s, want about %s", got, want)
				}
				s.Screen.MouseMove(s.Screen.PanelCenter(plain), 0)
				in("a plain select under the pointer", plain, inRow, tk.TextPrimary)

				s.Do(func() {
					s.UI.ShowMenu(button, "Run with", []kvitui.MenuItem{
						{Text: "Orbit", Verbatim: true, Picture: kvitui.InkPicture(onLine, kvitui.InkTextPrimary)},
						{Text: "Comet", Verbatim: true, Picture: kvitui.InkPicture(onOther, kvitui.InkTextPrimary)}})
				})
				s.WaitFor("the menu", func() bool { return len(s.Nodes(role.MenuItem)) == 2 })
				lines := s.Nodes(role.MenuItem)
				slices.SortFunc(lines, func(a, b *accessibility.Node) int { return cmp.Compare(a.Bounds.Y, b.Bounds.Y) })
				s.Screen.MouseMove(lines[0].Bounds.Center(), 0)
				s.Sync()
				if len(onLine.at) == 0 || len(onOther.at) == 0 {
					t.Fatal("the menu does not draw its lines' pictures")
				}
				img, menu := s.Capture(), popupBox(s, 0).Point
				for _, l := range []struct {
					name string
					p    *recordedPicture
					want palette.Color
				}{{"lit", onLine, lineWords}, {"other", onOther, tk.TextPrimary}} {
					at := l.p.at[len(l.p.at)-1].Center().Add(menu)
					if got := pixel(img, int(at.X), int(at.Y)); !sameColour(got, l.want) {
						t.Errorf("on the menu's %s line the picture is %s, want %s", l.name, got, l.want)
					}
				}
			})
		}
	}
	var none *unison.Image
	if kvitui.InkPicture(nil, nil) != nil || kvitui.InkPicture(none, kvitui.InkTextPrimary) != nil {
		t.Error("a nil picture in one ink counts as a picture")
	}
}

// A segment draws its option's picture before its words, the two centred
// together, chosen or not, in every look and at the smallest and largest
// interface sizes: at the size and with the gap a closed select's has, its
// shape kept. The segment is wider by the picture and the gap, one narrower
// than the least width included, and the strip keeps its height. In one strip
// an option without a picture has the segment it has in a strip with none, and
// so has one whose picture is a loader's nil image. A screen reader is told
// the same either way.
func TestASegmentDrawsItsOptionsPictureBeforeItsWords(t *testing.T) {
	for _, look := range []kvitui.Look{kvitui.LookKvit, kvitui.LookWindows, kvitui.LookMac} {
		for _, size := range leadSizes {
			t.Run(fmt.Sprintf("%s look at %d", look, size), func(t *testing.T) {
				wide, tall := &recordedPicture{natural: geom.NewSize(64, 32)}, &recordedPicture{natural: geom.NewSize(20, 40)}
				var none *unison.Image
				pictures := []unison.Drawable{nil, wide, tall, none}
				labels := []string{"Every agent", "claude-code", "Me", "Codex"}
				var pictured, bare *kvitui.Segmented
				s := uitest.Open(t, uitest.Options{Look: look, InterfaceSize: size}, func(ui *kvitui.UI) unison.Paneler {
					strip := func(show bool) *kvitui.Segmented {
						options := make([]kvitui.Option, len(labels))
						for i, l := range labels {
							options[i] = kvitui.Option{Value: l, Label: l}
							if show {
								options[i].Picture = pictures[i]
							}
						}
						return kvitui.NewSegmented(ui, "Rules for", options...)
					}
					pictured, bare = strip(true), strip(false)
					return kvitui.Column(ui, kvitui.Px(4), kvitui.Left(pictured), kvitui.Left(bare))
				})
				m := s.UI.Interface
				side, gap := m.IconSizeSmall(), m.SpaceNear()
				if look != kvitui.LookKvit {
					l := tokens.WindowsMetrics()
					if look == kvitui.LookMac {
						l = tokens.MacMetrics()
					}
					side, gap = m.Px(l.IconSize), m.Px(l.IconGap)
				}
				// wordsIn is where a segment's words are drawn, from its top left.
				wordsIn := func(p *unison.Panel) geom.Rect {
					var lines []text.DrawnLine
					s.Do(func() {
						text.RecordLines(func(l text.DrawnLine) { lines = append(lines, l) })
						s.Window.MarkForRedraw()
					})
					s.Sync()
					var where geom.Rect
					s.Do(func() {
						text.RecordLines(nil)
						box := rootRect(p)
						for _, l := range lines {
							if l.Where.Center().In(box) {
								where = geom.NewRect(l.Where.X-box.X, l.Where.Y-box.Y, l.Where.Width, l.Where.Height)
							}
						}
					})
					return where
				}
				for _, chosen := range labels {
					s.Do(func() { pictured.Choose(chosen); bare.Choose(chosen) })
					s.Do(func() { kvitui.Relayout(pictured, true); kvitui.Relayout(bare, true) })
					s.Sync()
					if a, b := pictured.FrameRect().Height, bare.FrameRect().Height; a != b {
						t.Errorf("with %q chosen the strip is %v tall with pictures and %v without", chosen, a, b)
					}
					for i, label := range labels {
						what := fmt.Sprintf("%q with %q chosen", label, chosen)
						with, without := pictured.Children()[i], bare.Children()[i]
						words, bareWords := wordsIn(with), wordsIn(without)
						if words.Empty() || words.Size != bareWords.Size {
							t.Errorf("%s: the words are drawn in %v, and in %v without a picture", what, words, bareWords)
						}
						room := with.FrameRect().Width - without.FrameRect().Width
						p, ok := pictures[i].(*recordedPicture)
						if !ok {
							if room != 0 || words != bareWords {
								t.Errorf("%s: with no picture it is %v wider, its words in %v rather than %v", what, room, words, bareWords)
							}
							continue
						}
						if math.Abs(float64(room)-float64(side+gap)) > 0.01 {
							t.Errorf("%s: %v wider with a picture, want %d", what, room, side+gap)
						}
						if len(p.at) == 0 || p.painted {
							t.Fatalf("%s: the picture is drawn %d times, with a paint: %v", what, len(p.at), p.painted)
						}
						at := p.at[len(p.at)-1]
						if long := max(at.Width, at.Height); long != float32(side) ||
							math.Abs(float64(at.Width/at.Height-p.natural.Width/p.natural.Height)) > 0.01 {
							t.Errorf("%s: a picture of %v is drawn in %v, want it to fit %d square", what, p.natural, at, side)
						}
						// The box the picture is fitted in is a gap before the words,
						// and halfway down with them, to the pixel each is moved to.
						if d := words.X - float32(gap) - float32(side)/2 - at.CenterX(); d < -0.01 || d > 1.01 {
							t.Errorf("%s: the picture is in %v and the words in %v, want %d between", what, at, words, gap)
						}
						if d := at.CenterY() - words.CenterY(); d < -1.51 || d > 1.51 {
							t.Errorf("%s: the picture's middle is %v off the words'", what, d)
						}
						if before, after := words.X-float32(side+gap), with.FrameRect().Width-words.Right(); math.Abs(float64(before-after)) > 0.02 {
							t.Errorf("%s: %v before the picture and %v after the words, want the same", what, before, after)
						}
					}
				}
				for i, label := range labels {
					a, b := s.Node(pictured.Children()[i]), s.Node(bare.Children()[i])
					if a == nil || b == nil || a.Role != b.Role || a.Name != b.Name || a.Value != b.Value || a.Description != b.Description {
						t.Errorf("%q: a screen reader is told %+v with a picture and %+v without", label, a, b)
					}
				}
				s.CheckNamed()
			})
		}
	}
}

// A picture given as InkPicture has the colour of its segment's words in every
// theme and look, whatever its own ink: on the chosen segment, which is the
// accent in Kvit's own look, on another, under the pointer, pressed and
// disabled. A picture with colours of its own keeps them in all of those, and is
// dimmed on a disabled segment, where it has no box. On
// the accent it stands on a box of the ground a field has, which can be told
// from the accent by its lightness; there is no such box in a system look, on
// a segment that is not chosen, or behind an InkPicture.
func TestASegmentsPictureCanBeToldFromItsGround(t *testing.T) {
	for _, look := range []kvitui.Look{kvitui.LookKvit, kvitui.LookWindows, kvitui.LookMac} {
		for _, theme := range []string{tokens.Light, tokens.Dark, tokens.Sepia, tokens.HighContrast} {
			t.Run(fmt.Sprintf("%s look, %s", look, theme), func(t *testing.T) {
				square := func() *recordedPicture { return &recordedPicture{natural: geom.NewSize(16, 16)} }
				inked, inkedToo, coloured := square(), square(), square()
				var strip *kvitui.Segmented
				s := uitest.Open(t, uitest.Options{Look: look, Theme: theme}, func(ui *kvitui.UI) unison.Paneler {
					strip = kvitui.NewSegmented(ui, "Rules for",
						kvitui.Option{Value: "orbit", Label: "Orbit", Picture: kvitui.InkPicture(inked, nil)},
						kvitui.Option{Value: "comet", Label: "Comet", Picture: kvitui.InkPicture(inkedToo, kvitui.InkDanger)},
						kvitui.Option{Value: "photos", Label: "photo-sync", Picture: coloured})
					return kvitui.Column(ui, kvitui.Px(4), kvitui.Left(strip))
				})
				tk := themeIn(look, theme)
				words, chosen, pressed := tk.TextMuted, tokens.LabelOn(tk.Accent), tk.TextMuted
				if look != kvitui.LookKvit {
					words, chosen, pressed = tk.TextPrimary, tk.TextPrimary, tk.TextPrimary
				}
				if look == kvitui.LookWindows {
					pressed = tk.TextSecondary
				}
				if look == kvitui.LookKvit {
					if c := palette.ContrastRatio(tk.PopupBackground, tk.Accent); c < 3 {
						t.Errorf("the box a picture stands on has a contrast of %.2f with the accent, want 3", c)
					}
				}
				// check compares the picture of segment i with what it should be, and
				// the pixel before it with the segment's own ground further out. With
				// dimmed set, it should be want as a disabled segment shows a colour of
				// a picture's own.
				dimmed := false
				check := func(what string, i int, p *recordedPicture, want palette.Color, box bool) {
					t.Helper()
					s.Sync()
					if len(p.at) == 0 || p.painted {
						t.Fatalf("%s: the picture is drawn %d times, with a paint: %v", what, len(p.at), p.painted)
					}
					at, img, segment := p.at[len(p.at)-1], s.Capture(), rootRect(strip.Children()[i])
					colour := func(x float32) palette.Color { return pixel(img, int(segment.X+x), int(segment.Y+at.CenterY())) }
					beside, ground := colour(at.X-1), colour(at.X-5)
					if dimmed {
						want = tokens.Tint{Color: want, Share: 0.4}.Over(ground)
					}
					if got := colour(at.CenterX()); !sameColour(got, want) {
						t.Errorf("%s: the picture is %s, want %s", what, got, want)
					}
					if box && (!sameColour(beside, tk.PopupBackground) || !sameColour(ground, tk.Accent)) {
						t.Errorf("%s: beside the picture is %s on %s, want %s on the accent, %s", what, beside, ground, tk.PopupBackground, tk.Accent)
					}
					if !box && !sameColour(beside, ground) {
						t.Errorf("%s: beside the picture is %s, want the segment's own ground, %s", what, beside, ground)
					}
				}
				own := palette.RGB8(250, 20, 200)
				onAccent := look == kvitui.LookKvit
				check("chosen", 0, inked, chosen, false)
				check("not chosen", 1, inkedToo, words, false)
				check("in its own colours", 2, coloured, own, false)
				s.Do(func() { strip.SetEnabled(false) })
				if look != kvitui.LookMac || theme != tokens.Dark {
					check("chosen and disabled", 0, inked, tk.TextDisabled, false)
				}
				check("not chosen and disabled", 1, inkedToo, tk.TextDisabled, false)
				dimmed = true
				check("in its own colours, disabled", 2, coloured, own, false)
				dimmed = false
				s.Do(func() { strip.SetEnabled(true) })
				for i, p := range []*recordedPicture{inked, inkedToo, coloured} {
					s.Screen.MouseMove(s.Screen.PanelCenter(strip.Children()[i]), 0)
					check("under the pointer", i, p, []palette.Color{chosen, words, own}[i], false)
				}
				comet := s.Screen.PanelCenter(strip.Children()[1])
				s.Screen.MouseDown(comet, unison.ButtonLeft, 0)
				check("pressed", 1, inkedToo, pressed, false)
				s.Screen.MouseUp(comet, unison.ButtonLeft, 0)
				s.Screen.MouseMove(geom.NewPoint(400, 400), 0)
				check("chosen by a press", 1, inkedToo, chosen, false)
				check("no longer chosen", 0, inked, words, false)
				s.Do(func() { strip.Choose("photos") })
				check("in its own colours and chosen", 2, coloured, own, onAccent)
				s.Do(func() { strip.SetEnabled(false) })
				dimmed = true
				check("in its own colours, chosen and disabled", 2, coloured, own, false)
			})
		}
	}
}
