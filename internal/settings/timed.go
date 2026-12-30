package settings

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"time"
)

// Sources of the bandwidth limit.
const (
	LimitManual = "manual" // set through the API, the UI or the SABnzbd API
	LimitRule   = "rule"   // set by a schedule rule
)

// setTx writes the sets and deletes the keys in one transaction.
func (st *Store) setTx(ctx context.Context, sets map[string]string, deletes ...string) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	err := st.s.Tx(ctx, func(tx *sql.Tx) error {
		for k, v := range sets {
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO settings(key, value, updated_at) VALUES (?, ?, ?)
				 ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
				k, v, now); err != nil {
				return err
			}
		}
		for _, k := range deletes {
			if _, err := tx.ExecContext(ctx, `DELETE FROM settings WHERE key = ?`, k); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("settings: write: %w", err)
	}
	return nil
}

func (st *Store) getTime(ctx context.Context, key string) (time.Time, bool, error) {
	v, ok, err := st.Get(ctx, key)
	if err != nil || !ok {
		return time.Time{}, false, err
	}
	t, err := time.Parse(time.RFC3339Nano, v)
	if err != nil {
		return time.Time{}, false, fmt.Errorf("settings: bad %s %q: %w", key, v, err)
	}
	return t, true, nil
}

// SetPausedUntil pauses downloads until t (one transaction); the pause ends
// by itself at t, which the timed-status loop carries out.
func (st *Store) SetPausedUntil(ctx context.Context, t time.Time) error {
	return st.setTx(ctx, map[string]string{
		KeyDownloadsPaused: "true", KeyPauseUntil: t.UTC().Format(time.RFC3339Nano),
	})
}

// PausedUntil returns the end of a timed pause; ok is false when none runs.
func (st *Store) PausedUntil(ctx context.Context) (time.Time, bool, error) {
	return st.getTime(ctx, KeyPauseUntil)
}

// SetLimitUntil limits the bandwidth to n bytes per second until t, and
// remembers the limit in force before so that the end of the timed limit
// restores it. Setting a timed limit while one runs keeps the original
// previous limit.
func (st *Store) SetLimitUntil(ctx context.Context, n int64, t time.Time) error {
	if n < 0 {
		return fmt.Errorf("settings: negative bandwidth limit %d", n)
	}
	sets := map[string]string{
		KeyBandwidthLimit: strconv.FormatInt(n, 10), KeyLimitSource: LimitManual,
		KeyLimitUntil: t.UTC().Format(time.RFC3339Nano),
	}
	if _, running, err := st.getTime(ctx, KeyLimitUntil); err != nil {
		return err
	} else if !running {
		before, err := st.BandwidthLimit(ctx)
		if err != nil {
			return err
		}
		sets[KeyLimitBefore] = strconv.FormatInt(before, 10)
	}
	return st.setTx(ctx, sets, KeyBandwidthPercent)
}

// LimitUntil returns the end of a timed limit; ok is false when none runs.
func (st *Store) LimitUntil(ctx context.Context) (time.Time, bool, error) {
	return st.getTime(ctx, KeyLimitUntil)
}

// EndTimedLimit lifts a timed limit: the limit in force before it is
// restored (unlimited when there was none).
func (st *Store) EndTimedLimit(ctx context.Context) (restored int64, err error) {
	if v, ok, gerr := st.Get(ctx, KeyLimitBefore); gerr != nil {
		return 0, gerr
	} else if ok {
		if restored, err = strconv.ParseInt(v, 10, 64); err != nil || restored < 0 {
			restored = 0
		}
	}
	return restored, st.setTx(ctx, map[string]string{
		KeyBandwidthLimit: strconv.FormatInt(restored, 10), KeyLimitSource: LimitManual,
	}, KeyLimitUntil, KeyLimitBefore, KeyBandwidthPercent)
}

// LimitSource says who set the bandwidth limit in force: LimitManual or
// LimitRule. It is "" while there is no limit.
func (st *Store) LimitSource(ctx context.Context) (string, error) {
	n, err := st.BandwidthLimit(ctx)
	if err != nil {
		return "", err
	}
	if p, perr := st.BandwidthPercent(ctx); n == 0 && (perr != nil || p == 0) {
		return "", nil
	}
	v, ok, err := st.Get(ctx, KeyLimitSource)
	if err != nil {
		return "", err
	}
	if !ok || v != LimitRule {
		return LimitManual, nil
	}
	return LimitRule, nil
}

// StatusSnapshot returns a view of st that answers every key of the global status from one query,
// so a reader never pairs a bandwidth limit with the source of a different write.
func (st *Store) StatusSnapshot(ctx context.Context) (*Store, error) {
	return st.snapshot(ctx, append([]string{KeyDownloadsPaused, KeyPostProcessingPaused, KeyBandwidthLimit, KeyBandwidthPercent,
		KeyPauseUntil, KeyLimitUntil, KeyLimitSource, KeyProtocolsPaused, KeySeedingPaused}, speedKeys()...)...)
}
