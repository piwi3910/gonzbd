// Package gonzbdplugin is the Go helper for gonzbd plugins built to
// WebAssembly with the standard toolchain:
//
//	GOOS=wasip1 GOARCH=wasm go build -o plugin.wasm .
//
// A plugin is a program whose main calls Run with its event handler. gonzbd
// starts the module for each event, hands it the event on standard input, and
// reads the reply from standard output; Run does both. The host API (jobs,
// HTTP, storage, log) is reached with the functions of this package, each
// behind a capability the plugin's gonzbd-plugin.json declares: a call without
// the capability returns an *Error with Code "capability_denied".
//
// Everything printed to standard error becomes a line of the plugin's log.
// The package also builds on other platforms, so a plugin's logic can be tested
// with go test: set Transport to stand in for the host.
package gonzbdplugin

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
)

// Event is what gonzbd tells the plugin.
type Event struct {
	ID   string `json:"id"`
	Type string `json:"type"`
	At   string `json:"at"`
	// Job is the job the event is about, when it is about one.
	Job    *Job   `json:"job,omitempty"`
	Level  string `json:"level,omitempty"`
	Title  string `json:"title,omitempty"`
	Detail string `json:"detail,omitempty"`
	// Reply says whether the handler's reply can change the job.
	Reply bool `json:"reply"`
	// Settings is sent to remote plugins only; a Go plugin reads them with Call("settings.get").
	Settings map[string]any `json:"settings,omitempty"`
}

// Job is a job as plugins see it.
type Job struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category"`
	State    string `json:"state"`
	Priority int    `json:"priority"`
	Bytes    int64  `json:"bytes"`
}

// Change is what a plugin may change about a job. Nil fields stay as they are.
type Change struct {
	Name     *string `json:"name,omitempty"`
	Category *string `json:"category,omitempty"`
	Priority *int    `json:"priority,omitempty"`
	// Pause holds the job back (hook job.added only).
	Pause *bool `json:"pause,omitempty"`
	// Fail ends the job as failed with this reason.
	Fail *string `json:"fail,omitempty"`
}

// Reply is what the handler answers. A nil Reply, or one without a Change,
// changes nothing. A change needs the "job.write" capability and a hook that
// allows it (job.added, postprocess.before_publish).
type Reply struct {
	Change *Change `json:"change,omitempty"`
	// Store writes values to the plugin's storage (capability "kv"): keys need a prefix,
	// such as "tags.<job id>". For a plugin that has no host API, a remote one; a Go plugin
	// built to WebAssembly uses KVSet.
	Store map[string]string `json:"store,omitempty"`
}

// Error is a refused or failed host call.
type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *Error) Error() string { return e.Code + ": " + e.Message }

// Error codes.
const (
	CodeDenied     = "capability_denied"
	CodeBadRequest = "bad_request"
	CodeNotFound   = "not_found"
	CodeLimit      = "limit"
	CodeHost       = "host_denied"
	CodeFailed     = "failed"
)

// Run reads the event, calls handle and writes its reply. Call it from main
// and return afterwards. A handler that returns an error ends the call as a
// failure: gonzbd skips the plugin for this event, logs the error and the job
// goes on.
func Run(handle func(Event) (*Reply, error)) {
	in, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, "reading the event:", err)
		os.Exit(1)
	}
	var ev Event
	if err := json.Unmarshal(in, &ev); err != nil {
		fmt.Fprintln(os.Stderr, "the event is not valid JSON:", err)
		os.Exit(1)
	}
	reply, err := handle(ev)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	if reply != nil {
		if err := json.NewEncoder(os.Stdout).Encode(reply); err != nil {
			fmt.Fprintln(os.Stderr, "writing the reply:", err)
			os.Exit(1)
		}
	}
}

// Call runs a host operation: args is encoded as JSON, the result is decoded
// into result (nil to ignore it).
func Call(op string, args, result any) error {
	var b []byte
	if args != nil {
		var err error
		if b, err = json.Marshal(args); err != nil {
			return err
		}
	}
	env, err := rawCall(op, b)
	if err != nil {
		return err
	}
	var e struct {
		OK    json.RawMessage `json:"ok"`
		Error *Error          `json:"error"`
	}
	if err := json.Unmarshal(env, &e); err != nil {
		return fmt.Errorf("the host's answer is not valid: %w", err)
	}
	if e.Error != nil {
		return e.Error
	}
	if result != nil {
		return json.Unmarshal(e.OK, result)
	}
	return nil
}

// Denied reports whether err is a refusal for a missing capability.
func Denied(err error) bool {
	var e *Error
	return errors.As(err, &e) && e.Code == CodeDenied
}

// Log writes a line to the plugin's log (capability "log"). level is debug,
// info, warn or error.
func Log(level, msg string) error {
	return Call("log", map[string]string{"level": level, "msg": msg}, nil)
}

// GetJob reads a job (capability "job.read").
func GetJob(id string) (Job, error) {
	var j Job
	err := Call("job.get", map[string]string{"id": id}, &j)
	return j, err
}

// ChangeJob changes a job now (capability "job.write"). To change the job a
// hook is about, returning a Reply does the same.
func ChangeJob(id string, c Change) error {
	return Call("job.change", map[string]any{"id": id, "change": c}, nil)
}

// Request is an HTTP request to a host of the plugin's "hosts" list.
type Request struct {
	URL       string            `json:"url"`
	Method    string            `json:"method,omitempty"`
	Headers   map[string]string `json:"headers,omitempty"`
	Body      string            `json:"body,omitempty"`
	TimeoutMS int               `json:"timeout_ms,omitempty"`
}

// Response is the answer; the body is cut at 1 MiB (Truncated).
type Response struct {
	Status    int               `json:"status"`
	Headers   map[string]string `json:"headers"`
	Body      string            `json:"body"`
	Truncated bool              `json:"truncated"`
}

// Fetch makes an HTTP request (capability "http").
func Fetch(r Request) (Response, error) {
	var out Response
	err := Call("http.fetch", r, &out)
	return out, err
}

// KVGet reads a stored value (capability "kv").
func KVGet(key string) (value string, found bool, err error) {
	var out struct {
		Found bool   `json:"found"`
		Value string `json:"value"`
	}
	err = Call("kv.get", map[string]string{"key": key}, &out)
	return out.Value, out.Found, err
}

// KVSet stores a text value of at most 64 KiB (capability "kv").
func KVSet(key, value string) error {
	return Call("kv.set", map[string]string{"key": key, "value": value}, nil)
}

// KVDelete removes a key (capability "kv").
func KVDelete(key string) error { return Call("kv.delete", map[string]string{"key": key}, nil) }

// KVList lists the keys that start with prefix (capability "kv").
func KVList(prefix string) ([]string, error) {
	var out struct {
		Keys []string `json:"keys"`
	}
	err := Call("kv.list", map[string]string{"prefix": prefix}, &out)
	return out.Keys, err
}
