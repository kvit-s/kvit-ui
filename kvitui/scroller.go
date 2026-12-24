package kvitui

import "github.com/richardwilkes/unison"

// Scroller is a panel of an app's own that scrolls one of its children
// itself, with the wheel, a bar and the keyboard focus, rather than through a
// Region or a unison scroll panel. ScrolledChild is that child: one of the
// panel's direct children, or nil while it scrolls none.
//
// uitest.Reach and Session.CheckReach look for the method on Panel.Self, and
// then let what is inside the child lie outside what the panel shows, as they
// do in a Region. An app need not name the interface for that; a line such as
//
//	var _ kvitui.Scroller = (*cardHolder)(nil)
//
// has the compiler check that the method is spelled as it is here.
type Scroller interface {
	ScrolledChild() *unison.Panel
}
