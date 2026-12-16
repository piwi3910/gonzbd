package fault

import (
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

// tracked is a job the cycle test submitted.
type tracked struct {
	exp   expected
	id    string // empty until the submission was acknowledged
	acked bool
}

// TestRestartCycles kills gonzbd with SIGKILL at random points, over and
// over, while it works through a stream of jobs (plain downloads and ones
// that go through the extract worker), then lets it finish. It fails if an
// acknowledged job is lost, if a job is completed without its exact bytes in
// the complete directory, if anything is published twice or if a job fails.
//
// GONZBD_FAULT_CYCLES sets the number of kill/restart cycles (default 5; the
// nightly workflow runs 100), GONZBD_FAULT_SEED fixes the random seed.
func TestRestartCycles(t *testing.T) {
	cycles := 5
	if v := os.Getenv("GONZBD_FAULT_CYCLES"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			t.Fatalf("GONZBD_FAULT_CYCLES=%q: want a positive number", v)
		}
		cycles = n
	}
	seed := uint64(time.Now().UnixNano()) //nolint:gosec // seed only
	if v := os.Getenv("GONZBD_FAULT_SEED"); v != "" {
		n, err := strconv.ParseUint(v, 10, 64)
		if err != nil {
			t.Fatalf("GONZBD_FAULT_SEED=%q: %v", v, err)
		}
		seed = n
	}
	t.Logf("seed=%d cycles=%d (rerun with GONZBD_FAULT_SEED=%d)", seed, cycles, seed)
	rng := rand.New(rand.NewPCG(seed, 0x5eed)) //nolint:gosec // reproducible test randomness

	srv, store := news(t, 8*time.Millisecond)
	workers := t.TempDir()
	s := newSite(t, "GONZBD_TEST_WORKER_DIR="+workers, "GONZBD_TEST_STAGE_ATTEMPTS=1000", "GONZBD_TEST_ENGINE=checkpoint=50ms,backoff=50ms,attempts=6,space=200ms",
		// A slow worker puts kills inside repair and extraction, as a slow disk does.
		"GONZBD_TEST_WORKER_DELAY=150ms")
	s.quiet = true

	var jobs []*tracked
	seq := 0
	newJob := func() *tracked {
		seq++
		name := fmt.Sprintf("Cycle.Job.%04d", seq)
		var e expected
		if rng.IntN(4) == 0 {
			e = zipped(name, int64(seq), 100_000+rng.IntN(150_000))
		} else {
			e = plain(name, int64(seq), 1+rng.IntN(2), 150_000+rng.IntN(300_000), 25_000)
		}
		store.add(e.rel)
		j := &tracked{exp: e}
		jobs = append(jobs, j)
		return j
	}

	started := time.Now()
	killed, interrupted := 0, 0
	for cycle := 1; cycle <= cycles; cycle++ {
		p := s.start()
		if cycle == 1 {
			p.c.addServer(srv.Addr(), "news", "primary", 0)
		}
		// A restart must not report anything it has not finished as completed.
		for _, j := range jobs {
			if j.acked {
				if st, err := p.c.job(j.id); err != nil {
					t.Fatalf("cycle %d: acknowledged job %s (%s) is gone after the restart: %v", cycle, j.exp.name, j.id, err)
				} else if st.State == "failed" || st.State == "cancelled" {
					t.Fatalf("cycle %d: job %s is %s: %s", cycle, j.exp.name, st.State, st.Explanation)
				} else if st.State != "completed" {
					interrupted++ // work the kill left unfinished
				}
			}
		}
		batch := []*tracked{newJob(), newJob(), newJob()}
		done := make(chan struct{})
		go func() {
			defer close(done)
			for _, j := range batch {
				if id, _, err := p.c.submitNZB(j.exp.name, j.exp.rel.NZB); err == nil && id != "" {
					j.id, j.acked = id, true
				}
			}
		}()
		delay := time.Duration(30+rng.IntN(700)) * time.Millisecond
		time.Sleep(delay)
		p.kill9()
		// Without Pdeathsig (macOS) a worker outlives its supervisor and would
		// write into the job's folder while the next run extracts it again.
		reapWorkers(t, workers, true)
		forgetWorkers(workers)
		<-done
		killed++
		t.Logf("cycle %d: killed after %s (jobs so far %d)", cycle, delay, len(jobs))
	}

	// Final run: no more kills; everything must finish.
	p := s.start()
	var want []expected
	var ids []string
	for _, j := range jobs {
		id := j.id
		if !j.acked {
			// The kill may have hit between the durable record and the
			// acknowledgement: such a job may exist; if it does it must finish.
			var d struct {
				Jobs []struct{ ID string } `json:"jobs"`
			}
			p.c.do("GET", "/api/v1/queue?limit=5&q="+j.exp.name, "", nil, &d)
			var h struct {
				Jobs []struct{ ID string } `json:"jobs"`
			}
			p.c.do("GET", "/api/v1/history?limit=5&q="+j.exp.name, "", nil, &h)
			switch n := len(d.Jobs) + len(h.Jobs); n {
			case 0:
				continue
			case 1:
				if len(d.Jobs) == 1 {
					id = d.Jobs[0].ID
				} else {
					id = h.Jobs[0].ID
				}
			default:
				t.Fatalf("unacknowledged submission %s exists %d times", j.exp.name, n)
			}
			t.Logf("submission %s was recorded although the kill came before its acknowledgement", j.exp.name)
		}
		p.c.awaitCompleted(id, 5*time.Minute)
		want = append(want, j.exp)
		ids = append(ids, id)
	}
	verifyOutput(t, s.complete(), want...)
	for _, id := range ids {
		requireNeverFailed(t, s, id)
	}
	if entries, _ := os.ReadDir(s.incomplete()); len(entries) != 0 {
		t.Errorf("incomplete directory still holds %v after every job completed", names(entries))
	}
	var hist struct {
		Total int `json:"total"`
	}
	p.c.do("GET", "/api/v1/history?limit=1&state=completed", "", nil, &hist)
	var q struct {
		Total int `json:"total"`
	}
	p.c.do("GET", "/api/v1/queue?limit=1", "", nil, &q)
	if hist.Total != len(want) || q.Total != 0 {
		t.Errorf("completed history = %d (want %d), queue = %d (want 0)", hist.Total, len(want), q.Total)
	}
	t.Logf("seed=%d: %d cycles, %d kills (%d unfinished jobs resumed after a restart), %d jobs completed byte-identical exactly once in %s",
		seed, cycles, killed, interrupted, len(want), time.Since(started).Round(time.Second))
}

// forgetWorkers drops the worker records of dir, so a later reap never signals
// a pid the system has since given to another process.
func forgetWorkers(dir string) {
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		_ = os.Remove(filepath.Join(dir, e.Name()))
	}
}
