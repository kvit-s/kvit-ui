package phone_test

import "github.com/kvit-s/kvit-ui/kvitui/phone"

// specimen is a page with every part kvit-ui's stylesheet draws: rows with
// each mark, a notice, segments, a reply in Markdown as kvit-notes' export
// draws it, a fold, the question card with its options and field for words,
// pictures to add, the buttons, and the message box.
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
        <span class="row-title">{{.Title}}</span>
        <span class="row-sub">{{.Sub}}</span>
        {{- if .Note}}<span class="row-note">{{.Note}}</span>{{end}}
      </span>
      <span class="row-side"><span class="state">{{.State}}</span><time>{{.When}}</time></span>
    </a>
  </li>
  {{- end}}
</ul>
<p class="notice warned">The coordinator on z2win did not answer</p>
<h2 class="section">Agent conversation</h2>
<article class="turn reply">
  <h3 class="turn-head">Turn 14 · Claude Code</h3>
  <details class="fold" data-key="steps">
    <summary>Read 4 files, ran 2 commands</summary>
    <p class="hint">go test ./phone</p>
  </details>
  <div class="md">
    <p>The phone pages now come from <code>kvit-ui/phone</code>. Three things are left:</p>
    <ol><li>Kvit Works switches to the package.</li><li>kvit-hub serves its pages at port 8443.</li><li>The settings section.</li></ol>
    <pre><code>srv.Render(w, r, today, phone.Page{Title: "Today"})</code></pre>
    <blockquote><p>Every colour is a design value.</p></blockquote>
  </div>
</article>
<form class="compose" method="post" action="/answer" data-question="14.1" data-draft="answer">
  <fieldset>
    <legend><span class="chip">Next</span>Kvit Works is next. Start it now?</legend>
    <label class="option"><input type="radio" name="answer" value="start" checked>
      <span><strong>Start the switch</strong><span class="option-note">A track in kvit-works with the brief.</span></span></label>
    <label class="option"><input type="radio" name="answer" value="wait">
      <span><strong>Wait for kvit-hub</strong><span class="option-note">Its pages first, then Kvit Works.</span></span></label>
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
<form class="compose" method="post" action="/message" data-draft="message">
  <label class="field"><span>Message</span><textarea name="text" rows="3" data-draft-field="text"></textarea></label>
  <button type="submit" data-busy="Sending…">Send</button>
</form>
{{- end}}
{{template "allow-notifications" .}}
<button type="button" class="go-to" data-go-to aria-label="Go to question" hidden>Question</button>
{{end}}`

type specimenRow struct{ Link, Mark, Title, Sub, Note, State, When string }

func specimenPage() phone.Page {
	return phone.Page{Title: "Today", Sub: "Wednesday 2 December", Said: "Answered", Listing: true,
		Tabs: []phone.Tab{{Label: "Waiting", Link: "/waiting", Count: 3}, {Label: "Today", Link: "/", Current: true},
			{Label: "Projects", Link: "/projects"}},
		Data: struct{ Rows []specimenRow }{[]specimenRow{
			{"/c/1", "question", "Phone pages in kvit-ui", "kvit-ui · track phone-pages", "Kvit Works is next. Start it now?", "Asks", "2 min"},
			{"/c/2", "running", "Board layout", "kvit-hub · main", "", "Running", "now"},
			{"/c/3", "finished", "Release 0.1.9", "kvit-works · main", "", "Finished", "1 h"},
			{"/c/4", "failed", "Cross builds", "kvit-notes · track macos", "go vet failed", "Failed", "3 h"},
			{"/c/5", "question read", "Plan for December", "kvit-hub · track planning", "", "Read", "1 d"},
		}}}
}
