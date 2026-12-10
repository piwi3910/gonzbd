package gf16

import (
	"fmt"
	"testing"
)

var benchSizes = []int{64 << 10, 1 << 20}

func benchBuffers(n, srcs int) ([]byte, [][]byte, []uint16) {
	rng := newRNG(1, 1)
	dst := unaligned(rng, n, 0)
	ss := make([][]byte, srcs)
	cs := make([]uint16, srcs)
	for i := range ss {
		ss[i] = unaligned(rng, n, 0)
		cs[i] = rng.u16() | 2 // never 0 or 1
	}
	return dst, ss, cs
}

// BenchmarkMulAdd reports throughput in source bytes multiplied per second,
// for every kernel including the reference.
func BenchmarkMulAdd(b *testing.B) {
	for _, k := range All() {
		for _, n := range benchSizes {
			b.Run(fmt.Sprintf("%s/%dKiB", k.Name(), n>>10), func(b *testing.B) {
				dst, srcs, cs := benchBuffers(n, 1)
				b.SetBytes(int64(n))
				for b.Loop() {
					k.MulAdd(dst, srcs[0], cs[0])
				}
			})
		}
	}
}

// BenchmarkMulAddMulti reports throughput in source bytes per second: one
// iteration multiplies every source into dst.
func BenchmarkMulAddMulti(b *testing.B) {
	for _, k := range All() {
		for _, n := range benchSizes {
			for _, ns := range []int{1, 16, 64} {
				b.Run(fmt.Sprintf("%s/%dKiB/%dsrc", k.Name(), n>>10, ns), func(b *testing.B) {
					dst, srcs, cs := benchBuffers(n, ns)
					b.SetBytes(int64(n * ns))
					for b.Loop() {
						k.MulAddMulti(dst, srcs, cs)
					}
				})
			}
		}
	}
}

// BenchmarkMulAddMultiPrepared is the repair path: sources are prepared once
// and the kernels run straight on them.
func BenchmarkMulAddMultiPrepared(b *testing.B) {
	for _, k := range All() {
		pk := k.(PreparedKernel)
		for _, n := range benchSizes {
			for _, ns := range []int{1, 16, 64} {
				b.Run(fmt.Sprintf("%s/%dKiB/%dsrc", k.Name(), n>>10, ns), func(b *testing.B) {
					dst, srcs, cs := benchBuffers(n, ns)
					out := pk.NewPrepared(n)
					pk.Prepare(out, dst)
					ps := make([]*Prepared, ns)
					for i := range ps {
						ps[i] = pk.NewPrepared(n)
						pk.Prepare(ps[i], srcs[i])
					}
					b.SetBytes(int64(n * ns))
					for b.Loop() {
						pk.MulAddMultiPrepared(out, ps, cs)
					}
				})
			}
		}
	}
}
