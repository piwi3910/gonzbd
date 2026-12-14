package store

import (
	"context"
	"encoding/json"
	"path/filepath"
	"reflect"
	"testing"
)

// migrateTo238 builds a database at the schema before GONZBD-211 (migration 0238), lets seed
// fill it, applies every migration and returns the migrated store.
func migrateTo238(t *testing.T, seed func(s *Store)) *Store {
	t.Helper()
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "t.db")
	var before, all []migration
	for _, m := range builtinMigrations {
		all = append(all, m)
		if m.version < 238 {
			before = append(before, m)
		}
	}
	s, err := open(ctx, path, before, "NORMAL")
	if err != nil {
		t.Fatal(err)
	}
	seed(s)
	_ = s.Close()
	if s, err = open(ctx, path, all, "NORMAL"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func mustExec(t *testing.T, s *Store, q string, args ...any) {
	t.Helper()
	if _, err := s.write.Exec(q, args...); err != nil {
		t.Fatalf("%s: %v", q, err)
	}
}

// TestWebhooksMigrateToCustomIntegrations fails if the migration that turns
// webhooks into custom integrations changes what a webhook does: it must
// keep the id, name, URL, method, headers, payload template, signing secret,
// category filter, switch and order, turn each subscribed event into a
// trigger of the action request, carry the delivery history along (and remove
// it from the notification log) and leave the stored header secrets alone.
func TestWebhooksMigrateToCustomIntegrations(t *testing.T) {
	s := migrateTo238(t, func(s *Store) {
		mustExec(t, s, `INSERT INTO webhooks(id, name, url, method, headers, events, categories, payload_template, signing_secret, enabled, position, last_at, last_status, last_code, last_error)
			VALUES ('w1', 'Node-RED', 'http://nr.local:1880/hook', 'PUT', '{"X-Token":"{{secret:tok}}"}', '["job.completed","job.failed"]', '["movies","tv"]',
			        '{"t":"{{title}}"}', 'hmac-key', 1, 0, '2026-12-10T10:00:00Z', 'ok', 200, '')`)
		mustExec(t, s, `INSERT INTO webhooks(id, name, url, method, headers, events, categories, payload_template, signing_secret, enabled, position)
			VALUES ('w2', 'Off', 'https://example.com/x', 'GET', '{}', '[]', '[]', '', '', 0, 1)`)
		mustExec(t, s, `INSERT INTO webhook_secrets(name, value, updated_at) VALUES ('tok', 'tok-value', '2026-12-10T10:00:00Z')`)
		mustExec(t, s, `INSERT INTO notification_deliveries(kind, target_id, target_name, method, at, event, attempt, status, duration_ms, http_method, target, signed, request, response_code, response_body, error)
			VALUES ('webhook', 'w1', 'Node-RED', 'webhook', '2026-12-10T10:00:00Z', 'job.completed', 2, 'ok', 12, 'PUT', 'nr.local/hook', 1, '{"a":1}', 200, 'ok', '')`)
		mustExec(t, s, `INSERT INTO notification_deliveries(kind, target_id, target_name, method, at, event, status) VALUES ('channel', 'c1', 'Discord', 'discord', '2026-12-10T10:00:00Z', 'job.failed', 'ok')`)
	})
	rows, err := s.Read().Query(`SELECT id, kind, name, enabled, position, config, secrets, categories, rules, last_status, last_code FROM integrations ORDER BY position`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	type row struct {
		id, kind, name                       string
		enabled, pos                         int
		config, secrets, cats, rules, lastSt string
		lastCode                             int
	}
	var got []row
	for rows.Next() {
		var r row
		if err := rows.Scan(&r.id, &r.kind, &r.name, &r.enabled, &r.pos, &r.config, &r.secrets, &r.cats, &r.rules, &r.lastSt, &r.lastCode); err != nil {
			t.Fatal(err)
		}
		got = append(got, r)
	}
	if len(got) != 2 {
		t.Fatalf("%d integrations, want the 2 webhooks: %+v", len(got), got)
	}
	a, b := got[0], got[1]
	if a.id != "w1" || a.kind != "custom" || a.name != "Node-RED" || a.enabled != 1 || a.pos != 0 || a.lastSt != "ok" || a.lastCode != 200 {
		t.Errorf("first = %+v", a)
	}
	var cfg map[string]string
	_ = json.Unmarshal([]byte(a.config), &cfg)
	if cfg["url"] != "http://nr.local:1880/hook" || cfg["method"] != "PUT" || cfg["headers"] != `{"X-Token":"{{secret:tok}}"}` || cfg["payload_template"] != `{"t":"{{title}}"}` {
		t.Errorf("config = %v", cfg)
	}
	if a.secrets != `{"signing_secret":"hmac-key"}` || a.cats != `["movies","tv"]` {
		t.Errorf("secrets %s categories %s", a.secrets, a.cats)
	}
	var rules []map[string]string
	_ = json.Unmarshal([]byte(a.rules), &rules)
	want := []map[string]string{{"trigger": "job.completed", "action": "request"}, {"trigger": "job.failed", "action": "request"}}
	if !reflect.DeepEqual(rules, want) {
		t.Errorf("rules = %v", rules)
	}
	if b.id != "w2" || b.enabled != 0 || b.secrets != "{}" || b.rules != "[]" || b.pos != 1 {
		t.Errorf("second = %+v", b)
	}
	var n int
	_ = s.Read().QueryRow(`SELECT COUNT(*) FROM webhook_secrets WHERE name = 'tok' AND value = 'tok-value'`).Scan(&n)
	if n != 1 {
		t.Error("the stored header secret was lost")
	}
	// History moved; the notification log keeps only what is about channels.
	var run struct {
		kind, trigger, action, target string
		attempt, code                 int
		signed                        bool
	}
	if err := s.Read().QueryRow(`SELECT kind, trigger, action, target, attempt, response_code, signed FROM integration_runs WHERE integration_id = 'w1'`).
		Scan(&run.kind, &run.trigger, &run.action, &run.target, &run.attempt, &run.code, &run.signed); err != nil {
		t.Fatal(err)
	}
	if run.kind != "custom" || run.trigger != "job.completed" || run.action != "request" || run.target != "nr.local/hook" || run.attempt != 2 || run.code != 200 || !run.signed {
		t.Errorf("run = %+v", run)
	}
	_ = s.Read().QueryRow(`SELECT COUNT(*) FROM notification_deliveries WHERE kind = 'webhook'`).Scan(&n)
	if n != 0 {
		t.Errorf("%d webhook rows stay in the notification log", n)
	}
	_ = s.Read().QueryRow(`SELECT COUNT(*) FROM notification_deliveries WHERE kind = 'channel'`).Scan(&n)
	if n != 1 {
		t.Errorf("the channel delivery was removed: %d", n)
	}
}

// TestLibraryChannelsMovedToIntegrations fails if the Plex, Emby and Jellyfin
// library refresh channels are not turned into integrations that do the same
// thing (the action refresh on job.completed, same address, same secret, same
// switch, history), or if other channels (Kodi, Discord) are touched.
func TestLibraryChannelsMovedToIntegrations(t *testing.T) {
	s := migrateTo238(t, func(s *Store) {
		mustExec(t, s, `INSERT INTO webhooks(id, name, url, method, headers, events, categories, payload_template, signing_secret, enabled, position) VALUES ('w1', 'Hook', 'http://x', 'POST', '{}', '[]', '[]', '', '', 1, 0)`)
		for i, c := range []struct{ id, kind, name, cfg, events string }{
			{"p", "plex", "Plex main", `{"fields":{"url":"http://plex:32400","token":"plex-token","section":"3"}}`, `["job.completed"]`},
			{"e", "emby", "Emby", `{"fields":{"url":"http://emby:8096","api_key":"emby-key"}}`, `["job.completed","job.failed"]`},
			{"j", "jellyfin", "Jellyfin (off)", `{"fields":{"url":"http://jf:8096","api_key":"jf-key"}}`, `[]`},
			{"k", "kodi", "Kodi", `{"fields":{"url":"http://kodi:8080"}}`, `["job.failed"]`},
			{"d", "discord", "Discord", `{"fields":{"webhook_url":"https://discord.example/x"}}`, `["job.failed"]`},
		} {
			en := 1
			if c.id == "j" {
				en = 0
			}
			mustExec(t, s, `INSERT INTO notification_channels(id, kind, name, enabled, config, events, position, last_at, last_ok) VALUES (?, ?, ?, ?, ?, ?, ?, '2026-12-10T10:00:00Z', 1)`,
				c.id, c.kind, c.name, en, c.cfg, c.events, i)
		}
		mustExec(t, s, `INSERT INTO notification_deliveries(kind, target_id, target_name, method, at, event, attempt, status, response_code) VALUES ('channel', 'p', 'Plex main', 'plex', '2026-12-10T10:00:00Z', 'job.completed', 1, 'ok', 200)`)
	})
	type row struct {
		kind, name, config, secrets, rules string
		enabled, pos                       int
	}
	get := func(id string) row {
		var r row
		if err := s.Read().QueryRow(`SELECT kind, name, config, secrets, rules, enabled, position FROM integrations WHERE id = ?`, id).
			Scan(&r.kind, &r.name, &r.config, &r.secrets, &r.rules, &r.enabled, &r.pos); err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		return r
	}
	p := get("p")
	if p.kind != "plex" || p.name != "Plex main" || p.config != `{"url":"http://plex:32400","section":"3"}` || p.secrets != `{"token":"plex-token"}` ||
		p.rules != `[{"trigger":"job.completed","action":"refresh"}]` || p.enabled != 1 || p.pos != 1 {
		t.Errorf("plex = %+v", p)
	}
	e := get("e")
	if e.kind != "emby" || e.config != `{"url":"http://emby:8096"}` || e.secrets != `{"api_key":"emby-key"}` || e.rules != `[{"trigger":"job.completed","action":"refresh"}]` {
		t.Errorf("emby = %+v", e)
	}
	if j := get("j"); j.kind != "jellyfin" || j.enabled != 0 || j.rules != "[]" {
		t.Errorf("jellyfin = %+v", j)
	}
	// Other channels stay; the migrated ones are gone; the history follows.
	var kinds string
	_ = s.Read().QueryRow(`SELECT group_concat(kind) FROM (SELECT kind FROM notification_channels ORDER BY kind)`).Scan(&kinds)
	if kinds != "discord,kodi" {
		t.Errorf("channels left = %q, want discord,kodi", kinds)
	}
	var n int
	_ = s.Read().QueryRow(`SELECT COUNT(*) FROM integration_runs WHERE integration_id = 'p' AND kind = 'plex' AND action = 'refresh' AND trigger = 'job.completed'`).Scan(&n)
	if n != 1 {
		t.Errorf("the delivery history of the channel did not follow: %d", n)
	}
	_ = s.Read().QueryRow(`SELECT COUNT(*) FROM notification_deliveries WHERE target_id = 'p'`).Scan(&n)
	if n != 0 {
		t.Errorf("the moved history is also in the notification log: %d", n)
	}
}
