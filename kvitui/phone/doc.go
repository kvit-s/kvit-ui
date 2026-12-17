// Package phone serves a Kvit app's pages to the owner's phone: the parts
// every app's phone pages share, around the pages the app draws itself.
// docs/phone-pages.md says how an app uses it.
//
// The pages are listened on at 127.0.0.1 alone, and Tailscale on the PC
// passes the phone's requests to them (`tailscale serve`) with a certificate
// the phone trusts. A phone is let in once it is paired with a code the
// app's settings show, and then holds a cookie. The pages are drawn in Go
// from html/template templates in kvit-ui's layout, with kvit-ui's
// stylesheet and script and the app's own after them, and no JavaScript
// build. Added to the home screen, they open full screen and receive
// notifications through the Web Push standard (package webpush).
//
// What the package holds: the pairing file and its codes; the gate in front
// of the pages (ServeHTTP), which lets a paired phone through and puts it in
// the request (PhoneOf); Tailscale's state and setting it up; the layout,
// the pairing page and the problem page (Render, Problem); the manifest,
// the home screen's icon and the service worker; the stylesheets and
// scripts under their content's digest; the two themes' colours; live
// updates (Events); pictures sent from the phone (PicturesOf); and
// notifications (Notify). How long the PC has had no input is
// platform.Idle. The package draws nothing with unison and needs no
// window.
//
// The server runs on the goroutines net/http gives each request; it touches
// no object of the app's interface, and tells the app through
// Options.Changed when what the settings show of it changes.
package phone
