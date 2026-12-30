package main

import (
	"os"
	"sync"

	"github.com/piwi3910/gonzo/internal/worker"
)

// The test hooks of app.go are package variables, which one test at a time can own. Two things take
// them out of the way of tests that run side by side (t.Parallel):
//
//   - the worker options every serving test wants (re-execute this test binary as the worker) are
//     installed once, for the whole run, instead of by each test and removed again at its end, which
//     would pull them from under a test that is still serving;
//   - startedHook, which a test uses to get hold of the app it started, dispatches by the server's
//     incomplete directory, which is each test's own (see startServeHooked).
//
// A test that needs another hook still sets it itself; it must not run in parallel, and puts the
// default back when it ends (restoreWorkerOptions).

func testWorkerOptions(o *worker.Options) {
	o.Exe, o.Env = os.Args[0], []string{"GONZO_TEST_AS_GONZO=1"}
}

// restoreWorkerOptions is what a test that replaced workerOptionsHook puts back.
func restoreWorkerOptions() { workerOptionsHook = testWorkerOptions }

// startedFor maps the incomplete directory of a server to what its test wants to do with the app.
var startedFor sync.Map // string -> func(*app)

func init() {
	// A worker process (GONZO_TEST_AS_GONZO) installs hooks of its own, see TestMain.
	if os.Getenv("GONZO_TEST_AS_GONZO") == "1" {
		return
	}
	workerOptionsHook = testWorkerOptions
	startedHook = func(a *app) {
		if f, ok := startedFor.Load(a.inc); ok {
			f.(func(*app))(a)
		}
	}
}
