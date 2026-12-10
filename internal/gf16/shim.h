// C side of the gf16 package: a table of ParPar GF(2^16) kernels behind one
// small interface, plus the chunking and padding that hides ParPar's
// prepare/finish requirements from Go. See third_party/parpar/README.md.

#ifndef GONZBD_GF16_SHIM_H
#define GONZBD_GF16_SHIM_H

#include <stddef.h>
#include <stdint.h>

typedef struct gf16_impl gf16_impl;

// gf16_impl_find returns the kernel compiled in under name, or NULL.
gf16_impl *gf16_impl_find(const char *name);
// gf16_impl_init builds the kernel's lookup tables once; 0 means it failed.
int gf16_impl_init(gf16_impl *im);

// dst ^= coef * src on plain buffers of len bytes (len even, buffers disjoint).
void gf16_c_muladd(const gf16_impl *im, uint8_t *dst, const uint8_t *src,
                   size_t len, uint16_t coef);
// dst ^= sum(coefs[k] * srcs[k]) for n >= 1 sources of len bytes each.
void gf16_c_muladd_multi(const gf16_impl *im, uint8_t *dst,
                         const uint8_t *const *srcs, const uint16_t *coefs,
                         unsigned n, size_t len);

// Prepared buffers: aligned, zeroed, rounded up to the kernel's stride.
void *gf16_c_alloc(size_t n);
void gf16_c_free(void *p);
size_t gf16_c_padded(const gf16_impl *im, size_t len);
void gf16_c_prepare(const gf16_impl *im, void *dstp, const uint8_t *src,
                    size_t len, size_t padded);
void gf16_c_finish(const gf16_impl *im, uint8_t *dst, const void *srcp,
                   size_t len);
void gf16_c_muladd_prepared(const gf16_impl *im, void *dstp, const void *srcp,
                            size_t padded, uint16_t coef);
void gf16_c_muladd_multi_prepared(const gf16_impl *im, void *dstp,
                                  const void *const *srcps,
                                  const uint16_t *coefs, unsigned n,
                                  size_t padded);

#endif
