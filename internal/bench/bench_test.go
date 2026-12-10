package bench

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
)

func smallCfg() Config {
	c := Preset("healthy")
	c.Size, c.Files, c.Conns, c.ArticleSize = 3<<20, 3, 4, 64<<10
	c.InProcess = true
	return c
}

// TestRunHealthy fails if a healthy run stops publishing the exact release
// bytes or stops reporting throughput, network bytes and CPU.
func TestRunHealthy(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cfg := smallCfg()
	cfg.Dir = t.TempDir()
	res, err := Run(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if res.Final != job.Completed || !res.Verified {
		t.Fatalf("final=%s verified=%v", res.Final, res.Verified)
	}
	if res.DecodedBytes != cfg.Size || res.DecodedMBps <= 0 || res.CPU() <= 0 || res.PeakRSS <= 0 {
		t.Fatalf("incomplete result: %+v", res)
	}
	if len(res.Corpus) != 16 {
		t.Fatalf("corpus fingerprint %q", res.Corpus)
	}
	if res.NetBytes < res.DecodedBytes {
		t.Fatalf("network bytes %d below decoded bytes %d: yEnc cannot shrink random data", res.NetBytes, res.DecodedBytes)
	}
	if res.ServerMaxConns < 1 || res.ServerMaxConns > cfg.Conns {
		t.Fatalf("server saw %d connections with a ceiling of %d", res.ServerMaxConns, cfg.Conns)
	}
}

// TestRunMissingFallback fails if articles the primary lacks stop being
// served by the fallback server, or the run stops reporting them as missing.
func TestRunMissingFallback(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cfg := smallCfg()
	cfg.Scenario, cfg.Servers, cfg.MissingRatio = "missing-fallback", 2, 0.2
	res, err := Run(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if res.Missing == 0 || !res.Verified {
		t.Fatalf("missing=%d verified=%v: fallback did not take over", res.Missing, res.Verified)
	}
}

// TestScenariosNotRunnable fails if an M2-only scenario starts silently
// running as a healthy one.
func TestScenariosNotRunnable(t *testing.T) {
	for _, s := range []string{"par2-repair", "obfuscated-rar", "slow-storage", "bogus"} {
		cfg := Preset(s)
		cfg.InProcess = true
		if _, err := Prepare(context.Background(), cfg); err == nil {
			t.Errorf("scenario %q prepared", s)
		}
	}
}

// TestBenchLine fails if the result line stops being a parseable Go
// benchmark row, which `procoder bench` and benchstat require.
func TestBenchLine(t *testing.T) {
	r := Result{Cfg: Preset("healthy"), Wall: time.Second, DecodedMBps: 500}
	l := BenchLine(r)
	if !strings.HasPrefix(l, "BenchmarkHealthyDownload/size=1GiB/files=10/servers=1/conns=20/depth=1/lat=0ms-") || !strings.Contains(l, " ns/op") {
		t.Fatalf("unexpected line %q", l)
	}
	if strings.Contains(strings.Fields(l)[0], " ") {
		t.Fatal("name contains a space")
	}
}

// TestChildServer fails if the child-process server protocol (config in,
// READY out, statistics at EOF) stops working. The test binary re-executes
// itself as the child.
func TestChildServer(t *testing.T) {
	if os.Getenv("GONZBD_BENCH_CHILD") == "1" {
		return
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cfg := smallCfg()
	cfg.InProcess = false
	cfg.ChildCmd = []string{"env", "GONZBD_BENCH_CHILD=1", exe, "-test.run=^TestChildHelper$"}
	res, err := Run(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if res.ServerPeakRSS <= 0 || res.NetBytes < cfg.Size || !res.Verified {
		t.Fatalf("child result: %+v", res)
	}
}

// TestChildHelper is the child half of TestChildServer; it does nothing
// unless started as one.
func TestChildHelper(t *testing.T) {
	if os.Getenv("GONZBD_BENCH_CHILD") != "1" {
		t.Skip("helper process")
	}
	if err := ServeChild(os.Stdin, os.Stdout); err != nil {
		t.Fatal(err)
	}
}
