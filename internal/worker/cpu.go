package worker

import (
	"errors"
	"strconv"
	"strings"
)

// CPUTimes is CPU time in seconds, split by mode.
type CPUTimes struct{ User, System float64 }

func (c CPUTimes) add(o CPUTimes) CPUTimes {
	return CPUTimes{c.User + o.User, c.System + o.System}
}

// atLeast returns the larger of each mode, so a figure never goes backwards.
func (c CPUTimes) atLeast(o CPUTimes) CPUTimes {
	return CPUTimes{max(c.User, o.User), max(c.System, o.System)}
}

// procStat is the part of /proc/<pid>/stat the CPU accounting needs.
type procStat struct {
	PGrp                         int
	UTime, STime, CUTime, CSTime uint64 // clock ticks
}

// parseProcStat parses one /proc/<pid>/stat line (proc(5)). The command name
// (field 2) sits in parentheses and may itself hold spaces and parentheses, so
// the fields after it are located from the last closing parenthesis.
func parseProcStat(line string) (procStat, error) {
	end := strings.LastIndexByte(line, ')')
	if end < 0 {
		return procStat{}, errors.New("worker: malformed /proc stat line")
	}
	f := strings.Fields(line[end+1:])
	// f[0] is field 3 (state); field n is f[n-3].
	if len(f) < 15 {
		return procStat{}, errors.New("worker: short /proc stat line")
	}
	var ps procStat
	var err error
	if ps.PGrp, err = strconv.Atoi(f[2]); err != nil {
		return procStat{}, err
	}
	for i, dst := range []*uint64{&ps.UTime, &ps.STime, &ps.CUTime, &ps.CSTime} {
		if *dst, err = strconv.ParseUint(f[11+i], 10, 64); err != nil {
			return procStat{}, err
		}
	}
	return ps, nil
}

// CPUTimes returns the CPU time of the repair and extract workers: the
// workers that have ended plus what the running ones (and the processes of
// their groups) have used so far. It never decreases. Where live figures are
// unavailable (anything but Linux) a running worker counts 0 until it ends,
// then its whole time lands at once.
func (s *Supervisor) CPUTimes() CPUTimes {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.sample != nil && len(s.live) > 0 {
		pgids := make([]int, 0, len(s.live))
		for pid := range s.live {
			pgids = append(pgids, pid)
		}
		cur := s.sample(pgids)
		for pid, seen := range s.live {
			s.live[pid] = seen.atLeast(cur[pid])
		}
	}
	total := s.finished
	for _, seen := range s.live {
		total = total.add(seen)
	}
	s.exported = s.exported.atLeast(total)
	return s.exported
}

// workerStarted registers a running worker whose pid leads its own group.
func (s *Supervisor) workerStarted(pid int) {
	s.mu.Lock()
	s.live[pid] = CPUTimes{}
	s.mu.Unlock()
}

// workerEnded moves the worker from the live set into the finished total in
// one step under the lock, so a concurrent CPUTimes sees it exactly once. final
// is the CPU time the kernel reports at reap (the worker and the descendants it
// waited for); the larger of it and the last live figure is kept, because
// processes of the group that were not waited for are in the live figure only.
func (s *Supervisor) workerEnded(pid int, final CPUTimes) {
	s.mu.Lock()
	s.finished = s.finished.add(s.live[pid].atLeast(final))
	delete(s.live, pid)
	delete(s.meta, pid)
	delete(s.strikes, pid)
	s.mu.Unlock()
}
