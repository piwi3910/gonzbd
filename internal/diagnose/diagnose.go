// Package diagnose runs a bounded diagnostic that measures the capacity of
// the provider/network path, the local yEnc decoder and the incomplete-dir
// storage separately, then attributes a slow download to the smallest of
// those ceilings, with a stated confidence. With too little data it says so
// instead of naming a cause.
//
// It is a measurement, not a benchmark claim: every figure comes from one
// short run on this machine, and the verdict carries the uncertainty that
// follows from the samples (bootstrap intervals, the margin between the first
// and second constraint) and from the method (the three parts are measured one
// after the other, not together).
package diagnose

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"runtime"
	"sync"
	"time"

	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/yenc"
)

// Causes a verdict can name.
const (
	CauseProvider = "provider"
	CauseNetwork  = "network"
	CauseDecode   = "decode"
	CauseStorage  = "storage"
	CauseNone     = "none"
	CauseInsuff   = "insufficient_data"
)

// States of the benchmark run, as the API reports them.
const (
	StateIdle    = "idle"
	StateRunning = "running"
	StateDone    = "done"
	StateFailed  = "failed"
)

// ErrRunning is returned by Start while a run is in progress.
var ErrRunning = errors.New("diagnose: a benchmark is already running")

// ErrNoArticles is returned when there is nothing to fetch.
var ErrNoArticles = errors.New("diagnose: no articles to fetch")

// ArticleSource supplies the message-ids to fetch (without angle brackets),
// for example from a recent job's NZB. It returns a short description of
// where they came from.
type ArticleSource func(ctx context.Context) (ids []string, from string, err error)

// Decoder decodes one article body like yenc.DecodeArticle. Tests wrap it to
// constrain the CPU.
type Decoder func(body, dst []byte) (yenc.PartInfo, []byte, error)

// Options configures a Runner. Servers, Dir are required for a useful run;
// everything else has a default.
type Options struct {
	// Servers returns the eligible servers (their fetchers carry the
	// connection ceilings and account allowances). Fallback servers are only
	// used when no primary is eligible.
	Servers func() []dl.Server
	// Articles supplies message-ids when Start is not given any.
	Articles ArticleSource
	// Dir is the incomplete dir the storage probe writes a temporary file in.
	Dir string
	// Observed returns the current end-to-end decoded bytes/s of an active
	// download; ok is false when none is active.
	Observed func() (bytesPerSec float64, ok bool)

	// Duration bounds the whole run (default 30s, at most 60s).
	Duration time.Duration
	// MaxBytes bounds the bytes fetched plus the bytes written (default
	// 96 MiB).
	MaxBytes int64
	// SampleInterval is the width of one sample window (default 250ms).
	SampleInterval time.Duration
	// MinSamples is the fewest windows a measurement may rest on (default 5).
	MinSamples int
	// MinArticles is the fewest articles/blocks a window set must contain.
	MinArticles int
	// Cores is how many goroutines the multi-core decode measurement uses
	// (default GOMAXPROCS).
	Cores int
	// Target is the rate a healthy setup is expected to reach, in decoded
	// bytes per second, used as the reference when no download is active
	// (default 125 MB/s, a gigabit line). A measured ceiling must exceed it by
	// the headroom factor for the verdict to be "none".
	Target float64
	// Headroom is that factor (default 1.25).
	Headroom float64

	// RepairBytes is the size of the synthetic set of the repair mode
	// (default 1 GiB).
	RepairBytes int64

	// Decode and Storage are injection points for tests.
	Decode  Decoder
	Storage Storage
	// StorageBlock is the write size of the storage probe (default 512 KiB);
	// a sync follows every 8 blocks.
	StorageBlock int

	Logger  *slog.Logger
	Context context.Context // lifetime of background runs (default Background)
}

// Defaults applied by New.
const (
	defaultDuration = 30 * time.Second
	maxDuration     = 60 * time.Second
	defaultMaxBytes = 96 << 20
	// retainBytes bounds the fetched bodies kept for the decode probe.
	retainBytes = 16 << 20
	// maxWorkers bounds the fetch goroutines per server.
	maxWorkers = 128
)

func (o *Options) defaults() {
	if o.Duration <= 0 {
		o.Duration = defaultDuration
	}
	o.Duration = min(o.Duration, maxDuration)
	if o.MaxBytes <= 0 {
		o.MaxBytes = defaultMaxBytes
	}
	if o.SampleInterval <= 0 {
		o.SampleInterval = 250 * time.Millisecond
	}
	if o.MinSamples <= 0 {
		o.MinSamples = 5
	}
	if o.MinArticles <= 0 {
		o.MinArticles = 8
	}
	if o.Cores <= 0 {
		o.Cores = runtime.GOMAXPROCS(0)
	}
	if o.Target <= 0 {
		o.Target = 125e6
	}
	if o.Headroom <= 1 {
		o.Headroom = 1.25
	}
	if o.Decode == nil {
		o.Decode = yenc.DecodeArticle
	}
	if o.Storage == nil {
		o.Storage = osStorage{}
	}
	if o.StorageBlock <= 0 {
		o.StorageBlock = 512 << 10
	}
	if o.Logger == nil {
		o.Logger = slog.Default()
	}
	if o.Context == nil {
		o.Context = context.Background()
	}
}

// Verdict is the attribution.
type Verdict struct {
	Cause       string  `json:"cause"`
	Confidence  float64 `json:"confidence"` // 0..1
	Uncertainty string  `json:"uncertainty"`
}

// Evidence is one number behind the verdict.
type Evidence struct {
	Name  string  `json:"name"`
	Value float64 `json:"value"`
	Unit  string  `json:"unit"`
	Note  string  `json:"note,omitempty"`
}

// ServerMeasurement is what one server delivered during the network probe.
type ServerMeasurement struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	Connections   int     `json:"connections"` // workers used (the slot ceiling)
	Articles      int     `json:"articles"`
	Missing       int     `json:"missing"`
	Errors        int     `json:"errors"`
	BytesPerSec   float64 `json:"bytes_per_sec"`
	LatencyP50Ms  float64 `json:"latency_p50_ms"`
	LatencyP95Ms  float64 `json:"latency_p95_ms"`
	LastError     string  `json:"last_error,omitempty"`
	BytesReceived int64   `json:"bytes"`
}

// Scaling compares the rate with half and with all of the connections.
type Scaling struct {
	HalfWorkers int     `json:"half_workers"`
	FullWorkers int     `json:"full_workers"`
	HalfRate    float64 `json:"half_bytes_per_sec"`
	FullRate    float64 `json:"full_bytes_per_sec"`
	// Efficiency is (full/half rate) divided by (full/half workers): 1 means
	// the rate grew in proportion to the connections, 0 means it did not
	// grow at all.
	Efficiency float64 `json:"efficiency"`
}

// NetworkMeasurement is the provider/network capacity.
type NetworkMeasurement struct {
	RawBytesPerSec Estimate            `json:"raw"` // article body bytes/s, all servers together
	Servers        []ServerMeasurement `json:"servers"`
	Scaling        *Scaling            `json:"scaling,omitempty"`
	ArticleSource  string              `json:"article_source,omitempty"`
	Articles       int                 `json:"articles"`
	Bytes          int64               `json:"bytes"`
	Capped         bool                `json:"byte_capped"` // ended on the byte bound, not the time bound
}

// DecodeMeasurement is the local decode capacity.
type DecodeMeasurement struct {
	SingleCore      Estimate `json:"single_core"` // decoded bytes per second of busy decoder time
	MultiCore       Estimate `json:"multi_core"`
	Cores           int      `json:"cores"`
	Synthetic       bool     `json:"synthetic"`       // synthetic bodies instead of fetched ones
	DecodedPerRaw   float64  `json:"decoded_per_raw"` // decoded bytes per encoded byte
	SingleBusySec   float64  `json:"single_busy_sec"` // decoder time behind the single-core figure
	SingleBytes     int64    `json:"single_bytes"`    // decoded bytes behind it
	SingleCoreBusyR float64  `json:"single_core_busy_rate"`
}

// StorageMeasurement is the sequential write+fsync capacity.
type StorageMeasurement struct {
	BytesPerSec Estimate `json:"write_sync"`
	SyncP50Ms   float64  `json:"sync_p50_ms"`
	SyncP95Ms   float64  `json:"sync_p95_ms"`
	Bytes       int64    `json:"bytes"`
	Dir         string   `json:"dir"`
}

// Measurements are the separately measured capacities.
type Measurements struct {
	Network  *NetworkMeasurement `json:"network,omitempty"`
	Decode   *DecodeMeasurement  `json:"decode,omitempty"`
	Storage  *StorageMeasurement `json:"storage,omitempty"`
	Observed *Estimate           `json:"observed,omitempty"` // end-to-end rate of an active download
	Repair   *RepairMeasurement  `json:"repair,omitempty"`   // par2 repair of a synthetic set (mode repair)
	// Seconds is how long the run took.
	Seconds float64 `json:"seconds"`
}

// Result is what a finished run produced.
type Result struct {
	Verdict      Verdict      `json:"verdict"`
	Evidence     []Evidence   `json:"evidence"`
	Measurements Measurements `json:"measurements"`
}

// Report is the API view of the benchmark.
type Report struct {
	State string `json:"state"`
	// Mode is the mode of the last run: full, provider, disk or repair.
	Mode       string     `json:"mode,omitempty"`
	StartedAt  *time.Time `json:"started_at,omitempty"`
	FinishedAt *time.Time `json:"finished_at,omitempty"`
	Error      string     `json:"error,omitempty"`
	Verdict    *Verdict   `json:"verdict,omitempty"`
	Evidence   []Evidence `json:"evidence,omitempty"`
	// Measurements is present once a run finished.
	Measurements *Measurements `json:"measurements,omitempty"`
}

// Runner runs one diagnostic at a time and keeps the last result.
type Runner struct {
	o Options

	mu       sync.Mutex
	state    string
	mode     string
	started  time.Time
	finished time.Time
	res      *Result
	errText  string
	wg       sync.WaitGroup
}

// New returns an idle Runner.
func New(o Options) *Runner {
	o.defaults()
	return &Runner{o: o, state: StateIdle}
}

// Start begins a run in the background using ids, or the Articles source when
// ids is empty. It returns ErrRunning while a run is in progress.
func (r *Runner) Start(ids []string, from string) error {
	return r.StartMode(ModeFull, ids, from)
}

// StartMode is Start for one benchmark mode.
func (r *Runner) StartMode(mode string, ids []string, from string) error {
	if !ValidMode(mode) {
		return ErrBadMode
	}
	r.mu.Lock()
	if r.state == StateRunning {
		r.mu.Unlock()
		return ErrRunning
	}
	r.state, r.mode, r.started, r.finished, r.res, r.errText = StateRunning, mode, time.Now(), time.Time{}, nil, ""
	r.mu.Unlock()
	r.wg.Add(1)
	go func() {
		defer r.wg.Done()
		res, err := r.RunMode(r.o.Context, mode, ids, from)
		r.mu.Lock()
		defer r.mu.Unlock()
		r.finished = time.Now()
		if err != nil {
			r.state, r.errText = StateFailed, err.Error()
			return
		}
		r.state, r.res = StateDone, &res
	}()
	return nil
}

// Wait blocks until a background run has finished.
func (r *Runner) Wait() { r.wg.Wait() }

// Snapshot returns the current report.
func (r *Runner) Snapshot() Report {
	r.mu.Lock()
	defer r.mu.Unlock()
	rep := Report{State: r.state, Mode: r.mode, Error: r.errText}
	if !r.started.IsZero() {
		t := r.started
		rep.StartedAt = &t
	}
	if !r.finished.IsZero() {
		t := r.finished
		rep.FinishedAt = &t
	}
	if r.res != nil {
		v, m := r.res.Verdict, r.res.Measurements
		if r.mode == ModeFull {
			rep.Verdict, rep.Evidence = &v, r.res.Evidence
		}
		rep.Measurements = &m
	}
	return rep
}

// Run performs a diagnostic synchronously. Insufficient data is a normal
// result (cause insufficient_data), not an error; an error means the run
// itself could not be carried out (cancelled).
func (r *Runner) Run(ctx context.Context, ids []string, from string) (Result, error) {
	return r.RunMode(ctx, ModeFull, ids, from)
}

// RunMode is Run for one benchmark mode. Only the full mode attributes a
// bottleneck; the others report their own figures and no verdict.
func (r *Runner) RunMode(ctx context.Context, mode string, ids []string, from string) (Result, error) {
	switch mode {
	case ModeDisk:
		return r.runDisk(ctx)
	case ModeRepair:
		return r.runRepair(ctx)
	case ModeProvider:
		return r.runProvider(ctx, ids, from)
	}
	o := r.o
	began := time.Now()
	var m Measurements
	insufficient := func(reason string) (Result, error) {
		m.Seconds = time.Since(began).Seconds()
		return Result{
			Verdict:      Verdict{Cause: CauseInsuff, Uncertainty: "Not enough measurements to name a bottleneck: " + reason},
			Measurements: m,
			Evidence:     []Evidence{},
		}, ctx.Err()
	}
	if len(ids) == 0 && o.Articles != nil {
		var err error
		if ids, from, err = o.Articles(ctx); err != nil {
			return insufficient("no articles to fetch (" + err.Error() + ").")
		}
	}
	if len(ids) == 0 {
		return insufficient("there are no articles to fetch; submit a job or give an NZB.")
	}
	var srvs []dl.Server
	if o.Servers != nil {
		srvs = primaries(o.Servers())
	}
	if len(srvs) == 0 {
		return insufficient("no enabled server is available to probe.")
	}

	// Phase budgets: network 45% (two equal sub-phases), decode 25%, storage 30%.
	netDur, decDur, stoDur := o.Duration*45/100, o.Duration*25/100, o.Duration*30/100
	obs := startObserver(ctx, o)

	net, bodies, reason := r.probeNetwork(ctx, srvs, ids, from, netDur)
	m.Network = net
	if reason != "" {
		m.Observed = obs.stop()
		return insufficient(reason)
	}
	dec := r.probeDecode(ctx, bodies, decDur)
	m.Decode = dec
	sto, sreason := r.probeStorage(ctx, stoDur)
	m.Storage = sto
	m.Observed = obs.stop()
	if err := ctx.Err(); err != nil {
		return Result{}, fmt.Errorf("diagnose: cancelled: %w", err)
	}
	if sreason != "" {
		return insufficient(sreason)
	}
	if dec.SingleCore.Samples < o.MinSamples || dec.MultiCore.Samples < o.MinSamples {
		return insufficient(fmt.Sprintf("the decode probe produced %d single-core and %d multi-core samples; at least %d are needed.",
			dec.SingleCore.Samples, dec.MultiCore.Samples, o.MinSamples))
	}
	m.Seconds = time.Since(began).Seconds()
	v, ev := attribute(o, m, obs.samples)
	return Result{Verdict: v, Evidence: ev, Measurements: m}, nil
}

// primaries returns the primary servers, or every server when there are none.
func primaries(all []dl.Server) []dl.Server {
	var p []dl.Server
	for _, s := range all {
		if !s.Fallback && s.Fetcher != nil {
			p = append(p, s)
		}
	}
	if len(p) > 0 {
		return p
	}
	for _, s := range all {
		if s.Fetcher != nil {
			p = append(p, s)
		}
	}
	return p
}

// observer samples the rate of an active download during the run.
type observer struct {
	samples []float64
	done    chan struct{}
	out     chan []float64
}

func startObserver(ctx context.Context, o Options) *observer {
	ob := &observer{done: make(chan struct{}), out: make(chan []float64, 1)}
	if o.Observed == nil {
		close(ob.done)
		ob.out <- nil
		return ob
	}
	go func() {
		var s []float64
		t := time.NewTicker(o.SampleInterval)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				ob.out <- s
				return
			case <-ob.done:
				ob.out <- s
				return
			case <-t.C:
				if v, ok := o.Observed(); ok && v > 0 {
					s = append(s, v)
				}
			}
		}
	}()
	return ob
}

// stop ends sampling and returns the estimate (nil when too few samples).
func (ob *observer) stop() *Estimate {
	select {
	case <-ob.done:
	default:
		close(ob.done)
	}
	ob.samples = <-ob.out
	ob.out <- ob.samples
	if len(ob.samples) < 2 {
		return nil
	}
	e := estimate(ob.samples)
	return &e
}
