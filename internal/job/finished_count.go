package job

import (
	"context"
	"fmt"
	"time"
)

// CountFinished returns how many jobs are in state and last changed at or after
// since (a completed job's updated_at is when it finished). It reads one count,
// for the widget view and the MQTT state, which poll.
func (r *Repo) CountFinished(ctx context.Context, state State, since time.Time) (int, error) {
	var n int
	cond, cargs := ownerCond(ctx)
	err := r.s.Read().QueryRowContext(ctx, `SELECT COUNT(*) FROM jobs WHERE state = ? AND updated_at >= ?`+cond,
		append([]any{string(state), since.UTC().Format(boundFmt)}, cargs...)...).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("job: count finished: %w", err)
	}
	return n, nil
}
