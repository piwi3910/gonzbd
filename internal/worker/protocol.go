// Package worker runs gonzbd's post-processing workers (PAR2 repair, archive
// extraction) and external tools as supervised subprocesses (GONZBD-ADR-3).
//
// The package has two halves. The supervisor (Supervisor) lives in the main
// process: it starts workers in their own process group, enforces
// per-kind concurrency, nice/ionice and free-space admission, captures a
// capped log and kills the whole group on cancel. The worker side (Serve and
// Register) runs inside the re-exec'd `gonzbd repair|extract` process.
//
// Workers never touch the database: this package must not import the store or
// database/sql (TestWorkersNeverOpenDatabase enforces it). Results flow back
// through the protocol below and the supervisor only.
//
// # Protocol, version 1
//
// Newline-delimited JSON, one object per line, every object carries "v" and
// "type".
//
// Parent to child, on the child's stdin, exactly one line, then EOF:
//
//	{"v":1,"type":"task","kind":"repair","task":{...kind specific...}}
//
// Child to parent, on stdout, any number of progress and log lines and exactly
// one final result line:
//
//	{"v":1,"type":"progress","done":10,"total":100,"msg":"block 10/100"}
//	{"v":1,"type":"log","line":"found 3 damaged files"}
//	{"v":1,"type":"result","ok":true,"outcome":{...},"error":""}
//
// # Volume requests (additive to version 1)
//
// A task started with Task.OnNeed keeps the child's stdin open after the task
// line. The child may then ask for a file that does not exist yet (direct
// unpack: the next RAR volume), one request at a time:
//
//	child to parent: {"v":1,"type":"need","name":"/jobs/x/x.part02.rar"}
//	parent to child: {"v":1,"type":"provide","path":"/jobs/x/x.part02.rar"}
//	             or: {"v":1,"type":"provide","error":"volume will not arrive"}
//
// The parent answers from Task.OnNeed, which may block until the file is
// complete. When the child's stdin reaches EOF or the child ends, a pending
// request fails. Workers started without OnNeed see EOF after the task line,
// exactly as before, so version 1 peers without this extension keep working.
//
// stderr is not part of the protocol; it is captured raw into the task log.
// A stdout line that is not JSON is also kept in the log. A line with another
// "v" is a protocol error: the child answers a task with a foreign version by
// emitting a failed result and exiting 2; the parent fails the task when it
// reads a foreign version. The child's exit status is 0 when the handler
// succeeded, 1 when it failed and 2 for protocol errors.
package worker

import (
	"encoding/json"
	"fmt"
)

// ProtocolVersion is the version of the supervisor/worker protocol.
const ProtocolVersion = 1

// Message types.
const (
	TypeTask     = "task"
	TypeProgress = "progress"
	TypeLog      = "log"
	TypeResult   = "result"
	TypeNeed     = "need"
	TypeProvide  = "provide"
)

// Exit codes of a worker process.
const (
	ExitOK       = 0
	ExitFailed   = 1
	ExitProtocol = 2
)

// maxLine bounds one protocol line in either direction.
const maxLine = 16 << 20

// Message is the union of all protocol messages; Type says which fields apply.
type Message struct {
	V    int    `json:"v"`
	Type string `json:"type"`

	// task
	Kind string          `json:"kind,omitempty"`
	Task json.RawMessage `json:"task,omitempty"`

	// progress
	Done  int64  `json:"done,omitempty"`
	Total int64  `json:"total,omitempty"`
	Msg   string `json:"msg,omitempty"`

	// log
	Line string `json:"line,omitempty"`

	// need (child to parent) names the wanted file; provide (parent to
	// child) answers with Path or, on failure, Error.
	Name string `json:"name,omitempty"`
	Path string `json:"path,omitempty"`

	// result
	OK      *bool           `json:"ok,omitempty"`
	Outcome json.RawMessage `json:"outcome,omitempty"`
	Error   string          `json:"error,omitempty"`
}

// VersionError reports a message whose protocol version is not supported.
type VersionError struct{ Got int }

func (e *VersionError) Error() string {
	return fmt.Sprintf("unsupported worker protocol version %d (this build speaks version %d)", e.Got, ProtocolVersion)
}

// Decode parses one protocol line. It returns *VersionError when the line is
// JSON of another protocol version.
func Decode(line []byte) (Message, error) {
	var m Message
	if err := json.Unmarshal(line, &m); err != nil {
		return Message{}, fmt.Errorf("worker: bad protocol line: %w", err)
	}
	if m.V != ProtocolVersion {
		return Message{}, &VersionError{Got: m.V}
	}
	if m.Type == "" {
		return Message{}, fmt.Errorf("worker: protocol line without type")
	}
	return m, nil
}

// Encode renders m as one line including the trailing newline.
func Encode(m Message) ([]byte, error) {
	m.V = ProtocolVersion
	b, err := json.Marshal(m)
	if err != nil {
		return nil, fmt.Errorf("worker: encode: %w", err)
	}
	return append(b, '\n'), nil
}

func boolp(b bool) *bool { return &b }
