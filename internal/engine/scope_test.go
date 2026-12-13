package engine

import (
	"context"
	"io"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/nntptest"
	"github.com/piwi3910/gonzbd/internal/storage"
)

// submitIn stores a queued job of the release in a category.
func (v *env) submitIn(name, category string, rel nntptest.Release) job.Job {
	v.t.Helper()
	j, err := v.repo.Create(context.Background(), job.NewJob{Name: name, NZB: rel.NZB, Category: category})
	if err != nil {
		v.t.Fatal(err)
	}
	v.advance(j.ID, job.Queued)
	return j
}

// TestCategoryPauseRuleEngine: GONZBD-144. A pause scoped to a category holds
// its queued and running jobs back while jobs of other categories keep
// downloading, even when the held job sits first in the queue and there is
// only one download slot; a forced job runs through it when the rule lets
// Force-priority jobs ignore it, and stays held when it does not.
// Fails if: the pause leaks into other categories, a held job keeps the only
// slot from the others, a running held job keeps fetching, Force ignores a
// rule that forbids it, or lifting the pause does not resume the job.
func TestCategoryPauseRuleEngine(t *testing.T) {
	hold := func(ignore bool) CategoryScopes {
		return CategoryScopes{Holds: map[string]CategoryHold{"tv": {RuleID: "r", RuleName: "Kids", IgnoreForce: ignore}}}
	}
	t.Run("queued jobs of the category wait, the others download", func(t *testing.T) {
		v := newEnv(t)
		rel := smallRelease(41)
		oneServer(v, t, rel, nntptest.Options{}, 4)
		tv := v.submitIn("tv show", "TV", rel) // first in the queue
		movie := v.submitIn("a movie", "movies", rel)
		e := v.engine(nil) // one active job
		e.SetCategoryScopes(hold(true))
		v.start(e)

		v.waitState(movie.ID, wait, job.Completed)
		time.Sleep(300 * time.Millisecond)
		if got := v.state(tv.ID).State; got != job.Queued {
			t.Fatalf("held job is %s, want queued", got)
		}
		e.SetCategoryScopes(CategoryScopes{})
		v.waitState(tv.ID, wait, job.Completed)
	})
	t.Run("a running job stops fetching and resumes", func(t *testing.T) {
		v := newEnv(t)
		rel := slowRelease(42, 2, 60)
		oneServer(v, t, rel, nntptest.Options{Latency: 20 * time.Millisecond}, 2)
		tv := v.submitIn("tv show", "tv", rel)
		var writes atomic.Int64
		e := v.engine(nil)
		e.wrapWriter = func(w io.WriterAt) io.WriterAt { return countingWriter{w: w, bytes: new(atomic.Int64), n: &writes} }
		v.start(e)
		waitFor(t, wait, "the first write", func() bool { return writes.Load() > 0 })

		e.SetCategoryScopes(hold(true))
		time.Sleep(150 * time.Millisecond) // fetches already in flight finish
		at := writes.Load()
		time.Sleep(500 * time.Millisecond)
		if got := writes.Load(); got != at {
			t.Fatalf("%d writes while held, %d before: the pause did not stop fetching", got, at)
		}
		if got := v.state(tv.ID).State; got != job.Downloading {
			t.Fatalf("held running job is %s, want downloading", got)
		}
		e.SetCategoryScopes(CategoryScopes{})
		v.waitState(tv.ID, wait, job.Completed)
	})
	t.Run("force runs through a rule that allows it", func(t *testing.T) {
		v := newEnv(t)
		rel := smallRelease(43)
		oneServer(v, t, rel, nntptest.Options{}, 4)
		tv := v.submitIn("tv show", "tv", rel)
		e := v.engine(nil)
		e.SetCategoryScopes(hold(true))
		v.start(e)
		time.Sleep(300 * time.Millisecond)
		if got := v.state(tv.ID).State; got != job.Queued {
			t.Fatalf("held job is %s, want queued", got)
		}
		if err := e.Force(context.Background(), tv.ID); err != nil {
			t.Fatal(err)
		}
		v.waitState(tv.ID, wait, job.Completed)
	})
	t.Run("force does not run through a rule that forbids it", func(t *testing.T) {
		v := newEnv(t)
		rel := smallRelease(44)
		oneServer(v, t, rel, nntptest.Options{}, 4)
		tv := v.submitIn("tv show", "tv", rel)
		e := v.engine(nil)
		e.SetCategoryScopes(hold(false))
		v.start(e)
		if err := e.Force(context.Background(), tv.ID); err != nil {
			t.Fatal(err)
		}
		time.Sleep(400 * time.Millisecond)
		if got := v.state(tv.ID).State; got != job.Queued {
			t.Fatalf("forced job under a rule that forbids it is %s, want queued", got)
		}
		e.SetCategoryScopes(CategoryScopes{})
		v.waitState(tv.ID, wait, job.Completed)
	})
}

// TestCategoryBandwidthRuleEngine: GONZBD-144. A cap scoped to a category
// limits the combined speed of its jobs while a job of another category runs
// at full speed beside it, and lifting the cap speeds the job up again.
// Fails if: the cap is not applied, applies to every category, is shared
// wrongly between jobs of the category, or is read once when a job starts.
func TestCategoryBandwidthRuleEngine(t *testing.T) {
	if testing.Short() {
		t.Skip("takes about 6 seconds")
	}
	const capBps = 1 << 20
	v := newEnv(t)
	rel := bandwidthRelease(31, 30)
	oneServer(v, t, rel, nntptest.Options{}, 4)
	capped := CategoryScopes{Limits: map[string]CategoryLimit{"tv": {RuleID: "r", BytesPerSec: capBps}, "anime": {RuleID: "r", BytesPerSec: capBps}}}
	var bytes, n atomic.Int64
	e := v.engine(func(o *Options) { o.MaxActiveJobs = 3 })
	e.wrapWriter = func(w io.WriterAt) io.WriterAt { return countingWriter{w: w, bytes: &bytes, n: &n} }
	e.SetCategoryScopes(capped)

	// Two jobs of two categories under one rule share its cap.
	a := v.submitIn("tv show", "tv", rel)
	b := v.submitIn("an anime", "anime", rel)
	v.start(e)
	waitFor(t, wait, "the first write", func() bool { return n.Load() > 0 })
	time.Sleep(500 * time.Millisecond)
	b0 := bytes.Load()
	time.Sleep(3 * time.Second)
	if got := bytes.Load() - b0; got > 3*capBps+capBps {
		t.Fatalf("%d bytes in 3s from two jobs under one 1 MiB/s cap", got)
	}

	// A job of another category is not held to it.
	c := v.submitIn("a movie", "movies", rel)
	v.waitState(c.ID, 15*time.Second, job.Completed)
	for _, id := range []string{a.ID, b.ID} {
		if got := v.state(id).State; got == job.Completed {
			t.Fatalf("job %s finished while capped", id)
		}
	}

	// Lifted: the rest arrives within a few seconds.
	e.SetCategoryScopes(CategoryScopes{})
	v.waitState(a.ID, 20*time.Second, job.Completed)
	v.waitState(b.ID, 20*time.Second, job.Completed)
}

// TestLowDiskPauseBlocksStarts: GONZBD-145. While the free space on the incomplete or the
// complete folder is below the threshold no new job starts, the reason is
// reported once, and jobs start when the space returns. Running jobs are not
// stopped by it.
// Fails if: a job starts below the threshold on either folder, the hold is
// reported on every poll, or it does not release.
func TestLowDiskPauseBlocksStarts(t *testing.T) {
	var mu sync.Mutex
	free := map[string]uint64{}
	setFree := func(dir string, n uint64) { mu.Lock(); free[dir] = n; mu.Unlock() }
	const floor = 50 << 20

	v := newEnv(t)
	rel := smallRelease(45)
	oneServer(v, t, rel, nntptest.Options{}, 4)
	j := v.submit("blocked", rel)
	setFree(v.inc, 100<<20)
	setFree(v.comp, 10<<20) // the complete folder is short
	var holds, releases atomic.Int64
	var reason atomic.Value
	e := v.engine(func(o *Options) {
		o.StartFloor = func() int64 { return floor }
		o.SpaceCheckInterval = 20 * time.Millisecond
		o.FreeSpace = func(dir string) (uint64, error) {
			mu.Lock()
			defer mu.Unlock()
			return free[dir], nil
		}
		o.OnStartHold = func(held bool, why string) {
			if held {
				holds.Add(1)
				reason.Store(why)
			} else {
				releases.Add(1)
			}
		}
	})
	v.start(e)

	waitFor(t, wait, "the hold", func() bool { _, held := e.StartHold(); return held })
	time.Sleep(400 * time.Millisecond)
	if got := v.state(j.ID).State; got != job.Queued {
		t.Fatalf("job is %s below the threshold, want queued", got)
	}
	if why, _ := reason.Load().(string); why == "" || holds.Load() != 1 {
		t.Fatalf("reason %q reported %d times, want once", why, holds.Load())
	}

	// The incomplete folder runs short too, the complete one recovers: still held.
	setFree(v.inc, 10<<20)
	setFree(v.comp, 100<<20)
	time.Sleep(200 * time.Millisecond)
	if _, held := e.StartHold(); !held || v.state(j.ID).State != job.Queued {
		t.Fatalf("not held with the incomplete folder short")
	}

	setFree(v.inc, 100<<20)
	v.waitState(j.ID, wait, job.Completed)
	if _, held := e.StartHold(); held || releases.Load() != 1 {
		t.Fatalf("hold not released: releases %d", releases.Load())
	}
}

// TestResumeAnywayAndLiveThreshold: GONZBD-153. The pause-intake threshold is
// read from the live storage settings, so changing it releases the hold
// without a restart; "resume anyway" lets jobs start down to the hard floor (a
// quarter of the threshold) and ends by itself once space is above the
// threshold again.
// Fails if a changed threshold needs a restart, if "resume anyway" does not
// release the hold, lets jobs start below the hard floor, or outlives the low
// space it was given for.
func TestResumeAnywayAndLiveThreshold(t *testing.T) {
	var mu sync.Mutex
	free := map[string]uint64{}
	setFree := func(n uint64) {
		mu.Lock()
		defer mu.Unlock()
		for _, d := range []string{"inc", "comp"} {
			free[d] = n
		}
	}
	v := newEnv(t)
	freeOf := func(dir string) (uint64, error) {
		mu.Lock()
		defer mu.Unlock()
		if dir == v.inc {
			return free["inc"], nil
		}
		return free["comp"], nil
	}
	folders := storage.NewFolders(storage.Settings{IncompleteDir: v.inc, CompleteDir: v.comp, MinFreeBytes: 100 << 20})
	rel := smallRelease(45)
	oneServer(v, t, rel, nntptest.Options{}, 4)

	// 1: a changed threshold takes effect at once.
	setFree(60 << 20)
	a := v.submit("a", rel)
	e := v.engine(func(o *Options) {
		o.Folders = folders
		o.SpaceCheckInterval = 20 * time.Millisecond
		o.FreeSpace = freeOf
	})
	v.start(e)
	waitFor(t, wait, "the hold", func() bool { _, held := e.StartHold(); return held })
	if got := v.state(a.ID).State; got != job.Queued {
		t.Fatalf("job is %s below the threshold, want queued", got)
	}
	s := folders.Get()
	s.MinFreeBytes = 50 << 20 // 60 MiB free is enough now
	folders.Set(s)
	v.waitState(a.ID, wait, job.Completed)

	// 2: resume anyway lets the next job start below the threshold ...
	setFree(30 << 20) // below 50 MiB, above the hard floor of 12.5 MiB
	b := v.submit("b", rel)
	waitFor(t, wait, "the hold again", func() bool { _, held := e.StartHold(); return held })
	e.ResumeAnyway()
	v.waitState(b.ID, wait, job.Completed)
	if !e.IntakeWaived() {
		t.Fatal("the waiver ended while space was still low")
	}

	// 3: below the hard floor nothing starts, waived or not.
	setFree(5 << 20)
	c := v.submit("c", rel)
	waitFor(t, wait, "the hold below the hard floor", func() bool { _, held := e.StartHold(); return held })
	time.Sleep(300 * time.Millisecond)
	if got := v.state(c.ID).State; got != job.Queued {
		t.Fatalf("job is %s below the hard floor, want queued", got)
	}

	// 4: with space back above the threshold the waiver ends and the job runs.
	setFree(200 << 20)
	v.waitState(c.ID, wait, job.Completed)
	waitFor(t, wait, "the waiver to end", func() bool { return !e.IntakeWaived() })
}
