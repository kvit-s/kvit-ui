package phone_test

// How the page's script sends a form, tried in headless Chrome over a PC
// that can fail (kept_test.go).

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kvit-s/kvit-ui/kvitui/phone"
)

// cut is a connection lost before the PC has the request.
func cut(w http.ResponseWriter, _ *http.Request) {
	connection, _, _ := w.(http.Hijacker).Hijack()
	connection.Close()
}

// byTheApp is an answer of the app's, with the header the gate gives it.
func byTheApp(answer http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Kvit-Phone", "1")
		answer(w, r)
	}
}

// A message without a picture that is not sent stays in its form, with the
// reason at the page's foot, and its press is as it was, so that another
// press sends it. The browser's own error, or Tailscale's, stood in place of
// the page.
func TestAMessageNotSentStaysInItsForm(t *testing.T) {
	t.Parallel()
	c := newPC(t, nil)
	c.conversation(t, func() talk { return talk{} }, phone.Page{}, nil)
	tab := c.visit(t, "/c/1", "")
	tab.Eval(`void (() => {
  document.querySelector('` + messageSend + `').innerHTML = '<strong>Send</strong>';
  window.unsent = 0;
  document.addEventListener('kvit:unsent', (event) => { if (event.target.matches('` + messageForm + `')) window.unsent++; });
})()`)
	tab.Type(messageBox, "do it once")
	for i, each := range []struct {
		how  http.HandlerFunc
		says string
	}{
		{cut, "Not sent · check the connection"},
		{badGateway, "Not sent · check the connection"},
		{byTheApp(func(w http.ResponseWriter, r *http.Request) {
			c.srv.Problem(w, r, http.StatusBadGateway, "No answer", "The build PC did not answer")
		}), "Not sent · The build PC did not answer"},
		{byTheApp(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "This phone is not paired.", http.StatusUnauthorized)
		}), "Not sent · This phone is not paired."},
		{c.dropped, "Not sent · check the connection"},
	} {
		c.answers(each.how)
		tab.Press(messageSend)
		tab.Until("String(window.unsent)", strconv.Itoa(i+1))
		tab.Until(foot, each.says)
		tab.Until(inTheBox, "do it once")
		tab.Until("(() => { const send = document.querySelector('"+messageSend+"'); return send.disabled + send.innerHTML; })()", "false<strong>Send</strong>")
		tab.Until("document.body.classList.contains('leaving')", "false")
	}
	c.answers(nil)
	tab.Leaves(func() { tab.Press(messageSend) })
	tab.Until(notice, "Sent")
	tab.Until(inTheBox, "")
	// The PC took it as its reply was lost, and once more as itself.
	if got := c.forms(); len(got) != 1 {
		t.Errorf("the app was sent %q", got)
	}
}

// formsPage has forms of each kind: with fields read by ParseForm, with a
// press that has an address and a value of its own, and with a file field.
const formsPage = `{{define "content"}}
<form id="plain" method="post" action="/took?at=1">
  <textarea name="text"></textarea>
  <input type="checkbox" name="more" value="legend" checked><input type="checkbox" name="more" value="scale" checked>
  <input type="hidden" name="action" value="a name the form has too">
  <button type="submit" name="how" value="now">Now</button>
  <button type="submit" name="how" value="later" formaction="/took/later" id="later">Later</button>
  <button type="submit" disabled>Never</button>
</form>
<form id="files" method="post" action="/took" enctype="multipart/form-data">
  <textarea name="text"></textarea><input type="file" name="pictures" multiple>
  <button type="submit">Send</button>
</form>
<form id="here" method="post"><button type="submit">Here</button></form>
{{end}}`

// A form arrives as the browser itself sends it, as the app reads it, and
// the page it is answered with is asked for once.
func TestAFormArrivesAsTheBrowserSendsIt(t *testing.T) {
	t.Parallel()
	c := newPC(t, nil)
	var mu sync.Mutex
	var got []string
	asked := 0
	drawn := pageWith(t, c.srv, formsPage)
	c.srv.HandleFunc("GET /forms", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		asked++
		mu.Unlock()
		c.srv.Render(w, r, drawn, phone.Page{Title: "Forms"})
	})
	took := func(w http.ResponseWriter, r *http.Request) {
		kind, _, _ := strings.Cut(r.Header.Get("Content-Type"), ";")
		var err error
		if kind == "multipart/form-data" {
			err = r.ParseMultipartForm(phone.FormLimit)
		} else {
			err = r.ParseForm()
		}
		mu.Lock()
		got = append(got, fmt.Sprintf("%s %s %q %v", r.URL.RequestURI(), kind, r.PostForm.Encode(), err))
		mu.Unlock()
		phone.Back(w, r, "/forms", "sent", "")
	}
	for _, at := range []string{"/took", "/took/later", "/forms"} {
		c.srv.HandleFunc("POST "+at, took)
	}
	tab := c.visit(t, "/forms", "")
	const words = `(id) => { document.querySelector(id + ' textarea').value = 'one\ntwo & drei ü'; }`
	encoded := url.Values{"text": {"one\r\ntwo & drei ü"}}.Encode()
	plain := func(how string) string {
		return strconv.Quote("action=a+name+the+form+has+too&how="+how+"&more=legend&more=scale&"+encoded) + " <nil>"
	}
	for i, each := range []struct{ fill, press, want string }{
		{"#plain", "#plain button", "/took?at=1 application/x-www-form-urlencoded " + plain("now")},
		{"#plain", "#later", "/took/later application/x-www-form-urlencoded " + plain("later")},
		{"#files", "#files button", "/took multipart/form-data " + strconv.Quote("pictures=&"+encoded) + " <nil>"},
		{"", "#here button", `/forms application/x-www-form-urlencoded "" <nil>`},
	} {
		if each.fill != "" {
			tab.Eval("void (" + words + ")('" + each.fill + "')")
		}
		tab.Leaves(func() { tab.Press(each.press) })
		tab.Until(notice, "Sent")
		mu.Lock()
		if len(got) != i+1 || got[i] != each.want {
			t.Errorf("the app was sent\n%q, want the last to be\n%s", got, each.want)
		}
		if asked != i+2 {
			t.Errorf("after %d forms the page was asked for %d times", i+1, asked)
		}
		mu.Unlock()
	}
	// The press the page had disabled is as it was after a form that was not
	// sent.
	c.answers(cut)
	tab.Press("#plain button")
	tab.Until(foot, "Not sent · check the connection")
	tab.Until("[...document.querySelectorAll('#plain button')].map((each) => each.disabled).join()", "false,false,true")
}

// An answer of the app's that is a page of its own is shown, as the browser
// shows one: the form drawn again with what was wrong in it, as the pairing
// page is, or what the form did.
func TestAPageAFormIsAnsweredWithIsShown(t *testing.T) {
	t.Parallel()
	c := newPC(t, nil)
	done := pageWith(t, c.srv, `{{define "content"}}<p id="done">{{.Data}}</p>{{end}}`)
	c.conversation(t, func() talk { return talk{} }, phone.Page{}, func(w http.ResponseWriter, r *http.Request) {
		c.srv.Render(w, r, done, phone.Page{Title: "Done", Data: "Taken: " + r.FormValue("text")})
	})
	tab := c.visit(t, "/c/1", "")
	tab.Type(messageBox, "do it")
	tab.Press(messageSend)
	tab.Until("(document.getElementById('done') || {}).textContent", "Taken: do it")
	// The page shown has a script that runs.
	tab.Until("typeof kvitPhone.wire + document.querySelectorAll('form').length", "function0")

	tab.Go(c.base + "/pair?next=/c/1")
	// Go may take the load of the page shown before for this one's.
	tab.Until("location.pathname + ' ' + document.readyState", "/pair complete")
	tab.Type("[name=code]", "WRONGONE")
	tab.Press("button[type=submit]")
	tab.Until("(document.querySelector('main .notice.refused') || {}).textContent", "Not the code Test app shows")
	tab.Until(foot, "")
	code, _, err := c.srv.NewCode()
	if err != nil {
		t.Fatal(err)
	}
	tab.Type("[name=code]", code)
	tab.Leaves(func() { tab.Press("button[type=submit]") })
	tab.Until("location.pathname + ' ' + document.querySelector('h1').textContent", "/c/1 Map layout")
	if n := len(c.srv.Status().Phones); n != 2 {
		t.Errorf("%d phones are paired", n)
	}
}

// A change that comes while a form is on its way does not take the page
// away under it, which would lose what the form is answered with.
func TestAChangeWaitsForAFormOnItsWay(t *testing.T) {
	t.Parallel()
	c := newPC(t, nil)
	change := make(chan struct{}, 1)
	seen := make(chan struct{})
	told := sync.OnceFunc(func() { close(seen) })
	t.Cleanup(told)
	c.srv.HandleFunc("GET /live", func(w http.ResponseWriter, r *http.Request) {
		events, _ := phone.NewEvents(w, time.Second)
		select {
		case <-change:
			events.Changed()
		case <-r.Context().Done():
		}
	})
	c.srv.HandleFunc("GET /told", func(http.ResponseWriter, *http.Request) { told() })
	drawn := pageWith(t, c.srv, `{{define "content"}}<form method="post" action="/stop"><button type="submit">Stop</button></form>{{end}}`)
	c.srv.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		c.srv.Render(w, r, drawn, phone.Page{Title: "Running", Live: "/live"})
	})
	c.srv.HandleFunc("POST /stop", func(w http.ResponseWriter, r *http.Request) {
		change <- struct{}{}
		<-seen
		phone.Back(w, r, "/", "started", "")
	})
	tab := c.visit(t, "/", `const real = EventSource.prototype.addEventListener;
EventSource.prototype.addEventListener = function (what, f) {
  real.call(this, what, (event) => { f(event); if (what === 'changed') setTimeout(() => fetch('/told'), 50); });
};`)
	tab.Leaves(func() { tab.Press("button") })
	tab.Until(notice, "Started")
}
