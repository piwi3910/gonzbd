package postproc_test

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/postproc"
)

// fakeGate is a durability gate the test opens by hand.
type fakeGate struct {
	open   chan struct{}
	opened atomic.Bool
}

func newGate() *fakeGate { return &fakeGate{open: make(chan struct{})} }

func (g *fakeGate) release() {
	if g.opened.CompareAndSwap(false, true) {
		close(g.open)
	}
}
func (g *fakeGate) pending(string) bool { return !g.opened.Load() }
func (g *fakeGate) await(ctx context.Context, _ string) error {
	select {
	case <-g.open:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (e *env) attemptCount(id string) int {
	e.t.Helper()
	var n int
	if err := e.store.Read().QueryRow(`SELECT COUNT(*) FROM stage_attempts WHERE job_id = ?`, id).Scan(&n); err != nil {
		e.t.Fatal(err)
	}
	return n
}

// TestStagesRunAheadOfTheGate: a job handed over while its final checkpoint is
// still running has its stages run before the gate opens, with no state change
// and no attempt row; once the gate opens the states and attempts are written
// in order and the job completes. Fails if a stage waits for the gate before it
// runs (no overlap), or if any row is written before it opens (a surviving
// state row would then no longer imply a durable download).
func TestStagesRunAheadOfTheGate(t *testing.T) {
	e := newEnv(t)
	id := e.newJob() // downloading
	g := newGate()
	ran := make(chan string, 4)
	mk := func(name string, st job.State) *fakeStage {
		f := &fakeStage{name: name, state: st, needed: true}
		f.run = func(context.Context, job.Job) (postproc.StageResult, error) {
			ran <- name
			return postproc.StageResult{Log: []byte(name + " ok")}, nil
		}
		return f
	}
	verify, repair := mk("verify", job.Verifying), mk("repair", job.Repairing)
	var finalized atomic.Int32
	var staged []string
	p := postproc.New(postproc.Options{
		Jobs: e.jobs, Store: e.store, Stages: []postproc.Stage{verify, repair},
		DurablePending: g.pending, AwaitDurable: g.await,
		OnStage: func(_ job.Job, stage string, _ time.Duration, _ error) { staged = append(staged, stage) },
		Finalize: func(ctx context.Context, j job.Job) error {
			if !g.opened.Load() {
				t.Error("finalize ran before the gate opened")
			}
			finalized.Add(1)
			return nil
		},
	})
	done := make(chan error, 1)
	go func() { done <- p.Process(context.Background(), id) }()
	for _, want := range []string{"verify", "repair"} {
		select {
		case got := <-ran:
			if got != want {
				t.Fatalf("stage %s ran, want %s", got, want)
			}
		case <-time.After(10 * time.Second):
			t.Fatalf("stage %s did not run ahead of the gate", want)
		}
	}
	time.Sleep(100 * time.Millisecond)
	if s := e.state(id).State; s != job.Downloading {
		t.Fatalf("job is %s before the gate opened, want downloading", s)
	}
	if n := e.attemptCount(id); n != 0 {
		t.Fatalf("%d attempt rows before the gate opened", n)
	}
	h, _ := e.jobs.History(context.Background(), id)
	before := len(h)
	g.release()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if e.state(id).State != job.Completed || finalized.Load() != 1 {
		t.Fatalf("state %s finalized %d", e.state(id).State, finalized.Load())
	}
	h, _ = e.jobs.History(context.Background(), id)
	var got []string
	for _, tr := range h[before:] {
		got = append(got, string(tr.To))
	}
	if want := "verifying repairing finalizing completed"; strings.Join(got, " ") != want {
		t.Fatalf("history after the gate %v, want %s", got, want)
	}
	at, _ := p.Attempts(context.Background(), id)
	if len(at) != 3 || at[0].Stage != "verify" || at[1].Stage != "repair" || at[2].Stage != "finalize" || !at[0].OK || !at[0].Finished {
		t.Fatalf("attempts %+v", at)
	}
	if verify.calls.Load() != 1 || repair.calls.Load() != 1 {
		t.Fatalf("stages ran %d and %d times, want once each", verify.calls.Load(), repair.calls.Load())
	}
	if b, err := p.Log(context.Background(), id, "repair"); err != nil || string(b) != "repair ok" {
		t.Fatalf("log %q %v", b, err)
	}
	if strings.Join(staged, ",") != "verify,repair,finalize" {
		t.Fatalf("OnStage saw %v", staged)
	}
}

// TestAheadFailureRunsTheStageAgainAfterTheGate: a stage that fails ahead of
// the gate writes nothing until the gate opens; then the failure is recorded as
// the stage's first attempt and the stage runs again through the normal
// attempts. Fails if the failure is written before the gate, lost, or the
// stage is not retried.
func TestAheadFailureRunsTheStageAgainAfterTheGate(t *testing.T) {
	e := newEnv(t)
	id := e.newJob()
	g := newGate()
	st := &fakeStage{name: "verify", state: job.Verifying, needed: true}
	st.run = func(context.Context, job.Job) (postproc.StageResult, error) {
		if st.calls.Load() == 1 {
			return postproc.StageResult{}, errors.New("flaky ahead")
		}
		return postproc.StageResult{Log: []byte("second")}, nil
	}
	p := postproc.New(postproc.Options{
		Jobs: e.jobs, Store: e.store, Stages: []postproc.Stage{st}, Backoff: time.Millisecond,
		DurablePending: g.pending, AwaitDurable: g.await,
	})
	done := make(chan error, 1)
	go func() { done <- p.Process(context.Background(), id) }()
	for st.calls.Load() < 1 {
		time.Sleep(5 * time.Millisecond)
	}
	time.Sleep(50 * time.Millisecond)
	if n := e.attemptCount(id); n != 0 || e.state(id).State != job.Downloading {
		t.Fatalf("a failed ahead run left %d attempts, state %s", n, e.state(id).State)
	}
	g.release()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	at, _ := p.Attempts(context.Background(), id)
	if st.calls.Load() != 2 || len(at) < 2 || at[0].OK || !at[1].OK || at[0].Error != "flaky ahead" || at[0].Stage != "verify" {
		t.Fatalf("calls %d attempts %+v", st.calls.Load(), at)
	}
	if e.state(id).State != job.Completed {
		t.Fatalf("state %s", e.state(id).State)
	}
}

// TestCancelAheadLeavesTheJobDownloading: cancelling while a stage runs ahead
// of the gate writes nothing, so a restart finds a downloading job and the
// engine takes it from its checkpoint. Fails if a cancel records an attempt or
// moves the job.
func TestCancelAheadLeavesTheJobDownloading(t *testing.T) {
	e := newEnv(t)
	id := e.newJob()
	g := newGate()
	started := make(chan struct{})
	st := &fakeStage{name: "extract", state: job.Extracting, needed: true}
	st.run = func(ctx context.Context, _ job.Job) (postproc.StageResult, error) {
		close(started)
		<-ctx.Done()
		return postproc.StageResult{}, ctx.Err()
	}
	p := postproc.New(postproc.Options{
		Jobs: e.jobs, Store: e.store, Stages: []postproc.Stage{st},
		DurablePending: g.pending, AwaitDurable: g.await,
	})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- p.Process(ctx, id) }()
	<-started
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("Process = %v, want context.Canceled", err)
	}
	if n := e.attemptCount(id); n != 0 || e.state(id).State != job.Downloading {
		t.Fatalf("attempts %d, state %s", n, e.state(id).State)
	}
}

// TestAheadAttemptRecordsAreLazy: the attempt records of stages that ran ahead
// of the gate are lazy commits (GONZBD-ADR-22), so after the gate the only
// synchronous commits of the job are the destination record and the
// completion. Fails if recordFinished goes back to an ordinary commit (two
// more synchronous commits for two ahead stages), or if the completion or the
// destination record turn lazy.
func TestAheadAttemptRecordsAreLazy(t *testing.T) {
	e := newEnv(t)
	id := e.newJob()
	g := newGate()
	verify := &fakeStage{name: "verify", state: job.Verifying, needed: true}
	extract := &fakeStage{name: "extract", state: job.Extracting, needed: true}
	p := postproc.New(postproc.Options{
		Jobs: e.jobs, Store: e.store, Stages: []postproc.Stage{verify, extract},
		DurablePending: g.pending, AwaitDurable: g.await,
		Finalize: func(ctx context.Context, j job.Job) error {
			return e.store.Tx(ctx, func(tx *sql.Tx) error { // the destination record
				_, err := tx.ExecContext(ctx, `UPDATE jobs SET output_path = ? WHERE id = ?`, "/out", j.ID)
				return err
			})
		},
	})
	done := make(chan error, 1)
	go func() { done <- p.Process(context.Background(), id) }()
	for verify.calls.Load() < 1 || extract.calls.Load() < 1 {
		time.Sleep(5 * time.Millisecond)
	}
	total0, lazy0 := e.store.Commits()
	g.release()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	total, lazy := e.store.Commits()
	total, lazy = total-total0, lazy-lazy0
	// lazy: 3 entries (verifying, extracting, finalizing), 2 ahead attempt
	// records, begin and finish of finalize. Synchronous: destination, completed.
	if lazy != 7 || total-lazy != 2 {
		t.Fatalf("after the gate: %d lazy and %d synchronous commits, want 7 lazy and 2 synchronous (destination record, completed)", lazy, total-lazy)
	}
	if e.state(id).State != job.Completed {
		t.Fatalf("state %s", e.state(id).State)
	}
}
