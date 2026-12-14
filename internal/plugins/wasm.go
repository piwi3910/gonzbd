package plugins

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
	"github.com/tetratelabs/wazero/sys"
)

// WebAssembly plugins run in wazero, a pure-Go runtime (no cgo). A plugin is a
// WASI command: gonzbd instantiates it for each call, writes the event as JSON
// to its standard input, runs its _start, and reads the reply as JSON from its
// standard output. The module imports two functions from the module "gonzbd":
//
//	call(op_ptr, op_len, arg_ptr, arg_len i32) i32   run a host operation; the JSON
//	    envelope {"ok":...} or {"error":{"code","message"}} is held by the host and
//	    its length returned
//	result(ptr, cap i32) i32                         copy the held envelope to ptr
//
// Go's standard toolchain builds such a module with GOOS=wasip1 GOARCH=wasm; the
// package sdk/go/gonzbdplugin wraps the ABI.
//
// What is enforced, and how:
//
//   - Memory: the runtime refuses to grow a module's memory past the plugin's
//     limit (memory_mb, in 64 KiB pages), a hard cap: the guest sees memory.grow fail
//     and a Go guest dies with "out of memory". A module whose initial memory is
//     already above the limit does not load.
//   - Time: the call's context deadline closes the module (the runtime checks it
//     at function calls and loop back-edges), so even a guest in an endless loop
//     stops at the deadline.
//   - Nothing else: no files (no pre-opened directory), no sockets, no environment,
//     no arguments; standard output is limited to MaxReplyBytes and standard error to
//     16 KiB (it goes to the plugin's log).
const wasmMaxModule = 64 << 20

const wasmStderrLimit = 16 << 10

type wasmInstance struct {
	p        *plugin
	rt       wazero.Runtime
	compiled wazero.CompiledModule
}

type wasmCallKey struct{}

// wasmCall is the state of one invocation, found in the context the guest runs
// under.
type wasmCall struct {
	ctx    context.Context
	h      *Host
	result []byte
}

func loadWasm(ctx context.Context, _ *Manager, p *plugin) (Instance, error) {
	path, err := entryPath(p.dir, p.manifest)
	if err != nil {
		return nil, err
	}
	bin, err := readLimited(path, wasmMaxModule)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", p.manifest.Entry, err)
	}
	pages := uint32(p.manifest.MemoryMB()) * 16 //nolint:gosec // validated: 4 to 256
	cfg := wazero.NewRuntimeConfig().WithMemoryLimitPages(pages).WithCloseOnContextDone(true)
	rt := wazero.NewRuntimeWithConfig(ctx, cfg)
	fail := func(err error) (Instance, error) {
		_ = rt.Close(ctx)
		return nil, err
	}
	if _, err := wasi_snapshot_preview1.Instantiate(ctx, rt); err != nil {
		return fail(err)
	}
	callFn := func(ctx context.Context, m api.Module, opPtr, opLen, argPtr, argLen uint32) uint32 {
		c, _ := ctx.Value(wasmCallKey{}).(*wasmCall)
		if c == nil {
			return 0
		}
		mem := m.Memory()
		c.h.noteMemory(uint64(mem.Size()))
		op, ok1 := mem.Read(opPtr, opLen)
		args, ok2 := mem.Read(argPtr, argLen)
		var env []byte
		if !ok1 || !ok2 || opLen > 64 || argLen > MaxArgBytes {
			env = envelope(nil, herr(CodeBadRequest, "the call reads outside the module's memory or is too large"))
		} else {
			out, err := c.h.Call(c.ctx, string(op), bytes.Clone(args))
			var he *HostError
			if err != nil && !errors.As(err, &he) {
				he = herr(CodeFailed, "%s", scrub(err.Error()))
			}
			env = envelope(out, he)
		}
		c.result = env
		return uint32(len(env)) //nolint:gosec // bounded by MaxResultBytes
	}
	resultFn := func(ctx context.Context, m api.Module, ptr, capacity uint32) uint32 {
		c, _ := ctx.Value(wasmCallKey{}).(*wasmCall)
		if c == nil {
			return 0
		}
		n := min(uint32(len(c.result)), capacity) //nolint:gosec // bounded by MaxResultBytes
		if !m.Memory().Write(ptr, c.result[:n]) {
			return 0
		}
		return n
	}
	_, err = rt.NewHostModuleBuilder("gonzbd").
		NewFunctionBuilder().WithFunc(callFn).Export("call").
		NewFunctionBuilder().WithFunc(resultFn).Export("result").
		Instantiate(ctx)
	if err != nil {
		return fail(err)
	}
	compiled, err := rt.CompileModule(ctx, bin)
	if err != nil {
		return fail(fmt.Errorf("%s is not a valid WebAssembly module: %s", p.manifest.Entry, scrub(err.Error())))
	}
	return &wasmInstance{p: p, rt: rt, compiled: compiled}, nil
}

func envelope(result []byte, he *HostError) []byte {
	if he != nil {
		b, _ := json.Marshal(map[string]*HostError{"error": he})
		return b
	}
	if len(result) == 0 {
		result = []byte("null")
	}
	b := make([]byte, 0, len(result)+8)
	b = append(b, `{"ok":`...)
	b = append(b, result...)
	return append(b, '}')
}

func (w *wasmInstance) Close() error { return w.rt.Close(context.Background()) }

// limitedBuffer is a writer that fails once it holds more than max bytes.
type limitedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
	max int
	// over is set when a write did not fit.
	over bool
}

func (b *limitedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.buf.Len()+len(p) > b.max {
		b.over = true
		return 0, errors.New("output limit reached")
	}
	return b.buf.Write(p)
}

func (w *wasmInstance) Handle(ctx context.Context, h *Host, ev Event) (*Reply, error) {
	in, _ := json.Marshal(ev)
	stdout := &limitedBuffer{max: MaxReplyBytes}
	stderr := &limitedBuffer{max: wasmStderrLimit}
	cfg := wazero.NewModuleConfig().
		WithName("").
		WithStdin(bytes.NewReader(in)).
		WithStdout(stdout).WithStderr(stderr).
		WithArgs(w.p.manifest.ID).
		WithSysWalltime().WithSysNanotime()
	call := &wasmCall{ctx: ctx, h: h}
	mod, err := w.rt.InstantiateModule(context.WithValue(ctx, wasmCallKey{}, call), w.compiled, cfg)
	if mod != nil {
		_ = mod.Close(context.Background())
	}
	w.logStderr(h, stderr)
	if err != nil {
		var ee *sys.ExitError
		switch {
		case errors.As(err, &ee) && ee.ExitCode() == 0:
			// A WASI command ends with proc_exit(0): that is success.
		case errors.As(err, &ee) && (ee.ExitCode() == sys.ExitCodeDeadlineExceeded || ctx.Err() != nil):
			return nil, &LimitError{What: "time", Detail: "the call ran past its time limit"}
		case ctx.Err() != nil:
			return nil, &LimitError{What: "time", Detail: "the call ran past its time limit"}
		case errors.As(err, &ee):
			if strings.Contains(stderr.buf.String(), "out of memory") || strings.Contains(stderr.buf.String(), "memory.grow") {
				return nil, &LimitError{What: "memory", Detail: fmt.Sprintf("the module needed more than %d MB", w.p.manifest.MemoryMB())}
			}
			return nil, fmt.Errorf("the module exited with code %d%s", ee.ExitCode(), lastLine(stderr.buf.String()))
		default:
			if strings.Contains(err.Error(), "memory") && strings.Contains(err.Error(), "limit") {
				return nil, &LimitError{What: "memory", Detail: fmt.Sprintf("the module needs more than %d MB to start", w.p.manifest.MemoryMB())}
			}
			return nil, fmt.Errorf("the module failed: %s", scrub(err.Error()))
		}
	}
	if stdout.over {
		return nil, fmt.Errorf("the reply is larger than %d bytes", MaxReplyBytes)
	}
	return decodeReply(stdout.buf.Bytes())
}

// lastLine picks the line of the guest's standard error that says why it died:
// a panic or a fatal error, else the last line.
func lastLine(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	lines := strings.Split(s, "\n")
	for _, l := range lines {
		if strings.HasPrefix(l, "panic:") || strings.HasPrefix(l, "fatal error:") {
			return ": " + scrub(l)
		}
	}
	return ": " + scrub(lines[len(lines)-1])
}

// logStderr writes what the guest printed to the plugin's log, one line each,
// under the rate limit of its log.
func (w *wasmInstance) logStderr(h *Host, stderr *limitedBuffer) {
	for line := range strings.SplitSeq(strings.TrimSpace(stderr.buf.String()), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			h.p.logs.add(h.m, "info", line, true)
		}
	}
}
