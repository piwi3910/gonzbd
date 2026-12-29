package fault

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/nntptest"
	"github.com/piwi3910/gonzo/internal/store"
)

// TestFaultSuite injects every failure mode of the spec (§14, §16, §18)
// into a running Gonzo and checks that it recovers: nothing accepted is
// lost, nothing is reported complete that is not, the published output is
// byte-identical and nothing is published twice. docs/fault-tests.md maps
// each subtest to the failure mode it proves.
func TestFaultSuite(t *testing.T) {
	t.Run("a_crash_mid_download", func(t *testing.T) { faultCrashMidDownload(t) })
	t.Run("a_crash_mid_download_slow_fsync", func(t *testing.T) { faultCrashMidDownload(t, 1500*time.Millisecond) })
	t.Run("a_crash_in_the_overlap_window", faultCrashInOverlapWindow)
	t.Run("b_crash_during_extract", faultCrashDuringExtract)
	t.Run("c_crash_before_publish", func(t *testing.T) { faultCrashAtPublish(t, "before-publish") })
	t.Run("c_crash_after_publish", func(t *testing.T) { faultCrashAtPublish(t, "after-publish") })
	t.Run("c_lost_tail_states_keep_bitmaps", func(t *testing.T) { faultLostTailStates(t, false) })
	t.Run("c_lost_tail_states_and_bitmaps", func(t *testing.T) { faultLostTailStates(t, true) })
	t.Run("c_lost_stage_rows_rerun_extract", func(t *testing.T) { faultLostStageRows(t, "extracting") })
	t.Run("c_lost_stage_rows_rerun_verify", func(t *testing.T) { faultLostStageRows(t, "verifying") })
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
func faultCrashMidDownload(t *testing.T, fsync ...time.Duration) {
	t.Parallel()
	e := plain("Crash.Mid.Download", 11, 1, 3_000_000, 30_000)
	srv, _ := news(t, 150*time.Millisecond, e.rel) // slow enough that the kill, a lag after half, still lands mid-download
	total := len(e.rel.Articles)
	var env []string
	for _, d := range fsync {
		env = append(env, "GONZO_TEST_ENGINE=checkpoint=100ms,lag=1s,backoff=100ms,attempts=6,space=200ms,fsync="+d.String())
	}
	s := newSite(t, env...)
	p := s.start()
	p.c.addServer(srv.Addr(), "news", "primary", 0)
	id := p.c.submit(e.name, e.rel.NZB)

	// The engine records a segment only after the fsync lag (1s here), and a
	// checkpoint takes as long as its fsync, so how much is recorded at a given
	// moment depends on the disk. The kill therefore waits until a checkpoint
	// has committed, and what the restart may fetch again is derived from what
	// that checkpoint recorded, not from the clock.
	waitFor(t, "download to be half done", 30*time.Second, func() bool { return bodyRequests(srv) >= total/2 })
	time.Sleep(1500 * time.Millisecond) // the lag (1s) and a checkpoint (every 100ms)
	waitFor(t, "a checkpoint to record segments", 30*time.Second, func() bool { return recordedSegments(t, s, id) > 0 })
	p.kill9()
	before := bodyRequests(srv)
	if before >= total {
		t.Fatalf("the download finished before the kill (%d of %d articles); the test did not exercise the crash", before, total)
	}
	emptyDir(t, s.complete(), "after the crash")
	recorded := recordedSegments(t, s, id)

	p = s.start()
	if st := p.c.state(id); st == "completed" {
		t.Fatalf("job reported completed right after restart with %d of %d articles fetched", before, total)
	}
	p.c.awaitCompleted(id, 60*time.Second)
	verifyOutput(t, s.complete(), e)
	// Every segment a committed checkpoint names is on disk (ADR-10: the files
	// are fsynced before the bitmap is committed), so the restart fetches the
	// others and little more: the articles that were in flight at the kill.
	refetched := bodyRequests(srv) - before
	t.Logf("recorded %d of %d segments at the kill, %d requested before it, %d fetched again", recorded, total, before, refetched)
	if refetched > total-recorded+10 {
		t.Errorf("restart fetched %d articles again, but %d of %d were recorded: it did not resume from the checkpoints", refetched, recorded, total)
	}
}

// (a) kill -9 in the window where post-processing runs ahead of the final data
// fsync: the download is complete, the fsync of its files is slow, and the
// repair of the damaged PAR2 set has already run. Nothing may be recorded about
// the job (no checkpoint row, no state change, no attempt) and nothing
// published; the restart downloads and post-processes again and publishes the
// exact bytes once.
func faultCrashInOverlapWindow(t *testing.T) {
	t.Parallel()
	const name = "Crash.In.Overlap.Window"
	rel, err := nntptest.ReleaseWithPar2(61, nntptest.ReleaseSpec{Name: name, ArticleSize: 30_000, Files: []nntptest.FileSpec{
		{Name: "a.bin", Size: 600_000}, {Name: "b.bin", Size: 600_000},
	}}, nntptest.Par2Options{RecoveryPercent: 40})
	if err != nil {
		t.Fatal(err)
	}
	e := expected{name: name, rel: rel, files: map[string][]byte{}}
	for _, f := range rel.Files[:2] {
		e.files[f.Name] = f.Data
	}
	a := &articles{}
	a.add(rel)
	srv := nntptest.NewServer(t, nntptest.Options{ArticleFunc: a.get, Username: "u", Password: "p",
		Missing: nntptest.DropArticles(rel, "a.bin", 2, 3, 4)})

	workers := t.TempDir()
	// Only the final checkpoint fsyncs (the periodic one is an hour away), and it takes 8 s.
	s := newSite(t, "GONZO_TEST_ENGINE=checkpoint=1h,lag=1h,fsync=8s", "GONZO_TEST_WORKER_DIR="+workers)
	p := s.start("GONZO_DIRECT_UNPACK=false")
	p.c.addServer(srv.Addr(), "news", "primary", 0)
	id := p.c.submit(e.name, e.rel.NZB)

	waitWorker(t, workers, "repair")
	time.Sleep(2500 * time.Millisecond) // the repair worker is done; the fsync (8 s) is not
	if st := p.c.state(id); st != "downloading" {
		t.Fatalf("job is %s inside the window, want downloading (no state row before the fsync)", st)
	}
	if n := recordedSegments(t, s, id); n != 0 {
		t.Fatalf("%d segments recorded before the final fsync returned", n)
	}
	if n := stageRows(t, s, id); n != 0 {
		t.Fatalf("%d attempt rows written before the final fsync returned", n)
	}
	emptyDir(t, s.complete(), "inside the window")
	p.kill9()
	reapWorkers(t, workers, true)
	if n := stageRows(t, s, id); n != 0 {
		t.Fatalf("%d attempt rows after the crash", n)
	}
	emptyDir(t, s.complete(), "after the crash in the window")

	p = s.start()
	p.c.awaitCompleted(id, 90*time.Second)
	verifyOutput(t, s.complete(), e)
	repairs := 0
	for _, at := range p.c.stageLogs(id) {
		if at.Stage == "repair" {
			repairs++
		}
	}
	if repairs != 1 {
		t.Errorf("repair has %d recorded attempt(s), want the one of the run after the restart", repairs)
	}
	requireNeverFailed(t, s, id)
}

// stageRows counts the stage attempts recorded for the job.
func stageRows(t *testing.T, s *site, id string) int {
	t.Helper()
	db, err := sql.Open("sqlite3", "file:"+filepath.Join(s.dir, "state", "gonzo.db")+"?mode=ro&_busy_timeout=5000")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM stage_attempts WHERE job_id = ?`, id).Scan(&n); err != nil {
		return 0
	}
	return n
}

// recordedSegments counts the segments the download checkpoints of the job name
// as done, read from the database without disturbing the process that owns it.
func recordedSegments(t *testing.T, s *site, id string) int {
	t.Helper()
	db, err := sql.Open("sqlite3", "file:"+filepath.Join(s.dir, "state", "gonzo.db")+"?mode=ro&_busy_timeout=5000")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	rows, err := db.Query(`SELECT bitmap FROM download_files WHERE job_id = ?`, id)
	if err != nil {
		return 0 // the schema is not there yet
	}
	defer func() { _ = rows.Close() }()
	n := 0
	for rows.Next() {
		var b []byte
		if err := rows.Scan(&b); err != nil {
			t.Fatal(err)
		}
		for _, x := range b {
			for ; x != 0; x &= x - 1 {
				n++
			}
		}
	}
	return n
}

// (b) kill -9 while the extract worker runs: the restart runs the stage
// again and the job completes; the orphaned worker dies with its supervisor.
func faultCrashDuringExtract(t *testing.T) {
	t.Parallel()
	e := zipped("Crash.During.Extract", 21, 600_000)
	srv, _ := news(t, 0, e.rel)
	s := newSite(t)
	workers := t.TempDir()
	p := s.start("GONZO_DIRECT_UNPACK=false", "GONZO_TEST_WORKER_DIR="+workers, "GONZO_TEST_WORKER_DELAY=20s")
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
	// A run interrupted ahead of the final data fsync (the extract worker starts
	// while it runs) has recorded nothing; one interrupted after it leaves its
	// unfinished attempt, which the restart counts.
	if extract < 1 {
		t.Errorf("extract has no recorded attempt after the re-run")
	}
	t.Logf("extract attempts recorded: %d", extract)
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
	p := s.start("GONZO_TEST_HOLD="+where, "GONZO_TEST_HOLD_MARKER="+marker)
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
	// A write probe unlinks its file as soon as it has it open (internal/syshealth), so it shows
	// here for at most an instant; withoutProbes covers that instant.
	if entries, _ := os.ReadDir(s.incomplete()); len(withoutProbes(entries)) != 0 {
		t.Errorf("incomplete directory still holds %v after completion", names(withoutProbes(entries)))
	}
	requireNeverFailed(t, s, id)
}

// (c) the states a job passes on the way to its publication (the final
// checkpoint, the move into finalizing, the finalize attempt) commit without
// waiting for the log, so a power failure can lose them while the data files
// are on disk. The process is killed with the finalize stage entered and the
// database is put back as a power failure would leave it: the job is
// downloading again, the lazy rows are gone, and with dropBitmaps the
// checkpoints too. The restart must requeue it, finish it from its data and
// publish the output once, byte-identical, without ever failing the job.
func faultLostTailStates(t *testing.T, dropBitmaps bool) {
	t.Parallel()
	e := plain("Lost.Tail.States", 61, 2, 600_000, 30_000)
	srv, _ := news(t, 0, e.rel)
	s := newSite(t)
	marker := filepath.Join(t.TempDir(), "held")
	p := s.start("GONZO_TEST_HOLD=before-finalize", "GONZO_TEST_HOLD_MARKER="+marker)
	p.c.addServer(srv.Addr(), "news", "primary", 0)
	id := p.c.submit(e.name, e.rel.NZB)

	waitFor(t, "the finalize stage to be reached", 30*time.Second, func() bool { _, err := os.Stat(marker); return err == nil })
	emptyDir(t, s.complete(), "before the publication")
	p.kill9()
	fetched := bodyRequests(srv)

	loseTail(t, s, id, dropBitmaps)
	p = s.start()
	p.c.awaitCompleted(id, 60*time.Second)
	verifyOutput(t, s.complete(), e)
	if entries, _ := os.ReadDir(s.incomplete()); len(entries) != 0 {
		t.Errorf("incomplete directory still holds %v after completion", names(entries))
	}
	requireNeverFailed(t, s, id)
	refetched := bodyRequests(srv) - fetched
	if !dropBitmaps && refetched != 0 {
		t.Errorf("%d articles fetched again although the checkpoints survived and the files were complete", refetched)
	}
	if dropBitmaps && refetched > len(e.rel.Articles) {
		t.Errorf("%d articles fetched again, more than the %d the job has", refetched, len(e.rel.Articles))
	}
}

// (c) the stage entries and attempt records of post-processing commit without
// waiting for the log as well. The process is killed with the finalize stage
// entered (the extract stage finished) and the database is put back as a power
// failure would leave it when those lazy rows never reached the disk: the job
// is in an earlier state (back = "extracting": only the finalize entry and its
// attempt are lost; "verifying": the extract entry and attempt are lost too)
// with no record of the stages after it. The restart must run the stage again
// from the files, publish the output once, byte-identical, and never show the
// job as failed.
func faultLostStageRows(t *testing.T, back string) {
	t.Parallel()
	e := zipped("Lost.Stage.Rows."+back, 71, 600_000)
	srv, _ := news(t, 0, e.rel)
	s := newSite(t)
	marker := filepath.Join(t.TempDir(), "held")
	p := s.start("GONZO_DIRECT_UNPACK=false", "GONZO_TEST_HOLD=before-finalize", "GONZO_TEST_HOLD_MARKER="+marker)
	p.c.addServer(srv.Addr(), "news", "primary", 0)
	id := p.c.submit(e.name, e.rel.NZB)

	waitFor(t, "the finalize stage to be reached", 30*time.Second, func() bool { _, err := os.Stat(marker); return err == nil })
	emptyDir(t, s.complete(), "before the publication")
	p.kill9()

	loseStages(t, s, id, back)
	p = s.start("GONZO_DIRECT_UNPACK=false")
	p.c.awaitCompleted(id, 60*time.Second)
	verifyOutput(t, s.complete(), e)
	if entries, _ := os.ReadDir(s.incomplete()); len(entries) != 0 {
		t.Errorf("incomplete directory still holds %v after completion", names(entries))
	}
	requireNeverFailed(t, s, id)
	extract := 0
	for _, a := range p.c.stageLogs(id) {
		if a.Stage == "extract" {
			extract++
		}
	}
	if extract < 1 {
		t.Errorf("extract was not run again after its rows were lost")
	}
}

// loseStages rewrites the database of a stopped Gonzo to what a power failure
// leaves when the lazy stage entries and attempt records after back never
// reached the disk.
func loseStages(t *testing.T, s *site, id, back string) {
	t.Helper()
	st, err := store.Open(context.Background(), filepath.Join(s.dir, "state", "gonzo.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	stmts := []string{
		`UPDATE jobs SET state = '` + back + `' WHERE id = ?`,
		`DELETE FROM job_history WHERE job_id = ? AND to_state = 'finalizing'`,
		`DELETE FROM stage_attempts WHERE job_id = ? AND stage = 'finalize'`,
	}
	if back == "verifying" {
		stmts = append(stmts,
			`DELETE FROM job_history WHERE job_id = ? AND to_state = 'extracting'`,
			`DELETE FROM stage_attempts WHERE job_id = ? AND stage = 'extract'`)
	}
	for _, q := range stmts {
		if err := st.Tx(context.Background(), func(tx *sql.Tx) error { _, err := tx.Exec(q, id); return err }); err != nil {
			t.Fatal(err)
		}
	}
}

// loseTail rewrites the database of a stopped Gonzo to what a power failure
// leaves when the lazy commits of a job's tail never reached the disk: the job
// is downloading, without the history rows and the finalize attempt of the
// lost commits, and without its checkpoints when dropBitmaps is set (the
// final checkpoint was lazy as well; the earlier ones may be lost too).
func loseTail(t *testing.T, s *site, id string, dropBitmaps bool) {
	t.Helper()
	st, err := store.Open(context.Background(), filepath.Join(s.dir, "state", "gonzo.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	stmts := []string{
		`UPDATE jobs SET state = 'downloading' WHERE id = ?`,
		`DELETE FROM job_history WHERE job_id = ? AND to_state IN ('verifying', 'finalizing')`,
		`DELETE FROM stage_attempts WHERE job_id = ? AND stage = 'finalize'`,
	}
	if dropBitmaps {
		stmts = append(stmts, `DELETE FROM download_files WHERE job_id = ?`)
	}
	for _, q := range stmts {
		if err := st.Tx(context.Background(), func(tx *sql.Tx) error { _, err := tx.Exec(q, id); return err }); err != nil {
			t.Fatal(err)
		}
	}
}

// requireNeverFailed fails the test if the job was ever recorded as failed. A
// job a restart interrupted resumes; the API serves during startup, so a
// failed state on the way back to the queue reaches a polling client as a
// failure of a job that then completes.
func requireNeverFailed(t *testing.T, s *site, id string) {
	t.Helper()
	st, err := store.Open(context.Background(), filepath.Join(s.dir, "state", "gonzo.db"))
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

// writeFreeSpace sets the free space the engine sees (GONZO_TEST_FREE_SPACE_FILE).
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
	s := newSite(t, "GONZO_MIN_FREE_INCOMPLETE=1048576", "GONZO_TEST_FREE_SPACE_FILE="+spaceFile)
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
