package engine

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// pump pushes total bytes through a throttle in 10 KB reads and returns how long it took.
func pump(t *testing.T, th func(context.Context, int64) error, total int64) time.Duration {
	t.Helper()
	start := time.Now()
	for done := int64(0); done < total; done += 10_000 {
		if err := th(context.Background(), 10_000); err != nil {
			t.Error(err)
			return 0
		}
	}
	return time.Since(start)
}

// pumpAll runs one pump per throttle at the same time.
func pumpAll(t *testing.T, total int64, ths ...func(context.Context, int64) error) []time.Duration {
	t.Helper()
	out := make([]time.Duration, len(ths))
	var wg sync.WaitGroup
	for i, th := range ths {
		wg.Add(1)
		go func() { defer wg.Done(); out[i] = pump(t, th, total) }()
	}
	wg.Wait()
	return out
}

// protocolThrottles are what the web file, remote file and debrid downloads wait for, for one engine.
func protocolThrottles(e *Engine) (web, remote, debrid func(context.Context, int64) error) {
	r := &jobRun{e: e}
	forced := &atomic.Bool{}
	return e.throttleHTTP(r, forced), e.throttleRemote(r, forced), e.throttleWith(r, forced, e.debridLim)
}

// TestProtocolLimiterIndependent fails if the limit of one protocol holds another one back
// (GONZBD-306): web files at 100 KB/s must take about as long as that says while remote files at
// 500 KB/s and debrid downloads without a limit run at the same time, each at its own pace.
func TestProtocolLimiterIndependent(t *testing.T) {
	e := New(Options{Limits: func() SpeedLimits { return SpeedLimits{HTTP: 100_000, Remote: 500_000} }})
	e.refreshLimits()
	web, remote, debrid := protocolThrottles(e)
	d := pumpAll(t, 150_000, web, remote, debrid)
	if d[0] < 1200*time.Millisecond {
		t.Errorf("150 KB of web files at 100 KB/s took %v: the web limit did not hold", d[0])
	}
	if d[1] > 900*time.Millisecond || d[1] < 150*time.Millisecond {
		t.Errorf("150 KB of remote files at 500 KB/s took %v, want about 300 ms: the remote limit follows another protocol", d[1])
	}
	if d[2] > 150*time.Millisecond {
		t.Errorf("150 KB of debrid downloads without a limit took %v: another protocol's limit held it back", d[2])
	}
	if e.httpLim.bps() != 100_000 || e.remoteLim.bps() != 500_000 || e.debridLim.limited() {
		t.Errorf("limiters: http %d remote %d debrid limited %v", e.httpLim.bps(), e.remoteLim.bps(), e.debridLim.limited())
	}
}

// TestDirectGroupStaysCeiling fails if the direct limit stops capping web files, remote files and
// debrid downloads together (GONZBD-306), also where each has a limit above it: three downloads of
// 100 KB each, every protocol allowed 1 MB/s, must share 200 KB/s and so take about a second and a half.
func TestDirectGroupStaysCeiling(t *testing.T) {
	e := New(Options{Limits: func() SpeedLimits {
		return SpeedLimits{Direct: 200_000, HTTP: 1_000_000, Remote: 1_000_000, Debrid: 1_000_000}
	}})
	e.refreshLimits()
	web, remote, debrid := protocolThrottles(e)
	start := time.Now()
	pumpAll(t, 100_000, web, remote, debrid)
	if took := time.Since(start); took < 1100*time.Millisecond {
		t.Errorf("300 KB under a direct limit of 200 KB/s took %v: the group is not held to its ceiling", took)
	}
	if got := e.directLim.taken.Load(); got != 300_000 {
		t.Errorf("the direct limiter took %d bytes, want the 300000 of all three protocols", got)
	}
}
