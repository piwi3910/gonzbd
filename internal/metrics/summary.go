package metrics

import (
	"context"
	"sync"
	"time"

	"github.com/piwi3910/gonzo/internal/job"
)

// Summary is the digest of the registry that the Diagnostics view shows: the
// rates between two samples plus the current gauges. It is derived from the
// same families /metrics exposes, so the two never disagree.
type Summary struct {
	Time            time.Time `json:"time"`
	IntervalSeconds float64   `json:"interval_seconds"` // time between the two samples the rates use; 0 for the first sample

	// Throughput in bytes per second over the interval, and totals since start, summed over every protocol
	// (Usenet and the other downloaders). Network is what was received; decoded is the payload written, which
	// outside Usenet equals what was received. Protocols holds the split.
	DecodedBytesPerSec float64 `json:"decoded_bytes_per_sec"`
	NetworkBytesPerSec float64 `json:"network_bytes_per_sec"`
	DecodedBytesTotal  float64 `json:"decoded_bytes_total"`
	NetworkBytesTotal  float64 `json:"network_bytes_total"`

	Articles ArticleSummary `json:"articles"`
	Local    LocalSummary   `json:"local"`
	Process  ProcessSummary `json:"process"`

	Servers []ServerSummary `json:"servers"`
	// Protocols is the traffic split by protocol, the kind of the jobs (GONZBD-223): nzb is the sum
	// of the Usenet servers, every other downloader adds its own entry. nzb is always listed.
	Protocols []ProtocolSummary `json:"protocols"`
	Stages    []StageSummary    `json:"stages"`
	API       []APISummary      `json:"api"`
	Events    EventSummary      `json:"events"`
}

// ArticleSummary counts article fetch results.
type ArticleSummary struct {
	OK            float64 `json:"ok"`
	Missing       float64 `json:"missing"`
	Failed        float64 `json:"failed"`
	Retries       float64 `json:"retries"`
	PerSec        float64 `json:"per_sec"`
	MissingPerSec float64 `json:"missing_per_sec"`
}

// LocalSummary is the local half of the pipeline: decode, write, storage.
type LocalSummary struct {
	// DecodeCPUPercent is decode time per wall-clock second over the interval
	// as a percentage of one CPU (it can exceed 100 with several workers).
	DecodeCPUPercent float64 `json:"decode_cpu_percent"`
	// WriteBytesPerSec is what the writer put into files per second over the
	// interval, counted per write; it is not the decoded rate.
	WriteBytesPerSec  float64 `json:"write_bytes_per_sec"`
	WriteQueueDepth   float64 `json:"write_queue_depth"`
	WriteBacklogBytes float64 `json:"write_backlog_bytes"`
	WriteBacklogPeak  float64 `json:"write_backlog_peak_bytes"`
	MemoryBudget      float64 `json:"memory_budget_bytes"`
	MemoryInUse       float64 `json:"memory_in_use_bytes"`
	// The budget's source (GONZBD-259): true when it is sized automatically,
	// with what the requests in flight call for, the ceiling the memory limit
	// sets and that limit (0 = unknown).
	MemoryBudgetAuto   bool    `json:"memory_budget_auto"`
	MemoryBudgetWanted float64 `json:"memory_budget_wanted_bytes"`
	MemoryBudgetMax    float64 `json:"memory_budget_max_bytes"`
	MemoryLimit        float64 `json:"memory_limit_bytes"`
	WriteLatencyMs     float64 `json:"write_latency_ms"`      // mean over the interval, 0 when idle
	CheckpointMs       float64 `json:"checkpoint_latency_ms"` // mean over the interval, 0 when idle
	ActiveDownloads    float64 `json:"active_downloads"`
}

// ProcessSummary is CPU and memory of the process and, where cgroup v2 is
// mounted, of the container.
type ProcessSummary struct {
	CPUPercent         float64 `json:"cpu_percent"`          // Gonzo process, percent of one CPU
	WorkerCPUPercent   float64 `json:"worker_cpu_percent"`   // worker subprocesses (running ones included on Linux), percent of one CPU
	WorkersLive        float64 `json:"workers_live"`         // worker processes running now
	CPUCores           float64 `json:"cpu_cores"`            // GOMAXPROCS
	ResidentBytes      float64 `json:"resident_bytes"`       // process RSS
	GoBytes            float64 `json:"go_bytes"`             // memory the Go runtime holds
	Goroutines         float64 `json:"goroutines"`           // goroutine count
	Cgroup             bool    `json:"cgroup"`               // container figures are available
	UptimeSeconds      float64 `json:"uptime_seconds"`       // since the process started, 0 when unknown
	CgroupCPUPercent   float64 `json:"cgroup_cpu_percent"`   // whole container, percent of one CPU
	CgroupCPULimit     float64 `json:"cgroup_cpu_limit"`     // quota in cores, 0 when unlimited
	CgroupThrottledSec float64 `json:"cgroup_throttled_sec"` // total throttled time
	CgroupMemory       float64 `json:"cgroup_memory_bytes"`
	CgroupMemoryMax    float64 `json:"cgroup_memory_max_bytes"` // 0 when unlimited
}

// ServerSummary is one server's live state.
type ServerSummary struct {
	ID                 string  `json:"id"`
	Name               string  `json:"name"`
	Enabled            bool    `json:"enabled"`
	NetworkBytesPerSec float64 `json:"network_bytes_per_sec"`
	DecodedBytesPerSec float64 `json:"decoded_bytes_per_sec"`
	NetworkBytesTotal  float64 `json:"network_bytes_total"`
	ActiveConns        float64 `json:"active_connections"`
	IdleConns          float64 `json:"idle_connections"`
	ConnCeiling        float64 `json:"connection_ceiling"`
	PipelineDepth      float64 `json:"pipeline_depth"`
	InFlight           float64 `json:"in_flight"`
	LatencyMs          float64 `json:"latency_ms"`      // mean over the interval (lifetime mean when idle)
	LatencyMeanMs      float64 `json:"latency_mean_ms"` // lifetime mean
	LatencyP95Ms       float64 `json:"latency_p95_ms"`  // lifetime, bucket upper bound
	ArticlesOK         float64 `json:"articles_ok"`
	ArticlesMissing    float64 `json:"articles_missing"`
	ArticlesFailed     float64 `json:"articles_failed"`
	Errors             float64 `json:"request_errors"`
	Reissues           float64 `json:"request_reissues"`
	MissingPerSec      float64 `json:"missing_per_sec"`
	RequestsPerSec     float64 `json:"requests_per_sec"`
}

// ProtocolSummary is the live traffic of one protocol.
type ProtocolSummary struct {
	Protocol           string  `json:"protocol"`
	NetworkBytesPerSec float64 `json:"network_bytes_per_sec"`
	DecodedBytesPerSec float64 `json:"decoded_bytes_per_sec"`
}

// StageSummary is the timing of one post-processing stage.
type StageSummary struct {
	Stage       string  `json:"stage"`
	Runs        float64 `json:"runs"`
	Failed      float64 `json:"failed"`
	MeanSeconds float64 `json:"mean_seconds"`
	MaxBucket   float64 `json:"slowest_bucket_seconds"` // upper bound of the slowest non-empty bucket
}

// APISummary is the response time of one route class.
type APISummary struct {
	Class        string  `json:"class"`
	Requests     float64 `json:"requests"`
	MeanMs       float64 `json:"mean_ms"`
	P95Ms        float64 `json:"p95_ms"` // bucket upper bound
	RecentMeanMs float64 `json:"recent_mean_ms"`
}

// EventSummary is the freshness of live updates.
type EventSummary struct {
	Clients     float64 `json:"clients"`
	Batches     float64 `json:"batches"`
	MeanDelayMs float64 `json:"mean_delay_ms"`
	P95DelayMs  float64 `json:"p95_delay_ms"`
}

// Summarize digests fams. prev and prevAt describe the previous sample (nil
// for none), from which rates are taken.
func Summarize(fams, prev []Family, now, prevAt time.Time) Summary {
	s := Summary{Time: now}
	dt := 0.0
	if prev != nil && now.After(prevAt) {
		dt = now.Sub(prevAt).Seconds()
		s.IntervalSeconds = dt
	}
	// rate of a counter spec over the interval
	rate := func(spec string) float64 {
		if dt <= 0 {
			return 0
		}
		a, _ := Lookup(fams, spec)
		b, _ := Lookup(prev, spec)
		return max(a-b, 0) / dt
	}
	val := func(spec string) float64 { v, _ := Lookup(fams, spec); return v }

	s.DecodedBytesTotal, s.NetworkBytesTotal = val(NameDecodedBytes), val(NameNetworkBytes)
	s.DecodedBytesPerSec, s.NetworkBytesPerSec = rate(NameDecodedBytes), rate(NameNetworkBytes)

	arts := func(o string) string { return NameArticles + `{outcome="` + o + `"}` }
	s.Articles = ArticleSummary{
		OK: val(arts("ok")), Missing: val(arts("missing")), Failed: val(arts("failed")), Retries: val(NameRetries),
		PerSec: rate(arts("ok")), MissingPerSec: rate(arts("missing")),
	}

	s.Local = LocalSummary{
		DecodeCPUPercent: rate(NameDecodeSeconds) * 100, WriteBytesPerSec: rate(NameWrittenBytes),
		WriteQueueDepth: val(NameWriteQueue), WriteBacklogBytes: val(NameWriteBacklog), WriteBacklogPeak: val(NameWriteBacklogPeak),
		MemoryBudget: val(NameMemoryBudget), MemoryInUse: val(NameMemoryInUse), ActiveDownloads: val(NameActiveJobs),
		WriteLatencyMs: histRecentMean(fams, prev, NameStorageWrite, nil) * 1000,
		CheckpointMs:   histRecentMean(fams, prev, NameCheckpoint, nil) * 1000,
	}
	s.Local.MemoryBudgetAuto = val(NameMemoryBudgetAuto) > 0
	s.Local.MemoryBudgetWanted, s.Local.MemoryBudgetMax, s.Local.MemoryLimit = val(NameMemoryBudgetWant), val(NameMemoryBudgetMax), val(NameMemoryLimit)

	p := ProcessSummary{
		CPUPercent:       rate(NameProcessCPU) * 100,
		WorkerCPUPercent: rate(NameChildrenCPU) * 100,
		WorkersLive:      val(NameWorkersLive),
		CPUCores:         val(NameCPUCores), ResidentBytes: val(NameProcessRSS), GoBytes: val(NameGoMemory), Goroutines: val(NameGoroutines),
		Cgroup: val(NameCgroupPresent) > 0,
	}
	if start := val(NameProcessStart); start > 0 {
		p.UptimeSeconds = max(float64(now.UnixNano())/1e9-start, 0)
	}
	if p.Cgroup {
		p.CgroupCPUPercent = rate(NameCgroupCPU) * 100
		p.CgroupCPULimit = val(NameCgroupCPULimit)
		p.CgroupThrottledSec = val(NameCgroupThrottled)
		p.CgroupMemory = val(NameCgroupMemory)
		p.CgroupMemoryMax = val(NameCgroupMemoryMax)
	}
	s.Process = p

	s.Servers = summarizeServers(fams, prev, dt)
	// The Usenet servers' own rates and totals are the nzb entry; a downloader of another protocol adds its
	// entry from its own counter (GONZBD-224). The headline figures above are the sum over all protocols, so
	// a torrent-only run still moves the speed, the series and the totals. Outside Usenet the payload is
	// what the downloader received, so decoded equals network there.
	nzb := ProtocolSummary{Protocol: string(job.KindNZB), NetworkBytesPerSec: s.NetworkBytesPerSec, DecodedBytesPerSec: s.DecodedBytesPerSec}
	s.Protocols = []ProtocolSummary{nzb}
	if f := Find(fams, NameProtocolBytes); f != nil {
		for _, smp := range f.Samples {
			proto := smp.LabelValue("protocol")
			if proto == "" || proto == string(job.KindNZB) {
				continue
			}
			r := rate(NameProtocolBytes + `{protocol="` + proto + `"}`)
			s.Protocols = append(s.Protocols, ProtocolSummary{Protocol: proto, NetworkBytesPerSec: r, DecodedBytesPerSec: r})
			s.NetworkBytesPerSec += r
			s.DecodedBytesPerSec += r
			s.NetworkBytesTotal += smp.Value
			s.DecodedBytesTotal += smp.Value
		}
	}
	s.Stages = summarizeStages(fams)
	s.API = summarizeAPI(fams, prev)

	ev := Find(fams, NameEventDelay)
	s.Events = EventSummary{Clients: val(NameEventClients), Batches: val(NameEventBatches)}
	if ev != nil && len(ev.Samples) > 0 && ev.Samples[0].Hist != nil {
		h := *ev.Samples[0].Hist
		s.Events.MeanDelayMs, s.Events.P95DelayMs = h.Mean()*1000, h.Quantile(0.95)*1000
	}
	return s
}

func summarizeServers(fams, prev []Family, dt float64) []ServerSummary {
	f := Find(fams, NameServerEnabled)
	if f == nil {
		return nil
	}
	var out []ServerSummary
	for _, smp := range f.Samples {
		id, name := smp.LabelValue("server_id"), smp.LabelValue("server")
		sel := []string{"server_id", id}
		get := func(fs []Family, n string, extra ...string) float64 { return Sum(fs, n, append(sel, extra...)...) }
		rate := func(n string, extra ...string) float64 {
			if dt <= 0 {
				return 0
			}
			return max(get(fams, n, extra...)-get(prev, n, extra...), 0) / dt
		}
		ss := ServerSummary{
			ID: id, Name: name, Enabled: smp.Value > 0,
			NetworkBytesPerSec: rate(NameServerNetBytes), DecodedBytesPerSec: rate(NameServerBytes),
			NetworkBytesTotal: get(fams, NameServerNetBytes),
			ActiveConns:       get(fams, NameServerConns, "state", "active"), IdleConns: get(fams, NameServerConns, "state", "idle"),
			ConnCeiling: get(fams, NameServerCeiling), PipelineDepth: get(fams, NameServerDepth), InFlight: get(fams, NameServerInFlight),
			ArticlesOK: get(fams, NameServerArticles, "outcome", "ok"), ArticlesMissing: get(fams, NameServerArticles, "outcome", "missing"),
			ArticlesFailed: get(fams, NameServerArticles, "outcome", "failed"),
			Errors:         get(fams, NameServerErrors), Reissues: get(fams, NameServerReissues),
			MissingPerSec: rate(NameServerArticles, "outcome", "missing"), RequestsPerSec: rate(NameServerRequests),
		}
		if h := histFor(fams, NameServerLatency, "server_id", id); h != nil {
			ss.LatencyMeanMs, ss.LatencyP95Ms = h.Mean()*1000, h.Quantile(0.95)*1000
			ss.LatencyMs = histRecentMean(fams, prev, NameServerLatency, sel) * 1000
			if ss.LatencyMs == 0 {
				ss.LatencyMs = ss.LatencyMeanMs
			}
		}
		out = append(out, ss)
	}
	return out
}

func summarizeStages(fams []Family) []StageSummary {
	f := Find(fams, NameStageDuration)
	if f == nil {
		return nil
	}
	var out []StageSummary
	for _, smp := range f.Samples {
		if smp.Hist == nil {
			continue
		}
		stage := smp.LabelValue("stage")
		st := StageSummary{
			Stage: stage, Runs: float64(smp.Hist.Count), MeanSeconds: smp.Hist.Mean(),
			Failed:    Sum(fams, NameStageRuns, "stage", stage, "result", "failed"),
			MaxBucket: smp.Hist.Quantile(1),
		}
		out = append(out, st)
	}
	return out
}

func summarizeAPI(fams, prev []Family) []APISummary {
	f := Find(fams, NameHTTPDuration)
	if f == nil {
		return nil
	}
	var out []APISummary
	for _, smp := range f.Samples {
		if smp.Hist == nil {
			continue
		}
		class := smp.LabelValue("class")
		out = append(out, APISummary{
			Class: class, Requests: float64(smp.Hist.Count), MeanMs: smp.Hist.Mean() * 1000, P95Ms: smp.Hist.Quantile(0.95) * 1000,
			RecentMeanMs: histRecentMean(fams, prev, NameHTTPDuration, []string{"class", class}) * 1000,
		})
	}
	return out
}

func histFor(fams []Family, name string, kv ...string) *HistSnapshot {
	f := Find(fams, name)
	if f == nil {
		return nil
	}
	for _, s := range f.Samples {
		if s.Hist != nil && hasLabels(s.Labels, kv) {
			return s.Hist
		}
	}
	return nil
}

// histRecentMean is the mean observation (seconds) between prev and fams for
// the histogram selected by kv, 0 when nothing was observed in between.
func histRecentMean(fams, prev []Family, name string, kv []string) float64 {
	cur := histFor(fams, name, kv...)
	old := histFor(prev, name, kv...)
	if cur == nil || old == nil || cur.Count <= old.Count {
		return 0
	}
	return (cur.Sum - old.Sum) / float64(cur.Count-old.Count)
}

// Quantile returns the upper bound, in seconds, of the bucket holding the
// q-th observation (an upper estimate; the +Inf bucket reports the highest
// finite bound). 0 when empty.
func (h HistSnapshot) Quantile(q float64) float64 {
	if h.Count == 0 || len(h.Bounds) == 0 {
		return 0
	}
	var total uint64
	for _, c := range h.Counts {
		total += c
	}
	if total == 0 {
		return 0
	}
	want := uint64(float64(total) * q)
	if want < 1 {
		want = 1
	}
	var cum uint64
	for i, c := range h.Counts {
		cum += c
		if cum >= want {
			if i >= len(h.Bounds) {
				return h.Bounds[len(h.Bounds)-1]
			}
			return h.Bounds[i]
		}
	}
	return h.Bounds[len(h.Bounds)-1]
}

// Publisher accepts live updates (events.Bus implements it).
type Publisher interface {
	Publish(topic, key string, data any)
}

// Sampler gathers the registry on an interval, derives the Summary, keeps the
// latest and publishes it on topic "metrics".
type Sampler struct {
	Reg      *Registry
	Interval time.Duration // default 2s
	Bus      Publisher     // optional
	Now      func() time.Time
	// Series, when set, receives every sample (GET /api/v1/metrics/series).
	Series *Series

	mu     sync.Mutex
	prev   []Family
	prevAt time.Time
	last   Summary
	have   bool
}

// Sample gathers once and returns the new Summary.
func (s *Sampler) Sample() Summary {
	now := time.Now
	if s.Now != nil {
		now = s.Now
	}
	t := now()
	fams := s.Reg.Gather()
	s.mu.Lock()
	sum := Summarize(fams, s.prev, t, s.prevAt)
	s.prev, s.prevAt, s.last, s.have = fams, t, sum, true
	s.mu.Unlock()
	if s.Series != nil {
		s.Series.Observe(&sum)
	}
	if s.Bus != nil {
		s.Bus.Publish("metrics", "summary", sum)
	}
	return sum
}

// Latest returns the most recent Summary, sampling now when there is none
// yet (the sampler has not ticked).
func (s *Sampler) Latest() Summary {
	s.mu.Lock()
	sum, ok := s.last, s.have
	s.mu.Unlock()
	if ok {
		return sum
	}
	return s.Sample()
}

// Run samples every Interval until ctx is done.
func (s *Sampler) Run(ctx context.Context) {
	iv := s.Interval
	if iv <= 0 {
		iv = 2 * time.Second
	}
	s.Sample()
	t := time.NewTicker(iv)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			s.Sample()
		}
	}
}
