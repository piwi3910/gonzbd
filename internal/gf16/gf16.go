// Package gf16 multiplies buffers in PAR2's Galois field, GF(2^16) with the
// polynomial 0x1100B, as fast as the CPU allows.
//
// Buffers are sequences of little-endian 16-bit words. The fast kernels are
// ParPar's (third_party/parpar, see its README), built per instruction set and
// picked at run time by Best. Reference is a pure-Go table implementation that
// every kernel is tested against.
//
// # Two ways to use a kernel
//
// MulAdd and MulAddMulti take ordinary byte slices of any alignment. Fast
// kernels work on a transformed ("prepared") layout, so these methods prepare
// the inputs, accumulate and transform the result back in cache-sized chunks.
// That costs one extra pass over every source on each call.
//
// Repair multiplies each source into many outputs. Every Kernel returned by
// this package also implements PreparedKernel: prepare a source once, keep it
// in a Prepared buffer, and accumulate it into any number of Prepared outputs
// with MulAddPrepared or MulAddMultiPrepared, which run the kernels straight
// on those buffers. Convert an output back with Finish when it is complete.
//
// Kernels are safe for concurrent use. A Prepared buffer is not: do not write
// to one from several goroutines, and do not read one while it is being
// written.
package gf16

import (
	"fmt"
	"sync"
	"unsafe"
)

// Kernel multiplies and accumulates buffers in GF(2^16).
//
// All methods panic if the buffers are not of equal, even length, and
// MulAddMulti panics if len(srcs) != len(coefs). dst must not overlap any
// source; the sources may overlap each other.
type Kernel interface {
	// MulAdd computes dst[i] ^= coef * src[i] over little-endian 16-bit words.
	MulAdd(dst, src []byte, coef uint16)
	// MulAddMulti computes dst ^= sum(coefs[k] * srcs[k]) in one pass over
	// dst. It is the fast path for repair and recovery generation.
	MulAddMulti(dst []byte, srcs [][]byte, coefs []uint16)
	// Name identifies the implementation, for example "avx2-shuffle", "neon-clmul"
	// or "reference".
	Name() string
}

// PreparedKernel is a Kernel that can also work on Prepared buffers. Best,
// Reference and every element of All implement it.
type PreparedKernel interface {
	Kernel
	// NewPrepared returns a zeroed buffer for n bytes of data (n even). It
	// is a valid accumulator: preparing nothing into it is the zero word
	// sequence in any layout.
	NewPrepared(n int) *Prepared
	// Prepare overwrites p with src (len(src) == p.Len()), transformed into
	// the kernel's layout.
	Prepare(p *Prepared, src []byte)
	// Finish writes p's data, transformed back, to dst (len(dst) == p.Len()).
	// p stays valid.
	Finish(dst []byte, p *Prepared)
	// MulAddPrepared computes dst ^= coef * src. Both must come from this
	// kernel and have the same Len.
	MulAddPrepared(dst, src *Prepared, coef uint16)
	// MulAddMultiPrepared computes dst ^= sum(coefs[k] * srcs[k]).
	MulAddMultiPrepared(dst *Prepared, srcs []*Prepared, coefs []uint16)
}

// Prepared is a buffer holding data in one kernel's layout. It is allocated
// aligned, outside the Go heap for the C kernels, and released by Free or,
// failing that, when it becomes unreachable. Use it only with the kernel that
// created it.
type Prepared struct {
	owner  Kernel
	n      int // data bytes
	padded int // allocation, rounded up to the kernel's stride
	c      unsafe.Pointer
	ref    []byte
	free   func()
}

// Len is the number of data bytes the buffer holds.
func (p *Prepared) Len() int { return p.n }

// Clear sets the buffer to zero, ready to accumulate into.
func (p *Prepared) Clear() {
	switch {
	case p.ref != nil:
		clear(p.ref)
	case p.c != nil:
		clear(unsafe.Slice((*byte)(p.c), p.padded)) //nolint:gosec // p.c is a live allocation of p.padded bytes
	default:
		panic("gf16: use of freed Prepared")
	}
}

// Free releases the buffer's memory. It is optional but lets large buffers go
// at a predictable time. The buffer must not be used afterwards.
func (p *Prepared) Free() {
	if p.free != nil {
		p.free()
		p.free = nil
	}
	p.c, p.ref = nil, nil
}

func (p *Prepared) check(k Kernel) {
	if p.owner != k {
		panic("gf16: Prepared buffer used with a different kernel")
	}
	if p.c == nil && p.ref == nil {
		panic("gf16: use of freed Prepared")
	}
}

func checkLens(dst []byte, srcs [][]byte, coefs []uint16) {
	if len(srcs) != len(coefs) {
		panic(fmt.Sprintf("gf16: %d sources but %d coefficients", len(srcs), len(coefs)))
	}
	if len(dst)&1 != 0 {
		panic(fmt.Sprintf("gf16: odd buffer length %d", len(dst)))
	}
	for i, s := range srcs {
		if len(s) != len(dst) {
			panic(fmt.Sprintf("gf16: source %d has length %d, destination %d", i, len(s), len(dst)))
		}
	}
}

func checkPair(dst, src []byte) {
	if len(dst) != len(src) || len(dst)&1 != 0 {
		panic(fmt.Sprintf("gf16: buffer lengths %d and %d must be equal and even", len(dst), len(src)))
	}
}

var (
	once    sync.Once
	kernels []PreparedKernel // fastest first; Reference last
)

func load() {
	once.Do(func() {
		kernels = append(detect(), reference{})
	})
}

// Best returns the fastest kernel the running CPU supports, falling back to
// Reference. The choice is fixed by the CPU's features, not by timing.
func Best() Kernel {
	load()
	return kernels[0]
}

// Reference returns the pure-Go, table-based kernel. It is obviously correct
// and slow: use it for tests and as the fallback.
func Reference() Kernel { return reference{} }

// All returns every kernel compiled in and supported by this CPU, fastest
// first, ending with Reference. Tests and benchmarks use it.
func All() []Kernel {
	load()
	out := make([]Kernel, len(kernels))
	for i, k := range kernels {
		out[i] = k
	}
	return out
}
