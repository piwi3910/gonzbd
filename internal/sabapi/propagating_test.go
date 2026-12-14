package sabapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/apikeys"
	"github.com/piwi3910/gonzbd/internal/job"
)

// propagatingControl holds the jobs named in held for propagation.
type propagatingControl struct {
	*fakeControl
	held map[string]bool
}

func (c propagatingControl) PropagationHold(j job.Job) (time.Time, bool) {
	return time.Now().Add(time.Minute), c.held[j.ID]
}

// TestQueueStatusPropagating: GONZBD-178. A queued job held for propagation
// shows the status SABnzbd uses for it, Propagating, and one that is not held
// stays Queued.
// Fails if: a held job is listed as Queued, or a job that is not held is
// listed as Propagating.
func TestQueueStatusPropagating(t *testing.T) {
	h := newHarness(t)
	held := h.mkJob("held", "tv", job.Queued)
	free := h.mkJob("free", "tv", job.Queued)
	api := New(Options{
		Keys: apikeys.NewRepo(h.st), Categories: h.cats, Jobs: h.jobs, Settings: h.set,
		Control: propagatingControl{h.ctl, map[string]bool{held.ID: true}},
	})
	mux := http.NewServeMux()
	api.Routes(muxAdapter{mux})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	h.srv = srv
	q := decode[queueResp](t, h.call(vals("mode", "queue", "start", "0", "limit", "0")))
	got := map[string]string{}
	for _, s := range q.Queue.Slots {
		got[s.NzoID] = s.Status
	}
	if got[nzoID(held.ID)] != "Propagating" || got[nzoID(free.ID)] != "Queued" {
		t.Fatalf("statuses = %v, want the held job Propagating and the other Queued", got)
	}
	if !sonarrStatuses[got[nzoID(held.ID)]] {
		t.Fatal("the media manager does not know this status")
	}
}
