package kvitui

import (
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/behavior"
	"github.com/richardwilkes/unison/enums/mod"
)

// Region is a body that takes the height it is given and scrolls what does
// not fit. Its scroll bars sit in strips of their own beside the content
// rather than over it, and the strips are kept whether or not a bar is
// showing: sizing the content to whether the bar shows is a loop for anything
// whose height depends on its width, and content that moves aside the moment
// a list grows past the fold is worse.
//
// A region for a card that is as tall as it needs while there is room, and
// scrolls in a short window, sets BarOverContent, FitContent and LeastHeight,
// with Padding at Px(0): the bar then lies over the card's own padding, and
// the card has the same width whether or not it scrolls.
//
// It answers the wheel with the distance the wheel was turned, the keys every
// desktop scrolling view answers (Page Up, Page Down, Home, End and the
// arrows) when nothing inside wanted them, and it brings whatever the
// keyboard has just reached into view. What is pressed while the region's edge
// cuts through it stays where it is, under the pointer. A field is brought into
// view a moment after the click, for typing in it. A panel of an application's
// own stays too when its press gives it the focus with UI.FocusPressed.
type Region struct {
	unison.Panel
	ui *UI
	// Padding is the space inside the scrolled area, around the content; the
	// view margin unless set, which is what a body directly inside a window
	// wants. A region inside a card that already has padding sets Px(0).
	Padding Measure
	// Horizontal lets the content be wider than the region and scroll
	// sideways too.
	Horizontal bool
	// StripWhenScrolling keeps no strip for the vertical bar while all the
	// content fits, so the content has the region's whole width until it
	// scrolls: for a region that usually shows everything it holds, as a
	// dialog's content does, whose layout should not change for a bar that
	// is not there.
	StripWhenScrolling bool
	// BarOverContent keeps no strip for the vertical bar at any time and lays
	// the bar over the content's right edge while it scrolls, where the
	// content's own padding has to leave it room, so the content has the
	// region's whole width whether or not it scrolls. The bar takes 10 px in
	// Kvit's own look at the default interface size, 12 in Windows' and 15 in
	// the Mac's: SizeSpaceLoose of padding is enough for the first two, and
	// SizeViewMargin for all three. When StripWhenScrolling is set too, this
	// one counts. When Horizontal is set, this one does not, and both bars
	// keep their strips: the padding at the content's right edge is then out
	// of sight until the content is scrolled there, and a bar would lie over
	// its words.
	BarOverContent bool
	// FitContent makes the content's height at the width given, with the
	// strip under it when the region is Horizontal, the largest height the
	// region reports, so that a layout with room to spare does not stretch it
	// past what it holds. unison's flex layout does not read what a panel
	// reports as its largest size: there, any VAlign but Fill keeps the region
	// at its content's height.
	FitContent bool
	// LeastHeight is the smallest height the region reports, or the content's
	// height when that is less, for a layout short of room; nil is none.
	// unison's flex layout does not read this either: a child with VGrab is
	// squeezed there as far as its FlexLayoutData.MinSize, and one without is
	// not squeezed.
	LeastHeight Measure

	scroll     *unison.ScrollPanel
	holder     *unison.Panel
	vbar, hbar *unison.ScrollBar
	sideways   bool // whether the content was set up to scroll sideways
	over       bool // whether the vertical bar was set up to lie over the content
	ease       wheelScroll
}

// NewRegion returns a region scrolling content, with the view margin around
// it. The content gets the width there is inside the margin, or a wider one of
// its own with Horizontal, and the height it asks for at that width, whatever
// its layout data says.
func NewRegion(ui *UI, content unison.Paneler) *Region {
	r := &Region{ui: ui, Padding: SizeViewMargin}
	r.Self = r
	r.holder = unison.NewPanel()
	r.holder.SetBorder(regionPadding{r})
	r.holder.SetLayout(regionContent{r})
	r.holder.AddChild(content)
	r.holder.FocusChangeInHierarchyCallback = func(_, to *unison.Panel) { r.reveal(to) }

	r.scroll = unison.NewScrollPanel()
	r.scroll.SetContent(r.holder, behavior.Follow, behavior.Fill)
	r.scroll.DrawCallback = func(*unison.Canvas, geom.Rect) {}
	for _, own := range []*unison.ScrollBar{r.scroll.Bar(false), r.scroll.Bar(true)} {
		own.Hidden = true
		own.MinimumThickness = 0
	}
	r.ease = wheelScroll{ui: ui, at: r.scroll.Position, moveTo: r.scroll.SetPosition,
		travel: func() (x, y float32) { return r.scroll.Bar(true).MaxValue(), r.scroll.Bar(false).MaxValue() }}
	r.scroll.MouseWheelCallback = r.wheel
	r.scroll.KeyDownCallback = r.keyDown
	r.vbar = newScrollBar(ui, false, func() bool { return r.over })
	r.hbar = NewScrollBar(ui, true)
	// The wheel turned over a bar that lies on the content scrolls the
	// content, as it does beside the bar.
	r.vbar.MouseWheelCallback = func(where, delta geom.Point, mods mod.Modifiers) bool {
		return r.over && r.wheel(where, delta, mods)
	}
	r.follow(r.scroll.Bar(false), r.vbar, false)
	r.follow(r.scroll.Bar(true), r.hbar, true)

	r.AddChild(r.scroll)
	r.AddChild(r.vbar)
	r.AddChild(r.hbar)
	r.SetLayout(regionLayout{r})
	return r
}

// follow keeps a visible bar and the scroll panel's hidden one in step, in
// both directions.
func (r *Region) follow(own, shown *unison.ScrollBar, horizontal bool) {
	previous := own.ChangedCallback
	own.ChangedCallback = func() {
		if previous != nil {
			previous()
		}
		shown.SetRange(own.Value(), own.Extent(), own.Max())
		r.hideIdleBar()
	}
	shown.ChangedCallback = func() {
		h, v := r.scroll.Position()
		if horizontal {
			h = shown.Value()
		} else {
			v = shown.Value()
		}
		r.scroll.SetPosition(h, v)
	}
}

// Scrolls reports whether anything in the region is out of sight, which a
// caller may need in order to say so.
func (r *Region) Scrolls() bool {
	b := r.scroll.Bar(false)
	return b.Max() > b.Extent()+1
}

// Position is how far the content is scrolled, across and down.
func (r *Region) Position() (x, y float32) { return r.scroll.Position() }

// ScrollTo scrolls the content so y is at the top of the view, kept within
// the content's ends.
func (r *Region) ScrollTo(y float32) {
	x, _ := r.scroll.Position()
	r.scroll.SetPosition(x, y)
}

// view is the height of the part of the content that shows.
func (r *Region) view() float32 { return r.scroll.Bar(false).Extent() }

// ViewHeight is the height of the part of the content in view.
func (r *Region) ViewHeight() float32 { return r.view() }

// wheel moves the view the distance the wheel was turned; see wheelScroll.
func (r *Region) wheel(_, delta geom.Point, _ mod.Modifiers) bool { return r.ease.wheel(delta) }

// keyDown scrolls for the keys nothing inside the region wanted: a key goes
// to the focused panel first and comes here only if it was not used, so a
// field keeps Home and End for its caret and a list keeps its arrows.
func (r *Region) keyDown(key unison.KeyCode, mods mod.Modifiers, _ bool) bool {
	if !r.Scrolls() {
		return false
	}
	m := r.ui.Interface
	_, y := r.scroll.Position()
	page := max(float32(m.RowHeight()), r.view()-float32(m.RowHeight()))
	switch key {
	case unison.KeyPageDown:
		y += page
	case unison.KeySpace:
		// Space pages down, and Shift+Space up (KEY-11).
		if mods.ShiftDown() {
			y -= page
		} else {
			y += page
		}
	case unison.KeyPageUp:
		y -= page
	case unison.KeyHome:
		y = 0
	case unison.KeyEnd:
		y = r.scroll.Bar(false).MaxValue()
	case unison.KeyDown:
		y += float32(m.RowHeightSlim())
	case unison.KeyUp:
		y -= float32(m.RowHeightSlim())
	default:
		return false
	}
	r.ScrollTo(y)
	return true
}

// reveal brings a panel that has just taken the focus inside the region into
// view, a space clear of the edge: a focus ring below the fold is a focus
// ring nobody can see. What was pressed is left where it is (FocusPressed).
func (r *Region) reveal(p *unison.Panel) {
	if p == nil || r.ui.tookPress(p) || !r.Scrolls() {
		return
	}
	inside := false
	for a := p; a != nil; a = a.Parent() {
		if a == r.holder {
			inside = true
			break
		}
	}
	if !inside {
		return
	}
	box := r.holder.RectFromRoot(p.RectToRoot(p.ContentRect(true)))
	_, y := r.scroll.Position()
	space := float32(r.ui.Interface.Space())
	if box.Height > r.view() {
		// A panel taller than the view, such as an editor holding a whole
		// note, is left where it is while any of it shows: scrolling to its
		// edge would jump away from where it was pressed, and it brings its
		// own caret into view.
		if box.Bottom() > y && box.Y < y+r.view() {
			return
		}
		r.ScrollTo(box.Y - space)
		return
	}
	switch {
	case box.Bottom() > y+r.view():
		r.ScrollTo(box.Bottom() - r.view() + space)
	case box.Y < y:
		r.ScrollTo(box.Y - space)
	}
}

// regionPadding is the padding around the content, inside the scrolled area.
type regionPadding struct{ r *Region }

func (p regionPadding) Insets() geom.Insets {
	if p.r.Padding == nil {
		return geom.Insets{}
	}
	return geom.NewUniformInsets(float32(p.r.Padding.Of(p.r.ui)))
}

func (p regionPadding) Draw(*unison.Canvas, geom.Rect) {}

// regionContent lays the content out inside the padding, at the width there
// is and the height the content asks for at that width. The content's layout
// data is not read.
//
// The height is always asked for at the width the content gets. Some content
// asked with no width answers with a height it does not have at the width in
// the same answer: wrapped words under something of a fixed width answer that
// width and the height of one line, and an editor may answer the width it
// last had. unison's flex layout asks with no width first and keeps that
// height when the width in the answer is the width there is.
type regionContent struct{ r *Region }

// measure is the width the content gets in a room so wide, and its height at
// that width. The content fills the room. In a region that scrolls sideways,
// it gets the width it asks for where that is wider. When the room is 0, no
// width was given, and it gets the width it asks for.
func (l regionContent) measure(content *unison.Panel, room float32) geom.Size {
	width := room
	if room <= 0 || l.r.Horizontal {
		_, own, _ := content.Sizes(geom.Size{})
		width = max(room, own.Width)
	}
	_, p, _ := content.Sizes(geom.NewSize(width, 0))
	return geom.NewSize(width, p.Height)
}

func (l regionContent) LayoutSizes(target *unison.Panel, hint geom.Size) (minSize, prefSize, maxSize geom.Size) {
	in := insetsOf(target).Size()
	for _, c := range target.Children() {
		prefSize = l.measure(c, max(0, hint.Width-in.Width))
	}
	prefSize = prefSize.Add(in)
	return geom.NewSize(in.Width, prefSize.Height), prefSize, unison.MaxSize(prefSize)
}

func (l regionContent) PerformLayout(target *unison.Panel) {
	r := target.ContentRect(false)
	for _, c := range target.Children() {
		_, p, _ := c.Sizes(geom.NewSize(r.Width, 0))
		c.SetFrameRect(geom.NewRect(r.X, r.Y, r.Width, p.Height))
	}
}

// regionLayout puts the scrolled area beside the strip its vertical bar
// takes, and above the horizontal bar's strip when it scrolls sideways.
type regionLayout struct{ r *Region }

func (l regionLayout) strips() (right, bottom float32) {
	w := l.r.ui.scrollStrip()
	switch {
	case l.r.Horizontal:
		return w, w
	case l.r.BarOverContent:
		return 0, 0
	}
	return w, 0
}

// fits reports whether all the content shows in a box with no strip for the
// vertical bar, for StripWhenScrolling.
func (l regionLayout) fits(b geom.Rect) bool {
	_, p, _ := l.r.holder.Sizes(geom.NewSize(b.Width, 0))
	return p.Height <= b.Height
}

// applyHorizontal sets the scroll panel's width rule to what Horizontal says:
// the content follows the view's width, or keeps a wider width of its own and
// scrolls sideways. The holder is told the view's width either way, and
// answers with the height at the width the content gets. Both the size
// question and the layout call this, since a parent that places the region by
// its frame alone never asks its size.
func (r *Region) applyHorizontal() {
	if r.Horizontal == r.sideways {
		return
	}
	r.sideways = r.Horizontal
	across := behavior.Follow
	if r.sideways {
		across = behavior.HintedFill
	}
	r.scroll.SetContent(r.holder, across, behavior.Fill)
}

// applyBarOver puts the vertical bar in front of the content or beside it, as
// BarOverContent says. unison draws a panel's first child on top of the rest
// and gives it the pointer first. The size question and the layout both call
// it, as they do applyHorizontal.
func (r *Region) applyBarOver() {
	over := r.BarOverContent && !r.Horizontal
	if over == r.over {
		return
	}
	r.over = over
	if over {
		r.AddChildAtIndex(r.vbar, 0)
	} else {
		r.AddChildAtIndex(r.vbar, 1)
		r.vbar.Hidden = false
	}
}

// hideIdleBar takes a bar that lies over the content away while it has
// nothing to scroll: it would draw nothing there and still take the pointer.
func (r *Region) hideIdleBar() {
	if r.over {
		r.vbar.Hidden = idleScrollBar(r.vbar)
	}
}

func (l regionLayout) LayoutSizes(_ *unison.Panel, hint geom.Size) (minSize, prefSize, maxSize geom.Size) {
	r := l.r
	right, bottom := l.strips()
	r.applyHorizontal()
	r.applyBarOver()
	if r.StripWhenScrolling && !r.Horizontal {
		right = 0
	}
	_, p, _ := r.holder.Sizes(geom.NewSize(max(0, hint.Width-right), 0))
	minSize = geom.NewSize(right, bottom)
	prefSize = geom.NewSize(p.Width+right, p.Height+bottom)
	if r.Horizontal && hint.Width > 0 {
		// Content wider than the region scrolls sideways in the width given.
		prefSize.Width = hint.Width
	}
	maxSize = geom.NewSize(unison.DefaultMaxSize, unison.DefaultMaxSize)
	if r.FitContent {
		maxSize.Height = prefSize.Height
	}
	if r.LeastHeight != nil {
		minSize.Height = max(bottom, min(prefSize.Height, float32(r.LeastHeight.Of(r.ui))))
	}
	return minSize, prefSize, maxSize
}

func (l regionLayout) PerformLayout(target *unison.Panel) {
	right, bottom := l.strips()
	b := target.ContentRect(false)
	if l.r.StripWhenScrolling && !l.r.Horizontal && l.fits(b) {
		right = 0
	}
	area := geom.NewRect(b.X, b.Y, max(0, b.Width-right), max(0, b.Height-bottom))
	l.r.applyHorizontal()
	l.r.applyBarOver()
	l.r.scroll.SetFrameRect(area)
	bar := geom.NewRect(area.Right(), b.Y, right, area.Height)
	if l.r.over {
		bar.Width = min(l.r.ui.scrollStrip(), b.Width)
		bar.X = b.Right() - bar.Width
	}
	l.r.vbar.SetFrameRect(bar)
	l.r.hbar.Hidden = !l.r.Horizontal
	l.r.hbar.SetFrameRect(geom.NewRect(b.X, area.Bottom(), area.Width, bottom))
	// The scroll panel sets its bars' ranges as it lays out; the visible
	// bars take theirs from those.
	l.r.scroll.ValidateLayout()
	for _, pair := range [][2]*unison.ScrollBar{{l.r.scroll.Bar(false), l.r.vbar}, {l.r.scroll.Bar(true), l.r.hbar}} {
		pair[1].SetRange(pair[0].Value(), pair[0].Extent(), pair[0].Max())
	}
	l.r.hideIdleBar()
}
