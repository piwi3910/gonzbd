// Package par2 implements the PAR2 2.0 format core: parsing, creation,
// verification (full and inline), recoverability arithmetic and the
// Reed-Solomon repair solver. The Galois-field multiply-accumulate kernel is
// abstracted behind GF16 so a fast implementation can be plugged in.
package par2

import "sync"

const (
	gfPoly  = 0x1100B // generator polynomial of PAR2's GF(2^16)
	gfOrder = 65535   // multiplicative group order
)

// GF16 multiplies-and-accumulates in PAR2's GF(2^16) (generator polynomial
// 0x1100B) over little-endian 16-bit words: dst[i] ^= coef * src[i].
// len(dst) == len(src), and both are even.
type GF16 interface {
	MulAdd(dst, src []byte, coef uint16)
}

var (
	gfOnce sync.Once
	gfExp  [2*gfOrder + 2]uint16
	gfLog  [65536]uint16

	constOnce  sync.Once
	inputConst []uint16
)

func gfInit() {
	gfOnce.Do(func() {
		x := 1
		for i := 0; i < gfOrder; i++ {
			gfExp[i] = uint16(x)
			gfLog[x] = uint16(i)
			x <<= 1
			if x&0x10000 != 0 {
				x ^= gfPoly
			}
		}
		for i := gfOrder; i < len(gfExp); i++ {
			gfExp[i] = gfExp[i-gfOrder]
		}
	})
}

func gfMul(a, b uint16) uint16 {
	if a == 0 || b == 0 {
		return 0
	}
	gfInit()
	return gfExp[int(gfLog[a])+int(gfLog[b])]
}

func gfInv(a uint16) uint16 {
	gfInit()
	return gfExp[gfOrder-int(gfLog[a])]
}

// gfPow returns base^e.
func gfPow(base uint16, e uint32) uint16 {
	if e == 0 {
		return 1
	}
	if base == 0 {
		return 0
	}
	gfInit()
	return gfExp[uint64(gfLog[base])*uint64(e)%gfOrder]
}

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// MaxInputSlices is the number of distinct input constants PAR2 defines.
const MaxInputSlices = 32768

// inputConstant returns the constant 2^n of input slice i, where n runs over
// the exponents coprime to 65535 (not divisible by 3, 5, 17 or 257).
func inputConstant(i int) uint16 {
	constOnce.Do(func() {
		gfInit()
		for n := 1; n < gfOrder; n++ {
			if gcd(n, gfOrder) == 1 {
				inputConst = append(inputConst, gfExp[n])
			}
		}
	})
	return inputConst[i]
}

type refGF struct{}

// ReferenceGF16 is a simple, correct log/antilog implementation of GF16, for
// tests and as a fallback when no accelerated kernel is available.
var ReferenceGF16 GF16 = refGF{}

func (refGF) MulAdd(dst, src []byte, coef uint16) {
	if coef == 0 {
		return
	}
	gfInit()
	lc := int(gfLog[coef])
	dst = dst[:len(src)]
	for i := 0; i+1 < len(src); i += 2 {
		s := uint16(src[i]) | uint16(src[i+1])<<8
		if s == 0 {
			continue
		}
		p := gfExp[int(gfLog[s])+lc]
		dst[i] ^= byte(p & 0xff)
		dst[i+1] ^= byte(p >> 8)
	}
}
