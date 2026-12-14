package store

import (
	"context"
	"encoding/json"
	"path/filepath"
	"reflect"
	"testing"
)

// TestQuotaLowCarriesIntoCustomIntegrations fails if a webhook that listened
// for server.down on a database older than 0237 ends up, after 0237 and 0238,
// without the trigger quota.low (the quota alert used to arrive under
// server.down), or if one that did not listen for server.down gains it.
func TestQuotaLowCarriesIntoCustomIntegrations(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "t.db")
	var before []migration
	for _, m := range builtinMigrations {
		if m.version < 237 {
			before = append(before, m)
		}
	}
	s, err := open(ctx, path, before, "NORMAL")
	if err != nil {
		t.Fatal(err)
	}
	mustExec(t, s, `INSERT INTO webhooks(id, name, url, method, headers, events, categories, payload_template, signing_secret, enabled, position)
		VALUES ('down', 'Down', 'http://a.local/x', 'POST', '{}', '["server.down"]', '[]', '', '', 1, 0),
		       ('other', 'Other', 'http://b.local/x', 'POST', '{}', '["job.failed"]', '[]', '', '', 1, 1)`)
	_ = s.Close()
	if s, err = open(ctx, path, builtinMigrations, "NORMAL"); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	rules := func(id string) []string {
		var raw string
		if err := s.Read().QueryRow(`SELECT rules FROM integrations WHERE id = ?`, id).Scan(&raw); err != nil {
			t.Fatal(err)
		}
		var rs []struct{ Trigger, Action string }
		if err := json.Unmarshal([]byte(raw), &rs); err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, r := range rs {
			out = append(out, r.Trigger+":"+r.Action)
		}
		return out
	}
	if got, want := rules("down"), []string{"server.down:request", "quota.low:request"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("down rules = %v, want %v", got, want)
	}
	if got, want := rules("other"), []string{"job.failed:request"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("other rules = %v, want %v", got, want)
	}
}
