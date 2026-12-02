package webpush

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"
)

// The example of RFC 8291, section 5, with the intermediate values of its
// Appendix A, copied from https://www.rfc-editor.org/rfc/rfc8291.txt with
// the line breaks and spaces inside each value removed.
const (
	rfcPlaintext  = "When I grow up, I want to be a watermelon"
	rfcPlaintextB = "V2hlbiBJIGdyb3cgdXAsIEkgd2FudCB0byBiZSBhIHdhdGVybWVsb24"
	rfcASPublic   = "BP4z9KsN6nGRTbVYI_c7VJSPQTBtkgcy27mlmlMoZIIgDll6e3vCYLocInmYWAmS6TlzAC8wEqKK6PBru3jl7A8"
	rfcASPrivate  = "yfWPiYE-n46HLnH0KqZOF1fJJU3MYrct3AELtAQ-oRw"
	rfcUAPublic   = "BCVxsr7N_eNgVRqvHtD0zTZsEc6-VV-JvLexhqUzORcxaOzi6-AYWXvTBHm4bjyPjs7Vd8pZGH6SRpkNtoIAiw4"
	rfcUAPrivate  = "q1dXpw3UpT5VOmu_cf_v6ih07Aems3njxI-JWgLcM94"
	rfcSalt       = "DGv6ra1nlYgDCS1FRnbzlw"
	rfcAuth       = "BTBZMqHH6r4Tts7J_aSIgg"
	rfcSecret     = "kyrL1jIIOHEzg3sM2ZWRHDRB62YACZhhSlknJ672kSs"
	rfcCEK        = "oIhVW04MRdy2XN9CiKLxTg"
	rfcNonce      = "4h_95klXJ5E_qnoN"
	rfcBody       = "DGv6ra1nlYgDCS1FRnbzlwAAEABBBP4z9KsN6nGRTbVYI_c7VJSPQTBtkgcy27ml" +
		"mlMoZIIgDll6e3vCYLocInmYWAmS6TlzAC8wEqKK6PBru3jl7A_yl95bQpu6cVPT" +
		"pK4Mqgkf1CXztLVBSt2Ks3oZwbuwXPXLWyouBWLVWGNWQexSgSxsj_Qulcy4a-fN"
)

func mustDecode(t *testing.T, s string) []byte {
	t.Helper()
	data, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		t.Fatalf("decoding %q: %v", s, err)
	}
	return data
}

func subscription(endpoint string, uaPublic, auth []byte) Subscription {
	var sub Subscription
	sub.Endpoint = endpoint
	sub.Keys.P256dh = base64.RawURLEncoding.EncodeToString(uaPublic)
	sub.Keys.Auth = base64.RawURLEncoding.EncodeToString(auth)
	return sub
}

func TestEncryptMakesRFC8291sExample(t *testing.T) {
	if got := string(mustDecode(t, rfcPlaintextB)); got != rfcPlaintext {
		t.Fatalf("the RFC's plaintext is %q, not %q", got, rfcPlaintext)
	}
	asPrivate, err := ecdh.P256().NewPrivateKey(mustDecode(t, rfcASPrivate))
	if err != nil {
		t.Fatal(err)
	}
	if got := asPrivate.PublicKey().Bytes(); !bytes.Equal(got, mustDecode(t, rfcASPublic)) {
		t.Fatal("the RFC's application server public key is not its private key's")
	}
	uaPublic := mustDecode(t, rfcUAPublic)
	auth := mustDecode(t, rfcAuth)
	salt := mustDecode(t, rfcSalt)

	// The intermediate values first, so a difference shows which step has it.
	uaKey, err := ecdh.P256().NewPublicKey(uaPublic)
	if err != nil {
		t.Fatal(err)
	}
	secret, err := asPrivate.ECDH(uaKey)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(secret, mustDecode(t, rfcSecret)) {
		t.Errorf("the ECDH secret is %x, not the RFC's", secret)
	}
	cek, nonce, err := contentKeys(secret, auth, uaPublic, asPrivate.PublicKey().Bytes(), salt)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(cek, mustDecode(t, rfcCEK)) {
		t.Errorf("the content encryption key is %x, not the RFC's", cek)
	}
	if !bytes.Equal(nonce, mustDecode(t, rfcNonce)) {
		t.Errorf("the nonce is %x, not the RFC's", nonce)
	}

	body, err := encrypt(subscription("https://push.example.net/push/JzLQ3raZJfFBR0aqvOMsLrt54w4rJUsV", uaPublic, auth),
		[]byte(rfcPlaintext), salt, asPrivate)
	if err != nil {
		t.Fatal(err)
	}
	if want := mustDecode(t, rfcBody); !bytes.Equal(body, want) {
		t.Fatalf("the body is\n%s\nnot the RFC's\n%s", base64.RawURLEncoding.EncodeToString(body), rfcBody)
	}

	// The user agent's side of the example reads the body back.
	uaPrivate, err := ecdh.P256().NewPrivateKey(mustDecode(t, rfcUAPrivate))
	if err != nil {
		t.Fatal(err)
	}
	plain, err := decryptAsBrowser(body, uaPrivate, auth)
	if err != nil {
		t.Fatal(err)
	}
	if string(plain) != rfcPlaintext {
		t.Fatalf("decrypted %q", plain)
	}
}

// decryptAsBrowser reads a body as the browser does, written from RFC 8291's
// pseudocode (section 3.4) with HMAC-SHA-256 steps rather than the package's
// own derivation, so the round trip checks one against the other.
func decryptAsBrowser(body []byte, uaPrivate *ecdh.PrivateKey, auth []byte) ([]byte, error) {
	if len(body) < 21 {
		return nil, errors.New("shorter than a header")
	}
	salt := body[:16]
	rs := binary.BigEndian.Uint32(body[16:20])
	idlen := int(body[20])
	if rs != 4096 || idlen != 65 || len(body) < 21+idlen {
		return nil, errors.New("rs " + strconv.Itoa(int(rs)) + ", idlen " + strconv.Itoa(idlen))
	}
	asPublic := body[21 : 21+idlen]
	record := body[21+idlen:]
	if len(record) > int(rs) {
		return nil, errors.New("the record is longer than rs")
	}
	asKey, err := ecdh.P256().NewPublicKey(asPublic)
	if err != nil {
		return nil, err
	}
	secret, err := uaPrivate.ECDH(asKey)
	if err != nil {
		return nil, err
	}
	mac := func(key []byte, data ...[]byte) []byte {
		h := hmac.New(sha256.New, key)
		for _, d := range data {
			h.Write(d)
		}
		return h.Sum(nil)
	}
	prkKey := mac(auth, secret)
	keyInfo := append(append([]byte("WebPush: info\x00"), uaPrivate.PublicKey().Bytes()...), asPublic...)
	ikm := mac(prkKey, keyInfo, []byte{1})
	prk := mac(salt, ikm)
	cek := mac(prk, []byte("Content-Encoding: aes128gcm\x00"), []byte{1})[:16]
	nonce := mac(prk, []byte("Content-Encoding: nonce\x00"), []byte{1})[:12]
	block, err := aes.NewCipher(cek)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	plain, err := gcm.Open(nil, nonce, record, nil)
	if err != nil {
		return nil, err
	}
	end := len(plain) - 1
	for end >= 0 && plain[end] == 0 {
		end--
	}
	if end < 0 || plain[end] != 0x02 {
		return nil, errors.New("no 0x02 delimiter")
	}
	return plain[:end], nil
}

// browser is a subscription's keys as the browser keeps them.
type browser struct {
	private *ecdh.PrivateKey
	auth    []byte
}

func newBrowser(t *testing.T) browser {
	t.Helper()
	private, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	auth := make([]byte, 16)
	rand.Read(auth)
	return browser{private, auth}
}

func (b browser) subscription(endpoint string) Subscription {
	return subscription(endpoint, b.private.PublicKey().Bytes(), b.auth)
}

func TestEncryptRoundTrips(t *testing.T) {
	b := newBrowser(t)
	sub := b.subscription("https://web.push.apple.com/QGuQyavXutnMH-example")
	largest := bytes.Repeat([]byte("x"), MaxPlaintext)
	for _, plaintext := range [][]byte{nil, []byte("Kvit Works\nA question is waiting"), largest} {
		body, err := Encrypt(sub, plaintext)
		if err != nil {
			t.Fatalf("%d bytes: %v", len(plaintext), err)
		}
		if want := 86 + len(plaintext) + 1 + 16; len(body) != want {
			t.Errorf("%d bytes make a body of %d, not %d", len(plaintext), len(body), want)
		}
		got, err := decryptAsBrowser(body, b.private, b.auth)
		if err != nil {
			t.Fatalf("%d bytes: %v", len(plaintext), err)
		}
		if !bytes.Equal(got, plaintext) {
			t.Fatalf("%d bytes came back as %d", len(plaintext), len(got))
		}
	}
	body, err := Encrypt(sub, largest)
	if err != nil {
		t.Fatal(err)
	}
	if len(body) != 4096 {
		t.Errorf("the largest payload makes a body of %d bytes, not 4096", len(body))
	}
	if _, err := Encrypt(sub, append(largest, 'x')); err == nil {
		t.Error("a payload one byte too long was encrypted")
	}

	// Each message has a salt and an ephemeral key of its own.
	first, _ := Encrypt(sub, []byte("same"))
	second, _ := Encrypt(sub, []byte("same"))
	if bytes.Equal(first[:16], second[:16]) {
		t.Error("two messages have the same salt")
	}
	if bytes.Equal(first[21:86], second[21:86]) {
		t.Error("two messages have the same ephemeral key")
	}
}

func TestEncryptTakesPaddedKeysAndRefusesBadOnes(t *testing.T) {
	b := newBrowser(t)
	padded := b.subscription("https://web.push.apple.com/x")
	padded.Keys.P256dh = base64.URLEncoding.EncodeToString(b.private.PublicKey().Bytes())
	padded.Keys.Auth = base64.URLEncoding.EncodeToString(b.auth)
	if !strings.HasSuffix(padded.Keys.P256dh, "=") || !strings.HasSuffix(padded.Keys.Auth, "=") {
		t.Fatal("the padded keys have no padding")
	}
	body, err := Encrypt(padded, []byte("padded"))
	if err != nil {
		t.Fatal(err)
	}
	if got, err := decryptAsBrowser(body, b.private, b.auth); err != nil || string(got) != "padded" {
		t.Fatalf("decrypted %q, %v", got, err)
	}

	for name, change := range map[string]func(*Subscription){
		"short auth":         func(s *Subscription) { s.Keys.Auth = base64.RawURLEncoding.EncodeToString(b.auth[:8]) },
		"auth not base64url": func(s *Subscription) { s.Keys.Auth = "a+b/c" },
		"p256dh not a point": func(s *Subscription) { s.Keys.P256dh = base64.RawURLEncoding.EncodeToString(make([]byte, 65)) },
		"no p256dh":          func(s *Subscription) { s.Keys.P256dh = "" },
	} {
		sub := b.subscription("https://web.push.apple.com/x")
		change(&sub)
		if _, err := Encrypt(sub, []byte("x")); err == nil {
			t.Errorf("%s: encrypted", name)
		}
	}
}

// parsedToken is an Authorization header's parts, after its signature has
// been checked with the public key it names.
type parsedToken struct {
	header map[string]any
	claims map[string]any
	key    string
}

func parseAuthorization(t *testing.T, value string) parsedToken {
	t.Helper()
	rest, ok := strings.CutPrefix(value, "vapid t=")
	if !ok {
		t.Fatalf("not the vapid scheme: %q", value)
	}
	token, key, ok := strings.Cut(rest, ", k=")
	if !ok {
		t.Fatalf("no k= in %q", value)
	}
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		t.Fatalf("a token of %d parts", len(parts))
	}
	var parsed parsedToken
	parsed.key = key
	if err := json.Unmarshal(mustDecode(t, parts[0]), &parsed.header); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(mustDecode(t, parts[1]), &parsed.claims); err != nil {
		t.Fatal(err)
	}
	signature := mustDecode(t, parts[2])
	if len(signature) != 64 {
		t.Fatalf("a signature of %d bytes, not R and S of 32", len(signature))
	}
	public, err := ecdsa.ParseUncompressedPublicKey(elliptic.P256(), mustDecode(t, key))
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	r := new(big.Int).SetBytes(signature[:32])
	s := new(big.Int).SetBytes(signature[32:])
	if !ecdsa.Verify(public, digest[:], r, s) {
		t.Fatal("the signature does not verify with k")
	}
	return parsed
}

func TestAuthorizationIsASignedToken(t *testing.T) {
	v, err := NewVAPID()
	if err != nil {
		t.Fatal(err)
	}
	expiry := time.Now().Add(12 * time.Hour)
	value, err := v.Authorization("https://web.push.apple.com/QGuQyavXutnMH-example", "mailto:owner@example.com", expiry)
	if err != nil {
		t.Fatal(err)
	}
	token := parseAuthorization(t, value)
	if token.key != v.Public {
		t.Errorf("k is %q, not the pair's public key %q", token.key, v.Public)
	}
	if want := map[string]any{"typ": "JWT", "alg": "ES256"}; !reflect.DeepEqual(token.header, want) {
		t.Errorf("the header is %v", token.header)
	}
	want := map[string]any{
		"aud": "https://web.push.apple.com",
		"exp": float64(expiry.Unix()),
		"sub": "mailto:owner@example.com",
	}
	if !reflect.DeepEqual(token.claims, want) {
		t.Errorf("the claims are %v, not %v", token.claims, want)
	}

	// The audience is the endpoint's origin as RFC 6454 writes it.
	for endpoint, audience := range map[string]string{
		"https://Web.Push.Apple.com:443/x":     "https://web.push.apple.com",
		"https://push.example.net:8443/p/abc":  "https://push.example.net:8443",
		"https://fcm.googleapis.com/fcm/send/": "https://fcm.googleapis.com",
	} {
		value, err := v.Authorization(endpoint, "https://kvit.example/contact", expiry)
		if err != nil {
			t.Fatalf("%s: %v", endpoint, err)
		}
		if got := parseAuthorization(t, value).claims["aud"]; got != audience {
			t.Errorf("%s: aud %v, not %s", endpoint, got, audience)
		}
	}
}

func TestAuthorizationRefuses(t *testing.T) {
	v, err := NewVAPID()
	if err != nil {
		t.Fatal(err)
	}
	other, err := NewVAPID()
	if err != nil {
		t.Fatal(err)
	}
	const endpoint = "https://web.push.apple.com/x"
	const subject = "mailto:owner@example.com"
	hour := time.Now().Add(time.Hour)
	cases := []struct {
		name     string
		v        VAPID
		endpoint string
		subject  string
		expiry   time.Time
	}{
		{"an expiry more than 24 hours ahead", v, endpoint, subject, time.Now().Add(24*time.Hour + time.Minute)},
		{"an expiry that has passed", v, endpoint, subject, time.Now().Add(-time.Minute)},
		{"an http endpoint", v, "http://web.push.apple.com/x", subject, hour},
		{"an endpoint that is not an address", v, "web.push.apple.com/x", subject, hour},
		{"an empty subject", v, endpoint, "", hour},
		{"a subject that is not mailto: or https:", v, endpoint, "owner@example.com", hour},
		{"a public key that is not the private key's", VAPID{Private: v.Private, Public: other.Public}, endpoint, subject, hour},
		{"a private key that is not base64url", VAPID{Private: "a+b/", Public: v.Public}, endpoint, subject, hour},
		{"no keys", VAPID{}, endpoint, subject, hour},
	}
	for _, c := range cases {
		if value, err := c.v.Authorization(c.endpoint, c.subject, c.expiry); err == nil {
			t.Errorf("%s: gave %q", c.name, value)
		}
	}
	if _, err := v.Authorization(endpoint, subject, time.Now().Add(24*time.Hour)); err != nil {
		t.Errorf("an expiry 24 hours ahead: %v", err)
	}
}

func TestNewVAPIDsKeysAreAPair(t *testing.T) {
	v, err := NewVAPID()
	if err != nil {
		t.Fatal(err)
	}
	private := mustDecode(t, v.Private)
	public := mustDecode(t, v.Public)
	if len(private) != 32 || len(public) != 65 || public[0] != 0x04 {
		t.Fatalf("a private key of %d bytes and a public key of %d starting %#x", len(private), len(public), public[0])
	}
	key, err := ecdh.P256().NewPrivateKey(private)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(key.PublicKey().Bytes(), public) {
		t.Error("Public is not Private's public key")
	}
	other, err := NewVAPID()
	if err != nil {
		t.Fatal(err)
	}
	if other.Private == v.Private {
		t.Error("two new pairs are the same")
	}

	// The pair is kept in a file under these keys.
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"private":"` + v.Private + `","public":"` + v.Public + `"}`; string(data) != want {
		t.Errorf("written as %s", data)
	}
	var back VAPID
	if err := json.Unmarshal(data, &back); err != nil || back != v {
		t.Errorf("read back as %+v, %v", back, err)
	}
}

// received is one request the test's push service took.
type received struct {
	method string
	path   string
	header http.Header
	body   []byte
}

// pushService is a push service on a free port that answers each request
// with the status its path ends in, and passes the request to the test.
func pushService(t *testing.T) (*httptest.Server, <-chan received) {
	t.Helper()
	requests := make(chan received, 16)
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		requests <- received{r.Method, r.URL.Path, r.Header.Clone(), body}
		status, err := strconv.Atoi(r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:])
		if err != nil {
			status = http.StatusCreated
		}
		w.WriteHeader(status)
		if status != http.StatusCreated {
			io.WriteString(w, `{"reason":"status `+strconv.Itoa(status)+`"}`)
		}
	}))
	t.Cleanup(server.Close)
	return server, requests
}

func TestSendPostsTheMessage(t *testing.T) {
	server, requests := pushService(t)
	v, err := NewVAPID()
	if err != nil {
		t.Fatal(err)
	}
	b := newBrowser(t)
	sub := b.subscription(server.URL + "/push/201")
	payload := []byte(`{"title":"Kvit app","body":"Finished"}`)
	m := Message{Payload: payload, TTL: 90*time.Second + 500*time.Millisecond, Urgency: "high", Topic: "conversation-7_a"}
	status, reply, err := Send(context.Background(), server.Client(), v, "mailto:owner@example.com", sub, m)
	if err != nil {
		t.Fatal(err)
	}
	if status != http.StatusCreated || reply != "" {
		t.Errorf("answered %d %q", status, reply)
	}
	r := <-requests
	if r.method != http.MethodPost || r.path != "/push/201" {
		t.Errorf("%s %s", r.method, r.path)
	}
	for name, want := range map[string]string{
		"Content-Type":     "application/octet-stream",
		"Content-Encoding": "aes128gcm",
		"Content-Length":   strconv.Itoa(len(r.body)),
		"Ttl":              "90",
		"Urgency":          "high",
		"Topic":            "conversation-7_a",
	} {
		if got := r.header.Get(name); got != want {
			t.Errorf("%s is %q, not %q", name, got, want)
		}
	}
	token := parseAuthorization(t, r.header.Get("Authorization"))
	if token.claims["aud"] != server.URL {
		t.Errorf("aud is %v, not %s", token.claims["aud"], server.URL)
	}
	exp := time.Unix(int64(token.claims["exp"].(float64)), 0)
	if ahead := time.Until(exp); ahead < 11*time.Hour || ahead > 12*time.Hour {
		t.Errorf("the token expires %v ahead", ahead)
	}
	if token.key != v.Public {
		t.Errorf("k is %q", token.key)
	}
	got, err := decryptAsBrowser(r.body, b.private, b.auth)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, payload) {
		t.Errorf("decrypted %q", got)
	}

	// Without an urgency or a topic, neither header is sent.
	if _, _, err := Send(context.Background(), server.Client(), v, "mailto:owner@example.com", sub, Message{Payload: payload}); err != nil {
		t.Fatal(err)
	}
	r = <-requests
	if _, ok := r.header["Urgency"]; ok {
		t.Error("an Urgency header without an urgency")
	}
	if _, ok := r.header["Topic"]; ok {
		t.Error("a Topic header without a topic")
	}
	if got := r.header.Get("Ttl"); got != "0" {
		t.Errorf("TTL %q, not 0", got)
	}
}

func TestSendAnswersTheStatus(t *testing.T) {
	server, requests := pushService(t)
	v, err := NewVAPID()
	if err != nil {
		t.Fatal(err)
	}
	b := newBrowser(t)
	for _, want := range []int{http.StatusBadRequest, http.StatusForbidden, http.StatusNotFound, http.StatusGone, http.StatusTooManyRequests} {
		sub := b.subscription(server.URL + "/push/" + strconv.Itoa(want))
		status, reply, err := Send(context.Background(), server.Client(), v, "mailto:owner@example.com", sub, Message{Payload: []byte("x"), TTL: time.Minute})
		<-requests
		if err != nil {
			t.Fatalf("%d: %v", want, err)
		}
		if status != want {
			t.Errorf("answered %d, not %d", status, want)
		}
		if wantReply := `{"reason":"status ` + strconv.Itoa(want) + `"}`; reply != wantReply {
			t.Errorf("%d: the reply is %q", want, reply)
		}
		if Gone(status) != (want == http.StatusNotFound || want == http.StatusGone) {
			t.Errorf("Gone(%d) is %v", status, Gone(status))
		}
	}
	for _, status := range []int{200, 201, 202, 413, 500, 503} {
		if Gone(status) {
			t.Errorf("Gone(%d)", status)
		}
	}
}

func TestSendRefusesBeforePosting(t *testing.T) {
	server, requests := pushService(t)
	v, err := NewVAPID()
	if err != nil {
		t.Fatal(err)
	}
	b := newBrowser(t)
	sub := b.subscription(server.URL + "/push/201")
	payload := []byte("x")
	cases := map[string]Message{
		"a negative TTL":              {Payload: payload, TTL: -time.Second},
		"an unknown urgency":          {Payload: payload, Urgency: "urgent"},
		"a topic of 33 characters":    {Payload: payload, Topic: strings.Repeat("a", 33)},
		"a topic outside base64url":   {Payload: payload, Topic: "a topic"},
		"a topic with padding":        {Payload: payload, Topic: "abc="},
		"a payload that does not fit": {Payload: make([]byte, MaxPlaintext+1)},
	}
	for name, m := range cases {
		if status, _, err := Send(context.Background(), server.Client(), v, "mailto:owner@example.com", sub, m); err == nil {
			t.Errorf("%s: sent, %d", name, status)
		}
	}
	if _, _, err := Send(context.Background(), server.Client(), v, "", sub, Message{Payload: payload}); err == nil {
		t.Error("sent without a subject")
	}
	select {
	case r := <-requests:
		t.Errorf("the push service had a request: %s %s", r.method, r.path)
	default:
	}
	if _, _, err := Send(context.Background(), server.Client(), v, "mailto:owner@example.com", sub, Message{Payload: payload, Topic: strings.Repeat("a", 32)}); err != nil {
		t.Errorf("a topic of 32 characters: %v", err)
	}
	<-requests
}
