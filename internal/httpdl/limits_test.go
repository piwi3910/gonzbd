package httpdl

import (
	"context"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// TestHTTPLimits fails if more connections than the per-host limit are open to one host (also across
// jobs and when the limit changes while they run), or if the bandwidth limit the caller applies in
// Throttle does not hold the download back.
func TestHTTPLimits(t *testing.T) {
	data := payload(2<<20, 10) // 16 chunks
	srv := newFileServer(t, data, true)
	srv.set(func() { srv.delay = 15 * time.Millisecond })
	e := newEnv(t, srv)
	var perHost atomic.Int64
	perHost.Store(2)
	e.opt.PerHost = func() int { return int(perHost.Load()) }
	d := New(e.opt)

	// Two jobs at once from one host share its limit.
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		j, src := e.newJob(srv.URL+"/file.bin?n="+string(rune('a'+i)), "")
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := e.run(d, j, src); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	// What the downloader had open at once is counted where the connections are taken: the server's own
	// count can show a connection that was already given back as still open.
	if p := d.hostSem(strings.TrimPrefix(srv.URL, "http://")).peak; p != 2 {
		t.Errorf("%d connections were open at once for a limit of 2 across two jobs, want exactly 2", p)
	}
	if p := srv.peak(); p < 2 {
		t.Errorf("the server saw %d connections at once: the jobs did not download in parallel", p)
	}

	t.Run("limit of one", func(t *testing.T) {
		perHost.Store(1)
		sem := d.hostSem(strings.TrimPrefix(srv.URL, "http://"))
		sem.mu.Lock()
		sem.peak = 0
		sem.mu.Unlock()
		j, src := e.newJob(srv.URL+"/file.bin?n=c", "")
		if _, err := e.run(d, j, src); err != nil {
			t.Fatal(err)
		}
		sem.mu.Lock()
		defer sem.mu.Unlock()
		if sem.peak != 1 {
			t.Errorf("%d connections at once for a limit of 1", sem.peak)
		}
	})

	t.Run("bandwidth", func(t *testing.T) {
		perHost.Store(4)
		srv.set(func() { srv.delay = 0 })
		small := payload(256<<10, 11)
		srv.set(func() { srv.data = small })
		j, src := e.newJob(srv.URL+"/file.bin?n=d", "")
		// 256 KiB at 1 MiB/s must take about a quarter of a second; Throttle is the caller's limiter.
		const rate = 1 << 20
		var mu sync.Mutex
		var debt float64
		last := time.Now()
		req := e.request(j, src)
		req.Throttle = func(ctx context.Context, n int64) error {
			mu.Lock()
			now := time.Now()
			debt = max(debt-now.Sub(last).Seconds()*rate, 0) + float64(n)
			last = now
			wait := time.Duration(debt / rate * float64(time.Second))
			mu.Unlock()
			select {
			case <-time.After(wait):
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		start := time.Now()
		if _, err := d.Run(context.Background(), req); err != nil {
			t.Fatal(err)
		}
		if took := time.Since(start); took < 200*time.Millisecond {
			t.Errorf("256 KiB at 1 MiB/s took %v: the limit did not hold the download back", took)
		}
	})
}
