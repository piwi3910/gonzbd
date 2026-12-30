package stats

import (
	"context"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/job"
)

// repairJob creates a job, walks it through the states and returns it as the observer sees it at
// the end. Its terminal row is dated at.
func (e *env) repairJob(t *testing.T, bytes int64, at time.Time, path ...job.State) job.Job {
	t.Helper()
	ctx := context.Background()
	jobs := job.NewRepo(e.st)
	j, err := jobs.Create(ctx, job.NewJob{Name: "x", Category: "tv", Bytes: bytes, NZB: []byte("<nzb/>")})
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range path {
		why := ""
		if job.RequiresExplanation(s) {
			why = "par2 repair failed: too much damage"
		}
		if err := jobs.Transition(ctx, j.ID, s, why); err != nil {
			t.Fatal(err)
		}
	}
	j.State, j.UpdatedAt = path[len(path)-1], at
	return j
}

var (
	viaRepair = []job.State{job.Queued, job.Downloading, job.Verifying, job.Repairing, job.Extracting, job.Finalizing, job.Completed}
	noRepair  = []job.State{job.Queued, job.Downloading, job.Finalizing, job.Completed}
	badRepair = []job.State{job.Queued, job.Downloading, job.Verifying, job.Repairing, job.Failed}
)

func (e *env) summary(t *testing.T) SummaryResult {
	t.Helper()
	s, err := e.svc.Summary(context.Background(), Range{From: "2026-12-01", To: "2026-12-31"})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// TestRepairSaveRecorded fails if a job that finished after a repair is not counted as saved, or
// if a job that never needed repair or one whose repair failed is.
func TestRepairSaveRecorded(t *testing.T) {
	e := newEnv(t)
	e.svc.Observe(e.repairJob(t, 4000, e.now, viaRepair...))
	e.svc.Observe(e.repairJob(t, 500, e.now, noRepair...))
	e.svc.Observe(e.repairJob(t, 900, e.now, badRepair...))
	e.flush()
	if s := e.summary(t); s.RepairsSaved != 1 || s.RepairedBytes != 4000 {
		t.Errorf("repairs saved %d (%d bytes), want 1 (4000)", s.RepairsSaved, s.RepairedBytes)
	}
}

// TestStatsSummaryRepairsSaved fails if /stats/summary does not count the saves of the chosen range
// only, on the day the job finished.
func TestStatsSummaryRepairsSaved(t *testing.T) {
	e := newEnv(t)
	e.svc.Observe(e.repairJob(t, 1000, e.now, viaRepair...))
	e.svc.Observe(e.repairJob(t, 2000, e.now.AddDate(0, 0, -20), viaRepair...))
	e.svc.Observe(e.repairJob(t, 4000, e.now.AddDate(0, 0, -40), viaRepair...))
	e.flush()
	s, err := e.svc.Summary(context.Background(), Range{From: "2026-12-01", To: "2026-12-31"})
	if err != nil {
		t.Fatal(err)
	}
	if s.RepairsSaved != 1 || s.RepairedBytes != 1000 {
		t.Errorf("December: %d saved (%d bytes), want 1 (1000)", s.RepairsSaved, s.RepairedBytes)
	}
	s, err = e.svc.Summary(context.Background(), Range{From: "2026-10-01", To: "2026-12-31"})
	if err != nil {
		t.Fatal(err)
	}
	if s.RepairsSaved != 3 || s.RepairedBytes != 7000 {
		t.Errorf("quarter: %d saved (%d bytes), want 3 (7000)", s.RepairsSaved, s.RepairedBytes)
	}
}

// TestRepairStatsPersist fails if the counts are lost when the service is rebuilt over the same
// store, or if a reset leaves any.
func TestRepairStatsPersist(t *testing.T) {
	e := newEnv(t)
	e.svc.Observe(e.repairJob(t, 1000, e.now, viaRepair...))
	e.flush()
	restarted := New(Options{Store: e.st, Now: func() time.Time { return e.now }})
	s, err := restarted.Summary(context.Background(), Range{From: "2026-12-01", To: "2026-12-31"})
	if err != nil {
		t.Fatal(err)
	}
	if s.RepairsSaved != 1 || s.RepairedBytes != 1000 {
		t.Fatalf("after a restart: %d saved (%d bytes)", s.RepairsSaved, s.RepairedBytes)
	}
	if err := restarted.Reset(context.Background()); err != nil {
		t.Fatal(err)
	}
	if n := e.count("stats_repair_save"); n != 0 {
		t.Errorf("%d repair rows after a reset", n)
	}
	if s := e.summary(t); s.RepairsSaved != 0 || s.RepairedBytes != 0 {
		t.Errorf("after a reset: %+v", s)
	}
}

// TestRepairSaveCountedOnce fails if a job that is run again (it failed after its repair and was
// retried, or its completion is observed again after a restart, on a later day) counts as a second
// save.
func TestRepairSaveCountedOnce(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	jobs := job.NewRepo(e.st)
	j := e.repairJob(t, 1000, e.now, job.Queued, job.Downloading, job.Verifying, job.Repairing, job.Extracting, job.Failed)
	e.svc.Observe(j)
	for _, s := range []job.State{job.Queued, job.Downloading, job.Verifying, job.Repairing, job.Extracting, job.Finalizing, job.Completed} {
		if err := jobs.Transition(ctx, j.ID, s, ""); err != nil {
			t.Fatal(err)
		}
	}
	done := j
	done.State = job.Completed
	e.svc.Observe(done)
	e.flush()
	// A restart forgets what was seen: the same completion arrives again, a day later.
	restarted := New(Options{Store: e.st, Now: func() time.Time { return e.now }})
	done.UpdatedAt = e.now.AddDate(0, 0, 1)
	restarted.Observe(done)
	if err := restarted.Flush(ctx); err != nil {
		t.Fatal(err)
	}
	if s := e.summary(t); s.RepairsSaved != 1 || s.RepairedBytes != 1000 {
		t.Errorf("after a re-run: %d saved (%d bytes), want 1 (1000)", s.RepairsSaved, s.RepairedBytes)
	}
	if n := e.count("stats_repair_save"); n != 1 {
		t.Errorf("%d rows, want 1", n)
	}
}

// A pruned day takes its repair rows with it.
func TestRepairSavePruned(t *testing.T) {
	e := newEnv(t)
	e.svc.Observe(e.repairJob(t, 1000, e.now.AddDate(-1, -2, 0), viaRepair...))
	e.svc.Observe(e.repairJob(t, 1000, e.now, viaRepair...))
	e.flush()
	if err := e.svc.Prune(context.Background()); err != nil {
		t.Fatal(err)
	}
	if n := e.count("stats_repair_save"); n != 1 {
		t.Errorf("%d rows after prune, want 1", n)
	}
}
