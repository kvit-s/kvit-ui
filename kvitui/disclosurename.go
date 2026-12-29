package kvitui

import (
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/role"
)

// DisclosureName places a disclosure chevron just after a single-line
// name. The name keeps its own presses and keyboard focus. The row decides
// what to open and whether to move the rows below it.
type DisclosureName struct {
	unison.Panel
	ui   *UI
	name *unison.Panel
	// Mark is the chevron to update with SetExpanded and SetHidden.
	Mark *DisclosureMark
}

// NewDisclosureName pairs a name with a closed chevron. Use a Label or
// Link for a name that ends in an ellipsis when space runs short. A custom
// panel should report its visible width when asked for Sizes at a width.
func NewDisclosureName(ui *UI, name unison.Paneler) *DisclosureName {
	n := &DisclosureName{ui: ui, name: name.AsPanel(), Mark: NewDisclosureMark(ui)}
	n.Self = n
	n.Accessibility.Role = role.None
	n.AddChild(name)
	n.AddChild(n.Mark)
	n.SetLayout(disclosureNameLayout{n})
	return n
}

type disclosureNameLayout struct{ n *DisclosureName }

func (l disclosureNameLayout) LayoutSizes(target *unison.Panel, _ geom.Size) (minSize, prefSize, maxSize geom.Size) {
	n := l.n
	in := insetsOf(target)
	least, pref, _ := n.name.Sizes(geom.Size{})
	if !n.Mark.Hidden {
		room := n.ui.DisclosureMarkRoom()
		least.Width += room
		pref.Width += room
		pref.Height = max(pref.Height, n.ui.disclosureMarkSide())
	}
	h := pref.Height + in.Height()
	return geom.NewSize(least.Width+in.Width(), h), geom.NewSize(pref.Width+in.Width(), h), geom.NewSize(unison.DefaultMaxSize, h)
}

func (l disclosureNameLayout) PerformLayout(target *unison.Panel) {
	n := l.n
	r := target.ContentRect(false)
	room := r.Width
	if !n.Mark.Hidden {
		room -= n.ui.DisclosureMarkRoom()
	}
	_, pref, _ := n.name.Sizes(geom.NewSize(max(0, room), 0))
	w, h := min(pref.Width, max(0, room)), min(pref.Height, r.Height)
	if !n.Mark.Hidden && pref.Width > room {
		w = n.shortenedWidth(w)
	}
	n.name.SetFrameRect(geom.NewRect(r.X, r.CenterY()-h/2, w, h))
	if n.Mark.Hidden {
		n.Mark.SetFrameRect(geom.Rect{})
	} else {
		n.Mark.SetFrameRect(n.ui.DisclosureMarkBox(r, r.X+w))
	}
}

// Label and Link ask for their full width even when offered less. Measure
// the line they will actually draw so the gap starts at the ellipsis and
// the link ends before the gap. A partial ellipsis would be unreadable.
func (n *DisclosureName) shortenedWidth(room float32) float32 {
	before := insetsOf(n.name).Width()
	var width float32
	switch name := n.name.Self.(type) {
	case *Label:
		width, _ = name.layout(room - before).Size()
	case *Link:
		before += name.symbolWidth()
		width, _ = name.layout(room - before).Size()
	default:
		return room
	}
	if before+width > room {
		return 0
	}
	return before + width
}
