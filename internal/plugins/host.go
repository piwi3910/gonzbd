package plugins

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"unicode/utf8"
)

// Event is what a plugin is told. Every kind receives the same document: a
// JavaScript plugin as the argument of onEvent, a WebAssembly plugin on
// standard input, a remote plugin as the body of a signed POST.
type Event struct {
	// ID identifies the delivery.
	ID string `json:"id"`
	// Type is the hook.
	Type string `json:"type"`
	At   string `json:"at"`
	// Job is the job the event is about, when it is about one.
	Job    *JobInfo `json:"job,omitempty"`
	Level  string   `json:"level,omitempty"`
	Title  string   `json:"title,omitempty"`
	Detail string   `json:"detail,omitempty"`
	// Reply says whether the plugin's reply can change the job (a synchronous hook).
	Reply bool `json:"reply"`
	// Settings is the plugin's settings form as saved, secrets left out. Only a remote
	// plugin is sent it (it has no settings.get of its own); a js or wasm plugin reads
	// its settings with the host API.
	Settings map[string]any `json:"settings,omitempty"`
}

// JobInfo is a job as plugins see it. It never carries the NZB, the archive
// password or the source URL.
type JobInfo struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category"`
	State    string `json:"state"`
	Priority int    `json:"priority"`
	Bytes    int64  `json:"bytes"`
}

// JobChange is what a plugin may change about a job. Absent fields stay.
type JobChange struct {
	Name     *string `json:"name,omitempty"`
	Category *string `json:"category,omitempty"`
	Priority *int    `json:"priority,omitempty"`
	// Pause holds the job back (job.added only).
	Pause *bool `json:"pause,omitempty"`
	// Fail ends the job as failed with this reason.
	Fail *string `json:"fail,omitempty"`
}

// Empty reports whether c changes nothing.
func (c *JobChange) Empty() bool {
	return c == nil || (c.Name == nil && c.Category == nil && c.Priority == nil && c.Pause == nil && c.Fail == nil)
}

// Reply is what a plugin answers to an event. An empty reply, or none, means
// no change.
type Reply struct {
	Change *JobChange `json:"change,omitempty"`
	// Store writes values to the plugin's key-value storage, for a plugin that has no
	// host API of its own (a remote one). It needs the "kv" capability and a synchronous
	// hook, takes at most MaxReplyStore keys, each with a prefix ("tags.<job id>"), and
	// keeps at most MaxRecentKeys keys of one prefix: the oldest go first.
	Store map[string]string `json:"store,omitempty"`
}

// MaxReplyStore bounds the keys of one reply's Store.
const MaxReplyStore = 16

// Jobs is what the host needs of the job queue.
type Jobs interface {
	// Get returns the job.
	Get(ctx context.Context, id string) (JobInfo, error)
	// Apply changes the job. The caller has checked the capability and the hook.
	Apply(ctx context.Context, id string, c JobChange) error
}

// Error codes of a refused or failed host call. They are stable: plugins test
// for them.
const (
	CodeDenied     = "capability_denied"
	CodeBadRequest = "bad_request"
	CodeNotFound   = "not_found"
	CodeLimit      = "limit"
	CodeHost       = "host_denied"
	CodeFailed     = "failed"
)

// HostError is why a host call did not happen.
type HostError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *HostError) Error() string { return e.Code + ": " + e.Message }

func herr(code, format string, a ...any) *HostError {
	return &HostError{Code: code, Message: fmt.Sprintf(format, a...)}
}

// Host call bounds.
const (
	// MaxHostCalls bounds the host calls of one invocation.
	MaxHostCalls = 64
	// MaxHostFetches bounds the HTTP requests of one invocation.
	MaxHostFetches = 8
	// MaxArgBytes bounds the arguments of one host call.
	MaxArgBytes = 512 << 10
	// MaxResultBytes bounds what a host call returns.
	MaxResultBytes = 2 << 20
	// MaxReplyBytes bounds a plugin's reply.
	MaxReplyBytes = 64 << 10
)

// Host is the host API of one invocation of one plugin. All kinds reach it
// the same way: a JavaScript plugin through the global Gonzo object, a
// WebAssembly plugin through the "gonzo" import module, a remote plugin
// through the native API with its key (which carries the same capabilities).
type Host struct {
	m    *Manager
	p    *plugin
	hook string
	// files is the staging folder of the job at postprocess.before_publish; "" elsewhere.
	files   string
	calls   int
	fetches int
	// mem is the highest memory use seen in this invocation, in bytes.
	mem atomic.Uint64
}

// noteMemory records a sample of the plugin's memory use.
func (h *Host) noteMemory(n uint64) {
	for {
		old := h.mem.Load()
		if n <= old || h.mem.CompareAndSwap(old, n) {
			return
		}
	}
}

// ops maps an operation to the capability that guards it.
var ops = map[string]Capability{
	"log":          CapLog,
	"job.get":      CapJobRead,
	"job.change":   CapJobWrite,
	"http.fetch":   CapHTTP,
	"kv.get":       CapKV,
	"kv.set":       CapKV,
	"kv.delete":    CapKV,
	"kv.list":      CapKV,
	"settings.get": CapKV,
	"files.list":   CapFiles,
	"files.remove": CapFiles,
	"plugin.info":  "",
}

// Call runs one host operation. args and the result are JSON. A refusal is a
// *HostError; the plugin sees its code and message, nothing else.
func (h *Host) Call(ctx context.Context, op string, args []byte) (result []byte, err error) {
	need, known := ops[op]
	if !known {
		return nil, herr(CodeBadRequest, "unknown operation %q", op)
	}
	if need != "" && !h.p.manifest.Has(need) {
		h.m.deny(h.p, op, need)
		return nil, herr(CodeDenied, "%s needs the %q capability, which this plugin did not declare", op, need)
	}
	if need == CapHTTP && h.p.networkRevoked() {
		h.p.logs.add(h.m, "warn", "refused "+op+": an admin revoked the plugin's network access", false)
		return nil, herr(CodeDenied, "the plugin's network access was revoked")
	}
	if h.calls++; h.calls > MaxHostCalls {
		return nil, herr(CodeLimit, "more than %d host calls in one invocation", MaxHostCalls)
	}
	if len(args) > MaxArgBytes {
		return nil, herr(CodeLimit, "the arguments are larger than %d bytes", MaxArgBytes)
	}
	if len(args) == 0 {
		args = []byte("{}")
	}
	var out any
	switch op {
	case "log":
		out, err = h.opLog(args)
	case "job.get":
		out, err = h.opJobGet(ctx, args)
	case "job.change":
		out, err = h.opJobChange(ctx, args)
	case "http.fetch":
		out, err = h.opFetch(ctx, args)
	case "kv.get", "kv.set", "kv.delete", "kv.list":
		out, err = h.opKV(ctx, op, args)
	case "settings.get":
		out, err = h.opSettings(ctx, args)
	case "files.list":
		out, err = h.opFilesList(ctx, args)
	case "files.remove":
		out, err = h.opFilesRemove(ctx, args)
	case "plugin.info":
		out = map[string]any{"id": h.p.manifest.ID, "version": h.p.manifest.Version, "hook": h.hook}
	}
	if err != nil {
		var he *HostError
		if !errors.As(err, &he) {
			he = herr(CodeFailed, "%s", scrub(err.Error()))
		}
		return nil, he
	}
	b, merr := json.Marshal(out)
	if merr != nil {
		return nil, herr(CodeFailed, "the result cannot be encoded")
	}
	if len(b) > MaxResultBytes {
		return nil, herr(CodeLimit, "the result is larger than %d bytes", MaxResultBytes)
	}
	return b, nil
}

func decodeArgs(args []byte, v any) error {
	if err := json.Unmarshal(args, v); err != nil {
		return herr(CodeBadRequest, "the arguments are not valid for this operation: %v", scrub(err.Error()))
	}
	return nil
}

func (h *Host) opLog(args []byte) (any, error) {
	var a struct {
		Level string `json:"level"`
		Msg   string `json:"msg"`
	}
	if err := decodeArgs(args, &a); err != nil {
		return nil, err
	}
	switch a.Level {
	case "debug", "info", "warn", "error":
	case "":
		a.Level = "info"
	default:
		return nil, herr(CodeBadRequest, "level must be debug, info, warn or error")
	}
	return map[string]bool{"logged": h.p.logs.add(h.m, a.Level, a.Msg, true)}, nil
}

func (h *Host) opJobGet(ctx context.Context, args []byte) (any, error) {
	var a struct {
		ID string `json:"id"`
		// Detail adds where the job came from (JobDetail); it costs a read of the NZB's head.
		Detail bool `json:"detail"`
	}
	if err := decodeArgs(args, &a); err != nil {
		return nil, err
	}
	if a.ID == "" || len(a.ID) > 64 {
		return nil, herr(CodeBadRequest, "id is required")
	}
	if dj, ok := h.m.o.Jobs.(DetailJobs); ok && a.Detail {
		d, err := dj.Detail(ctx, a.ID)
		if err != nil {
			return nil, herr(CodeNotFound, "no such job")
		}
		return d, nil
	}
	j, err := h.m.o.Jobs.Get(ctx, a.ID)
	if err != nil {
		return nil, herr(CodeNotFound, "no such job")
	}
	return j, nil
}

// JobDetail is a job with where it came from: what job.get returns when asked for
// detail. It never carries the address of the NZB, which can hold an indexer's key,
// only the host it was fetched from, and never the NZB's password.
type JobDetail struct {
	JobInfo
	// SourceHost is the host the NZB was fetched from; empty for an upload.
	SourceHost string `json:"source_host,omitempty"`
	// Meta is the NZB's head: its meta tags by lower-case name, at most MaxDetailMeta
	// names of a few short values each, without the password.
	Meta map[string][]string `json:"meta,omitempty"`
}

// MaxDetailMeta bounds the names of a JobDetail's Meta.
const MaxDetailMeta = 20

// DetailJobs is a Jobs that can also say where a job came from.
type DetailJobs interface {
	Jobs
	Detail(ctx context.Context, id string) (JobDetail, error)
}

func (h *Host) opJobChange(ctx context.Context, args []byte) (any, error) {
	var a struct {
		ID     string    `json:"id"`
		Change JobChange `json:"change"`
	}
	if err := decodeArgs(args, &a); err != nil {
		return nil, err
	}
	if a.ID == "" || len(a.ID) > 64 {
		return nil, herr(CodeBadRequest, "id is required")
	}
	if h.hook == HookBeforePublish && a.Change.Fail != nil {
		return nil, herr(CodeBadRequest, "at %s the job fails through the reply of the hook, not through job.change", h.hook)
	}
	if _, err := h.applyChange(ctx, a.ID, &a.Change); err != nil {
		return nil, err
	}
	return map[string]bool{"changed": !a.Change.Empty()}, nil
}

// applyChange validates c for the hook this invocation runs for and applies it.
// At postprocess.before_publish the job is failed by the pipeline that runs the
// hook, which words the failure like any other: applyChange leaves the failure
// out of what it applies and returns its reason.
func (h *Host) applyChange(ctx context.Context, id string, c *JobChange) (failReason string, err error) {
	if c.Empty() {
		return "", nil
	}
	if !h.p.manifest.Has(CapJobWrite) {
		h.m.deny(h.p, "job.change", CapJobWrite)
		return "", herr(CodeDenied, "changing a job needs the %q capability, which this plugin did not declare", CapJobWrite)
	}
	if err := validateChange(h.hook, c); err != nil {
		return "", err
	}
	apply := *c
	if h.hook == HookBeforePublish && apply.Fail != nil {
		failReason, apply.Fail = *apply.Fail, nil
	}
	if apply.Empty() {
		return failReason, nil
	}
	if err := h.m.o.Jobs.Apply(ctx, id, apply); err != nil {
		return "", herr(CodeFailed, "%s", scrub(err.Error()))
	}
	return failReason, nil
}

// validateChange checks what a hook allows: both synchronous hooks take a
// name, a category and a failure; job.added also takes a priority and a pause.
// After the job has ended nothing changes.
func validateChange(hook string, c *JobChange) error {
	switch hook {
	case HookJobAdded, "":
	case HookBeforePublish:
		if c.Priority != nil || c.Pause != nil {
			return herr(CodeBadRequest, "priority and pause cannot change at %s", hook)
		}
	default:
		return herr(CodeBadRequest, "the job cannot change at %s", hook)
	}
	if c.Name != nil {
		n := strings.TrimSpace(*c.Name)
		if n == "" || utf8.RuneCountInString(n) > 200 || strings.ContainsFunc(n, func(r rune) bool { return r < ' ' || r == 0x7f }) {
			return herr(CodeBadRequest, "name must be 1 to 200 characters without control characters")
		}
		c.Name = &n
	}
	if c.Category != nil {
		n := strings.TrimSpace(*c.Category)
		if utf8.RuneCountInString(n) > 80 || strings.ContainsFunc(n, func(r rune) bool { return r < ' ' || r == 0x7f }) {
			return herr(CodeBadRequest, "category must be at most 80 characters without control characters")
		}
		c.Category = &n
	}
	if c.Priority != nil && (*c.Priority < -100 || *c.Priority > 100) {
		return herr(CodeBadRequest, "priority must be -100 to 100")
	}
	if c.Fail != nil {
		n := strings.TrimSpace(*c.Fail)
		if n == "" || utf8.RuneCountInString(n) > 300 {
			return herr(CodeBadRequest, "fail needs a reason of 1 to 300 characters")
		}
		c.Fail = &n
	}
	return nil
}
