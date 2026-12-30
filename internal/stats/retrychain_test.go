package stats

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/owner"
)

// TestStatsCountsRecoveredChain (GONZBD-320): a download that failed and was recovered by a retry in
// another protocol counts once, as recovered, not as a failure plus a success. The summary and the
// categories agree, and a failure that was not retried stays a failure.
// Fails if the chain is counted as one failed and one succeeded job, if recovered jobs do not count
// toward the success rate, or if a recovered count above the failures drives a count below zero.
func TestStatsCountsRecoveredChain(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	at := e.now
	// The chain: a (failed) was retried as b (completed). c completed alone, d failed alone.
	e.svc.Observe(finished("a", job.Failed, "tv", 0, time.Minute, at, "missing articles"))
	e.svc.Observe(finished("b", job.Completed, "tv", 1000, time.Minute, at, ""))
	e.svc.Observe(finished("c", job.Completed, "tv", 500, time.Minute, at, ""))
	e.svc.Observe(finished("d", job.Failed, "tv", 0, time.Minute, at, "missing articles"))
	if err := e.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO cross_retry(job_id, target, state, new_job_id, created_at) VALUES ('a', 'torrent', 'added', 'b', 0)`)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	e.flush()

	r := Range{From: at.Format(DayFmt), To: at.Format(DayFmt)}
	sum, err := e.svc.Summary(ctx, r)
	if err != nil {
		t.Fatal(err)
	}
	if sum.Succeeded != 1 || sum.Failed != 1 || sum.Recovered != 1 || sum.Jobs != 3 {
		t.Fatalf("summary = succeeded %d, failed %d, recovered %d, jobs %d; want 1, 1, 1, 3", sum.Succeeded, sum.Failed, sum.Recovered, sum.Jobs)
	}
	if sum.SuccessRate == nil || *sum.SuccessRate < 0.66 || *sum.SuccessRate > 0.67 {
		t.Errorf("success rate = %v, want 2/3", sum.SuccessRate)
	}
	cats, err := e.svc.Categories(ctx, r)
	if err != nil || len(cats.Categories) != 1 {
		t.Fatalf("categories = %+v, %v", cats, err)
	}
	if c := cats.Categories[0]; c.Succeeded != 1 || c.Failed != 1 || c.Recovered != 1 || c.Jobs != 3 {
		t.Errorf("category = %+v, want the same counts", c)
	}

	// The failure was on an earlier day than the recovery: nothing goes below zero.
	if got, ok, rec := chainCounts(1, 0, 0, 1); got != 1 || ok != 0 || rec != 0 {
		t.Errorf("chainCounts(1, 0, 0, 1) = %d, %d, %d; want 1, 0, 0", got, ok, rec)
	}
}

// TestStatsCountsRecoveredChainOwned: the figures of a scoped user, read from the jobs table, count a
// chain once too.
// Fails if the owned summary or categories still count the chain as a failure and a success.
func TestStatsCountsRecoveredChainOwned(t *testing.T) {
	e := newEnv(t)
	repo := job.NewRepo(e.st)
	uctx := owner.With(context.Background(), owner.Actor{ID: 7, Scoped: true})
	a, err := repo.Create(uctx, job.NewJob{Name: "a"})
	if err != nil {
		t.Fatal(err)
	}
	b, err := repo.Create(uctx, job.NewJob{Name: "b"})
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.FailReason(uctx, a.ID, job.NewReason(job.ReasonArticlesMissing), "failed"); err != nil {
		t.Fatal(err)
	}
	if err := e.st.Tx(uctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(uctx, `UPDATE jobs SET state = 'completed' WHERE id = ?`, b.ID); err != nil {
			return err
		}
		_, err := tx.ExecContext(uctx, `INSERT INTO cross_retry(job_id, target, state, new_job_id, created_at) VALUES (?, 'torrent', 'added', ?, 0)`, a.ID, b.ID)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	day := time.Now().UTC().Format(DayFmt)
	r := Range{From: day, To: day}
	sum, err := e.svc.Summary(uctx, r)
	if err != nil || sum.Succeeded != 0 || sum.Failed != 0 || sum.Recovered != 1 || sum.Jobs != 1 {
		t.Fatalf("owned summary = %+v, %v; want one recovered job", sum, err)
	}
	cats, err := e.svc.Categories(uctx, r)
	if err != nil || len(cats.Categories) != 1 || cats.Categories[0].Recovered != 1 || cats.Categories[0].Jobs != 1 {
		t.Fatalf("owned categories = %+v, %v", cats, err)
	}
}
