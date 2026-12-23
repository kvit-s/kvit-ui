package phone

import (
	"context"
	"errors"
	"html/template"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/kvit-s/kvit-ui/kvitui/settings"
)

// Options are what an app gives the pages.
type Options struct {
	// Name is the app's name: under its icon on the phone's home screen, on
	// the pairing page, and the title of a notification that has none.
	Name string
	// Icon is the app's icon as a PNG, drawn on the phone's home screen on a
	// square of the light theme's window colour; nil draws the square alone.
	Icon []byte
	// File is the file the pairing is kept in (phone.json beside the app's
	// settings file).
	File string
	// Cookie is the name of the cookie a paired phone keeps its token in.
	// Two apps whose pages a phone reaches at the same name, on two ports,
	// need two names: a browser sends a host's cookies to every port of it.
	Cookie string
	// FirstPort and LastPort are the ports on 127.0.0.1 the pages may be
	// listened on: the first free one is chosen and then kept in File, so
	// the address Tailscale passes requests to stays the same. LastPort 0 is
	// FirstPort + 89.
	FirstPort, LastPort int
	// HTTPSPort is the port Tailscale takes the phone's requests on; 0 is
	// 443, HTTPS's own, and the pages' address then has no port in it. Two
	// apps serving pages from one PC need two ports.
	HTTPSPort int
	// Stylesheet and Script are the app's own, which every page asks for
	// after kvit-ui's (/app.css and /app.js); nil for none.
	Stylesheet, Script []byte
	// Said are the words a page says for each code a form sends the phone
	// back with (Back); "paired" is "Paired" unless the app says otherwise.
	Said map[string]string
	// PairHint is the line under the pairing page's code: where the PC shows
	// the code. "" says it is in the app's settings.
	PairHint string
	// NotPages are the starts of the app's paths whose answers are parts of
	// a page rather than pages, such as live updates, pictures and counts:
	// asked for by a phone not paired, they are refused rather than sent on
	// to the pairing page. "/notify/" is always one.
	NotPages []string
	// Away has the phone show a page that says the PC did not answer, with
	// Try again, where it would show the browser's own error or nothing: as
	// the app is opened from the home screen while the PC or Tailscale cannot
	// be reached. The page asks again by itself. Every page is then asked for
	// through the service worker, which the phone may have to start first.
	Away bool
	// Serving is called, on any goroutine, after the pages start or stop
	// being listened on, for an app that does something only while they are
	// (asking what waits, for notifications); nil for none.
	Serving func(on bool)
	// Changed is called, on any goroutine, as what Status says changes;
	// nil for none.
	Changed func()
	// Listen is the address listened on; "" is 127.0.0.1 and the port File
	// keeps. Tests give "127.0.0.1:0".
	Listen string
	// Tailscale runs the tailscale command (tailscale.go); nil runs the one
	// installed.
	Tailscale Tailscale
	// PushClient posts notifications; nil is a client of its own.
	PushClient *http.Client
	// Log writes a line of the app's detailed log; nil writes none.
	Log func(format string, args ...any)
	// Now is the time; nil is time.Now.
	Now func() time.Time
}

// Status is what the app's settings show of the pages.
type Status struct {
	On bool
	// Listening is the address the pages are listened on, "" while they are
	// not; Problem why not, while they are on.
	Listening, Problem string
	// Address is where the phone opens the pages, when Tailscale passes
	// requests to them; Tailscale is what is missing for that, "" when
	// nothing is (one of the Missing words).
	Address, Tailscale string
	// Code is the pairing code waiting, until Expires.
	Code    string
	Expires time.Time
	Phones  []Phone
}

// Server serves an app's pages to the owner's phone: kvit-ui's own (the
// pairing page, what adds the pages to the home screen, the stylesheets and
// the script, notifications) and the app's, behind the gate that lets in a
// paired phone alone (ServeHTTP). It serves nothing until it is turned on.
type Server struct {
	opts   Options
	store  *store
	mux    *http.ServeMux
	layout *template.Template
	pair   *template.Template
	fault  *template.Template
	assets map[string]asset
	icons  map[int][]byte
	worker []byte

	mu        sync.Mutex
	on        bool
	listener  net.Listener
	http      *http.Server
	problem   string
	tailscale tailscaleState
	// tailscaleBegun numbers the reads of Tailscale as they begin, and
	// tailscaleKept is the number of the one whose answer tailscale holds.
	tailscaleBegun, tailscaleKept uint64
	closed                        bool
}

// New is the pages' server for an app. It reads the pairing file, which may
// not be there yet, and refuses options without a name, a file, a cookie's
// name, or a port to listen on.
func New(opts Options) (*Server, error) {
	switch {
	case opts.Name == "":
		return nil, errors.New("phone: the app's name is missing")
	case opts.File == "":
		return nil, errors.New("phone: the pairing file is missing")
	case opts.Cookie == "":
		return nil, errors.New("phone: the cookie's name is missing")
	case opts.Listen == "" && opts.FirstPort <= 0:
		return nil, errors.New("phone: the first port to listen on is missing")
	}
	if opts.LastPort == 0 {
		opts.LastPort = opts.FirstPort + 89
	}
	if opts.HTTPSPort == 0 {
		opts.HTTPSPort = 443
	}
	if opts.Now == nil {
		opts.Now = time.Now
	}
	if opts.Log == nil {
		opts.Log = func(string, ...any) {}
	}
	if opts.Changed == nil {
		opts.Changed = func() {}
	}
	if opts.Serving == nil {
		opts.Serving = func(bool) {}
	}
	if opts.Tailscale == nil {
		opts.Tailscale = installedTailscale{}
	}
	if opts.PushClient == nil {
		opts.PushClient = &http.Client{Timeout: 30 * time.Second}
	}
	if opts.PairHint == "" {
		opts.PairHint = "Shown in the settings of " + opts.Name + " on the PC, under Phone"
	}
	said := map[string]string{"paired": "Paired"}
	for code, words := range opts.Said {
		said[code] = words
	}
	opts.Said = said
	opts.NotPages = append([]string{"/notify/"}, opts.NotPages...)
	st, err := openStore(opts.File, opts.FirstPort, opts.LastPort, opts.Now)
	if err != nil {
		return nil, err
	}
	s := &Server{opts: opts, store: st, mux: http.NewServeMux()}
	s.prepare()
	return s, nil
}

// Handle has the app's handler answer the requests pattern matches, as
// http.ServeMux's Handle does, behind the gate: only a paired phone reaches
// it, named by PhoneOf. The patterns kvit-ui answers itself are /pair,
// /manifest.webmanifest, /icon.png, /icon-512.png, /theme.css, /base.css,
// /base.js, /app.css, /app.js, /sw.js and /notify/.
func (s *Server) Handle(pattern string, handler http.Handler) { s.mux.Handle(pattern, handler) }

// HandleFunc is Handle with a function.
func (s *Server) HandleFunc(pattern string, handler func(http.ResponseWriter, *http.Request)) {
	s.mux.HandleFunc(pattern, handler)
}

// On reports whether the switch keyed key in store is on: a boolean, off
// when absent, since the pages open the owner's work to whatever reaches
// this PC's Tailscale address.
func On(store *settings.Store, key string) bool {
	if store == nil {
		return false
	}
	value, _ := store.Value(key)
	on, _ := value.(bool)
	return on
}

// Follow turns the pages on and off as the switch keyed key in store is.
func (s *Server) Follow(store *settings.Store, key string) {
	if store == nil {
		return
	}
	s.SetOn(On(store, key))
	store.OnValueChanged(func(changed string) {
		if changed == key {
			s.SetOn(On(store, key))
		}
	})
}

// SetOn starts or stops serving the pages. Turned on, the pages read
// Tailscale's state on a goroutine of their own.
func (s *Server) SetOn(on bool) {
	s.mu.Lock()
	if s.on == on || s.closed {
		s.mu.Unlock()
		return
	}
	s.on = on
	s.mu.Unlock()
	if on {
		if s.start() {
			s.opts.Serving(true)
		}
		go s.RefreshTailscale()
	} else if s.stop() {
		s.opts.Serving(false)
	}
	s.opts.Changed()
}

// start listens and serves, and answers whether it does.
func (s *Server) start() bool {
	address := s.opts.Listen
	if address == "" {
		port, err := s.store.listenPort()
		if err != nil {
			s.setProblem(err.Error())
			return false
		}
		address = "127.0.0.1:" + strconv.Itoa(port)
	}
	listener, err := net.Listen("tcp", address)
	if err != nil {
		s.setProblem("Port " + portOf(address) + " is in use")
		s.logf("cannot listen on %s: %v", address, err)
		return false
	}
	server := &http.Server{Handler: s, ReadHeaderTimeout: 15 * time.Second}
	s.mu.Lock()
	if !s.on || s.closed {
		s.mu.Unlock()
		listener.Close()
		return false
	}
	s.listener, s.http, s.problem = listener, server, ""
	s.mu.Unlock()
	s.logf("pages on %s", listener.Addr())
	go func() {
		if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			s.logf("serving ended: %v", err)
		}
	}()
	return true
}

// stop ends the serving, and answers whether the pages were served.
// Requests under way are cut short, since a held request, such as a page's
// live updates, would otherwise keep the pages up.
func (s *Server) stop() bool {
	s.mu.Lock()
	server := s.http
	s.listener, s.http, s.problem = nil, nil, ""
	s.mu.Unlock()
	if server == nil {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if server.Shutdown(ctx) != nil {
		server.Close()
	}
	s.logf("pages off")
	return true
}

// Close stops the pages for good, as the app quits.
func (s *Server) Close() {
	s.mu.Lock()
	s.closed = true
	s.mu.Unlock()
	if s.stop() {
		s.opts.Serving(false)
	}
}

func (s *Server) setProblem(problem string) {
	s.mu.Lock()
	s.problem = problem
	s.mu.Unlock()
}

// Addr is the address the pages are listened on, "" while they are not.
func (s *Server) Addr() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.listener == nil {
		return ""
	}
	return s.listener.Addr().String()
}

// Status is what the settings show.
func (s *Server) Status() Status {
	s.mu.Lock()
	st := Status{On: s.on, Problem: s.problem, Address: s.tailscale.address, Tailscale: s.tailscale.missing}
	if s.listener != nil {
		st.Listening = s.listener.Addr().String()
	}
	s.mu.Unlock()
	st.Code, st.Expires = s.store.waitingCode()
	st.Phones = s.store.list()
	return st
}

// NewCode is a pairing code for a phone, which the settings show: eight
// letters, good for CodeLifetime and once, in place of the one before.
func (s *Server) NewCode() (string, time.Time, error) {
	code, expires, err := s.store.newCode()
	s.opts.Changed()
	return code, expires, err
}

// Unpair forgets a phone, whose cookie then opens nothing.
func (s *Server) Unpair(id string) error {
	err := s.store.unpair(id)
	s.opts.Changed()
	return err
}

func portOf(address string) string {
	if _, port, err := net.SplitHostPort(address); err == nil {
		return port
	}
	return address
}

func (s *Server) logf(format string, args ...any) {
	s.opts.Log("phone: "+format, args...)
}
