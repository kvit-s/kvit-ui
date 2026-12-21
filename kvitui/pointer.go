package kvitui

import (
	"weak"

	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/mod"
)

// pointerWatchedKey is the client-data key under which a window keeps the
// listeners OnPointer gave it.
const pointerWatchedKey = "kvitui.pointerWatched"

// pointerListeners are a window's pointer listeners by their owners, held
// weakly, so neither a closed window nor a dropped panel is kept alive.
type pointerListeners map[weak.Pointer[unison.Panel]]func(where geom.Point, inside bool)

// OnPointer has a window tell f where the pointer is after every move, in the
// window's root coordinates, for as long as owner is alive; inside is false
// once the pointer has left the window. unison tells only the innermost panel
// under the pointer that the pointer arrived or left, so a panel that has to
// know the pointer is on anything inside it listens here, and asks PointerOn
// or PointerOver.
//
// A second call for the same owner replaces its listener. The window holds
// the owner weakly and f strongly, so f must not hold the owner, or a
// component the owner is part of, except through a weak pointer: otherwise
// the owner is never dropped. The pointer is also reported as gone and back
// when it crosses from one panel to the next, so a listener that acts on a
// change does so once the event is over.
func (u *UI) OnPointer(w *unison.Window, owner *unison.Panel, f func(where geom.Point, inside bool)) {
	if w == nil || owner == nil {
		return
	}
	listeners, ok := w.ClientData()[pointerWatchedKey].(pointerListeners)
	if !ok {
		listeners = pointerListeners{}
		w.ClientData()[pointerWatchedKey] = listeners
		tell := func(where geom.Point, inside bool) {
			for p, f := range listeners {
				if p.Value() == nil {
					delete(listeners, p)
					continue
				}
				f(where, inside)
			}
		}
		move, enter, exit := w.MouseMoveCallback, w.MouseEnterCallback, w.MouseExitCallback
		w.MouseMoveCallback = func(where geom.Point, mods mod.Modifiers) bool {
			tell(where, true)
			return move != nil && move(where, mods)
		}
		w.MouseEnterCallback = func(where geom.Point, mods mod.Modifiers) bool {
			tell(where, true)
			return enter != nil && enter(where, mods)
		}
		w.MouseExitCallback = func() bool {
			tell(geom.Point{}, false)
			return exit != nil && exit()
		}
	}
	listeners[weak.Make(owner)] = f
}

// PointerOver reports whether a root point is inside p's box, p being in a
// window and it and everything it sits in shown. The point and inside are
// what an OnPointer listener is given.
func PointerOver(p *unison.Panel, where geom.Point, inside bool) bool {
	if !inside || p == nil || p.Window() == nil || !allShown(p) {
		return false
	}
	return p.PointFromRoot(where).In(p.ContentRect(true))
}

// allShown reports whether p is shown: neither it nor any panel it is in is
// hidden.
func allShown(p *unison.Panel) bool {
	for ; p != nil; p = p.Parent() {
		if p.Hidden {
			return false
		}
	}
	return true
}

// PointerOn reports whether the innermost panel under a root point is p or
// inside p, so a part of p scrolled out of view or under a popup does not
// count.
func PointerOn(p *unison.Panel, where geom.Point, inside bool) bool {
	if !PointerOver(p, where, inside) {
		return false
	}
	content := p.Window().Content()
	for q := content.PanelAt(content.PointFromRoot(where)); q != nil; q = q.Parent() {
		if q == p {
			return true
		}
	}
	return false
}

// pressTaker is a component that says whether it is a control, so that a press
// on it is its own rather than what holds it. It says so disabled or not, and a
// press on a disabled one goes to what holds it.
type pressTaker interface{ takesPress() bool }

// pointedAt reports whether a row or a card that can be pressed is drawn as
// the one under the pointer, given what an OnPointer listener is. In a system
// look it is while the pointer is on it or on anything it holds, as the
// system's is. In Kvit's own look it is not while the pointer is on a part
// with a press of its own, such as a button: a press there does not press the
// row, and the two share the colour that says they are under the pointer, so
// the button's could not be seen on the row's.
func (u *UI) pointedAt(p *unison.Panel, where geom.Point, inside bool) bool {
	if !PointerOn(p, where, inside) {
		return false
	}
	if u.look != LookKvit {
		return true
	}
	content := p.Window().Content()
	for q := content.PanelAt(content.PointFromRoot(where)); q != nil && q != p; q = q.Parent() {
		switch part := q.Self.(type) {
		case *Field:
			// A press on its message is not the field's: the editor inside it,
			// a unison field, takes the presses.
		case pressTaker:
			if part.takesPress() && q.Enabled() {
				return false
			}
		case *Label:
			if part.Selectable {
				return false
			}
		case *unison.Field, *tableBody, *Tree:
			if q.Enabled() {
				return false
			}
		}
	}
	return true
}
