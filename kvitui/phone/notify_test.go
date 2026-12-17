package phone_test

import (
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui/phone"
	"github.com/kvit-s/kvit-ui/kvitui/phone/phonetest"
	"github.com/kvit-s/kvit-ui/kvitui/phone/webpush"
)

func testSubscription(t *testing.T, endpoint string) webpush.Subscription {
	t.Helper()
	key, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	auth := make([]byte, 16)
	rand.Read(auth)
	sub := webpush.Subscription{Endpoint: endpoint}
	sub.Keys.P256dh = base64.RawURLEncoding.EncodeToString(key.PublicKey().Bytes())
	sub.Keys.Auth = base64.RawURLEncoding.EncodeToString(auth)
	return sub
}

// subscribe allows notifications on the phone, as its browser does once the
// owner presses Allow notifications.
func subscribe(t *testing.T, p *phonetest.Phone, sub *webpush.Subscription) *http.Response {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"subscription": sub})
	request, _ := http.NewRequest(http.MethodPost, p.Base+"/notify/subscribe", strings.NewReader(string(body)))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Origin", p.Base)
	return p.Do(request)
}

// A notification reaches each phone that allowed notifications, encrypted
// and signed; a phone whose subscription has ended is forgotten as one that
// allows them.
func TestANotificationReachesThePhonesThatAllowedThem(t *testing.T) {
	var mu sync.Mutex
	var pushed []http.Header
	status := http.StatusCreated
	push := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		pushed = append(pushed, r.Header.Clone())
		w.WriteHeader(status)
	}))
	defer push.Close()
	changed := 0
	srv, _ := newServer(t, func(o *phone.Options) {
		o.PushClient = push.Client()
		o.Changed = func() { mu.Lock(); changed++; mu.Unlock() }
	})
	p := phonetest.Open(t, srv, cookie)
	p.Pair()
	if srv.Notifies() || srv.Notify(phone.Notification{Title: "Nobody"}) != 0 {
		t.Fatal("a phone that did not allow notifications was told")
	}

	_, key := p.Get("/notify/key")
	var answer struct {
		Key        string
		Subscribed bool
	}
	if json.Unmarshal([]byte(key), &answer) != nil || len(answer.Key) < 80 || answer.Subscribed {
		t.Fatalf("the key the phone subscribes with is %s", key)
	}
	if r := subscribe(t, p, &webpush.Subscription{Endpoint: "http://in-the-clear.example/"}); r.StatusCode != http.StatusBadRequest {
		t.Fatalf("a subscription in the clear answered %d", r.StatusCode)
	}
	sub := testSubscription(t, push.URL+"/push/1")
	if r := subscribe(t, p, &sub); r.StatusCode != http.StatusNoContent {
		t.Fatalf("the subscription answered %d", r.StatusCode)
	}
	if !srv.Notifies() || !srv.Status().Phones[0].Notifies {
		t.Fatal("the phone does not allow notifications")
	}
	_, key = p.Get("/notify/key")
	if json.Unmarshal([]byte(key), &answer) != nil || !answer.Subscribed {
		t.Fatalf("the phone is not told it subscribed: %s", key)
	}

	if told := srv.Notify(phone.Notification{Title: "Phone pages", Body: "Asks a question", Link: "/c/x", Tag: "c/x"}); told != 1 {
		t.Fatalf("%d phones were told", told)
	}
	header := pushed[0]
	if header.Get("Content-Encoding") != "aes128gcm" || !strings.HasPrefix(header.Get("Authorization"), "vapid t=") ||
		len(header.Get("Topic")) != 32 || header.Get("Urgency") != "normal" || header.Get("TTL") != "43200" {
		t.Fatalf("the notification was sent with %v", header)
	}

	mu.Lock()
	status, changed = http.StatusGone, 0
	mu.Unlock()
	if told := srv.Notify(phone.Notification{Body: "Again"}); told != 0 {
		t.Fatalf("an ended subscription was told: %d", told)
	}
	if srv.Notifies() || srv.Status().Phones[0].Notifies || changed == 0 {
		t.Fatal("an ended subscription was not forgotten, or the settings not told")
	}
	// The subscription is forgotten with a body naming none, as well.
	subscribe(t, p, &sub)
	subscribe(t, p, nil)
	if srv.Notifies() {
		t.Fatal("a subscription was kept after the phone forgot it")
	}
}

// The page with Allow notifications says whether this phone has subscribed,
// so that a phone that allowed them and is not known as subscribed
// subscribes again.
func TestAllowNotificationsSaysWhetherThePhoneSubscribed(t *testing.T) {
	srv, _ := newServer(t, nil)
	page := pageWith(t, srv, `{{define "content"}}{{template "allow-notifications" .}}{{end}}`)
	srv.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		srv.Render(w, r, page, phone.Page{Title: "Waiting"})
	})
	p := phonetest.Open(t, srv, cookie)
	p.Pair()
	if _, drawn := p.Get("/"); !strings.Contains(drawn, `data-subscribed="false"`) || !strings.Contains(drawn, "Allow notifications") {
		t.Fatalf("the page is\n%s", drawn)
	}
	sub := testSubscription(t, "https://push.example/1")
	subscribe(t, p, &sub)
	if _, drawn := p.Get("/"); !strings.Contains(drawn, `data-subscribed="true"`) {
		t.Fatalf("the page is\n%s", drawn)
	}
}
