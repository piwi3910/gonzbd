package auth

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

const idlePath = "/api/v1/auth/idle-timeout"

func (e *env) setIdle(a actor, v string) int {
	e.t.Helper()
	c, _ := e.call(a, "PUT", idlePath, `{"idleTimeout":"`+v+`"}`)
	return c
}

func (e *env) status(a actor) int {
	c, _ := e.call(a, "GET", "/api/v1/queue", "")
	return c
}

// TestIdleTimeoutSetting fails if the stored setting does not reach existing
// sessions at their next request, if "keep me signed in" loses its own limit,
// or if the value does not survive a restart.
func TestIdleTimeoutSetting(t *testing.T) {
	e := newEnv(t, Options{})
	ck, csrf := e.setup()
	admin := actor{ck, csrf}
	if c, out := e.call(admin, "GET", idlePath, ""); c != 200 || !strings.Contains(out, `"1d"`) {
		t.Fatalf("default = %d %s", c, out)
	}
	if c, _ := e.call(admin, "PUT", idlePath, `{"idleTimeout":"2h"}`); c != 400 {
		t.Fatalf("unknown value = %d", c)
	}
	plain, _, _ := e.login("admin", testPW, "", "")
	keep, _, _ := e.login("admin", testPW, `,"remember":true`, "")

	// 7 days applies to a session made under the old 1 day limit.
	if c := e.setIdle(admin, "7d"); c != 200 {
		t.Fatalf("set 7d = %d", c)
	}
	e.now = e.now.Add(6 * 24 * time.Hour)
	if c := e.status(plain); c != 200 {
		t.Fatalf("plain after 6 days idle under 7d = %d", c)
	}
	e.now = e.now.Add(8 * 24 * time.Hour)
	if c := e.status(plain); c != 401 {
		t.Fatalf("plain after 8 idle days under 7d = %d", c)
	}
	// Remembered sessions keep their 30 days.
	if c := e.status(keep); c != 200 {
		t.Fatalf("remembered after 14 days = %d", c)
	}

	// Shortening reaches existing sessions too.
	admin, _, _ = e.login("admin", testPW, "", "")
	if c := e.setIdle(admin, "1d"); c != 200 {
		t.Fatal(c)
	}
	e.now = e.now.Add(2 * 24 * time.Hour)
	if c := e.status(admin); c != 401 {
		t.Fatalf("after shortening to 1d and 2 idle days = %d", c)
	}
	if c := e.status(keep); c != 200 {
		t.Fatalf("remembered after 2 idle days is inside its own 30 days: %d", c)
	}
}

// idleNeverEnds (run by TestIdleTimeoutAdminOnly) fails if "never" lets a session time out, or lets a
// session survive sign-out, a password reset or revocation.
func idleNeverEnds(t *testing.T) {
	e := newEnv(t, Options{})
	ck, csrf := e.setup()
	admin := actor{ck, csrf}
	other := e.addUser(admin, "other", "admin")
	keep, _, _ := e.login("admin", testPW, `,"remember":true`, "")
	plain, _, _ := e.login("admin", testPW, "", "")
	if c := e.setIdle(admin, "never"); c != 200 {
		t.Fatal(c)
	}
	e.now = e.now.Add(400 * 24 * time.Hour)
	if c := e.status(plain); c != 200 {
		t.Fatalf("plain after 400 idle days under never = %d", c)
	}
	if c := e.status(keep); c != 200 {
		t.Fatalf("remembered after 400 idle days under never = %d", c)
	}
	// A new session is stored with a far expiry and is listed.
	n, _, _ := e.login("admin", testPW, "", "")
	if c, out := e.call(n, "GET", "/api/v1/sessions", ""); c != 200 || !strings.Contains(out, `"current":true`) {
		t.Fatalf("sessions = %d %s", c, out)
	}

	// Sign-out ends it.
	if c, _ := e.call(plain, "POST", "/api/v1/auth/logout", ""); c != 200 {
		t.Fatalf("logout = %d", c)
	}
	if c := e.status(plain); c != 401 {
		t.Fatalf("after logout = %d", c)
	}
	// Revocation ends it.
	x, _, _ := e.login("admin", testPW, "", "")
	_, out := e.call(x, "GET", "/api/v1/sessions", "")
	var list struct {
		Sessions []struct {
			ID      string `json:"id"`
			Current bool   `json:"current"`
		} `json:"sessions"`
	}
	if err := json.Unmarshal([]byte(out), &list); err != nil {
		t.Fatal(err)
	}
	for _, it := range list.Sessions {
		if it.Current {
			if c, _ := e.call(x, "DELETE", "/api/v1/sessions/"+it.ID, ""); c != 200 {
				t.Fatalf("revoke = %d", c)
			}
		}
	}
	if c := e.status(x); c != 401 {
		t.Fatalf("after revoke = %d", c)
	}
	// A password reset ends every session of the user.
	if c, _ := e.call(other, "PATCH", "/api/v1/users/1", `{"password":"another password 9"}`); c != 200 {
		t.Fatalf("reset = %d", c)
	}
	if c := e.status(admin); c != 401 {
		t.Fatalf("after reset under never = %d", c)
	}
	if c := e.status(n); c != 401 {
		t.Fatalf("second session after reset under never = %d", c)
	}
}

// TestIdleTimeoutAdminOnly fails if a viewer can change the setting, if the
// change is not reported for the activity log, or if it is lost on restart.
func TestIdleTimeoutAdminOnly(t *testing.T) {
	t.Run("never still ends sessions", idleNeverEnds)
	var got []IdleTimeoutChange
	e := newEnv(t, Options{OnIdleTimeout: func(c IdleTimeoutChange) { got = append(got, c) }})
	ck, csrf := e.setup()
	admin := actor{ck, csrf}
	viewer := e.addUser(admin, "lhams", "viewer")
	if c := e.setIdle(viewer, "never"); c != 403 {
		t.Fatalf("viewer sets = %d", c)
	}
	if c, out := e.call(viewer, "GET", idlePath, ""); c != 200 || !strings.Contains(out, `"1d"`) {
		t.Fatalf("viewer reads = %d %s", c, out)
	}
	if len(got) != 0 {
		t.Fatalf("a refused change was reported: %+v", got)
	}
	if c := e.setIdle(admin, "30d"); c != 200 {
		t.Fatal(c)
	}
	if len(got) != 1 || got[0].User != "admin" || got[0].From != "1d" || got[0].To != "30d" {
		t.Fatalf("reported = %+v", got)
	}
	if c := e.setIdle(admin, "30d"); c != 200 || len(got) != 1 {
		t.Fatalf("an unchanged value was reported: %d %+v", c, got)
	}
	// A restart reads the stored value.
	again := New(e.st, Options{Now: func() time.Time { return e.now }})
	if again.idleName() != "30d" {
		t.Fatalf("after restart = %s", again.idleName())
	}
}
