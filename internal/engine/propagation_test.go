package engine

import (
	"context"
	"maps"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/nntptest"
)

// twoReleases serves a young release (posted now) and an old one (posted an
// hour ago) from one server and returns the NZBs' jobs, queued young first.
func twoReleases(t *testing.T, v *env, delay time.Duration, mod func(*job.NewJob)) (young, old job.Job, e *Engine) {
	t.Helper()
	now := time.Now().Unix()
	ry := dated(smallRelease(71), now)
	ro := dated(smallRelease(72), now-3600)
	arts := maps.Clone(ry.Articles)
	maps.Copy(arts, ro.Articles)
	srv := nntptest.NewServer(t, nntptest.Options{Articles: arts})
	v.servers.set(dl.Server{ID: "s1", Name: "s1", Slots: 4, Fetcher: newConnFetcher(t, srv.Addr(), 4)})
	submit := func(name string, rel nntptest.Release) job.Job {
		n := job.NewJob{Name: name, NZB: rel.NZB}
		if mod != nil && name == "young" {
			mod(&n)
		}
		j, err := v.repo.Create(context.Background(), n)
		if err != nil {
			t.Fatal(err)
		}
		v.advance(j.ID, job.Queued)
		return j
	}
	young, old = submit("young", ry), submit("old", ro)
	e = v.engine(func(o *Options) {
		o.PropagationDelay = func() time.Duration { return delay }
		o.MaxActiveJobs = 1
	})
	return young, old, e
}

// TestPropagationDelay: a job whose newest article is younger than the delay
// stays queued with the time it starts, a job behind it that is old enough is
// not blocked, and the held job starts by itself when the time comes. The
// time comes from the stored post date, so a restarted engine holds the job
// the same way, and a job without a post date is never held.
// Fails if: the young job starts early, it blocks the old one behind it, it
// never starts, the hold is lost over a restart, or an undated job is held.
func TestPropagationDelay(t *testing.T) {
	v := newEnv(t)
	young, old, e := twoReleases(t, v, 4*time.Second, nil)
	if j := v.state(young.ID); j.PostDate == 0 {
		t.Fatal("the job did not record the post date of its NZB")
	}
	until, held := e.PropagationHold(v.state(young.ID))
	if !held || time.Until(until) < 2*time.Second || time.Until(until) > 5*time.Second {
		t.Fatalf("hold = %v until %v, want held for about 4 s", held, until)
	}
	if _, held := e.PropagationHold(v.state(old.ID)); held {
		t.Fatal("a job posted an hour ago is held")
	}
	stop := v.start(e)
	v.waitState(old.ID, wait, job.Completed)
	if j := v.state(young.ID); j.State != job.Queued {
		t.Fatalf("the young job is %s, want it held in the queue behind the old job's download", j.State)
	}

	// A restart does not lose the hold: it is computed from the stored post date.
	stop()
	v.reopen()
	e2 := v.engine(func(o *Options) {
		o.PropagationDelay = func() time.Duration { return 4 * time.Second }
	})
	j := v.state(young.ID)
	if _, held := e2.PropagationHold(j); !held && time.Now().Before(until.Add(-200*time.Millisecond)) {
		t.Fatal("the hold did not survive a restart")
	}
	v.start(e2)
	if time.Now().Before(until.Add(-300 * time.Millisecond)) {
		time.Sleep(200 * time.Millisecond)
		if got := v.state(young.ID); got.State != job.Queued && time.Now().Before(until.Add(-300*time.Millisecond)) {
			t.Fatalf("the young job is %s before its hold ended", got.State)
		}
	}
	done := v.waitState(young.ID, wait, job.Completed)
	if done.State != job.Completed {
		t.Fatalf("the held job ended %s", done.State)
	}
	if time.Now().Before(until) {
		t.Fatalf("the job completed before its hold ended at %v", until)
	}

	t.Run("no post date holds nothing", func(t *testing.T) {
		v := newEnv(t)
		rel := dated(smallRelease(73), 0)
		oneServer(v, t, rel, nntptest.Options{}, 4)
		j := v.submit("undated", rel)
		e := v.engine(func(o *Options) { o.PropagationDelay = func() time.Duration { return time.Hour } })
		if _, held := e.PropagationHold(v.state(j.ID)); held {
			t.Fatal("a job without a post date is held")
		}
		v.start(e)
		v.waitState(j.ID, wait, job.Completed)
	})
}

// TestPropagationDelayForce: the force priority and Engine.Force start a held
// job at once.
// Fails if: a job of force priority, or one forced after it was queued, waits
// for the delay.
func TestPropagationDelayForce(t *testing.T) {
	t.Run("force priority", func(t *testing.T) {
		v := newEnv(t)
		young, _, e := twoReleases(t, v, time.Hour, func(n *job.NewJob) { n.Priority = ForcePriority })
		if _, held := e.PropagationHold(v.state(young.ID)); held {
			t.Fatal("a job of force priority is held")
		}
		v.start(e)
		v.waitState(young.ID, wait, job.Completed)
	})
	t.Run("forced after queueing", func(t *testing.T) {
		v := newEnv(t)
		young, _, e := twoReleases(t, v, time.Hour, nil)
		if _, held := e.PropagationHold(v.state(young.ID)); !held {
			t.Fatal("the young job is not held before it is forced")
		}
		v.start(e)
		time.Sleep(400 * time.Millisecond)
		if j := v.state(young.ID); j.State != job.Queued {
			t.Fatalf("the young job is %s, want it held", j.State)
		}
		if err := e.Force(context.Background(), young.ID); err != nil {
			t.Fatal(err)
		}
		v.waitState(young.ID, wait, job.Completed)
	})
}
