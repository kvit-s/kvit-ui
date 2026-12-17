package phone_test

// The pages' script (static/base.js), tried in headless Chrome over pages
// written for each test. A test is skipped where there is no headless
// Chrome (phonetest.HeadlessShell).

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui/phone/phonetest"
)

// browse opens "/" of a server answering handle, with kvit-ui's script at
// /base.js, in headless Chrome, and answers the page as it stands at the end.
func browse(t *testing.T, handle func(w http.ResponseWriter, r *http.Request)) string {
	t.Helper()
	phonetest.HeadlessShell(t)
	srv, _ := newServer(t, nil)
	_, script := phonetest.Open(t, srv, cookie).Get("/base.js")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/base.js" {
			w.Header().Set("Content-Type", "text/javascript")
			io.WriteString(w, script)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		handle(w, r)
	}))
	defer server.Close()
	return phonetest.Browse(t, server.URL+"/")
}

// keptNotification is a script giving the page a cache storage of its own
// that holds what the service worker keeps for a pressed notification, made
// age milliseconds ago. The headless browser writes to its cache storage
// only in real time, which a test drawn in virtual time does not wait for.
func keptNotification(url, age string) string {
	return `<script>
const kept = new Map([['/opened-from-notification', JSON.stringify({url: '` + url + `', at: Date.now() - ` + age + `})]]);
const cache = {
  match: async (key) => kept.has(key) ? new Response(kept.get(key)) : undefined,
  delete: async (key) => kept.delete(key),
};
Object.defineProperty(window, 'caches', {configurable: true, value: {open: async () => cache}});
</script>`
}

// A page that opens after a notification was pressed goes to the page the
// service worker kept for it, once, and forgets it.
func TestAPageGoesWhereAPressedNotificationSaid(t *testing.T) {
	opened := make(chan string, 4)
	page := browse(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/c/q" {
			opened <- r.URL.Path
			io.WriteString(w, `<!doctype html><html><body><p id="here">the conversation</p></body></html>`)
			return
		}
		io.WriteString(w, `<!doctype html><html><body><p>what waits</p><p class="changed" hidden>x</p>`+
			keptNotification("/c/q", "0")+`<script src="/base.js"></script></body></html>`)
	})
	if !strings.Contains(page, `id="here"`) {
		t.Fatalf("the page stayed:\n%s", page)
	}
	if n := len(opened); n != 1 {
		t.Fatalf("the conversation was opened %d times", n)
	}
}

// A notification kept longer than a minute ago is not followed: the app
// opened later than that was opened for something else.
func TestAnOldPressedNotificationIsNotFollowed(t *testing.T) {
	page := browse(t, func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `<!doctype html><html><body><p id="stayed">what waits</p><p class="changed" hidden>x</p>`+
			keptNotification("/c/q", "120000")+`<script src="/base.js"></script></body></html>`)
	})
	if !strings.Contains(page, `id="stayed"`) {
		t.Fatalf("the page left:\n%s", page)
	}
}

// A press may stand outside the form it sends, naming it: pressed, that form
// is sent, with the press saying what is happening.
func TestAPressOutsideItsFormSendsIt(t *testing.T) {
	sent := make(chan string, 1)
	page := browse(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			r.ParseForm()
			sent <- r.URL.Path + " " + r.PostForm.Encode()
			io.WriteString(w, "<!doctype html><body>sent</body>")
			return
		}
		io.WriteString(w, `<!doctype html><html><body><form method="post" action="/answer">
		  <label><input type="radio" name="q0" value="Stop here">Stop here</label>
		  <button type="submit" form="other" name="how" value="now" data-busy="Pushing…"><strong>Stop and push</strong></button>
		  <button type="submit">Answer</button>
		</form>
		<form id="other" method="post" action="/stop-and-push" hidden><input type="hidden" name="id" value="p1"></form>
		<p class="changed" hidden>x</p><script src="/base.js"></script>
		<script>addEventListener('load', () => document.querySelector('[form=other]').click())</script></body></html>`)
	})
	select {
	case got := <-sent:
		if got != "/stop-and-push how=now&id=p1" {
			t.Fatalf("sent %s", got)
		}
	default:
		t.Fatalf("nothing was sent: %s", page)
	}
}

// Live updates put each part in place of its element's contents, keep open
// what was open in it, tell the app's script it was drawn, and keep what the
// next connection asks with; a change with something typed says so rather
// than asking for the page again.
func TestLiveUpdatesDrawPartsAgain(t *testing.T) {
	page := browse(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/live" {
			w.Header().Set("Content-Type", "text/event-stream")
			io.WriteString(w, "retry: 60000\n\nevent: parts\ndata: {\"parts\":{\"reply\":\"<p>Second</p>"+
				"<details data-key=\\\"steps\\\"><summary>Steps</summary>3 steps</details>\"},\"query\":{\"progress\":\"2\"}}\n\n"+
				"event: changed\ndata: {}\n\n")
			return
		}
		io.WriteString(w, `<!doctype html><html><body data-live="/live?progress=1">
		<div id="reply"><p>First</p><details data-key="steps" open><summary>Steps</summary>2 steps</details></div>
		<textarea>typed</textarea>
		<p class="changed" role="status" hidden>Changed · <a href="">Reload</a></p>
		<script src="/base.js"></script>
		<script>document.addEventListener('kvit:drawn', (e) => { e.target.dataset.drawn = 'yes'; });</script>
		</body></html>`)
	})
	for _, want := range []string{"<p>Second</p>", `<details data-key="steps" open="">`, `data-drawn="yes"`,
		`data-live="/live?progress=2"`, `<p class="changed" role="status">`} {
		if !strings.Contains(page, want) {
			t.Errorf("the page has no %s:\n%s", want, page)
		}
	}
}

// A tab's count is asked for again after the page is drawn, except on the
// tab's own page.
func TestATabsCountIsAskedForAgain(t *testing.T) {
	page := browse(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/count":
			io.WriteString(w, `{"count": 5}`)
		case "/own":
			io.WriteString(w, `{"count": 9}`)
		default:
			io.WriteString(w, `<!doctype html><html><body><nav class="tabs">
			<a href="/w">Waiting<span class="tab-count" id="other" data-count-from="/count">(3)</span></a>
			<a href="/" aria-current="page">Today<span class="tab-count" id="own" data-count-from="/own"></span></a>
			</nav><script src="/base.js"></script></body></html>`)
		}
	})
	if !strings.Contains(page, `id="other" data-count-from="/count">(5)</span>`) ||
		!strings.Contains(page, `id="own" data-count-from="/own"></span>`) {
		t.Fatalf("the tabs are:\n%s", page)
	}
}

// What is typed in a form is kept until the page that answers it names the
// draft to forget.
func TestWhatIsTypedIsKeptUntilItIsSent(t *testing.T) {
	page := browse(t, func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `<!doctype html><html><body>
		<script>localStorage.setItem('draft:message:text', 'kept words'); localStorage.setItem('draft:sent:text', 'gone');</script>
		<form method="post" action="/m" data-draft="message"><textarea id="kept" data-draft-field="text"></textarea></form>
		<form method="post" action="/s" data-draft="sent"><textarea id="cleared" data-draft-field="text"></textarea></form>
		<script>document.body.dataset.clearDraft = 'sent';</script>
		<script src="/base.js"></script>
		<script>for (const id of ['kept', 'cleared']) document.getElementById(id).dataset.value = document.getElementById(id).value;
		document.body.dataset.left = localStorage.getItem('draft:sent:text') === null ? 'none' : 'some';</script>
		</body></html>`)
	})
	for _, want := range []string{`id="kept" data-draft-field="text" data-value="kept words"`,
		`id="cleared" data-draft-field="text" data-value=""`, `data-left="none"`} {
		if !strings.Contains(page, want) {
			t.Fatalf("the page has no %s:\n%s", want, page)
		}
	}
}
