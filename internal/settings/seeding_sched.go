package settings

import (
	"context"
	"strconv"
	"sync"
)

// KeySeedingPausedBySchedule is the setting that is "true" while the pause of uploading (KeySeedingPaused)
// was set by a schedule rule (GONZBD-322). A pause that is not marked was set by hand and a rule never
// lifts it; a marked one is lifted when the rule's window ends. Any change by hand takes the mark away
// (ReleaseScheduledSeeding).
const KeySeedingPausedBySchedule = "seeding_paused_by_schedule"

// seedingPauseMu orders the read-modify-write of the two settings above.
var seedingPauseMu sync.Mutex

// ScheduledSeedingPause reports whether the pause of uploading in force is the schedule's.
func (st *Store) ScheduledSeedingPause(ctx context.Context) (bool, error) {
	paused, err := st.SeedingPaused(ctx)
	if err != nil || !paused {
		return false, err
	}
	return st.getBool(ctx, KeySeedingPausedBySchedule)
}

// ReleaseScheduledSeeding makes the pause of uploading the user's: the schedule no longer lifts it.
func (st *Store) ReleaseScheduledSeeding(ctx context.Context) error {
	seedingPauseMu.Lock()
	defer seedingPauseMu.Unlock()
	if on, err := st.getBool(ctx, KeySeedingPausedBySchedule); err != nil || !on {
		return err
	}
	return st.Set(ctx, KeySeedingPausedBySchedule, strconv.FormatBool(false))
}

// ScheduleSeedingPause is what a pause_seeding rule does. pause true pauses uploading unless it is
// paused already (a pause by hand stays the user's) and marks the pause as the schedule's; pause
// false lifts the pause only when it is the schedule's. changed reports whether the flag moved.
func (st *Store) ScheduleSeedingPause(ctx context.Context, pause bool) (changed bool, err error) {
	seedingPauseMu.Lock()
	defer seedingPauseMu.Unlock()
	paused, err := st.SeedingPaused(ctx)
	if err != nil {
		return false, err
	}
	owned := false
	if paused {
		if owned, err = st.getBool(ctx, KeySeedingPausedBySchedule); err != nil {
			return false, err
		}
	}
	switch {
	case pause && !paused:
		// The mark first: a failed write of the pause leaves a mark that reads as nothing.
		if err := st.Set(ctx, KeySeedingPausedBySchedule, "true"); err != nil {
			return false, err
		}
		return true, st.SetSeedingPaused(ctx, true)
	case !pause && paused && owned:
		if err := st.SetSeedingPaused(ctx, false); err != nil {
			return false, err
		}
		return true, st.Set(ctx, KeySeedingPausedBySchedule, "false")
	}
	return false, nil
}
