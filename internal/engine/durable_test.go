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

// freshFile is a download file the engine wrote a moment ago, as at the final
// flush of a short job: its modification time is inside the 100 ms margin.
func freshFile(t *testing.T, name string) *fileState {
	t.Helper()
	f, err := os.Create(filepath.Join(t.TempDir(), name)) //nolint:gosec // test
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = f.Close() })
	if _, err := f.Write([]byte("downloaded")); err != nil {
		t.Fatal(err)
	}
	return &fileState{name: name, f: f}
}

// TestFinalFsyncTrustsFilesTheEngineWroteQuietly: a file the engine wrote and
// has no write in flight on is remembered even though it was written inside
// the margin, so publish does not fsync it again. Fails if the margin applies
// to it (the re-fsync at publish costs seconds on a busy pool).
func TestFinalFsyncTrustsFilesTheEngineWroteQuietly(t *testing.T) {
	dur := storage.NewDurableSet()
	fs := freshFile(t, "fresh.bin")
	fs.writes.Add(3)
	fs.wdone.Add(3)
	if err := fs.sync(nil, dur); err != nil {
		t.Fatal(err)
	}
	if dur.Len() != 1 {
		t.Fatalf("a quiet engine file written inside the margin was not remembered (%d)", dur.Len())
	}
}

// TestFinalFsyncRefusesAFileWrittenAfterItStarted: the engine's proof is that no
// write began after the fsync started. Fails if a file is vouched for although
// a write began during its fsync, even one that leaves size and modification
// time as the stamp had them.
func TestFinalFsyncRefusesAFileWrittenAfterItStarted(t *testing.T) {
	dur := storage.NewDurableSet()
	fs := freshFile(t, "late.bin")
	p := filepath.Join(filepath.Dir(fs.f.Name()), "late.bin")
	st, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	err = fs.sync(func(f *os.File) error {
		fs.writes.Add(1) // a writer starts on the file while it is fsynced
		_, werr := f.WriteAt([]byte("DOWNLOADED"), 0)
		if werr != nil {
			return werr
		}
		if cerr := os.Chtimes(p, st.ModTime(), st.ModTime()); cerr != nil { // same size, same stamp
			return cerr
		}
		fs.wdone.Add(1)
		return f.Sync()
	}, dur)
	if err != nil {
		t.Fatal(err)
	}
	if dur.Len() != 0 {
		t.Fatal("a file written after its fsync started was remembered")
	}
}

// TestFinalFsyncKeepsTheMarginForAWriteInFlight: a write that began before the
// observation and has not returned leaves the margin in force, so a fresh file
// is not remembered. Fails if an in-flight write does not keep the margin.
func TestFinalFsyncKeepsTheMarginForAWriteInFlight(t *testing.T) {
	dur := storage.NewDurableSet()
	fs := freshFile(t, "inflight.bin")
	fs.writes.Add(1) // started, not returned
	if err := fs.sync(nil, dur); err != nil {
		t.Fatal(err)
	}
	if dur.Len() != 0 {
		t.Fatal("a file with a write in flight was remembered inside the margin")
	}
}
