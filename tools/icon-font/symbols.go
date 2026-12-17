package main

// Kvit's own symbols take the characters from U+F800, above Phosphor's own
// (U+E000 to U+EE83 in its release 2.1), so a later Phosphor release is
// unlikely to want one of them; the tool stops if one does.
const (
	firstChar = 0xf800
	lastChar  = 0xf8ff
)

// symbol is one of Kvit's own symbols: the name kvitui/icons/catalog_gen.go
// gives it, its character, and its drawing as lines in Phosphor's grid (256
// units, y down), stroked as Phosphor's regular weight strokes.
type symbol struct {
	name  string
	char  rune
	lines []line
}

// symbols are drawn where a symbol the Kvit apps need has no glyph in
// Phosphor. Append a new one with the next character; the tool keeps them
// in this order at the end of the font.
var symbols = []symbol{
	{name: "inbox-arrow-down", char: 0xf800, lines: inboxArrowDown()},
}

// inboxArrowDown is an open tray with an arrow coming down into it: the
// shape of Heroicons' outline inbox-arrow-down (MIT licence,
// Heroicons-LICENSE.txt in icons), redrawn on Phosphor's grid in the box
// Phosphor's own tray takes (40 to 216 each way, as the stroke's centre),
// so it neither grows nor shrinks beside tray.
//
// The arrow stands above the tray, its stem on the centre line from the top
// of the box, and points down through the tray's open mouth. The tray has
// no top edge: a short lip each side turns into a wall slanting out and
// down to the full width at the shelf, which drops in the middle into a
// shallow trough; below the shelf the sides run straight down to a flat
// bottom.
func inboxArrowDown() []line {
	// The tray's levels and sides lie at 8 + 16k, as Phosphor's tray's do,
	// so its lines fill whole pixel rows at 16 and 32 pixels and stay sharp;
	// and the lips end 20 units clear of the arrow's arms, more than a pixel
	// at 16 pixels, so the two do not run together.
	const (
		left, right = 40, 216
		mid         = 128
		top, bottom = 40, 216
		// The arrow's tip, and how far each arm of its head reaches back
		// and out from it.
		tip, arm = 128, 24
		// The lips: their height, and where each turns into its wall and
		// where it ends.
		lip, lipWall, lipEnd = 88, 56, 72
		// The shelf's height and the trough's floor, where the shelf turns
		// down into the trough and where the floor begins.
		shelf, floor, shelfEnd, floorStart = 136, 168, 84, 104
		// corner is the radius of every rounded corner, as Phosphor's
		// rectangles round theirs.
		corner = 8
	)
	return []line{
		open(0, pt{mid, top}, pt{mid, tip}),
		open(0, pt{mid - arm, tip - arm}, pt{mid, tip}, pt{mid + arm, tip - arm}),
		open(corner,
			pt{lipEnd, lip}, pt{lipWall, lip}, pt{left, shelf},
			pt{left, bottom}, pt{right, bottom},
			pt{right, shelf}, pt{grid - lipWall, lip}, pt{grid - lipEnd, lip}),
		open(corner,
			pt{left, shelf}, pt{shelfEnd, shelf}, pt{floorStart, floor},
			pt{grid - floorStart, floor}, pt{grid - shelfEnd, shelf}, pt{right, shelf}),
	}
}
