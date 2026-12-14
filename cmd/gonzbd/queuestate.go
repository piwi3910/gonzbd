package main

import (
	"context"
	"slices"
	"time"

	"github.com/piwi3910/gonzbd/internal/activity"
	"github.com/piwi3910/gonzbd/internal/schedule"
	"github.com/piwi3910/gonzbd/internal/settings"
)

// queueStateOf reads whether downloads are paused and why: a timed pause, a
// manual pause, vacation mode or a schedule rule (GONZBD-212). It reads the
// stored switch, so a transient pause (a backup restore) is not part of it.
func queueStateOf(sets *settings.Store, sched *schedule.Scheduler) func(context.Context) (activity.QueueState, error) {
	return func(ctx context.Context) (activity.QueueState, error) {
		paused, err := sets.DownloadsPaused(ctx)
		if err != nil {
			return activity.QueueState{}, err
		}
		var eff schedule.Effective
		if sched != nil {
			eff, _ = sched.Effective(ctx, time.Now())
		}
		manual := slices.Contains(eff.Overrides, schedule.DimDownloads)
		st := activity.QueueState{Paused: paused}
		if !paused {
			if manual {
				st.Kind = activity.PauseManual
			}
			return st, nil
		}
		switch until, timed, _ := sets.PausedUntil(ctx); {
		case timed:
			st.Kind, st.Until = activity.PauseTimed, until
		case manual:
			st.Kind = activity.PauseManual
		case eff.Vacation != nil:
			st.Kind, st.Until = activity.PauseVacation, eff.Vacation.EndsAt
		default:
			st.Kind = activity.PauseManual
			for _, f := range eff.InForce {
				if f.Dimension == schedule.DimDownloads && f.Action == schedule.ActionPause {
					st.Kind, st.Name = activity.PauseRule, f.RuleName
					if f.Until != nil {
						st.Until = *f.Until
					}
					break
				}
			}
		}
		return st, nil
	}
}
