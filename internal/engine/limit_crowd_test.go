package engine

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// TestLimiterPacesACrowd catches a limiter that makes a caller wait until the whole balance is out
// of debt: with many callers charging one after another the debt never ends, and the downloads
// stopped instead of being paced (a 100 Mbit/s limit gave 0 B/s). Each caller must wait only for
// the debt ahead of it, so the throughput stays at the rate.
func TestLimiterPacesACrowd(t *testing.T) {
	const (
		rate    = 4_000_000 // bytes per second
		article = 100_000
		workers = 200 // 20 MB of charges at once: five seconds of the rate
	)
	g, u := &limiter{}, &limiter{}
	g.setRate(rate)
	u.setRate(rate)
	var got atomic.Int64
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for ctx.Err() == nil {
				var ch charges
				if ch.take(ctx, g, article) != nil || ch.take(ctx, u, article) != nil {
					ch.refund()
					return
				}
				time.Sleep(5 * time.Millisecond) // the fetch
				ch.keep(0)
				got.Add(article)
			}
		}()
	}
	time.Sleep(time.Second)
	got.Store(0)
	const window = 3 * time.Second
	time.Sleep(window)
	bps := float64(got.Load()) / window.Seconds()
	cancel()
	wg.Wait()
	if bps < 0.7*rate || bps > 1.3*rate {
		t.Fatalf("throughput under a crowd of callers: %.0f B/s, want about %d B/s", bps, rate)
	}
}
