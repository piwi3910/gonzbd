package stats

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/piwi3910/gonzo/internal/job"
)

var resetStatements = []string{
	`DELETE FROM stats_day_server`,
	`DELETE FROM stats_day_category`,
	`DELETE FROM stats_day_duration`,
	`DELETE FROM stats_day_failure`,
	`DELETE FROM stats_day_heat`,
	`DELETE FROM stats_day_protocol`,
	`DELETE FROM stats_hour_server`,
	`DELETE FROM stats_repair_save`,
	`DELETE FROM stats_debrid_cache`,
}

// Reset forgets the statistics: every rollup table is emptied and what was
// counted but not yet flushed is dropped. The next sample only takes a new
// baseline of the servers' counters, so nothing counted before the reset
// comes back. Jobs and their cost records are not touched, and the one-time
// backfill is not run again.
func (s *Service) Reset(ctx context.Context) error {
	s.fmu.Lock()
	defer s.fmu.Unlock()
	err := s.o.Store.Tx(ctx, func(tx *sql.Tx) error {
		for _, q := range resetStatements {
			if _, err := tx.ExecContext(ctx, q); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("stats: reset: %w", err)
	}
	s.mu.Lock()
	s.pend = newPending()
	s.prev = map[string]ServerInfo{}
	s.prevKind = map[job.Kind]int64{}
	s.prevUp = map[job.Kind]int64{}
	s.havePrev = false
	s.mu.Unlock()
	return nil
}
