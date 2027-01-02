package phone

// Drawing a page: every page is the layout (templates/layout.html) around
// the app's content, a template named "content" parsed into a copy of the
// layout. The layout draws the bar at the top with Back and the page's
// title, what the last form did or why it did not, the line that says the
// page changed, and the tabs at the foot.

import (
	"bytes"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"html/template"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

//go:embed templates/*.html static
var files embed.FS

// cookieLife is how long a phone's cookie lasts: a year, so a phone stays
// paired until the owner unpairs it.
const cookieLife = 365 * 24 * 60 * 60

// Page is what the layout draws around a page's content.
type Page struct {
	// Title is the page's title, in the bar and the browser's; Sub the line
	// under it, "" for none.
	Title, Sub string
	// Mark is a small drawing before the title, on its line: an <svg>
	// element of the app's own, "" for none. The layout draws it 18 pixels
	// square, so the svg needs a viewBox and no width or height, and in the
	// title's colour where it uses currentColor. A screen reader is not told
	// of it, since the title follows it. It is put in the page as it is
	// given, so it is never made from what a user wrote.
	Mark template.HTML
	// Icon is the address of a picture drawn beside the title, "" for none.
	Icon string
	// Back is the page Back goes to, "" for no Back.
	Back string
	// Refresh puts a Refresh press in the bar, and has the page asked for
	// again every minute while it is shown and when it is shown again after
	// half a minute, unless something is typed in it or a fold is open.
	Refresh bool
	// Said is what the last form did, Refused why it did not; Render reads
	// them from the address when they are "" (Back).
	Said, Refused string
	// Tabs are the tabs at the foot, none for a page without them.
	Tabs []Tab
	// Live is the address of the page's live updates (Events), "" for none.
	Live string
	// ClearDraft names the draft (a form's data-draft) the page's script
	// forgets, once what was typed in it has been sent.
	ClearDraft string
	// Listing is whether the page lists everything the notifications are
	// about, each row with its notification's tag (data-tag): opening it
	// takes down every notification whose tag no row has.
	Listing bool
	// Waiting is what waits as the page is drawn, for the page to take down
	// the notifications of the rest and set the number on the app's icon, as
	// a tab's count does on the other pages (Tab.CountFrom); nil for none.
	Waiting *Waiting
	// Head is more of the page's head, such as a script that draws maths.
	Head template.HTML
	// Data is what the page's content draws.
	Data any

	// Again is whether the page may be asked for again when the phone shows
	// it from its history: it was drawn for a link, not as the answer to a
	// form, which asking again would send again. Render sets it.
	Again bool
	// Phone is the phone the page is drawn for, nil before it is paired.
	// Render sets it.
	Phone *Phone
}

// Tab is one of the tabs at the foot of a page.
type Tab struct {
	Label, Link string
	// Current is whether the page belongs to this tab.
	Current bool
	// Count is the number drawn after the label, as "(3)"; none when 0.
	Count int
	// CountFrom is an address answering {"count": n}, which the page's
	// script asks every ten seconds while the page is shown, and when it is
	// shown again, to keep Count as it stands; "" for none. A tab's own page
	// does not ask, since it has just drawn what the count counts. An address
	// answering with SendWaiting has every page take down the notifications of
	// what no longer waits as well.
	CountFrom string
}

// Layout is a copy of the layout every page is drawn in, for the app to
// parse a page's content into: a template defining "content", drawn with
// the Page as its data. The app may add its own functions (Funcs) before it
// parses. The layout also defines "allow-notifications", which the app puts
// where it wants Allow notifications, with the Page as its data.
func (s *Server) Layout() *template.Template {
	return template.Must(s.layout.Clone())
}

// Render draws a page made from Layout, and sends it.
func (s *Server) Render(w http.ResponseWriter, r *http.Request, page *template.Template, p Page) {
	query := r.URL.Query()
	if p.Said == "" {
		p.Said = s.opts.Said[query.Get("said")]
		// What a form did in words of its own ("Pushed 3 commits") stands in
		// for the code's.
		if words := query.Get("words"); p.Said != "" && words != "" {
			p.Said = words
		}
	}
	if p.Refused == "" {
		p.Refused = query.Get("refused")
	}
	p.Again = r.Method == http.MethodGet
	p.Phone = PhoneOf(r)
	var b bytes.Buffer
	if err := page.ExecuteTemplate(&b, "layout", p); err != nil {
		s.logf("page %s: %v", r.URL.Path, err)
		http.Error(w, "The page could not be drawn.", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Write(b.Bytes())
}

// Problem draws a page saying why the page asked for cannot be shown, with
// Back to the first page.
func (s *Server) Problem(w http.ResponseWriter, r *http.Request, status int, title, words string) {
	w.WriteHeader(status)
	s.Render(w, r, s.fault, Page{Title: title, Back: "/", Data: words})
}

// Back sends the phone on to a page of the pages, with what the form did,
// as a code of Options.Said, or why it did not, in words. A form with
// pictures is always answered so: its page stays as it is, with the pictures,
// after any other answer and after a refusal that comes back to it. The
// page's script takes both out of its address once it has read them.
//
// A form the page's script sent (the header Kvit-Form) is told the page's
// address in a 204, and not redirected: fetch would follow a redirect itself,
// and the page would be drawn twice.
func Back(w http.ResponseWriter, r *http.Request, to, said, refused string) {
	query := url.Values{}
	if said != "" {
		query.Set("said", said)
	}
	if refused != "" {
		query.Set("refused", refused)
	}
	if encoded := query.Encode(); encoded != "" {
		if strings.Contains(to, "?") {
			to += "&" + encoded
		} else {
			to += "?" + encoded
		}
	}
	status := http.StatusSeeOther
	if r.Method == http.MethodPost && r.Header.Get("Kvit-Form") != "" {
		status = http.StatusNoContent
	}
	http.Redirect(w, r, to, status)
}

// FormID is an id for a form to send, made as the page is drawn, so the
// same form sent twice, after a dropped connection or a second press, can
// be taken once. In a form with a draft (data-draft), a hidden field for it
// marked data-form-id has the id of the form last sent put back in it when
// the page is drawn again with the same words, picks and question and no
// answer to that form has come, and another id once the form is changed.
func FormID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// Age is how long ago at is, as "2m" (AgeWords), in a <time> element that
// the page's script writes again as time passes and when the page is shown
// again.
func Age(at time.Time) template.HTML {
	return template.HTML(`<time data-age datetime="` + at.UTC().Format(time.RFC3339) + `">` +
		AgeWords(time.Since(at)) + `</time>`)
}

// AgeWords are the words of an age: "now" for less than a minute, then whole
// minutes, hours and days ("2m", "3h", "5d"), as the page's script writes
// them. An app with words of its own puts a function for them in place of
// kvitPhone.ageWords, and draws the <time data-age> element itself.
func AgeWords(age time.Duration) string {
	switch {
	case age < time.Minute:
		return "now"
	case age < time.Hour:
		return strconv.Itoa(int(age/time.Minute)) + "m"
	case age < 24*time.Hour:
		return strconv.Itoa(int(age/time.Hour)) + "h"
	}
	return strconv.Itoa(int(age/(24*time.Hour))) + "d"
}

// ---- pairing

type pairView struct{ Next, Hint, Problem string }

// pairHint is the line under the pairing page's code when the app gives none
// (Options.PairHint); goos is runtime.GOOS of the computer, not the phone.
func pairHint(app, goos string) string {
	return "Shown in the settings of " + app + " on the " + computerName(goos) + ", under Phone"
}

func (s *Server) pairPage(w http.ResponseWriter, r *http.Request) {
	s.Render(w, r, s.pair, Page{Title: "Pair this phone", Data: pairView{Next: nextOf(r), Hint: s.opts.PairHint}})
}

func (s *Server) pairPhone(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	token, phone, err := s.store.pair(r.FormValue("code"), strings.TrimSpace(r.FormValue("name")))
	if err != nil {
		w.WriteHeader(http.StatusForbidden)
		s.Render(w, r, s.pair, Page{Title: "Pair this phone", Data: pairView{Next: nextOf(r), Hint: s.opts.PairHint,
			Problem: "Not the code " + s.opts.Name + " shows"}})
		return
	}
	s.logf("paired %s (%s)", phone.name, phone.id)
	s.opts.Changed()
	http.SetCookie(w, &http.Cookie{Name: s.opts.Cookie, Value: token, Path: "/", MaxAge: cookieLife,
		HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode})
	Back(w, r, nextOf(r), "paired", "")
}

// nextOf is the page the pairing goes on to, one of the pages' own.
func nextOf(r *http.Request) string {
	if next := r.FormValue("next"); strings.HasPrefix(next, "/") && !strings.HasPrefix(next, "//") &&
		!strings.HasPrefix(next, "/pair") {
		path, _, _ := strings.Cut(next, "?")
		return path
	}
	return "/"
}
