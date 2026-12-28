package engine

import (
	"context"
	"io"
	"maps"
	"sync/atomic"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/dl"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/nntptest"
	"github.com/piwi3910/gonzo/internal/owner"
)

const jobLimitCap = 1 << 20

func setJobLimit(t *testing.T, v *env, id string, bps int64) {
	t.Helper()
	if err := v.repo.Update(context.Background(), id, job.Update{SpeedLimit: &bps}); err != nil {
		t.Fatal(err)
	}
}

// measureRate returns the decoded bytes per second written over d, after a
// warm-up in which the first write must have happened.
func measureRate(t *testing.T, bytes, n *atomic.Int64, d time.Duration) float64 {
	t.Helper()
	waitFor(t, wait, "first write", func() bool { return n.Load() > 0 })
	time.Sleep(500 * time.Millisecond)
	b0, t0 := bytes.Load(), time.Now()
	time.Sleep(d)
	return float64(bytes.Load()-b0) / time.Since(t0).Seconds()
}

func limitedEngine(v *env, mod func(*Options)) (*Engine, *atomic.Int64, *atomic.Int64) {
	var bytes, n atomic.Int64
	e := v.engine(mod)
	e.wrapWriter = func(w io.WriterAt) io.WriterAt { return countingWriter{w: w, bytes: &bytes, n: &n} }
	return e, &bytes, &n
}

// TestJobSpeedLimit: GONZBD-252. A job's own limit holds the job to that rate;
// under a lower global or category limit the lower one holds (the effective
// rate is the minimum); a change reaches the running job within a second.
// Fails if: the job bucket is bypassed or charges the wrong byte count, the
// global or category limit stops applying to a limited job, or the limit is
// read once at the start of the job.
func TestJobSpeedLimit(t *testing.T) {
	if testing.Short() {
		t.Skip("takes about 20 seconds")
	}
	const window = 3 * time.Second
	within := func(t *testing.T, got, want float64) {
		t.Helper()
		if got > want*1.2 || got < want*0.7 {
			t.Fatalf("rate %.0f B/s, want about %.0f", got, want)
		}
	}
	setup := func(t *testing.T, seed int64, jobCap int64, mod func(*Options)) (*env, job.Job, *atomic.Int64, *atomic.Int64, *Engine) {
		v := newEnv(t)
		rel := bandwidthRelease(seed, 60)
		oneServer(v, t, rel, nntptest.Options{}, 3)
		j, err := v.repo.Create(context.Background(), job.NewJob{Name: "limited", NZB: rel.NZB, Category: "slow"})
		if err != nil {
			t.Fatal(err)
		}
		v.advance(j.ID, job.Queued)
		setJobLimit(t, v, j.ID, jobCap)
		e, b, n := limitedEngine(v, mod)
		return v, j, b, n, e
	}
	cats := func(catCap int64) func(*Options) {
		return func(o *Options) {
			o.CategoryPolicies = func(context.Context) map[string]CategoryPolicy {
				return map[string]CategoryPolicy{"slow": {SpeedCap: catCap, Order: 1}}
			}
		}
	}
	t.Run("job limit alone", func(t *testing.T) {
		v, _, b, n, e := setup(t, 51, jobLimitCap, nil)
		v.start(e)
		within(t, measureRate(t, b, n, window), jobLimitCap)
	})
	t.Run("lower global limit holds", func(t *testing.T) {
		v, _, b, n, e := setup(t, 52, 4*jobLimitCap, nil)
		e.SetBandwidthLimit(jobLimitCap)
		v.start(e)
		within(t, measureRate(t, b, n, window), jobLimitCap)
	})
	t.Run("lower category limit holds", func(t *testing.T) {
		v, _, b, n, e := setup(t, 53, 4*jobLimitCap, cats(jobLimitCap))
		v.start(e)
		within(t, measureRate(t, b, n, window), jobLimitCap)
	})
	t.Run("lower job limit holds under higher global and category limits", func(t *testing.T) {
		v, _, b, n, e := setup(t, 54, jobLimitCap, cats(8*jobLimitCap))
		e.SetBandwidthLimit(8 * jobLimitCap)
		v.start(e)
		within(t, measureRate(t, b, n, window), jobLimitCap)
	})
	t.Run("a change reaches the running job", func(t *testing.T) {
		v, j, b, n, e := setup(t, 55, jobLimitCap, nil)
		v.start(e)
		within(t, measureRate(t, b, n, 2*time.Second), jobLimitCap)
		setJobLimit(t, v, j.ID, 4*jobLimitCap)
		time.Sleep(time.Second)
		within(t, measureRate(t, b, n, 2*time.Second), 4*jobLimitCap)
		setJobLimit(t, v, j.ID, jobLimitCap)
		time.Sleep(time.Second)
		within(t, measureRate(t, b, n, 2*time.Second), jobLimitCap)
	})
}

// TestJobSpeedLimitRestart: GONZBD-252. The limit is stored with the job: after
// the engine stops and the database is reopened, the job downloads at the same
// limit.
// Fails if: the limit is only kept in memory, or not read when a job resumes.
func TestJobSpeedLimitRestart(t *testing.T) {
	if testing.Short() {
		t.Skip("takes about 10 seconds")
	}
	v := newEnv(t)
	rel := bandwidthRelease(56, 40)
	oneServer(v, t, rel, nntptest.Options{}, 3)
	j := v.submit("restart", rel)
	setJobLimit(t, v, j.ID, jobLimitCap)
	e1, b, n := limitedEngine(v, nil)
	stop := v.start(e1)
	if r := measureRate(t, b, n, 2*time.Second); r > jobLimitCap*1.2 {
		t.Fatalf("before the restart %.0f B/s", r)
	}
	stop()
	v.reopen()
	if got := v.state(j.ID).SpeedLimit; got != jobLimitCap {
		t.Fatalf("limit after reopening the database %d, want %d", got, jobLimitCap)
	}
	e2, b2, n2 := limitedEngine(v, nil)
	v.start(e2)
	if r := measureRate(t, b2, n2, 3*time.Second); r > jobLimitCap*1.2 || r < jobLimitCap*0.7 {
		t.Fatalf("after the restart %.0f B/s, want about %d", r, jobLimitCap)
	}
}

// TestLimitedJobLeavesConnections: GONZBD-252. A job held back by its own limit
// leaves its connections idle, and the next job in the queue uses them through
// the work-conserving rules: it starts although only one job is allowed at a
// time, finishes while the first still downloads, and together the two jobs
// move bytes at about the rate an unlimited job reaches alone.
//
// The rate is measured from the moment job B starts downloading. B starts only
// after the server's connections sat idle for IdleSpillAfter, a wait the
// scheduler restarts whenever job A happens to fill every slot; on a slow
// runner that took a second (2.45 s against 1.22 s alone). That wait is checked
// on its own (B starts within IdleSpillAfter plus 2 s) and is not counted as
// time the two jobs moved bytes in.
// Fails if: a limited job keeps its connection slots or memory share while it
// waits for its rate, counts against "jobs downloaded at once" while held back,
// or the idle connections are not handed to the next job.
func TestLimitedJobLeavesConnections(t *testing.T) {
	if testing.Short() {
		t.Skip("takes about 20 seconds")
	}
	const slots, latency = 4, 20 * time.Millisecond
	relA, relB := bandwidthRelease(57, 60), bandwidthRelease(58, 20)
	servers := func(v *env, t *testing.T) {
		srv := nntptest.NewServer(t, nntptest.Options{Articles: mergeArticles(relA, relB), Latency: latency})
		v.servers.set(dl.Server{ID: "s1", Name: "s1", Slots: slots, Fetcher: newConnFetcher(t, srv.Addr(), slots)})
	}

	// What the unlimited second job takes alone.
	v0 := newEnv(t)
	servers(v0, t)
	b0 := v0.submit("alone", relB)
	e0, _, _ := limitedEngine(v0, func(o *Options) { o.IdleSpillAfter = 300 * time.Millisecond })
	start0 := time.Now()
	v0.start(e0)
	v0.waitState(b0.ID, wait, job.Completed)
	alone := time.Since(start0)

	v := newEnv(t)
	servers(v, t)
	a := v.submit("limited", relA)
	setJobLimit(t, v, a.ID, jobLimitCap)
	b := v.submit("behind", relB)
	const spillAfter = 300 * time.Millisecond
	e, bytes, _ := limitedEngine(v, func(o *Options) { o.IdleSpillAfter = spillAfter })
	start := time.Now()
	v.start(e)
	// B's start: the moment it leaves the queue, and the bytes written by then (A's).
	var bStart time.Time
	var bytesAtStart int64
	waitFor(t, wait, "job B to start", func() bool {
		if v.state(b.ID).State == job.Queued {
			return false
		}
		bStart, bytesAtStart = time.Now(), bytes.Load()
		return true
	})
	if d := bStart.Sub(start); d > spillAfter+2*time.Second {
		t.Fatalf("job B started %v after A: the idle connections did not go to it", d)
	}
	v.waitState(b.ID, wait, job.Completed)
	both := time.Since(bStart)
	if got := v.state(a.ID).State; got != job.Downloading {
		t.Fatalf("job A is %s when B completed, want it still downloading under its limit", got)
	}
	// Job B downloads in about its own time once it runs.
	if both > alone*3/2+time.Second {
		t.Fatalf("job B took %v behind a limited job against %v alone: the idle connections did not go to it", both, alone)
	}
	// All bytes written while B ran, job A's share included.
	rateAlone := float64(20<<20) / alone.Seconds()
	rateBoth := float64(bytes.Load()-bytesAtStart) / both.Seconds()
	t.Logf("alone %v at %.0f B/s; B started %v after A and ran %v, the two at %.0f B/s", alone, rateAlone, bStart.Sub(start), both, rateBoth)
	if rateBoth < rateAlone*0.6 {
		t.Fatalf("the two jobs moved %.0f B/s, an unlimited job alone %.0f B/s", rateBoth, rateAlone)
	}
	if a := v.state(a.ID); a.State != job.Downloading {
		t.Fatalf("job A is %s", a.State)
	}
}

// TestLimitedJobCountsAgainstItsOwnersLimit: GONZBD-252 with GONZBD-242. A job held back by its
// own speed limit stops counting against "jobs downloaded at once" for the whole app (its idle
// connections go to the next job), but it still counts against the jobs-at-once limit of its
// owner: a user cannot start more jobs than its limit by slowing the first ones down.
// Fails if: the owner's second job starts behind its throttled first job, or the throttled job
// keeps the other user's job from using the connections it leaves idle.
func TestLimitedJobCountsAgainstItsOwnersLimit(t *testing.T) {
	if testing.Short() {
		t.Skip("takes about 20 seconds")
	}
	const slots = 4
	relA, relA2, relB := bandwidthRelease(61, 60), bandwidthRelease(62, 5), bandwidthRelease(63, 5)
	all := mergeArticles(relA, relA2)
	maps.Copy(all, relB.Articles)
	v := newEnv(t)
	srv := nntptest.NewServer(t, nntptest.Options{Articles: all, Latency: 20 * time.Millisecond})
	v.servers.set(dl.Server{ID: "s1", Name: "s1", Slots: slots, Fetcher: newConnFetcher(t, srv.Addr(), slots)})
	mk := func(name string, rel nntptest.Release, o int64) job.Job {
		j, err := v.repo.Create(owner.With(context.Background(), owner.Actor{ID: o}), job.NewJob{Name: name, NZB: rel.NZB})
		if err != nil {
			t.Fatal(err)
		}
		v.advance(j.ID, job.Queued)
		return j
	}
	a, a2, b := mk("alice-limited", relA, 1), mk("alice-next", relA2, 1), mk("bob", relB, 2)
	setJobLimit(t, v, a.ID, jobLimitCap)
	oneAtOnce := AdmitFunc{Name: "user_limit", Fn: func(j job.Job, s *AdmitSnapshot) (bool, string) {
		return s.RunningByOwner[j.OwnerID] < 1, "one job at once for this user"
	}}
	e, _, _ := limitedEngine(v, func(o *Options) {
		o.IdleSpillAfter = 300 * time.Millisecond
		o.Admitters = append(o.Admitters, oneAtOnce)
	})
	v.start(e)
	if d := v.waitState(b.ID, wait, job.Completed, job.Failed); d.State != job.Completed {
		t.Fatalf("bob's job: %s %q, want it done on the connections alice's limited job leaves idle", d.State, d.Explanation)
	}
	if got := v.state(a.ID).State; got != job.Downloading {
		t.Fatalf("alice's limited job is %s, want it still downloading", got)
	}
	if got := v.state(a2.ID).State; got != job.Queued {
		t.Fatalf("alice's second job is %s, want it queued behind her limited job (her limit of one at once)", got)
	}
	if h, held := e.HeldBy(v.state(a2.ID)); !held || h.Kind != "user_limit" {
		t.Errorf("held by %+v %v, want user_limit", h, held)
	}
}
