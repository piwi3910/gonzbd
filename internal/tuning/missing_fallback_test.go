package tuning_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"path/filepath"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/engine"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/nntp"
	"github.com/piwi3910/gonzbd/internal/nntptest"
	"github.com/piwi3910/gonzbd/internal/servers"
	"github.com/piwi3910/gonzbd/internal/store"
	"github.com/piwi3910/gonzbd/internal/tuning"
)

// stampFetcher records when each article was answered 430 and when it was
// first requested, per server.
type stampFetcher struct {
	dl.Fetcher
	name string
	sh   *stamps
}

type stamps struct {
	mu       sync.Mutex
	missedAt map[string]time.Time // primary 430 reply time
	askedAt  map[string]time.Time // first fallback request
}

func (f stampFetcher) Body(ctx context.Context, id string, dst []byte) ([]byte, error) {
	if f.name == "fallback" {
		f.sh.mu.Lock()
		if _, ok := f.sh.askedAt[id]; !ok {
			f.sh.askedAt[id] = time.Now()
		}
		f.sh.mu.Unlock()
	}
	out, err := f.Fetcher.Body(ctx, id, dst)
	if f.name == "primary" && errors.Is(err, nntp.ErrArticleNotFound) {
		f.sh.mu.Lock()
		f.sh.missedAt[id] = time.Now()
		f.sh.mu.Unlock()
	}
	return out, err
}

type missResult struct {
	elapsed          time.Duration
	fbSamples        []int // fallback tuned connections, every 250 ms
	fbMaxConns       int
	meanHop, maxHop  time.Duration // 430 on the primary to first request at the fallback
	primaryDecisions int
}

func runMissing(t *testing.T, pct float64, sizeMiB int, bps, fbBps int, cfg tuning.Config) missResult {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	dir := t.TempDir()
	st, err := store.Open(ctx, filepath.Join(dir, "gonzbd.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()

	files := make([]nntptest.FileSpec, 10)
	for i := range files {
		files[i] = nntptest.FileSpec{Name: fmt.Sprintf("f%d.bin", i), Size: sizeMiB << 20 / 10}
	}
	rel := nntptest.GenerateRelease(21, nntptest.ReleaseSpec{Name: "miss", ArticleSize: 100_000, Files: files})
	var names []string
	for _, f := range files {
		names = append(names, f.Name)
	}
	missing := map[string]bool{}
	if pct > 0 {
		missing = nntptest.DropFraction(rel, 5, pct, names...)
	}
	prim := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, Missing: missing, BytesPerSec: bps})
	fb := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, BytesPerSec: fbBps})

	sh := &stamps{missedAt: map[string]time.Time{}, askedAt: map[string]time.Time{}}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	repo := servers.NewRepo(st)
	var pid, fid string
	for i, s := range []*nntptest.Server{prim, fb} {
		host, portStr, _ := net.SplitHostPort(s.Addr())
		port, _ := strconv.Atoi(portStr)
		sv := servers.Server{Name: []string{"primary", "fallback"}[i], Host: host, Port: port, MaxConns: 20, PipelineDepth: 2, Enabled: true, Priority: i}
		if i == 1 {
			sv.Role = servers.RoleFallback
		}
		c, err := repo.Create(ctx, sv)
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			pid = c.ID
		} else {
			fid = c.ID
		}
	}
	mgr := servers.NewManager(repo, servers.ManagerOptions{
		NewFetcher: func(s servers.Server) (dl.Fetcher, int, io.Closer) {
			p := nntp.NewPool(nntp.Config{Host: s.Host, Port: s.Port, DialTimeout: 5 * time.Second, IOTimeout: 10 * time.Second},
				nntp.PoolOptions{MaxConns: s.MaxConns, PipelineDepth: s.PipelineDepth, Logger: log})
			return stampFetcher{p, s.Name, sh}, s.MaxConns * s.PipelineDepth, p
		},
		FlushInterval: time.Hour, Logger: log,
	})
	jobs := job.NewRepo(st)
	eng := engine.New(engine.Options{
		Jobs: jobs, Store: st, Servers: mgr, Usage: mgr, Logger: log,
		IncompleteDir: filepath.Join(dir, "inc"), CompleteDir: filepath.Join(dir, "done"),
		MemoryBudget: 256 << 20, ProgressInterval: 100 * time.Millisecond,
	})
	cfg.Logger = log
	tuner := tuning.New(mgr.TuningSource(), func() tuning.Pressure {
		p := eng.Pressure()
		return tuning.Pressure{Paused: p.Paused, Queued: p.Queued, BandwidthLimit: p.BandwidthLimit,
			MemoryBudget: p.MemoryBudget, WriteBacklog: p.WriteBacklog}
	}, tuning.NewRepo(st), cfg)
	if err := tuner.Load(ctx); err != nil {
		t.Fatal(err)
	}
	mgr.SetTuner(tuner)
	var wg sync.WaitGroup
	wg.Add(3)
	go func() { defer wg.Done(); _ = mgr.Start(ctx) }()
	go func() { defer wg.Done(); _ = tuner.Run(ctx) }()
	go func() { defer wg.Done(); _ = eng.Run(ctx) }()
	defer func() { cancel(); wg.Wait() }()

	j, err := jobs.Create(ctx, job.NewJob{Name: "miss", NZB: rel.NZB})
	if err != nil {
		t.Fatal(err)
	}
	if err := jobs.Transition(ctx, j.ID, job.Queued, "test"); err != nil {
		t.Fatal(err)
	}
	var res missResult
	began := time.Now()
	last := time.Time{}
	for {
		cur, err := jobs.Get(ctx, j.ID)
		if err != nil {
			t.Fatal(err)
		}
		if cur.State == job.Completed {
			break
		}
		if cur.State == job.Failed || time.Since(began) > 120*time.Second {
			t.Fatalf("job state %s (%s)", cur.State, cur.Explanation)
		}
		if time.Since(last) >= 250*time.Millisecond {
			last = time.Now()
			if s, ok := tuner.Status(fid); ok {
				res.fbSamples = append(res.fbSamples, s.Tuned)
				res.fbMaxConns = max(res.fbMaxConns, s.Tuned)
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	res.elapsed = time.Since(began)
	if s, ok := tuner.Status(pid); ok {
		res.primaryDecisions = len(s.Decisions)
	}
	sh.mu.Lock()
	var sum time.Duration
	n := 0
	for id, m := range sh.missedAt {
		if a, ok := sh.askedAt[id]; ok {
			d := a.Sub(m)
			sum += d
			n++
			res.maxHop = max(res.maxHop, d)
		}
	}
	sh.mu.Unlock()
	if n > 0 {
		res.meanHop = sum / time.Duration(n)
	}
	return res
}

// TestMissingArticlesFallBackPromptly fails if a download whose primary lacks
// 5% of the articles takes more than 20% longer than the same download with
// nothing missing, through a real engine, pools, manager and tuner. The
// fallback sends 0.4 MB/s per connection (a provider's per-connection cap), so
// at its start of 2 connections it cannot keep up with the 5% of an
// 80 MB/s primary and the job would end long after the primary; it must be
// raised while it carries the missing articles.
func TestMissingArticlesFallBackPromptly(t *testing.T) {
	if testing.Short() {
		t.Skip("runs two downloads of about ten seconds")
	}
	cfg := tuning.Config{Window: 2 * time.Second, RampWindow: 500 * time.Millisecond, ColdWindow: 250 * time.Millisecond, Start: 20}
	// Both downloads run at the same time, so a slow or busy machine slows
	// both and the baseline is measured on the same load as the download it
	// is compared with.
	var none, some missResult
	t.Run("measure", func(t *testing.T) {
		t.Run("nothing missing", func(t *testing.T) {
			t.Parallel()
			none = runMissing(t, 0, 480, 4_000_000, 400_000, cfg)
		})
		t.Run("5% missing", func(t *testing.T) {
			t.Parallel()
			some = runMissing(t, 0.05, 480, 4_000_000, 400_000, cfg)
		})
	})
	if t.Failed() {
		return
	}
	t.Logf("nothing missing %v; 5%% missing %v (fallback connections peak %d, hop from 430 to fallback request: mean %v max %v)",
		none.elapsed.Round(10*time.Millisecond), some.elapsed.Round(10*time.Millisecond), some.fbMaxConns,
		some.meanHop.Round(time.Millisecond), some.maxHop.Round(time.Millisecond))
	if some.elapsed > none.elapsed*12/10 {
		t.Fatalf("5%% missing took %v, more than 20%% over the %v of the same job with nothing missing (fallback peaked at %d connections)",
			some.elapsed, none.elapsed, some.fbMaxConns)
	}
	if some.fbMaxConns <= 2 {
		t.Fatalf("the fallback stayed at %d connections while it carried the missing articles", some.fbMaxConns)
	}
}
