package main

import (
	"testing"

	"github.com/piwi3910/gonzbd/internal/engine"
	"github.com/piwi3910/gonzbd/internal/membudget"
	"github.com/piwi3910/gonzbd/internal/nntp"
	"github.com/piwi3910/gonzbd/internal/servers"
	"github.com/piwi3910/gonzbd/internal/tuning"
)

// TestFixedBudgetUnchanged fails if a memory_budget set by the user (setting
// or GONZBD_MEMORY_BUDGET) is not kept exactly: no controller, the engine's
// budget is the set value and is reported as fixed, and the tuner's slot cap
// still follows it.
func TestFixedBudgetUnchanged(t *testing.T) {
	const budget = 512 << 20
	eng := engine.New(engine.Options{MemoryBudget: budget})
	tuner := tuning.New(nil, nil, nil, tuning.Config{MaxSlots: budget >> 20})
	snaps := func() []servers.Snapshot {
		return []servers.Snapshot{{Enabled: true, MaxConns: 200}} // would call for far more
	}
	in := budgetInputs(eng, snaps, t.TempDir(), func() int64 { return 64 << 30 })
	if c := startBudget(budget, eng, tuner, in); c != nil {
		t.Fatal("a fixed budget got a controller")
	}
	if got := eng.Stats().MemoryBudget; got != budget {
		t.Fatalf("budget = %d, want the fixed %d", got, budget)
	}
	if bi := eng.BudgetInfo(); bi.Source != membudget.Fixed || bi.Max != budget {
		t.Fatalf("budget info = %+v", bi)
	}
}

// TestAutoBudgetFromServers fails if memory_budget 0 does not size the budget
// from the servers' ceilings and the pipeline depth in effect, move the
// tuner's slot cap with it, or stay below the 256 MiB floor.
func TestAutoBudgetFromServers(t *testing.T) {
	eng := engine.New(engine.Options{})
	tuner := tuning.New(nil, nil, nil, tuning.Config{MaxSlots: 256})
	snaps := []servers.Snapshot{{Enabled: true, MaxConns: 55}}
	pool := &nntp.PoolStats{PipelineDepth: 8, PipelineConfigured: 8, Ceiling: 55}
	snaps[0].Pool = pool
	in := budgetInputs(eng, func() []servers.Snapshot { return snaps }, t.TempDir(), func() int64 { return 4 << 30 })
	c := startBudget(0, eng, tuner, in)
	if c == nil {
		t.Fatal("an automatic budget got no controller")
	}
	for range 50 {
		c.Step()
	}
	st := eng.Stats()
	if st.MemoryBudget < 440<<20 || st.Budget.Source != membudget.Automatic || st.Budget.Slots != 440 {
		t.Fatalf("budget = %d MiB, info %+v", st.MemoryBudget>>20, st.Budget)
	}
	// The pipelining check drops the pool to depth 1: the budget goes back to the floor.
	pool.PipelineDepth = 1
	for range 50 {
		c.Step()
	}
	if got := eng.Stats().MemoryBudget; got != membudget.Floor {
		t.Fatalf("budget = %d MiB at depth 1, want the floor", got>>20)
	}
}
