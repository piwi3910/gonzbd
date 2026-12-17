package main

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/piwi3910/gonzbd/deploy/grafana"
	"github.com/piwi3910/gonzbd/internal/apikeys"
	"github.com/piwi3910/gonzbd/internal/engine"
	"github.com/piwi3910/gonzbd/internal/events"
	"github.com/piwi3910/gonzbd/internal/httpserver"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/metrics"
	"github.com/piwi3910/gonzbd/internal/metrics/collect"
	"github.com/piwi3910/gonzbd/internal/postproc"
	"github.com/piwi3910/gonzbd/internal/servers"
	"github.com/piwi3910/gonzbd/internal/stats"
	"github.com/piwi3910/gonzbd/internal/worker"
)

// metricsInterval is how often the sampler digests the registry for the
// Diagnostics view (event topic "metrics").
const metricsInterval = 2 * time.Second

// telemetry is the metrics wiring of the app (GONZBD-81, -82, -84): the
// registry, the recorder for event-driven metrics and the sampler behind
// GET /api/v1/metrics and the "metrics" event topic.
type telemetry struct {
	reg     *metrics.Registry
	rec     *metrics.Recorder
	sampler *metrics.Sampler
	proc    *metrics.ProcessCollector
	access  *metrics.Access      // the runtime switch behind /metrics (GONZBD-150)
	stages  *stats.StageCounts   // lasting stage counts (GONZBD-159)
	series  *metrics.SeriesStore // saves the chart history so it survives a restart
}

func newTelemetry(bus *events.Bus) *telemetry {
	reg := metrics.NewRegistry()
	rec := metrics.NewRecorder()
	reg.Register(rec)
	proc := metrics.NewProcessCollector("")
	reg.Register(proc)
	return &telemetry{reg: reg, rec: rec, proc: proc, sampler: &metrics.Sampler{Reg: reg, Interval: metricsInterval, Bus: bus, Series: metrics.NewSeries()}}
}

// onStage is postproc.Options.OnStage.
func (t *telemetry) onStage(j job.Job, stage string, took time.Duration, err error) {
	t.rec.Stage(stage, took, err)
	if t.stages != nil {
		t.stages.Stage(stage, took, err)
	}
	if stage == postproc.FinalizeStage && err == nil {
		t.rec.JobCompleted(time.Since(j.CreatedAt))
	}
}

// mount registers the collectors of the running components, the request
// timing observer and the routes: the JSON snapshot always, Prometheus text at
// /metrics under the runtime setting (off by default; then it answers 404),
// and the metrics settings and the Grafana dashboard download.
func (t *telemetry) mount(srv *httpserver.Server, baseURL string, eng *engine.Engine, mgr *servers.Manager, sup *worker.Supervisor, bus *events.Bus, keys *apikeys.Repo) {
	// Worker CPU comes from the supervisor, which sees running workers; set
	// before the sampler and the server start reading it.
	t.proc.ChildrenCPU = func() (user, system float64) { c := sup.CPUTimes(); return c.User, c.System }
	t.reg.Register(collect.Engine(eng))
	t.reg.Register(collect.Servers(mgr.Snapshots))
	t.reg.Register(collect.Workers(sup))
	t.reg.Register(collect.Events(bus))
	srv.SetObserver(func(r *http.Request, _ int, took time.Duration) {
		if class := metrics.RouteClass(strings.TrimPrefix(r.URL.Path, baseURL)); class != "events" { // an event stream lives for hours
			t.rec.HTTP(class, took)
		}
	})
	t.sampler.Routes(srv)
	t.access.Routes(srv, grafana.Dashboard)
	srv.Handle("GET /metrics", t.access.Handler(t.reg, httpserver.ClientIP, metricsKeyValid(keys)))
	srv.Handle("/metrics", metrics.DisabledHandler()) // any other method
}

// metricsKeyValid accepts the main key and a key with the metrics scope (a
// client key made for a scraper, GONZBD-150). The NZB key and the other client
// scopes are refused.
func metricsKeyValid(keys *apikeys.Repo) func(*http.Request) bool {
	check := metrics.APIKeyAuth(func(ctx context.Context, key string) bool {
		p, err := keys.Identify(ctx, key)
		if err != nil || (p.Scope != apikeys.ScopeMain && p.Scope != apikeys.ScopeMetrics) {
			return false
		}
		if p.KeyID != "" {
			keys.Touch(ctx, p.KeyID, "Prometheus")
		}
		return true
	})
	return check
}
