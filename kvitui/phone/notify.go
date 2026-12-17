package phone

// Notifications on the phone, with the Web Push standard (webpush): when
// the owner presses Allow notifications on a page, the phone's browser
// gives an address at its push service (Apple's, on an iPhone) and a key;
// the page sends them here (POST /notify/subscribe) and they are kept with
// the phone in the pairing file. A notification is encrypted for that key,
// signed with the pages' own key pair, and posted to that address, which
// needs no account with Apple. What is worth a notification, and when, is
// the app's to decide; platform.Idle says how long the PC has had no input,
// for an app that holds them while the owner is at the desk.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/kvit-s/kvit-ui/kvitui/phone/webpush"
)

// pushLife is how long the push service keeps a notification for a phone
// that is off; pushWait how long a push service may take to answer.
const (
	pushLife = 12 * time.Hour
	pushWait = 30 * time.Second
)

// The longest title and body a notification is sent with, in bytes: a
// phone shows less, and the encrypted message must stay under 4 kB.
const (
	titleMost = 120
	bodyMost  = 400
)

// Notification is one notification on the phone.
type Notification struct {
	// Title is its first line, the app's name when "".
	Title string
	// Body is what it says under the title, lines apart with "\n".
	Body string
	// Link is the page the phone opens when the notification is pressed,
	// "/" when "".
	Link string
	// Tag names it on the phone: a newer one with the same tag replaces it,
	// and a page naming the tag takes it down (data-seen-tag, and
	// Page.Listing); "" for none.
	Tag string
}

// Notifies is whether any paired phone allowed notifications.
func (s *Server) Notifies() bool { return len(s.store.subscribed()) > 0 }

// Notify sends n to every paired phone that allowed notifications, and
// answers how many push services took it. A phone whose subscription the
// push service says has ended is forgotten as one that allows them. It
// waits for the network, so a caller on the interface's thread runs it on
// a goroutine of its own.
func (s *Server) Notify(n Notification) int {
	phones := s.store.subscribed()
	if len(phones) == 0 {
		return 0
	}
	vapid, err := s.store.keys()
	if err != nil {
		s.logf("notification keys: %v", err)
		return 0
	}
	message := webpush.Message{Payload: s.payloadOf(n), TTL: pushLife, Urgency: "normal"}
	if n.Tag != "" {
		// A newer notification of the same thing replaces one the push
		// service still holds for a phone that is off.
		sum := sha256.Sum256([]byte(n.Tag))
		message.Topic = hex.EncodeToString(sum[:16])
	}
	told := 0
	for _, phone := range phones {
		ctx, cancel := context.WithTimeout(context.Background(), pushWait)
		status, body, err := webpush.Send(ctx, s.opts.PushClient, vapid, s.subject(phone), *phone.subscription, message)
		cancel()
		switch {
		case err != nil:
			s.logf("notification to %s: %v", phone.name, err)
		case webpush.Gone(status):
			s.logf("notification to %s: the subscription has ended (%d)", phone.name, status)
			s.store.forgetSubscription(phone.id, phone.subscription.Endpoint)
			s.opts.Changed()
		case status >= 300:
			s.logf("notification to %s: the push service answered %d %s", phone.name, status, strings.TrimSpace(body))
		default:
			told++
		}
	}
	return told
}

// payloadOf is what the service worker is sent for n (static/sw.js): its
// words cut to what a phone shows, the app's name for a title it has none
// of, and the first page for a link it has none of.
func (s *Server) payloadOf(n Notification) []byte {
	if n.Title == "" {
		n.Title = s.opts.Name
	}
	if n.Link == "" {
		n.Link = "/"
	}
	payload, _ := json.Marshal(struct {
		Title string `json:"title"`
		Body  string `json:"body"`
		URL   string `json:"url"`
		Tag   string `json:"tag,omitempty"`
	}{cut(n.Title, titleMost), cut(n.Body, bodyMost), n.Link, n.Tag})
	return payload
}

// subject is the address a notification is signed as coming from: the
// pages' own, as the phone reached them.
func (s *Server) subject(phone phoneRecord) string {
	if strings.HasPrefix(phone.origin, "https://") {
		return phone.origin
	}
	if name := s.tailscaleName(); name != "" {
		return s.addressAt(name)
	}
	return "https://phone-pages.invalid"
}

// cut is words cut to at most n bytes, at a character's end.
func cut(words string, n int) string {
	if len(words) <= n {
		return words
	}
	for n > 0 && !utf8.RuneStart(words[n]) {
		n--
	}
	return words[:n] + "…"
}

// notifyKey answers the key the phone's browser subscribes with, and
// whether this phone has subscribed.
func (s *Server) notifyKey(w http.ResponseWriter, r *http.Request) {
	vapid, err := s.store.keys()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	phone := PhoneOf(r)
	data, _ := json.Marshal(struct {
		Key        string `json:"key"`
		Subscribed bool   `json:"subscribed"`
	}{vapid.Public, phone != nil && phone.Notifies})
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.Write(data)
}

// subscribe keeps the subscription the phone's browser gave, or forgets it
// for a body naming none.
func (s *Server) subscribe(w http.ResponseWriter, r *http.Request) {
	phone := PhoneOf(r)
	var body struct {
		Subscription *webpush.Subscription `json:"subscription"`
	}
	data, _ := io.ReadAll(io.LimitReader(r.Body, 64<<10))
	if phone == nil || json.Unmarshal(data, &body) != nil {
		http.Error(w, "Not a subscription", http.StatusBadRequest)
		return
	}
	if sub := body.Subscription; sub != nil {
		if u, err := url.Parse(sub.Endpoint); err != nil || u.Scheme != "https" || sub.Keys.P256dh == "" ||
			sub.Keys.Auth == "" {
			http.Error(w, "Not a subscription", http.StatusBadRequest)
			return
		}
	}
	origin := r.Header.Get("Origin")
	if name := s.tailscaleName(); origin == "" && name != "" {
		origin = s.addressAt(name)
	}
	if err := s.store.subscribe(phone.ID, body.Subscription, origin); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	s.logf("notifications for %s: %v", phone.Name, body.Subscription != nil)
	s.opts.Changed()
	w.WriteHeader(http.StatusNoContent)
}
