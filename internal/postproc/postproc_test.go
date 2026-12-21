package postproc_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/postproc"
	"github.com/piwi3910/gonzbd/internal/store"
	"github.com/piwi3910/gonzbd/internal/worker"
)

// A tiny worker handler so the restart test can run a real re-exec'd worker.
func init() {
	worker.Register("extract", func(ctx context.Context, raw json.RawMessage, emit worker.Emitter) (any, error) {
		var t struct{ Mode string }
		_ = json.Unmarshal(raw, &t)
		switch t.Mode {
		case "block":
			emit.Progress(0, 0, "ready")
			<-ctx.Done()
			return nil, ctx.Err()
		case "fail":
			emit.Log("extraction exploded")
			return nil, errors.New("bad archive")
		}
		emit.Log("extracted")
		return map[string]any{"files": 2}, nil
	})
}

func TestMain(m *testing.M) {
	if os.Getenv("GONZBD_POSTPROC_TEST_CHILD") == "1" {
		ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM)
		code := worker.Serve(ctx, os.Args[1], os.Stdin, os.Stdout)
		stop()
		os.Exit(code)
	}
	os.Exit(m.Run())
}

type env struct {
	t     *testing.T
	path  string
	store *store.Store
	jobs  *job.Repo
}

func newEnv(t *testing.T) *env {
	t.Helper()
	e := &env{t: t, path: filepath.Join(t.TempDir(), "t.db")}
	e.open()
	return e
}

func (e *env) open() {
	s, err := store.Open(context.Background(), e.path)
	if err != nil {
		e.t.Fatal(err)
	}
	e.t.Cleanup(func() { _ = s.Close() })
	e.store, e.jobs = s, job.NewRepo(s)
}

// newJob creates a job and walks it to the given state.
func (e *env) newJob(to ...job.State) string {
	e.t.Helper()
	ctx := context.Background()
	j, err := e.jobs.Create(ctx, job.NewJob{Name: "j", NZB: []byte("<nzb/>")})
	if err != nil {
		e.t.Fatal(err)
	}
	for _, s := range append([]job.State{job.Queued, job.Downloading}, to...) {
		if err := e.jobs.Transition(ctx, j.ID, s, ""); err != nil {
			e.t.Fatal(err)
		}
	}
	return j.ID
}

func (e *env) state(id string) job.Job {
	e.t.Helper()
	j, err := e.jobs.Get(context.Background(), id)
	if err != nil {
		e.t.Fatal(err)
	}
	return j
}

type fakeStage struct {
	name   string
	state  job.State
	needed bool
	run    func(ctx context.Context, j job.Job) (postproc.StageResult, error)
	calls  atomic.Int32
}

func (f *fakeStage) Name() string                                  { return f.name }
func (f *fakeStage) State() job.State                              { return f.state }
func (f *fakeStage) Needed(context.Context, job.Job) (bool, error) { return f.needed, nil }
func (f *fakeStage) Run(ctx context.Context, j job.Job) (postproc.StageResult, error) {
	f.calls.Add(1)
	if f.run == nil {
		return postproc.StageResult{Log: []byte(f.name + " ok")}, nil
	}
	return f.run(ctx, j)
}

func TestPipelineWalksNeededStages(t *testing.T) {
	e := newEnv(t)
	id := e.newJob()
	verify := &fakeStage{name: "verify", state: job.Verifying, needed: true}
	repair := &fakeStage{name: "repair", state: job.Repairing}
	extract := &fakeStage{name: "extract", state: job.Extracting, needed: true}
	var finalized atomic.Int32
	p := postproc.New(postproc.Options{
		Jobs: e.jobs, Store: e.store, Stages: []postproc.Stage{verify, repair, extract},
		Finalize: func(ctx context.Context, j job.Job) error {
			finalized.Add(1)
			return e.jobs.Transition(ctx, j.ID, job.Completed, "")
		},
	})
	if err := p.Process(context.Background(), id); err != nil {
		t.Fatal(err)
	}
	if e.state(id).State != job.Completed || finalized.Load() != 1 || repair.calls.Load() != 0 {
		t.Fatalf("state %s finalized %d repair calls %d", e.state(id).State, finalized.Load(), repair.calls.Load())
	}
	h, _ := e.jobs.History(context.Background(), id)
	var got []string
	for _, tr := range h {
		got = append(got, string(tr.To))
	}
	if want := "submitted queued downloading verifying extracting finalizing completed"; strings.Join(got, " ") != want {
		t.Fatalf("history %v, want %s", got, want)
	}
	if b, err := p.Log(context.Background(), id, "extract"); err != nil || string(b) != "extract ok" {
		t.Fatalf("log %q %v", b, err)
	}
}

// TestStageRetriesBounded fails if a failing stage is retried without bound,
// or the failed job loses its explanation or the captured log.
func TestStageRetriesBounded(t *testing.T) {
	e := newEnv(t)
	id := e.newJob(job.Verifying)
	st := &fakeStage{name: "verify", state: job.Verifying, needed: true,
		run: func(context.Context, job.Job) (postproc.StageResult, error) {
			return postproc.StageResult{ExitCode: 9, Log: []byte("par2: disk on fire")}, errors.New("par2 exited with status 9")
		}}
	var finalized atomic.Int32
	p := postproc.New(postproc.Options{
		Jobs: e.jobs, Store: e.store, Stages: []postproc.Stage{st}, MaxAttempts: 3, Backoff: time.Millisecond,
		Finalize: func(context.Context, job.Job) error { finalized.Add(1); return nil },
	})
	if err := p.Process(context.Background(), id); err != nil {
		t.Fatal(err)
	}
	j := e.state(id)
	if j.State != job.Failed || st.calls.Load() != 3 || finalized.Load() != 0 {
		t.Fatalf("state %s, calls %d, finalized %d", j.State, st.calls.Load(), finalized.Load())
	}
	for _, want := range []string{"verify", "par2 exited with status 9", "see the stage log", "3 attempts"} {
		if !strings.Contains(j.Explanation, want) {
			t.Errorf("explanation %q lacks %q", j.Explanation, want)
		}
	}
	if b, err := p.Log(context.Background(), id, "verify"); err != nil || string(b) != "par2: disk on fire" {
		t.Fatalf("log %q %v", b, err)
	}
	at, err := p.Attempts(context.Background(), id)
	if err != nil || len(at) != 3 || at[2].Number != 3 || at[2].ExitCode != 9 || at[2].OK || !at[2].Finished {
		t.Fatalf("attempts %+v %v", at, err)
	}
}

func TestStageRetrySucceeds(t *testing.T) {
	e := newEnv(t)
	id := e.newJob()
	var n atomic.Int32
	st := &fakeStage{name: "extract", state: job.Extracting, needed: true,
		run: func(context.Context, job.Job) (postproc.StageResult, error) {
			if n.Add(1) < 3 {
				return postproc.StageResult{}, errors.New("flaky")
			}
			return postproc.StageResult{Outcome: json.RawMessage(`{"ok":1}`)}, nil
		}}
	p := postproc.New(postproc.Options{Jobs: e.jobs, Store: e.store, Stages: []postproc.Stage{st}, Backoff: time.Millisecond})
	if err := p.Process(context.Background(), id); err != nil {
		t.Fatal(err)
	}
	// No Finalize configured: the pipeline completes the job itself.
	if e.state(id).State != job.Completed || n.Load() != 3 {
		t.Fatalf("state %s runs %d", e.state(id).State, n.Load())
	}
}

// TestWorkerRestartRecovery fails if a job interrupted mid-extraction (worker
// killed with the old process, store reopened) is not re-run from its stage
// and completed by Reconcile.
func TestWorkerRestartRecovery(t *testing.T) {
	e := newEnv(t)
	id := e.newJob(job.Verifying, job.Extracting)
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	sup := worker.NewSupervisor(worker.Options{Exe: exe, Env: []string{"GONZBD_POSTPROC_TEST_CHILD=1"}, Grace: 500 * time.Millisecond})

	var mode atomic.Value
	mode.Store("block")
	started := make(chan struct{}, 1)
	extract := &fakeStage{name: "extract", state: job.Extracting, needed: true}
	extract.run = func(ctx context.Context, j job.Job) (postproc.StageResult, error) {
		return postproc.FromWorker(sup.Run(ctx, worker.Task{
			Kind: "extract", Payload: map[string]string{"mode": mode.Load().(string)},
			OnProgress: func(p worker.Progress) {
				if p.Msg == "ready" {
					select {
					case started <- struct{}{}:
					default:
					}
				}
			},
		}))
	}

	// First "process": extraction blocks inside a worker, then everything is
	// cancelled the way a shutdown or crash would.
	ctx, cancel := context.WithCancel(context.Background())
	p1 := postproc.New(postproc.Options{Jobs: e.jobs, Store: e.store, Supervisor: sup, Stages: []postproc.Stage{extract}, Backoff: time.Millisecond})
	done := make(chan error, 1)
	go func() { done <- p1.Process(ctx, id) }()
	select {
	case <-started:
	case <-time.After(20 * time.Second):
		t.Fatal("extraction never started")
	}
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("Process = %v, want context.Canceled", err)
	}
	if e.state(id).State != job.Extracting {
		t.Fatalf("interrupted job is %s, want extracting", e.state(id).State)
	}
	if err := e.store.Close(); err != nil {
		t.Fatal(err)
	}

	// Second "process": reopen the database, reconcile, extraction succeeds.
	e.open()
	mode.Store("ok")
	var finalized atomic.Int32
	p2 := postproc.New(postproc.Options{
		Jobs: e.jobs, Store: e.store, Supervisor: sup, Stages: []postproc.Stage{extract}, Backoff: time.Millisecond,
		Finalize: func(ctx context.Context, j job.Job) error {
			finalized.Add(1)
			return e.jobs.Transition(ctx, j.ID, job.Completed, "")
		},
	})
	ids, err := p2.Reconcile(context.Background())
	if err != nil || len(ids) != 1 || ids[0] != id {
		t.Fatalf("Reconcile = %v, %v", ids, err)
	}
	p2.Wait()
	if e.state(id).State != job.Completed || finalized.Load() != 1 {
		t.Fatalf("after restart: %s (%s), finalized %d", e.state(id).State, e.state(id).Explanation, finalized.Load())
	}
	at, _ := p2.Attempts(context.Background(), id)
	if len(at) != 3 || !strings.Contains(at[0].Error, "interrupted") || !at[1].OK {
		t.Fatalf("attempts %+v", at)
	}
	if b, err := p2.Log(context.Background(), id, "extract"); err != nil || !strings.Contains(string(b), "extracted") {
		t.Fatalf("log %q %v", b, err)
	}
}

// TestWorkerFailureKeepsLog fails if a worker's failure stops carrying its
// captured log and error text into the attempt record and the job.
func TestWorkerFailureKeepsLog(t *testing.T) {
	e := newEnv(t)
	id := e.newJob()
	exe, _ := os.Executable()
	sup := worker.NewSupervisor(worker.Options{Exe: exe, Env: []string{"GONZBD_POSTPROC_TEST_CHILD=1"}})
	st := &fakeStage{name: "extract", state: job.Extracting, needed: true}
	st.run = func(ctx context.Context, j job.Job) (postproc.StageResult, error) {
		return postproc.FromWorker(sup.Run(ctx, worker.Task{Kind: "extract", Payload: map[string]string{"mode": "fail"}}))
	}
	p := postproc.New(postproc.Options{Jobs: e.jobs, Store: e.store, Stages: []postproc.Stage{st}, MaxAttempts: 2, Backoff: time.Millisecond})
	if err := p.Process(context.Background(), id); err != nil {
		t.Fatal(err)
	}
	j := e.state(id)
	b, _ := p.Log(context.Background(), id, "extract")
	if j.State != job.Failed || !strings.Contains(j.Explanation, "bad archive") || !strings.Contains(string(b), "extraction exploded") {
		t.Fatalf("job %s %q, log %q", j.State, j.Explanation, b)
	}
}

func TestReconcileFinalizing(t *testing.T) {
	e := newEnv(t)
	id := e.newJob(job.Finalizing)
	st := &fakeStage{name: "extract", state: job.Extracting, needed: true}
	var finalized atomic.Int32
	p := postproc.New(postproc.Options{Jobs: e.jobs, Store: e.store, Stages: []postproc.Stage{st},
		Finalize: func(context.Context, job.Job) error { finalized.Add(1); return nil }})
	if ids, err := p.Reconcile(context.Background()); err != nil || len(ids) != 1 {
		t.Fatalf("%v %v", ids, err)
	}
	p.Wait()
	if e.state(id).State != job.Completed || finalized.Load() != 1 || st.calls.Load() != 0 {
		t.Fatalf("state %s finalized %d stage calls %d", e.state(id).State, finalized.Load(), st.calls.Load())
	}
}

// TestPausedPipelineStartsNoStage fails if SetPaused stops holding back new
// stages, or if resuming does not release them.
func TestPausedPipelineStartsNoStage(t *testing.T) {
	e := newEnv(t)
	id := e.newJob()
	st := &fakeStage{name: "extract", state: job.Extracting, needed: true}
	p := postproc.New(postproc.Options{Jobs: e.jobs, Store: e.store, Stages: []postproc.Stage{st}})
	p.SetPaused(true)
	done := make(chan error, 1)
	go func() { done <- p.Process(context.Background(), id) }()
	select {
	case err := <-done:
		t.Fatalf("Process finished while paused: %v", err)
	case <-time.After(200 * time.Millisecond):
	}
	if st.calls.Load() != 0 || e.state(id).State != job.Downloading {
		t.Fatalf("a stage started while paused: calls %d state %s", st.calls.Load(), e.state(id).State)
	}
	p.SetPaused(false)
	if err := <-done; err != nil || e.state(id).State != job.Completed {
		t.Fatalf("after resume: %v %s", err, e.state(id).State)
	}
}

func TestProcessGuards(t *testing.T) {
	e := newEnv(t)
	id := e.newJob()
	release := make(chan struct{})
	entered := make(chan struct{})
	st := &fakeStage{name: "extract", state: job.Extracting, needed: true,
		run: func(ctx context.Context, j job.Job) (postproc.StageResult, error) {
			close(entered)
			select {
			case <-release:
			case <-ctx.Done():
			}
			return postproc.StageResult{}, nil
		}}
	p := postproc.New(postproc.Options{Jobs: e.jobs, Store: e.store, Stages: []postproc.Stage{st}})
	done := make(chan error, 1)
	go func() { done <- p.Process(context.Background(), id) }()
	<-entered
	if err := p.Process(context.Background(), id); !errors.Is(err, postproc.ErrBusy) {
		t.Fatalf("second Process = %v, want ErrBusy", err)
	}
	if !p.Cancel(id) {
		t.Fatal("Cancel found no running job")
	}
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled Process = %v", err)
	}
	if err := p.Process(context.Background(), "nope"); !errors.Is(err, job.ErrNotFound) {
		t.Fatalf("unknown job: %v", err)
	}
}

// TestConcurrentProcessDifferentJobs fails if Process shares per-job state and
// concurrent jobs corrupt one another.
func TestConcurrentProcessDifferentJobs(t *testing.T) {
	e := newEnv(t)
	st := &fakeStage{name: "extract", state: job.Extracting, needed: true}
	p := postproc.New(postproc.Options{Jobs: e.jobs, Store: e.store, Stages: []postproc.Stage{st}})
	var ids []string
	for i := 0; i < 6; i++ {
		ids = append(ids, e.newJob())
	}
	var wg sync.WaitGroup
	for _, id := range ids {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := p.Process(context.Background(), id); err != nil {
				t.Errorf("%s: %v", id, err)
			}
		}()
	}
	wg.Wait()
	for _, id := range ids {
		if s := e.state(id).State; s != job.Completed {
			t.Errorf("%s is %s", id, s)
		}
	}
}

// TestCancelAndWaitStopsARunThatStartsAfterTheCancel: deleting a job whose download ends at
// that moment: the cancel finds no run, post-processing starts a moment later, and the delete
// must still stop it instead of waiting for its worker to end by itself.
// Fails if CancelAndWait only waits for a run (as Cancel then WaitStopped does): the stage here
// ends only when its context does, so the wait would run into its deadline.
func TestCancelAndWaitStopsARunThatStartsAfterTheCancel(t *testing.T) {
	e := newEnv(t)
	id := e.newJob()
	entered := make(chan struct{})
	st := &fakeStage{name: "extract", state: job.Extracting, needed: true,
		run: func(ctx context.Context, j job.Job) (postproc.StageResult, error) {
			close(entered)
			<-ctx.Done() // a worker that only the cancel ends
			return postproc.StageResult{}, nil
		}}
	p := postproc.New(postproc.Options{Jobs: e.jobs, Store: e.store, Stages: []postproc.Stage{st}})
	if p.Cancel(id) {
		t.Fatal("Cancel found a run before there was one")
	}
	done := make(chan error, 1)
	go func() { done <- p.Process(context.Background(), id) }()
	<-entered
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := p.CancelAndWait(ctx, id); err != nil {
		t.Fatalf("CancelAndWait: %v (the run that started after the cancel was not stopped)", err)
	}
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("Process = %v, want context.Canceled", err)
	}
	if p.Running(id) {
		t.Fatal("a run is still registered")
	}
}

// TestPipelineCommitsLazilyUntilCompleted counts the commits of a job's pass
// through verify, extract and finalize: the stage entries and the attempt
// records of the successful attempts do not wait for the disk; what is left
// synchronous is the finalize hook's own write (stands for the destination
// record before the publication) and the move to completed. Fails if a stage
// entry or a successful attempt goes back to a synchronous commit (each one
// costs a log sync on the job's critical path), or if a failed attempt is
// recorded lazily: it must be durable, it counts against MaxAttempts.
func TestPipelineCommitsLazilyUntilCompleted(t *testing.T) {
	e := newEnv(t)
	id := e.newJob()
	verify := &fakeStage{name: "verify", state: job.Verifying, needed: true}
	extract := &fakeStage{name: "extract", state: job.Extracting, needed: true}
	p := postproc.New(postproc.Options{
		Jobs: e.jobs, Store: e.store, Stages: []postproc.Stage{verify, extract},
		Finalize: func(ctx context.Context, j job.Job) error {
			// the destination record: an ordinary commit
			return e.store.Tx(ctx, func(tx *sql.Tx) error {
				_, err := tx.ExecContext(ctx, `UPDATE jobs SET output_path = ? WHERE id = ?`, "/out", j.ID)
				return err
			})
		},
	})
	total0, lazy0 := e.store.Commits()
	if err := p.Process(context.Background(), id); err != nil {
		t.Fatal(err)
	}
	total, lazy := e.store.Commits()
	total, lazy = total-total0, lazy-lazy0
	// entries: verifying, extracting, finalizing; attempts: begin and finish of verify, extract, finalize.
	if lazy != 9 || total-lazy != 2 {
		t.Fatalf("commits: %d lazy, %d synchronous; want 9 lazy (3 entries, 6 attempt records) and 2 synchronous (destination record, completed)", lazy, total-lazy)
	}
	if e.state(id).State != job.Completed {
		t.Fatalf("state %s", e.state(id).State)
	}

	// A failed attempt is an ordinary commit.
	id2 := e.newJob()
	bad := &fakeStage{name: "extract", state: job.Extracting, needed: true}
	bad.run = func(context.Context, job.Job) (postproc.StageResult, error) {
		return postproc.StageResult{}, errors.New("boom")
	}
	p2 := postproc.New(postproc.Options{Jobs: e.jobs, Store: e.store, Stages: []postproc.Stage{bad}, MaxAttempts: 1, Backoff: time.Millisecond})
	total0, lazy0 = e.store.Commits()
	if err := p2.Process(context.Background(), id2); err != nil {
		t.Fatal(err)
	}
	total, lazy = e.store.Commits()
	// lazy: entry verifying, entry extracting, begin; synchronous: finish (failed) and the failure.
	if total-total0-(lazy-lazy0) < 2 || lazy-lazy0 != 3 {
		t.Fatalf("failing stage: %d lazy, %d synchronous commits", lazy-lazy0, total-total0-(lazy-lazy0))
	}
}
