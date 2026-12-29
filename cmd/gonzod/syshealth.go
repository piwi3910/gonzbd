package main

import (
	"context"
	"net"
	"net/http"
	"net/url"
	"time"

	"github.com/piwi3910/gonzo/internal/backup"
	"github.com/piwi3910/gonzo/internal/categories"
	"github.com/piwi3910/gonzo/internal/config"
	"github.com/piwi3910/gonzo/internal/diagnose"
	"github.com/piwi3910/gonzo/internal/engine"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/linespeed"
	"github.com/piwi3910/gonzo/internal/netdns"
	"github.com/piwi3910/gonzo/internal/outbound"
	"github.com/piwi3910/gonzo/internal/servers"
	"github.com/piwi3910/gonzo/internal/settings"
	"github.com/piwi3910/gonzo/internal/storage"
	"github.com/piwi3910/gonzo/internal/syshealth"
)

// newSysHealth builds the system health checks and the speed tests
// (GONZBD-195) from the live settings.
func newSysHealth(ctx context.Context, cfg config.Config, folders *storage.Folders, mgr *servers.Manager, sets *settings.Store,
	cats *categories.Repo, dests *backup.Destinations, line *linespeed.Tracker, jobs *job.Repo, eng *engine.Engine, proxy *outbound.Proxy,
) (*syshealth.Service, *syshealth.Tests) {
	dirs := func() []syshealth.Dir {
		return []syshealth.Dir{
			{Role: "incomplete", Path: folders.Incomplete()},
			{Role: "complete", Path: folders.Complete()},
			{Role: "temp", Path: cfg.TempDir},
		}
	}
	testURL := func(ctx context.Context) string {
		v, err := sets.String(ctx, settings.KeySpeedTestURL, syshealth.DefaultNetworkURL)
		if err != nil {
			return syshealth.DefaultNetworkURL
		}
		return v
	}
	// One client for both uses: through the outbound proxy, like webhooks and
	// NZB URL fetches.
	client := &http.Client{
		Transport: &http.Transport{
			Proxy:                 proxy.Func(nil),
			DialContext:           netdns.Dial(&net.Dialer{Timeout: 30 * time.Second, KeepAlive: 30 * time.Second}),
			TLSHandshakeTimeout:   10 * time.Second,
			ResponseHeaderTimeout: 15 * time.Second,
			DisableCompression:    true, // the figure counts the bytes of the file, not of a compressed copy
		},
	}
	tests := syshealth.NewTests(syshealth.TestDeps{
		Server:     mgr.Get,
		Articles:   diagnose.JobArticles(jobs),
		Dirs:       dirs,
		NetworkURL: testURL,
		Client:     func() *http.Client { return client },
		ProxyLabel: func() string {
			u := proxy.URL()
			if u == nil {
				return ""
			}
			return (&url.URL{Scheme: u.Scheme, Host: u.Host}).String()
		},
		Pause: func(context.Context) (func(), error) {
			if eng.DownloadsPaused() {
				return nil, nil // paused already: leave it so
			}
			eng.PauseDownloads(true)
			return func() { eng.PauseDownloads(false) }, nil
		},
		Context: ctx,
	})
	clock := syshealth.ClockSources{
		Servers: mgr.List,
		URL:     testURL,
		Client:  func() *http.Client { return client },
	}
	health := syshealth.New(syshealth.Deps{
		Servers: mgr.List,
		Dirs:    dirs,
		Destinations: func(ctx context.Context) ([]syshealth.Destination, error) {
			list, err := dests.List(ctx)
			if err != nil {
				return nil, err
			}
			out := make([]syshealth.Destination, 0, len(list))
			for _, d := range list {
				out = append(out, syshealth.Destination{Name: d.Name, Enabled: d.Enabled, SkipVerify: d.Config.SkipVerify})
			}
			return out, nil
		},
		HardLinks: func(ctx context.Context) bool {
			if p, err := sets.PostProcess(ctx, false); err == nil && p.HardLink {
				return true
			}
			list, err := cats.List(ctx)
			if err != nil {
				return false
			}
			for _, c := range list {
				if c.HardLink != nil && *c.HardLink {
					return true
				}
			}
			return false
		},
		LineSpeed: line.BytesPerSec,
		PerConn:   tests.PerConn,
		Clock:     clock.Compare,
	})
	health.Start(ctx)
	return health, tests
}
