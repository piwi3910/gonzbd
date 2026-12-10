package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

// TestParseSize fails if size flags stop accepting binary and decimal units
// or start accepting garbage.
func TestParseSize(t *testing.T) {
	for in, want := range map[string]int64{
		"1GiB": 1 << 30, "512MiB": 512 << 20, "64K": 64 << 10, "100MB": 100e6, "1234": 1234, "0.5GiB": 1 << 29,
	} {
		if got, err := parseSize(in); err != nil || got != want {
			t.Errorf("parseSize(%q) = %d, %v; want %d", in, got, err, want)
		}
	}
	for _, in := range []string{"", "abc", "-1MiB", "MiB"} {
		if _, err := parseSize(in); err == nil {
			t.Errorf("parseSize(%q) succeeded", in)
		}
	}
}

// TestBenchCommand fails if `gonzbd bench` stops running the engine end to
// end, or stops printing the Go benchmark line procoder and benchstat read.
func TestBenchCommand(t *testing.T) {
	var out, errb bytes.Buffer
	args := []string{"bench", "-inproc", "-size", "2MiB", "-files", "2", "-conns", "2", "-articlesize", "65536"}
	if code := run(args, &out, &errb); code != 0 {
		t.Fatalf("exit %d: %s", code, errb.String())
	}
	o := out.String()
	for _, want := range []string{"decoded", "network", "peak RSS", "not a provider or a network", "BenchmarkHealthyDownload/size=2MiB/files=2/"} {
		if !strings.Contains(o, want) {
			t.Errorf("output lacks %q:\n%s", want, o)
		}
	}

	out.Reset()
	if code := run(append(args, "-json"), &out, &errb); code != 0 {
		t.Fatalf("json exit %d: %s", code, errb.String())
	}
	var res map[string]any
	if err := json.Unmarshal(out.Bytes(), &res); err != nil || res["Final"] != "completed" {
		t.Fatalf("json output: %v %v", err, res["Final"])
	}
}

// TestBenchUsageErrors fails if bad flags or not-yet-runnable scenarios stop
// being reported as errors.
func TestBenchUsageErrors(t *testing.T) {
	for _, args := range [][]string{
		{"bench", "-size", "lots"},
		{"bench", "-nosuchflag"},
		{"bench", "-scenario", "obfuscated-rar", "-inproc"},
	} {
		var out, errb bytes.Buffer
		if code := run(args, &out, &errb); code == 0 {
			t.Errorf("%v succeeded", args)
		}
	}
}

// TestBenchPar2Repair fails if the par2-repair scenario stops reporting the
// repair phase (time, CPU, memory) next to the download through the CLI.
func TestBenchPar2Repair(t *testing.T) {
	var out, errb bytes.Buffer
	args := []string{"bench", "-scenario", "par2-repair", "-size", "4MiB", "-files", "2", "-conns", "2",
		"-articlesize", "65536", "-slicesize", "32768", "-missing", "0.1", "-inproc"}
	if code := run(args, &out, &errb); code != 0 {
		t.Fatalf("exit %d: %s", code, errb.String())
	}
	for _, want := range []string{"repair kernel", "repair total", "not the engine", "BenchmarkPar2Repair/size=4MiB/missing=10%/"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output lacks %q:\n%s", want, out.String())
		}
	}
}
