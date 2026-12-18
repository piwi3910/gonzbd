package diagnose

import (
	"strings"
	"testing"
)

// capped is the production case once the automatic budget sits at its ceiling:
// the buffers are full while the connections are half used.
func capped() Signals {
	s := busy()
	s.ActiveConns, s.ConnCeiling = 55, 112
	s.MemoryBudget, s.MemoryInUse = 1024*mb, 1010*mb
	s.MemoryBudgetAuto, s.MemoryBudgetMax, s.MemoryBudgetWanted = true, 1024*mb, 1500*mb
	s.MemoryLimit = 4096 * mb
	return s
}

// TestBudgetLimitedFinding fails if Diagnostics does not say the buffers limit
// the download when the automatic budget is full at its ceiling while the
// network is below capacity (with the figures and the advice to raise the
// container memory or set a budget), or says so when any of those is false.
func TestBudgetLimitedFinding(t *testing.T) {
	t.Run("says so with the figures and the advice", func(t *testing.T) {
		b := VerdictFromEvidence(capped())
		if len(b.Findings) != 1 || b.Findings[0].Code != FindingBudgetLimited {
			t.Fatalf("findings = %+v", b.Findings)
		}
		f := b.Findings[0]
		for _, want := range []string{"99%", "49%", "1.0 GiB", "4.0 GiB", "1.5 GiB"} {
			if !strings.Contains(f.Summary, want) {
				t.Errorf("summary lacks %q: %s", want, f.Summary)
			}
		}
		for _, want := range []string{"container's memory limit", "memory_budget"} {
			if !strings.Contains(f.Suggestion, want) {
				t.Errorf("suggestion lacks %q: %s", want, f.Suggestion)
			}
		}
		if len(f.Evidence) == 0 {
			t.Error("no evidence figures")
		}
	})
	for name, change := range map[string]func(*Signals){
		"a fixed budget (the user chose it)": func(s *Signals) { s.MemoryBudgetAuto = false },
		"the budget can still grow":          func(s *Signals) { s.MemoryBudget = 600 * mb; s.MemoryInUse = 590 * mb },
		"the requests fit under the ceiling": func(s *Signals) { s.MemoryBudgetWanted = 900 * mb },
		"the buffers are not full":           func(s *Signals) { s.MemoryInUse = 300 * mb },
		"the network is at capacity":         func(s *Signals) { s.ActiveConns = 105 },
		"nothing is downloading":             func(s *Signals) { s.ActiveDownloads = 0 },
	} {
		t.Run("not for "+name, func(t *testing.T) {
			s := capped()
			change(&s)
			if b := VerdictFromEvidence(s); len(b.Findings) != 0 {
				t.Fatalf("findings = %+v", b.Findings)
			}
		})
	}
}
