package gf16

import (
	"encoding/binary"
	"sync"
)

// poly is PAR2's field polynomial, x^16 + x^12 + x^3 + x + 1. The field's
// generator is 2.
const poly = 0x1100B

const order = 65535 // multiplicative group order

var (
	tablesOnce sync.Once
	// expTab[i] = 2^i for i in [0, 2*order), doubled so a sum of two logs
	// needs no reduction. logTab[x] = i such that 2^i = x (logTab[0] unused).
	expTab [2 * order]uint16
	logTab [order + 1]uint16
)

func buildTables() {
	tablesOnce.Do(func() {
		x := 1
		for i := range order {
			expTab[i] = uint16(x)
			logTab[x] = uint16(i)
			x <<= 1
			if x > 0xFFFF {
				x ^= poly
			}
		}
		copy(expTab[order:], expTab[:order])
	})
}

// Mul returns a*b in GF(2^16).
func Mul(a, b uint16) uint16 {
	if a == 0 || b == 0 {
		return 0
	}
	buildTables()
	return expTab[int(logTab[a])+int(logTab[b])]
}

// Inv returns the multiplicative inverse of a. It panics if a is zero.
func Inv(a uint16) uint16 {
	if a == 0 {
		panic("gf16: inverse of zero")
	}
	buildTables()
	return expTab[order-int(logTab[a])]
}

// Exp returns 2^n, the PAR2 base for input block n, for any n >= 0.
func Exp(n int) uint16 {
	buildTables()
	return expTab[n%order]
}

// reference is the pure-Go kernel: a log/exp table lookup per word. It also
// serves as a PreparedKernel whose "prepared" layout is the plain one.
type reference struct{}

func (reference) Name() string { return "reference" }

func (reference) MulAdd(dst, src []byte, coef uint16) {
	checkPair(dst, src)
	mulAddRef(dst, src, coef)
}

func mulAddRef(dst, src []byte, coef uint16) {
	if coef == 0 {
		return
	}
	buildTables()
	lc := int(logTab[coef])
	for i := 0; i < len(dst); i += 2 {
		s := binary.LittleEndian.Uint16(src[i:])
		if s == 0 {
			continue
		}
		d := binary.LittleEndian.Uint16(dst[i:])
		binary.LittleEndian.PutUint16(dst[i:], d^expTab[int(logTab[s])+lc])
	}
}

func (reference) MulAddMulti(dst []byte, srcs [][]byte, coefs []uint16) {
	checkLens(dst, srcs, coefs)
	for k, s := range srcs {
		mulAddRef(dst, s, coefs[k])
	}
}

func (r reference) NewPrepared(n int) *Prepared {
	if n < 0 || n&1 != 0 {
		panic("gf16: prepared length must be even and non-negative")
	}
	return &Prepared{owner: r, n: n, padded: n, ref: make([]byte, n)}
}

func (r reference) Prepare(p *Prepared, src []byte) {
	p.check(r)
	if len(src) != p.n {
		panic("gf16: Prepare length mismatch")
	}
	copy(p.ref, src)
}

func (r reference) Finish(dst []byte, p *Prepared) {
	p.check(r)
	if len(dst) != p.n {
		panic("gf16: Finish length mismatch")
	}
	copy(dst, p.ref)
}

func (r reference) MulAddPrepared(dst, src *Prepared, coef uint16) {
	dst.check(r)
	src.check(r)
	checkPair(dst.ref, src.ref)
	mulAddRef(dst.ref, src.ref, coef)
}

func (r reference) MulAddMultiPrepared(dst *Prepared, srcs []*Prepared, coefs []uint16) {
	if len(srcs) != len(coefs) {
		panic("gf16: sources and coefficients differ in number")
	}
	for k, s := range srcs {
		r.MulAddPrepared(dst, s, coefs[k])
	}
}
