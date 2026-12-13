package job

import (
	"context"
	"database/sql"
	"strings"
)

// Placement modes: where a new job goes in the queue (GONZBD-157). The names
// are those of the queue order setting.
const (
	PlaceBottom   = "bottom"
	PlaceTop      = "top"
	PlacePriority = "priority"
	PlaceSize     = "size"
)

// SetPlacement sets where new jobs go. mode is called for every submission;
// a nil mode (the default) puts every job at the bottom.
func (r *Repo) SetPlacement(mode func(context.Context) string) { r.placement = mode }

func (r *Repo) placementMode(ctx context.Context) string {
	if r.placement == nil {
		return PlaceBottom
	}
	return r.placement(ctx)
}

// queueIn is the SQL list of the queue states, fixed at init.
var queueIn string

func init() {
	var q []string
	for _, s := range QueueStates {
		q = append(q, `'`+string(s)+`'`)
	}
	queueIn = "(" + strings.Join(q, ",") + ")"
}

// placeTx returns the position a new job takes under mode, making room for
// it by moving the later queue jobs one place down. A job whose size is not
// known yet (bytes 0) goes to the bottom under "size"; CompleteFetch places
// it again once the NZB is read. skipID leaves one job out of the search.
func placeTx(ctx context.Context, tx *sql.Tx, mode string, priority int, bytes int64, skipID string) (int64, error) {
	top := func() (int64, error) {
		var pos int64
		err := tx.QueryRowContext(ctx, `SELECT COALESCE(MIN(position), 1) - 1 FROM jobs WHERE state IN `+queueIn+` AND id != ?`, skipID).Scan(&pos)
		return pos, err
	}
	var q string
	var args []any
	switch {
	case mode == PlaceTop:
		return top()
	case mode == PlacePriority:
		q, args = `SELECT MAX(position) FROM jobs WHERE state IN `+queueIn+` AND priority >= ? AND id != ?`, []any{priority, skipID}
	case mode == PlaceSize && bytes > 0:
		q, args = `SELECT MAX(position) FROM jobs WHERE state IN `+queueIn+` AND bytes > 0 AND bytes <= ? AND id != ?`, []any{bytes, skipID}
	default:
		var pos int64
		err := tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(position), 0) + 1 FROM jobs`).Scan(&pos)
		return pos, err
	}
	var after sql.NullInt64 // the position the job goes behind; none = the top
	if err := tx.QueryRowContext(ctx, q, args...).Scan(&after); err != nil {
		return 0, err
	}
	if !after.Valid {
		return top()
	}
	// Room behind position `after`: the later queue jobs move down one place.
	if _, err := tx.ExecContext(ctx, `UPDATE jobs SET position = position + 1 WHERE position > ? AND state IN `+queueIn+` AND id != ?`, after.Int64, skipID); err != nil { //nolint:gosec // queueIn is built from the QueueStates constants
		return 0, err
	}
	return after.Int64 + 1, nil
}
