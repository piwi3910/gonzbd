package corpus

import (
	"bytes"
	"context"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"

	"github.com/piwi3910/gonzbd/internal/archive"
)

// TestBuildRAR5ExtractsIdentical: the stored RAR5 volumes the corpus writes are
// read by gonzbd's own extractor, split files included. The real downloaders
// extract them with unrar; the benchmark's correctness check covers that.
func TestBuildRAR5ExtractsIdentical(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2)) //nolint:gosec // deterministic test data
	mk := func(n int) []byte {
		b := make([]byte, n)
		for i := range b {
			b[i] = byte(rng.Uint32()) //nolint:gosec // truncation is intended
		}
		return b
	}
	files := []RARFile{{"a.bin", mk(100000)}, {"empty.bin", nil}, {"b.bin", mk(30000)}, {"c.bin", mk(70000)}}
	vols := BuildRAR5("set", files, 40000)
	if len(vols) < 5 {
		t.Fatalf("got %d volumes, want a split set of at least 5", len(vols))
	}
	dir := t.TempDir()
	for name, b := range vols {
		if err := os.WriteFile(filepath.Join(dir, name), b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	dest := filepath.Join(dir, "out")
	if _, err := archive.Extract(context.Background(), filepath.Join(dir, "set.part1.rar"), archive.Options{Dest: dest}); err != nil {
		t.Fatalf("extract: %v", err)
	}
	for _, f := range files {
		got, err := os.ReadFile(filepath.Join(dest, f.Name)) //nolint:gosec // test temp dir
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, f.Data) {
			t.Fatalf("%s differs after extraction", f.Name)
		}
	}
}
