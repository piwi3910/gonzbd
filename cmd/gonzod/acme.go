package main

import (
	"context"
	"log/slog"
	"net/http"
	"net/url"
	"time"

	"github.com/piwi3910/gonzo/internal/acmetls"
	"github.com/piwi3910/gonzo/internal/activity"
	"github.com/piwi3910/gonzo/internal/httpserver"
	"github.com/piwi3910/gonzo/internal/settings"
)

// newACME builds the HTTPS certificate service (GONZBD-350) and applies the stored setting. With the
// setting off, which is the default, it starts nothing: no listener and no contact with a certificate
// authority. The keys and the certificate live under the state directory only. proxy is the outbound
// proxy the connection to the authority follows.
func newACME(ctx context.Context, stateDir string, sets *settings.Store, srv *httpserver.Server, act *activity.Service,
	proxy func(*http.Request) (*url.URL, error), logger *slog.Logger) *acmetls.Service {
	solver := acmetls.NewHTTP01()
	hc := &http.Client{Timeout: 30 * time.Second, Transport: &http.Transport{Proxy: proxy}}
	mgr := acmetls.NewManager(acmetls.Options{
		Store: acmetls.NewStore(stateDir), Solver: solver, Logger: logger, Report: acmeReporter(act), HTTPClient: hc,
		DNS: func(c acmetls.Config) (acmetls.Solver, error) {
			return acmetls.NewDNSSolver(c, acmetls.DNSPropagation, hc)
		},
	})
	svc := &acmetls.Service{Manager: mgr, HTTP01: solver, Serve: srv.ServeTLS, Logger: logger, Context: ctx, Mount: srv.SetACMEChallenge}
	raw, _, err := sets.Get(ctx, settings.KeyACME)
	cfg, perr := acmetls.Unmarshal(raw)
	if err != nil || perr != nil {
		logger.Warn("ignoring the stored HTTPS certificate setting", "err", err, "parse", perr)
		cfg = acmetls.Config{}.Normalize()
	}
	if secret, _, err := sets.Get(ctx, settings.KeyACMEDNSSecret); err == nil {
		cfg.DNSSecret = secret
	}
	svc.Apply(cfg.Normalize()) // while on, the main listener answers the challenge too: mapping port 80 to it is enough
	return svc
}

// acmeReporter records one activity entry per finished attempt, as a code with parameters; the live
// stream announces it to the web app and the notification channels see it like any other entry.
func acmeReporter(act *activity.Service) func(acmetls.Event) {
	return func(e acmetls.Event) {
		if act == nil {
			return
		}
		ev := activity.Event{Type: e.Code, Source: activity.SourceSettings, Level: activity.LevelSuccess, Params: e.Params}
		switch e.Code {
		case acmetls.EventIssued:
			ev.Title = "HTTPS certificate issued"
		case acmetls.EventRenewed:
			ev.Title = "HTTPS certificate renewed"
		case acmetls.EventIssueFailed:
			ev.Title = "HTTPS certificate request failed"
		case acmetls.EventRenewFailed:
			ev.Title = "HTTPS certificate renewal failed"
		}
		if e.Failed {
			ev.Level = activity.LevelError
		}
		act.Emit(ev)
	}
}
