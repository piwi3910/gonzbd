package auth

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

type kioskMade struct {
	UserInfo
	Token      string `json:"token"`
	SignInPath string `json:"signInPath"`
}

func (e *env) makeKiosk(admin actor, name string) kioskMade {
	e.t.Helper()
	code, out := e.call(admin, "POST", "/api/v1/users", `{"username":"`+name+`","role":"viewer","signIn":"token"}`)
	if code != 201 {
		e.t.Fatalf("create kiosk = %d %s", code, out)
	}
	var k kioskMade
	if err := json.Unmarshal([]byte(out), &k); err != nil {
		e.t.Fatal(err)
	}
	return k
}

func (e *env) tokenLogin(token, addr string) (*tokenResult, actor) {
	e.t.Helper()
	w := e.do("POST", pathTokenLogin, `{"token":"`+token+`"}`, withOrigin(sameOrigin), func(r *http.Request) {
		if addr != "" {
			r.RemoteAddr = addr
		}
	})
	if w.Code != 200 {
		return &tokenResult{w.Code, w.Body.String()}, actor{}
	}
	ck, csrf := cookieAndCSRF(e.t, w)
	return &tokenResult{w.Code, w.Body.String()}, actor{ck, csrf}
}

type tokenResult struct {
	code int
	body string
}

func TestKioskTokenSignIn(t *testing.T) {
	// Fails if the token is stored in the clear, the account can sign in any
	// way but the token, or the session is more than a viewer's.
	e := newEnv(t, Options{})
	ck, csrf := e.setup()
	admin := actor{ck, csrf}
	k := e.makeKiosk(admin, "Kiosk")
	if !k.TokenOnly || !k.HasToken || k.Role != RoleViewer || k.TOTP || k.Passkeys != 0 {
		t.Fatalf("kiosk = %+v", k.UserInfo)
	}
	if !strings.HasPrefix(k.SignInPath, "/login?token=") || !strings.HasSuffix(k.SignInPath, k.Token) || len(k.Token) < 32 {
		t.Fatalf("token %q path %q", k.Token, k.SignInPath)
	}
	// The token is shown once: not by the list, and only its hash is stored.
	if c, out := e.call(admin, "GET", "/api/v1/users", ""); c != 200 || strings.Contains(out, k.Token) || strings.Contains(out, "sha") {
		t.Fatalf("list leaks the token: %d %s", c, out)
	}
	var hash, pw string
	if err := e.st.Read().QueryRow(`SELECT token_hash, password_hash FROM users WHERE id = ?`, k.ID).Scan(&hash, &pw); err != nil {
		t.Fatal(err)
	}
	if hash != hashToken(k.Token) || strings.Contains(hash, k.Token) || pw != "" {
		t.Fatalf("stored hash %q password %q", hash, pw)
	}

	r, kiosk := e.tokenLogin(k.Token, "")
	if r.code != 200 || !strings.Contains(r.body, `"role":"viewer"`) || !strings.Contains(r.body, `"tokenOnly":true`) {
		t.Fatalf("token sign-in = %d %s", r.code, r.body)
	}
	if c, _ := e.call(kiosk, "GET", "/api/v1/queue", ""); c != 200 {
		t.Fatalf("kiosk reads = %d", c)
	}
	if c, _ := e.call(kiosk, "POST", "/api/v1/queue", `{}`); c != 403 {
		t.Fatalf("kiosk writes = %d", c)
	}
	// It has no password, passkey or two-factor codes, and cannot add any.
	for _, p := range []string{"/api/v1/auth/password", "/api/v1/auth/totp/enrol", "/api/v1/auth/passkeys/register/begin"} {
		if c, _ := e.call(kiosk, "POST", p, `{"password":"x","currentPassword":"x","newPassword":"another long one"}`); c != 403 {
			t.Fatalf("kiosk POST %s = %d", p, c)
		}
	}
	if _, code, _ := e.login("Kiosk", "", "", ""); code == 200 {
		t.Fatal("the kiosk signed in with an empty password")
	}
	if _, code, _ := e.login("Kiosk", testPW, "", ""); code == 200 {
		t.Fatal("the kiosk signed in with a password")
	}
	if c, out := e.call(admin, "PATCH", "/api/v1/users/"+itoa(k.ID), `{"password":"`+testPW+`"}`); c != 409 {
		t.Fatalf("set a password on a kiosk = %d %s", c, out)
	}
	// The list shows the last sign-in.
	_, out := e.call(admin, "GET", "/api/v1/users", "")
	if !strings.Contains(out, `"lastSignInAt":"2026-01-01T12:00:00Z"`) {
		t.Fatalf("no last sign-in in %s", out)
	}
	// A token for another origin is refused: it is a POST like any other.
	if w := e.do("POST", pathTokenLogin, `{"token":"`+k.Token+`"}`, withOrigin("http://evil.test")); w.Code != 403 {
		t.Fatalf("cross-site token sign-in = %d", w.Code)
	}
}

func TestKioskTokenRevoke(t *testing.T) {
	// Fails if rotating or revoking leaves the old token or a session alive,
	// or if bad tokens are not counted by the limiter.
	e := newEnv(t, Options{})
	ck, csrf := e.setup()
	admin := actor{ck, csrf}
	k := e.makeKiosk(admin, "Kiosk")
	r, kiosk := e.tokenLogin(k.Token, "")
	if r.code != 200 {
		t.Fatalf("sign-in = %d", r.code)
	}

	// Rotate: the old token and the kiosk's sessions end; the new token works.
	code, out := e.call(admin, "POST", "/api/v1/users/"+itoa(k.ID)+"/token", "")
	var rot kioskMade
	_ = json.Unmarshal([]byte(out), &rot)
	if code != 200 || rot.Token == "" || rot.Token == k.Token {
		t.Fatalf("rotate = %d %s", code, out)
	}
	if c, _ := e.call(kiosk, "GET", "/api/v1/queue", ""); c != 401 {
		t.Fatalf("session after rotate = %d", c)
	}
	if r, _ := e.tokenLogin(k.Token, ""); r.code != 401 {
		t.Fatalf("old token after rotate = %d", r.code)
	}
	r, kiosk = e.tokenLogin(rot.Token, "")
	if r.code != 200 {
		t.Fatalf("new token = %d %s", r.code, r.body)
	}

	// Revoke: sessions end, no token signs in, the account stays listed.
	if c, out := e.call(admin, "DELETE", "/api/v1/users/"+itoa(k.ID)+"/token", ""); c != 200 || !strings.Contains(out, `"hasToken":false`) || !strings.Contains(out, `"tokenOnly":true`) {
		t.Fatalf("revoke = %d %s", c, out)
	}
	if c, _ := e.call(kiosk, "GET", "/api/v1/queue", ""); c != 401 {
		t.Fatalf("session after revoke = %d", c)
	}
	if r, _ := e.tokenLogin(rot.Token, ""); r.code != 401 {
		t.Fatalf("revoked token = %d", r.code)
	}
	// An empty or malformed token never matches a revoked account.
	for i, tok := range []string{"", itoa(k.ID) + ".", itoa(k.ID), "x"} {
		if r, _ := e.tokenLogin(tok, "192.0.2."+itoa(int64(i+50))+":1"); r.code != 401 {
			t.Fatalf("token %q = %d", tok, r.code)
		}
	}
	// A password account has no token to rotate or revoke.
	other := e.addUser(admin, "plain", "viewer")
	_ = other
	if c, _ := e.call(admin, "POST", "/api/v1/users/1/token", ""); c != 409 {
		t.Fatalf("rotate for a password account = %d", c)
	}
	if c, _ := e.call(admin, "DELETE", "/api/v1/users/1/token", ""); c != 409 {
		t.Fatalf("revoke for a password account = %d", c)
	}
	// A viewer cannot rotate or revoke.
	if c, _ := e.call(other, "POST", "/api/v1/users/"+itoa(k.ID)+"/token", ""); c != 403 {
		t.Fatalf("viewer rotates = %d", c)
	}

	// Bad tokens count toward the limiter: five from one address block it, and
	// five against one kiosk from many addresses block that kiosk.
	k2 := e.makeKiosk(admin, "Lobby")
	bad := itoa(k2.ID) + ".wrong"
	for i := 0; i < maxFailures; i++ {
		addr := "198.51.100." + itoa(int64(i+10)) + ":1"
		if r, _ := e.tokenLogin(bad, addr); r.code != 401 {
			t.Fatalf("bad token %d = %d", i, r.code)
		}
	}
	if r, _ := e.tokenLogin(k2.Token, "198.51.100.99:1"); r.code != 429 {
		t.Fatalf("right token while the kiosk is blocked = %d, want 429", r.code)
	}
	for i := 0; i < maxFailures; i++ {
		if r, _ := e.tokenLogin("nope", "203.0.113.7:1"); r.code != 401 {
			t.Fatalf("garbage token %d = %d", i, r.code)
		}
	}
	if r, _ := e.tokenLogin(k.Token, "203.0.113.7:1"); r.code != 429 {
		t.Fatalf("address after five bad tokens = %d, want 429", r.code)
	}
}

func TestKioskNeverAdmin(t *testing.T) {
	// Fails if a token-only account can be created as, promoted to or written
	// as an admin by any path, including straight into the table.
	e := newEnv(t, Options{})
	ck, csrf := e.setup()
	admin := actor{ck, csrf}
	if c, out := e.call(admin, "POST", "/api/v1/users", `{"username":"Wall","role":"admin","signIn":"token"}`); c != 400 {
		t.Fatalf("create a token-only admin = %d %s", c, out)
	}
	if c, out := e.call(admin, "POST", "/api/v1/users", `{"username":"Wall","role":"viewer","signIn":"token","password":"`+testPW+`"}`); c != 400 {
		t.Fatalf("a token-only account with a password = %d %s", c, out)
	}
	if c, _ := e.call(admin, "POST", "/api/v1/users", `{"username":"Wall","role":"viewer","signIn":"magic"}`); c != 400 {
		t.Fatalf("unknown sign-in method = %d", c)
	}
	k := e.makeKiosk(admin, "Kiosk")
	if c, out := e.call(admin, "PATCH", "/api/v1/users/"+itoa(k.ID), `{"role":"admin"}`); c != 409 {
		t.Fatalf("promote a kiosk = %d %s", c, out)
	}
	// Setting the role to viewer again is harmless.
	if c, _ := e.call(admin, "PATCH", "/api/v1/users/"+itoa(k.ID), `{"role":"viewer"}`); c != 200 {
		t.Fatalf("keep a kiosk a viewer = %d", c)
	}
	// The database refuses it too.
	exec := func(q string, args ...any) error {
		return e.st.Tx(t.Context(), func(tx *sql.Tx) error { _, err := tx.Exec(q, args...); return err })
	}
	if err := exec(`UPDATE users SET role = 'admin' WHERE id = ?`, k.ID); err == nil {
		t.Fatal("the database let a token-only account become an admin")
	}
	if err := exec(`INSERT INTO users(username, password_hash, role, created_at, updated_at, token_only) VALUES('x','','admin','t','t',1)`); err == nil {
		t.Fatal("the database let a token-only admin be inserted")
	}
	// The password reset command leaves a kiosk alone.
	if _, err := ResetPassword(t.Context(), e.st, "Kiosk", testPW, false, false); err == nil {
		t.Fatal("reset-password gave a kiosk a password")
	}
}
