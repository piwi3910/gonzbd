package auth

import (
	"bufio"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/events"
)

// loginFrom is a sign-in attempt from a chosen address.
func (e *env) loginFrom(addr, user, pw, extra string) int {
	e.t.Helper()
	body := `{"username":"` + user + `","password":"` + pw + `"` + extra + `}`
	r := httptest.NewRequest("POST", "/api/v1/auth/login", strings.NewReader(body))
	r.Host, r.RemoteAddr = "gonzbd.test", addr
	r.Header.Set("Origin", sameOrigin)
	w := httptest.NewRecorder()
	e.h.ServeHTTP(w, r)
	return w.Code
}

// TestLimiterNotResetByOtherAccount fails if a successful sign-in to one
// account gives more guesses at another: with several users, anyone with an
// account could otherwise clear the counter and guess without limit.
func TestLimiterNotResetByOtherAccount(t *testing.T) {
	e := newEnv(t, Options{})
	admin := actor{}
	admin.ck, admin.csrf = e.setup()
	e.addUser(admin, "bob", "viewer") // signs bob in from 192.0.2.1
	const ip = "192.0.2.1:5555"

	// Four guesses at admin, bob signs in to his own account, the fifth guess.
	for i := 0; i < 4; i++ {
		if c := e.loginFrom(ip, "admin", "wrong password", ""); c != 401 {
			t.Fatalf("guess %d = %d", i, c)
		}
	}
	if c := e.loginFrom(ip, "bob", testPW, ""); c != 200 {
		t.Fatalf("bob = %d", c)
	}
	if c := e.loginFrom(ip, "admin", "wrong password", ""); c != 401 {
		t.Fatalf("fifth guess = %d", c)
	}
	// The account is blocked: from this address and from any other, with the right password too.
	for _, addr := range []string{ip, "198.51.100.7:1"} {
		if c := e.loginFrom(addr, "admin", testPW, ""); c != 429 {
			t.Fatalf("admin from %s after five failures = %d, want 429", addr, c)
		}
	}
	// Bob's success did not clear the address either: more guesses at other
	// names from the same address run into the address limit.
	e.now = e.now.Add(blockDuration + time.Second)
	for i := 0; i < 4; i++ {
		e.loginFrom(ip, "carol", "x", "")
	}
	e.loginFrom(ip, "bob", testPW, "") // success: must not clear
	e.loginFrom(ip, "dave", "x", "")
	if c := e.loginFrom(ip, "bob", testPW, ""); c != 429 {
		t.Fatalf("address after five failures and a success = %d, want 429", c)
	}
	// The account block backs off: it lasts longer the second time.
	e.now = e.now.Add(blockDuration + time.Second)
	if c := e.loginFrom("203.0.113.9:1", "admin", testPW, ""); c != 200 {
		t.Fatalf("admin after the block = %d", c)
	}
}

func TestAccountBackoffGrows(t *testing.T) {
	l := newLimiter(func() time.Time { return time.Unix(1_000_000, 0) })
	var last time.Duration
	for round := 0; round < 3; round++ {
		for i := 0; i < maxFailures; i++ {
			l.failAccount("Admin")
		}
		d := l.accountBlockedFor("admin")
		if d <= last {
			t.Fatalf("round %d: block %v is not longer than %v", round, d, last)
		}
		last = d
		l.mu.Lock()
		l.accts["admin"].blockedUntil = time.Unix(1_000_000, 0).Add(-time.Second) // the block has ended
		l.mu.Unlock()
	}
}

// TestTOTPGuessingLimited fails if a second-factor guess is free once the
// password is known: wrong codes and recovery codes count against the account
// even though the password was right, from any address.
func TestTOTPGuessingLimited(t *testing.T) {
	e := newEnv(t, Options{})
	ck, csrf := e.setup()
	admin := actor{ck, csrf}
	c, out := e.call(admin, "POST", "/api/v1/auth/totp/enrol", `{"password":"`+testPW+`"}`)
	if c != 200 {
		t.Fatalf("enrol = %d %s", c, out)
	}
	var enrol struct{ Secret string }
	_ = json.Unmarshal([]byte(out), &enrol)
	secret, _ := b32.DecodeString(enrol.Secret)
	codeAt := func(d time.Time) string { return totpCode(secret, uint64(d.Unix()/30)) } //nolint:gosec // test times are positive
	if c, out := e.call(admin, "POST", "/api/v1/auth/totp/confirm", `{"code":"`+codeAt(e.now)+`"}`); c != 200 {
		t.Fatalf("confirm = %d %s", c, out)
	}
	e.now = e.now.Add(90 * time.Second)

	// Each guess from a different address, so only the account can stop them.
	for i := 0; i < 5; i++ {
		addr := "198.51.100." + itoa(int64(10+i)) + ":1"
		extra := `,"totp":"000001"`
		if i%2 == 1 {
			extra = `,"recoveryCode":"AAAAA-AAAAA"`
		}
		if c := e.loginFrom(addr, "admin", testPW, extra); c != 401 {
			t.Fatalf("guess %d = %d", i, c)
		}
	}
	if c := e.loginFrom("198.51.100.99:1", "admin", testPW, `,"totp":"`+codeAt(e.now)+`"`); c != 429 {
		t.Fatalf("right password and code after five wrong guesses = %d, want 429", c)
	}
	e.now = e.now.Add(blockDuration + time.Second)
	if c := e.loginFrom("198.51.100.99:1", "admin", testPW, `,"totp":"`+codeAt(e.now)+`"`); c != 200 {
		t.Fatalf("after the block = %d", c)
	}
}

// TestPasskeyRegisterNeedsReauth fails if a passkey can be registered,
// removed, or two-factor codes enrolled by a bare session: each needs the
// current password (and the code when two-factor is on), a wrong answer counts
// against the account, and adding and removing are reported.
func TestPasskeyRegisterNeedsReauth(t *testing.T) {
	var changes []PasskeyChange
	e := newEnv(t, Options{PublicURL: rpOrigin, OnPasskey: func(c PasskeyChange) { changes = append(changes, c) }})
	ck, csrf := e.setup()
	admin := actor{ck, csrf}
	for what, body := range map[string]string{"empty": `{}`, "wrong": `{"password":"wrong password"}`} {
		if c, _ := e.call(admin, "POST", "/api/v1/auth/passkeys/register/begin", body); c != 403 {
			t.Fatalf("register/begin with %s password = %d", what, c)
		}
		if c, _ := e.call(admin, "POST", "/api/v1/auth/totp/enrol", body); c != 403 {
			t.Fatalf("totp/enrol with %s password = %d", what, c)
		}
	}
	key := newSoftES256(t)
	chal, _ := e.challenge("/api/v1/auth/passkeys/register/begin", &admin)
	if c, out := e.call(admin, "POST", "/api/v1/auth/passkeys/register/finish", string(key.register(rpID, rpOrigin, chal, "Laptop", flagsUV|flagAT))); c != 200 {
		t.Fatalf("register = %d %s", c, out)
	}
	if len(changes) != 1 || !changes[0].Added || changes[0].Name != "Laptop" || changes[0].User != "admin" {
		t.Fatalf("changes = %+v", changes)
	}
	var items struct{ Passkeys []passkeyItem }
	_, out := e.call(admin, "GET", "/api/v1/auth/passkeys", "")
	_ = json.Unmarshal([]byte(out), &items)
	path := "/api/v1/auth/passkeys/" + items.Passkeys[0].ID
	if c, _ := e.call(admin, "DELETE", path, ``); c != 400 {
		t.Fatalf("delete without a body = %d", c)
	}
	if c, _ := e.call(admin, "DELETE", path, `{"password":"wrong password"}`); c != 403 {
		t.Fatalf("delete with a wrong password = %d", c)
	}
	if c, _ := e.call(admin, "DELETE", path, `{"password":"`+testPW+`"}`); c != 200 {
		t.Fatalf("delete = %d", c)
	}
	if len(changes) != 2 || changes[1].Added || changes[1].Name != "Laptop" {
		t.Fatalf("changes = %+v", changes)
	}
	// Guessing the password through these routes hits the account limit.
	for i := 0; i < maxFailures; i++ {
		e.call(admin, "POST", "/api/v1/auth/passkeys/register/begin", `{"password":"nope nope nope"}`)
	}
	if c, _ := e.call(admin, "POST", "/api/v1/auth/passkeys/register/begin", `{"password":"`+testPW+`"}`); c != 429 {
		t.Fatalf("after repeated wrong passwords = %d, want 429", c)
	}
	if c, _ := e.call(admin, "POST", "/api/v1/auth/totp/disable", `{"password":"`+testPW+`"}`); c != 429 {
		t.Fatalf("totp/disable while the account is blocked = %d, want 429", c)
	}
	if c, _ := e.call(admin, "POST", "/api/v1/auth/password", `{"currentPassword":"`+testPW+`","newPassword":"another long one"}`); c != 429 {
		t.Fatalf("password change while the account is blocked = %d, want 429", c)
	}
}

// TestResetRevokesPasskeys fails if a password reset (an admin's, or the
// command line's) leaves the user's passkeys or sessions behind, or the
// command line cannot opt out with keepPasskeys.
func TestResetRevokesPasskeys(t *testing.T) {
	e := newEnv(t, Options{})
	ck, csrf := e.setup()
	admin := actor{ck, csrf}
	bob := e.addUser(admin, "bob", "viewer")
	addKey := func() {
		t.Helper()
		err := e.st.Tx(context.Background(), func(tx *sql.Tx) error {
			_, err := tx.Exec(`INSERT INTO passkeys(user_id, credential_id, public_key, alg, sign_count, name, created_at)
				SELECT id, randomblob(16), x'00', -7, 0, 'k', '2026-01-01T00:00:00Z' FROM users WHERE username = 'bob'`)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	count := func(q string) int {
		t.Helper()
		var n int
		if err := e.st.Read().QueryRow(q).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	const keys = `SELECT COUNT(*) FROM passkeys`
	const sessions = `SELECT COUNT(*) FROM auth_sessions WHERE user_id = (SELECT id FROM users WHERE username = 'bob')`

	addKey()
	// Changing one's own password through the API keeps the user's own passkeys (they are not the stolen part).
	if c, out := e.call(bob, "POST", "/api/v1/auth/password", `{"currentPassword":"`+testPW+`","newPassword":"bob new password"}`); c != 200 {
		t.Fatalf("own password change = %d %s", c, out)
	}
	if count(keys) != 1 {
		t.Fatal("an own password change removed the passkey")
	}
	// An admin's reset removes passkeys and sessions.
	var id int64
	_ = e.st.Read().QueryRow(`SELECT id FROM users WHERE username = 'bob'`).Scan(&id)
	if c, out := e.call(admin, "PATCH", "/api/v1/users/"+itoa(id), `{"password":"admin set password"}`); c != 200 {
		t.Fatalf("admin reset = %d %s", c, out)
	}
	if count(keys) != 0 || count(sessions) != 0 {
		t.Fatalf("after an admin reset: %d passkeys, %d sessions", count(keys), count(sessions))
	}
	addKey()
	if c, _ := e.call(admin, "PATCH", "/api/v1/users/"+itoa(id), `{"resetTotp":true}`); c != 200 {
		t.Fatalf("reset totp = %d", c)
	}
	if count(keys) != 0 {
		t.Fatal("a two-factor reset left the passkey")
	}
	// The command line: removes by default, keeps on request.
	addKey()
	if _, err := ResetPassword(context.Background(), e.st, "bob", "cli password 1", false, true); err != nil {
		t.Fatal(err)
	}
	if count(keys) != 1 {
		t.Fatal("keepPasskeys removed the passkey")
	}
	if _, err := ResetPassword(context.Background(), e.st, "bob", "cli password 2", false, false); err != nil {
		t.Fatal(err)
	}
	if count(keys) != 0 {
		t.Fatal("the reset left the passkey")
	}
}

// TestRevokedSessionEndsEventStream fails if a revoked session keeps
// receiving the live event stream it opened before.
func TestRevokedSessionEndsEventStream(t *testing.T) {
	e := newEnv(t, Options{})
	ck, _ := e.setup()
	other, code, _ := e.login("admin", testPW, "", "")
	if code != 200 {
		t.Fatal(code)
	}
	bus := events.NewBus(time.Second)
	bus.SetGuard(e.svc.SessionValid, 20*time.Millisecond)
	mux := http.NewServeMux()
	e.svc.Routes(mux)
	mux.Handle("GET /api/v1/events", bus.Handler())
	srv := httptest.NewServer(e.svc.Middleware(mux))
	defer srv.Close()

	req, _ := http.NewRequest("GET", srv.URL+"/api/v1/events", nil)
	req.AddCookie(ck)
	resp, err := http.DefaultClient.Do(req)
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("stream: %v %v", resp, err)
	}
	defer func() { _ = resp.Body.Close() }()
	ended := make(chan struct{})
	go func() {
		defer close(ended)
		sc := bufio.NewScanner(resp.Body)
		for sc.Scan() {
		}
	}()
	select {
	case <-ended:
		t.Fatal("the stream ended while its session was valid")
	case <-time.After(150 * time.Millisecond):
	}
	// The other browser signs the first one out.
	_, out := e.call(other, "GET", "/api/v1/sessions", "")
	var list struct{ Sessions []sessionItem }
	_ = json.Unmarshal([]byte(out), &list)
	for _, s := range list.Sessions {
		if !s.Current {
			if c, out := e.call(other, "DELETE", "/api/v1/sessions/"+s.ID, ""); c != 200 {
				t.Fatalf("revoke = %d %s", c, out)
			}
		}
	}
	select {
	case <-ended:
	case <-time.After(3 * time.Second):
		t.Fatal("the stream outlived its revoked session")
	}
}

// TestRSAExponentChecked fails if a passkey with a tiny or even RSA exponent is accepted.
func TestRSAExponentChecked(t *testing.T) {
	mod := make([]byte, 256)
	mod[0], mod[255] = 0x80, 1
	for e, ok := range map[string][]byte{"1": {1}, "2": {2}, "even": {1, 0, 0}, "65537": {1, 0, 1}} {
		cose := cborMapOf(cborInt(1), cborInt(3), cborInt(3), cborInt(algRS256), cborInt(-1), cborBytes(mod), cborInt(-2), cborBytes(ok))
		_, err := parsePublicKey(cose, algRS256)
		if (err == nil) != (e == "65537") {
			t.Errorf("exponent %s: err = %v", e, err)
		}
	}
}

// TestPasskeyBeginFloodLimited fails if one address can issue unlimited
// unauthenticated challenges and so push real users' challenges out.
func TestPasskeyBeginFloodLimited(t *testing.T) {
	e := newEnv(t, Options{PublicURL: rpOrigin})
	e.setup()
	var limited bool
	for i := 0; i < maxBegins+5; i++ {
		w := e.do("POST", "/api/v1/auth/passkeys/login/begin", "{}", withOrigin(rpOrigin))
		if w.Code == 429 {
			limited = i >= maxBegins
			break
		}
	}
	if !limited {
		t.Fatal("no limit on passkey sign-in challenges")
	}
	e.now = e.now.Add(beginWindow + time.Second)
	if w := e.do("POST", "/api/v1/auth/passkeys/login/begin", "{}", withOrigin(rpOrigin)); w.Code != 200 {
		t.Fatalf("after the window = %d", w.Code)
	}
}

// TestRecoverySocketPrivate fails if the recovery socket can be reached
// through a directory other users may enter.
func TestRecoverySocketPrivate(t *testing.T) {
	dir, err := os.MkdirTemp("/tmp", "gz")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	e := newEnv(t, Options{})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { _ = e.svc.ServeLocal(ctx, dir); close(done) }()
	defer func() { cancel(); <-done }()
	var st os.FileInfo
	for i := 0; i < 100; i++ {
		if st, err = os.Stat(dir + "/" + LocalSocketDir); err == nil {
			if _, e2 := os.Stat(SocketPath(dir)); e2 == nil {
				break
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	if err != nil || st.Mode().Perm() != 0o700 {
		t.Fatalf("socket directory: %v %v", st, err)
	}
}
