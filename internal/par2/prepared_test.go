package par2

import (
	"bytes"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/piwi3910/gonzbd/internal/gf16"
)

// plainKernel hides the prepared API of a kernel, so Repair takes the path that
// calls MulAddMulti on plain buffers; it counts the source buffers the kernel
// has to transform into its layout (once per source and call).
type plainKernel struct {
	k          gf16.Kernel
	transforms *atomic.Int64
}

func (p plainKernel) MulAdd(dst, src []byte, coef uint16) {
	p.transforms.Add(2) // src, and dst in and out
	p.k.MulAdd(dst, src, coef)
}

func (p plainKernel) MulAddMulti(dst []byte, srcs [][]byte, coefs []uint16) {
	p.transforms.Add(int64(len(srcs)) + 2)
	p.k.MulAddMulti(dst, srcs, coefs)
}

// preparedKernel counts the same transforms on the prepared path.
type preparedKernel struct {
	gf16.PreparedKernel
	transforms *atomic.Int64
}

func (p preparedKernel) Prepare(b *gf16.Prepared, src []byte) {
	p.transforms.Add(1)
	p.PreparedKernel.Prepare(b, src)
}

func (p preparedKernel) Finish(dst []byte, b *gf16.Prepared) {
	p.transforms.Add(1)
	p.PreparedKernel.Finish(dst, b)
}

// TestPreparedRepairMatchesPlain repairs the same damaged set through the
// prepared-buffer path and through plain MulAddMulti: the repaired files must
// be byte-identical (and equal the originals), and the prepared path must
// transform fewer buffers into the kernel's layout.
func TestPreparedRepairMatchesPlain(t *testing.T) {
	const ss = 64 << 10
	base := makeCorpus(t, 11, 9*ss+1, 8*ss, 6*ss+4096, 5*ss)
	pars := base.create(t, CreateOptions{SliceSize: ss, RecoveryBlocks: 24, Volumes: 3})
	must(t, os.Remove(filepath.Join(base.dir, "fileB.bin")))
	mutate(t, filepath.Join(base.dir, "fileA.bin"), func(b []byte) []byte { return b[:3*ss] })
	mutate(t, filepath.Join(base.dir, "fileD.bin"), flip(2*ss+9))
	mutate(t, filepath.Join(base.dir, "fileC.bin"), flip(6*ss+5))

	best := gf16.Best()
	pk, ok := best.(gf16.PreparedKernel)
	if !ok {
		t.Fatalf("kernel %s has no prepared API", best.Name())
	}
	for _, limit := range []int64{0, 30 * ss} {
		for _, threads := range []int{1, 3} {
			var plainN, prepN atomic.Int64
			run := func(gf GF16) map[string][]byte {
				c := cloneCorpus(t, base)
				set, err := ParseFiles(clonePars(pars, c.dir)...)
				must(t, err)
				rep, err := Verify(set, c.dir)
				must(t, err)
				must(t, Repair(set, c.dir, rep, gf, RepairOptions{Threads: threads, MemoryLimit: limit}))
				assertRestored(t, c)
				out := map[string][]byte{}
				for n := range c.data {
					out[n], err = os.ReadFile(filepath.Join(c.dir, n)) //nolint:gosec // test
					must(t, err)
				}
				return out
			}
			want := run(plainKernel{k: best, transforms: &plainN})
			got := run(preparedKernel{PreparedKernel: pk, transforms: &prepN})
			for n, b := range want {
				if !bytes.Equal(b, got[n]) {
					t.Fatalf("limit=%d threads=%d: %s differs between the plain and the prepared path", limit, threads, n)
				}
			}
			if prepN.Load() == 0 {
				t.Fatalf("limit=%d threads=%d: the prepared path was not taken", limit, threads)
			}
			if prepN.Load() >= plainN.Load() {
				t.Fatalf("limit=%d threads=%d: prepared path transforms %d buffers, plain %d", limit, threads, prepN.Load(), plainN.Load())
			}
			t.Logf("limit=%d threads=%d: buffer transforms plain %d, prepared %d", limit, threads, plainN.Load(), prepN.Load())
		}
	}
}
