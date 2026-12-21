package engine

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/nntptest"
)

// archiveRun downloads smallRelease with c.bin declared a consumed archive (or
// not), stops at the hand-off, and returns what the run fsynced and recorded.
func archiveRun(t *testing.T, consumed bool, tune func(*Options), latency time.Duration) (synced map[string]int, rows map[string]bool, marker bool) {
	t.Helper()
	v := newEnv(t)
	rel := smallRelease(61)
	oneServer(v, t, rel, nntptest.Options{Latency: latency}, 2)
	j := v.submit("Archive", rel)
	var mu sync.Mutex
	synced = map[string]int{}
	handed := make(chan struct{}, 1)
	e := v.engine(func(o *Options) {
		if tune != nil {
			tune(o)
		}
		o.SyncFile = func(f *os.File) error {
			mu.Lock()
			synced[filepath.Base(f.Name())]++
			mu.Unlock()
			return f.Sync()
		}
		o.ConsumedArchive = func(_ job.Job, name string) bool { return consumed && name == "c.bin" }
		o.OnDownloaded = func(context.Context, string) { handed <- struct{}{} }
	})
	v.start(e)
	select {
	case <-handed:
	case <-time.After(wait):
		t.Fatal("job was not handed over")
	}
	rows = map[string]bool{}
	rs, err := v.st.Read().Query(`SELECT name FROM download_files WHERE job_id = ?`, j.ID)
	if err != nil {
		t.Fatal(err)
	}
	for rs.Next() {
		var n string
		if err := rs.Scan(&n); err != nil {
			t.Fatal(err)
		}
		rows[n] = true
	}
	_ = rs.Close()
	var n int
	if err := v.st.Read().QueryRow(`SELECT COUNT(*) FROM archives_unsynced WHERE job_id = ?`, j.ID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	out := map[string]int{}
	for k, c := range synced {
		out[k] = c
	}
	return out, rows, n > 0
}

// TestFinalCheckpointSkipsConsumedArchives: with only the final checkpoint in
// play, a file that extraction consumes is neither fsynced nor recorded and the
// job is marked; the other files are fsynced and recorded as always.
// Fails if: the final checkpoint fsyncs the archive, writes a row for it (a row
// would claim segments that are not durable), or omits the marker (a restart
// would post-process holey archives).
func TestFinalCheckpointSkipsConsumedArchives(t *testing.T) {
	synced, rows, marker := archiveRun(t, true, func(o *Options) { o.CheckpointInterval = time.Hour }, 0)
	if synced["c.bin"] != 0 || rows["c.bin"] {
		t.Fatalf("archive synced %d times, row %v: want neither", synced["c.bin"], rows["c.bin"])
	}
	if synced["a.bin"] == 0 || synced["b.bin"] == 0 || !rows["a.bin"] || !rows["b.bin"] {
		t.Fatalf("other files synced %v rows %v: want all fsynced and recorded", synced, rows)
	}
	if !marker {
		t.Fatal("no archives_unsynced marker")
	}
}

// TestFinalCheckpointFsyncsEverythingWithoutConsumedArchives: nothing declared
// consumed (archives that are published, clean-up off): everything is fsynced
// and recorded, and there is no marker.
// Fails if: the exception leaks to jobs whose archives are part of the output.
func TestFinalCheckpointFsyncsEverythingWithoutConsumedArchives(t *testing.T) {
	synced, rows, marker := archiveRun(t, false, func(o *Options) { o.CheckpointInterval = time.Hour }, 0)
	if synced["a.bin"] == 0 || synced["b.bin"] == 0 || synced["c.bin"] == 0 || len(rows) != 3 || marker {
		t.Fatalf("synced %v rows %v marker %v: want all three fsynced and recorded, no marker", synced, rows, marker)
	}
}

// TestPeriodicCheckpointsFsyncConsumedArchives: before the final checkpoint an
// archive is fsynced and recorded as ever; only the tail the final checkpoint
// would have synced is left out.
// Fails if: periodic checkpoints skip archives (a crash would then re-download
// the whole set).
func TestPeriodicCheckpointsFsyncConsumedArchives(t *testing.T) {
	synced, _, _ := archiveRun(t, true, func(o *Options) {
		o.CheckpointInterval = 20 * time.Millisecond
		o.FsyncLag = time.Millisecond
	}, 15*time.Millisecond)
	if synced["c.bin"] == 0 {
		t.Fatalf("no periodic fsync of the archive: %v", synced)
	}
}

func (v *env) mark(id string) {
	v.t.Helper()
	if err := v.st.Tx(context.Background(), func(tx *sql.Tx) error {
		_, err := tx.Exec(`INSERT INTO archives_unsynced(job_id, created_at) VALUES (?, 'x')`, id)
		return err
	}); err != nil {
		v.t.Fatal(err)
	}
}

func (v *env) hasMarker(id string) bool {
	v.t.Helper()
	var n int
	if err := v.st.Read().QueryRow(`SELECT COUNT(*) FROM archives_unsynced WHERE job_id = ?`, id).Scan(&n); err != nil {
		v.t.Fatal(err)
	}
	return n > 0
}

// TestReconcileRequeuesJobsWhoseArchivesWereNotSynced: a job found in
// post-processing with the archives_unsynced marker and no recorded output goes
// back to the queue (never resumed from files a power loss may have holed), its
// partial extraction is removed and the marker is gone; the same job without
// the marker, and one whose destination is recorded, are left to the pipeline.
// Fails if: post-processing resumes from unsynced archives, the marker stays, or the
// job passes through failed (a polling client would report it as failed for good).
func TestReconcileRequeuesJobsWhoseArchivesWereNotSynced(t *testing.T) {
	v := newEnv(t)
	ext := v.seed("ext", true, job.Queued, job.Downloading, job.Verifying, job.Extracting)
	v.mkdata(ext.ID)
	v.mark(ext.ID)
	unp := filepath.Join(v.engine(nil).jobDir(ext.ID), "_unpacked")
	if err := os.MkdirAll(unp, 0o750); err != nil {
		t.Fatal(err)
	}
	fin := v.seed("fin", true, job.Queued, job.Downloading, job.Finalizing)
	v.mkdata(fin.ID)
	v.mark(fin.ID)
	plain := v.seed("plain", true, job.Queued, job.Downloading, job.Verifying, job.Extracting)
	v.mkdata(plain.ID)
	rec := v.seed("rec", true, job.Queued, job.Downloading, job.Finalizing)
	v.mkdata(rec.ID)
	v.mark(rec.ID)
	v.setOutput(rec.ID, filepath.Join(v.comp, "recorded"))

	if _, err := v.engine(func(o *Options) { o.PostProcessReconciles = true }).Reconcile(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := v.state(ext.ID).State; got != job.Queued {
		t.Fatalf("extracting job with unsynced archives is %s, want queued", got)
	}
	if got := v.state(fin.ID).State; got != job.Queued {
		t.Fatalf("finalizing job with unsynced archives and no output is %s, want queued", got)
	}
	for _, id := range []string{ext.ID, fin.ID} {
		hist, err := v.repo.History(context.Background(), id)
		if err != nil {
			t.Fatal(err)
		}
		for _, h := range hist {
			if h.To == job.Failed {
				t.Fatalf("job %s passed through failed on its way back to the queue: %+v", id, hist)
			}
		}
	}
	if v.hasMarker(ext.ID) || v.hasMarker(fin.ID) {
		t.Fatal("marker survived the requeue")
	}
	if _, err := os.Stat(unp); !os.IsNotExist(err) {
		t.Fatalf("partial extraction left behind: %v", err)
	}
	if got := v.state(plain.ID).State; got != job.Extracting {
		t.Fatalf("job without the marker is %s, want it left for the pipeline", got)
	}
	if got := v.state(rec.ID).State; got != job.Finalizing {
		t.Fatalf("job with its destination recorded is %s, want it left for the pipeline", got)
	}
}
