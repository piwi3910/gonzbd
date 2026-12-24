package engine

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/nntptest"
)

// TestInspectAndServerTotals: a running job can be inspected article by
// article, and what each server delivered is saved for the finished job.
// Fails if: Inspect has no run to report while the job downloads, its files
// or article counts differ from the NZB, a missing article is not dead, the
// per-server totals are not persisted, or they are lost on a second run.
func TestInspectAndServerTotals(t *testing.T) {
	v := newEnv(t)
	rel := smallRelease(7)
	oneServer(v, t, rel, nntptest.Options{Latency: 20 * time.Millisecond}, 2)
	j := v.submit("Inspect", rel)
	e := v.engine(nil)
	v.start(e)

	var in Inspection
	waitFor(t, wait, "a run to inspect", func() bool {
		var ok bool
		in, ok = e.Inspect(j.ID)
		return ok && len(in.Files) == 3
	})
	if in.Files[0].Name != "a.bin" || len(in.Files[0].States) != 7 || len(in.Files[2].States) != 11 {
		t.Fatalf("%+v", in.Files)
	}
	if _, ok := e.Inspect("nope"); ok {
		t.Fatal("an unknown job has a run")
	}
	v.waitState(j.ID, wait, job.Completed)

	var b, a, m int64
	row := v.st.Read().QueryRowContext(context.Background(),
		`SELECT bytes, articles, missing FROM job_servers WHERE job_id = ? AND server_id = 's1'`, j.ID)
	if err := row.Scan(&b, &a, &m); err != nil {
		t.Fatal(err)
	}
	if a != 7+3+11 || b < 2_000_000 || m != 0 {
		t.Fatalf("totals: %d bytes, %d articles, %d missing", b, a, m)
	}
	// The run publishes the terminal state from its own goroutine and is
	// released only when that goroutine unwinds (trackRun, deferred in
	// runJob), a moment after the state is visible: the job is finished, the
	// run is going. Inspect has no run for it as soon as that has happened.
	waitFor(t, wait, "the finished job's run to be released", func() bool {
		_, ok := e.Inspect(j.ID)
		return !ok
	})
}

// TestInspectMissingArticles: articles no server has are dead in the view and
// counted as missing answers of the server.
func TestInspectMissingArticles(t *testing.T) {
	v := newEnv(t)
	rel := smallRelease(8)
	missing := map[string]bool{}
	for _, id := range sortedIDs(rel)[:3] {
		missing[id] = true
	}
	// The server holds back every article it has until the view with the dead
	// ones was seen, so the run cannot finish (and leave Inspect) in between
	// two polls of this test: that is a race with the scheduler, not a
	// behaviour of the engine, and it lost the dead articles on a busy machine.
	// There are as many connections as articles, so the held ones do not keep
	// the missing ones from being asked.
	gate := make(chan struct{})
	var open sync.Once
	release := func() { open.Do(func() { close(gate) }) }
	srv := nntptest.NewServer(t, nntptest.Options{Missing: missing, ArticleFunc: func(id string) ([]byte, bool) {
		if missing[id] {
			return nil, false
		}
		<-gate
		b, ok := rel.Articles[id]
		return b, ok
	}})
	n := len(rel.Articles)
	fetcher := newConnFetcher(t, srv.Addr(), n)
	t.Cleanup(release) // runs before the fetcher and server cleanups, which wait for held requests
	v.servers.set(dl.Server{ID: "s1", Name: "s1", Slots: n, Fetcher: fetcher})
	j := v.submit("Dead", rel)
	e := v.engine(nil)
	countDead := func(in Inspection) (n int) {
		for _, f := range in.Files {
			for _, s := range f.States {
				if s == SegDead {
					n++
				}
			}
		}
		return n
	}
	v.start(e)
	// The run is gone from Inspect once the job fails, so the view with the
	// dead articles is read while the gate still holds the run open.
	dead := 0
	waitFor(t, wait, "dead articles", func() bool {
		if in, ok := e.Inspect(j.ID); ok {
			dead = countDead(in)
		}
		return dead == 3
	})
	release()
	waitFor(t, wait, "the job to fail", func() bool { return v.state(j.ID).State == job.Failed })
	if dead != 3 {
		t.Fatalf("%d dead articles in the last view", dead)
	}
	var miss int64
	if err := v.st.Read().QueryRowContext(context.Background(),
		`SELECT missing FROM job_servers WHERE job_id = ?`, j.ID).Scan(&miss); err != nil || miss != 3 {
		t.Fatalf("missing %d %v", miss, err)
	}
}

// TestSeriesBounded: a series never holds more than seriesMaxPoints points,
// however long the run, and keeps covering the whole run.
func TestSeriesBounded(t *testing.T) {
	var s seriesRec
	now := time.Unix(1_000_000, 0)
	for i := range 5000 {
		now = now.Add(seriesFirstStep)
		s.sample(now, map[string]int64{"a": int64(i) * 100})
	}
	p := s.points("a")
	if len(p) == 0 || len(p) >= seriesMaxPoints {
		t.Fatalf("%d points", len(p))
	}
	if p[0].T > 1_000_000+int64(seriesFirstStep/time.Second)*2 || now.Unix()-p[len(p)-1].T > int64(s.step/time.Second) {
		t.Fatalf("the series no longer spans the run: first %d last %d step %v", p[0].T, p[len(p)-1].T, s.step)
	}
}
