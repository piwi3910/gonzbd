package main

import (
	"context"
	"fmt"
	"time"

	"github.com/piwi3910/gonzbd/internal/httpserver"
)

// shutdown stops a running app in a fixed order. timeout bounds the steps
// that wait for components (engine checkpoint, workers, post-processing).
//
//  1. Readiness turns false and the HTTP server answers every write with 503
//     (reads, probes and the event stream keep working).
//  2. Intake stops: the service refuses submissions, the watcher stops
//     scanning, so nothing new enters the queue.
//  3. The engine stops. Every running job flushes a final checkpoint
//     (fsync of the files, then the bitmaps in one transaction).
//  4. Everything else is cancelled: post-processing, direct unpack and
//     workers. The supervisor sends SIGTERM to each worker's process group
//     and SIGKILL after its grace period, and reaps the group, so no child
//     outlives the app.
//  5. The HTTP server stops (open streams are ended).
//  6. The caller closes the database (deferred in runServe) and releases
//     the state directory lock.
func (a *app) shutdown(srv *httpserver.Server, timeout time.Duration, cancelApp, stopHTTP context.CancelFunc, errc <-chan error) error {
	began := time.Now()
	a.logger.Info("shutting down", "timeout", timeout.String())
	srv.Drain() // 1
	a.intake.Stop()
	a.watchStop() // 2
	deadline := time.NewTimer(timeout)
	defer deadline.Stop()
	timedOut := false
	a.engStop() // 3
	select {
	case <-a.engDone:
	case <-deadline.C:
		timedOut = true
	}
	cancelApp() // 4
	done := make(chan struct{})
	go func() { a.wait(); close(done) }()
	if !timedOut {
		select {
		case <-done:
		case <-deadline.C:
			timedOut = true
		}
	}
	stopHTTP() // 5
	err := <-errc
	if timedOut {
		a.logger.Error("shutdown timed out; some components were still running", "after", time.Since(began).Round(time.Millisecond).String())
		if err == nil {
			err = fmt.Errorf("shutdown did not finish within %s", timeout)
		}
		return err
	}
	a.logger.Info("shutdown complete", "took", time.Since(began).Round(time.Millisecond).String())
	return err
}
