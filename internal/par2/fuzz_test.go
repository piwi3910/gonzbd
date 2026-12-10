package par2

import (
	"bytes"
	"os"
	"testing"
)

// FuzzPar2Parse fails if Parse panics, hangs or over-allocates on truncated, mutated or hostile input, or yields a set the verifiers cannot handle.
func FuzzPar2Parse(f *testing.F) {
	c := makeCorpus(f, 42, 3000, 700, 2048)
	for _, o := range []CreateOptions{
		{SliceSize: 1024, RecoveryBlocks: 3, Volumes: 2},
		{SliceSize: 4, RecoveryBlocks: 1},
		{SliceSize: 2048},
	} {
		o.Files, o.OutDir, o.BaseName = c.paths(), f.TempDir(), "seed"
		if err := Create(o, ReferenceGF16); err != nil {
			f.Fatal(err)
		}
		pars, _ := ListPar2Files(o.OutDir)
		for _, p := range pars {
			b, _ := os.ReadFile(p) //nolint:gosec // test
			f.Add(b)
			f.Add(b[:len(b)/2])
			f.Add(append(append([]byte("junk"), b...), b...))
			m := append([]byte(nil), b...)
			m[len(m)-9] ^= 0x40
			f.Add(m)
			if len(b) > 80 {
				h := append([]byte(nil), b...)
				h[12] = 0xff // absurd packet length
				f.Add(h)
			}
		}
	}
	f.Add([]byte("PAR2\x00PKT"))
	f.Add(bytes.Repeat([]byte("PAR2\x00PKT"), 64))
	f.Fuzz(func(t *testing.T, data []byte) {
		set, err := Parse(bytes.NewReader(data))
		if err != nil {
			return
		}
		_ = set.Validate()
		_ = set.BlockCount()
		in := NewInline(set)
		for _, fl := range set.RecoveryFiles() {
			_ = in.Feed(fl.ID, 0, data[:min(len(data), 64)])
			_ = in.Feed(fl.ID, fl.Length-1, []byte{1, 2})
		}
		_ = in.Result()
		_ = set.SlicesForRanges(FileID{}, []ByteRange{{0, 1}})
	})
}
