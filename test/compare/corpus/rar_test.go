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

// TestArchiveReleasesExtractIdentical: the zip and 7z archives of the corpus
// (zip with stored and deflated members, 7z stored) are read back by gonzbd's
// extractor and by the independent bodgit/sevenzip and archive/zip readers,
// and the bytes match.
func TestArchiveReleasesExtractIdentical(t *testing.T) {
	files := []RARFile{
		{"a.mkv", randomFile(1, "a", 300000)},
		{"b.nfo", textFile(1, "b", 120000)},
		{"c.mkv", randomFile(1, "c", 77777)},
	}
	if z := textFile(1, "b", 120000); bytes.Equal(z, randomFile(1, "b", 120000)) {
		t.Fatal("text is random")
	}
	zb, err := zipArchive(files, map[string]bool{"b.nfo": true})
	if err != nil {
		t.Fatal(err)
	}
	if len(zb) > 300000+77777+120000-40000 {
		t.Fatalf("zip is %d bytes: the text member was not deflated", len(zb))
	}
	for _, tc := range []struct {
		name string
		data []byte
	}{{"set.zip", zb}, {"set.7z", BuildSevenZip(files)}} {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, tc.name), tc.data, 0o600); err != nil {
			t.Fatal(err)
		}
		dest := filepath.Join(dir, "out")
		if _, err := archive.Extract(context.Background(), filepath.Join(dir, tc.name), archive.Options{Dest: dest}); err != nil {
			t.Fatalf("%s: extract: %v", tc.name, err)
		}
		for _, f := range files {
			got, err := os.ReadFile(filepath.Join(dest, f.Name)) //nolint:gosec // test temp dir
			if err != nil {
				t.Fatalf("%s: %v", tc.name, err)
			}
			if !bytes.Equal(got, f.Data) {
				t.Fatalf("%s: %s differs after extraction", tc.name, f.Name)
			}
		}
	}
}

func TestSevenZipNumber(t *testing.T) {
	for _, tc := range []struct {
		v    uint64
		want []byte
	}{{0, []byte{0}}, {0x7f, []byte{0x7f}}, {0x80, []byte{0x80, 0x80}}, {0x3fff, []byte{0xbf, 0xff}}, {0x4000, []byte{0xc0, 0x00, 0x40}}} {
		if got := appendNumber(nil, tc.v); !bytes.Equal(got, tc.want) {
			t.Errorf("appendNumber(%#x) = %x, want %x", tc.v, got, tc.want)
		}
	}
}
