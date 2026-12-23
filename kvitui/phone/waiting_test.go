package phone_test

// What still waits (phone.Waiting), as the phone is told of it: with a
// notification, at a tab's count and with a page.

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/kvit-s/kvit-ui/kvitui/phone"
	"github.com/kvit-s/kvit-ui/kvitui/phone/webpush"
)

// told is what a phone's service worker is sent.
type told struct {
	Tag, Key string
	At       int64
	Waiting  *struct {
		Count   int
		Waiting []string
		Badge   *int
		At      int64
	}
}

func payload(t *testing.T, srv *phone.Server, n phone.Notification) (told, string) {
	t.Helper()
	data := phone.PayloadOf(srv, n)
	if len(data) > webpush.MaxPlaintext {
		t.Fatalf("a notification of %d bytes does not fit", len(data))
	}
	var got told
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("%v: %s", err, data)
	}
	return got, string(data)
}

// A notification says what waits when the app does, each tag by the key the
// notification of that tag had; a list too long for a notification is left
// out, so that nothing is taken down for it.
func TestANotificationSaysWhatWaits(t *testing.T) {
	srv, _ := newServer(t, nil)
	plain, data := payload(t, srv, phone.Notification{Title: "Map layout", Body: "Asks", Tag: "c/1"})
	if plain.Waiting != nil || plain.Key == "" || strings.Contains(data, "waiting") {
		t.Errorf("without a list, the phone is sent %s", data)
	}
	other, _ := payload(t, srv, phone.Notification{Tag: "c/2"})
	got, data := payload(t, srv, phone.Notification{Tag: "c/1",
		Waiting: &phone.Waiting{Tags: []string{"c/2", "c/1"}, Count: 2}})
	if w := got.Waiting; w == nil || w.Count != 2 || w.Badge != nil || w.At == 0 || len(w.Waiting) != 2 ||
		w.Waiting[0] != other.Key || w.Waiting[1] != plain.Key || other.Key == plain.Key {
		t.Errorf("the phone is sent %s", data)
	}
	got, data = payload(t, srv, phone.Notification{Tag: "c/1", Waiting: &phone.Waiting{OnIcon: true}})
	if w := got.Waiting; w.Badge == nil || *w.Badge != 0 || w.Waiting == nil {
		t.Errorf("with nothing waiting, the phone is sent %s", data)
	}
	var many []string
	for n := range 400 {
		many = append(many, fmt.Sprintf("c/%d", n))
	}
	got, data = payload(t, srv, phone.Notification{Title: strings.Repeat("<", 200), Body: strings.Repeat("<", 600),
		Waiting: &phone.Waiting{Tags: many, Count: 400, OnIcon: true}})
	if w := got.Waiting; w == nil || w.Waiting != nil || w.Badge == nil || *w.Badge != 400 {
		t.Errorf("with too many waiting, the phone is sent %s", data)
	}
	got, _ = payload(t, srv, phone.Notification{Title: "Map layout", Waiting: &phone.Waiting{Tags: many[:200]}})
	if len(got.Waiting.Waiting) != 200 {
		t.Errorf("200 tags do not fit in a notification")
	}
}

// A tab's count answered with SendWaiting has the count every page reads.
func TestATabsCountSaysWhatWaits(t *testing.T) {
	w := httptest.NewRecorder()
	at := time.UnixMilli(1700000000000)
	phone.SendWaiting(w, phone.Waiting{Tags: []string{"c/1"}, Count: 1, OnIcon: true, At: at})
	if got := w.Body.String(); !strings.HasPrefix(got, `{"count":1,"waiting":["`) || !strings.HasSuffix(got, `"],"badge":1,"at":1700000000000}`) ||
		w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("Content-Type") != "application/json" {
		t.Errorf("answered %s with %v", got, w.Header())
	}
}

// phoneList is a script's stand-in for the phone's notifications, as Safari
// keeps them: one with the tag of another stands beside it. up answers the
// titles of those up, and icon the number on the app's icon.
const phoneList = `
const list = [];
window.icon = 'none';
const badge = {
  setAppBadge: async (n) => { window.icon = String(n); },
  clearAppBadge: async () => { window.icon = 'none'; },
};
const registration = {
  showNotification: async (title, options) => {
    const n = {title, tag: options.tag || '', data: options.data, close: () => list.splice(list.indexOf(n), 1)};
    list.push(n);
  },
  getNotifications: async () => [...list],
};
window.up = () => list.map((n) => n.title).join();
`

// The service worker takes down the notification a new one replaces, which
// Safari leaves up, and those of what no longer waits, and puts the number on
// the app's icon; without a list it leaves the others and the icon alone.
func TestANotificationTakesDownWhatIsSettled(t *testing.T) {
	t.Parallel()
	c := newPC(t, nil)
	page := pageWith(t, c.srv, `{{define "content"}}{{end}}`)
	c.srv.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		c.srv.Render(w, r, page, phone.Page{Title: "Waiting"})
	})
	tab := c.visit(t, "/", "")
	tab.Eval(`(async () => {` + phoneList + `
  const heard = {};
  const self = {registration, navigator: badge, location, clients: {claim: async () => {}},
    addEventListener: (what, f) => { heard[what] = f; }};
  new Function('self', 'caches', await (await fetch('/sw.js')).text())(self, {});
  window.push = async (data) => {
    let done;
    heard.push({data: {json: () => data}, waitUntil: (p) => { done = p; }});
    await done;
  };
})()`)
	push := func(n phone.Notification) {
		t.Helper()
		// Each is sent in a millisecond of its own.
		time.Sleep(2 * time.Millisecond)
		tab.Eval("window.push(" + string(phone.PayloadOf(c.srv, n)) + ")")
	}
	up := func(when, want, icon string) {
		t.Helper()
		if got := tab.Eval("up() + ' ' + icon"); got != want+" "+icon {
			t.Errorf("%s, what is up is %q, want %q", when, got, want+" "+icon)
		}
	}
	push(phone.Notification{Title: "One asks", Tag: "c/1"})
	push(phone.Notification{Title: "Two asks", Tag: "c/2"})
	push(phone.Notification{Title: "Untagged"})
	push(phone.Notification{Title: "One asks again", Tag: "c/1"})
	up("with no list", "Two asks,Untagged,One asks again", "none")

	early := phone.Waiting{Tags: []string{"c/3"}, Count: 1, OnIcon: true, At: time.Now()}
	push(phone.Notification{Title: "Three asks", Tag: "c/3", Waiting: &phone.Waiting{Tags: []string{"c/1", "c/3"}, Count: 2, OnIcon: true}})
	up("with two settled", "Untagged,One asks again,Three asks", "2")

	// A push held up on its way says what waited before the last was sent.
	push(phone.Notification{Title: "Four asks", Tag: "c/4", Waiting: &phone.Waiting{Tags: []string{"c/3", "c/4"}, Count: 2}})
	early.Tags = []string{"c/5"}
	push(phone.Notification{Title: "Five asks", Tag: "c/5", Waiting: &early})
	up("told late", "Untagged,Three asks,Four asks,Five asks", "1")

	push(phone.Notification{Title: "Done", Tag: "done", Waiting: &phone.Waiting{OnIcon: true}})
	up("with nothing waiting", "Untagged,Done", "none")
}

// A page takes down the notifications of what no longer waits as the count it
// asks for says so, or as it is drawn with it, and one sent since is left.
func TestAPageTakesDownWhatIsSettled(t *testing.T) {
	t.Parallel()
	c := newPC(t, nil)
	page := pageWith(t, c.srv, `{{define "content"}}{{end}}`)
	c.srv.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		c.srv.Render(w, r, page, phone.Page{Title: "Waiting", Waiting: &phone.Waiting{Tags: []string{"c/1", "c/2"}, Count: 2, OnIcon: true}})
	})
	c.srv.HandleFunc("GET /today", func(w http.ResponseWriter, r *http.Request) {
		c.srv.Render(w, r, page, phone.Page{Title: "Today", Tabs: []phone.Tab{
			{Label: "Waiting", Link: "/", Count: 2, CountFrom: "/count"}, {Label: "Today", Link: "/today", Current: true}}})
	})
	c.srv.HandleFunc("GET /count", func(w http.ResponseWriter, _ *http.Request) {
		phone.SendWaiting(w, phone.Waiting{Tags: []string{"c/2"}, Count: 1, OnIcon: true})
	})
	c.srv.HandleFunc("GET /plain", func(w http.ResponseWriter, r *http.Request) {
		c.srv.Render(w, r, page, phone.Page{Title: "Plain", Tabs: []phone.Tab{{Label: "Waiting", Link: "/", CountFrom: "/plaincount"}}})
	})
	c.srv.HandleFunc("GET /plaincount", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte(`{"count": 4}`)) })

	// The notifications up before the page is opened, and one of the next hour.
	before := phoneList + `Object.assign(Object.getPrototypeOf(navigator), badge);
Object.defineProperty(navigator, 'serviceWorker', {value: {addEventListener: () => {}, register: async () => registration, ready: Promise.resolve(registration)}});
`
	for n, title := range []string{"One", "Two", "Three"} {
		sent := phone.PayloadOf(c.srv, phone.Notification{Tag: fmt.Sprintf("c/%d", n+1)})
		before += fmt.Sprintf("{ const d = %s; registration.showNotification('%s', {tag: d.tag, data: {key: d.key, sent: d.at - 1000}}); }\n", sent, title)
	}
	before += `registration.showNotification('Sent since', {tag: 'c/9', data: {key: 'nine', sent: Date.now() + 3600000}});
registration.showNotification('Without a key', {tag: 'c/8', data: {url: '/'}});
`
	tab := c.visit(t, "/", before)
	tab.Until("up() + ' ' + icon", "One,Two,Sent since,Without a key 2")
	tab.Go(c.base + "/today")
	tab.Until("up() + ' ' + icon", "Two,Sent since,Without a key 1")
	tab.Until("document.querySelector('.tab-count').textContent", "(1)")
	tab.Go(c.base + "/plain")
	tab.Until("document.querySelector('.tab-count').textContent", "(4)")
	tab.Until("up() + ' ' + icon", "One,Two,Three,Sent since,Without a key none")
}
