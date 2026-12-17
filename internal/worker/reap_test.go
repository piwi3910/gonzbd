package worker_test

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/worker"
)

// TestReapOrphansKillsWorkerOfGoneJob fails if a worker whose job no longer
// wants it is left running (the orphan of a job deleted mid-extract), if it is
// killed on the first doubt instead of two checks in a row, if a worker whose
// job still wants it is touched, or if the live process count does not drop
// back to zero.
func TestReapOrphansKillsWorkerOfGoneJob(t *testing.T) {
	s := newSup(t, worker.Options{})
	ready := make(chan struct{}, 2)
	type ret struct {
		res worker.Result
		err error
	}
	run := func(job string) chan ret {
		ch := make(chan ret, 1)
		go func() {
			res, err := s.Run(context.Background(), worker.Task{
				Kind: "extract", JobID: job, JobStates: []string{"extracting"},
				Payload: testTask{Mode: "sleep"},
				OnProgress: func(p worker.Progress) {
					if p.Msg == "ready" {
						ready <- struct{}{}
					}
				},
			})
			ch <- ret{res, err}
		}()
		return ch
	}
	gone, kept := run("gone"), run("kept")
	for range 2 {
		select {
		case <-ready:
		case <-time.After(20 * time.Second):
			t.Fatal("workers never became ready")
		}
	}
	if n := s.LiveCount(); n != 2 {
		t.Fatalf("LiveCount = %d, want 2", n)
	}
	var stopped []string
	var asked atomic.Int32
	wants := func(w worker.LiveWorker) bool {
		asked.Add(1)
		return w.JobID == "kept"
	}
	if k := s.ReapOrphans(wants, func(w worker.LiveWorker) { stopped = append(stopped, w.JobID) }); len(k) != 0 {
		t.Fatalf("killed %v on the first check", k)
	}
	if s.LiveCount() != 2 {
		t.Fatal("a worker went away on the first check")
	}
	killed := s.ReapOrphans(wants, func(w worker.LiveWorker) { stopped = append(stopped, w.JobID) })
	if len(killed) != 1 || killed[0].JobID != "gone" {
		t.Fatalf("killed = %+v, want the worker of job gone", killed)
	}
	if len(stopped) != 1 || stopped[0] != "gone" {
		t.Fatalf("before was called for %v, want only the worker of job gone", stopped)
	}
	select {
	case r := <-gone:
		if r.err != nil || r.res.OK {
			t.Fatalf("orphan ended with err=%v ok=%v, want a failed result", r.err, r.res.OK)
		}
		waitGone(t, r.res.PID, nil)
	case <-time.After(20 * time.Second):
		t.Fatal("the orphan was not killed")
	}
	if n := s.LiveCount(); n != 1 {
		t.Fatalf("LiveCount = %d after the reap, want 1", n)
	}
	select {
	case <-kept:
		t.Fatal("the worker of a job that still wants it ended")
	default:
	}
	// Stop the survivor: its job goes away too.
	s.ReapOrphans(func(worker.LiveWorker) bool { return false }, nil)
	s.ReapOrphans(func(worker.LiveWorker) bool { return false }, nil)
	select {
	case <-kept:
	case <-time.After(20 * time.Second):
		t.Fatal("the second orphan was not killed")
	}
	if n := s.LiveCount(); n != 0 {
		t.Fatalf("LiveCount = %d, want 0", n)
	}
}
