//go:build linux

package worker

/*
#include <unistd.h>
*/
import "C"

import (
	"os"
	"path/filepath"
	"strconv"
)

// clockTicks is the unit of the CPU times in /proc/<pid>/stat (USER_HZ).
var clockTicks = func() float64 {
	if n := float64(C.sysconf(C._SC_CLK_TCK)); n > 0 {
		return n
	}
	return 100
}()

// readGroupCPU sums, per process group in pgids, the CPU time of every process
// in that group (the worker and whatever it spawned), including the time of
// their already reaped children. Unreadable processes are skipped.
func readGroupCPU(pgids []int) map[int]CPUTimes {
	want := make(map[int]bool, len(pgids))
	for _, g := range pgids {
		want[g] = true
	}
	out := make(map[int]CPUTimes, len(pgids))
	ents, err := os.ReadDir("/proc")
	if err != nil {
		return out
	}
	for _, e := range ents {
		if _, err := strconv.Atoi(e.Name()); err != nil {
			continue
		}
		b, err := os.ReadFile(filepath.Join("/proc", e.Name(), "stat")) //nolint:gosec // numeric pid under /proc
		if err != nil {
			continue
		}
		ps, err := parseProcStat(string(b))
		if err != nil || !want[ps.PGrp] {
			continue
		}
		out[ps.PGrp] = out[ps.PGrp].add(CPUTimes{
			User:   float64(ps.UTime+ps.CUTime) / clockTicks,
			System: float64(ps.STime+ps.CSTime) / clockTicks,
		})
	}
	return out
}
