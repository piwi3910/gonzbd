package main

import (
	"strings"
	"testing"
)

// TestWorkerModeWithoutHandler fails if `gonzbd repair|extract` stops speaking
// the worker protocol (or crashes) on a task it cannot run: an empty task, or
// a kind with no handler linked in yet.
func TestWorkerModeWithoutHandler(t *testing.T) {
	for _, kind := range []string{"repair", "extract"} {
		var out, errb strings.Builder
		in := strings.NewReader(`{"v":1,"type":"task","kind":"` + kind + `","task":{}}` + "\n")
		code := workerCmd(kind, nil, in, &out, &errb)
		if code != 1 || !strings.Contains(out.String(), `"type":"result"`) || !strings.Contains(out.String(), `"ok":false`) {
			t.Errorf("%s: code %d out %q", kind, code, out.String())
		}
	}
	if code := workerCmd("repair", []string{"x"}, strings.NewReader(""), &strings.Builder{}, &strings.Builder{}); code != 2 {
		t.Errorf("arguments should be refused, got %d", code)
	}
}
