package kvitui_test

import (
	"slices"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/unison"
)

// A row and a card that can be pressed are tinted while the pointer is on
// their words, and on a row in the card nobody presses, in Kvit's own look as
// in the systems'. In Kvit's own they are not while it is on a button or a row
// with a press of its own, whose tint is the same colour and has to be seen; a
// system look keeps them tinted there, as the system does. The Mac marks no row
// of a list under the pointer.
func TestARowAndACardAreTintedOverTheirWords(t *testing.T) {
	for _, look := range threeLooks {
		t.Run(look.String(), func(t *testing.T) {
			var row, inner, plain *kvitui.ListRow
			var card *kvitui.Card
			var words, heading, innerWords, plainWords *kvitui.Label
			var button *kvitui.IconButton
			s := uitest.Open(t, uitest.Options{Look: look}, func(ui *kvitui.UI) unison.Paneler {
				words, button = kvitui.NewLabel(ui, "Savings"), kvitui.NewIconButton(ui, "trash", "Delete")
				row = kvitui.NewListRow(ui, words, button)
				innerWords, plainWords, heading = kvitui.NewLabel(ui, "Open the statement"), kvitui.NewLabel(ui, "Paid monthly"), kvitui.NewLabel(ui, "Joint account")
				inner, plain = kvitui.NewListRow(ui, innerWords), kvitui.NewListRow(ui, plainWords)
				card = kvitui.NewCard(ui, heading, plain, inner)
				row.Interactive, inner.Interactive, card.Interactive = true, true, true
				return kvitui.Width(ui, kvitui.Px(300), kvitui.Stack(ui, kvitui.SizeSpaceLoose, row, card))
			})
			// A point of the row, and of the card, with nothing drawn on it.
			width := func(p unison.Paneler) (w float32) {
				s.Do(func() { w = p.AsPanel().ContentRect(true).Width })
				return w
			}
			rowAt, cardAt, innerAt := width(row)*0.75, width(card)*0.75, width(inner)*0.75
			away := s.Screen.PanelCenter(s.Window.Content())
			s.Screen.MouseMove(away, 0)
			rowRest, cardRest, innerRest := colourAt(s, row, rowAt, 8), colourAt(s, card, cardAt, 6), colourAt(s, inner, innerAt, 8)
			system := look != kvitui.LookKvit
			for _, c := range []struct {
				on               string
				over             unison.Paneler
				row, card, inner bool
			}{
				{"the row's words", words, true, false, false},
				{"the row's button", button, system, false, false},
				{"the card's words", heading, false, true, false},
				{"the words of a row in the card nobody presses", plainWords, false, true, false},
				{"the words of a row in the card", innerWords, false, system, true},
			} {
				s.Screen.MouseMove(s.Screen.PanelCenter(c.over), 0)
				wantRow := c.row && look != kvitui.LookMac
				if got := !sameColour(colourAt(s, row, rowAt, 8), rowRest); got != wantRow {
					t.Errorf("with the pointer on %s the row is tinted: %v, want %v", c.on, got, wantRow)
				}
				if got := !sameColour(colourAt(s, card, cardAt, 6), cardRest); got != c.card {
					t.Errorf("with the pointer on %s the card is tinted: %v, want %v", c.on, got, c.card)
				}
				if got := !sameColour(colourAt(s, inner, innerAt, 8), innerRest); c.inner && !got && look != kvitui.LookMac {
					t.Errorf("with the pointer on %s the row in the card is not tinted", c.on)
				}
			}
			s.Screen.MouseMove(away, 0)
			if !sameColour(colourAt(s, row, rowAt, 8), rowRest) || !sameColour(colourAt(s, card, cardAt, 6), cardRest) {
				t.Error("a row or a card is still tinted once the pointer has left it")
			}
		})
	}
}

// In Kvit's own look a card that can be pressed is tinted while the pointer is
// on a part whose press goes to the card: a button that cannot be pressed now,
// or a heading that does not open and close. It is not over a part that takes
// the press itself, as text that can be selected does. A tooltip over the whole
// card asks a different question, whether the part is a control or plain words,
// so it gives way to the disabled button and shows over the text.
func TestACardIsTintedWhereAPressIsItsOwn(t *testing.T) {
	var card *kvitui.Card
	var tip *kvitui.Tooltip
	var off *kvitui.Button
	var heading, folds *kvitui.SectionHeading
	var chosen *kvitui.Label
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		off, chosen = kvitui.NewButton(ui, "Send"), kvitui.NewLabel(ui, "Reference 4471")
		heading, folds = kvitui.NewSectionHeading(ui, "Payments"), kvitui.NewSectionHeading(ui, "Transfers")
		off.SetEnabled(false)
		chosen.Selectable, folds.Collapsible = true, true
		card = kvitui.NewCard(ui, off, chosen, heading, folds)
		card.Interactive = true
		tip = kvitui.AddTooltip(ui, card, func() string { return "Joint account" })
		tip.Whole = true
		return kvitui.Width(ui, kvitui.Px(300), card)
	})
	away := s.Screen.PanelCenter(s.Window.Content())
	s.Screen.MouseMove(away, 0)
	rest := colourAt(s, card, 60, 6)
	for _, c := range []struct {
		on          string
		over        unison.Paneler
		tinted, tip bool
	}{
		{"a button that cannot be pressed", off, true, false},
		{"text that can be selected", chosen, false, true},
		{"a heading that does not open and close", heading, true, true},
		{"a heading that opens and closes", folds, false, false},
	} {
		s.Screen.MouseMove(s.Screen.PanelCenter(c.over), 0)
		s.Screen.Sync()
		if got := !sameColour(colourAt(s, card, 60, 6), rest); got != c.tinted {
			t.Errorf("with the pointer on %s the card is tinted: %v, want %v", c.on, got, c.tinted)
		}
		var told bool
		s.Do(func() { told = slices.Contains(s.Window.WholeTipsTold(), tip) })
		if told != c.tip {
			t.Errorf("with the pointer on %s the card's tooltip is due: %v, want %v", c.on, told, c.tip)
		}
	}
}
