package engine

// Admission: which queued job may start now (GONZBD-242, GONZBD-253).
//
// startJobs picks jobs in three steps, each one function (pickNext):
//
//  1. order: queue order and job priority as they always were (startOrder,
//     smallFirst), then Force and Force priority first. With the "by user in
//     turn" queue order on (Options.FairOrder), the jobs that are not forced
//     are taken in turns over their owners (fair.go); with one owner, or the
//     setting off, nothing changes.
//  2. admission: every candidate goes through the admitters, in order. The
//     first one that refuses holds the job: it stays queued, takes no slot
//     and does not hold back the jobs behind it.
//  3. capacity: a job starts only while a slot is free, except forced jobs.
//
// An Admitter is one predicate of step 2. The built-in ones are the lack of
// free space, a schedule rule scoped to the job's category and the
// propagation delay; Options.Admitters adds more (the download quota and the
// jobs-at-once limit of a user, GONZBD-242). A new predicate plugs in by
// implementing Admitter and listing it in Options.Admitters: steps 1 and 3 do
// not change for it. An admitter must be cheap and must not block or call the
// database: it runs for every queued job on every scheduling tick (250 ms).
// It must also be free of side effects: the API asks the same question
// (Engine.HeldBy) to show why a job waits.

import (
	"fmt"
	"slices"

	"github.com/piwi3910/gonzo/internal/job"
)

// Admitter is one admission predicate.
type Admitter interface {
	// Kind names the hold for the API and the SABnzbd view ("quota",
	// "user_limit"). It is stable.
	Kind() string
	// Admit says whether the queued job j may start now. When it may not,
	// holdReason says why in a sentence the user can read.
	Admit(j job.Job, snap *AdmitSnapshot) (ok bool, holdReason string)
}

// RunningAdmitter is the optional part of an Admitter that also decides about
// jobs that already download: when it refuses, the run stops after its final
// checkpoint and the job returns to the queue, where Admit holds it. The
// download quota uses it, so a user's running jobs stop when the allowance is
// used up.
type RunningAdmitter interface {
	Admitter
	// AdmitRunning is asked once per tick for every owner that has a job
	// downloading.
	AdmitRunning(ownerID int64) (ok bool, holdReason string)
}

// AdmitFunc makes an Admitter of a function.
type AdmitFunc struct {
	Name string
	Fn   func(j job.Job, snap *AdmitSnapshot) (bool, string)
}

// Kind implements Admitter.
func (f AdmitFunc) Kind() string { return f.Name }

// Admit implements Admitter.
func (f AdmitFunc) Admit(j job.Job, snap *AdmitSnapshot) (bool, string) { return f.Fn(j, snap) }

// AdmitSnapshot is what an admitter may know of the other jobs: the jobs that
// download now, counting the ones this tick has started already.
type AdmitSnapshot struct {
	// RunningByOwner counts the downloading jobs per owner (job.OwnerID).
	RunningByOwner map[int64]int
	// RunningByKind counts the downloading jobs per protocol (job.Kind).
	RunningByKind map[job.Kind]int
}

// Hold is why a queued job does not start.
type Hold struct {
	Kind   string
	Reason string
	// Params are the facts the interface says the hold in its own language with (the protocol and
	// its limit for "protocol_full"); nil when the hold has none.
	Params map[string]any
}

// ParamAdmitter is the optional part of an Admitter that also names the facts behind a hold, as
// codes and values instead of a sentence.
type ParamAdmitter interface {
	Admitter
	HoldParams(j job.Job) map[string]any
}

// runningSnapshot counts the jobs that download now by owner.
func (e *Engine) runningSnapshot() *AdmitSnapshot {
	s := &AdmitSnapshot{RunningByOwner: map[int64]int{}, RunningByKind: map[job.Kind]int{}}
	e.mu.Lock()
	for _, h := range e.running {
		if !h.released.Load() {
			s.RunningByOwner[h.owner]++
			s.RunningByKind[h.kind.OrNZB()]++
		}
	}
	e.mu.Unlock()
	return s
}

// HeldBy reports whether one of Options.Admitters holds the queued job j, and
// which. It changes nothing; the queue shows it as the reason the job waits.
func (e *Engine) HeldBy(j job.Job) (Hold, bool) {
	if j.State != job.Queued {
		return Hold{}, false
	}
	admitters := e.o.Admitters
	if e.o.MaxJobsByKind != nil {
		admitters = append(slices.Clone(admitters), e.protocolAdmitter())
	}
	if len(admitters) == 0 {
		return Hold{}, false
	}
	snap := e.runningSnapshot()
	for _, a := range admitters {
		if ok, why := a.Admit(j, snap); !ok {
			h := Hold{Kind: a.Kind(), Reason: why}
			if pa, ok := a.(ParamAdmitter); ok {
				h.Params = pa.HoldParams(j)
			}
			return h, true
		}
	}
	return Hold{}, false
}

// builtinAdmitters are the holds the engine itself knows. spaceHeld is
// whether the free-space hold is on this tick.
func (e *Engine) builtinAdmitters(spaceHeld bool) []Admitter {
	return []Admitter{
		// A hold for lack of space keeps back new jobs. Forced jobs pass it
		// (they run down to the hard floor, see Force), and so do jobs that
		// already have data: they are in progress, not new, and wait for space
		// in waiting_for_space with their files kept.
		AdmitFunc{"low_disk", func(j job.Job, _ *AdmitSnapshot) (bool, string) {
			if spaceHeld && !e.isForced(j.ID) && !exists(e.jobDir(j.ID)) {
				return false, "free space is low"
			}
			return true, ""
		}},
		// A schedule rule scoped to the job's category holds it back.
		AdmitFunc{"schedule_rule", func(j job.Job, _ *AdmitSnapshot) (bool, string) {
			if e.heldByCategory(policyKey(j.Category), e.isForced(j.ID)) {
				return false, "a schedule rule holds this category"
			}
			return true, ""
		}},
		// Too new: it stays queued and takes no slot, the jobs behind it start.
		AdmitFunc{"propagation", func(j job.Job, _ *AdmitSnapshot) (bool, string) {
			if _, wait := e.PropagationHold(j); wait {
				return false, "waiting for the post to propagate"
			}
			return true, ""
		}},
	}
}

// pickAdmitters are the predicates of one tick: the built-in ones, the cap of the job's protocol and
// Options.Admitters.
func (e *Engine) pickAdmitters(spaceHeld bool) []Admitter {
	out := e.builtinAdmitters(spaceHeld)
	if e.o.MaxJobsByKind != nil {
		out = append(out, e.protocolAdmitter())
	}
	return append(out, e.o.Admitters...)
}

// KindProtocolFull is the hold of a queued job whose protocol already has its cap of jobs downloading.
const KindProtocolFull = "protocol_full"

// protocolCap holds a queued job while its protocol has as many jobs downloading as the cap the user
// set for it (GONZBD-307). It takes no slot of the global limit and does not hold back the jobs of
// other protocols. It never stops a running job: lowering a cap only holds new ones.
type protocolCap struct{ limits map[job.Kind]int }

func (protocolCap) Kind() string { return KindProtocolFull }

func (c protocolCap) Admit(j job.Job, snap *AdmitSnapshot) (bool, string) {
	k := j.Kind.OrNZB()
	n := c.limits[k]
	if n > 0 && snap.RunningByKind[k] >= n {
		return false, fmt.Sprintf("Limit of %d %s jobs downloading at once", n, k)
	}
	return true, ""
}

func (c protocolCap) HoldParams(j job.Job) map[string]any {
	k := j.Kind.OrNZB()
	return map[string]any{"protocol": string(k), "limit": c.limits[k]}
}

// protocolAdmitter reads the caps once, so the predicate itself touches no database.
func (e *Engine) protocolAdmitter() Admitter { return protocolCap{limits: e.o.MaxJobsByKind()} }

// picker walks the queued jobs in the order they may start and hands out the
// next one that every admitter accepts and for which a slot is free.
type picker struct {
	e         *Engine
	admitters []Admitter
	snap      *AdmitSnapshot
	running   map[string]bool // jobs that still have a run handle
	free      int
	first     []job.Job // the forced jobs, then (without turns) every other job, in start order
	i         int
	turns     *fairIter // the jobs after first, in turns over their owners; nil when off
}

// pickNext is step 1 of the three above for the queued jobs of one tick, given
// in queue order. free is the number of free slots; spaceHeld says the
// free-space hold is on.
func (e *Engine) pickNext(queued []job.Job, pol map[string]CategoryPolicy, free int, spaceHeld bool) *picker {
	startOrder(queued, pol)
	if e.o.SmallFirst != nil {
		smallFirst(queued, e.o.SmallFirst())
	}
	// Forced jobs start first and do not wait for a free slot.
	slices.SortStableFunc(queued, func(a, b job.Job) int {
		return b2i(e.isForced(b.ID)) - b2i(e.isForced(a.ID))
	})
	p := &picker{
		e: e, free: free, snap: e.runningSnapshot(),
		admitters: e.pickAdmitters(spaceHeld),
		first:     queued,
	}
	e.mu.Lock()
	p.running = make(map[string]bool, len(e.running))
	for id := range e.running {
		p.running[id] = true
	}
	e.mu.Unlock()
	if e.o.FairOrder != nil && e.o.FairOrder() {
		n := 0
		for n < len(queued) && e.startsFirst(queued[n]) {
			n++
		}
		if rest := queued[n:]; e.fair.worthIt(rest, p.snap) {
			p.first = queued[:n]
			p.turns = e.fair.iter(rest, e.ownerWeight)
		}
	}
	return p
}

// startsFirst says the job goes before the turns: it was forced, or has the
// Force priority.
func (e *Engine) startsFirst(j job.Job) bool {
	return j.Priority >= ForcePriority || e.isForced(j.ID)
}

// next returns the next job to start, or false when none may start now.
func (p *picker) next() (job.Job, bool) {
	for p.i < len(p.first) {
		j := p.first[p.i]
		p.i++
		if p.accepts(j) {
			return j, true
		}
	}
	if p.turns != nil {
		return p.turns.next(p.accepts)
	}
	return job.Job{}, false
}

// accepts is steps 2 and 3 for one job: it has no run yet, a slot is free (a
// forced job needs none) and every admitter admits it.
func (p *picker) accepts(j job.Job) bool {
	if p.running[j.ID] || (p.free <= 0 && !p.e.isForced(j.ID)) {
		return false
	}
	for _, a := range p.admitters {
		if ok, _ := a.Admit(j, p.snap); !ok {
			return false
		}
	}
	return true
}

// started tells the picker that j began downloading.
func (p *picker) started(j job.Job) {
	p.free--
	p.snap.RunningByOwner[j.OwnerID]++
	p.snap.RunningByKind[j.Kind.OrNZB()]++
	p.running[j.ID] = true
}

// QuotaHold is HeldBy for the SABnzbd view, which needs the kind of the hold only: a job held by
// the download allowance shows as a paused job there.
func (e *Engine) QuotaHold(j job.Job) (kind string, held bool) {
	h, held := e.HeldBy(j)
	return h.Kind, held
}

// refusedRunning says a RunningAdmitter refuses the owner's running jobs.
func (e *Engine) refusedRunning(owner int64) bool {
	for _, a := range e.o.Admitters {
		if ra, ok := a.(RunningAdmitter); ok {
			if ok, _ := ra.AdmitRunning(owner); !ok {
				return true
			}
		}
	}
	return false
}
