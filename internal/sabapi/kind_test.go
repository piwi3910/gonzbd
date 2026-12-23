package sabapi

import (
	"context"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/job"
)

// TestSABAPIListsOnlyNZB fails if the SABnzbd-compatible queue, history or their counts list a job
// that is not a Usenet job (GONZBD-223): Sonarr and Radarr know nothing of those, and a torrent or
// HTTP job listed there would be taken for a stalled Usenet download.
func TestSABAPIListsOnlyNZB(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	usenetQ := h.mkJob("usenet-queued", "tv", job.Queued)
	usenetDone := h.mkJob("usenet-done", "tv", job.Completed)
	for _, k := range job.AllKinds {
		if k == job.KindNZB {
			continue
		}
		j, err := h.jobs.Create(ctx, job.NewJob{Name: "other-" + string(k), Category: "tv", Kind: k, Bytes: 1 << 20})
		if err != nil {
			t.Fatal(err)
		}
		if err := h.jobs.Transition(ctx, j.ID, job.Queued, ""); err != nil {
			t.Fatal(err)
		}
		d, err := h.jobs.Create(ctx, job.NewJob{Name: "other-done-" + string(k), Category: "tv", Kind: k, Bytes: 1 << 20})
		if err != nil {
			t.Fatal(err)
		}
		for _, to := range []job.State{job.Queued, job.Downloading, job.Finalizing, job.Completed} {
			if err := h.jobs.Transition(ctx, d.ID, to, ""); err != nil {
				t.Fatal(err)
			}
		}
	}

	q := decode[queueResp](t, h.call(vals("mode", "queue", "start", "0", "limit", "0")))
	if len(q.Queue.Slots) != 1 || !strings.HasSuffix(q.Queue.Slots[0].NzoID, usenetQ.ID) || q.Queue.Total != 1 {
		t.Errorf("queue lists %d slots (total %d), want only %s: %+v", len(q.Queue.Slots), q.Queue.Total, usenetQ.ID, q.Queue.Slots)
	}
	hist := decode[historyResp](t, h.call(vals("mode", "history", "start", "0", "limit", "0")))
	if len(hist.History.Slots) != 1 || !strings.HasSuffix(hist.History.Slots[0].NzoID, usenetDone.ID) || hist.History.NoOfSlots != 1 {
		t.Errorf("history lists %d slots (noofslots %d), want only %s: %+v", len(hist.History.Slots), hist.History.NoOfSlots, usenetDone.ID, hist.History.Slots)
	}
	// Emptying the queue through the API leaves the other kinds alone.
	h.call(vals("mode", "queue", "name", "delete", "value", "all"))
	if js, err := h.jobs.List(ctx, job.ListFilter{States: []job.State{job.Queued}}); err != nil || len(js) != len(job.AllKinds)-1 {
		t.Errorf("after delete all, %d jobs are still queued, want the %d that are not Usenet jobs (%v)", len(js), len(job.AllKinds)-1, err)
	}
}
