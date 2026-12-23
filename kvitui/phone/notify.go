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
	"encoding/base64"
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
	// Waiting is what still waits as the notification is sent, its own tag
	// among it: the phone then takes down the notifications of the rest. nil
	// leaves them up.
	Waiting *Waiting
}

// Waiting is what waits for the owner, as an app says it with a notification
// (Notification.Waiting), at a tab's CountFrom address (SendWaiting) and with
// a page it draws (Page.Waiting). The phone takes down each notification of
// the app's whose tag is not in it, so one answered at the PC goes away with
// the next notification, or as any page is opened. An iPhone lets nothing
// be taken down without either.
type Waiting struct {
	// Tags are the tags (Notification.Tag) whose notifications may stay up.
	// A notification of something that does not wait, such as a finished
	// task, stays only while its tag is here as well.
	Tags []string
	// Count is how many wait: the tab's count.
	Count int
	// OnIcon puts Count on the app's icon on the home screen, and takes it off
	// for 0. The number stands until the phone is next told, so it is too high
	// after something is settled at the PC.
	OnIcon bool
	// At is when Tags were gathered, now when zero. A notification sent after
	// it is left up, since it may be of something that waits since.
	At time.Time
}

// waitingSent is Waiting as the pages' scripts read it (static/base.js and
// static/sw.js).
type waitingSent struct {
	Count int `json:"count"`
	// Waiting is the key of each tag, nil for a list left out.
	Waiting []string `json:"waiting,omitzero"`
	Badge   *int     `json:"badge,omitempty"`
	At      int64    `json:"at"`
}

func (w Waiting) sent() waitingSent {
	if w.At.IsZero() {
		w.At = time.Now()
	}
	sent := waitingSent{Count: w.Count, Waiting: make([]string, 0, len(w.Tags)), At: w.At.UnixMilli()}
	for _, tag := range w.Tags {
		sent.Waiting = append(sent.Waiting, tagKey(tag))
	}
	if w.OnIcon {
		sent.Badge = &w.Count
	}
	return sent
}

// MarshalJSON is w as the pages' scripts read it.
func (w Waiting) MarshalJSON() ([]byte, error) { return json.Marshal(w.sent()) }

// SendWaiting answers a request for a tab's count (Tab.CountFrom) with what
// waits.
func SendWaiting(w http.ResponseWriter, waiting Waiting) {
	data, _ := json.Marshal(waiting)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.Write(data)
}

// tagKey is a tag as it is sent in a list, short because a notification
// holds no more than 4 kB.
func tagKey(tag string) string {
	if tag == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(tag))
	return base64.RawURLEncoding.EncodeToString(sum[:9])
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
// of, and the first page for a link it has none of. A list of what waits
// that does not fit in a notification is left out, and the count stays.
func (s *Server) payloadOf(n Notification) []byte {
	if n.Title == "" {
		n.Title = s.opts.Name
	}
	if n.Link == "" {
		n.Link = "/"
	}
	message := struct {
		Title   string       `json:"title"`
		Body    string       `json:"body"`
		URL     string       `json:"url"`
		Tag     string       `json:"tag,omitempty"`
		Key     string       `json:"key,omitempty"`
		At      int64        `json:"at"`
		Waiting *waitingSent `json:"waiting,omitempty"`
	}{cut(n.Title, titleMost), cut(n.Body, bodyMost), n.Link, n.Tag, tagKey(n.Tag), time.Now().UnixMilli(), nil}
	if n.Waiting != nil {
		sent := n.Waiting.sent()
		message.Waiting = &sent
	}
	payload, _ := json.Marshal(message)
	if len(payload) > webpush.MaxPlaintext && message.Waiting != nil {
		message.Waiting.Waiting = nil
		payload, _ = json.Marshal(message)
	}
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
