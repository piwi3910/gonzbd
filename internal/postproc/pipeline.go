// Package postproc runs a job through its post-download stages (verify,
// repair, extract, finalize) with recorded attempts, bounded retries, a
// captured log per stage and restart recovery.
//
// Stages do the real work, usually by handing a task to the worker supervisor.
// The pipeline owns the job state transitions and the attempt records; it is
// the only writer, so workers never touch the database (GONZBD-ADR-3).
package postproc

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/store"
	"github.com/piwi3910/gonzbd/internal/worker"
)

// FinalizeStage is the name under which the finalize step records attempts and
// logs.
const FinalizeStage = "finalize"

// Errors returned by Process.
var (
	// ErrBusy means the job is already being processed.
	ErrBusy = errors.New("postproc: job is already being processed")
	// ErrWrongState means the job is not in a state post-processing can start from.
	ErrWrongState = errors.New("postproc: job is not in a post-processing state")
)

// logKey keys the log sink of a finalize attempt in its context.
type logKey struct{}

// maxFinalizeLog bounds the log a finalize attempt can record.
const maxFinalizeLog = 64 << 10

type logSink struct {
	mu  sync.Mutex
	buf []byte
}

func (l *logSink) bytes() []byte {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.buf
}

// WriteLog appends text to the log of the finalize attempt running under ctx,
// which is shown in the job's log next to the log of the other stages. It does
// nothing under any other context, and stops recording at a bound.
func WriteLog(ctx context.Context, text []byte) {
	l, _ := ctx.Value(logKey{}).(*logSink)
	if l == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if room := maxFinalizeLog - len(l.buf); room > 0 {
		l.buf = append(l.buf, text[:min(len(text), room)]...)
	}
}

// permanentError marks a stage failure that retrying cannot fix (a wrong
// password, too few recovery blocks).
type permanentError struct{ err error }

func (e permanentError) Error() string { return e.err.Error() }
func (e permanentError) Unwrap() error { return e.err }

// Permanent wraps err so the pipeline fails the job at once instead of
// retrying the stage.
func Permanent(err error) error {
	if err == nil {
		return nil
	}
	return permanentError{err}
}

// holdError asks the pipeline to pause the job and wait for the user instead
// of failing it (an encrypted archive no password opens, an unwanted file).
type holdError struct {
	kind string
	err  error
}

func (e holdError) Error() string { return e.err.Error() }
func (e holdError) Unwrap() error { return e.err }

// Hold wraps err so the pipeline pauses the job with err as the reason the
// user sees, recorded as a hold of the given kind (job.HoldUnwanted,
// job.HoldEncrypted), instead of retrying the stage or failing the job.
func Hold(kind string, err error) error {
	if err == nil {
		return nil
	}
	return holdError{kind: kind, err: err}
}

// StageResult is what a stage reports for one attempt; it is stored with the
// attempt even when the attempt failed.
type StageResult struct {
	Outcome  json.RawMessage // parsed outcome of the worker, if any
	ExitCode int
	Log      []byte // already capped by the supervisor
}

// Stage is one post-processing step.
type Stage interface {
	// Name identifies the stage in attempts, logs and failure explanations.
	Name() string
	// State is the job state while the stage runs: verifying, repairing or
	// extracting.
	State() job.State
	// Needed reports whether the stage has to run for this job; a stage that
	// is not needed is skipped without a state transition.
	Needed(ctx context.Context, j job.Job) (bool, error)
	// Run executes the stage. It must honour ctx (cancel means the process or
	// shutdown is stopping) and return a non-nil error when the stage failed;
	// the StageResult is recorded either way.
	Run(ctx context.Context, j job.Job) (StageResult, error)
}

// Options configures a Pipeline.
type Options struct {
	Jobs       *job.Repo
	Store      *store.Store
	Supervisor *worker.Supervisor // used by stages; exposed through Supervisor()
	Stages     []Stage            // in execution order
	// Finalize publishes the output and, normally, moves the job to
	// completed. If the job is still finalizing when it returns nil, the
	// pipeline completes it. Nil means "just complete".
	Finalize    func(ctx context.Context, j job.Job) error
	MaxAttempts int           // per stage, restarts included; default 3
	Backoff     time.Duration // base of the exponential wait between attempts; default 2s
	Logger      *slog.Logger
	// OnStage, when set, is called once per finished stage attempt (not for
	// attempts a shutdown or cancellation interrupted) with the job, the
	// stage name, how long the attempt took and its error. It feeds the
	// stage-timing telemetry and must not block.
	OnStage func(j job.Job, stage string, took time.Duration, err error)
	// AfterFail, when set, is called right after a job was recorded as failed,
	// while its run is still registered (see WaitStopped). Tests use it to
	// hold that window open.
	AfterFail func(jobID string)
	// DurablePending and AwaitDurable are the overlap of post-processing with
	// the final data fsync of a download. DurablePending reports whether the
	// job's final checkpoint (the fsync of its files and the commit that
	// records them) is still running; AwaitDurable blocks until it committed
	// or ctx ends. While it is pending, a job that is still downloading has
	// its stages run ahead of the gate without any database write; see
	// Process. Both nil means every stage waits for the checkpoint, as before.
	DurablePending func(jobID string) bool
	AwaitDurable   func(ctx context.Context, jobID string) error
}

// Pipeline walks jobs through the configured stages.
type Pipeline struct {
	o   Options
	log *slog.Logger

	mu      sync.Mutex
	running map[string]*run
	paused  bool
	resume  chan struct{} // closed when unpaused; replaced on pause
	// heldCats are the categories a schedule rule scoped to them keeps from
	// starting stages (lower-case names); changed is closed and replaced
	// whenever they change. See SetCategoriesPaused.
	heldCats map[string]bool
	changed  chan struct{}

	bg sync.WaitGroup
}

// New returns a Pipeline.
func New(o Options) *Pipeline {
	if o.MaxAttempts <= 0 {
		o.MaxAttempts = 3
	}
	if o.Backoff <= 0 {
		o.Backoff = 2 * time.Second
	}
	l := o.Logger
	if l == nil {
		l = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	return &Pipeline{o: o, log: l, running: map[string]*run{}, changed: make(chan struct{})}
}

// Supervisor returns the supervisor the pipeline was configured with, for
// stage implementations.
func (p *Pipeline) Supervisor() *worker.Supervisor { return p.o.Supervisor }

// FromWorker converts a supervisor result into a StageResult and the stage
// error: a cancelled run returns the context error, a failed task an error
// carrying the worker's explanation. Stages call it as
// `return postproc.FromWorker(sup.Run(ctx, task))`.
func FromWorker(res worker.Result, err error) (StageResult, error) {
	sr := StageResult{Outcome: res.Outcome, ExitCode: res.ExitCode, Log: res.Log}
	if err != nil {
		return sr, err
	}
	if !res.OK {
		return sr, errors.New(res.Err)
	}
	return sr, nil
}

// SetPaused pauses or resumes post-processing. While paused no new stage
// starts; stages already running finish.
func (p *Pipeline) SetPaused(paused bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if paused == p.paused {
		return
	}
	p.paused = paused
	if paused {
		p.resume = make(chan struct{})
	} else {
		close(p.resume)
	}
}

// categoryKey is how a job's category is matched: lower case, "" for the
// default category ("*"), the key the engine's PolicyKey gives.
func categoryKey(c string) string {
	if c == "*" {
		return ""
	}
	return strings.ToLower(c)
}

// SetCategoriesPaused makes post-processing wait for the jobs of the given
// categories (keys as categoryKey makes them) even while the global pause is off: a
// schedule rule scoped to categories pauses it for them only (GONZBD-144).
// Stages already running finish. A nil map lifts every such hold.
func (p *Pipeline) SetCategoriesPaused(cats map[string]bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.heldCats = cats
	close(p.changed)
	p.changed = make(chan struct{})
}

func (p *Pipeline) waitUnpaused(ctx context.Context, category string) error {
	for {
		p.mu.Lock()
		paused := p.paused
		if !paused && !p.heldCats[categoryKey(category)] {
			p.mu.Unlock()
			return ctx.Err()
		}
		var ch chan struct{}
		if paused {
			ch = p.resume
		}
		changed := p.changed
		p.mu.Unlock()
		select {
		case <-ch:
		case <-changed:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

// Cancel stops the running Process of the job (its stage's context is
// cancelled, which makes the supervisor kill the worker's process group). It
// reports whether the job was running. The job's state is left to the caller.
func (p *Pipeline) Cancel(jobID string) bool {
	p.mu.Lock()
	r, ok := p.running[jobID]
	p.mu.Unlock()
	if ok {
		r.cancel()
	}
	return ok
}

// run is a Process in progress; done closes when it has returned, which is
// after its worker's process group was killed and reaped.
type run struct {
	cancel context.CancelFunc
	done   chan struct{}
}

// WaitStopped blocks until no Process of the job is running (at once when
// none is) or ctx ends. Cancel then WaitStopped is how a caller makes sure the
// job's worker is gone before it removes the files the worker reads.
func (p *Pipeline) WaitStopped(ctx context.Context, jobID string) error {
	for {
		p.mu.Lock()
		r, ok := p.running[jobID]
		p.mu.Unlock()
		if !ok {
			return nil
		}
		select {
		case <-r.done:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

// CancelAndWait cancels every Process of the job and waits until none is
// running, or ctx ends. Unlike Cancel then WaitStopped it also cancels a run
// that registered after the first cancel found none: a job whose download
// ends while it is being deleted is handed to post-processing at that moment,
// and that run, started a moment too late for the cancel, would otherwise be
// waited for until its worker ended on its own.
func (p *Pipeline) CancelAndWait(ctx context.Context, jobID string) error {
	for {
		p.mu.Lock()
		r, ok := p.running[jobID]
		p.mu.Unlock()
		if !ok {
			return nil
		}
		r.cancel()
		select {
		case <-r.done:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

// Running reports whether a Process of the job is running.
func (p *Pipeline) Running(jobID string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	_, ok := p.running[jobID]
	return ok
}

// Wait blocks until the background runs started by Reconcile have finished.
func (p *Pipeline) Wait() { p.bg.Wait() }

// Reconcile re-runs jobs a restart interrupted: every job found verifying,
// repairing, extracting or finalizing gets its current stage run again from
// the start. The runs happen in the background (Wait joins them); the IDs of
// the jobs picked up are returned. Call it once at startup, after the engine
// reconciled, with Engine Options.PostProcessReconciles set.
func (p *Pipeline) Reconcile(ctx context.Context) ([]string, error) {
	jobs, err := p.o.Jobs.List(ctx, job.ListFilter{
		States: []job.State{job.Verifying, job.Repairing, job.Extracting, job.Finalizing},
	})
	if err != nil {
		return nil, fmt.Errorf("postproc: reconcile: %w", err)
	}
	ids := make([]string, 0, len(jobs))
	for _, j := range jobs {
		ids = append(ids, j.ID)
		p.bg.Add(1)
		go func() {
			defer p.bg.Done()
			if err := p.Process(ctx, j.ID); err != nil && !errors.Is(err, context.Canceled) {
				p.log.Error("post-processing after restart failed", "job", j.ID, "err", err)
			}
		}()
	}
	return ids, nil
}

// Process runs the job through the stages, resuming at the stage matching its
// current state (a job in extracting re-runs extraction). It returns nil when
// the job reached completed or failed (a failure is recorded on the job with
// its explanation) and an error when processing could not finish: ctx was
// cancelled or the store failed. It is safe to call concurrently for
// different jobs; a second call for a running job returns ErrBusy.
func (p *Pipeline) Process(ctx context.Context, jobID string) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	p.mu.Lock()
	if _, busy := p.running[jobID]; busy {
		p.mu.Unlock()
		return ErrBusy
	}
	r := &run{cancel: cancel, done: make(chan struct{})}
	p.running[jobID] = r
	p.mu.Unlock()
	defer func() {
		p.mu.Lock()
		delete(p.running, jobID)
		p.mu.Unlock()
		close(r.done)
	}()

	j, err := p.o.Jobs.Get(ctx, jobID)
	if err != nil {
		return err
	}
	switch j.State {
	case job.Downloading, job.Verifying, job.Repairing, job.Extracting, job.Finalizing, job.WaitingForSpace, job.Failed:
	default:
		return fmt.Errorf("%w: %s is %s", ErrWrongState, jobID, j.State)
	}

	start := 0
	if j.State == job.Finalizing {
		start = len(p.o.Stages)
	} else {
		for i, s := range p.o.Stages {
			if s.State() == j.State {
				start = i
				break
			}
		}
	}
	// Ahead of the gate. A job handed over while its final checkpoint still
	// runs (j is downloading and the gate is pending) runs its stages with no
	// database write at all: no state change, no attempt record. The rows are
	// written by settle once the checkpoint committed. The commit log is
	// ordered, so a state row that survives a power failure implies the
	// checkpoint commit before it survived, and that commit follows the fsync
	// of the data: a power loss inside the window leaves the job downloading
	// with its old bitmap, the engine downloads again what the bitmap does not
	// claim and post-processing starts over. Output of a stage that ran ahead is
	// never recorded or published before the gate.
	early := j.State == job.Downloading && p.o.AwaitDurable != nil && p.o.DurablePending != nil && p.o.DurablePending(jobID)
	var ahead []aheadStage
	var failed *aheadStage // a stage that failed ahead of the gate
	for _, s := range p.o.Stages[start:] {
		if err := p.waitUnpaused(ctx, j.Category); err != nil {
			return err
		}
		if j, err = p.o.Jobs.Get(ctx, jobID); err != nil {
			return err
		}
		if j.State == job.Cancelled {
			return nil
		}
		need, err := s.Needed(ctx, j)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return p.fail(ctx, j, s.Name(), fmt.Errorf("deciding whether the stage is needed: %w", err), 0)
		}
		if !need {
			continue
		}
		if early && p.o.DurablePending(jobID) {
			a, ok := p.runAhead(ctx, j, s)
			if ok {
				ahead = append(ahead, a)
				continue
			}
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if a.err != nil {
				failed = &a
			}
		}
		if early {
			if err := p.settle(ctx, &j, ahead); err != nil {
				return err
			}
			early, ahead = false, nil
		}
		if err := p.enter(ctx, &j, s.State()); err != nil {
			return err
		}
		prior := 0
		var priorErr error
		if failed != nil && failed.stage == s {
			// The failed run ahead of the gate counts as an attempt of the stage,
			// recorded now, so the retry limit and the log are as if it had run
			// after the gate. A failure no retry can change just runs again.
			var hold holdError
			var perm permanentError
			if !errors.As(failed.err, &hold) && !errors.As(failed.err, &perm) {
				if err := p.recordFinished(ctx, jobID, *failed); err != nil {
					return err
				}
				prior, priorErr = 1, failed.err
				if p.o.OnStage != nil {
					p.o.OnStage(j, s.Name(), failed.end.Sub(failed.start), failed.err)
				}
			}
			failed = nil
		}
		done, err := p.attempts(ctx, j, s.Name(), prior, priorErr, s.Run)
		if err != nil || !done {
			return err
		}
	}

	if early {
		if err := p.settle(ctx, &j, ahead); err != nil {
			return err
		}
	}
	if err := p.waitUnpaused(ctx, j.Category); err != nil {
		return err
	}
	if j, err = p.o.Jobs.Get(ctx, jobID); err != nil {
		return err
	}
	if j.State == job.Cancelled {
		return nil
	}
	if j.State != job.Finalizing {
		// Lazy: the publish records its destination with an ordinary commit
		// before it renames anything, and that commit makes this one durable.
		if err := p.o.Jobs.TransitionLazy(ctx, jobID, job.Finalizing, ""); err != nil {
			return err
		}
		j.State = job.Finalizing
	}
	done, err := p.attempts(ctx, j, FinalizeStage, 0, nil, func(ctx context.Context, j job.Job) (StageResult, error) {
		if p.o.Finalize == nil {
			return StageResult{}, nil
		}
		sink := &logSink{}
		err := p.o.Finalize(context.WithValue(ctx, logKey{}, sink), j)
		return StageResult{Log: sink.bytes()}, err
	})
	if err != nil || !done {
		return err
	}
	if cur, err := p.o.Jobs.Get(ctx, jobID); err != nil {
		return err
	} else if cur.State == job.Finalizing {
		return p.o.Jobs.Transition(ctx, jobID, job.Completed, "")
	}
	return nil
}

// enter moves the job into the state of the stage about to run. The state
// machine only reaches repairing and extracting through verifying, so a job
// coming straight from downloading is routed through it.
//
// The moves are lazy commits (see store.TxLazy). The data files are on disk
// before a stage starts, and the stages are re-runnable from them, so a stage
// entry that a power failure loses leaves the job in an earlier state that
// startup reconciliation resumes: the engine requeues a downloading job and
// finds its files complete, the pipeline re-runs a verifying, repairing or
// extracting job from the start of that stage. The destination record before
// the publication is an ordinary commit and makes every earlier lazy one
// durable, so nothing irreversible happens on top of a lost one.
func (p *Pipeline) enter(ctx context.Context, j *job.Job, to job.State) error {
	if j.State == to {
		return nil
	}
	if !job.CanTransition(j.State, to) && job.CanTransition(j.State, job.Verifying) && job.CanTransition(job.Verifying, to) {
		if err := p.o.Jobs.TransitionLazy(ctx, j.ID, job.Verifying, ""); err != nil {
			return err
		}
		j.State = job.Verifying
	}
	if err := p.o.Jobs.TransitionLazy(ctx, j.ID, to, ""); err != nil {
		return err
	}
	j.State = to
	return nil
}

// attempts runs fn up to MaxAttempts times, recording each attempt. It
// returns done=true when an attempt succeeded. When the attempts are used up
// the job is failed and done=false with a nil error.
//
// prior is the number of failed attempts already recorded this run (a stage
// that failed ahead of the final checkpoint), priorErr the last one's error.
func (p *Pipeline) attempts(ctx context.Context, j job.Job, stage string, prior int, priorErr error, fn func(context.Context, job.Job) (StageResult, error)) (bool, error) {
	// Attempts a restart or a cancellation interrupted count as used.
	failures, err := p.closeInterrupted(ctx, j.ID, stage)
	if err != nil {
		return false, err
	}
	var lastErr error
	if failures > 0 {
		lastErr = job.WithCode(job.CodeInterrupted, errors.New("interrupted by a restart"))
	}
	if prior > 0 {
		failures += prior
		lastErr = priorErr
	}
	for {
		if failures >= p.o.MaxAttempts {
			return false, p.fail(ctx, j, stage, lastErr, failures)
		}
		if err := p.waitUnpaused(ctx, j.Category); err != nil {
			return false, err
		}
		id, n, err := p.beginAttempt(ctx, j.ID, stage)
		if err != nil {
			return false, err
		}
		p.log.Info("post-processing stage started", "job", j.ID, "stage", stage, "attempt", n)
		t0 := time.Now()
		res, runErr := fn(ctx, j)
		if ctx.Err() == nil && p.o.OnStage != nil {
			p.o.OnStage(j, stage, time.Since(t0), runErr)
		}
		if ctx.Err() != nil {
			// Shutdown or cancel: leave the attempt unfinished so a restart
			// counts it, and report the interruption.
			return false, ctx.Err()
		}
		if err := p.finishAttempt(ctx, id, stage, res, runErr); err != nil {
			return false, err
		}
		if runErr == nil {
			return true, nil
		}
		failures++
		lastErr = runErr
		p.log.Warn("post-processing stage failed", "job", j.ID, "stage", stage, "attempt", n, "err", runErr)
		var hold holdError
		if errors.As(runErr, &hold) {
			if err := p.o.Jobs.Hold(ctx, j.ID, hold.kind, runErr.Error()); err != nil {
				return false, err
			}
			p.log.Info("post-processing held for the user", "job", j.ID, "stage", stage, "reason", runErr.Error())
			return false, nil
		}
		var perm permanentError
		if errors.As(runErr, &perm) {
			return false, p.fail(ctx, j, stage, runErr, failures)
		}
		if failures >= p.o.MaxAttempts {
			continue
		}
		wait := p.o.Backoff << (failures - 1)
		select {
		case <-ctx.Done():
			return false, ctx.Err()
		case <-time.After(wait):
		}
	}
}

// stageCode is the code of a failure of stage that no more specific code was
// recorded for.
func stageCode(stage string) job.FailureCode {
	switch stage {
	case "verify":
		return job.CodeVerifyFailed
	case "repair":
		return job.CodeRepairInsufficient
	case "extract":
		return job.CodeExtractFailed
	case FinalizeStage:
		return job.CodePublishFailed
	}
	return job.CodeFailed
}

// reasonStage names stage the way job.DefaultReason does.
func reasonStage(stage string) string {
	if stage == FinalizeStage {
		return "publish"
	}
	return stage
}

// fail moves the job to failed with an explanation naming the stage, the
// error and where the log is.
func (p *Pipeline) fail(ctx context.Context, j job.Job, stage string, cause error, attempts int) error {
	if cause == nil {
		cause = errors.New("unknown error")
	}
	why := fmt.Sprintf("%s failed", stage)
	if attempts > 1 {
		why += fmt.Sprintf(" after %d attempts", attempts)
	}
	why += fmt.Sprintf(": %v; see the stage log", cause)
	reason, ok := job.ReasonOf(cause, reasonStage(stage))
	if !ok {
		reason = job.DefaultReason(reasonStage(stage), job.CodeOf(cause, stageCode(stage)), cause.Error())
	}
	if err := p.o.Jobs.FailWith(ctx, j.ID, job.CodeOf(cause, reason.Failure()), reason, why); err != nil {
		return err
	}
	p.log.Error("post-processing failed", "job", j.ID, "stage", stage, "reason", why)
	if p.o.AfterFail != nil {
		p.o.AfterFail(j.ID)
	}
	return nil
}

// aheadStage is a stage that ran before the job's final checkpoint committed.
type aheadStage struct {
	stage      Stage
	state      job.State
	start, end time.Time
	res        StageResult
	err        error // set when the stage failed ahead of the gate
}

// runAhead runs s with no database write. ok is false when it failed, was
// cancelled or panicked: a failure is recorded as an attempt once the gate is
// open (a panic or cancel leaves nothing), and the stage then runs again with
// its retries.
func (p *Pipeline) runAhead(ctx context.Context, j job.Job, s Stage) (a aheadStage, ok bool) {
	a = aheadStage{stage: s, state: s.State(), start: time.Now()}
	defer func() {
		if r := recover(); r != nil {
			p.log.Error("post-processing stage ahead of the checkpoint panicked; it runs again after it", "job", j.ID, "stage", s.Name(), "panic", r)
			a.err = nil
			ok = false
		}
	}()
	p.log.Info("post-processing stage started ahead of the final checkpoint", "job", j.ID, "stage", s.Name())
	res, err := s.Run(ctx, j)
	a.end = time.Now()
	a.res = res
	if err != nil {
		if ctx.Err() == nil {
			p.log.Warn("post-processing stage failed ahead of the final checkpoint; the failure is recorded after it", "job", j.ID, "stage", s.Name(), "err", err)
		}
		a.err = err
		return a, false
	}
	return a, true
}

// settle waits for the final checkpoint of the job to commit, then writes what
// the stages that ran ahead of it would have written: the move into each
// stage's state and one finished attempt record.
func (p *Pipeline) settle(ctx context.Context, j *job.Job, ahead []aheadStage) error {
	if err := p.o.AwaitDurable(ctx, j.ID); err != nil {
		return err
	}
	if len(ahead) == 0 {
		return nil
	}
	if cur, err := p.o.Jobs.Get(ctx, j.ID); err != nil {
		return err
	} else if cur.State == job.Cancelled {
		return ctx.Err()
	}
	for _, a := range ahead {
		if err := p.enter(ctx, j, a.state); err != nil {
			return err
		}
		if err := p.recordFinished(ctx, j.ID, a); err != nil {
			return err
		}
		if p.o.OnStage != nil {
			p.o.OnStage(*j, a.stage.Name(), a.end.Sub(a.start), nil)
		}
	}
	return nil
}

// recordFinished stores the attempt of a stage that ran ahead, in one commit.
// Like finishAttempt, a successful attempt is a lazy commit (GONZBD-ADR-22: the
// destination record before the publication makes it durable); a failed one is
// an ordinary commit, as its error and log are what the user is shown.
func (p *Pipeline) recordFinished(ctx context.Context, jobID string, a aheadStage) error {
	ok, msg := 1, ""
	if a.err != nil {
		ok, msg = 0, a.err.Error()
	}
	txf := p.o.Store.TxLazy
	if a.err != nil {
		txf = p.o.Store.Tx
	}
	err := txf(ctx, func(tx *sql.Tx) error {
		var n int
		if err := tx.QueryRowContext(ctx,
			`SELECT COALESCE(MAX(attempt), 0) + 1 FROM stage_attempts WHERE job_id = ? AND stage = ?`,
			jobID, a.stage.Name()).Scan(&n); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx,
			`INSERT INTO stage_attempts(job_id, stage, attempt, started_at, finished_at, ok, exit_code, outcome, error, log)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			jobID, a.stage.Name(), n, a.start.UTC().Format(tsFmt), a.end.UTC().Format(tsFmt), ok, a.res.ExitCode, string(a.res.Outcome), msg, a.res.Log)
		return err
	})
	if err != nil {
		return fmt.Errorf("postproc: recording attempt: %w", err)
	}
	return nil
}
