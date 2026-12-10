package directunpack

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/worker"
)

// FuzzExtractWorker feeds malformed RAR bytes (seeded from the fixtures)
// through a real supervised extract worker subprocess. The parent test
// process must survive whatever the child does, including a crash or abort in
// the UnRAR C++ code: the supervisor has to hand back a Result (OK or failed),
// never an error, a panic or a hang, and nothing may appear outside the
// destination.
// Fails if: a crash of the worker takes down or hangs the supervisor, a hang
// in the worker is not bounded by the task context, or the extractor writes
// outside its destination.
func FuzzExtractWorker(f *testing.F) {
	seeds, err := filepath.Glob(filepath.Join(fixtures, "*.rar"))
	if err != nil || len(seeds) == 0 {
		f.Fatalf("no seed fixtures: %v", err)
	}
	for _, s := range seeds {
		b, err := os.ReadFile(s) //nolint:gosec // fixture glob
		if err != nil {
			f.Fatal(err)
		}
		f.Add(b)
	}
	sup := worker.NewSupervisor(worker.Options{
		Exe: os.Args[0], Env: []string{"GONZBD_TEST_AS_GONZBD=1"}, Grace: time.Second,
	})
	f.Fuzz(func(t *testing.T, data []byte) {
		base := t.TempDir()
		arc := filepath.Join(base, "fuzz.rar")
		if err := os.WriteFile(arc, data, 0o600); err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		res, err := sup.Run(ctx, worker.Task{
			Kind:    "extract",
			Payload: extractTask{Archive: arc, Dest: filepath.Join(base, "dest"), Password: "seed"},
		})
		if err != nil {
			t.Fatalf("supervisor returned an error (worker hung or could not run): %v", err)
		}
		if !res.OK && res.Err == "" {
			t.Fatalf("failed result without an explanation: %+v", res)
		}
		ents, err := os.ReadDir(base)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range ents {
			if e.Name() != "fuzz.rar" && e.Name() != "dest" {
				t.Fatalf("extraction created %q outside the destination", e.Name())
			}
		}
	})
}
