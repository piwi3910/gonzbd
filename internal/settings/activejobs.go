package settings

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/piwi3910/gonzo/internal/job"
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

// KeyMaxActiveJobsByProtocol is the setting for how many jobs of each protocol download at once
// (GONZBD-307): a JSON object of protocol (a job kind) to a number.
const KeyMaxActiveJobsByProtocol = "max_active_jobs_by_protocol"

// ActiveJobsByProtocol returns the cap of each protocol that has one; a protocol that is absent has
// no cap of its own. A damaged value, an unknown protocol and a number outside range are left out.
func (st *Store) ActiveJobsByProtocol(ctx context.Context) (map[job.Kind]int, error) {
	out := map[job.Kind]int{}
	v, ok, err := st.Get(ctx, KeyMaxActiveJobsByProtocol)
	if err != nil || !ok {
		return out, err
	}
	var raw map[string]int
	if json.Unmarshal([]byte(v), &raw) != nil {
		return out, nil
	}
	for k, n := range raw {
		if kind, ok := job.ParseKind(k); ok && n >= MinActiveJobs && n <= MaxActiveJobs {
			out[kind] = n
		}
	}
	return out, nil
}

// ValidActiveJobsByProtocol checks the caps: every key is a protocol and every number is 0 (no cap)
// or within the range of the global limit.
func ValidActiveJobsByProtocol(m map[string]int) error {
	for k, n := range m {
		if _, ok := job.ParseKind(k); !ok {
			return fmt.Errorf("settings: unknown protocol %q", k)
		}
		if n != 0 && (n < MinActiveJobs || n > MaxActiveJobs) {
			return fmt.Errorf("settings: jobs at once %d for %s is outside %d to %d, or 0 for no cap", n, k, MinActiveJobs, MaxActiveJobs)
		}
	}
	return nil
}

// SetActiveJobsByProtocol replaces the caps; a protocol with 0 has none and is not stored.
func (st *Store) SetActiveJobsByProtocol(ctx context.Context, m map[string]int) error {
	if err := ValidActiveJobsByProtocol(m); err != nil {
		return err
	}
	keep := map[string]int{}
	for k, n := range m {
		if n > 0 {
			keep[k] = n
		}
	}
	b, err := json.Marshal(keep) // sorted keys: the stored text is stable
	if err != nil {
		return err
	}
	return st.Set(ctx, KeyMaxActiveJobsByProtocol, string(b))
}
