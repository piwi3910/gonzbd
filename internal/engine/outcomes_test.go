package engine

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/nntptest"
)

type articleLog struct {
	mu sync.Mutex
	n  map[string]int // "server/outcome/fill"
}

func (l *articleLog) Article(id string, _ int64, o dl.Outcome, fill bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.n == nil {
		l.n = map[string]int{}
	}
	l.n[fmt.Sprintf("%s/%s/%v", id, o, fill)]++
}

// TestArticleOutcomes: GONZBD-204. Every article outcome reaches the sink with
// the server, the outcome and whether another server had already failed to
// supply the article, which is what separates the measured success from a
// server's unique contribution.
// Fails if: a missing article is reported as an error, an article a fallback
// supplied after the primary missed it is not marked as a fill, or an article
// the first server supplied is.
func TestArticleOutcomes(t *testing.T) {
	v := newEnv(t)
	rel := smallRelease(205)
	ids := sortedIDs(rel)
	half := map[string][]byte{}
	for _, id := range ids[:len(ids)/2] {
		half[id] = rel.Articles[id]
	}
	a := nntptest.NewServer(t, nntptest.Options{Articles: half})
	b := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles})
	v.servers.set(
		dl.Server{ID: "a", Name: "a", Slots: 2, Fetcher: newConnFetcher(t, a.Addr(), 2)},
		dl.Server{ID: "b", Name: "b", Priority: 1, Slots: 2, Fetcher: newConnFetcher(t, b.Addr(), 2)},
	)
	log := &articleLog{}
	j := v.submit("outcomes", rel)
	v.start(v.engine(func(o *Options) { o.Articles = log }))
	if d := v.waitState(j.ID, 20*time.Second, job.Completed, job.Failed); d.State != job.Completed {
		t.Fatalf("state %s: %s", d.State, d.Explanation)
	}
	log.mu.Lock()
	defer log.mu.Unlock()
	h, rest := len(half), len(ids)-len(half)
	for k, want := range map[string]int{"a/ok/false": h, "a/missing/false": rest, "b/ok/true": rest} {
		if log.n[k] != want {
			t.Errorf("%s = %d, want %d (all: %v)", k, log.n[k], want, log.n)
		}
	}
	if log.n["b/ok/false"] != 0 {
		t.Errorf("b supplied %d articles as a first lookup, want none", log.n["b/ok/false"])
	}
}
