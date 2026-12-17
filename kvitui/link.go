package kvitui

import (
	"github.com/kvit-s/kvit-ui/kvitui/icons"
	"github.com/kvit-s/kvit-ui/kvitui/palette"
	"github.com/kvit-s/kvit-ui/kvitui/text"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/accessibility"
	"github.com/richardwilkes/unison/enums/role"
)

// Link is an inline destination or action, announced to screen readers as a
// link, never as a button. Hover and keyboard focus both turn it the accent
// colour and underline it; it grows no chevron, ground or border of its own.
// Space, Return and Enter follow it, as in a browser. A link made disabled
// with SetEnabled(false) is drawn in the disabled ink, takes no hover and
// keeps the arrow pointer; its Explanation then says why it cannot be
// followed.
type Link struct {
	control
	// Text is what the link says.
	Text string
	// Symbol is an optional meaning name drawn before the text.
	Symbol string
	// Role is the text's type role; RoleBody unless set.
	Role TypeRole
	// Explanation says in a sentence where following the link goes, for a
	// destination its words alone do not describe. It is the tooltip and the
	// accessible description.
	Explanation string
	// OnActivate runs when the link is followed.
	OnActivate func()
	// URL is where the link leads, for a link to a web page or a file: a
	// screen reader is told it, and following the link opens it in the
	// system's browser when OnActivate is not set.
	URL string

	lead unison.Paneler // drawn in place of the symbol (SetLead)
}

// NewLink returns a link in the body role.
func NewLink(ui *UI, s string) *Link {
	l := &Link{Text: s, Role: RoleBody}
	l.Self = l
	l.initControl(ui, l.follow, unison.KeySpace, unison.KeyReturn, unison.KeyNumPadEnter)
	// Keyboard focus shows as the accent colour and the underline, as hover
	// does; a link draws no ring.
	l.noRing = true
	l.SetSizer(l.sizes)
	l.DrawCallback = l.draw
	l.UpdateCursorCallback = func(geom.Point) *unison.Cursor {
		if !l.Enabled() {
			return ui.arrow(l)
		}
		return unison.PointingCursor()
	}
	l.tip = func() string { return l.Explanation }
	return l
}

// follow runs OnActivate, or opens the URL when there is none.
func (l *Link) follow() {
	switch {
	case l.OnActivate != nil:
		l.OnActivate()
	case l.URL != "":
		_ = unison.OpenBrowser(l.URL)
	}
}

func (l *Link) active() bool { return l.Enabled() && (l.hovered || l.KeyboardFocus()) }

// ink is the colour of the words and the symbol: the link colour, the accent
// while hovered or focused, and the disabled ink when it cannot be followed.
func (l *Link) ink() palette.Color {
	t := l.ui.Theme.Tokens()
	switch {
	case !l.Enabled():
		return t.TextDisabled
	case l.active():
		return t.Accent
	}
	return t.Link
}

func (l *Link) symbolWidth() float32 {
	m := l.ui.Interface
	switch {
	case l.lead != nil:
		return l.leadSize().Width + float32(m.SpaceNear())
	case l.Symbol != "":
		return float32(m.IconSizeSmall() + m.SpaceNear())
	}
	return 0
}

func (l *Link) layout(width float32) *text.Layout {
	st := l.ui.Type(l.Role, text.Regular, l.ink())
	st.Underline = l.active()
	return l.ui.Fonts.Layout([]text.Span{{Text: l.Text, Style: st}}, text.Options{MaxWidth: width, Elide: width > 0})
}

func (l *Link) sizes(geom.Size) (minSize, prefSize, maxSize geom.Size) {
	w, h := l.layout(0).Size()
	h = max(h, float32(l.ui.Interface.IconSizeSmall()))
	if l.lead != nil {
		h = max(h, l.leadSize().Height)
	}
	pref := geom.NewSize(l.symbolWidth()+w, h)
	// It can be made narrower, and is then cut short with "…"; given more
	// room than it needs, it keeps to its words on the left.
	return geom.NewSize(l.symbolWidth(), h), pref, geom.NewSize(unison.DefaultMaxSize, h)
}

func (l *Link) draw(gc *unison.Canvas, _ geom.Rect) {
	b := l.ContentRect(false)
	x := float32(0)
	if l.lead != nil {
		x = l.symbolWidth()
	} else if l.Symbol != "" {
		if g, ok := icons.Glyph(l.Symbol); ok {
			s := float32(l.ui.Interface.IconSizeSmall())
			drawGlyph(gc, l.ui, g, s, l.ink(), geom.NewRect(0, (b.Height-s)/2, s, s))
		}
		x = l.symbolWidth()
	}
	lay := l.layout(b.Width - x)
	_, h := lay.Size()
	lay.Draw(gc, x, (b.Height-h)/2)
}

// ProvideAccessibility describes the link by its words, with the explanation
// as its description.
func (l *Link) ProvideAccessibility(b *unison.AccessibilityBuilder) {
	n := b.Node()
	if n.Role == role.Auto {
		n.Role = role.Link
	}
	n.Name, n.URL = l.Text, l.URL
	if l.Explanation != "" {
		n.Description = l.Explanation
	}
	if l.Enabled() {
		n.Actions = n.Actions.With(accessibility.Press)
	}
}

// PerformAccessibilityAction follows the link for a screen reader.
func (l *Link) PerformAccessibilityAction(req accessibility.ActionRequest) bool {
	if req.Action != accessibility.Press || !l.Enabled() {
		return false
	}
	l.fire()
	return true
}
