package phone_test

// What a page keeps through a reload, a lost reply and a PC that does not
// answer, tried in headless Chrome in real time (phonetest.Visit) over pages
// of a server the test can have fail.

import (
	"cmp"
	"fmt"
	"html/template"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kvit-s/kvit-ui/kvitui/phone"
	"github.com/kvit-s/kvit-ui/kvitui/phone/phonetest"
)

// soon has the pages' timers run fifty times as fast, so that a test waits a
// tenth of a second for what a page does after five.
const soon = `for (const name of ['setTimeout', 'setInterval']) {
  const real = window[name];
  window[name] = (f, ms, ...rest) => real(f, ms >= 1000 ? ms / 50 : ms, ...rest);
}
`

// pc is the PC a phone reaches: an app's pages behind something that can
// fail, as Tailscale does while the app starts again.
type pc struct {
	srv    *phone.Server
	base   string
	cookie *http.Cookie
	mu     sync.Mutex
	// answer answers in place of the pages, nil to let them answer.
	answer http.HandlerFunc
	// got are the forms the app was sent, as "id: words", one sent again as
	// itself once.
	got []string
	// posts are how many times the app was sent a form.
	posts int
}

func newPC(t *testing.T, change func(*phone.Options)) *pc {
	t.Helper()
	phonetest.HeadlessShell(t)
	c := &pc{}
	c.srv, _ = newServer(t, func(o *phone.Options) {
		o.Said = map[string]string{"sent": "Sent", "started": "Started"}
		if change != nil {
			change(o)
		}
	})
	paired := phonetest.Open(t, c.srv, cookie)
	paired.Pair()
	c.cookie = paired.Cookie
	front := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.mu.Lock()
		answer := c.answer
		c.mu.Unlock()
		if answer != nil {
			answer(w, r)
			return
		}
		c.srv.ServeHTTP(w, r)
	}))
	t.Cleanup(front.Close)
	c.base = front.URL
	return c
}

func (c *pc) answers(with http.HandlerFunc) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.answer = with
}

func (c *pc) took(r *http.Request) {
	r.ParseMultipartForm(phone.FormLimit)
	c.mu.Lock()
	defer c.mu.Unlock()
	c.posts++
	// Chrome sends a form again itself where a connection it had used before
	// is dropped.
	if got := r.FormValue("id") + ": " + r.FormValue("text"); !slices.Contains(c.got, got) {
		c.got = append(c.got, got)
	}
}

func (c *pc) forms() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.Clone(c.got)
}

func (c *pc) visit(t *testing.T, path, before string) *phonetest.Tab {
	t.Helper()
	return phonetest.Visit(t, c.base+path, before, c.cookie)
}

// badGateway is what Tailscale answers while the app is not running.
func badGateway(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusBadGateway) }

// dropped has the pages take a request and the phone lose the answer.
func (c *pc) dropped(w http.ResponseWriter, r *http.Request) {
	c.srv.ServeHTTP(httptest.NewRecorder(), r)
	connection, _, err := w.(http.Hijacker).Hijack()
	if err == nil {
		connection.Close()
	}
}

// talk is a conversation's page: a long reply, the question asked under it,
// if any, and the message box.
type talk struct {
	ID, Question string
	Options      []string
	Reply        template.HTML
}

const talkPage = `{{define "content"}}{{with .Data}}
<article class="turn reply"><div class="md" id="reply">{{.Reply}}</div></article>
{{- if .Question}}
<form class="compose" method="post" action="/c/1/answer" data-question="{{.Question}}" data-draft="answer">
  <input type="hidden" name="id" value="{{.ID}}" data-form-id>
  <fieldset><legend>Which map?</legend>
  {{- range .Options}}
  <label class="option"><input type="radio" name="pick" value="{{.}}"><span>{{.}}</span></label>
  {{- end}}
  <label class="option"><input type="checkbox" name="more" value="legend" checked><span>Legend</span></label>
  <select name="size" aria-label="Size"><option>Small</option><option>Large</option></select>
  <textarea name="text" rows="2" aria-label="Answer" data-draft-field="text"></textarea></fieldset>
  <button type="submit">Answer</button>
</form>
{{- end}}
<form class="compose" method="post" action="/c/1/message" data-message="1" data-draft="message">
  <input type="hidden" name="id" value="{{.ID}}" data-form-id>
  <textarea name="text" rows="3" aria-label="Message" data-draft-field="text"></textarea>
  <label class="pictures"><span>Add pictures</span><input type="file" name="pictures" multiple></label>
  <button type="submit" data-busy="Sending…">Send</button>
</form>
{{end}}{{end}}`

// conversation adds the page /c/1 to the PC, drawn from what now answers,
// whose message box is answered by message, nil for a page saying it is sent.
func (c *pc) conversation(t *testing.T, now func() talk, page phone.Page, message http.HandlerFunc) {
	t.Helper()
	drawn := pageWith(t, c.srv, talkPage)
	c.srv.HandleFunc("GET /c/1", func(w http.ResponseWriter, r *http.Request) {
		p := page
		p.Title = "Map layout"
		if r.URL.Query().Get("said") != "" {
			p.ClearDraft = cmp.Or(r.URL.Query().Get("draft"), "message")
		}
		data := now()
		data.ID = phone.FormID()
		p.Data = data
		c.srv.Render(w, r, drawn, p)
	})
	if message == nil {
		message = func(w http.ResponseWriter, r *http.Request) {
			c.took(r)
			phone.Back(w, r, "/c/1", "sent", "")
		}
	}
	c.srv.HandleFunc("POST /c/1/message", message)
	c.srv.HandleFunc("POST /c/1/answer", func(w http.ResponseWriter, r *http.Request) {
		c.took(r)
		phone.Back(w, r, "/c/1", "sent", "")
	})
}

const (
	messageForm = `form[data-message]`
	messageBox  = `form[data-message] textarea`
	messageSend = `form[data-message] button[type=submit]`
	inTheBox    = `document.querySelector('form[data-message] textarea').value`
	notice      = `(document.querySelector('body > .notice') || {textContent: ''}).textContent`
	// foot is the line at the foot of the page, "" while it is hidden.
	foot = `(() => { const l = document.querySelector('.changed'); return l.hidden ? '' : l.innerText; })()`
	// addPicture chooses a picture for the message, as the phone's chooser does.
	addPicture = `(async () => {
  const canvas = Object.assign(document.createElement('canvas'), {width: 8, height: 8});
  const png = await new Promise((resolve) => canvas.toBlob(resolve));
  const chosen = new DataTransfer();
  chosen.items.add(new File([png], 'photo.png', {type: 'image/png'}));
  const field = document.querySelector('input[type=file]');
  field.files = chosen.files;
  field.dispatchEvent(new Event('change', {bubbles: true}));
})()`
	picturesChosen = `document.querySelectorAll('.chosen-picture').length`
)

// A message typed after the last one was sent stays through a reload: what
// the last form did is taken out of the page's address once it is shown.
// Reloaded at "?said=sent", the page forgot the draft again.
func TestAReloadKeepsTheMessageTypedAfterTheLast(t *testing.T) {
	t.Parallel()
	c := newPC(t, nil)
	c.conversation(t, func() talk { return talk{} }, phone.Page{}, nil)
	tab := c.visit(t, "/c/1?turns=2%20to%205", "")
	tab.Type(messageBox, "the first")
	tab.Leaves(func() { tab.Press(messageSend) })
	tab.Until(notice, "Sent")
	tab.Until("location.pathname + location.search", "/c/1")
	tab.Until(inTheBox, "")
	tab.Type(messageBox, "the next, dictated meanwhile")
	tab.Reload()
	tab.Until(inTheBox, "the next, dictated meanwhile")
	tab.Until(notice, "")

	// The rest of the address stays as it was, and the app's script can
	// still ask what was in it.
	tab.Go(c.base + "/c/1?turns=2%20to%205&said=sent&words=Sent+twice&draft=message&reply=7#end")
	tab.Until("location.search + location.hash", "?turns=2%20to%205&reply=7#end")
	tab.Until(notice, "Sent twice")
	tab.Until("kvitPhone.query.get('draft')", "message")
	// A page whose address names nothing of a form keeps words of its own.
	tab.Go(c.base + "/c/1?words=map&draft=2")
	tab.Until("location.search", "?words=map&draft=2")
}

// A page that names the draft to forget by itself, whatever its address,
// forgets it as it is opened and not as it is loaded again.
func TestADraftIsForgottenOnce(t *testing.T) {
	t.Parallel()
	c := newPC(t, nil)
	c.conversation(t, func() talk { return talk{} }, phone.Page{ClearDraft: "message"}, nil)
	tab := c.visit(t, "/c/1", "")
	tab.Type(messageBox, "the next")
	tab.Reload()
	tab.Until(inTheBox, "the next")
	tab.Go(c.base + "/c/1?again")
	tab.Until(inTheBox, "")
}

// What is typed on while a message is being sent is not forgotten with it.
// The page types it itself and then has the message answered, since Chrome
// may answer no script of the test's while a form is on its way.
func TestWordsTypedWhileSendingAreKept(t *testing.T) {
	t.Parallel()
	c := newPC(t, nil)
	typed := make(chan struct{})
	letGo := sync.OnceFunc(func() { close(typed) })
	t.Cleanup(letGo)
	c.srv.HandleFunc("GET /typed", func(http.ResponseWriter, *http.Request) { letGo() })
	c.conversation(t, func() talk { return talk{} }, phone.Page{}, func(w http.ResponseWriter, r *http.Request) {
		c.took(r)
		<-typed
		phone.Back(w, r, "/c/1", "sent", "")
	})
	tab := c.visit(t, "/c/1", "")
	tab.Type(messageBox, "the first")
	tab.Leaves(func() {
		tab.Eval(`void setTimeout(() => {
  const send = document.querySelector('` + messageSend + `');
  const box = document.querySelector('` + messageBox + `');
  send.click();
  setTimeout(() => {
    sessionStorage.setItem('while-sending', send.textContent);
    box.value += ', and more';
    box.dispatchEvent(new Event('input', {bubbles: true}));
    fetch('/typed');
  }, 50);
})`)
	})
	tab.Until("sessionStorage.getItem('while-sending')", "Sending…")
	tab.Until(notice, "Sent")
	tab.Until(inTheBox, "the first, and more")
	if got := c.forms(); len(got) != 1 || !strings.HasSuffix(got[0], ": the first") {
		t.Errorf("the app was sent %q", got)
	}
}

// Drawn again for a question after a message was sent, the page goes to the
// question, and no longer says the message was sent.
func TestThePageGoesToAQuestionAskedAfterAMessage(t *testing.T) {
	t.Parallel()
	c := newPC(t, nil)
	var mu sync.Mutex
	now := talk{Reply: template.HTML(strings.Repeat("<p>A paragraph of the reply.</p>", 60))}
	c.conversation(t, func() talk { mu.Lock(); defer mu.Unlock(); return now }, phone.Page{}, nil)
	tab := c.visit(t, "/c/1", "")
	tab.Type(messageBox, "the first")
	tab.Leaves(func() { tab.Press(messageSend) })
	tab.Until("window.scrollY", "0")
	mu.Lock()
	now.Question, now.Options = "q1", []string{"Centre", "Network"}
	mu.Unlock()
	tab.Reload()
	tab.Until(notice, "")
	tab.Until(`(() => { const r = document.querySelector('form[data-question]').getBoundingClientRect();
		return r.top >= 0 && r.bottom <= innerHeight; })()`, "true")
}

// A message with a picture that is not sent leaves the page as it is, with
// the words and the picture, and the reason at its foot: whether the app's
// answer is a page of its own, or a refusal that comes back to the page, or
// Tailscale's, or none. The page went on to the form's address, which
// answered "Method Not Allowed".
func TestAPictureNotSentStaysChosen(t *testing.T) {
	t.Parallel()
	c := newPC(t, nil)
	var mu sync.Mutex
	var how http.HandlerFunc
	problem := func(w http.ResponseWriter, r *http.Request) {
		c.srv.Problem(w, r, http.StatusOK, "Not sent", "The build PC did not answer")
	}
	refused := func(w http.ResponseWriter, r *http.Request) {
		phone.Back(w, r, "/c/1", "", "The queue is full")
	}
	c.conversation(t, func() talk { return talk{} }, phone.Page{}, func(w http.ResponseWriter, r *http.Request) {
		c.took(r)
		mu.Lock()
		answer := how
		mu.Unlock()
		if answer != nil {
			answer(w, r)
			return
		}
		phone.Back(w, r, "/c/1", "sent", "")
	})
	tab := c.visit(t, "/c/1", "")
	tab.Type(messageBox, "look at this")
	tab.Eval(addPicture)
	tab.Until(picturesChosen, "1")
	for _, each := range []struct {
		name string
		how  http.HandlerFunc
		says string
	}{
		{"a page of the app's", problem, "Not sent · The build PC did not answer"},
		{"a bad gateway", badGateway, "Not sent · check the connection"},
		{"a refusal", refused, "Not sent · The queue is full"},
	} {
		mu.Lock()
		how = each.how
		mu.Unlock()
		tab.Press(messageSend)
		tab.Until(foot, each.says)
		tab.Until("location.pathname + location.search", "/c/1")
		tab.Until(inTheBox, "look at this")
		tab.Until(picturesChosen, "1")
		tab.Until("document.querySelector('"+messageSend+"').disabled + document.querySelector('"+messageSend+"').textContent", "falseSend")
	}
	mu.Lock()
	how = nil
	mu.Unlock()
	tab.Leaves(func() { tab.Press(messageSend) })
	tab.Until(notice, "Sent")
	// The form was sent again as itself until it was refused, and then as
	// another.
	got := c.forms()
	if len(got) != 2 || c.posts < 4 {
		t.Errorf("the app was sent %q, in %d posts", got, c.posts)
	}
}

// A form whose reply is lost is sent again under the id it was sent with,
// once the page is drawn again with the same in it, so that the app takes it
// once; changed, it is another form.
func TestAFormWhoseReplyIsLostIsSentAgainAsItself(t *testing.T) {
	t.Parallel()
	c := newPC(t, nil)
	c.conversation(t, func() talk { return talk{} }, phone.Page{}, nil)
	send := func(tab *phonetest.Tab) { tab.Leaves(func() { tab.Press(messageSend) }) }
	tab := c.visit(t, "/c/1", "")
	lose := func(words string) {
		t.Helper()
		tab.Go(c.base + "/c/1")
		tab.Type(messageBox, words)
		c.answers(c.dropped)
		tab.Press(messageSend)
		tab.Until(foot, "Not sent · check the connection")
		c.answers(nil)
		tab.Go(c.base + "/c/1")
		tab.Until(inTheBox, words)
	}

	lose("do it once")
	send(tab)
	tab.Until(notice, "Sent")
	tab.Until(inTheBox, "")
	if got := c.forms(); len(got) != 1 {
		t.Fatalf("sent again, the app was sent %q", got)
	}

	// The same words once more, after they were answered, are another form.
	tab.Type(messageBox, "do it once")
	send(tab)
	tab.Until(notice, "Sent")
	if got := c.forms(); len(got) != 2 {
		t.Fatalf("the next message, the app was sent %q", got)
	}

	// Changed, and changed back, as well.
	lose("do that")
	tab.Type(messageBox, "!")
	tab.Eval(`void (() => { const box = document.querySelector('form[data-message] textarea');
		box.value = 'do that'; box.dispatchEvent(new Event('input', {bubbles: true})); })()`)
	send(tab)
	tab.Until(notice, "Sent")
	if got := c.forms(); len(got) != 4 || !strings.HasSuffix(got[3], ": do that") || len(got[3]) != len(got[2]) {
		t.Fatalf("a changed message, the app was sent %q", got)
	}
}

// A form that was refused is sent again under another id, since the app may
// answer the first as it did.
func TestARefusedFormIsSentAgainAsAnother(t *testing.T) {
	t.Parallel()
	c := newPC(t, nil)
	c.conversation(t, func() talk { return talk{} }, phone.Page{}, func(w http.ResponseWriter, r *http.Request) {
		c.took(r)
		phone.Back(w, r, "/c/1", "", "The queue is full")
	})
	tab := c.visit(t, "/c/1", "")
	tab.Type(messageBox, "do it")
	for range 2 {
		tab.Leaves(func() { tab.Press(messageSend) })
		tab.Until(notice, "The queue is full")
		tab.Until(inTheBox, "do it")
	}
	if got := c.forms(); len(got) != 2 || got[0] == got[1] {
		t.Errorf("the app was sent %q", got)
	}
}

// An option picked otherwise than the page drew it and a picture chosen are
// something begun in the page, which a change then does not take away; and
// the options picked, with what the app keeps of its own, are there after a
// reload, for the question they were picked for alone.
func TestPicksAreKeptForTheirQuestion(t *testing.T) {
	t.Parallel()
	c := newPC(t, nil)
	var mu sync.Mutex
	now := talk{Question: "q1", Options: []string{"Centre", "Network"}}
	c.conversation(t, func() talk { mu.Lock(); defer mu.Unlock(); return now }, phone.Page{}, nil)
	ask := func(question string, options ...string) {
		mu.Lock()
		defer mu.Unlock()
		now.Question, now.Options = question, options
	}
	const picked = `(() => { const f = document.querySelector('form[data-question]').elements;
		return [f.pick.value, f.more.checked, f.size.value].join(' '); })()`
	tab := c.visit(t, "/c/1", "")
	tab.Until("kvitPhone.typing()", "false")
	tab.Press(`[value=Network]`)
	tab.Until("kvitPhone.typing()", "true")
	tab.Press(`[name=more]`)
	tab.Eval(`void (() => { const s = document.querySelector('[name=size]'); s.value = 'Large';
		s.dispatchEvent(new Event('change', {bubbles: true})); })()`)
	tab.Eval(`kvitPhone.keep(document.querySelector('form[data-question]'), 'quotes', ['a passage'])`)
	const quotes = `(kvitPhone.kept(document.querySelector('form[data-question]'), 'quotes') || []).join()`
	tab.Reload()
	tab.Until(picked, "Network false Large")
	tab.Until(quotes, "a passage")
	tab.Until("kvitPhone.typing()", "true")

	// The question has another set of options: those it has are picked again.
	ask("q1", "Centre", "Suburbs")
	tab.Reload()
	tab.Until(picked, " false Large")
	// Another question is asked: nothing is picked in it.
	ask("q2", "Centre", "Network")
	tab.Reload()
	tab.Until(picked, " true Small")
	tab.Until(quotes, "")
	tab.Until("kvitPhone.typing()", "false")

	tab.Eval(addPicture)
	tab.Until("kvitPhone.typing()", "true")
	tab.Eval("void document.querySelector('.chosen-picture button').click()")
	tab.Until("kvitPhone.typing()", "false")

	// Answered, the picks are forgotten with the draft.
	tab.Press(`[value=Network]`)
	tab.Until("localStorage.getItem('draft:answer:picked') !== null", "true")
	tab.Go(c.base + "/c/1?said=sent&draft=answer")
	tab.Until("Object.keys(localStorage).join()", "")
	tab.Until(picked, " true Small")
}

// A change that comes while an option is picked says so rather than loading
// the page again.
func TestAChangeLeavesAPickInPlace(t *testing.T) {
	t.Parallel()
	c := newPC(t, nil)
	change := make(chan struct{})
	c.srv.HandleFunc("GET /live/1", func(w http.ResponseWriter, r *http.Request) {
		events, _ := phone.NewEvents(w, time.Second)
		select {
		case <-change:
			events.Changed()
		case <-r.Context().Done():
		}
	})
	c.conversation(t, func() talk { return talk{Question: "q1", Options: []string{"Centre", "Network"}} },
		phone.Page{Live: "/live/1"}, nil)
	tab := c.visit(t, "/c/1", "")
	tab.Press(`[value=Network]`)
	tab.Until("kvitPhone.typing()", "true")
	close(change)
	tab.Until(foot, "Changed · Reload")
	tab.Until("document.querySelector('[value=Network]').checked", "true")
}

// The live updates are asked for again after an answer that is an error,
// which the browser takes as their end.
func TestLiveUpdatesAreAskedForAgainAfterAnError(t *testing.T) {
	t.Parallel()
	c := newPC(t, nil)
	var mu sync.Mutex
	asked := 0
	c.srv.HandleFunc("GET /live/1", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		asked++
		n := asked
		mu.Unlock()
		if n <= 2 {
			badGateway(w, r)
			return
		}
		events, _ := phone.NewEvents(w, time.Second)
		events.Parts(map[string]string{"reply": "<p>Finished</p>"}, nil)
		<-r.Context().Done()
	})
	c.conversation(t, func() talk { return talk{Reply: "<p>Running</p>"} }, phone.Page{Live: "/live/1"}, nil)
	tab := c.visit(t, "/c/1", soon)
	tab.Until("document.getElementById('reply').textContent", "Finished")
}

// shown is a script that has the page hidden, or shown again.
func shown(visible string) string {
	return `void (() => {
  Object.defineProperty(document, 'visibilityState', {configurable: true, value: '` + visible + `'});
  document.dispatchEvent(new Event('visibilitychange'));
})()`
}

// A page asked for again each minute, or as it is shown again, stays while
// the PC does not answer, says so, and is loaded once the PC does. A bad
// gateway and a dropped connection each took the page away for good.
func TestAPageStaysWhileThePCDoesNotAnswer(t *testing.T) {
	t.Parallel()
	c := newPC(t, nil)
	var mu sync.Mutex
	drawn := 0
	page := pageWith(t, c.srv, `{{define "content"}}<p id="drawn">{{.Data}}</p>{{end}}`)
	c.srv.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		drawn++
		mu.Unlock()
		c.srv.Render(w, r, page, phone.Page{Title: "Waiting", Refresh: true, Data: "What waits"})
	})
	tab := c.visit(t, "/", soon)
	for name, away := range map[string]http.HandlerFunc{"a bad gateway": badGateway, "no connection": cut} {
		c.answers(away)
		tab.Until(foot, "Not connected")
		tab.Until("document.getElementById('drawn').textContent", "What waits")
		tab.Leaves(func() { c.answers(nil) })
		tab.Until(foot, "")
		t.Logf("back after %s", name)
	}

	// Shown again after half a minute, as the phone is unlocked before it is
	// connected.
	tab = c.visit(t, "/", "")
	c.answers(cut)
	tab.Eval(shown("hidden"))
	tab.Eval(`void (() => { const now = Date.now; Date.now = () => now() + 40000; })()`)
	tab.Eval(shown("visible"))
	tab.Until(foot, "Not connected")
	tab.Until("document.getElementById('drawn').textContent", "What waits")
	c.answers(nil)
	tab.Leaves(func() { tab.Eval(shown("hidden")); tab.Eval(shown("visible")) })
	tab.Until(foot, "")
}

// Opened while the PC cannot be reached, a page of an app with Options.Away
// says so and asks again by itself; the app's own answer is shown, whatever
// it says.
func TestAPageOpenedWhileThePCIsAwaySaysSo(t *testing.T) {
	t.Parallel()
	c := newPC(t, func(o *phone.Options) { o.Away = true })
	page := pageWith(t, c.srv, `{{define "content"}}<p id="drawn">{{.Data}}</p>{{end}}`)
	c.srv.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		c.srv.Render(w, r, page, phone.Page{Title: "Waiting", Data: "What waits"})
	})
	c.srv.HandleFunc("GET /gone", func(w http.ResponseWriter, r *http.Request) {
		c.srv.Problem(w, r, http.StatusBadGateway, "Not there", "The build PC did not answer")
	})
	tab := c.visit(t, "/", "")
	tab.Until("navigator.serviceWorker.ready.then(() => Boolean(navigator.serviceWorker.controller))", "true")
	tab.Go(c.base + "/gone")
	tab.Until("document.querySelector('main').innerText.trim()", "The build PC did not answer")
	c.answers(badGateway)
	tab.Go(c.base + "/")
	tab.Until("document.body.innerText.trim().split(/\\s*\\n\\s*/).join(' | ')", "Not connected | Try again")
	tab.Press("button")
	c.answers(nil)
	// The first press may still be asking, and load the page by itself.
	tab.Until(`(() => {
  const drawn = document.getElementById('drawn');
  if (!drawn) document.querySelector('button')?.click();
  return drawn ? drawn.textContent : '';
})()`, "What waits")

	// Without the option the service worker has no part in loading pages.
	plain, _ := newServer(t, nil)
	if _, worker := phonetest.Open(t, plain, cookie).Get("/sw.js"); !strings.Contains(worker, "const awayPage = null;") {
		t.Errorf("the service worker begins\n%.120s", worker)
	}
}

// The box a message is typed in stays where it is on the screen as the reply
// above it grows, in a browser that keeps a page steady itself and in one
// that does not; so does the first thing shown, with nothing typed in.
func TestThePageStaysWhereItIsReadAsAReplyGrows(t *testing.T) {
	t.Parallel()
	paragraphs := func(n int) string { return strings.Repeat("<p>A paragraph of the reply.</p>", n) }
	for _, anchor := range []string{"none", "auto"} {
		c := newPC(t, nil)
		c.conversation(t, func() talk { return talk{Reply: template.HTML(paragraphs(40))} }, phone.Page{}, nil)
		tab := c.visit(t, "/c/1", "")
		tab.Eval(`void (document.documentElement.style.overflowAnchor = '` + anchor + `')`)
		settledAt := func(script string) string {
			tab.Eval("new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r)))")
			return tab.Eval(script)
		}
		const box = `Math.round(document.querySelector('form[data-message] textarea').getBoundingClientRect().top)`
		tab.Type(messageBox, "a message")
		before := settledAt(box)
		tab.Eval(`kvitPhone.drawAgain('reply', '` + paragraphs(45) + `')`)
		if after := settledAt(box); after != before {
			t.Errorf("with overflow-anchor %s the box moved from %s to %s", anchor, before, after)
		}
		// Reading the reply, which is drawn again longer, nothing moves.
		tab.Eval(`void (document.activeElement.blur(), window.dispatchEvent(new Event('touchstart')), window.scrollTo(0, 400))`)
		tab.Eval(`kvitPhone.drawAgain('reply', '` + paragraphs(50) + `')`)
		if at := settledAt("window.scrollY"); at != "400" {
			t.Errorf("with overflow-anchor %s the page read at 400 was scrolled to %s", anchor, at)
		}
	}
}

// Drawn again many times, each time taller by a part of a point, the reply
// leaves the box where it was: what one scroll leaves over, since a page is
// scrolled by whole points on an iPhone, is made up for by the next. Each
// left the box up to a point away, all in one direction.
func TestTheMessageBoxDoesNotDrift(t *testing.T) {
	t.Parallel()
	const wholePoints = `for (const name of ['scrollTo', 'scrollBy']) {
  const real = window[name].bind(window);
  window[name] = (x, y) => (typeof x === 'object' ? real({...x, top: Math.trunc(x.top)}) : real(Math.trunc(x), Math.trunc(y)));
}
`
	for name, before := range map[string]string{"half points": "", "whole points": wholePoints} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := newPC(t, nil)
			c.conversation(t, func() talk { return talk{Reply: `<div style="height: 1500px"></div>`} }, phone.Page{}, nil)
			tab := c.visit(t, "/c/1", before)
			tab.Type(messageBox, "a message")
			// Touched, the page no longer keeps itself at the box.
			tab.Eval("void window.dispatchEvent(new Event('touchstart'))")
			for _, anchor := range []string{"none", "auto"} {
				for _, taller := range []float64{0.3, 20.7, -0.45} {
					moved := tab.Eval(fmt.Sprintf(`(async () => {
  document.documentElement.style.overflowAnchor = '%s';
  const frame = () => new Promise(requestAnimationFrame);
  const draw = (tall) => kvitPhone.drawAgain('reply', '<div style="height: ' + tall + 'px"></div>');
  const top = () => document.querySelector('`+messageBox+`').getBoundingClientRect().top;
  draw(1500);
  await frame();
  const stood = top();
  let most = 0;
  for (let i = 1; i <= 25; i++) {
    draw(1500 + i * %v);
    await frame();
    most = Math.max(most, Math.abs(top() - stood));
  }
  return most;
})()`, anchor, taller))
					// The first of them may begin with half a point left over.
					if most, err := strconv.ParseFloat(moved, 64); err != nil || most > 1.05 {
						t.Errorf("with overflow-anchor %s, %v points taller each time, the box moved by up to %s points", anchor, taller, moved)
					}
				}
			}
		})
	}
}

// The message box is as tall as its rows until its words need more, and then
// as tall as they need, up to a part of the screen; the page's script sizes
// it in a browser without field-sizing.
func TestTheMessageBoxGrowsWithItsWords(t *testing.T) {
	t.Parallel()
	c := newPC(t, nil)
	c.conversation(t, func() talk { return talk{} }, phone.Page{}, nil)
	const without = `const supports = CSS.supports.bind(CSS);
CSS.supports = (...what) => what[0] !== 'field-sizing' && supports(...what);
addEventListener('DOMContentLoaded', () => {
  document.head.append(Object.assign(document.createElement('style'), {textContent: 'textarea { field-sizing: fixed !important; }'}));
}, {capture: true});
`
	const tall = `Math.round(document.querySelector('form[data-message] textarea').getBoundingClientRect().height)`
	for name, before := range map[string]string{"by itself": "", "by the script": without} {
		tab := c.visit(t, "/c/1", before)
		tab.Eval("localStorage.clear()")
		tab.Reload()
		tab.Until(tall, "85")
		tab.Type(messageBox, strings.Repeat("Some words of a long message. ", 12))
		grown := tab.Eval(tall)
		if tab.Eval(`(() => { const b = document.querySelector('form[data-message] textarea'); return b.scrollHeight <= b.clientHeight; })()`) != "true" || grown == "85" {
			t.Errorf("%s, the box is %s tall and does not show its words", name, grown)
		}
		tab.Type(messageBox, strings.Repeat("Some words of a long message. ", 90))
		tab.Until(tall, "383")
		// Filled from its draft, it is as tall at once.
		tab.Reload()
		tab.Until(tall, "383")
	}
}

// An age is written again as it passes and as the page is shown again, in the
// words the page was drawn with.
func TestAnAgeIsWrittenAgainAsItPasses(t *testing.T) {
	t.Parallel()
	c := newPC(t, nil)
	page := pageWith(t, c.srv, `{{define "content"}}<p id="state">Finished · {{.Data}}</p>{{end}}`)
	began := time.Now()
	c.srv.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		c.srv.Render(w, r, page, phone.Page{Title: "Waiting", Data: phone.Age(began.Add(-2 * time.Minute))})
	})
	tab := c.visit(t, "/", soon)
	tab.Until("document.getElementById('state').textContent", "Finished · 2m")
	tab.Eval(`void (() => { const now = Date.now; window.later = 0; Date.now = () => now() + window.later; })()`)
	tab.Eval("void (window.later = 3 * 60000)")
	tab.Until("document.getElementById('state').textContent", "Finished · 5m")
	tab.Eval(shown("hidden"))
	tab.Eval("void (window.later = 9 * 3600000)")
	tab.Eval(shown("visible"))
	tab.Until("document.getElementById('state').textContent", "Finished · 9h")

	for _, age := range []time.Duration{0, 59 * time.Second, time.Minute, 119 * time.Second, 59*time.Minute + 59*time.Second,
		time.Hour, 23*time.Hour + 59*time.Minute, 24 * time.Hour, 71 * time.Hour, 400 * 24 * time.Hour} {
		if got, want := tab.Eval("kvitPhone.ageWords("+strconv.FormatInt(age.Milliseconds(), 10)+")"), phone.AgeWords(age); got != want {
			t.Errorf("an age of %v is %q in the page's script and %q in Go", age, got, want)
		}
	}
	// An app may have words of its own.
	tab.Eval("void (kvitPhone.ageWords = (ms) => 'long ago')")
	tab.Until("document.getElementById('state').textContent", "Finished · long ago")
}
