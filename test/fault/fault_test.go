package fault

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/store"
)

// TestFaultSuite injects every failure mode of the spec (§14, §16, §18)
// into a running gonzbd and checks that it recovers: nothing accepted is
// lost, nothing is reported complete that is not, the published output is
// byte-identical and nothing is published twice. docs/fault-tests.md maps
// each subtest to the failure mode it proves.
func TestFaultSuite(t *testing.T) {
	t.Run("a_crash_mid_download", faultCrashMidDownload)
	t.Run("a_crash_mid_download_corrupt_segments", faultCrashCorruptSegments)
	t.Run("b_crash_during_extract", faultCrashDuringExtract)
	t.Run("c_crash_before_publish", func(t *testing.T) { faultCrashAtPublish(t, "before-publish") })
	t.Run("c_crash_after_publish", func(t *testing.T) { faultCrashAtPublish(t, "after-publish") })
	t.Run("d_disk_full", faultDiskFull)
	t.Run("e_provider_outage_recovers", faultOutageRecovers)
	t.Run("e_primary_down_fallback_serves", faultFallbackServes)
	t.Run("e_permanent_outage_fails_clearly", faultPermanentOutage)
	t.Run("f_worker_sigkill_is_retried", faultWorkerKilled)
	t.Run("f_worker_segfault_is_retried", faultWorkerSegfault)
	t.Run("f_worker_always_crashes", faultWorkerAlwaysCrashes)
	t.Run("f_sigterm_reaps_worker", faultTermReapsWorker)
	t.Run("g_sse_client_drop", faultSSEClientDrop)
	t.Run("g_sse_server_restart", faultSSEServerRestart)
	t.Run("h_database_locked", faultDatabaseLocked)
	t.Run("h_database_locked_at_completion", faultDatabaseLockedAtCompletion)
}

// (a) kill -9 in the middle of the download: the restart resumes from the
// checkpoints (it does not start over) and the output is byte-identical.
func faultCrashMidDownload(t *testing.T) {
	t.Parallel()
	e := plain("Crash.Mid.Download", 11, 1, 3_000_000, 30_000)
	srv, _ := news(t, 40*time.Millisecond, e.rel)
	total := len(e.rel.Articles)
	s := newSite(t)
	p := s.start()
	p.c.addServer(srv.Addr(), "news", "primary", 0)
	id := p.c.submit(e.name, e.rel.NZB)

	waitFor(t, "download to be half done", 30*time.Second, func() bool { return bodyRequests(srv) >= total/2 })
	time.Sleep(300 * time.Millisecond) // let a checkpoint (every 100ms here) land
	p.kill9()
	before := bodyRequests(srv)
	if before >= total {
		t.Fatalf("the download finished before the kill (%d of %d articles); the test did not exercise the crash", before, total)
	}
	emptyDir(t, s.complete(), "after the crash")

	p = s.start()
	if st := p.c.state(id); st == "completed" {
		t.Fatalf("job reported completed right after restart with %d of %d articles fetched", before, total)
	}
	p.c.awaitCompleted(id, 60*time.Second)
	verifyOutput(t, s.complete(), e)
	if refetched := bodyRequests(srv) - before; refetched > total*9/10 {
		t.Errorf("restart fetched %d of %d articles again: it did not resume from the checkpoints", refetched, total)
	}
}

// (a, GONZBD-ADR-21) kill -9 in the middle of the download, and some of the
// segments the last checkpoint committed are zeroed or damaged on disk, as a
// crash can leave them when the checkpoint did not wait for an fsync. The
// restart reads the committed segments back, downloads the bad ones again and
// the published file is byte-identical.
func faultCrashCorruptSegments(t *testing.T) {
	t.Parallel()
	e := plain("Crash.Corrupt.Segments", 12, 1, 3_000_000, 30_000)
	srv, _ := news(t, 40*time.Millisecond, e.rel)
	total := len(e.rel.Articles)
	s := newSite(t)
	p := s.start()
	p.c.addServer(srv.Addr(), "news", "primary", 0)
	id := p.c.submit(e.name, e.rel.NZB)

	waitFor(t, "download to be half done", 30*time.Second, func() bool { return bodyRequests(srv) >= total/2 })
	time.Sleep(300 * time.Millisecond) // let a checkpoint (every 100ms here) land
	p.kill9()
	before := bodyRequests(srv)
	if before >= total {
		t.Fatalf("the download finished before the kill (%d of %d articles); the test did not exercise the crash", before, total)
	}

	type seg struct{ off, n int64 }
	var committed []seg
	func() {
		st, err := store.Open(context.Background(), filepath.Join(s.dir, "state", "gonzbd.db"))
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = st.Close() }()
		rows, err := st.Read().Query(`SELECT off, len FROM download_segments WHERE job_id = ? ORDER BY seg`, id)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var g seg
			if err := rows.Scan(&g.off, &g.n); err != nil {
				t.Fatal(err)
			}
			committed = append(committed, g)
		}
	}()
	if len(committed) < 6 {
		t.Fatalf("only %d committed segments recorded; the test needs some to damage", len(committed))
	}
	path := filepath.Join(s.incomplete(), id, "file0.bin")
	f, err := os.OpenFile(path, os.O_RDWR, 0) //nolint:gosec // test path
	if err != nil {
		t.Fatal(err)
	}
	damaged := 0
	for i, g := range []seg{committed[0], committed[len(committed)/2], committed[len(committed)-1]} {
		b := make([]byte, g.n) // zero: the write never reached the disk
		if i == 1 {            // a torn write: the old bytes with one flipped
			if _, err := f.ReadAt(b, g.off); err != nil {
				t.Fatal(err)
			}
			b[len(b)/3] ^= 0x01
		}
		if _, err := f.WriteAt(b, g.off); err != nil {
			t.Fatal(err)
		}
		damaged++
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	p = s.start()
	p.c.awaitCompleted(id, 60*time.Second)
	verifyOutput(t, s.complete(), e)
	if refetched, want := bodyRequests(srv)-before, total-len(committed)+damaged; refetched < want {
		t.Errorf("restart fetched %d articles again, want at least %d (the %d not committed and the %d damaged)", refetched, want, total-len(committed), damaged)
	}
}

// (b) kill -9 while the extract worker runs: the restart runs the stage
// again and the job completes; the orphaned worker dies with its supervisor.
func faultCrashDuringExtract(t *testing.T) {
	t.Parallel()
	e := zipped("Crash.During.Extract", 21, 600_000)
	srv, _ := news(t, 0, e.rel)
	s := newSite(t)
	workers := t.TempDir()
	p := s.start("GONZBD_TEST_WORKER_DIR="+workers, "GONZBD_TEST_WORKER_DELAY=20s")
	p.c.addServer(srv.Addr(), "news", "primary", 0)
	id := p.c.submit(e.name, e.rel.NZB)

	waitWorker(t, workers, "extract")
	p.kill9()
	reapWorkers(t, workers, true)
	emptyDir(t, s.complete(), "after the crash during extraction")

	p = s.start()
	p.c.awaitCompleted(id, 60*time.Second)
	verifyOutput(t, s.complete(), e)
	extract := 0
	for _, a := range p.c.stageLogs(id) {
		if a.Stage == "extract" {
			extract++
		}
	}
	if extract < 2 {
		t.Errorf("extract has %d recorded attempt(s); the interrupted one and the re-run were expected", extract)
	}
}

// (c) kill -9 at publication. Before the atomic rename nothing may be in the
// complete directory; after it the output is whole and the restart must not
// publish it a second time.
func faultCrashAtPublish(t *testing.T, where string) {
	t.Parallel()
	e := zipped("Crash."+where, 31, 400_000)
	srv, _ := news(t, 0, e.rel)
	s := newSite(t)
	marker := filepath.Join(t.TempDir(), "held")
	p := s.start("GONZBD_TEST_HOLD="+where, "GONZBD_TEST_HOLD_MARKER="+marker)
	p.c.addServer(srv.Addr(), "news", "primary", 0)
	id := p.c.submit(e.name, e.rel.NZB)

	waitFor(t, "publication to be reached", 30*time.Second, func() bool { _, err := os.Stat(marker); return err == nil })
	if st := p.c.state(id); st != "finalizing" {
		t.Fatalf("job is %s at the hold, want finalizing", st)
	}
	if where == "before-publish" {
		emptyDir(t, s.complete(), "before the rename")
	} else {
		verifyOutput(t, s.complete(), e) // renamed, not yet recorded as completed
	}
	p.kill9()

	p = s.start()
	p.c.awaitCompleted(id, 60*time.Second)
	verifyOutput(t, s.complete(), e)
	if entries, _ := os.ReadDir(s.incomplete()); len(entries) != 0 {
		t.Errorf("incomplete directory still holds %v after completion", names(entries))
	}
	requireNeverFailed(t, s, id)
}

// requireNeverFailed fails the test if the job was ever recorded as failed. A
// job a restart interrupted resumes; the API serves during startup, so a
// failed state on the way back to the queue reaches a polling client as a
// failure of a job that then completes.
func requireNeverFailed(t *testing.T, s *site, id string) {
	t.Helper()
	st, err := store.Open(context.Background(), filepath.Join(s.dir, "state", "gonzbd.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	var n int
	var why string
	if err := st.Read().QueryRow(`SELECT COUNT(*), COALESCE(MAX(explanation), '') FROM job_history WHERE job_id = ? AND to_state = 'failed'`, id).Scan(&n, &why); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Errorf("job %s went through failed %d time(s) although it completed: %s", id, n, why)
	}
}

// writeFreeSpace sets the free space the engine sees (GONZBD_TEST_FREE_SPACE_FILE).
func writeFreeSpace(t *testing.T, file string, n uint64) {
	t.Helper()
	if err := os.WriteFile(file+".tmp", []byte(strconv.FormatUint(n, 10)), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(file+".tmp", file); err != nil {
		t.Fatal(err)
	}
}

// (d) the incomplete disk fills up: the job waits for space, nothing is
// deleted, no more articles are fetched, a restart keeps it waiting, and it
// resumes and completes when space returns.
func faultDiskFull(t *testing.T) {
	t.Parallel()
	e := plain("Disk.Full", 41, 1, 3_000_000, 30_000)
	srv, _ := news(t, 40*time.Millisecond, e.rel)
	total := len(e.rel.Articles)
	spaceFile := filepath.Join(t.TempDir(), "free")
	s := newSite(t, "GONZBD_MIN_FREE_INCOMPLETE=1048576", "GONZBD_TEST_FREE_SPACE_FILE="+spaceFile)
	p := s.start()
	p.c.addServer(srv.Addr(), "news", "primary", 0)
	id := p.c.submit(e.name, e.rel.NZB)

	waitFor(t, "download to start", 30*time.Second, func() bool { return bodyRequests(srv) >= total/4 })
	writeFreeSpace(t, spaceFile, 0)
	j := p.c.await(id, "waiting_for_space", 30*time.Second, func(j jobView) bool { return j.State == "waiting_for_space" })
	if !strings.Contains(j.Explanation, "free") {
		t.Errorf("explanation %q does not say the disk is short of space", j.Explanation)
	}
	time.Sleep(500 * time.Millisecond) // in-flight articles drain
	held := bodyRequests(srv)
	time.Sleep(time.Second)
	if now := bodyRequests(srv); now != held {
		t.Errorf("%d articles fetched while waiting for space", now-held)
	}
	if held >= total {
		t.Fatalf("the download finished (%d of %d) before the disk filled", held, total)
	}
	jobDir := filepath.Join(s.incomplete(), id)
	if entries, err := os.ReadDir(jobDir); err != nil || len(entries) == 0 {
		t.Fatalf("job data was removed while waiting for space: %v %v", entries, err)
	}

	p.kill9() // the wait survives a crash: still no space after the restart
	p = s.start()
	p.c.await(id, "waiting_for_space after restart", 30*time.Second, func(j jobView) bool { return j.State == "waiting_for_space" })
	if _, err := os.Stat(jobDir); err != nil {
		t.Fatalf("job data lost across the restart: %v", err)
	}

	writeFreeSpace(t, spaceFile, 100<<30)
	p.c.awaitCompleted(id, 60*time.Second)
	verifyOutput(t, s.complete(), e)
}

func killWorkerNow(t *testing.T, pid int) {
	t.Helper()
	if err := syscall.Kill(pid, syscall.SIGKILL); err != nil {
		t.Fatalf("kill worker %d: %v", pid, err)
	}
}
