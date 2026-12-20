//go:build faulttest

// Fault-injection hooks for the black-box fault suite (test/fault, GONZBD-95).
//
// This file is compiled only with `-tags faulttest`; release builds contain
// none of it. The suite builds the binary with the tag and drives it through
// environment variables, so kills and failures hit a real process. Every
// hook is inert unless its variable is set. See docs/fault-tests.md.
//
//	GONZBD_TEST_ENGINE            engine knobs, "key=value,..." with keys
//	                              checkpoint, lag, fsync (a delay added to every
//	                              data fsync, a slow disk), backoff, space (durations) and
//	                              attempts (int); short intervals make
//	                              checkpoints, retries and space polls fast.
//	GONZBD_TEST_FREE_SPACE_FILE   file holding the free bytes the engine sees
//	                              on every directory; absent or unreadable
//	                              means the real free space (a simulated
//	                              full disk that needs no root or tmpfs).
//	GONZBD_TEST_STAGE_BACKOFF     post-processing retry backoff base.
//	GONZBD_TEST_STAGE_ATTEMPTS    post-processing attempts per stage.
//	GONZBD_TEST_HOLD              "before-finalize", "before-publish" or
//	                              "after-publish": block forever around the
//	                              atomic publication so a kill lands exactly
//	                              there. before-finalize is the finalize stage
//	                              entered, nothing of it done: the job's last
//	                              state changes are still lazy commits.
//	GONZBD_TEST_HOLD_MARKER       file created when the hold is reached.
//	GONZBD_TEST_HOLD_FOR          how long the hold lasts (default: until killed).
//	GONZBD_TEST_WORKER_DIR        directory where each worker records
//	                              "<kind>.<pid>" when it starts.
//	GONZBD_TEST_WORKER_DELAY      how long a worker idles before its task.
//	GONZBD_TEST_WORKER_CRASH      "segv:N" makes the first N workers die of
//	                              SIGSEGV before doing anything.
package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/piwi3910/gonzbd/internal/engine"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/postproc"
	"github.com/piwi3910/gonzbd/internal/stages"
	"github.com/piwi3910/gonzbd/internal/storage"
)

func init() {
	engineOptionsHook = faultEngine
	pipelineOptionsHook = faultPipeline
	stageOptionsHook = faultStages
	workerStartHook = faultWorker
}

func faultEngine(o *engine.Options) {
	for _, kv := range strings.Split(os.Getenv("GONZBD_TEST_ENGINE"), ",") {
		k, v, ok := strings.Cut(strings.TrimSpace(kv), "=")
		if !ok {
			continue
		}
		d, _ := time.ParseDuration(v)
		n, _ := strconv.Atoi(v)
		switch k {
		case "checkpoint":
			o.CheckpointInterval = d
		case "lag":
			o.FsyncLag = d
		case "fsync":
			o.SyncFile = func(f *os.File) error { time.Sleep(d); return f.Sync() } // a slow disk
		case "backoff":
			o.Backoff = d
		case "space":
			o.SpaceCheckInterval = d
		case "attempts":
			o.MaxAttempts = n
		}
	}
	if f := os.Getenv("GONZBD_TEST_FREE_SPACE_FILE"); f != "" {
		o.FreeSpace = func(dir string) (uint64, error) {
			if b, err := os.ReadFile(f); err == nil { //nolint:gosec // test hook
				if n, err := strconv.ParseUint(strings.TrimSpace(string(b)), 10, 64); err == nil {
					return n, nil
				}
			}
			return storage.FreeSpace(dir)
		}
	}
}

func faultPipeline(o *postproc.Options) {
	if d, err := time.ParseDuration(os.Getenv("GONZBD_TEST_STAGE_BACKOFF")); err == nil {
		o.Backoff = d
	}
	if n, err := strconv.Atoi(os.Getenv("GONZBD_TEST_STAGE_ATTEMPTS")); err == nil {
		o.MaxAttempts = n
	}
	if os.Getenv("GONZBD_TEST_HOLD") == "before-finalize" {
		fin := o.Finalize
		o.Finalize = func(ctx context.Context, j job.Job) error {
			faultHold()
			return fin(ctx, j)
		}
	}
	if os.Getenv("GONZBD_TEST_HOLD") == "after-publish" {
		fin := o.Finalize
		o.Finalize = func(ctx context.Context, j job.Job) error {
			if err := fin(ctx, j); err != nil {
				return err
			}
			faultHold()
			return nil
		}
	}
}

func faultStages(o *stages.Options) {
	if os.Getenv("GONZBD_TEST_HOLD") == "before-publish" {
		o.Publish.BeforeCommit = func(string) error { faultHold(); return nil }
	}
}

// faultHold announces itself and blocks until the process is killed.
func faultHold() {
	if m := os.Getenv("GONZBD_TEST_HOLD_MARKER"); m != "" {
		_ = os.WriteFile(m, []byte("held\n"), 0o600) //nolint:gosec // test hook
	}
	d := 10 * time.Minute
	if v, err := time.ParseDuration(os.Getenv("GONZBD_TEST_HOLD_FOR")); err == nil {
		d = v
	}
	time.Sleep(d)
}

func faultWorker(kind string) {
	if dir := os.Getenv("GONZBD_TEST_WORKER_DIR"); dir != "" {
		_ = os.WriteFile(filepath.Join(dir, fmt.Sprintf("%s.%d", kind, os.Getpid())), nil, 0o600) //nolint:gosec // test hook
		if n, ok := strings.CutPrefix(os.Getenv("GONZBD_TEST_WORKER_CRASH"), "segv:"); ok {
			limit, _ := strconv.Atoi(n)
			for i := 1; i <= limit; i++ {
				f, err := os.OpenFile(filepath.Join(dir, fmt.Sprintf("crash.%d", i)), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600) //nolint:gosec // test hook
				if err != nil {
					continue
				}
				_ = f.Close()
				_ = syscall.Kill(os.Getpid(), syscall.SIGSEGV)
				time.Sleep(time.Minute) // the signal ends the process
			}
		}
	}
	if d, err := time.ParseDuration(os.Getenv("GONZBD_TEST_WORKER_DELAY")); err == nil {
		time.Sleep(d)
	}
}
