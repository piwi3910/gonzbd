package diagnose

import (
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/piwi3910/gonzbd/internal/engine"
	"github.com/piwi3910/gonzbd/internal/metrics"
)

// The live verdict (GET /api/v1/diagnostics/verdict) names the stage that
// most likely limits the download rate right now. It reads what is already
// measured, the metrics series ring, the latest sampler digest and the
// engine's buffer counters, and applies the rules below. It runs no load of
// its own; the benchmark (Runner) is the tool that does.
//
// Rules. Every stage gets a score between 0 (headroom) and 1 (at its
// ceiling) from a linear ramp between two thresholds:
//
//	decode    the largest of: decode CPU as a share of all cores, ramp 60%..95%;
//	          gonzbd CPU as a share of the CPU limit (cgroup quota, else the
//	          cores), ramp 70%..95%.
//	disk      the largest of: write backlog as a share of the memory budget,
//	          ramp 20%..60%; mean write latency, ramp 20..100 ms.
//	memory    the largest of: buffer memory in use as a share of the budget,
//	          ramp 80%..98%; container memory as a share of its limit, ramp
//	          85%..97%.
//	provider  active connections as a share of the configured ceilings, ramp
//	          70%..95%, scaled by the headroom of the local stages
//	          (1 - the largest local score): saturated connections only point
//	          at the provider when nothing local is the constraint.
//
// The stage with the highest score is the likely limit when that score is at
// least MinScore. Below it the cause is unknown; so it is when nothing is
// downloading or the window holds no sample. The confidence is the top
// score, multiplied by 0.7 when the runner-up scores within 0.15 of it, and
// capped at 0.4 when the window holds fewer than MinSamples samples. It is
// labelled high from 0.75, medium from 0.5 and low below.
const (
	CauseMemory  = "memory"
	CauseDisk    = "disk"
	CauseUnknown = "unknown"

	// MinScore is the lowest score that names a cause.
	MinScore = 0.4
	// MinSamples is the number of samples a window needs for a confident verdict.
	MinSamples = 3
	// IdleBytesPerSec is the network rate under which nothing counts as downloading.
	IdleBytesPerSec = 64 << 10
	closeMargin     = 0.15
)

// Signals is the evidence the rules read. Zero means unknown or none.
type Signals struct {
	WindowSeconds int `json:"window_seconds"`
	Samples       int `json:"samples"` // non-gap points of the network column

	NetworkBytesPerSec float64 `json:"network_bytes_per_sec"` // mean over the window
	DecodedBytesPerSec float64 `json:"decoded_bytes_per_sec"`
	ActiveConns        float64 `json:"active_connections"` // mean over the window
	ConnCeiling        float64 `json:"connection_ceiling"` // sum over enabled servers
	ProcessCPUPercent  float64 `json:"process_cpu_percent"`
	WorkerCPUPercent   float64 `json:"worker_cpu_percent"`
	WriteBacklogBytes  float64 `json:"write_backlog_bytes"` // mean over the window

	// From the latest sampler digest.
	DecodeCPUPercent float64 `json:"decode_cpu_percent"` // percent of one core
	CPUCores         float64 `json:"cpu_cores"`
	CPULimitCores    float64 `json:"cpu_limit_cores"` // cgroup quota, 0 = none
	WriteLatencyMs   float64 `json:"write_latency_ms"`
	CgroupMemory     float64 `json:"cgroup_memory_bytes"`
	CgroupMemoryMax  float64 `json:"cgroup_memory_max_bytes"` // 0 = unlimited
	ActiveDownloads  float64 `json:"active_downloads"`

	// From engine.Stats.
	MemoryBudget     float64 `json:"memory_budget_bytes"`
	MemoryInUse      float64 `json:"memory_in_use_bytes"`
	WriteQueueDepth  float64 `json:"write_queue_depth"`
	WriteBacklogPeak float64 `json:"write_backlog_peak_bytes"`

	// The budget's sizing (GONZBD-259).
	MemoryBudgetAuto   bool    `json:"memory_budget_auto"`
	MemoryBudgetWanted float64 `json:"memory_budget_wanted_bytes"`
	MemoryBudgetMax    float64 `json:"memory_budget_max_bytes"`
	MemoryLimit        float64 `json:"memory_limit_bytes"`
}

// Fact is one number behind a verdict.
type Fact struct {
	Name  string  `json:"name"`
	Label string  `json:"label"`
	Value float64 `json:"value"`
	Unit  string  `json:"unit"` // percent, bytes_per_sec, bytes, ms, count
	Note  string  `json:"note,omitempty"`
}

// Bottleneck is the body of GET /api/v1/diagnostics/verdict.
type Bottleneck struct {
	Cause           string             `json:"cause"` // provider, decode, disk, memory, unknown
	Confidence      float64            `json:"confidence"`
	ConfidenceLabel string             `json:"confidence_label"` // high, medium, low
	Title           string             `json:"title"`
	Summary         string             `json:"summary"`
	Idle            bool               `json:"idle"`
	WindowSeconds   int                `json:"window_seconds"`
	Samples         int                `json:"samples"`
	Scores          map[string]float64 `json:"scores"`
	Evidence        []Fact             `json:"evidence"`
	// Findings are specific observations next to the verdict, each with what
	// to do about it (GONZBD-259).
	Findings []Finding `json:"findings,omitempty"`
}

func ramp(v, lo, hi float64) float64 {
	if v != v || hi <= lo {
		return 0
	}
	return math.Min(1, math.Max(0, (v-lo)/(hi-lo)))
}

func share(a, b float64) float64 {
	if b <= 0 {
		return 0
	}
	return a / b
}

// scores applies the rules to s.
func (s Signals) scores() map[string]float64 {
	cores := s.CPULimitCores
	if cores <= 0 {
		cores = s.CPUCores
	}
	decode := math.Max(
		ramp(share(s.DecodeCPUPercent, 100*s.CPUCores), 0.60, 0.95),
		ramp(share(s.ProcessCPUPercent, 100*cores), 0.70, 0.95),
	)
	disk := math.Max(
		ramp(share(s.WriteBacklogBytes, s.MemoryBudget), 0.20, 0.60),
		ramp(s.WriteLatencyMs, 20, 100),
	)
	memory := math.Max(
		ramp(share(s.MemoryInUse, s.MemoryBudget), 0.80, 0.98),
		ramp(share(s.CgroupMemory, s.CgroupMemoryMax), 0.85, 0.97),
	)
	local := math.Max(decode, math.Max(disk, memory))
	provider := ramp(share(s.ActiveConns, s.ConnCeiling), 0.70, 0.95) * (1 - local)
	return map[string]float64{CauseProvider: provider, CauseDecode: decode, CauseDisk: disk, CauseMemory: memory}
}

// VerdictFromEvidence applies the documented rules to s.
func VerdictFromEvidence(s Signals) Bottleneck {
	sc := s.scores()
	b := Bottleneck{WindowSeconds: s.WindowSeconds, Samples: s.Samples, Scores: sc, Evidence: s.facts()}
	switch {
	case s.Samples < 1:
		b.Cause = CauseUnknown
		b.Title = "Not enough data yet"
		b.Summary = "The metrics series holds no samples for this window yet."
		b.ConfidenceLabel = "low"
		return b
	case s.NetworkBytesPerSec < IdleBytesPerSec && s.ActiveDownloads == 0:
		b.Idle = true
		b.Cause = CauseUnknown
		b.Title = "No limit to name: nothing is downloading"
		b.Summary = "The network moved almost nothing in this window and no download is active, so there is no rate to explain. Start a download, or run the benchmark to measure each stage with a synthetic load."
		b.ConfidenceLabel = "low"
		return b
	}
	type kv struct {
		cause string
		score float64
	}
	order := make([]kv, 0, len(sc))
	for k, v := range sc {
		order = append(order, kv{k, v})
	}
	sort.Slice(order, func(i, j int) bool {
		if order[i].score != order[j].score {
			return order[i].score > order[j].score
		}
		return order[i].cause < order[j].cause
	})
	top, second := order[0], order[1]
	if top.score < MinScore {
		b.Cause = CauseUnknown
		b.Confidence = 0.3
		b.Title = "No single limit stands out"
		b.Summary = fmt.Sprintf("No stage is near its ceiling: connections %s used, decode CPU %s, write backlog %s of the memory budget. The rate may be limited outside gonzbd (the provider's per-connection speed, the route, or the indexer); run the benchmark to separate them.",
			pctOf(s.ActiveConns, s.ConnCeiling), pctOf(s.DecodeCPUPercent, 100*s.CPUCores), pctOf(s.WriteBacklogBytes, s.MemoryBudget))
	} else {
		b.Cause = top.cause
		b.Confidence = top.score
		if top.score-second.score < closeMargin {
			b.Confidence *= 0.7
		}
		b.Title = "Likely limit: " + causeTitle(top.cause)
		b.Summary = causeSummary(top.cause, s)
	}
	if s.Samples < MinSamples {
		b.Confidence = math.Min(b.Confidence, 0.4)
	}
	b.Confidence = math.Round(b.Confidence*100) / 100
	b.ConfidenceLabel = confidenceLabel(b.Confidence)
	if f := s.budgetLimited(); f != nil {
		b.Findings = append(b.Findings, *f)
	}
	if b.Cause != CauseUnknown {
		b.Summary += fmt.Sprintf(" Evidence is %s (%s window).", b.ConfidenceLabel, windowText(s.WindowSeconds))
	}
	return b
}

func confidenceLabel(c float64) string {
	switch {
	case c >= 0.75:
		return "high"
	case c >= 0.5:
		return "medium"
	}
	return "low"
}

func causeTitle(c string) string {
	switch c {
	case CauseProvider:
		return "provider throughput"
	case CauseDecode:
		return "decode CPU"
	case CauseDisk:
		return "disk writes"
	case CauseMemory:
		return "memory"
	}
	return c
}

func causeSummary(c string, s Signals) string {
	switch c {
	case CauseProvider:
		return fmt.Sprintf("Connections are %s used while decode CPU sits at %s and the write backlog is %s of the memory budget. Local decoding and storage have headroom, so the provider side limits the rate.",
			pctOf(s.ActiveConns, s.ConnCeiling), pctOf(s.DecodeCPUPercent, 100*s.CPUCores), pctOf(s.WriteBacklogBytes, s.MemoryBudget))
	case CauseDecode:
		return fmt.Sprintf("Decode CPU is at %s of all cores and gonzbd uses %.0f%% of one core, so the CPU limits decoding before the network does.",
			pctOf(s.DecodeCPUPercent, 100*s.CPUCores), s.ProcessCPUPercent)
	case CauseDisk:
		return fmt.Sprintf("Decoded data waits for the disk: %s of the memory budget is held as write backlog and a write takes %.0f ms on average.",
			pctOf(s.WriteBacklogBytes, s.MemoryBudget), s.WriteLatencyMs)
	case CauseMemory:
		return fmt.Sprintf("Buffers use %s of the memory budget, so downloads wait for memory to free up.", pctOf(s.MemoryInUse, s.MemoryBudget))
	}
	return ""
}

func pctOf(a, b float64) string {
	if b <= 0 {
		return "—"
	}
	return fmt.Sprintf("%.0f%%", 100*a/b)
}

func windowText(sec int) string {
	switch {
	case sec >= 3600 && sec%3600 == 0:
		return fmt.Sprintf("%d h", sec/3600)
	case sec >= 60 && sec%60 == 0:
		return fmt.Sprintf("%d min", sec/60)
	}
	return fmt.Sprintf("%d s", sec)
}

// facts lists the numbers the rules read, for the "Show evidence" view.
func (s Signals) facts() []Fact {
	f := []Fact{
		{"network", "Network", s.NetworkBytesPerSec, "bytes_per_sec", "mean over the window"},
		{"decoded", "Decoded", s.DecodedBytesPerSec, "bytes_per_sec", "mean over the window"},
		{"connections_active", "Active connections", s.ActiveConns, "count", "mean over the window"},
		{"connections_ceiling", "Connection ceilings", s.ConnCeiling, "count", "sum over enabled servers"},
		{"decode_cpu", "Decode CPU", 100 * share(s.DecodeCPUPercent, 100*s.CPUCores), "percent", "share of all cores, latest sample"},
		{"process_cpu", "gonzbd CPU", s.ProcessCPUPercent, "percent", "of one core, mean over the window"},
		{"worker_cpu", "Workers CPU", s.WorkerCPUPercent, "percent", "of one core, mean over the window"},
		{"write_backlog", "Write backlog", s.WriteBacklogBytes, "bytes", "mean over the window"},
		{"write_queue", "Write queue", s.WriteQueueDepth, "count", "articles waiting, now"},
		{"write_latency", "Write latency", s.WriteLatencyMs, "ms", "mean, latest sample"},
		{"memory_in_use", "Buffer memory", s.MemoryInUse, "bytes", "now"},
		{"memory_budget", "Memory budget", s.MemoryBudget, "bytes", ""},
	}
	if s.CgroupMemoryMax > 0 {
		f = append(f, Fact{"container_memory", "Container memory", s.CgroupMemory, "bytes", fmt.Sprintf("of %.0f bytes allowed", s.CgroupMemoryMax)})
	}
	return f
}

// meanOf returns the mean of the non-gap values and how many there were.
func meanOf(f metrics.Floats) (float64, int) {
	var sum float64
	n := 0
	for _, v := range f {
		if v == v && !math.IsInf(float64(v), 0) {
			sum += float64(v)
			n++
		}
	}
	if n == 0 {
		return 0, 0
	}
	return sum / float64(n), n
}

// SignalsFrom gathers the evidence: the series of the window, the latest
// sampler digest and the engine counters (nil leaves the engine figures to
// the digest).
func SignalsFrom(ser metrics.SeriesResult, sum metrics.Summary, eng *engine.Stats) Signals {
	s := Signals{WindowSeconds: ser.WindowSeconds}
	s.NetworkBytesPerSec, s.Samples = meanOf(ser.NetworkBytesPerSec)
	s.DecodedBytesPerSec, _ = meanOf(ser.DecodedBytesPerSec)
	s.ActiveConns, _ = meanOf(ser.Connections)
	s.ProcessCPUPercent, _ = meanOf(ser.CPUPercent)
	s.WorkerCPUPercent, _ = meanOf(ser.WorkerCPUPercent)
	var n int
	s.WriteBacklogBytes, n = meanOf(ser.WriteBacklogBytes)

	for _, sv := range sum.Servers {
		if sv.Enabled {
			s.ConnCeiling += sv.ConnCeiling
		}
	}
	l, p := sum.Local, sum.Process
	s.DecodeCPUPercent, s.CPUCores, s.CPULimitCores = l.DecodeCPUPercent, p.CPUCores, p.CgroupCPULimit
	s.WriteLatencyMs, s.ActiveDownloads = l.WriteLatencyMs, l.ActiveDownloads
	s.CgroupMemory, s.CgroupMemoryMax = p.CgroupMemory, p.CgroupMemoryMax
	s.MemoryBudget, s.MemoryInUse = l.MemoryBudget, l.MemoryInUse
	s.MemoryBudgetAuto, s.MemoryBudgetWanted, s.MemoryBudgetMax, s.MemoryLimit = l.MemoryBudgetAuto, l.MemoryBudgetWanted, l.MemoryBudgetMax, l.MemoryLimit
	s.WriteQueueDepth, s.WriteBacklogPeak = l.WriteQueueDepth, l.WriteBacklogPeak
	if eng != nil {
		s.MemoryBudget, s.MemoryInUse = float64(eng.MemoryBudget), float64(eng.MemoryInUse)
		s.MemoryBudgetAuto = eng.Budget.Source == "automatic"
		s.MemoryBudgetWanted, s.MemoryBudgetMax, s.MemoryLimit = float64(eng.Budget.Wanted), float64(eng.Budget.Max), float64(eng.Budget.Limit)
		s.WriteQueueDepth, s.WriteBacklogPeak = float64(eng.WriteQueueDepth), float64(eng.WriteBacklogPeak)
		s.ActiveDownloads = float64(eng.ActiveJobs)
		if n == 0 { // no series: the counter now is the best evidence there is
			s.WriteBacklogBytes = float64(eng.WriteBacklogBytes)
		}
	}
	return s
}

// ClampWindow limits a requested window to what the series ring holds.
func ClampWindow(d time.Duration) time.Duration {
	return min(max(d, metrics.SeriesInterval), metrics.SeriesWindow)
}
