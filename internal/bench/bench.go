// Package bench is the Gonzo benchmark harness: it runs the real download
// engine and NNTP pool against synthetic servers from internal/nntptest over
// loopback TCP and reports throughput, CPU time and memory.
//
// It measures Gonzo against a local synthetic server. It is not a provider
// benchmark and says nothing about real networks or comparisons with other
// downloaders; those need the comparative runs of GONZBD-97.
package bench

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"hash/fnv"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"syscall"
	"time"

	"github.com/piwi3910/gonzo/internal/dl"
	"github.com/piwi3910/gonzo/internal/engine"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/nntp"
	"github.com/piwi3910/gonzo/internal/nntptest"
	"github.com/piwi3910/gonzo/internal/store"
)

// Config describes one benchmark run. Zero values select the defaults of
// the healthy scenario.
type Config struct {
	Scenario string
	Size     int64 // total payload bytes of the release
	Files    int
	Servers  int // server entries; with MissingRatio > 0 the first is the lossy primary and the rest are complete fallbacks
	Conns    int // connection ceiling per server
	Depth    int // NNTP pipeline depth per connection

	Latency      time.Duration // server response delay (round trip)
	BytesPerSec  int           // per-connection server send cap, 0 = unlimited
	ServerConns  int           // server-side connection cap per server, 0 = unlimited
	MissingRatio float64       // fraction of articles the primary answers 430 for
	ArticleSize  int           // payload bytes per article, 0 = nntptest default
	Templates    int           // payload templates of the generated release, 0 = default
	Seed         int64

	MemBudget          int64 // engine memory budget, 0 = engine default
	MaxActiveJobs      int
	CheckpointInterval time.Duration
	CheckpointBatch    int
	CheckpointBytes    int64
	FsyncLag           time.Duration // engine FsyncLag, 0 = engine default, negative = off
	FsyncLagBytes      int64
	DirtyBytes         int64 // engine DirtyBytes, 0 = derived from memory, negative = the fixed bound

	// NoMetrics turns telemetry collection off (engine and pool counters and
	// the sampler), the baseline of the overhead measurement (GONZBD-81.2).
	// By default a run collects as `gonzod serve` does.
	NoMetrics bool
	// MetricsInterval is the sampler and scrape cadence while collecting;
	// 0 means DefaultMetricsInterval (2s).
	MetricsInterval time.Duration

	Dir    string // parent of the run's working directory (store, incomplete, complete); empty = the system temp dir
	Verify bool   // compare the published files with the release after the run

	// InProcess serves from this process (articles pre-generated in memory,
	// so peak RSS includes them). Otherwise the servers run in a child
	// process started with ChildCmd, so RSS and CPU are Gonzo's alone.
	InProcess bool
	ChildCmd  []string // command that runs ServeChild, e.g. {exe, "bench", "-child-server"}

	// par2-repair and rar scenarios (direct.go).
	RecoveryPercent int      // PAR2 recovery data as a percentage of the slices, 0 = derived from MissingRatio
	SliceSize       int      // PAR2 slice size in bytes, 0 = 256 KiB
	Kernel          string   // GF(2^16) kernel of the repair: "best" (default), "reference" or "par2ref"
	FixtureDir      string   // rar: directory with the RAR fixtures (testdata/archives)
	KeepDir         bool     // keep the working directory (and, for par2-repair, a copy of the damaged set in damaged/)
	WorkDir         string   // internal: the harness directory shared with the child server
	RepairCmd       []string // command that runs RepairChild in a fresh process; empty = repair in this process
}

// Defaults fills unset fields.
func (c *Config) Defaults() {
	if c.Scenario == "" {
		c.Scenario = "healthy"
	}
	if c.Size <= 0 {
		c.Size = 1 << 30
	}
	if c.Files <= 0 {
		c.Files = 10
	}
	if c.Servers <= 0 {
		c.Servers = 1
	}
	if c.Conns <= 0 {
		c.Conns = 20
	}
	if c.Depth <= 0 {
		c.Depth = 1
	}
	if c.Seed == 0 {
		c.Seed = 1
	}
}

// Result is what one run measured. Time and CPU cover the download phase
// only: from the job entering "downloading" until it is "completed".
type Result struct {
	Cfg   Config
	Final job.State

	Wall time.Duration
	// DownloadWall is the time until the job left "downloading" (the last
	// article written and the final checkpoint taken); Wall minus it is the
	// finalize and publish stage. SyncWall is how long a syncfs of the data
	// volume took after the job completed, so Wall+SyncWall is the time until
	// the output is on disk whoever wrote it, the figure the comparative
	// harness calls durable time. It is 0 where syncfs is not available.
	DownloadWall time.Duration
	SyncWall     time.Duration
	// Write and Checkpoint are what the engine counted: file writes and
	// checkpoints (the fsync of a checkpoint's files plus its transaction).
	// Their sums are time summed over all goroutines, not wall time.
	WriteCount, CheckpointCount uint64
	WriteSeconds, CheckpointSec float64
	ThrottleSeconds             float64 // time connections waited in the engine's dirty-data throttle

	DecodedBytes int64   // payload bytes published
	NetBytes     int64   // bytes the servers wrote to the clients
	DecodedMBps  float64 // 10^6 bytes per second
	NetMBps      float64

	CPUUser, CPUSys time.Duration // this process, download phase
	PeakRSS         int64         // bytes, process lifetime peak (includes setup and, in-process, the corpus)
	HeapInusePeak   int64         // bytes, sampled during the download phase
	HeapBase        int64         // bytes in use after a GC just before the download: the corpus and harness
	HeapSysPeak     int64
	Mallocs         uint64 // heap allocations during the download phase
	AllocBytes      uint64 // bytes allocated during the download phase

	Articles, Missing, Failed int
	ServerMaxConns            int     // high-water mark of simultaneous connections, summed over servers
	ServerCPU                 float64 // seconds; only with a child server
	ServerPeakRSS             int64   // bytes; only with a child server

	// Direct is set for the scenarios that download without the engine
	// (par2-repair, rar); Repair and Extract hold their post-processing phase.
	Direct  bool
	Kept    string // -keep: the run directory that was not removed
	Repair  *RepairResult
	Extract *ExtractResult

	Verified bool
	Corpus   string // first 8 bytes of the SHA-256 of the release's NZB: equal for equal seed and spec
}

// CPU is the user plus system CPU time of the download phase.
func (r Result) CPU() time.Duration { return r.CPUUser + r.CPUSys }

type source struct{ s []dl.Server }

func (s source) Eligible() []dl.Server { return s.s }

type progressSink struct {
	mu   sync.Mutex
	last engine.Progress
}

func (p *progressSink) Publish(topic, _ string, data any) {
	if pr, ok := data.(engine.Progress); ok && topic == "job" {
		p.mu.Lock()
		p.last = pr
		p.mu.Unlock()
	}
}

// Run executes one benchmark run and returns its measurements.
func Run(ctx context.Context, cfg Config) (Result, error) {
	h, err := Prepare(ctx, cfg)
	if err != nil {
		return Result{}, err
	}
	defer h.Close()
	return h.Run(ctx)
}

// Harness is a prepared run: servers listening, release generated.
type Harness struct {
	cfg     Config
	rel     *nntptest.StreamedRelease
	addrs   []string
	inproc  []*nntptest.Server
	child   *child
	dir     string
	ownsDir bool
	nzb     []byte // direct scenarios: the release the servers serve
}

// Prepare generates the release and starts the servers. Nothing is measured
// yet; call Run on the result and Close it afterwards.
func Prepare(ctx context.Context, cfg Config) (*Harness, error) {
	cfg.Defaults()
	if cfg.Scenario != "healthy" && cfg.Scenario != "" {
		if err := checkScenario(cfg.Scenario); err != nil {
			return nil, err
		}
	}
	h := &Harness{cfg: cfg}
	if !isDirect(cfg.Scenario) {
		h.rel = nntptest.NewStreamedRelease(cfg.Seed, spec(cfg), cfg.Templates)
	}
	if cfg.Dir != "" {
		if err := os.MkdirAll(cfg.Dir, 0o750); err != nil {
			return nil, err
		}
	}
	// A fresh directory under Dir (or the system temp dir), removed by
	// Close, so runs never see each other's files.
	d, err := os.MkdirTemp(cfg.Dir, "gonzo-bench-")
	if err != nil {
		return nil, err
	}
	h.dir, h.ownsDir = d, !cfg.KeepDir
	h.cfg.WorkDir = d
	if isDirect(cfg.Scenario) {
		if err := h.startDirect(ctx); err != nil {
			h.Close()
			return nil, err
		}
		return h, nil
	}
	if cfg.InProcess {
		if err := h.startInProcess(); err != nil {
			h.Close()
			return nil, err
		}
		return h, nil
	}
	c, addrs, err := startChild(ctx, cfg)
	if err != nil {
		h.Close()
		return nil, err
	}
	h.child, h.addrs = c, addrs
	// The child serves the articles; this process only needs the NZB and
	// the payload templates, so the encoded copies made while building the
	// NZB would only inflate its heap figure.
	h.rel.DropCache()
	return h, nil
}

func spec(cfg Config) nntptest.ReleaseSpec {
	files := make([]nntptest.FileSpec, cfg.Files)
	per := int(cfg.Size / int64(cfg.Files))
	rem := int(cfg.Size - int64(per)*int64(cfg.Files))
	for i := range files {
		sz := per
		if i == len(files)-1 {
			sz += rem
		}
		files[i] = nntptest.FileSpec{Name: fmt.Sprintf("bench.%04d.bin", i), Size: max(sz, 1)}
	}
	return nntptest.ReleaseSpec{Name: "gonzo.bench", Files: files, ArticleSize: cfg.ArticleSize}
}

// missing reports whether the lossy primary answers 430 for id; the choice
// is a fixed function of the id so every run loses the same articles.
func missing(id string, ratio float64) bool {
	if ratio <= 0 {
		return false
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(id))
	return float64(h.Sum32())/float64(1<<32) < ratio
}

func serverOptions(rel *nntptest.StreamedRelease, cfg Config, index int, articles map[string][]byte) nntptest.Options {
	o := nntptest.Options{
		Latency: cfg.Latency, BytesPerSec: cfg.BytesPerSec, MaxConns: cfg.ServerConns,
		Articles: articles,
	}
	lossy := index == 0 && cfg.Servers > 1 && cfg.MissingRatio > 0
	if articles == nil {
		o.ArticleFunc = func(id string) ([]byte, bool) {
			if lossy && missing(id, cfg.MissingRatio) {
				return nil, false
			}
			return rel.Article(id)
		}
	}
	return o
}

const inProcessLimit = 2 << 30

func (h *Harness) startInProcess() error {
	cfg := h.cfg
	if cfg.Size > inProcessLimit {
		return fmt.Errorf("bench: in-process servers hold the release in memory; %d bytes is over the %d limit, use the child server", cfg.Size, int64(inProcessLimit))
	}
	all := make(map[string][]byte, h.rel.Articles())
	for i := range h.rel.Files() {
		for p := 1; p <= h.rel.Parts(i); p++ {
			id := h.rel.ID(i, p)
			b, _ := h.rel.Article(id)
			all[id] = b
		}
	}
	for i := range cfg.Servers {
		arts := all
		o := serverOptions(h.rel, cfg, i, arts)
		if i == 0 && cfg.Servers > 1 && cfg.MissingRatio > 0 {
			o.Missing = map[string]bool{}
			for id := range all {
				if missing(id, cfg.MissingRatio) {
					o.Missing[id] = true
				}
			}
		}
		s, err := nntptest.Listen(o)
		if err != nil {
			return err
		}
		h.inproc = append(h.inproc, s)
		h.addrs = append(h.addrs, s.Addr())
	}
	return nil
}

// Close stops the servers and removes a temporary working directory.
func (h *Harness) Close() {
	for _, s := range h.inproc {
		s.Close()
	}
	if h.child != nil {
		h.child.stop()
	}
	if h.ownsDir {
		_ = os.RemoveAll(h.dir)
	}
}

// Run downloads the release once and measures it.
func (h *Harness) Run(ctx context.Context) (Result, error) {
	cfg := h.cfg
	if isDirect(cfg.Scenario) {
		return h.runDirect(ctx)
	}
	sum := sha256.Sum256(h.rel.NZB)
	res := Result{Cfg: cfg, Corpus: hex.EncodeToString(sum[:8])}
	st, err := store.Open(ctx, filepath.Join(h.dir, "gonzo.db"))
	if err != nil {
		return res, err
	}
	defer func() { _ = st.Close() }()
	repo := job.NewRepo(st)
	j, err := repo.Create(ctx, job.NewJob{Name: "bench.release", NZB: h.rel.NZB})
	if err != nil {
		return res, err
	}
	if err := repo.Transition(ctx, j.ID, job.Queued, ""); err != nil {
		return res, err
	}

	var srvs []dl.Server
	var closers []io.Closer
	var pools []*nntp.Pool
	for i, a := range h.addrs {
		host, port, err := splitAddr(a)
		if err != nil {
			return res, err
		}
		p := nntp.NewPool(nntp.Config{Host: host, Port: port, DialTimeout: 30 * time.Second, IOTimeout: 60 * time.Second},
			nntp.PoolOptions{MaxConns: cfg.Conns, PipelineDepth: cfg.Depth, DisableStats: cfg.NoMetrics, Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})
		closers = append(closers, p)
		pools = append(pools, p)
		fallback := i > 0 && cfg.MissingRatio > 0
		srvs = append(srvs, dl.Server{
			ID: fmt.Sprintf("s%d", i), Name: fmt.Sprintf("bench-%d", i), Priority: i, Fallback: fallback,
			Slots: cfg.Conns * cfg.Depth, Fetcher: p,
		})
	}
	defer func() {
		for _, c := range closers {
			_ = c.Close()
		}
	}()

	// Setup built the release and its NZB; collect that garbage before the
	// engine exists, so the baseline is the corpus and harness alone and the
	// heap peak below is the download's, not the harness's leftovers.
	runtime.GC()
	var m0 runtime.MemStats
	runtime.ReadMemStats(&m0)
	res.HeapBase = int64(m0.HeapInuse) //nolint:gosec // heap sizes fit int64

	sink := &progressSink{}
	incomplete, complete := filepath.Join(h.dir, "incomplete"), filepath.Join(h.dir, "complete")
	eng := engine.New(engine.Options{
		Jobs: repo, Store: st, Servers: source{srvs}, Events: sink,
		Logger:        slog.New(slog.NewTextHandler(io.Discard, nil)),
		IncompleteDir: incomplete, CompleteDir: complete,
		MemoryBudget: cfg.MemBudget, MaxActiveJobs: cfg.MaxActiveJobs,
		CheckpointInterval: cfg.CheckpointInterval, CheckpointBatch: cfg.CheckpointBatch, CheckpointBytes: cfg.CheckpointBytes,
		FsyncLag: cfg.FsyncLag, FsyncLagBytes: cfg.FsyncLagBytes,
		DirtyBytes:   cfg.DirtyBytes,
		DisableStats: cfg.NoMetrics,
	})
	rctx, cancel := context.WithCancel(ctx)
	engDone := make(chan struct{})
	go func() { defer close(engDone); _ = eng.Run(rctx) }()
	defer func() { cancel(); <-engDone }()

	// Wait for the engine to pick the job up; the 250 ms scheduler poll is
	// not part of the measurement.
	if err := waitFor(rctx, repo, j.ID, func(s job.State) bool { return s != job.Queued }); err != nil {
		return res, err
	}

	var wg sync.WaitGroup
	if !cfg.NoMetrics {
		stopMetrics := startMetrics(rctx, cfg, eng, pools)
		defer stopMetrics()
	}
	sctx, stopSampler := context.WithCancel(rctx)
	var peak sampled
	wg.Go(func() { sampleHeap(sctx, &peak) })
	u0 := rusage()
	t0 := time.Now()
	var final job.State
	var dlEnd time.Duration
	err = waitFor(rctx, repo, j.ID, func(s job.State) bool {
		final = s
		if dlEnd == 0 && s != job.Downloading {
			dlEnd = time.Since(t0)
		}
		return s == job.Completed || s == job.Failed || s == job.Cancelled || s == job.Paused || s == job.WaitingForSpace
	})
	res.Wall = time.Since(t0)
	res.DownloadWall = min(dlEnd, res.Wall)
	u1 := rusage()
	var m1 runtime.MemStats
	runtime.ReadMemStats(&m1)
	stopSampler()
	wg.Wait()
	if err != nil {
		return res, err
	}
	res.Final = final
	es := eng.Stats()
	res.WriteCount, res.WriteSeconds = es.WriteLatency.Count, es.WriteLatency.Sum
	res.CheckpointCount, res.CheckpointSec = es.CheckpointLatency.Count, es.CheckpointLatency.Sum
	res.ThrottleSeconds = es.ThrottleSeconds
	res.CPUUser, res.CPUSys = u1.user-u0.user, u1.sys-u0.sys
	res.PeakRSS = u1.maxRSS
	res.HeapInusePeak, res.HeapSysPeak = int64(peak.inuse), int64(peak.sys) //nolint:gosec // heap sizes fit int64
	res.Mallocs, res.AllocBytes = m1.Mallocs-m0.Mallocs, m1.TotalAlloc-m0.TotalAlloc

	// The engine publishes a job's last progress after the state change that
	// ends the wait above, and a short run ends before the first tick, so
	// that event is the only one the sink gets. The job's goroutine is gone
	// once it is published.
	waitJobGone(rctx, eng)
	sink.mu.Lock()
	res.Articles, res.Missing, res.Failed = sink.last.ArticlesTotal, sink.last.ArticlesMissing, sink.last.ArticlesFailed
	sink.mu.Unlock()

	if final != job.Completed {
		jj, _ := repo.Get(ctx, j.ID)
		return res, fmt.Errorf("bench: job ended %s: %s", final, jj.Explanation)
	}
	for _, f := range h.rel.Files() {
		res.DecodedBytes += int64(f.Size)
	}
	if err := h.collect(&res); err != nil {
		return res, err
	}
	if sec := res.Wall.Seconds(); sec > 0 {
		res.DecodedMBps = float64(res.DecodedBytes) / 1e6 / sec
		res.NetMBps = float64(res.NetBytes) / 1e6 / sec
	}
	res.SyncWall = syncDir(complete)
	if cfg.Verify {
		if err := h.verify(complete); err != nil {
			return res, err
		}
		res.Verified = true
	}
	return res, nil
}

func (h *Harness) collect(res *Result) error {
	if h.child != nil {
		cs, err := h.child.finish()
		if err != nil {
			return err
		}
		res.NetBytes, res.ServerMaxConns = cs.BytesSent, cs.MaxConns
		res.ServerCPU, res.ServerPeakRSS = cs.CPUSeconds, cs.PeakRSS
		return nil
	}
	for _, s := range h.inproc {
		st := s.Stats()
		res.NetBytes += st.BytesSent
		res.ServerMaxConns += st.MaxConcurrentConns
	}
	return nil
}

// verify compares every published file with the release it was generated from.
func (h *Harness) verify(completeDir string) error {
	dir := filepath.Join(completeDir, "bench.release")
	for i, f := range h.rel.Files() {
		p := filepath.Join(dir, f.Name)
		fi, err := os.Stat(p)
		if err != nil {
			return fmt.Errorf("bench: verify: %w", err)
		}
		if fi.Size() != int64(f.Size) {
			return fmt.Errorf("bench: verify: %s is %d bytes, want %d", f.Name, fi.Size(), f.Size)
		}
		got, err := hashFile(p)
		if err != nil {
			return err
		}
		if got != h.rel.SHA256(i) {
			return fmt.Errorf("bench: verify: %s content differs from the release", f.Name)
		}
	}
	return nil
}

func waitFor(ctx context.Context, repo *job.Repo, id string, done func(job.State) bool) error {
	t := time.NewTicker(5 * time.Millisecond)
	defer t.Stop()
	for {
		j, err := repo.Get(ctx, id)
		if err != nil {
			return err
		}
		if done(j.State) {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-t.C:
		}
	}
}

// waitJobGone waits, for a few seconds at most, until the engine runs no job:
// its last progress event is published before the job's goroutine ends.
func waitJobGone(ctx context.Context, eng *engine.Engine) {
	deadline := time.After(5 * time.Second)
	for eng.Stats().ActiveJobs > 0 {
		select {
		case <-ctx.Done():
			return
		case <-deadline:
			return
		case <-time.After(time.Millisecond):
		}
	}
}

type sampled struct{ inuse, sys uint64 }

// sampleHeap records the peak Go heap while the download runs.
func sampleHeap(ctx context.Context, out *sampled) {
	t := time.NewTicker(50 * time.Millisecond)
	defer t.Stop()
	var m runtime.MemStats
	for {
		runtime.ReadMemStats(&m)
		out.inuse = max(out.inuse, m.HeapInuse)
		out.sys = max(out.sys, m.Sys)
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

type usage struct {
	user, sys time.Duration
	maxRSS    int64 // bytes
}

func rusage() usage {
	var r syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &r); err != nil {
		return usage{}
	}
	rss := r.Maxrss
	if runtime.GOOS != "darwin" {
		rss *= 1024 // Linux reports KiB, macOS bytes
	}
	return usage{
		user:   time.Duration(r.Utime.Nano()),
		sys:    time.Duration(r.Stime.Nano()),
		maxRSS: rss,
	}
}

func checkScenario(s string) error {
	switch s {
	case "healthy", "many-small", "few-huge", "missing-fallback", "high-latency":
		return nil
	case "par2-repair", "rar":
		return nil
	case "obfuscated-rar":
		return fmt.Errorf("bench: scenario %q needs the M2 post-processing pipeline, which does not exist yet", s)
	case "slow-storage":
		return errors.New("bench: scenario \"slow-storage\" is a healthy run with -dir on a slow volume; pass -scenario healthy -dir <path>")
	}
	return fmt.Errorf("bench: unknown scenario %q", s)
}
