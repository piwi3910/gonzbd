package bench

import (
	"context"
	"os"
	"strconv"
	"testing"
	"time"
)

// BenchmarkHealthyDownloadMetrics is the healthy-download benchmark with
// telemetry collection off, on at the production cadence and on at a stress
// cadence (GONZBD-81.2). Compare the cpu-s/op of the three sub-benchmarks
// with benchstat; docs/spikes/metrics-overhead.md records the result.
// The servers are in-process, so absolute CPU includes the synthetic server;
// the difference between the modes is what matters. Use
// internal/bench/overhead.sh for figures that are gonzbd's alone.
func BenchmarkHealthyDownloadMetrics(b *testing.B) {
	for _, mode := range []struct {
		name     string
		off      bool
		interval time.Duration
	}{
		{"metrics=off", true, 0},
		{"metrics=on", false, DefaultMetricsInterval},
		{"metrics=stress", false, 100 * time.Millisecond},
	} {
		b.Run(mode.name, func(b *testing.B) {
			cfg := Preset("healthy")
			cfg.Size, cfg.Conns, cfg.Verify, cfg.InProcess = 256<<20, 20, false, true
			cfg.NoMetrics, cfg.MetricsInterval = mode.off, mode.interval
			if v, err := strconv.Atoi(os.Getenv("GONZBD_BENCH_SIZE_MIB")); err == nil && v > 0 {
				cfg.Size = int64(v) << 20
			}
			var best Result
			for range b.N {
				b.StopTimer()
				h, err := Prepare(context.Background(), cfg)
				if err != nil {
					b.Fatal(err)
				}
				b.StartTimer()
				res, err := h.Run(context.Background())
				b.StopTimer()
				h.Close()
				if err != nil {
					b.Fatal(err)
				}
				if best.Wall == 0 || res.CPU() < best.CPU() {
					best = res
				}
				b.StartTimer()
			}
			b.ReportMetric(float64(best.Wall.Nanoseconds()), "ns/op")
			b.ReportMetric(best.DecodedMBps, "MB/s")
			b.ReportMetric(best.CPU().Seconds(), "cpu-s/op")
		})
	}
}
