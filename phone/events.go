package phone

// Live updates: a page whose Page.Live names an address keeps a connection
// to it open while it is shown (server-sent events), and the app sends it
// parts of the page drawn again as what they show changes, or tells it the
// page changed. The page's script (static/base.js) puts each part in place
// of the element with its id, keeping open what was open in it, and asks
// for the whole page again on a change, or says "Changed · Reload" while
// something is typed in it. The connection ends when the phone locks or the
// page is left, and the page opens it again when it is shown.

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// Events is one page's connection for live updates.
type Events struct {
	w       http.ResponseWriter
	flusher http.Flusher
}

// NewEvents starts a connection for live updates, after which the page
// connects again by itself retry after the connection ends; false when the
// response cannot be sent in parts.
func NewEvents(w http.ResponseWriter, retry time.Duration) (*Events, bool) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		return nil, false
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Accel-Buffering", "no")
	fmt.Fprintf(w, "retry: %d\n\n", retry.Milliseconds())
	flusher.Flush()
	return &Events{w: w, flusher: flusher}, true
}

// Parts sends parts of the page drawn again, each HTML by the id of the
// element it replaces the contents of. query are values the page's live
// address is to have when it connects again, such as how far it has been
// sent; nil for none.
func (e *Events) Parts(parts map[string]string, query map[string]string) {
	e.send("parts", struct {
		Parts map[string]string `json:"parts"`
		Query map[string]string `json:"query,omitempty"`
	}{parts, query})
}

// Changed tells the page that what it shows has changed more than its
// parts, so the page is asked for again; the page then ends the connection.
func (e *Events) Changed() { e.send("changed", struct{}{}) }

// Waiting tells the page nothing, which keeps the connection from looking
// idle to anything between it and the PC.
func (e *Events) Waiting() {
	fmt.Fprint(e.w, ": waiting\n\n")
	e.flusher.Flush()
}

func (e *Events) send(event string, data any) {
	encoded, _ := json.Marshal(data)
	fmt.Fprintf(e.w, "event: %s\ndata: %s\n\n", event, encoded)
	e.flusher.Flush()
}
