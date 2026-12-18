package collect_test

import (
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/engine"
	"github.com/piwi3910/gonzbd/internal/metrics"
	"github.com/piwi3910/gonzbd/internal/metrics/collect"
)

// TestBudgetMetrics fails if the metrics and the summary do not say whether
// the memory budget is automatic or fixed, with its ceiling, what the requests
// in flight call for and the memory limit it follows (GONZBD-259).
func TestBudgetMetrics(t *testing.T) {
	const mib = 1 << 20
	look := func(e *engine.Engine) (map[string]float64, metrics.Summary) {
		r := metrics.NewRegistry()
		r.Register(collect.Engine(e))
		fams := r.Gather()
		got := map[string]float64{}
		for _, n := range []string{metrics.NameMemoryBudget, metrics.NameMemoryBudgetAuto, metrics.NameMemoryBudgetMax, metrics.NameMemoryBudgetWant, metrics.NameMemoryLimit} {
			v, ok := metrics.Lookup(fams, n)
			if !ok {
				t.Fatalf("metric %s is not exposed", n)
			}
			got[n] = v
		}
		now := time.Now()
		return got, metrics.Summarize(fams, nil, now, now.Add(-time.Second))
	}

	t.Run("automatic", func(t *testing.T) {
		e := engine.New(engine.Options{})
		e.SetMemoryBudget(512*mib, engine.BudgetInfo{Source: "automatic", Wanted: 440 * mib, Max: 1024 * mib, Slots: 440, Limit: 4096 * mib, LimitSource: "cgroup v2"})
		m, sum := look(e)
		if m[metrics.NameMemoryBudget] != 512*mib || m[metrics.NameMemoryBudgetAuto] != 1 || m[metrics.NameMemoryBudgetMax] != 1024*mib ||
			m[metrics.NameMemoryBudgetWant] != 440*mib || m[metrics.NameMemoryLimit] != 4096*mib {
			t.Fatalf("metrics = %v", m)
		}
		l := sum.Local
		if !l.MemoryBudgetAuto || l.MemoryBudgetMax != 1024*mib || l.MemoryBudgetWanted != 440*mib || l.MemoryLimit != 4096*mib {
			t.Fatalf("summary local = %+v", l)
		}
	})
	t.Run("fixed", func(t *testing.T) {
		e := engine.New(engine.Options{MemoryBudget: 300 * mib})
		m, sum := look(e)
		if m[metrics.NameMemoryBudget] != 300*mib || m[metrics.NameMemoryBudgetAuto] != 0 || sum.Local.MemoryBudgetAuto {
			t.Fatalf("a fixed budget reads as automatic: %v %+v", m, sum.Local)
		}
	})
}
