package kvitui_test

import (
	"cmp"
	"fmt"
	"image"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/palette"
	"github.com/kvit-s/kvit-ui/kvitui/text"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/accessibility"
	"github.com/richardwilkes/unison/enums/role"
)

// agents are options with a picture and a mark, one chosen in these tests
// (comet) and one with neither.
func agents() []kvitui.Option {
	picture := func() unison.Drawable { return &recordedPicture{natural: geom.NewSize(16, 16)} }
	return []kvitui.Option{
		{Value: "orbit", Label: "Orbit", Picture: picture(), Mark: "L", MarkWords: "Large agent"},
		{Value: "comet", Label: "Comet", Picture: picture(), Mark: "M", MarkWords: "Medium agent"},
		{Value: "mini", Label: "Comet Mini", Picture: picture(), Mark: "S", MarkWords: "Small agent"},
		{Value: "ask", Label: "Ask each time"},
	}
}

// unmarked are the same options without their marks.
func unmarked(options []kvitui.Option) []kvitui.Option {
	out := slices.Clone(options)
	for i := range out {
		out[i].Mark, out[i].MarkWords = "", ""
	}
	return out
}

// openList opens a select's list with the pointer away from it, and gives its
// lines from the top, each line of text the list draws, and a picture.
func openList(s *uitest.Session, sel *kvitui.Select) (lines []*accessibility.Node, drawn []text.DrawnLine, img image.Image) {
	s.Screen.MouseMove(geom.NewPoint(1, 1), 0)
	s.Do(sel.Focus)
	s.Screen.KeyPress(unison.KeySpace, 0)
	s.WaitFor("the select's list", func() bool { return len(s.Nodes(role.MenuItem)) == len(sel.Options) })
	lines = s.Nodes(role.MenuItem)
	slices.SortFunc(lines, func(a, b *accessibility.Node) int { return cmp.Compare(a.Bounds.Y, b.Bounds.Y) })
	drawn, img = drawnNow(s)
	return lines, drawn, img
}

// drawnNow draws the window again and gives the lines of text in it and a
// picture of it.
func drawnNow(s *uitest.Session) (drawn []text.DrawnLine, img image.Image) {
	s.Do(func() {
		text.RecordLines(func(l text.DrawnLine) { drawn = append(drawn, l) })
		s.Window.MarkForRedraw()
	})
	s.Sync()
	img = s.Capture()
	s.Do(func() { text.RecordLines(nil) })
	return drawn, img
}

func closeList(s *uitest.Session) {
	s.Screen.KeyPress(unison.KeyEscape, 0)
	s.WaitFor("the list to close", func() bool { return len(s.Nodes(role.MenuItem)) == 0 })
}

// wordsOn is where a line of the list draws words, the last time it was drawn.
func wordsOn(line *accessibility.Node, drawn []text.DrawnLine, words string) (geom.Rect, bool) {
	for _, d := range slices.Backward(drawn) {
		if d.Words == words && d.Where.Center().In(line.Bounds) {
			return d.Where, true
		}
	}
	return geom.Rect{}, false
}

// markBox is the tinted box a line's mark is drawn in: as far as its ground
// goes from the word in it, to either side.
func markBox(t *testing.T, s *uitest.Session, line *accessibility.Node, drawn []text.DrawnLine, img image.Image, mark string) geom.Rect {
	t.Helper()
	letter, ok := wordsOn(line, drawn, mark)
	if !ok {
		t.Fatalf("the line for %q does not draw its mark %q", line.Name, mark)
	}
	h := s.UI.Interface.ChipHeight()
	top := int(line.Bounds.Y + (line.Bounds.Height-float32(h))/2)
	left, right, y := int(letter.X)-2, int(letter.Right())+2, top+h/2
	ground := pixel(img, left, y)
	for pixel(img, left-1, y).Equal(ground) {
		left--
	}
	for pixel(img, right+1, y).Equal(ground) {
		right++
	}
	return geom.NewRect(float32(left), float32(top), float32(right+1-left), float32(h))
}

// An option's mark is drawn in a box at the end of its line in the list, on the
// chosen line too, in every look and at the smallest and largest interface
// sizes. The boxes of one list are one width and stand in a column at the end a
// menu line's shortcut has, each with its letter in the middle, after the
// line's words. What comes before them, and the whole of a line without a mark,
// is drawn pixel for pixel as in a list with no marks.
func TestAnOptionsMarkStandsAtTheEndOfItsLine(t *testing.T) {
	for _, look := range threeLooks {
		for _, size := range leadSizes {
			t.Run(fmt.Sprintf("%s look at %d", look, size), func(t *testing.T) {
				var marked, plain *kvitui.Select
				options := agents()
				s := uitest.Open(t, uitest.Options{Look: look, InterfaceSize: size, Width: 900, Height: 600}, func(ui *kvitui.UI) unison.Paneler {
					marked, plain = kvitui.NewSelect(ui, "Agent", options...), kvitui.NewSelect(ui, "Agent", unmarked(options)...)
					marked.Current, plain.Current = "comet", "comet"
					return kvitui.Width(ui, kvitui.Px(260), kvitui.Column(ui, kvitui.Px(0), marked, plain))
				})
				lines, drawn, img := openList(s, marked)
				var first geom.Rect
				for i, o := range options {
					if o.Mark == "" {
						continue
					}
					box := markBox(t, s, lines[i], drawn, img, o.Mark)
					if i == 0 {
						first = box
					}
					if box.X != first.X || box.Width != first.Width {
						t.Errorf("the mark of %q is from %v to %v, that of the first line from %v to %v", o.Label, box.X, box.Right(), first.X, first.Right())
					}
					letter, _ := wordsOn(lines[i], drawn, o.Mark)
					if off := letter.CenterX() - box.CenterX(); off < -1 || off > 1 {
						t.Errorf("the letter of %q is %.1f from the middle of its box", o.Label, off)
					}
					words, ok := wordsOn(lines[i], drawn, o.Label)
					if !ok || words.Right() > box.X {
						t.Errorf("the words of %q are at %v and its mark at %v", o.Label, words, box)
					}
				}
				end := lines[0].Bounds.Right() - first.Right()
				if most := float32(s.UI.Interface.Px(20)); end < 1 || end > most {
					t.Errorf("the marks end %.1f from the end of their lines, want 1 to %.0f", end, most)
				}
				closeList(s)

				without, _, before := openList(s, plain)
				for i, o := range options {
					a, b := lines[i].Bounds, without[i].Bounds
					if a.Size != b.Size {
						t.Fatalf("the line for %q is %v with marks in the list and %v without", o.Label, a.Size, b.Size)
					}
					w := int(a.Width)
					if o.Mark != "" {
						w = int(first.X - a.X)
					}
					differ, seen := 0, 0
					for y := range int(a.Height) {
						for x := range w {
							with, bare := pixel(img, int(a.X)+x, int(a.Y)+y), pixel(before, int(b.X)+x, int(b.Y)+y)
							if !with.Equal(bare) {
								differ++
							}
							if !with.Equal(pixel(img, int(a.X)+w/2, int(a.Y)+1)) {
								seen++
							}
						}
					}
					if differ != 0 || seen == 0 {
						t.Errorf("the line for %q differs in %d pixels from one in a list with no marks, with %d drawn", o.Label, differ, seen)
					}
				}
			})
		}
	}
}

// The list is as wide as its longest words and the marks need, so nothing is
// cut. In a window with less room than that, the words are cut and the marks are
// whole and inside the window. In a list longer than it can show, the marks keep
// clear of the handle.
func TestAMarkIsNeverCutForItsLinesWords(t *testing.T) {
	const long = "Orbit with the settings of the quarterly review of accounts"
	for _, look := range threeLooks {
		for _, size := range leadSizes {
			t.Run(fmt.Sprintf("%s look at %d", look, size), func(t *testing.T) {
				var few, many, wide *kvitui.Select
				s := uitest.Open(t, uitest.Options{Look: look, InterfaceSize: size, Width: 1000, Height: 900}, func(ui *kvitui.UI) unison.Paneler {
					options := []kvitui.Option{{Value: "long", Label: long, Mark: "L"}, {Value: "short", Label: "Comet", Mark: "Medium"}}
					few = kvitui.NewSelect(ui, "Agent", options...)
					for i := range 20 {
						options = append(options, kvitui.Option{Value: fmt.Sprint(i), Label: fmt.Sprintf("Agent %d", i), Mark: "S"})
					}
					many = kvitui.NewSelect(ui, "Agent", options...)
					wide = kvitui.NewSelect(ui, "Agent", slices.Clone(few.Options)...)
					wide.Options[0].Label = strings.Repeat(long+", ", 5)
					return kvitui.Width(ui, kvitui.Px(120), kvitui.Column(ui, kvitui.Px(0), few, many, wide))
				})
				check := func(where string, sel *kvitui.Select, whole bool) (toEnd float32) {
					t.Helper()
					lines, drawn, img := openList(s, sel)
					list := popupBox(s, 0)
					first, second := markBox(t, s, lines[0], drawn, img, "L"), markBox(t, s, lines[1], drawn, img, "Medium")
					if first.X != second.X || first.Width != second.Width {
						t.Errorf("%s: one mark is at %v and the other at %v", where, first, second)
					}
					var words text.DrawnLine
					for _, d := range drawn {
						if strings.HasPrefix(d.Words, "Orbit") && d.Where.Center().In(lines[0].Bounds) {
							words = d
						}
					}
					if (words.Words == sel.Options[0].Label) != whole {
						t.Errorf("%s: the list says %q, want the words whole: %v", where, words.Words, whole)
					}
					if words.Where.Width == 0 || words.Where.Right() > first.X {
						t.Errorf("%s: the words are at %v and the mark at %v", where, words.Where, first)
					}
					var window geom.Rect
					s.Do(func() { window = s.Window.Content().ContentRect(true) })
					if first.Right() > window.Right() || list.Right() > window.Right() {
						t.Errorf("%s: the mark ends at %v and the list at %v, in a window %v wide", where, first.Right(), list.Right(), window.Width)
					}
					closeList(s)
					return lines[0].Bounds.Right() - first.Right()
				}
				check("a list with room", few, true)
				// The handle, and the space around it, take the end of the lines.
				if toEnd, handle := check("a list that scrolls", many, true), float32(s.UI.Interface.SpaceWide()); toEnd < handle {
					t.Errorf("a list that scrolls: the marks end %.1f from the end of their lines, of which the handle takes %.0f", toEnd, handle)
				}
				check("a list wider than its window", wide, false)
			})
		}
	}
}

// A mark is drawn as a neutral chip is: a tinted box without an outline, whose
// letter can be read as small text can. That holds in every look and theme on
// an ordinary line, on the chosen one and on the one under the pointer, whose
// ground is the accent on the Mac. The box can be told from each of those lines,
// and in the high-contrast theme by more than in the others, with its letter as
// clear as that theme keeps its text.
func TestAMarkIsDrawnAsANeutralChip(t *testing.T) {
	var sel *kvitui.Select
	var chip *kvitui.Chip
	options := agents()
	for i := range options {
		if options[i].Mark != "" {
			options[i].Mark = "HH" // straight strokes that cover a whole pixel
		}
	}
	s := uitest.Open(t, uitest.Options{InterfaceSize: tokens.MaxInterfaceSize, Width: 1000, Height: 500}, func(ui *kvitui.UI) unison.Paneler {
		sel, chip = kvitui.NewSelect(ui, "Agent", options...), kvitui.NewChip(ui, "HH")
		sel.Current = "comet"
		return kvitui.Row(ui, kvitui.Px(20), kvitui.Width(ui, kvitui.Px(260), sel), surface(ui, kvitui.InkPopupBackground, kvitui.Left(chip)))
	})
	const ordinary, chosen, lit = 2, 1, 0
	for _, look := range threeLooks {
		s.SetLook(look)
		for _, theme := range tokens.BuiltInThemes() {
			s.SetTheme(theme)
			s.Sync()
			lines, _, _ := openList(s, sel)
			s.Screen.MouseMove(lines[lit].Bounds.Center(), 0)
			drawn, img := drawnNow(s)
			var beside geom.Rect
			s.Do(func() { beside = rootRect(chip) })
			chipInk, chipGround := inkOn(img, beside)
			wide := float32(math.Ceil(float64(beside.Width)))
			for i, name := range map[int]string{ordinary: "an ordinary line", chosen: "the chosen line", lit: "the line under the pointer"} {
				where := look.String() + " look, " + theme + ", " + name
				box := markBox(t, s, lines[i], drawn, img, "HH")
				ink, ground := inkOn(img, box)
				letters, told := 4.5, 1.2
				if theme == tokens.HighContrast {
					letters, told = 7, 1.5
				}
				if got := palette.ContrastRatio(ink, ground); got < letters-0.05 {
					t.Errorf("%s: the letters, %s on %s, are %.2f:1, want %.1f:1", where, ink, ground, got, letters)
				}
				line := pixel(img, int(box.X)-6, int(box.CenterY()))
				if got := palette.ContrastRatio(ground, line); got < told {
					t.Errorf("%s: the mark's box, %s, is %.2f:1 from its line, %s, want %.1f:1", where, ground, got, line, told)
				}
				if got := edgeLine(img, box); got > 1.01 {
					t.Errorf("%s: the mark has an outline %.2f:1 from its ground", where, got)
				}
				if !ink.Equal(chipInk) {
					t.Errorf("%s: the letters are %s, a neutral chip's %s", where, ink, chipInk)
				}
				if i == ordinary && (!ground.Equal(chipGround) || box.Width != wide || box.Height != beside.Height) {
					t.Errorf("%s: the mark is %s and %v, a neutral chip on that ground %s and %v", where, ground, box.Size, chipGround, beside.Size)
				}
			}
			closeList(s)
		}
	}
}

// The closed select draws no mark in any of its forms, with its option's
// picture or without: it is the size of one whose options have no marks, and
// the same pixels. A screen reader is told the option's words alone.
func TestAClosedSelectDrawsNoMark(t *testing.T) {
	forms := map[string]func(*kvitui.Select){
		"field":   func(*kvitui.Select) {},
		"compact": func(c *kvitui.Select) { c.Compact = true },
		"plain":   func(c *kvitui.Select) { c.Plain = true },
	}
	type pair struct {
		name          string
		with, without unison.Paneler
	}
	var pairs []pair
	var selects []*kvitui.Select
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		children := []unison.Paneler{kvitui.Left(kvitui.NewButton(ui, "First"))} // takes the first focus
		add := func(name string, with, without unison.Paneler) {
			pairs = append(pairs, pair{name, with, without})
			children = append(children, kvitui.Left(with), kvitui.Left(without))
		}
		for name, how := range forms {
			for _, pictured := range []bool{false, true} {
				choice := func(options []kvitui.Option) *kvitui.Select {
					c := kvitui.NewSelect(ui, "Agent", options...)
					c.Current, c.ShowPicture = "comet", pictured
					how(c)
					return c
				}
				with := choice(agents())
				selects = append(selects, with)
				add(fmt.Sprintf("%s, picture %v", name, pictured), with, choice(unmarked(agents())))
			}
		}
		fused := func(options []kvitui.Option) *kvitui.ChoiceButton {
			c := kvitui.NewChoiceButton(ui, "Run", "With which agent", options...)
			c.Current = "comet"
			return c
		}
		add("fused to a button", fused(agents()), fused(unmarked(agents())))
		return kvitui.Column(ui, kvitui.SizeSpace, children...)
	})
	for _, look := range threeLooks {
		s.SetLook(look)
		s.Sync()
		img := s.Capture()
		for _, p := range pairs {
			var a, b geom.Rect
			s.Do(func() { a, b = rootRect(p.with), rootRect(p.without) })
			if a.Size != b.Size {
				t.Errorf("%s look, %s: %v with marks and %v without", look, p.name, a.Size, b.Size)
				continue
			}
			size := image.Pt(int(a.Width), int(a.Height))
			if differ, drawn := sameStretch(img, image.Pt(int(a.X), int(a.Y)), image.Pt(int(b.X), int(b.Y)), size); differ != 0 || drawn == 0 {
				t.Errorf("%s look, %s: %d pixels differ from one without marks, with %d drawn", look, p.name, differ, drawn)
			}
		}
	}
	for _, sel := range selects {
		if n := s.Node(sel); n == nil || n.Name != "Agent" || n.Value != "Comet" || n.Description != "" {
			t.Errorf("the closed select is told to a screen reader as %+v", n)
		}
	}
}

// A screen reader is told an option's words and then its mark in words, or the
// mark itself where the app gives no words for it, and nothing more on a line
// without one. The system's own menu, which draws no marks, has the same in the
// words of its line.
func TestAMarkIsToldInWords(t *testing.T) {
	var sel *kvitui.Select
	options := append(agents(),
		kvitui.Option{Value: "bare", Label: "Nova", Mark: "XL"},
		kvitui.Option{Value: "words alone", Label: "Quasar", MarkWords: "Huge agent"})
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		sel = kvitui.NewSelect(ui, "Agent", options...)
		return kvitui.Width(ui, kvitui.Px(260), sel)
	})
	lines, _, _ := openList(s, sel)
	want := []struct{ told, system string }{
		{"Large agent", "Orbit (Large agent)"}, {"Medium agent", "Comet (Medium agent)"}, {"Small agent", "Comet Mini (Small agent)"},
		{"", "Ask each time"}, {"XL", "Nova (XL)"}, {"", "Quasar"},
	}
	var system []string
	s.Do(func() { system = kvitui.SystemListWords(sel) })
	if len(system) != len(want) {
		t.Fatalf("the system's menu has the lines %q", system)
	}
	for i, n := range lines {
		if n.Name != options[i].Label || n.Description != want[i].told {
			t.Errorf("a screen reader is told %q and then %q, want %q and then %q", n.Name, n.Description, options[i].Label, want[i].told)
		}
		if system[i] != want[i].system {
			t.Errorf("the system's menu says %q, want %q", system[i], want[i].system)
		}
	}
	s.CheckNamed()
}

// Typing finds an option by its own words, never by its mark or the words for
// the mark.
func TestTypingPassesOverAnOptionsMark(t *testing.T) {
	var sel *kvitui.Select
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		sel = kvitui.NewSelect(ui, "Agent", agents()...)
		return kvitui.Width(ui, kvitui.Px(260), sel)
	})
	for _, c := range []struct{ typed, want string }{{"l", "orbit"}, {"s", "orbit"}, {"m", "orbit"}, {"a", "ask"}} {
		s.Do(func() { sel.Current = "orbit"; sel.Focus() })
		s.Screen.Type(c.typed)
		s.Sync()
		var got string
		s.Do(func() { got = sel.Current })
		if got != c.want {
			t.Errorf("typing %q chooses %q, want %q", c.typed, got, c.want)
		}
	}
}
