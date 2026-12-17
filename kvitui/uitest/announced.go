package uitest

import (
	"strings"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/role"
)

// Unannounced lists the controls in a window that a screen reader is told
// nothing about, though Tab stops on them or would if they were not disabled.
// Unnamed cannot find these, since it reads what a screen reader is told and
// they are not in it. The usual cause is a control put inside something
// announced as a heading or a line of text: unison leaves out whatever those
// hold. Call it from the test, not on the interface's thread.
func Unannounced(screen *unison.HeadlessScreen, w *kvitui.Window) []string {
	if screen.AccessibilityTree(w.Window) == nil {
		return nil
	}
	var out []string
	screen.Do(func() {
		var walk func(p *unison.Panel)
		walk = func(p *unison.Panel) {
			if p.Hidden {
				return
			}
			if why := whyUnannounced(screen, p); why != "" {
				out = append(out, stopName(p)+" is not announced: "+why)
			}
			for _, c := range p.Children() {
				walk(c)
			}
		}
		walk(w.Content())
	})
	return out
}

// whyUnannounced says why a screen reader is told nothing about a control,
// and is "" for one it is told about and for a panel that is no control.
func whyUnannounced(screen *unison.HeadlessScreen, p *unison.Panel) string {
	n := screen.AccessibilityNodeFor(p)
	if !p.Focusable() {
		// A disabled control takes no focus and is still announced, as
		// unavailable. One that is left out on purpose says so itself.
		_, acts := p.Self.(unison.AccessibilityActor)
		if !acts || p.Enabled() || n != nil || p.Accessibility.Role == role.None {
			return ""
		}
	}
	switch {
	case n != nil && !n.Ignored:
		return ""
	case n != nil:
		return "it is marked for a screen reader to pass over"
	case p.Accessibility.Role == role.None:
		return "its role is none"
	}
	for q := p.Parent(); q != nil; q = q.Parent() {
		if in := screen.AccessibilityNodeFor(q); in != nil {
			return "it is inside the " + strings.ToLower(in.Role.String()) + " " + quote(in.Name) + ", and a screen reader is told nothing of what that holds"
		}
	}
	return "nothing around it is announced either"
}
