// Package webpush sends notifications to a browser with the Web Push
// standard, which is how a Kvit app reaches its pages on the owner's
// iPhone (docs/phone-pages.md). The browser's
// subscription names an address at its push service (Apple's, for an
// iPhone) and two keys. Each message is encrypted for those keys (RFC 8291,
// with the aes128gcm content coding of RFC 8188), so the push service passes
// it on without being able to read it, and each request has a token signed
// with the sender's own key pair (VAPID, RFC 8292): the page gave the
// browser that pair's public key when it subscribed, and the push service
// takes messages for the subscription only with a token that key verifies.
//
// The package keeps no state: the caller keeps the key pair and the
// subscriptions between runs. Send waits for the network, so a caller on the
// loop's goroutine runs it on another one and posts the result back.
package webpush

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	// saltSize, authSize and tagSize are fixed by RFC 8291 and RFC 8188: a
	// 16-byte salt in the header, the browser's 16-byte authentication
	// secret, and the 16-byte tag AES-128-GCM appends to the record.
	saltSize = 16
	authSize = 16
	tagSize  = 16

	// publicKeySize is an uncompressed P-256 point: 0x04, then X and Y.
	publicKeySize = 65

	// headerSize is the aes128gcm header: the salt, the record size (4
	// bytes), the key id's length (1 byte) and the key id, which RFC 8291
	// makes the sender's public key.
	headerSize = saltSize + 4 + 1 + publicKeySize

	// recordSize is the header's rs field. A push message is always one
	// record (RFC 8291, section 4), so rs only has to be larger than that
	// record; 4096 is the value every implementation writes.
	recordSize = 4096

	// MaxPlaintext is the longest payload Encrypt takes, 3993 bytes. A push
	// service has to accept a body of 4096 bytes and may refuse a longer one
	// with status 413 (RFC 8030, section 7.2), and the body is the payload
	// plus the header, the padding delimiter and the tag. This is less than
	// one record could hold, but a payload between the two would be
	// encrypted only to be refused by the push service.
	MaxPlaintext = 4096 - headerSize - 1 - tagSize

	// maxExpiry is the furthest ahead a token may expire (RFC 8292,
	// section 2).
	maxExpiry = 24 * time.Hour

	// tokenLifetime is how far ahead Send's tokens expire: half of what is
	// allowed, so a push service whose clock is some hours behind this PC's
	// still finds the expiry within 24 hours of its own time.
	tokenLifetime = 12 * time.Hour

	// maxReply is the most of the push service's reply Send reads. The
	// reply only explains the status (Apple's is a line of JSON such as
	// {"reason":"BadJwtToken"}), so a longer one is cut.
	maxReply = 64 << 10
)

// VAPID is the sender's key pair, kept by the caller between runs.
type VAPID struct {
	// Private is the P-256 private scalar (32 bytes), base64url without
	// padding.
	Private string `json:"private"`
	// Public is the uncompressed public point (65 bytes), base64url without
	// padding: what the page passes to pushManager.subscribe as
	// applicationServerKey.
	Public string `json:"public"`
}

// NewVAPID is a new key pair.
func NewVAPID() (VAPID, error) {
	key, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		return VAPID{}, err
	}
	return VAPID{
		Private: encode(key.Bytes()),
		Public:  encode(key.PublicKey().Bytes()),
	}, nil
}

// Subscription is what the browser's PushSubscription.toJSON() gives.
type Subscription struct {
	// Endpoint is the address at the push service that messages for this
	// subscription are posted to.
	Endpoint string `json:"endpoint"`
	Keys     struct {
		// P256dh is the browser's public key for the subscription, an
		// uncompressed P-256 point in base64url.
		P256dh string `json:"p256dh"`
		// Auth is the browser's 16-byte authentication secret in base64url.
		Auth string `json:"auth"`
	} `json:"keys"`
}

// Encrypt is the message's body for the subscription: the aes128gcm content
// coding with one record and rs 4096, under a fresh salt and a fresh
// ephemeral key each time, as RFC 8291 requires. A plaintext longer than
// MaxPlaintext is refused.
func Encrypt(sub Subscription, plaintext []byte) ([]byte, error) {
	salt := make([]byte, saltSize)
	// crypto/rand.Read does not return an error since Go 1.24; it stops the
	// program instead.
	rand.Read(salt)
	ephemeral, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	return encrypt(sub, plaintext, salt, ephemeral)
}

// encrypt is Encrypt with the salt and the ephemeral key given, so a test
// can use RFC 8291's example values.
func encrypt(sub Subscription, plaintext, salt []byte, ephemeral *ecdh.PrivateKey) ([]byte, error) {
	if len(plaintext) > MaxPlaintext {
		return nil, fmt.Errorf("a push message holds at most %d bytes, not %d", MaxPlaintext, len(plaintext))
	}
	if len(salt) != saltSize {
		return nil, fmt.Errorf("the salt is %d bytes, not %d", len(salt), saltSize)
	}
	uaPublicBytes, err := decode(sub.Keys.P256dh)
	if err != nil {
		return nil, fmt.Errorf("the subscription's p256dh key is not base64url: %w", err)
	}
	uaPublic, err := ecdh.P256().NewPublicKey(uaPublicBytes)
	if err != nil {
		return nil, fmt.Errorf("the subscription's p256dh key is not a P-256 public key: %w", err)
	}
	auth, err := decode(sub.Keys.Auth)
	if err != nil {
		return nil, fmt.Errorf("the subscription's auth secret is not base64url: %w", err)
	}
	if len(auth) != authSize {
		return nil, fmt.Errorf("the subscription's auth secret is %d bytes, not %d", len(auth), authSize)
	}
	secret, err := ephemeral.ECDH(uaPublic)
	if err != nil {
		return nil, err
	}
	asPublic := ephemeral.PublicKey().Bytes()
	cek, nonce, err := contentKeys(secret, auth, uaPublicBytes, asPublic, salt)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(cek)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	body := make([]byte, 0, headerSize+len(plaintext)+1+tagSize)
	body = append(body, salt...)
	body = binary.BigEndian.AppendUint32(body, recordSize)
	body = append(body, byte(len(asPublic)))
	body = append(body, asPublic...)
	// The record is the plaintext, then 0x02, which marks the last record,
	// and no padding.
	record := append(append(make([]byte, 0, len(plaintext)+1), plaintext...), 0x02)
	return gcm.Seal(body, nonce, record, nil), nil
}

// contentKeys are the content encryption key and the nonce for a message,
// derived as RFC 8291, section 3.4, gives them: the ECDH secret and the
// browser's authentication secret are combined into the input keying
// material, and RFC 8188's derivation turns that and the salt into the key
// and the nonce. The nonce is used as it is, since a push message has only
// the first record, whose sequence number is zero.
func contentKeys(secret, auth, uaPublic, asPublic, salt []byte) (cek, nonce []byte, err error) {
	keyInfo := "WebPush: info\x00" + string(uaPublic) + string(asPublic)
	ikm, err := hkdf.Key(sha256.New, secret, auth, keyInfo, 32)
	if err != nil {
		return nil, nil, err
	}
	cek, err = hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: aes128gcm\x00", 16)
	if err != nil {
		return nil, nil, err
	}
	nonce, err = hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: nonce\x00", 12)
	if err != nil {
		return nil, nil, err
	}
	return cek, nonce, nil
}

// jwtHeader is the token's header, the same for every token.
const jwtHeader = `{"typ":"JWT","alg":"ES256"}`

// Authorization is the Authorization header's value for a request to the
// endpoint, "vapid t=<token>, k=<public key>" (RFC 8292, section 3). The
// token's claims are aud, the endpoint's origin (its scheme and host, such
// as https://web.push.apple.com); exp, the expiry,
// which must be in the future and at most 24 hours ahead; and sub, the
// subject, a mailto: or https: address the push service's operator can
// write to. It is signed with ES256, whose signature in a token is R and S
// as 32 bytes each rather than the ASN.1 form crypto/ecdsa usually writes.
func (v VAPID) Authorization(endpoint, subject string, expiry time.Time) (string, error) {
	key, public, err := v.keys()
	if err != nil {
		return "", err
	}
	audience, err := audience(endpoint)
	if err != nil {
		return "", err
	}
	// RFC 8292 (section 2.1) lets a token leave the subject out and asks for
	// a mailto: or https: address when there is one. It is required here so
	// every token names an address the push service's operator can reach
	// the sender at, and a mistyped one is found before anything is sent.
	if !strings.HasPrefix(subject, "mailto:") && !strings.HasPrefix(subject, "https:") {
		return "", errors.New("the subject is a mailto: or https: address, not " + strconv.Quote(subject))
	}
	now := time.Now()
	if !expiry.After(now) {
		return "", errors.New("the token's expiry has passed")
	}
	if expiry.Sub(now) > maxExpiry {
		return "", errors.New("the token's expiry is more than 24 hours ahead")
	}

	claims, err := json.Marshal(struct {
		Aud string `json:"aud"`
		Exp int64  `json:"exp"`
		Sub string `json:"sub"`
	}{audience, expiry.Unix(), subject})
	if err != nil {
		return "", err
	}
	unsigned := encode([]byte(jwtHeader)) + "." + encode(claims)
	digest := sha256.Sum256([]byte(unsigned))
	r, s, err := ecdsa.Sign(rand.Reader, key, digest[:])
	if err != nil {
		return "", err
	}
	signature := make([]byte, 64)
	r.FillBytes(signature[:32])
	s.FillBytes(signature[32:])
	return "vapid t=" + unsigned + "." + encode(signature) + ", k=" + encode(public), nil
}

// keys are the pair's private key and its public point, after a check that
// Public is the public half of Private. A pair that does not match would
// sign tokens the push service refuses, since the subscription was made
// with the public key the page was given.
func (v VAPID) keys() (*ecdsa.PrivateKey, []byte, error) {
	scalar, err := decode(v.Private)
	if err != nil {
		return nil, nil, fmt.Errorf("the VAPID private key is not base64url: %w", err)
	}
	key, err := ecdsa.ParseRawPrivateKey(elliptic.P256(), scalar)
	if err != nil {
		return nil, nil, fmt.Errorf("the VAPID private key is not a P-256 key: %w", err)
	}
	public, err := key.PublicKey.Bytes()
	if err != nil {
		return nil, nil, err
	}
	stored, err := decode(v.Public)
	if err != nil {
		return nil, nil, fmt.Errorf("the VAPID public key is not base64url: %w", err)
	}
	if !bytes.Equal(stored, public) {
		return nil, nil, errors.New("the VAPID public key is not the private key's")
	}
	return key, public, nil
}

// audience is the token's aud claim for an endpoint: the origin of the push
// service, such as https://web.push.apple.com, written as RFC 6454 writes an
// origin (a lower-case host, and no port when it is https's own 443), which
// is the form RFC 8292 asks for. Only https endpoints are taken, since a
// browser's always are and the token must not be sent in the clear.
func audience(endpoint string) (string, error) {
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" {
		return "", errors.New("the endpoint is not an https address: " + strconv.Quote(endpoint))
	}
	host := strings.ToLower(u.Host)
	if u.Port() == "443" {
		host = strings.TrimSuffix(host, ":443")
	}
	return "https://" + host, nil
}

// Message is one push.
type Message struct {
	// Payload is the message, at most MaxPlaintext bytes; the page's service
	// worker reads it from the push event.
	Payload []byte
	// TTL is how long the push service keeps the message for a phone that
	// cannot be reached, sent as whole seconds; zero means deliver it now or
	// not at all.
	TTL time.Duration
	// Urgency is "", "very-low", "low", "normal" or "high"; "" leaves the
	// header off, which the push service takes as normal.
	Urgency string
	// Topic, when set, makes the message replace an undelivered one with the
	// same topic. It is at most 32 characters of base64url (RFC 8030,
	// section 5.4).
	Topic string
}

// check refuses a message whose headers the push service would refuse.
func (m Message) check() error {
	if m.TTL < 0 {
		return errors.New("the TTL is negative")
	}
	switch m.Urgency {
	case "", "very-low", "low", "normal", "high":
	default:
		return errors.New("the urgency is very-low, low, normal or high, not " + strconv.Quote(m.Urgency))
	}
	if len(m.Topic) > 32 || strings.TrimLeft(m.Topic, base64url) != "" {
		return errors.New("a topic is at most 32 characters of base64url, not " + strconv.Quote(m.Topic))
	}
	return nil
}

// base64url is the alphabet a topic is written in.
const base64url = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_"

// Send encrypts the message for the subscription and posts it to the
// subscription's endpoint, with a token signed by v that expires in 12
// hours. It answers the push service's status and the start of its reply.
// Any status is answered without an error, since the caller decides what
// each means: 201 is delivered, Gone(status) means the subscription has
// ended, and a 4xx reply's text names the reason. The error is for a
// message that could not be made or a request that got no answer. A nil
// client is http.DefaultClient.
func Send(ctx context.Context, client *http.Client, v VAPID, subject string, sub Subscription, m Message) (status int, body string, err error) {
	if err := m.check(); err != nil {
		return 0, "", err
	}
	encrypted, err := Encrypt(sub, m.Payload)
	if err != nil {
		return 0, "", err
	}
	authorization, err := v.Authorization(sub.Endpoint, subject, time.Now().Add(tokenLifetime))
	if err != nil {
		return 0, "", err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, sub.Endpoint, bytes.NewReader(encrypted))
	if err != nil {
		return 0, "", err
	}
	request.Header.Set("Content-Type", "application/octet-stream")
	request.Header.Set("Content-Encoding", "aes128gcm")
	request.Header.Set("TTL", strconv.FormatInt(int64(m.TTL/time.Second), 10))
	request.Header.Set("Authorization", authorization)
	if m.Urgency != "" {
		request.Header.Set("Urgency", m.Urgency)
	}
	if m.Topic != "" {
		request.Header.Set("Topic", m.Topic)
	}
	if client == nil {
		client = http.DefaultClient
	}
	response, err := client.Do(request)
	if err != nil {
		return 0, "", err
	}
	defer response.Body.Close()
	// A failure while reading the reply is not reported: the status is
	// already known, and the reply only explains it.
	reply, _ := io.ReadAll(io.LimitReader(response.Body, maxReply))
	return response.StatusCode, string(reply), nil
}

// Gone is whether a status means the subscription has ended and should be
// forgotten: 404, which RFC 8030 (section 7.3) has a push service answer
// for an expired subscription, and 410, which push services also answer
// for one the browser has dropped.
func Gone(status int) bool {
	return status == http.StatusNotFound || status == http.StatusGone
}

// encode is base64url without padding, the form the browser and RFC 8292
// use.
func encode(data []byte) string {
	return base64.RawURLEncoding.EncodeToString(data)
}

// decode reads base64url with or without padding. PushSubscription.toJSON()
// leaves the padding off, but a page that encodes a key itself, from
// getKey's bytes, may add it.
func decode(s string) ([]byte, error) {
	return base64.RawURLEncoding.DecodeString(strings.TrimRight(s, "="))
}
