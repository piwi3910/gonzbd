// Package stats keeps the long-term statistics of the Statistics screen
// (GONZBD-133): daily rollups in SQLite, written incrementally by the main
// process and kept for 13 months.
//
// Nothing is written per article. Job outcomes are counted when a job reaches
// a terminal state, per-server bytes and article results are deltas of the
// servers' cumulative counters taken every few seconds, and speed samples are
// accumulated as sums and counts per day and hour (the heatmap's mean is
// sum / count, so no raw sample is kept). Counts are held in memory and
// written every flush interval and at shutdown: a crash loses at most the
// current partial interval.
package stats

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/store"
)

// Retention is how many months of rollups are kept.
const RetentionMonths = 13

const (
	defaultFlush  = 30 * time.Second
	defaultSample = 5 * time.Second
	// seenCap bounds the memory of the per-job duplicate guard.
	seenCap = 8192
	// DayFmt is the layout of a rollup day.
	DayFmt = time.DateOnly
)

// Cost is a server's price: Amount per block (a full quota) or
// per month.
type Cost struct {
	Amount   float64
	Currency string
	Per      string // "block" or "month"
}

// ServerInfo is one server as the statistics see it: its cumulative counters
// since Gonzo started counting, and its quota. Cost is nil until the server
// has a price.
type ServerInfo struct {
	ID, Name string
	Fallback bool
	Bytes    int64
	OK       int64
	Missing  int64
	// Failed counts the articles the server failed to deliver for a reason
	// other than not having them (GONZBD-243).
	Failed     int64
	QuotaBytes int64
	QuotaUsed  int64
	// MaxConns is the connections configured for the server and
	// AccountMaxConns the allowance of the account it shares (0 = none).
	MaxConns, AccountMaxConns int
	NextReset                 time.Time
	Cost                      *Cost
}

// Options configure a Service.
type Options struct {
	Store *store.Store
	// Servers reports every server's cumulative counters; nil disables the
	// per-server rollups.
	Servers func() []ServerInfo
	// Speed reports the current decoded download speed in bytes per second; a
	// value of zero or less means nothing is downloading and takes no sample.
	Speed func() float64
	// Protocols reports the cumulative bytes each downloader other than Usenet has moved, by the kind
	// of its jobs (GONZBD-223); nil when there is none. The Usenet bytes are the servers' (Servers),
	// counted under nzb. Like the servers' counters, a value that goes down is a counter that was reset.
	Protocols func() map[job.Kind]int64
	// Uploads reports the cumulative bytes each downloader has uploaded, by the kind of its jobs
	// (GONZBD-323); nil when there is none. Read like Protocols: a value that goes down is a counter
	// that was reset.
	Uploads func() map[job.Kind]int64
	// Now is the clock (default time.Now). Rollup days are dates in its
	// location.
	Now           func() time.Time
	FlushInterval time.Duration
	SampleEvery   time.Duration
	Logger        *slog.Logger
}

// Service records and answers the statistics.
type Service struct {
	o Options

	fmu sync.Mutex // serialises Flush and Reset, so a flush cannot write back what a reset cleared

	mu       sync.Mutex
	pend     pending
	seen     map[string]job.State // last state observed per job, for the duplicate guard
	prev     map[string]ServerInfo
	prevKind map[job.Kind]int64 // the last reading of Options.Protocols
	prevUp   map[job.Kind]int64 // the last reading of Options.Uploads
	havePrev bool
	prevAt   time.Time // when the last Sample was taken
	pruned   string    // day of the last prune
}

// New returns a Service.
func New(o Options) *Service {
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.Logger == nil {
		o.Logger = slog.Default()
	}
	if o.FlushInterval <= 0 {
		o.FlushInterval = defaultFlush
	}
	if o.SampleEvery <= 0 {
		o.SampleEvery = defaultSample
	}
	return &Service{o: o, pend: newPending(), seen: map[string]job.State{}, prev: map[string]ServerInfo{}, prevKind: map[job.Kind]int64{}, prevUp: map[job.Kind]int64{}}
}

func (s *Service) day(t time.Time) string { return t.In(s.o.Now().Location()).Format(DayFmt) }

// Run samples and flushes until ctx is done, then flushes what is left.
func (s *Service) Run(ctx context.Context) error {
	if err := s.Prune(ctx); err != nil {
		s.o.Logger.Warn("stats: prune failed", "err", err)
	}
	sample := time.NewTicker(s.o.SampleEvery)
	defer sample.Stop()
	flush := time.NewTicker(s.o.FlushInterval)
	defer flush.Stop()
	for {
		select {
		case <-ctx.Done():
			fctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
			defer cancel()
			s.Sample()
			if err := s.Flush(fctx); err != nil {
				s.o.Logger.Warn("stats: final flush failed", "err", err)
			}
			return nil
		case <-sample.C:
			s.Sample()
		case <-flush.C:
			if err := s.Flush(ctx); err != nil && ctx.Err() == nil {
				s.o.Logger.Warn("stats: flush failed", "err", err)
			}
			if d := s.day(s.o.Now()); d != s.pruneDay() {
				if err := s.Prune(ctx); err != nil && ctx.Err() == nil {
					s.o.Logger.Warn("stats: prune failed", "err", err)
				}
			}
		}
	}
}

func (s *Service) pruneDay() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.pruned
}

// Observe is job.Repo.OnChange: it counts a job that reached completed,
// failed or cancelled. It does no I/O.
func (s *Service) Observe(j job.Job) {
	s.mu.Lock()
	defer s.mu.Unlock()
	prev := s.seen[j.ID]
	if len(s.seen) >= seenCap {
		clear(s.seen)
	}
	s.seen[j.ID] = j.State
	if prev == j.State {
		return
	}
	if j.MarkedCompleted {
		return // marked by hand: the job did not finish downloading
	}
	var out outcome
	switch j.State {
	case job.Completed:
		out = outOK
	case job.Failed:
		out = outFailed
	case job.Cancelled:
		out = outCancelled
	default:
		return
	}
	s.pend.job(s.day(j.UpdatedAt), j, out)
}

// Sample takes one reading of the speed and the servers' counters. It does no
// I/O.
func (s *Service) Sample() {
	now := s.o.Now()
	day := s.day(now)
	var bps float64
	if s.o.Speed != nil {
		bps = s.o.Speed()
	}
	var infos []ServerInfo
	if s.o.Servers != nil {
		infos = s.o.Servers()
	}
	var kinds map[job.Kind]int64
	if s.o.Protocols != nil {
		kinds = s.o.Protocols()
	}
	var ups map[job.Kind]int64
	if s.o.Uploads != nil {
		ups = s.o.Uploads()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if bps > 0 {
		s.pend.speed(day, now.Hour(), bps)
	}
	elapsed := time.Duration(0)
	if s.havePrev && !s.prevAt.IsZero() {
		elapsed = min(max(now.Sub(s.prevAt), 0), 4*s.o.SampleEvery)
	}
	s.prevAt = now
	var usenet int64
	for _, in := range infos {
		p, known := s.prev[in.ID]
		s.prev[in.ID] = in
		if !s.havePrev {
			continue // the first reading is only the baseline
		}
		if !known {
			p = ServerInfo{} // a server added since: all of its counters are new
		}
		usenet += delta(in.Bytes, p.Bytes)
		s.pend.server(day, in, delta(in.Bytes, p.Bytes), delta(in.OK, p.OK), delta(in.Missing, p.Missing))
		s.pend.hour(HourKey(now), in.ID, delta(in.Bytes, p.Bytes), elapsed, delta(in.OK, p.OK), delta(in.Missing, p.Missing), delta(in.Failed, p.Failed))
	}
	if s.havePrev {
		s.pend.transferred(day, job.KindNZB, usenet)
	}
	for kind, cur := range kinds {
		prev, known := s.prevKind[kind]
		s.prevKind[kind] = cur
		if s.havePrev {
			if !known {
				prev = 0 // a downloader added since: all of its counter is new
			}
			s.pend.transferred(day, kind, delta(cur, prev))
		}
	}
	for kind, cur := range ups {
		prev, known := s.prevUp[kind]
		s.prevUp[kind] = cur
		if s.havePrev {
			if !known {
				prev = 0
			}
			s.pend.uploaded(day, kind, delta(cur, prev))
		}
	}
	s.havePrev = true
}

// ObserveSeedEnd is job.Repo.OnSeedEnd: it counts the ratio of a seed that ended on the day it
// ended. It does no I/O.
func (s *Service) ObserveSeedEnd(e job.SeedEnd) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pend.seedEnded(s.day(e.At), e.Ratio)
	s.pend.seedTime(s.day(e.At), e.Seconds, e.Reason == job.SeedReasonRatio || e.Reason == job.SeedReasonTime)
}

// delta is the growth of a cumulative counter; a counter that went down was
// reset, so everything it holds is new.
func delta(cur, prev int64) int64 {
	if cur < prev {
		return cur
	}
	return cur - prev
}

// Flush writes everything counted so far. On failure the counts are kept for
// the next flush.
func (s *Service) Flush(ctx context.Context) error {
	s.fmu.Lock()
	defer s.fmu.Unlock()
	s.mu.Lock()
	p := s.pend
	s.pend = newPending()
	s.mu.Unlock()
	if p.empty() {
		return nil
	}
	repaired, recovered := s.repairedJobs(ctx, p), s.recoveredJobs(ctx, p)
	err := s.o.Store.Tx(ctx, func(tx *sql.Tx) error { return p.write(ctx, tx, repaired, recovered) })
	if err != nil {
		s.mu.Lock()
		p.merge(s.pend)
		s.pend = p
		s.mu.Unlock()
		return fmt.Errorf("stats: flush: %w", err)
	}
	return nil
}

// Prune deletes rollups older than RetentionMonths.
func (s *Service) Prune(ctx context.Context) error {
	cutoff := s.o.Now().AddDate(0, -RetentionMonths, 0).Format(DayFmt)
	err := s.o.Store.Tx(ctx, func(tx *sql.Tx) error {
		for _, q := range pruneStatements {
			if _, err := tx.ExecContext(ctx, q, cutoff); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("stats: prune: %w", err)
	}
	s.mu.Lock()
	s.pruned = s.day(s.o.Now())
	s.mu.Unlock()
	return s.pruneHours(ctx)
}

var pruneStatements = []string{
	`DELETE FROM stats_day_server WHERE day < ?`,
	`DELETE FROM stats_day_category WHERE day < ?`,
	`DELETE FROM stats_day_duration WHERE day < ?`,
	`DELETE FROM stats_day_failure WHERE day < ?`,
	`DELETE FROM stats_day_heat WHERE day < ?`,
	`DELETE FROM stats_day_protocol WHERE day < ?`,
	`DELETE FROM stats_repair_save WHERE day < ?`,
	`DELETE FROM stats_debrid_cache WHERE day < ?`,
}

// HourRetention is how long the per-server hourly rows are kept: enough for the
// four weeks the provider hours look at, and a margin (GONZBD-243).
const HourRetention = 8 * 7 * 24 * time.Hour

func (s *Service) pruneHours(ctx context.Context) error {
	cutoff := HourKey(s.o.Now().Add(-HourRetention))
	err := s.o.Store.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `DELETE FROM stats_hour_server WHERE hour_start < ?`, cutoff)
		return err
	})
	if err != nil {
		return fmt.Errorf("stats: prune hours: %w", err)
	}
	return nil
}

// rollupTables are the tables Prune covers (used by tests).
var rollupTables = []string{"stats_day_server", "stats_day_category", "stats_day_duration", "stats_day_failure", "stats_day_heat", "stats_day_protocol"}
