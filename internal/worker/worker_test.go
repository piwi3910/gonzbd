package worker_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/schedule"
	"github.com/piwi3910/gonzbd/internal/worker"
)

func newSup(t *testing.T, o worker.Options) *worker.Supervisor {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	o.Exe = exe
	o.Env = append(o.Env, childEnv)
	if o.Grace == 0 {
		o.Grace = 500 * time.Millisecond
	}
	return worker.NewSupervisor(o)
}

func pidsFromLog(t *testing.T, log []byte) []int {
	t.Helper()
	var pids []int
	for _, l := range strings.Split(string(log), "\n") {
		if p, ok := strings.CutPrefix(l, "pid "); ok {
			n, err := strconv.Atoi(strings.TrimSpace(p))
			if err != nil {
				t.Fatalf("bad pid line %q", l)
			}
			pids = append(pids, n)
		}
	}
	return pids
}

func waitGone(t *testing.T, group int, pids []int) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		alive := worker.GroupAlive(group)
		for _, p := range pids {
			if !errors.Is(syscall.Kill(p, 0), syscall.ESRCH) {
				alive = true
			}
		}
		if !alive {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("processes of group %d (pids %v) still alive after Run returned", group, pids)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// TestWorkerReexecModes fails if the repair/extract re-exec path, the
// versioned protocol or its version check stop working.
func TestWorkerReexecModes(t *testing.T) {
	s := newSup(t, worker.Options{})
	for _, kind := range []string{"repair", "extract"} {
		var mu sync.Mutex
		var events []worker.Progress
		res, err := s.Run(context.Background(), worker.Task{
			Kind: kind, Payload: testTask{Mode: "echo", Text: kind},
			OnProgress: func(p worker.Progress) { mu.Lock(); events = append(events, p); mu.Unlock() },
		})
		if err != nil || !res.OK || res.ExitCode != 0 {
			t.Fatalf("%s: res=%+v err=%v", kind, res, err)
		}
		var out struct {
			Echo string
			PID  int
		}
		if err := json.Unmarshal(res.Outcome, &out); err != nil || out.Echo != kind {
			t.Fatalf("%s: outcome %s (%v)", kind, res.Outcome, err)
		}
		if out.PID == os.Getpid() || out.PID != res.PID {
			t.Fatalf("%s: handler ran in pid %d, child pid %d: not a re-exec", kind, out.PID, res.PID)
		}
		mu.Lock()
		if len(events) != 3 || events[2] != (worker.Progress{Done: 3, Total: 3, Msg: "step 3"}) {
			t.Fatalf("%s: progress events %+v", kind, events)
		}
		mu.Unlock()
		if !strings.Contains(string(res.Log), "hello from worker") || !strings.Contains(string(res.Log), "raw stderr line") {
			t.Fatalf("%s: log lacks protocol log or stderr: %q", kind, res.Log)
		}
	}

	// A failing handler is a Result, not a Run error, and keeps its log.
	res, err := s.Run(context.Background(), worker.Task{Kind: "repair", Payload: testTask{Mode: "fail", Text: "x"}})
	if err != nil || res.OK || res.ExitCode != worker.ExitFailed || !strings.Contains(res.Err, "deliberate failure: x") ||
		!strings.Contains(string(res.Log), "about to fail") {
		t.Fatalf("fail mode: res=%+v err=%v", res, err)
	}
	res, _ = s.Run(context.Background(), worker.Task{Kind: "repair", Payload: testTask{Mode: "panic"}})
	if res.OK || !strings.Contains(res.Err, "panic") {
		t.Fatalf("panic mode: %+v", res)
	}
	// A crashed worker (no result line) is reported with its exit status.
	res, err = s.Run(context.Background(), worker.Task{Kind: "extract", Payload: testTask{Mode: "crash"}})
	if err != nil || res.OK || res.ExitCode != 3 || !strings.Contains(res.Err, "without reporting a result") ||
		!strings.Contains(string(res.Log), "about to crash") {
		t.Fatalf("crash mode: res=%+v err=%v", res, err)
	}

	// Version mismatch, worker side: a task line of another version is
	// rejected with a clear result and exit code 2.
	var out strings.Builder
	code := worker.Serve(context.Background(), "repair", strings.NewReader(`{"v":2,"type":"task","kind":"repair"}`+"\n"), &out)
	if code != worker.ExitProtocol || !strings.Contains(out.String(), "unsupported worker protocol version 2") {
		t.Fatalf("serve v2: code %d out %q", code, out.String())
	}
	// Version mismatch, supervisor side: a result of another version fails
	// the task and names the version.
	res, err = s.Run(context.Background(), worker.Task{Kind: "repair", Payload: testTask{Mode: "badversion"}})
	if err != nil || res.OK || !strings.Contains(res.Err, "unsupported worker protocol version 2") {
		t.Fatalf("badversion: res=%+v err=%v", res, err)
	}
	// A task for another kind than the mode is refused.
	code = worker.Serve(context.Background(), "repair", strings.NewReader(`{"v":1,"type":"task","kind":"extract"}`+"\n"), &out)
	if code != worker.ExitProtocol {
		t.Fatalf("serve wrong kind: code %d", code)
	}
}

// TestWorkerCancelNoOrphans fails if cancel stops signalling the whole
// process group, or stops escalating to SIGKILL for workers ignoring SIGTERM.
func TestWorkerCancelNoOrphans(t *testing.T) {
	for _, tc := range []struct {
		name       string
		ignoreTerm bool
	}{{"sigterm", false}, {"ignores-sigterm", true}} {
		t.Run(tc.name, func(t *testing.T) {
			s := newSup(t, worker.Options{})
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			ready := make(chan struct{}, 1)
			type ret struct {
				res worker.Result
				err error
			}
			done := make(chan ret, 1)
			go func() {
				res, err := s.Run(ctx, worker.Task{
					Kind: "repair", Payload: testTask{Mode: "spawn", IgnoreTerm: tc.ignoreTerm},
					OnProgress: func(p worker.Progress) {
						if p.Msg == "ready" {
							select {
							case ready <- struct{}{}:
							default:
							}
						}
					},
				})
				done <- ret{res, err}
			}()
			select {
			case <-ready:
			case r := <-done:
				t.Fatalf("worker ended early: %+v %v", r.res, r.err)
			case <-time.After(20 * time.Second):
				t.Fatal("worker never became ready")
			}
			cancel()
			var r ret
			select {
			case r = <-done:
			case <-time.After(20 * time.Second):
				t.Fatal("Run did not return after cancel")
			}
			if !errors.Is(r.err, context.Canceled) {
				t.Fatalf("err = %v, want context.Canceled", r.err)
			}
			pids := pidsFromLog(t, r.res.Log)
			if len(pids) < 4 {
				t.Fatalf("expected the worker to report its descendants, got %v in %q", pids, r.res.Log)
			}
			waitGone(t, r.res.PID, append(pids, r.res.PID))
		})
	}
}

// TestWorkerNoLeakAfterNormalExit fails if descendants left running by a
// worker that exits on its own are no longer killed with its group.
func TestWorkerNoLeakAfterNormalExit(t *testing.T) {
	s := newSup(t, worker.Options{})
	res, err := s.Run(context.Background(), worker.Task{Kind: "extract", Payload: testTask{Mode: "leak"}})
	if err != nil || !res.OK {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	waitGone(t, res.PID, append(pidsFromLog(t, res.Log), res.PID))
}

// TestWorkerConcurrencyLimits fails if the per-kind semaphore is removed or
// its size ignored.
func TestWorkerConcurrencyLimits(t *testing.T) {
	limits := map[string]int{"repair": 1, "extract": 2}
	s := newSup(t, worker.Options{Limits: limits})
	root := t.TempDir()
	var wg sync.WaitGroup
	for kind := range limits {
		dir := filepath.Join(root, kind)
		if err := os.Mkdir(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		for i := 0; i < 10; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				res, err := s.Run(context.Background(), worker.Task{
					Kind:    kind,
					Payload: testTask{Mode: "count", Dir: dir, MaxFile: filepath.Join(root, kind+".max"), HoldMS: 60},
				})
				if err != nil || !res.OK {
					t.Errorf("%s: res=%+v err=%v", kind, res, err)
				}
			}()
		}
	}
	wg.Wait()
	for kind, limit := range limits {
		if hw := s.HighWater(kind); hw < 1 || hw > limit {
			t.Errorf("%s: supervisor high-water %d, limit %d", kind, hw, limit)
		}
		// The child-side view: how many worker processes were present at once.
		b, err := os.ReadFile(filepath.Join(root, kind+".max")) //nolint:gosec // test temp dir
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Fields(string(b))
		if len(lines) != 10 {
			t.Fatalf("%s: %d child records, want 10", kind, len(lines))
		}
		for _, l := range lines {
			if n, _ := strconv.Atoi(l); n > limit {
				t.Errorf("%s: %d worker processes ran at once, limit %d", kind, n, limit)
			}
		}
	}
}

// TestWorkerLogCapAndResult fails if the log cap is not enforced, the
// truncation marker is dropped, or the exit status/outcome are not recorded.
func TestWorkerLogCapAndResult(t *testing.T) {
	const cap = 4096
	s := newSup(t, worker.Options{LogCap: cap})
	res, err := s.Run(context.Background(), worker.Task{Kind: "repair", Payload: testTask{Mode: "spew", Lines: 2000}})
	if err != nil || !res.OK || res.ExitCode != 0 {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	if len(res.Log) > cap+128 {
		t.Fatalf("log is %d bytes, cap %d", len(res.Log), cap)
	}
	if !strings.Contains(string(res.Log), "log truncated") {
		t.Fatalf("log lacks the truncation marker: %.200q", res.Log)
	}
	// The tail is kept: the log ends with the last line of one of the two
	// streams. Stdout ends with TAIL-MARK and stderr with its last numbered
	// line; the pipes are read independently, so stderr lines can still
	// arrive after TAIL-MARK and push it out of the tail.
	tail := string(res.Log[max(0, len(res.Log)-400):])
	if !strings.Contains(tail, "TAIL-MARK") && !strings.Contains(tail, fmt.Sprintf("err %06d", 2000-1)) {
		t.Fatalf("log does not end with the tail of the output: %.400q", tail)
	}
	// The head is kept: the log starts with the first line of one of the two
	// streams (stdout log lines and raw stderr arrive on separate pipes, so
	// which one comes first is not deterministic).
	if head := string(res.Log[:min(len(res.Log), 120)]); !strings.Contains(head, "HEAD-MARK") && !strings.Contains(head, "err 000000") {
		t.Fatalf("log does not start with the head of the output: %.120q", res.Log)
	}
	var out struct{ Lines int }
	if err := json.Unmarshal(res.Outcome, &out); err != nil || out.Lines != 2000 {
		t.Fatalf("outcome %s (%v)", res.Outcome, err)
	}

	// External tools get the same cap and exit-status handling.
	res, err = s.Run(context.Background(), worker.Task{Kind: "tool", Command: []string{"sh", "-c", "yes aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa | head -c 100000; echo END; exit 7"}})
	if err != nil || res.OK || res.ExitCode != 7 || len(res.Log) > cap+128 || !strings.Contains(string(res.Log), "END") {
		t.Fatalf("external: ok=%v code=%d len=%d err=%v", res.OK, res.ExitCode, len(res.Log), err)
	}
}

// TestWorkersNeverOpenDatabase fails if the worker package (and so every
// worker mode built on it) starts importing the store or a SQL driver.
func TestWorkersNeverOpenDatabase(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", "-f", "{{.ImportPath}}", "github.com/piwi3910/gonzbd/internal/worker").Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	for _, p := range strings.Fields(string(out)) {
		if p == "database/sql" || strings.HasSuffix(p, "/internal/store") || strings.Contains(p, "sqlite") ||
			strings.HasSuffix(p, "/internal/job") {
			t.Errorf("worker package depends on %s", p)
		}
	}
}

// TestWorkerNiceApplied fails if the supervisor stops applying the nice value
// (or ionice, on Linux) to the child it starts.
func TestWorkerNiceApplied(t *testing.T) {
	s := newSup(t, worker.Options{Nice: 7, IOClass: 3})
	res, err := s.Run(context.Background(), worker.Task{Kind: "repair", Payload: testTask{Mode: "prio", WantNice: 7}})
	if err != nil || !res.OK {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	var out struct{ Nice int }
	if err := json.Unmarshal(res.Outcome, &out); err != nil || out.Nice != 7 {
		t.Fatalf("worker nice = %s (%v), want 7", res.Outcome, err)
	}
	// An external tool is niced the same way (read back through ps).
	res, err = s.Run(context.Background(), worker.Task{Kind: "tool", Command: []string{"sh", "-c", "sleep 0.3; ps -o ni= -p $$"}})
	if err != nil || !res.OK || strings.TrimSpace(string(res.Log)) != "7" {
		t.Fatalf("external nice: res=%+v err=%v log=%q", res, err, res.Log)
	}
	if runtime.GOOS == "linux" {
		if _, err := exec.LookPath("ionice"); err != nil {
			t.Skip("ionice not installed")
		}
		res, err = s.Run(context.Background(), worker.Task{Kind: "tool", Command: []string{"sh", "-c", "sleep 0.3; ionice -p $$"}})
		if err != nil || !res.OK || !strings.Contains(string(res.Log), "idle") {
			t.Fatalf("ionice: res=%+v err=%v log=%q", res, err, res.Log)
		}
	}
}

// TestWorkerThreadsEnv fails if ThreadsEnv stops reaching the child.
func TestWorkerThreadsEnv(t *testing.T) {
	s := newSup(t, worker.Options{ThreadsEnv: map[string]string{"OMP_NUM_THREADS": "3"}})
	res, err := s.Run(context.Background(), worker.Task{Kind: "tool", Command: []string{"sh", "-c", "echo $OMP_NUM_THREADS"}})
	if err != nil || strings.TrimSpace(string(res.Log)) != "3" {
		t.Fatalf("res=%+v err=%v log=%q", res, err, res.Log)
	}
}

// TestAdmissionWaitsForSpace fails if a task whose estimate exceeds the free
// space on its volume is started (or failed) instead of held.
func TestAdmissionWaitsForSpace(t *testing.T) {
	var free atomic.Uint64
	free.Store(500)
	s := newSup(t, worker.Options{
		SpacePoll: 10 * time.Millisecond,
		FreeSpace: func(string) (uint64, error) { return free.Load(), nil },
	})
	waiting := make(chan bool, 4)
	type ret struct {
		res worker.Result
		err error
	}
	done := make(chan ret, 1)
	go func() {
		res, err := s.Run(context.Background(), worker.Task{
			Kind: "extract", Payload: testTask{Mode: "echo"}, Dir: t.TempDir(), EstimatedBytes: 1000,
			OnWaiting: func(w bool, _ int64, _ uint64) { waiting <- w },
		})
		done <- ret{res, err}
	}()
	if w := <-waiting; !w {
		t.Fatal("first callback should report waiting")
	}
	select {
	case r := <-done:
		t.Fatalf("task ran with 500 bytes free and 1000 needed: %+v %v", r.res, r.err)
	case <-time.After(150 * time.Millisecond):
	}
	free.Store(5000)
	r := <-done
	if r.err != nil || !r.res.OK || r.res.WaitedForSpace <= 0 {
		t.Fatalf("after space freed: %+v %v", r.res, r.err)
	}
	if w := <-waiting; w {
		t.Fatal("second callback should report admitted")
	}

	// Cancelling while waiting returns promptly and starts nothing.
	free.Store(1)
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	res, err := s.Run(ctx, worker.Task{Kind: "extract", Payload: testTask{Mode: "echo"}, Dir: t.TempDir(), EstimatedBytes: 1000})
	if !errors.Is(err, context.DeadlineExceeded) || res.PID != 0 {
		t.Fatalf("waiting task: res=%+v err=%v", res, err)
	}
}

// TestWorkerProgressReported (GONZBD-141): a handler that reports progress from
// a hot loop reaches the supervisor at no more than four updates a second,
// the values only go up, and the last one (the end) always arrives.
// Fails if: Emitter.Progress sends every call, drops the final report, or
// reports out of order.
func TestWorkerProgressReported(t *testing.T) {
	s := newSup(t, worker.Options{})
	var mu sync.Mutex
	var events []worker.Progress
	start := time.Now()
	res, err := s.Run(context.Background(), worker.Task{
		Kind: "repair", Payload: testTask{Mode: "flood", HoldMS: 1100},
		OnProgress: func(p worker.Progress) { mu.Lock(); events = append(events, p); mu.Unlock() },
	})
	if err != nil || !res.OK {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	var out struct{ Calls int64 }
	if err := json.Unmarshal(res.Outcome, &out); err != nil || out.Calls < 1000 {
		t.Fatalf("outcome %s (%v): the loop barely ran", res.Outcome, err)
	}
	mu.Lock()
	defer mu.Unlock()
	elapsed := time.Since(start)
	// One line per 250 ms plus the first and the final one.
	if limit := int(elapsed/worker.ProgressInterval) + 2; len(events) > limit || len(events) < 3 {
		t.Fatalf("%d calls in %s produced %d events, want 3..%d", out.Calls, elapsed, len(events), limit)
	}
	for i := 1; i < len(events); i++ {
		if events[i].Done < events[i-1].Done {
			t.Fatalf("event %d went back: %+v after %+v", i, events[i], events[i-1])
		}
	}
	if last := events[len(events)-1]; last.Done != out.Calls || last.Total != out.Calls {
		t.Fatalf("last event %+v, want the end (%d of %d)", last, out.Calls, out.Calls)
	}
}

// TestWorkerPriorityWindow: GONZBD-145. A repair or extraction child started
// inside the worker-priority window gets its nice value, one started outside
// it keeps the inherited priority, and the window is read when each child
// starts, not once when the supervisor is built.
// Fails if: the supervisor reads the nice value once at construction, applies
// the window's value outside it, or skips it for one of the worker kinds.
func TestWorkerPriorityWindow(t *testing.T) {
	loc := time.UTC
	win := schedule.WorkerPriority{Enabled: true, Nice: 12, From: "08:00", Until: "23:00"}
	var clock atomic.Int64
	at := func(h int) { clock.Store(time.Date(2026, 12, 9, h, 0, 0, 0, loc).Unix()) }
	s := newSup(t, worker.Options{NiceFunc: func() int {
		n, _ := win.NiceAt(time.Unix(clock.Load(), 0), loc)
		return n
	}})
	niceOf := func(kind string, want int) {
		t.Helper()
		res, err := s.Run(context.Background(), worker.Task{Kind: kind, Payload: testTask{Mode: "prio", WantNice: want}})
		if err != nil || !res.OK {
			t.Fatalf("%s: res=%+v err=%v", kind, res, err)
		}
		var out struct{ Nice int }
		if err := json.Unmarshal(res.Outcome, &out); err != nil || out.Nice != want {
			t.Fatalf("%s started at %s: nice %s (%v), want %d", kind, time.Unix(clock.Load(), 0).UTC().Format("15:04"), res.Outcome, err, want)
		}
	}
	base, err := worker.Priority(0)
	if err != nil {
		t.Skip("cannot read the process priority:", err)
	}
	at(12) // inside 08:00-23:00
	niceOf("repair", 12)
	niceOf("extract", 12)
	at(3) // outside: the inherited priority
	niceOf("repair", base)
	niceOf("extract", base)
	at(9) // the window is read again for every child
	niceOf("extract", 12)
}
