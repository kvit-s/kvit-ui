package kvitui_test

import (
	"net/url"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/phone"
	"github.com/kvit-s/kvit-ui/kvitui/phone/phonetest"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/accessibility"
	"github.com/richardwilkes/unison/enums/role"
)

// The Phone section over an app's pages: turned on, it says what Tailscale
// lacks and sets it up; Pair phone shows a code and a QR code of the
// pages' address; a phone that pairs is listed, and Unpair asks before it
// forgets the phone.
func TestThePhoneSectionServesAndPairs(t *testing.T) {
	folder := t.TempDir()
	ui, err := kvitui.New(kvitui.Options{IgnoreDesktop: true, SettingsPath: filepath.Join(folder, "ui.json"), Fonts: sharedFonts(t)})
	if err != nil {
		t.Fatal(err)
	}
	ui.Theme.SetReducedMotion(true)
	var section atomic.Pointer[kvitui.PhoneSettings]
	ts := &phonetest.Tailscale{}
	srv, err := phone.New(phone.Options{Name: "Test app", File: filepath.Join(folder, "phone.json"), Cookie: "test_phone",
		Listen: "127.0.0.1:0", Tailscale: ts, HTTPSPort: 8443, Changed: func() {
			if s := section.Load(); s != nil {
				s.Changed()
			}
		}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(srv.Close)
	srv.Follow(ui.Settings, "phone.pages")

	var w *kvitui.Window
	screen, err := unison.StartHeadless(unison.HeadlessConfig{Width: 1200, Height: 1000},
		unison.StartupFinishedCallback(func() {
			if w, err = kvitui.NewWindow(ui, "phone"); err != nil {
				t.Error(err)
				return
			}
			s := kvitui.NewPhoneSettings(ui, srv, "phone.pages")
			section.Store(s)
			col := kvitui.Column(ui, kvitui.SizeSpace, kvitui.Width(ui, kvitui.Px(560), s))
			col.SetBorder(kvitui.Padding(ui, kvitui.SizeViewMargin))
			w.SetBody(col)
			w.ToFront()
		}))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(screen.Stop)
	screen.EnableAccessibility()
	screen.Sync()
	s := section.Load()
	rows := func() []string {
		var names []string
		screen.Do(func() {
			for _, c := range s.Children() {
				if row, ok := c.Self.(*kvitui.SettingRow); ok {
					names = append(names, row.Label+": "+row.Description)
				} else {
					names = append(names, "QR code")
				}
			}
		})
		return names
	}
	has := func(want string) func() bool {
		return func() bool {
			for _, c := range s.Children() {
				if row, ok := c.Self.(*kvitui.SettingRow); ok && strings.Contains(row.Label+": "+row.Description, want) {
					return true
				}
				if want == "QR code" && !c.Hidden && c.Self != nil {
					if _, ok := c.Self.(*kvitui.SettingRow); !ok {
						return true
					}
				}
			}
			return false
		}
	}

	if got := rows(); len(got) != 1 || got[0] != "Serve pages to your phone: Reached over Tailscale" {
		t.Fatalf("with the pages off the section shows %v", got)
	}
	var sw unison.Paneler
	screen.Do(func() { sw = s.Children()[0].Children()[2] })
	if n := screen.AccessibilityNodeFor(sw); n == nil || n.Name != "Serve pages to your phone" {
		t.Fatalf("the switch is %+v", n)
	}
	screen.Click(screen.PanelCenter(sw))
	waitFor(t, screen, "Tailscale's row with Connect", has("Tailscale: "+phone.MissingServe))
	if !srv.Status().On {
		t.Fatal("the switch did not turn the pages on")
	}
	// The address on this PC is not shown: the phone cannot open it.
	if got := rows(); got[0] != "Serve pages to your phone: " || got[2] != "Pair a phone: Show a code to type on the phone." {
		t.Fatalf("before Tailscale is set up the section shows %q", got)
	}

	var setUp *kvitui.Button
	screen.Do(func() {
		for _, c := range s.Children()[1].Children() {
			if b, ok := c.Self.(*kvitui.Button); ok {
				setUp = b
			}
		}
	})
	if setUp == nil || setUp.Text != "Connect Tailscale" {
		t.Fatalf("Tailscale's row has %+v", setUp)
	}
	screen.Sync()
	screen.Click(screen.PanelCenter(setUp))
	waitFor(t, screen, "the pages' address", has("Serve pages to your phone: https://"+phonetest.Name+":8443"))
	if strings.Contains(strings.Join(rows(), "\n"), "Tailscale:") {
		t.Fatalf("once set up the section shows %v", rows())
	}

	var pair *kvitui.Button
	screen.Do(func() {
		for _, c := range s.Children()[1].Children() {
			if b, ok := c.Self.(*kvitui.Button); ok {
				pair = b
			}
		}
	})
	screen.Sync()
	screen.Click(screen.PanelCenter(pair))
	waitFor(t, screen, "the code", has("Pair a phone: Code "+srv.Status().Code+" · 10 minutes left"))
	waitFor(t, screen, "the QR code", has("QR code"))
	if n := nodeNamed(screen, w, role.Image, "QR code of https://"+phonetest.Name+":8443"); n == nil {
		t.Fatal("the QR code is not named for a screen reader")
	}

	// The phone pairs with the code.
	p := phonetest.Open(t, srv, "test_phone")
	p.Post("/pair", url.Values{"code": {srv.Status().Code}, "name": {"iPhone"}}, nil)
	waitFor(t, screen, "the phone's row", has("iPhone: Paired"))
	if strings.Contains(strings.Join(rows(), "\n"), "QR code") {
		t.Fatalf("the QR code stays once the code is used: %v", rows())
	}

	var unpair *kvitui.Button
	screen.Do(func() {
		children := s.Children()
		for _, c := range children[len(children)-1].Children() {
			if b, ok := c.Self.(*kvitui.Button); ok {
				unpair = b
			}
		}
	})
	if unpair == nil || !unpair.Danger || !unpair.Asks {
		t.Fatalf("the phone's row has %+v", unpair)
	}
	screen.Sync()
	screen.Click(screen.PanelCenter(unpair))
	screen.Sync()
	if s.Confirming() == nil || len(srv.Status().Phones) != 1 {
		t.Fatal("Unpair did not ask first")
	}
	var yes *kvitui.Button
	screen.Do(func() {
		var find func(p *unison.Panel)
		find = func(p *unison.Panel) {
			for _, c := range p.Children() {
				if b, ok := c.Self.(*kvitui.Button); ok && b.Text == "Unpair" && !b.Asks {
					yes = b
				}
				find(c)
			}
		}
		find(s.Confirming().AsPanel())
	})
	screen.Sync()
	screen.Click(screen.PanelCenter(yes))
	waitFor(t, screen, "the phone to be unpaired", func() bool { return len(srv.Status().Phones) == 0 })
	waitFor(t, screen, "the phone's row to go", func() bool { return !has("iPhone: Paired")() })
}

// nodeNamed is the node with role r and name in w's tree, nil for none.
func nodeNamed(screen *unison.HeadlessScreen, w *kvitui.Window, r role.Enum, name string) *accessibility.Node {
	for _, n := range nodes(screen, w, r) {
		if n.Name == name {
			return n
		}
	}
	return nil
}
