package kvitui_test

import (
	"image"
	"maps"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/icons"
	"github.com/kvit-s/kvit-ui/kvitui/palette"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/paintstyle"
	"github.com/richardwilkes/unison/enums/role"
)

// The chip takes the room left by the counter and buttons. In an
// ordinary row the chip keeps its preferred width beside a flexible label.
func TestAChipCutsOnlyItsWordToFit(t *testing.T) {
	const word = "Waiting for approval from the accounts team before sending the next payment"
	const explanation = "The payment is on hold."
	var cut, whole, plain *kvitui.Chip
	var row *unison.Panel
	var closeButton *kvitui.IconButton
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		cut, whole, plain = kvitui.NewChip(ui, word), kvitui.NewChip(ui, word), kvitui.NewChip(ui, word)
		for _, c := range []*kvitui.Chip{cut, whole} {
			c.Symbol, c.Explanation = "warning", explanation
		}
		if got := whole.TooltipWords(); got != explanation {
			t.Errorf("before layout the tooltip reads %q, want %q", got, explanation)
		}
		closeButton = kvitui.NewIconButton(ui, "close", "Close")
		row = kvitui.Row(ui, kvitui.SizeSpaceNear, kvitui.NewLabel(ui, "1 of 3"),
			kvitui.FullWidth(cut), kvitui.NewButton(ui, "Details"), closeButton)
		return kvitui.Column(ui, kvitui.SizeSpace,
			kvitui.Width(ui, kvitui.Px(380), row),
			kvitui.Row(ui, kvitui.SizeSpaceNear, whole, kvitui.FullWidth(kvitui.NewLabel(ui, longSentence))),
			kvitui.Width(ui, kvitui.Px(90), plain))
	})
	for _, size := range []int{tokens.DefaultInterfaceSize, tokens.MaxInterfaceSize} {
		s.SetInterfaceSize(size)
		drawn, _ := drawnNow(s)
		s.Do(func() {
			least, pref, most := cut.Sizes(geom.Size{})
			if least.Width >= pref.Width || least.Height != pref.Height || most != pref {
				t.Errorf("at %d px the chip asks for %v, %v, %v", size, least, pref, most)
			}
			if got := whole.FrameRect().Size; got != pref {
				t.Errorf("at %d px the ordinary row gives the chip %v, want %v", size, got, pref)
			}
			if end := closeButton.FrameRect().Right(); abs(end-row.ContentRect(false).Right()) > 0.01 {
				t.Errorf("at %d px the close button ends at %v in %v", size, end, row.ContentRect(false))
			}
		})
		for _, tc := range []struct {
			chip *kvitui.Chip
			tip  string
		}{{cut, word + "\n" + explanation}, {whole, explanation}, {plain, word}} {
			c := tc.chip
			n := s.Node(c)
			if n == nil || n.Role != role.Label || n.Name != word || n.Description != c.Explanation {
				t.Fatalf("at %d px the screen reader gets %+v", size, n)
			}
			pad := float32(s.UI.Interface.SpaceNear())
			left, right := n.Bounds.X+pad, n.Bounds.Right()-pad
			if c.Symbol != "" {
				g, _ := icons.Glyph(c.Symbol)
				r, ok := wordsOn(n, drawn, string(g))
				if !ok || r.X < left || r.Width != float32(s.UI.Size(kvitui.RoleCaption)) {
					t.Errorf("at %d px the symbol is at %v in %v", size, r, n.Bounds)
				}
				left = r.Right() + float32(s.UI.Interface.SpaceSnug())
			}
			var shown string
			for _, line := range drawn {
				if line.Where.Center().In(n.Bounds) && strings.HasPrefix(line.Words, "Wait") {
					shown = line.Words
					if line.Where.X < left || line.Where.Right() > right {
						t.Errorf("at %d px %q is at %v, outside %v to %v", size, shown, line.Where, left, right)
					}
				}
			}
			if c == whole {
				if shown != word {
					t.Errorf("at %d px the full chip reads %q", size, shown)
				}
			} else if prefix, ok := strings.CutSuffix(shown, "…"); !ok || !strings.HasPrefix(word, prefix) {
				t.Errorf("at %d px the narrow chip reads %q", size, shown)
			}
			s.Do(func() {
				c.UpdateTooltipCallback(geom.Point{}, geom.Rect{})
				if got := kvitui.TooltipWordsOf(c); got != tc.tip || c.Tooltip == nil || c.Tooltip.Accessibility.Name != tc.tip {
					t.Errorf("at %d px the tooltip for %q reads %q, want %q", size, shown, got, tc.tip)
				}
			})
		}
	}
}

func TestAChipsMinimumLeavesRoomForTheSymbolAndEllipsis(t *testing.T) {
	var chip *kvitui.Chip
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		chip = kvitui.NewChip(ui, "Unanswered")
		chip.Symbol = "warning"
		return kvitui.Left(chip)
	})
	g, _ := icons.Glyph(chip.Symbol)
	for _, size := range []int{tokens.DefaultInterfaceSize, tokens.MaxInterfaceSize} {
		s.SetInterfaceSize(size)
		s.Do(func() {
			least, _, _ := chip.Sizes(geom.Size{})
			laid(chip.AsPanel(), least.Width, least.Height)
		})
		drawn, _ := drawnNow(s)
		n := s.Node(chip)
		if n == nil || n.Name != chip.Text {
			t.Fatalf("at %d px the screen reader gets %+v", size, n)
		}
		symbol, found := wordsOn(n, drawn, string(g))
		dots, ok := wordsOn(n, drawn, "…")
		pad := float32(s.UI.Interface.SpaceNear())
		if !found || !ok || symbol.X != n.Bounds.X+pad || dots.Right() != n.Bounds.Right()-pad {
			t.Errorf("at %d px the symbol is at %v and the ellipsis at %v in %v", size, symbol, dots, n.Bounds)
		}
		s.Do(func() {
			chip.UpdateTooltipCallback(geom.Point{}, geom.Rect{})
			if chip.Tooltip == nil || chip.Tooltip.Accessibility.Name != chip.Text {
				t.Errorf("at %d px the tooltip omits the full word at minimum width", size)
			}
			chip.Pack()
			chip.UpdateTooltipCallback(geom.Point{}, geom.Rect{})
			if chip.Tooltip != nil || chip.TooltipWords() != "" {
				t.Errorf("at %d px the tooltip remains when the word fits", size)
			}
		})
	}
}

var chipTones = map[string]kvitui.Tone{
	"neutral": kvitui.ToneNeutral, "accent": kvitui.ToneAccent, "success": kvitui.ToneSuccess,
	"warning": kvitui.ToneWarning, "danger": kvitui.ToneDanger, "info": kvitui.ToneInfo,
}

// chipPair is a chip and a chip button of the same word, tone and strength.
type chipPair struct {
	name   string
	chip   *kvitui.Chip
	button *kvitui.ChipButton
}

func chipPairs(ui *kvitui.UI) []chipPair {
	var pairs []chipPair
	for name, tone := range chipTones {
		for _, strong := range []bool{false, true} {
			p := chipPair{name, kvitui.NewChip(ui, "HHHH"), kvitui.NewChipButton(ui, "HHHH")}
			if strong {
				p.name += ", strong"
			}
			p.chip.Tone, p.chip.Strong = tone, strong
			p.button.Tone, p.button.Strong = tone, strong
			pairs = append(pairs, p)
		}
	}
	return pairs
}

// edgeLine is how far a panel's outline stands out from the ground inside it,
// as a contrast ratio, which is of lightness alone and knows no hue: 1 for a
// panel without an outline. It is read down the middle of the panel's top
// edge, from the first pixel to the last one above the words.
func edgeLine(img image.Image, r geom.Rect) float64 {
	x, top := int(r.CenterX()), int(r.Y)
	inside, most := pixel(img, x, top+3), 1.0
	for y := top; y < top+3; y++ {
		most = max(most, palette.ContrastRatio(pixel(img, x, y), inside))
	}
	return most
}

// A chip does nothing and a chip button opens something, and which is which can
// be seen before the pointer or the keyboard is on either, without telling
// colours apart: the button has an outline and the chip has none. That holds in
// every tone, tinted and filled, in every theme and in every look. They are the
// same size.
func TestAChipCanBeToldFromAChipButtonAtRest(t *testing.T) {
	// A line this much lighter or darker than its ground is seen in greys. The
	// faint border the neutral chip button once had is 1.2 from its own.
	const seen = 2
	var pairs []chipPair
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		pairs = chipPairs(ui)
		var rows []unison.Paneler
		for _, p := range pairs {
			rows = append(rows, kvitui.Left(kvitui.Row(ui, kvitui.SizeSpace, p.chip, p.button)))
		}
		return kvitui.Column(ui, kvitui.SizeSpace, rows...)
	})
	for _, look := range threeLooks {
		s.SetLook(look)
		for _, theme := range tokens.BuiltInThemes() {
			s.SetTheme(theme)
			s.Sync()
			img := s.Capture()
			for _, p := range pairs {
				var chip, button geom.Rect
				s.Do(func() { chip, button = rootRect(p.chip), rootRect(p.button) })
				where := look.String() + " look, " + theme + ", " + p.name
				if chip.Size != button.Size {
					t.Errorf("%s: the chip is %v and the chip button %v", where, chip.Size, button.Size)
				}
				if got := edgeLine(img, chip); got > 1.01 {
					t.Errorf("%s: the chip, which does nothing, has an outline %.2f:1 from its ground", where, got)
				}
				if got := edgeLine(img, button); got < seen {
					t.Errorf("%s: the chip button's outline is %.2f:1 from its ground, want %d:1", where, got, seen)
				}
			}
		}
	}
}

// chipGrounds are the surfaces of a window a chip may be on.
var chipGrounds = map[string]kvitui.Ink{
	"the window": kvitui.InkWindowBackground, "a panel": kvitui.InkPanelBackground,
	"a card": kvitui.InkListBackground, "a popup": kvitui.InkPopupBackground,
}

// surface is a panel filled with one of a window's grounds, with room round
// what is on it.
func surface(ui *kvitui.UI, ground kvitui.Ink, content unison.Paneler) unison.Paneler {
	p := kvitui.Column(ui, kvitui.SizeSpace, content)
	p.SetBorder(kvitui.Padding(ui, kvitui.SizeSpace))
	p.DrawCallback = func(gc *unison.Canvas, _ geom.Rect) {
		r := p.ContentRect(true)
		gc.DrawRect(r, kvitui.Color(ground.Of(ui)).Paint(gc, r, paintstyle.Fill))
	}
	return p
}

// tags is a tag without a colour and one in each colour a reader can choose.
func tags(ui *kvitui.UI) map[string]*kvitui.Tag {
	all := map[string]*kvitui.Tag{"untinted": kvitui.NewTag(ui, "HHHH")}
	for i, c := range tokens.ColorPalette() {
		t := kvitui.NewTag(ui, "HHHH")
		t.SetTint(c)
		all[tokens.ColorPaletteNames()[i]] = t
	}
	return all
}

// A tag does nothing when pressed either, so it has no outline, in any colour,
// theme or look.
func TestATagHasNoOutline(t *testing.T) {
	var all map[string]*kvitui.Tag
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		all = tags(ui)
		var row []unison.Paneler
		for _, tag := range all {
			row = append(row, tag)
		}
		return kvitui.Left(kvitui.Row(ui, kvitui.SizeSpace, row...))
	})
	for _, look := range threeLooks {
		s.SetLook(look)
		for _, theme := range tokens.BuiltInThemes() {
			s.SetTheme(theme)
			s.Sync()
			img := s.Capture()
			for name, tag := range all {
				var r geom.Rect
				s.Do(func() { r = rootRect(tag) })
				if got := edgeLine(img, r); got > 1.01 {
					t.Errorf("%s look, %s: the %s tag has an outline %.2f:1 from its ground", look, theme, name, got)
				}
			}
		}
	}
}

// A chip and a tag have no outline to be seen by, so their ground can be told
// from every surface of a window. ChipBackground, 0.7 from a panel's ground in
// the light theme, cannot. In the high-contrast theme, whose surfaces are black
// or nearly so, it is told by its lightness as well.
func TestAChipsGroundCanBeSeenOnEverySurface(t *testing.T) {
	type placed struct {
		where string
		under unison.Paneler
		marks map[string]unison.Paneler
	}
	var all []placed
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		var rows []unison.Paneler
		for name, ink := range chipGrounds {
			p := placed{where: name, marks: map[string]unison.Paneler{}}
			var row []unison.Paneler
			for _, c := range chipPairs(ui) {
				p.marks["the chip, "+c.name] = c.chip
				row = append(row, c.chip)
			}
			for name, tag := range tags(ui) {
				p.marks["the tag, "+name] = tag
				row = append(row, tag)
			}
			p.under = surface(ui, ink, kvitui.Left(kvitui.Row(ui, kvitui.SizeSpace, row...)))
			all, rows = append(all, p), append(rows, p.under)
		}
		return kvitui.Column(ui, kvitui.SizeSpace, rows...)
	})
	for _, look := range threeLooks {
		s.SetLook(look)
		for _, theme := range tokens.BuiltInThemes() {
			s.SetTheme(theme)
			s.Sync()
			img := s.Capture()
			for _, p := range all {
				var under geom.Rect
				s.Do(func() { under = rootRect(p.under) })
				ground := pixel(img, int(under.X)+2, int(under.Y)+2)
				for name, m := range p.marks {
					var r geom.Rect
					s.Do(func() { r = rootRect(m) })
					got := pixel(img, int(r.CenterX()), int(r.Y)+2)
					where := look.String() + " look, " + theme + ", " + name + " on " + p.where
					if d := palette.DeltaE(got, ground); d < 5 {
						t.Errorf("%s: its ground %s is %.1f from %s, want 5", where, got, d, ground)
					}
					if ratio := palette.ContrastRatio(got, ground); theme == tokens.HighContrast && ratio < 1.3 {
						t.Errorf("%s: its ground %s is %.2f:1 from %s, want 1.3:1", where, got, ratio, ground)
					}
				}
			}
		}
	}
}

// toned is a table with a chip of each tone in every row.
type toned struct{ tones []string }

func (m toned) Rows() int { return 3 }

func (m toned) Columns() []kvitui.TableColumn {
	out := make([]kvitui.TableColumn, len(m.tones))
	for i, name := range m.tones {
		out[i] = kvitui.TableColumn{Title: name, Width: 90, Kind: kvitui.CellChip}
	}
	return out
}

func (m toned) Cell(_, column int) kvitui.CellValue {
	return kvitui.CellValue{Text: "HHH", Tone: chipTones[m.tones[column]]}
}

// checkChipShows checks that the chip in r can be told from what is around it,
// in the high-contrast theme by its lightness, that its words can be read and
// are in the colour rest, and that it has no outline.
func checkChipShows(t *testing.T, look kvitui.Look, theme, where string, img image.Image, r geom.Rect, rest palette.Color) {
	t.Helper()
	where = look.String() + " look, " + theme + ", " + where
	ink, box := inkOn(img, r)
	under := pixel(img, int(r.X)-3, int(r.CenterY()))
	if d := palette.DeltaE(box, under); d < 5 {
		t.Errorf("%s: its ground %s is %.1f from %s, want 5", where, box, d, under)
	}
	if ratio := palette.ContrastRatio(box, under); theme == tokens.HighContrast && ratio < 1.3 {
		t.Errorf("%s: its ground %s is %.2f:1 from %s, want 1.3:1", where, box, ratio, under)
	}
	if got := palette.ContrastRatio(ink, box); got < 4.45 {
		t.Errorf("%s: its words, %s on %s, are %.2f:1, want 4.5:1", where, ink, box, got)
	}
	if !ink.Equal(rest) {
		t.Errorf("%s: its words are %s, and %s at rest", where, ink, rest)
	}
	r.Y = float32(math.Ceil(float64(r.Y))) // from the first pixel it covers whole
	if got := edgeLine(img, r); got > 1.01 {
		t.Errorf("%s: it has an outline %.2f:1 from its ground", where, got)
	}
}

// A chip can be told from the row it is on, in a list and in a table, while the
// pointer is on the row and where the keyboard is, in every tone, theme and
// look. In the high-contrast theme that is by its lightness, although the grey
// under the pointer there is nearly as light as a tinted chip. It keeps the
// colour of its words, which says its tone, and gains no outline.
func TestAChipCanBeToldFromTheRowItIsOn(t *testing.T) {
	names := slices.Sorted(maps.Keys(chipTones))
	const plain, pointed, keyed = 0, 1, 2
	var rows [3][]*kvitui.Chip
	var cells [3]*kvitui.Cell
	var table *kvitui.Table
	s := uitest.Open(t, uitest.Options{InterfaceSize: tokens.MaxInterfaceSize}, func(ui *kvitui.UI) unison.Paneler {
		var all []unison.Paneler
		for i := range rows {
			parts := []unison.Paneler{kvitui.NewLabel(ui, "Row")}
			for _, name := range names {
				c := kvitui.NewChip(ui, "HHH")
				c.Tone = chipTones[name]
				rows[i], parts = append(rows[i], c), append(parts, c)
			}
			cells[i] = kvitui.NewCell(ui, kvitui.CellChip, kvitui.CellValue{Text: "HHH", Tone: chipTones[names[0]]})
			row := kvitui.NewListRow(ui, append(parts, cells[i])...)
			row.Interactive, row.Current = true, i == keyed
			all = append(all, row)
		}
		table = kvitui.NewTable(ui, toned{names})
		return kvitui.Column(ui, kvitui.SizeSpace, append(all, kvitui.Sized(ui, kvitui.Px(600), kvitui.Px(200), table))...)
	})
	at := func(p unison.Paneler) (r geom.Rect) {
		s.Do(func() { r = rootRect(p) })
		return r
	}
	place := func(row, column int) geom.Rect { return at(rows[row][column]) }
	// inside is where a cell draws its chip, which is as large as one of the
	// list's: a near space in, and halfway down.
	inside := func(cell geom.Rect) geom.Rect {
		size := place(plain, 0).Size
		return geom.NewRect(cell.X+float32(s.UI.Interface.SpaceNear()), cell.Y+(cell.Height-size.Height)/2, size.Width, size.Height)
	}
	cell := func(row, column int) geom.Rect {
		for _, n := range s.Nodes(role.Cell) {
			if n.RowIndex == row && n.ColumnIndex == column && n.Description != "" {
				return inside(n.Bounds)
			}
		}
		t.Fatalf("no cell at row %d, column %d", row, column)
		return geom.Rect{}
	}
	for _, look := range threeLooks {
		s.SetLook(look)
		for _, theme := range tokens.BuiltInThemes() {
			s.SetTheme(theme)
			check := func(where string, img image.Image, r geom.Rect, rest palette.Color) {
				t.Helper()
				checkChipShows(t, look, theme, where, img, r, rest)
			}
			first := place(pointed, 0)
			s.Screen.MouseMove(geom.NewPoint(first.X-4, first.CenterY()), 0)
			s.Sync()
			img := s.Capture()
			rest := make([]palette.Color, len(names))
			for i, name := range names {
				rest[i], _ = inkOn(img, place(plain, i))
				check("the "+name+" chip in the row under the pointer", img, place(pointed, i), rest[i])
				check("the "+name+" chip in the row the keyboard is on", img, place(keyed, i), rest[i])
			}
			check("the chip of a cell in the row under the pointer", img, inside(at(cells[pointed])), rest[0])
			check("the chip of a cell in the row the keyboard is on", img, inside(at(cells[keyed])), rest[0])
			// The keyboard is put on the table's first row without selecting
			// it. In Kvit's own look its cell then has a ground of its own.
			s.Screen.MouseMove(cell(pointed, 0).Center(), 0)
			s.Do(func() { table.FocusRow(0) })
			for i, name := range names {
				if i > 0 {
					s.Screen.KeyPress(unison.KeyRight, 0)
				}
				s.Sync()
				img = s.Capture()
				check("the "+name+" chip in the table's row under the pointer", img, cell(pointed, i), rest[i])
				check("the "+name+" chip in the table's cell the keyboard is on", img, cell(0, i), rest[i])
			}
			for range names[1:] {
				s.Screen.KeyPress(unison.KeyLeft, 0)
			}
		}
	}
}

// A chip can be told from the card it is on while the pointer is on the card,
// and in the high-contrast theme also while the card is pressed and while it is
// chosen, as in a row (TestAChipCanBeToldFromTheRowItIsOn). That holds for a chip on the card
// itself and in a row, a cell and a table on it, which let the card's ground
// through, and for one on a card inside it, which has a ground of its own.
func TestAChipCanBeToldFromTheCardItIsOn(t *testing.T) {
	names := slices.Sorted(maps.Keys(chipTones))
	var card *kvitui.Card
	var words *kvitui.Label
	var resting, on []*kvitui.Chip
	var inRow, inCard *kvitui.Chip
	var cell *kvitui.Cell
	var table *kvitui.Table
	s := uitest.Open(t, uitest.Options{InterfaceSize: tokens.MaxInterfaceSize}, func(ui *kvitui.UI) unison.Paneler {
		chips := func(all *[]*kvitui.Chip) unison.Paneler {
			var row []unison.Paneler
			for _, name := range names {
				c := kvitui.NewChip(ui, "HHH")
				c.Tone = chipTones[name]
				*all, row = append(*all, c), append(row, c)
			}
			return kvitui.Row(ui, kvitui.SizeSpace, row...)
		}
		inRow, inCard = kvitui.NewChip(ui, "HHH"), kvitui.NewChip(ui, "HHH")
		cell = kvitui.NewCell(ui, kvitui.CellChip, kvitui.CellValue{Text: "HHH"})
		table = kvitui.NewTable(ui, toned{[]string{"neutral"}})
		words = kvitui.NewLabel(ui, "Joint account")
		card = kvitui.NewCard(ui, words, chips(&on), kvitui.NewListRow(ui, kvitui.NewLabel(ui, "Row"), inRow), cell,
			kvitui.Sized(ui, kvitui.Px(200), kvitui.Px(130), table), kvitui.NewCard(ui, kvitui.Left(inCard)))
		card.Interactive = true
		return kvitui.Column(ui, kvitui.SizeSpace, kvitui.NewCard(ui, chips(&resting)), card)
	})
	at := func(p unison.Paneler) (r geom.Rect) {
		s.Do(func() { r = rootRect(p) })
		return r
	}
	for _, look := range threeLooks {
		s.SetLook(look)
		for _, theme := range tokens.BuiltInThemes() {
			s.SetTheme(theme)
			check := func(state string) {
				t.Helper()
				s.Sync()
				img := s.Capture()
				neutral, _ := inkOn(img, at(resting[slices.Index(names, "neutral")]))
				for i, name := range names {
					rest, _ := inkOn(img, at(resting[i]))
					checkChipShows(t, look, theme, "the "+name+" chip on a card "+state, img, at(on[i]), rest)
				}
				size := at(inRow).Size
				inside := func(c geom.Rect) geom.Rect {
					return geom.NewRect(c.X+float32(s.UI.Interface.SpaceNear()), c.Y+(c.Height-size.Height)/2, size.Width, size.Height)
				}
				places := map[string]geom.Rect{"in a row": at(inRow), "in a cell": inside(at(cell)), "on a card": at(inCard)}
				for _, n := range s.Nodes(role.Cell) {
					if n.RowIndex == 1 && n.Bounds.In(at(table)) {
						places["in a table"] = inside(n.Bounds)
					}
				}
				if len(places) != 4 {
					t.Fatal("the table's cell was not found")
				}
				for where, r := range places {
					checkChipShows(t, look, theme, "the chip "+where+" on a card "+state, img, r, neutral)
				}
			}
			pointer := s.Screen.PanelCenter(words)
			s.Screen.MouseMove(pointer, 0)
			check("under the pointer")
			if theme != tokens.HighContrast {
				continue
			}
			s.Screen.MouseDown(pointer, unison.ButtonLeft, 0)
			check("being pressed")
			s.Screen.MouseUp(pointer, unison.ButtonLeft, 0)
			s.Do(func() { card.Selected = true; card.MarkForRedraw() })
			check("that is chosen")
			s.Do(func() { card.Selected = false; card.MarkForRedraw() })
		}
	}
}

// The words of a chip, a chip button and a tag can be read as small text can on
// a card while the card is held down, whose ground on the Mac is deeper than any
// other one a mark is on. That holds on the card itself and in a row and a cell
// on it. The words have their usual colour again once the card is let go.
func TestTheWordsOfAMarkCanBeReadOnAPressedCard(t *testing.T) {
	marks := map[string]unison.Paneler{}
	var words *kvitui.Label
	var cell *kvitui.Cell
	s := uitest.Open(t, uitest.Options{InterfaceSize: tokens.MaxInterfaceSize}, func(ui *kvitui.UI) unison.Paneler {
		var chips, buttons, labels []unison.Paneler
		for name, tone := range chipTones {
			chip, button := kvitui.NewChip(ui, "HHH"), kvitui.NewChipButton(ui, "HHH")
			chip.Tone, button.Tone = tone, tone
			marks["the "+name+" chip"], marks["the "+name+" chip button"] = chip, button
			chips, buttons = append(chips, chip), append(buttons, button)
		}
		for name, tag := range tags(ui) {
			marks["the "+name+" tag"] = tag
			labels = append(labels, tag)
		}
		inRow := kvitui.NewChip(ui, "HHH")
		marks["the chip in a row"] = inRow
		cell = kvitui.NewCell(ui, kvitui.CellChip, kvitui.CellValue{Text: "HHH"})
		words = kvitui.NewLabel(ui, "Joint account")
		card := kvitui.NewCard(ui, words, kvitui.Row(ui, kvitui.SizeSpace, chips...), kvitui.Row(ui, kvitui.SizeSpace, buttons...),
			kvitui.Row(ui, kvitui.SizeSpace, labels...), kvitui.NewListRow(ui, kvitui.NewLabel(ui, "Row"), inRow), cell)
		card.Interactive = true
		return card
	})
	for _, look := range threeLooks {
		s.SetLook(look)
		for _, theme := range tokens.BuiltInThemes() {
			s.SetTheme(theme)
			// inks is the colour of each mark's words and its contrast.
			inks := func() (ink map[string]palette.Color, contrast map[string]float64) {
				s.Sync()
				img := s.Capture()
				ink, contrast = map[string]palette.Color{}, map[string]float64{}
				read := func(name string, r geom.Rect) {
					words, ground := inkOn(img, r)
					ink[name], contrast[name] = words, palette.ContrastRatio(words, ground)
				}
				var size geom.Size
				for name, m := range marks {
					var r geom.Rect
					s.Do(func() { r = rootRect(m) })
					read(name, r)
					if name == "the chip in a row" {
						size = r.Size
					}
				}
				var r geom.Rect
				s.Do(func() { r = rootRect(cell) })
				read("the chip in a cell", geom.NewRect(r.X+float32(s.UI.Interface.SpaceNear()), r.Y+(r.Height-size.Height)/2, size.Width, size.Height))
				return ink, contrast
			}
			pointer := s.Screen.PanelCenter(words)
			s.Screen.MouseMove(geom.NewPoint(0, 0), 0)
			rest, _ := inks()
			s.Screen.MouseDown(pointer, unison.ButtonLeft, 0)
			_, held := inks()
			s.Screen.MouseUp(pointer, unison.ButtonLeft, 0)
			after, _ := inks()
			for name, got := range held {
				where := look.String() + " look, " + theme + ", " + name
				if got < 4.5 {
					t.Errorf("%s on a pressed card: its words are %.2f:1, want 4.5:1", where, got)
				}
				if !after[name].Equal(rest[name]) {
					t.Errorf("%s: its words are %s once the card is let go, and %s before", where, after[name], rest[name])
				}
			}
		}
	}
}

// The words on a tag can be read as small text can, in the colours a reader is
// offered and in ones an app may add, however pale or dark: a tag has less of a
// colour that its words would not show on. That holds on every surface of a
// window and on a selected row.
func TestATagsWordsCanBeRead(t *testing.T) {
	marks := map[*kvitui.Tag]string{}
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		row := func(where string) []unison.Paneler {
			all := tags(ui)
			delete(all, "untinted")
			for name, c := range map[string]string{"white": "#ffffff", "black": "#000000", "pale yellow": "#fdf3a9"} {
				all[name] = kvitui.NewTag(ui, "HHHH")
				all[name].SetTint(palette.Hex(c))
			}
			var row []unison.Paneler
			for name, tag := range all {
				marks[tag] = "the " + name + " tag on " + where
				row = append(row, tag)
			}
			return row
		}
		var rows []unison.Paneler
		for name, ink := range chipGrounds {
			selected := kvitui.NewListRow(ui, row("a selected row on "+name)...)
			selected.Selected, selected.Interactive = true, true
			rows = append(rows, surface(ui, ink, kvitui.Column(ui, kvitui.SizeSpace,
				kvitui.Left(kvitui.Row(ui, kvitui.SizeSpace, row(name)...)), selected)))
		}
		held := kvitui.NewListRow(ui, row("the row the keyboard is on")...)
		held.Selected, held.Interactive = true, true
		held.Focus()
		return kvitui.Column(ui, kvitui.SizeSpace, append(rows, kvitui.Column(ui, kvitui.SizeSpace, held))...)
	})
	for _, look := range threeLooks {
		s.SetLook(look)
		for _, theme := range tokens.BuiltInThemes() {
			s.SetTheme(theme)
			s.Sync()
			img := s.Capture()
			for tag, name := range marks {
				var r geom.Rect
				s.Do(func() { r = rootRect(tag) })
				words, ground := s.UI.Theme.Tokens().TextPrimary, pixel(img, int(r.CenterX()), int(r.Y)+2)
				if got := palette.ContrastRatio(words, ground); got < 4.5 {
					t.Errorf("%s look, %s: the words of %s, %s on %s, are %.2f:1, want 4.5:1", look, theme, name, words, ground, got)
				}
			}
		}
	}
}

// inkOn is the colour a chip's words are drawn in: the one furthest from its
// ground of the pixels inside its edge. The words are of straight strokes, one
// of which covers a whole pixel at the largest interface size.
func inkOn(img image.Image, r geom.Rect) (ink, ground palette.Color) {
	ground = pixel(img, int(r.CenterX()), int(r.Y)+2)
	ink, most := ground, 1.0
	seen := map[palette.Color]bool{}
	for y := int(r.Y) + 3; y < int(r.Bottom())-3; y++ {
		for x := int(r.X) + 3; x < int(r.Right())-3; x++ {
			c := pixel(img, x, y)
			if seen[c] {
				continue
			}
			seen[c] = true
			if ratio := palette.ContrastRatio(c, ground); ratio > most {
				ink, most = c, ratio
			}
		}
	}
	return ink, ground
}

// The words of a chip and a chip button can be read as small text can, in every
// tone: on every surface of a window, on a selected row, on the row the keyboard
// is on, whose ground is the accent on the Mac, and on the button with the
// pointer on it, whatever the accent. A tone's own colour cannot, on its own
// tint: in the light theme the accent is 2.6:1 there on a panel, and the warning
// tone 3.4:1.
func TestTheWordsOfAChipCanBeRead(t *testing.T) {
	marks := map[string]unison.Paneler{}
	buttons := map[string]unison.Paneler{}
	s := uitest.Open(t, uitest.Options{Width: 2400, Height: 1200}, func(ui *kvitui.UI) unison.Paneler {
		row := func(where string) []unison.Paneler {
			var row []unison.Paneler
			for name, tone := range chipTones {
				chip, button := kvitui.NewChip(ui, "HHH"), kvitui.NewChipButton(ui, "HHH")
				chip.Tone, button.Tone = tone, tone
				at := name + " tone on " + where
				marks["the chip in the "+at], marks["the chip button in the "+at] = chip, button
				if where == "a panel" || where == "a selected row on a panel" {
					buttons["the chip button in the "+at] = button
				}
				row = append(row, chip, button)
			}
			return row
		}
		var rows []unison.Paneler
		for name, ink := range chipGrounds {
			selected := kvitui.NewListRow(ui, row("a selected row on "+name)...)
			selected.Selected, selected.Interactive = true, true
			rows = append(rows, surface(ui, ink, kvitui.Column(ui, kvitui.SizeSpace,
				kvitui.Left(kvitui.Row(ui, kvitui.SizeSpace, row(name)...)), selected)))
		}
		held := kvitui.NewListRow(ui, row("the row the keyboard is on")...)
		held.Selected, held.Interactive = true, true
		held.Focus()
		return kvitui.Column(ui, kvitui.SizeSpace, append(rows, kvitui.Column(ui, kvitui.SizeSpace, held))...)
	})
	s.SetInterfaceSize(tokens.MaxInterfaceSize)
	check := func(img image.Image, where, name string, m unison.Paneler) {
		t.Helper()
		var r geom.Rect
		s.Do(func() { r = rootRect(m) })
		ink, ground := inkOn(img, r)
		// The screen rounds a mixed colour to one of 256 levels, which can
		// take a few hundredths off.
		if got := palette.ContrastRatio(ink, ground); got < 4.45 {
			t.Errorf("%s: the words of %s, %s on %s, are %.2f:1, want 4.5:1", where, name, ink, ground, got)
		}
	}
	for _, accent := range []string{"", "#ffe9a0", "#101040"} {
		s.Do(func() { s.UI.Theme.SetAccentOverride(accent) })
		for _, look := range threeLooks {
			if accent != "" && look != kvitui.LookKvit {
				continue // a system look's accent is the system's
			}
			s.SetLook(look)
			for _, theme := range tokens.BuiltInThemes() {
				s.SetTheme(theme)
				where := look.String() + " look, " + theme
				if accent != "" {
					where += ", the accent " + accent
				}
				s.Screen.MouseMove(geom.NewPoint(0, 0), 0)
				s.Sync()
				img := s.Capture()
				for name, m := range marks {
					check(img, where, name, m)
				}
				for name, m := range buttons {
					s.Screen.MouseMove(s.Screen.PanelCenter(m), 0)
					s.Sync()
					check(s.Capture(), where+", under the pointer", name, m)
				}
			}
		}
	}
}
