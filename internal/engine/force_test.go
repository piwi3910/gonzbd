package engine

import (
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/nntptest"
)

// progressLog collects the engine's "job" events.
type progressLog struct {
	mu   sync.Mutex
	last map[string]Progress
	n    int
}

func (p *progressLog) Publish(topic, _ string, data any) {
	if pr, ok := data.(Progress); ok && topic == "job" {
		p.mu.Lock()
		defer p.mu.Unlock()
		if p.last == nil {
			p.last = map[string]Progress{}
		}
		p.last[pr.JobID] = pr
		p.n++
	}
}

func (p *progressLog) get(id string) (Progress, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	pr, ok := p.last[id]
	return pr, ok
}

// TestForceStartsPastGlobalPause: a forced job downloads while downloads are
// paused, and its progress events carry the stage, file counts, server split
// and article health.
// Fails if: Force is ignored by the pause, or the new progress fields are empty.
func TestForceStartsPastGlobalPause(t *testing.T) {
	v := newEnv(t)
	rel := slowRelease(31, 2, 40)
	oneServer(v, t, rel, nntptest.Options{Latency: time.Millisecond}, 4)
	j := v.submit("forced", rel)
	log := &progressLog{}
	e := v.engine(func(o *Options) { o.Events = log })
	e.PauseDownloads(true)
	v.start(e)

	v.waitState(j.ID, wait, job.Downloading)
	time.Sleep(300 * time.Millisecond)
	if pr, ok := log.get(j.ID); !ok || pr.BytesDone != 0 || !pr.Paused {
		t.Fatalf("progress while paused = %+v (seen %v), want nothing done and paused", pr, ok)
	}

	if err := e.Force(context.Background(), j.ID); err != nil {
		t.Fatal(err)
	}
	v.waitState(j.ID, wait, job.Completed)
	pr, _ := log.get(j.ID)
	if pr.Stage != "download" || pr.StageProgress < 0.99 || pr.FilesTotal != 2 || pr.FilesDone != 2 {
		t.Fatalf("final progress = %+v", pr)
	}
	var total int64
	for _, n := range pr.ServerBytes {
		total += n
	}
	if len(pr.ServerBytes) != 1 || total == 0 || pr.Health.OK != pr.ArticlesOK || pr.Health.Missing != 0 || !pr.Forced {
		t.Fatalf("server bytes %v health %+v forced %v", pr.ServerBytes, pr.Health, pr.Forced)
	}
	if e.isForced(j.ID) {
		t.Fatal("the forced mark outlived the run")
	}
}

// TestForceRefusesWithReason: a force that cannot work says why, with a
// stable code, and changes nothing.
// Fails if: a failed or finished job is forced, or the disk floor is ignored.
func TestForceRefusesWithReason(t *testing.T) {
	v := newEnv(t)
	rel := slowRelease(31, 1, 40)
	oneServer(v, t, rel, nntptest.Options{Latency: time.Millisecond}, 4)
	var free atomic.Uint64
	free.Store(100 << 30)
	e := v.engine(func(o *Options) {
		o.MinFreeIncomplete = 1 << 30
		o.SpaceCheckInterval = 10 * time.Millisecond
		o.FreeSpace = func(string) (uint64, error) { return free.Load(), nil }
	})
	refusal := func(id string) *ForceRefusal {
		t.Helper()
		var r *ForceRefusal
		if err := e.Force(context.Background(), id); !errors.As(err, &r) {
			t.Fatalf("Force(%s) = %v, want a ForceRefusal", id, err)
		}
		return r
	}

	failed := v.submit("failed", rel)
	v.advance(failed.ID, job.Downloading, job.Failed)
	if r := refusal(failed.ID); r.Reason != ForceJobFailed || !strings.Contains(r.Message, "test failed") {
		t.Fatalf("failed job: %+v", r)
	}
	done := v.submit("done", rel)
	v.advance(done.ID, job.Cancelled)
	if r := refusal(done.ID); r.Reason != ForceJobFinished {
		t.Fatalf("cancelled job: %+v", r)
	}
	paused := v.submit("paused", rel)
	v.advance(paused.ID, job.Paused)
	if r := refusal(paused.ID); r.Reason != ForceJobPaused {
		t.Fatalf("paused job: %+v", r)
	}
	if err := e.Force(context.Background(), "nzo_nope"); !errors.Is(err, job.ErrNotFound) {
		t.Fatalf("unknown job: %v", err)
	}

	// Below the hard floor (a quarter of the 1 GiB floor): refused. Between the
	// hard floor and the floor: forced, and the job finishes.
	waiting := v.submit("waiting", rel)
	v.advance(waiting.ID, job.Downloading, job.WaitingForSpace)
	free.Store(100 << 20)
	r := refusal(waiting.ID)
	if r.Reason != ForceHardFloor || !strings.Contains(r.Message, "100.0 MiB free") || !strings.Contains(r.Message, "256.0 MiB") {
		t.Fatalf("hard floor refusal = %+v", r)
	}
	if v.state(waiting.ID).State != job.WaitingForSpace || e.isForced(waiting.ID) {
		t.Fatal("a refused force changed the job")
	}
	free.Store(600 << 20)
	time.Sleep(30 * time.Millisecond) // the free-space reading is cached for SpaceCheckInterval
	if err := e.Force(context.Background(), waiting.ID); err != nil {
		t.Fatal(err)
	}
	if !e.isForced(waiting.ID) || v.state(waiting.ID).State != job.Queued {
		t.Fatalf("forced waiting job is %s forced=%v, want queued and forced", v.state(waiting.ID).State, e.isForced(waiting.ID))
	}
	v.start(e)
	v.waitState(waiting.ID, wait, job.Completed)
}
