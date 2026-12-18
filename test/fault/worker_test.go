package fault

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// mainHealthy asserts the supervisor process is untouched by its worker's
// death: still running, ready and answering the API.
func mainHealthy(t *testing.T, p *proc) {
	t.Helper()
	if !p.running() {
		t.Fatalf("the main process died with its worker:\n%s", p.logs)
	}
	resp, err := http.Get("http://" + p.addr + "/healthz/ready")
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("main process not ready after a worker crash: %v", err)
	}
	_ = resp.Body.Close()
	if code := p.c.do("GET", "/api/v1/queue", "", nil, nil); code != http.StatusOK {
		t.Fatalf("API = %d after a worker crash", code)
	}
}

// (f) an extract worker is killed with SIGKILL from outside: the stage is
// retried, the job completes, the main process is unaffected and the failed
// attempt's log is kept.
func faultWorkerKilled(t *testing.T) {
	t.Parallel()
	e := zipped("Worker.Sigkill", 61, 300_000)
	srv, _ := news(t, 0, e.rel)
	s := newSite(t)
	workers := t.TempDir()
	p := s.start("GONZBD_DIRECT_UNPACK=false", "GONZBD_TEST_WORKER_DIR="+workers, "GONZBD_TEST_WORKER_DELAY=1500ms")
	p.c.addServer(srv.Addr(), "news", "primary", 0)
	id := p.c.submit(e.name, e.rel.NZB)

	killWorkerNow(t, waitWorker(t, workers, "extract"))
	waitFor(t, "a second extract worker", 30*time.Second, func() bool { return len(workerPIDs(workers, "extract")) >= 2 })
	mainHealthy(t, p)
	p.c.awaitCompleted(id, 60*time.Second)
	verifyOutput(t, s.complete(), e)

	var extract []stageAttempt
	for _, a := range p.c.stageLogs(id) {
		if a.Stage == "extract" {
			extract = append(extract, a)
		}
	}
	if len(extract) != 2 || extract[0].OK || !extract[1].OK {
		t.Fatalf("extract attempts = %+v, want one failed then one successful", extract)
	}
	if extract[0].Error == "" {
		t.Errorf("the killed attempt recorded no error")
	}
	reapWorkers(t, workers, false)
}

// (f) the worker dies of SIGSEGV (a native crash in the PAR2/archive code):
// the same retry, and the crash is recorded.
func faultWorkerSegfault(t *testing.T) {
	t.Parallel()
	e := zipped("Worker.Segfault", 62, 300_000)
	srv, _ := news(t, 0, e.rel)
	s := newSite(t)
	workers := t.TempDir()
	p := s.start("GONZBD_DIRECT_UNPACK=false", "GONZBD_TEST_WORKER_DIR="+workers, "GONZBD_TEST_WORKER_CRASH=segv:1")
	p.c.addServer(srv.Addr(), "news", "primary", 0)
	id := p.c.submit(e.name, e.rel.NZB)

	p.c.awaitCompleted(id, 60*time.Second)
	mainHealthy(t, p)
	verifyOutput(t, s.complete(), e)
	var failed, ok int
	for _, a := range p.c.stageLogs(id) {
		if a.Stage != "extract" {
			continue
		}
		if a.OK {
			ok++
		} else {
			failed++
			if a.Error == "" {
				t.Errorf("crashed attempt has no recorded error: %+v", a)
			}
		}
	}
	if failed != 1 || ok != 1 {
		t.Errorf("extract attempts: %d failed, %d ok; want 1 and 1", failed, ok)
	}
	reapWorkers(t, workers, false)
}

// (f) the worker crashes every time: the stage is retried up to the limit,
// then the job fails with an explanation, keeping its downloaded files for a
// manual retry; gonzbd itself keeps serving.
func faultWorkerAlwaysCrashes(t *testing.T) {
	t.Parallel()
	e := zipped("Worker.Always.Crashes", 63, 300_000)
	srv, _ := news(t, 0, e.rel)
	s := newSite(t)
	workers := t.TempDir()
	p := s.start("GONZBD_DIRECT_UNPACK=false", "GONZBD_TEST_WORKER_DIR="+workers, "GONZBD_TEST_WORKER_CRASH=segv:100", "GONZBD_TEST_STAGE_ATTEMPTS=3")
	p.c.addServer(srv.Addr(), "news", "primary", 0)
	id := p.c.submit(e.name, e.rel.NZB)

	var j jobView
	waitFor(t, "job to fail", 60*time.Second, func() bool {
		var err error
		if j, err = p.c.job(id); err != nil {
			t.Fatal(err)
		}
		return j.State == "failed"
	})
	if !strings.Contains(j.Explanation, "extract failed after 3 attempts") {
		t.Errorf("explanation %q does not name the stage and the 3 attempts", j.Explanation)
	}
	mainHealthy(t, p)
	n := 0
	for _, a := range p.c.stageLogs(id) {
		if a.Stage == "extract" && !a.OK {
			n++
		}
	}
	if n != 3 {
		t.Errorf("%d failed extract attempts recorded, want 3", n)
	}
	if _, err := os.Stat(filepath.Join(s.incomplete(), id)); err != nil {
		t.Errorf("the failed job's files were not kept for a retry: %v", err)
	}
	emptyDir(t, s.complete(), "a failed job publishes nothing")
	reapWorkers(t, workers, false)
}

// (f) SIGTERM while a worker runs: gonzbd stops within its shutdown period
// and the worker (and its process group) is gone, not orphaned.
func faultTermReapsWorker(t *testing.T) {
	t.Parallel()
	e := zipped("Term.Reaps.Worker", 64, 300_000)
	srv, _ := news(t, 0, e.rel)
	s := newSite(t)
	workers := t.TempDir()
	p := s.start("GONZBD_DIRECT_UNPACK=false", "GONZBD_TEST_WORKER_DIR="+workers, "GONZBD_TEST_WORKER_DELAY=60s")
	p.c.addServer(srv.Addr(), "news", "primary", 0)
	id := p.c.submit(e.name, e.rel.NZB)

	pid := waitWorker(t, workers, "extract")
	p.term(20 * time.Second)
	if pidAlive(pid) {
		t.Fatalf("extract worker %d outlived a graceful shutdown", pid)
	}
	// The interrupted stage resumes on the next start.
	p = s.start()
	p.c.awaitCompleted(id, 60*time.Second)
	verifyOutput(t, s.complete(), e)
}
