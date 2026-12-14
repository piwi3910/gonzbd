package plugins

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/dlclark/regexp2/v2"
	"github.com/dop251/goja"
)

// jsRegexTimeout bounds one regular expression match. goja matches with regexp2,
// which backtracks, and a match cannot be interrupted from outside; regexp2 has a
// match timeout instead, set here for every expression of the process (goja gives
// no per-expression hook, and gonzbd uses regexp2 nowhere else). The bound is
// short: a script that needs more than this for one match is a runaway.
const jsRegexTimeout = 250 * time.Millisecond

func init() { regexp2.DefaultMatchTimeout = jsRegexTimeout }

// JavaScript plugins run in goja, a pure-Go ECMAScript engine: no cgo, no Node.js,
// no build step. A call gets a fresh engine, so nothing leaks from one call to
// the next (a plugin keeps state in its key-value store), and the memory of a
// call is reclaimed as soon as it ends.
//
// What is enforced, and how:
//
//   - Time: the call's context deadline interrupts the engine between
//     instructions. A regular expression match cannot be interrupted, so each
//     match is bounded by jsRegexTimeout and fails the call as a time limit. A
//     single other built-in that does not return cannot be interrupted; the
//     caller is let go at the deadline plus a short grace (ErrAbandoned) and the
//     plugin counts a failure.
//   - Memory: goja has no heap cap. A sampler looks at the process heap every
//     2 ms (runtime/metrics); when the heap objects have grown by half the limit
//     it forces a collection and, if the live heap is more than the limit above
//     what it was when the call began, interrupts the call (see memMeter). That is
//     an estimate of what the call retains, not an exact figure: the Go heap is
//     shared, so growth that other goroutines retain meanwhile counts against the
//     plugin, and a call can hold somewhat more than the limit (up to half again,
//     plus what it allocates in a sampling step) before it is stopped. The built-ins
//     that build a whole big string in one step (repeat, padStart, padEnd) are
//     wrapped to refuse a result beyond a quarter of the limit. The call stack is
//     limited to 256 frames.
//   - Data across the boundary: arguments, results, replies, log lines and
//     storage are all size limited (see host.go).
const (
	jsMaxScript   = 2 << 20
	jsStackFrames = 256
	jsSampleEvery = 2 * time.Millisecond
)

type jsInstance struct {
	prog *goja.Program
	p    *plugin
}

func loadJS(_ context.Context, _ *Manager, p *plugin) (Instance, error) {
	path, err := entryPath(p.dir, p.manifest)
	if err != nil {
		return nil, err
	}
	src, err := readLimited(path, jsMaxScript)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", p.manifest.Entry, err)
	}
	prog, err := goja.Compile(p.manifest.Entry, string(src), false)
	if err != nil {
		return nil, fmt.Errorf("%s does not compile: %s", p.manifest.Entry, scrub(err.Error()))
	}
	return &jsInstance{prog: prog, p: p}, nil
}

func (*jsInstance) Close() error { return nil }

// jsGuards wraps the built-ins that allocate a whole result in one step.
const jsGuards = `(function (limit) {
  function guard(proto, name, size) {
    var orig = proto[name];
    Object.defineProperty(proto, name, { configurable: true, writable: true, value: function () {
      if (size.apply(this, arguments) > limit) throw new RangeError("result larger than the plugin's memory limit");
      return orig.apply(this, arguments);
    }});
  }
  guard(String.prototype, "repeat", function (n) { return String(this).length * Math.max(0, Number(n) || 0); });
  guard(String.prototype, "padStart", function (n) { return Number(n) || 0; });
  guard(String.prototype, "padEnd", function (n) { return Number(n) || 0; });
})`

func (i *jsInstance) Handle(ctx context.Context, h *Host, ev Event) (reply *Reply, err error) {
	vm := goja.New()
	vm.SetMaxCallStackSize(jsStackFrames)
	limit := uint64(i.p.manifest.MemoryMB()) << 20 //nolint:gosec // validated: 4 to 256

	if g, gerr := vm.RunString(jsGuards); gerr == nil {
		if fn, ok := goja.AssertFunction(g); ok {
			_, _ = fn(goja.Undefined(), vm.ToValue(int64(limit/4))) //nolint:gosec // at most 64 MiB
		}
	}
	i.install(ctx, vm, h)

	// The watchdog: time through ctx, memory through the allocation meter.
	meter := newMemMeter()
	done := make(chan struct{})
	defer close(done)
	defer func() {
		h.noteMemory(meter.peakBytes()) // a short call may never have been sampled by the watchdog
	}()
	go func() {
		t := time.NewTicker(jsSampleEvery)
		defer t.Stop()
		for {
			select {
			case <-done:
				return
			case <-ctx.Done():
				vm.Interrupt(&LimitError{What: "time", Detail: "the call ran past its time limit"})
				return
			case <-t.C:
				if meter.exceeded(limit) {
					vm.Interrupt(&LimitError{What: "memory", Detail: fmt.Sprintf("the call allocated more than %d MB", limit>>20)})
					return
				}
			}
		}
	}()

	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("the plugin panicked: %v", r)
		}
	}()

	if _, rerr := vm.RunProgram(i.prog); rerr != nil {
		return nil, jsError(rerr)
	}
	fnv := vm.Get("onEvent")
	fn, ok := goja.AssertFunction(fnv)
	if !ok {
		return nil, errors.New("the script defines no function onEvent(event)")
	}
	evJSON, _ := json.Marshal(ev)
	var evAny any
	_ = json.Unmarshal(evJSON, &evAny)
	res, cerr := fn(goja.Undefined(), vm.ToValue(evAny))
	if cerr != nil {
		return nil, jsError(cerr)
	}
	if res == nil || goja.IsUndefined(res) || goja.IsNull(res) {
		return nil, nil
	}
	exp := res.Export()
	if _, isPromise := exp.(*goja.Promise); isPromise {
		return nil, errors.New("onEvent returned a Promise: async functions are not supported, return the reply directly")
	}
	b, merr := json.Marshal(exp)
	if merr != nil {
		return nil, fmt.Errorf("the reply cannot be encoded: %s", scrub(merr.Error()))
	}
	return decodeReply(b)
}

// jsError turns an error of the engine into the one to report.
func jsError(err error) error {
	var ie *goja.InterruptedError
	if errors.As(err, &ie) {
		if le, ok := ie.Value().(*LimitError); ok {
			return le
		}
		return &LimitError{What: "time", Detail: "interrupted"}
	}
	var so *goja.StackOverflowError
	if errors.As(err, &so) {
		return &LimitError{What: "memory", Detail: "the call stack is deeper than 256 frames"}
	}
	var ex *goja.Exception
	if errors.As(err, &ex) {
		msg := ex.Value().String()
		if strings.Contains(msg, "match timeout after") {
			return &LimitError{What: "time", Detail: "a regular expression match ran past " + jsRegexTimeout.String()}
		}
		if o, ok := ex.Value().(*goja.Object); ok {
			if code := o.Get("code"); code != nil && !goja.IsUndefined(code) {
				msg = code.String() + ": " + o.Get("message").String()
			}
		}
		return errors.New("the plugin threw: " + scrub(msg))
	}
	return errors.New(scrub(err.Error()))
}

// install defines the host API in the engine: the global gonzbd object and
// console. Every function ends in Host.Call, which checks the capability.
func (i *jsInstance) install(ctx context.Context, vm *goja.Runtime, h *Host) {
	throw := func(he *HostError) {
		ctor := vm.Get("Error")
		obj, err := vm.New(ctor, vm.ToValue(he.Message))
		if err != nil {
			panic(vm.ToValue(he.Message))
		}
		_ = obj.Set("code", he.Code)
		panic(obj)
	}
	call := func(op string, arg goja.Value) goja.Value {
		var args []byte
		if arg != nil && !goja.IsUndefined(arg) && !goja.IsNull(arg) {
			var err error
			if args, err = json.Marshal(arg.Export()); err != nil {
				throw(herr(CodeBadRequest, "the argument cannot be encoded as JSON"))
			}
		}
		out, err := h.Call(ctx, op, args)
		if err != nil {
			var he *HostError
			if !errors.As(err, &he) {
				he = herr(CodeFailed, "%s", scrub(err.Error()))
			}
			throw(he)
		}
		var v any
		_ = json.Unmarshal(out, &v)
		return vm.ToValue(v)
	}
	str := func(v goja.Value) string {
		if v == nil || goja.IsUndefined(v) || goja.IsNull(v) {
			return ""
		}
		return v.String()
	}
	obj := func(kv map[string]any) goja.Value { return vm.ToValue(kv) }

	logf := func(level string) func(goja.FunctionCall) goja.Value {
		return func(c goja.FunctionCall) goja.Value {
			parts := make([]string, len(c.Arguments))
			for k, a := range c.Arguments {
				parts[k] = str(a)
			}
			_, _ = h.Call(ctx, "log", mustJSON(map[string]string{"level": level, "msg": strings.Join(parts, " ")}))
			return goja.Undefined()
		}
	}
	console := vm.NewObject()
	for _, l := range []string{"debug", "info", "warn", "error"} {
		_ = console.Set(l, logf(l))
	}
	_ = console.Set("log", logf("info"))
	_ = vm.Set("console", console)

	g := vm.NewObject()
	_ = g.Set("log", func(c goja.FunctionCall) goja.Value {
		return call("log", obj(map[string]any{"level": str(c.Argument(0)), "msg": str(c.Argument(1))}))
	})
	_ = g.Set("info", func(goja.FunctionCall) goja.Value { return call("plugin.info", nil) })
	jobObj := vm.NewObject()
	_ = jobObj.Set("get", func(c goja.FunctionCall) goja.Value {
		// gonzbd.job.get(id, true) adds where the job came from: source_host and meta.
		return call("job.get", obj(map[string]any{"id": str(c.Argument(0)), "detail": c.Argument(1).ToBoolean()}))
	})
	_ = jobObj.Set("change", func(c goja.FunctionCall) goja.Value {
		return call("job.change", obj(map[string]any{"id": str(c.Argument(0)), "change": c.Argument(1).Export()}))
	})
	_ = g.Set("job", jobObj)
	httpObj := vm.NewObject()
	_ = httpObj.Set("fetch", func(c goja.FunctionCall) goja.Value {
		a := c.Argument(0)
		if _, isStr := a.Export().(string); isStr {
			a = obj(map[string]any{"url": a.String()})
		}
		return call("http.fetch", a)
	})
	_ = g.Set("http", httpObj)
	kv := vm.NewObject()
	_ = kv.Set("get", func(c goja.FunctionCall) goja.Value {
		r := call("kv.get", obj(map[string]any{"key": str(c.Argument(0))}))
		if m, ok := r.Export().(map[string]any); ok && m["found"] == true {
			return vm.ToValue(m["value"])
		}
		return goja.Null()
	})
	_ = kv.Set("set", func(c goja.FunctionCall) goja.Value {
		call("kv.set", obj(map[string]any{"key": str(c.Argument(0)), "value": str(c.Argument(1))}))
		return goja.Undefined()
	})
	_ = kv.Set("delete", func(c goja.FunctionCall) goja.Value {
		return call("kv.delete", obj(map[string]any{"key": str(c.Argument(0))}))
	})
	_ = kv.Set("list", func(c goja.FunctionCall) goja.Value {
		r := call("kv.list", obj(map[string]any{"prefix": str(c.Argument(0))}))
		if m, ok := r.Export().(map[string]any); ok {
			return vm.ToValue(m["keys"])
		}
		return vm.ToValue([]any{})
	})
	_ = g.Set("kv", kv)
	settingsObj := vm.NewObject()
	_ = settingsObj.Set("get", func(c goja.FunctionCall) goja.Value {
		if k := c.Argument(0); k == nil || goja.IsUndefined(k) || goja.IsNull(k) {
			r := call("settings.get", nil)
			if m, ok := r.Export().(map[string]any); ok {
				return vm.ToValue(m["values"])
			}
			return vm.ToValue(map[string]any{})
		}
		r := call("settings.get", obj(map[string]any{"key": str(c.Argument(0))}))
		if m, ok := r.Export().(map[string]any); ok && m["found"] == true {
			return vm.ToValue(m["value"])
		}
		return goja.Null()
	})
	_ = g.Set("settings", settingsObj)
	filesObj := vm.NewObject()
	_ = filesObj.Set("list", func(goja.FunctionCall) goja.Value { return call("files.list", nil) })
	_ = filesObj.Set("remove", func(c goja.FunctionCall) goja.Value {
		return call("files.remove", obj(map[string]any{"paths": c.Argument(0).Export()}))
	})
	_ = g.Set("files", filesObj)
	_ = vm.Set("gonzbd", g)
}

func mustJSON(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}
