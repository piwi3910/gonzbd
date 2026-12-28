package search

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/piwi3910/gonzo/internal/store"
)

// TestJobResultsCarryTheProtocol fails if a job or history result of the palette leaves out the
// protocol of the job (GONZBD-274), or any other kind of result names one.
func TestJobResultsCarryTheProtocol(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "s.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	for i, c := range []struct{ id, state, kind string }{
		{"q", "queued", "torrent"},
		{"h", "completed", "debrid"},
		{"n", "queued", "nzb"},
	} {
		err := st.Tx(ctx, func(tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, `INSERT INTO jobs(id, name, category, priority, state, bytes, position, created_at, updated_at, kind) VALUES (?, ?, '', 0, ?, 1, ?, '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z', ?)`,
				c.id, "Proto."+c.id, c.state, i, c.kind)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	rs, err := (&Service{DB: st.Read()}).Query(ctx, "proto", 20)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, r := range rs {
		if r.Kind == KindJob || r.Kind == KindHistory {
			got[r.ID] = r.Kind + "/" + r.SourceKind
		}
	}
	want := map[string]string{"job:q": "job/torrent", "job:h": "history/debrid", "job:n": "job/nzb"}
	for id, w := range want {
		if got[id] != w {
			t.Errorf("%s = %q, want %q (all: %v)", id, got[id], w, got)
		}
	}
}
