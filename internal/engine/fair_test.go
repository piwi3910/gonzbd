package engine

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/job"
)

// fairEngine is an engine that only orders: no store, no servers.
func fairEngine(fair bool, weights map[int64]int, admit ...Admitter) *Engine {
	return New(Options{
		FairOrder:   func() bool { return fair },
		OwnerWeight: func(id int64) int { return weights[id] },
		Admitters:   admit,
	})
}

// qjob is a queued job of an owner; the name tells owner and number.
func qjob(owner int64, n int, prio int) job.Job {
	return job.Job{
		ID: fmt.Sprintf("o%d-%d", owner, n), Name: fmt.Sprintf("o%d-%d", owner, n),
		State: job.Queued, OwnerID: owner, Priority: prio,
	}
}

func ownerJobs(owner int64, n int) []job.Job {
	var out []job.Job
	for i := 1; i <= n; i++ {
		out = append(out, qjob(owner, i, 0))
	}
	return out
}

// startOne simulates one scheduling tick with one free slot: it returns the job that starts, or
// "" and removes it from the queue, as a finished job leaves it.
func startOne(e *Engine, queue *[]job.Job) string {
	p := e.pickNext(slices.Clone(*queue), nil, 1, false)
	j, ok := p.next()
	if !ok {
		return ""
	}
	*queue = slices.DeleteFunc(*queue, func(q job.Job) bool { return q.ID == j.ID })
	return j.ID
}

func drain(e *Engine, queue []job.Job) string {
	queue = slices.Clone(queue)
	var out []string
	for {
		id := startOne(e, &queue)
		if id == "" {
			return strings.Join(out, " ")
		}
		out = append(out, id)
	}
}

// TestQueueRoundRobinByUser: GONZBD-253. With the queue order "by user in turn" one job per user
// starts, then the next user's, although one user's jobs are ahead of everyone's in the queue; with
// the setting off the queue order stands.
// Fails if: one user's long queue still starts first, or a user is skipped, or the setting off
// changes the order.
func TestQueueRoundRobinByUser(t *testing.T) {
	queue := slices.Concat(ownerJobs(1, 3), ownerJobs(2, 1), ownerJobs(3, 2))
	if got, want := drain(fairEngine(true, nil), queue), "o1-1 o2-1 o3-1 o1-2 o3-2 o1-3"; got != want {
		t.Errorf("by user in turn: %s, want %s", got, want)
	}
	if got, want := drain(fairEngine(false, nil), queue), "o1-1 o1-2 o1-3 o2-1 o3-1 o3-2"; got != want {
		t.Errorf("by queue position: %s, want %s", got, want)
	}
}

// TestRoundRobinSingleOwnerUnchanged: on an install with one user the order is exactly the
// queue's, priority and category order included, with the turns on or off.
// Fails if: the turns reorder the jobs of one owner.
func TestRoundRobinSingleOwnerUnchanged(t *testing.T) {
	queue := []job.Job{qjob(1, 1, 0), qjob(1, 2, 1), qjob(1, 3, -1), qjob(1, 4, 0), qjob(1, 5, 1)}
	on, off := drain(fairEngine(true, nil), queue), drain(fairEngine(false, nil), queue)
	if on != off || on != "o1-2 o1-5 o1-1 o1-4 o1-3" {
		t.Errorf("one owner: on %q, off %q, want the queue order by priority", on, off)
	}
	// An owner with nothing queued in the way: a second owner who only runs a job takes no turn.
	e := fairEngine(true, nil)
	e.mu.Lock()
	e.running["x"] = &runHandle{owner: 2}
	e.mu.Unlock()
	if got := drain(e, queue); got != on {
		t.Errorf("one queued owner, another running: %q, want %q", got, on)
	}
}

// TestRoundRobinWithWeights: GONZBD-242, GONZBD-253. A user of weight 2 starts two jobs for each
// job of a user of weight 1, and the weights are read as they are now.
// Fails if: the weights are ignored, or a heavy user starves the light one.
func TestRoundRobinWithWeights(t *testing.T) {
	queue := slices.Concat(ownerJobs(1, 4), ownerJobs(2, 2))
	if got, want := drain(fairEngine(true, map[int64]int{1: 2, 2: 1}), queue), "o1-1 o2-1 o1-2 o1-3 o2-2 o1-4"; got != want {
		t.Errorf("weights 2:1: %s, want %s", got, want)
	}
	// Weight 3 against 1 over twelve jobs: three to one.
	queue = slices.Concat(ownerJobs(1, 6), ownerJobs(2, 6))
	got := strings.Fields(drain(fairEngine(true, map[int64]int{1: 3, 2: 1}), queue))
	first8 := map[string]int{}
	for _, id := range got[:8] {
		first8[id[:2]]++
	}
	if first8["o1"] != 6 || first8["o2"] != 2 {
		t.Errorf("weights 3:1, first eight starts: %v (%v), want six to two", first8, got)
	}
	// Equal weights, or none set, are plain turns.
	if got, want := drain(fairEngine(true, map[int64]int{1: 5, 2: 5}), slices.Concat(ownerJobs(1, 2), ownerJobs(2, 2))), "o1-1 o2-1 o1-2 o2-2"; got != want {
		t.Errorf("equal weights: %s, want %s", got, want)
	}
}

// TestRoundRobinForce: GONZBD-253. A forced job, and a job with the Force priority, start before
// the turns, whoever owns them and wherever they are in the queue; the rest keep their turns.
// Fails if: a forced job waits for its owner's turn.
func TestRoundRobinForce(t *testing.T) {
	queue := slices.Concat(ownerJobs(1, 2), ownerJobs(2, 2), []job.Job{qjob(3, 1, ForcePriority)}, []job.Job{qjob(3, 2, 0)})
	e := fairEngine(true, nil)
	e.mu.Lock()
	e.forced["o2-2"] = true
	e.mu.Unlock()
	got := strings.Fields(drain(e, queue))
	if len(got) != 6 || !slices.Equal(slices.Sorted(slices.Values(got[:2])), []string{"o2-2", "o3-1"}) {
		t.Fatalf("order %v: want the forced job and the Force priority job first", got)
	}
	if rest := strings.Join(got[2:], " "); rest != "o1-1 o2-1 o3-2 o1-2" {
		t.Errorf("after the forced jobs: %s, want the turns o1-1 o2-1 o3-2 o1-2", rest)
	}
	// StartOrder tells why each job stands where it does.
	order := e.StartOrder(context.Background(), queue)
	for id, why := range map[string]string{"o2-2": "force", "o3-1": "force", "o1-1": "turn", "o3-2": "turn"} {
		if order[id].Why != why {
			t.Errorf("%s: why %q, want %q", id, order[id].Why, why)
		}
	}
	if order["o1-1"].Rank <= order["o2-2"].Rank || order["o1-1"].Rank <= order["o3-1"].Rank {
		t.Errorf("ranks %+v: the turns come after the forced jobs", order)
	}
}

// TestRoundRobinHeldJobsKeepNobodyWaiting: a user whose jobs an admitter holds (a quota) loses no
// turn to anyone and blocks nobody: the other users' jobs start in their turns.
// Fails if: a held job blocks the jobs behind it, or the held user gets a turn it cannot use.
func TestRoundRobinHeldJobsKeepNobodyWaiting(t *testing.T) {
	hold1 := AdmitFunc{Name: "quota", Fn: func(j job.Job, _ *AdmitSnapshot) (bool, string) { return j.OwnerID != 1, "used up" }}
	queue := slices.Concat(ownerJobs(1, 2), ownerJobs(2, 2), ownerJobs(3, 1))
	for _, fair := range []bool{true, false} {
		got := drain(fairEngine(fair, nil, hold1), queue)
		want := "o2-1 o3-1 o2-2"
		if !fair {
			want = "o2-1 o2-2 o3-1"
		}
		if got != want {
			t.Errorf("fair %v: %s, want %s", fair, got, want)
		}
	}
}

// TestFairStartOrderPreviewCountsNothing: asking for the order does not use up anybody's turn.
// Fails if: looking at the queue changes who starts next.
func TestFairStartOrderPreviewCountsNothing(t *testing.T) {
	queue := slices.Concat(ownerJobs(1, 2), ownerJobs(2, 2))
	e := fairEngine(true, nil)
	for range 3 {
		e.StartOrder(context.Background(), queue)
	}
	if got, want := drain(e, queue), "o1-1 o2-1 o1-2 o2-2"; got != want {
		t.Errorf("after previews: %s, want %s", got, want)
	}
}
