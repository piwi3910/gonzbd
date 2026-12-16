package archive

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func benchCopy(b *testing.B, pipelined bool) {
	b.Helper()
	const size = 256 << 20
	src := filepath.Join(b.TempDir(), "src")
	data := make([]byte, size)
	for i := range data {
		data[i] = byte(i * 7)
	}
	if err := os.WriteFile(src, data, 0o600); err != nil {
		b.Fatal(err)
	}
	b.SetBytes(size)
	for b.Loop() {
		f, err := os.Open(src) //nolint:gosec // benchmark temp file
		if err != nil {
			b.Fatal(err)
		}
		out, err := os.Create(filepath.Join(b.TempDir(), "out"))
		if err != nil {
			b.Fatal(err)
		}
		w := func(p []byte) error { _, err := out.Write(p); return err }
		if pipelined {
			if rerr, werr := copyPipelined(context.Background(), f, size, w); rerr != nil || werr != nil {
				b.Fatal(rerr, werr)
			}
		} else if rerr, werr := copySerial(context.Background(), f, w); rerr != nil || werr != nil {
			b.Fatal(rerr, werr)
		}
		_ = out.Close()
		_ = f.Close()
	}
}

func BenchmarkCopySerial(b *testing.B)    { benchCopy(b, false) }
func BenchmarkCopyPipelined(b *testing.B) { benchCopy(b, true) }
