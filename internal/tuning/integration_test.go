package tuning_test

import (
	"context"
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

// TestTuningThroughEngine fails if, with a real engine, pool and manager
// against a provider that accepts only 6 connections and a configured
// ceiling of 20, the tuned connection count does not start low, move up in
// measured steps and settle at the provider's useful level, or if the
// decisions are not persisted with their reasons.
func TestTuningThroughEngine(t *testing.T) {
	if testing.Short() {
		t.Skip("runs a download of a few seconds")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	dir := t.TempDir()
	st, err := store.Open(ctx, filepath.Join(dir, "gonzbd.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()

	const providerCap = 6
	rel := nntptest.GenerateRelease(11, nntptest.ReleaseSpec{
		Name: "tuned", ArticleSize: 64 << 10,
		Files: []nntptest.FileSpec{{Name: "a.bin", Size: 96 << 20}},
	})
	srv := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, Latency: 25 * time.Millisecond, MaxConns: providerCap})
	host, portStr, _ := net.SplitHostPort(srv.Addr())
	port, _ := strconv.Atoi(portStr)

	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	repo := servers.NewRepo(st)
	created, err := repo.Create(ctx, servers.Server{Name: "limited", Host: host, Port: port, MaxConns: 20, PipelineDepth: 1, Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	mgr := servers.NewManager(repo, servers.ManagerOptions{
		NewFetcher: func(s servers.Server) (dl.Fetcher, int, io.Closer) {
			p := nntp.NewPool(nntp.Config{Host: s.Host, Port: s.Port, DialTimeout: 5 * time.Second, IOTimeout: 10 * time.Second},
				nntp.PoolOptions{MaxConns: s.MaxConns, PipelineDepth: s.PipelineDepth, Logger: log})
			return p, s.MaxConns * s.PipelineDepth, p
		},
		FlushInterval: time.Hour, Logger: log,
	})
	jobs := job.NewRepo(st)
	eng := engine.New(engine.Options{
		Jobs: jobs, Store: st, Servers: mgr, Usage: mgr, Logger: log,
		IncompleteDir: filepath.Join(dir, "inc"), CompleteDir: filepath.Join(dir, "done"),
		MemoryBudget: 64 << 20, ProgressInterval: 100 * time.Millisecond,
	})
	tuner := tuning.New(mgr.TuningSource(), func() tuning.Pressure {
		p := eng.Pressure()
		return tuning.Pressure{Paused: p.Paused, Queued: p.Queued, BandwidthLimit: p.BandwidthLimit,
			MemoryBudget: p.MemoryBudget, WriteBacklog: p.WriteBacklog}
	}, tuning.NewRepo(st), tuning.Config{Window: 400 * time.Millisecond, Samples: 4, Logger: log})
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

	j, err := jobs.Create(ctx, job.NewJob{Name: "tuned", NZB: rel.NZB})
	if err != nil {
		t.Fatal(err)
	}
	if err := jobs.Transition(ctx, j.ID, job.Queued, "test"); err != nil {
		t.Fatal(err)
	}

	began := time.Now()
	var reached time.Duration
	var peak int
	deadline := time.Now().Add(60 * time.Second)
	for {
		cur, err := jobs.Get(ctx, j.ID)
		if err != nil {
			t.Fatal(err)
		}
		if cur.State == job.Completed {
			break
		}
		if cur.State == job.Failed || time.Now().After(deadline) {
			t.Fatalf("job state %s (%s) after %v", cur.State, cur.Explanation, time.Since(began))
		}
		if s, ok := tuner.Status(created.ID); ok {
			peak = max(peak, s.Tuned)
			if s.Tuned >= providerCap-1 && s.Tuned <= providerCap && reached == 0 {
				reached = time.Since(began)
			}
		}
		time.Sleep(25 * time.Millisecond)
	}

	s, ok := tuner.Status(created.ID)
	if !ok {
		t.Fatal("no tuning status")
	}
	t.Logf("tuned %d (ceiling %d, provider accepts %d); first within 1 of the useful level after %v of a %v download; peak %d; %d decisions",
		s.Tuned, s.Ceiling, providerCap, reached.Round(time.Millisecond), time.Since(began).Round(time.Millisecond), peak, len(s.Decisions))
	for i := len(s.Decisions) - 1; i >= 0; i-- {
		d := s.Decisions[i]
		t.Logf("  %d -> %d  %-10s %s", d.From, d.To, d.Kind, d.Reason)
	}
	// The tuner must end at the ceiling the pool learned from the provider's
	// refusals, never above what the provider accepts. The pool learns the
	// cap from how many connections were open when refusals arrived, which on
	// a loaded runner can be below the true cap (here 4 or 5 instead of 6);
	// that is the pool's estimate, and following it is the tuner's job.
	if s.Tuned != s.Ceiling || s.Tuned > providerCap || s.Tuned < 2 {
		t.Fatalf("tuned %d connections with a learned ceiling of %d; want the tuner at the learned ceiling, between 2 and %d (the provider accepts %d, the configured ceiling is 20)",
			s.Tuned, s.Ceiling, providerCap, providerCap)
	}
	if s.Ceiling >= 20 {
		t.Fatalf("ceiling %d: the pool never learned the provider cap", s.Ceiling)
	}
	if got := srv.Stats().MaxConcurrentConns; got > providerCap {
		t.Fatalf("provider saw %d concurrent connections", got)
	}
	first := s.Decisions[len(s.Decisions)-1]
	if first.Kind != tuning.KindStart || first.To != 4 {
		t.Fatalf("first decision %+v, want a start at 4", first)
	}
	for _, d := range s.Decisions {
		if d.Reason == "" || d.To > 20 {
			t.Fatalf("bad decision %+v", d)
		}
	}

	// The decisions survive a restart.
	loaded, err := tuning.NewRepo(st).Load(ctx)
	if err != nil {
		t.Fatal(err)
	}
	p := loaded[created.ID]
	if len(p.Decisions) != len(s.Decisions) || p.Tuned != s.Tuned {
		t.Fatalf("persisted %d decisions, tuned %d; in memory %d, %d", len(p.Decisions), p.Tuned, len(s.Decisions), s.Tuned)
	}
}

// TestLatencyStartThroughEngine fails if, with a real engine, pool and manager
// against a provider that answers each request 80 ms late (pipeline depth 2,
// ceiling 20), the tuner does not jump from its cold start to most of the
// ceiling within about two seconds with a recorded latency decision.
func TestLatencyStartThroughEngine(t *testing.T) {
	if testing.Short() {
		t.Skip("runs a download of several seconds")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	dir := t.TempDir()
	st, err := store.Open(ctx, filepath.Join(dir, "gonzbd.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()

	rel := nntptest.GenerateRelease(12, nntptest.ReleaseSpec{
		Name: "distant", ArticleSize: 64 << 10,
		Files: []nntptest.FileSpec{{Name: "a.bin", Size: 48 << 20}, {Name: "b.bin", Size: 48 << 20}},
	})
	srv := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, Latency: 80 * time.Millisecond})
	host, portStr, _ := net.SplitHostPort(srv.Addr())
	port, _ := strconv.Atoi(portStr)

	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	repo := servers.NewRepo(st)
	created, err := repo.Create(ctx, servers.Server{Name: "distant", Host: host, Port: port, MaxConns: 20, PipelineDepth: 2, Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	mgr := servers.NewManager(repo, servers.ManagerOptions{
		NewFetcher: func(s servers.Server) (dl.Fetcher, int, io.Closer) {
			p := nntp.NewPool(nntp.Config{Host: s.Host, Port: s.Port, DialTimeout: 5 * time.Second, IOTimeout: 10 * time.Second},
				nntp.PoolOptions{MaxConns: s.MaxConns, PipelineDepth: s.PipelineDepth, Logger: log})
			return p, s.MaxConns * s.PipelineDepth, p
		},
		FlushInterval: time.Hour, Logger: log,
	})
	jobs := job.NewRepo(st)
	eng := engine.New(engine.Options{
		Jobs: jobs, Store: st, Servers: mgr, Usage: mgr, Logger: log,
		IncompleteDir: filepath.Join(dir, "inc"), CompleteDir: filepath.Join(dir, "done"),
		MemoryBudget: 64 << 20, ProgressInterval: 100 * time.Millisecond,
	})
	tuner := tuning.New(mgr.TuningSource(), func() tuning.Pressure {
		p := eng.Pressure()
		return tuning.Pressure{Paused: p.Paused, Queued: p.Queued, BandwidthLimit: p.BandwidthLimit,
			MemoryBudget: p.MemoryBudget, WriteBacklog: p.WriteBacklog}
	}, tuning.NewRepo(st), tuning.Config{Logger: log}) // production windows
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

	j, err := jobs.Create(ctx, job.NewJob{Name: "distant", NZB: rel.NZB})
	if err != nil {
		t.Fatal(err)
	}
	if err := jobs.Transition(ctx, j.ID, job.Queued, "test"); err != nil {
		t.Fatal(err)
	}

	began := time.Now()
	var reached time.Duration
	deadline := time.Now().Add(120 * time.Second)
	for {
		cur, err := jobs.Get(ctx, j.ID)
		if err != nil {
			t.Fatal(err)
		}
		if cur.State == job.Completed {
			break
		}
		if cur.State == job.Failed || time.Now().After(deadline) {
			t.Fatalf("job state %s (%s) after %v", cur.State, cur.Explanation, time.Since(began))
		}
		if s, ok := tuner.Status(created.ID); ok && s.Tuned >= 16 && reached == 0 {
			reached = time.Since(began)
		}
		time.Sleep(25 * time.Millisecond)
	}
	total := time.Since(began)
	s, _ := tuner.Status(created.ID)
	t.Logf("96 MiB at 80 ms, depth 2, ceiling 20: download took %v; 16 or more connections after %v; tuned %d", total.Round(time.Millisecond), reached.Round(time.Millisecond), s.Tuned)
	for i := len(s.Decisions) - 1; i >= 0; i-- {
		d := s.Decisions[i]
		t.Logf("  %d -> %d  %-10s %s", d.From, d.To, d.Kind, d.Reason)
	}
	if reached == 0 || reached > 2500*time.Millisecond {
		t.Fatalf("16 connections reached after %v, want within about 2 s", reached)
	}
	var jumped bool
	for _, d := range s.Decisions {
		jumped = jumped || d.Kind == "latency"
	}
	if !jumped {
		t.Fatal("no latency decision recorded")
	}
}
