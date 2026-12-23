package phone

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/kvit-s/kvit-ui/kvitui/internal/filemove"
)

// Schema 1 with a push subscription and a second phone without one.
const schemaOneFile = `{
  "schema": 1,
  "port": 47310,
  "vapid": {"private": "PRIVATE", "public": "PUBLIC"},
  "phones": [
    {"id": "00000001", "name": "iPhone", "token": "0d2f", "pairedAt": "2026-01-01T12:00:00.512Z",
     "lastAt": "2026-12-01T08:00:00.000Z",
     "subscription": {"endpoint": "https://web.push.apple.com/abc", "keys": {"p256dh": "KEY", "auth": "AUTH"}},
     "origin": "https://my-pc.example.ts.net"},
    {"id": "00000002", "name": "Old phone", "token": "99ee", "pairedAt": "2026-11-03T10:00:00.000Z"}
  ]
}`

// Opening and saving a pairing file must preserve every existing field.
func TestSchemaOnePairingsSurviveSave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "phone.json")
	if err := os.WriteFile(path, []byte(schemaOneFile), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := openStore(path, 47310, 47399, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	port, err := s.listenPort()
	if err != nil || port != 47310 {
		t.Fatalf("the port kept is %d: %v", port, err)
	}
	phones := s.list()
	if len(phones) != 2 || phones[0].ID != "00000001" || !phones[0].Notifies || phones[1].Notifies ||
		!phones[0].PairedAt.Equal(time.Date(2026, 1, 1, 12, 0, 0, 512e6, time.UTC)) {
		t.Fatalf("the phones read are %+v", phones)
	}
	if subscribed := s.subscribed(); len(subscribed) != 1 || subscribed[0].subscription.Keys.Auth != "AUTH" ||
		subscribed[0].origin != "https://my-pc.example.ts.net" {
		t.Fatalf("the subscriptions read are %+v", subscribed)
	}
	if vapid, _ := s.keys(); vapid.Private != "PRIVATE" || vapid.Public != "PUBLIC" {
		t.Fatalf("the key pair read is %+v", vapid)
	}

	s.mu.Lock()
	err = s.save()
	s.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	var before, after any
	json.Unmarshal([]byte(schemaOneFile), &before)
	data, _ := os.ReadFile(path)
	json.Unmarshal(data, &after)
	if b, _ := json.Marshal(before); string(b) != func() string { a, _ := json.Marshal(after); return string(a) }() {
		t.Fatalf("written again, the file is\n%s", data)
	}
	if leftover, _ := filepath.Glob(filepath.Join(filepath.Dir(path), ".phone.json-*")); len(leftover) != 0 {
		t.Fatalf("a temporary file was left: %v", leftover)
	}
}

// A file of another schema is not taken for one, and is left as it is.
func TestAFileOfAnotherSchemaIsRefused(t *testing.T) {
	path := filepath.Join(t.TempDir(), "phone.json")
	os.WriteFile(path, []byte(`{"schema": 2}`), 0o600)
	if _, err := openStore(path, 1, 2, time.Now); err == nil || !strings.Contains(err.Error(), "is not a file of phone pages") {
		t.Fatalf("a file of schema 2 was read: %v", err)
	}
}

// A phone's last request is written down at most once an hour, rather than
// with every page.
func TestAPhonesLastRequestIsWrittenHourly(t *testing.T) {
	now := time.Date(2026, 12, 2, 9, 0, 0, 0, time.UTC)
	path := filepath.Join(t.TempDir(), "phone.json")
	s, _ := openStore(path, 1, 2, func() time.Time { return now })
	code, _, _ := s.newCode()
	token, _, err := s.pair(code, "iPhone")
	if err != nil {
		t.Fatal(err)
	}
	written := func() string {
		data, _ := os.ReadFile(path)
		var root fileRoot
		json.Unmarshal(data, &root)
		return root.Phones[0].LastAt
	}
	now = now.Add(30 * time.Minute)
	s.phoneWith(token)
	if written() != "2026-12-02T09:00:00.000Z" {
		t.Fatalf("after half an hour the file says %s", written())
	}
	now = now.Add(31 * time.Minute)
	s.phoneWith(token)
	if written() != "2026-12-02T10:01:00.000Z" {
		t.Fatalf("after an hour the file says %s", written())
	}
}

// What a notification says is cut to what a phone shows, at a character's
// end, and has the app's name for a title it has none of.
func TestANotificationsWordsAreCut(t *testing.T) {
	s := &Server{opts: Options{Name: "Test app"}}
	var payload struct{ Title, Body, URL, Tag string }
	if err := json.Unmarshal(s.payloadOf(Notification{Body: strings.Repeat("é", 400)}), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Title != "Test app" || payload.URL != "/" || payload.Tag != "" {
		t.Fatalf("the notification is %+v", payload)
	}
	if !utf8.ValidString(payload.Body) || len(payload.Body) > bodyMost+len("…") || !strings.HasSuffix(payload.Body, "é…") {
		t.Fatalf("the body is %d bytes: %q", len(payload.Body), payload.Body)
	}
}

// The pairing file is saved when another program holds it for a moment, as
// a virus scanner does on Windows; a folder in its place stands for that.
func TestThePairingFileIsSavedOnceItIsLetGo(t *testing.T) {
	filemove.SetHeldForTesting(func(error) bool { return true })
	t.Cleanup(func() { filemove.SetHeldForTesting(nil) })
	path := filepath.Join(t.TempDir(), "phone.json")
	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatal(err)
	}
	time.AfterFunc(60*time.Millisecond, func() { os.Remove(path) })
	if err := writeAtomically(path, []byte("{}")); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(path); string(data) != "{}" {
		t.Errorf("the file holds %q", data)
	}
}
