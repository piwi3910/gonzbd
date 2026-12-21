package fault

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/store"
)

// archiveMarker reports whether the stopped or running gonzbd of s has the
// archives_unsynced marker of job id (the final checkpoint skipped the fsync of
// the archive volumes).
func archiveMarker(t *testing.T, s *site, id string) bool {
	t.Helper()
	st, err := store.Open(context.Background(), filepath.Join(s.dir, "state", "gonzbd.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	var n int
	if err := st.Read().QueryRow(`SELECT COUNT(*) FROM archives_unsynced WHERE job_id = ?`, id).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n > 0
}

// loseArchive zeroes every file with the archive's extension in the job's
// incomplete folder, keeping its size: what a power failure leaves of data that
// was never fsynced.
func loseArchive(t *testing.T, s *site, id string) {
	t.Helper()
	n := 0
	err := filepath.WalkDir(filepath.Join(s.incomplete(), id), func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(p) != ".zip" {
			return err
		}
		fi, err := d.Info()
		if err != nil {
			return err
		}
		n++
		return os.WriteFile(p, make([]byte, fi.Size()), 0o600) //nolint:gosec // test
	})
	if err != nil || n == 0 {
		t.Fatalf("no archive to lose in the job folder: %d, %v", n, err)
	}
}

// (c) faultArchiveKilledDuringExtraction: the final checkpoint did not fsync the
// archive (marker written); the process is killed while the extract worker
// runs. The restart must not extract from the files: it downloads again what
// the checkpoints do not record, extracts, and publishes the payload once,
// byte-identical. Fails if post-processing resumes from unsynced archives or
// the marker is not written/cleared.
func faultArchiveKilledDuringExtraction(t *testing.T) {
	t.Parallel()
	e := zipped("Archive.Killed.Extracting", 71, 400_000)
	srv, _ := news(t, 0, e.rel)
	s := newSite(t)
	workers := t.TempDir()
	p := s.start("GONZBD_DIRECT_UNPACK=false", "GONZBD_TEST_WORKER_DIR="+workers, "GONZBD_TEST_WORKER_DELAY=60s")
	p.c.addServer(srv.Addr(), "news", "primary", 0)
	id := p.c.submit(e.name, e.rel.NZB)
	waitWorker(t, workers, "extract")
	if !archiveMarker(t, s, id) {
		t.Fatal("extraction runs but the job has no archives_unsynced marker")
	}
	p.kill9()
	reapWorkers(t, workers, true)

	p = s.start("GONZBD_DIRECT_UNPACK=false")
	p.c.awaitCompleted(id, 60*time.Second)
	verifyOutput(t, s.complete(), e)
	if archiveMarker(t, s, id) {
		t.Error("marker left behind after the output was published")
	}
}

// (c) faultArchivePowerLoss: extraction finished, the process
// is killed with the finalize stage entered (the destination is not recorded)
// and the archive file loses its contents as after a power failure. The job
// must download the archive again and publish byte-identical output once.
// Fails if the restart extracts from or publishes the zeroed archive.
func faultArchivePowerLoss(t *testing.T) {
	t.Parallel()
	e := zipped("Archive.Power.Loss", 72, 400_000)
	srv, _ := news(t, 0, e.rel)
	s := newSite(t)
	marker := filepath.Join(t.TempDir(), "held")
	p := s.start("GONZBD_DIRECT_UNPACK=false", "GONZBD_TEST_HOLD=before-finalize", "GONZBD_TEST_HOLD_MARKER="+marker)
	p.c.addServer(srv.Addr(), "news", "primary", 0)
	id := p.c.submit(e.name, e.rel.NZB)
	waitFor(t, "the finalize stage to be reached", 30*time.Second, func() bool { _, err := os.Stat(marker); return err == nil })
	if !archiveMarker(t, s, id) {
		t.Fatal("no archives_unsynced marker before the destination is recorded")
	}
	p.kill9()
	fetched := bodyRequests(srv)
	loseArchive(t, s, id)

	p = s.start("GONZBD_DIRECT_UNPACK=false")
	p.c.awaitCompleted(id, 60*time.Second)
	verifyOutput(t, s.complete(), e)
	if bodyRequests(srv) == fetched {
		t.Error("the archive was not downloaded again")
	}
}

// (c) faultArchiveKeptInOutput: with clean-up of archives off the
// archives are part of the output, so the final checkpoint fsyncs them and
// writes no marker.
// Fails if the exception applies to archives that are published.
func faultArchiveKeptInOutput(t *testing.T) {
	t.Parallel()
	e := zipped("Archive.Kept", 73, 200_000)
	srv, _ := news(t, 0, e.rel)
	s := newSite(t)
	marker := filepath.Join(t.TempDir(), "held")
	p := s.start("GONZBD_DIRECT_UNPACK=false", "GONZBD_CLEANUP_ARCHIVES=false", "GONZBD_TEST_HOLD=before-finalize", "GONZBD_TEST_HOLD_MARKER="+marker)
	p.c.addServer(srv.Addr(), "news", "primary", 0)
	id := p.c.submit(e.name, e.rel.NZB)
	waitFor(t, "the finalize stage to be reached", 30*time.Second, func() bool { _, err := os.Stat(marker); return err == nil })
	if archiveMarker(t, s, id) {
		t.Error("marker written although the archives are published with the output")
	}
	p.kill9()
}
