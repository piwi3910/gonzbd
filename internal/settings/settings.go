// Package settings is a small persisted key/value store for runtime switches
// such as the pause flags and the bandwidth limit.
package settings

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/piwi3910/gonzo/internal/store"
)

// Keys.
const (
	KeyDownloadsPaused      = "downloads_paused"
	KeyPostProcessingPaused = "postprocessing_paused"
	KeyBandwidthLimit       = "bandwidth_limit"
	KeyCancelPolicy         = "cancel_policy"
	// KeyPauseUntil, KeyLimitUntil, KeyLimitBefore and KeyLimitSource back
	// the timed pause and the timed limit (see timed.go).
	KeyPauseUntil  = "pause_until"
	KeyLimitUntil  = "limit_until"
	KeyLimitBefore = "limit_before"
	KeyLimitSource = "limit_source"
	// KeyURLFetchAllowPrivate lets NZB URL fetches reach private, loopback
	// and link-local addresses (default off, GONZBD-71).
	KeyURLFetchAllowPrivate = "url_fetch_allow_private"
)

// Cancel policies: what cancelling a job does to its downloaded data.
const (
	CancelRetain = "retain" // keep data unless the caller asks to delete it
	CancelDelete = "delete"
)

// Store reads and writes settings.
type Store struct {
	s *store.Store
	// snap, when set, answers Get from rows read together by one query (see snapshot), so a
	// reader of many keys does not make a query per key.
	snap map[string]string
	// torrentPort, when above 0, is the torrent listening port the environment fixes (GONZO_TORRENT_PORT).
	torrentPort int
	// pp caches the paused protocols for the engine (see ProtocolsPausedCached).
	pp *pausedCache
	// sp caches the seeding pause for the torrent client (see SeedingPausedCached).
	sp *flagCache
}

// New returns a settings Store backed by s.
func New(s *store.Store) *Store { return &Store{s: s, pp: &pausedCache{}, sp: &flagCache{}} }

// Get returns the raw value for key; ok is false when it was never set.
func (st *Store) Get(ctx context.Context, key string) (value string, ok bool, err error) {
	if st.snap != nil {
		value, ok = st.snap[key]
		return value, ok, nil
	}
	err = st.s.Read().QueryRowContext(ctx, `SELECT value FROM settings WHERE key = ?`, key).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("settings: get %s: %w", key, err)
	}
	return value, true, nil
}

// Set stores value under key, committed before it returns.
func (st *Store) Set(ctx context.Context, key, value string) error {
	err := st.s.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx,
			`INSERT INTO settings(key, value, updated_at) VALUES (?, ?, ?)
			 ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
			key, value, time.Now().UTC().Format(time.RFC3339Nano))
		return err
	})
	if err != nil {
		return fmt.Errorf("settings: set %s: %w", key, err)
	}
	return nil
}

// Delete removes the keys and returns how many of them were stored.
func (st *Store) Delete(ctx context.Context, keys ...string) (int, error) {
	n := 0
	err := st.s.Tx(ctx, func(tx *sql.Tx) error {
		for _, k := range keys {
			res, err := tx.ExecContext(ctx, `DELETE FROM settings WHERE key = ?`, k)
			if err != nil {
				return err
			}
			c, err := res.RowsAffected()
			if err != nil {
				return err
			}
			n += int(c)
		}
		return nil
	})
	if err != nil {
		return 0, fmt.Errorf("settings: delete %v: %w", keys, err)
	}
	return n, nil
}

// snapshot returns a view of st whose Get answers the keys from one query. A key not set reads as
// unset, as it does live. The view is for one read of a pane: it never sees a later Set.
func (st *Store) snapshot(ctx context.Context, keys ...string) (*Store, error) {
	args := make([]any, len(keys))
	marks := make([]byte, 0, 2*len(keys))
	for i, k := range keys {
		args[i] = k
		if i > 0 {
			marks = append(marks, ',')
		}
		marks = append(marks, '?')
	}
	rows, err := st.s.Read().QueryContext(ctx, `SELECT key, value FROM settings WHERE key IN (`+string(marks)+`)`, args...)
	if err != nil {
		return nil, fmt.Errorf("settings: read %d keys: %w", len(keys), err)
	}
	defer func() { _ = rows.Close() }()
	m := make(map[string]string, len(keys))
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, fmt.Errorf("settings: read keys: %w", err)
		}
		m[k] = v
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("settings: read keys: %w", err)
	}
	return &Store{s: st.s, snap: m, torrentPort: st.torrentPort, pp: st.pp, sp: st.sp}, nil
}

func (st *Store) getBool(ctx context.Context, key string) (bool, error) {
	v, ok, err := st.Get(ctx, key)
	if err != nil || !ok {
		return false, err
	}
	return v == "true", nil
}

// DownloadsPaused reports whether downloading is globally paused.
func (st *Store) DownloadsPaused(ctx context.Context) (bool, error) {
	return st.getBool(ctx, KeyDownloadsPaused)
}

// SetDownloadsPaused persists the global download pause flag. Any timed
// pause ends: the new value stays until someone changes it.
func (st *Store) SetDownloadsPaused(ctx context.Context, v bool) error {
	return st.setTx(ctx, map[string]string{KeyDownloadsPaused: strconv.FormatBool(v)}, KeyPauseUntil)
}

// PostProcessingPaused reports whether post-processing is globally paused.
func (st *Store) PostProcessingPaused(ctx context.Context) (bool, error) {
	return st.getBool(ctx, KeyPostProcessingPaused)
}

// SetPostProcessingPaused persists the post-processing pause flag.
func (st *Store) SetPostProcessingPaused(ctx context.Context, v bool) error {
	return st.Set(ctx, KeyPostProcessingPaused, strconv.FormatBool(v))
}

// BandwidthLimit returns the limit in bytes per second; 0 means unlimited.
func (st *Store) BandwidthLimit(ctx context.Context) (int64, error) {
	v, ok, err := st.Get(ctx, KeyBandwidthLimit)
	if err != nil || !ok {
		return 0, err
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("settings: bad %s %q", KeyBandwidthLimit, v)
	}
	return n, nil
}

// SetBandwidthLimit persists a limit set by hand, in bytes per second (0 =
// unlimited). Any timed limit ends.
func (st *Store) SetBandwidthLimit(ctx context.Context, n int64) error {
	return st.SetBandwidthLimitFrom(ctx, n, LimitManual)
}

// SetBandwidthLimitFrom is SetBandwidthLimit with the source of the change:
// LimitManual or LimitRule (a schedule rule).
func (st *Store) SetBandwidthLimitFrom(ctx context.Context, n int64, source string) error {
	if n < 0 {
		return fmt.Errorf("settings: negative bandwidth limit %d", n)
	}
	return st.setTx(ctx, map[string]string{
		KeyBandwidthLimit: strconv.FormatInt(n, 10), KeyLimitSource: source,
	}, KeyLimitUntil, KeyLimitBefore, KeyBandwidthPercent)
}

// CancelPolicy returns "retain" or "delete". The default is "retain": data is
// never deleted unless asked.
func (st *Store) CancelPolicy(ctx context.Context) (string, error) {
	v, ok, err := st.Get(ctx, KeyCancelPolicy)
	if err != nil || !ok {
		return CancelRetain, err
	}
	if v != CancelDelete {
		return CancelRetain, nil
	}
	return v, nil
}

// SetCancelPolicy persists the policy; it must be "retain" or "delete".
func (st *Store) SetCancelPolicy(ctx context.Context, p string) error {
	if p != CancelRetain && p != CancelDelete {
		return fmt.Errorf("settings: unknown cancel policy %q", p)
	}
	return st.Set(ctx, KeyCancelPolicy, p)
}

// URLFetchAllowPrivate reports the url_fetch_allow_private setting; ok is
// false when it was never set, so the caller falls back to the config file.
func (st *Store) URLFetchAllowPrivate(ctx context.Context) (value, ok bool, err error) {
	v, found, err := st.Get(ctx, KeyURLFetchAllowPrivate)
	if err != nil || !found {
		return false, false, err
	}
	b, perr := strconv.ParseBool(v)
	if perr != nil {
		return false, false, fmt.Errorf("settings: %s %q: %w", KeyURLFetchAllowPrivate, v, perr)
	}
	return b, true, nil
}

// SetURLFetchAllowPrivate stores the url_fetch_allow_private setting.
func (st *Store) SetURLFetchAllowPrivate(ctx context.Context, v bool) error {
	return st.Set(ctx, KeyURLFetchAllowPrivate, strconv.FormatBool(v))
}
