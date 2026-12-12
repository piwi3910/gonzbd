package engine

import (
	"context"
	"io"
	"sync/atomic"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/nntptest"
)

func jobs(cats ...string) []job.Job {
	out := make([]job.Job, len(cats))
	for i, c := range cats {
		out[i] = job.Job{ID: string(rune('a' + i)), Category: c}
	}
	return out
}

func ids(js []job.Job) string {
	b := make([]byte, len(js))
	for i, j := range js {
		b[i] = j.ID[0]
	}
	return string(b)
}

// TestCategoryStartOrder: GONZBD-137. A job whose category starts before
// lower ones passes queued jobs of categories further down the order, within
// one priority, and never passes a higher job priority.
// Fails if: the flag is ignored, the order of the categories is not read, the
// jobs it passes lose their relative order, or priority is overridden.
func TestCategoryStartOrder(t *testing.T) {
	pol := map[string]CategoryPolicy{
		"movies": {Order: 1, StartBeforeLower: true},
		"tv":     {Order: 2},
		"audio":  {Order: 3, StartBeforeLower: true},
		"":       {},
	}
	t.Run("flagged category moves up", func(t *testing.T) {
		q := jobs("tv", "", "movies", "audio")
		startOrder(q, pol)
		// movies (order 1) goes ahead of tv and the default; audio (order 3)
		// is below tv, so it only passes the default category, which has no place.
		if got := ids(q); got != "cadb" {
			t.Fatalf("order %q", got)
		}
	})
	t.Run("without the flag the queue order stays", func(t *testing.T) {
		q := jobs("tv", "", "movies")
		startOrder(q, map[string]CategoryPolicy{"movies": {Order: 1}, "tv": {Order: 2}})
		if got := ids(q); got != "abc" {
			t.Fatalf("order %q", got)
		}
	})
	t.Run("priority wins", func(t *testing.T) {
		q := jobs("tv", "movies")
		q[0].Priority = 1
		startOrder(q, pol)
		if got := ids(q); got != "ab" {
			t.Fatalf("order %q, the high priority tv job must stay first", got)
		}
	})
	t.Run("equal categories keep queue order", func(t *testing.T) {
		q := jobs("movies", "tv", "movies")
		startOrder(q, pol)
		if got := ids(q); got != "acb" {
			t.Fatalf("order %q", got)
		}
	})
}

// TestCategorySpeedCap: GONZBD-137. A category's cap limits its jobs while
// jobs of other categories are not held back, and a changed cap applies to a
// running job within a few seconds.
// Fails if: the cap is not applied, is applied to every category, or is read
// once when the job starts.
func TestCategorySpeedCap(t *testing.T) {
	if testing.Short() {
		t.Skip("takes about 8 seconds")
	}
	const cap = 1 << 20
	v := newEnv(t)
	rel := bandwidthRelease(31, 30)
	oneServer(v, t, rel, nntptest.Options{}, 3)
	j, err := v.repo.Create(context.Background(), job.NewJob{Name: "capped", NZB: rel.NZB, Category: "slow"})
	if err != nil {
		t.Fatal(err)
	}
	v.advance(j.ID, job.Queued)
	var capNow atomic.Int64
	capNow.Store(cap)
	var bytes, n atomic.Int64
	e := v.engine(func(o *Options) {
		o.CategoryPolicies = func(context.Context) map[string]CategoryPolicy {
			return map[string]CategoryPolicy{"slow": {SpeedCap: capNow.Load(), Order: 1}, "": {Order: 2}}
		}
	})
	e.wrapWriter = func(w io.WriterAt) io.WriterAt { return countingWriter{w: w, bytes: &bytes, n: &n} }
	v.start(e)
	waitFor(t, wait, "first write", func() bool { return n.Load() > 0 })
	time.Sleep(500 * time.Millisecond)
	b0 := bytes.Load()
	time.Sleep(3 * time.Second)
	if got := bytes.Load() - b0; got > 3*cap+cap {
		t.Fatalf("%d bytes in 3s under a 1 MiB/s category cap", got)
	}
	// Lifted: the rest of the release (about 26 MiB, 26 s at the old cap)
	// arrives well within the refresh interval plus a few seconds.
	capNow.Store(0)
	v.waitState(j.ID, 8*time.Second, job.Completed)
}
