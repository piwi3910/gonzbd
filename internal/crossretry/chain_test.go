package crossretry

import (
	"context"
	"database/sql"
	"testing"

	"github.com/piwi3910/gonzo/internal/indexers"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/owner"
)

// chainEnv is a finder whose search always offers the one release, as a torrent and as an NZB.
func chainEnv(t *testing.T, mut func(*Settings)) *findEnv {
	t.Helper()
	fe := newFindEnv(t)
	fe.enable(t, func(s *Settings) {
		s.From, s.To = []string{"nzb", "torrent"}, []string{"nzb", "torrent"}
		if mut != nil {
			mut(s)
		}
	})
	fe.offer("t", result("t", relName, relBytes, indexers.KindTorrent, 5), indexers.Ref{Magnet: magnet, Title: relName, Protocol: indexers.ProtocolTorrent})
	fe.offer("n", result("n", relName, relBytes, indexers.KindNZB, 0), indexers.Ref{Link: "https://x/nzb", Title: relName, Protocol: indexers.ProtocolUsenet})
	return fe
}

// retried makes the chain A (a failed NZB) -> B (the torrent that was added) and fails B.
func retried(t *testing.T, fe *findEnv) (a, b string) {
	t.Helper()
	ctx := context.Background()
	a = fe.failedRelease(t)
	if err := fe.f.Handle(ctx, a); err != nil {
		t.Fatal(err)
	}
	as, err := fe.f.Attempts.For(ctx, a)
	if err != nil || len(as) != 1 || as[0].State != StateAdded {
		t.Fatalf("attempts of the first job = %+v, %v", as, err)
	}
	b = as[0].NewJobID
	if err := fe.jobs.FailReason(ctx, b, job.NewReason(job.ReasonCannotComplete), "failed"); err != nil {
		t.Fatal(err)
	}
	return a, b
}

// TestCrossRetryLoopGuard: a protocol already tried for the release is never tried again, and the
// length of a chain counts against max_attempts.
// Fails if the second job of a chain (the torrent) searches for an NZB again although the first job
// was one, or if max_attempts is not counted over the whole chain.
func TestCrossRetryLoopGuard(t *testing.T) {
	ctx := context.Background()

	// Both directions are allowed and five attempts: only the protocol rule stops the loop.
	fe := chainEnv(t, func(s *Settings) { s.MaxAttempts = 5 })
	_, b := retried(t, fe)
	searches := fe.search.calls()
	if err := fe.f.Handle(ctx, b); err != nil {
		t.Fatal(err)
	}
	as, _ := fe.f.Attempts.For(ctx, b)
	if len(as) != 1 || as[0].State != StateNoMatch || as[0].Code != CodeProtocolTried || as[0].NewJobID != "" {
		t.Fatalf("attempts of the retried job = %+v, want one protocol_tried", as)
	}
	if fe.search.calls() != searches || len(fe.in.subs) != 1 {
		t.Errorf("%d searches (was %d), %d submissions: the release was looked for in a protocol it was tried in", fe.search.calls(), searches, len(fe.in.subs))
	}

	// One attempt: the chain A -> B already has one link, so B is not eligible at all.
	fe = chainEnv(t, func(s *Settings) { s.MaxAttempts = 1 })
	_, b = retried(t, fe)
	if v, err := fe.f.Eligible.Check(ctx, b, mustCount(t, fe, b)); err != nil || v.Eligible || v.Code != CodeAttemptsReached {
		t.Fatalf("verdict of the retried job = %+v, %v; want attempts_reached", v, err)
	}
	if err := fe.f.Handle(ctx, b); err != nil {
		t.Fatal(err)
	}
	if as, _ := fe.f.Attempts.For(ctx, b); len(as) != 0 {
		t.Errorf("attempts = %+v, want none past max_attempts", as)
	}
}

func mustCount(t *testing.T, fe *findEnv, id string) int {
	t.Helper()
	chain, err := fe.f.Attempts.Ancestors(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	return len(chain)
}

// TestRetryChainSurvivesDelete: deleting one job of a chain deletes neither the other nor the link;
// the link then reads as a deleted job with the name it had, and the chain still counts for the loop
// guard. The rows go once both jobs are gone.
// Fails if the foreign keys cascade or clear the link, if the name of a deleted job is lost, or if
// the rows are kept after both jobs are deleted.
func TestRetryChainSurvivesDelete(t *testing.T) {
	ctx := context.Background()
	fe := chainEnv(t, func(s *Settings) { s.MaxAttempts = 5 })
	a, b := retried(t, fe)
	if err := fe.jobs.Cancel(ctx, b); err != nil { // leave the failed state so it can be deleted
		t.Log(err)
	}
	at := fe.f.Attempts

	del := func(id string) {
		t.Helper()
		if _, err := fe.jobs.DeleteHistory(ctx, []string{id}); err != nil {
			t.Fatal(err)
		}
		if _, err := fe.jobs.Get(ctx, id); err == nil {
			t.Fatalf("job %s still exists", id)
		}
	}

	// Delete the failed original: the retry stays and names it.
	del(a)
	if _, err := fe.jobs.Get(ctx, b); err != nil {
		t.Fatalf("the retry was deleted with the original: %v", err)
	}
	l, err := at.LinksOf(ctx, b)
	if err != nil || l.Of == nil || !l.Of.Deleted || l.Of.JobID != a || l.Of.Name != relName || l.Of.Kind != "nzb" || l.Of.Code != LinkCrossProtocol {
		t.Fatalf("link of the retry = %+v, %v", l.Of, err)
	}
	if n := mustCount(t, fe, b); n != 1 {
		t.Errorf("chain of the retry has %d links after the original was deleted, want 1", n)
	}

	// A fresh chain, deleting the retry instead: the original stays and names it.
	a2, b2 := retried(t, fe)
	del(b2)
	if _, err := fe.jobs.Get(ctx, a2); err != nil {
		t.Fatalf("the original was deleted with the retry: %v", err)
	}
	l, err = at.LinksOf(ctx, a2)
	if err != nil || len(l.As) != 1 || !l.As[0].Deleted || l.As[0].JobID != b2 || l.As[0].Name != relName || l.As[0].Kind != "torrent" {
		t.Fatalf("links of the original = %+v, %v", l.As, err)
	}

	// Both gone: nothing is kept.
	del(a2)
	var n int
	if err := fe.st.Read().QueryRow(`SELECT COUNT(*) FROM cross_retry WHERE job_id IN (?, ?)`, a2, b2).Scan(&n); err != nil || n != 0 {
		t.Errorf("%d rows left for two deleted jobs, %v", n, err)
	}
}

// TestRetryLinksBatch: the batch lookup gives the same links as the single one, and nothing for a job
// that is not part of a chain.
// Fails if a job outside a chain gets a link, or the two ends are mixed up.
func TestRetryLinksBatch(t *testing.T) {
	ctx := context.Background()
	fe := chainEnv(t, nil)
	a, b := retried(t, fe)
	other := fe.failed(t, job.NewJob{Name: "Other.S01E01"}, job.ReasonNZBEmpty)
	m, err := fe.f.Attempts.LinksFor(ctx, []string{a, b, other})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := m[other]; ok {
		t.Errorf("a job outside a chain has links: %+v", m[other])
	}
	if m[a].Of != nil || len(m[a].As) != 1 || m[a].As[0].JobID != b {
		t.Errorf("original = %+v", m[a])
	}
	if m[b].Of == nil || m[b].Of.JobID != a || len(m[b].As) != 0 {
		t.Errorf("retry = %+v", m[b])
	}
	if p := m[b].Of.Params; p["from_kind"] != "nzb" || p["to_kind"] != "torrent" || p["release"] != relName {
		t.Errorf("params = %v", p)
	}
}

// TestRetryAddedJobKeepsOwner: the job the retry adds belongs to the owner of the failed one.
// Fails if the added job is the system's, so the person who added the NZB never sees the retry.
func TestRetryAddedJobKeepsOwner(t *testing.T) {
	ctx := context.Background()
	fe := chainEnv(t, nil)
	id := fe.failed(t, job.NewJob{Name: relName, Category: "tv", Bytes: relBytes}, job.ReasonArticlesMissing)
	var seen int64 = -1
	fe.in.onSubmit = func(c context.Context) { seen = owner.From(c).ID }
	if err := fe.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `UPDATE jobs SET owner_id = 7 WHERE id = ?`, id)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := fe.f.Handle(ctx, id); err != nil {
		t.Fatal(err)
	}
	if seen != 7 {
		t.Errorf("the retry was submitted as owner %d, want 7", seen)
	}
}
