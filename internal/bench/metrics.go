package bench

import (
	"context"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/piwi3910/gonzbd/internal/engine"
	"github.com/piwi3910/gonzbd/internal/metrics"
	"github.com/piwi3910/gonzbd/internal/metrics/collect"
	"github.com/piwi3910/gonzbd/internal/nntp"
	"github.com/piwi3910/gonzbd/internal/servers"
)

// DefaultMetricsInterval is how often the production sampler digests the
// registry.
const DefaultMetricsInterval = 2 * time.Second

// startMetrics runs what `gonzbd serve` runs for telemetry during a
// download: the process, engine and server collectors, the sampler that
// digests them every interval and a Prometheus-format scrape at the same
// cadence (the worst case: a scraper polling as fast as the sampler). The
// returned function stops it. Used to measure the cost of collection
// (GONZBD-81.2); Config.NoMetrics measures the baseline without it.
func startMetrics(ctx context.Context, cfg Config, eng *engine.Engine, pools []*nntp.Pool) (stop func()) {
	reg := metrics.NewRegistry()
	reg.Register(metrics.NewProcessCollector(""))
	reg.Register(collect.Engine(eng))
	reg.Register(collect.Servers(func() []servers.Snapshot {
		out := make([]servers.Snapshot, len(pools))
		for i, p := range pools {
			st := p.Stats()
			out[i] = servers.Snapshot{ID: fmt.Sprintf("s%d", i), Name: fmt.Sprintf("bench-%d", i), Enabled: true, Pool: &st}
		}
		return out
	}))
	iv := cfg.MetricsInterval
	if iv <= 0 {
		iv = DefaultMetricsInterval
	}
	smp := &metrics.Sampler{Reg: reg, Interval: iv}
	mctx, cancel := context.WithCancel(ctx)
	var wg sync.WaitGroup
	wg.Go(func() { smp.Run(mctx) })
	wg.Go(func() {
		t := time.NewTicker(iv)
		defer t.Stop()
		for {
			select {
			case <-mctx.Done():
				return
			case <-t.C:
				_ = metrics.WriteText(io.Discard, reg.Gather())
			}
		}
	})
	return func() { cancel(); wg.Wait() }
}
