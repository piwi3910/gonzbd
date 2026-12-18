package diagnose

import "fmt"

// FindingBudgetLimited is the code of the finding that says the buffer budget
// holds the downloads back (GONZBD-259).
const FindingBudgetLimited = "budget_limited"

// Finding is a specific, actionable observation next to the verdict.
type Finding struct {
	Code       string `json:"code"`
	Title      string `json:"title"`
	Summary    string `json:"summary"`
	Suggestion string `json:"suggestion"`
	Evidence   []Fact `json:"evidence"`
}

// Thresholds of the budget finding: the buffers count as full from budgetFull
// of the budget, and the network as below capacity under netBelow of the
// connection ceilings.
const (
	budgetFull = 0.90
	netBelow   = 0.85
)

// budgetLimited returns the finding that the buffers limit the download: the
// budget is automatic and already at its ceiling (its share of the memory
// limit), it is full, and the connections sit below their ceilings, so more
// requests would fit on the network but not in memory.
func (s Signals) budgetLimited() *Finding {
	if !s.MemoryBudgetAuto || s.MemoryBudget <= 0 || s.ConnCeiling <= 0 || s.ActiveDownloads <= 0 {
		return nil
	}
	atCeiling := s.MemoryBudgetWanted > s.MemoryBudgetMax && s.MemoryBudget >= 0.98*s.MemoryBudgetMax
	if !atCeiling {
		return nil
	}
	full := share(s.MemoryInUse, s.MemoryBudget)
	net := share(s.ActiveConns, s.ConnCeiling)
	if full < budgetFull || net >= netBelow {
		return nil
	}
	limit := "the memory limit"
	if s.MemoryLimit > 0 {
		limit = fmt.Sprintf("the memory limit of %s", fmtBytes(s.MemoryLimit))
	}
	return &Finding{
		Code:  FindingBudgetLimited,
		Title: "The buffer budget limits the download",
		Summary: fmt.Sprintf("Buffers are %s full while only %s of the connections are in use. The automatic budget is at its ceiling of %s (a share of %s), and the requests in flight call for %s.",
			pctOf(s.MemoryInUse, s.MemoryBudget), pctOf(s.ActiveConns, s.ConnCeiling), fmtBytes(s.MemoryBudgetMax), limit, fmtBytes(s.MemoryBudgetWanted)),
		Suggestion: fmt.Sprintf("Raise the container's memory limit so the automatic budget can grow, or set memory_budget (GONZBD_MEMORY_BUDGET) to a fixed size of at least %s if the container has the memory to spare.",
			fmtBytes(s.MemoryBudgetWanted)),
		Evidence: []Fact{
			{"memory_in_use", "Buffer memory", s.MemoryInUse, "bytes", "now"},
			{"memory_budget", "Memory budget", s.MemoryBudget, "bytes", "automatic, at its ceiling"},
			{"memory_budget_wanted", "Wanted by requests in flight", s.MemoryBudgetWanted, "bytes", "connections x pipeline depth x article size"},
			{"memory_limit", "Memory limit", s.MemoryLimit, "bytes", "0 = unknown"},
			{"connections_active", "Active connections", s.ActiveConns, "count", "mean over the window"},
			{"connections_ceiling", "Connection ceilings", s.ConnCeiling, "count", "sum over enabled servers"},
		},
	}
}

func fmtBytes(v float64) string {
	const mib = 1 << 20
	switch {
	case v >= 1<<30:
		return fmt.Sprintf("%.1f GiB", v/(1<<30))
	default:
		return fmt.Sprintf("%.0f MiB", v/mib)
	}
}
