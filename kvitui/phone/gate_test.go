package phone_test

import (
	"context"
	"html/template"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kvit-s/kvit-ui/kvitui/phone"
	"github.com/kvit-s/kvit-ui/kvitui/phone/phonetest"
)

const cookie = "test_phone"

// newServer is the pages of an app named "Test app" over a folder of the
// test's own, with Tailscale answering as a signed-in PC; change, when
// given, changes the options first.
func newServer(t *testing.T, change func(*phone.Options)) (*phone.Server, *phonetest.Tailscale) {
	t.Helper()
	ts := &phonetest.Tailscale{}
	opts := phone.Options{Name: "Test app", File: filepath.Join(t.TempDir(), "phone.json"), Cookie: cookie,
		Listen: "127.0.0.1:0", Tailscale: ts, NotPages: []string{"/live/"}}
	if change != nil {
		change(&opts)
	}
	srv, err := phone.New(opts)
	if err != nil {
		t.Fatal(err)
	}
	pairingFiles.Store(srv, opts.File)
	t.Cleanup(srv.Close)
	return srv, ts
}

// appPages adds two pages of the app's own to srv, "/" and "/c/{id}", and
// a form at "/c/{id}/send", and answers how many requests reached them.
func appPages(srv *phone.Server) *atomic.Int32 {
	var reached atomic.Int32
	page := template.Must(srv.Layout().Parse(`{{define "content"}}<p>{{.Data}}</p>{{end}}`))
	srv.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		reached.Add(1)
		srv.Render(w, r, page, phone.Page{Title: "Waiting", Data: "What waits for " + phone.PhoneOf(r).Name})
	})
	srv.HandleFunc("GET /c/{id}", func(w http.ResponseWriter, r *http.Request) {
		reached.Add(1)
		srv.Render(w, r, page, phone.Page{Title: "A conversation", Back: "/", Data: r.PathValue("id")})
	})
	srv.HandleFunc("POST /c/{id}/send", func(w http.ResponseWriter, r *http.Request) {
		reached.Add(1)
		phone.Back(w, r, "/c/"+r.PathValue("id"), "sent", "")
	})
	srv.HandleFunc("GET /live/{id}", func(w http.ResponseWriter, r *http.Request) { reached.Add(1) })
	return &reached
}

// A phone is let in only once it is paired with the code the PC shows:
// before that every page sends it to the pairing page, a wrong code counts
// against the code and five void it, and an unpaired phone is let in no
// more.
func TestAPhoneIsLetInOnlyOnceItIsPaired(t *testing.T) {
	srv, _ := newServer(t, nil)
	reached := appPages(srv)
	p := phonetest.Open(t, srv, cookie)

	response, _ := p.Get("/c/20261102-aaaaaa")
	if to := phonetest.Location(t, response); to.Path != "/pair" || to.Query().Get("next") != "/c/20261102-aaaaaa" {
		t.Fatalf("an unpaired phone was sent to %s", to)
	}
	if response, _ := p.Get("/manifest.webmanifest"); response.StatusCode != 200 {
		t.Fatalf("the manifest, which adding to the home screen reads, answered %d", response.StatusCode)
	}
	if reached.Load() != 0 {
		t.Fatal("the app's pages were reached by an unpaired phone")
	}

	code, _, _ := srv.NewCode()
	for i := 0; i < 4; i++ {
		if r := p.Post("/pair", url.Values{"code": {"WRONG-CODE"}}, nil); r.StatusCode != http.StatusForbidden {
			t.Fatalf("a wrong code answered %d", r.StatusCode)
		}
	}
	if shown := srv.Status().Code; shown != code {
		t.Fatal("four wrong codes voided the code")
	}
	p.Post("/pair", url.Values{"code": {"WRONG-CODE"}}, nil)
	if shown := srv.Status().Code; shown != "" {
		t.Fatal("five wrong codes left the code waiting")
	}
	if r := p.Post("/pair", url.Values{"code": {code}}, nil); r.StatusCode != http.StatusForbidden {
		t.Fatalf("a voided code paired a phone: %d", r.StatusCode)
	}

	p.Pair()
	if !p.Cookie.HttpOnly || !p.Cookie.Secure || p.Cookie.SameSite != http.SameSiteStrictMode || p.Cookie.Path != "/" ||
		p.Cookie.MaxAge < 364*24*60*60 {
		t.Errorf("the cookie is not kept from scripts and other sites for a year: %+v", p.Cookie)
	}
	if shown := srv.Status().Code; shown != "" {
		t.Fatal("a code was left waiting once it paired a phone")
	}
	response, page := p.Get("/")
	if response.StatusCode != 200 || !strings.Contains(page, "What waits for Test phone") {
		t.Fatalf("the paired phone was not shown the app's page: %d\n%s", response.StatusCode, page)
	}
	phones := srv.Status().Phones
	if len(phones) != 1 || phones[0].Name != "Test phone" {
		t.Fatalf("the settings list %+v", phones)
	}

	// The token is kept only as its digest.
	data, err := os.ReadFile(optionsFile(t, srv))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), p.Cookie.Value) {
		t.Fatal("the pairing file names the phone's token")
	}
	// A server made again over the same file knows the phone.
	again, err := phone.New(phone.Options{Name: "Test app", File: optionsFile(t, srv), Cookie: cookie,
		Listen: "127.0.0.1:0", Tailscale: &phonetest.Tailscale{}})
	if err != nil {
		t.Fatal(err)
	}
	appPages(again)
	other := phonetest.Open(t, again, cookie)
	other.Cookie = p.Cookie
	if response, _ := other.Get("/"); response.StatusCode != 200 {
		t.Fatalf("the pairing was not kept: %d", response.StatusCode)
	}

	srv.Unpair(phones[0].ID)
	if response, _ := p.Get("/"); response.StatusCode != http.StatusSeeOther {
		t.Fatalf("an unpaired phone was let in: %d", response.StatusCode)
	}
}

// pairingFiles are the pairing files of the servers newServer made.
var pairingFiles sync.Map

// optionsFile is the pairing file of a server made by newServer.
func optionsFile(t *testing.T, srv *phone.Server) string {
	t.Helper()
	file, ok := pairingFiles.Load(srv)
	if !ok {
		t.Fatal("no pairing file")
	}
	return file.(string)
}

// A code is good for ten minutes, and once.
func TestACodePairsOnceAndForTenMinutes(t *testing.T) {
	var mu sync.Mutex
	now := time.Date(2026, 12, 2, 9, 0, 0, 0, time.UTC)
	srv, _ := newServer(t, func(o *phone.Options) {
		o.Now = func() time.Time { mu.Lock(); defer mu.Unlock(); return now }
	})
	appPages(srv)
	p := phonetest.Open(t, srv, cookie)

	code, expires, _ := srv.NewCode()
	if !expires.Equal(now.Add(phone.CodeLifetime)) || phone.CodeLifetime != 10*time.Minute {
		t.Fatalf("the code expires at %v", expires)
	}
	if len(strings.ReplaceAll(code, "-", "")) != 8 {
		t.Fatalf("the code is %q", code)
	}
	mu.Lock()
	now = now.Add(10 * time.Minute)
	mu.Unlock()
	if r := p.Post("/pair", url.Values{"code": {code}}, nil); r.StatusCode != http.StatusForbidden {
		t.Fatalf("an expired code answered %d", r.StatusCode)
	}
	if srv.Status().Code != "" {
		t.Fatal("an expired code is still shown")
	}

	code, _, _ = srv.NewCode()
	// Typed in small letters and without its dash, it is the same code.
	typed := strings.ToLower(strings.ReplaceAll(code, "-", ""))
	if r := p.Post("/pair", url.Values{"code": {typed}, "name": {"First"}}, nil); r.StatusCode != http.StatusSeeOther {
		t.Fatalf("the code as typed answered %d", r.StatusCode)
	}
	if r := p.Post("/pair", url.Values{"code": {code}, "name": {"Second"}}, nil); r.StatusCode != http.StatusForbidden {
		t.Fatalf("a code used twice answered %d", r.StatusCode)
	}
	if phones := srv.Status().Phones; len(phones) != 1 || phones[0].Name != "First" {
		t.Fatalf("the phones paired are %+v", phones)
	}
}

// Without the cookie, the pairing page and what adds the pages to the home
// screen are answered; a page sends the phone to the pairing page, and a
// part of a page, or a form, is refused.
func TestWithoutTheCookieOnlyPairingIsOpen(t *testing.T) {
	srv, _ := newServer(t, func(o *phone.Options) {
		o.Stylesheet, o.Script = []byte("main{}"), []byte("'use strict';")
	})
	reached := appPages(srv)
	p := phonetest.Open(t, srv, cookie)
	for _, path := range []string{"/pair", "/manifest.webmanifest", "/icon.png", "/icon-512.png", "/theme.css",
		"/base.css", "/base.js", "/app.css", "/app.js", "/sw.js"} {
		if response, _ := p.Get(path); response.StatusCode != 200 {
			t.Errorf("%s answered %d", path, response.StatusCode)
		}
	}
	for _, path := range []string{"/live/x", "/notify/key"} {
		if response, _ := p.Get(path); response.StatusCode != http.StatusUnauthorized {
			t.Errorf("%s, a part of a page, answered %d", path, response.StatusCode)
		}
	}
	if r := p.Post("/c/x/send", url.Values{}, nil); r.StatusCode != http.StatusUnauthorized {
		t.Errorf("a form answered %d", r.StatusCode)
	}
	p.Cookie = &http.Cookie{Name: cookie, Value: "made-up"}
	if response, _ := p.Get("/"); response.StatusCode != http.StatusSeeOther {
		t.Errorf("a made-up cookie answered %d", response.StatusCode)
	}
	if reached.Load() != 0 {
		t.Fatal("the app's pages were reached without the cookie")
	}
}

// A form is taken only from the pages themselves, and a request Tailscale
// passes on only from the Tailscale account this PC is signed in as.
func TestARequestFromAnotherSiteOrAccountIsRefused(t *testing.T) {
	srv, _ := newServer(t, nil)
	reached := appPages(srv)
	p := phonetest.Open(t, srv, cookie)
	p.Pair()
	srv.RefreshTailscale()
	if r := p.Post("/c/x/send", url.Values{}, map[string]string{"Origin": "https://elsewhere.example"}); r.StatusCode != http.StatusForbidden {
		t.Fatalf("a form from another site answered %d", r.StatusCode)
	}
	if r := p.Post("/c/x/send", url.Values{}, map[string]string{"Origin": "https://" + phonetest.Name,
		"Tailscale-User-Login": "someone@example.com"}); r.StatusCode != http.StatusForbidden {
		t.Fatalf("another Tailscale account answered %d", r.StatusCode)
	}
	if reached.Load() != 0 {
		t.Fatal("a refused form reached the app")
	}
	r := p.Post("/c/x/send", url.Values{}, map[string]string{"Origin": "https://" + phonetest.Name,
		"Tailscale-User-Login": strings.ToUpper(phonetest.Login[:1]) + phonetest.Login[1:]})
	if to := phonetest.Location(t, r); to.Query().Get("said") != "sent" {
		t.Fatalf("the owner's form was sent to %s", to)
	}
}

// The pages of an app on another HTTPS port of the same name are another
// site: a form from the app at port 443 is not taken by pages at 8443,
// nor one from 8443 by pages at 443.
func TestAFormFromAnotherPortIsAnotherSite(t *testing.T) {
	for _, c := range []struct {
		port         int
		own, another string
	}{
		{8443, "https://" + phonetest.Name + ":8443", "https://" + phonetest.Name},
		{443, "https://" + phonetest.Name, "https://" + phonetest.Name + ":8443"},
		{443, "https://" + phonetest.Name + ":443", "https://" + phonetest.Name + ":8443"},
	} {
		srv, _ := newServer(t, func(o *phone.Options) { o.HTTPSPort = c.port })
		appPages(srv)
		p := phonetest.Open(t, srv, cookie)
		p.Pair()
		srv.RefreshTailscale()
		if r := p.Post("/c/x/send", url.Values{}, map[string]string{"Origin": c.own}); r.StatusCode != http.StatusSeeOther {
			t.Errorf("at %d a form from %s answered %d", c.port, c.own, r.StatusCode)
		}
		if r := p.Post("/c/x/send", url.Values{}, map[string]string{"Origin": c.another}); r.StatusCode != http.StatusForbidden {
			t.Errorf("at %d a form from %s answered %d", c.port, c.another, r.StatusCode)
		}
	}
}

// A browser sends "Origin: null" with a form when the page's referrer policy
// is no-referrer, and the pages refuse that origin, so with that policy no
// form on them could be sent: the iPhone could not even pair.
func TestThePagesLetABrowserNameThemAsAFormsOrigin(t *testing.T) {
	srv, _ := newServer(t, nil)
	p := phonetest.Open(t, srv, cookie)
	response, _ := p.Get("/pair")
	if policy := response.Header.Get("Referrer-Policy"); policy != "same-origin" {
		t.Fatalf("the pages' referrer policy is %q", policy)
	}
	if frames := response.Header.Get("X-Frame-Options"); frames != "DENY" {
		t.Fatalf("the pages may be framed: %q", frames)
	}
	r := p.Post("/pair", url.Values{"code": {"X"}}, map[string]string{"Origin": "null"})
	if r.StatusCode != http.StatusForbidden {
		t.Fatalf("a form from a page with no origin answered %d", r.StatusCode)
	}
	data, _ := io.ReadAll(r.Body)
	if !strings.Contains(string(data), "A form from another site is refused.") {
		t.Fatalf("a form from a page with no origin was told %q", data)
	}
}

// Two apps whose pages a phone reaches at one name keep their cookies apart
// by name, since a browser sends a host's cookies to every port: one app's
// cookie does not open the other's pages, and an app without a cookie's name
// is refused.
func TestTwoAppsCookiesDoNotMeet(t *testing.T) {
	ledger, _ := newServer(t, func(o *phone.Options) { o.Cookie = "ledger_phone" })
	planner, _ := newServer(t, func(o *phone.Options) { o.Cookie = "planner_phone"; o.HTTPSPort = 8443 })
	appPages(ledger)
	appPages(planner)
	p := phonetest.Open(t, ledger, "ledger_phone")
	p.Pair()
	same := phonetest.Open(t, planner, "planner_phone")
	same.Cookie = p.Cookie
	if response, _ := same.Get("/"); response.StatusCode != http.StatusSeeOther {
		t.Fatalf("one app's cookie opened the other's pages: %d", response.StatusCode)
	}
	if _, err := phone.New(phone.Options{Name: "x", File: filepath.Join(t.TempDir(), "p.json"), Listen: "127.0.0.1:0"}); err == nil {
		t.Fatal("an app without a cookie's name was not refused")
	}
}

// The pairing goes on to the page the phone asked for, one of the pages'
// own, and says it paired.
func TestPairingGoesOnToThePageAskedFor(t *testing.T) {
	srv, _ := newServer(t, nil)
	appPages(srv)
	p := phonetest.Open(t, srv, cookie)
	for next, want := range map[string]string{"/c/abc?x=1": "/c/abc", "//elsewhere.example/": "/", "/pair": "/",
		"https://elsewhere.example/": "/"} {
		code, _, _ := srv.NewCode()
		to := phonetest.Location(t, p.Post("/pair", url.Values{"code": {code}, "next": {next}}, nil))
		if to.Path != want || to.Query().Get("said") != "paired" {
			t.Errorf("after pairing from %s the phone was sent to %s", next, to)
		}
	}
	_, page := p.Get("/pair?next=/c/abc")
	if !strings.Contains(page, `value="/c/abc"`) || !strings.Contains(page, phone.PairHint("Test app", runtime.GOOS)) {
		t.Fatalf("the pairing page is\n%s", page)
	}
}

// heldTailscale holds the answer of its first read of the serve status, as a
// slow tailscale command does, until hold is closed.
type heldTailscale struct {
	*phonetest.Tailscale
	once     sync.Once
	held     chan struct{}
	hold     chan struct{}
	returned chan struct{}
}

func (h *heldTailscale) Run(ctx context.Context, arguments ...string) ([]byte, error) {
	output, err := h.Tailscale.Run(ctx, arguments...)
	if strings.Join(arguments, " ") == "serve status --json" {
		first := false
		h.once.Do(func() { first = true })
		if first {
			close(h.held)
			<-h.hold
			defer close(h.returned)
		}
	}
	return output, err
}

// Turning the pages on reads Tailscale, and a person may set it up before that
// read has answered: the older answer, from before the set-up, is not what the
// settings go on to say.
func TestAnOlderReadOfTailscaleDoesNotUndoANewerOne(t *testing.T) {
	ts := &heldTailscale{Tailscale: &phonetest.Tailscale{},
		held: make(chan struct{}), hold: make(chan struct{}), returned: make(chan struct{})}
	srv, _ := newServer(t, func(o *phone.Options) { o.Tailscale = ts })
	srv.SetOn(true)
	select {
	case <-ts.held:
	case <-time.After(10 * time.Second):
		t.Fatal("turning the pages on did not read Tailscale")
	}
	done := make(chan error, 1)
	srv.SetUpTailscale(func(err error) { done <- err })
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if got := srv.Status().Tailscale; got != "" {
		t.Fatalf("once set up the settings say %q", got)
	}
	close(ts.hold)
	<-ts.returned
	// The older answer, were it kept, is kept as soon as its read returns.
	for deadline := time.Now().Add(time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		if got := srv.Status().Tailscale; got != "" {
			t.Fatalf("after the older read the settings say %q", got)
		}
	}
}
