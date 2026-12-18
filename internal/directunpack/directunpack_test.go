package directunpack

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/archive"
	_ "github.com/piwi3910/gonzbd/internal/stages" // registers the extract worker handler
	"github.com/piwi3910/gonzbd/internal/worker"
)

const fixtures = "../../testdata/archives"

var volumes = []string{"rar5-multivolume.part1.rar", "rar5-multivolume.part2.rar", "rar5-multivolume.part3.rar"}

// TestMain lets the test binary act as the gonzbd binary when the supervisor
// re-executes it, so direct unpack runs against real worker subprocesses.
func TestMain(m *testing.M) {
	if os.Getenv("GONZBD_TEST_AS_GONZBD") == "1" {
		ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM)
		code := worker.Serve(ctx, os.Args[1], os.Stdin, os.Stdout)
		stop()
		os.Exit(code)
	}
	os.Exit(m.Run())
}

func newManager(t *testing.T) *Manager {
	t.Helper()
	sup := worker.NewSupervisor(worker.Options{Exe: os.Args[0], Env: []string{"GONZBD_TEST_AS_GONZBD=1"}})
	return New(Options{Supervisor: sup, IncompleteDir: t.TempDir(), Enabled: true})
}

func sums(t *testing.T) map[string]string {
	t.Helper()
	f, err := os.Open(filepath.Join(fixtures, "SHA256SUMS"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	out := map[string]string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fs := strings.Fields(sc.Text())
		if len(fs) >= 3 {
			out[strings.Join(fs[2:], " ")] = fs[0]
		}
	}
	return out
}

func checkTree(t *testing.T, root string, files []string) {
	t.Helper()
	want := sums(t)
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

// deliver "downloads" volume i into dir: it writes the bytes (optionally
// replaced by corrupted ones) and reports the file complete.
func deliver(t *testing.T, m *Manager, job, dir, vol string, mangle func([]byte) []byte) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(fixtures, vol)) //nolint:gosec // fixed fixture names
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
	m.FileComplete(job, vol, p)
	return p
}

func stagedFiles(dir string) int {
	n := 0
	_ = filepath.WalkDir(filepath.Join(dir, StagingName), func(_ string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			n++
		}
		return nil
	})
	return n
}

func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// TestDirectUnpack feeds a multi-volume RAR5 set volume by volume with delays
// and requires that extraction produced output before the last volume was
// completed and that the result is byte-identical to the source.
// Fails if: the manager waits for JobDone/the last volume before starting the
// worker, answers volume requests with the wrong path, or does not run the
// worker in direct mode.
func TestDirectUnpack(t *testing.T) {
	m := newManager(t)
	dir := t.TempDir()
	m.StartJob("j1", volumes, "")

	deliver(t, m, "j1", dir, volumes[0], nil)
	time.Sleep(300 * time.Millisecond) // the worker blocks on volume 2
	deliver(t, m, "j1", dir, volumes[1], nil)
	// The last volume has not been "downloaded": output must appear anyway.
	waitFor(t, "output before the last volume completed", func() bool { return stagedFiles(dir) > 0 })
	if _, ok := m.DirectUnpacked("j1"); ok {
		t.Fatal("DirectUnpacked reported success while the download is still running")
	}

	deliver(t, m, "j1", dir, volumes[2], nil)
	m.JobDone("j1")
	files, ok := m.DirectUnpacked("j1")
	if !ok {
		t.Fatal("job was not direct-unpacked")
	}
	checkTree(t, filepath.Join(dir, StagingName), files)
	for _, f := range files {
		if !filepath.IsAbs(f) || !strings.HasPrefix(f, filepath.Join(dir, StagingName)) {
			t.Errorf("file %q is not inside the staging dir", f)
		}
	}
}

// TestDirectUnpackDamagedVolume: a volume is corrupted while "downloading".
// Direct unpack must stop, remove its partial output and report not done; after
// the volume is replaced by the good bytes (repair) the normal extraction
// works and matches the source.
// Fails if: a corrupt volume leaves partial output in staging, DirectUnpacked
// still claims success, or the failure damages the volume files so the later
// normal extraction cannot succeed.
func TestDirectUnpackDamagedVolume(t *testing.T) {
	t.Run("corrupt data", func(t *testing.T) {
		m := newManager(t)
		dir := t.TempDir()
		m.StartJob("j2", volumes, "")
		deliver(t, m, "j2", dir, volumes[0], nil)
		deliver(t, m, "j2", dir, volumes[1], func(b []byte) []byte {
			b = append([]byte(nil), b...)
			for i := 200; i < len(b)-200; i += 7 {
				b[i] ^= 0xA5
			}
			return b
		})
		deliver(t, m, "j2", dir, volumes[2], nil)
		m.JobDone("j2")
		if files, ok := m.DirectUnpacked("j2"); ok {
			t.Fatalf("damaged set reported as unpacked: %v", files)
		}
		if n := stagedFiles(dir); n != 0 {
			t.Fatalf("%d partial files left in staging", n)
		}
		repairAndExtract(t, dir)
	})
	t.Run("reported damaged", func(t *testing.T) {
		m := newManager(t)
		dir := t.TempDir()
		m.StartJob("j3", volumes, "")
		deliver(t, m, "j3", dir, volumes[0], nil)
		deliver(t, m, "j3", dir, volumes[1], nil)
		waitFor(t, "output", func() bool { return stagedFiles(dir) > 0 })
		m.VolumeDamaged("j3", volumes[1])
		if n := stagedFiles(dir); n != 0 {
			t.Fatalf("%d partial files left in staging", n)
		}
		deliver(t, m, "j3", dir, volumes[2], nil) // must not restart
		m.JobDone("j3")
		if _, ok := m.DirectUnpacked("j3"); ok {
			t.Fatal("job reported unpacked after a volume was reported damaged")
		}
		repairAndExtract(t, dir)
	})
}

// repairAndExtract simulates repair (all volumes replaced by the good bytes)
// and runs the normal extraction.
func repairAndExtract(t *testing.T, dir string) {
	t.Helper()
	for _, v := range volumes {
		b, err := os.ReadFile(filepath.Join(fixtures, v)) //nolint:gosec // fixed fixture names
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, v), b, 0o600); err != nil { //nolint:gosec // test temp dir
			t.Fatal(err)
		}
	}
	out := t.TempDir()
	res, err := archive.Extract(context.Background(), filepath.Join(dir, volumes[0]), archive.Options{Dest: out})
	if err != nil {
		t.Fatalf("extraction after repair: %v", err)
	}
	checkTree(t, out, res.Files)
}

// TestDirectUnpackMissingVolume: the download ends without one volume. The
// blocked worker is released with an error, nothing is left in staging and the
// job is not reported unpacked; Cancel also stops a waiting worker.
// Fails if: JobDone does not unblock pending volume requests (the worker would
// hang), or partial output is kept.
func TestDirectUnpackMissingVolume(t *testing.T) {
	t.Run("job done without volume", func(t *testing.T) {
		m := newManager(t)
		dir := t.TempDir()
		m.StartJob("j4", volumes, "")
		deliver(t, m, "j4", dir, volumes[0], nil)
		deliver(t, m, "j4", dir, volumes[1], nil)
		time.Sleep(200 * time.Millisecond)
		m.JobDone("j4")
		done := make(chan bool, 1)
		go func() { _, ok := m.DirectUnpacked("j4"); done <- ok }()
		select {
		case ok := <-done:
			if ok {
				t.Fatal("reported unpacked without the last volume")
			}
		case <-time.After(20 * time.Second):
			t.Fatal("worker was not released by JobDone")
		}
		if n := stagedFiles(dir); n != 0 {
			t.Fatalf("%d partial files left", n)
		}
	})
	t.Run("cancel", func(t *testing.T) {
		m := newManager(t)
		dir := t.TempDir()
		m.StartJob("j5", volumes, "")
		deliver(t, m, "j5", dir, volumes[0], nil)
		time.Sleep(200 * time.Millisecond)
		m.Cancel("j5")
		if n := stagedFiles(dir); n != 0 {
			t.Fatalf("%d files left after cancel", n)
		}
		if _, ok := m.DirectUnpacked("j5"); ok {
			t.Fatal("cancelled job reported unpacked")
		}
	})
}

func TestFirstVolumes(t *testing.T) {
	firsts, other := firstVolumes([]string{"a.part01.rar", "a.part02.rar", "b.rar", "b.r00", "b.r01", "c.rar", "x.mkv"}, nil)
	if len(firsts) != 2 || firsts[0] != "a.part01.rar" || firsts[1] != "b.rar" {
		t.Fatalf("firsts=%v", firsts)
	}
	if !other { // c.rar is a single archive direct unpack does not own
		t.Fatal("other archives not detected")
	}
	if _, other := firstVolumes([]string{"a.part1.rar", "a.part2.rar", "a.par2"}, nil); other {
		t.Fatal("false positive for other archives")
	}
}

// obfuscatedNames are random-looking names on disk for the volumes.
var obfuscatedNames = []string{"4b0e9a7c15d84e3fa21c5d7708f3b6a1", "c9d1f03a7be24d6e8a5f0c12b3e7d490", "0aa7e3b95c1d4f28b6e0d4c93f1a8725"}

// TestDirectUnpackObfuscated: the volumes are posted under random names and
// only the PAR2 set knows the real ones. Once the set names the files, the
// volumes are unpacked as they finish (output appears before the last one),
// the result matches the source, the links that give the worker the real names
// are gone afterwards, and the files on disk keep their names.
// Fails if: an obfuscated set is only unpacked after the download, a volume is
// requested under a name the worker cannot find, links stay in the job
// directory, or a job whose files the set does not account for is reported
// unpacked.
func TestDirectUnpackObfuscated(t *testing.T) {
	deliverAs := func(t *testing.T, m *Manager, job, dir string, i int) {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(fixtures, volumes[i])) //nolint:gosec // fixed fixture names
		if err != nil {
			t.Fatal(err)
		}
		p := filepath.Join(dir, obfuscatedNames[i])
		if err := os.WriteFile(p, b, 0o600); err != nil { //nolint:gosec // test temp dir
			t.Fatal(err)
		}
		m.FileComplete(job, volumes[i], p) // the engine reports the set's name for the file
	}
	t.Run("covered", func(t *testing.T) {
		m := newManager(t)
		dir := t.TempDir()
		m.StartJob("o1", obfuscatedNames, "") // the NZB's own names show no archive
		if _, ok := m.DirectUnpacked("o1"); ok {
			t.Fatal("a job nothing is known about was reported unpacked")
		}
		m.Names("o1", volumes)
		deliverAs(t, m, "o1", dir, 0)
		time.Sleep(300 * time.Millisecond)
		deliverAs(t, m, "o1", dir, 1)
		waitFor(t, "output before the last volume completed", func() bool { return stagedFiles(dir) > 0 })
		deliverAs(t, m, "o1", dir, 2)
		m.Covered("o1", true)
		m.JobDone("o1")
		files, ok := m.DirectUnpacked("o1")
		if !ok {
			t.Fatal("obfuscated job was not direct-unpacked")
		}
		checkTree(t, filepath.Join(dir, StagingName), files)
		if _, err := os.Stat(filepath.Join(dir, LinksName)); !os.IsNotExist(err) {
			t.Fatalf("links directory still there: %v", err)
		}
		for _, n := range obfuscatedNames {
			if _, err := os.Stat(filepath.Join(dir, n)); err != nil {
				t.Fatalf("volume %s lost its name on disk: %v", n, err)
			}
		}
	})
	t.Run("not covered", func(t *testing.T) {
		m := newManager(t)
		dir := t.TempDir()
		m.StartJob("o2", obfuscatedNames, "")
		m.Names("o2", volumes)
		for i := range volumes {
			deliverAs(t, m, "o2", dir, i)
		}
		m.Covered("o2", false) // a file the set does not know may be an archive
		m.JobDone("o2")
		if files, ok := m.DirectUnpacked("o2"); ok {
			t.Fatalf("an uncovered job was reported unpacked: %v", files)
		}
	})
	t.Run("a download with the links directory's name", func(t *testing.T) {
		m := newManager(t)
		dir := t.TempDir()
		mine := filepath.Join(dir, LinksName)
		if err := os.Mkdir(mine, 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(mine, "keep.txt"), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		m.StartJob("o4", obfuscatedNames, "")
		m.Names("o4", volumes)
		for i := range volumes {
			deliverAs(t, m, "o4", dir, i)
		}
		m.Covered("o4", true)
		m.JobDone("o4")
		m.DirectUnpacked("o4")
		m.Release("o4")
		if _, err := os.Stat(filepath.Join(mine, "keep.txt")); err != nil {
			t.Fatalf("a folder this code did not make was removed or written into: %v", err)
		}
		if ents, _ := os.ReadDir(mine); len(ents) != 1 {
			t.Fatalf("links were put into a folder this code did not make: %v", ents)
		}
	})
	t.Run("names without a start", func(t *testing.T) {
		m := newManager(t)
		m.Names("o3", volumes) // never started: nothing to do, nothing remembered
		m.Covered("o3", true)
		if _, ok := m.DirectUnpacked("o3"); ok {
			t.Fatal("reported unpacked")
		}
	})
}
