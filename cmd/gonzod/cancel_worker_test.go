package main

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/metrics"
	"github.com/piwi3910/gonzo/internal/nntptest"
	"github.com/piwi3910/gonzo/internal/worker"
)

// holdExtractWorker makes a re-executed extract worker stand in for a long
// extraction (an ISO inside a big RAR set): with GONZO_TEST_EXTRACT_HOLD set it
// sleeps that long before it starts, and with GONZO_TEST_EXTRACT_IGNORE_TERM
// also ignores SIGTERM, so only the supervisor's SIGKILL after its grace period
// ends it.
func holdExtractWorker() {
	if len(os.Args) < 2 || os.Args[1] != "extract" {
		return
	}
	d, err := time.ParseDuration(os.Getenv("GONZO_TEST_EXTRACT_HOLD"))
	if err != nil {
		return
	}
	if os.Getenv("GONZO_TEST_EXTRACT_IGNORE_TERM") != "" {
		signal.Ignore(syscall.SIGTERM)
	}
	time.Sleep(d)
}

// extractWorkers counts the extract worker processes that are children of this
// test process (serve runs in it), as ps sees them.
func extractWorkers(t *testing.T) int {
	t.Helper()
	out, err := exec.Command("ps", "-A", "-o", "ppid=,args=").Output()
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for l := range strings.SplitSeq(string(out), "\n") {
		f := strings.Fields(l)
		if len(f) >= 3 && f[0] == strconv.Itoa(os.Getpid()) && f[len(f)-1] == "extract" {
			n++
		}
	}
	return n
}

func liveWorkersMetric(c *client) float64 {
	c.t.Helper()
	v, _ := metrics.Lookup(snapshot(c).Families, metrics.NameWorkersLive)
	return v
}

// TestDeletingAJobKillsItsExtractWorker (the 0.12.0 field report): a job that
// is deleted while its extract worker runs leaves no worker behind, through the
// native API and through the SABnzbd API, with the stage's own worker and with
// a direct-unpack worker. The worker here ignores SIGTERM, so the delete must
// wait for the supervisor's SIGKILL: when the request returns, the process
// group is gone, the job's files are removed and the live worker count is zero.
// Fails if a cancel returns before the worker is gone (the files would be
// removed under it), if a worker survives the cancel, or if the live worker
// count does not fall back to zero.
func TestDeletingAJobKillsItsExtractWorker(t *testing.T) {
	// The sets: RAR (every case), and 7z and ZIP, which only unpack early
	// (their stage worker is the same as the RAR one).
	type fileSet struct {
		name, dir  string
		names      []string
		directOnly bool
	}
	var rels []struct {
		fileSet
		rel nntptest.Release
	}
	for _, fs := range []fileSet{
		{"rar", "../../testdata/archives", []string{"rar5-multivolume.part1.rar", "rar5-multivolume.part2.rar", "rar5-multivolume.part3.rar"}, false},
		{"7z", "../../testdata/direct", []string{"d7z.7z.001", "d7z.7z.002", "d7z.7z.003", "d7z.7z.004"}, true},
		{"zip-split", "../../testdata/direct", []string{"dzip.zip.001", "dzip.zip.002", "dzip.zip.003", "dzip.zip.004"}, true},
		{"zip-spanned", "../../testdata/direct", []string{"dspan.z01", "dspan.z02", "dspan.z03", "dspan.zip"}, true},
	} {
		files := map[string][]byte{}
		for _, n := range fs.names {
			b, err := os.ReadFile(filepath.Join(fs.dir, n)) //nolint:gosec // fixed fixture names
			if err != nil {
				t.Fatal(err)
			}
			files[n] = b
		}
		rels = append(rels, struct {
			fileSet
			rel nntptest.Release
		}{fs, nntptest.ReleaseFromFiles("Hold.Extract", files)})
	}
	for _, tc := range []struct {
		name   string
		direct string
		sab    bool
	}{
		{"native-stage-worker", "false", false},
		{"sab-stage-worker", "false", true},
		{"native-direct-unpack", "true", false},
		{"sab-direct-unpack", "true", true},
	} {
		for _, fs := range rels {
			if fs.directOnly && tc.direct != "true" {
				continue
			}
			rel := fs.rel
			t.Run(fs.name+"/"+tc.name, func(t *testing.T) {
				t.Setenv("GONZO_TEST_EXTRACT_HOLD", "10m")
				t.Setenv("GONZO_TEST_EXTRACT_IGNORE_TERM", "1")
				workerOptionsHook = func(o *worker.Options) {
					o.Exe, o.Env, o.Grace = os.Args[0], []string{"GONZO_TEST_AS_GONZO=1"}, time.Second
				}
				t.Cleanup(restoreWorkerOptions)
				news := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, Username: "u", Password: "p"})
				r, c := serveOn(t, news, "GONZO_API_KEY="+testMainKey, "GONZO_DIRECT_UNPACK="+tc.direct, "GONZO_METRICS=1")
				id := submitNZB(c, "Hold.Extract", rel.NZB)
				waitFor(t, "an extract worker runs", 60*time.Second, func() bool { return extractWorkers(t) > 0 })
				waitFor(t, "the live worker count shows it", 20*time.Second, func() bool { return liveWorkersMetric(c) >= 1 })
				jobDir := filepath.Join(r.dir, "incomplete", id)
				if _, err := os.Stat(jobDir); err != nil {
					t.Fatalf("the job's folder is missing before the delete: %v", err)
				}

				var d struct {
					Job struct {
						State string `json:"state"`
					} `json:"job"`
				}
				c.do("GET", "/api/v1/jobs/"+id, "", nil, &d)
				t.Logf("job state before the delete: %s", d.Job.State)
				if tc.sab {
					// A job in post-processing is listed in the history, as SABnzbd
					// does; one that still downloads (direct unpack) is in the queue.
					mode := "history"
					if d.Job.State == "downloading" {
						mode = "queue"
					}
					q := url.Values{"mode": {mode}, "name": {"delete"}, "value": {id}, "del_files": {"1"}, "output": {"json"}, "apikey": {testMainKey}}
					if got := sabGet(t, r.addr, q); got["status"] != true {
						t.Fatalf("%s delete: %v", mode, got)
					}
				} else if code := c.json("POST", "/api/v1/jobs/"+id+"/cancel?delete_data=true", nil, nil); code != http.StatusOK {
					t.Fatalf("cancel = %d", code)
				}

				// No waiting: the request returned, so everything must be done.
				if n := extractWorkers(t); n != 0 {
					t.Fatalf("%d extract worker(s) still run when the delete returned\nlogs:\n%s", n, r.logs)
				}
				if _, err := os.Stat(jobDir); !os.IsNotExist(err) {
					t.Fatalf("the job's folder is still there after the delete: %v", err)
				}
				waitFor(t, "the live worker count falls to zero", 10*time.Second, func() bool { return liveWorkersMetric(c) == 0 })
			})
		}
	}
}

// TestReaperKillsWorkerOfJobThatWasCancelledBehindItsBack: a worker whose job
// moved to cancelled without the cancel path stopping it (any path that forgets)
// is found by the periodic check, killed with a warning in the log, and the stage
// returns instead of starting it again. Fails without the reaper: the worker
// would run until its 10 minute hold ends.
func TestReaperKillsWorkerOfJobThatWasCancelledBehindItsBack(t *testing.T) {
	t.Setenv("GONZO_TEST_EXTRACT_HOLD", "10m")
	t.Setenv("GONZO_TEST_EXTRACT_IGNORE_TERM", "1")
	e := newPPEnv(t, nil)
	files := map[string][]byte{}
	for _, n := range []string{"rar5-multivolume.part1.rar", "rar5-multivolume.part2.rar", "rar5-multivolume.part3.rar"} {
		b, err := os.ReadFile(filepath.Join("../../testdata/archives", n)) //nolint:gosec // fixed fixture names
		if err != nil {
			t.Fatal(err)
		}
		files[n] = b
	}
	j := e.addJob("Hold.Extract", "", nil, files)
	if err := e.jobs.Transition(context.Background(), j.ID, job.Verifying, ""); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- e.pipe.Process(context.Background(), j.ID) }()
	// ps sees the process as soon as it exists, a moment before the supervisor has registered it as live.
	waitFor(t, "the extract worker runs and is registered", 30*time.Second, func() bool { return extractWorkers(t) > 0 && e.sup.LiveCount() == 1 })
	if err := e.jobs.Transition(context.Background(), j.ID, job.Cancelled, "cancelled behind the pipeline's back"); err != nil {
		t.Fatal(err)
	}
	if n := e.sup.LiveCount(); n != 1 {
		t.Fatalf("LiveCount = %d, want 1", n)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go reapWorkers(ctx, e.sup, e.jobs, func(id string) { e.pipe.Cancel(id) }, 50*time.Millisecond)

	select {
	case err := <-done:
		if err != nil && !errors.Is(err, context.Canceled) {
			t.Fatalf("Process: %v", err)
		}
	case <-time.After(30 * time.Second):
		t.Fatalf("the stage did not return\nlogs:\n%s", e.logs)
	}
	waitFor(t, "the worker is gone", 15*time.Second, func() bool { return extractWorkers(t) == 0 && e.sup.LiveCount() == 0 })
	if !strings.Contains(e.logs.String(), "worker outlived its job") {
		t.Fatalf("no warning about the orphan in the log:\n%s", e.logs)
	}
}
