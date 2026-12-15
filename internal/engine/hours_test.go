package engine

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/nntptest"
)

// TestProviderHourRouting: GONZBD-243. A server the provider-hours tuner has
// lowered or holds gets no new articles while another server has them, and the
// job still completes.
// Fails if: a lowered or held server is asked for articles another server
// supplies, a held server is routable before every other server has failed, or
// the job needs the held server and does not finish.
func TestProviderHourRouting(t *testing.T) {
	cases := []struct {
		name string
		mod  func(a *dl.Server)
	}{
		{"lowered in priority", func(a *dl.Server) { a.Priority = 1000 }},
		{"held", func(a *dl.Server) { a.Held = true }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			v := newEnv(t)
			rel := smallRelease(41)
			a := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles})
			b := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles})
			sa := dl.Server{ID: "a", Name: "a", Slots: 4, Fetcher: newConnFetcher(t, a.Addr(), 4)}
			c.mod(&sa)
			v.servers.set(sa, dl.Server{ID: "b", Name: "b", Priority: 1, Slots: 4, Fetcher: newConnFetcher(t, b.Addr(), 4)})
			j := v.submit("hours", rel)
			v.start(v.engine(nil))
			if d := v.waitState(j.ID, 30*time.Second, job.Completed, job.Failed); d.State != job.Completed {
				t.Fatalf("state %s: %s", d.State, d.Explanation)
			}
			checkOutput(t, filepath.Join(v.comp, "hours"), rel)
			if n := totalBodyRequests(a); n != 0 {
				t.Errorf("the %s server was asked for %d articles while the other had them all", c.name, n)
			}
			if n := totalBodyRequests(b); n == 0 {
				t.Error("the other server was not asked for anything")
			}
		})
	}
}

// TestNeverHoldLastServer: GONZBD-243. A held server is never the one that is
// cut off from articles nobody else has: what the others reported missing is
// still fetched from it, and the job completes.
// Fails if: a held server is not asked for the articles every other server
// lacks (the job fails or hangs), or it is asked for more than those.
func TestNeverHoldLastServer(t *testing.T) {
	v := newEnv(t)
	rel := smallRelease(42)
	missing := nntptest.DropFraction(rel, 7, 0.4, "a.bin", "b.bin", "c.bin")
	held := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles})
	other := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, Missing: missing})
	v.servers.set(
		dl.Server{ID: "held", Name: "held", Held: true, Slots: 4, Fetcher: newConnFetcher(t, held.Addr(), 4)},
		dl.Server{ID: "other", Name: "other", Priority: 1, Slots: 4, Fetcher: newConnFetcher(t, other.Addr(), 4)},
	)
	j := v.submit("last", rel)
	v.start(v.engine(nil))
	if d := v.waitState(j.ID, 30*time.Second, job.Completed, job.Failed); d.State != job.Completed {
		t.Fatalf("state %s: %s", d.State, d.Explanation)
	}
	checkOutput(t, filepath.Join(v.comp, "last"), rel)
	if n := totalBodyRequests(held); n != len(missing) {
		t.Errorf("the held server was asked for %d articles, want exactly the %d the other server lacks", n, len(missing))
	}
}
