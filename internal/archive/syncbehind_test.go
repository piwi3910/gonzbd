package archive

import (
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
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
