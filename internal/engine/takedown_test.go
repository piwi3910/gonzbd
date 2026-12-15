package engine

import (
	"fmt"
	"testing"

	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/nntptest"
)

// TestTakedown451SettlesAsMissing: a server that answers a removed article
// with "451 0 <id>" (a takedown) is asked once: the article is recorded as
// missing on that server, not as a failure, it is not retried, and with
// another server answering 430 the job fails with the missing count, not the
// "could not be fetched (errors after retries)" text.
// Fails if: a 451 is counted as dl.Failed (which the tuner's error rate and
// the server health read), is asked for more than once, or leaves the article
// as an error instead of missing.
func TestTakedown451SettlesAsMissing(t *testing.T) {
	v := newEnv(t)
	rel := smallRelease(4)
	ids := sortedIDs(rel)
	gone := map[string]bool{ids[0]: true, ids[5]: true}
	a := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, Removed: gone})
	b := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, Missing: gone})
	v.servers.set(
		dl.Server{ID: "a", Slots: 2, Fetcher: newConnFetcher(t, a.Addr(), 2)},
		dl.Server{ID: "b", Slots: 2, Priority: 1, Fetcher: newConnFetcher(t, b.Addr(), 2)},
	)
	u := &usage{}
	j := v.submit("takedown", rel)
	v.start(v.engine(func(o *Options) { o.Usage = u }))
	d := v.waitState(j.ID, wait, job.Completed, job.Failed)
	want := fmt.Sprintf("2 of %d articles missing on all servers", len(ids))
	if d.State != job.Failed || d.Explanation != want || d.Reason.Code != job.ReasonArticlesMissing {
		t.Fatalf("state %s %q reason %s, want failed %q", d.State, d.Explanation, d.Reason.Code, want)
	}
	if n := u.count(dl.Failed); n != 0 {
		t.Fatalf("%d article attempts counted as failures, want 0 (a 451 is a missing article)", n)
	}
	if n := u.count(dl.Missing); n != 4 {
		t.Fatalf("%d missing answers, want 4 (2 articles on each of 2 servers)", n)
	}
	for _, id := range []string{ids[0], ids[5]} {
		if c := a.Stats().BodyRequests[id]; c != 1 {
			t.Fatalf("article %s asked %d times on the server that answered 451, want 1", id, c)
		}
	}
}
