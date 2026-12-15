package auth

import (
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"
)

func (e *env) userID(name string) int64 {
	e.t.Helper()
	var id int64
	if err := e.st.Read().QueryRow(`SELECT id FROM users WHERE username = ?`, name).Scan(&id); err != nil {
		e.t.Fatal(err)
	}
	return id
}

func (e *env) exec(q string, args ...any) {
	e.t.Helper()
	err := e.st.Tx(e.t.Context(), func(tx *sql.Tx) error { _, err := tx.Exec(q, args...); return err })
	if err != nil {
		e.t.Fatal(err)
	}
}

// pushEnv has an admin ("admin") and a viewer ("guest") and returns the issuing service.
func pushEnv(t *testing.T) (e *env, admin, guest int64) {
	t.Helper()
	e = newEnv(t, Options{})
	ck, csrf := e.setup()
	e.addUser(actor{ck, csrf}, "guest", "viewer")
	return e, e.userID("admin"), e.userID("guest")
}

func (e *env) issue(user int64, sub, target string, actions ...string) map[string]string {
	e.t.Helper()
	m, err := e.svc.IssuePushActions(e.t.Context(), user, sub, target, actions)
	if err != nil {
		e.t.Fatal(err)
	}
	return m
}

// TestPushActionToken covers GONZBD-239. Fails if a token can be used twice, works for another
// action, target, user or device than it was made for, survives a changed byte, or is accepted
// when it was signed with another secret.
func TestPushActionToken(t *testing.T) {
	e, admin, _ := pushEnv(t)
	ctx := t.Context()
	toks := e.issue(admin, "sub1", "nzo_1", "retry", "remove")
	if len(toks) != 2 || toks["retry"] == "" || toks["remove"] == "" || toks["retry"] == toks["remove"] {
		t.Fatalf("tokens = %v", toks)
	}
	if !strings.HasPrefix(toks["retry"], "v1.") || strings.Contains(toks["retry"], "nzo_1") {
		t.Fatalf("unexpected token shape %q", toks["retry"]) // the payload is encoded, not readable
	}

	c, u, err := e.svc.UsePushAction(ctx, toks["retry"], "192.0.2.1")
	if err != nil {
		t.Fatalf("first use: %v", err)
	}
	if c.UserID != admin || c.Sub != "sub1" || c.Target != "nzo_1" || c.Action != PushRetry || u.Username != "admin" || u.Role != RoleAdmin {
		t.Fatalf("claims = %+v user %+v", c, u)
	}
	// The same token again: used.
	if _, _, err := e.svc.UsePushAction(ctx, toks["retry"], "192.0.2.1"); !errors.Is(err, ErrPushActionReused) {
		t.Fatalf("second use = %v, want reused", err)
	}
	// The other token is a different grant and still works.
	if c, _, err := e.svc.UsePushAction(ctx, toks["remove"], "192.0.2.1"); err != nil || c.Action != PushRemove {
		t.Fatalf("other action = %+v, %v", c, err)
	}

	// Each token is its own: two issued for the same thing do not share the single use.
	a, b := e.issue(admin, "sub1", "nzo_1", "retry")["retry"], e.issue(admin, "sub1", "nzo_1", "retry")["retry"]
	if a == b {
		t.Fatal("two tokens for the same action are equal")
	}

	// A changed payload or signature, a truncated or foreign token: invalid, and nothing is spent.
	tok := e.issue(admin, "sub1", "nzo_2", "retry")["retry"]
	body, sig, _ := strings.Cut(strings.TrimPrefix(tok, "v1."), ".")
	flip := func(s string) string {
		b := []byte(s)
		if b[2] == 'A' {
			b[2] = 'B'
		} else {
			b[2] = 'A'
		}
		return string(b)
	}
	for name, bad := range map[string]string{
		"payload": "v1." + flip(body) + "." + sig,
		"sig":     "v1." + body + "." + flip(sig),
		"no sig":  "v1." + body,
		"prefix":  strings.TrimPrefix(tok, "v1."),
		"empty":   "",
		"garbage": "v1.!!.??",
		"huge":    "v1." + strings.Repeat("a", 5000),
	} {
		if _, _, err := e.svc.UsePushAction(ctx, bad, "192.0.2.1"); !errors.Is(err, ErrPushActionInvalid) {
			t.Errorf("%s: %v, want invalid", name, err)
		}
	}
	if _, _, err := e.svc.UsePushAction(ctx, tok, "192.0.2.1"); err != nil {
		t.Fatalf("the genuine token after the bad ones: %v", err)
	}

	// A token signed with another secret (another install, or a restored backup that dropped the
	// secret) is not valid here.
	other, _, _ := pushEnv(t)
	foreign := other.issue(other.userID("admin"), "sub1", "nzo_3", "retry")["retry"]
	if _, _, err := e.svc.UsePushAction(ctx, foreign, "192.0.2.1"); !errors.Is(err, ErrPushActionInvalid) {
		t.Fatalf("a token of another install = %v, want invalid", err)
	}

	// The secret is stored, not rebuilt at each start: a new service on the same database accepts the token.
	again := New(e.st, Options{Now: func() time.Time { return e.now }})
	tok2 := e.issue(admin, "sub1", "nzo_4", "resume")["resume"]
	if c, _, err := again.UsePushAction(ctx, tok2, "192.0.2.1"); err != nil || c.Action != PushResume {
		t.Fatalf("after a restart = %+v, %v", c, err)
	}
}

// TestPushActionTokenExpiry fails if a token works after its 24 hours, if the used-token record
// grows without bound, or if a token used just before it expired could be replayed.
func TestPushActionTokenExpiry(t *testing.T) {
	e, admin, _ := pushEnv(t)
	ctx := t.Context()
	tok := e.issue(admin, "sub1", "nzo_1", "retry")["retry"]

	e.now = e.now.Add(PushActionTTL - time.Second)
	used := e.issue(admin, "sub1", "nzo_9", "retry")["retry"] // made now, valid for another day
	if _, _, err := e.svc.UsePushAction(ctx, tok, "192.0.2.1"); err != nil {
		t.Fatalf("one second before the expiry: %v", err)
	}
	// Spent just before it expired: it must stay refused as reused, then as expired, never work again.
	if _, _, err := e.svc.UsePushAction(ctx, tok, "192.0.2.1"); !errors.Is(err, ErrPushActionReused) {
		t.Fatalf("replay before the expiry = %v, want reused", err)
	}
	e.now = e.now.Add(time.Second)
	c, _, err := e.svc.UsePushAction(ctx, tok, "192.0.2.1")
	if !errors.Is(err, ErrPushActionExpired) {
		t.Fatalf("at the expiry = %v, want expired", err)
	}
	if c.Target != "nzo_1" || c.Action != PushRetry {
		t.Fatalf("an expired token still says what it was for: %+v", c)
	}

	// The record of used tokens is pruned once they expire: it cannot grow for ever.
	var n int
	count := func() int {
		if err := e.st.Read().QueryRow(`SELECT COUNT(*) FROM push_action_tokens`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if count() != 1 {
		t.Fatalf("used tokens = %d, want 1", n)
	}
	if _, _, err := e.svc.UsePushAction(ctx, used, "192.0.2.1"); err != nil {
		t.Fatal(err)
	}
	e.now = e.now.Add(2 * PushActionTTL)
	late := e.issue(admin, "sub1", "nzo_5", "retry")["retry"]
	if _, _, err := e.svc.UsePushAction(ctx, late, "192.0.2.1"); err != nil {
		t.Fatal(err)
	}
	if count() != 1 {
		t.Fatalf("used tokens after the old ones expired = %d, want only the new one", n)
	}
}

// TestPushActionRole fails if a viewer is offered an action, if a user demoted or deleted after
// the push was sent can still use its token, or if the refusal spends the token.
func TestPushActionRole(t *testing.T) {
	e, admin, guest := pushEnv(t)
	ctx := t.Context()

	if got := e.issue(guest, "sub1", "nzo_1", "retry", "remove", "resume"); len(got) != 0 {
		t.Fatalf("a viewer was offered %v", got)
	}
	if got := e.issue(9999, "sub1", "nzo_1", "retry"); len(got) != 0 {
		t.Fatalf("a user that does not exist was offered %v", got)
	}
	if got := e.issue(admin, "sub1", "nzo_1", "open", "delete", "whatever"); len(got) != 0 {
		t.Fatalf("an unknown action was offered: %v", got)
	}
	for _, a := range []string{PushRetry, PushRemove, PushResume} {
		if !PushActionAllowed(RoleAdmin, a) || PushActionAllowed(RoleViewer, a) {
			t.Errorf("action %s: admin %v, viewer %v", a, PushActionAllowed(RoleAdmin, a), PushActionAllowed(RoleViewer, a))
		}
	}

	// Demoted after the push went out: the role is read when the token is used.
	tok := e.issue(admin, "sub1", "nzo_1", "retry")["retry"]
	e.exec(`UPDATE users SET role = 'viewer' WHERE id = ?`, admin)
	c, u, err := e.svc.UsePushAction(ctx, tok, "192.0.2.1")
	if !errors.Is(err, ErrPushActionRole) {
		t.Fatalf("a demoted user = %v, want a role refusal", err)
	}
	if c.Target != "nzo_1" || u.Username != "admin" {
		t.Fatalf("a refusal names who and what: %+v %+v", c, u)
	}
	// Promoted again, the same token works: the refusal did not spend it.
	e.exec(`UPDATE users SET role = 'admin' WHERE id = ?`, admin)
	if _, _, err := e.svc.UsePushAction(ctx, tok, "192.0.2.1"); err != nil {
		t.Fatalf("after the role is back: %v", err)
	}

	// A deleted user's tokens stop working.
	tok = e.issue(admin, "sub1", "nzo_2", "retry")["retry"]
	e.exec(`DELETE FROM users WHERE id = ?`, admin)
	if _, _, err := e.svc.UsePushAction(ctx, tok, "192.0.2.1"); !errors.Is(err, ErrPushActionRole) {
		t.Fatalf("a user that is gone = %v, want a role refusal", err)
	}
}

// TestPushActionPath fails if the route needs a session: the service worker has no cookie.
func TestPushActionPath(t *testing.T) {
	if got := RequiredScope("POST", "/api/v1/push/actions"); got != "none" {
		t.Fatalf("required scope = %q, want none (the token is the credential)", got)
	}
	if got := RequiredScope("POST", "/api/v1/push/subscriptions"); got == "none" {
		t.Fatal("subscribing must not be open")
	}
}
