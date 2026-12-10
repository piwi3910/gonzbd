package retention

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/settings"
	"github.com/piwi3910/gonzbd/internal/store"
)

var now = time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)

type fixture struct {
	st       *store.Store
	jobs     *job.Repo
	set      *settings.Store
	complete string
}

// newFixture seeds terminal jobs finished 1..10 days before now (job "old-N"
// finished N days ago, state completed, with an output directory under
// complete), plus a queued job and a failed job with a stage attempt that
// are both 400 days old.
func newFixture(t *testing.T) *fixture {
	t.Helper()
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "r.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	f := &fixture{st: st, jobs: job.NewRepo(st), set: settings.New(st), complete: t.TempDir()}
	err = st.Tx(ctx, func(tx *sql.Tx) error {
		ins := func(id, state string, days int, out string) error {
			at := now.AddDate(0, 0, -days).Format(time.RFC3339Nano)
			_, err := tx.Exec(`INSERT INTO jobs(id, name, state, position, created_at, updated_at, output_path) VALUES (?, ?, ?, 1, ?, ?, ?)`,
				id, id, state, at, at, out)
			return err
		}
		for d := 1; d <= 10; d++ {
			dir := filepath.Join(f.complete, fmt.Sprintf("old-%d", d))
			if err := os.MkdirAll(dir, 0o750); err != nil {
				return err
			}
			if err := os.WriteFile(filepath.Join(dir, "movie.mkv"), []byte("payload"), 0o600); err != nil {
				return err
			}
			if err := ins(fmt.Sprintf("old-%d", d), "completed", d, dir); err != nil {
				return err
			}
		}
		if err := ins("queued-old", "queued", 400, ""); err != nil {
			return err
		}
		if err := ins("failed-old", "failed", 400, ""); err != nil {
			return err
		}
		_, err := tx.Exec(`INSERT INTO stage_attempts(job_id, stage, attempt, started_at) VALUES ('failed-old', 'repair', 1, ?)`, now.Format(time.RFC3339Nano))
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func (f *fixture) ids(t *testing.T) map[string]bool {
	t.Helper()
	js, err := f.jobs.List(context.Background(), job.ListFilter{})
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]bool{}
	for _, j := range js {
		out[j.ID] = true
	}
	return out
}

func (f *fixture) assertOutputIntact(t *testing.T) {
	t.Helper()
	for d := 1; d <= 10; d++ {
		p := filepath.Join(f.complete, fmt.Sprintf("old-%d", d), "movie.mkv")
		//nolint:gosec // test path under t.TempDir()
		if b, err := os.ReadFile(p); err != nil || string(b) != "payload" {
			t.Fatalf("output %s was touched: %q, %v", p, b, err)
		}
	}
}

// TestHistoryRetention fails if pruning removes anything but terminal history
// rows (queued jobs, files in the complete dir), leaves the rows' stage
// attempts behind, or ignores either limit or the keep-forever default.
func TestHistoryRetention(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	p := &Pruner{Jobs: f.jobs, Settings: f.set, Now: func() time.Time { return now }}

	// Default (0, 0) keeps history forever.
	if n, err := p.PruneOnce(ctx); err != nil || n != 0 {
		t.Fatalf("default settings pruned %d (%v), want 0", n, err)
	}
	if len(f.ids(t)) != 12 {
		t.Fatalf("rows = %d, want 12", len(f.ids(t)))
	}

	// Age limit: 5 days removes old-6..old-10 and the 400-day-old failed job.
	if err := f.set.SetHistoryRetention(ctx, 5, 0); err != nil {
		t.Fatal(err)
	}
	if n, err := p.PruneOnce(ctx); err != nil || n != 6 {
		t.Fatalf("age limit pruned %d (%v), want 6", n, err)
	}
	got := f.ids(t)
	for d := 1; d <= 10; d++ {
		if want := d <= 5; got[fmt.Sprintf("old-%d", d)] != want {
			t.Errorf("old-%d present = %v, want %v", d, !want, want)
		}
	}
	if !got["queued-old"] {
		t.Error("an old queued job was pruned: only terminal jobs are history")
	}
	var attempts int
	if err := f.st.Read().QueryRow(`SELECT COUNT(*) FROM stage_attempts`).Scan(&attempts); err != nil || attempts != 0 {
		t.Errorf("stage attempts left = %d (%v), want 0", attempts, err)
	}

	// Count cap: keep the 2 newest terminal jobs.
	if err := f.set.SetHistoryRetention(ctx, 0, 2); err != nil {
		t.Fatal(err)
	}
	if n, err := p.PruneOnce(ctx); err != nil || n != 3 {
		t.Fatalf("count cap pruned %d (%v), want 3", n, err)
	}
	got = f.ids(t)
	if len(got) != 3 || !got["old-1"] || !got["old-2"] || !got["queued-old"] {
		t.Errorf("remaining = %v, want old-1, old-2 and queued-old", got)
	}

	// Every output file is still there: only rows were removed.
	f.assertOutputIntact(t)
}

// TestRetentionRunPrunesAtStart fails if the periodic loop does not prune
// when it starts or does not stop with its context.
func TestRetentionRunPrunesAtStart(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	f := newFixture(t)
	if err := f.set.SetHistoryRetention(ctx, 3, 0); err != nil {
		t.Fatal(err)
	}
	p := &Pruner{Jobs: f.jobs, Settings: f.set, Now: func() time.Time { return now }, Interval: time.Hour}
	done := make(chan error, 1)
	go func() { done <- p.Run(ctx) }()
	deadline := time.Now().Add(5 * time.Second)
	for len(f.ids(t)) > 4 { // old-1..3 and queued-old
		if time.Now().After(deadline) {
			t.Fatalf("not pruned after 5s: %v", f.ids(t))
		}
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not stop after cancel")
	}
	f.assertOutputIntact(t)
}
