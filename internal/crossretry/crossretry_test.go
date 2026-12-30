package crossretry

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/piwi3910/gonzo/internal/categories"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/settings"
	"github.com/piwi3910/gonzo/internal/store"
)

type env struct {
	st   *store.Store
	jobs *job.Repo
	cats *categories.Repo
	set  *settings.Store
	svc  *Service
}

func newEnv(t *testing.T) *env {
	t.Helper()
	st, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	e := &env{st: st, jobs: job.NewRepo(st), cats: categories.NewRepo(st), set: settings.New(st)}
	e.svc = &Service{KV: e.set, Jobs: e.jobs, Categories: e.cats}
	return e
}

func (e *env) enable(t *testing.T, mut func(*Settings)) {
	t.Helper()
	s := Default()
	s.Enabled = true
	if mut != nil {
		mut(&s)
	}
	if err := Save(context.Background(), e.set, s); err != nil {
		t.Fatal(err)
	}
}

// failed makes a job that failed with reason.
func (e *env) failed(t *testing.T, n job.NewJob, reason job.ReasonCode) string {
	t.Helper()
	ctx := context.Background()
	if n.Name == "" {
		n.Name = "Show.S01E01"
	}
	j, err := e.jobs.Create(ctx, n)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.jobs.FailReason(ctx, j.ID, job.NewReason(reason), "failed"); err != nil {
		t.Fatal(err)
	}
	return j.ID
}

func (e *env) check(t *testing.T, id string) Verdict {
	t.Helper()
	v, err := e.svc.Check(context.Background(), id, 0)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// TestCrossProtocolRetryDefaults: the setting is off, nzb to torrent, one attempt until changed.
// Fails if Default turns the retry on or names other protocols.
func TestCrossProtocolRetryDefaults(t *testing.T) {
	d := Default()
	if d.Enabled || d.CompatJobs || d.MaxAttempts != 1 || len(d.From) != 1 || d.From[0] != "nzb" || len(d.To) != 1 || d.To[0] != "torrent" {
		t.Fatalf("default = %+v", d)
	}
	if err := d.Validate(); err != nil {
		t.Fatal(err)
	}
	e := newEnv(t)
	got, err := Load(context.Background(), e.set)
	if err != nil || got.Enabled {
		t.Fatalf("nothing stored: %+v %v", got, err)
	}
	// A damaged stored value never turns the retry on.
	if err := e.set.Set(context.Background(), Key, `{"enabled":true,"from":[],"to":[],"max_attempts":0}`); err != nil {
		t.Fatal(err)
	}
	if got, err = Load(context.Background(), e.set); err != nil || got.Enabled {
		t.Fatalf("damaged value: %+v %v", got, err)
	}
}

// TestCrossRetryEligibility: only a job that failed for good is eligible; a paused, cancelled,
// running or user-retried job is not.
// Fails if a reason outside the three groups is eligible, a job that is not in the failed state is
// eligible, or a job that left the failed state once is eligible when it fails again.
func TestCrossRetryEligibility(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	e.enable(t, nil)

	for _, r := range []job.ReasonCode{job.ReasonHealthCheck, job.ReasonCannotComplete, job.ReasonArticlesMissing, job.ReasonRepairShort,
		job.ReasonNZBGaps, job.ReasonPastRetention, job.ReasonNZBInvalid, job.ReasonNZBEmpty} {
		if v := e.check(t, e.failed(t, job.NewJob{}, r)); !v.Eligible || v.Code != CodeEligible || len(v.Targets) != 1 || v.Targets[0] != "torrent" {
			t.Errorf("%s: %+v, want eligible with the torrent target", r, v)
		}
	}
	for _, r := range []job.ReasonCode{job.ReasonDownloadDiskFull, job.ReasonPasswordWrong, job.ReasonServersDown, job.ReasonServerAuth,
		job.ReasonInterrupted, job.ReasonUnpackFailed, job.ReasonPluginRefused, job.ReasonDuplicate, job.ReasonUnknown} {
		if v := e.check(t, e.failed(t, job.NewJob{}, r)); v.Eligible || v.Code != CodeNotForGood {
			t.Errorf("%s: %+v, want not_for_good", r, v)
		}
	}

	// Paused, cancelled, queued and completed jobs.
	mk := func(to ...job.State) string {
		j, err := e.jobs.Create(ctx, job.NewJob{Name: "x"})
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range to {
			if err := e.jobs.Transition(ctx, j.ID, s, ""); err != nil {
				t.Fatal(err)
			}
		}
		return j.ID
	}
	for name, id := range map[string]string{"paused": mk(job.Queued, job.Paused), "cancelled": mk(job.Cancelled), "queued": mk(job.Queued)} {
		if v := e.check(t, id); v.Eligible || v.Code != CodeNotFailed {
			t.Errorf("%s job: %+v, want not_failed", name, v)
		}
	}

	// A job someone retried: it failed, was queued again, and failed again.
	id := e.failed(t, job.NewJob{}, job.ReasonArticlesMissing)
	if !e.check(t, id).Eligible {
		t.Fatal("the first failure must be eligible")
	}
	if err := e.jobs.Transition(ctx, id, job.Queued, ""); err != nil {
		t.Fatal(err)
	}
	if err := e.jobs.FailReason(ctx, id, job.NewReason(job.ReasonArticlesMissing), "failed again"); err != nil {
		t.Fatal(err)
	}
	if v := e.check(t, id); v.Eligible || v.Code != CodeUserRetried {
		t.Errorf("retried job: %+v, want user_retried", v)
	}

	// The protocol and the attempts.
	if v, err := e.svc.Check(ctx, e.failed(t, job.NewJob{}, job.ReasonArticlesMissing), 1); err != nil || v.Eligible || v.Code != CodeAttemptsReached {
		t.Errorf("one attempt of one: %+v %v, want attempts_reached", v, err)
	}
	e.enable(t, func(s *Settings) { s.From, s.To = []string{"torrent"}, []string{"nzb"} })
	if v := e.check(t, e.failed(t, job.NewJob{}, job.ReasonArticlesMissing)); v.Eligible || v.Code != CodeProtocolNotSet {
		t.Errorf("an NZB while only torrents are listed: %+v, want protocol_not_set", v)
	}
	if _, err := e.svc.Check(ctx, "nope", 0); !errors.Is(err, job.ErrNotFound) {
		t.Errorf("unknown job: %v", err)
	}
}

// TestCrossRetryCompatJobsOptIn: a job from the SABnzbd or qBittorrent API is eligible only when the
// setting says so.
// Fails if such a job is eligible with compat_jobs off, is refused with it on, or a job from the web
// app is refused with it off.
func TestCrossRetryCompatJobsOptIn(t *testing.T) {
	e := newEnv(t)
	sab := e.failed(t, job.NewJob{Origin: job.OriginSABnzbd, Client: "Sonarr", ViaAPI: true}, job.ReasonCannotComplete)
	qbit := e.failed(t, job.NewJob{Origin: job.OriginQBittorrent, ViaAPI: true}, job.ReasonCannotComplete)
	native := e.failed(t, job.NewJob{ViaAPI: true, Client: "script"}, job.ReasonCannotComplete)
	if o, err := e.jobs.Origin(context.Background(), sab); err != nil || o != job.OriginSABnzbd {
		t.Fatalf("origin = %q %v", o, err)
	}

	e.enable(t, nil)
	for name, id := range map[string]string{"sab": sab, "qbit": qbit} {
		if v := e.check(t, id); v.Eligible || v.Code != CodeCompatJob {
			t.Errorf("%s with compat_jobs off: %+v, want compat_job", name, v)
		}
	}
	if !e.check(t, native).Eligible {
		t.Error("a job added through the native API with a key is not a compatible-API job")
	}
	e.enable(t, func(s *Settings) { s.CompatJobs = true })
	for name, id := range map[string]string{"sab": sab, "qbit": qbit, "native": native} {
		if v := e.check(t, id); !v.Eligible {
			t.Errorf("%s with compat_jobs on: %+v, want eligible", name, v)
		}
	}
}

// TestCrossRetryCategoryOverride: a category can switch the retry off.
// Fails if a job of such a category is eligible, or one of another category is not.
func TestCrossRetryCategoryOverride(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	for _, c := range []categories.Category{
		{Name: "tv", PostProcess: categories.PPUnpackDelete, CrossRetryOff: true},
		{Name: "movies", PostProcess: categories.PPUnpackDelete},
	} {
		if err := e.cats.Put(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	if c, err := e.cats.Get(ctx, "tv"); err != nil || !c.CrossRetryOff {
		t.Fatalf("the flag was not stored: %+v %v", c, err)
	}
	e.enable(t, nil)
	if v := e.check(t, e.failed(t, job.NewJob{Category: "tv"}, job.ReasonArticlesMissing)); v.Eligible || v.Code != CodeCategoryOff {
		t.Errorf("tv: %+v, want category_off", v)
	}
	if v := e.check(t, e.failed(t, job.NewJob{Category: "movies"}, job.ReasonArticlesMissing)); !v.Eligible {
		t.Errorf("movies: %+v, want eligible", v)
	}
	// A category that was deleted after the job was added does not hold the job back.
	if v := e.check(t, e.failed(t, job.NewJob{Category: "gone"}, job.ReasonArticlesMissing)); !v.Eligible {
		t.Errorf("unknown category: %+v, want eligible", v)
	}
}

// TestCrossRetryOffChangesNothing: with the setting off a failing job goes through the path it always
// did: the rules answer off, whatever the job, and write nothing.
// Fails if the check with the setting off writes a row anywhere, reads the job, or answers eligible.
func TestCrossRetryOffChangesNothing(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	id := e.failed(t, job.NewJob{}, job.ReasonCannotComplete)
	snap := func() [3]int {
		var out [3]int
		for i, q := range []string{`SELECT COUNT(*) FROM job_history`, `SELECT COUNT(*) FROM job_origin`, `SELECT COUNT(*) FROM settings`} {
			if err := e.st.Read().QueryRow(q).Scan(&out[i]); err != nil {
				t.Fatal(err)
			}
		}
		return out
	}
	before := snap()
	e.svc.Jobs = failingJobs{}
	e.svc.Categories = nil
	for range 3 {
		if v, err := e.svc.Check(ctx, id, 0); err != nil || v.Eligible || v.Code != CodeOff {
			t.Fatalf("setting off: %+v %v", v, err)
		}
	}
	if after := snap(); after != before {
		t.Fatalf("rows changed: %v -> %v", before, after)
	}
	// The pure rules say the same without the service's shortcut.
	if v := Evaluate(Default(), Subject{State: job.Failed, Kind: job.KindNZB, Reason: job.ReasonCannotComplete}); v.Eligible || v.Code != CodeOff {
		t.Fatalf("Evaluate with the setting off: %+v", v)
	}
	j, err := e.jobs.Get(ctx, id)
	if err != nil || j.State != job.Failed || j.Reason.Code != job.ReasonCannotComplete {
		t.Fatalf("the failed job changed: %+v %v", j, err)
	}
	// Turned on, the same job is eligible: the off answer came from the setting alone.
	e.enable(t, nil)
	e.svc.Jobs, e.svc.Categories = e.jobs, e.cats
	if !e.check(t, id).Eligible {
		t.Fatal("not eligible with the setting on")
	}
}

type failingJobs struct{}

func (failingJobs) Get(context.Context, string) (job.Job, error) {
	return job.Job{}, errors.New("read")
}
func (failingJobs) Origin(context.Context, string) (string, error) {
	return "", errors.New("read")
}
func (failingJobs) LeftFailed(context.Context, string) (bool, error) {
	return false, errors.New("read")
}
