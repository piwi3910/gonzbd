package engine

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/nntptest"
)

// crashedWithSegments runs a one-file job until some segments are checkpointed,
// stops it like a crash (no final flush, so nothing is known durable) and
// returns what the store recorded for it.
func crashedWithSegments(t *testing.T, crash bool) (v *env, rel nntptest.Release, id string, srvFetched func() int, recs []segRec, checkpointed int) {
	t.Helper()
	v = newEnv(t)
	rel = slowRelease(41, 1, 200)
	srv := oneServer(v, t, rel, nntptest.Options{Latency: 8 * time.Millisecond}, 4)
	j := v.submit("crc", rel)
	e1, writes := countingEngine(v, func(o *Options) {
		o.CheckpointBatch = 60
		o.CheckpointInterval = time.Hour
	})
	e1.crash = crash
	partial(t, v, e1, j.ID, writes, 70)
	v.reopen()
	_, checkpointed = checkpointDone(t, v, j.ID)
	if checkpointed < 10 {
		t.Fatalf("only %d segments checkpointed", checkpointed)
	}
	rows, err := v.st.Read().Query(`SELECT seg, off, len, crc FROM download_segments WHERE job_id = ? ORDER BY seg`, j.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var g segRec
		var crc int64
		if err := rows.Scan(&g.seg, &g.off, &g.n, &crc); err != nil {
			t.Fatal(err)
		}
		g.crc = uint32(crc) //nolint:gosec // stored from a uint32
		recs = append(recs, g)
	}
	if len(recs) < checkpointed {
		t.Fatalf("%d segment records for %d checkpointed segments", len(recs), checkpointed)
	}
	return v, rel, j.ID, func() int { return totalBodyRequests(srv) }, recs, checkpointed
}

// resumeAndFinish starts a new engine, waits for completion and checks the
// output is byte-identical to the release.
func resumeAndFinish(t *testing.T, v *env, rel nntptest.Release, id string) *Engine {
	t.Helper()
	e := v.engine(nil)
	if _, err := e.Reconcile(context.Background()); err != nil {
		t.Fatal(err)
	}
	v.start(e)
	if d := v.waitState(id, wait, job.Completed, job.Failed); d.State != job.Completed {
		t.Fatalf("state %s: %s", d.State, d.Explanation)
	}
	checkOutput(t, filepath.Join(v.comp, "crc"), rel)
	return e
}

func damage(t *testing.T, path string, g segRec, zero bool) {
	t.Helper()
	f, err := os.OpenFile(path, os.O_RDWR, 0) //nolint:gosec // test path
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	b := make([]byte, g.n)
	if !zero {
		if _, err := f.ReadAt(b, g.off); err != nil {
			t.Fatal(err)
		}
		b[len(b)/2] ^= 0x40
	}
	if _, err := f.WriteAt(b, g.off); err != nil {
		t.Fatal(err)
	}
}

// TestResumeRereadsCommittedSegments: a checkpoint commits segments without an
// fsync (GONZBD-ADR-21), so a crash can leave zeroed or stale bytes behind a
// committed bit. The restart reads the committed segments back, clears the bad
// ones and downloads them again; the output is byte-identical.
// Fails if: resume trusts the bitmap alone (the zeroed segment reaches the
// output), or re-downloads segments that are intact.
func TestResumeRereadsCommittedSegments(t *testing.T) {
	v, rel, id, fetched, recs, checkpointed := crashedWithSegments(t, true)
	path := filepath.Join(v.inc, id, "f0.bin")
	damage(t, path, recs[1], true)            // never reached the disk
	damage(t, path, recs[len(recs)/2], false) // a stale or torn write
	time.Sleep(100 * time.Millisecond)        // requests cancelled mid-flight are still counted by the server
	first := fetched()
	e := resumeAndFinish(t, v, rel, id)
	if got := e.resumeCleared.Load(); got != 2 {
		t.Fatalf("%d segments cleared at resume, want 2", got)
	}
	if e.resumeReadBytes.Load() == 0 {
		t.Fatal("no committed segment was read back")
	}
	if second, want := fetched()-first, len(rel.Articles)-checkpointed+2; second != want {
		t.Fatalf("resume fetched %d articles, want %d", second, want)
	}
}

// TestResumeClearsSegmentsWithoutUsableRecord: a committed segment with no
// record, or whose record lies beyond the end of the file, is downloaded again.
// Fails if: such a segment stays in the bitmap.
func TestResumeClearsSegmentsWithoutUsableRecord(t *testing.T) {
	v, rel, id, _, recs, _ := crashedWithSegments(t, true)
	size := int64(len(rel.Articles)) * 20_000
	err := v.st.Tx(context.Background(), func(tx *sql.Tx) error {
		if _, err := tx.Exec(`DELETE FROM download_segments WHERE job_id = ? AND seg = ?`, id, recs[0].seg); err != nil {
			return err
		}
		_, err := tx.Exec(`UPDATE download_segments SET off = ? WHERE job_id = ? AND seg = ?`, size-100, id, recs[2].seg)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	e := resumeAndFinish(t, v, rel, id)
	if got := e.resumeCleared.Load(); got != 2 {
		t.Fatalf("%d segments cleared at resume, want 2", got)
	}
}

// TestResumeSkipsDurableSegments: after a graceful stop the final checkpoint
// fsynced the file and recorded its segments as durable, so the restart does
// not read them again.
// Fails if: the durable point is not recorded or not honoured (every restart
// would read back the whole partial download).
func TestResumeSkipsDurableSegments(t *testing.T) {
	v, rel, id, _, _, _ := crashedWithSegments(t, false)
	e := resumeAndFinish(t, v, rel, id)
	if n := e.resumeReadBytes.Load(); n != 0 {
		t.Fatalf("%d bytes read back after a graceful stop, want 0", n)
	}
}
