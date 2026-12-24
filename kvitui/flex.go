package kvitui

import (
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
)

// flex is unison's flex layout with one difference: a child's height is
// always the one it has at the width it gets.
//
// unison's asks a child for its size with no width first, and asks again at
// the child's width only when that is not the width in the first answer. When
// it is, unison keeps the height of the first answer, which the child may not
// have at that width: wrapped words under something of a fixed width answer
// that width and the height of one line, and an editor may answer the width it
// last had.
type flex struct {
	unison.FlexLayout
	measured flexMeasured
}

// oneColumn is the flex layout of a panel whose children are stacked with no
// gap.
func oneColumn() *flex { return &flex{FlexLayout: unison.FlexLayout{Columns: 1}} }

// LayoutSizes implements unison.Layout.
func (f *flex) LayoutSizes(target *unison.Panel, hint geom.Size) (minSize, prefSize, maxSize geom.Size) {
	return f.measured.sizes(&f.FlexLayout, target, hint)
}

// PerformLayout implements unison.Layout.
func (f *flex) PerformLayout(target *unison.Panel) { f.measured.place(&f.FlexLayout, target) }

// flexMeasured runs a flex layout on a panel standing in for the one laid
// out, whose children stand in for that one's children. A stand-in answers
// what its child answers, so the layout places everything as it would have,
// but the answer the layout goes by can be put right first.
type flexMeasured struct {
	stand *unison.Panel
	edge  *flexEdge
	parts []*flexPart
}

// flexEdge is the stand-in's border: the insets of the panel it stands in
// for, so that its children are where that one's are.
type flexEdge struct{ in geom.Insets }

func (e *flexEdge) Insets() geom.Insets            { return e.in }
func (e *flexEdge) Draw(*unison.Canvas, geom.Rect) {}

// flexPart stands in for one child.
type flexPart struct {
	unison.Panel
	child *unison.Panel
	// answers are the child's sizes for the questions asked during one size
	// question or layout, so that running the layout again asks nothing new.
	answers map[geom.Size]flexAnswer
	// atWidth is whether the layout asked for the size at a width.
	atWidth bool
}

type flexAnswer struct{ least, pref, most geom.Size }

func (p *flexPart) ask(hint geom.Size) flexAnswer {
	a, ok := p.answers[hint]
	if !ok {
		a.least, a.pref, a.most = p.child.Sizes(hint)
		p.answers[hint] = a
	}
	return a
}

func newFlexPart() *flexPart {
	p := &flexPart{answers: make(map[geom.Size]flexAnswer)}
	p.Self = p
	p.SetSizer(func(hint geom.Size) (minSize, prefSize, maxSize geom.Size) {
		p.atWidth = p.atWidth || hint.Width > 0
		a := p.ask(hint)
		return a.least, a.pref, a.most
	})
	return p
}

// follow makes the stand-ins those of target and its children, with the
// children's layout data and nothing asked yet.
func (m *flexMeasured) follow(target *unison.Panel) {
	if m.stand == nil {
		m.stand, m.edge = unison.NewPanel(), &flexEdge{}
		m.stand.SetBorder(m.edge)
	}
	m.edge.in = insetsOf(target)
	children := target.Children()
	for len(m.parts) < len(children) {
		p := newFlexPart()
		m.parts = append(m.parts, p)
		m.stand.AddChild(p)
	}
	for len(m.parts) > len(children) {
		last := len(m.parts) - 1
		m.stand.RemoveChildAtIndex(last)
		m.parts[last] = nil
		m.parts = m.parts[:last]
	}
	for i, c := range children {
		p := m.parts[i]
		p.child = c
		clear(p.answers)
		p.SetLayoutData(c.LayoutData())
	}
}

// settle lays the stand-ins out in a size and puts right the first answer of
// each child that the layout never asked at a width, and so gives the width in
// that answer. It reports whether any height changed, after which the layout
// has to run again.
func (m *flexMeasured) settle(f *unison.FlexLayout, size geom.Size) (changed bool) {
	for _, p := range m.parts {
		p.atWidth = false
	}
	m.stand.SetFrameRect(geom.Rect{Size: size})
	f.PerformLayout(m.stand)
	for _, p := range m.parts {
		// The layout gives a child with no data of its own some.
		data, ok := p.LayoutData().(*unison.FlexLayoutData)
		if !ok || p.atWidth || data.SizeHint.Height >= 1 || sameHeight(p.child) {
			continue
		}
		first := p.ask(geom.Size{})
		width := max(first.pref.Width, data.MinSize.Width)
		if width <= 0 {
			continue
		}
		at := p.ask(geom.NewSize(width, 0))
		if at.pref.Height == first.pref.Height {
			continue
		}
		first.least.Height, first.pref.Height = at.least.Height, at.pref.Height
		p.answers[geom.Size{}] = first
		changed = true
	}
	return changed
}

// sameHeight reports whether a panel is one of the library's own parts whose
// height is the same at any width. They are most of what rows hold, and
// asking each of them again would take time for nothing.
func sameHeight(p *unison.Panel) bool {
	if p.Layout() != nil {
		return false
	}
	switch c := p.Self.(type) {
	case *Label:
		return !c.Wrap
	case *Button, *IconButton, *Icon:
		return true
	}
	return false
}

// keepData gives the children the layout data the layout gave their
// stand-ins, as it gives a child without any.
func (m *flexMeasured) keepData() {
	for _, p := range m.parts {
		data, ok := p.LayoutData().(*unison.FlexLayoutData)
		if own, _ := p.child.LayoutData().(*unison.FlexLayoutData); ok && own != data {
			p.child.SetLayoutData(data)
		}
	}
}

func (m *flexMeasured) sizes(f *unison.FlexLayout, target *unison.Panel, hint geom.Size) (minSize, prefSize, maxSize geom.Size) {
	m.follow(target)
	// Asked with no width, a panel is asked again at the one it gets, so the
	// answers are left as they are.
	if hint.Width > m.edge.in.Width() {
		m.settle(f, hint)
	}
	minSize, prefSize, maxSize = f.LayoutSizes(m.stand, hint)
	m.keepData()
	return minSize, prefSize, maxSize
}

func (m *flexMeasured) place(f *unison.FlexLayout, target *unison.Panel) {
	m.follow(target)
	if m.settle(f, target.ContentRect(true).Size) {
		f.PerformLayout(m.stand)
	}
	m.keepData()
	for _, p := range m.parts {
		p.child.SetFrameRect(p.FrameRect())
	}
}
