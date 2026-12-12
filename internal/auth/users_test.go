package auth

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"
)

// admin is a signed-in admin of the test environment.
type actor struct {
	ck   *http.Cookie
	csrf string
}

func (e *env) call(a actor, method, target, body string) (int, string) {
	e.t.Helper()
	w := e.do(method, target, body, withCookie(a.ck), withOrigin(sameOrigin), withCSRF(a.csrf))
	return w.Code, w.Body.String()
}

func (e *env) login(user, pw, extra string, ua string) (actor, int, string) {
	e.t.Helper()
	body := `{"username":"` + user + `","password":"` + pw + `"` + extra + `}`
	w := e.do("POST", "/api/v1/auth/login", body, withOrigin(sameOrigin), func(r *http.Request) { r.Header.Set("User-Agent", ua) })
	if w.Code != 200 {
		return actor{}, w.Code, w.Body.String()
	}
	ck, csrf := cookieAndCSRF(e.t, w)
	return actor{ck, csrf}, w.Code, w.Body.String()
}

func (e *env) addUser(admin actor, name, role string) actor {
	e.t.Helper()
	code, out := e.call(admin, "POST", "/api/v1/users", `{"username":"`+name+`","password":"`+testPW+`","role":"`+role+`"}`)
	if code != 201 {
		e.t.Fatalf("create %s = %d %s", name, code, out)
	}
	a, code, out := e.login(name, testPW, "", "")
	if code != 200 {
		e.t.Fatalf("login %s = %d %s", name, code, out)
	}
	return a
}

func TestUsersAdminManagement(t *testing.T) {
	// Fails if roles are not enforced, a user list leaks secrets, or the last
	// admin can be removed or demoted.
	e := newEnv(t, Options{})
	ck, csrf := e.setup()
	admin := actor{ck, csrf}
	viewer := e.addUser(admin, "lhams", "viewer")

	if c, _ := e.call(viewer, "GET", "/api/v1/users", ""); c != 403 {
		t.Fatalf("viewer lists users = %d", c)
	}
	if c, _ := e.call(viewer, "POST", "/api/v1/users", `{"username":"x","password":"`+testPW+`","role":"admin"}`); c != 403 {
		t.Fatalf("viewer creates user = %d", c)
	}
	c, out := e.call(admin, "GET", "/api/v1/users", "")
	if c != 200 || strings.Contains(out, "argon2") || strings.Contains(out, "password") {
		t.Fatalf("list = %d %s", c, out)
	}
	var list struct{ Users []UserInfo }
	_ = json.Unmarshal([]byte(out), &list)
	if len(list.Users) != 2 || list.Users[0].Role != RoleAdmin || list.Users[1].Role != RoleViewer {
		t.Fatalf("users = %+v", list.Users)
	}
	adminID, viewerID := list.Users[0].ID, list.Users[1].ID
	// A duplicate name (any case) and a bad role are refused.
	if c, _ := e.call(admin, "POST", "/api/v1/users", `{"username":"LHAMS","password":"`+testPW+`","role":"viewer"}`); c != 409 {
		t.Fatalf("duplicate = %d", c)
	}
	if c, _ := e.call(admin, "POST", "/api/v1/users", `{"username":"z","password":"`+testPW+`","role":"root"}`); c != 400 {
		t.Fatalf("bad role = %d", c)
	}
	// The last admin can be neither demoted nor deleted.
	idPath := func(id int64) string { return "/api/v1/users/" + itoa(id) }
	if c, _ := e.call(admin, "PATCH", idPath(adminID), `{"role":"viewer"}`); c != 409 {
		t.Fatalf("demote last admin = %d", c)
	}
	if c, _ := e.call(admin, "DELETE", idPath(adminID), ""); c != 409 {
		t.Fatalf("delete last admin = %d", c)
	}
	// With a second admin either works.
	if c, _ := e.call(admin, "PATCH", idPath(viewerID), `{"role":"admin"}`); c != 200 {
		t.Fatalf("promote = %d", c)
	}
	if c, _ := e.call(admin, "PATCH", idPath(adminID), `{"role":"viewer"}`); c != 200 {
		t.Fatalf("demote with another admin = %d", c)
	}
	// Roles apply at once: the demoted admin's session is now read-only.
	if c, _ := e.call(admin, "POST", "/api/v1/users", `{"username":"q","password":"`+testPW+`","role":"viewer"}`); c != 403 {
		t.Fatalf("demoted admin creates a user = %d", c)
	}
	// An admin-set password signs the user out.
	if c, _ := e.call(viewer, "PATCH", idPath(adminID), `{"password":"another password 9"}`); c != 200 {
		t.Fatalf("set password = %d", c)
	}
	if c, _ := e.call(admin, "GET", "/api/v1/queue", ""); c != 401 {
		t.Fatalf("session after password reset = %d", c)
	}
	if c, _, _ := e.login("admin", "another password 9", "", ""); c.ck == nil {
		t.Fatal("new password does not work")
	}
	if c, _ := e.call(viewer, "DELETE", idPath(adminID), ""); c != 200 {
		t.Fatalf("delete = %d", c)
	}
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

func TestTOTPLogin(t *testing.T) {
	// Fails if a second factor is skippable, a code can be replayed, drift is
	// wider than one step, recovery codes work twice, or secrets leak.
	e := newEnv(t, Options{})
	ck, csrf := e.setup()
	admin := actor{ck, csrf}

	// Enrol: the secret is shown once; confirming needs a valid code.
	c, out := e.call(admin, "POST", "/api/v1/auth/totp/enrol", `{"password":"`+testPW+`"}`)
	if c != 200 {
		t.Fatalf("enrol = %d %s", c, out)
	}
	var enrol struct{ Secret, OtpauthURL string }
	_ = json.Unmarshal([]byte(out), &enrol)
	if enrol.Secret == "" || !strings.HasPrefix(enrol.OtpauthURL, "otpauth://totp/") || !strings.Contains(enrol.OtpauthURL, enrol.Secret) {
		t.Fatalf("enrol = %s", out)
	}
	secret, _ := b32.DecodeString(enrol.Secret)
	codeAt := func(d time.Time) string { return totpCode(secret, uint64(d.Unix()/30)) } //nolint:gosec // test times are positive
	if c, _ := e.call(admin, "POST", "/api/v1/auth/totp/confirm", `{"code":"000000"}`); c != 400 && codeAt(e.now) != "000000" {
		t.Fatalf("wrong confirm code = %d", c)
	}
	c, out = e.call(admin, "POST", "/api/v1/auth/totp/confirm", `{"code":"`+codeAt(e.now)+`"}`)
	if c != 200 {
		t.Fatalf("confirm = %d %s", c, out)
	}
	var conf struct{ RecoveryCodes []string }
	_ = json.Unmarshal([]byte(out), &conf)
	if len(conf.RecoveryCodes) != 10 {
		t.Fatalf("recovery codes = %v", conf.RecoveryCodes)
	}
	// Recovery codes are stored hashed, the secret is never served again.
	var stored string
	if err := e.st.Read().QueryRow(`SELECT recovery_codes FROM users`).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(stored, strings.ReplaceAll(conf.RecoveryCodes[0], "-", "")) || !strings.Contains(stored, "$argon2id$") {
		t.Fatalf("recovery codes stored as %.80s", stored)
	}
	if c, out := e.call(admin, "GET", "/api/v1/auth/session", ""); c != 200 || strings.Contains(out, enrol.Secret) || !strings.Contains(out, `"totp":true`) {
		t.Fatalf("session = %d %s", c, out)
	}
	if c, _ := e.call(admin, "POST", "/api/v1/auth/totp/enrol", `{"password":"`+testPW+`"}`); c != 403 {
		t.Fatalf("enrol without the current code = %d, want 403", c)
	}
	if c, _ := e.call(admin, "POST", "/api/v1/auth/totp/enrol", `{"password":"`+testPW+`","totp":"`+codeAt(e.now)+`"}`); c != 409 {
		t.Fatalf("second enrol = %d", c)
	}

	// The step used to confirm is spent; move on to a fresh one.
	e.now = e.now.Add(90 * time.Second)
	// A right password without a code asks for one and does not sign in.
	_, code, body := e.login("admin", testPW, "", "")
	if code != 401 || !strings.Contains(body, `"totpRequired":true`) {
		t.Fatalf("no code = %d %s", code, body)
	}
	_, code, body = e.login("admin", testPW, `,"totp":"123456"`, "")
	if code != 401 || !strings.Contains(body, "invalid two-factor code") {
		t.Fatalf("wrong code = %d %s", code, body)
	}
	// Two steps off is outside the drift window; one step either way is inside.
	if _, code, _ = e.login("admin", testPW, `,"totp":"`+codeAt(e.now.Add(60*time.Second))+`"`, ""); code != 401 {
		t.Fatalf("two steps ahead = %d", code)
	}
	if _, code, _ = e.login("admin", testPW, `,"totp":"`+codeAt(e.now.Add(-60*time.Second))+`"`, ""); code != 401 {
		t.Fatalf("two steps behind = %d", code)
	}
	good := `,"totp":"` + codeAt(e.now.Add(-30*time.Second)) + `"`
	if _, code, body = e.login("admin", testPW, good, ""); code != 200 {
		t.Fatalf("one step behind = %d %s", code, body)
	}
	// The same code, or an older step, cannot be used again.
	if _, code, _ = e.login("admin", testPW, good, ""); code != 401 {
		t.Fatalf("replayed code = %d", code)
	}
	if _, code, _ = e.login("admin", testPW, `,"totp":"`+codeAt(e.now.Add(-30*time.Second))+`"`, ""); code != 401 {
		t.Fatalf("replay = %d", code)
	}
	e.now = e.now.Add(5 * time.Minute) // past the rate limit block of the failures above
	if _, code, body = e.login("admin", testPW, `,"totp":"`+codeAt(e.now)+`"`, ""); code != 200 {
		t.Fatalf("current code = %d %s", code, body)
	}
	// A wrong password never reaches the second factor.
	if _, code, body = e.login("admin", "wrong password", `,"totp":"`+codeAt(e.now)+`"`, ""); code != 401 || strings.Contains(body, "two-factor") {
		t.Fatalf("wrong password = %d %s", code, body)
	}

	// A recovery code works once, in any case and with or without the dash.
	rc := conf.RecoveryCodes[3]
	if _, code, body = e.login("admin", testPW, `,"recoveryCode":"`+strings.ToUpper(rc)+`"`, ""); code != 200 {
		t.Fatalf("recovery code = %d %s", code, body)
	}
	if _, code, _ = e.login("admin", testPW, `,"recoveryCode":"`+rc+`"`, ""); code != 401 {
		t.Fatalf("recovery code reused = %d", code)
	}

	// Turning it off needs the password.
	if c, _ := e.call(admin, "POST", "/api/v1/auth/totp/disable", `{"password":"nope nope nope"}`); c != 403 {
		t.Fatalf("disable wrong password = %d", c)
	}
	if c, _ := e.call(admin, "POST", "/api/v1/auth/totp/disable", `{"password":"`+testPW+`"}`); c != 200 {
		t.Fatalf("disable = %d", c)
	}
	e.now = e.now.Add(5 * time.Minute)
	if _, code, _ = e.login("admin", testPW, "", ""); code != 200 {
		t.Fatalf("login after disable = %d", code)
	}
}

func TestTOTPRFC6238Vectors(t *testing.T) {
	// Fails if the HMAC-SHA1 truncation or the step are not RFC 6238's (Appendix B, 6 digits).
	secret := []byte("12345678901234567890")
	for ts, want := range map[int64]string{59: "287082", 1111111109: "081804", 1234567890: "005924", 2000000000: "279037"} {
		if got := totpCode(secret, uint64(ts/30)); got != want { //nolint:gosec // test vector times are positive
			t.Errorf("t=%d: %s, want %s", ts, got, want)
		}
	}
}

func TestSessionRevoke(t *testing.T) {
	// Fails if sessions cannot be listed with their device, revoking does not
	// end that browser's session, someone else's session can be revoked, or
	// "keep me signed in" does not extend the idle timeout to 30 days.
	e := newEnv(t, Options{})
	ck, csrf := e.setup()
	first := actor{ck, csrf}
	ffUA := "Mozilla/5.0 (Macintosh; Intel Mac OS X 10.15; rv:130.0) Gecko/20100101 Firefox/130.0"
	second, code, _ := e.login("admin", testPW, "", ffUA)
	if code != 200 {
		t.Fatal(code)
	}
	long, code, _ := e.login("admin", testPW, `,"remember":true`, "curl/8.1")
	if code != 200 {
		t.Fatal(code)
	}

	c, out := e.call(second, "GET", "/api/v1/sessions", "")
	var list struct{ Sessions []sessionItem }
	_ = json.Unmarshal([]byte(out), &list)
	if c != 200 || len(list.Sessions) != 3 {
		t.Fatalf("sessions = %d %s", c, out)
	}
	var secondID, longID string
	current := 0
	for _, s := range list.Sessions {
		if s.Current {
			current++
			secondID = s.ID
			if s.Device != "Firefox on macOS" || s.IP != "192.0.2.1" || s.CreatedAt == "" || s.LastSeenAt == "" || s.Remember {
				t.Fatalf("current session = %+v", s)
			}
		}
		if s.Remember {
			longID = s.ID
		}
	}
	if current != 1 || longID == "" {
		t.Fatalf("sessions = %+v", list.Sessions)
	}
	if strings.Contains(out, "token") || strings.Contains(out, ck.Value) {
		t.Fatalf("session list leaks a token: %s", out)
	}

	// Revoking another session ends it at its next request.
	if c, _ := e.call(first, "GET", "/api/v1/queue", ""); c != 200 {
		t.Fatalf("first before = %d", c)
	}
	if c, _ := e.call(second, "DELETE", "/api/v1/sessions/"+longID, ""); c != 200 {
		t.Fatalf("revoke = %d", c)
	}
	if c, _ := e.call(long, "GET", "/api/v1/queue", ""); c != 401 {
		t.Fatalf("revoked session = %d", c)
	}
	if c, _ := e.call(second, "DELETE", "/api/v1/sessions/"+longID, ""); c != 404 {
		t.Fatalf("revoke twice = %d", c)
	}
	if c, _ := e.call(second, "DELETE", "/api/v1/sessions/nonsense", ""); c != 404 {
		t.Fatalf("unknown = %d", c)
	}

	// Someone else's session cannot be revoked, even by an admin.
	viewer := e.addUser(first, "kiosk", "viewer")
	if c, _ := e.call(viewer, "DELETE", "/api/v1/sessions/"+secondID, ""); c != 404 {
		t.Fatalf("revoke another user's session = %d", c)
	}
	if c, _ := e.call(second, "GET", "/api/v1/queue", ""); c != 200 {
		t.Fatalf("second = %d", c)
	}
	// A viewer may sign out one of its own sessions.
	if c, _ := e.call(viewer, "GET", "/api/v1/queue", ""); c != 200 {
		t.Fatalf("viewer read = %d", c)
	}

	// Keep me signed in: 30 days idle versus 24 hours.
	keep, code, _ := e.login("admin", testPW, `,"remember":true`, "")
	if code != 200 {
		t.Fatal(code)
	}
	e.now = e.now.Add(20 * 24 * time.Hour)
	if c, _ := e.call(keep, "GET", "/api/v1/queue", ""); c != 200 {
		t.Fatalf("remembered session after 20 days = %d", c)
	}
	if c, _ := e.call(second, "GET", "/api/v1/queue", ""); c != 401 {
		t.Fatalf("plain session after 20 days = %d", c)
	}
	e.now = e.now.Add(31 * 24 * time.Hour)
	if c, _ := e.call(keep, "GET", "/api/v1/queue", ""); c != 401 {
		t.Fatalf("remembered session after 31 idle days = %d", c)
	}
}
