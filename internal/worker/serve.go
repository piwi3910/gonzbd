package worker

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sync"
)

// Emitter lets a handler report progress and log lines to the supervisor.
// Both are safe for concurrent use. Callers must aggregate: emit progress at
// bounded intervals, never per buffer or per block.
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

type emitter struct {
	mu  sync.Mutex
	out io.Writer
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
	e.send(Message{Type: TypeProgress, Done: done, Total: total, Msg: msg})
}

func (e *emitter) Log(line string) { e.send(Message{Type: TypeLog, Line: line}) }

// Serve is the body of a worker process of the given kind: it reads one task
// line from stdin, runs the registered handler and writes progress, log and
// exactly one result line to stdout. It returns the process exit code
// (ExitOK, ExitFailed or ExitProtocol). ctx should be cancelled on SIGTERM.
func Serve(ctx context.Context, kind string, stdin io.Reader, stdout io.Writer) int {
	em := &emitter{out: stdout}
	fail := func(code int, format string, args ...any) int {
		em.send(Message{Type: TypeResult, OK: boolp(false), Error: fmt.Sprintf(format, args...)})
		return code
	}

	line, err := bufio.NewReader(io.LimitReader(stdin, maxLine)).ReadBytes('\n')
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
