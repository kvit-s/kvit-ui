package phone_test

import (
	"html/template"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/kvit-s/kvit-ui/kvitui/phone"
)

// task is one of the sample app's tasks for today.
type task struct{ ID, Title, Project, Mark, State string }

func tasksForToday() []task {
	return []task{
		{"1", "Answer the agent on phone pages", "kvit-ui", "question", "Asks"},
		{"2", "Review the board layout", "kvit-hub", "running", "Running"},
		{"3", "Release 0.1.9", "kvit-works", "finished", "Done"},
	}
}

// newSample is the least an app writes to serve one page behind the gate
// (docs/phone-pages.md quotes it): the options, the page's content, and
// the handler that draws it.
func newSample(file string, icon []byte) (*phone.Server, error) {
	srv, err := phone.New(phone.Options{
		Name:      "Sample",
		Icon:      icon,
		File:      file,
		Cookie:    "sample_phone",
		FirstPort: 47410,
		HTTPSPort: 8443,
	})
	if err != nil {
		return nil, err
	}
	today := template.Must(srv.Layout().Parse(`{{define "content"}}
<ul class="rows">
  {{- range .Data}}
  <li class="row"><a class="row-link" href="/task/{{.ID}}">
    <span class="mark {{.Mark}}" aria-hidden="true"></span>
    <span class="row-text"><span class="row-title">{{.Title}}</span><span class="row-sub">{{.Project}}</span></span>
    <span class="row-side"><span class="state">{{.State}}</span></span>
  </a></li>
  {{- end}}
</ul>
{{template "allow-notifications" .}}
{{end}}`))
	srv.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		srv.Render(w, r, today, phone.Page{Title: "Today", Sub: "For " + phone.PhoneOf(r).Name, Data: tasksForToday()})
	})
	return srv, nil
}

// An app serves its pages once the owner turns them on in its settings.
func Example() {
	folder, _ := os.UserConfigDir()
	icon, _ := os.ReadFile("icon.png")
	srv, err := newSample(filepath.Join(folder, "Kvit", "Sample", "phone.json"), icon)
	if err != nil {
		log.Fatal(err)
	}
	defer srv.Close()
	srv.SetOn(true)
}
