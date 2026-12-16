package engine

// Fair order between users (GONZBD-253): with the queue order "by user in
// turn" the jobs that are not forced start in turns over their owners instead
// of in one long run per owner. It is stride scheduling, the plainest weighted
// round-robin:
//
//   - every owner has a pass value. The owner with the lowest pass takes the
//     next start, and its pass then grows by 1/weight, so an owner of weight
//     2 takes two starts in the time an owner of weight 1 takes one. With
//     equal weights that is exactly "one job per user, then the next user".
//   - ties go to the owner whose first queued job is ahead in the queue.
//   - an owner that had nothing queued comes back at the current virtual time,
//     never with the turns it did not use.
//   - inside one owner the order is the queue order, job priority included. The
//     queue stays one order for each owner, and a move by a user only
//     changes that user's own places (job.Repo.Move).
//
// Force and the Force priority are not part of the turns: they start first
// (admit.go). With one owner in the queue, or the setting off, the turns are
// not used and the order is the one it always was.

import (
	"context"
	"sync"

	"github.com/piwi3910/gonzbd/internal/job"
)

// strideUnit is the pass an owner of weight 1 gains per start.
const strideUnit = 1 << 20

// fairState is the passes of the owners, kept between ticks.
type fairState struct {
	mu    sync.Mutex
	pass  map[int64]uint64
	vtime uint64
}

// ownerWeight is the priority weight of an owner, 1 when none is set.
func (e *Engine) ownerWeight(owner int64) int {
	if e.o.OwnerWeight == nil {
		return 1
	}
	return min(max(e.o.OwnerWeight(owner), 1), 1000)
}

// worthIt says the turns can change the order: the queued jobs have more
// than one owner.
func (f *fairState) worthIt(rest []job.Job, _ *AdmitSnapshot) bool {
	for _, j := range rest {
		if j.OwnerID != rest[0].OwnerID {
			return true
		}
	}
	return false
}

// fairIter hands out the jobs of the owners in turns.
type fairIter struct {
	st     *fairState
	weight func(owner int64) int
	owners []*fairOwner // in the order of their first job in the queue
}

type fairOwner struct {
	id   int64
	jobs []job.Job
	idx  []int // the queue index of each job in jobs, for the tie-break
}

// iter starts the turns over rest, which is in start order. It uses the
// live passes: every start it hands out is counted.
func (f *fairState) iter(rest []job.Job, weight func(int64) int) *fairIter {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.pass == nil {
		f.pass = map[int64]uint64{}
	}
	it := &fairIter{st: f, weight: weight}
	byID := map[int64]*fairOwner{}
	for i, j := range rest {
		o := byID[j.OwnerID]
		if o == nil {
			o = &fairOwner{id: j.OwnerID}
			byID[j.OwnerID] = o
			it.owners = append(it.owners, o)
		}
		o.jobs = append(o.jobs, j)
		o.idx = append(o.idx, i)
	}
	// An owner with nothing queued keeps no turns.
	for id := range f.pass {
		if byID[id] == nil {
			delete(f.pass, id)
		}
	}
	return it
}

// clone is a copy of the state to look ahead with, without counting starts.
func (f *fairState) clone() *fairState {
	f.mu.Lock()
	defer f.mu.Unlock()
	c := &fairState{pass: make(map[int64]uint64, len(f.pass)), vtime: f.vtime}
	for k, v := range f.pass {
		c.pass[k] = v
	}
	return c
}

// next returns the job that takes the next turn and that accept allows; a job
// accept refuses is passed over for this round, and its owner does not lose
// the turn for it.
func (it *fairIter) next(accept func(job.Job) bool) (job.Job, bool) {
	f := it.st
	f.mu.Lock()
	defer f.mu.Unlock()
	for {
		var best *fairOwner
		var bestPass uint64
		for _, o := range it.owners {
			if len(o.jobs) == 0 {
				continue
			}
			p := max(f.pass[o.id], f.vtime)
			if best == nil || p < bestPass || (p == bestPass && o.idx[0] < best.idx[0]) {
				best, bestPass = o, p
			}
		}
		if best == nil {
			return job.Job{}, false
		}
		for len(best.jobs) > 0 {
			j := best.jobs[0]
			best.jobs, best.idx = best.jobs[1:], best.idx[1:]
			if accept(j) {
				f.vtime = bestPass
				f.pass[best.id] = bestPass + strideUnit/uint64(max(it.weight(best.id), 1))
				return j, true
			}
		}
	}
}

// OrderEntry says where a queued job stands in the order the engine starts
// jobs in, and why.
type OrderEntry struct {
	// Rank is the place from 1 among the queued jobs, as the engine would
	// start them with every slot free.
	Rank int
	// Why is "force" (forced, or the Force priority), "turn" (placed by the
	// turns over the owners) or "queue" (queue order).
	Why string
	// Weight is the owner's priority weight, set when Why is "turn".
	Weight int
}

// StartOrder is the order in which the engine would start the queued jobs
// (in queue order) with every slot free, by job id, and why each stands where
// it does. It counts nothing: the turns are looked at on a copy.
func (e *Engine) StartOrder(ctx context.Context, queued []job.Job) map[string]OrderEntry {
	out := make(map[string]OrderEntry, len(queued))
	if len(queued) == 0 {
		return out
	}
	list := append([]job.Job(nil), queued...)
	p := e.pickNext(list, e.refreshCategories(ctx, false), 1<<30, false)
	rank := 0
	for _, j := range p.first {
		rank++
		why := "queue"
		if e.startsFirst(j) {
			why = "force"
		}
		out[j.ID] = OrderEntry{Rank: rank, Why: why}
	}
	if p.turns != nil {
		it := &fairIter{st: p.turns.st.clone(), weight: p.turns.weight}
		for _, o := range p.turns.owners {
			it.owners = append(it.owners, &fairOwner{id: o.id, jobs: o.jobs, idx: o.idx})
		}
		for {
			j, ok := it.next(func(job.Job) bool { return true })
			if !ok {
				break
			}
			rank++
			out[j.ID] = OrderEntry{Rank: rank, Why: "turn", Weight: e.ownerWeight(j.OwnerID)}
		}
	}
	return out
}
