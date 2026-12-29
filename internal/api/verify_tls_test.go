package api

import (
	"strings"
	"testing"

	"github.com/piwi3910/gonzo/internal/tlsverify"
)

type tlsNetwork struct {
	VerifyTLS     map[string]bool `json:"verify_tls"`
	UnverifiedTLS []string        `json:"unverified_tls"`
}

type tlsRefusal struct {
	Field  string            `json:"field"`
	Reason string            `json:"reason"`
	Params map[string]string `json:"params"`
}

// TestVerifyTLSNeedsConfirmation: every class verifies by default; turning one off without
// confirm_unverified_tls is 400 and changes nothing; with it the class is off and the live policy
// follows; turning one back on needs no confirmation; a class that does not exist (debrid, the update
// check, plugin installs, backup destinations) is refused. Fails if a class can be switched off without
// the confirmation, or if a credential class can be named.
func TestVerifyTLSNeedsConfirmation(t *testing.T) {
	e := newActEnv(t)
	pol := &tlsverify.Policy{}
	e.api.tlsPolicy = pol

	var n tlsNetwork
	e.json(t, "GET", "/api/v1/settings/network", "", 200, &n)
	if !n.VerifyTLS["indexers"] || !n.VerifyTLS["webhooks"] || !n.VerifyTLS["remote"] || len(n.VerifyTLS) != 3 || len(n.UnverifiedTLS) != 0 {
		t.Fatalf("default = %+v, want three classes that verify", n)
	}

	var ref tlsRefusal
	e.json(t, "PUT", "/api/v1/settings/network", `{"verify_tls":{"webhooks":false}}`, 400, &ref)
	if ref.Reason != reasonTLSConfirm || ref.Field != "confirm_unverified_tls" || ref.Params["classes"] != "webhooks" {
		t.Errorf("unconfirmed = %+v", ref)
	}
	e.json(t, "PUT", "/api/v1/settings/network", `{"verify_tls":{"webhooks":false},"confirm_unverified_tls":false}`, 400, &ref)
	if pol.Off(tlsverify.Webhooks) {
		t.Fatal("the policy changed without confirmation")
	}
	for _, class := range []string{"debrid", "update", "plugins", "backup", "backup_destinations", ""} {
		e.json(t, "PUT", "/api/v1/settings/network", `{"verify_tls":{"`+class+`":false},"confirm_unverified_tls":true}`, 400, &ref)
		if ref.Reason != reasonTLSUnknownClass {
			t.Errorf("class %q: %+v, want %s", class, ref, reasonTLSUnknownClass)
		}
	}

	e.json(t, "PUT", "/api/v1/settings/network", `{"verify_tls":{"webhooks":false},"confirm_unverified_tls":true}`, 200, &n)
	if n.VerifyTLS["webhooks"] || !n.VerifyTLS["indexers"] || len(n.UnverifiedTLS) != 1 || n.UnverifiedTLS[0] != "webhooks" {
		t.Fatalf("after = %+v", n)
	}
	if !pol.Off(tlsverify.Webhooks) || pol.Off(tlsverify.Indexers) {
		t.Fatal("the live policy does not follow the saved setting")
	}
	// Back on needs no confirmation, and a class that was already off may be sent as off again.
	e.json(t, "PUT", "/api/v1/settings/network", `{"verify_tls":{"webhooks":false}}`, 200, &n)
	e.json(t, "PUT", "/api/v1/settings/network", `{"verify_tls":{"webhooks":true}}`, 200, &n)
	if !n.VerifyTLS["webhooks"] || pol.Off(tlsverify.Webhooks) {
		t.Fatalf("switching back on: %+v", n)
	}
	if v, _ := e.set.String(t.Context(), "verify_tls", ""); !strings.Contains(v, `"webhooks":true`) {
		t.Errorf("stored = %q", v)
	}
}

// TestVerifyTLSChangeAudited: a change is one audit entry and so one Activity entry (a warning while a
// class is off), not also a generic network entry; a request that changes nothing adds none; the warning
// list stays while any class is off.
func TestVerifyTLSChangeAudited(t *testing.T) {
	e := newActEnv(t)
	var n tlsNetwork
	e.json(t, "PUT", "/api/v1/settings/network", `{"verify_tls":{"indexers":false,"remote":false},"confirm_unverified_tls":true}`, 200, &n)
	e.json(t, "PUT", "/api/v1/settings/network", `{"verify_tls":{"indexers":false}}`, 200, &n) // no change
	if len(n.UnverifiedTLS) != 2 {
		t.Fatalf("unverified = %v, want indexers and remote", n.UnverifiedTLS)
	}
	var ev activityEventsJSON
	e.json(t, "GET", "/api/v1/activity?limit=50", "", 200, &ev)
	var audits, generic int
	for _, x := range ev.Events {
		switch x.Type {
		case "audit.settings.verify_tls":
			audits++
			if off, _ := x.Params["off"].([]any); len(off) != 2 {
				t.Errorf("params = %v", x.Params)
			}
		case "settings.network":
			generic++
		}
	}
	if audits != 1 || generic != 0 {
		t.Fatalf("activity has %d verify_tls entries and %d generic ones, want 1 and 0: %+v", audits, generic, ev.Events)
	}
	var pg activityPage
	e.json(t, "GET", "/api/v1/activity?type=audit.settings.verify_tls", "", 200, &pg)
	if len(pg.Events) != 1 || pg.Events[0].Level != "warn" {
		t.Errorf("entry = %+v, want one warning", pg.Events)
	}
	var rows int
	if err := e.st.Read().QueryRow(`SELECT COUNT(*) FROM audit_log WHERE action = 'settings.verify_tls'`).Scan(&rows); err != nil || rows != 1 {
		t.Errorf("audit rows = %d (%v), want 1", rows, err)
	}
}
