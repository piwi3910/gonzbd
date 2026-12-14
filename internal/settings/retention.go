package settings

import (
	"context"
	"errors"
	"fmt"
	"strconv"
)

// Keys for history retention (GONZBD-75). Both limits only ever remove
// history rows; published output is never touched.
const (
	KeyHistoryRetentionDays  = "history_retention_days"  // 0 keeps history forever
	KeyHistoryRetentionCount = "history_retention_count" // 0 means no cap
	// KeyHistoryKeepFailed keeps failed jobs out of both limits until they
	// are retried or removed (GONZBD-158).
	KeyHistoryKeepFailed = "history_keep_failed"
	// KeyHistoryArchiveDays moves finished jobs older than this many days to
	// the history archive; 0 (the default) never does (GONZBD-189).
	KeyHistoryArchiveDays = "history_archive_days"
	// KeyHistoryKeepDeleted says a delete through the SABnzbd API moves finished
	// jobs to the archive instead of removing them; on by default, the inverse of
	// SABnzbd's disable_archive (GONZBD-189).
	KeyHistoryKeepDeleted = "history_keep_deleted"
)

// HistoryKeepDeleted reports whether a delete archives the job (the default)
// instead of removing it for good.
func (st *Store) HistoryKeepDeleted(ctx context.Context) (bool, error) {
	v, ok, err := st.Get(ctx, KeyHistoryKeepDeleted)
	if err != nil || !ok {
		return true, err
	}
	return v != "false", nil
}

// SetHistoryKeepDeleted stores the keep-deleted-jobs-in-the-archive switch.
func (st *Store) SetHistoryKeepDeleted(ctx context.Context, on bool) error {
	return st.Set(ctx, KeyHistoryKeepDeleted, strconv.FormatBool(on))
}

// HistoryArchiveDays returns after how many days a finished job moves to the
// history archive; 0 means never.
func (st *Store) HistoryArchiveDays(ctx context.Context) (int, error) {
	return st.getNonNegative(ctx, KeyHistoryArchiveDays)
}

// SetHistoryArchiveDays stores the archive age; 0 turns archiving off.
func (st *Store) SetHistoryArchiveDays(ctx context.Context, days int) error {
	if days < 0 {
		return errors.New("settings: the archive age must not be negative")
	}
	return st.Set(ctx, KeyHistoryArchiveDays, strconv.Itoa(days))
}

// HistoryKeepFailed reports whether failed jobs are exempt from the history
// retention limits until the user handles them. It is off until set.
func (st *Store) HistoryKeepFailed(ctx context.Context) (bool, error) {
	v, ok, err := st.Get(ctx, KeyHistoryKeepFailed)
	if err != nil || !ok {
		return false, err
	}
	return v == "true", nil
}

// SetHistoryKeepFailed stores the keep-failed-jobs switch.
func (st *Store) SetHistoryKeepFailed(ctx context.Context, on bool) error {
	return st.Set(ctx, KeyHistoryKeepFailed, strconv.FormatBool(on))
}

func (st *Store) getNonNegative(ctx context.Context, key string) (int, error) {
	v, ok, err := st.Get(ctx, key)
	if err != nil || !ok {
		return 0, err
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("settings: %s holds %q, want a non-negative integer", key, v)
	}
	return n, nil
}

// HistoryRetention returns the retention limits: jobs finished more than
// days days ago go, and so do jobs beyond the newest count. 0 disables a limit.
func (st *Store) HistoryRetention(ctx context.Context) (days, count int, err error) {
	if days, err = st.getNonNegative(ctx, KeyHistoryRetentionDays); err != nil {
		return 0, 0, err
	}
	count, err = st.getNonNegative(ctx, KeyHistoryRetentionCount)
	return days, count, err
}

// SetHistoryRetention stores both retention limits.
func (st *Store) SetHistoryRetention(ctx context.Context, days, count int) error {
	if days < 0 || count < 0 {
		return errors.New("settings: retention limits must not be negative")
	}
	if err := st.Set(ctx, KeyHistoryRetentionDays, strconv.Itoa(days)); err != nil {
		return err
	}
	return st.Set(ctx, KeyHistoryRetentionCount, strconv.Itoa(count))
}
