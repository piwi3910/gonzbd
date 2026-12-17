package crossarch

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/nntptest"
)

// archivesDir holds the RAR fixtures, relative to this package.
const archivesDir = "../../testdata/archives"

// TestCrossArchCore (GONZBD-94.1) runs the core download and crash-recovery
// paths against the BUILT IMAGE, on whatever architecture the image was
// built for: the image is started read-only as its default non-root user,
// and everything is driven over its HTTP API.
//
// Fails if: the image does not match the expected architecture, a PAR2
// repair or RAR extraction worker misbehaves on this architecture (cgo,
// SIMD kernels, the supervised subprocesses), published output differs from
// what was posted, a SIGKILLed container does not resume from its
// checkpoints (it re-downloads everything) or falsely completes, or a
// completed job is duplicated.
func TestCrossArchCore(t *testing.T) {
	image := imageRef(t)

	arch := imageArch(t, image)
	t.Logf("image %s: platform %s (test host %s/%s)", image, arch, runtime.GOOS, runtime.GOARCH)
	if want := os.Getenv("GONZBD_CROSSARCH_ARCH"); want != "" && arch != "linux/"+want {
		t.Fatalf("image platform %s, want linux/%s", arch, want)
	}
	if user := mustDocker(t, "image", "inspect", "--format", "{{.Config.User}}", image); user != "65532:65532" {
		t.Fatalf("image user %q, want the non-root 65532:65532", user)
	}

	t.Run("download-par2-rar", func(t *testing.T) { testPar2Rar(t, image) })
	t.Run("crash-recovery", func(t *testing.T) { testCrashRecovery(t, image) })
}

// startFixtures runs a fixtures news server holding rel and relays it on all
// interfaces so the container can reach it. It returns the server and the
// relay's port.
func startFixtures(t *testing.T, rel nntptest.Release, o nntptest.Options) (*nntptest.Server, int) {
	t.Helper()
	o.Articles, o.Username, o.Password = rel.Articles, "u", "p"
	news := nntptest.NewServer(t, o)
	return news, forward(t, news.Addr())
}

// bootstrap starts a fresh container, creates the admin account and adds the
// fixtures server.
func bootstrap(t *testing.T, image string, v volumes, port, maxConns int) (*container, *api) {
	t.Helper()
	c := run(t, image, v)
	a := newAPI(t, c.base)
	a.waitReady(c)
	if got := mustDocker(t, "inspect", "-f", "{{.HostConfig.ReadonlyRootfs}}", c.id); got != "true" {
		t.Fatalf("rootfs not read-only: %s", got)
	}
	a.setup()
	a.addServer(port, maxConns)
	return c, a
}

// testPar2Rar downloads a multi-volume RAR5 release protected by PAR2 with a
// damaged RAR volume, so the repair worker rebuilds it and the extract
// worker unpacks it, and checks the published files against the fixtures.
func testPar2Rar(t *testing.T, image string) {
	files := map[string][]byte{}
	for _, n := range []string{"rar5-multivolume.part1.rar", "rar5-multivolume.part2.rar", "rar5-multivolume.part3.rar"} {
		b, err := os.ReadFile(filepath.Join(archivesDir, n)) //nolint:gosec // fixed fixture names
		if err != nil {
			t.Fatal(err)
		}
		files[n] = b
	}
	var spec nntptest.ReleaseSpec
	spec.Name, spec.ArticleSize = "Cross.Arch.Par2.Rar", 2048
	for _, n := range []string{"rar5-multivolume.part1.rar", "rar5-multivolume.part2.rar", "rar5-multivolume.part3.rar"} {
		spec.Files = append(spec.Files, nntptest.FileSpec{Name: n, Data: files[n]})
	}
	rel, err := nntptest.ReleaseWithPar2(94, spec, nntptest.Par2Options{RecoveryPercent: 50, SliceSize: 2048, Volumes: 2})
	if err != nil {
		t.Fatal(err)
	}
	missing := nntptest.DropArticles(rel, "rar5-multivolume.part2.rar", 2)

	news, port := startFixtures(t, rel, nntptest.Options{Missing: missing})
	c, a := bootstrap(t, image, newVolumes(t, "core"), port, 4)

	start := time.Now()
	id := a.submit(spec.Name, rel.NZB)
	if js := a.waitTerminal(id, 3*time.Minute); js.State != "completed" {
		t.Fatalf("job %s: %s", js.State, js.Explanation)
	}
	t.Logf("PAR2 + RAR job completed in %s (%d articles, %d dropped)", time.Since(start).Round(time.Millisecond), len(rel.Articles), len(missing))

	out := publishedDir(t, c)
	want := fixtureSums(t)
	n := 0
	err = filepath.WalkDir(out, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		relPath, _ := filepath.Rel(out, p)
		relPath = filepath.ToSlash(relPath)
		if strings.HasSuffix(relPath, ".rar") || strings.HasSuffix(relPath, ".par2") {
			t.Errorf("%s was published; archives and PAR2 files are cleaned up by default", relPath)
			return nil
		}
		b, err := os.ReadFile(p) //nolint:gosec // host temp dir
		if err != nil {
			return err
		}
		if sum, ok := want[relPath]; !ok || sum != sha256Hex(b) {
			t.Errorf("%s: unexpected file or checksum differs from the archive fixture", relPath)
		}
		n++
		return nil
	})
	if err != nil || n == 0 {
		t.Fatalf("walk output: %v, %d files", err, n)
	}
	if len(want) != n {
		t.Errorf("published %d files, fixture holds %d", n, len(want))
	}
	// Repair must have been needed and fetched recovery data.
	fetched := 0
	for name, ids := range rel.IDs {
		if !strings.Contains(name, ".par2") {
			continue
		}
		for _, mid := range ids {
			if news.Stats().BodyRequests[mid] > 0 {
				fetched++
			}
		}
	}
	if fetched == 0 {
		t.Error("no PAR2 article was requested although a data article was missing")
	}
}

// testCrashRecovery starts a slow download, SIGKILLs the container
// mid-download and restarts it on the same volumes.
func testCrashRecovery(t *testing.T, image string) {
	rel := nntptest.GenerateRelease(95, nntptest.ReleaseSpec{
		Name:        "Cross.Arch.Crash",
		Files:       []nntptest.FileSpec{{Name: "a.bin", Size: 7_000_000}, {Name: "b.bin", Size: 5_000_000}},
		ArticleSize: 100_000,
	})
	total := len(rel.Articles)
	// 2 connections at 200 KB/s: the 12 MB release takes about 30 s, long
	// enough to be killed after the checkpoint interval and still be
	// well short of done. A checkpoint records only segments older than the
	// 5 s fsync lag, so the kill waits for 16 s of progress.
	news, port := startFixtures(t, rel, nntptest.Options{BytesPerSec: 200_000})
	vols := newVolumes(t, "crash")
	c1, a1 := bootstrap(t, image, vols, port, 2)

	id := a1.submit("Cross.Arch.Crash", rel.NZB)
	first := time.Time{}
	deadline := time.Now().Add(90 * time.Second)
	for {
		if time.Now().After(deadline) {
			t.Fatalf("download did not progress: %d of %d articles requested", bodyRequests(news), total)
		}
		if n := bodyRequests(news); n > 0 && first.IsZero() {
			first = time.Now()
		}
		if !first.IsZero() && time.Since(first) >= 16*time.Second {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	c1.kill()
	time.Sleep(time.Second) // let the relay drop the dead container's connections
	atKill := bodyRequests(news)
	if atKill < total/10 || atKill >= total*9/10 {
		t.Fatalf("killed with %d of %d articles requested; the kill must land mid-download", atKill, total)
	}

	// No false completion: nothing published, from the dead container's volumes.
	if ents := listDir(t, c1, "/downloads/complete"); len(ents) != 0 {
		t.Fatalf("complete dir holds %v after a mid-download kill", ents)
	}

	c2 := run(t, image, vols)
	a2 := newAPI(t, c2.base)
	a2.waitReady(c2)
	a2.login()
	t.Logf("killed at %d/%d articles requested; restarted, resuming", atKill, total)
	resumeStart := time.Now()
	if js := a2.waitTerminal(id, 4*time.Minute); js.State != "completed" {
		t.Fatalf("resumed job %s: %s", js.State, js.Explanation)
	}
	after := bodyRequests(news) - atKill
	t.Logf("resumed job completed in %s with %d BODY requests (a full re-download is %d)", time.Since(resumeStart).Round(time.Millisecond), after, total)
	if after >= total*9/10 {
		t.Errorf("restart issued %d BODY requests, a full re-download is %d: progress was not resumed from the checkpoints", after, total)
	}

	// Exactly one job, completed once, queue drained.
	if h := a2.list("/api/v1/history"); h.Total != 1 || len(h.Jobs) != 1 || h.Jobs[0].ID != id || h.Jobs[0].State != "completed" {
		t.Errorf("history = %+v, want exactly job %s completed", h, id)
	}
	if q := a2.list("/api/v1/queue"); q.Total != 0 {
		t.Errorf("queue holds %d jobs after completion", q.Total)
	}

	out := publishedDir(t, c2)
	for _, f := range rel.Files {
		got, err := os.ReadFile(filepath.Join(out, f.Name)) //nolint:gosec // host temp dir
		if err != nil || !bytes.Equal(got, f.Data) {
			t.Fatalf("%s differs from the posted data after crash recovery (%v)", f.Name, err)
		}
	}
	if ents := listDir(t, c2, "/downloads/incomplete"); len(ents) != 0 {
		t.Errorf("incomplete dir still holds %v after publish", ents)
	}
}

func bodyRequests(s *nntptest.Server) int {
	n := 0
	for _, c := range s.Stats().BodyRequests {
		n += c
	}
	return n
}

// listDir lists a directory of the container's volumes ("absent" is empty).
func listDir(t *testing.T, c *container, path string) []string {
	t.Helper()
	dst := t.TempDir()
	if out, err := docker(t, "cp", c.id+":"+path+"/.", dst); err != nil {
		if strings.Contains(out, "Could not find the file") || strings.Contains(out, "No such") {
			return nil
		}
		t.Fatalf("docker cp %s: %v\n%s", path, err, out)
	}
	ents, err := os.ReadDir(dst)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range ents {
		names = append(names, e.Name())
	}
	return names
}

// publishedDir copies out the complete volume and returns the one job
// directory in it.
func publishedDir(t *testing.T, c *container) string {
	t.Helper()
	root := c.copyOut("/downloads/complete")
	ents, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(ents) != 1 {
		t.Fatalf("complete dir has %d entries, want 1: %s", len(ents), fmt.Sprint(ents))
	}
	return filepath.Join(root, ents[0].Name())
}
