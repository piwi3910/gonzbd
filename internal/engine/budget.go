package engine

// BudgetInfo says how the memory budget was sized (GONZBD-259). The engine
// only carries it for Stats; the sizing lives in internal/membudget.
type BudgetInfo struct {
	Source      string // "automatic", or "fixed" for a budget the user set
	Wanted      int64  // what the requests in flight need
	Max         int64  // the ceiling of the budget (share of the memory limit)
	Slots       int    // requests in flight the servers allow
	Article     int64  // bytes budgeted per request in flight
	Limit       int64  // memory limit the ceiling follows, 0 = unknown
	LimitSource string // "cgroup v2", "cgroup v1", "physical" or ""
}

// BudgetInfo returns how the budget was sized; Source is "fixed" until
// SetMemoryBudget says otherwise.
func (e *Engine) BudgetInfo() BudgetInfo {
	if b := e.budget.Load(); b != nil {
		return *b
	}
	return BudgetInfo{Source: "fixed", Max: e.o.MemoryBudget}
}

// SetMemoryBudget changes the memory budget at run time and records how it was
// sized. It never goes below what articles in flight hold, and it returns the
// budget in force. Waiting articles are woken, so a raise takes effect at
// once.
func (e *Engine) SetMemoryBudget(n int64, info BudgetInfo) int64 {
	e.mem.mu.Lock()
	n = max(n, e.mem.used, 1)
	if e.mem.cap != n {
		e.mem.cap = n
		e.mem.broadcastLocked()
	}
	e.mem.mu.Unlock()
	e.budget.Store(&info)
	return n
}
