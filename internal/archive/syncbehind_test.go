package archive

import (
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/storage"
)

// TestSyncBehind fails if a finished entry of syncBehindMin bytes or more is
// not fsynced before Extract returns, or if a small one is.
func TestSyncBehind(t *testing.T) {
	var n atomic.Int64
	old := syncBehindFile
	syncBehindFile = func(f *os.File) error { n.Add(1); return f.Sync() }
	defer func() { syncBehindFile = old }()

	s := newSink(t.TempDir(), &Options{})
	for name, size := range map[string]int{"big.bin": syncBehindMin, "small.bin": 1 << 10} {
		p, err := s.begin(name, false, time.Time{})
		if err != nil || p == nil {
			t.Fatalf("begin %s: %v", name, err)
		}
		if _, err := p.Write(make([]byte, size)); err != nil {
			t.Fatal(err)
		}
		if err := p.commit(); err != nil {
			t.Fatal(err)
		}
	}
	if s.behind == nil {
		t.Fatal("no sync was queued for the big entry")
	}
	s.behind.wait()
	if got := n.Load(); got != 1 {
		t.Fatalf("%d background syncs, want 1 (the big entry only)", got)
	}
	if _, err := os.Stat(filepath.Join(s.root, "big.bin")); err != nil {
		t.Fatal(err)
	}
}

// TestSyncBehindReportsWhatItSynced fails if a file the extraction fsynced is
// not reported with a stamp the main process can check (so publishing fsyncs it
// again), if a file that was not fsynced is reported (publishing would skip an
// fsync it needs), or if the path is not relative to the destination.
func TestSyncBehindReportsWhatItSynced(t *testing.T) {
	s := newSink(t.TempDir(), &Options{})
	old := time.Now().Add(-time.Hour)
	for name, size := range map[string]int{"sub/big.bin": syncBehindMin, "small.bin": 1 << 10} {
		p, err := s.begin(name, false, old)
		if err != nil || p == nil {
			t.Fatalf("begin %s: %v", name, err)
		}
		if _, err := p.Write(make([]byte, size)); err != nil {
			t.Fatal(err)
		}
		if err := p.commit(); err != nil {
			t.Fatal(err)
		}
	}
	s.behind.wait()
	if len(s.behind.synced) != 1 || s.behind.synced[0].Path != "sub/big.bin" {
		t.Fatalf("reported %+v, want only sub/big.bin", s.behind.synced)
	}
	d := storage.NewDurableSet()
	if !d.Adopt(filepath.Join(s.root, "sub", "big.bin"), s.behind.synced[0].Stamp) {
		t.Fatalf("the main process cannot adopt the reported stamp %+v", s.behind.synced[0].Stamp)
	}
}
