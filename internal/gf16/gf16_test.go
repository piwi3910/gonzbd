package gf16

import (
	"bytes"
	"fmt"
	"runtime"
	"runtime/debug"
	"testing"
)

// slowMul is an independent shift-and-xor multiply with polynomial reduction,
// sharing nothing with the log/exp tables.
func slowMul(a, b uint16) uint16 {
	var p uint32
	x, y := uint32(a), uint32(b)
	for y != 0 {
		if y&1 != 0 {
			p ^= x
		}
		y >>= 1
		x <<= 1
		if x&0x10000 != 0 {
			x ^= poly
		}
	}
	return uint16(p)
}

// Fails if the field polynomial, the generator, or the log/exp tables change.
func TestReferenceField(t *testing.T) {
	// 2 generates the whole multiplicative group: 2^k first returns to 1 at
	// k = 65535, and no power repeats before that.
	seen := make([]bool, 65536)
	x := uint16(1)
	for k := range 65535 {
		if seen[x] {
			t.Fatalf("2^%d = %#x already seen: the order of 2 is below 65535", k, x)
		}
		seen[x] = true
		if got := Exp(k); got != x {
			t.Fatalf("Exp(%d) = %#x, want %#x", k, got, x)
		}
		x = slowMul(x, 2)
	}
	if x != 1 {
		t.Fatalf("2^65535 = %#x, want 1", x)
	}
	if Exp(65535) != 1 || Exp(65536) != 2 {
		t.Fatal("Exp does not wrap at the group order")
	}

	// Known values: x^16 reduces to x^12+x^3+x+1 = 0x100B (the PAR2 polynomial
	// 0x1100B minus x^16), so 2^15 * 2 = 0x100B and the powers continue by shifting.
	for k, want := range map[int]uint16{0: 1, 1: 2, 2: 4, 8: 0x100, 15: 0x8000, 16: 0x100B, 17: 0x2016, 18: 0x402C, 19: 0x8058} {
		if got := Exp(k); got != want {
			t.Errorf("2^%d = %#x, want %#x", k, got, want)
		}
	}

	// Every non-zero element has the inverse Inv gives, and Mul matches the
	// independent multiply for all of them.
	for a := 1; a < 65536; a++ {
		inv := Inv(uint16(a))
		if slowMul(uint16(a), inv) != 1 || Mul(uint16(a), inv) != 1 {
			t.Fatalf("Inv(%#x) = %#x is not an inverse", a, inv)
		}
	}
	rng := newRNG(1, 2)
	for range 200000 {
		a, b := rng.u16(), rng.u16()
		if got, want := Mul(a, b), slowMul(a, b); got != want {
			t.Fatalf("Mul(%#x, %#x) = %#x, want %#x", a, b, got, want)
		}
	}
	if Mul(0, 7) != 0 || Mul(7, 0) != 0 || Mul(1, 0xBEEF) != 0xBEEF {
		t.Fatal("Mul by 0 or 1 is wrong")
	}
}

// Fails if the Reference kernel's per-word arithmetic or byte order is wrong.
func TestReferenceMulAdd(t *testing.T) {
	src := []byte{0x34, 0x12, 0x00, 0x80, 0xFF, 0xFF}
	dst := []byte{0x01, 0x00, 0x02, 0x00, 0x00, 0x00}
	Reference().MulAdd(dst, src, 0x0003)
	var want [3]uint16
	for i, d := range [3]uint16{1, 2, 0} {
		s := uint16(src[2*i]) | uint16(src[2*i+1])<<8
		want[i] = d ^ slowMul(s, 3)
	}
	for i, w := range want {
		if got := uint16(dst[2*i]) | uint16(dst[2*i+1])<<8; got != w {
			t.Errorf("word %d = %#x, want %#x", i, got, w)
		}
	}
}

// testSizes are byte lengths covering every stride boundary (up to 128), odd
// chunk counts, the internal chunk edge, and more than a megabyte.
func testSizes() []int {
	sizes := []int{2, 4, 6, 30, 32, 34, 62, 64, 66, 126, 128, 130, 254, 256, 258, 1000, 4096, 8190, 8192, 8194, 16384 + 2, 24578, 65536, 100002}
	return append(sizes, 1<<20, 1<<20+2, 1<<20+130, 3*8192+66)
}

// unaligned returns an n-byte slice whose address is off bytes past a
// 128-byte boundary, filled from rng.
func unaligned(rng *rng, n, off int) []byte {
	b := make([]byte, n+256)
	base := 0
	for (addr(b[base:]) & 127) != 0 {
		base++
	}
	s := b[base+off : base+off+n : base+off+n]
	for i := range s {
		s[i] = rng.u8()
	}
	return s
}

func coefList(rng *rng, n int) []uint16 {
	cs := make([]uint16, n)
	for i := range cs {
		switch rng.IntN(8) {
		case 0:
			cs[i] = 0
		case 1:
			cs[i] = 1
		default:
			cs[i] = rng.u16()
		}
	}
	return cs
}

// Fails if any compiled kernel computes a different product from Reference
// for any size, alignment, coefficient (including 0 and 1) or source count.
func TestKernelsMatchReference(t *testing.T) {
	ref := Reference()
	rng := newRNG(7, 11)
	for _, k := range All() {
		t.Run(k.Name(), func(t *testing.T) {
			for _, n := range testSizes() {
				maxSrc := 64
				switch {
				case n > 100000:
					maxSrc = 5 // keeps the reference affordable on megabyte buffers
				case n > 70000:
					maxSrc = 16
				}
				off := rng.IntN(15) // any byte offset: Go slices are not aligned
				for _, ns := range []int{1, 2, 3, 4, 5, 7, 16, 33, 64} {
					if ns > maxSrc {
						continue
					}
					srcs := make([][]byte, ns)
					for i := range srcs {
						srcs[i] = unaligned(rng, n, (off+i)%13)
					}
					coefs := coefList(rng, ns)
					d0 := unaligned(rng, n, off)
					got := bytes.Clone(d0)
					want := bytes.Clone(d0)

					k.MulAddMulti(got, srcs, coefs)
					ref.MulAddMulti(want, srcs, coefs)
					if !bytes.Equal(got, want) {
						t.Fatalf("MulAddMulti n=%d sources=%d off=%d differs at byte %d", n, ns, off, firstDiff(got, want))
					}
					if ns == 1 {
						got, want = bytes.Clone(d0), bytes.Clone(d0)
						k.MulAdd(got, srcs[0], coefs[0])
						ref.MulAdd(want, srcs[0], coefs[0])
						if !bytes.Equal(got, want) {
							t.Fatalf("MulAdd n=%d coef=%#x off=%d differs at byte %d", n, coefs[0], off, firstDiff(got, want))
						}
					}
				}
			}
		})
	}
}

func firstDiff(a, b []byte) int {
	for i := range a {
		if a[i] != b[i] {
			return i
		}
	}
	return -1
}

// Fails if a kernel reads or writes outside its buffers: the guard bytes
// around dst and every source must be untouched after a call.
func TestKernelsStayInBounds(t *testing.T) {
	rng := newRNG(3, 5)
	for _, k := range All() {
		t.Run(k.Name(), func(t *testing.T) {
			for _, n := range []int{2, 30, 34, 66, 130, 8194, 16386} {
				const guard = 64
				buf := func() []byte {
					b := make([]byte, n+2*guard)
					for i := range b {
						b[i] = 0xA5
					}
					return b
				}
				dstBuf, s1, s2 := buf(), buf(), buf()
				dst, a, b := dstBuf[guard:guard+n], s1[guard:guard+n], s2[guard:guard+n]
				for i := range n {
					dst[i], a[i], b[i] = rng.u8(), rng.u8(), rng.u8()
				}
				k.MulAddMulti(dst, [][]byte{a, b}, []uint16{0x1234, 0xBEEF})
				k.MulAdd(dst, a, 0x0102)
				for name, buf := range map[string][]byte{"dst": dstBuf, "src1": s1, "src2": s2} {
					for i := 0; i < guard; i++ {
						if buf[i] != 0xA5 || buf[guard+n+i] != 0xA5 {
							t.Fatalf("n=%d: %s guard byte %d modified", n, name, i)
						}
					}
				}
			}
		})
	}
}

// Fails if the Prepared API (prepare once, accumulate many times, finish)
// disagrees with the plain API, or if Finish destroys the prepared data.
func TestPreparedMatchesReference(t *testing.T) {
	ref := Reference()
	rng := newRNG(13, 17)
	for _, k := range All() {
		pk := k.(PreparedKernel)
		t.Run(k.Name(), func(t *testing.T) {
			for _, n := range []int{2, 34, 64, 130, 8194, 100002} {
				const nsrc, nout = 7, 3
				srcs := make([][]byte, nsrc)
				ps := make([]*Prepared, nsrc)
				for i := range srcs {
					srcs[i] = unaligned(rng, n, i)
					ps[i] = pk.NewPrepared(n)
					pk.Prepare(ps[i], srcs[i])
				}
				for o := range nout {
					init := unaligned(rng, n, o)
					want := bytes.Clone(init)
					out := pk.NewPrepared(n)
					pk.Prepare(out, init)
					coefs := coefList(rng, nsrc)
					if o == 0 {
						for i, s := range ps {
							pk.MulAddPrepared(out, s, coefs[i])
						}
					} else {
						pk.MulAddMultiPrepared(out, ps, coefs)
					}
					ref.MulAddMulti(want, srcs, coefs)
					got := make([]byte, n)
					pk.Finish(got, out)
					if !bytes.Equal(got, want) {
						t.Fatalf("n=%d output %d differs at byte %d", n, o, firstDiff(got, want))
					}
					pk.Finish(got, out) // Finish must leave the buffer intact
					if !bytes.Equal(got, want) {
						t.Fatalf("n=%d output %d: second Finish differs", n, o)
					}
					out.Clear()
					pk.Finish(got, out)
					if !bytes.Equal(got, make([]byte, n)) {
						t.Fatalf("n=%d: Clear left data behind", n)
					}
					out.Free()
				}
				for _, p := range ps {
					p.Free()
				}
			}
		})
	}
}

// Fails if Best stops returning one of the kernels All lists, or All stops
// ending with the reference.
func TestBestAndAll(t *testing.T) {
	all := All()
	if all[len(all)-1].Name() != "reference" {
		t.Fatalf("last kernel is %q, want reference", all[len(all)-1].Name())
	}
	if Best().Name() != all[0].Name() {
		t.Fatalf("Best() = %q, but All()[0] = %q", Best().Name(), all[0].Name())
	}
	t.Logf("kernels: %v", names(all))
}

func names(ks []Kernel) []string {
	var out []string
	for _, k := range ks {
		out = append(out, k.Name())
	}
	return out
}

// Fails if the length checks are dropped: mismatched or odd buffers must
// panic rather than read or write out of bounds.
func TestBadArgumentsPanic(t *testing.T) {
	for _, k := range All() {
		for name, fn := range map[string]func(){
			"length mismatch": func() { k.MulAdd(make([]byte, 4), make([]byte, 6), 3) },
			"odd length":      func() { k.MulAdd(make([]byte, 3), make([]byte, 3), 3) },
			"coef count":      func() { k.MulAddMulti(make([]byte, 4), [][]byte{make([]byte, 4)}, []uint16{1, 2}) },
			"source length":   func() { k.MulAddMulti(make([]byte, 4), [][]byte{make([]byte, 2)}, []uint16{1}) },
		} {
			func() {
				defer func() {
					if recover() == nil {
						t.Errorf("%s: %s did not panic", k.Name(), name)
					}
				}()
				fn()
			}()
		}
	}
}

// Fails if an empty call touches memory or panics.
func TestEmptyBuffers(t *testing.T) {
	for _, k := range All() {
		k.MulAdd(nil, nil, 5)
		k.MulAddMulti(nil, nil, nil)
		k.MulAddMulti([]byte{}, [][]byte{{}}, []uint16{9})
	}
}

func ExampleBest() {
	dst := []byte{1, 0, 2, 0}
	src := []byte{3, 0, 4, 0}
	Best().MulAdd(dst, src, 2)
	fmt.Println(dst) //nolint:staticcheck // QF1010 would print a string here
	// Output: [7 0 10 0]
}

// Fails if the kernels keep Go-pointer-typed values in C memory (the write
// barrier then reads uninitialised C memory as a Go pointer and the GC
// crashes), or if pinned sources can be moved or freed mid-call.
func TestKernelsUnderHeavyGC(t *testing.T) {
	old := debug.SetGCPercent(1)
	defer debug.SetGCPercent(old)
	stop := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		var sink [][]byte
		for {
			select {
			case <-stop:
				return
			default:
				runtime.GC()
				sink = append(sink[:0], make([]byte, 1<<14))
			}
		}
	}()
	rng := newRNG(21, 22)
	ref := Reference()
	for _, k := range All() {
		pk := k.(PreparedKernel)
		for range 60 {
			n := 2 * (1 + rng.IntN(5000))
			srcs := make([][]byte, 9)
			ps := make([]*Prepared, len(srcs))
			for i := range srcs {
				srcs[i] = unaligned(rng, n, i)
				ps[i] = pk.NewPrepared(n)
				pk.Prepare(ps[i], srcs[i])
			}
			coefs := coefList(rng, len(srcs))
			got := unaligned(rng, n, 1)
			want := bytes.Clone(got)
			k.MulAddMulti(got, srcs, coefs)
			ref.MulAddMulti(want, srcs, coefs)
			if !bytes.Equal(got, want) {
				t.Fatalf("%s: MulAddMulti differs under GC", k.Name())
			}
			out := pk.NewPrepared(n)
			pk.MulAddMultiPrepared(out, ps, coefs)
			pk.Finish(got, out)
			clear(want)
			ref.MulAddMulti(want, srcs, coefs)
			if !bytes.Equal(got, want) {
				t.Fatalf("%s: MulAddMultiPrepared differs under GC", k.Name())
			}
		}
	}
	close(stop)
	<-done
}
