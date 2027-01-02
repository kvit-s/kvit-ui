package kvitui

import (
	"time"

	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
)

// SetCaretRestAfter shortens, for a test, how long a field's caret blinks
// with the field left alone, and returns what puts it back. A test registers
// the return with t.Cleanup before it starts a headless screen, so it runs
// once the screen has stopped.
func SetCaretRestAfter(d time.Duration) (restore func()) {
	saved := caretRestAfter
	caretRestAfter = d
	return func() { caretRestAfter = saved }
}

// NativeMenuLines are the lines the system's menu bar on a Mac shows now in
// one of its menus, as that menu asks for them each time it opens: those of
// the bar of the window in front. A standard menu is named by its kind, with
// title "", and one of the app's own by its title without the access key,
// with std MenuNone.
func NativeMenuLines(u *UI, std StdMenu, title string) []MenuItem {
	return u.nativeLines(barKey{std: std, title: title})
}

// SystemListWords are the lines of a select's list as they are given to the
// system's own menu, which macOS opens for it.
func SystemListWords(s *Select) []string {
	m := nativeMenu(unison.NewInWindowMenuFactory(), s.ui.form, s.Label, s.ui.menuLines(s.listLines(), false, nil, nil))
	var out []string
	for i := range m.Count() {
		out = append(out, m.ItemAtIndex(i).Title())
	}
	return out
}

// SystemMenu is a menu a Mac was asked to open: its lines' words, "-" for a
// separator, where, and the index of the line to put there.
type SystemMenu struct {
	Title string
	Lines []string
	Where geom.Rect
	Line  int
}

// SetSystemMenus makes kvit-ui open its menus as it does on a Mac, and give
// them to opened rather than show them. It returns what puts back the
// system's way, which a test registers with t.Cleanup before it starts a
// headless screen, so it runs once the screen has stopped.
func SetSystemMenus(opened func(SystemMenu)) (restore func()) {
	savedMenus, savedFactory := systemMenus, menuFactory
	systemMenus = true
	menuFactory = func() unison.MenuFactory {
		return systemFactory{MenuFactory: unison.NewInWindowMenuFactory(), opened: opened}
	}
	return func() { systemMenus, menuFactory = savedMenus, savedFactory }
}

// systemFactory and systemMenu are unison's menus with the system's Popup
// replaced by a record of it.
type systemFactory struct {
	unison.MenuFactory
	opened func(SystemMenu)
}

func (f systemFactory) NewMenu(id int, title string, updater func(unison.Menu)) unison.Menu {
	return systemMenu{realMenu: f.MenuFactory.NewMenu(id, title, updater), f: f}
}

type systemMenu struct {
	realMenu
	f systemFactory
}

// realMenu names unison's menu otherwise than its method Menu.
type realMenu = unison.Menu

func (m systemMenu) Factory() unison.MenuFactory { return m.f }

func (m systemMenu) InsertMenu(at int, sub unison.Menu) {
	if s, ok := sub.(systemMenu); ok {
		sub = s.realMenu
	}
	m.realMenu.InsertMenu(at, sub)
}

func (m systemMenu) Popup(where geom.Rect, line int) {
	menu := SystemMenu{Title: m.Title(), Where: where, Line: line}
	for i := range m.Count() {
		if mi := m.ItemAtIndex(i); mi.IsSeparator() {
			menu.Lines = append(menu.Lines, "-")
		} else {
			menu.Lines = append(menu.Lines, mi.Title())
		}
	}
	m.f.opened(menu)
}

// SetRingClock makes progress rings read the time from now, and returns what
// puts the clock back. A test registers the return with t.Cleanup before it
// starts a headless screen, so it runs once the screen has stopped.
func SetRingClock(now func() time.Time) (restore func()) {
	saved := ringNow
	ringNow = now
	return func() { ringNow = saved }
}

// SetRedrawScheduler makes progress rings and progress bars ask to be drawn
// again through after rather than through unison's timer, so a test sees
// each request and runs its task when it chooses; it returns what puts
// unison's timer back.
func SetRedrawScheduler(after func(task func(), wait time.Duration)) (restore func()) {
	saved := redrawAfter
	redrawAfter = after
	return func() { redrawAfter = saved }
}

// BusyPointer is the pointer Window.Busy shows.
func BusyPointer() *unison.Cursor { return busyArrow() }

// NativeBarTitles are the titles of the menus, after the app menu, that the
// bar puts in the system's menu bar on a Mac, read from unison's own menu bar
// here, which is built by the same code.
func NativeBarTitles(b *MenuBar, w *Window) []string {
	b.installNative(w)
	var titles []string
	for i := 1; i < b.ui.nativeBar.Count(); i++ {
		titles = append(titles, b.ui.nativeBar.ItemAtIndex(i).Title())
	}
	return titles
}

// SetClock makes a system look's movements go by the time now gives. A test
// sets it before it shows anything that moves.
func SetClock(u *UI, now func() time.Time) { u.clock = now }

// CloseForTest closes a tip as its close button does.
func (t *Tip) CloseForTest() { t.dismiss() }

// Passing is how many popups are on their way into a window or out of it.
func Passing(w *Window) int { return len(w.passing) }

// GrownFrame is where a popup that stands in box is drawn when it has grown the
// share at of the way out of what it opened from.
func GrownFrame(box, from geom.Rect, at float32) geom.Rect {
	p := still.grown(box, from, at, 1)
	x := func(x float32) float32 { return p.about.X + (x-p.about.X)*p.scale.X }
	y := func(y float32) float32 { return p.about.Y + (y-p.about.Y)*p.scale.Y }
	left, top := x(box.X+p.left), y(box.Y+p.top)
	return geom.NewRect(left, top, x(box.Right()-p.right)-left, y(box.Bottom()-p.bottom)-top)
}

// Moving reports whether a section is opening or closing.
func Moving(d *Disclosure) bool { return d.moving }

// TurnForTest is the fraction of the quarter turn drawn so far.
func (m *DisclosureMark) TurnForTest() float32 { return m.open }

// WholeTipsTold are the tooltips with Whole that the window last told the
// pointer is on their panels.
func (w *Window) WholeTipsTold() (tips []*Tooltip) {
	for _, p := range w.tips.told {
		if t := p.Value(); t != nil {
			tips = append(tips, t)
		}
	}
	return tips
}

// DrawRows draws a text area's rows in view by themselves, as the area does
// for a text that reaches further, and answers how many different lines it
// broke and drew, 0 when unison's field draws the area instead.
func DrawRows(a *TextArea, gc *unison.Canvas, dirty geom.Rect) int {
	if !a.drawRows(gc, dirty) {
		return 0
	}
	return len(a.rows.broken)
}

// SetCalendarNow makes calendarToday read the given clock, for tests
// that must know which day today is.
func SetCalendarNow(now func() time.Time) (restore func()) {
	saved := calendarNow
	calendarNow = now
	return func() { calendarNow = saved }
}

// MarkedWords are the parts of the labels inside p that are drawn on the
// ground of a search match, top to bottom.
func MarkedWords(p *unison.Panel) []string {
	var out []string
	if l, ok := p.Self.(*Label); ok && !l.Hidden {
		for _, s := range l.spans(l.Text) {
			if s.Style.Background.A > 0 {
				out = append(out, s.Text)
			}
		}
	}
	for _, c := range p.Children() {
		out = append(out, MarkedWords(c)...)
	}
	return out
}
