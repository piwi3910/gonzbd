package worker

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"sync"
	"syscall"
	"time"
)

// Options configures a Supervisor.
type Options struct {
	// Exe is the binary re-executed for worker tasks; default os.Executable().
	// The child is started as `Exe <kind>` (so `gonzbd repair`).
	Exe string
	// Env is extra environment for every child, on top of the parent's.
	Env []string
	// Limits is the maximum number of concurrent tasks per kind. A kind that
	// is absent or has a value <= 0 is not limited by the supervisor.
	Limits map[string]int
	// Nice is the nice value applied to each child right after it starts (0
	// leaves the inherited value). The child runs at the inherited priority
	// for the moment between fork and the setpriority call; its descendants
	// inherit the new value.
	Nice int
	// NiceFunc, when set, is asked for the nice value of each child as it
	// starts, in place of Nice. It lets a window of the day (GONZBD-145)
	// lower the priority of the children that start inside it; a child that
	// started earlier keeps the value it got.
	NiceFunc func() int
	// IOClass and IOPrio are the Linux I/O scheduling class (1 realtime,
	// 2 best-effort, 3 idle; 0 disables) and level (0-7). No-ops elsewhere.
	IOClass, IOPrio int
	// ThreadsEnv is added to every child's environment, e.g.
	// {"OMP_NUM_THREADS": "2"}. Tools take thread counts from flags the stage
	// puts on Task.Command or from these variables.
	ThreadsEnv map[string]string
	// LogCap bounds the captured log per task in bytes; default DefaultLogCap.
	LogCap int
	// Grace is how long a cancelled group gets after SIGTERM before SIGKILL;
	// default 5s.
	Grace time.Duration
	// FreeSpace reports free bytes on the volume holding path; default statfs.
	FreeSpace func(path string) (uint64, error)
	// SpacePoll is the first wait between free-space checks while a task waits
	// for space; it doubles up to 16x. Default 1s.
	SpacePoll time.Duration
	Logger    *slog.Logger
}

// Task is one unit of work for Run.
type Task struct {
	// Kind selects the worker mode ("repair", "extract") and the concurrency
	// limit. For external commands it is only the limit and log label.
	Kind string
	// Payload is marshalled into the task line sent to a re-exec'd worker.
	Payload any
	// Command, when set, runs an arbitrary external tool instead of the
	// binary's worker mode, under the same group control. Its stdout and
	// stderr go to the log and the exit status decides the result.
	Command []string
	// Env is extra environment for this task only.
	Env []string
	// Dir is the target volume used for admission; EstimatedBytes is the space
	// the task needs there. Either being zero disables admission.
	Dir            string
	EstimatedBytes int64
	// OnProgress receives progress events of a worker, possibly from another
	// goroutine. Keep it fast.
	OnProgress func(Progress)
	// OnNeed, when set, keeps the worker's stdin open and answers its volume
	// requests (see the package documentation). It runs on its own goroutine,
	// may block until the file exists, and must return when ctx is done; ctx
	// ends when the task ends or is cancelled. Requests are serialized.
	OnNeed func(ctx context.Context, name string) (path string, err error)
	// JobID is the job the task works for and JobStates the job states in which
	// that work is legitimate (empty: any state but a finished one). The
	// supervisor does not read the job store; ReapOrphans asks its caller
	// whether a worker's job still wants it.
	JobID     string
	JobStates []string
	// OnWaiting is called with true when the task starts waiting for free
	// space (with the bytes needed and available) and with false when it is
	// admitted.
	OnWaiting func(waiting bool, need int64, free uint64)
}

// Progress is one progress event from a worker.
type Progress struct {
	Done, Total int64
	Msg         string
}

// Result is the outcome of a task that ran to an end (successfully or not).
type Result struct {
	// OK means the process exited 0 and, for a worker, reported ok.
	OK bool
	// ExitCode is the process exit status, or -1 when a signal ended it.
	ExitCode int
	// Outcome is the worker's parsed outcome JSON (nil for external tools).
	Outcome json.RawMessage
	// Err explains a failure in one line; empty when OK.
	Err string
	// Log is the capped log (protocol log lines, raw stderr, stdout of external
	// tools) with a truncation marker when it was cut.
	Log      []byte
	Duration time.Duration
	// PID is the child's pid, which is also its process group id.
	PID int
	// WaitedForSpace is how long admission held the task.
	WaitedForSpace time.Duration
}

// Supervisor starts and controls worker subprocesses.
type Supervisor struct {
	o   Options
	log *slog.Logger

	mu       sync.Mutex
	sems     map[string]chan struct{}
	active   map[string]int
	high     map[string]int
	reserved map[string]int64
	runs     map[string]*kindTotals

	// CPU accounting of workers (see cpu.go), guarded by mu.
	live     map[int]CPUTimes // running workers by pid (= group id): last figure seen
	meta     map[int]LiveWorker
	strikes  map[int]int // consecutive reaper checks a worker was found orphaned
	finished CPUTimes    // workers that have ended
	exported CPUTimes    // last value returned, so the total never decreases
	sample   func(pgids []int) map[int]CPUTimes
}

// kindTotals accumulates finished tasks of one kind for telemetry.
type kindTotals struct {
	runs, failures int64
	elapsed        time.Duration
}

// KindStats is a snapshot of the tasks of one kind.
type KindStats struct {
	Kind      string
	Limit     int // configured concurrency; 0 = unlimited
	Active    int // tasks running now
	HighWater int
	Runs      int64   // tasks that ran to an end, successfully or not
	Failures  int64   // of those, tasks that failed or could not run
	Seconds   float64 // wall time spent in finished tasks
}

// Stats returns the per-kind task statistics, ordered by kind. It is cheap
// (a lock and a small map), for telemetry.
func (s *Supervisor) Stats() []KindStats {
	s.mu.Lock()
	defer s.mu.Unlock()
	kinds := map[string]bool{}
	for k := range s.o.Limits {
		kinds[k] = true
	}
	for k := range s.runs {
		kinds[k] = true
	}
	for k := range s.high {
		kinds[k] = true
	}
	out := make([]KindStats, 0, len(kinds))
	for k := range kinds {
		ks := KindStats{Kind: k, Limit: s.o.Limits[k], Active: s.active[k], HighWater: s.high[k]}
		if t := s.runs[k]; t != nil {
			ks.Runs, ks.Failures, ks.Seconds = t.runs, t.failures, t.elapsed.Seconds()
		}
		out = append(out, ks)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Kind < out[j].Kind })
	return out
}

// NewSupervisor returns a Supervisor with defaults filled in.
func NewSupervisor(o Options) *Supervisor {
	if o.Exe == "" {
		if exe, err := os.Executable(); err == nil {
			o.Exe = exe
		}
	}
	if o.Grace <= 0 {
		o.Grace = 5 * time.Second
	}
	if o.SpacePoll <= 0 {
		o.SpacePoll = time.Second
	}
	if o.FreeSpace == nil {
		o.FreeSpace = freeSpace
	}
	l := o.Logger
	if l == nil {
		l = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	return &Supervisor{
		o: o, log: l,
		sems:     map[string]chan struct{}{},
		active:   map[string]int{},
		high:     map[string]int{},
		reserved: map[string]int64{},
		live:     map[int]CPUTimes{},
		meta:     map[int]LiveWorker{},
		strikes:  map[int]int{},
		sample:   readGroupCPU,
		runs:     map[string]*kindTotals{},
	}
}

// HighWater returns the largest number of tasks of kind that ran at once.
func (s *Supervisor) HighWater(kind string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.high[kind]
}

func (s *Supervisor) sem(kind string) chan struct{} {
	n := s.o.Limits[kind]
	if n <= 0 {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	ch, ok := s.sems[kind]
	if !ok {
		ch = make(chan struct{}, n)
		s.sems[kind] = ch
	}
	return ch
}

// Run executes t and waits for it. It returns an error only when the task
// could not run to an end: ctx was cancelled (the whole process group is then
// terminated and reaped before Run returns, and the partial Result is still
// returned), admission failed or the process could not be started. A task
// that ran and failed is a Result with OK false and a nil error.
func (s *Supervisor) Run(ctx context.Context, t Task) (Result, error) {
	if t.Kind == "" {
		return Result{}, errors.New("worker: task has no kind")
	}
	if ch := s.sem(t.Kind); ch != nil {
		select {
		case ch <- struct{}{}:
			defer func() { <-ch }()
		case <-ctx.Done():
			return Result{}, ctx.Err()
		}
	}
	waited, release, err := s.admit(ctx, t)
	if err != nil {
		return Result{WaitedForSpace: waited}, err
	}
	defer release()

	s.mu.Lock()
	s.active[t.Kind]++
	if s.active[t.Kind] > s.high[t.Kind] {
		s.high[t.Kind] = s.active[t.Kind]
	}
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.active[t.Kind]--
		s.mu.Unlock()
	}()

	t0 := time.Now()
	res, err := s.exec(ctx, t)
	res.WaitedForSpace = waited
	s.mu.Lock()
	kt := s.runs[t.Kind]
	if kt == nil {
		kt = &kindTotals{}
		s.runs[t.Kind] = kt
	}
	kt.runs++
	kt.elapsed += time.Since(t0)
	if err != nil || !res.OK {
		kt.failures++
	}
	s.mu.Unlock()
	return res, err
}

// admit holds the task until the target volume has room for it, counting the
// space already promised to running tasks on the same Dir. Waiting is not a
// failure: it polls with backoff until ctx ends.
func (s *Supervisor) admit(ctx context.Context, t Task) (time.Duration, func(), error) {
	noop := func() {}
	if t.Dir == "" || t.EstimatedBytes <= 0 {
		return 0, noop, nil
	}
	key := filepath.Clean(t.Dir)
	start := time.Now()
	poll := s.o.SpacePoll
	waiting := false
	for {
		free, err := s.o.FreeSpace(t.Dir)
		if err != nil {
			return time.Since(start), noop, fmt.Errorf("worker: free space of %s: %w", t.Dir, err)
		}
		s.mu.Lock()
		reserved := s.reserved[key]
		if free >= uint64(reserved)+uint64(t.EstimatedBytes) { //nolint:gosec // both are non-negative
			s.reserved[key] += t.EstimatedBytes
			s.mu.Unlock()
			if waiting && t.OnWaiting != nil {
				t.OnWaiting(false, t.EstimatedBytes, free)
			}
			return time.Since(start), func() {
				s.mu.Lock()
				s.reserved[key] -= t.EstimatedBytes
				s.mu.Unlock()
			}, nil
		}
		s.mu.Unlock()
		if !waiting {
			waiting = true
			s.log.Info("worker task waiting for space", "kind", t.Kind, "dir", t.Dir, "need", t.EstimatedBytes, "free", free)
			if t.OnWaiting != nil {
				t.OnWaiting(true, t.EstimatedBytes, free)
			}
		}
		select {
		case <-ctx.Done():
			return time.Since(start), noop, ctx.Err()
		case <-time.After(poll):
		}
		if poll < 16*s.o.SpacePoll {
			poll *= 2
		}
	}
}

func (s *Supervisor) command(t Task) (*exec.Cmd, []byte, error) {
	var cmd *exec.Cmd
	var stdin []byte
	if len(t.Command) > 0 {
		cmd = exec.Command(t.Command[0], t.Command[1:]...) //nolint:gosec // nosemgrep -- caller-provided tool, run only by stages
	} else {
		if s.o.Exe == "" {
			return nil, nil, errors.New("worker: no executable to re-exec")
		}
		var raw json.RawMessage
		if t.Payload != nil {
			b, err := json.Marshal(t.Payload)
			if err != nil {
				return nil, nil, fmt.Errorf("worker: encoding payload: %w", err)
			}
			raw = b
		}
		line, err := Encode(Message{Type: TypeTask, Kind: t.Kind, Task: raw})
		if err != nil {
			return nil, nil, err
		}
		stdin = line
		cmd = exec.Command(s.o.Exe, t.Kind) //nolint:gosec // nosemgrep -- our own binary
	}
	env := append(os.Environ(), s.o.Env...)
	for k, v := range s.o.ThreadsEnv {
		env = append(env, k+"="+v)
	}
	cmd.Env = append(env, t.Env...)
	return cmd, stdin, nil
}

func (s *Supervisor) exec(ctx context.Context, t Task) (Result, error) {
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	cmd, stdin, err := s.command(t)
	if err != nil {
		return Result{}, err
	}
	prepare(cmd)
	lg := newCapLog(s.o.LogCap)
	external := len(t.Command) > 0
	needs := make(chan string, 16)
	var pr *protoReader
	if external {
		cmd.Stdout = lg
	} else {
		pr = &protoReader{log: lg, onProgress: t.OnProgress}
		if t.OnNeed != nil {
			pr.onNeed = func(name string) { needs <- name }
		}
		cmd.Stdout = pr
	}
	cmd.Stderr = lg
	var inPipe io.WriteCloser
	switch {
	case stdin != nil && t.OnNeed != nil:
		// Closed by Wait once the process has exited.
		if inPipe, err = cmd.StdinPipe(); err != nil {
			return Result{}, fmt.Errorf("worker: stdin pipe: %w", err)
		}
	case stdin != nil:
		cmd.Stdin = bytes.NewReader(stdin)
	}
	// Bound how long Wait lingers on output pipes held open by a descendant
	// that outlived the group kill.
	cmd.WaitDelay = 2 * time.Second

	if pinThread {
		// Pdeathsig fires when the thread that forked the child exits.
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
	}
	begin := time.Now()
	if err := cmd.Start(); err != nil {
		return Result{}, fmt.Errorf("worker: starting %s: %w", t.Kind, err)
	}
	pid := cmd.Process.Pid
	s.workerStarted(pid)
	s.setMeta(pid, LiveWorker{PID: pid, Kind: t.Kind, JobID: t.JobID, JobStates: t.JobStates, Started: begin})
	nice := s.o.Nice
	if s.o.NiceFunc != nil {
		nice = s.o.NiceFunc()
	}
	if nice != 0 {
		if err := setNice(pid, nice); err != nil {
			s.log.Warn("worker: setting nice failed", "kind", t.Kind, "err", err)
		}
	}
	if s.o.IOClass != 0 {
		if err := setIOPriority(pid, s.o.IOClass, s.o.IOPrio); err != nil {
			s.log.Warn("worker: setting ionice failed", "kind", t.Kind, "err", err)
		}
	}

	needCtx, needCancel := context.WithCancel(ctx)
	var needWG sync.WaitGroup
	if inPipe != nil {
		if _, err := inPipe.Write(stdin); err != nil {
			s.log.Warn("worker: writing task failed", "kind", t.Kind, "err", err)
		}
		needWG.Add(1)
		go func() {
			defer needWG.Done()
			serveNeeds(needCtx, needs, inPipe, t.OnNeed)
		}()
	}

	done := make(chan struct{})
	killerDone := make(chan struct{})
	go func() {
		defer close(killerDone)
		select {
		case <-done:
			return
		case <-ctx.Done():
		}
		_ = signalGroup(pid, syscall.SIGTERM)
		select {
		case <-done:
		case <-time.After(s.o.Grace):
			s.log.Warn("worker did not stop on SIGTERM; killing its process group", "kind", t.Kind, "pid", pid)
			_ = signalGroup(pid, syscall.SIGKILL)
		}
	}()
	werr := cmd.Wait()
	needCancel()
	needWG.Wait()
	close(done)
	<-killerDone
	// Whatever the reason the leader ended, nothing of its group may outlive
	// the task: stragglers (a descendant that ignored SIGTERM, a leaked
	// daemon) are killed here, and the child is already reaped by Wait.
	_ = signalGroup(pid, syscall.SIGKILL)
	s.workerEnded(pid, processCPU(cmd))

	res := Result{PID: pid, Duration: time.Since(begin), ExitCode: exitCode(cmd, werr)}
	if pr != nil {
		pr.flush()
	}
	res.Log = lg.Bytes()
	if ctx.Err() != nil {
		res.Err = "cancelled"
		return res, ctx.Err()
	}
	res.OK, res.Outcome, res.Err = s.verdict(t, res.ExitCode, werr, pr)
	return res, nil
}

func exitCode(cmd *exec.Cmd, werr error) int {
	if cmd.ProcessState != nil {
		if cmd.ProcessState.Exited() {
			return cmd.ProcessState.ExitCode()
		}
		return -1
	}
	if werr != nil {
		return -1
	}
	return 0
}

func (s *Supervisor) verdict(t Task, code int, werr error, pr *protoReader) (bool, json.RawMessage, string) {
	exitDesc := func() string {
		if code < 0 {
			if werr != nil {
				return "terminated abnormally (" + werr.Error() + ")"
			}
			return "terminated by a signal"
		}
		return fmt.Sprintf("exited with status %d", code)
	}
	if pr == nil { // external tool
		if code == 0 && werr == nil {
			return true, nil, ""
		}
		return false, nil, fmt.Sprintf("%s %s", t.Kind, exitDesc())
	}
	switch {
	case pr.protoErr != nil:
		return false, nil, "worker protocol error: " + pr.protoErr.Error()
	case pr.result == nil:
		return false, nil, fmt.Sprintf("worker %s %s without reporting a result", t.Kind, exitDesc())
	case pr.result.OK == nil || !*pr.result.OK:
		msg := pr.result.Error
		if msg == "" {
			msg = "worker reported failure"
		}
		return false, pr.result.Outcome, msg
	case code != 0:
		return false, pr.result.Outcome, fmt.Sprintf("worker %s reported success but %s", t.Kind, exitDesc())
	}
	return true, pr.result.Outcome, ""
}

// protoReader parses the worker's stdout into progress, log and result.
type protoReader struct {
	log        *capLog
	onProgress func(Progress)

	onNeed   func(name string)
	buf      []byte
	result   *Message
	protoErr error
}

func (p *protoReader) Write(b []byte) (int, error) {
	p.buf = append(p.buf, b...)
	for {
		i := bytes.IndexByte(p.buf, '\n')
		if i < 0 {
			if len(p.buf) > maxLine {
				p.protoErr = errors.New("protocol line too long")
				p.buf = nil
			}
			return len(b), nil
		}
		line := p.buf[:i]
		p.handle(line)
		p.buf = append(p.buf[:0], p.buf[i+1:]...)
	}
}

func (p *protoReader) flush() {
	if len(bytes.TrimSpace(p.buf)) > 0 {
		p.handle(p.buf)
	}
	p.buf = nil
}

func (p *protoReader) handle(line []byte) {
	line = bytes.TrimSpace(line)
	if len(line) == 0 {
		return
	}
	if line[0] != '{' { // a stray print: keep it as log
		p.log.line(string(line))
		return
	}
	m, err := Decode(line)
	if err != nil {
		var ve *VersionError
		if errors.As(err, &ve) {
			if p.protoErr == nil {
				p.protoErr = ve
			}
			return
		}
		p.log.line(string(line))
		return
	}
	switch m.Type {
	case TypeProgress:
		if p.onProgress != nil {
			p.onProgress(Progress{Done: m.Done, Total: m.Total, Msg: m.Msg})
		}
	case TypeLog:
		p.log.line(m.Line)
	case TypeNeed:
		if p.onNeed != nil {
			p.onNeed(m.Name)
		} else {
			p.log.line("ignored volume request for " + m.Name)
		}
	case TypeResult:
		if p.result != nil && p.protoErr == nil {
			p.protoErr = errors.New("worker sent more than one result")
			return
		}
		p.result = &m
	default:
		p.log.line(string(line))
	}
}

// serveNeeds answers the worker's volume requests one at a time until ctx
// ends. Answers are written to the worker's stdin.
func serveNeeds(ctx context.Context, needs <-chan string, in io.Writer, fn func(context.Context, string) (string, error)) {
	for {
		select {
		case <-ctx.Done():
			return
		case name := <-needs:
			m := Message{Type: TypeProvide}
			if path, err := fn(ctx, name); err != nil {
				m.Error = err.Error()
			} else {
				m.Path = path
			}
			if ctx.Err() != nil {
				return
			}
			b, err := Encode(m)
			if err != nil {
				return
			}
			if _, err := in.Write(b); err != nil {
				return
			}
		}
	}
}
