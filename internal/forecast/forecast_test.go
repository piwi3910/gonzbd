package forecast

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/store"
)

var now = time.Date(2026, 12, 12, 15, 30, 0, 0, time.UTC)

func ptr[T any](v T) *T { return &v }

func codes(f Forecast) []string {
	var cs []string
	for _, r := range f.Reasons {
		cs = append(cs, r.Code)
	}
	return cs
}

func reason(f Forecast, code string) *Reason {
	for i := range f.Reasons {
		if f.Reasons[i].Code == code {
			return &f.Reasons[i]
		}
	}
	return nil
}

// TestCompletionForecast: GONZBD-203. The forecast combines the health check
// sample, the PAR2 coverage against the missing share, the age of the NZB and
// the success the servers measured at that age, and says why.
// Fails if: a clean sample on a healthy NZB is not likely, a sample whose
// missing share PAR2 cannot cover is not unlikely, a share PAR2 covers twice
// over is not likely, a marginal one is not doubtful, the reasons lack the
// numbers a sentence needs, a very old NZB with poor measured rates passes a
// clean sample, or an NZB nothing is known about gets a verdict.
func TestCompletionForecast(t *testing.T) {
	ageOf := func(days int) time.Time { return now.AddDate(0, 0, -days) }
	good := []ServerRate{{ServerID: "a", Rate: 0.99, OK: true}}
	cases := []struct {
		name      string
		in        Input
		want      string
		wantCodes []string
	}{
		{"clean sample, par2, recent", Input{Sampled: 40, Complete: ptr(1.0), DataArticles: 1000, Par2Blocks: 100, Posted: ageOf(2), Rates: good},
			Likely, []string{ReasonSampleComplete, ReasonAgeRate}},
		{"clean sample, no par2", Input{Sampled: 12, Complete: ptr(1.0), DataArticles: 1000, Posted: ageOf(2), Rates: good},
			Likely, []string{ReasonPar2None, ReasonSampleComplete, ReasonAgeRate}},
		{"most of the sample missing, par2 small", Input{Sampled: 40, Complete: ptr(6.0 / 40), DataArticles: 1000, Par2Blocks: 80, Posted: ageOf(30)},
			Unlikely, []string{ReasonSampleMissing, ReasonPar2Short}},
		{"par2 covers it twice over", Input{Sampled: 40, Complete: ptr(38.0 / 40), DataArticles: 1000, Par2Blocks: 200, Posted: ageOf(30)},
			Likely, []string{ReasonSampleMissing, ReasonPar2Covers}},
		{"par2 barely covers it", Input{Sampled: 40, Complete: ptr(38.0 / 40), DataArticles: 1000, Par2Blocks: 60, Posted: ageOf(30)},
			Doubtful, []string{ReasonSampleMissing, ReasonPar2Covers}},
		{"a little missing, par2 too small but sample is small", Input{Sampled: 12, Complete: ptr(11.0 / 12), DataArticles: 1000, Par2Blocks: 50},
			Doubtful, []string{ReasonSampleMissing, ReasonPar2Short}},
		{"missing and no par2", Input{Sampled: 40, Complete: ptr(35.0 / 40), DataArticles: 1000},
			Unlikely, []string{ReasonSampleMissing, ReasonPar2None}},
		{"clean sample, old, poor rates", Input{Sampled: 12, Complete: ptr(1.0), DataArticles: 1000, Par2Blocks: 100, Posted: ageOf(3300), Rates: []ServerRate{{ServerID: "a", Rate: 0.61, OK: true}}},
			Doubtful, []string{ReasonAgeRate, ReasonSampleComplete}},
		{"no sample, poor rates at that age, no par2", Input{Posted: ageOf(3300), Rates: []ServerRate{{ServerID: "a", Rate: 0.61, OK: true}}},
			Unlikely, []string{ReasonSampleUnavailable, ReasonAgeRate, ReasonPar2None}},
		{"deliberately not sampled says so", Input{NotSampled: true, Posted: ageOf(3), DataArticles: 100, Par2Blocks: 10, Rates: good},
			Likely, []string{ReasonNotSampled, ReasonAgeRate}},
		{"no sample, rates fine", Input{Posted: ageOf(3), DataArticles: 100, Par2Blocks: 10, Rates: good},
			Likely, []string{ReasonSampleUnavailable, ReasonAgeRate}},
		{"no sample, no rates, old", Input{Posted: ageOf(3300)},
			Unknown, []string{ReasonSampleUnavailable, ReasonPar2None, ReasonAgeOld, ReasonNoEvidence}},
		// The production case: no sample, age rate 98.3 %, PAR2 volumes present but their names give no block count.
		{"no sample, par2 count unknown, 1.7 % lost at that age", Input{Par2Unknown: true, DataArticles: 1000, Posted: ageOf(1666), Rates: []ServerRate{{ServerID: "a", Rate: 0.983, OK: true}}},
			Likely, []string{ReasonSampleUnavailable, ReasonPar2Unknown, ReasonAgeRate}},
		{"no sample, par2 count known zero, same age", Input{DataArticles: 1000, Posted: ageOf(1666), Rates: []ServerRate{{ServerID: "a", Rate: 0.983, OK: true}}},
			Doubtful, []string{ReasonSampleUnavailable, ReasonPar2None, ReasonAgeRate}},
		{"clean sample, par2 count unknown", Input{Sampled: 12, Complete: ptr(1.0), DataArticles: 1000, Par2Unknown: true, Posted: ageOf(2), Rates: good},
			Likely, []string{ReasonSampleComplete, ReasonPar2Unknown, ReasonAgeRate}},
		{"some missing, par2 count unknown, assumed 5 % covers 1/40", Input{Sampled: 40, Complete: ptr(39.0 / 40), DataArticles: 1000, Par2Unknown: true},
			Likely, []string{ReasonSampleMissing, ReasonPar2Unknown}},
		{"much missing, par2 count unknown is still unlikely", Input{Sampled: 40, Complete: ptr(20.0 / 40), DataArticles: 1000, Par2Unknown: true},
			Unlikely, []string{ReasonSampleMissing, ReasonPar2Unknown}},
		{"nothing at all", Input{},
			Unknown, []string{ReasonSampleUnavailable, ReasonPar2None, ReasonNoEvidence}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tc.in.Now = now
			f := Compute(tc.in)
			if f.Class != tc.want {
				t.Errorf("class %s, want %s (reasons %v)", f.Class, tc.want, codes(f))
			}
			got := codes(f)
			slices.Sort(got)
			want := slices.Clone(tc.wantCodes)
			slices.Sort(want)
			if !slices.Equal(got, want) {
				t.Errorf("reasons %v, want %v", codes(f), tc.wantCodes)
			}
		})
	}

	t.Run("reasons carry the figures a sentence needs", func(t *testing.T) {
		f := Compute(Input{Sampled: 40, Complete: ptr(6.0 / 40), DataArticles: 1000, Par2Blocks: 80, Posted: ageOf(3300), Now: now,
			Rates: []ServerRate{{ServerID: "a", Rate: 0.61, OK: true}}})
		if r := reason(f, ReasonSampleMissing); r == nil || r.Params["missing"] != 34 || r.Params["sampled"] != 40 {
			t.Errorf("sample_missing %+v, want 34 of 40", r)
		}
		if r := reason(f, ReasonPar2Short); r == nil || r.Params["coverage_pct"] != 8.0 || r.Params["missing_pct"] != 85.0 {
			t.Errorf("par2_short %+v, want 8%% covered, 85%% missing", r)
		}
		if r := reason(f, ReasonAgeRate); r == nil || r.Params["age_days"] != 3300 || r.Params["rate_pct"] != 61.0 {
			t.Errorf("age_rate %+v, want 3300 days, 61%%", r)
		}
		if f.Reasons[0].Severity != SevBad {
			t.Errorf("the first reason is %s, the worst should come first", f.Reasons[0].Severity)
		}
	})

	t.Run("rates combine over the servers with evidence", func(t *testing.T) {
		r, ok := CombineRates([]ServerRate{{Rate: 0.6, OK: true}, {Rate: 0.5, OK: true}, {Rate: 0.1, OK: false}})
		if !ok || r < 0.799 || r > 0.801 {
			t.Errorf("combined %v %v, want 0.8: an article is lost only when every server lacks it", r, ok)
		}
		if _, ok := CombineRates([]ServerRate{{Rate: 0.9}}); ok {
			t.Error("a server without evidence counted")
		}
	})
}

type fx struct {
	st  *store.Store
	jr  *job.Repo
	svc *Service
	now time.Time
}

func newFx(t *testing.T) *fx {
	t.Helper()
	st, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "f.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	x := &fx{st: st, jr: job.NewRepo(st), now: now}
	x.svc = New(st, func() time.Time { return x.now }, nil)
	return x
}

// forecastJob adds a job and records a forecast of the class for it.
func (x *fx) forecastJob(t *testing.T, class string) string {
	t.Helper()
	j, err := x.jr.Create(context.Background(), job.NewJob{Name: "j-" + class, NZB: []byte("<nzb/>")})
	if err != nil {
		t.Fatal(err)
	}
	if err := x.jr.Transition(context.Background(), j.ID, job.Queued, ""); err != nil {
		t.Fatal(err)
	}
	f := Forecast{Class: class, Reasons: []Reason{{Code: ReasonNoEvidence, Severity: SevInfo}}, CreatedAt: x.now}
	if err := x.svc.Save(context.Background(), j.ID, f); err != nil {
		t.Fatal(err)
	}
	return j.ID
}

func (x *fx) end(t *testing.T, id string, to job.State) {
	t.Helper()
	ctx := context.Background()
	if err := x.jr.Transition(ctx, id, job.Downloading, ""); err != nil {
		t.Fatal(err)
	}
	var err error
	switch to {
	case job.Failed:
		err = x.jr.Fail(ctx, id, job.CodeArticlesMissing, "missing")
	case job.Cancelled:
		err = x.jr.Cancel(ctx, id)
	default:
		if err = x.jr.Transition(ctx, id, job.Finalizing, ""); err == nil {
			err = x.jr.Transition(ctx, id, job.Completed, "")
		}
	}
	if err != nil {
		t.Fatal(err)
	}
}

// TestForecastAccuracy: GONZBD-203. A forecast is kept with its job; when the
// job ends its outcome is recorded, and the accuracy per class is a confusion
// table and a series over time that leave cancelled and running jobs out of
// the rates.
// Fails if: a forecast is lost or not found by its job, an outcome lands on the
// wrong class, a retried job keeps its first outcome, a cancelled job counts as
// a miss, the table is not by class and outcome, the rates are wrong, a period
// is ignored, or a restart loses outcomes of jobs that ended while the app was
// not watching.
func TestForecastAccuracy(t *testing.T) {
	ctx := context.Background()
	x := newFx(t)
	if _, err := x.svc.Get(ctx, "nope"); !errors.Is(err, ErrNone) {
		t.Fatalf("Get of an unknown job: %v, want ErrNone", err)
	}

	likelyOK1 := x.forecastJob(t, Likely)
	likelyOK2 := x.forecastJob(t, Likely)
	likelyBad := x.forecastJob(t, Likely)
	unlikelyBad := x.forecastJob(t, Unlikely)
	unlikelyOK := x.forecastJob(t, Unlikely)
	doubtfulCancelled := x.forecastJob(t, Doubtful)
	running := x.forecastJob(t, Likely)

	rec, err := x.svc.Get(ctx, likelyOK1)
	if err != nil || rec.Class != Likely || rec.Outcome != "" || len(rec.Reasons) != 1 || rec.Reasons[0].Code != ReasonNoEvidence {
		t.Fatalf("recorded forecast %+v %v", rec, err)
	}

	// Outcomes arrive through the observer, as they do in the app.
	runCtx, stop := context.WithCancel(ctx)
	done := make(chan struct{})
	x.jr.OnChange(x.svc.Observe)
	go func() { _ = x.svc.Run(runCtx); close(done) }()
	for id, to := range map[string]job.State{
		likelyOK1: job.Completed, likelyOK2: job.Completed, likelyBad: job.Failed,
		unlikelyBad: job.Failed, unlikelyOK: job.Completed, doubtfulCancelled: job.Cancelled,
	} {
		x.end(t, id, to)
	}
	// The observer handles the events in the order they arrive, which is the
	// random order of the map above: wait for every one, not for two of them.
	waitFor(t, "the outcomes", func() bool {
		for _, id := range []string{likelyOK1, likelyOK2, likelyBad, unlikelyBad, unlikelyOK, doubtfulCancelled} {
			if r, _ := x.svc.Get(ctx, id); r.Outcome == "" {
				return false
			}
		}
		return true
	})
	stop()
	<-done

	acc, err := x.svc.Accuracy(ctx, Range{From: now.Format(time.DateOnly), To: now.Format(time.DateOnly)})
	if err != nil {
		t.Fatal(err)
	}
	cell := func(class string) Cell {
		for _, c := range acc.Confusion {
			if c.Class == class {
				return c
			}
		}
		t.Fatalf("no row for %s", class)
		return Cell{}
	}
	if c := cell(Likely); c.Completed != 2 || c.Failed != 1 || c.Pending != 1 || c.Cancelled != 0 {
		t.Errorf("likely %+v, want 2 completed, 1 failed, 1 running", c)
	}
	if c := cell(Unlikely); c.Completed != 1 || c.Failed != 1 {
		t.Errorf("unlikely %+v, want 1 completed, 1 failed", c)
	}
	if c := cell(Doubtful); c.Cancelled != 1 || c.Completed+c.Failed != 0 {
		t.Errorf("doubtful %+v, want 1 cancelled", c)
	}
	if acc.LikelyCompleted == nil || *acc.LikelyCompleted < 0.666 || *acc.LikelyCompleted > 0.667 {
		t.Errorf("likely completed %v, want 2 of 3", acc.LikelyCompleted)
	}
	if acc.UnlikelyFailed == nil || *acc.UnlikelyFailed != 0.5 {
		t.Errorf("unlikely failed %v, want 1 of 2", acc.UnlikelyFailed)
	}
	if acc.Ended != 5 {
		t.Errorf("ended %d, want 5 (a cancelled job is not a verdict on the forecast)", acc.Ended)
	}
	if len(acc.Series) != 1 || acc.Series[0].Completed[Likely] != 2 || acc.Series[0].Failed[Unlikely] != 1 {
		t.Errorf("series %+v", acc.Series)
	}
	if r, _ := x.svc.Get(ctx, running); r.Outcome != "" {
		t.Errorf("a running job has outcome %q", r.Outcome)
	}

	t.Run("a period", func(t *testing.T) {
		other, err := x.svc.Accuracy(ctx, Range{From: "2026-01-01", To: "2026-01-31"})
		if err != nil || other.Ended != 0 || len(other.Series) != 0 {
			t.Errorf("another month: %+v %v", other, err)
		}
		if _, err := x.svc.Accuracy(ctx, Range{From: "2026-12-12", To: "2026-12-01"}); err == nil {
			t.Error("a backwards range was accepted")
		}
	})

	t.Run("a job that ends while nobody watches is settled at start", func(t *testing.T) {
		if err := x.jr.Transition(ctx, running, job.Downloading, ""); err != nil {
			t.Fatal(err)
		}
		if err := x.jr.Fail(ctx, running, job.CodeArticlesMissing, "missing"); err != nil {
			t.Fatal(err)
		}
		if r, _ := x.svc.Get(ctx, running); r.Outcome != "" {
			t.Fatalf("outcome %q before the reconcile: the observer was stopped", r.Outcome)
		}
		if err := x.svc.Reconcile(ctx); err != nil {
			t.Fatal(err)
		}
		if r, _ := x.svc.Get(ctx, running); r.Outcome != OutcomeFailed || r.FinishedAt == nil {
			t.Errorf("after the reconcile %+v, want failed with a finish time", r)
		}
	})

	t.Run("a forecast saved after the job ended gets the outcome", func(t *testing.T) {
		id := x.forecastJob(t, Likely)
		x.end(t, id, job.Completed)
		if err := x.svc.Reconcile(ctx); err != nil {
			t.Fatal(err)
		}
		if err := x.svc.Save(ctx, id, Forecast{Class: Doubtful, CreatedAt: x.now}); err != nil {
			t.Fatal(err)
		}
		if r, _ := x.svc.Get(ctx, id); r.Class != Doubtful || r.Outcome != OutcomeCompleted {
			t.Errorf("%+v, want the new class with the outcome kept", r)
		}
	})

	t.Run("old forecasts are pruned", func(t *testing.T) {
		x.now = now.AddDate(0, RetentionMonths+1, 0)
		if err := x.svc.Prune(ctx); err != nil {
			t.Fatal(err)
		}
		if _, err := x.svc.Get(ctx, likelyOK1); !errors.Is(err, ErrNone) {
			t.Errorf("a forecast past the retention is kept: %v", err)
		}
	})
}

func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// TestNoSampleMeansSampledZero: when no server could be asked the forecast
// does not claim articles were sampled.
// Fails if: Sampled carries the number of articles picked while none was asked.
func TestNoSampleMeansSampledZero(t *testing.T) {
	f := Compute(Input{Sampled: 642, DataArticles: 642, Now: time.Now()})
	if f.Sampled != 0 || f.MissingShare != nil {
		t.Fatalf("sampled %d, want 0 when no server answered", f.Sampled)
	}
}

// TestPartialEvidenceIsNoVerdict: a rate resting on one server while the others
// have no evidence yet (here from a taken-down NZB: 0 %) is a lower bound and
// must not make a job unlikely or doubtful.
// Fails if: the rate of the one server with evidence is read as the rate of all.
func TestPartialEvidenceIsNoVerdict(t *testing.T) {
	now := time.Now()
	f := Compute(Input{
		DataArticles: 1000, Posted: now.AddDate(0, 0, -19), Now: now,
		Rates: []ServerRate{{ServerID: "a", Rate: 0, OK: true}, {ServerID: "b", OK: false}, {ServerID: "c", OK: false}},
	})
	if f.Class != Unknown || f.AgeRate != nil {
		t.Fatalf("class %s age rate %v, want unknown without a rate", f.Class, f.AgeRate)
	}
	// A good lower bound is still good news.
	f = Compute(Input{
		DataArticles: 1000, Posted: now.AddDate(0, 0, -19), Now: now,
		Rates: []ServerRate{{ServerID: "a", Rate: 0.999, OK: true}, {ServerID: "b", OK: false}},
	})
	if f.Class != Likely {
		t.Fatalf("class %s, want likely", f.Class)
	}
}

// TestAvailabilityPerArticle: two servers hold 70 % and 30 % of the articles,
// between them all of them. The per-article availability (1) is used and not
// the independence estimate of the per-server rates (0.79).
// Fails if: the per-server rates are combined although an availability is given.
func TestAvailabilityPerArticle(t *testing.T) {
	now := time.Now()
	one := 1.0
	f := Compute(Input{
		DataArticles: 1000, Posted: now.AddDate(0, 0, -19), Now: now, Availability: &one,
		Rates: []ServerRate{{ServerID: "a", Rate: 0.7, OK: true}, {ServerID: "b", Rate: 0.3, OK: true}},
	})
	if f.Class != Likely || f.AgeRate == nil || *f.AgeRate != 1 {
		t.Fatalf("class %s age rate %v, want likely at 1", f.Class, f.AgeRate)
	}
	// Without it the independence assumption gives 1 - 0.3*0.7.
	r, _ := CombineRates([]ServerRate{{Rate: 0.7, OK: true}, {Rate: 0.3, OK: true}})
	if r < 0.789 || r > 0.791 {
		t.Fatalf("combined %v", r)
	}
}

// TestUnknownPar2CoverageIsNotZero: a job whose recovery volumes carry no
// block count in their names ("x.vol-01.par2") is not reported as having no PAR2.
// Fails if: the forecast says par2_none for it, reports a coverage of zero as
// a measure without flagging it unknown, or a counted block total is ignored
// in favour of the assumption.
func TestUnknownPar2CoverageIsNotZero(t *testing.T) {
	f := Compute(Input{Par2Unknown: true, DataArticles: 1000, Now: now})
	if !f.Par2Unknown || reason(f, ReasonPar2None) != nil || reason(f, ReasonPar2Unknown) == nil {
		t.Errorf("unknown coverage: %+v", f)
	}
	g := Compute(Input{Par2Unknown: true, Par2Blocks: 100, DataArticles: 1000, Now: now})
	if g.Par2Unknown || g.Par2Coverage != 0.1 || reason(g, ReasonPar2Unknown) != nil {
		t.Errorf("counted blocks must win over the unknown flag: %+v", g)
	}
}
