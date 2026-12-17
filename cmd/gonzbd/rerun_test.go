package main

import (
	"bytes"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/cookiejar"
	"os"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/nntptest"
	"github.com/piwi3910/gonzbd/internal/postproc"
	"github.com/piwi3910/gonzbd/internal/stages"
	"github.com/piwi3910/gonzbd/internal/worker"
)

// TestRerunPostProcessing (GONZBD-52.2): a job that failed in post-processing
// runs again from the files it kept through POST /jobs/{id}/postprocess,
// completes, and the news server never sees another BODY command.
// Fails if: the re-run downloads again, the failed job's files were removed,
// the endpoint does not restart the pipeline (also when asked while the failed
// run is still winding down), or it accepts a job that is not
// failed.
func TestRerunPostProcessing(t *testing.T) {
	var failPublish atomic.Bool
	failPublish.Store(true)
	stageOptionsHook = func(o *stages.Options) {
		o.Publish.BeforeCommit = func(string) error {
			if failPublish.Load() {
				return os.ErrPermission
			}
			return nil
		}
	}
	pipelineOptionsHook = func(o *postproc.Options) {
		o.Backoff = 5 * time.Millisecond
		// The failed run is still registered for a while after the job shows as
		// failed; a re-run requested in that window must still start.
		o.AfterFail = func(string) { time.Sleep(400 * time.Millisecond) }
	}
	workerOptionsHook = func(o *worker.Options) {
		o.Exe, o.Env = os.Args[0], []string{"GONZBD_TEST_AS_GONZBD=1"}
	}
	t.Cleanup(func() { stageOptionsHook, pipelineOptionsHook, workerOptionsHook = nil, nil, nil })

	rel := nntptest.GenerateRelease(11, nntptest.ReleaseSpec{
		Name:        "Rerun.Release",
		Files:       []nntptest.FileSpec{{Name: "a.bin", Size: 900_000}, {Name: "b.bin", Size: 300_000}},
		ArticleSize: 150_000,
	})
	news := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, Username: "u", Password: "p"})
	host, portStr, _ := net.SplitHostPort(news.Addr())
	port, _ := strconv.Atoi(portStr)

	r := startServe(t)
	waitFor(t, "ready", 10*time.Second, func() bool { return probe(r.addr, "ready") == http.StatusOK })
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
	srvBody := map[string]any{"name": "test", "host": host, "port": port, "username": "u", "password": "p",
		"max_conns": 4, "pipeline_depth": 2, "enabled": true, "role": "primary"}
	if code := c.json("POST", "/api/v1/servers", srvBody, nil); code != http.StatusCreated && code != http.StatusOK {
		t.Fatalf("create server = %d", code)
	}

	var mp bytes.Buffer
	w := multipart.NewWriter(&mp)
	fw, _ := w.CreateFormFile("nzb", "Rerun.Release.nzb")
	_, _ = fw.Write(rel.NZB)
	_ = w.Close()
	var sub struct {
		IDs []string `json:"ids"`
	}
	if code := c.do("POST", "/api/v1/jobs", w.FormDataContentType(), &mp, &sub); code != http.StatusCreated || len(sub.IDs) != 1 {
		t.Fatalf("submit = %d %v", code, sub.IDs)
	}
	id := sub.IDs[0]
	state := func() (string, string) {
		var d struct {
			Job struct {
				State       string `json:"state"`
				Explanation string `json:"explanation"`
			} `json:"job"`
		}
		c.do("GET", "/api/v1/jobs/"+id, "", nil, &d)
		return d.Job.State, d.Job.Explanation
	}

	waitFor(t, "job failed in post-processing", 60*time.Second, func() bool { s, _ := state(); return s == "failed" })
	// Publishing is still broken: the re-run starts and fails the same way.
	if code := c.do("POST", "/api/v1/jobs/"+id+"/postprocess", "", nil, nil); code != http.StatusAccepted {
		t.Fatalf("first postprocess = %d, want 202", code)
	}
	waitFor(t, "job failed again", 60*time.Second, func() bool { s, _ := state(); return s == "failed" })
	retained := filepath.Join(r.dir, "incomplete", id)
	if _, err := os.Stat(filepath.Join(retained, "a.bin")); err != nil {
		t.Fatalf("downloaded files were not kept after the failure: %v", err)
	}
	bodiesBefore := total(news.Stats().BodyRequests)
	if bodiesBefore == 0 {
		t.Fatal("the server saw no BODY requests for the first download")
	}

	failPublish.Store(false)
	if code := c.do("POST", "/api/v1/jobs/"+id+"/postprocess", "", nil, nil); code != http.StatusAccepted {
		t.Fatalf("postprocess = %d, want 202", code)
	}
	waitFor(t, "job completed after the re-run", 60*time.Second, func() bool {
		s, why := state()
		if s == "failed" {
			t.Logf("still failed: %s", why)
		}
		return s == "completed"
	})
	if after := total(news.Stats().BodyRequests); after != bodiesBefore {
		t.Fatalf("BODY commands went from %d to %d: the re-run downloaded again", bodiesBefore, after)
	}
	ents, _ := os.ReadDir(filepath.Join(r.dir, "complete"))
	if len(ents) != 1 {
		t.Fatalf("complete dir has %d entries, want 1", len(ents))
	}
	for _, f := range rel.Files {
		got, err := os.ReadFile(filepath.Join(r.dir, "complete", ents[0].Name(), f.Name))
		if err != nil || !bytes.Equal(got, f.Data) {
			t.Fatalf("%s differs from the posted data (%v)", f.Name, err)
		}
	}
	if code := c.do("POST", "/api/v1/jobs/"+id+"/postprocess", "", nil, nil); code != http.StatusConflict {
		t.Fatalf("postprocess on a completed job = %d, want 409", code)
	}
}

func total(m map[string]int) int {
	n := 0
	for _, v := range m {
		n += v
	}
	return n
}
