package engine

import (
	"slices"

	"github.com/piwi3910/gonzbd/internal/job"
)

// smallFirst moves, within each run of jobs of one priority, the jobs that
// finish within the threshold ahead of the others, keeping each group's order
// (GONZBD-157). threshold is a size in bytes: the measured line speed times
// the "under N seconds" setting; 0 (nothing measured, or the setting off)
// leaves the order as it is. A job of unknown size is never small.
func smallFirst(queued []job.Job, threshold int64) {
	if threshold <= 0 {
		return
	}
	for i := 0; i < len(queued); {
		k := i
		for k < len(queued) && queued[k].Priority == queued[i].Priority {
			k++
		}
		slices.SortStableFunc(queued[i:k], func(a, b job.Job) int {
			return b2i(isSmall(b, threshold)) - b2i(isSmall(a, threshold))
		})
		i = k
	}
}

func isSmall(j job.Job, threshold int64) bool { return j.Bytes > 0 && j.Bytes <= threshold }
