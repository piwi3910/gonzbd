package sabapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/apikeys"
	"github.com/piwi3910/gonzbd/internal/job"
)

// holdingControl reports a required server as unreachable.
type holdingControl struct {
	*fakeControl
	why string
}

func (c holdingControl) DownloadHold() (string, bool) { return c.why, c.why != "" }

// TestQueueStatusRequiredServerDown: GONZBD-179. While the engine holds
// downloads for an unreachable required server the queue says Paused and gives
// the reason; without a hold it does neither.
// Fails if: the status stays Downloading or Queued during the hold, the reason
// is missing, or a queue without a hold carries one.
func TestQueueStatusRequiredServerDown(t *testing.T) {
	h := newHarness(t)
	h.mkJob("one", "tv", job.Queued)
	for _, why := range []string{"required server news is unreachable", ""} {
		api := New(Options{
			Keys: apikeys.NewRepo(h.st), Categories: h.cats, Jobs: h.jobs, Settings: h.set,
			Control: holdingControl{h.ctl, why},
		})
		mux := http.NewServeMux()
		api.Routes(muxAdapter{mux})
		srv := httptest.NewServer(mux)
		t.Cleanup(srv.Close)
		h.srv = srv
		body := h.call(vals("mode", "queue", "start", "0", "limit", "0"))
		q := decode[queueResp](t, body)
		if why != "" {
			if q.Queue.Status != "Paused" || !q.Queue.Paused {
				t.Errorf("status %q paused %v during the hold, want Paused", q.Queue.Status, q.Queue.Paused)
			}
			if !strings.Contains(string(body), "pause_reason") || !strings.Contains(string(body), why) {
				t.Errorf("the reason is not in %s", body)
			}
		} else if q.Queue.Status == "Paused" || strings.Contains(string(body), "pause_reason") {
			t.Errorf("a queue without a hold reports a pause: %s", body)
		}
	}
}
