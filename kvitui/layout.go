package kvitui

import (
	"math"

	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/align"
)

// spaced is a flex layout whose gap is a Measure, applied on every layout,
// so the gap follows the interface size rather than keeping the value it had
// when the panel was built. It measures its children as flex does.
type spaced struct {
	unison.FlexLayout
	measured   flexMeasured
	ui         *UI
	gap        Measure
	horizontal bool
}

func (s *spaced) apply() {
	g := float32(s.gap.Of(s.ui))
	if s.horizontal {
		s.HSpacing = g
	} else {
		s.VSpacing = g
	}
}

// LayoutSizes implements unison.Layout.
func (s *spaced) LayoutSizes(target *unison.Panel, hint geom.Size) (minSize, prefSize, maxSize geom.Size) {
	s.apply()
	return s.measured.sizes(&s.FlexLayout, target, hint)
}

// PerformLayout implements unison.Layout.
func (s *spaced) PerformLayout(target *unison.Panel) {
	s.apply()
	s.measured.place(&s.FlexLayout, target)
}

// Row lays panels out side by side, a gap apart, centred on one line. The
// row counts its children each time it lays them out, so a child added to it
// later, as when a row is made empty and filled afterwards, takes its own
// column at the end of the line like the ones it was made with, and a child
// with no layout data is centred on the line as they are.
func Row(ui *UI, gap Measure, children ...unison.Paneler) *unison.Panel {
	p := unison.NewPanel()
	p.SetLayout(NewRowLayout(ui, gap))
	for _, c := range children {
		if c.AsPanel().LayoutData() == nil {
			c.AsPanel().SetLayoutData(&unison.FlexLayoutData{VAlign: align.Middle})
		}
		p.AddChild(c)
	}
	return p
}

// NewRowLayout returns the layout Row gives its panel, for a panel Row does
// not make, such as a type that embeds unison.Panel: side by side, a gap
// apart, centred on one line, with one column for every child, hidden ones
// included, counted again before every size question and layout. A child
// with no layout data is given the middle alignment Row gives it. A hidden
// child keeps its room and its gap, as in any flex layout; a Line leaves it
// out.
func NewRowLayout(ui *UI, gap Measure) unison.Layout {
	return &rowLayout{spaced{FlexLayout: unison.FlexLayout{Columns: 1, VAlign: align.Middle}, ui: ui, gap: gap, horizontal: true}}
}

type rowLayout struct{ spaced }

func (l *rowLayout) sync(target *unison.Panel) {
	l.Columns = max(1, len(target.Children()))
	for _, c := range target.Children() {
		if c.LayoutData() == nil {
			c.SetLayoutData(&unison.FlexLayoutData{VAlign: align.Middle})
		}
	}
}

// LayoutSizes implements unison.Layout.
func (l *rowLayout) LayoutSizes(target *unison.Panel, hint geom.Size) (minSize, prefSize, maxSize geom.Size) {
	l.sync(target)
	return l.spaced.LayoutSizes(target, hint)
}

// PerformLayout implements unison.Layout.
func (l *rowLayout) PerformLayout(target *unison.Panel) {
	l.sync(target)
	l.spaced.PerformLayout(target)
}

// Column stacks panels top to bottom, a gap apart, each as wide as the
// column.
func Column(ui *UI, gap Measure, children ...unison.Paneler) *unison.Panel {
	p := unison.NewPanel()
	p.SetLayout(&spaced{FlexLayout: unison.FlexLayout{Columns: 1}, ui: ui, gap: gap})
	for _, c := range children {
		if c.AsPanel().LayoutData() == nil {
			c.AsPanel().SetLayoutData(&unison.FlexLayoutData{HAlign: align.Fill, HGrab: true})
		}
		p.AddChild(c)
	}
	return p
}

// padding is a border that is only space, a Measure wide on every side.
type padding struct {
	ui *UI
	m  Measure
}

func (p padding) Insets() geom.Insets                { return geom.NewUniformInsets(float32(p.m.Of(p.ui))) }
func (p padding) Draw(_ *unison.Canvas, _ geom.Rect) {}

// Padding is space on every side of a panel's content, a Measure wide, that
// follows the interface size. Set it with panel.SetBorder.
func Padding(ui *UI, m Measure) unison.Border { return padding{ui, m} }

// Insets is space inside a panel's edges, a Measure on each side; a nil
// Measure is no space. Set it with panel.SetBorder.
func Insets(ui *UI, top, left, bottom, right Measure) unison.Border {
	return insets{ui, top, left, bottom, right}
}

type insets struct {
	ui                       *UI
	top, left, bottom, right Measure
}

func (i insets) Insets() geom.Insets {
	return geom.Insets{Top: orZero(i.ui, i.top), Left: orZero(i.ui, i.left), Bottom: orZero(i.ui, i.bottom), Right: orZero(i.ui, i.right)}
}

func (i insets) Draw(*unison.Canvas, geom.Rect) {}

// Px is a Measure for a one-off design-pixel value, scaled with the
// interface size. Reach for a named Size… measure first.
func Px(design int) Measure {
	return func(m *tokens.Interface) int { return m.Px(design) }
}

// Width holds a panel to a width, as a Measure, and lets it take the height
// it needs at that width.
func Width(ui *UI, w Measure, child unison.Paneler) *unison.Panel {
	return Sized(ui, w, nil, child)
}

// Height holds a panel to a height, as a Measure, and lets it take the width
// its container gives it.
func Height(ui *UI, h Measure, child unison.Paneler) *unison.Panel {
	p := Sized(ui, nil, h, child)
	p.SetLayoutData(nil)
	return p
}

// Sized holds a panel to a width and a height, as Measures; a nil height
// lets it take the height it needs at that width.
func Sized(ui *UI, w, h Measure, child unison.Paneler) *unison.Panel {
	p := unison.NewPanel()
	p.AddChild(child)
	p.SetLayout(&fixedSize{ui: ui, w: w, h: h})
	// A column or row that fills its children would stretch this past the
	// width it holds, so it asks to be left at its own size.
	p.SetLayoutData(&unison.FlexLayoutData{HAlign: align.Start, VAlign: align.Middle})
	return p
}

// fixedSize is the layout Width and Sized use: it reports the measured size
// and lays its one child out to fill it. A panel's layout, when it has one,
// is what unison asks for its size, so a fixed size has to be a layout's
// answer.
type fixedSize struct {
	ui   *UI
	w, h Measure
}

func (f *fixedSize) LayoutSizes(target *unison.Panel, hint geom.Size) (minSize, prefSize, maxSize geom.Size) {
	if f.w == nil {
		// Only the height is held: the width is whatever the container gives.
		h := float32(f.h.Of(f.ui))
		var w float32
		for _, c := range target.Children() {
			_, pref, _ := c.Sizes(geom.NewSize(hint.Width, h))
			w = max(w, pref.Width)
		}
		return geom.NewSize(0, h), geom.NewSize(w, h), geom.NewSize(unison.DefaultMaxSize, h)
	}
	width := float32(f.w.Of(f.ui))
	var h float32
	if f.h != nil {
		h = float32(f.h.Of(f.ui))
	} else {
		for _, c := range target.Children() {
			_, pref, _ := c.Sizes(geom.NewSize(width, 0))
			h = max(h, pref.Height)
		}
	}
	size := geom.NewSize(width, h)
	if b := target.Border(); b != nil {
		size = size.Add(b.Insets().Size())
	}
	return size, size, size
}

func (f *fixedSize) PerformLayout(target *unison.Panel) {
	r := target.ContentRect(false)
	for _, c := range target.Children() {
		// A child that asks to be centred, as Centred asks, keeps its own
		// size in the middle; any other fills.
		box := r
		if d, ok := c.LayoutData().(*unison.FlexLayoutData); ok {
			_, pref, _ := c.Sizes(geom.NewSize(r.Width, 0))
			if d.HAlign == align.Middle {
				box.Width = min(pref.Width, r.Width)
				box.X = r.X + (r.Width-box.Width)/2
			}
			if d.VAlign == align.Middle {
				box.Height = min(pref.Height, r.Height)
				box.Y = r.Y + (r.Height-box.Height)/2
			}
		}
		c.SetFrameRect(box)
	}
}

// AtLeast wraps a layout so the panel is never shorter than a Measure.
func AtLeast(ui *UI, height Measure, l unison.Layout) unison.Layout {
	return &atLeast{Layout: l, ui: ui, h: height}
}

type atLeast struct {
	unison.Layout
	ui *UI
	h  Measure
}

func (a *atLeast) LayoutSizes(target *unison.Panel, hint geom.Size) (minSize, prefSize, maxSize geom.Size) {
	minSize, prefSize, maxSize = a.Layout.LayoutSizes(target, hint)
	h := float32(a.h.Of(a.ui))
	minSize.Height = max(minSize.Height, h)
	prefSize.Height = max(prefSize.Height, h)
	maxSize.Height = max(maxSize.Height, prefSize.Height)
	return minSize, prefSize, maxSize
}

// FullWidth makes a panel take the width the row, column or frame it sits in
// has to spare, centred on the height.
func FullWidth[T unison.Paneler](p T) T {
	p.AsPanel().SetLayoutData(&unison.FlexLayoutData{HAlign: align.Fill, VAlign: align.Middle, HGrab: true})
	return p
}

// At puts a panel at a point inside a panel the width of the container and
// the given height.
func At(ui *UI, x, y, height Measure, child unison.Paneler) *unison.Panel {
	p := unison.NewPanel()
	p.AddChild(child)
	p.SetLayout(atPoint{ui, x, y, height})
	return p
}

type atPoint struct {
	ui      *UI
	x, y, h Measure
}

func (a atPoint) LayoutSizes(target *unison.Panel, hint geom.Size) (minSize, prefSize, maxSize geom.Size) {
	h := orZero(a.ui, a.h)
	return geom.NewSize(0, h), geom.NewSize(hint.Width, h), geom.NewSize(unison.DefaultMaxSize, h)
}

func (a atPoint) PerformLayout(target *unison.Panel) {
	r := target.ContentRect(false)
	for _, c := range target.Children() {
		_, p, _ := c.Sizes(geom.Size{})
		c.SetFrameRect(geom.NewRect(r.X+orZero(a.ui, a.x), r.Y+orZero(a.ui, a.y), p.Width, p.Height))
	}
}

// Left keeps a panel at its own width at the start of the row or column it
// sits in, where a column would otherwise stretch it across.
func Left[T unison.Paneler](p T) T {
	p.AsPanel().SetLayoutData(&unison.FlexLayoutData{HAlign: align.Start, VAlign: align.Middle})
	return p
}

// Centred puts a panel in the middle of the room it is given.
func Centred[T unison.Paneler](p T) T {
	p.AsPanel().SetLayoutData(&unison.FlexLayoutData{HAlign: align.Middle, VAlign: align.Middle, HGrab: true, VGrab: true})
	return p
}

// showOnly makes a panel's children the parts that are not hidden, in the
// order given, changing nothing when they already are. unison's flex layout
// gives a hidden child its room and its gap, so an optional part is taken
// out rather than hidden.
func showOnly(p *unison.Panel, parts ...unison.Paneler) {
	want := make([]*unison.Panel, 0, len(parts))
	for _, c := range parts {
		if !c.AsPanel().Hidden {
			want = append(want, c.AsPanel())
		}
	}
	have := p.Children()
	same := len(have) == len(want)
	for i := 0; same && i < len(want); i++ {
		same = have[i] == want[i]
	}
	if same {
		return
	}
	p.RemoveAllChildren()
	for _, c := range want {
		p.AddChild(c)
	}
}

// syncing runs sync before every size question and every layout, so a
// component whose child panels follow its fields picks up a field changed
// since the last layout.
type syncing struct {
	unison.Layout
	sync func()
}

func (s syncing) LayoutSizes(target *unison.Panel, hint geom.Size) (minSize, prefSize, maxSize geom.Size) {
	s.sync()
	return s.Layout.LayoutSizes(target, hint)
}

func (s syncing) PerformLayout(target *unison.Panel) {
	s.sync()
	s.Layout.PerformLayout(target)
}

// onWholePixels is the largest box inside r, in target's coordinates, whose
// edges fall on whole pixels of the window. A line one pixel wide along such
// an edge is drawn on one row of pixels, where at a parent's half-pixel
// position it is spread over two half-lit rows. The box stays inside r, so a
// clip at target's edges cuts none of it off, however it is rounded.
func onWholePixels(target *unison.Panel, r geom.Rect) geom.Rect {
	o := target.PointToRoot(geom.Point{})
	// A hair of slack, so a position a rounding error off a whole pixel
	// keeps that pixel.
	const slack = 0.001
	left := float32(math.Ceil(float64(o.X+r.X-slack))) - o.X
	top := float32(math.Ceil(float64(o.Y+r.Y-slack))) - o.Y
	right := float32(math.Floor(float64(o.X+r.Right()+slack))) - o.X
	bottom := float32(math.Floor(float64(o.Y+r.Bottom()+slack))) - o.Y
	if right <= left || bottom <= top {
		return r
	}
	return geom.NewRect(left, top, right-left, bottom-top)
}

// toWholePixels moves r onto whole pixels of the window, keeping its size, as
// a picture's edges blur between pixels. A half pixel goes up and towards the
// leading edge.
func toWholePixels(target *unison.Panel, r geom.Rect) geom.Rect {
	o := target.PointToRoot(geom.Point{})
	// A hair of slack, so a position a rounding error off a whole pixel
	// keeps that pixel.
	const slack = 0.001
	r.X = float32(math.Floor(float64(o.X+r.X+slack))) - o.X
	r.Y = float32(math.Floor(float64(o.Y+r.Y+slack))) - o.Y
	return r
}

// buttonPairLayout keeps the choice or arrow at its preferred width.
type buttonPairLayout struct{ main, trailing *unison.Panel }

// The parts are whole pixels wide and placed on whole pixels of the window,
// so the line between them is one column of pixels and the outline one row,
// wherever the parent puts the pair.
func (l buttonPairLayout) LayoutSizes(*unison.Panel, geom.Size) (minSize, prefSize, maxSize geom.Size) {
	_, main, _ := l.main.Sizes(geom.Size{})
	_, trailing, _ := l.trailing.Sizes(geom.Size{})
	size := geom.NewSize(wholeWidth(main.Width)+wholeWidth(trailing.Width), max(main.Height, trailing.Height))
	return size, size, size
}

func (l buttonPairLayout) PerformLayout(target *unison.Panel) {
	r := onWholePixels(target, target.ContentRect(false))
	_, trailing, _ := l.trailing.Sizes(geom.Size{})
	w := wholeWidth(trailing.Width)
	l.main.SetFrameRect(geom.NewRect(r.X, r.Y, r.Width-w, r.Height))
	l.trailing.SetFrameRect(geom.NewRect(r.Right()-w, r.Y, w, r.Height))
}

// wholeWidth is a width rounded up to whole pixels.
func wholeWidth(w float32) float32 { return float32(math.Ceil(float64(w))) }

// relayoutWhenMoved lays a panel out again when its parent moves it without
// resizing it, which unison does not, so a layout that places the panel's
// parts on whole pixels of the window follows the move.
func relayoutWhenMoved(p *unison.Panel) {
	p.FrameChangeCallback = func() { p.NeedsLayout = true }
}
