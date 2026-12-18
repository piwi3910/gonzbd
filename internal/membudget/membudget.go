// Package membudget sizes the download buffer budget from what the downloads
// need (requests in flight x the decoded article size) and from the memory
// gonzbd may use (the container's cgroup limit, else physical memory).
//
// A budget set by the user (memory_budget, GONZBD_MEMORY_BUDGET) stays fixed;
// only memory_budget 0 is automatic. The Controller recomputes the budget on
// config events and a slow ticker, and moves it in bounded steps, never below
// what is held (GONZBD-259).
package membudget

import (
	"context"
	"sync"
	"time"
)

const (
	// Floor is the smallest automatic budget: the former fixed default.
	Floor int64 = 256 << 20
	// SlotBytes is the least a request in flight is budgeted for. It matches
	// the tuner's slot budget (1 MiB per slot, ADR-12), so the budget never
	// caps the connections the tuner may open.
	SlotBytes int64 = 1 << 20
	// MaxShare is the largest part of the memory limit the budget may take:
	// the rest is for gonzbd itself and the PAR2 and extract workers.
	MaxShare = 0.25
	// DefaultMax caps the budget when no memory limit can be read.
	DefaultMax int64 = 1 << 30
	// DefaultArticle is the decoded article size assumed until enough
	// articles were seen.
	DefaultArticle int64 = 750_000
	// Headroom multiplies the typical article size.
	Headroom = 1.25
	// StepMin is the least one move changes the budget by; a move is
	// otherwise a quarter of the budget.
	StepMin int64 = 32 << 20
	// MinSeen is how many articles must be seen before their size counts.
	MinSeen int64 = 200

	Automatic = "automatic"
	Fixed     = "fixed"
)

// Server is what one enabled server contributes: the connections it may use
// and the pipeline depth in effect (lowered by the automatic pipelining check).
type Server struct {
	Ceiling int
	Depth   int
	// Account and AccountMax: entries of one account share its allowance.
	Account    string
	AccountMax int
}

// Inputs is everything the budget follows.
type Inputs struct {
	Servers []Server
	// ArticleBytes is the typical decoded article size seen; 0 = unknown.
	ArticleBytes int64
	// Limit is the memory limit in bytes; 0 = unknown. LimitSource says where
	// it came from: "cgroup v2", "cgroup v1", "physical" or "".
	Limit       int64
	LimitSource string
	// Used is what the budget holds right now.
	Used int64
}

// Plan is the result of sizing.
type Plan struct {
	Source      string // Automatic or Fixed
	Budget      int64  // the budget in force (applied)
	Target      int64  // where the budget is heading; equal to Budget once reached
	Wanted      int64  // what the requests in flight need, before the limits
	Max         int64  // the ceiling of the automatic budget (share of the limit)
	Slots       int    // requests in flight: sum of ceiling x effective depth
	Article     int64  // bytes budgeted per request in flight
	Limit       int64  // memory limit used, 0 = unknown
	LimitSource string // "cgroup v2", "cgroup v1", "physical" or ""
}

// AtCeiling reports that the requests in flight want more than the budget may
// be: the automatic budget sits at its ceiling.
func (p Plan) AtCeiling() bool { return p.Source == Automatic && p.Wanted > p.Max && p.Budget >= p.Max }

// Slots returns the requests in flight the servers allow: connection ceiling x
// effective pipeline depth, summed over servers. Entries of one account share
// the account's connection allowance, so they count at most AccountMax
// connections at their deepest depth.
func Slots(servers []Server) int {
	type acc struct{ conns, depth, max int }
	accounts := map[string]*acc{}
	total := 0
	for _, s := range servers {
		c, d := max(s.Ceiling, 0), max(s.Depth, 1)
		if s.Account == "" || s.AccountMax <= 0 {
			total += c * d
			continue
		}
		a := accounts[s.Account]
		if a == nil {
			a = &acc{max: s.AccountMax}
			accounts[s.Account] = a
		}
		a.conns += c
		a.depth = max(a.depth, d)
	}
	for _, a := range accounts {
		total += min(a.conns, a.max) * a.depth
	}
	return total
}

// Size computes the automatic budget the inputs call for, before any step.
func Size(in Inputs) Plan {
	p := Plan{Source: Automatic, Limit: in.Limit, LimitSource: in.LimitSource}
	p.Slots = Slots(in.Servers)
	art := in.ArticleBytes
	if art <= 0 {
		art = DefaultArticle
	}
	art = min(max(art, 64<<10), 16<<20)
	p.Article = max(SlotBytes, int64(float64(art)*Headroom))
	p.Wanted = int64(p.Slots) * p.Article
	p.Max = DefaultMax
	if in.Limit > 0 {
		p.Max = int64(float64(in.Limit) * MaxShare)
	}
	p.Max = max(p.Max, Floor) // a small limit never lowers the budget below the floor
	p.Target = min(max(p.Wanted, Floor), p.Max)
	p.Budget = p.Target
	return p
}

// Next moves cur toward target by one bounded step and never below used,
// rounded up to a whole MiB.
func Next(cur, target, used int64) int64 {
	step := max(StepMin, cur/4)
	next := target
	switch {
	case target > cur:
		next = min(target, cur+step)
	case target < cur:
		next = max(target, cur-step)
	}
	held := (used + (1<<20 - 1)) &^ (1<<20 - 1)
	return max(next, min(held, max(cur, target)))
}

// Controller recomputes the automatic budget. It never spins: it waits on a
// slow ticker and on Poke, and between the steps of a long move it waits a
// second.
type Controller struct {
	// Inputs gathers the current inputs; Apply puts a plan's Budget in force
	// and returns what the engine accepted.
	Inputs func() Inputs
	Apply  func(Plan) int64
	// Every is the slow ticker; default 15 s.
	Every time.Duration
	// StepEvery is the wait between the steps of one move; default 1 s.
	StepEvery time.Duration

	poke chan struct{}
	mu   sync.Mutex
	cur  int64
	last Plan
}

// NewController returns a Controller whose budget starts at start.
func NewController(start int64, in func() Inputs, apply func(Plan) int64) *Controller {
	return &Controller{Inputs: in, Apply: apply, cur: start, poke: make(chan struct{}, 1)}
}

// Poke asks for a recomputation soon (a server, pipeline or limit changed).
// It never blocks.
func (c *Controller) Poke() {
	select {
	case c.poke <- struct{}{}:
	default:
	}
}

// Last returns the plan applied last.
func (c *Controller) Last() Plan {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.last
}

// Step recomputes once and applies one bounded step.
func (c *Controller) Step() Plan {
	in := c.Inputs()
	p := Size(in)
	c.mu.Lock()
	p.Budget = Next(c.cur, p.Target, in.Used)
	c.mu.Unlock()
	p.Budget = c.Apply(p)
	c.mu.Lock()
	c.cur, c.last = p.Budget, p
	c.mu.Unlock()
	return p
}

// Run steps until ctx ends.
func (c *Controller) Run(ctx context.Context) {
	every, gap := c.Every, c.StepEvery
	if every <= 0 {
		every = 15 * time.Second
	}
	if gap <= 0 {
		gap = time.Second
	}
	tick := time.NewTicker(every)
	defer tick.Stop()
	for {
		p := c.Step()
		for p.Budget != p.Target {
			select {
			case <-ctx.Done():
				return
			case <-time.After(gap):
			}
			next := c.Step()
			if next.Budget == p.Budget {
				break // held up by what is in use; the ticker retries
			}
			p = next
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		case <-c.poke:
		}
	}
}

// FixedPlan describes a budget the user set: it is never recomputed.
func FixedPlan(n int64) Plan { return Plan{Source: Fixed, Budget: n, Target: n, Max: n} }
