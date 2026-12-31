package kvitui

import (
	"github.com/kvit-s/kvit-ui/kvitui/icons"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/accessibility"
	"github.com/richardwilkes/unison/enums/mod"
)

// SearchField is a field that filters something. It differs from Field in
// what it does rather than how it looks: a magnifier makes it findable
// without reading the placeholder, a clear button appears only when there is
// something to clear, and Escape clears rather than reverting, which is what
// a reader expects of a filter. It also says how many things the filter
// left, because filtering is the one interaction whose whole outcome happens
// somewhere else on the screen, and a screen reader user typing into a
// filter that says nothing gets no feedback at all.
type SearchField struct {
	Field
	// Matches is how many things the filter left; below zero says nothing,
	// for a filter whose result is not a countable list.
	Matches int
	// MatchedNoun is the word for one of them, "result" unless set.
	MatchedNoun string
	// MatchedNounPlural is the word for several; "" adds an s.
	MatchedNounPlural string

	clear *IconButton
}

// NewSearchField returns an empty filter field.
func NewSearchField(ui *UI) *SearchField {
	s := &SearchField{Matches: -1, MatchedNoun: "result"}
	s.ui = ui
	s.Self = s
	s.initField(ui, false)
	s.Placeholder = "Filter…"
	m := ui.Interface
	s.padLeft = func() float32 {
		if l, ok := s.systemLook(); ok {
			if l.m.SearchSymbolEnd {
				return l.px(l.m.FieldPaddingLeft)
			}
			return l.px(l.m.SearchButton)
		}
		return float32(m.ControlHeight())
	}
	s.padRight = func() float32 {
		if l, ok := s.systemLook(); ok {
			return searchEndRoom(l, s.Text() != "")
		}
		if s.Text() != "" {
			return float32(m.ControlHeight())
		}
		return float32(m.SpaceNear())
	}
	s.decorate = func(gc *unison.Canvas, box geom.Rect) {
		g, ok := icons.Glyph("search")
		if !ok {
			return
		}
		if l, ok := s.systemLook(); ok {
			// Windows puts the magnifier in a part of its own at the field's
			// end, the Mac at its start.
			part := geom.NewRect(box.X, box.Y, l.px(l.m.SearchButton), box.Height)
			if l.m.SearchSymbolEnd {
				part.X = box.Right() - l.px(l.m.SearchEnd) - part.Width
			}
			drawGlyph(gc, ui, g, l.px(l.m.FieldGlyph), ui.Theme.Tokens().TextSecondary, part)
			return
		}
		sz := float32(m.IconSizeSmall())
		drawGlyph(gc, ui, g, sz, ui.Theme.Tokens().TextFaint,
			geom.NewRect(box.X+float32(m.SpaceNear()), box.Y+(box.Height-sz)/2, sz, sz))
	}
	// The clear button is a control's height square, the size of every
	// other control, over the field's right end, and no taller than the
	// field.
	s.clear = NewIconButton(ui, "close", "Clear")
	s.clear.OnClick = func() {
		s.replaceText("")
		s.edit.RequestFocus()
	}
	s.AddChildAtIndex(s.clear, 0)
	ui.fieldButton(s.clear, false)
	// The button is shown only while there is text to clear. That changes
	// with the text rather than at the next layout, since unison gives the
	// keyboard to a shown button before the text.
	showClear := func() { s.clear.Hidden = s.Text() == "" }
	showClear()
	s.changed = showClear
	s.place = func(box geom.Rect) {
		showClear()
		if l, ok := s.systemLook(); ok {
			// The system's clear button, before the magnifier where the
			// magnifier is at the end.
			w := l.px(l.m.SearchButton)
			x := box.Right() - l.px(l.m.SearchEnd) - w
			if l.m.SearchSymbolEnd {
				x -= w + l.px(l.m.SearchGap)
			}
			s.clear.SetFrameRect(geom.NewRect(x, box.Y, w, box.Height))
			return
		}
		// No taller than the field, which in the Mac look is shorter than
		// Kvit's control height.
		c := min(float32(m.ControlHeight()), box.Height)
		s.clear.SetFrameRect(geom.NewRect(box.Right()-c, box.Y+(box.Height-c)/2, c, c))
	}
	keyDown := s.edit.KeyDownCallback
	s.edit.KeyDownCallback = func(key unison.KeyCode, mods mod.Modifiers, repeat bool) bool {
		if key == unison.KeyEscape && s.Text() != "" {
			s.replaceText("")
			return true
		}
		return keyDown(key, mods, repeat)
	}
	named := s.edit.Accessibility.Callback
	s.edit.Accessibility.Callback = func(n *accessibility.Node) {
		named(n)
		if n.Name == "" {
			n.Name = "Filter"
		}
		n.Description = s.MatchPhrase()
	}
	return s
}

// MatchPhrase is what a screen reader is told the filter left: "1 transaction",
// "250,000 transactions", or "" when the count is not given.
func (s *SearchField) MatchPhrase() string {
	return s.ui.CountPhrase(s.Matches, s.MatchedNoun, s.MatchedNounPlural)
}

// searchEndRoom is the room a search field holds back at its end in a system look:
// the magnifier's part where it is at the end, and the clear button's while
// there is text to clear, with the space after them; otherwise the look's
// padding.
func searchEndRoom(l systemLook, clearing bool) float32 {
	m := l.m
	room := l.px(m.SearchEnd)
	if m.SearchSymbolEnd {
		room += l.px(m.SearchButton)
		if clearing {
			room += l.px(m.SearchGap) + l.px(m.SearchButton)
		}
		return room
	}
	if clearing {
		return room + l.px(m.SearchButton)
	}
	return l.px(m.FieldPaddingRight)
}
