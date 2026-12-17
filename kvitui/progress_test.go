package kvitui_test

import (
	"image"
	"slices"
	"testing"
	"time"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/palette"
	"github.com/kvit-s/kvit-ui/kvitui/text"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/role"
)

// ringBase is a moment at which a ring's quarter has just come to its first
// step, at twelve o'clock: the Unix time is a whole number of turns.
var ringBase = time.Unix(1_800_000_000, 0)

// ringClock fixes the clock progress rings read at ringBase plus at, for the
// rest of the test.
func ringClock(t *testing.T, at *time.Duration) {
	t.Cleanup(kvitui.SetRingClock(func() time.Time { return ringBase.Add(*at) }))
}

// ringQuadrants counts the pixels of a ring's box drawn in the full-strength
// ink, in each quarter of the box: top right, bottom right, bottom left and
// top left, the order the ring's quarter goes round in.
func ringQuadrants(img image.Image, box geom.Rect, ink palette.Color) [4]int {
	cx, cy := box.X+box.Width/2, box.Y+box.Height/2
	var n [4]int
	for y := int(box.Y); y < int(box.Bottom()); y++ {
		for x := int(box.X); x < int(box.Right()); x++ {
			if !nearInk(img.At(x, y), ink) {
				continue
			}
			right, below := float32(x)+0.5 >= cx, float32(y)+0.5 >= cy
			switch {
			case right && !below:
				n[0]++
			case right && below:
				n[1]++
			case below:
				n[2]++
			default:
				n[3]++
			}
		}
	}
	return n
}

// quarterIn says whether a ring's full-strength quarter lies in quadrant q
// of ringQuadrants' order: many times more of its ink there than in any other,
// which the round ends reach a little way into.
func quarterIn(n [4]int, q int) bool {
	for i, c := range n {
		if i != q && n[q] <= 4*c {
			return false
		}
	}
	return n[q] > 0
}

// A ring asks for one redraw at a time, for when its quarter next moves; more
// redraws of the window in the meantime ask for no more, and a ring that is
// hidden or removed stops asking once its last request comes (FDB-2).
func TestAProgressRingAsksForOneRedrawAtATime(t *testing.T) {
	at := 30 * time.Millisecond
	ringClock(t, &at)
	var waits []time.Duration
	var pending []func()
	t.Cleanup(kvitui.SetRedrawScheduler(func(task func(), wait time.Duration) {
		waits = append(waits, wait)
		pending = append(pending, task)
	}))
	var ring *kvitui.ProgressRing
	s := uitest.Open(t, uitest.Options{Motion: true}, func(ui *kvitui.UI) unison.Paneler {
		ring = kvitui.NewProgressRing(ui, "Reading the statement")
		return kvitui.Left(ring)
	})
	asked := func() (n int) {
		s.Do(func() { n = len(waits) })
		return n
	}
	// runPending runs the request waiting, as the timer would, and lets the
	// window draw.
	runPending := func() {
		s.Do(func() {
			if len(pending) == 0 {
				t.Error("no request is waiting")
				return
			}
			task := pending[0]
			pending = pending[1:]
			task()
		})
		s.Sync()
	}
	redraw := func() {
		s.Do(s.Window.MarkForRedraw)
		s.Sync()
	}
	if n := asked(); n != 1 {
		t.Fatalf("the first draw asked for %d redraws", n)
	}
	s.Do(func() {
		if waits[0] != 70*time.Millisecond {
			t.Errorf("at 30 ms into a step the ring asked to be drawn again in %v, not at the step's end", waits[0])
		}
	})
	for range 5 {
		redraw()
	}
	if n := asked(); n != 1 {
		t.Errorf("five more redraws while one was waiting made %d requests", n)
	}
	at += 70 * time.Millisecond
	runPending()
	if n := asked(); n != 2 {
		t.Errorf("the request coming and the ring drawn again made %d requests, want 2", n)
	}

	s.Do(func() { ring.Hidden = true })
	runPending()
	redraw()
	if n := asked(); n != 2 {
		t.Errorf("a hidden ring asked again: %d requests", n)
	}

	s.Do(func() { ring.Hidden = false })
	redraw()
	if n := asked(); n != 3 {
		t.Fatalf("the ring shown again made %d requests, want 3", n)
	}
	s.Do(ring.RemoveFromParent)
	runPending()
	redraw()
	if n := asked(); n != 3 {
		t.Errorf("a removed ring asked again: %d requests", n)
	}
}

// With motion reduced the quarter stands still at the top right, whatever the
// clock says, and the ring asks for no redraw; with motion, a quarter of a
// turn later it is at the bottom right, so it goes round clockwise (FDB-2).
func TestAProgressRingStandsStillWithMotionReduced(t *testing.T) {
	at := 30 * time.Millisecond
	ringClock(t, &at)
	asked := 0
	t.Cleanup(kvitui.SetRedrawScheduler(func(func(), time.Duration) { asked++ }))
	var ring *kvitui.ProgressRing
	var ui *kvitui.UI
	s := uitest.Open(t, uitest.Options{}, func(u *kvitui.UI) unison.Paneler {
		ui = u
		ring = kvitui.NewProgressRing(u, "Reading the statement")
		ring.Diameter = kvitui.Px(48)
		return kvitui.Left(ring)
	})
	var accent palette.Color
	var box geom.Rect
	s.Do(func() { accent, box = ui.Theme.Tokens().Accent, rootRect(ring) })
	first := ringQuadrants(s.Capture(), box, accent)
	if !quarterIn(first, 0) {
		t.Errorf("with motion reduced the quarter's ink lies %v, not at the top right", first)
	}
	at += 330 * time.Millisecond
	redraw := func() {
		s.Do(s.Window.MarkForRedraw)
		s.Sync()
	}
	redraw()
	if later := ringQuadrants(s.Capture(), box, accent); later != first {
		t.Errorf("with motion reduced the ring drew %v and three steps later %v", first, later)
	}
	if n := func() (n int) { s.Do(func() { n = asked }); return n }(); n != 0 {
		t.Errorf("with motion reduced the ring asked for %d redraws", n)
	}

	s.Do(func() { ui.Theme.SetReducedMotion(false) })
	redraw()
	if n := ringQuadrants(s.Capture(), box, accent); !quarterIn(n, 1) {
		t.Errorf("three steps into a turn the quarter's ink lies %v, not at the bottom right", n)
	}
}

// A screen reader is told a ring is a busy progress bar named for what is
// under way, as an indeterminate bar is (FDB-2).
func TestAProgressRingReadsAsABusyProgressBar(t *testing.T) {
	var ring *kvitui.ProgressRing
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		ring = kvitui.NewProgressRing(ui, "Reading the statement")
		return kvitui.Left(ring)
	})
	n := s.Node(ring)
	if n == nil || n.Role != role.ProgressBar || n.Name != "Reading the statement" || n.Description != "in progress" || !n.Busy {
		t.Errorf("the ring is told as %+v", n)
	}
}

// A ring is 14 design pixels wide unless told otherwise, and follows the
// interface size.
func TestAProgressRingFollowsTheInterfaceSize(t *testing.T) {
	var ring, large *kvitui.ProgressRing
	var ui *kvitui.UI
	s := uitest.Open(t, uitest.Options{}, func(u *kvitui.UI) unison.Paneler {
		ui = u
		ring = kvitui.NewProgressRing(u, "Reading the statement")
		large = kvitui.NewProgressRing(u, "Loading the accounts")
		large.Diameter = kvitui.Px(32)
		return kvitui.Column(u, kvitui.SizeSpace, kvitui.Left(ring), kvitui.Left(large))
	})
	check := func() {
		t.Helper()
		s.Do(func() {
			if got, want := ring.FrameRect().Size, float32(ui.Interface.Px(14)); got.Width != want || got.Height != want {
				t.Errorf("at %d px the ring is %v, want %v square", ui.Interface.FontSize(), got, want)
			}
			if got, want := large.FrameRect().Size, float32(ui.Interface.Px(32)); got.Width != want || got.Height != want {
				t.Errorf("at %d px the large ring is %v, want %v square", ui.Interface.FontSize(), got, want)
			}
		})
	}
	check()
	s.SetInterfaceSize(20)
	check()
}

// sameIn says whether two pictures are the same within a box.
func sameIn(a, b image.Image, box geom.Rect) bool {
	for y := int(box.Y); y < int(box.Bottom()); y++ {
		for x := int(box.X); x < int(box.Right()); x++ {
			if !samePixel(a.At(x, y), b.At(x, y)) {
				return false
			}
		}
	}
	return true
}

// Work that stands still shows it on the bar itself, by more than colour
// (FDB-2): a paused bar's fill turns the warning colour and a bar held up by
// a problem the danger colour, a problem coming before a pause, and each says
// so in words drawn where the time left was and told to a screen reader.
func TestAProgressBarShowsAPauseAndAProblem(t *testing.T) {
	var paused, blocked, plain, waiting *kvitui.Progress
	var ui *kvitui.UI
	s := uitest.Open(t, uitest.Options{InterfaceSize: tokens.MaxInterfaceSize}, func(u *kvitui.UI) unison.Paneler {
		ui = u
		paused = kvitui.NewProgress(u, "Importing statement", 0.5)
		paused.Paused, paused.Remaining = true, 3*time.Minute
		blocked = kvitui.NewProgress(u, "Syncing accounts", 0.5)
		blocked.Problem, blocked.Paused = "Can't reach the bank", true
		plain = kvitui.NewProgress(u, "Reconciling", 0.5)
		waiting = kvitui.NewProgress(u, "Matching transfers", 0)
		waiting.Determinate, waiting.Paused = false, true
		return kvitui.Width(u, kvitui.Px(480), kvitui.Column(u, kvitui.SizeSpaceLoose,
			kvitui.FullWidth(paused), kvitui.FullWidth(blocked), kvitui.FullWidth(plain), kvitui.FullWidth(waiting)))
	})
	for _, c := range []struct {
		p           *kvitui.Progress
		description string
	}{
		{paused, "50 percent, Paused"},
		{blocked, "50 percent, Can't reach the bank"},
		{plain, "50 percent"},
		{waiting, "Paused"},
	} {
		if n := s.Node(c.p); n == nil || n.Description != c.description || n.Busy {
			t.Errorf("%q is told as %+v, want described as %q and not busy", c.p.Label, n, c.description)
		}
	}

	var lines []string
	s.Do(func() {
		text.RecordLines(func(l text.DrawnLine) { lines = append(lines, l.Words) })
		s.Window.MarkForRedraw()
	})
	s.Sync()
	s.Do(func() { text.RecordLines(nil) })
	for _, words := range []string{"Paused", "Can't reach the bank"} {
		if !slices.Contains(lines, words) {
			t.Errorf("%q is not drawn; the lines drawn are %q", words, lines)
		}
	}
	if slices.Contains(lines, "About 3 minutes left") {
		t.Error("a paused bar still says the time left")
	}

	// The fill, in the bar's track below the words.
	var k tokens.Tokens
	bar := map[*kvitui.Progress]geom.Rect{}
	s.Do(func() {
		k = ui.Theme.Tokens()
		h := float32(ui.Interface.BarHeight())
		for _, p := range []*kvitui.Progress{paused, blocked, plain} {
			r := rootRect(p)
			bar[p] = geom.NewRect(r.X, r.Bottom()-h, r.Width, h)
		}
	})
	img := s.Capture()
	for _, c := range []struct {
		p                *kvitui.Progress
		ink, notInk      palette.Color
		inkName, notName string
	}{
		{paused, k.Warning, k.Accent, "warning", "accent"},
		{blocked, k.Danger, k.Warning, "danger", "warning"},
		{plain, k.Accent, k.Warning, "accent", "warning"},
	} {
		if _, _, found := inkSpan(img, bar[c.p], c.ink); !found {
			t.Errorf("%q's fill has no %s", c.p.Label, c.inkName)
		}
		if _, _, found := inkSpan(img, bar[c.p], c.notInk); found {
			t.Errorf("%q's fill has %s in it", c.p.Label, c.notName)
		}
	}
}

// A paused bar of unknown total stops its band, while one at work moves it,
// since a bar moves only while work goes on (FDB-2).
func TestAPausedBandStandsStill(t *testing.T) {
	var waiting, moving *kvitui.Progress
	var ui *kvitui.UI
	s := uitest.Open(t, uitest.Options{Motion: true}, func(u *kvitui.UI) unison.Paneler {
		ui = u
		waiting = kvitui.NewProgress(u, "Matching transfers", 0)
		waiting.Determinate, waiting.Paused = false, true
		moving = kvitui.NewProgress(u, "Reading payees", 0)
		moving.Determinate = false
		return kvitui.Width(u, kvitui.Px(480), kvitui.Column(u, kvitui.SizeSpaceLoose, kvitui.FullWidth(waiting), kvitui.FullWidth(moving)))
	})
	bar := map[*kvitui.Progress]geom.Rect{}
	s.Do(func() {
		h := float32(ui.Interface.BarHeight())
		for _, p := range []*kvitui.Progress{waiting, moving} {
			r := rootRect(p)
			bar[p] = geom.NewRect(r.X, r.Bottom()-h, r.Width, h)
		}
	})
	first := s.Capture()
	time.Sleep(80 * time.Millisecond)
	s.Sync()
	later := s.Capture()
	if !sameIn(first, later, bar[waiting]) {
		t.Error("the band of a paused bar moved")
	}
	if sameIn(first, later, bar[moving]) {
		t.Error("the band of a bar at work stood still, so the test shows nothing")
	}
}

// A bar's moving band and its fill's slide each ask for one frame at a time:
// more redraws of the window in the meantime ask for no more, where each
// would otherwise start a run of frames that never ends; and a bar that is
// hidden or removed stops asking once its last request comes.
func TestAProgressBarAsksForOneFrameAtATime(t *testing.T) {
	var pending []func()
	t.Cleanup(kvitui.SetRedrawScheduler(func(task func(), _ time.Duration) { pending = append(pending, task) }))
	var band, filled *kvitui.Progress
	s := uitest.Open(t, uitest.Options{Motion: true}, func(ui *kvitui.UI) unison.Paneler {
		band = kvitui.NewProgress(ui, "Reading payees", 0)
		band.Determinate = false
		filled = kvitui.NewProgress(ui, "Importing statement", 0.2)
		return kvitui.Width(ui, kvitui.Px(480), kvitui.Column(ui, kvitui.SizeSpaceLoose, kvitui.FullWidth(band), kvitui.FullWidth(filled)))
	})
	waiting := func() (n int) {
		s.Do(func() { n = len(pending) })
		return n
	}
	redraw := func(times int) {
		for range times {
			s.Do(s.Window.MarkForRedraw)
			s.Sync()
		}
	}
	// runPending runs the requests waiting, as the timer would, and lets the
	// window draw.
	runPending := func() {
		s.Do(func() {
			tasks := pending
			pending = nil
			for _, task := range tasks {
				task()
			}
		})
		s.Sync()
	}
	if n := waiting(); n != 1 {
		t.Fatalf("the moving band's first draw left %d requests waiting, want 1", n)
	}
	redraw(5)
	if n := waiting(); n != 1 {
		t.Errorf("five more redraws left %d requests waiting, want 1", n)
	}
	// The slide lasts 160 ms, which a slow machine may pass before the end,
	// so the fill asks for one frame or for none.
	s.Do(func() { filled.Value = 0.6 })
	redraw(5)
	if n := waiting(); n < 1 || n > 2 {
		t.Errorf("a fill sliding beside the band, redrawn five times, left %d requests waiting, want one for each bar", n)
	}
	runPending()
	if n := waiting(); n < 1 || n > 2 {
		t.Errorf("the requests coming and the bars drawn again left %d waiting, want one for each bar", n)
	}

	s.Do(func() { band.Hidden, filled.Hidden = true, true })
	runPending()
	redraw(1)
	if n := waiting(); n != 0 {
		t.Errorf("hidden bars left %d requests waiting", n)
	}
	s.Do(func() { band.Hidden = false })
	redraw(1)
	if n := waiting(); n != 1 {
		t.Fatalf("the band shown again left %d requests waiting, want 1", n)
	}
	s.Do(band.RemoveFromParent)
	runPending()
	redraw(1)
	if n := waiting(); n != 0 {
		t.Errorf("a removed bar left %d requests waiting", n)
	}
}

// A bar whose label or problem is cut short shows both whole in a tooltip
// while the pointer rests on its words or its bar, and not on its buttons; a
// bar whose words fit shows none.
func TestAProgressBarCutShortShowsItsWordsOnHover(t *testing.T) {
	const label, problem = "Syncing the savings and current accounts", "Can't reach the bank's server at the moment"
	var cut, fits *kvitui.Progress
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		cut = kvitui.NewProgress(ui, label, 0.4)
		cut.Problem = problem
		cut.HaltText, cut.OnHalt = "Stop", func() {}
		fits = kvitui.NewProgress(ui, "Importing statement", 0.4)
		return kvitui.Column(ui, kvitui.SizeSpaceLoose, kvitui.Width(ui, kvitui.Px(260), cut), kvitui.Width(ui, kvitui.Px(480), fits))
	})
	if got, want := kvitui.TooltipWordsOf(cut), label+"\n"+problem; got != want {
		t.Fatalf("the cut-short bar's tooltip says %q, want %q", got, want)
	}
	if got := kvitui.TooltipWordsOf(fits); got != "" {
		t.Errorf("a bar whose words fit has the tooltip %q", got)
	}
	tipShown := func() bool {
		for _, n := range s.Nodes(role.Tooltip) {
			if n.Name == label+"\n"+problem {
				return true
			}
		}
		return false
	}
	var words, button geom.Point
	s.Do(func() {
		r := rootRect(cut)
		words = geom.NewPoint(r.X+4, r.Y+4)
		button = geom.NewPoint(r.Right()-4, r.CenterY())
	})
	s.Screen.MouseMove(words, 0)
	s.WaitFor("the cut-short bar's tooltip", tipShown)
	s.Screen.MouseMove(button, 0)
	s.WaitFor("the tooltip to go over the Stop button", func() bool { return !tipShown() })
}
