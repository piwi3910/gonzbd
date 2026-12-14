package sabapi

import (
	"context"
	"testing"

	"github.com/piwi3910/gonzbd/internal/job"
)

// TestPerJobNotify: GONZBD-158. The SABnzbd history the clients poll lists a
// completed job only while its notify-on-completion flag is on; failed and
// cancelled jobs are listed whatever the flag says, queue entries are not
// affected, and switching the flag shows on the very next poll even though
// pages are cached.
// Fails if a silent completed job is listed or counted, a failed or queued
// job with the flag off disappears, the totals still count the hidden job,
// the cached page outlives the flag change, or "delete all" removes a job
// the client was never shown.
func TestPerJobNotify(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	slots := func() map[string]string {
		t.Helper()
		got := decode[historyResp](t, h.call(vals("mode", "history", "limit", "100")))
		out := map[string]string{}
		for _, s := range got.History.Slots {
			out[s.Name] = s.Status
		}
		if got.History.NoOfSlots != len(out) {
			t.Fatalf("noofslots %d, slots %d", got.History.NoOfSlots, len(out))
		}
		return out
	}
	quiet := h.mkJob("quiet", "tv", job.Completed)
	loud := h.mkJob("loud", "tv", job.Completed)
	bad := h.mkJob("bad", "tv", job.Failed)
	queued := h.mkJob("waiting", "tv", job.Queued)
	off := false
	for _, id := range []string{quiet.ID, bad.ID, queued.ID} {
		if err := h.jobs.Update(ctx, id, job.Update{NotifyOnCompletion: &off}); err != nil {
			t.Fatal(err)
		}
	}
	got := slots()
	if _, ok := got["quiet"]; ok || got["loud"] != "Completed" || got["bad"] != "Failed" || len(got) != 2 {
		t.Fatalf("history: %v", got)
	}
	// The queue lists the waiting job whatever its flag says.
	if q := decode[queueResp](t, h.call(vals("mode", "queue"))); len(q.Queue.Slots) != 1 {
		t.Fatalf("queue: %+v", q.Queue.Slots)
	}
	// The same page again (cached) and after switching the flag on.
	_ = slots()
	on := true
	if err := h.jobs.Update(ctx, quiet.ID, job.Update{NotifyOnCompletion: &on}); err != nil {
		t.Fatal(err)
	}
	if got = slots(); got["quiet"] != "Completed" || len(got) != 3 {
		t.Fatalf("after switching on: %v", got)
	}
	if err := h.jobs.Update(ctx, loud.ID, job.Update{NotifyOnCompletion: &off}); err != nil {
		t.Fatal(err)
	}
	if got = slots(); got["loud"] != "" || len(got) != 2 {
		t.Fatalf("after switching off: %v", got)
	}
	// "delete all" removes what the client sees; the hidden job stays in gonzbd's own history.
	ok1(t, h.call(vals("mode", "history", "name", "delete", "archive", "0", "value", "all")))
	if _, err := h.jobs.Get(ctx, loud.ID); err != nil {
		t.Fatalf("a job the client never saw was deleted: %v", err)
	}
	if _, err := h.jobs.Get(ctx, quiet.ID); err == nil {
		t.Fatal("a listed job survived delete all")
	}
}
