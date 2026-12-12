package main

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/piwi3910/gonzbd/internal/apikeys"
	"github.com/piwi3910/gonzbd/internal/engine"
	"github.com/piwi3910/gonzbd/internal/events"
	"github.com/piwi3910/gonzbd/internal/httpserver"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/metrics"
	"github.com/piwi3910/gonzbd/internal/metrics/collect"
	"github.com/piwi3910/gonzbd/internal/postproc"
	"github.com/piwi3910/gonzbd/internal/servers"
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
}

func newTelemetry(bus *events.Bus) *telemetry {
	reg := metrics.NewRegistry()
	rec := metrics.NewRecorder()
	reg.Register(rec)
	reg.Register(metrics.NewProcessCollector(""))
	return &telemetry{reg: reg, rec: rec, sampler: &metrics.Sampler{Reg: reg, Interval: metricsInterval, Bus: bus, Series: metrics.NewSeries()}}
}

// onStage is postproc.Options.OnStage.
func (t *telemetry) onStage(j job.Job, stage string, took time.Duration, err error) {
	t.rec.Stage(stage, took, err)
	if stage == postproc.FinalizeStage && err == nil {
		t.rec.JobCompleted(time.Since(j.CreatedAt))
	}
}

// mount registers the collectors of the running components, the request
// timing observer and the routes: the JSON snapshot always, Prometheus text
// at /metrics only when enabled (then behind the main API key).
func (t *telemetry) mount(srv *httpserver.Server, baseURL string, enabled bool, eng *engine.Engine, mgr *servers.Manager, sup *worker.Supervisor, bus *events.Bus, keys *apikeys.Repo) {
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
	if !enabled {
		srv.Handle("/metrics", metrics.DisabledHandler())
		return
	}
	srv.Handle("GET /metrics", metrics.PromHandler(t.reg, metrics.APIKeyAuth(func(ctx context.Context, key string) bool {
		scope, err := keys.Check(ctx, key)
		return err == nil && scope == apikeys.ScopeMain
	})))
}
