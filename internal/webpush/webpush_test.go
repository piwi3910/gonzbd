package webpush

import (
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// subscriber is a browser's side of a subscription.
func subscriber(t *testing.T) (Subscription, *ecdh.PrivateKey, []byte) {
	t.Helper()
	priv, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	auth := make([]byte, 16)
	_, _ = rand.Read(auth)
	return Subscription{
		Endpoint: "https://push.example.net/send/abc",
		P256dh:   b64.EncodeToString(priv.PublicKey().Bytes()),
		Auth:     b64.EncodeToString(auth),
	}, priv, auth
}

// TestWebPushPayloadEncrypted sends a message to a fake push service and
// decrypts the body with the subscriber's private key (RFC 8291), then checks
// the VAPID JWT (RFC 8292) with the public key from the Authorization header.
func TestWebPushPayloadEncrypted(t *testing.T) {
	sub, priv, auth := subscriber(t)
	keys, err := GenerateKeys()
	if err != nil {
		t.Fatal(err)
	}
	var gotBody []byte
	var gotHdr http.Header
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotBody, _ = io.ReadAll(r.Body)
		gotHdr = r.Header.Clone()
		w.WriteHeader(http.StatusCreated)
	}))
	defer srv.Close()
	sub.Endpoint = srv.URL + "/send/abc"

	const msg = `{"title":"Elephants.Dream failed","body":"Verify: 1.7% short","url":"#/job/j1"}`
	c := &Client{HTTP: srv.Client(), Keys: keys}
	if err := c.Send(context.Background(), sub, []byte(msg), time.Hour, UrgencyHigh); err != nil {
		t.Fatal(err)
	}

	if gotHdr.Get("Content-Encoding") != "aes128gcm" || gotHdr.Get("TTL") != "3600" || gotHdr.Get("Urgency") != "high" {
		t.Errorf("headers = %v", gotHdr)
	}
	plain, err := Decrypt(gotBody, priv, auth)
	if err != nil {
		t.Fatalf("decrypt: %v", err)
	}
	if string(plain) != msg {
		t.Fatalf("plaintext = %q", plain)
	}
	if strings.Contains(string(gotBody), "Elephants") {
		t.Error("the body is not encrypted")
	}
	// Header layout of RFC 8188: salt(16) rs(4) idlen(1) keyid(65).
	if gotBody[20] != 65 || gotBody[21] != 0x04 {
		t.Errorf("keyid length %d, first byte %x", gotBody[20], gotBody[21])
	}

	// A wrong auth secret must not decrypt.
	if _, err := Decrypt(gotBody, priv, make([]byte, 16)); err == nil {
		t.Error("decrypted with the wrong auth secret")
	}

	// The VAPID header: "vapid t=<jwt>, k=<public key>".
	hdr := gotHdr.Get("Authorization")
	rest, ok := strings.CutPrefix(hdr, "vapid t=")
	if !ok {
		t.Fatalf("Authorization = %q", hdr)
	}
	token, k, ok := strings.Cut(rest, ", k=")
	if !ok || k != keys.Public() {
		t.Fatalf("Authorization = %q", hdr)
	}
	aud, err := VerifyJWT(token, k, time.Now())
	if err != nil {
		t.Fatalf("jwt: %v", err)
	}
	if aud != srv.URL {
		t.Errorf("aud = %q, want %q", aud, srv.URL)
	}
	// A different key must not verify it, and an expired token is refused.
	other, _ := GenerateKeys()
	if _, err := VerifyJWT(token, other.Public(), time.Now()); err == nil {
		t.Error("the JWT verified under another key")
	}
	if _, err := VerifyJWT(token, k, time.Now().Add(25*time.Hour)); err == nil {
		t.Error("an expired JWT verified")
	}

	// The stored form of the key pair round-trips.
	again, err := ParseKeys(keys.Private())
	if err != nil || again.Public() != keys.Public() {
		t.Fatalf("ParseKeys: %v", err)
	}
}

func TestWebPushRFC8291Vector(t *testing.T) {
	// The example of RFC 8291 appendix A.
	dec := func(s string) []byte {
		b, err := decodeLoose(s)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	uaPrivRaw := dec("q1dXpw3UpT5VOmu_cf_v6ih07Aems3njxI-JWgLcM94")
	uaPriv, err := ecdh.P256().NewPrivateKey(uaPrivRaw)
	if err != nil {
		t.Fatal(err)
	}
	auth := dec("BTBZMqHH6r4Tts7J_aSIgg")
	asPriv, _ := ecdh.P256().NewPrivateKey(dec("yfWPiYE-n46HLnH0KqZOF1fJJU3MYrct3AELtAQ-oRw"))
	salt := dec("DGv6ra1nlYgDCS1FRnbzlw")
	body, err := encryptFixed(uaPriv.PublicKey(), auth, asPriv, salt, []byte("When I grow up, I want to be a watermelon"))
	if err != nil {
		t.Fatal(err)
	}
	want := "DGv6ra1nlYgDCS1FRnbzlwAAEABBBP4z9KsN6nGRTbVYI_c7VJSPQTBtkgcy27mlmlMoZIIgDll6e3vCYLocInmYWAmS6TlzAC8wEqKK6PBru3jl7A_yl95bQpu6cVPTpK4Mqgkf1CXztLVBSt2Ks3oZwbuwXPXLWyouBWLVWGNWQexSgSxsj_Qulcy4a-fN"
	if b64.EncodeToString(body) != want {
		t.Fatalf("body = %s", b64.EncodeToString(body))
	}
}
