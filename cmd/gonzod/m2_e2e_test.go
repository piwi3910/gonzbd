package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/cookiejar"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/nntptest"
	"github.com/piwi3910/gonzo/internal/worker"
)

// serveWith starts serve with a news server holding rel (minus missing) and
// returns an authenticated API client.
func serveWith(t *testing.T, rel nntptest.Release, missing map[string]bool, extraEnv ...string) (*running, *client, *nntptest.Server) {
	t.Helper()
	workerOptionsHook = func(o *worker.Options) {
		o.Exe, o.Env = os.Args[0], []string{"GONZO_TEST_AS_GONZO=1"}
	}
	t.Cleanup(func() { workerOptionsHook = nil })
	news := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, Missing: missing, Username: "u", Password: "p"})
	r, c := serveOn(t, news, extraEnv...)
	return r, c, news
}

// serveOn starts serve with the given news server as its only server and
// returns an authenticated API client.
func serveOn(t *testing.T, news *nntptest.Server, extraEnv ...string) (*running, *client) {
	t.Helper()
	host, portStr, _ := net.SplitHostPort(news.Addr())
	port, _ := strconv.Atoi(portStr)
	r := startServe(t, extraEnv...)
	if !pollUntil(10*time.Second, func() bool { return probe(r.addr, "ready") == http.StatusOK }) {
		t.Fatalf("timed out waiting for ready\nlogs:\n%s", r.logs)
	}
	jar, _ := cookiejar.New(nil)
	c := &client{t: t, base: "http://" + r.addr, hc: &http.Client{Jar: jar, Timeout: 10 * time.Second}}
	if code := c.json("POST", "/api/v1/auth/setup", map[string]string{"username": "admin", "password": "correct horse"}, nil); code >= 300 {
		t.Fatalf("setup = %d", code)
	}
	var sess struct {
		CSRFToken string `json:"csrfToken"`
	}
	c.do("GET", "/api/v1/auth/session", "", nil, &sess)
	c.csrf = sess.CSRFToken
	body := map[string]any{"name": "test", "host": host, "port": port, "username": "u", "password": "p",
		"max_conns": 4, "pipeline_depth": 2, "enabled": true, "role": "primary"}
	if code := c.json("POST", "/api/v1/servers", body, nil); code != http.StatusCreated && code != http.StatusOK {
		t.Fatalf("create server = %d", code)
	}
	return r, c
}

func submitNZB(c *client, name string, nzb []byte) string {
	c.t.Helper()
	var mp bytes.Buffer
	w := multipart.NewWriter(&mp)
	fw, _ := w.CreateFormFile("nzb", name+".nzb")
	_, _ = fw.Write(nzb)
	_ = w.Close()
	var sub struct {
		IDs []string `json:"ids"`
	}
	if code := c.do("POST", "/api/v1/jobs", w.FormDataContentType(), &mp, &sub); code != http.StatusCreated || len(sub.IDs) != 1 {
		c.t.Fatalf("submit = %d %v", code, sub.IDs)
	}
	return sub.IDs[0]
}

func waitTerminal(t *testing.T, c *client, id string) (state, why string) {
	t.Helper()
	waitFor(t, "job finished", 90*time.Second, func() bool {
		var d struct {
			Job struct {
				State       string `json:"state"`
				Explanation string `json:"explanation"`
			} `json:"job"`
		}
		c.do("GET", "/api/v1/jobs/"+id, "", nil, &d)
		state, why = d.Job.State, d.Job.Explanation
		return state == "completed" || state == "failed"
	})
	return state, why
}

func outputDir(t *testing.T, r *running) string {
	t.Helper()
	ents, _ := os.ReadDir(filepath.Join(r.dir, "complete"))
	if len(ents) != 1 {
		t.Fatalf("complete dir has %d entries, want 1", len(ents))
	}
	return filepath.Join(r.dir, "complete", ents[0].Name())
}

// TestServeRepairsDamagedPar2Job (GONZBD-46.1, M2 end to end): a release with
// missing data articles is downloaded through serve, verified inline, only
// the recovery volumes it needs are fetched, the repair worker rebuilds the
// data and the published output is byte-identical without PAR2 files.
// Fails if: the engine fails the job for missing articles despite PAR2, the
// engine → pipeline hand-off or par2state wiring breaks, every recovery
// volume is downloaded, or repair output differs.
func TestServeRepairsDamagedPar2Job(t *testing.T) {
	rel, err := nntptest.ReleaseWithPar2(46, nntptest.ReleaseSpec{
		Name:        "Damaged.Release",
		Files:       []nntptest.FileSpec{{Name: "movie.mkv", Size: 2_000_000}, {Name: "extra.nfo", Size: 3_000}},
		ArticleSize: 100_000,
	}, nntptest.Par2Options{RecoveryPercent: 20, SliceSize: 100_000, Volumes: 4})
	if err != nil {
		t.Fatal(err)
	}
	missing := nntptest.DropArticles(rel, "movie.mkv", 3, 11)
	r, c, news := serveWith(t, rel, missing)
	id := submitNZB(c, "Damaged.Release", rel.NZB)
	if state, why := waitTerminal(t, c, id); state != "completed" {
		t.Fatalf("job %s: %s\nlogs:\n%s", state, why, r.logs)
	}
	out := outputDir(t, r)
	for _, f := range rel.Files {
		got, err := os.ReadFile(filepath.Join(out, f.Name)) //nolint:gosec // test temp dir
		if strings.HasSuffix(f.Name, ".par2") {
			if err == nil {
				t.Errorf("%s was published; PAR2 files are cleaned up by default", f.Name)
			}
			continue
		}
		if err != nil || !bytes.Equal(got, f.Data) {
			t.Fatalf("%s differs from the posted data (%v)", f.Name, err)
		}
	}
	// Recovery: only some volume articles may have been requested.
	stats := news.Stats().BodyRequests
	volArticles, volFetched := 0, 0
	for name, ids := range rel.IDs {
		if !strings.Contains(name, ".vol") {
			continue
		}
		for _, mid := range ids {
			volArticles++
			if stats[mid] > 0 {
				volFetched++
			}
		}
	}
	if volFetched == 0 || volFetched >= volArticles {
		t.Fatalf("fetched %d of %d recovery-volume articles; want some but not all", volFetched, volArticles)
	}
}

// TestServeDirectUnpacksRar (GONZBD-50.1 end to end): a multi-volume RAR5
// release is extracted by direct unpack while it downloads, and the published
// output matches the fixture's source files with the archives cleaned up.
// Fails if: OnJobStart/OnFileComplete are not wired to the direct-unpack
// manager, the extract stage does not use its result, or output differs.
func TestServeDirectUnpacksRar(t *testing.T) {
	files := map[string][]byte{}
	for _, n := range []string{"rar5-multivolume.part1.rar", "rar5-multivolume.part2.rar", "rar5-multivolume.part3.rar"} {
		b, err := os.ReadFile(filepath.Join("../../testdata/archives", n)) //nolint:gosec // fixed fixture names
		if err != nil {
			t.Fatal(err)
		}
		files[n] = b
	}
	rel := nntptest.ReleaseFromFiles("Direct.Unpack", files)
	r, c, _ := serveWith(t, rel, nil)
	id := submitNZB(c, "Direct.Unpack", rel.NZB)
	if state, why := waitTerminal(t, c, id); state != "completed" {
		t.Fatalf("job %s: %s\nlogs:\n%s", state, why, r.logs)
	}
	if !strings.Contains(r.logs.String(), "direct unpack finished") {
		t.Fatalf("direct unpack did not run; logs:\n%s", r.logs)
	}
	out := outputDir(t, r)
	want := sums(t)
	n := 0
	err := filepath.WalkDir(out, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(out, p)
		rel = filepath.ToSlash(rel)
		if strings.HasSuffix(rel, ".rar") {
			t.Errorf("archive %s was published; cleanup is on by default", rel)
			return nil
		}
		b, err := os.ReadFile(p) //nolint:gosec // test temp dir
		if err != nil {
			return err
		}
		h := sha256.Sum256(b)
		if w, ok := want[rel]; !ok || w != hex.EncodeToString(h[:]) {
			t.Errorf("%s: unexpected file or checksum", rel)
		}
		n++
		return nil
	})
	if err != nil || n == 0 {
		t.Fatalf("walk output: %v, %d files", err, n)
	}
}
