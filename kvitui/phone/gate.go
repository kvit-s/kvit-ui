package phone

// The gate every request passes before a page answers it. Tailscale on this
// PC passes the phone's requests on, naming the Tailscale account of the
// device that sent each; the gate refuses another account than the PC's, a
// form from another site, and anything but the pairing page and what adding
// the pages to the home screen needs from a phone without the cookie a
// paired phone was given.

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// slowPage is how long a page may take before the app's log says so, with
// how long it took: the phone shows nothing new while it waits.
const slowPage = 2 * time.Second

// openPaths are what a phone may ask for before it is paired: the pairing
// page, and what the phone needs to add the pages to its home screen.
var openPaths = map[string]bool{"/pair": true, "/manifest.webmanifest": true, "/icon.png": true,
	"/icon-512.png": true, "/theme.css": true, "/base.css": true, "/base.js": true, "/app.css": true,
	"/app.js": true, "/sw.js": true}

// phoneKey is the request's context key of the phone that asked.
type phoneKey struct{}

// PhoneOf is the paired phone a request came from, which the gate puts in
// every request it lets through to the app; nil for the pages a phone may
// ask for before it is paired.
func PhoneOf(r *http.Request) *Phone {
	phone, _ := r.Context().Value(phoneKey{}).(*Phone)
	return phone
}

// ServeHTTP lets a paired phone through to the pages, and the pairing page
// and what adds the pages to the home screen through to any device.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Requests Tailscale passes on name the account of the device that sent
	// them; one of an account other than this PC's is not the owner's.
	if login := r.Header.Get("Tailscale-User-Login"); login != "" {
		if want := s.tailscaleLogin(); want != "" && !strings.EqualFold(login, want) {
			http.Error(w, "This Tailscale account may not use these pages.", http.StatusForbidden)
			return
		}
	}
	w.Header().Set("X-Frame-Options", "DENY")
	// The service worker tells the app's answers by it from Tailscale's own
	// (static/sw.js).
	w.Header().Set("Kvit-Phone", "1")
	// same-origin keeps a page's address from other sites. no-referrer would
	// also make a browser send "Origin: null" with each form the pages post
	// (the Fetch standard's rule for a form), which sameOrigin must refuse.
	w.Header().Set("Referrer-Policy", "same-origin")
	if r.Method == http.MethodPost && !s.sameOrigin(r) {
		http.Error(w, "A form from another site is refused.", http.StatusForbidden)
		return
	}
	if !openPaths[r.URL.Path] {
		cookie, _ := r.Cookie(s.opts.Cookie)
		var phone *Phone
		if cookie != nil {
			phone = s.store.phoneWith(cookie.Value)
		}
		if phone == nil {
			if r.Method == http.MethodGet && !s.notPage(r.URL.Path) {
				http.Redirect(w, r, "/pair?next="+url.QueryEscape(r.URL.RequestURI()), http.StatusSeeOther)
				return
			}
			http.Error(w, "This phone is not paired.", http.StatusUnauthorized)
			return
		}
		r = r.WithContext(context.WithValue(r.Context(), phoneKey{}, phone))
	}
	began := time.Now()
	s.mux.ServeHTTP(w, r)
	// Live updates are held open by design.
	if took := time.Since(began); took >= slowPage && r.Header.Get("Accept") != "text/event-stream" {
		s.logf("%s %s took %.1f s", r.Method, r.URL.Path, took.Seconds())
	}
}

// notPage is whether path's answer is a part of a page, which a phone not
// paired is refused rather than sent to the pairing page for.
func (s *Server) notPage(path string) bool {
	for _, start := range s.opts.NotPages {
		if strings.HasPrefix(path, start) {
			return true
		}
	}
	return false
}

// sameOrigin is whether a form came from the pages themselves: its Origin
// names the pages' host as the phone reached it, which Tailscale passes on
// as the request's host, as the host it was forwarded for, or which is the
// PC's Tailscale name with the app's HTTPS port. A host is compared with its
// port, HTTPS's own left out, so the pages of another app on the same PC,
// at another port of the same name, are another site.
func (s *Server) sameOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" {
		return false
	}
	host := strings.TrimSuffix(u.Host, ":443")
	allowed := []string{r.Host, r.Header.Get("X-Forwarded-Host")}
	if name := s.tailscaleName(); name != "" {
		allowed = append(allowed, hostAt(name, s.opts.HTTPSPort))
	}
	for _, each := range allowed {
		if each != "" && strings.EqualFold(host, strings.TrimSuffix(each, ":443")) {
			return true
		}
	}
	return false
}
