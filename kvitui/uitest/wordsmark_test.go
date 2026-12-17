package uitest

import (
	"image"
	"slices"
	"testing"

	"github.com/richardwilkes/unison/accessibility"
)

// Each mark's number is drawn where it reads as that thing's own: touching
// its outline, on no text, and not at the height of another row beside it,
// nor on another thing's words or symbol. The things here are those of Kvit
// Works' track list with its menu bar, where the numbers of the File, Edit
// and View menus and of the "main" row were drawn beside the menu or the row
// next to them: menu titles packed edge to edge above a symbol button and a
// heading, a project's tile in the rail beside rows of a list.
func TestTagsReadAsTheirOwnRows(t *testing.T) {
	bounds := image.Rect(0, 0, 420, 200)
	type thing struct {
		name  string
		box   image.Rectangle
		words []image.Rectangle // the lines of text it draws
		num   string
	}
	things := []thing{
		{"menu bar", image.Rect(0, 0, 420, 24), nil, "2"},
		{"File", image.Rect(6, 0, 41, 24), []image.Rectangle{image.Rect(14, 3, 33, 20)}, "3"},
		{"Edit", image.Rect(41, 0, 78, 24), []image.Rectangle{image.Rect(49, 3, 70, 20)}, "4"},
		{"View", image.Rect(78, 0, 120, 24), []image.Rectangle{image.Rect(86, 3, 112, 20)}, "5"},
		{"Go", image.Rect(120, 0, 152, 24), []image.Rectangle{image.Rect(128, 3, 144, 20)}, "6"},
		{"Show inbox", image.Rect(10, 32, 42, 64), nil, "11,12"},
		{"Projects", image.Rect(0, 68, 42, 108), nil, "13"},
		{"atlas tile", image.Rect(0, 68, 52, 108), []image.Rectangle{image.Rect(20, 83, 32, 97)}, "14"},
		{"atlas heading", image.Rect(60, 37, 351, 54), []image.Rectangle{image.Rect(60, 37, 89, 54)}, "21,22"},
		{"Tracks", image.Rect(56, 68, 377, 140), nil, "24"},
		{"New track", image.Rect(56, 68, 377, 92), []image.Rectangle{image.Rect(79, 71, 135, 88)}, "25,26"},
		{"main", image.Rect(56, 92, 377, 116), []image.Rectangle{image.Rect(79, 95, 107, 112)}, "27"},
		{"Question keys", image.Rect(56, 116, 377, 140), []image.Rectangle{image.Rect(64, 119, 148, 136)}, "28,29"},
		{"detail pane", image.Rect(385, 28, 420, 200), nil, "60"},
	}
	var marks []*markBox
	var lettering []image.Rectangle
	for _, th := range things {
		marks = append(marks, &markBox{box: th.box, r: th.box.Inset(-markLine).Intersect(bounds), nums: []string{th.num}})
		lettering = append(lettering, th.words...)
	}
	// The tile sits in the list of projects, though its box is wider.
	marks[6].nodes, marks[7].ups = []accessibility.NodeID{1}, []accessibility.NodeID{1}
	showsOf(marks, lettering)
	tags, ties := placeTags(marks, bounds, lettering)
	for i, th := range things {
		m, tag := marks[i], tags[i]
		if ties[i] || gap(tag, m.r) > 0 {
			t.Errorf("%s's number at %v does not touch its outline %v", th.name, tag, m.r)
		}
		if slices.ContainsFunc(lettering, tag.Overlaps) {
			t.Errorf("%s's number at %v covers text", th.name, tag)
		}
		for j, o := range marks {
			if j == i || o.holds(m) || m.box.In(o.box) {
				continue
			}
			if besideRow(tag, o.box) || slices.ContainsFunc(o.shows, tag.Overlaps) {
				t.Errorf("%s's number at %v reads as %s's, at %v", th.name, tag, things[j].name, o.box)
			}
		}
	}
	// The numbers of the menus packed edge to edge, which have no room
	// beside them in the bar, are under their own titles' words or before
	// them, and the row's, with the detail pane to its right, is inside it,
	// at its empty right end.
	for i, want := range map[int]func(image.Rectangle) bool{
		1:  func(c image.Rectangle) bool { return c.Max.X <= 14 && c.Max.Y <= 24 },  // before "File"
		2:  func(c image.Rectangle) bool { return c.Min.X >= 41 && c.Max.X <= 78 },  // under "Edit"
		3:  func(c image.Rectangle) bool { return c.Min.X >= 78 && c.Max.X <= 120 }, // under "View"
		11: func(c image.Rectangle) bool { return c.In(marks[11].r) && c.Min.X >= 107 },
	} {
		if !want(tags[i]) {
			t.Errorf("%s's number is at %v", things[i].name, tags[i])
		}
	}
}
