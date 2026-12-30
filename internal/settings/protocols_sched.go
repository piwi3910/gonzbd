package settings

import (
	"context"
	"encoding/json"
	"slices"
	"sync"
	"time"

	"github.com/piwi3910/gonzo/internal/job"
)

// KeyProtocolsPausedBySchedule is the setting that holds the protocols whose pause the scheduler set
// (GONZBD-321): a JSON list of job kinds, always a subset of what KeyProtocolsPaused holds. A pause
// that is not listed here was set by hand and a rule never lifts it; a listed one is lifted when
// its window ends. Any manual change of a protocol takes it out of the list (ReleaseScheduledPause).
const KeyProtocolsPausedBySchedule = "protocols_paused_by_schedule"

// protocolPauseMu orders the read-modify-write of the two settings above across the scheduler, the
// timed expiry and the API.
var protocolPauseMu sync.Mutex

// ScheduledPauses returns the protocols whose pause belongs to the schedule: those listed in the
// setting that are also paused now. A damaged value reads as none.
func (st *Store) ScheduledPauses(ctx context.Context) (map[job.Kind]bool, error) {
	cur, err := st.ProtocolsPaused(ctx)
	if err != nil {
		return nil, err
	}
	return st.scheduledPausesIn(ctx, cur)
}

func (st *Store) scheduledPausesIn(ctx context.Context, cur PausedProtocols) (map[job.Kind]bool, error) {
	out := map[job.Kind]bool{}
	v, ok, err := st.Get(ctx, KeyProtocolsPausedBySchedule)
	if err != nil || !ok {
		return out, err
	}
	var raw []string
	if json.Unmarshal([]byte(v), &raw) != nil {
		return out, nil
	}
	for _, s := range raw {
		if k, ok := job.ParseKind(s); ok {
			if _, paused := cur[k]; paused {
				out[k] = true // a pause that ended or was lifted by hand leaves nothing to own
			}
		}
	}
	return out, nil
}

func (st *Store) setScheduledPauses(ctx context.Context, owned map[job.Kind]bool) error {
	names := []string{}
	for k := range owned {
		names = append(names, string(k))
	}
	slices.Sort(names) // the stored text is stable
	b, err := json.Marshal(names)
	if err != nil {
		return err
	}
	return st.Set(ctx, KeyProtocolsPausedBySchedule, string(b))
}

// ReleaseScheduledPause makes the pauses of the kinds the user's own: the schedule no longer lifts
// them. The API calls it for every protocol a request changed.
func (st *Store) ReleaseScheduledPause(ctx context.Context, kinds ...job.Kind) error {
	protocolPauseMu.Lock()
	defer protocolPauseMu.Unlock()
	owned, err := st.ScheduledPauses(ctx)
	if err != nil || len(owned) == 0 {
		return err
	}
	changed := false
	for _, k := range kinds {
		if owned[k] {
			delete(owned, k)
			changed = true
		}
	}
	if !changed {
		return nil
	}
	return st.setScheduledPauses(ctx, owned)
}

// ScheduleProtocolPause is what a rule does to one protocol. pause true pauses it, unless it is
// paused already (by hand or by an earlier rule: a pause by hand stays the user's), and marks the
// pause as the schedule's; pause false lifts the pause only if it is the schedule's. changed
// reports whether the paused set moved, so the caller moves the jobs.
func (st *Store) ScheduleProtocolPause(ctx context.Context, k job.Kind, pause bool) (changed bool, err error) {
	protocolPauseMu.Lock()
	defer protocolPauseMu.Unlock()
	cur, err := st.ProtocolsPaused(ctx)
	if err != nil {
		return false, err
	}
	owned, err := st.scheduledPausesIn(ctx, cur)
	if err != nil {
		return false, err
	}
	_, paused := cur[k]
	switch {
	case pause && !paused:
		cur[k] = time.Time{}
		owned[k] = true
	case !pause && paused && owned[k]:
		delete(cur, k)
		delete(owned, k)
	default:
		return false, nil
	}
	// Pausing writes the mark first: a failed write of the pause then leaves a mark that reads as
	// nothing (the protocol is not paused), never a pause with no owner. Lifting writes the pause
	// first, for the same reason the other way round: a stale mark is read as nothing.
	if pause {
		if err := st.setScheduledPauses(ctx, owned); err != nil {
			return false, err
		}
		return true, st.SetProtocolsPaused(ctx, cur)
	}
	if err := st.SetProtocolsPaused(ctx, cur); err != nil {
		return false, err
	}
	return true, st.setScheduledPauses(ctx, owned)
}
