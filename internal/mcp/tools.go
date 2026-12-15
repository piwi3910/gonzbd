package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/piwi3910/gonzbd/internal/auth"
	"github.com/piwi3910/gonzbd/internal/owner"
)

// Backend runs the read-only calls of the tools: it answers a GET of a path on the native API.
// There is no method parameter on purpose: nothing in this package can ask for anything but a
// read.
type Backend interface {
	Get(ctx context.Context, path string) (status int, body []byte, err error)
}

// maxBackendBody bounds what one internal call may return.
const maxBackendBody = 4 << 20

// HandlerBackend serves the calls from the native API's own handler, with the privileges of a
// read-only credential and without the HTTP middleware (the endpoint authenticated the caller
// already). Only /api/v1 paths are served.
type HandlerBackend struct{ H http.Handler }

// Get implements Backend.
func (b HandlerBackend) Get(ctx context.Context, path string) (status int, body []byte, err error) {
	if !strings.HasPrefix(path, "/api/v1/") {
		return 0, nil, errors.New("mcp: only the native API can be read")
	}
	defer func() {
		if recover() != nil { // a handler that panics must not take the endpoint down with it
			status, body, err = 0, nil, errors.New("mcp: the read failed inside the server")
		}
	}()
	ctx = auth.WithLevel(ctx, auth.LevelRead)
	if _, scoped := owner.Scope(ctx); scoped {
		// The middleware is not in front of this call, so the user role's list of reads is applied here.
		route, _, _ := strings.Cut(path, "?")
		if !auth.UserMay(http.MethodGet, route) {
			return http.StatusForbidden, []byte(`{"error":"this account may not read that"}`), nil
		}
	}
	req := httptest.NewRequestWithContext(ctx, http.MethodGet, path, http.NoBody)
	req.RemoteAddr = "127.0.0.1:0"
	rec := httptest.NewRecorder()
	b.H.ServeHTTP(rec, req)
	if rec.Body.Len() > maxBackendBody {
		return 0, nil, errors.New("mcp: the answer is too large")
	}
	return rec.Code, rec.Body.Bytes(), nil
}

// tool is one MCP tool. Every tool is read-only: the annotation says so to the client, and the
// Backend has no way to do anything else.
type tool struct {
	name, title, description string
	args                     []arg
	invoke                   func(ctx context.Context, b Backend, a map[string]string) (any, error)
}

type argKind int

const (
	argString argKind = iota
	argInt
	argStrings // a string, or an array of strings (joined with commas)
)

type arg struct {
	name, description string
	kind              argKind
	required          bool
	min, max          int
	enum              []string
	pattern           *regexp.Regexp
}

// ToolNames returns the names of the registered tools, in the order tools/list gives them.
func (h *Handler) ToolNames() []string {
	out := make([]string, len(h.tools))
	for i, t := range h.tools {
		out[i] = t.name
	}
	return out
}

func (h *Handler) find(name string) *tool {
	for i := range h.tools {
		if h.tools[i].name == name {
			return &h.tools[i]
		}
	}
	return nil
}

// toolDefs is the tools/list result. The order is fixed ("Servers SHOULD return tools from
// tools/list in a deterministic order"). Every tool carries readOnlyHint: true.
func (h *Handler) toolDefs() []any {
	out := make([]any, 0, len(h.tools))
	for _, t := range h.tools {
		props := map[string]any{}
		var required []string
		for _, a := range t.args {
			props[a.name] = a.schema()
			if a.required {
				required = append(required, a.name)
			}
		}
		schema := map[string]any{"type": "object", "properties": props, "additionalProperties": false}
		if len(required) > 0 {
			schema["required"] = required
		}
		out = append(out, map[string]any{
			"name": t.name, "title": t.title, "description": t.description,
			"inputSchema": schema,
			"annotations": map[string]any{
				"title": t.title, "readOnlyHint": true, "destructiveHint": false,
				"idempotentHint": true, "openWorldHint": false,
			},
		})
	}
	return out
}

func (a arg) schema() map[string]any {
	s := map[string]any{"description": a.description}
	switch a.kind {
	case argString:
		s["type"] = "string"
		if len(a.enum) > 0 {
			s["enum"] = a.enum
		}
		if a.pattern != nil {
			s["pattern"] = a.pattern.String()
		}
	case argInt:
		s["type"] = "integer"
		s["minimum"], s["maximum"] = a.min, a.max
	case argStrings:
		s["type"] = "array"
		s["items"] = map[string]any{"type": "string"}
	}
	return s
}

// check validates args against the tool's declared arguments and returns them as strings.
func (t tool) check(args map[string]any) (map[string]string, error) {
	out := map[string]string{}
	for k := range args {
		if !slices.ContainsFunc(t.args, func(a arg) bool { return a.name == k }) {
			return nil, fmt.Errorf("unknown argument %q", k)
		}
	}
	for _, a := range t.args {
		v, ok := args[a.name]
		if !ok || v == nil {
			if a.required {
				return nil, fmt.Errorf("argument %q is required", a.name)
			}
			continue
		}
		s, err := a.value(v)
		if err != nil {
			return nil, fmt.Errorf("argument %q: %w", a.name, err)
		}
		out[a.name] = s
	}
	return out, nil
}

func (a arg) value(v any) (string, error) {
	switch a.kind {
	case argString:
		s, ok := v.(string)
		if !ok {
			return "", errors.New("must be a string")
		}
		if len(s) > 256 {
			return "", errors.New("is too long")
		}
		if len(a.enum) > 0 && !slices.Contains(a.enum, s) {
			return "", fmt.Errorf("must be one of %s", strings.Join(a.enum, ", "))
		}
		if a.pattern != nil && !a.pattern.MatchString(s) {
			return "", errors.New("has characters a value of this kind does not have")
		}
		return s, nil
	case argInt:
		n, ok := v.(json.Number)
		if !ok {
			return "", errors.New("must be an integer")
		}
		i, err := strconv.Atoi(n.String())
		if err != nil || i < a.min || i > a.max {
			return "", fmt.Errorf("must be an integer from %d to %d", a.min, a.max)
		}
		return strconv.Itoa(i), nil
	case argStrings:
		var parts []string
		switch x := v.(type) {
		case string:
			parts = []string{x}
		case []any:
			for _, e := range x {
				s, ok := e.(string)
				if !ok {
					return "", errors.New("must be strings")
				}
				parts = append(parts, s)
			}
		default:
			return "", errors.New("must be a string or an array of strings")
		}
		for _, p := range parts {
			if len(p) > 64 || strings.ContainsAny(p, "&=#?") {
				return "", errors.New("has characters a value of this kind does not have")
			}
		}
		return strings.Join(parts, ","), nil
	}
	return "", errors.New("unsupported")
}

// ---- the tools ----

var idPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

func idArg() arg {
	return arg{name: "id", description: "The job id, as listed by list_queue or list_history.", kind: argString, required: true, pattern: idPattern}
}

func pagingArgs() []arg {
	return []arg{
		{name: "limit", description: "How many rows to return (1 to 100, default 25).", kind: argInt, min: 1, max: 100},
		{name: "offset", description: "How many rows to skip, for the next page.", kind: argInt, min: 0, max: 1_000_000},
	}
}

func buildTools() []tool {
	return []tool{
		{
			name: "get_server_status", title: "Server status",
			description: "The downloader's state: whether downloads and post-processing are paused, the bandwidth limit, the current download speed, how many jobs are queued and running, and the free disk space of its folders.",
			invoke:      serverStatus,
		},
		{
			name: "list_queue", title: "List the queue",
			description: "Jobs that are queued, downloading, paused or being processed, in queue order, with progress, speed, ETA and why a job is held. Filter by state, category or a name search; page with limit and offset.",
			args: append([]arg{
				{name: "state", description: "Only these states (queued, downloading, paused, waiting_for_space, verifying, repairing, extracting, finalizing, ...).", kind: argStrings},
				{name: "q", description: "Only jobs whose name contains this text.", kind: argString},
				{name: "category", description: "Only jobs of this category.", kind: argString},
				{name: "sort", description: "Order: position (default), priority, name, size, added, progress or eta; a leading - reverses it.", kind: argString, pattern: regexp.MustCompile(`^-?(position|priority|name|size|added|progress|eta)$`)},
			}, pagingArgs()...),
			invoke: func(ctx context.Context, b Backend, a map[string]string) (any, error) {
				return listCall(ctx, b, "/api/v1/queue", listQueueTool, a)
			},
		},
		{
			name: "list_history", title: "List the history",
			description: "Finished jobs (completed, repaired, failed, cancelled), newest first, with the outcome and, for a failed job, the stage and the failure reason code. Filter by outcome, failure code, category, name or finish time; page with limit and offset.",
			args: append([]arg{
				{name: "outcome", description: "Only these outcomes: completed, failed, cancelled or repaired.", kind: argStrings},
				{name: "code", description: "Only jobs that failed with this reason code (for example articles_missing, password_required, no_space).", kind: argString, pattern: regexp.MustCompile(`^[a-z0-9_.]{1,64}$`)},
				{name: "q", description: "Only jobs whose name contains this text.", kind: argString},
				{name: "category", description: "Only jobs of this category.", kind: argString},
				{name: "from", description: "Finished at or after this time (RFC 3339 or YYYY-MM-DD).", kind: argString, pattern: regexp.MustCompile(`^[0-9T:+.Z-]{8,40}$`)},
				{name: "to", description: "Finished at or before this time (RFC 3339 or YYYY-MM-DD).", kind: argString, pattern: regexp.MustCompile(`^[0-9T:+.Z-]{8,40}$`)},
				{name: "sort", description: "Order: finished, name, size or outcome; a leading - reverses it (default -finished).", kind: argString, pattern: regexp.MustCompile(`^-?(finished|name|size|outcome)$`)},
				{name: "archived", description: "false (default) hides the archive, true shows only it, all shows both.", kind: argString, enum: []string{"false", "true", "all"}},
			}, pagingArgs()...),
			invoke: func(ctx context.Context, b Backend, a map[string]string) (any, error) {
				return listCall(ctx, b, "/api/v1/history", listHistoryTool, a)
			},
		},
		{
			name: "get_job", title: "Job detail",
			description: "One job by id: its state, category, size, the transitions it went through, where its files are, how it was added and its live progress, and the media files that can be played now (stream_files: name, size, how much is downloaded, state; no link). Never includes a password.",
			args:        []arg{idArg()},
			invoke:      getJob,
		},
		{
			name: "explain_job", title: "Why is this job in its state",
			description: "Why a job waits, runs at its speed, or failed: the explanation of the queue (what limits it and the numbers behind it), and for a failed job the stable failure reason code with its parameters and text, plus the last transitions.",
			args:        []arg{idArg()},
			invoke:      explainJob,
		},
	}
}

// the argument names each list tool forwards.
var (
	listQueueTool   = []string{"state", "q", "category", "sort", "limit", "offset"}
	listHistoryTool = []string{"outcome", "code", "q", "category", "from", "to", "sort", "archived", "limit", "offset"}
)

// call validates the arguments and runs the tool.
func (t tool) call(ctx context.Context, b Backend, a map[string]any) (any, error) {
	args, err := t.check(a)
	if err != nil {
		return nil, err
	}
	return t.invoke(ctx, b, args)
}

// get reads one path of the native API and decodes the JSON answer. A non-2xx answer becomes an
// error carrying the API's own message, which tells the model what to change.
func get(ctx context.Context, b Backend, path string) (map[string]any, error) {
	status, body, err := b.Get(ctx, path)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	if derr := dec.Decode(&out); derr != nil && status/100 == 2 {
		return nil, errors.New("the server answered something that is not JSON")
	}
	if status/100 != 2 {
		msg := fmt.Sprintf("the request failed with status %d", status)
		if e, ok := out["error"].(string); ok && e != "" {
			msg = e
			if d, ok := out["detail"].(string); ok && d != "" {
				msg += ": " + d
			}
		}
		if status == http.StatusNotFound {
			msg = "not found: " + msg
		}
		return nil, errors.New(msg)
	}
	return out, nil
}

func listCall(ctx context.Context, b Backend, path string, names []string, a map[string]string) (any, error) {
	q := url.Values{}
	for _, n := range names {
		if v, ok := a[n]; ok {
			q.Set(n, v)
		}
	}
	if q.Get("limit") == "" {
		q.Set("limit", "25")
	}
	return get(ctx, b, path+"?"+q.Encode())
}

func getJob(ctx context.Context, b Backend, a map[string]string) (any, error) {
	path := "/api/v1/jobs/" + url.PathEscape(a["id"])
	out, err := get(ctx, b, path)
	if err != nil {
		return nil, err
	}
	// The files of the job that can be played (GONZBD-205), without a link: a signed stream URL
	// is a credential, so only these fields of the list are taken, never a url, a sig or a link.
	// A server without streaming, or a job with nothing to play, leaves the key out.
	if l, err := get(ctx, b, path+"/stream"); err == nil {
		if files := streamFiles(l["files"]); len(files) > 0 {
			out["stream_files"] = files
		}
	}
	return out, nil
}

// streamFileFields are the fields of a stream list entry get_job passes on.
var streamFileFields = []string{"name", "size", "ready_bytes", "state", "content_type", "kind", "playable", "source"}

func streamFiles(v any) []any {
	list, _ := v.([]any)
	var out []any
	for _, e := range list {
		m, ok := e.(map[string]any)
		if !ok {
			continue
		}
		f := map[string]any{}
		for _, k := range streamFileFields {
			if x, ok := m[k]; ok {
				f[k] = x
			}
		}
		out = append(out, f)
	}
	return out
}

func explainJob(ctx context.Context, b Backend, a map[string]string) (any, error) {
	id := a["id"]
	detail, err := get(ctx, b, "/api/v1/jobs/"+url.PathEscape(id))
	if err != nil {
		return nil, err
	}
	why, err := get(ctx, b, "/api/v1/jobs/"+url.PathEscape(id)+"/explain")
	if err != nil {
		return nil, err
	}
	out := map[string]any{"explanation": why}
	if j, ok := detail["job"].(map[string]any); ok {
		sum := map[string]any{}
		for _, k := range []string{"id", "name", "category", "state", "explanation", "bytes"} {
			if v, ok := j[k]; ok {
				sum[k] = v
			}
		}
		out["job"] = sum
		// The precise failure reason: a stable code, its parameters and the English text.
		if f, ok := j["failure"]; ok {
			out["failure"] = f
		}
	}
	if ts, ok := detail["transitions"].([]any); ok {
		out["recent_transitions"] = ts[max(0, len(ts)-10):]
	}
	return out, nil
}

func serverStatus(ctx context.Context, b Backend, _ map[string]string) (any, error) {
	status, err := get(ctx, b, "/api/v1/status")
	if err != nil {
		return nil, err
	}
	sum, err := get(ctx, b, "/api/v1/queue/summary")
	if err != nil {
		return nil, err
	}
	out := map[string]any{"status": status, "queue": sum}
	// Free disk space is the part that may be missing (a build without storage): leave it out.
	if st, err := get(ctx, b, "/api/v1/storage"); err == nil {
		disks := []any{}
		if dirs, ok := st["dirs"].([]any); ok {
			for _, d := range dirs {
				m, ok := d.(map[string]any)
				if !ok {
					continue
				}
				e := map[string]any{}
				for _, k := range []string{"role", "path", "free_bytes", "total_bytes", "error"} {
					if v, ok := m[k]; ok {
						e[k] = v
					}
				}
				disks = append(disks, e)
			}
		}
		out["disk"] = disks
		if in, ok := st["intake"]; ok {
			out["intake"] = in
		}
	}
	return out, nil
}
