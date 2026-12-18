package engine

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/nntptest"
)

// gate is a fetcher whose requests stay in flight until the test ends.
type gate struct {
	inflight atomic.Int64
}

func (g *gate) Body(ctx context.Context, _ string, dst []byte) ([]byte, error) {
	g.inflight.Add(1)
	defer g.inflight.Add(-1)
	<-ctx.Done()
	return dst, ctx.Err()
}

// TestMemoryInUseCountsRequestsInFlight: GONZBD-259. The "used" part of the
// memory budget shown in Diagnostics (Stats.MemoryInUse, gonzbd_memory_in_use_bytes)
// is the engine's sem used, taken per article in jobRun.process. It was taken
// when a worker claimed an article, before the worker had a request slot, so
// the workers of every running job that queued for the server's shared slots
// counted too: with several jobs the figure reached the budget (256 of 256
// MiB on production at 55 connections x depth 8) while only slots-many
// requests were in flight.
// Fails if articles waiting for a slot hold budget, i.e. if the figure
// exceeds one read buffer per request in flight.
func TestMemoryInUseCountsRequestsInFlight(t *testing.T) {
	const slots = 4
	v := newEnv(t)
	g := &gate{}
	v.servers.set(dl.Server{ID: "s1", Name: "s1", Slots: slots, Fetcher: g})
	for i, name := range []string{"one", "two", "three"} {
		rel := nntptest.GenerateRelease(int64(900+i), nntptest.ReleaseSpec{
			Name: name, ArticleSize: 750_000, Files: []nntptest.FileSpec{{Name: name + ".bin", Size: 750_000 * 40}},
		})
		v.submit(name, rel)
	}
	e := v.engine(func(o *Options) { o.MaxActiveJobs = 3 })
	v.start(e)
	deadline := time.Now().Add(20 * time.Second)
	for g.inflight.Load() < slots {
		if time.Now().After(deadline) {
			t.Fatalf("only %d requests in flight, want %d", g.inflight.Load(), slots)
		}
		time.Sleep(10 * time.Millisecond)
	}
	time.Sleep(500 * time.Millisecond) // the other jobs' workers have claimed articles and queue for a slot
	st := e.Stats()
	if got := g.inflight.Load(); got != slots {
		t.Fatalf("%d requests in flight, want %d", got, slots)
	}
	if want := int64(slots) * streamHold; st.MemoryInUse != want {
		t.Fatalf("memory in use = %d bytes, want %d (%d requests in flight x %d)", st.MemoryInUse, want, slots, streamHold)
	}
}
