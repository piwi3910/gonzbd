package archive

import (
	"archive/zip"
	"bytes"
	"context"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"

	"github.com/piwi3910/gonzbd/test/compare/corpus"
)

// benchArchive writes a zip of two stored random files and one deflated text
// file, the layout of the comparative benchmark's zip-extract corpus, scaled to
// about total bytes.
func benchZip(b *testing.B, total int) string {
	b.Helper()
	rng := rand.New(rand.NewPCG(1, 2)) //nolint:gosec // deterministic benchmark data
	random := func(n int) []byte {
		d := make([]byte, n)
		_, _ = rand.NewChaCha8([32]byte{1}).Read(d)
		return d
	}
	text := func(n int) []byte {
		words := []string{"the", "quick", "brown", "fox", "jumps", "over", "lazy", "dog", "episode", "season", "release", "group"}
		var buf bytes.Buffer
		for buf.Len() < n {
			buf.WriteString(words[rng.IntN(len(words))])
			buf.WriteByte(' ')
			if rng.IntN(12) == 0 {
				buf.WriteByte('\n')
			}
		}
		return buf.Bytes()[:n]
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	add := func(name string, data []byte, method uint16) {
		w, err := zw.CreateHeader(&zip.FileHeader{Name: name, Method: method})
		if err != nil {
			b.Fatal(err)
		}
		if _, err := w.Write(data); err != nil {
			b.Fatal(err)
		}
	}
	add("a.mkv", random(total/2), zip.Store)
	add("b.nfo", text(total/6), zip.Deflate)
	add("c.mkv", random(total-total/2-total/6), zip.Store)
	if err := zw.Close(); err != nil {
		b.Fatal(err)
	}
	p := filepath.Join(b.TempDir(), "bench.zip")
	if err := os.WriteFile(p, buf.Bytes(), 0o600); err != nil {
		b.Fatal(err)
	}
	return p
}

// BenchmarkExtractZIP extracts a 192 MiB zip (stored random files and a deflated
// text file) into a fresh directory per run.
func BenchmarkExtractZIP(b *testing.B) {
	const total = 192 << 20
	p := benchZip(b, total)
	b.SetBytes(total)
	for b.Loop() {
		dest := b.TempDir()
		if _, err := Extract(context.Background(), p, Options{Dest: dest}); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkExtract7z extracts a 192 MiB stored 7z of three files, the layout
// of the comparative benchmark's 7z-extract corpus.
func BenchmarkExtract7z(b *testing.B) {
	const total = 192 << 20
	random := func(n int) []byte {
		d := make([]byte, n)
		_, _ = rand.NewChaCha8([32]byte{2}).Read(d)
		return d
	}
	arc := corpus.BuildSevenZip([]corpus.RARFile{
		{Name: "a.mkv", Data: random(total / 2)},
		{Name: "b.nfo", Data: random(total / 6)},
		{Name: "c.mkv", Data: random(total - total/2 - total/6)},
	})
	p := filepath.Join(b.TempDir(), "bench.7z")
	if err := os.WriteFile(p, arc, 0o600); err != nil {
		b.Fatal(err)
	}
	b.SetBytes(total)
	for b.Loop() {
		if _, err := Extract(context.Background(), p, Options{Dest: b.TempDir()}); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkExtractRAR extracts a 192 MiB stored RAR5 set of three files in
// eight volumes, the layout of the comparative benchmark's rar-extract corpus.
func BenchmarkExtractRAR(b *testing.B) {
	const total = 192 << 20
	random := func(n int, seed byte) []byte {
		d := make([]byte, n)
		_, _ = rand.NewChaCha8([32]byte{seed}).Read(d)
		return d
	}
	vols := corpus.BuildRAR5("bench", []corpus.RARFile{
		{Name: "a.mkv", Data: random(total/2, 3)},
		{Name: "b.nfo", Data: random(total/6, 4)},
		{Name: "c.mkv", Data: random(total-total/2-total/6, 5)},
	}, total/8)
	dir := b.TempDir()
	for name, data := range vols {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil {
			b.Fatal(err)
		}
	}
	b.SetBytes(total)
	for b.Loop() {
		if _, err := Extract(context.Background(), filepath.Join(dir, "bench.part1.rar"), Options{Dest: b.TempDir()}); err != nil {
			b.Fatal(err)
		}
	}
}
