package main

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/url"
	"time"

	"github.com/piwi3910/gonzo/internal/backup"
	"github.com/piwi3910/gonzo/internal/categories"
	"github.com/piwi3910/gonzo/internal/config"
	"github.com/piwi3910/gonzo/internal/diagnose"
	"github.com/piwi3910/gonzo/internal/engine"
	"github.com/piwi3910/gonzo/internal/httpdl"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/linespeed"
	"github.com/piwi3910/gonzo/internal/netdns"
	"github.com/piwi3910/gonzo/internal/nntp"
	"github.com/piwi3910/gonzo/internal/outbound"
	"github.com/piwi3910/gonzo/internal/remotedl"
	"github.com/piwi3910/gonzo/internal/servers"
	"github.com/piwi3910/gonzo/internal/settings"
	"github.com/piwi3910/gonzo/internal/storage"
	"github.com/piwi3910/gonzo/internal/syshealth"
)

// newSysHealth builds the system health checks and the speed tests
// (GONZBD-195) from the live settings.
func newSysHealth(ctx context.Context, cfg config.Config, folders *storage.Folders, mgr *servers.Manager, sets *settings.Store,
	cats *categories.Repo, dests *backup.Destinations, line *linespeed.Tracker, jobs *job.Repo, eng *engine.Engine, proxy *outbound.Proxy,
	limiters *accountLimiters, httpDL *httpdl.Downloader, remoteDL *remotedl.Downloader,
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
		// GONZBD-349: a test takes only the connections of the account that are free and gives them back.
		Slots: func(sv servers.Server, want int) (int, func()) {
			l := limiters.get(sv)
			if l == nil {
				return want, func() {}
			}
			return takeSlots(l, want)
		},
		HTTPProbe: func(ctx context.Context, raw string, maxBytes int64, limit time.Duration) (syshealth.ProbeFigure, error) {
			return probeHTTP(ctx, httpDL, proxy, raw, maxBytes, limit)
		},
		RemoteProbe: func(ctx context.Context, id string, maxBytes int64, limit time.Duration) (syshealth.ProbeFigure, error) {
			return probeRemote(ctx, remoteDL, id, maxBytes, limit)
		},
		Client: func() *http.Client { return client },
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
		UnverifiedTLS: func(ctx context.Context) []string { return storedUnverifiedTLS(ctx, sets) }, // GONZBD-345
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

// takeSlots takes up to want connection slots of an account without waiting, and returns how many it got
// and the function that gives them back.
func takeSlots(l *nntp.AccountLimiter, want int) (int, func()) {
	got := 0
	for got < want && l.TryTake() {
		got++
	}
	return got, func() {
		for range got {
			l.Give()
		}
	}
}

// probeHTTP is the http speed test (GONZBD-349): the downloader's own client, address policy, credentials
// and per-host limit.
func probeHTTP(ctx context.Context, d *httpdl.Downloader, proxy *outbound.Proxy, raw string, maxBytes int64, limit time.Duration) (syshealth.ProbeFigure, error) {
	res, err := d.Probe(ctx, raw, maxBytes, limit)
	fig := syshealth.ProbeFigure{Target: res.URL, Bytes: res.Bytes, FirstByteMs: res.FirstByteMs, Seconds: res.Seconds, Capped: res.Capped}
	if u := proxy.URL(); u != nil {
		fig.Proxy = (&url.URL{Scheme: u.Scheme, Host: u.Host}).String()
	}
	var se *httpdl.StatusError
	switch {
	case errors.Is(err, httpdl.ErrBusy):
		err = syshealth.ErrSlotsBusy
	case errors.Is(err, httpdl.ErrAddress):
		err = syshealth.ErrBadAddress
	case errors.As(err, &se):
		err = &syshealth.StatusError{Status: se.Status}
	}
	return fig, err
}

// probeRemote is the remote speed test (GONZBD-349): one transfer of the source's own limit.
func probeRemote(ctx context.Context, d *remotedl.Downloader, id string, maxBytes int64, limit time.Duration) (syshealth.ProbeFigure, error) {
	res, err := d.Probe(ctx, id, maxBytes, limit)
	fig := syshealth.ProbeFigure{Target: res.Source, Bytes: res.Bytes, FirstByteMs: res.FirstByteMs, Seconds: res.Seconds, Capped: res.Capped}
	switch {
	case errors.Is(err, remotedl.ErrNoSource):
		err = syshealth.ErrNoSuchTarget
	case errors.Is(err, remotedl.ErrBusy):
		err = syshealth.ErrSlotsBusy
	case errors.Is(err, remotedl.ErrNoFile):
		err = syshealth.ErrNoFile
	}
	return fig, err
}
