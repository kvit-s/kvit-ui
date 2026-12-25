package uitest_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/text"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/accessibility"
	"github.com/richardwilkes/unison/enums/role"
)

// A session opens a component in the theme and size asked for, and changes
// either as a reader would.
func TestASessionOpensInTheThemeAndSizeAskedFor(t *testing.T) {
	var save *kvitui.Button
	s := uitest.Open(t, uitest.Options{Theme: tokens.Dark, InterfaceSize: 20}, func(ui *kvitui.UI) unison.Paneler {
		save = kvitui.NewButton(ui, "Save")
		return kvitui.Left(save)
	})
	if n := s.Node(save); n == nil || n.Role != role.Button || n.Name != "Save" {
		t.Fatalf("the button's node is %+v", n)
	}
	ground := func() uint32 {
		r, g, b, _ := s.Capture().At(2, 2).RGBA()
		return (r>>8)<<16 | (g>>8)<<8 | b>>8
	}
	dark := ground()
	s.SetTheme(tokens.Light)
	if light := ground(); light == dark {
		t.Error("changing the theme left the window's ground as it was")
	}
	var h float32
	s.Do(func() { h = save.FrameRect().Height })
	if want := float32(s.UI.Interface.ControlHeight()); h != want {
		t.Errorf("at 20 px the button is %v tall, want %v", h, want)
	}
	s.SetInterfaceSize(12)
	s.Do(func() { h = save.FrameRect().Height })
	if want := float32(s.UI.Interface.ControlHeight()); h != want {
		t.Errorf("at 12 px the button is %v tall, want %v", h, want)
	}
}

// Every window of a test process draws with one set of fonts, so a run of many
// windows reads the system's fonts once, except one given a set of its own.
func TestASessionDrawsWithTheSharedFontsUnlessGivenOthers(t *testing.T) {
	shared, err := uitest.SharedFonts()
	if err != nil {
		t.Fatal(err)
	}
	own, err := text.NewFonts("")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name        string
		given, want *text.Fonts
	}{{"none given", nil, shared}, {"its own", own, own}} {
		t.Run(c.name, func(t *testing.T) {
			s := uitest.Open(t, uitest.Options{Fonts: c.given}, func(ui *kvitui.UI) unison.Paneler { return kvitui.NewLabel(ui, "Rent") })
			if s.UI.Fonts != c.want {
				t.Error("the session draws with another set of fonts")
			}
		})
	}
}

// The naming check finds a control that says nothing to a screen reader.
func TestTheNamingCheckFindsAControlWithNoName(t *testing.T) {
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		return kvitui.Row(ui, kvitui.SizeSpace, kvitui.NewIconButton(ui, "trash", "Delete"), kvitui.NewIconButton(ui, "pencil", ""))
	})
	if got := uitest.Unnamed(s.Tree()); len(got) != 1 {
		t.Errorf("found %d unnamed controls, want the one: %v", len(got), got)
	}
	if n := s.Named("Delete"); n == nil || n.Role != role.Button {
		t.Errorf("the named button's node is %+v", n)
	}
}

// The naming check cannot see a control that is not announced at all, so a
// check of its own reads the window for them: a control inside a heading,
// enabled or disabled, one left out by its role and one marked to be passed
// over. A control nobody can see and a button in a group are no problem.
func TestTheAnnouncedCheckFindsControlsAScreenReaderIsNotToldOf(t *testing.T) {
	s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
		row := func(children ...unison.Paneler) *unison.Panel { return kvitui.Row(ui, kvitui.SizeSpace, children...) }
		off, gone := kvitui.NewButton(ui, "Export"), kvitui.NewButton(ui, "Archive")
		off.SetEnabled(false)
		gone.Hidden = true
		heading := row(kvitui.NewButton(ui, "Select all"), off, gone)
		heading.Accessibility.Role, heading.Accessibility.Name = role.Heading, "Transactions"
		none, passed := kvitui.NewButton(ui, "Undo"), kvitui.NewButton(ui, "Redo")
		none.Accessibility.Role = role.None
		passed.Accessibility.Callback = func(n *accessibility.Node) { n.Ignored = true }
		group := row(kvitui.NewButton(ui, "Save"))
		group.Accessibility.Role, group.Accessibility.Name = role.Group, "Document"
		return kvitui.Column(ui, kvitui.SizeSpace, heading, none, passed, group)
	})
	if got := uitest.Unnamed(s.Tree()); len(got) != 0 {
		t.Errorf("the naming check found %v", got)
	}
	const inside = ` is not announced: it is inside the heading "Transactions", and a screen reader is told nothing of what that holds`
	want := []string{
		`button "Select all"` + inside,
		`button "Export"` + inside,
		`button "Undo" is not announced: its role is none`,
		`button "Redo" is not announced: it is marked for a screen reader to pass over`,
	}
	if got := uitest.Unannounced(s.Screen, s.Window); !slices.Equal(got, want) {
		t.Errorf("found\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// A scale below full size changes how many pixels a window paints and nothing
// of where its parts are, and a picture of such a window is refused rather than
// handed to a test that would read the wrong colours from it.
func TestAScaleAskedForChangesThePixelsAndNotTheLayout(t *testing.T) {
	open := func(t *testing.T) (*uitest.Session, *kvitui.Button) {
		t.Helper()
		var save *kvitui.Button
		s := uitest.Open(t, uitest.Options{}, func(ui *kvitui.UI) unison.Paneler {
			save = kvitui.NewButton(ui, "Save")
			return kvitui.Left(save)
		})
		return s, save
	}
	var fullBounds geom.Rect
	t.Run("full size", func(t *testing.T) {
		s, save := open(t)
		if got := s.Screen.Scale(); got != 1 {
			t.Fatalf("the scale is %v", got)
		}
		s.Do(func() { fullBounds = save.FrameRect() })
		if bounds := s.Capture().Bounds(); bounds.Dx() < 1000 {
			t.Fatalf("the picture is %d pixels wide", bounds.Dx())
		}
	})
	t.Run("small", func(t *testing.T) {
		t.Setenv(uitest.ScaleVariable, "0.1")
		s, save := open(t)
		if got := s.Screen.Scale(); got != 0.1 {
			t.Fatalf("the scale is %v", got)
		}
		var bounds geom.Rect
		s.Do(func() { bounds = save.FrameRect() })
		if bounds != fullBounds {
			t.Fatalf("the button is at %v, and at %v at full size", bounds, fullBounds)
		}
	})
	t.Run("not a scale", func(t *testing.T) {
		t.Setenv(uitest.ScaleVariable, "small")
		s, _ := open(t)
		if got := s.Screen.Scale(); got != 1 {
			t.Fatalf("the scale is %v", got)
		}
	})
}
