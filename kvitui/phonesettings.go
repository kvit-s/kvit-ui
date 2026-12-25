package kvitui

import (
	"strconv"
	"time"

	"github.com/kvit-s/kvit-ui/kvitui/phone"
	"github.com/kvit-s/kvit-ui/kvitui/text"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/paintstyle"
	"github.com/richardwilkes/unison/enums/role"
	"rsc.io/qr"
)

// PhonePages is what the Phone section of an app's settings shows and does:
// the app's phone pages (package phone), of which *phone.Server is one.
// Status, NewCode and Unpair are called on the interface's thread;
// RefreshTailscale on a goroutine of the section's own, since it waits for
// the tailscale command; SetUpTailscale calls done on a goroutine of its
// own.
type PhonePages interface {
	Status() phone.Status
	NewCode() (string, time.Time, error)
	Unpair(id string) error
	SetUpTailscale(done func(error))
	RefreshTailscale()
}

// PhoneSettings is the Phone section of an app's settings, for the pages
// the app serves to the owner's iPhone (docs/phone-pages.md), as a column of
// setting rows for a settings pane:
//
//   - Serve pages to your phone, a switch, with the pages' address under it
//     once Tailscale passes the phone's requests to them;
//   - Tailscale, while it lacks something, with Connect Tailscale, or Check
//     again for what the owner sets right in Tailscale itself;
//   - Pair a phone, with the code it shows and, beside it, a QR code of the
//     address the phone's camera opens the pages with;
//   - each phone paired, with Unpair, which asks first.
//
// The switch is the app's setting Key in UI.Settings, which the pages
// follow (phone.Server.Follow). The section reads the pages as it is made,
// on Refresh, which the app calls as its settings are shown, and on
// Changed, which the app calls from phone.Options.Changed on any goroutine.
type PhoneSettings struct {
	unison.Panel
	ui    *UI
	pages PhonePages
	// Key is the settings key of the switch that serves the pages.
	Key string

	toggle    *Switch
	serve     *SettingRow
	setUp     *Button
	tailscale *SettingRow
	pair      *Button
	pairing   *SettingRow
	code      *phoneCode
	phones    []*SettingRow
	confirm   *Popover
	// phonesShown is what the phone rows were made for, so they are made
	// again only when it changes.
	phonesShown string
	// problem is why the last Connect did not, "" when it did.
	problem string
	// ticking is whether a refresh is asked for at the next minute, while a
	// code waits, so its minutes left stay right.
	ticking bool
}

// NewPhoneSettings returns the Phone section for pages, whose switch is the
// setting key in ui.Settings.
func NewPhoneSettings(ui *UI, pages PhonePages, key string) *PhoneSettings {
	s := &PhoneSettings{ui: ui, pages: pages, Key: key}
	s.Self = s
	s.toggle = NewSwitch(ui, "")
	s.toggle.OnChange = s.setOn
	s.serve = NewSettingRow(ui, "Serve pages to your phone", "", s.toggle)
	s.setUp = NewButton(ui, "Connect Tailscale")
	s.setUp.BusyText = "Connecting…"
	s.setUp.Explanation = "Let your phone open the pages over Tailscale."
	s.setUp.OnClick = s.setUpTailscale
	s.tailscale = NewSettingRow(ui, "Tailscale", "", s.setUp)
	s.pair = NewButton(ui, "Pair phone")
	s.pair.Explanation = "Show a code to type on the phone."
	s.pair.OnClick = func() {
		s.pages.NewCode()
		s.refresh()
	}
	s.pairing = NewSettingRow(ui, "Pair a phone", "", s.pair)
	s.code = newPhoneCode(ui)
	for _, row := range []unison.Paneler{s.serve, s.tailscale, s.pairing} {
		FullWidth(row)
	}
	Left(s.code)
	s.SetLayout(syncing{Layout: &spaced{FlexLayout: unison.FlexLayout{Columns: 1}, ui: ui, gap: Px(0)}, sync: s.sync})
	s.Refresh()
	return s
}

// Refresh reads Tailscale's state again, on a goroutine of its own, and
// shows the pages as they stand; the app calls it as its settings are
// shown.
func (s *PhoneSettings) Refresh() {
	s.refresh()
	go func() {
		s.pages.RefreshTailscale()
		unison.InvokeTask(s.refresh)
	}()
}

// Changed shows the pages as they stand now; it may be called on any
// goroutine, as phone.Options.Changed is.
func (s *PhoneSettings) Changed() { unison.InvokeTask(s.refresh) }

func (s *PhoneSettings) setOn(on bool) {
	if s.ui.Settings != nil {
		s.ui.Settings.SetValue(s.Key, on)
	}
	s.problem = ""
	s.refresh()
}

func (s *PhoneSettings) setUpTailscale() {
	if s.setUp.Busy {
		return
	}
	s.setUp.Busy = true
	s.problem = ""
	s.refresh()
	if s.setUp.Text == "Check again" {
		go func() {
			s.pages.RefreshTailscale()
			unison.InvokeTask(func() {
				s.setUp.Busy = false
				s.refresh()
			})
		}()
		return
	}
	s.pages.SetUpTailscale(func(err error) {
		unison.InvokeTask(func() {
			s.setUp.Busy = false
			s.problem = ""
			if err != nil {
				s.problem = err.Error()
			}
			s.refresh()
		})
	})
}

// refresh shows the pages as Status says they stand.
func (s *PhoneSettings) refresh() {
	st := s.pages.Status()
	s.toggle.Checked = st.On
	s.toggle.MarkForRedraw()
	switch {
	case !st.On:
		s.serve.Description = "Reached over Tailscale"
	case st.Problem != "":
		s.serve.Description = st.Problem
	default:
		// Until Tailscale passes the phone's requests on there is no address,
		// and nothing is said: a phone cannot open the one on this PC.
		s.serve.Description = st.Address
	}
	s.tailscale.Hidden = !st.On || st.Problem != "" || st.Tailscale == ""
	s.tailscale.Description = st.Tailscale
	if s.problem != "" {
		s.tailscale.Description = s.problem
	}
	if !s.setUp.Busy {
		// Connect is for what the pages can set up themselves; what the owner
		// sets right in Tailscale is read again with Check again.
		s.setUp.Text = "Connect Tailscale"
		if st.Tailscale != phone.MissingServe {
			s.setUp.Text = "Check again"
		}
	}
	s.pairing.Hidden = !st.On || st.Problem != ""
	s.pairing.Description = "Show a code to type on the phone."
	if st.Code != "" {
		minutes := int(time.Until(st.Expires).Round(time.Minute) / time.Minute)
		s.pairing.Description = "Code " + st.Code + " · " + phoneCount(max(minutes, 0), "minute") + " left"
		s.tick()
	}
	// The code the phone's camera opens the pages with is shown while a
	// pairing code waits, since a phone needs both once.
	s.code.set(st.Address)
	s.code.Hidden = s.pairing.Hidden || st.Code == "" || st.Address == ""
	s.showPhones(st.Phones)
	s.sync()
	// A row shown or taken away changes the section's height, so what it
	// sits in is laid out again, and the rows' words with it.
	Relayout(s, true)
}

// tick asks for a refresh at the next minute while a code waits.
func (s *PhoneSettings) tick() {
	if s.ticking {
		return
	}
	s.ticking = true
	Later(s, 30*time.Second, func(s *PhoneSettings) {
		s.ticking = false
		s.refresh()
	})
}

// showPhones makes a row for each phone paired, with Unpair.
func (s *PhoneSettings) showPhones(phones []phone.Phone) {
	shown := ""
	for _, p := range phones {
		shown += p.ID + "\x00" + p.Name + "\x00" + p.PairedAt.String() + "\x00" + strconv.FormatBool(p.Notifies) + "\n"
	}
	if shown == s.phonesShown {
		return
	}
	s.phonesShown = shown
	s.phones = nil
	for _, p := range phones {
		words := "Paired " + p.PairedAt.Local().Format("2 Jan")
		if p.Notifies {
			words += " · notifications on"
		}
		unpair := NewButton(s.ui, "Unpair")
		unpair.Asks, unpair.Danger = true, true
		id, name := p.ID, p.Name
		unpair.OnClick = func() { s.askUnpair(unpair, id, name) }
		s.phones = append(s.phones, FullWidth(NewSettingRow(s.ui, name, words, unpair)))
	}
}

// askUnpair asks under the press whether to unpair the phone, and does.
func (s *PhoneSettings) askUnpair(anchor *Button, id, name string) {
	if s.confirm != nil {
		s.confirm.Close()
	}
	question := "Unpair " + name + "?"
	title := NewLabel(s.ui, question)
	title.Role, title.Weight = RoleStrong, text.Bold
	detail := NewLabel(s.ui, "The phone stops reaching the pages until it is paired again with a new code.")
	detail.Role, detail.Ink, detail.Wrap = RoleSmall, InkTextSecondary, true
	cancel := NewButton(s.ui, "Cancel")
	unpair := NewButton(s.ui, "Unpair")
	unpair.Danger = true
	pop := NewPopover(s.ui, question, Stack(s.ui, SizeSpaceNear, title, detail,
		OwnWidthEnd(Row(s.ui, SizeSpaceSnug, cancel, unpair))))
	pop.Width = Px(340)
	cancel.OnClick = pop.Close
	unpair.OnClick = func() {
		pop.Close()
		s.pages.Unpair(id)
		s.refresh()
	}
	pop.OnClose = func() {
		if s.confirm == pop {
			s.confirm = nil
		}
	}
	s.confirm = pop
	pop.Open(anchor, PlaceBelow(s.ui, anchor))
}

// Confirming is the question Unpair is asking, nil while none is open.
func (s *PhoneSettings) Confirming() *Popover { return s.confirm }

func (s *PhoneSettings) sync() {
	parts := []unison.Paneler{s.serve, s.tailscale, s.pairing, s.code}
	for _, row := range s.phones {
		parts = append(parts, row)
	}
	showOnly(s.AsPanel(), parts...)
}

// ProvideAccessibility names the section as a group by what it is for.
func (s *PhoneSettings) ProvideAccessibility(b *unison.AccessibilityBuilder) {
	n := b.Node()
	n.Role, n.Name = role.Group, "Phone"
}

// phoneCount is a count with its noun.
func phoneCount(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return strconv.Itoa(n) + " " + noun + "s"
}

// phoneCodeQuiet is the clear space round a QR code, in modules, which a
// camera needs to find it; phoneCodeSeam is how far each dark module is
// drawn past its edges, in pixels, so neighbouring ones meet without a
// light seam between them.
const (
	phoneCodeQuiet = 4
	phoneCodeSeam  = 0.5
)

// phoneCode draws an address as a QR code, which the phone's camera opens.
// It is drawn dark on light in every theme, with the light theme's text and
// window colours, since a camera reads a code only that way round.
type phoneCode struct {
	unison.Panel
	ui      *UI
	address string
	code    *qr.Code
}

func newPhoneCode(ui *UI) *phoneCode {
	p := &phoneCode{ui: ui}
	p.Self = p
	p.SetLayout(&fixedSize{ui: ui, w: Px(160), h: Px(160)})
	p.DrawCallback = p.draw
	return p
}

func (p *phoneCode) set(address string) {
	if address == p.address {
		return
	}
	p.address, p.code = address, nil
	if address != "" {
		p.code, _ = qr.Encode(address, qr.M)
	}
	p.MarkForRedraw()
}

func (p *phoneCode) draw(gc *unison.Canvas, _ geom.Rect) {
	if p.code == nil {
		return
	}
	light := tokens.TokensFor(tokens.Light)
	bounds := p.ContentRect(false)
	gc.DrawRect(bounds, Color(light.WindowBackground).Paint(gc, bounds, paintstyle.Fill))
	cell := bounds.Width / float32(p.code.Size+2*phoneCodeQuiet)
	dark := Color(light.TextPrimary).Paint(gc, bounds, paintstyle.Fill)
	for y := 0; y < p.code.Size; y++ {
		for x := 0; x < p.code.Size; x++ {
			if p.code.Black(x, y) {
				gc.DrawRect(geom.NewRect(bounds.X+cell*float32(x+phoneCodeQuiet), bounds.Y+cell*float32(y+phoneCodeQuiet),
					cell+phoneCodeSeam, cell+phoneCodeSeam), dark)
			}
		}
	}
}

// ProvideAccessibility says what the code is: a picture of the address.
func (p *phoneCode) ProvideAccessibility(b *unison.AccessibilityBuilder) {
	n := b.Node()
	n.Role, n.Name = role.Image, "QR code of "+p.address
}
