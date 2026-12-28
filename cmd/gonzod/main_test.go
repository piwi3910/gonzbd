package main

import (
	"bytes"
	"testing"
)

// TestRunDispatch fails if an unknown command stops being a usage error or
// version stops printing the stamped version.
func TestRunDispatch(t *testing.T) {
	var out, errb bytes.Buffer
	if code := run([]string{"version"}, &out, &errb); code != 0 || out.String() != "dev\n" {
		t.Fatalf("version: code=%d out=%q", code, out.String())
	}
	if code := run([]string{"bogus"}, &out, &errb); code != 2 {
		t.Fatalf("unknown command: code=%d, want 2", code)
	}
	if code := run(nil, &out, &errb); code != 2 {
		t.Fatalf("no command: code=%d, want 2", code)
	}
}
