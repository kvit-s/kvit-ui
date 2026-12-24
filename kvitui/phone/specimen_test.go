package phone_test

import (
	"html/template"

	"github.com/kvit-s/kvit-ui/kvitui/phone"
)

// calendarMark and boardMark are drawings for before a title, a page's
// (Page.Mark) or a row's, in the title's colour.
const calendarMark = `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round">` +
	`<rect x="3" y="5" width="18" height="16" rx="2"/><path d="M3 10h18M8 2v5M16 2v5"/></svg>`
const boardMark = `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linejoin="round">` +
	`<rect x="3" y="3" width="18" height="18" rx="2"/><path d="M9 3v18M15 3v18"/></svg>`

// specimen is a page with every part kvit-ui's stylesheet draws: rows with
// each mark, two of them with a drawing before the title, a notice, segments,
// a reply in Markdown with a quote that holds a list, a wide table and code, a
// fold, the question card with its options and field for words, pictures to
// add, the buttons and the small ones, a date and a web address, and the
// message box.
const specimen = `{{define "content"}}{{with .Data}}
<nav class="segments" aria-label="Views">
  <a href="/" aria-current="page">Today</a><a href="/week">This week</a><a href="/later">Later</a>
</nav>
<ul class="rows">
  {{- range .Rows}}
  <li class="row" data-tag="{{.Link}}">
    <a class="row-link" href="{{.Link}}">
      <span class="mark {{.Mark}}" aria-hidden="true"></span>
      <span class="row-text">
        <span class="row-title">{{with .Drawing}}<span class="title-mark" aria-hidden="true">{{.}}</span>{{end}}{{.Title}}</span>
        <span class="row-sub">{{.Sub}}</span>
        {{- if .Note}}<span class="row-note">{{.Note}}</span>{{end}}
      </span>
      <span class="row-side"><span class="state">{{.State}}</span><time>{{.When}}</time></span>
    </a>
  </li>
  {{- end}}
</ul>
<p class="notice warned">The build server did not respond</p>
<h2 class="section">Map preview</h2>
<article class="turn reply">
  <h3 class="turn-head">Preview build</h3>
  <details class="fold" data-key="steps">
    <summary>Build details</summary>
    <p class="hint">go test ./maps</p>
  </details>
  <div class="md">
    <p>The new map is ready in <code>preview</code>. Check these details before publishing it.</p>
    <ol><li>Station labels</li><li>Route colours</li><li>Walking distances</li></ol>
    <pre><code>drawMap(routes, stations)</code></pre>
    <blockquote><p>Label every route with its number.</p></blockquote>
    <p>The plan for the release says:</p>
    <blockquote><p>Two things are left before the map is <strong>published</strong>:</p>
    <ol><li>Sign the Windows installer.</li><li>Write the page people download it from.</li></ol>
    <table><tr><th>Milestone</th><th>My time</th><th>Agent time</th><th>Waits on</th><th>ETA</th></tr>
    <tr><td>Installer for Windows</td><td>3 h</td><td>12 h</td><td>Signing certificate</td><td>15 Jan</td></tr></table>
    <pre><code>./build.sh --cross</code></pre></blockquote>
  </div>
</article>
<form class="compose" method="post" action="/answer" data-question="14.1" data-draft="answer">
  <fieldset>
    <legend><span class="chip">Next</span>Which map should appear first?</legend>
    <label class="option"><input type="radio" name="answer" value="centre" checked>
      <span><strong>City centre</strong><span class="option-note">Show stops within walking distance.</span></span></label>
    <label class="option"><input type="radio" name="answer" value="network">
      <span><strong>Full network</strong><span class="option-note">Include the suburban routes.</span></span></label>
    <textarea name="words" rows="2" placeholder="Answer in words" data-draft-field="words"></textarea>
  </fieldset>
  <label class="pictures"><span>Add pictures</span><input type="file" name="pictures" accept="image/*" multiple></label>
  <button type="submit" data-busy="Answering…">Answer</button>
</form>
<p class="actions">
  <a class="button secondary" href="/project">Project</a>
  <button type="button" class="quiet">Dismiss</button>
  <button type="button" class="danger">Stop</button>
</p>
<p class="actions">
  <a class="button small secondary" href="/map">Open map</a>
  <button type="button" class="small">Publish</button>
</p>
<form class="compose" method="post" action="/release">
  <label class="field"><span>Release on</span><input type="date" name="on" value="2026-12-24"></label>
  <label class="field"><span>Web address</span><input type="url" name="address" value="https://example.com/maps"></label>
</form>
<form class="compose" method="post" action="/message" data-draft="message">
  <label class="field"><span>Message</span><textarea name="text" rows="3" data-draft-field="text"></textarea></label>
  <button type="submit" data-busy="Sending…">Send</button>
</form>
{{- end}}
{{template "allow-notifications" .}}
<button type="button" class="go-to" data-go-to aria-label="Go to question" hidden>Question</button>
{{end}}`

type specimenRow struct {
	Link, Mark, Title, Sub, Note, State, When string
	Drawing                                   template.HTML
}

func specimenPage() phone.Page {
	return phone.Page{Title: "Today", Mark: calendarMark, Sub: "Wednesday 2 December", Said: "Answered", Listing: true,
		Tabs: []phone.Tab{{Label: "Waiting", Link: "/waiting", Count: 3}, {Label: "Today", Link: "/", Current: true},
			{Label: "Projects", Link: "/projects"}},
		Data: struct{ Rows []specimenRow }{[]specimenRow{
			{"/c/1", "question", "Map layout", "Atlas · preview", "Which map should appear first?", "Asks", "2 min", ""},
			{"/c/2", "running", "Board layout", "Planner · main", "", "Running", "now", boardMark},
			{"/c/3", "finished", "Release 0.1.9", "Ledger · main", "", "Finished", "1 h", ""},
			{"/c/4", "failed", "Build for macOS", "Atlas · macOS", "go vet failed", "Failed", "3 h", ""},
			{"/c/5", "question read", "Plan for December", "Planner · calendar", "", "Read", "1 d", calendarMark},
		}}}
}
