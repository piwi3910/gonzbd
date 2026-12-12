// Package webpush implements the sending side of Web Push with the standard
// library only: RFC 8291 message encryption (aes128gcm, RFC 8188) and RFC 8292
// VAPID authentication (GONZBD-139).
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
	"encoding/asn1"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Subscription is what a browser's PushManager.subscribe returns.
type Subscription struct {
	Endpoint string
	P256dh   string // base64url, 65 byte uncompressed P-256 point
	Auth     string // base64url, 16 bytes
}

// Subject is the VAPID "sub" claim: how a push service can reach the operator.
const Subject = "https://github.com/piwi3910/gonzbd"

// MaxPayload is the largest plaintext a push service must accept (RFC 8030
// requires 4096 bytes of encrypted body; the header, tag and delimiter take the rest).
const MaxPayload = 3993

// recordSize is the aes128gcm record size announced in the header.
const recordSize = 4096

// b64 is the unpadded base64url encoding Web Push uses everywhere.
var b64 = base64.RawURLEncoding

// decodeLoose accepts base64url with or without padding.
func decodeLoose(s string) ([]byte, error) {
	return b64.DecodeString(strings.TrimRight(s, "="))
}

func (s Subscription) decode() (pub *ecdh.PublicKey, auth []byte, err error) {
	raw, err := decodeLoose(s.P256dh)
	if err != nil {
		return nil, nil, errors.New("p256dh is not base64url")
	}
	if pub, err = ecdh.P256().NewPublicKey(raw); err != nil {
		return nil, nil, errors.New("p256dh is not a P-256 public key")
	}
	if auth, err = decodeLoose(s.Auth); err != nil || len(auth) != 16 {
		return nil, nil, errors.New("auth must be 16 bytes, base64url")
	}
	return pub, auth, nil
}

// Validate checks the keys of a subscription without sending anything.
func (s Subscription) Validate() error {
	_, _, err := s.decode()
	return err
}

// Encrypt encrypts plaintext for sub as an aes128gcm body (RFC 8291 section 3.4).
func Encrypt(sub Subscription, plaintext []byte) ([]byte, error) {
	if len(plaintext) > MaxPayload {
		return nil, fmt.Errorf("webpush: payload of %d bytes exceeds %d", len(plaintext), MaxPayload)
	}
	uaPub, authSecret, err := sub.decode()
	if err != nil {
		return nil, err
	}
	asPriv, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}
	return encryptFixed(uaPub, authSecret, asPriv, salt, plaintext)
}

// encryptFixed is Encrypt with the sender key and salt given (tests use the
// RFC 8291 example).
func encryptFixed(uaPub *ecdh.PublicKey, authSecret []byte, asPriv *ecdh.PrivateKey, salt, plaintext []byte) ([]byte, error) {
	secret, err := asPriv.ECDH(uaPub)
	if err != nil {
		return nil, err
	}
	asPub := asPriv.PublicKey().Bytes()
	gcm, nonce, err := contentKeys(secret, authSecret, uaPub.Bytes(), asPub, salt)
	if err != nil {
		return nil, err
	}
	// One record: the data, then the 0x02 delimiter of the last record.
	rec := append(append([]byte{}, plaintext...), 0x02)
	var out bytes.Buffer
	out.Write(salt)
	_ = binary.Write(&out, binary.BigEndian, uint32(recordSize))
	out.WriteByte(uint8(len(asPub) & 0xff)) // always 65
	out.Write(asPub)
	out.Write(gcm.Seal(nil, nonce, rec, nil))
	return out.Bytes(), nil
}

// contentKeys derives the AES-GCM content key and nonce of RFC 8291 section 3.4.
func contentKeys(ecdhSecret, authSecret, uaPub, asPub, salt []byte) (cipher.AEAD, []byte, error) {
	keyInfo := append(append([]byte("WebPush: info\x00"), uaPub...), asPub...)
	ikm, err := hkdf.Key(sha256.New, ecdhSecret, authSecret, string(keyInfo), 32)
	if err != nil {
		return nil, nil, err
	}
	cek, err := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: aes128gcm\x00", 16)
	if err != nil {
		return nil, nil, err
	}
	nonce, err := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: nonce\x00", 12)
	if err != nil {
		return nil, nil, err
	}
	block, err := aes.NewCipher(cek)
	if err != nil {
		return nil, nil, err
	}
	gcm, err := cipher.NewGCM(block)
	return gcm, nonce, err
}

// Decrypt reverses Encrypt with the subscriber's private key and auth secret.
// Senders never need it; tests and tools use it to check a body.
func Decrypt(body []byte, uaPriv *ecdh.PrivateKey, authSecret []byte) ([]byte, error) {
	if len(body) < 21 {
		return nil, errors.New("webpush: body too short")
	}
	salt, rs, idLen := body[:16], binary.BigEndian.Uint32(body[16:20]), int(body[20])
	if len(body) < 21+idLen || rs < 18 {
		return nil, errors.New("webpush: bad header")
	}
	asPub, err := ecdh.P256().NewPublicKey(body[21 : 21+idLen])
	if err != nil {
		return nil, err
	}
	secret, err := uaPriv.ECDH(asPub)
	if err != nil {
		return nil, err
	}
	gcm, nonce, err := contentKeys(secret, authSecret, uaPriv.PublicKey().Bytes(), asPub.Bytes(), salt)
	if err != nil {
		return nil, err
	}
	rec, err := gcm.Open(nil, nonce, body[21+idLen:], nil)
	if err != nil {
		return nil, err
	}
	i := len(rec) - 1
	for i >= 0 && rec[i] == 0 {
		i--
	}
	if i < 0 || rec[i] != 0x02 {
		return nil, errors.New("webpush: missing padding delimiter")
	}
	return rec[:i], nil
}

// Keys is a VAPID key pair.
type Keys struct {
	priv *ecdsa.PrivateKey
}

// GenerateKeys makes a new VAPID key pair.
func GenerateKeys() (*Keys, error) {
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	return &Keys{priv: k}, nil
}

// ParseKeys rebuilds a key pair from the stored private scalar (base64url).
func ParseKeys(private string) (*Keys, error) {
	raw, err := decodeLoose(private)
	if err != nil {
		return nil, err
	}
	k, err := ecdsa.ParseRawPrivateKey(elliptic.P256(), raw)
	if err != nil {
		return nil, err
	}
	return &Keys{priv: k}, nil
}

// Private is the private scalar, base64url; it is stored and never shown.
func (k *Keys) Private() string {
	b, _ := k.priv.Bytes()
	return b64.EncodeToString(b)
}

// Public is the uncompressed public key, base64url: the applicationServerKey
// the browser subscribes with and the "k" of the Authorization header.
func (k *Keys) Public() string {
	b, _ := k.priv.PublicKey.Bytes()
	return b64.EncodeToString(b)
}

// JWT returns the VAPID token for a push service at endpoint, valid for ttl
// (at most 24 hours, RFC 8292 section 2).
func (k *Keys) JWT(endpoint string, now time.Time, ttl time.Duration) (string, error) {
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return "", errors.New("webpush: bad endpoint")
	}
	ttl = min(ttl, 24*time.Hour)
	head, _ := json.Marshal(map[string]string{"typ": "JWT", "alg": "ES256"})
	claims, _ := json.Marshal(map[string]any{"aud": u.Scheme + "://" + u.Host, "exp": now.Add(ttl).Unix(), "sub": Subject})
	signing := b64.EncodeToString(head) + "." + b64.EncodeToString(claims)
	sum := sha256.Sum256([]byte(signing))
	r, s, err := signRS(k.priv, sum[:])
	if err != nil {
		return "", err
	}
	return signing + "." + b64.EncodeToString(append(r, s...)), nil
}

// signRS signs digest and returns r and s as two 32 byte big-endian values,
// the JWS form of an ES256 signature.
func signRS(k *ecdsa.PrivateKey, digest []byte) (r, s []byte, err error) {
	der, err := ecdsa.SignASN1(rand.Reader, k, digest)
	if err != nil {
		return nil, nil, err
	}
	ri, si, err := parseDER(der)
	if err != nil {
		return nil, nil, err
	}
	r, s = make([]byte, 32), make([]byte, 32)
	ri.FillBytes(r)
	si.FillBytes(s)
	return r, s, nil
}

// VerifyJWT checks a VAPID token against a public key (base64url) and returns
// its audience. Tests and tools use it; push services do the same.
func VerifyJWT(token, public string, now time.Time) (aud string, err error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return "", errors.New("webpush: not a JWT")
	}
	raw, err := decodeLoose(public)
	if err != nil {
		return "", err
	}
	pub, err := ecdsa.ParseUncompressedPublicKey(elliptic.P256(), raw)
	if err != nil {
		return "", err
	}
	sig, err := decodeLoose(parts[2])
	if err != nil || len(sig) != 64 {
		return "", errors.New("webpush: bad signature encoding")
	}
	sum := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if !verifyRS(pub, sum[:], sig) {
		return "", errors.New("webpush: signature does not verify")
	}
	cb, err := decodeLoose(parts[1])
	if err != nil {
		return "", err
	}
	var c struct {
		Aud string `json:"aud"`
		Exp int64  `json:"exp"`
		Sub string `json:"sub"`
	}
	if err := json.Unmarshal(cb, &c); err != nil {
		return "", err
	}
	if c.Exp <= now.Unix() || c.Exp > now.Add(24*time.Hour+time.Minute).Unix() {
		return "", errors.New("webpush: exp is not within 24 hours")
	}
	if c.Sub == "" {
		return "", errors.New("webpush: sub is missing")
	}
	return c.Aud, nil
}

// ErrGone is returned by Send when the push service says the subscription no
// longer exists (HTTP 404 or 410); the caller should delete it.
var ErrGone = errors.New("webpush: the subscription has expired")

// Urgency values of RFC 8030.
const (
	UrgencyNormal = "normal"
	UrgencyHigh   = "high"
)

// Client sends encrypted messages to push services.
type Client struct {
	HTTP *http.Client
	Keys *Keys
}

// Send encrypts payload for sub and posts it to the push service. A 404 or 410
// answer returns ErrGone. Errors carry no endpoint, as endpoints are capability URLs.
func (c *Client) Send(ctx context.Context, sub Subscription, payload []byte, ttl time.Duration, urgency string) error {
	body, err := Encrypt(sub, payload)
	if err != nil {
		return err
	}
	jwt, err := c.Keys.JWT(sub.Endpoint, time.Now(), 12*time.Hour)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, sub.Endpoint, bytes.NewReader(body))
	if err != nil {
		return errors.New("webpush: bad endpoint")
	}
	req.Header.Set("Content-Encoding", "aes128gcm")
	req.Header.Set("Content-Type", "application/octet-stream")
	req.Header.Set("TTL", fmt.Sprint(int(ttl.Seconds())))
	if urgency != "" {
		req.Header.Set("Urgency", urgency)
	}
	req.Header.Set("Authorization", "vapid t="+jwt+", k="+c.Keys.Public())
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return errors.New("webpush: the push service could not be reached")
	}
	defer func() { _ = resp.Body.Close() }()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 16<<10))
	switch {
	case resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusGone:
		return ErrGone
	case resp.StatusCode < 200 || resp.StatusCode > 299:
		return fmt.Errorf("webpush: the push service answered %s", resp.Status)
	}
	return nil
}

type rsPair struct{ R, S *big.Int }

func parseDER(der []byte) (r, s *big.Int, err error) {
	var p rsPair
	if _, err = asn1.Unmarshal(der, &p); err != nil {
		return nil, nil, err
	}
	return p.R, p.S, nil
}

func verifyRS(pub *ecdsa.PublicKey, digest, sig []byte) bool {
	der, err := asn1.Marshal(rsPair{new(big.Int).SetBytes(sig[:32]), new(big.Int).SetBytes(sig[32:])})
	return err == nil && ecdsa.VerifyASN1(pub, digest, der)
}
