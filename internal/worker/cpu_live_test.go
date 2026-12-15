package worker_test

import (
	"context"
	"runtime"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/worker"
)

// TestLiveWorkerCPUCounted: a worker that is still running counts its CPU time
// (read from /proc), growing while it burns; it used to count 0 until it had
// exited. The figure does not drop when the worker is stopped.
func TestLiveWorkerCPUCounted(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("live worker CPU needs /proc")
	}
	s := newSup(t, worker.Options{})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		_, _ = s.Run(ctx, worker.Task{Kind: "tool", Command: []string{"sh", "-c", "while :; do :; done"}})
	}()
	sum := func() float64 { c := s.CPUTimes(); return c.User + c.System }
	deadline := time.Now().Add(10 * time.Second)
	var first float64
	for first <= 0 {
		if time.Now().After(deadline) {
			cancel()
			<-done
			t.Fatal("running worker never showed any CPU time")
		}
		time.Sleep(50 * time.Millisecond)
		first = sum()
	}
	time.Sleep(500 * time.Millisecond)
	second := sum()
	if second <= first {
		t.Errorf("CPU time of the running worker did not grow: %v then %v", first, second)
	}
	cancel()
	<-done
	if after := sum(); after < second {
		t.Errorf("CPU time dropped when the worker ended: %v then %v", second, after)
	}
}
