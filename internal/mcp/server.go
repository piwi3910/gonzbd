// Package mcp is gonzbd's read-only Model Context Protocol server (GONZBD-209): one HTTP
// endpoint, /mcp, that lets an assistant read the queue, the history, a job and why a job is in
// its state. No tool changes anything: each one is a GET on the native API, dispatched inside
// the process, and each output goes through the redaction layer (internal/redact) before it
// leaves.
//
// The transport is Streamable HTTP. The server speaks the current revision (2026-07-28:
// stateless, no initialize, server/discover, the request metadata headers) and the revisions
// before it (initialize handshake, no session id is issued), chosen per request by what the
// client sends. Replies are single JSON objects; there is no stream, so GET answers 405.
//
// It is written against the specification and not on an SDK: the part of the protocol a
// read-only server needs is a few hundred lines, an SDK would add a dependency to a process that
// keeps its dependency list short, and the redaction and read-only guarantees are easier to
// state about code that is all in this package.
package mcp

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"github.com/piwi3910/gonzbd/internal/buildinfo"
	"github.com/piwi3910/gonzbd/internal/redact"
)

// Protocol versions. Modern is the stateless revision (per-request metadata); the legacy ones
// open with an initialize handshake.
const (
	VersionModern = "2026-07-28"
	headerVersion = "MCP-Protocol-Version"
	metaVersion   = "io.modelcontextprotocol/protocolVersion"
	metaServer    = "io.modelcontextprotocol/serverInfo"
	// DefaultLegacyVersion is what initialize answers when the client asks for a version the
	// server does not know: the latest legacy revision it supports.
	DefaultLegacyVersion = "2025-11-25"
)

// Supported lists the protocol versions the server speaks, newest first.
var Supported = []string{VersionModern, "2025-11-25", "2025-06-18", "2025-03-26"}

func isLegacy(v string) bool { return v != VersionModern && contains(Supported, v) }

func contains(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}

// JSON-RPC and MCP error codes.
const (
	codeParse           = -32700
	codeInvalidRequest  = -32600
	codeMethodNotFound  = -32601
	codeInvalidParams   = -32602
	codeInternal        = -32603
	codeHeaderMismatch  = -32020 // MCP 2026-07-28
	codeUnsupportedVers = -32022 // MCP 2026-07-28
)

// Limits: a request body is a few hundred bytes; a result is bounded so a tool cannot flood a
// client, and only a few calls run at once.
const (
	MaxBodyBytes   = 64 << 10
	MaxResultBytes = 256 << 10
	maxConcurrent  = 8
)

// Options configure a Handler.
type Options struct {
	// Backend runs the read-only calls of the tools.
	Backend Backend
	// Secrets returns the literal secrets to remove from every output (see Secrets). An error
	// stops the call: an output is never sent unscrubbed.
	Secrets func(context.Context) ([]string, error)
	// Enabled says whether the endpoint answers; it is 404 while off. Nil means on.
	Enabled func() bool
	// Authorize authenticates the request and writes the refusal itself; false ends it.
	Authorize func(http.ResponseWriter, *http.Request) bool
	// AuthorizeContext is Authorize for a server that also limits what the caller may read (the
	// user role sees its own jobs only, GONZBD-241): it returns the context the tools run with. It
	// takes the place of Authorize when set.
	AuthorizeContext func(http.ResponseWriter, *http.Request) (context.Context, bool)
	// OriginAllowed is the Origin check of the transport (DNS rebinding); nil allows all.
	OriginAllowed func(*http.Request) bool
	Logger        *slog.Logger
}

// Handler serves the MCP endpoint.
type Handler struct {
	o     Options
	tools []tool
	busy  atomic.Int32
}

// New returns the handler of the endpoint.
func New(o Options) *Handler {
	if o.Logger == nil {
		o.Logger = slog.Default()
	}
	return &Handler{o: o, tools: buildTools()}
}

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// fail answers with a JSON-RPC error. id is nil for an error that belongs to no request.
func fail(w http.ResponseWriter, status int, id json.RawMessage, code int, msg string, data any) {
	body := map[string]any{"jsonrpc": "2.0", "error": rpcError{Code: code, Message: msg, Data: data}}
	if len(id) > 0 {
		body["id"] = id
	}
	writeJSON(w, status, body)
}

// ServeHTTP handles one POST: a JSON-RPC request or notification.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if h.o.Enabled != nil && !h.o.Enabled() {
		http.NotFound(w, r) // off: the endpoint does not exist, and says nothing about auth
		return
	}
	// "Servers MUST validate the Origin header on all incoming connections to prevent DNS
	// rebinding attacks. If the Origin header is present and invalid, servers MUST respond with
	// HTTP 403 Forbidden." (Streamable HTTP, Security & Endpoint)
	if h.o.OriginAllowed != nil && !h.o.OriginAllowed(r) {
		fail(w, http.StatusForbidden, nil, codeInvalidRequest, "the Origin of this request is not allowed", nil)
		return
	}
	if r.Method != http.MethodPost {
		// No GET stream (2026-07-28 removed it; earlier revisions allow a 405) and no session to
		// end with DELETE.
		w.Header().Set("Allow", http.MethodPost)
		fail(w, http.StatusMethodNotAllowed, nil, codeInvalidRequest, "the MCP endpoint takes POST", nil)
		return
	}
	if h.o.AuthorizeContext != nil {
		ctx, ok := h.o.AuthorizeContext(w, r)
		if !ok {
			return
		}
		r = r.WithContext(ctx)
	} else if h.o.Authorize != nil && !h.o.Authorize(w, r) {
		return
	}
	if !acceptsJSON(r.Header.Get("Accept")) {
		fail(w, http.StatusNotAcceptable, nil, codeInvalidRequest, "this server answers application/json: send Accept: application/json, text/event-stream", nil)
		return
	}
	if n := h.busy.Add(1); n > maxConcurrent {
		h.busy.Add(-1)
		w.Header().Set("Retry-After", "1")
		fail(w, http.StatusTooManyRequests, nil, codeInternal, "too many requests at once", nil)
		return
	}
	defer h.busy.Add(-1)

	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, MaxBodyBytes))
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			fail(w, http.StatusRequestEntityTooLarge, nil, codeInvalidRequest, "the request is larger than 64 KiB", nil)
			return
		}
		fail(w, http.StatusBadRequest, nil, codeParse, "the request body could not be read", nil)
		return
	}
	raw = bytes.TrimSpace(raw)
	if len(raw) > 0 && raw[0] == '[' {
		// "The body of the HTTP POST MUST be a single JSON-RPC request or notification."
		fail(w, http.StatusBadRequest, nil, codeInvalidRequest, "send one JSON-RPC message per request, not a batch", nil)
		return
	}
	var req rpcRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		fail(w, http.StatusBadRequest, nil, codeParse, "the body is not valid JSON", nil)
		return
	}
	if req.JSONRPC != "2.0" || req.Method == "" {
		fail(w, http.StatusBadRequest, req.ID, codeInvalidRequest, "not a JSON-RPC 2.0 request", nil)
		return
	}
	if len(req.ID) == 0 {
		// A notification (initialized, cancelled): "the server MUST return HTTP status code 202
		// Accepted with no body."
		w.WriteHeader(http.StatusAccepted)
		return
	}
	if string(req.ID) == "null" {
		fail(w, http.StatusBadRequest, nil, codeInvalidRequest, "the id of a request must not be null", nil)
		return
	}
	h.dispatch(w, r, req)
}

func acceptsJSON(accept string) bool {
	if strings.TrimSpace(accept) == "" {
		return true
	}
	for _, part := range strings.Split(accept, ",") {
		mt := strings.ToLower(strings.TrimSpace(strings.SplitN(part, ";", 2)[0]))
		if mt == "application/json" || mt == "*/*" || mt == "application/*" {
			return true
		}
	}
	return false
}

// params is the decoded params object of a request.
type params struct {
	raw  map[string]json.RawMessage
	meta map[string]json.RawMessage
}

func parseParams(raw json.RawMessage) (params, error) {
	p := params{raw: map[string]json.RawMessage{}, meta: map[string]json.RawMessage{}}
	if len(raw) == 0 || string(raw) == "null" {
		return p, nil
	}
	if err := json.Unmarshal(raw, &p.raw); err != nil {
		return p, err
	}
	if m, ok := p.raw["_meta"]; ok {
		if err := json.Unmarshal(m, &p.meta); err != nil {
			return p, err
		}
	}
	return p, nil
}

func (p params) str(key string) string {
	var s string
	_ = json.Unmarshal(p.raw[key], &s)
	return s
}

func (h *Handler) dispatch(w http.ResponseWriter, r *http.Request, req rpcRequest) {
	p, err := parseParams(req.Params)
	if err != nil {
		fail(w, http.StatusBadRequest, req.ID, codeInvalidParams, "params must be an object", nil)
		return
	}
	_, modern := p.meta[metaVersion]
	hdr := r.Header.Get(headerVersion)
	if modern {
		var v string
		_ = json.Unmarshal(p.meta[metaVersion], &v)
		// "If the server does not implement the requested protocol version ... it MUST respond
		// with 400 Bad Request and an UnsupportedProtocolVersionError listing its supported
		// versions." The header "MUST match" the version in _meta.
		if v != VersionModern {
			fail(w, http.StatusBadRequest, req.ID, codeUnsupportedVers, "Unsupported protocol version", map[string]any{"supported": Supported, "requested": v})
			return
		}
		if msg := modernHeaderMismatch(r, req.Method, p, hdr); msg != "" {
			fail(w, http.StatusBadRequest, req.ID, codeHeaderMismatch, "Header mismatch: "+msg, nil)
			return
		}
	} else if req.Method != "initialize" {
		// A legacy client names the version it negotiated in MCP-Protocol-Version; one that
		// omits the header counts as 2025-03-26, and an unknown one gets 400.
		if hdr != "" && !isLegacy(hdr) {
			fail(w, http.StatusBadRequest, req.ID, codeUnsupportedVers, "Unsupported protocol version", map[string]any{"supported": Supported, "requested": hdr})
			return
		}
	}
	ctx := r.Context()
	switch req.Method {
	case "initialize":
		if modern {
			h.methodNotFound(w, req, modern)
			return
		}
		h.initialize(w, req, p)
	case "ping":
		if modern {
			h.methodNotFound(w, req, modern) // removed in 2026-07-28
			return
		}
		h.result(w, req, modern, map[string]any{})
	case "server/discover":
		if !modern {
			h.methodNotFound(w, req, modern)
			return
		}
		h.result(w, req, modern, map[string]any{
			"supportedVersions": Supported,
			"capabilities":      capabilities(),
			"instructions":      instructions,
			"ttlMs":             3600000, "cacheScope": "private",
		})
	case "tools/list":
		out := map[string]any{"tools": h.toolDefs()}
		if modern {
			out["ttlMs"], out["cacheScope"] = 3600000, "private"
		}
		h.result(w, req, modern, out)
	case "tools/call":
		h.call(ctx, w, req, p, modern)
	default:
		h.methodNotFound(w, req, modern)
	}
}

// modernHeaderMismatch checks the standard request headers of a modern request against its
// body: "Servers that process the request body MUST reject requests where the values specified
// in the headers do not match the corresponding values in the request body."
func modernHeaderMismatch(r *http.Request, method string, p params, version string) string {
	if version == "" {
		return headerVersion + " is missing"
	}
	if version != VersionModern {
		return headerVersion + " " + version + " does not match the protocol version in _meta"
	}
	if got := r.Header.Get("Mcp-Method"); got != method {
		return "Mcp-Method is " + quote(got) + ", the method is " + quote(method)
	}
	if method == "tools/call" {
		got, ok := decodeHeader(r.Header.Get("Mcp-Name"))
		if !ok || got != p.str("name") {
			return "Mcp-Name does not match the tool name"
		}
	}
	return ""
}

func quote(s string) string {
	if len(s) > 64 {
		s = s[:64]
	}
	b, _ := json.Marshal(s)
	return string(b)
}

// decodeHeader reads a header value that may use the Base64 sentinel "=?base64?...?=".
func decodeHeader(v string) (string, bool) {
	const pre, suf = "=?base64?", "?="
	if strings.HasPrefix(v, pre) && strings.HasSuffix(v, suf) && len(v) >= len(pre)+len(suf) {
		b, err := base64.StdEncoding.DecodeString(v[len(pre) : len(v)-len(suf)])
		return string(b), err == nil
	}
	return v, v != ""
}

func (h *Handler) methodNotFound(w http.ResponseWriter, req rpcRequest, modern bool) {
	status := http.StatusOK
	if modern {
		status = http.StatusNotFound // "MUST respond with 404 Not Found and a JSON-RPC error with code -32601"
	}
	fail(w, status, req.ID, codeMethodNotFound, "Method not found: "+req.Method, nil)
}

func capabilities() map[string]any {
	return map[string]any{"tools": map[string]any{"listChanged": false}}
}

const instructions = "gonzbd is a Usenet downloader. These tools only read: the queue, the history, one job, why a job waits, runs at its speed or failed, and the server's speed, pause state and free disk space. Nothing here changes the queue. Secrets are removed from every answer."

func serverInfo() map[string]any {
	return map[string]any{"name": "gonzbd", "title": "gonzbd (read-only)", "version": buildinfo.Version}
}

// result writes a successful result. A modern result carries resultType and the server's
// identity in _meta; a legacy one is the plain result object.
func (h *Handler) result(w http.ResponseWriter, req rpcRequest, modern bool, res map[string]any) {
	if modern {
		res["resultType"] = "complete"
		res["_meta"] = map[string]any{metaServer: serverInfo()}
	}
	writeJSON(w, http.StatusOK, map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": res})
}

// initialize answers the legacy handshake. "If the server supports the requested protocol
// version, it MUST respond with the same version. Otherwise, the server MUST respond with
// another protocol version it supports." No session id is issued ("MAY assign a session ID").
func (h *Handler) initialize(w http.ResponseWriter, req rpcRequest, p params) {
	v := p.str("protocolVersion")
	if !isLegacy(v) {
		v = DefaultLegacyVersion
	}
	h.result(w, req, false, map[string]any{
		"protocolVersion": v,
		"capabilities":    capabilities(),
		"serverInfo":      serverInfo(),
		"instructions":    instructions,
	})
}

// call runs one tool. A bad tool name is a protocol error; a bad argument or a failing API call
// is a tool error the model can read and correct.
func (h *Handler) call(ctx context.Context, w http.ResponseWriter, req rpcRequest, p params, modern bool) {
	name := p.str("name")
	t := h.find(name)
	if t == nil {
		status := http.StatusOK
		fail(w, status, req.ID, codeInvalidParams, "Unknown tool: "+quote(name), nil)
		return
	}
	var args map[string]any
	if raw, ok := p.raw["arguments"]; ok && string(raw) != "null" {
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.UseNumber()
		if err := dec.Decode(&args); err != nil {
			fail(w, http.StatusOK, req.ID, codeInvalidParams, "arguments must be an object", nil)
			return
		}
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	text, isErr := h.run(ctx, t, args)
	h.result(w, req, modern, map[string]any{
		"content": []any{map[string]any{"type": "text", "text": text}},
		"isError": isErr,
	})
}

// run executes the tool and returns the text of the result. Whatever the tool returns, error
// text included, is scrubbed before it is sent.
func (h *Handler) run(ctx context.Context, t *tool, args map[string]any) (string, bool) {
	val, err := t.call(ctx, h.o.Backend, args)
	isErr := err != nil
	if isErr {
		val = map[string]any{"error": err.Error()}
	}
	var secrets []string
	if h.o.Secrets != nil {
		var serr error
		if secrets, serr = h.o.Secrets(ctx); serr != nil {
			h.o.Logger.Error("mcp: collecting secrets to redact", "err", serr)
			return "the answer was withheld: the redaction list could not be built", true
		}
	}
	// Through JSON and back, so that redact.JSON walks plain maps whatever the tool built.
	raw, err := json.Marshal(val)
	if err != nil {
		return "the answer could not be encoded", true
	}
	var tree any
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&tree); err != nil {
		return "the answer could not be decoded", true
	}
	out, err := json.MarshalIndent(redact.JSON(tree, secrets), "", " ")
	if err != nil {
		return "the answer could not be encoded", true
	}
	if len(out) > MaxResultBytes {
		return "the answer is larger than 256 KiB: ask for fewer rows (a smaller limit) or add a filter", true
	}
	return string(out), isErr
}
