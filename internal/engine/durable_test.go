package engine

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/storage"
)

// TestCheckpointFsyncRecordsDurableFiles: the fsync of a download file at a
// checkpoint is remembered for publish only if no write began during it. Fails
// if a file that was written while it was being fsynced is vouched for, or if a
// quiet one is not (then publish fsyncs every file a second time).
func TestCheckpointFsyncRecordsDurableFiles(t *testing.T) {
	dir := t.TempDir()
	mk := func(name string) (*fileState, string) {
		p := filepath.Join(dir, name)
		f, err := os.Create(p) //nolint:gosec // test
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = f.Close() })
		if _, err := f.Write([]byte("downloaded")); err != nil {
			t.Fatal(err)
		}
		old := time.Now().Add(-time.Minute)
		if err := os.Chtimes(p, old, old); err != nil {
			t.Fatal(err)
		}
		return &fileState{name: name, f: f}, p
	}
	dur := storage.NewDurableSet()

	quiet, _ := mk("quiet.bin")
	if err := quiet.sync(nil, dur); err != nil {
		t.Fatal(err)
	}
	if dur.Len() != 1 {
		t.Fatalf("a quiet file's fsync was not remembered (%d)", dur.Len())
	}

	busy, _ := mk("busy.bin")
	err := busy.sync(func(f *os.File) error {
		busy.writes.Add(1) // a writer starts on the file while it is fsynced
		return f.Sync()
	}, dur)
	if err != nil {
		t.Fatal(err)
	}
	if dur.Len() != 1 {
		t.Fatalf("a file written during its fsync was remembered (%d)", dur.Len())
	}
}
