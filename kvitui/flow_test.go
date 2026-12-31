package kvitui_test

import (
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/accessibility"
	"github.com/richardwilkes/unison/enums/check"
	"github.com/richardwilkes/unison/enums/mod"
	"github.com/richardwilkes/unison/enums/role"
)

func TestASwitchTurnsOverAtOnceAndSaysSo(t *testing.T) {
	var sw *kvitui.Switch
	var told []bool
	screen, _, _ := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		sw = kvitui.NewSwitch(ui, "Reduce motion")
		sw.OnChange = func(on bool) { told = append(told, on) }
		return []unison.Paneler{kvitui.Left(sw)}
	})
	screen.Click(screen.PanelCenter(sw))
	screen.Do(func() { sw.Focus() })
	screen.KeyPress(unison.KeySpace, 0)
	if len(told) != 2 || !told[0] || told[1] {
		t.Errorf("a press and Space told %v", told)
	}
	screen.Click(screen.PanelCenter(sw))
	if n := screen.AccessibilityNodeFor(sw); n == nil || n.Role != role.CheckBox || n.Name != "Reduce motion" || n.Checked != check.On {
		t.Errorf("the switch's node is %+v", n)
	}
}

// A switch of small scope is a checkbox on the macOS form and a switch
// saying On or Off on the Windows form, and acts at once on both (CTL-2).
func TestASwitchOfSmallScopeIsACheckboxOnTheMacOSForm(t *testing.T) {
	var small, plain *kvitui.Switch
	var box *kvitui.Check
	var told []bool
	screen, ui, _ := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		small = kvitui.NewSwitch(ui, "Offered for new agents")
		small.SmallScope = true
		small.OnChange = func(on bool) { told = append(told, on) }
		plain = kvitui.NewSwitch(ui, "Offered for new agents")
		box = kvitui.NewCheck(ui, "Offered for new agents")
		return []unison.Paneler{kvitui.Left(small), kvitui.Left(plain), kvitui.Left(box)}
	})
	size := func(p unison.Paneler) geom.Size {
		var out geom.Size
		screen.Do(func() { _, out, _ = p.AsPanel().Sizes(geom.Size{}) })
		return out
	}
	if size(small) != size(plain) {
		t.Errorf("on the Windows form the switch of small scope is %v and a switch %v", size(small), size(plain))
	}
	screen.Do(func() { ui.SetForm(kvitui.FormMac) })
	screen.Sync()
	if size(small) != size(box) || size(plain) == size(box) {
		t.Errorf("on the macOS form the switch of small scope is %v, a checkbox %v and a switch %v",
			size(small), size(box), size(plain))
	}
	screen.Click(screen.PanelCenter(small))
	if len(told) != 1 || !told[0] || !small.Checked {
		t.Errorf("a press told %v", told)
	}
	if n := screen.AccessibilityNodeFor(small); n == nil || n.Role != role.CheckBox || n.Checked != check.On {
		t.Errorf("the switch's node is %+v", n)
	}
}

func TestASliderMovesByKeyAndByPointer(t *testing.T) {
	var s *kvitui.Slider
	screen, ui, _ := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		s = kvitui.NewSlider(ui, "Opacity", 0.6)
		s.Unit, s.Precision = "%", 1
		return []unison.Paneler{kvitui.Width(ui, kvitui.Px(200), s)}
	})
	screen.Do(func() { s.Focus() })
	screen.KeyPress(unison.KeyRight, 0)
	screen.Do(func() {
		if s.Value < 0.69 || s.Value > 0.71 {
			t.Errorf("Right moved the value to %v, want a tenth of the range more", s.Value)
		}
	})
	screen.KeyPress(unison.KeyEnd, 0)
	if n := screen.AccessibilityNodeFor(s); n == nil || n.Role != role.Slider || n.Name != "Opacity" || n.Number != 1 || n.Value != "1.0 %" {
		t.Errorf("the slider's node is %+v", n)
	}
	// A press on the track takes the handle there.
	screen.Click(screen.PanelPoint(s, geom.NewPoint(float32(ui.Interface.Px(7)), float32(ui.Interface.ControlHeight())/2)))
	screen.Do(func() {
		if s.Value != 0 {
			t.Errorf("a press at the start moved the value to %v", s.Value)
		}
	})
}

// A screen reader can set the slider to any number, so one that is not a
// number or is infinite is refused: clamping a NaN to the range leaves it NaN.
func TestASliderRefusesANumberThatIsNotOne(t *testing.T) {
	var s *kvitui.Slider
	var told []float64
	screen, _, _ := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		s = kvitui.NewSlider(ui, "Opacity", 0.6)
		s.OnChange = func(v float64) { told = append(told, v) }
		return []unison.Paneler{kvitui.Width(ui, kvitui.Px(200), s)}
	})
	n := screen.AccessibilityNodeFor(s)
	if n == nil {
		t.Fatal("the slider has no node")
	}
	for _, v := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		if screen.PerformAccessibilityAction(accessibility.ActionRequest{Node: n.ID, Action: accessibility.SetValue, Number: v}) {
			t.Errorf("setting the value to %v was accepted", v)
		}
	}
	screen.Do(func() {
		if s.Value != 0.6 || len(told) != 0 {
			t.Errorf("after the refused values the slider is at %v and told %v", s.Value, told)
		}
	})
	if !screen.PerformAccessibilityAction(accessibility.ActionRequest{Node: n.ID, Action: accessibility.SetValue, Number: 0.25}) {
		t.Error("setting the value to 0.25 was refused")
	}
	screen.Do(func() {
		if s.Value != 0.25 || len(told) != 1 || told[0] != 0.25 {
			t.Errorf("setting 0.25 left the slider at %v and told %v", s.Value, told)
		}
	})
}

func TestARadioGroupIsOneStopAndTheArrowsChoose(t *testing.T) {
	var g *kvitui.RadioGroup
	var chosen []string
	screen, _, w := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		before := kvitui.NewButton(ui, "Before")
		g = kvitui.NewRadioGroup(ui, "Appearance",
			kvitui.RadioOption{Value: "system", Label: "Follow the system", Detail: "Light or dark, whichever the desktop is set to."},
			kvitui.RadioOption{Value: "light", Label: "Always light"},
			kvitui.RadioOption{Value: "dark", Label: "Always dark"})
		g.Current = "system"
		g.OnChoose = func(v string) { chosen = append(chosen, v) }
		after := kvitui.NewButton(ui, "After")
		return []unison.Paneler{kvitui.Left(before), kvitui.FullWidth(g), kvitui.Left(after)}
	})
	for range 4 {
		if n := focusedNode(screen, w); n != nil && n.Role == role.RadioButton {
			break
		}
		screen.KeyPress(unison.KeyTab, 0)
	}
	if n := focusedNode(screen, w); n == nil || n.Name != "Follow the system. Light or dark, whichever the desktop is set to." || n.Checked != check.On {
		t.Fatalf("Tab reached %+v", n)
	}
	screen.KeyPress(unison.KeyDown, 0)
	if n := focusedNode(screen, w); n == nil || n.Name != "Always light" || n.Checked != check.On || len(chosen) != 1 || chosen[0] != "light" {
		t.Errorf("Down reached %+v and chose %v", n, chosen)
	}
	// Tab leaves the group rather than walking through it.
	screen.KeyPress(unison.KeyTab, 0)
	if n := focusedNode(screen, w); n == nil || n.Name != "After" {
		t.Errorf("Tab from the group reached %+v", n)
	}
}

// Each option's circle lies inside the option at every interface size. Where
// the label's line is shorter than the circle, a circle centred on the line
// reached above the option, and the clip to the option's box cut off its top.
func TestARadioGroupsCirclesAreWhole(t *testing.T) {
	var g *kvitui.RadioGroup
	screen, ui, w := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		g = kvitui.NewRadioGroup(ui, "Theme",
			kvitui.RadioOption{Value: "dark", Label: "Dark", Detail: "Dark background"},
			kvitui.RadioOption{Value: "light", Label: "Light"})
		g.Current = "dark"
		return []unison.Paneler{kvitui.FullWidth(g)}
	})
	for size := 10; size <= 24; size++ {
		screen.Do(func() {
			ui.Interface.SetFontSize(size)
			w.Content().MarkForLayoutRecursively()
			w.ValidateLayout()
			for _, opt := range g.Children() {
				box := opt.ContentRect(false)
				circle := opt.Children()[0].FrameRect()
				if circle.Y < box.Y || circle.Bottom() > box.Bottom() {
					t.Errorf("at %d px the circle %v reaches outside its option %v", size, circle, box)
				}
			}
		})
	}
}

func TestAProgressBarSaysHowFarThroughWhat(t *testing.T) {
	var known, unknown *kvitui.Progress
	screen, _, _ := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		known = kvitui.NewProgress(ui, "Importing statement", 0.47)
		unknown = kvitui.NewProgress(ui, "Reconciling", 0)
		unknown.Determinate = false
		return []unison.Paneler{kvitui.FullWidth(known), kvitui.FullWidth(unknown)}
	})
	if n := screen.AccessibilityNodeFor(known); n == nil || n.Role != role.ProgressBar || n.Name != "Importing statement" || n.Description != "47 percent" {
		t.Errorf("the known bar's node is %+v", n)
	}
	if n := screen.AccessibilityNodeFor(unknown); n == nil || n.Description != "in progress" || !n.Busy {
		t.Errorf("the unknown bar's node is %+v", n)
	}
}

func TestASplitViewsHandleMovesWithTheKeys(t *testing.T) {
	var left *kvitui.Panel
	var split *kvitui.SplitView
	screen, ui, w := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		left = kvitui.NewPanel(ui)
		split = kvitui.NewSplitView(ui, left, kvitui.NewPanel(ui))
		split.SetSize(0, kvitui.Px(160))
		return []unison.Paneler{kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(120), split))}
	})
	for range 3 {
		if n := focusedNode(screen, w); n != nil && n.Role == role.Separator {
			break
		}
		screen.KeyPress(unison.KeyTab, 0)
	}
	screen.KeyPress(unison.KeyRight, 0)
	screen.Do(func() {
		if got, want := left.FrameRect().Width, float32(ui.Interface.Px(176)); got != want {
			t.Errorf("Right made the left region %v wide, want %v", got, want)
		}
	})
	// A drag moves it as far as the pointer went.
	var at geom.Point
	screen.Do(func() { at = geom.NewPoint(left.RectToRoot(left.ContentRect(true)).Right()+4, 60) })
	screen.Drag(at, geom.NewPoint(at.X-40, at.Y), 4)
	screen.Do(func() {
		if got, want := left.FrameRect().Width, float32(ui.Interface.Px(176))-40; got < want-1 || got > want+1 {
			t.Errorf("a drag of 40 px made the left region %v wide, want %v", got, want)
		}
	})
}

// Tab reaches a split view's handle where it is drawn, between the last
// control of the region before it and the first of the region after it,
// rather than going back to it from the region after it (KEY-9).
func TestTabReachesASplitViewsHandleBetweenItsRegions(t *testing.T) {
	screen, _, w := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		split := kvitui.NewSplitView(ui, kvitui.NewButton(ui, "Left"), kvitui.NewButton(ui, "Middle"), kvitui.NewButton(ui, "Right"))
		return []unison.Paneler{kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(120), split))}
	})
	var order []string
	for range 10 {
		screen.KeyPress(unison.KeyTab, 0)
		if n := focusedNode(screen, w); n != nil && n.Role == role.Separator {
			order = append(order, "handle")
		} else if n != nil {
			order = append(order, n.Name)
		}
	}
	if !strings.Contains(strings.Join(order, ", "), "Left, handle, Middle, handle, Right") {
		t.Errorf("Tab went %v, want Left, handle, Middle, handle, Right", order)
	}
}

func TestATreeOpensAndStepsWithTheArrows(t *testing.T) {
	var tree *kvitui.Tree
	screen, _, w := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		leaf := func(s string) kvitui.TreeNode { return kvitui.TreeNode{Label: s} }
		tree = kvitui.NewTree(ui, "Accounts",
			kvitui.TreeNode{Label: "Everyday", Children: []kvitui.TreeNode{leaf("Checking"), leaf("Cash")}},
			kvitui.TreeNode{Label: "Savings", Children: []kvitui.TreeNode{
				{Label: "Certificates", Children: []kvitui.TreeNode{leaf("18 months")}}}})
		return []unison.Paneler{kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(250), tree))}
	})
	screen.Do(func() { tree.RequestFocus() })
	name := func() string {
		if n := focusedNode(screen, w); n != nil {
			return n.Name
		}
		return ""
	}
	if name() != "Everyday" {
		t.Fatalf("the tree's first node is %q", name())
	}
	// Right opens, Right again steps in, Left steps out, Left again closes.
	screen.KeyPress(unison.KeyRight, 0)
	screen.KeyPress(unison.KeyRight, 0)
	if name() != "Checking" {
		t.Errorf("Right twice reached %q", name())
	}
	screen.KeyPress(unison.KeyLeft, 0)
	if name() != "Everyday" {
		t.Errorf("Left from a child reached %q", name())
	}
	screen.KeyPress(unison.KeyLeft, 0)
	screen.KeyPress(unison.KeyEnd, 0)
	if name() != "Savings" {
		t.Errorf("End with the first node closed reached %q", name())
	}
	if n := focusedNode(screen, w); n == nil || n.Role != role.Row || n.Level != 1 || !n.Expandable || n.Expanded {
		t.Errorf("the closed node's row is %+v", n)
	}
}

func TestATypeAheadOffersMatchesAndTakesOne(t *testing.T) {
	var cat *kvitui.TypeAhead
	var chosen []string
	screen, _, w := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		cat = kvitui.NewTypeAhead(ui, "Category", false,
			kvitui.Suggestion{Value: "Groceries"}, kvitui.Suggestion{Value: "Transport"}, kvitui.Suggestion{Value: "Travel"})
		cat.OnChoose = func(v string) { chosen = append(chosen, v) }
		return []unison.Paneler{kvitui.Width(ui, kvitui.Px(240), cat)}
	})
	// Filled by the application, the list stays shut.
	screen.Do(func() { cat.SetText("Tr") })
	screen.Sync()
	if n := len(w.Popups()); n != 0 {
		t.Errorf("text set by the application opened %d lists", n)
	}
	screen.Do(func() { cat.SetText("") })
	screen.Click(screen.PanelCenter(cat.Edit()))
	screen.Type("tr")
	if n := len(w.Popups()); n != 1 {
		t.Fatalf("typing opened %d lists", n)
	}
	if n := screen.AccessibilityNodeFor(cat.Edit()); n == nil || n.Description != "2 suggestions" {
		t.Errorf("the field's node is %+v", n)
	}
	screen.KeyPress(unison.KeyDown, 0)
	screen.KeyPress(unison.KeyReturn, 0)
	if len(chosen) != 1 || chosen[0] != "Travel" || cat.Text() != "Travel" || len(w.Popups()) != 0 {
		t.Errorf("Down and Return chose %v, left %q and %d lists", chosen, cat.Text(), len(w.Popups()))
	}
	// Nothing matching, and nothing new allowed: no list, and Return makes nothing.
	screen.Do(func() { cat.SetText("") })
	screen.Type("zz")
	screen.KeyPress(unison.KeyReturn, 0)
	if len(chosen) != 1 || len(w.Popups()) != 0 {
		t.Errorf("an unknown category chose %v with %d lists", chosen, len(w.Popups()))
	}
}

// A screen reader finds the matches as rows it can press, with the row that
// makes a new value after them, and says the match the arrow keys reach.
func TestATypeAheadsRowsAreToldToAScreenReader(t *testing.T) {
	var cat *kvitui.TypeAhead
	var chosen []string
	screen, _, w := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		cat = kvitui.NewTypeAhead(ui, "Category", true,
			kvitui.Suggestion{Value: "Groceries"}, kvitui.Suggestion{Value: "transport", Label: "Transport"}, kvitui.Suggestion{Value: "Travel"})
		cat.OnChoose = func(v string) { chosen = append(chosen, v) }
		return []unison.Paneler{kvitui.Width(ui, kvitui.Px(240), cat)}
	})
	rows := func() (names []string, selected string) {
		for _, n := range nodes(screen, w, role.ListItem) {
			names = append(names, n.Name)
			if n.Selected {
				selected += n.Name
			}
		}
		return names, selected
	}
	press := func(i int) {
		t.Helper()
		n := nodes(screen, w, role.ListItem)[i]
		if !screen.PerformAccessibilityAction(accessibility.ActionRequest{Node: n.ID, Action: accessibility.Press}) {
			t.Errorf("a press on %q was refused", n.Name)
		}
		screen.Sync()
	}
	screen.Click(screen.PanelCenter(cat.Edit()))
	screen.Type("tr")
	want := []string{"Transport", "Travel", "Create \"tr\""}
	if names, selected := rows(); !slices.Equal(names, want) || selected != "Transport" {
		t.Fatalf("the rows are %q with %q selected, want %q", names, selected, want)
	}
	screen.Announcements()
	screen.KeyPress(unison.KeyDown, 0)
	if got := screen.Announcements(); !slices.Contains(got, "Travel") {
		t.Errorf("Down said %q", got)
	}
	if _, selected := rows(); selected != "Travel" {
		t.Errorf("after Down %q is selected", selected)
	}
	press(0)
	if !slices.Equal(chosen, []string{"transport"}) || cat.Text() != "Transport" || len(w.Popups()) != 0 {
		t.Errorf("a press on the first row chose %q, left %q and %d lists", chosen, cat.Text(), len(w.Popups()))
	}
	screen.Do(func() { cat.SetText("") })
	screen.Type("tram")
	press(0)
	if !slices.Equal(chosen, []string{"transport", "tram"}) {
		t.Errorf("a press on Create chose %q", chosen)
	}
}

// A type-ahead is a combo box to a screen reader, saying whether its list of
// matches is showing; a reader can close the list and open it again.
func TestATypeAheadSaysWhetherItsListIsOpen(t *testing.T) {
	var cat *kvitui.TypeAhead
	screen, _, w := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		cat = kvitui.NewTypeAhead(ui, "Category", false,
			kvitui.Suggestion{Value: "Groceries"}, kvitui.Suggestion{Value: "Transport"}, kvitui.Suggestion{Value: "Travel"})
		return []unison.Paneler{kvitui.Width(ui, kvitui.Px(240), cat)}
	})
	node := func() *accessibility.Node { return screen.AccessibilityNodeFor(cat.Edit()) }
	if n := node(); n == nil || n.Role != role.ComboBox || n.Name != "Category" || !n.Expandable || n.Expanded {
		t.Fatalf("the empty type-ahead's node: %+v", n)
	}
	act := func(a accessibility.Action) bool {
		ok := screen.PerformAccessibilityAction(accessibility.ActionRequest{Node: node().ID, Action: a})
		screen.Sync()
		return ok
	}
	// With nothing typed and no focus there is nothing to show.
	if act(accessibility.Expand) || len(w.Popups()) != 0 {
		t.Errorf("Expand with nothing to show was accepted, or opened %d lists", len(w.Popups()))
	}
	screen.Click(screen.PanelCenter(cat.Edit()))
	screen.Type("tr")
	if n := node(); len(w.Popups()) != 1 || n == nil || !n.Expanded {
		t.Fatalf("typing left %d lists and the node %+v", len(w.Popups()), n)
	}
	if !act(accessibility.Collapse) || len(w.Popups()) != 0 || node().Expanded {
		t.Errorf("Collapse left %d lists and the node %+v", len(w.Popups()), node())
	}
	if !act(accessibility.Expand) || len(w.Popups()) != 1 || !node().Expanded {
		t.Errorf("Expand left %d lists and the node %+v", len(w.Popups()), node())
	}
	if cat.Text() != "tr" {
		t.Errorf("opening and closing the list changed the text to %q", cat.Text())
	}
}

func TestADualListMovesAndOrdersFromTheKeyboard(t *testing.T) {
	var d *kvitui.DualList
	opts := func(names ...string) []kvitui.Option {
		var out []kvitui.Option
		for _, n := range names {
			out = append(out, kvitui.Option{Value: n, Label: n})
		}
		return out
	}
	labels := func(o []kvitui.Option) string {
		s := ""
		for _, x := range o {
			s += x.Label + " "
		}
		return s
	}
	screen, _, w := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		d = kvitui.NewDualList(ui, opts("Payee", "Account"), opts("Date", "Amount"))
		return []unison.Paneler{kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(220), d))}
	})
	for range 3 {
		if n := focusedNode(screen, w); n != nil && n.Name == "Payee" {
			break
		}
		screen.KeyPress(unison.KeyTab, 0)
	}
	screen.KeyPress(unison.KeyDown, 0)
	screen.KeyPress(unison.KeyReturn, 0)
	if labels(d.Available) != "Payee " || labels(d.Chosen) != "Date Amount Account " {
		t.Errorf("Down and Return left %q and %q", labels(d.Available), labels(d.Chosen))
	}
	// Tab through the buttons to the chosen list, then move its last item earlier.
	for range 6 {
		if n := focusedNode(screen, w); n != nil && n.Name == "Date" {
			break
		}
		screen.KeyPress(unison.KeyTab, 0)
	}
	screen.KeyPress(unison.KeyEnd, 0)
	var earlier *accessibility.Node
	for _, n := range screen.AccessibilityTree(w.Window).Nodes {
		if n.Name == "Move up" {
			earlier = n
		}
	}
	if earlier == nil {
		t.Fatal("no button moves a column earlier")
	}
	screen.PerformAccessibilityAction(accessibility.ActionRequest{Node: earlier.ID, Action: accessibility.Press})
	screen.Sync()
	if labels(d.Chosen) != "Date Account Amount " {
		t.Errorf("moving the last column earlier left %q", labels(d.Chosen))
	}
}

func TestNumberAndMoneyFieldsSayWhatIsWrong(t *testing.T) {
	var days *kvitui.NumberField
	var fare *kvitui.MoneyField
	screen, _, _ := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		days = kvitui.NewNumberField(ui)
		days.Label, days.Minimum, days.Maximum = "Days", 1, 365
		fare = kvitui.NewMoneyField(ui, "BHD", 3)
		fare.Label = "Amount"
		return []unison.Paneler{kvitui.Left(days), kvitui.Left(fare)}
	})
	screen.Do(func() {
		for text, want := range map[string]string{"14": "", "999": "Must be at most 365", "0": "Must be at least 1", "ten": "Not a number", "": ""} {
			days.SetText(text)
			if days.Error != want {
				t.Errorf("%q says %q, want %q", text, days.Error, want)
			}
		}
		fare.SetText("18.75")
		if units, ok := fare.MinorUnits(); !ok || units != 18750 {
			t.Errorf("18.75 dinar is %d minor units (%v), want 18750", units, ok)
		}
	})
	if n := screen.AccessibilityNodeFor(fare.Edit()); n == nil || n.Name != "Amount in BHD" {
		t.Errorf("the money field's node is %+v", n)
	}
	// Leaving the field writes the value at the currency's places.
	screen.Click(screen.PanelCenter(fare.Edit()))
	screen.KeyPress(unison.KeyTab, 0)
	screen.Do(func() {
		if fare.Text() != "18.750" {
			t.Errorf("leaving the field left %q", fare.Text())
		}
	})
}

// Up and Down step a number field on the Windows form, and Page Up and Page
// Down ten steps, stopping at the bounds; on the macOS form they move the
// caret, as in any of its text fields.
func TestANumberFieldStepsWithTheArrowKeys(t *testing.T) {
	var days, rate *kvitui.NumberField
	screen, ui, _ := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		days, rate = kvitui.NewNumberField(ui), kvitui.NewNumberField(ui)
		days.Label, days.Minimum, days.Maximum = "Days", 1, 30
		rate.Label, rate.Decimals, rate.Step = "Rate", 2, 0.25
		return []unison.Paneler{kvitui.Left(days), kvitui.Left(rate)}
	})
	press := func(f *kvitui.NumberField, key unison.KeyCode, want string) {
		t.Helper()
		screen.KeyPress(key, 0)
		if got := f.Text(); got != want {
			t.Errorf("%s says %q, want %q", f.Label, got, want)
		}
	}
	screen.Click(screen.PanelCenter(days.Edit()))
	press(days, unison.KeyUp, "1")
	press(days, unison.KeyUp, "2")
	press(days, unison.KeyPageUp, "12")
	press(days, unison.KeyDown, "11")
	press(days, unison.KeyPageUp, "21")
	press(days, unison.KeyPageUp, "30")
	screen.KeyPress(unison.KeyZ, mod.Control)
	if days.Text() != "21" {
		t.Errorf("Ctrl+Z after a step left %q", days.Text())
	}
	screen.Do(func() { days.SetText("ten") })
	press(days, unison.KeyUp, "ten")
	screen.Do(func() { rate.SetText("4.25") })
	screen.Click(screen.PanelCenter(rate.Edit()))
	press(rate, unison.KeyUp, "4.50")
	press(rate, unison.KeyPageDown, "2.00")
	screen.Do(func() { rate.ReadOnly = true })
	press(rate, unison.KeyUp, "2.00")
	screen.Do(func() { rate.ReadOnly = false; ui.SetForm(kvitui.FormMac) })
	press(rate, unison.KeyUp, "2.00")
}

func TestAStepperStepsWithTheArrowKeys(t *testing.T) {
	var s *kvitui.Stepper
	screen, ui, _ := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		s = kvitui.NewStepper(ui, "Copies", 1, 24)
		return []unison.Paneler{kvitui.Left(s)}
	})
	press := func(key unison.KeyCode, mods mod.Modifiers, want int) {
		t.Helper()
		screen.KeyPress(key, mods)
		if s.Value != want {
			t.Errorf("the stepper says %d, want %d", s.Value, want)
		}
	}
	screen.KeyPress(unison.KeyTab, 0)
	press(unison.KeyUp, 0, 2)
	press(unison.KeyPageUp, 0, 12)
	press(unison.KeyUp, mod.Control, 12)
	press(unison.KeyPageUp, 0, 22)
	// The button with the keyboard is disabled at the end of the range, and
	// the keys still bring the number back.
	press(unison.KeyPageUp, 0, 24)
	press(unison.KeyUp, 0, 24)
	press(unison.KeyDown, 0, 23)
	press(unison.KeyPageDown, 0, 13)
	press(unison.KeyPageDown, 0, 3)
	press(unison.KeyPageDown, 0, 1)
	press(unison.KeyDown, 0, 1)
	press(unison.KeyUp, 0, 2)
	// Ten steps would run past the end of a dial that goes on into the
	// neighbouring value.
	low, high := 2, 23
	screen.Do(func() { s.AnnouncedFrom, s.AnnouncedTo = &low, &high })
	press(unison.KeyPageUp, 0, 2)
	press(unison.KeyUp, 0, 3)
	screen.Do(func() { ui.SetForm(kvitui.FormMac) })
	press(unison.KeyUp, 0, 3)
}

func TestAStepperGoesOnWhileAButtonIsHeld(t *testing.T) {
	var s, fixed *kvitui.Stepper
	asked := 0
	session := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		s = kvitui.NewStepper(ui, "Copies", 1, 9)
		// The owner of this one keeps its value as it is.
		fixed = kvitui.NewStepper(ui, "Days", 1, 9)
		fixed.Follow = func() int { return 5 }
		fixed.OnChange = func(int) { asked++ }
		return kvitui.Column(ui, kvitui.SizeSpace, kvitui.Left(s), kvitui.Left(fixed))
	})
	screen := session.Screen
	value := func() (v int) { session.Do(func() { v = s.Value }); return v }
	minus, plus := s.Children()[0], s.Children()[2]
	on, off := screen.PanelCenter(plus), geom.NewPoint(1, 1)

	// A click is one step, and counts when the button is released.
	screen.MouseDown(on, unison.ButtonLeft, 0)
	if v := value(); v != 1 {
		t.Errorf("the press alone made it %d", v)
	}
	screen.MouseUp(on, unison.ButtonLeft, 0)
	if v := value(); v != 2 {
		t.Errorf("a click made it %d, want 2", v)
	}

	// Held, it goes on, and the release is not a step of its own.
	screen.MouseDown(on, unison.ButtonLeft, 0)
	session.WaitFor("two steps", func() bool { return s.Value >= 4 })
	var before, after int
	screen.MouseMove(off, 0)
	before = value()
	time.Sleep(250 * time.Millisecond)
	if after = value(); after != before {
		t.Errorf("it went from %d to %d with the pointer off the button", before, after)
	}
	screen.MouseUp(off, unison.ButtonLeft, 0)
	time.Sleep(250 * time.Millisecond)
	if after = value(); after != before {
		t.Errorf("it went from %d to %d after the release", before, after)
	}

	// It stops at the end of the range, and the button is not left pressed.
	screen.MouseDown(on, unison.ButtonLeft, 0)
	session.WaitFor("the end of the range", func() bool { return s.Value == 9 })
	screen.MouseUp(on, unison.ButtonLeft, 0)
	session.Do(func() {
		if plus.Self.(*kvitui.IconButton).Pressed() {
			t.Error("the plus is still pressed after the release")
		}
	})
	screen.Click(screen.PanelCenter(minus))
	if v := value(); v != 8 {
		t.Errorf("the minus then made it %d, want 8", v)
	}

	// An owner that does not take the change is asked once.
	up := screen.PanelCenter(fixed.Children()[2])
	screen.MouseDown(up, unison.ButtonLeft, 0)
	session.WaitFor("the first step", func() bool { return asked > 0 })
	time.Sleep(250 * time.Millisecond)
	screen.MouseUp(up, unison.ButtonLeft, 0)
	session.Do(func() {
		if asked != 1 {
			t.Errorf("the owner was asked %d times, want 1", asked)
		}
	})
}

func TestAHistoryAndAChangeSayThemselves(t *testing.T) {
	var history *kvitui.Timeline
	var pair, same *kvitui.BeforeAfter
	var done *kvitui.ConfirmInPlace
	var undone int
	screen, _, _ := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		history = kvitui.NewTimeline(ui, "Account history",
			kvitui.TimelineEntry{When: "14:02", What: "Statement imported", Who: "agent", Tone: kvitui.ToneSuccess},
			kvitui.TimelineEntry{When: "Yesterday", What: "Account opened", Who: "you"})
		pair = kvitui.NewBeforeAfter(ui, "Amount", "42.00", "44.50")
		pair.Unit = "GBP"
		same = kvitui.NewBeforeAfter(ui, "Date", "2026-08-14", "2026-08-14")
		done = kvitui.NewConfirmInPlace(ui, "Recategorised as Groceries")
		done.Affected = 40
		done.OnUndo = func() { undone++ }
		return []unison.Paneler{kvitui.FullWidth(history), kvitui.Left(pair), kvitui.Left(same), kvitui.FullWidth(done)}
	})
	screen.Do(func() {
		done.Shown = true
		done.MarkForLayoutAndRedraw()
	})
	screen.Sync()
	n := screen.AccessibilityNodeFor(history)
	if n == nil || n.Role != role.List || len(n.Children) != 2 {
		t.Fatalf("the history's node is %+v", n)
	}
	if first := screen.AccessibilityTree(history.Window()).Nodes[n.Children[0]]; first.Name != "14:02, Statement imported, agent" {
		t.Errorf("the newest entry says %q", first.Name)
	}
	if n := screen.AccessibilityNodeFor(pair); n == nil || n.Name != "Amount, was 42.00 GBP, now 44.50 GBP" {
		t.Errorf("the pair says %+v", n)
	}
	if n := screen.AccessibilityNodeFor(same); n == nil || n.Name != "Date, unchanged, was 2026-08-14" {
		t.Errorf("the unchanged pair says %+v", n)
	}
	if n := screen.AccessibilityNodeFor(done); n == nil || n.Name != "Recategorised as Groceries, 40 items affected" {
		t.Errorf("the strip says %+v", n)
	}
	for _, a := range screen.Announcements() {
		if a == "Recategorised as Groceries — 40 items" {
			undone--
		}
	}
	if undone != -1 {
		t.Errorf("the strip was announced %d times, want once", -undone)
	}
}

func TestASpotlightClosesOnEscape(t *testing.T) {
	var spot *kvitui.Spotlight
	var dismissed int
	screen, ui, w := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		return nil
	})
	var target *kvitui.Button
	screen.Do(func() {
		target = kvitui.NewButton(ui, "Import a statement")
		stage := kvitui.FullWidth(kvitui.At(ui, kvitui.Px(40), kvitui.Px(20), kvitui.Px(160), target))
		w.SetBody(stage)
		spot = kvitui.NewSpotlight(ui, target, "Start here", "Import a statement and the dashboard fills itself in.")
		spot.OnDismiss = func() { dismissed++; spot.Close() }
	})
	screen.Sync()
	screen.Do(func() { spot.Open(target.Parent()) })
	screen.Sync()
	if n := screen.AccessibilityNodeFor(spot); n == nil || n.Role != role.Dialog || n.Name != "Start here" {
		t.Errorf("the spotlight's node is %+v", n)
	}
	screen.KeyPress(unison.KeyEscape, 0)
	if dismissed != 1 || spot.Opened() {
		t.Errorf("Escape dismissed %d times and left it open: %v", dismissed, spot.Opened())
	}
}

// A menu opens with no line lit, the arrow keys move over the lines that can
// be chosen, Return chooses, and the focus goes back where it was.
func TestAMenuIsWorkedFromTheKeyboard(t *testing.T) {
	var button *kvitui.Button
	var chosen []string
	screen, ui, w := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		button = kvitui.NewButton(ui, "Actions")
		return []unison.Paneler{kvitui.Left(button)}
	})
	pick := func(s string) func() { return func() { chosen = append(chosen, s) } }
	screen.Do(func() {
		button.Focus()
		ui.ShowMenu(button, "Actions", []kvitui.MenuItem{
			{Text: "Open", Symbol: "file", OnSelect: pick("open")},
			{Text: "Split", Disabled: true, OnSelect: pick("split")},
			{Separator: true},
			{Text: "Delete", Symbol: "trash", Danger: true, Explanation: "Moves it to the bin.", OnSelect: pick("delete")},
		})
	})
	waitFor(t, screen, "the menu to take the focus", func() bool { return !button.Focused() })
	menu := nodes(screen, w, role.Menu)
	if len(menu) != 1 || menu[0].Name != "Actions" || len(menu[0].Children) != 3 {
		t.Fatalf("the menu's node is %+v", menu)
	}
	// Down lights Open; Down again skips the disabled line and the divider.
	screen.KeyPress(unison.KeyDown, 0)
	screen.KeyPress(unison.KeyDown, 0)
	if n := focusedNode(screen, w); n == nil || n.Role != role.MenuItem || n.Name != "Delete" || n.Description != "Moves it to the bin." {
		t.Errorf("Down twice reached %+v", n)
	}
	screen.KeyPress(unison.KeyReturn, 0)
	screen.Do(func() {
		if len(chosen) != 1 || chosen[0] != "delete" || len(w.Popups()) != 0 || !button.Focused() {
			t.Errorf("Return chose %v, left %d popups, and the button focused: %v", chosen, len(w.Popups()), button.Focused())
		}
	})
}

// A press on a select whose list is open closes the list and leaves it
// closed, and the next press opens it again. A press anywhere else closes
// the list and goes no further (PTR-13).
func TestPressingAnOpenSelectClosesItsList(t *testing.T) {
	var s *kvitui.Select
	var other *kvitui.Button
	pressed := 0
	screen, _, w := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		s = kvitui.NewSelect(ui, "Machine",
			kvitui.Option{Value: "here", Label: "This PC"}, kvitui.Option{Value: "cloud", Label: "Cloud"})
		other = kvitui.NewButton(ui, "Other")
		other.OnClick = func() { pressed++ }
		// Beside the select, where its list does not cover it.
		return []unison.Paneler{kvitui.Left(kvitui.Row(ui, kvitui.SizeSpace, s, other))}
	})
	// The chevron sits at the select's right end, as wide as it is tall.
	var chevron geom.Point
	screen.Do(func() {
		r := s.ContentRect(false)
		chevron = geom.NewPoint(r.Right()-r.Height/2, r.Y+r.Height/2)
	})
	chevron = screen.PanelPoint(s, chevron)
	open := func() bool { return len(nodes(screen, w, role.Menu)) == 1 }
	for i, want := range []bool{true, false, true} {
		screen.Click(chevron)
		screen.Sync()
		if open() != want {
			t.Fatalf("press %d on the chevron left the list open: %v", i+1, open())
		}
	}
	// A press elsewhere closes the list and goes no further, so it presses
	// nothing behind (PTR-13).
	screen.Click(screen.PanelCenter(other))
	screen.Sync()
	if open() || pressed != 0 {
		t.Errorf("a press elsewhere left the list open: %v, and pressed that button %d times", open(), pressed)
	}
}

// The Menu key, Shift+F10 and a right-click open a context menu: a field's
// editing commands, and a table header's column menu.
func TestContextMenusOpenFromTheKeyboardAndThePointer(t *testing.T) {
	var field *kvitui.Field
	var table *kvitui.Table
	screen, _, w := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		field = kvitui.NewField(ui)
		field.Label = "Payee"
		table = kvitui.NewTable(ui, kvitui.NewBenchmarkTableModel(40))
		return []unison.Paneler{kvitui.Left(field), kvitui.FullWidth(kvitui.Height(ui, kvitui.Px(200), table))}
	})
	items := func() []string {
		var out []string
		for _, n := range nodes(screen, w, role.MenuItem) {
			out = append(out, n.Name)
		}
		return out
	}
	screen.Click(screen.PanelCenter(field.Edit()))
	// An empty field with nothing to paste has no command that can act, and
	// a context menu leaves out what cannot act.
	// Part of the text is selected, so all of it can still be selected.
	screen.Do(func() { field.SetText("Acme"); field.Edit().SetSelection(0, 2) })
	has := func(names ...string) bool {
		got := items()
		for _, n := range names {
			if !slices.Contains(got, n) {
				return false
			}
		}
		return true
	}
	screen.KeyPress(unison.KeyMenu, 0)
	if !has("Cut", "Copy", "Select all") {
		t.Errorf("the Menu key in a field with its text selected opened %v", items())
	}
	screen.KeyPress(unison.KeyEscape, 0)
	screen.KeyPress(unison.KeyF10, mod.Shift)
	if !has("Cut", "Copy", "Select all") {
		t.Errorf("Shift+F10 in a field opened %v", items())
	}
	screen.KeyPress(unison.KeyEscape, 0)
	if len(w.Popups()) != 0 {
		t.Fatal("Escape left the menu open")
	}
	// A right-click on the table's header opens the column's menu.
	screen.ClickWith(screen.PanelPoint(table, geom.NewPoint(20, 10)), unison.ButtonRight, 0)
	found := false
	for _, n := range items() {
		found = found || n == "Hide column"
	}
	if !found {
		t.Errorf("a right-click on the header opened %v", items())
	}
	screen.KeyPress(unison.KeyEscape, 0)
	// The Menu key on the header opens the menu of the column its cursor is
	// on, under that column.
	for range 4 {
		if n := focusedNode(screen, w); n != nil && n.Role == role.ColumnHeader {
			break
		}
		screen.KeyPress(unison.KeyTab, 0)
	}
	screen.KeyPress(unison.KeyRight, 0)
	screen.KeyPress(unison.KeyMenu, 0)
	menus := nodes(screen, w, role.Menu)
	if len(menus) != 1 || menus[0].Name != "Reference" {
		t.Errorf("the Menu key on the header's second column opened %+v", menus)
	}
}

// A line with items opens a submenu beside it: Right or Return goes in with
// its first line lit, Left comes back out to the line, and choosing inside it
// closes the whole menu and gives the focus back.
func TestASubmenuOpensBesideItsLine(t *testing.T) {
	var button *kvitui.Button
	var chosen []string
	screen, ui, w := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		button = kvitui.NewButton(ui, "Block")
		return []unison.Paneler{kvitui.Left(button)}
	})
	pick := func(s string) func() { return func() { chosen = append(chosen, s) } }
	screen.Do(func() {
		button.Focus()
		ui.ShowMenu(button, "Block", []kvitui.MenuItem{
			{Text: "Duplicate", OnSelect: pick("duplicate")},
			{Text: "Turn into", Items: []kvitui.MenuItem{
				{Text: "Heading", OnSelect: pick("heading")},
				{Text: "Quote", OnSelect: pick("quote")},
			}},
		})
	})
	waitFor(t, screen, "the menu to take the focus", func() bool { return !button.Focused() })
	screen.KeyPress(unison.KeyDown, 0)
	screen.KeyPress(unison.KeyDown, 0)
	if n := focusedNode(screen, w); n == nil || n.Name != "Turn into" || !n.Expandable || n.Expanded {
		t.Fatalf("the submenu's line is %+v", n)
	}
	screen.KeyPress(unison.KeyRight, 0)
	if n := focusedNode(screen, w); n == nil || n.Name != "Heading" {
		t.Errorf("Right went in to %+v", n)
	}
	if len(w.Popups()) != 2 {
		t.Errorf("a submenu open shows %d popups, want 2", len(w.Popups()))
	}
	screen.KeyPress(unison.KeyLeft, 0)
	if n := focusedNode(screen, w); n == nil || n.Name != "Turn into" || len(w.Popups()) != 1 {
		t.Errorf("Left came back out to %+v with %d popups", n, len(w.Popups()))
	}
	screen.KeyPress(unison.KeyReturn, 0)
	screen.KeyPress(unison.KeyDown, 0)
	screen.KeyPress(unison.KeyReturn, 0)
	screen.Do(func() {
		if len(chosen) != 1 || chosen[0] != "quote" || len(w.Popups()) != 0 || !button.Focused() {
			t.Errorf("choosing in the submenu chose %v, left %d popups, and the button focused: %v", chosen, len(w.Popups()), button.Focused())
		}
	})
}

// Resting the pointer on a line with items opens its submenu, and resting on
// another line closes it again.
func TestASubmenuFollowsThePointer(t *testing.T) {
	var button *kvitui.Button
	screen, ui, w := windowSession(t, func(ui *kvitui.UI) []unison.Paneler {
		button = kvitui.NewButton(ui, "Block")
		return []unison.Paneler{kvitui.Left(button)}
	})
	screen.Do(func() {
		ui.ShowMenu(button, "Block", []kvitui.MenuItem{
			{Text: "Duplicate"},
			{Text: "Turn into", Items: []kvitui.MenuItem{{Text: "Heading"}}},
		})
	})
	screen.Sync()
	var menu unison.Paneler
	screen.Do(func() { menu = w.Popups()[0].Panel })
	m := ui.Interface
	line := func(i int) geom.Point {
		return screen.PanelPoint(menu, geom.NewPoint(40, float32(m.Hairline()+m.SpaceSnug()+i*m.RowHeightSlim()+m.RowHeightSlim()/2)))
	}
	screen.MouseMove(line(1), 0)
	waitFor(t, screen, "the submenu to open under the pointer", func() bool { return len(w.Popups()) == 2 })
	screen.MouseMove(line(0), 0)
	waitFor(t, screen, "the submenu to close for another line", func() bool { return len(w.Popups()) == 1 })
}
