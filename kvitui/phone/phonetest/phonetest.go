// Package phonetest helps an app's tests of its phone pages (package
// phone): a phone paired with the pages, a Tailscale that answers as a
// signed-in PC, headless Chrome to run the pages' script in, and pictures
// of pages as an iPhone shows them, in the light and the dark theme.
package phonetest

import (
	"bytes"
	"context"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui/phone"
)

// Phone is a phone reaching a server's pages, paired once Pair is called.
type Phone struct {
	t testing.TB
	// Base is the pages' address, "http://127.0.0.1:<port>".
	Base string
	// Server is the pages' server.
	Server *phone.Server
	// Cookie is the cookie pairing gave the phone, nil before.
	Cookie *http.Cookie
	cookie string
	client *http.Client
}

// Open serves srv's pages to a phone for the test, on a port of its own, and
// answers the phone, not yet paired. The phone does not follow redirects, so
// a test sees where a page sends it.
func Open(t testing.TB, srv *phone.Server, cookie string) *Phone {
	t.Helper()
	server := httptest.NewServer(srv)
	t.Cleanup(server.Close)
	return &Phone{t: t, Base: server.URL, Server: srv, cookie: cookie, client: &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

// Pair pairs the phone with a code the server shows, as the owner does.
func (p *Phone) Pair() {
	p.t.Helper()
	code, _, err := p.Server.NewCode()
	if err != nil {
		p.t.Fatal(err)
	}
	response := p.Post("/pair", url.Values{"code": {code}, "name": {"Test phone"}}, nil)
	if response.StatusCode != http.StatusSeeOther {
		p.t.Fatalf("pairing answered %d", response.StatusCode)
	}
	for _, c := range response.Cookies() {
		if c.Name == p.cookie {
			p.Cookie = c
		}
	}
	if p.Cookie == nil {
		p.t.Fatalf("pairing set no cookie named %s", p.cookie)
	}
}

// Do sends a request with the phone's cookie, once it has one.
func (p *Phone) Do(request *http.Request) *http.Response {
	p.t.Helper()
	if p.Cookie != nil {
		request.AddCookie(&http.Cookie{Name: p.Cookie.Name, Value: p.Cookie.Value})
	}
	response, err := p.client.Do(request)
	if err != nil {
		p.t.Fatal(err)
	}
	p.t.Cleanup(func() { response.Body.Close() })
	return response
}

// Get asks for a page, and answers the response and its body.
func (p *Phone) Get(path string) (*http.Response, string) {
	p.t.Helper()
	request, _ := http.NewRequest(http.MethodGet, p.Base+path, nil)
	response := p.Do(request)
	data, _ := io.ReadAll(response.Body)
	return response, string(data)
}

// Post posts a form, with headers set on it.
func (p *Phone) Post(path string, form url.Values, headers map[string]string) *http.Response {
	p.t.Helper()
	request, _ := http.NewRequest(http.MethodPost, p.Base+path, strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for k, v := range headers {
		request.Header.Set(k, v)
	}
	return p.Do(request)
}

// PostPictures posts a form with pictures in its field named field, as a
// page with pictures does.
func (p *Phone) PostPictures(path string, form url.Values, field string, pictures [][]byte) *http.Response {
	p.t.Helper()
	var b bytes.Buffer
	writer := multipart.NewWriter(&b)
	for k, values := range form {
		for _, v := range values {
			writer.WriteField(k, v)
		}
	}
	for i, picture := range pictures {
		part, _ := writer.CreateFormFile(field, "picture"+string(rune('a'+i)))
		part.Write(picture)
	}
	writer.Close()
	request, _ := http.NewRequest(http.MethodPost, p.Base+path, &b)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	return p.Do(request)
}

// Location is where a response sends the phone, which fails the test for a
// response that does not send it on.
func Location(t testing.TB, response *http.Response) *url.URL {
	t.Helper()
	if response.StatusCode != http.StatusSeeOther {
		t.Fatalf("answered %d, not sent on", response.StatusCode)
	}
	u, err := url.Parse(response.Header.Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	return u
}

// Tailscale answers the tailscale command as a PC named
// my-pc.example.ts.net, signed in as owner@example.com, with HTTPS
// certificates on unless NoHTTPS, and records what it is asked to serve.
type Tailscale struct {
	mu sync.Mutex
	// NoHTTPS has the PC's HTTPS certificates off in Tailscale.
	NoHTTPS bool
	// Serving is where Tailscale passes requests, by port ("443"), as the
	// serve command or the test set it.
	Serving map[string]string
	// Ran is each command run, with its arguments; Commands reads it while
	// the pages may run more.
	Ran [][]string
}

// Name and Login are the PC's Tailscale name and the account it is signed
// in as, as Tailscale answers them.
const (
	Name  = "my-pc.example.ts.net"
	Login = "owner@example.com"
)

// Serve has Tailscale pass the requests to port to target, as something
// else on the PC may have it do.
func (f *Tailscale) Serve(port, target string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Serving == nil {
		f.Serving = map[string]string{}
	}
	f.Serving[port] = target
}

// SetHTTPS turns the PC's HTTPS certificates on or off.
func (f *Tailscale) SetHTTPS(on bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.NoHTTPS = !on
}

// Commands are the commands run so far, each with its arguments.
func (f *Tailscale) Commands() [][]string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([][]string(nil), f.Ran...)
}

// Served is where Tailscale passes the requests to port, "" for nowhere.
func (f *Tailscale) Served(port string) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.Serving[port]
}

func (f *Tailscale) Run(_ context.Context, arguments ...string) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Ran = append(f.Ran, arguments)
	switch strings.Join(arguments, " ") {
	case "status --json":
		certs := `["` + Name + `"]`
		if f.NoHTTPS {
			certs = "[]"
		}
		return []byte(`{"BackendState":"Running","Self":{"DNSName":"` + Name + `.","UserID":7},` +
			`"User":{"7":{"LoginName":"` + Login + `"}},"CertDomains":` + certs + `}`), nil
	case "serve status --json":
		var web []string
		for port, target := range f.Serving {
			web = append(web, `"`+Name+`:`+port+`":{"Handlers":{"/":{"Proxy":"`+target+`"}}}`)
		}
		return []byte(`{"Web":{` + strings.Join(web, ",") + `}}`), nil
	}
	if len(arguments) >= 3 && arguments[0] == "serve" && arguments[1] == "--bg" {
		port := "443"
		if len(arguments) == 4 && strings.HasPrefix(arguments[2], "--https=") {
			port = strings.TrimPrefix(arguments[2], "--https=")
		} else if len(arguments) != 3 {
			return []byte("unknown"), context.Canceled
		}
		if f.Serving == nil {
			f.Serving = map[string]string{}
		}
		f.Serving[port] = arguments[len(arguments)-1]
		return nil, nil
	}
	return []byte("unknown"), context.Canceled
}

// HeadlessShell is the headless Chrome the pages are drawn and their script
// tried in: HEADLESS_SHELL, or Playwright's in ~/.cache/ms-playwright, as
// kvit-ui's mockups use. The test is skipped without one.
func HeadlessShell(t testing.TB) string {
	t.Helper()
	if shell := os.Getenv("HEADLESS_SHELL"); shell != "" {
		return shell
	}
	found, _ := filepath.Glob(filepath.Join(os.Getenv("HOME"), ".cache/ms-playwright/chromium_headless_shell-*/*/*headless*shell"))
	if len(found) == 0 {
		t.Skip("no headless Chrome")
	}
	return found[len(found)-1]
}

// headless is the command that runs shell, headless Chrome, with arguments.
// Chrome keeps the key of its cookies itself (--password-store): it would ask
// the desktop's keyring for one, and wait for as long as that is locked.
func headless(shell string, arguments ...string) *exec.Cmd {
	return exec.Command(shell, append([]string{"--headless", "--disable-gpu", "--no-sandbox", "--password-store=basic"}, arguments...)...)
}

// Browse opens address in headless Chrome, runs its scripts for five
// seconds of the page's own time, and answers the page as it stands then.
func Browse(t testing.TB, address string) string {
	t.Helper()
	out, err := headless(HeadlessShell(t), "--virtual-time-budget=5000", "--dump-dom", address).CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	return string(out)
}
