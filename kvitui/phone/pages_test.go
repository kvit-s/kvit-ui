package phone_test

import (
	"bufio"
	"bytes"
	"encoding/json"
	"html/template"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/kvit-s/kvit-ui/kvitui/phone"
	"github.com/kvit-s/kvit-ui/kvitui/phone/phonetest"
)

// pageWith is a page made from srv's layout with content.
func pageWith(t *testing.T, srv *phone.Server, content string) *template.Template {
	t.Helper()
	page, err := srv.Layout().Parse(content)
	if err != nil {
		t.Fatal(err)
	}
	return page
}

// The layout draws the page's title, Back, what the last form did or why
// not, and the tabs with their counts; a page drawn for a link may be asked
// for again from the phone's history, and one drawn for a form may not.
func TestTheLayoutDrawsAroundThePage(t *testing.T) {
	srv, _ := newServer(t, func(o *phone.Options) { o.Said = map[string]string{"sent": "Sent"} })
	page := pageWith(t, srv, `{{define "content"}}<p>{{.Data}}</p>{{end}}`)
	tabs := []phone.Tab{{Label: "Waiting", Link: "/", Count: 3, CountFrom: "/waiting/count"},
		{Label: "Today", Link: "/today", Current: true}}
	srv.HandleFunc("GET /today", func(w http.ResponseWriter, r *http.Request) {
		srv.Render(w, r, page, phone.Page{Title: "Today", Sub: "3 tasks", Back: "/", Tabs: tabs, Data: "The tasks",
			Live: "/live/today", Refresh: true, Listing: true, Head: `<meta name="extra" content="1">`})
	})
	srv.HandleFunc("POST /today", func(w http.ResponseWriter, r *http.Request) {
		srv.Render(w, r, page, phone.Page{Title: "Today", Data: "Answered"})
	})
	p := phonetest.Open(t, srv, cookie)
	p.Pair()
	response, drawn := p.Get("/today?said=sent&refused=" + "The+PC+did+not+answer")
	if response.Header.Get("Cache-Control") != "no-store" || response.Header.Get("Content-Type") != "text/html; charset=utf-8" {
		t.Fatalf("the page is sent with %v", response.Header)
	}
	for _, want := range []string{"<title>Today</title>", `<h1>Today</h1>`, `<p class="sub">3 tasks</p>`,
		`<a class="back" href="/">Back</a>`, `<p class="notice said" role="status">Sent</p>`,
		`<p class="notice refused" role="alert">The PC did not answer</p>`, "<p>The tasks</p>",
		`<span class="tab-count" data-count-from="/waiting/count">(3)</span>`, `<a href="/today" aria-current="page">Today</a>`,
		`data-live="/live/today"`, `data-refresh="1"`, `data-again="1"`, `data-listing="1"`, `<meta name="extra" content="1">`,
		`<meta name="apple-mobile-web-app-title" content="Test app">`, `aria-label="Refresh"`} {
		if !strings.Contains(drawn, want) {
			t.Errorf("the page has no %s", want)
		}
	}
	if strings.Contains(drawn, "no-tabs") || strings.Contains(drawn, "/app.css") {
		t.Error("the page has no tabs, or asks for a stylesheet the app has none of")
	}
	answered := p.Post("/today", nil, nil)
	var b bytes.Buffer
	b.ReadFrom(answered.Body)
	if strings.Contains(b.String(), "data-again") || !strings.Contains(b.String(), `class="no-tabs"`) {
		t.Errorf("the answer to a form is\n%s", b.String())
	}
}

// A page's drawing (Page.Mark) stands in its heading before the title's
// words, hidden from a screen reader, and nowhere else: the browser's title
// is the words alone, and the rest of the page is as it is without one.
func TestAPagesMarkStandsBeforeItsTitle(t *testing.T) {
	srv, _ := newServer(t, nil)
	page := pageWith(t, srv, `{{define "content"}}<p>{{.Data}}</p>{{end}}`)
	srv.HandleFunc("GET /plain", func(w http.ResponseWriter, r *http.Request) {
		srv.Render(w, r, page, phone.Page{Title: "Maps & routes", Icon: "/atlas.png", Data: "The tasks"})
	})
	srv.HandleFunc("GET /marked", func(w http.ResponseWriter, r *http.Request) {
		srv.Render(w, r, page, phone.Page{Title: "Maps & routes", Icon: "/atlas.png", Mark: calendarMark, Data: "The tasks"})
	})
	p := phonetest.Open(t, srv, cookie)
	p.Pair()
	_, plain := p.Get("/plain")
	_, marked := p.Get("/marked")
	if want := `<div class="heading"><h1>Maps &amp; routes</h1></div>`; !strings.Contains(plain, want) {
		t.Errorf("the page without a mark has no %s\n%s", want, plain)
	}
	mark := `<span class="title-mark" aria-hidden="true">` + calendarMark + `</span>`
	for _, want := range []string{`<h1>` + mark + `Maps &amp; routes</h1>`, `<title>Maps &amp; routes</title>`,
		`<img class="tile small" src="/atlas.png"`} {
		if !strings.Contains(marked, want) {
			t.Errorf("the page with a mark has no %s\n%s", want, marked)
		}
	}
	if strings.Replace(marked, mark, "", 1) != plain {
		t.Errorf("the mark changes more of the page than its heading:\n%s", marked)
	}
}

// A page that cannot be shown says why, with Back to the first page.
func TestAProblemSaysWhy(t *testing.T) {
	srv, _ := newServer(t, nil)
	srv.HandleFunc("GET /gone", func(w http.ResponseWriter, r *http.Request) {
		srv.Problem(w, r, http.StatusNotFound, "Not found", "The task was deleted on the PC.")
	})
	p := phonetest.Open(t, srv, cookie)
	p.Pair()
	response, drawn := p.Get("/gone")
	if response.StatusCode != http.StatusNotFound || !strings.Contains(drawn, "The task was deleted on the PC.") ||
		!strings.Contains(drawn, `href="/">Back`) {
		t.Fatalf("%d\n%s", response.StatusCode, drawn)
	}
}

// Every control on the pages kvit-ui draws has a name a screen reader says,
// and the check finds controls without one.
func TestEveryControlHasAName(t *testing.T) {
	srv, _ := newServer(t, nil)
	page := pageWith(t, srv, specimen)
	srv.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		srv.Render(w, r, page, specimenPage())
	})
	p := phonetest.Open(t, srv, cookie)
	_, pairing := p.Get("/pair")
	p.Pair()
	_, drawn := p.Get("/")
	for name, html := range map[string]string{"pair": pairing, "specimen": drawn} {
		unnamed, err := phone.Unnamed(html)
		if err != nil || len(unnamed) != 0 {
			t.Errorf("on the %s page, without a name: %v %v", name, unnamed, err)
		}
	}
	planted := `<a href="/x"></a><button><span aria-hidden="true">×</span></button><input name="q"><textarea></textarea>
<label>Name <input name="named"></label><button aria-label="Close"></button><a href="/y"><img src="/i.png" alt="Home"></a>
<div aria-hidden="true"><button></button></div><summary></summary><span role="button"></span>`
	unnamed, _ := phone.Unnamed(planted)
	if len(unnamed) != 6 {
		t.Fatalf("found %d of the 6 controls planted without a name: %v", len(unnamed), unnamed)
	}
}

// The stylesheets' colours are kvit-ui's light and dark themes', by name,
// and the stylesheet and the script hold none of their own.
func TestThePagesColoursAreTheThemes(t *testing.T) {
	css := phone.ThemeCSS()
	if strings.Count(css, "--text-primary:") != 2 || strings.Count(css, "--added-text-background:") != 2 ||
		!strings.Contains(css, "prefers-color-scheme: dark") {
		t.Fatalf("the theme's stylesheet is\n%s", css)
	}
	srv, _ := newServer(t, nil)
	p := phonetest.Open(t, srv, cookie)
	_, base := p.Get("/base.css")
	_, script := p.Get("/base.js")
	for _, name := range variablesUsed(base) {
		if !strings.Contains(css, "--"+name+":") && !strings.Contains(base, "--"+name+":") {
			t.Errorf("base.css uses --%s, which no theme sets", name)
		}
	}
	literal := regexp.MustCompile(`#[0-9a-fA-F]{3,8}\b|\b(rgba?|hsla?|hwb|lab|lch|oklab|oklch)\(|(^|[\s:,(])(white|black|red|green|blue|gr[ae]y|silver|yellow|orange)([\s;),]|$)`)
	for name, text := range map[string]string{"base.css": withoutComments(base), "base.js": script} {
		if found := literal.FindAllString(text, -1); len(found) != 0 {
			t.Errorf("%s writes colours of its own: %v", name, found)
		}
	}
	if phone.Colour("WindowBackground") == "" || phone.Colour("NotAColour") != "" {
		t.Fatal("a design value's colour is not named")
	}
}

// The label on a question card, such as the question's topic, does nothing when
// pressed, and the options under it are what is pressed: they have an outline
// and it has none.
func TestALabelOnTheQuestionCardHasNoOutline(t *testing.T) {
	srv, _ := newServer(t, nil)
	_, base := phonetest.Open(t, srv, cookie).Get("/base.css")
	outline := regexp.MustCompile(`(?m)^\s*(border|outline|box-shadow):`)
	for part, want := range map[string]bool{".chip": false, ".option": true} {
		rule := regexp.MustCompile(`(?ms)^` + regexp.QuoteMeta(part) + ` \{(.*?)\}`).FindStringSubmatch(withoutComments(base))
		if rule == nil {
			t.Fatalf("base.css has no rule for %s", part)
		}
		if got := outline.MatchString(rule[1]); got != want {
			t.Errorf("%s has an outline: %v, want %v", part, got, want)
		}
	}
}

func variablesUsed(css string) []string {
	var names []string
	for _, part := range strings.Split(css, "var(--")[1:] {
		name, _, _ := strings.Cut(part, ")")
		names = append(names, name)
	}
	return names
}

func withoutComments(css string) string {
	return regexp.MustCompile(`(?s)/\*.*?\*/`).ReplaceAllString(css, "")
}

// The stylesheets and the scripts are asked for under their content's
// digest, and kept by the phone under it, so a page is drawn without asking
// for them again; asked for by name alone, or by another digest, as an older
// page asks, they are sent to be checked again each time. The service worker
// always is.
func TestTheStylesheetsAndScriptsAreKeptUnderTheirDigest(t *testing.T) {
	srv, _ := newServer(t, func(o *phone.Options) { o.Stylesheet, o.Script = []byte("main{}"), []byte("'use strict';") })
	p := phonetest.Open(t, srv, cookie)
	_, page := p.Get("/pair")
	for _, name := range []string{"theme.css", "base.css", "app.css", "base.js", "app.js"} {
		found := regexp.MustCompile(`"(/` + regexp.QuoteMeta(name) + `\?v=[0-9a-f]{12})"`).FindStringSubmatch(page)
		if found == nil {
			t.Fatalf("the page does not name %s by its digest:\n%s", name, page)
		}
		kept, body := p.Get(found[1])
		if kept.StatusCode != 200 || kept.Header.Get("Cache-Control") != "public, max-age=31536000, immutable" || body == "" {
			t.Fatalf("%s answered %d, %q", found[1], kept.StatusCode, kept.Header.Get("Cache-Control"))
		}
		for _, other := range []string{"/" + name, "/" + name + "?v=000000000000"} {
			if checked, _ := p.Get(other); checked.StatusCode != 200 || checked.Header.Get("Cache-Control") != "no-cache" {
				t.Fatalf("%s answered %d, %q", other, checked.StatusCode, checked.Header.Get("Cache-Control"))
			}
		}
	}
	// The app's stylesheet and script come after kvit-ui's, so they can
	// change what kvit-ui's say.
	if strings.Index(page, "/base.css") > strings.Index(page, "/app.css") || strings.Index(page, "/base.js") > strings.Index(page, "/app.js") {
		t.Fatal("the app's stylesheet or script comes before kvit-ui's")
	}
	worker, script := p.Get("/sw.js?v=x")
	if worker.Header.Get("Cache-Control") != "no-cache" || !strings.HasPrefix(script, `const appName = "Test app";`) {
		t.Fatalf("the service worker is sent with %q:\n%.80s", worker.Header.Get("Cache-Control"), script)
	}
}

// The manifest adds the pages to the home screen under the app's name, with
// its icon at the two sizes a phone asks for.
func TestTheHomeScreenHasTheAppsNameAndIcon(t *testing.T) {
	var icon bytes.Buffer
	square := image.NewNRGBA(image.Rect(0, 0, 64, 64))
	for i := range square.Pix {
		square.Pix[i] = 0xff
	}
	png.Encode(&icon, square)
	srv, _ := newServer(t, func(o *phone.Options) { o.Icon = icon.Bytes() })
	p := phonetest.Open(t, srv, cookie)
	_, manifest := p.Get("/manifest.webmanifest")
	var m struct {
		Name       string
		ShortName  string `json:"short_name"`
		Display    string
		Icons      []struct{ Src, Sizes string }
		ThemeColor string `json:"theme_color"`
	}
	if err := json.Unmarshal([]byte(manifest), &m); err != nil || m.Name != "Test app" || m.ShortName != "Test app" || m.Display != "standalone" ||
		len(m.Icons) != 2 || m.ThemeColor != phone.Colour("WindowBackground") {
		t.Fatalf("the manifest is %s", manifest)
	}
	for _, size := range []struct {
		path string
		side int
	}{{"/icon.png", 180}, {"/icon-512.png", 512}} {
		_, data := p.Get(size.path)
		picture, err := png.Decode(strings.NewReader(data))
		if err != nil || picture.Bounds().Dx() != size.side || picture.Bounds().Dy() != size.side {
			t.Fatalf("%s is not %d pixels square: %v", size.path, size.side, err)
		}
		// The icon is drawn inside an eighth of the side clear round it.
		if r, g, b, _ := picture.At(size.side/2, size.side/2).RGBA(); r>>8 != 0xff || g>>8 != 0xff || b>>8 != 0xff {
			t.Errorf("%s does not have the icon in its middle", size.path)
		}
	}
}

// A picture from the phone is kept as a PNG of at most 2,560 pixels on its
// long side; a PNG already that small is kept as it is.
func TestAPictureFromThePhoneIsAPNG(t *testing.T) {
	wide := image.NewRGBA(image.Rect(0, 0, 3000, 1000))
	for x := 0; x < 3000; x++ {
		wide.Set(x, 500, color.RGBA{R: 200, A: 255})
	}
	var photo bytes.Buffer
	jpeg.Encode(&photo, wide, nil)
	made, err := phone.PictureAsPNG(&photo)
	if err != nil {
		t.Fatal(err)
	}
	picture, err := png.Decode(bytes.NewReader(made))
	if err != nil || picture.Bounds().Dx() != phone.PictureSide || picture.Bounds().Dy() != 853 {
		t.Fatalf("the picture is %v: %v", picture.Bounds(), err)
	}
	var small bytes.Buffer
	png.Encode(&small, image.NewNRGBA(image.Rect(0, 0, 10, 10)))
	if kept, _ := phone.PictureAsPNG(bytes.NewReader(small.Bytes())); !bytes.Equal(kept, small.Bytes()) {
		t.Fatal("a small PNG was made again")
	}
	if _, err := phone.PictureAsPNG(strings.NewReader("not a picture")); err == nil ||
		err.Error() != "A picture is not a PNG, JPEG, GIF or WebP" {
		t.Fatalf("something not a picture was taken: %v", err)
	}

	srv, _ := newServer(t, nil)
	var got [][]byte
	srv.HandleFunc("POST /send", func(w http.ResponseWriter, r *http.Request) {
		r.ParseMultipartForm(phone.FormLimit)
		got, err = phone.PicturesOf(r, "pictures")
		w.WriteHeader(http.StatusNoContent)
	})
	p := phonetest.Open(t, srv, cookie)
	p.Pair()
	photo.Reset()
	jpeg.Encode(&photo, wide, nil)
	p.PostPictures("/send", nil, "pictures", [][]byte{photo.Bytes(), small.Bytes()})
	if err != nil || len(got) != 2 || !bytes.Equal(got[1], small.Bytes()) {
		t.Fatalf("the form's pictures are %d: %v", len(got), err)
	}
}

// Live updates send a page parts of it drawn again, with what its address
// is to ask the next time, and tell it when it changed.
func TestLiveUpdatesSendPartsOfAPage(t *testing.T) {
	srv, _ := newServer(t, nil)
	srv.HandleFunc("GET /live/{id}", func(w http.ResponseWriter, r *http.Request) {
		events, ok := phone.NewEvents(w, 5*time.Second)
		if !ok {
			t.Error("the response cannot be sent in parts")
			return
		}
		events.Parts(map[string]string{"reply": "<p>More & more</p>"}, map[string]string{"progress": "120"})
		events.Waiting()
		events.Changed()
	})
	p := phonetest.Open(t, srv, cookie)
	p.Pair()
	request, _ := http.NewRequest(http.MethodGet, p.Base+"/live/x", nil)
	request.Header.Set("Accept", "text/event-stream")
	response := p.Do(request)
	if response.Header.Get("Content-Type") != "text/event-stream" {
		t.Fatalf("the updates are sent as %q", response.Header.Get("Content-Type"))
	}
	var lines []string
	scanner := bufio.NewScanner(response.Body)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	got := strings.TrimSpace(strings.Join(lines, "\n"))
	want := "retry: 5000\n\nevent: parts\ndata: {\"parts\":{\"reply\":\"\\u003cp\\u003eMore \\u0026 more\\u003c/p\\u003e\"}," +
		"\"query\":{\"progress\":\"120\"}}\n\n: waiting\n\nevent: changed\ndata: {}"
	if got != want {
		t.Fatalf("the updates are\n%s", got)
	}
}
