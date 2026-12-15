package store

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
)

// TestMigrateServerToEndpoints: GONZBD-247. Every existing server becomes one
// primary endpoint holding its own host, port and TLS setting, in failover
// mode with the tuner allowed to reorder, so it behaves as before; its row,
// its statistics and its tuning state are untouched.
// Fails if: a server gets no endpoint or more than one, an endpoint differs
// from the server's address, a default changes behaviour, or the server's own
// columns are altered.
func TestMigrateServerToEndpoints(t *testing.T) {
	ctx := context.Background()
	var before []migration
	for _, m := range builtinMigrations {
		if m.version < 370 {
			before = append(before, m)
		}
	}
	path := filepath.Join(t.TempDir(), "t.db")
	s, err := open(ctx, path, before, "NORMAL")
	if err != nil {
		t.Fatal(err)
	}
	type row struct {
		id, host string
		port     int
		tls      bool
	}
	want := []row{{"s1", "news.eu.example", 563, true}, {"s2", "plain.example", 119, false}, {"s3", "alt.example", 443, true}}
	err = s.Tx(ctx, func(tx *sql.Tx) error {
		for _, r := range want {
			if _, err := tx.Exec(`INSERT INTO servers (id, name, host, port, tls, username, password, max_conns, created_at, updated_at)
				VALUES (?, ?, ?, ?, ?, 'u', 'p', 8, 'c', 'u')`, r.id, r.id, r.host, r.port, r.tls); err != nil {
				return err
			}
		}
		_, err := tx.Exec(`INSERT INTO server_stats (server_id, bytes, ok) VALUES ('s1', 123, 4)`)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}

	s, err = open(ctx, path, builtinMigrations, "NORMAL")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	db := s.Read()
	for _, r := range want {
		var n int
		if err := db.QueryRow(`SELECT COUNT(*) FROM server_endpoints WHERE server_id = ?`, r.id).Scan(&n); err != nil || n != 1 {
			t.Fatalf("%s: %d endpoints (%v), want exactly one", r.id, n, err)
		}
		var id, host, label string
		var port, pos int
		var tls bool
		if err := db.QueryRow(`SELECT id, position, host, port, tls, label FROM server_endpoints WHERE server_id = ?`, r.id).Scan(&id, &pos, &host, &port, &tls, &label); err != nil {
			t.Fatal(err)
		}
		if id == "" || pos != 0 || host != r.host || port != r.port || tls != r.tls || label != "" {
			t.Fatalf("%s: endpoint %q at %d is %s:%d tls=%v label %q, want the server's own address as the primary", r.id, id, pos, host, port, tls, label)
		}
		var mode string
		var tuning, spools bool
		var sh string
		var sp int
		if err := db.QueryRow(`SELECT endpoint_mode, endpoint_tuning, endpoint_distinct_spools, host, port FROM servers WHERE id = ?`, r.id).Scan(&mode, &tuning, &spools, &sh, &sp); err != nil {
			t.Fatal(err)
		}
		if mode != "failover" || !tuning || spools || sh != r.host || sp != r.port {
			t.Fatalf("%s: mode %q tuning %v spools %v host %s:%d, want failover, tuning on, one spool, the host unchanged", r.id, mode, tuning, spools, sh, sp)
		}
	}
	var bytes int64
	if err := db.QueryRow(`SELECT bytes FROM server_stats WHERE server_id = 's1'`).Scan(&bytes); err != nil || bytes != 123 {
		t.Fatalf("server statistics changed: %d, %v", bytes, err)
	}
	// Endpoints go with their server.
	if err := s.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.Exec(`DELETE FROM servers WHERE id = 's2'`)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	var left int
	if err := s.Read().QueryRow(`SELECT COUNT(*) FROM server_endpoints WHERE server_id = 's2'`).Scan(&left); err != nil || left != 0 {
		t.Fatalf("a deleted server left %d endpoints (%v)", left, err)
	}
}
