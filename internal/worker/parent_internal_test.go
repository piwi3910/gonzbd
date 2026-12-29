package worker

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

// Outside Linux the kernel does not stop a worker whose supervisor was
// killed: the worker must notice the change of its parent, stop its handler
// and, if the handler does not stop, exit, or it goes on writing into the
// job's folder after the restart.
func TestWatchdogStopsWorkerWhenSupervisorDies(t *testing.T) {
	var ppid atomic.Int64
	ppid.Store(4242)
	exited := make(chan int, 1)
	w := watchdog{
		parentPID: func() int { return int(ppid.Load()) },
		poll:      5 * time.Millisecond,
		grace:     50 * time.Millisecond,
		exit:      func(code int) { exited <- code },
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	hctx, stop := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() { w.watch(hctx, stop); close(done) }()

	select {
	case <-hctx.Done():
		t.Fatal("the handler was stopped while the supervisor was alive")
	case <-time.After(60 * time.Millisecond):
	}
	ppid.Store(1) // the supervisor died: the worker is adopted by init
	select {
	case <-hctx.Done():
	case <-time.After(5 * time.Second):
		t.Fatal("the handler kept running after the supervisor died")
	}
	select {
	case code := <-exited:
		if code != ExitFailed {
			t.Errorf("exit code = %d, want %d", code, ExitFailed)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("a handler that ignored its context was not ended")
	}
}

func TestWatchdogEndsWithTheTask(t *testing.T) {
	w := watchdog{parentPID: func() int { return 7 }, poll: time.Millisecond, grace: time.Hour, exit: func(int) { t.Error("exit called") }}
	ctx, stop := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { w.watch(ctx, stop); close(done) }()
	stop()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the watchdog outlived its task")
	}
}
