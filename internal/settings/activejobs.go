package settings

import (
	"context"
	"fmt"
	"strconv"
)

// KeyMaxActiveJobs is the setting for how many jobs download at once.
const KeyMaxActiveJobs = "max_active_jobs"

// Bounds of the jobs downloaded at once, and the default: one job at a time,
// as SABnzbd does; jobs behind it still use connections it leaves idle.
const (
	MinActiveJobs     = 1
	MaxActiveJobs     = 8
	DefaultActiveJobs = 1
)

// ActiveJobs returns how many jobs are started on purpose at once.
func (st *Store) ActiveJobs(ctx context.Context) (int, error) {
	n, err := st.getInt(ctx, KeyMaxActiveJobs, DefaultActiveJobs)
	if n < MinActiveJobs || n > MaxActiveJobs {
		n = DefaultActiveJobs // a damaged value keeps the default
	}
	return n, err
}

// SetActiveJobs stores the number of jobs downloaded at once.
func (st *Store) SetActiveJobs(ctx context.Context, n int) error {
	if n < MinActiveJobs || n > MaxActiveJobs {
		return fmt.Errorf("settings: jobs at once %d is outside %d to %d", n, MinActiveJobs, MaxActiveJobs)
	}
	return st.Set(ctx, KeyMaxActiveJobs, strconv.Itoa(n))
}
