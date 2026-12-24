package phone_test

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"math"
	"net/http"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/kvit-s/kvit-ui/kvitui/phone"
	"github.com/kvit-s/kvit-ui/kvitui/phone/phonetest"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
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

// brokenWords answers the words in tables' cells that go on in another line.
const brokenWords = `(() => {
  const broken = [];
  for (const cell of document.querySelectorAll('.md th, .md td')) {
    const texts = document.createTreeWalker(cell, NodeFilter.SHOW_TEXT);
    for (let words = texts.nextNode(); words; words = texts.nextNode()) {
      for (const word of words.data.matchAll(/\S+/g)) {
        const range = document.createRange();
        range.setStart(words, word.index);
        range.setEnd(words, word.index + word[0].length);
        if (new Set([...range.getClientRects()].map((line) => line.top)).size > 1) broken.push(word[0]);
      }
    }
  }
  return broken.join(' ');
})()`

// drawnLines, given a selector, answers what each element it finds says, a line
// of the answer each, with a space where the phone goes on in another line, by
// where each character stands.
const drawnLines = `((selector) => [...document.querySelectorAll(selector)].map((each) => {
  const texts = document.createTreeWalker(each, NodeFilter.SHOW_TEXT), range = document.createRange();
  let lines = '', last = null;
  for (let text = texts.nextNode(); text; text = texts.nextNode()) {
    for (let i = 0; i < text.length; i++) {
      range.setStart(text, i);
      range.setEnd(text, i + 1);
      const top = range.getBoundingClientRect().top;
      if (last !== null && Math.abs(top - last) > 2) lines += ' ';
      last = top;
      lines += text.data[i];
    }
  }
  return lines;
}).join('\n'))`

// A quote's first and last blocks add no margin to the quote's own padding,
// and a table wider than the phone keeps its words whole and scrolls sideways
// without widening the page.
func TestQuotesAndWideTablesInAReply(t *testing.T) {
	c := newPC(t, nil)
	page := pageWith(t, c.srv, specimen)
	c.srv.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		c.srv.Render(w, r, page, specimenPage())
	})
	tab := c.visit(t, "/", "")
	if got := tab.Eval(`innerWidth`); got != strconv.Itoa(phonetest.ScreenWide) {
		t.Fatalf("the page is %s points wide, not a phone's %d", got, phonetest.ScreenWide)
	}
	if got := tab.Eval(`[...document.querySelectorAll('.md blockquote')].map((quote) => {
  const box = quote.getBoundingClientRect(), style = getComputedStyle(quote);
  const above = quote.firstElementChild.getBoundingClientRect().top - box.top - parseFloat(style.paddingTop);
  const below = box.bottom - quote.lastElementChild.getBoundingClientRect().bottom - parseFloat(style.paddingBottom);
  return Math.round(above) + ' ' + Math.round(below);
}).join(', ')`); got != "0 0, 0 0" {
		t.Errorf("the empty points above and below what each quote holds are %s", got)
	}
	if got := tab.Eval(brokenWords); got != "" {
		t.Errorf("the table breaks the words %s", got)
	}
	if got := tab.Eval(`(() => { const table = document.querySelector('.md table'); return table.scrollWidth > table.clientWidth; })()`); got != "true" {
		t.Error("the table does not scroll sideways")
	}
	if got := tab.Eval(`document.documentElement.scrollWidth <= innerWidth`); got != "true" {
		t.Error("the page scrolls sideways")
	}
}

// In a table, a long address and a long path written as code break after a
// slash, and a long name without one inside it, so that a table with one more
// column fits the phone. A path that fits its column stays whole, as do the
// words beside it, without making its line taller, and nothing is added to what
// is copied. A part drawn again by a live update is the same.
func TestLongAddressesAndPathsInATableBreak(t *testing.T) {
	const address = "https://example.com/maps/preview/2026/december/stations/walking-distances/index.html"
	const path = "maps/preview/stations/distances_test.go"
	const commit = "https://example.com/commit/0123456789abcdef0123456789abcdef01234567"
	const fits = "maps/static/preview.css"
	const tables = `<table><tr><th>Address</th><th>State</th></tr><tr><td><a href="` + address + `">` + address + `</a></td><td>Published</td></tr></table>` +
		`<table><tr><th>File</th><th>State</th></tr><tr><td><code>` + path + `</code></td><td>Published</td></tr></table>` +
		`<table><tr><th>Commit</th><th>State</th></tr><tr><td><a href="` + commit + `">` + commit + `</a></td><td>Published</td></tr></table>` +
		`<table><tr><th>Part</th><th>What is left to do</th></tr><tr><td>Style</td><td>Add the rule to <code>` + fits + `</code> and draw it again.</td></tr></table>` +
		`<table><tr><td><code>` + fits + `</code> first</td></tr><tr><td>The rule first</td></tr></table>`
	c := newPC(t, nil)
	page := pageWith(t, c.srv, `{{define "content"}}<article class="turn reply"><div class="md" id="reply">{{.Data}}</div></article>{{end}}`)
	c.srv.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		c.srv.Render(w, r, page, phone.Page{Title: "Today", Data: template.HTML(tables)})
	})
	tab := c.visit(t, "/", "")
	for _, drawn := range []string{"opened", "drawn again"} {
		if drawn == "drawn again" {
			again, err := json.Marshal(tables)
			if err != nil {
				t.Fatal(err)
			}
			tab.Eval(`kvitPhone.drawAgain('reply', ` + string(again) + `)`)
		}
		if got := tab.Eval(`[...document.querySelectorAll('.md table')].map((table) => table.scrollWidth - table.clientWidth).join(' ')`); got != "0 0 0 0 0" {
			t.Errorf("%s, the tables are %s points wider than the phone shows", drawn, got)
		}
		lines := strings.Split(tab.Eval(drawnLines+`('.md td :is(a, code)')`), "\n")
		for i, whole := range []string{address, path, commit, fits} {
			if got := strings.ReplaceAll(lines[i], " ", ""); got != whole {
				t.Errorf("%s, %s is written %s", drawn, whole, got)
			}
		}
		for _, line := range slices.Concat(strings.Fields(lines[0]), strings.Fields(lines[1])) {
			if !strings.HasSuffix(line, "/") && !strings.HasSuffix(line, "-") && !strings.HasSuffix(address, line) && !strings.HasSuffix(path, line) {
				t.Errorf("%s, a line ends inside a name: %q", drawn, line)
			}
		}
		if len(strings.Fields(lines[0])) < 2 || len(strings.Fields(lines[1])) < 2 || len(strings.Fields(lines[2])) < 2 || lines[3] != fits {
			t.Errorf("%s, the addresses and paths are drawn as\n%s", drawn, strings.Join(lines, "\n"))
		}
		if got := tab.Eval(`(() => {
  const [code, words] = [...document.querySelectorAll('.md table:last-child tr')].map((row) => row.getBoundingClientRect().height);
  return Math.abs(code - words) < 1;
})()`); got != "true" {
			t.Errorf("%s, a line with a path in it is taller than one without", drawn)
		}
		if got := tab.Eval(`(() => {
  const all = document.getSelection();
  all.selectAllChildren(document.querySelectorAll('.md code')[0]);
  const words = all.toString();
  all.removeAllRanges();
  return words;
})()`); got != path {
			t.Errorf("%s, the path is copied as %q", drawn, got)
		}
	}
}

// A long name in a table breaks after a hyphen, an underscore or a dot, and
// inside a word only where the word is as long as a commit's number. A
// version's number stays whole, and a file's ending stays with what is before
// it unless the name has nowhere else to break. A name under 24 characters
// keeps its column as wide as it is.
func TestLongNamesInATableBreakBetweenTheirWords(t *testing.T) {
	const state, meaning = "Published", "How much of the conversation the agent reads before it answers"
	// drawn is the name's lines on the phone, and narrowest its lines where
	// there is room for none of it, which are all the places it can break at.
	names := []struct{ name, beside, drawn, narrowest string }{
		{
			"projects/maps-ui/planning/2026-12-24-survey-results-plan.md", state,
			"projects/maps-ui/ planning/2026-12-24- survey-results-plan.md",
			"projects/ maps- ui/ planning/ 2026- 12- 24- survey- results- plan.md",
		},
		{
			"ui/screens/stations/chart_comparisons_with_days_test.go", state,
			"ui/screens/stations/ chart_comparisons_with_ days_test.go",
			"ui/ screens/ stations/ chart_ comparisons_ with_ days_ test.go",
		},
		{
			"maps.preview.stations.walking.distances.settings.json", state,
			"maps.preview.stations. walking.distances. settings.json",
			"maps. preview. stations. walking. distances. settings.json",
		},
		{
			"internationalization.conversations", state,
			"internationalization. conversations",
			"internationalization. conversations",
		},
		{
			"0123456789abcdef0123456789abcdef01234567", state,
			"0123456789abcdef01234567 89abcdef01234567",
			"0123456789ab cdef01234567 89abcdef01234567",
		},
		{
			"maps-preview-for-stations-0.12.3-windows-amd64.zip", state,
			"maps-preview-for- stations-0.12.3-windows- amd64.zip",
			"maps- preview- for- stations- 0.12.3- windows- amd64.zip",
		},
		{"max_context_tokens", meaning, "max_context_tokens", "max_context_tokens"},
	}
	var tables strings.Builder
	for _, each := range names {
		tables.WriteString("<table><tr><td><code>" + each.name + "</code></td><td>" + each.beside + "</td></tr></table>")
	}
	c := newPC(t, nil)
	page := pageWith(t, c.srv, `{{define "content"}}<article class="turn reply"><div class="md" id="reply">{{.Data}}</div></article>{{end}}`)
	c.srv.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		c.srv.Render(w, r, page, phone.Page{Title: "Today", Data: template.HTML(tables.String())})
	})
	tab := c.visit(t, "/", "")
	for _, drawn := range []string{"opened", "drawn again"} {
		if drawn == "drawn again" {
			again, err := json.Marshal(tables.String())
			if err != nil {
				t.Fatal(err)
			}
			tab.Eval(`kvitPhone.drawAgain('reply', ` + string(again) + `)`)
		}
		if got := tab.Eval(`[...document.querySelectorAll('.md table')].filter((table) => table.scrollWidth > table.clientWidth).length`); got != "0" {
			t.Errorf("%s, %s of the tables are wider than the phone shows", drawn, got)
		}
		lines := strings.Split(tab.Eval(drawnLines+`('.md code')`), "\n")
		copied := strings.Split(tab.Eval(`[...document.querySelectorAll('.md code')].map((name) => {
  const all = document.getSelection();
  all.selectAllChildren(name);
  const words = all.toString();
  all.removeAllRanges();
  return words;
}).join('\n')`), "\n")
		tab.Eval(`document.querySelectorAll('.md code').forEach((name) => { name.style = 'width: 1px; overflow-wrap: normal'; })`)
		narrowest := strings.Split(tab.Eval(drawnLines+`('.md code')`), "\n")
		for i, each := range names {
			if lines[i] != each.drawn {
				t.Errorf("%s, a name is drawn as %q, want %q", drawn, lines[i], each.drawn)
			}
			if narrowest[i] != each.narrowest {
				t.Errorf("%s, a name can break as %q, want %q", drawn, narrowest[i], each.narrowest)
			}
			if copied[i] != each.name {
				t.Errorf("%s, %s is copied as %q", drawn, each.name, copied[i])
			}
		}
	}
}

// A long path in a table that is neither a link nor code breaks after a slash
// too, of either kind, and is copied as it was written. No other long word
// breaks, and a formula stays as the app draws it, with the words in its cell.
func TestAPlainPathInATableBreaks(t *testing.T) {
	const path, windows = "maps/preview/stations/distances_test.go", `D:\maps\preview\stations\distances_test.go`
	const sentence = "Add the rule to maps/static/preview.css, then draw it."
	const word = "Donaudampfschifffahrtsgesellschaft"
	const formula = `\(\frac{alphabetagamma}{deltaepsilon}/x\) as in ` + path
	const raw = `$$\frac{alphabetagamma}{deltaepsilon}/x$$`
	var tables strings.Builder
	for _, cell := range []string{path, windows, sentence, word, formula, raw, "<code>" + path + `</code> for \(a/b\)`} {
		tables.WriteString("<table><tr><td>" + cell + "</td><td>Published</td></tr></table>")
	}
	c := newPC(t, nil)
	page := pageWith(t, c.srv, `{{define "content"}}<article class="turn reply"><div class="md">{{.Data}}</div></article>{{end}}`)
	c.srv.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		c.srv.Render(w, r, page, phone.Page{Title: "Today", Data: template.HTML(tables.String())})
	})
	tab := c.visit(t, "/", "")
	lines := strings.Split(tab.Eval(drawnLines+`('.md td:first-child')`), "\n")
	for i, want := range []string{"maps/preview/stations/ distances_test.go", `D:\maps\preview\stations\ distances_test.go`} {
		if lines[i] != want {
			t.Errorf("a path is drawn as %q, want %q", lines[i], want)
		}
	}
	if !strings.Contains(lines[2], "maps/static/preview.css,") {
		t.Errorf("a path that fits its column is drawn as %q", lines[2])
	}
	for i, untouched := range []string{word, formula, raw} {
		if got := tab.Eval(`document.querySelectorAll('.md td:first-child')[` + strconv.Itoa(3+i) + `].innerHTML`); got != untouched {
			t.Errorf("%s has become %s", untouched, got)
		}
	}
	if got := tab.Eval(`document.querySelectorAll('.md td:first-child')[6].querySelectorAll('code wbr').length`); got == "0" {
		t.Error("code beside a formula has no place to break")
	}
	for i, whole := range []string{path, windows, sentence} {
		if got := tab.Eval(`(() => {
  const all = document.getSelection();
  all.selectAllChildren(document.querySelectorAll('.md td:first-child')[` + strconv.Itoa(i) + `]);
  const words = all.toString();
  all.removeAllRanges();
  return words;
})()`); got != whole {
			t.Errorf("%s is copied as %q", whole, got)
		}
	}
}

// A link in a table keeps its underline where its words are long enough to
// break, as code too, so that it is told from other code by more than its
// colour. Code and a path that are no link have none.
func TestALongLinkInATableIsUnderlined(t *testing.T) {
	const path = "maps/preview/stations/walking-distances-by-line-and-month.golden.csv"
	const address = "https://example.com/" + path
	cells := []struct {
		what, html       string
		long, underlined bool
	}{
		{"linked code", `<a href="/x"><code>` + path + `</code></a>`, true, true},
		{"linked code in bold", `<a href="/x"><strong><code>` + path + `</code></strong></a>`, true, true},
		{"linked code after words", `<a href="/x">Distances in <code>` + path + `</code></a>`, true, true},
		{"a linked address", `<a href="/x">` + address + `</a>`, true, true},
		{"short linked code", `<a href="/x"><code>base.css</code></a>`, false, true},
		{"code", `<code>` + path + `</code>`, true, false},
		{"a path", path, true, false},
	}
	var tables strings.Builder
	for _, cell := range cells {
		tables.WriteString("<table><tr><td>" + cell.html + "</td><td>Published</td></tr></table>")
	}
	c := newPC(t, nil)
	page := pageWith(t, c.srv, `{{define "content"}}<article class="turn reply"><div class="md">{{.Data}}</div></article>{{end}}`)
	c.srv.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		c.srv.Render(w, r, page, phone.Page{Title: "Today", Data: template.HTML(tables.String())})
	})
	tab := c.visit(t, "/", "")
	// A browser draws an element's underline under what it holds, except
	// through a box of its own (an inline-block) inside it.
	got := strings.Split(tab.Eval(`[...document.querySelectorAll('.md td:first-child')].map((cell) => {
  const texts = document.createTreeWalker(cell, NodeFilter.SHOW_TEXT);
  let all = true;
  while (texts.nextNode()) {
    let under = false;
    for (let each = texts.currentNode.parentElement; each !== cell && !under; each = each.parentElement) {
      const style = getComputedStyle(each);
      under = style.textDecorationLine.includes('underline');
      if (style.display !== 'inline') break;
    }
    all = all && under;
  }
  return !!cell.querySelector('.long-word') + ' ' + all;
}).join('\n')`), "\n")
	for i, cell := range cells {
		if want := fmt.Sprint(cell.long, " ", cell.underlined); got[i] != want {
			t.Errorf("%s: a box of its own and underlined are %s, want %s", cell.what, got[i], want)
		}
	}
}

// A message and a quote that end with a list item's second paragraph have no
// empty strip under it, however deep the item is, and the items above keep
// the space between them.
func TestAListItemsSecondParagraphEndsAReply(t *testing.T) {
	const list = `<ul><li>One<p>its second paragraph</p><ul><li>Two<p class="inner">nested, with a second paragraph</p></li></ul></li>` +
		`<li>Three<p>its second paragraph</p>`
	const flat, nested = list + `</li></ul>`, list + `<ul><li>Four<p>nested at the end</p></li></ul></li></ul>`
	c := newPC(t, nil)
	page := pageWith(t, c.srv, `{{define "content"}}{{range .Data}}<article class="turn reply"><div class="md">{{.}}</div></article>{{end}}{{end}}`)
	c.srv.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		c.srv.Render(w, r, page, phone.Page{Title: "Today", Data: []template.HTML{
			flat, nested, "<blockquote>" + flat + "</blockquote>", "<blockquote>" + nested + "</blockquote>",
			"<blockquote>" + nested + "</blockquote><p>After the quote.</p>",
		}})
	})
	tab := c.visit(t, "/", "")
	if got := tab.Eval(`[...document.querySelectorAll('.turn.reply, .md blockquote')].map((box) => {
  const style = getComputedStyle(box), inside = box.getBoundingClientRect().bottom - parseFloat(style.paddingBottom) - parseFloat(style.borderBottomWidth);
  return Math.round(inside - box.lastElementChild.getBoundingClientRect().bottom);
}).join(' ')`); got != "0 0 0 0 0 0 0 0" {
		t.Errorf("the empty points under what each reply and quote ends with are %s", got)
	}
	if got := tab.Eval(`[...document.querySelectorAll('.inner')].map((words) =>
  Math.round(words.closest('ul').parentElement.nextElementSibling.getBoundingClientRect().top - words.getBoundingClientRect().bottom)).join(' ')`); got != "16 16 16 16 16" {
		t.Errorf("the points between a nested item's second paragraph and the next item are %s", got)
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

// A field for a date and one for a web address are drawn as the other fields
// are: as tall as a finger needs, with their words starting in line.
func TestADateAndAnAddressAreDrawnAsTheOtherFields(t *testing.T) {
	const fields = `{{define "content"}}<form class="compose">
<label class="field"><span>Name</span><input type="text" value="12/12/2022"></label>
<label class="field"><span>Address</span><input type="url" value="12/12/2022"></label>
<label class="field"><span>Date</span><input type="date" value="2022-12-12"></label>
<label class="field"><span>Date</span><input type="date"></label>
</form>{{end}}`
	c := newPC(t, nil)
	page := pageWith(t, c.srv, fields)
	c.srv.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		c.srv.Render(w, r, page, phone.Page{Title: "Today"})
	})
	type box struct{ X, Y, Width, Height float64 }
	var boxes []box
	drawn := c.visit(t, "/", "").Eval(`[...document.querySelectorAll('.field input')].map((field) => {
  const {x, y, width, height} = field.getBoundingClientRect();
  return {x, y, width, height};
})`)
	if err := json.Unmarshal([]byte(drawn), &boxes); err != nil || len(boxes) != 4 {
		t.Fatalf("the fields are %s: %v", drawn, err)
	}
	for i, b := range boxes {
		if b.Height != 44 || b.X != boxes[0].X || b.Width != boxes[0].Width {
			t.Errorf("field %d is %v, and the first is %v, want each 44 points tall and as wide", i+1, b, boxes[0])
		}
	}

	p := phonetest.Open(t, c.srv, cookie)
	p.Pair()
	f, err := os.Open(phonetest.Shoot(t, p, t.TempDir(), []phonetest.Shot{{Name: "fields", Path: "/"}})[tokens.Light][0])
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	picture, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	// wordsAt is how far into a field its first dark dot is, past its outline.
	wordsAt := func(b box) float64 {
		for x := int((b.X + 4) * phonetest.ScreenScale); x < int((b.X+b.Width/2)*phonetest.ScreenScale); x++ {
			for y := int((b.Y + 10) * phonetest.ScreenScale); y < int((b.Y+b.Height-10)*phonetest.ScreenScale); y++ {
				if color.GrayModel.Convert(picture.At(x, y)).(color.Gray).Y < 128 {
					return float64(x)/phonetest.ScreenScale - b.X
				}
			}
		}
		return -1
	}
	want := wordsAt(boxes[0])
	for i, b := range boxes[:3] {
		if got := wordsAt(b); got < 0 || math.Abs(got-want) > 1.5 {
			t.Errorf("the words of field %d start %.1f points into it, and the first's %.1f", i+1, got, want)
		}
	}
}

// Safari on the iPhone draws a date as a button of its own, with its words in
// the middle, until these two rules say otherwise. Chrome does not draw a
// date's words by the second, so the test above cannot tell when it is gone.
func TestADateHasTheRulesSafariNeeds(t *testing.T) {
	srv, _ := newServer(t, nil)
	_, base := phonetest.Open(t, srv, cookie).Get("/base.css")
	for _, rule := range []string{`input[type="date"] { appearance: none; }`, `input::-webkit-date-and-time-value { text-align: left; }`} {
		if !strings.Contains(withoutComments(base), "\n"+rule+"\n") {
			t.Errorf("base.css has no rule %s", rule)
		}
	}
}

// A small button is one size whether a form's or a link drawn as a button,
// and is pressed over a finger's 44 points though it is drawn 32 tall.
func TestASmallButtonIsPressedOverAFingersHeight(t *testing.T) {
	const buttons = `{{define "content"}}<p style="padding: 40px 0">
<a class="button small" href="/open">Open</a>
<button type="button" class="small">Open</button>
<button type="button" class="small secondary">Open</button>
</p>{{end}}`
	c := newPC(t, nil)
	page := pageWith(t, c.srv, buttons)
	c.srv.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		c.srv.Render(w, r, page, phone.Page{Title: "Today"})
	})
	got := c.visit(t, "/", "").Eval(`[...document.querySelectorAll('.small')].map((button) => {
  const box = button.getBoundingClientRect(), middle = box.top + box.height / 2;
  const pressed = [-23, -21, 21, 23].map((off) => document.elementFromPoint(box.left + box.width / 2, middle + off) === button);
  return [box.height, Math.round(box.width * 10) / 10, getComputedStyle(button).fontSize, ...pressed].join(' ');
}).join('\n')`)
	each := strings.Split(got, "\n")
	if len(each) != 3 {
		t.Fatalf("the small buttons are\n%s", got)
	}
	for i, one := range each {
		if one != each[0] || !strings.HasPrefix(one, "32 ") || !strings.HasSuffix(one, " 14px false true true false") {
			t.Errorf("small button %d is %q, want it 32 points tall like the first, with 14 px words, and pressed over 44", i+1, one)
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
