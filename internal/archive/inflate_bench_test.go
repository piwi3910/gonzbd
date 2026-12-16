package archive

import (
	"bytes"
	stdflate "compress/flate"
	"io"
	"math/rand/v2"
	"testing"

	kflate "github.com/klauspost/compress/flate"
)

func benchInflate(b *testing.B, newReader func(io.Reader) io.ReadCloser) {
	b.Helper()
	rng := rand.New(rand.NewPCG(1, 2)) //nolint:gosec // deterministic benchmark data
	words := []string{"the", "quick", "brown", "fox", "jumps", "over", "lazy", "dog", "episode", "season", "release", "group"}
	var raw bytes.Buffer
	for raw.Len() < 32<<20 {
		raw.WriteString(words[rng.IntN(len(words))])
		raw.WriteByte(' ')
	}
	var comp bytes.Buffer
	w, _ := stdflate.NewWriter(&comp, 6)
	_, _ = w.Write(raw.Bytes())
	_ = w.Close()
	b.SetBytes(int64(raw.Len()))
	buf := make([]byte, 1<<20)
	for b.Loop() {
		r := newReader(bytes.NewReader(comp.Bytes()))
		for {
			_, err := r.Read(buf)
			if err != nil {
				break
			}
		}
	}
}

func BenchmarkInflateStd(b *testing.B) {
	benchInflate(b, func(r io.Reader) io.ReadCloser { return stdflate.NewReader(r) })
}

func BenchmarkInflateKlauspost(b *testing.B) {
	benchInflate(b, func(r io.Reader) io.ReadCloser { return kflate.NewReader(r) })
}
