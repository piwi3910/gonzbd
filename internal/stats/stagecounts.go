package stats

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"sort"
	"sync"
	"time"

	"github.com/piwi3910/gonzbd/internal/store"
)

// Stage counts (GONZBD-159): how often each post-processing stage ran, how
// often it failed, how long it took and how many publishes had to copy across
// filesystems, per local day for the last StageDays days. Counts are held in
// memory and written every flush interval and at shutdown, so a crash loses
// at most the current interval. Nothing is written per article.
const (
	// StageDays is the window Diagnostics shows.
	StageDays = 30
	// stageKeepDays is how long rows are kept: the window plus a margin, so a
	// change of time zone or a late flush never cuts the window short.
	stageKeepDays = 35
	// FinalizeStage is the stage a cross-device copy is counted on.
	FinalizeStage = "finalize"
	// maxStages bounds the distinct stage names held in memory and on disk.
	maxStages = 16
)

// StageTotal is one stage over the window.
type StageTotal struct {
	Stage string `json:"stage"`
	Runs  int64  `json:"runs"`
	// Failed is the runs that ended in an error.
	Failed      int64   `json:"failed"`
	MeanSeconds float64 `json:"mean_seconds"`
	// CrossDevice is the publishes that copied across filesystems.
	CrossDevice int64 `json:"cross_device_copies"`
}

type stageKey struct{ day, stage string }

type stageAcc struct{ runs, failed, ms, cross int64 }

// StageCounts records and answers the stage counts.
type StageCounts struct {
	st     *store.Store
	now    func() time.Time
	every  time.Duration
	logger *slog.Logger

	mu   sync.Mutex
	pend map[stageKey]*stageAcc
}

// NewStageCounts returns a StageCounts that flushes into st. now defaults to
// time.Now.
func NewStageCounts(st *store.Store, now func() time.Time, logger *slog.Logger) *StageCounts {
	if now == nil {
		now = time.Now
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &StageCounts{st: st, now: now, every: 15 * time.Second, logger: logger, pend: map[stageKey]*stageAcc{}}
}

func (c *StageCounts) acc(stage string) *stageAcc {
	k := stageKey{c.now().Format(DayFmt), stage}
	a := c.pend[k]
	if a == nil {
		if len(c.pend) >= 4*maxStages {
			k.stage = "other"
			if a = c.pend[k]; a != nil {
				return a
			}
		}
		a = &stageAcc{}
		c.pend[k] = a
	}
	return a
}

// Stage records one finished stage attempt; it is postproc.Options.OnStage's
// signature without the job. It does no I/O.
func (c *StageCounts) Stage(stage string, took time.Duration, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	a := c.acc(stage)
	a.runs++
	a.ms += took.Milliseconds()
	if err != nil {
		a.failed++
	}
}

// CrossDevice records one publish that copied across filesystems. It does no
// I/O.
func (c *StageCounts) CrossDevice() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.acc(FinalizeStage).cross++
}

// Flush writes the counts held so far; on failure they are kept.
func (c *StageCounts) Flush(ctx context.Context) error {
	c.mu.Lock()
	p := c.pend
	c.pend = map[stageKey]*stageAcc{}
	c.mu.Unlock()
	if len(p) == 0 {
		return nil
	}
	err := c.st.Tx(ctx, func(tx *sql.Tx) error {
		for k, a := range p {
			if _, err := tx.ExecContext(ctx, `INSERT INTO stats_day_stage (day, stage, runs, failed, total_ms, cross_device)
				VALUES (?, ?, ?, ?, ?, ?)
				ON CONFLICT (day, stage) DO UPDATE SET
					runs = runs + excluded.runs, failed = failed + excluded.failed,
					total_ms = total_ms + excluded.total_ms, cross_device = cross_device + excluded.cross_device`,
				k.day, k.stage, a.runs, a.failed, a.ms, a.cross); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		c.mu.Lock()
		for k, a := range p {
			b := c.pend[k]
			if b == nil {
				c.pend[k] = a
				continue
			}
			b.runs, b.failed, b.ms, b.cross = b.runs+a.runs, b.failed+a.failed, b.ms+a.ms, b.cross+a.cross
		}
		c.mu.Unlock()
		return fmt.Errorf("stats: stage counts flush: %w", err)
	}
	return nil
}

// Prune deletes rows older than the kept window.
func (c *StageCounts) Prune(ctx context.Context) error {
	cutoff := c.now().AddDate(0, 0, -stageKeepDays).Format(DayFmt)
	return c.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `DELETE FROM stats_day_stage WHERE day < ?`, cutoff)
		return err
	})
}

// Run flushes every interval and once more when ctx ends, and prunes once a
// day.
func (c *StageCounts) Run(ctx context.Context) error {
	if err := c.Prune(ctx); err != nil {
		c.logger.Warn("stage counts: prune failed", "err", err)
	}
	pruned := c.now().Format(DayFmt)
	t := time.NewTicker(c.every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			fctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
			defer cancel()
			if err := c.Flush(fctx); err != nil {
				c.logger.Warn("stage counts: final flush failed", "err", err)
			}
			return nil
		case <-t.C:
			if err := c.Flush(ctx); err != nil && ctx.Err() == nil {
				c.logger.Warn("stage counts: flush failed", "err", err)
			}
			if d := c.now().Format(DayFmt); d != pruned {
				pruned = d
				if err := c.Prune(ctx); err != nil && ctx.Err() == nil {
					c.logger.Warn("stage counts: prune failed", "err", err)
				}
			}
		}
	}
}

// Totals returns the stages over the last days days (today included): what is
// stored plus what is still held in memory, so a stage that just ran shows.
// Stages come in the order of a job: verify, repair, extract, finalize, then
// any others by name.
func (c *StageCounts) Totals(ctx context.Context, days int) ([]StageTotal, error) {
	days = min(max(days, 1), stageKeepDays)
	from := c.now().AddDate(0, 0, -(days - 1)).Format(DayFmt)
	rows, err := c.st.Read().QueryContext(ctx,
		`SELECT stage, SUM(runs), SUM(failed), SUM(total_ms), SUM(cross_device) FROM stats_day_stage WHERE day >= ? GROUP BY stage`, from)
	if err != nil {
		return nil, fmt.Errorf("stats: stage counts: %w", err)
	}
	defer func() { _ = rows.Close() }()
	acc := map[string]*stageAcc{}
	for rows.Next() {
		var s string
		var a stageAcc
		if err := rows.Scan(&s, &a.runs, &a.failed, &a.ms, &a.cross); err != nil {
			return nil, err
		}
		acc[s] = &a
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	c.mu.Lock()
	for k, p := range c.pend {
		if k.day < from {
			continue
		}
		a := acc[k.stage]
		if a == nil {
			a = &stageAcc{}
			acc[k.stage] = a
		}
		a.runs, a.failed, a.ms, a.cross = a.runs+p.runs, a.failed+p.failed, a.ms+p.ms, a.cross+p.cross
	}
	c.mu.Unlock()
	out := make([]StageTotal, 0, len(acc))
	for s, a := range acc {
		t := StageTotal{Stage: s, Runs: a.runs, Failed: a.failed, CrossDevice: a.cross}
		if a.runs > 0 {
			t.MeanSeconds = float64(a.ms) / 1000 / float64(a.runs)
		}
		out = append(out, t)
	}
	order := map[string]int{"verify": 0, "repair": 1, "extract": 2, FinalizeStage: 3}
	rank := func(s string) int {
		if r, ok := order[s]; ok {
			return r
		}
		return 4
	}
	sort.Slice(out, func(i, j int) bool {
		if ri, rj := rank(out[i].Stage), rank(out[j].Stage); ri != rj {
			return ri < rj
		}
		return out[i].Stage < out[j].Stage
	})
	return out, nil
}
