package main

import (
	"context"

	"github.com/piwi3910/gonzbd/internal/apikeys"
	"github.com/piwi3910/gonzbd/internal/buildinfo"
	"github.com/piwi3910/gonzbd/internal/config"
	"github.com/piwi3910/gonzbd/internal/diagnose"
	"github.com/piwi3910/gonzbd/internal/engine"
	"github.com/piwi3910/gonzbd/internal/httpserver"
	"github.com/piwi3910/gonzbd/internal/integrations"
	"github.com/piwi3910/gonzbd/internal/notify"
	"github.com/piwi3910/gonzbd/internal/servers"
	"github.com/piwi3910/gonzbd/internal/stats"
	"github.com/piwi3910/gonzbd/internal/store"
)

// ringLines reads the support bundle's logs from the structured log ring
// (GONZBD-135); a process without the ring (tests) has no lines.
type ringLines struct{}

func (ringLines) Lines() []string {
	ring := currentLogRing()
	if ring == nil {
		return nil
	}
	es := ring.Tail(500)
	out := make([]string, len(es))
	for i, e := range es {
		out[i] = e.Line
	}
	return out
}

// mountDiagnostics registers the live verdict and the support bundle
// (GONZBD-134): GET /api/v1/diagnostics/verdict and /bundle.
func mountDiagnostics(srv *httpserver.Server, cfg config.Config, st *store.Store, t *telemetry, eng *engine.Engine, keys *apikeys.Repo, diag *diagnose.Runner, stages *stats.StageCounts) {
	repo := servers.NewRepo(st)
	svc := &diagnose.Service{
		Series:  t.sampler.Series,
		Summary: t.sampler.Latest,
		Engine:  eng.Stats,
		Stages:  func(ctx context.Context, days int) (any, error) { return stages.Totals(ctx, days) },
		Bundle: diagnose.BundleSources{
			Version: buildinfo.Version,
			Config:  cfg,
			Servers: func(ctx context.Context) ([]diagnose.BundleServer, error) {
				list, err := repo.List(ctx)
				out := make([]diagnose.BundleServer, 0, len(list))
				for _, s := range list {
					b := diagnose.BundleServer{
						ID: s.ID, Name: s.Name, Host: s.Host, Port: s.Port, TLS: s.TLS, MaxConns: s.MaxConns,
						PipelineDepth: s.PipelineDepth, Priority: s.Priority, Role: s.Role, Enabled: s.Enabled,
						RetentionDays: s.RetentionDays, Account: s.Account,
					}
					if len(s.Endpoints) > 1 {
						on := s.TuneEndpoints()
						b.EndpointMode, b.EndpointTuning = s.Mode(), &on
						for _, e := range s.Endpoints {
							b.Endpoints = append(b.Endpoints, diagnose.BundleEndpoint{ID: e.ID, Label: e.Label, Host: e.Host, Port: e.Port, TLS: e.TLS})
						}
					}
					out = append(out, b)
				}
				return out, err
			},
			Secrets: func(ctx context.Context) []string {
				secrets := []string{cfg.APIKey, cfg.NZBKey}
				for _, scope := range []apikeys.Scope{apikeys.ScopeMain, apikeys.ScopeNZB} {
					if k, err := keys.Get(ctx, scope); err == nil {
						secrets = append(secrets, k)
					}
				}
				if list, err := repo.List(ctx); err == nil {
					for _, s := range list {
						secrets = append(secrets, s.Username, s.Password)
					}
				}
				secrets = append(secrets, notify.NewRepo(st).SecretValues(ctx)...)
				secrets = append(secrets, integrations.NewRepo(st).SecretValues(ctx)...)
				secrets = append(secrets, databaseSecrets(ctx, st)...) // GONZBD-235
				return secrets
			},
			Benchmark:     func() any { return diag.Snapshot() },
			Logs:          ringLines{},
			SchemaVersion: st.SchemaVersion,
		},
	}
	svc.Routes(srv)
}
