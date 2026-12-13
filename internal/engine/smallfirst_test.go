package engine

import (
	"testing"

	"github.com/piwi3910/gonzbd/internal/job"
)

// Fails if "start small jobs first" reorders across priorities, moves a job of
// unknown size ahead, changes the order within the small or the large group,
// or does anything while no threshold is known.
func TestSmallFirstOrder(t *testing.T) {
	mk := func(id string, prio int, bytes int64) job.Job {
		return job.Job{ID: id, Priority: prio, Bytes: bytes}
	}
	order := func(js []job.Job) string {
		var s string
		for _, j := range js {
			s += j.ID
		}
		return s
	}
	// a normal 900, b normal 50, c normal unknown, d normal 40, e high 800, f high 10
	q := []job.Job{mk("a", 0, 900), mk("b", 0, 50), mk("c", 0, 0), mk("d", 0, 40), mk("e", 1, 800), mk("f", 1, 10)}
	startOrder(q, nil) // priority first
	if got := order(q); got != "efabcd" {
		t.Fatalf("start order %q", got)
	}
	smallFirst(q, 0)
	if got := order(q); got != "efabcd" {
		t.Fatalf("a zero threshold changed the order: %q", got)
	}
	smallFirst(q, 100)
	// High: f (10) ahead of e (800). Normal: b and d (<= 100) ahead of a and c, each group in its own order.
	if got := order(q); got != "febdac" {
		t.Fatalf("small first: %q, want febdac", got)
	}
}
