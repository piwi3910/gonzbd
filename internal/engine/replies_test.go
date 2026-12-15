package engine

import (
	"errors"
	"sync"
	"testing"

	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/nntp"
	"github.com/piwi3910/gonzbd/internal/nntptest"
)

// replySink is a usage sink that also takes the replies.
type replySink struct {
	usage
	mu   sync.Mutex
	errs []error
	jobs map[string]bool
}

func (r *replySink) Reply(_, jobID string, err error) {
	r.mu.Lock()
	r.errs = append(r.errs, err)
	if r.jobs == nil {
		r.jobs = map[string]bool{}
	}
	r.jobs[jobID] = true
	r.mu.Unlock()
}

// TestRepliesReachTheSink: what a server answers for a missing article (a 451
// takedown, a 430) is handed to the reply sink with the job id, once per
// article and server, so the GUI can show it.
// Fails if: the engine drops the reply, or passes it without the job.
func TestRepliesReachTheSink(t *testing.T) {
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
	sink := &replySink{}
	j := v.submit("replies", rel)
	v.start(v.engine(func(o *Options) { o.Usage = sink }))
	v.waitState(j.ID, wait, job.Completed, job.Failed)
	sink.mu.Lock()
	defer sink.mu.Unlock()
	var removed, notFound int
	for _, err := range sink.errs {
		var ne *nntp.Error
		if errors.As(err, &ne) {
			switch ne.Code {
			case 451:
				removed++
			case 430:
				notFound++
			}
		}
	}
	if removed != 2 || notFound != 2 || !sink.jobs[j.ID] || len(sink.jobs) != 1 {
		t.Fatalf("451: %d, 430: %d, jobs %v", removed, notFound, sink.jobs)
	}
}
