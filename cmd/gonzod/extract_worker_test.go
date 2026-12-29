package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/stages"
	"github.com/piwi3910/gonzo/internal/worker"
)

// TestMain lets the test binary act as the Gonzo binary when re-executed by
// the worker supervisor (GONZO_TEST_AS_GONZO=1), so worker modes are
// exercised as real subprocesses.
func TestMain(m *testing.M) {
	if os.Getenv("GONZO_TEST_AS_GONZO") == "1" {
		installSlowWorker()
		holdExtractWorker()
		if d, err := time.ParseDuration(os.Getenv("GONZO_TEST_WORKER_DELAY")); err == nil {
			time.Sleep(d)
		}
		os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
	}
	code := m.Run()
	removeMigratedDB()
	os.Exit(code)
}

// sums reads testdata/archives/SHA256SUMS: path -> sha256 hex.
func sums(t *testing.T) map[string]string {
	t.Helper()
	f, err := os.Open("../../testdata/archives/SHA256SUMS")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	out := map[string]string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fs := strings.Fields(sc.Text())
		if len(fs) >= 3 {
			out[strings.Join(fs[2:], " ")] = fs[0]
		}
	}
	return out
}

func runExtract(t *testing.T, archiveName, password string) (worker.Result, stages.ExtractOutcome, string) {
	t.Helper()
	abs, err := filepath.Abs(filepath.Join("../../testdata/archives", archiveName))
	if err != nil {
		t.Fatal(err)
	}
	dest := t.TempDir()
	sup := worker.NewSupervisor(worker.Options{Exe: os.Args[0], Env: []string{"GONZO_TEST_AS_GONZO=1"}})
	res, err := sup.Run(context.Background(), worker.Task{
		Kind:    "extract",
		Payload: stages.ExtractTask{Archive: abs, Dest: dest, Password: password},
	})
	if err != nil {
		t.Fatal(err)
	}
	var out stages.ExtractOutcome
	if len(res.Outcome) > 0 {
		if err := json.Unmarshal(res.Outcome, &out); err != nil {
			t.Fatalf("outcome %q: %v", res.Outcome, err)
		}
	}
	return res, out, dest
}

// TestExtractWorkerOpensRAR5 (GONZBD-49.1): `gonzod extract`, started as a
// supervised re-exec subprocess, extracts the RAR5 fixture byte-identically.
// Fails if: the extract handler is not registered in the binary, the UnRAR
// library is not linked, or extracted data differs from the source files.
func TestExtractWorkerOpensRAR5(t *testing.T) {
	res, out, dest := runExtract(t, "rar5-single.rar", "")
	if !res.OK {
		t.Fatalf("extract failed: %s\nlog:\n%s", res.Err, res.Log)
	}
	want := sums(t)
	if len(out.Files) == 0 {
		t.Fatal("no files extracted")
	}
	for _, f := range out.Files {
		b, err := os.ReadFile(filepath.Join(dest, filepath.FromSlash(f))) //nolint:gosec // reads the test's own extraction output
		if err != nil {
			t.Fatal(err)
		}
		h := sha256.Sum256(b)
		if w, ok := want[f]; !ok || w != hex.EncodeToString(h[:]) {
			t.Fatalf("%s: checksum %x does not match the fixture source", f, h)
		}
	}
}

// TestExtractWorkerReportsWrongPassword: a wrong password fails the task with
// a classified reason and never echoes the password.
// Fails if: failure outcomes stop crossing the worker protocol, or the
// password leaks into the result or log.
func TestExtractWorkerReportsWrongPassword(t *testing.T) {
	const pw = "definitely-not-it-7f3a"
	res, out, _ := runExtract(t, "rar5-enc-data.rar", pw)
	if res.OK {
		t.Fatal("extract with a wrong password succeeded")
	}
	if out.Reason != "wrong_password" {
		t.Fatalf("reason %q, want wrong_password (err %q)", out.Reason, res.Err)
	}
	if bytes.Contains(res.Log, []byte(pw)) || strings.Contains(res.Err, pw) {
		t.Fatal("password leaked into the worker result or log")
	}
}
