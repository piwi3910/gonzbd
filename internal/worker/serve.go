package worker

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

// ProgressInterval is the shortest time between two progress lines a worker
// sends: at most four per second per task.
const ProgressInterval = 250 * time.Millisecond

// Emitter lets a handler report progress and log lines to the supervisor.
// Both are safe for concurrent use. Progress is coalesced by the emitter: it
// sends at most one line per ProgressInterval and drops the ones in between,
// so a handler may call it from a hot loop (a call that is dropped costs one
// atomic load). A call with a message, or one that reaches its total, is
// always sent.
type Emitter interface {
	Progress(done, total int64, msg string)
	Log(line string)
}

// Handler runs one task of a kind. The returned outcome is marshalled into the
// result line; a non-nil error makes the result a failure.
type Handler func(ctx context.Context, task json.RawMessage, emit Emitter) (outcome any, err error)

var (
	regMu    sync.RWMutex
	registry = map[string]Handler{}
)

// Register installs the handler for a kind ("repair", "extract"). It panics on
// a duplicate, which is a wiring bug. Real handlers register from the package
// that implements them.
func Register(kind string, fn Handler) {
	regMu.Lock()
	defer regMu.Unlock()
	if _, dup := registry[kind]; dup {
		panic("worker: handler already registered for " + kind)
	}
	registry[kind] = fn
}

// Registered reports whether a handler exists for kind.
func Registered(kind string) bool {
	regMu.RLock()
	defer regMu.RUnlock()
	_, ok := registry[kind]
	return ok
}

// Needer is implemented by the Emitter a handler receives from Serve. Need
// asks the parent for a file that may not exist yet and blocks until the
// parent answers, ctx ends or the parent closes stdin. It only works when the
// parent runs the task with Task.OnNeed.
type Needer interface {
	Need(ctx context.Context, name string) (string, error)
}

type emitter struct {
	mu  sync.Mutex
	out io.Writer

	lastProgress atomic.Int64 // unix nanoseconds of the last progress line sent

	in       *bufio.Reader // stdin after the task line
	needMu   sync.Mutex    // one request at a time
	startIn  sync.Once
	provides chan Message  // answers read from stdin
	inEnded  chan struct{} // closed when stdin ended
}

// Need implements Needer.
func (e *emitter) Need(ctx context.Context, name string) (string, error) {
	e.needMu.Lock()
	defer e.needMu.Unlock()
	e.startIn.Do(func() {
		e.provides = make(chan Message, 1)
		e.inEnded = make(chan struct{})
		go func() {
			defer close(e.inEnded)
			for {
				line, err := readLine(e.in)
				if len(line) > 0 {
					if m, derr := Decode(line); derr == nil && m.Type == TypeProvide {
						e.provides <- m
					}
				}
				if err != nil {
					return
				}
			}
		}()
	})
	answer := func(m Message) (string, error) {
		if m.Error != "" {
			return "", errors.New(m.Error)
		}
		return m.Path, nil
	}
	e.send(Message{Type: TypeNeed, Name: name})
	select {
	case m := <-e.provides:
		return answer(m)
	case <-e.inEnded:
		select { // an answer may have been read just before EOF
		case m := <-e.provides:
			return answer(m)
		default:
		}
		return "", errors.New("worker: parent closed stdin while a volume was requested")
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

// readLine reads one line of at most maxLine bytes; a final unterminated line
// is returned together with io.EOF.
func readLine(r *bufio.Reader) ([]byte, error) {
	var out []byte
	for {
		chunk, err := r.ReadSlice('\n')
		out = append(out, chunk...)
		if len(out) > maxLine {
			return nil, errors.New("worker: protocol line too long")
		}
		if errors.Is(err, bufio.ErrBufferFull) {
			continue
		}
		return out, err
	}
}

func (e *emitter) send(m Message) {
	b, err := Encode(m)
	if err != nil {
		return
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	_, _ = e.out.Write(b)
}

func (e *emitter) Progress(done, total int64, msg string) {
	now := time.Now().UnixNano()
	if msg == "" && (total <= 0 || done < total) {
		last := e.lastProgress.Load()
		if now-last < int64(ProgressInterval) || !e.lastProgress.CompareAndSwap(last, now) {
			return
		}
	} else {
		e.lastProgress.Store(now)
	}
	e.send(Message{Type: TypeProgress, Done: done, Total: total, Msg: msg})
}

func (e *emitter) Log(line string) { e.send(Message{Type: TypeLog, Line: line}) }

// Serve is the body of a worker process of the given kind: it reads one task
// line from stdin, runs the registered handler and writes progress, log and
// exactly one result line to stdout. It returns the process exit code
// (ExitOK, ExitFailed or ExitProtocol). ctx should be cancelled on SIGTERM.
func Serve(ctx context.Context, kind string, stdin io.Reader, stdout io.Writer) int {
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	go supervisorWatchdog.watch(ctx, stop)
	br := bufio.NewReader(stdin)
	em := &emitter{out: stdout, in: br}
	fail := func(code int, format string, args ...any) int {
		em.send(Message{Type: TypeResult, OK: boolp(false), Error: fmt.Sprintf(format, args...)})
		return code
	}

	line, err := readLine(br)
	if err != nil && (!errors.Is(err, io.EOF) || len(line) == 0) {
		return fail(ExitProtocol, "worker %s: reading task: %v", kind, err)
	}
	msg, err := Decode(line)
	if err != nil {
		return fail(ExitProtocol, "worker %s: %v", kind, err)
	}
	if msg.Type != TypeTask {
		return fail(ExitProtocol, "worker %s: expected a task line, got %q", kind, msg.Type)
	}
	if msg.Kind != kind {
		return fail(ExitProtocol, "worker %s: task is for kind %q", kind, msg.Kind)
	}
	regMu.RLock()
	h, ok := registry[kind]
	regMu.RUnlock()
	if !ok {
		return fail(ExitFailed, "worker %s: no handler registered in this build", kind)
	}

	outcome, herr := runHandler(ctx, h, msg.Task, em)
	if herr != nil {
		// A handler may describe its failure in the outcome (for example
		// which kind of archive error it was); pass it along when it does.
		var raw json.RawMessage
		if outcome != nil {
			raw, _ = json.Marshal(outcome)
		}
		em.send(Message{Type: TypeResult, OK: boolp(false), Outcome: raw, Error: herr.Error()})
		return ExitFailed
	}
	raw, err := json.Marshal(outcome)
	if err != nil {
		return fail(ExitFailed, "worker %s: encoding outcome: %v", kind, err)
	}
	em.send(Message{Type: TypeResult, OK: boolp(true), Outcome: raw})
	return ExitOK
}

func runHandler(ctx context.Context, h Handler, task json.RawMessage, em Emitter) (out any, err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("worker handler panic: %v", p)
		}
	}()
	return h(ctx, task, em)
}

// watchdog is how a worker looks for the death of its supervisor.
type watchdog struct {
	parentPID func() int
	poll      time.Duration
	// grace is how long a handler gets to stop after its supervisor died
	// before the worker exits without it.
	grace time.Duration
	exit  func(code int)
}

var supervisorWatchdog = watchdog{parentPID: os.Getppid, poll: 200 * time.Millisecond, grace: 3 * time.Second, exit: os.Exit}

// watch ends the worker when its supervisor dies. Linux does that with a
// parent-death signal; elsewhere (macOS, the BSDs) a worker whose supervisor
// was killed would carry on, writing into the job's folder while the
// restarted app extracts the same archive again, and leave its temporary
// files there for the restart to publish. The parent changes when the
// supervisor dies (the worker is adopted by init or a subreaper), so a
// changed parent pid is the signal: the handler's context is cancelled, and
// if the handler does not return in time the process exits.
func (w watchdog) watch(ctx context.Context, cancel context.CancelFunc) {
	parent := w.parentPID()
	t := time.NewTicker(w.poll)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if w.parentPID() == parent {
				continue
			}
			cancel()
			// A worker that finished meanwhile has exited by then and the
			// timer never fires.
			time.Sleep(w.grace)
			w.exit(ExitFailed)
			return
		}
	}
}
