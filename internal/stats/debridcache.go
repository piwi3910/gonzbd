package stats

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// Cache states of a debrid cache check, as debrid.CacheState writes them.
const (
	CacheCached    = "cached"
	CacheNotCached = "not_cached"
	CacheUnknown   = "unknown"
)

// RecordDebridCache records the answer of one cache check made for a torrent or magnet that was meant
// for the debrid account accountID (GONZBD-325). It is written at once: a check happens when a torrent is
// added, so the rate is low and bounded. A state that is not one of the three is ignored.
func (s *Service) RecordDebridCache(ctx context.Context, accountID, state string) error {
	switch state {
	case CacheCached, CacheNotCached, CacheUnknown:
	default:
		return nil
	}
	now := s.o.Now()
	err := s.o.Store.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO stats_debrid_cache(at, day, account_id, state) VALUES (?, ?, ?, ?)`,
			now.UTC().Format(time.RFC3339Nano), s.day(now), accountID, state)
		return err
	})
	if err != nil {
		return fmt.Errorf("stats: record debrid cache: %w", err)
	}
	return nil
}

// DebridCache is how often the debrid services had the torrents that were sent to them.
type DebridCache struct {
	// Checks is the cache checks that got an answer (cached or not cached): the rate's denominator.
	// Unknown ones, where the service has no check or it failed, are not in it.
	Checks int64 `json:"cache_checks"`
	// Hits is how many of them were cached.
	Hits int64 `json:"cache_hits"`
	// Unknown is the checks that got no answer.
	Unknown int64 `json:"cache_unknown"`
	// Rate is Hits / Checks; null when no check was answered, so an empty range is not 0 percent.
	Rate *float64 `json:"cache_rate"`
}

// DebridCache returns the cache checks over the range.
func (s *Service) DebridCache(ctx context.Context, r Range) (DebridCache, error) {
	var out DebridCache
	if _, _, err := r.check(); err != nil {
		return out, err
	}
	err := s.o.Store.Read().QueryRowContext(ctx, `SELECT
		COALESCE(SUM(state = 'cached'), 0), COALESCE(SUM(state = 'not_cached'), 0), COALESCE(SUM(state = 'unknown'), 0)
		FROM stats_debrid_cache WHERE day BETWEEN ? AND ?`, r.From, r.To).Scan(&out.Hits, &out.Checks, &out.Unknown)
	if err != nil {
		return out, fmt.Errorf("stats: debrid cache: %w", err)
	}
	out.Checks += out.Hits
	if out.Checks > 0 {
		v := float64(out.Hits) / float64(out.Checks)
		out.Rate = &v
	}
	return out, nil
}
