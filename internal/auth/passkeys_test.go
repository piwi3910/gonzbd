package auth

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"
)

// ---- a software authenticator ----

type softKey struct {
	t      *testing.T
	credID []byte
	cose   []byte
	alg    int
	sign   func(digest []byte) []byte
}

func cborUint(major byte, n uint64) []byte {
	switch {
	case n < 24:
		return []byte{major<<5 | byte(n)}
	case n < 256:
		return []byte{major<<5 | 24, byte(n)}
	case n < 65536:
		return []byte{major<<5 | 25, byte(n >> 8), byte(n)} //nolint:gosec // test encoder, n < 65536
	}
	b := make([]byte, 5)
	b[0] = major<<5 | 26
	binary.BigEndian.PutUint32(b[1:], uint32(n)) //nolint:gosec // test encoder
	return b
}

func cborInt(n int64) []byte {
	if n >= 0 {
		return cborUint(0, uint64(n))
	}
	return cborUint(1, uint64(-1-n))
}
func cborBytes(b []byte) []byte { return append(cborUint(2, uint64(len(b))), b...) }
func cborText(s string) []byte  { return append(cborUint(3, uint64(len(s))), s...) }
func cborMapOf(pairs ...[]byte) []byte {
	out := cborUint(5, uint64(len(pairs)/2))
	for _, p := range pairs {
		out = append(out, p...)
	}
	return out
}

func newSoftES256(t *testing.T) *softKey {
	t.Helper()
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	pad := func(b []byte) []byte { return append(make([]byte, 32-len(b)), b...) }
	cose := cborMapOf(cborInt(1), cborInt(2), cborInt(3), cborInt(algES256), cborInt(-1), cborInt(1),
		cborInt(-2), cborBytes(pad(k.X.Bytes())), cborInt(-3), cborBytes(pad(k.Y.Bytes())))
	return &softKey{t: t, cose: cose, alg: algES256, credID: randBytes(32), sign: func(d []byte) []byte {
		sig, err := ecdsa.SignASN1(rand.Reader, k, d)
		if err != nil {
			t.Fatal(err)
		}
		return sig
	}}
}

func newSoftRS256(t *testing.T) *softKey {
	t.Helper()
	k, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	cose := cborMapOf(cborInt(1), cborInt(3), cborInt(3), cborInt(algRS256),
		cborInt(-1), cborBytes(k.N.Bytes()), cborInt(-2), cborBytes([]byte{1, 0, 1}))
	return &softKey{t: t, cose: cose, alg: algRS256, credID: randBytes(24), sign: func(d []byte) []byte {
		sig, err := rsa.SignPKCS1v15(rand.Reader, k, crypto.SHA256, d)
		if err != nil {
			t.Fatal(err)
		}
		return sig
	}}
}

func randBytes(n int) []byte {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return b
}

func clientDataJSON(typ, challenge, origin string) []byte {
	b, _ := json.Marshal(map[string]any{"type": typ, "challenge": challenge, "origin": origin, "crossOrigin": false})
	return b
}

func rpHash(rp string) []byte { h := sha256.Sum256([]byte(rp)); return h[:] }

// register builds the body of register/finish.
func (k *softKey) register(rpID, origin, challenge, name string, flags byte) []byte {
	ad := append(rpHash(rpID), flags, 0, 0, 0, 0)
	ad = append(ad, make([]byte, 16)...)                          // aaguid
	ad = binary.BigEndian.AppendUint16(ad, uint16(len(k.credID))) //nolint:gosec // test credential ids are short
	ad = append(ad, k.credID...)
	ad = append(ad, k.cose...)
	att := cborMapOf(cborText("fmt"), cborText("none"), cborText("attStmt"), cborMapOf(), cborText("authData"), cborBytes(ad))
	body, _ := json.Marshal(map[string]any{
		"name": name, "id": b64.EncodeToString(k.credID), "rawId": b64.EncodeToString(k.credID), "type": "public-key",
		"response": map[string]string{
			"clientDataJSON":    b64.EncodeToString(clientDataJSON("webauthn.create", challenge, origin)),
			"attestationObject": b64.EncodeToString(att),
		},
	})
	return body
}

// assert builds the body of login/finish; count is the signature counter.
func (k *softKey) assert(rpID, origin, challenge string, userHandle []byte, flags byte, count uint32, tamper bool) []byte {
	ad := append(rpHash(rpID), flags)
	ad = binary.BigEndian.AppendUint32(ad, count)
	cd := clientDataJSON("webauthn.get", challenge, origin)
	cdh := sha256.Sum256(cd)
	digest := sha256.Sum256(append(append([]byte(nil), ad...), cdh[:]...))
	sig := k.sign(digest[:])
	if tamper {
		sig[len(sig)-1] ^= 0xff
	}
	body, _ := json.Marshal(map[string]any{
		"id": b64.EncodeToString(k.credID), "rawId": b64.EncodeToString(k.credID), "type": "public-key", "remember": true,
		"response": map[string]string{
			"clientDataJSON": b64.EncodeToString(cd), "authenticatorData": b64.EncodeToString(ad),
			"signature": b64.EncodeToString(sig), "userHandle": b64.EncodeToString(userHandle),
		},
	})
	return body
}

const (
	rpID     = "gonzbd.test"
	rpOrigin = "https://gonzbd.test"
	flagsUV  = flagUP | flagUV
)

func (e *env) challenge(path string, a *actor) (string, map[string]any) {
	e.t.Helper()
	var code int
	var out string
	if a != nil {
		code, out = e.call(*a, "POST", path, `{"password":"`+testPW+`"}`)
	} else {
		r := e.do("POST", path, "{}", withOrigin(rpOrigin))
		code, out = r.Code, r.Body.String()
	}
	if code != 200 {
		e.t.Fatalf("%s = %d %s", path, code, out)
	}
	var resp struct {
		PublicKey map[string]any `json:"publicKey"`
	}
	if err := json.Unmarshal([]byte(out), &resp); err != nil {
		e.t.Fatal(err)
	}
	return resp.PublicKey["challenge"].(string), resp.PublicKey
}

func (e *env) passkeyLogin(body []byte) (int, string) {
	e.t.Helper()
	w := e.do("POST", "/api/v1/auth/passkeys/login/finish", string(body), withOrigin(rpOrigin))
	return w.Code, w.Body.String()
}

func TestPasskeyCeremony(t *testing.T) {
	// Fails if a registration or sign-in is accepted with a wrong origin, rp
	// id, challenge, signature, flag or counter, a challenge can be reused,
	// or an ES256 or RS256 passkey cannot register and sign in.
	for name, mk := range map[string]func(*testing.T) *softKey{"ES256": newSoftES256, "RS256": newSoftRS256} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t, Options{PublicURL: rpOrigin})
			ck, csrf := e.setup()
			admin := actor{ck, csrf}
			key := mk(t)

			// Registration.
			chal, opts := e.challenge("/api/v1/auth/passkeys/register/begin", &admin)
			if opts["rp"].(map[string]any)["id"] != rpID || opts["attestation"] != "none" {
				t.Fatalf("options = %v", opts)
			}
			finish := func(body []byte) int {
				c, _ := e.call(admin, "POST", "/api/v1/auth/passkeys/register/finish", string(body))
				return c
			}
			// Each of these is refused and spends the challenge.
			bad := map[string][]byte{
				"wrong origin": key.register(rpID, "https://evil.example", chal, "x", flagsUV|flagAT),
			}
			for what, body := range bad {
				if c := finish(body); c != 400 {
					t.Fatalf("%s = %d", what, c)
				}
			}
			for what, mutate := range map[string]func(chal string) []byte{
				"wrong rp id":     func(c string) []byte { return key.register("other.test", rpOrigin, c, "x", flagsUV|flagAT) },
				"no verification": func(c string) []byte { return key.register(rpID, rpOrigin, c, "x", flagUP|flagAT) },
				"no credential":   func(c string) []byte { return key.register(rpID, rpOrigin, c, "x", flagsUV) },
				"unknown":         func(string) []byte { return key.register(rpID, rpOrigin, "AAAA", "x", flagsUV|flagAT) },
			} {
				c, _ := e.challenge("/api/v1/auth/passkeys/register/begin", &admin)
				if code := finish(mutate(c)); code != 400 {
					t.Fatalf("%s = %d", what, code)
				}
			}
			// The spent challenge cannot be reused.
			if c := finish(key.register(rpID, rpOrigin, chal, "x", flagsUV|flagAT)); c != 400 {
				t.Fatalf("reused challenge = %d", c)
			}
			chal, _ = e.challenge("/api/v1/auth/passkeys/register/begin", &admin)
			code, out := e.call(admin, "POST", "/api/v1/auth/passkeys/register/finish", string(key.register(rpID, rpOrigin, chal, "MacBook Pro", flagsUV|flagAT)))
			if code != 200 || !strings.Contains(out, "MacBook Pro") {
				t.Fatalf("register = %d %s", code, out)
			}
			// The same credential cannot be registered twice.
			chal, opts = e.challenge("/api/v1/auth/passkeys/register/begin", &admin)
			if ex, _ := opts["excludeCredentials"].([]any); len(ex) != 1 {
				t.Fatalf("exclude = %v", opts["excludeCredentials"])
			}
			if c := finish(key.register(rpID, rpOrigin, chal, "again", flagsUV|flagAT)); c != 400 {
				t.Fatalf("duplicate = %d", c)
			}
			if c, out := e.call(admin, "GET", "/api/v1/auth/passkeys", ""); c != 200 || !strings.Contains(out, "MacBook Pro") || strings.Contains(out, b64.EncodeToString(key.credID)) {
				t.Fatalf("list = %d %s", c, out)
			}

			// Sign-in, without a username or a password.
			handle := userHandle(1)
			chal, opts = e.challenge("/api/v1/auth/passkeys/login/begin", nil)
			if opts["rpId"] != rpID || opts["userVerification"] != "required" {
				t.Fatalf("login options = %v", opts)
			}
			if c, _ := e.passkeyLogin(key.assert(rpID, rpOrigin, chal, handle, flagsUV, 1, true)); c != 401 {
				t.Fatalf("bad signature = %d", c)
			}
			// A failed attempt spent the challenge.
			if c, _ := e.passkeyLogin(key.assert(rpID, rpOrigin, chal, handle, flagsUV, 1, false)); c != 401 {
				t.Fatalf("reused challenge = %d", c)
			}
			for what, body := range map[string]func(c string) []byte{
				"wrong origin": func(c string) []byte { return key.assert(rpID, "https://evil.example", c, handle, flagsUV, 1, false) },
				"wrong rp":     func(c string) []byte { return key.assert("other.test", rpOrigin, c, handle, flagsUV, 1, false) },
				"not verified": func(c string) []byte { return key.assert(rpID, rpOrigin, c, handle, flagUP, 1, false) },
				"other user":   func(c string) []byte { return key.assert(rpID, rpOrigin, c, userHandle(9), flagsUV, 1, false) },
				"unknown passkey": func(c string) []byte {
					b := newSoftES256(t)
					b.credID = key.credID[:4]
					return b.assert(rpID, rpOrigin, c, handle, flagsUV, 1, false)
				},
			} {
				e.now = e.now.Add(6 * time.Minute) // keep clear of the failure block
				c, _ := e.challenge("/api/v1/auth/passkeys/login/begin", nil)
				if code, _ := e.passkeyLogin(body(c)); code != 401 {
					t.Fatalf("%s = %d", what, code)
				}
			}
			e.now = e.now.Add(6 * time.Minute) // let the failure block lapse
			chal, _ = e.challenge("/api/v1/auth/passkeys/login/begin", nil)
			w := e.do("POST", "/api/v1/auth/passkeys/login/finish", string(key.assert(rpID, rpOrigin, chal, handle, flagsUV, 5, false)), withOrigin(rpOrigin))
			if w.Code != 200 {
				t.Fatalf("login = %d %s", w.Code, w.Body)
			}
			pk, _ := cookieAndCSRF(t, w)
			if c, out := e.call(actor{pk, ""}, "GET", "/api/v1/auth/session", ""); c != 200 || !strings.Contains(out, `"username":"admin"`) || !strings.Contains(out, `"passkeys":1`) {
				t.Fatalf("session = %d %s", c, out)
			}
			// "remember" gave a long session.
			var rem int
			_ = e.st.Read().QueryRow(`SELECT remember FROM auth_sessions WHERE token_hash = ?`, hashToken(pk.Value)).Scan(&rem)
			if rem != 1 {
				t.Fatal("remember not applied")
			}
			// The counter must move forward.
			chal, _ = e.challenge("/api/v1/auth/passkeys/login/begin", nil)
			if c, _ := e.passkeyLogin(key.assert(rpID, rpOrigin, chal, handle, flagsUV, 5, false)); c != 401 {
				t.Fatalf("stale counter = %d", c)
			}
			e.now = e.now.Add(6 * time.Minute)
			chal, _ = e.challenge("/api/v1/auth/passkeys/login/begin", nil)
			if c, out := e.passkeyLogin(key.assert(rpID, rpOrigin, chal, handle, flagsUV, 6, false)); c != 200 {
				t.Fatalf("next counter = %d %s", c, out)
			}

			// Removing the passkey ends passkey sign-in.
			var items struct{ Passkeys []passkeyItem }
			_, out = e.call(admin, "GET", "/api/v1/auth/passkeys", "")
			_ = json.Unmarshal([]byte(out), &items)
			if c, _ := e.call(admin, "DELETE", "/api/v1/auth/passkeys/"+items.Passkeys[0].ID, `{"password":"`+testPW+`"}`); c != 200 {
				t.Fatalf("delete = %d", c)
			}
			e.now = e.now.Add(6 * time.Minute)
			chal, _ = e.challenge("/api/v1/auth/passkeys/login/begin", nil)
			if c, _ := e.passkeyLogin(key.assert(rpID, rpOrigin, chal, handle, flagsUV, 7, false)); c != 401 {
				t.Fatalf("removed passkey = %d", c)
			}
		})
	}
}

func TestPasskeysUnavailableWithoutStableOrigin(t *testing.T) {
	// Fails if passkeys are offered where no relying party can be determined:
	// behind a proxy without a configured public URL, on an IP address, or
	// over plain HTTP on a real host name.
	e := newEnv(t, Options{})
	e.setup()
	avail := func(host string, hdr map[string]string) bool {
		w := e.do("GET", "/api/v1/auth/session", "", func(r *http.Request) {
			r.Host = host
			for k, v := range hdr {
				r.Header.Set(k, v)
			}
		})
		var s sessionResponse
		_ = json.Unmarshal(w.Body.Bytes(), &s)
		return s.PasskeysAvailable
	}
	if !avail("localhost:8080", nil) {
		t.Error("localhost should offer passkeys")
	}
	if avail("nas.lan:8080", nil) {
		t.Error("plain HTTP on a host name must not")
	}
	if avail("192.168.1.5:8080", nil) {
		t.Error("an IP address must not")
	}
	if avail("localhost:8080", map[string]string{"X-Forwarded-Host": "gonzbd.example"}) {
		t.Error("a forwarded request without a public URL must not")
	}
	// With the public URL configured the answer no longer depends on the request.
	e2 := newEnv(t, Options{PublicURL: "https://gonzbd.example"})
	e2.setup()
	w := e2.do("GET", "/api/v1/auth/session", "", func(r *http.Request) { r.Header.Set("X-Forwarded-Host", "gonzbd.example") })
	var s sessionResponse
	_ = json.Unmarshal(w.Body.Bytes(), &s)
	if !s.PasskeysAvailable {
		t.Error("configured public URL should offer passkeys")
	}
	chalResp := e.do("POST", "/api/v1/auth/passkeys/login/begin", "{}", withOrigin("http://nas.lan"), func(r *http.Request) { r.Host = "nas.lan" })
	if chalResp.Code != 409 {
		t.Errorf("begin without a relying party = %d", chalResp.Code)
	}
}
