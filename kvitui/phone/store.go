package phone

// What the pages keep between runs, in a file the app names (phone.json
// beside its settings file, for example):
//
//	{"schema": 1, "port": 47310,
//	 "vapid": {"private": "…", "public": "…"},
//	 "phones": [{"id": "00000001", "name": "iPhone", "token": "<SHA-256 of the cookie, hex>",
//	             "pairedAt": "2026-01-01T12:00:00.000Z", "lastAt": "…",
//	             "subscription": {"endpoint": "…", "keys": {"p256dh": "…", "auth": "…"}},
//	             "origin": "https://my-pc.example.ts.net"}]}
//
// The port is chosen once, so the address Tailscale passes requests to
// stays the same. The token a phone was given is kept only as its digest,
// so the file names no phone's key. The key pair notifications are signed
// with (VAPID) is made the first time a phone asks for it, and each phone's
// subscription is what its browser gave when the owner allowed
// notifications there. Preserve these fields when reading and writing
// schema 1 so that existing phones stay paired.

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/kvit-s/kvit-ui/kvitui/internal/filemove"
	"github.com/kvit-s/kvit-ui/kvitui/phone/webpush"
)

// storeSchema is the file's schema number.
const storeSchema = 1

// CodeLifetime is how long a pairing code is good for, and codeTries how
// many wrong codes void it: a code is eight letters, and every device on the
// owner's Tailscale network can reach the pairing page.
const (
	CodeLifetime = 10 * time.Minute
	codeTries    = 5
)

// codeAlphabet is what a pairing code is written in: capital letters and
// digits without the ones read as each other (0 and O, 1, I and L).
// codeLength is how many it has; it is shown with a dash in the middle.
const (
	codeAlphabet = "23456789ABCDEFGHJKMNPQRSTUVWXYZ"
	codeLength   = 8
)

// lastAtEvery is how often a phone's last request is written down: each
// request would otherwise write the file.
const lastAtEvery = time.Hour

// Phone is a phone paired with the pages, as the app's settings list it.
type Phone struct {
	ID, Name string
	PairedAt time.Time
	LastAt   time.Time
	// Notifies is whether the phone allowed notifications.
	Notifies bool
}

type phoneRecord struct {
	id, name, token string
	pairedAt        time.Time
	lastAt          time.Time
	written         time.Time // when lastAt was last written
	subscription    *webpush.Subscription
	origin          string
}

func (p *phoneRecord) public() Phone {
	return Phone{ID: p.id, Name: p.name, PairedAt: p.pairedAt, LastAt: p.lastAt, Notifies: p.subscription != nil}
}

// store is the file and the pairing code waiting, safe to use from the
// request goroutines.
type store struct {
	path                string
	firstPort, lastPort int
	now                 func() time.Time

	mu     sync.Mutex
	port   int
	vapid  webpush.VAPID
	phones []*phoneRecord
	code   *pairingCode
}

type pairingCode struct {
	shown, normalised string
	expires           time.Time
	failures          int
}

// fileRoot, filePhone and fileSubscription are the file as JSON.
type fileRoot struct {
	Schema int            `json:"schema"`
	Port   int            `json:"port"`
	VAPID  *webpush.VAPID `json:"vapid,omitempty"`
	Phones []filePhone    `json:"phones"`
}

type filePhone struct {
	ID           string                `json:"id"`
	Name         string                `json:"name"`
	Token        string                `json:"token"`
	PairedAt     string                `json:"pairedAt"`
	LastAt       string                `json:"lastAt,omitempty"`
	Subscription *webpush.Subscription `json:"subscription,omitempty"`
	Origin       string                `json:"origin,omitempty"`
}

// openStore reads the file at path; a file not there is an empty one.
func openStore(path string, firstPort, lastPort int, now func() time.Time) (*store, error) {
	s := &store{path: path, firstPort: firstPort, lastPort: lastPort, now: now}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	var root fileRoot
	if err := json.Unmarshal(data, &root); err != nil || root.Schema != storeSchema {
		return nil, errors.New(path + " is not a file of phone pages this program reads")
	}
	s.port = root.Port
	if root.VAPID != nil {
		s.vapid = *root.VAPID
	}
	for _, o := range root.Phones {
		p := &phoneRecord{id: o.ID, name: o.Name, token: o.Token, origin: o.Origin,
			pairedAt: parseTime(o.PairedAt), lastAt: parseTime(o.LastAt)}
		p.written = p.lastAt
		if o.Subscription != nil && o.Subscription.Endpoint != "" {
			p.subscription = o.Subscription
		}
		if p.id != "" && p.token != "" {
			s.phones = append(s.phones, p)
		}
	}
	return s, nil
}

// save writes the file through a temporary file renamed into place, so that
// a crash leaves the old file or the new one; the caller holds mu.
func (s *store) save() error {
	root := fileRoot{Schema: storeSchema, Port: s.port, Phones: []filePhone{}}
	if s.vapid.Private != "" {
		vapid := s.vapid
		root.VAPID = &vapid
	}
	for _, p := range s.phones {
		root.Phones = append(root.Phones, filePhone{ID: p.id, Name: p.name, Token: p.token,
			PairedAt: isoTime(p.pairedAt), LastAt: isoTime(p.lastAt), Subscription: p.subscription, Origin: p.origin})
	}
	var b bytes.Buffer
	encoder := json.NewEncoder(&b)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(root); err != nil {
		return err
	}
	return writeAtomically(s.path, b.Bytes())
}

// writeAtomically replaces the file at path with data: written to a
// temporary file in the same folder, flushed to the disk, and renamed over
// the file, which on Windows another program may hold for a moment. The folder is made if it is not there, readable by its owner
// alone, since the file holds the key notifications are signed with.
func writeAtomically(path string, data []byte) error {
	folder := filepath.Dir(path)
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return err
	}
	temporary, err := os.CreateTemp(folder, "."+filepath.Base(path)+"-*")
	if err != nil {
		return err
	}
	_, writeErr := temporary.Write(data)
	syncErr := temporary.Sync()
	closeErr := temporary.Close()
	if err := errors.Join(writeErr, syncErr, closeErr); err != nil {
		os.Remove(temporary.Name())
		return err
	}
	if err := filemove.Rename(temporary.Name(), path); err != nil {
		os.Remove(temporary.Name())
		return err
	}
	return nil
}

// listenPort is the port the pages are listened on: the one kept, or the
// first free one of the app's range, which is then kept.
func (s *store) listenPort() (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.port != 0 {
		return s.port, nil
	}
	for port := s.firstPort; port <= s.lastPort; port++ {
		l, err := net.Listen("tcp", "127.0.0.1:"+strconv.Itoa(port))
		if err != nil {
			continue
		}
		l.Close()
		s.port = port
		return port, s.save()
	}
	return 0, noFreePort(s.firstPort, s.lastPort, runtime.GOOS)
}

// noFreePort is the error when every port of the app's range is taken, which
// the app's settings show; goos is runtime.GOOS.
func noFreePort(first, last int, goos string) error {
	return errors.New("no port from " + strconv.Itoa(first) + " to " + strconv.Itoa(last) +
		" is free on this " + computerName(goos))
}

// computerName is what the words a person reads call the computer: a Mac on
// macOS ("darwin"), a PC on the other systems. goos is runtime.GOOS.
func computerName(goos string) string {
	if goos == "darwin" {
		return "Mac"
	}
	return "PC"
}

// newCode is a pairing code for a phone, valid once until it expires; it
// replaces the one before.
func (s *store) newCode() (string, time.Time, error) {
	shown, err := randomCode()
	if err != nil {
		return "", time.Time{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	expires := s.now().Add(CodeLifetime)
	s.code = &pairingCode{shown: shown, normalised: normaliseCode(shown), expires: expires}
	return shown, expires, nil
}

// randomCode is eight characters of codeAlphabet with a dash in the middle,
// "K7QM-3RXA".
func randomCode() (string, error) {
	var b strings.Builder
	limit := big.NewInt(int64(len(codeAlphabet)))
	for i := 0; i < codeLength; i++ {
		if i == codeLength/2 {
			b.WriteByte('-')
		}
		n, err := rand.Int(rand.Reader, limit)
		if err != nil {
			return "", err
		}
		b.WriteByte(codeAlphabet[n.Int64()])
	}
	return b.String(), nil
}

// normaliseCode is a code as typed made into its characters alone: capital
// letters, without the dash or spaces. It is "" for something that is not a
// code.
func normaliseCode(code string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(code) {
		switch {
		case r == '-' || r == ' ':
		case strings.ContainsRune(codeAlphabet, r):
			b.WriteRune(r)
		default:
			return ""
		}
	}
	if b.Len() != codeLength {
		return ""
	}
	return b.String()
}

// waitingCode is the code waiting and when it expires; "" when none does.
func (s *store) waitingCode() (string, time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.code == nil || !s.now().Before(s.code.expires) {
		return "", time.Time{}
	}
	return s.code.shown, s.code.expires
}

// errCode is a code that is not the one waiting, or no code waits.
var errCode = errors.New("not the code the PC shows")

// pair takes a phone's code: the right one pairs the phone under name, and
// answers the token its cookie keeps. A wrong one counts against the code,
// which codeTries void.
func (s *store) pair(code, name string) (string, *phoneRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.code == nil || !s.now().Before(s.code.expires) {
		s.code = nil
		return "", nil, errCode
	}
	if subtle.ConstantTimeCompare([]byte(normaliseCode(code)), []byte(s.code.normalised)) != 1 {
		s.code.failures++
		if s.code.failures >= codeTries {
			s.code = nil
		}
		return "", nil, errCode
	}
	s.code = nil
	secret := make([]byte, 32)
	id := make([]byte, 4)
	rand.Read(secret)
	rand.Read(id)
	token := base64.RawURLEncoding.EncodeToString(secret)
	if name == "" {
		name = "Phone"
	}
	p := &phoneRecord{id: hex.EncodeToString(id), name: name, token: digest(token), pairedAt: s.now(),
		lastAt: s.now(), written: s.now()}
	s.phones = append(s.phones, p)
	if err := s.save(); err != nil {
		s.phones = s.phones[:len(s.phones)-1]
		return "", nil, err
	}
	return token, p, nil
}

// digest is the SHA-256 of a token, in hex, as the file keeps it.
func digest(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// phoneWith is the phone whose cookie holds token, nil for none; the time
// it asked is kept.
func (s *store) phoneWith(token string) *Phone {
	if token == "" {
		return nil
	}
	want := digest(token)
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, p := range s.phones {
		if subtle.ConstantTimeCompare([]byte(p.token), []byte(want)) == 1 {
			p.lastAt = s.now()
			if p.lastAt.Sub(p.written) >= lastAtEvery {
				p.written = p.lastAt
				_ = s.save()
			}
			phone := p.public()
			return &phone
		}
	}
	return nil
}

// list is the phones paired, in the order they were.
func (s *store) list() []Phone {
	s.mu.Lock()
	defer s.mu.Unlock()
	var list []Phone
	for _, p := range s.phones {
		list = append(list, p.public())
	}
	return list
}

// unpair forgets the phone with id; its cookie lets it in no more.
func (s *store) unpair(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, p := range s.phones {
		if p.id == id {
			s.phones = append(s.phones[:i], s.phones[i+1:]...)
			return s.save()
		}
	}
	return nil
}

// keys is the key pair notifications are signed with, made the first time.
func (s *store) keys() (webpush.VAPID, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.vapid.Private != "" {
		return s.vapid, nil
	}
	vapid, err := webpush.NewVAPID()
	if err != nil {
		return webpush.VAPID{}, err
	}
	s.vapid = vapid
	return vapid, s.save()
}

// subscribe keeps what the phone's browser gave when notifications were
// allowed there, and the pages' address it gave it from; nil forgets it.
func (s *store) subscribe(id string, subscription *webpush.Subscription, origin string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, p := range s.phones {
		if p.id == id {
			p.subscription, p.origin = subscription, origin
			return s.save()
		}
	}
	return nil
}

// subscribed are the phones that allowed notifications, each with its
// subscription and the address it was given from.
func (s *store) subscribed() []phoneRecord {
	s.mu.Lock()
	defer s.mu.Unlock()
	var list []phoneRecord
	for _, p := range s.phones {
		if p.subscription != nil {
			list = append(list, *p)
		}
	}
	return list
}

// forgetSubscription forgets a subscription the push service says has
// ended, unless the phone has given another since.
func (s *store) forgetSubscription(id, endpoint string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, p := range s.phones {
		if p.id == id && p.subscription != nil && p.subscription.Endpoint == endpoint {
			p.subscription = nil
			_ = s.save()
		}
	}
}

// isoTime is t as the file keeps times, in UTC to the millisecond,
// "2026-01-01T12:00:00.000Z"; "" for none.
func isoTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format("2006-01-02T15:04:05.000Z07:00")
}

// parseTime reads a time the file keeps; the zero time for none.
func parseTime(value string) time.Time {
	t, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return time.Time{}
	}
	return t
}
