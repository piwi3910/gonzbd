package directunpack

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/archive"
)

const directFixtures = "../../testdata/direct"

var archiveSets = []struct {
	name     string
	volumes  []string // in volume order, the one with the index last
	password string
}{
	{"7z", []string{"d7z.7z.001", "d7z.7z.002", "d7z.7z.003", "d7z.7z.004"}, ""},
	{"zip byte split", []string{"dzip.zip.001", "dzip.zip.002", "dzip.zip.003", "dzip.zip.004"}, ""},
	{"zip spanned", []string{"dspan.z01", "dspan.z02", "dspan.z03", "dspan.zip"}, ""},
	{"zip encrypted", []string{"dzipenc.zip.001", "dzipenc.zip.002", "dzipenc.zip.003", "dzipenc.zip.004"}, "secret-pass"},
}

func directSums(t *testing.T) map[string]string {
	t.Helper()
	f, err := os.Open(filepath.Join(directFixtures, "SHA256SUMS"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	out := map[string]string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if fs := strings.Fields(sc.Text()); len(fs) == 3 {
			out[fs[2]] = fs[0]
		}
	}
	return out
}

func checkDirectTree(t *testing.T, root string, files []string) {
	t.Helper()
	want := directSums(t)
	if len(files) != len(want) {
		t.Errorf("got %d files %v, want %d", len(files), files, len(want))
	}
	for name, sum := range want {
		b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(name))) //nolint:gosec // test paths
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		h := sha256.Sum256(b)
		if hex.EncodeToString(h[:]) != sum {
			t.Errorf("%s differs from the source", name)
		}
	}
}

// deliverDirect "downloads" a volume of the direct fixtures into dir and
// reports it complete.
func deliverDirect(t *testing.T, m *Manager, jobID, dir, vol string, mangle func([]byte) []byte) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(directFixtures, vol)) //nolint:gosec // fixed fixture names
	if err != nil {
		t.Fatal(err)
	}
	if mangle != nil {
		b = mangle(b)
	}
	p := filepath.Join(dir, vol)
	if err := os.WriteFile(p, b, 0o600); err != nil { //nolint:gosec // test temp dir
		t.Fatal(err)
	}
	m.FileComplete(jobID, vol, p)
}

// downloadOrder is the order the engine downloads a set in: the volume with the
// index first, then the rest.
func downloadOrder(volumes []string) []string {
	return append([]string{volumes[len(volumes)-1]}, volumes[:len(volumes)-1]...)
}

// TestDirectUnpackArchives feeds a 7z and ZIP sets volume by volume in the
// order the engine downloads them (last volume first) with delays, and
// requires output before the last volume is complete, a result identical to
// the source and the files inside the job's staging directory. Fails if the
// manager does not take 7z or ZIP sets, starts the worker only after the
// download, answers a volume request with the wrong path, or reports the job
// unpacked while a volume is still missing.
func TestDirectUnpackArchives(t *testing.T) {
	for _, set := range archiveSets {
		t.Run(set.name, func(t *testing.T) {
			m := newManager(t)
			dir := t.TempDir()
			jobID := "a-" + set.name
			m.StartJob(jobID, set.volumes, set.password)
			order := downloadOrder(set.volumes)
			for _, v := range order[:3] { // the index volume, the first and the second
				deliverDirect(t, m, jobID, dir, v, nil)
				time.Sleep(50 * time.Millisecond)
			}
			waitFor(t, "output before the last volume completed", func() bool { return stagedFiles(dir) > 0 })
			if _, ok := m.DirectUnpacked(jobID); ok {
				t.Fatal("DirectUnpacked reported success while the download is still running")
			}
			if got := m.Finished(jobID); len(got) != 0 {
				t.Fatalf("Finished lists %v for a set that is still extracting", got)
			}
			deliverDirect(t, m, jobID, dir, order[3], nil)
			m.JobDone(jobID)
			files, ok := m.DirectUnpacked(jobID)
			if !ok {
				t.Fatal("job was not direct-unpacked")
			}
			checkDirectTree(t, filepath.Join(dir, StagingName), files)
			for _, f := range files {
				if !filepath.IsAbs(f) || !strings.HasPrefix(f, filepath.Join(dir, StagingName)) {
					t.Errorf("file %q is not inside the staging dir", f)
				}
			}
			if len(m.Finished(jobID)) != len(files) {
				t.Errorf("Finished lists %d files, want %d", len(m.Finished(jobID)), len(files))
			}
		})
	}
}

// TestDirectUnpackArchivesDamagedMiddleVolume: a middle volume arrives damaged.
// Direct unpack stops, removes everything it extracted, reports the job as not
// unpacked, and the normal extraction from the repaired set gives the source
// tree. Fails if a damaged volume leaves output behind, is called unpacked, or
// damages the volumes.
func TestDirectUnpackArchivesDamagedMiddleVolume(t *testing.T) {
	for _, set := range archiveSets {
		t.Run(set.name, func(t *testing.T) {
			m := newManager(t)
			dir := t.TempDir()
			jobID := "d-" + set.name
			m.StartJob(jobID, set.volumes, set.password)
			for _, v := range downloadOrder(set.volumes) {
				var mangle func([]byte) []byte
				if v == set.volumes[2] {
					mangle = func(b []byte) []byte {
						b = slices.Clone(b)
						for i := 100; i < len(b)-100; i += 3 {
							b[i] ^= 0xA5
						}
						return b
					}
				}
				deliverDirect(t, m, jobID, dir, v, mangle)
			}
			m.JobDone(jobID)
			if files, ok := m.DirectUnpacked(jobID); ok {
				t.Fatalf("a damaged set was reported unpacked: %v", files)
			}
			if n := stagedFiles(dir); n != 0 {
				t.Fatalf("%d partial files left in staging", n)
			}
			// PAR2 repair puts the good bytes back; the normal stage extracts.
			for _, v := range set.volumes {
				b, err := os.ReadFile(filepath.Join(directFixtures, v)) //nolint:gosec // fixed fixture names
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, v), b, 0o600); err != nil { //nolint:gosec // test temp dir
					t.Fatal(err)
				}
			}
			out := t.TempDir()
			res, err := extractNormal(t, filepath.Join(dir, set.volumes[0]), out, set.password)
			if err != nil {
				t.Fatalf("extraction after repair: %v", err)
			}
			checkDirectTree(t, out, res)
		})
	}
}

// TestDirectUnpackArchivesCancelAndRestart: a cancel while the worker waits
// for a volume leaves no staging; a restart (a new manager that is told the
// files again, as the engine replays a job's finished files) unpacks the set
// from scratch to the same result. Fails if a half-done direct unpack leaves
// files behind or the restarted one trips over them.
func TestDirectUnpackArchivesCancelAndRestart(t *testing.T) {
	for _, set := range archiveSets {
		t.Run(set.name, func(t *testing.T) {
			dir := t.TempDir()
			jobID := "r-" + set.name
			order := downloadOrder(set.volumes)

			m := newManager(t)
			m.StartJob(jobID, set.volumes, set.password)
			for _, v := range order[:3] {
				deliverDirect(t, m, jobID, dir, v, nil)
			}
			waitFor(t, "output", func() bool { return stagedFiles(dir) > 0 })
			m.Stop() // the process goes down in the middle of it
			if n := stagedFiles(dir); n != 0 {
				t.Fatalf("%d files left in staging after the stop", n)
			}

			// A crash can leave staging behind (a kill gives no cleanup): it is
			// there when the next run starts.
			if err := os.MkdirAll(filepath.Join(dir, StagingName, "stale"), 0o750); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, StagingName, "stale", "x"), []byte("x"), 0o600); err != nil {
				t.Fatal(err)
			}
			m2 := newManager(t)
			m2.StartJob(jobID, set.volumes, set.password)
			for _, v := range order { // the volumes finished before the restart are on disk, the rest arrive now
				if _, err := os.Stat(filepath.Join(dir, v)); err != nil {
					deliverDirect(t, m2, jobID, dir, v, nil)
					continue
				}
				m2.FileComplete(jobID, v, filepath.Join(dir, v)) // the engine replays what a checkpoint says is done
			}
			m2.JobDone(jobID)
			files, ok := m2.DirectUnpacked(jobID)
			if !ok {
				t.Fatal("the restarted job was not direct-unpacked")
			}
			checkDirectTree(t, filepath.Join(dir, StagingName), files)
			if _, err := os.Stat(filepath.Join(dir, StagingName, "stale")); err == nil {
				t.Error("staging of the interrupted run was kept")
			}
		})
	}
}

// TestDirectUnpackArchivesCancelMidExtraction: Cancel while the worker waits for
// the last volume ends the worker before it returns (no process is left), and
// removes what was extracted. Fails if Cancel returns with the worker alive or
// leaves files in staging.
func TestDirectUnpackArchivesCancelMidExtraction(t *testing.T) {
	for _, set := range archiveSets {
		t.Run(set.name, func(t *testing.T) {
			m := newManager(t)
			dir := t.TempDir()
			jobID := "c-" + set.name
			m.StartJob(jobID, set.volumes, set.password)
			for _, v := range downloadOrder(set.volumes)[:3] {
				deliverDirect(t, m, jobID, dir, v, nil)
			}
			waitFor(t, "output", func() bool { return stagedFiles(dir) > 0 })
			if n := m.o.Supervisor.LiveCount(); n != 1 {
				t.Fatalf("%d workers before the cancel, want 1", n)
			}
			m.Cancel(jobID)
			if n := m.o.Supervisor.LiveCount(); n != 0 {
				t.Fatalf("%d workers left after Cancel returned", n)
			}
			if n := stagedFiles(dir); n != 0 {
				t.Fatalf("%d files left in staging", n)
			}
			if _, err := os.Stat(filepath.Join(dir, LinksName)); err == nil {
				t.Fatal("the links directory was left")
			}
		})
	}
}

// TestDirectUnpackArchivesSettingOff: with Archives off a job's 7z and ZIP
// files are not unpacked early, and a RAR set next to them is left to the
// normal stage with them.
func TestDirectUnpackArchivesSettingOff(t *testing.T) {
	m := newManager(t)
	m.o.Archives = func() bool { return false }
	set := archiveSets[0]
	dir := t.TempDir()
	m.StartJob("off", set.volumes, "")
	for _, v := range downloadOrder(set.volumes) {
		deliverDirect(t, m, "off", dir, v, nil)
	}
	m.JobDone("off")
	if _, ok := m.DirectUnpacked("off"); ok {
		t.Fatal("a 7z set was unpacked early with the setting off")
	}
	if n := stagedFiles(dir); n != 0 {
		t.Fatalf("%d files extracted with the setting off", n)
	}
}

// TestDirectUnpackSingleFileArchives: several single-file archives in one job
// are extracted when each completes, even with more of them than workers, and
// the job is reported unpacked. Fails if a surplus archive makes the whole job
// fall back (it waits for a slot instead).
func TestDirectUnpackSingleFileArchives(t *testing.T) {
	m := newManager(t)
	dir := t.TempDir()
	names := []string{"s1.zip", "s2.zip", "s3.zip", "s4.zip"}
	m.StartJob("single", names, "")
	src := filepath.Join("..", "..", "testdata", "archives", "zip-stored.zip")
	b, err := os.ReadFile(src) //nolint:gosec // fixed fixture name
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range names {
		p := filepath.Join(dir, n)
		if err := os.WriteFile(p, b, 0o600); err != nil { //nolint:gosec // test temp dir
			t.Fatal(err)
		}
		m.FileComplete("single", n, p)
	}
	m.JobDone("single")
	done := make(chan []string, 1)
	go func() { files, _ := m.DirectUnpacked("single"); done <- files }()
	select {
	case files := <-done:
		if len(files) == 0 {
			t.Fatal("the job was not reported unpacked")
		}
	case <-time.After(30 * time.Second):
		t.Fatal("direct unpack of single-file archives did not finish")
	}
}

// extractNormal runs the normal extraction the extract stage would run.
func extractNormal(t *testing.T, first, dest, password string) ([]string, error) {
	t.Helper()
	res, err := archive.Extract(context.Background(), first, archive.Options{Dest: dest, Password: password})
	return res.Files, err
}

// TestOutcomeCarriesTheSyncedStamps fails if the manager's mirror of the extract
// worker's outcome stops reading the stamps of the files the worker fsynced
// (stages.ExtractOutcome.Synced), which makes publish fsync them again.
func TestOutcomeCarriesTheSyncedStamps(t *testing.T) {
	var out extractOutcome
	wire := `{"files":["a/b.bin"],"bytes":3,"synced":[{"path":"a/b.bin","stamp":{"dev":7,"ino":9,"size":3,"mtime":5,"mode":33188,"uid":1,"gid":2}}]}`
	if err := json.Unmarshal([]byte(wire), &out); err != nil {
		t.Fatal(err)
	}
	if len(out.Synced) != 1 || out.Synced[0].Path != "a/b.bin" || out.Synced[0].Stamp.Ino != 9 || out.Synced[0].Stamp.Size != 3 || out.Synced[0].Stamp.MTime != 5 {
		t.Fatalf("decoded %+v", out.Synced)
	}
}
