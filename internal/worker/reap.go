package worker

import (
	"sort"
	"syscall"
	"time"
)

// LiveWorker is a worker process that is running now.
type LiveWorker struct {
	PID       int // also its process group id
	Kind      string
	JobID     string
	JobStates []string
	Started   time.Time
}

func (s *Supervisor) setMeta(pid int, w LiveWorker) {
	s.mu.Lock()
	s.meta[pid] = w
	s.mu.Unlock()
}

// LiveCount is the number of worker processes running now. Unlike the task
// counts of Stats it counts processes, so one that outlived its job shows.
func (s *Supervisor) LiveCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.live)
}

// LiveWorkers lists the running worker processes, oldest first.
func (s *Supervisor) LiveWorkers() []LiveWorker {
	s.mu.Lock()
	out := make([]LiveWorker, 0, len(s.meta))
	for _, w := range s.meta {
		out = append(out, w)
	}
	s.mu.Unlock()
	sort.Slice(out, func(i, j int) bool { return out[i].Started.Before(out[j].Started) })
	return out
}

// orphanStrikes is how many consecutive ReapOrphans calls must find a worker
// without a job that wants it before it is killed, so a job that is moving
// between stages is never caught in the gap.
const orphanStrikes = 2

// ReapOrphans kills the process group of every worker that wants says no to
// on two consecutive calls (SIGTERM, then SIGKILL after Grace), logs a warning
// for each and returns them. Workers without a job id (external tools) are left
// alone. before, when set, is called for each one first, so its caller can
// stop the stage that would otherwise start the task again. It is the safety net behind the cancel paths, which stop a job's
// workers themselves: a worker that nevertheless outlives its job is found here.
func (s *Supervisor) ReapOrphans(wants func(LiveWorker) bool, before func(LiveWorker)) []LiveWorker {
	var kill []LiveWorker
	for _, w := range s.LiveWorkers() {
		if w.JobID == "" {
			continue
		}
		ok := wants(w) // may query the store: not under the lock
		s.mu.Lock()
		if _, still := s.meta[w.PID]; still {
			switch {
			case ok:
				delete(s.strikes, w.PID)
			default:
				s.strikes[w.PID]++
				if s.strikes[w.PID] == orphanStrikes {
					kill = append(kill, w)
				}
			}
		}
		s.mu.Unlock()
	}
	for _, w := range kill {
		if before != nil {
			before(w) // stop what runs the task, so it does not start the worker again
		}
		s.log.Warn("worker outlived its job; killing its process group", "kind", w.Kind, "job", w.JobID, "pid", w.PID, "running", time.Since(w.Started).Round(time.Second))
		_ = signalGroup(w.PID, syscall.SIGTERM)
		go func() {
			time.Sleep(s.o.Grace)
			if s.isLive(w.PID) {
				_ = signalGroup(w.PID, syscall.SIGKILL)
			}
		}()
	}
	return kill
}

func (s *Supervisor) isLive(pid int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.live[pid]
	return ok
}
