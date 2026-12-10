package bench

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"
)

func par2Cfg() Config {
	c := Preset("par2-repair")
	c.Size, c.Files, c.Conns, c.ArticleSize, c.SliceSize = 6<<20, 3, 4, 64<<10, 32<<10
	c.InProcess = true
	return c
}

// TestPar2RepairScenario fails if articles the server lacks stop leaving
// holes that PAR2 verify+repair then restores, or if the repair phase stops
// reporting its time, CPU and memory.
func TestPar2RepairScenario(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	res, err := Run(ctx, par2Cfg())
	if err != nil {
		t.Fatal(err)
	}
	r := res.Repair
	if r == nil || !r.Repaired || r.BadSlices == 0 || res.Missing == 0 || !res.Verified {
		t.Fatalf("repair result: %+v (missing articles %d)", r, res.Missing)
	}
	if r.RepairWall <= 0 || r.TotalCPU <= 0 || r.PeakRSS <= 0 || r.Kernel == "" || r.RepairMBps <= 0 {
		t.Fatalf("incomplete repair figures: %+v", r)
	}
	if h := Human(res); !strings.Contains(h, "repair ") || !strings.Contains(h, "not the engine") {
		t.Fatalf("report lacks the repair section or the caveat:\n%s", h)
	}
	lines := strings.Split(BenchLine(res), "\n")
	if len(lines) != 2 || !strings.HasPrefix(lines[1], "BenchmarkPar2Repair/") || !strings.Contains(lines[1], "cpu-s/op") {
		t.Fatalf("bench lines %q", lines)
	}
}

// TestPar2RepairChildServer fails if the child server stops building and
// serving a direct scenario's release (the NZB reaches the parent through the
// shared directory).
func TestPar2RepairChildServer(t *testing.T) {
	if os.Getenv("GONZBD_BENCH_CHILD") == "1" {
		return
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cfg := par2Cfg()
	cfg.InProcess = false
	cfg.ChildCmd = []string{"env", "GONZBD_BENCH_CHILD=1", exe, "-test.run=^TestChildHelper$"}
	cfg.Kernel = "reference"
	res, err := Run(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if res.Repair == nil || !res.Repair.Repaired || res.ServerPeakRSS <= 0 || res.NetBytes <= 0 {
		t.Fatalf("child result: %+v", res)
	}
}

// TestRarScenario fails if the RAR fixtures stop surviving the trip through
// the server, the pool and the decoder in a form archive.Extract accepts.
func TestRarScenario(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cfg := Preset("rar")
	cfg.Files, cfg.Conns, cfg.FixtureDir, cfg.InProcess = 3, 2, "../../testdata/archives", true
	res, err := Run(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if e := res.Extract; e == nil || e.Sets != 3 || e.Files < 3 || e.Bytes == 0 || res.Missing != 0 {
		t.Fatalf("extract result: %+v", e)
	}
	if !strings.Contains(BenchLine(res), "BenchmarkRarExtract/sets=3") {
		t.Fatalf("bench line %q", BenchLine(res))
	}
}
