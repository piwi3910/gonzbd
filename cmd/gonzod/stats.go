package main

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/servers"
	"github.com/piwi3910/gonzo/internal/stats"
	"github.com/piwi3910/gonzo/internal/store"
)

// newStats builds the statistics service (GONZBD-133): it backfills the
// rollups from existing history on the first start, then counts every job
// that finishes and samples the servers' counters and the download speed.
// Run it with Service.Run.
func newStats(ctx context.Context, st *store.Store, jobs *job.Repo, mgr *servers.Manager, tele *telemetry, protocols, uploads func() map[job.Kind]int64, logger *slog.Logger) (*stats.Service, error) {
	svc := stats.New(stats.Options{
		Store: st, Logger: logger,
		Servers:   func() []stats.ServerInfo { return statsServers(mgr) },
		Speed:     func() float64 { return tele.sampler.Latest().DecodedBytesPerSec },
		Protocols: protocols,
		Uploads:   uploads,
	})
	// Backfill first: the observer below must not see a job twice.
	if err := svc.Backfill(ctx); err != nil {
		return nil, fmt.Errorf("statistics backfill: %w", err)
	}
	jobs.OnChange(svc.Observe)
	jobs.OnSeedEnd(svc.ObserveSeedEnd)
	return svc, nil
}

// statsServers reports the servers' cumulative counters, quotas and prices.
func statsServers(mgr *servers.Manager) []stats.ServerInfo {
	snaps := mgr.Snapshots()
	out := make([]stats.ServerInfo, 0, len(snaps))
	for _, s := range snaps {
		in := stats.ServerInfo{ID: s.ID, Name: s.Name, Fallback: s.Fallback, Bytes: s.Bytes, OK: s.ArticlesOK, Missing: s.ArticlesMiss, Failed: s.ArticlesFailed, MaxConns: s.MaxConns, AccountMaxConns: s.AccountMaxConns}
		if c := s.Cost; c != nil {
			in.Cost = &stats.Cost{Amount: c.Amount, Currency: c.Currency, Per: c.Per}
		}
		if q, ok := mgr.Stats(s.ID); ok {
			in.QuotaBytes, in.QuotaUsed, in.NextReset = q.QuotaBytes, q.QuotaUsed, q.NextReset
		}
		out = append(out, in)
	}
	return out
}
