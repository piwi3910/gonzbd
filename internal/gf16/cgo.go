package gf16

/*
#cgo CFLAGS: -DPARPAR_INVERT_SUPPORT -DNDEBUG -std=gnu99 -O3 -w
#include "shim.h"
#include <stdlib.h>
*/
import "C"

import (
	"runtime"
	"unsafe"
)

// cKernel is one ParPar kernel behind the shim.
type cKernel struct {
	name string
	impl *C.gf16_impl
}

// newCKernel returns the compiled-in kernel called name, or nil if there is
// none or its tables cannot be built. The caller has checked that the CPU
// supports it: calling an unsupported kernel executes illegal instructions.
func newCKernel(name string) *cKernel {
	cn := C.CString(name)
	defer C.free(unsafe.Pointer(cn))
	impl := C.gf16_impl_find(cn)
	if impl == nil || C.gf16_impl_init(impl) == 0 {
		return nil
	}
	return &cKernel{name: name, impl: impl}
}

func (k *cKernel) Name() string { return k.name }

func (k *cKernel) MulAdd(dst, src []byte, coef uint16) {
	checkPair(dst, src)
	if len(dst) == 0 || coef == 0 {
		return
	}
	C.gf16_c_muladd(k.impl, (*C.uint8_t)(unsafe.SliceData(dst)), (*C.uint8_t)(unsafe.SliceData(src)), C.size_t(len(dst)), C.uint16_t(coef))
}

func (k *cKernel) MulAddMulti(dst []byte, srcs [][]byte, coefs []uint16) {
	checkLens(dst, srcs, coefs)
	if len(dst) == 0 {
		return
	}
	n := 0
	for _, c := range coefs {
		if c != 0 {
			n++
		}
	}
	if n == 0 {
		return
	}
	// The pointer and coefficient arrays live in C memory so the Go slices
	// they point at can be pinned for the call (the cgo pointer rules). The
	// pointers are stored as uintptr: a pointer-typed store into C memory
	// would run the write barrier, which reads the old (uninitialised) value
	// as a Go pointer and crashes the GC. The pinned targets cannot move.
	mem := C.calloc(C.size_t(n), 8+2)
	defer C.free(mem)
	ptrs := unsafe.Slice((*uintptr)(mem), n)
	cs := unsafe.Slice((*C.uint16_t)(unsafe.Add(mem, n*8)), n)
	var pin runtime.Pinner
	defer pin.Unpin()
	i := 0
	for j, c := range coefs {
		if c == 0 {
			continue
		}
		p := unsafe.SliceData(srcs[j])
		pin.Pin(p)
		ptrs[i] = uintptr(unsafe.Pointer(p))
		cs[i] = C.uint16_t(c)
		i++
	}
	C.gf16_c_muladd_multi(k.impl, (*C.uint8_t)(unsafe.SliceData(dst)), (**C.uint8_t)(mem), (*C.uint16_t)(unsafe.Pointer(&cs[0])), C.unsigned(n), C.size_t(len(dst)))
}

func (k *cKernel) NewPrepared(n int) *Prepared {
	if n < 0 || n&1 != 0 {
		panic("gf16: prepared length must be even and non-negative")
	}
	padded := int(C.gf16_c_padded(k.impl, C.size_t(n)))
	mem := C.gf16_c_alloc(C.size_t(padded))
	if mem == nil {
		panic("gf16: out of memory")
	}
	p := &Prepared{owner: k, n: n, padded: padded, c: mem}
	cleanup := runtime.AddCleanup(p, func(m unsafe.Pointer) { C.gf16_c_free(m) }, mem)
	p.free = func() {
		cleanup.Stop()
		C.gf16_c_free(mem)
	}
	return p
}

func (k *cKernel) Prepare(p *Prepared, src []byte) {
	p.check(k)
	if len(src) != p.n {
		panic("gf16: Prepare length mismatch")
	}
	if p.n == 0 {
		return
	}
	C.gf16_c_prepare(k.impl, p.c, (*C.uint8_t)(unsafe.SliceData(src)), C.size_t(p.n), C.size_t(p.padded))
}

func (k *cKernel) Finish(dst []byte, p *Prepared) {
	p.check(k)
	if len(dst) != p.n {
		panic("gf16: Finish length mismatch")
	}
	if p.n == 0 {
		return
	}
	C.gf16_c_finish(k.impl, (*C.uint8_t)(unsafe.SliceData(dst)), p.c, C.size_t(p.n))
}

func (k *cKernel) MulAddPrepared(dst, src *Prepared, coef uint16) {
	dst.check(k)
	src.check(k)
	if dst.n != src.n {
		panic("gf16: Prepared buffers differ in length")
	}
	if coef == 0 || dst.n == 0 {
		return
	}
	C.gf16_c_muladd_prepared(k.impl, dst.c, src.c, C.size_t(dst.padded), C.uint16_t(coef))
}

func (k *cKernel) MulAddMultiPrepared(dst *Prepared, srcs []*Prepared, coefs []uint16) {
	if len(srcs) != len(coefs) {
		panic("gf16: sources and coefficients differ in number")
	}
	dst.check(k)
	n := 0
	for i, s := range srcs {
		s.check(k)
		if s.n != dst.n {
			panic("gf16: Prepared buffers differ in length")
		}
		if coefs[i] != 0 {
			n++
		}
	}
	if n == 0 || dst.n == 0 {
		return
	}
	// Prepared buffers are C memory, so the pointer array needs no pinning.
	// Stored as uintptr for the same write-barrier reason as in MulAddMulti.
	mem := C.calloc(C.size_t(n), 8+2)
	defer C.free(mem)
	ptrs := unsafe.Slice((*uintptr)(mem), n)
	cs := unsafe.Slice((*C.uint16_t)(unsafe.Add(mem, n*8)), n)
	i := 0
	for j, c := range coefs {
		if c == 0 {
			continue
		}
		ptrs[i] = uintptr(srcs[j].c)
		cs[i] = C.uint16_t(c)
		i++
	}
	C.gf16_c_muladd_multi_prepared(k.impl, dst.c, (*unsafe.Pointer)(mem), &cs[0], C.unsigned(n), C.size_t(dst.padded))
	runtime.KeepAlive(srcs)
}
