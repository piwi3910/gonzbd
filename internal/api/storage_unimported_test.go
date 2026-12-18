package api

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/unimported"
)

// finishedOutput adds a completed job another tool added, with an output folder that exists.
func (se *storageEnv) finishedOutput(t *testing.T, name string, bytes int64) job.Job {
	t.Helper()
	ctx := context.Background()
	j, err := se.jobs.Create(ctx, job.NewJob{Name: name, Category: "tv", Bytes: bytes, NZB: []byte(sampleNZB)})
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(se.comp, name)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	err = se.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `UPDATE jobs SET state = 'completed', output_path = ?, via_api = 1, updated_at = ? WHERE id = ?`,
			dir, time.Now().Add(-3*time.Hour).UTC().Format(time.RFC3339Nano), j.ID)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return j
}

// Fails if the Storage page's total of un-imported output stops adding up the sizes of the
// marked jobs, counts a job whose folder was removed, or if the History list stops flagging
// and filtering them.
func TestStorageUnimportedTotal(t *testing.T) {
	se := newStorageEnv(t, 0)
	svc := unimported.New(unimported.Options{Store: se.st, After: func() time.Duration { return 2 * time.Hour }})
	se.api.unimp = svc
	svc.NoteCategory(context.Background(), "tv")
	a := se.finishedOutput(t, "Show.A.S01E01", 8<<30)
	b := se.finishedOutput(t, "Show.B.S01E01", 2<<30)
	imported := se.finishedOutput(t, "Show.C.S01E01", 1<<30)
	if err := os.RemoveAll(filepath.Join(se.comp, imported.Name)); err != nil {
		t.Fatal(err)
	}
	if n := svc.Scan(context.Background()); n != 2 {
		t.Fatalf("marked %d, want 2", n)
	}

	var st struct {
		Unimported struct {
			Jobs  int   `json:"jobs"`
			Bytes int64 `json:"bytes"`
		} `json:"unimported"`
	}
	se.json(t, "GET", "/api/v1/storage", "", 200, &st)
	if st.Unimported.Jobs != 2 || st.Unimported.Bytes != 10<<30 {
		t.Fatalf("storage unimported = %+v, want 2 jobs and 10 GiB", st.Unimported)
	}

	var hist struct {
		Total int `json:"total"`
		Jobs  []struct {
			ID          string `json:"id"`
			NotImported bool   `json:"not_imported"`
		} `json:"jobs"`
	}
	se.json(t, "GET", "/api/v1/history?not_imported=true", "", 200, &hist)
	if hist.Total != 2 {
		t.Fatalf("filtered history has %d jobs, want 2", hist.Total)
	}
	for _, j := range hist.Jobs {
		if !j.NotImported || (j.ID != a.ID && j.ID != b.ID) {
			t.Errorf("unexpected row %+v", j)
		}
	}
	se.json(t, "GET", "/api/v1/history", "", 200, &hist)
	flagged := 0
	for _, j := range hist.Jobs {
		if j.NotImported {
			flagged++
		}
	}
	if hist.Total != 3 || flagged != 2 {
		t.Fatalf("history has %d jobs, %d flagged; want 3 and 2", hist.Total, flagged)
	}
	se.json(t, "GET", "/api/v1/history?not_imported=maybe", "", 400, nil)

	// Moving a folder away takes it out of the total.
	if err := os.Rename(filepath.Join(se.comp, a.Name), filepath.Join(se.tmp, a.Name)); err != nil {
		t.Fatal(err)
	}
	svc.Scan(context.Background())
	se.json(t, "GET", "/api/v1/storage", "", 200, &st)
	if st.Unimported.Jobs != 1 || st.Unimported.Bytes != 2<<30 {
		t.Fatalf("after a move: %+v", st.Unimported)
	}
}
