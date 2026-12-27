// Package uitest opens Kvit components and screens headlessly for tests: in a
// Kvit window, in a chosen theme and interface size, with a screen reader's
// view of what is shown, and with the library's rules checked on a
// program's own source. The Kvit applications' tests use it in place of a
// window on a desktop, which a build machine does not have.
package uitest

import (
	"image"
	"os"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/text"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/accessibility"
	"github.com/richardwilkes/unison/enums/role"
)

// Options say how a Session starts.
type Options struct {
	// Theme is the theme; light unless set.
	Theme string
	// InterfaceSize is the interface size in pixels; the default unless set.
	InterfaceSize int
	// Width and Height are the headless screen's size; 1500 by 1000 unless
	// set.
	Width, Height float32
	// Motion leaves animation on. It is off unless set, so a test sees the
	// state a change ends in at once rather than partway there.
	Motion bool
	// Form is the system whose conventions the window follows: the Windows
	// form (also Linux's) unless set, on every system, so a test of the
	// macOS form runs anywhere.
	Form kvitui.Form
	// Look is how the components are drawn: Kvit's own look unless set, on
	// every system, so a test of the Windows or the Mac look runs anywhere.
	Look kvitui.Look
	// Fonts are the fonts the window draws with: SharedFonts unless set. A
	// test that adds a font, or that checks a closed window's fonts are let
	// go of, gives a set of its own, made with text.NewFonts.
	Fonts *text.Fonts
}

// ScaleVariable is an environment variable naming the backing scale of the
// screens Open starts, which is 1 unless it is set. A program whose tests mostly
// ask what a window shows, rather than how it looks, sets it below 1: layout is
// in logical points and comes out the same, while each frame costs far fewer
// pixels to paint and to copy. Capture refuses a window drawn below full size,
// so a test reading what was drawn sets it to 1 for itself.
const ScaleVariable = "KVIT_UITEST_SCALE"

// screenScale is the backing scale ScaleVariable asks for, and 1 for anything
// that cannot be a scale.
func screenScale() float32 {
	scale, err := strconv.ParseFloat(os.Getenv(ScaleVariable), 32)
	if err != nil || scale <= 0 {
		return 1
	}
	return float32(scale)
}

// Session is a headless screen showing one Kvit window.
type Session struct {
	t testing.TB
	// Screen is unison's headless screen: the pointer, the keyboard, and
	// what is drawn.
	Screen *unison.HeadlessScreen
	// UI is the Kvit interface the window is drawn with.
	UI *kvitui.UI
	// Window is the Kvit window whose body is what the test built.
	Window *kvitui.Window
	// lastWords and lastWordsName are the words WriteWords wrote last and
	// the name it wrote them under, which the next screen's list is
	// compared with.
	lastWords     []Word
	lastWordsName string
	// testData are the words of the test's own data (TestData), plain.
	testData map[string]bool
	// recovered is what the test has been told of the panics unison
	// recovered on the screen.
	recovered *recovered
}

var sharedFonts = sync.OnceValues(func() (*text.Fonts, error) { return text.NewFonts("") })

// SharedFonts are one set of the system's fonts for every window of a test
// process, read when they are first asked for. Open draws with them, and a
// test that calls kvitui.New itself gives them to it as Options.Fonts: a set
// read for each window takes 10 to 16 MB and is slow to be let go of, so a
// process that opens hundreds of windows would grow by gigabytes. This set is
// kept until the process ends, and a font added to it is there for every test
// after, so a test that either would disturb makes its own (Options.Fonts).
func SharedFonts() (*text.Fonts, error) { return sharedFonts() }

// Open starts a headless screen with a Kvit window showing what build
// returns, and stops it when the test ends. What is built is placed as a page
// places its content: in a column a view margin in from the window's edges,
// taking its own height. A screen reader's view is on. When build panics the
// test fails here, and for a panic after that as Recovered says.
func Open(t testing.TB, opt Options, build func(ui *kvitui.UI) unison.Paneler) *Session {
	t.Helper()
	fonts := opt.Fonts
	if fonts == nil {
		var err error
		if fonts, err = SharedFonts(); err != nil {
			t.Fatal(err)
		}
	}
	ui, err := kvitui.New(kvitui.Options{IgnoreDesktop: true, Fonts: fonts})
	if err != nil {
		t.Fatal(err)
	}
	theme := opt.Theme
	if theme == "" {
		theme = tokens.Light
	}
	ui.Theme.SetThemeID(theme)
	if opt.InterfaceSize > 0 {
		ui.Interface.SetFontSize(opt.InterfaceSize)
	}
	ui.Theme.SetReducedMotion(!opt.Motion)
	ui.SetForm(opt.Form)
	ui.SetLook(opt.Look)
	width, height := opt.Width, opt.Height
	if width <= 0 {
		width = 1500
	}
	if height <= 0 {
		height = 1000
	}
	s := &Session{t: t, UI: ui}
	var startErr error
	s.Screen, err = unison.StartHeadless(unison.HeadlessConfig{Width: width, Height: height, Scale: screenScale()},
		unison.StartupFinishedCallback(func() {
			if s.Window, startErr = kvitui.NewWindow(ui, t.Name()); startErr != nil {
				return
			}
			page := kvitui.Column(ui, kvitui.SizeSpace, build(ui))
			page.SetBorder(kvitui.Padding(ui, kvitui.SizeViewMargin))
			s.Window.SetBody(page)
			s.Window.ToFront()
		}))
	if err != nil {
		t.Fatal(err)
	}
	// Registered before Stop, so it runs after it and sees a panic while the
	// window closes.
	s.recovered = watch(t, s.Screen)
	t.Cleanup(s.Screen.Stop)
	if startErr != nil {
		t.Fatal(startErr)
	}
	s.Screen.EnableAccessibility()
	s.Screen.Sync()
	s.failRecovered("the window does not show what the test built")
	return s
}

// Attach is a Session over a window an app made itself on a headless
// screen, as an app's replay of a task does, so that the Session's checks
// and Words read it. It neither opens nor stops anything: the app's test
// owns the screen and the window. The test fails for a panic unison
// recovered on the screen, as Recovered says, from before Attach too.
func Attach(t testing.TB, screen *unison.HeadlessScreen, ui *kvitui.UI, w *kvitui.Window) *Session {
	t.Helper()
	if screen == nil || ui == nil || w == nil {
		t.Fatal("uitest: Attach needs the headless screen, the UI and the window")
	}
	screen.EnableAccessibility()
	return &Session{t: t, Screen: screen, UI: ui, Window: w, recovered: watch(t, screen)}
}

// Do runs f on the interface's thread and waits for it.
func (s *Session) Do(f func()) { s.Screen.Do(f) }

// Sync lets everything waiting to run, lay out or draw do so.
func (s *Session) Sync() { s.Screen.Sync() }

// SetTheme changes the theme, as a reader choosing one does.
func (s *Session) SetTheme(id string) {
	s.Do(func() { s.UI.Theme.SetThemeID(id) })
	s.Sync()
}

// SetForm makes the window follow a form, and lays it out again.
func (s *Session) SetForm(f kvitui.Form) {
	s.Do(func() { s.UI.SetForm(f) })
	s.Sync()
}

// SetLook draws the window in a look, and lays it out again.
func (s *Session) SetLook(l kvitui.Look) {
	s.Do(func() { s.UI.SetLook(l) })
	s.Sync()
}

// SetInterfaceSize changes the interface size, as a reader choosing one
// does.
func (s *Session) SetInterfaceSize(px int) {
	s.Do(func() {
		s.UI.Interface.SetFontSize(px)
		s.Window.Content().MarkForLayoutRecursively()
		s.Window.MarkForRedraw()
	})
	s.Sync()
}

// Capture is the window as drawn now. It fails the test when unison recovered
// a panic on the way here (Recovered), since the window then shows what it did
// before the step that panicked, such as the page behind a dialog that never
// opened.
func (s *Session) Capture() image.Image {
	s.t.Helper()
	s.failRecovered("a picture of the window would not show what the test set up")
	if s.Screen.Scale() < 1 {
		s.t.Fatalf("uitest: the window is drawn at %v of its size, so a picture of it is not what a person sees; set %s to 1 for this test", s.Screen.Scale(), ScaleVariable)
	}
	return s.Screen.CaptureWindow(s.Window.Window)
}

// Tree is what a screen reader is told about the window now.
func (s *Session) Tree() *accessibility.Tree { return s.Screen.AccessibilityTree(s.Window.Window) }

// Node is what a screen reader is told about one panel, or nil.
func (s *Session) Node(p unison.Paneler) *accessibility.Node { return s.Screen.AccessibilityNodeFor(p) }

// Focused is the node a screen reader says holds the keyboard focus, or nil.
func (s *Session) Focused() *accessibility.Node {
	tree := s.Tree()
	if tree == nil {
		return nil
	}
	return tree.Nodes[tree.Focus]
}

// Nodes are the window's nodes of one role.
func (s *Session) Nodes(r role.Enum) []*accessibility.Node {
	var out []*accessibility.Node
	if tree := s.Tree(); tree != nil {
		for _, n := range tree.Nodes {
			if n.Role == r {
				out = append(out, n)
			}
		}
	}
	return out
}

// Named is the first node with a name, or nil.
func (s *Session) Named(name string) *accessibility.Node {
	if tree := s.Tree(); tree != nil {
		for _, n := range tree.Nodes {
			if n.Name == name {
				return n
			}
		}
	}
	return nil
}

// WaitFor runs the interface until cond holds, and fails the test after two
// seconds: long enough for a tooltip's half-second pause, and short enough
// that a wait that never ends says so.
func (s *Session) WaitFor(what string, cond func() bool) {
	s.t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		ok := false
		s.Do(func() { ok = cond() })
		if ok {
			return
		}
		time.Sleep(20 * time.Millisecond)
		s.Sync()
	}
	s.t.Fatalf("waited two seconds for %s", what)
}

// CheckNamed fails the test for every node a reader can reach or press that
// does not say what kind of thing it is or what it is called: a control with
// no name is read as "button" and nothing else. An empty table cell may have
// no name, since its description names its row, and so may a menu, whose
// lines each have one. It also fails for every control a screen reader is
// told nothing about at all (Unannounced).
func (s *Session) CheckNamed() {
	s.t.Helper()
	for _, problem := range append(Unnamed(s.Tree()), Unannounced(s.Screen, s.Window)...) {
		s.t.Error(problem)
	}
}

// Unnamed lists the nodes of a tree that a reader can reach or press and
// that have no role or no name.
func Unnamed(tree *accessibility.Tree) []string {
	if tree == nil {
		return nil
	}
	var out []string
	for _, n := range tree.Nodes {
		reachable := n.Focusable || n.Actions.Has(accessibility.Press)
		if !reachable || n.Ignored || n.Disabled || n.Role == role.ScrollBar {
			continue
		}
		if n.Role == role.Auto || n.Role == role.None || n.Role == role.Unknown {
			out = append(out, "a node named "+quote(n.Name)+" has no role")
		}
		if n.Name == "" && len(n.LabeledBy) == 0 && n.Role != role.Cell && n.Role != role.Menu {
			out = append(out, "a "+n.Role.String()+" node at "+n.Bounds.String()+" has no name")
		}
	}
	return out
}

func quote(s string) string { return "\"" + s + "\"" }
