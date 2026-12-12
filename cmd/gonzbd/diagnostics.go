package main

import (
	"context"

	"github.com/piwi3910/gonzbd/internal/apikeys"
	"github.com/piwi3910/gonzbd/internal/buildinfo"
	"github.com/piwi3910/gonzbd/internal/config"
	"github.com/piwi3910/gonzbd/internal/diagnose"
	"github.com/piwi3910/gonzbd/internal/engine"
	"github.com/piwi3910/gonzbd/internal/httpserver"
	"github.com/piwi3910/gonzbd/internal/servers"
	"github.com/piwi3910/gonzbd/internal/store"
)

// logTail holds the last log lines for the support bundle (GONZBD-134). serve
// puts it behind the redacting log handler; a process that never does (tests)
// leaves it empty.
// TODO(GONZBD-135): read the bundle's logs from the structured log ring
// instead and drop this tail.
var logTail = diagnose.NewTail(0)

// mountDiagnostics registers the live verdict and the support bundle
// (GONZBD-134): GET /api/v1/diagnostics/verdict and /bundle.
func mountDiagnostics(srv *httpserver.Server, cfg config.Config, st *store.Store, t *telemetry, eng *engine.Engine, keys *apikeys.Repo, diag *diagnose.Runner) {
	repo := servers.NewRepo(st)
	svc := &diagnose.Service{
		Series:  t.sampler.Series,
		Summary: t.sampler.Latest,
		Engine:  eng.Stats,
		Bundle: diagnose.BundleSources{
			Version: buildinfo.Version,
			Config:  cfg,
			Servers: func(ctx context.Context) ([]diagnose.BundleServer, error) {
				list, err := repo.List(ctx)
				out := make([]diagnose.BundleServer, 0, len(list))
				for _, s := range list {
					out = append(out, diagnose.BundleServer{
						ID: s.ID, Name: s.Name, Host: s.Host, Port: s.Port, TLS: s.TLS, MaxConns: s.MaxConns,
						PipelineDepth: s.PipelineDepth, Priority: s.Priority, Role: s.Role, Enabled: s.Enabled,
						RetentionDays: s.RetentionDays, Account: s.Account,
					})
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
				return secrets
			},
			Benchmark:     func() any { return diag.Snapshot() },
			Logs:          logTail,
			SchemaVersion: st.SchemaVersion,
		},
	}
	svc.Routes(srv)
}
