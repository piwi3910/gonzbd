package membudget

import (
	"os"
	"path/filepath"
	"testing"
)

const (
	mib = int64(1 << 20)
	gib = int64(1 << 30)
)

func prod() Inputs {
	// The production case of 2026-12-17: one provider, 55 connections at
	// pipeline depth 8, a 4 GiB container.
	return Inputs{
		Servers: []Server{{Ceiling: 55, Depth: 8}},
		Limit:   4 * gib, LimitSource: SourceCgroupV2,
	}
}

// TestAutoBudgetFromLimitAndInFlight fails if the automatic budget does not
// cover the requests in flight, drops under 256 MiB, or takes more than a
// quarter of the memory limit.
func TestAutoBudgetFromLimitAndInFlight(t *testing.T) {
	t.Run("covers 55 x 8 in flight where 256 MiB did not", func(t *testing.T) {
		p := Size(prod())
		if p.Slots != 440 {
			t.Fatalf("slots = %d, want 440", p.Slots)
		}
		if p.Budget < 440*mib || p.Budget > gib {
			t.Fatalf("budget = %d MiB, want 440 MiB to 1 GiB", p.Budget/mib)
		}
		if p.Budget>>20 < int64(p.Slots) {
			t.Fatalf("budget holds %d slots at 1 MiB, want %d: it would cap the tuner", p.Budget>>20, p.Slots)
		}
		if p.AtCeiling() {
			t.Fatal("440 requests fit in 25% of 4 GiB, yet the budget is at its ceiling")
		}
	})
	t.Run("never below 256 MiB", func(t *testing.T) {
		in := prod()
		in.Servers = []Server{{Ceiling: 4, Depth: 1}}
		if p := Size(in); p.Budget != 256*mib {
			t.Fatalf("budget = %d MiB, want the 256 MiB floor", p.Budget/mib)
		}
	})
	t.Run("at most a quarter of the memory limit", func(t *testing.T) {
		in := prod()
		in.Servers = []Server{{Ceiling: 200, Depth: 8}} // 1600 requests
		p := Size(in)
		if p.Budget != gib || p.Max != gib {
			t.Fatalf("budget = %d MiB, max = %d MiB, want 1 GiB (25%% of 4 GiB)", p.Budget/mib, p.Max/mib)
		}
		if !p.AtCeiling() {
			t.Fatal("1600 requests do not fit, yet AtCeiling is false")
		}
	})
	t.Run("a small limit does not lower the floor", func(t *testing.T) {
		in := prod()
		in.Limit = 512 * mib
		if p := Size(in); p.Budget != 256*mib {
			t.Fatalf("budget = %d MiB, want 256 MiB", p.Budget/mib)
		}
	})
	t.Run("the article size seen counts, with headroom", func(t *testing.T) {
		in := prod()
		in.ArticleBytes = 4 << 20
		p := Size(in)
		if want := int64(440) * 5 * mib; p.Wanted != want {
			t.Fatalf("wanted = %d, want %d (440 x 4 MiB x 1.25)", p.Wanted, want)
		}
	})
	t.Run("no limit known", func(t *testing.T) {
		in := prod()
		in.Limit, in.LimitSource = 0, ""
		in.Servers = []Server{{Ceiling: 200, Depth: 8}}
		if p := Size(in); p.Budget != DefaultMax {
			t.Fatalf("budget = %d MiB, want %d MiB", p.Budget/mib, DefaultMax/mib)
		}
	})
	t.Run("an account's entries share its allowance", func(t *testing.T) {
		got := Slots([]Server{
			{Ceiling: 20, Depth: 8, Account: "a", AccountMax: 30},
			{Ceiling: 20, Depth: 4, Account: "a", AccountMax: 30},
			{Ceiling: 10, Depth: 2},
		})
		if want := 30*8 + 10*2; got != want {
			t.Fatalf("slots = %d, want %d", got, want)
		}
	})
}

func writeFile(t *testing.T, path, v string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(v), 0o600); err != nil {
		t.Fatal(err)
	}
}

// TestMemoryLimitSources fails if the limit is not read from cgroup v2, then
// cgroup v1, or does not fall back to physical memory when there is none.
func TestMemoryLimitSources(t *testing.T) {
	t.Run("cgroup v2", func(t *testing.T) {
		root := t.TempDir()
		writeFile(t, filepath.Join(root, "memory.max"), "4294967296\n")
		if n, src := Limit(root, 64*gib); n != 4*gib || src != SourceCgroupV2 {
			t.Fatalf("got %d %q", n, src)
		}
	})
	t.Run("cgroup v1", func(t *testing.T) {
		root := t.TempDir()
		writeFile(t, filepath.Join(root, "memory", "memory.limit_in_bytes"), "2147483648\n")
		if n, src := Limit(root, 64*gib); n != 2*gib || src != SourceCgroupV1 {
			t.Fatalf("got %d %q", n, src)
		}
	})
	t.Run("unlimited falls back to physical", func(t *testing.T) {
		root := t.TempDir()
		writeFile(t, filepath.Join(root, "memory.max"), "max\n")
		if n, src := Limit(root, 8*gib); n != 8*gib || src != SourcePhysical {
			t.Fatalf("v2 max: got %d %q", n, src)
		}
		v1 := t.TempDir()
		writeFile(t, filepath.Join(v1, "memory", "memory.limit_in_bytes"), "9223372036854771712\n")
		if n, src := Limit(v1, 8*gib); n != 8*gib || src != SourcePhysical {
			t.Fatalf("v1 unlimited: got %d %q", n, src)
		}
	})
	t.Run("a limit above the machine is the machine", func(t *testing.T) {
		root := t.TempDir()
		writeFile(t, filepath.Join(root, "memory.max"), "68719476736\n")
		if n, src := Limit(root, 8*gib); n != 8*gib || src != SourcePhysical {
			t.Fatalf("got %d %q", n, src)
		}
	})
	t.Run("nothing known", func(t *testing.T) {
		if n, src := Limit(t.TempDir(), 0); n != 0 || src != "" {
			t.Fatalf("got %d %q", n, src)
		}
	})
}

// TestFixedBudgetUnchanged fails if a budget the user set is recomputed: its
// plan is the set value, with no ceiling above it and nothing to follow.
func TestFixedBudgetUnchanged(t *testing.T) {
	p := FixedPlan(512 * mib)
	if p.Source != Fixed || p.Budget != 512*mib || p.Target != 512*mib || p.Max != 512*mib || p.AtCeiling() {
		t.Fatalf("fixed plan = %+v", p)
	}
}

// TestAutoBudgetFollowsConfig fails if the budget ignores a changed ceiling,
// pipeline depth (the pipelining check lowering it), article size or memory
// limit, moves by more than a bounded step, or drops below what is held.
func TestAutoBudgetFollowsConfig(t *testing.T) {
	in := prod()
	var applied []int64
	c := NewController(Floor, func() Inputs { return in }, func(p Plan) int64 {
		applied = append(applied, p.Budget)
		return p.Budget
	})
	settle := func() Plan {
		var p Plan
		for range 100 {
			p = c.Step()
			if p.Budget == p.Target {
				return p
			}
		}
		t.Fatalf("budget %d never reached its target %d", p.Budget, p.Target)
		return p
	}

	p := settle()
	if p.Budget != Size(in).Target {
		t.Fatalf("budget %d, want %d", p.Budget, Size(in).Target)
	}
	for i := 1; i < len(applied); i++ {
		if d := applied[i] - applied[i-1]; d > max(StepMin, applied[i-1]/4) {
			t.Fatalf("step %d grew the budget by %d MiB, over the bound", i, d/mib)
		}
	}

	t.Run("pipelining check lowers the depth", func(t *testing.T) {
		in.Servers = []Server{{Ceiling: 55, Depth: 1}}
		if p := settle(); p.Budget != Floor {
			t.Fatalf("budget %d MiB at depth 1, want the %d MiB floor", p.Budget/mib, Floor/mib)
		}
	})
	t.Run("a raised connection ceiling grows it", func(t *testing.T) {
		in.Servers = []Server{{Ceiling: 55, Depth: 8}, {Ceiling: 40, Depth: 8}}
		if p := settle(); p.Budget < 760*mib {
			t.Fatalf("budget %d MiB, want at least 760", p.Budget/mib)
		}
	})
	t.Run("a larger article grows it", func(t *testing.T) {
		before := c.Last().Budget
		in.ArticleBytes = 2 << 20
		if p := settle(); p.Budget <= before {
			t.Fatalf("budget %d MiB did not grow from %d MiB", p.Budget/mib, before/mib)
		}
	})
	t.Run("a lower memory limit lowers the ceiling", func(t *testing.T) {
		in.Limit = 2 * gib
		if p := settle(); p.Budget != 512*mib || p.Max != 512*mib {
			t.Fatalf("budget %d MiB, max %d MiB, want 512 (25%% of 2 GiB)", p.Budget/mib, p.Max/mib)
		}
	})
	t.Run("never below what is held", func(t *testing.T) {
		in.Servers = []Server{{Ceiling: 4, Depth: 1}} // wants only the floor
		in.Used = 500*mib + 1
		for range 100 {
			if p := c.Step(); p.Budget < in.Used {
				t.Fatalf("budget %d below the %d held", p.Budget, in.Used)
			}
		}
		in.Used = 0
		if p := settle(); p.Budget != Floor {
			t.Fatalf("budget %d MiB after the buffers freed, want the floor", p.Budget/mib)
		}
	})
}

// TestControllerWakesOnPoke fails if a poke does not recompute and Run does
// not stop with its context.
func TestControllerWakesOnPoke(t *testing.T) {
	in := prod()
	steps := make(chan int64, 64)
	c := NewController(Floor, func() Inputs { return in }, func(p Plan) int64 {
		select {
		case steps <- p.Budget:
		default:
		}
		return p.Budget
	})
	c.Every, c.StepEvery = 24*3600*1e9, 1e6 // the ticker never fires in the test
	ctx, cancel := contextWithCancel()
	done := make(chan struct{})
	go func() { c.Run(ctx); close(done) }()
	waitFor := func(want int64) {
		t.Helper()
		for {
			select {
			case b := <-steps:
				if b == want {
					return
				}
			case <-after(5):
				t.Fatalf("budget never reached %d MiB", want/mib)
			}
		}
	}
	waitFor(Size(in).Target)
	in.Servers = []Server{{Ceiling: 4, Depth: 1}}
	c.Poke()
	waitFor(Floor)
	cancel()
	select {
	case <-done:
	case <-after(5):
		t.Fatal("Run did not stop with its context")
	}
}
