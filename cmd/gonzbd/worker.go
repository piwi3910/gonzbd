package main

import (
	"context"
	"fmt"
	"io"
	"os/signal"
	"syscall"

	_ "github.com/piwi3910/gonzbd/internal/stages" // registers the worker handlers
	"github.com/piwi3910/gonzbd/internal/worker"
)

// workerStartHook, when set by the faulttest build tag (faulttest.go), runs in
// a worker process before it reads its task.
var workerStartHook func(kind string)

// workerCmd runs a post-processing worker mode (`gonzbd repair|extract`). The
// supervisor in the main process starts it, writes one task line to stdin and
// reads progress and the result from stdout (GONZBD-ADR-3). Workers never open
// the database. SIGTERM cancels the handler's context; the supervisor
// escalates to SIGKILL for the whole process group if it does not exit.
func workerCmd(kind string, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) != 0 {
		fmt.Fprintf(stderr, "gonzbd %s: takes no arguments; it is started by gonzbd itself\n", kind)
		return 2
	}
	if workerStartHook != nil {
		workerStartHook(kind)
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()
	return worker.Serve(ctx, kind, stdin, stdout)
}
