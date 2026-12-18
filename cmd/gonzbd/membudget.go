package main

import (
	"github.com/piwi3910/gonzbd/internal/engine"
	"github.com/piwi3910/gonzbd/internal/membudget"
	"github.com/piwi3910/gonzbd/internal/servers"
	"github.com/piwi3910/gonzbd/internal/tuning"
)

// budgetInputs gathers what the automatic memory budget follows (GONZBD-259):
// each enabled server's connection ceiling and the pipeline depth in effect
// (the automatic pipelining check may have lowered it), the decoded article
// size seen so far, the memory limit and what the budget holds now.
func budgetInputs(eng *engine.Engine, snaps func() []servers.Snapshot, cgroupRoot string, physical func() int64) func() membudget.Inputs {
	return func() membudget.Inputs {
		var in membudget.Inputs
		for _, s := range snaps() {
			if !s.Enabled {
				continue
			}
			sv := membudget.Server{Ceiling: s.MaxConns, Depth: 1, Account: s.AccountID, AccountMax: s.AccountMaxConns}
			if p := s.Pool; p != nil {
				if p.Ceiling > 0 {
					sv.Ceiling = min(sv.Ceiling, p.Ceiling)
				}
				sv.Depth = max(p.PipelineDepth, 1)
			}
			in.Servers = append(in.Servers, sv)
		}
		st := eng.Stats()
		if st.ArticlesOK >= membudget.MinSeen {
			in.ArticleBytes = st.DecodedBytes / st.ArticlesOK
		}
		in.Used = st.MemoryInUse
		in.Limit, in.LimitSource = membudget.Limit(cgroupRoot, physical())
		return in
	}
}

// startBudget puts the memory budget under control and returns its controller,
// nil for a budget the user set: memory_budget / GONZBD_MEMORY_BUDGET above 0
// stays fixed.
func startBudget(cfgBudget int64, eng *engine.Engine, tuner *tuning.Tuner, in func() membudget.Inputs) *membudget.Controller {
	if cfgBudget > 0 {
		eng.SetMemoryBudget(cfgBudget, engine.BudgetInfo{Source: membudget.Fixed, Max: cfgBudget})
		return nil
	}
	c := membudget.NewController(membudget.Floor, in, func(p membudget.Plan) int64 {
		n := eng.SetMemoryBudget(p.Budget, engine.BudgetInfo{
			Source: membudget.Automatic, Wanted: p.Wanted, Max: p.Max, Slots: p.Slots,
			Article: p.Article, Limit: p.Limit, LimitSource: p.LimitSource,
		})
		tuner.SetMaxSlots(int(n >> 20))
		return n
	})
	c.Step() // the first budget is in force before the first download
	return c
}
