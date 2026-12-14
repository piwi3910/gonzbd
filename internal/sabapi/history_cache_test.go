package sabapi

import (
	"testing"

	"github.com/piwi3910/gonzbd/internal/job"
)

// TestHistoryCacheFollowsChanges fails if a cached history page outlives a
// change: a job finishing, failing, or being deleted must show on the very
// next call, and repeated calls must answer identically.
func TestHistoryCacheFollowsChanges(t *testing.T) {
	h := newHarness(t)
	q := func() historyResp { return decode[historyResp](t, h.call(vals("mode", "history", "limit", "100"))) }
	if n := len(q().History.Slots); n != 0 {
		t.Fatalf("empty history has %d slots", n)
	}
	a := h.mkJob("first", "tv", job.Completed)
	h.setOutput(a.ID, "/complete/tv/first")
	first := q()
	if len(first.History.Slots) != 1 || first.History.Slots[0].Storage != "/complete/tv/first" {
		t.Fatalf("after one job: %+v", first.History)
	}
	body1, body2 := h.call(vals("mode", "history")), h.call(vals("mode", "history"))
	if string(body1) != string(body2) {
		t.Fatal("repeated history calls differ")
	}
	h.mkJob("second", "tv", job.Failed)
	if got := q(); len(got.History.Slots) != 2 || got.History.NoOfSlots != 2 {
		t.Fatalf("after a failed job: %+v", got.History)
	}
	ok1(t, h.call(vals("mode", "history", "name", "delete", "archive", "0", "value", nzoID(a.ID))))
	if got := q(); len(got.History.Slots) != 1 || got.History.Slots[0].Name != "second" {
		t.Fatalf("after delete: %+v", got.History)
	}
}
