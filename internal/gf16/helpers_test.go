package gf16

import (
	"math/rand/v2"
	"unsafe"
)

// rng is a deterministic test generator with the narrowing conversions the
// tests need, so the gosec exemptions live in one place.
type rng struct{ *rand.Rand }

func newRNG(a, b uint64) *rng {
	return &rng{rand.New(rand.NewPCG(a, b))} //nolint:gosec // deterministic test data, not security
}

func (r *rng) u16() uint16 { return uint16(r.Uint32()) } //nolint:gosec // truncation intended
func (r *rng) u8() byte    { return byte(r.Uint32()) }   //nolint:gosec // truncation intended

//nolint:gosec // test helper: reads an address, never dereferences it
func addr(b []byte) uintptr { return uintptr(unsafe.Pointer(unsafe.SliceData(b))) }
