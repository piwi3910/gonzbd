package metrics

import (
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Recorder holds the metrics that are recorded by event rather than read from
// a component: post-processing stage timings, total job completion time and
// API response times. Events are rare (a stage ends, a request finishes), so
// a map under a mutex is fine; label sets are bounded.
type Recorder struct {
	stage    *HistVec
	jobTotal *Hist
	http     *HistVec

	mu   sync.Mutex
	runs map[[2]string]*atomic.Uint64
}

// NewRecorder returns a recorder; register it with Registry.Register.
func NewRecorder() *Recorder {
	return &Recorder{
		stage:    NewHistVec(NameStageDuration, "Duration of one post-processing stage attempt (verify, repair, extract, finalize).", "stage", StageBounds, 16),
		jobTotal: NewHist(StageBounds),
		http:     NewHistVec(NameHTTPDuration, "Response time of HTTP requests by route class (native_api, sabnzbd_api, events, health, metrics, ui).", "class", LatencyBounds, 12),
		runs:     map[[2]string]*atomic.Uint64{},
	}
}

// Stage records one finished stage attempt.
func (r *Recorder) Stage(stage string, took time.Duration, err error) {
	r.stage.With(stage).Observe(took)
	result := "ok"
	if err != nil {
		result = "failed"
	}
	k := [2]string{stage, result}
	r.mu.Lock()
	c := r.runs[k]
	if c == nil {
		if len(r.runs) >= 64 {
			k = [2]string{"other", result}
			c = r.runs[k]
		}
		if c == nil {
			c = new(atomic.Uint64)
			r.runs[k] = c
		}
	}
	r.mu.Unlock()
	c.Add(1)
}

// JobCompleted records the time from a job's creation to its completion.
func (r *Recorder) JobCompleted(took time.Duration) { r.jobTotal.Observe(took) }

// HTTP records one finished request of the given route class.
func (r *Recorder) HTTP(class string, took time.Duration) { r.http.With(class).Observe(took) }

// Collect implements Collector.
func (r *Recorder) Collect() []Family {
	out := r.stage.Collect()
	out = append(out, r.http.Collect()...)
	r.mu.Lock()
	runs := Family{Name: NameStageRuns, Help: "Post-processing stage attempts by stage and result.", Kind: KindCounter}
	for k, c := range r.runs {
		runs.Samples = append(runs.Samples, Sample{Labels: Labels("stage", k[0], "result", k[1]), Value: float64(c.Load())})
	}
	r.mu.Unlock()
	if len(runs.Samples) > 0 {
		out = append(out, runs)
	}
	if h := r.jobTotal.Snapshot(); h.Count > 0 {
		out = append(out, HistogramFamily(NameJobTotal, "Time from a job's creation to its completion (queue, download, post-processing).", h))
	}
	return out
}

// RouteClass maps a request path (BaseURL already stripped) to a bounded
// route class for the response-time histogram.
func RouteClass(path string) string {
	switch {
	case path == "/api/v1/events":
		return "events"
	case strings.HasPrefix(path, "/api/v1/"):
		return "native_api"
	case path == "/api" || path == "/sabnzbd/api" || strings.HasPrefix(path, "/api/"):
		return "sabnzbd_api"
	case strings.HasPrefix(path, "/healthz/"):
		return "health"
	case path == "/metrics":
		return "metrics"
	default:
		return "ui"
	}
}
