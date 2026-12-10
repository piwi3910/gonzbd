// See shim.h. Everything here is single-threaded per call: the only shared
// state is the kernel table, whose lookup tables are built once under a Go
// sync.Once before any kernel is used.

#include "shim.h"

#include <stdlib.h>
#include <string.h>

#include "../../third_party/parpar/gf16/gf16_clmul.h"
#include "../../third_party/parpar/gf16/gf16_shuffle.h"

#define POLY 0x1100b

// Work is done in chunks small enough to stay in L1/L2: one for the
// destination and up to MAXGROUP for sources. Every stride divides CHUNK.
#define CHUNK 8192
#define MAXGROUP 4
#define MAXSTRIDE 128

typedef void (*prepare_fn)(void *dst, const void *src, size_t len);
typedef void (*finish_fn)(void *dst, size_t len);
typedef void (*muladd_fn)(const void *scratch, void *dst, const void *src,
                          size_t len, uint16_t coef, void *mut);
typedef void (*multi_fn)(const void *scratch, unsigned regions, size_t offset,
                         void *dst, const void *const *src, size_t len,
                         const uint16_t *coefs, void *mut);

struct gf16_impl {
  const char *name;
  size_t stride;
  prepare_fn prepare; // NULL: the kernel works on the plain layout
  finish_fn finish;
  muladd_fn muladd;
  multi_fn multi; // NULL: no native multi-region kernel
  unsigned group; // sources prepared at once for a non-identity multi
  void *(*init)(int polynomial);
  void *scratch;
};

// ParPar defines this in gf16_lookup.c, which is not vendored.
void gf16_copy_blocku(void *dst, const void *src, size_t len) {
  memcpy(dst, src, len);
}

static gf16_impl impls[] = {
#if defined(__x86_64__)
    {"avx512vbmi-shuffle", 128, gf16_shuffle_prepare_avx512,
     gf16_shuffle_finish_avx512, gf16_shuffle_muladd_vbmi,
     gf16_shuffle_muladd_multi_vbmi, 4, gf16_shuffle_init_vbmi, NULL},
    {"avx512-shuffle", 128, gf16_shuffle_prepare_avx512,
     gf16_shuffle_finish_avx512, gf16_shuffle_muladd_avx512,
     gf16_shuffle_muladd_multi_avx512, 3, gf16_shuffle_init_x86, NULL},
    {"avx2-shuffle", 64, gf16_shuffle_prepare_avx2, gf16_shuffle_finish_avx2,
     gf16_shuffle_muladd_avx2, NULL, 1, gf16_shuffle_init_x86, NULL},
    {"ssse3-shuffle", 32, gf16_shuffle_prepare_ssse3, gf16_shuffle_finish_ssse3,
     gf16_shuffle_muladd_ssse3, NULL, 1, gf16_shuffle_init_x86, NULL},
#elif defined(__aarch64__)
    // ParPar uses the shuffle kernel for single-region multiplies in every NEON
    // method, and the CLMUL ones only for their multi-region kernels.
    {"neon-shuffle", 32, NULL, NULL, gf16_shuffle_muladd_neon,
     gf16_shuffle_muladd_multi_neon, 1, gf16_shuffle_init_arm, NULL},
    {"neon-clmul", 32, NULL, NULL, gf16_shuffle_muladd_neon,
     gf16_clmul_muladd_multi_neon, 1, gf16_shuffle_init_arm, NULL},
    {"neon-clmul-sha3", 32, NULL, NULL, gf16_shuffle_muladd_neon,
     gf16_clmul_muladd_multi_sha3, 1, gf16_shuffle_init_arm, NULL},
#endif
    {NULL, 0, NULL, NULL, NULL, NULL, 0, NULL, NULL},
};

gf16_impl *gf16_impl_find(const char *name) {
  for (gf16_impl *im = impls; im->name; im++)
    if (strcmp(im->name, name) == 0)
      return im;
  return NULL;
}

int gf16_impl_init(gf16_impl *im) {
  if (!im->scratch)
    im->scratch = im->init(POLY);
  return im->scratch != NULL;
}

static size_t round_up(size_t n, size_t m) { return (n + m - 1) & ~(m - 1); }

// One destination chunk and MAXGROUP source chunks. Thread-local, not
// heap-allocated, so small calls stay cheap; the C code never yields, so one
// OS thread never runs two calls at once.
static __thread uint8_t chunks[(1 + MAXGROUP) * CHUNK]
    __attribute__((aligned(64)));

// Runs a plain-layout kernel on a final partial stride by zero-padding it
// into stack buffers.
static void identity_tail(const gf16_impl *im, uint8_t *dst,
                          const uint8_t *const *srcs, const uint16_t *coefs,
                          unsigned n, size_t off, size_t rem) {
  uint8_t d[MAXSTRIDE] __attribute__((aligned(64))),
      s[MAXSTRIDE] __attribute__((aligned(64)));
  memset(d, 0, sizeof d);
  memcpy(d, dst + off, rem);
  for (unsigned k = 0; k < n; k++) {
    memset(s, 0, sizeof s);
    memcpy(s, srcs[k] + off, rem);
    im->muladd(im->scratch, d, s, im->stride, coefs[k], NULL);
  }
  memcpy(dst + off, d, rem);
}

void gf16_c_muladd_multi(const gf16_impl *im, uint8_t *dst,
                         const uint8_t *const *srcs, const uint16_t *coefs,
                         unsigned n, size_t len) {
  if (len == 0 || n == 0)
    return;
  if (!im->prepare) {
    size_t body = len & ~(im->stride - 1);
    if (body) {
      // A single source is faster through the plain kernel (ParPar uses
      // the shuffle kernel for it even in the CLMUL methods).
      if (im->multi && n > 1)
        im->multi(im->scratch, n, 0, dst, (const void *const *)srcs, body,
                  coefs, NULL);
      else
        for (unsigned k = 0; k < n; k++)
          im->muladd(im->scratch, dst, srcs[k], body, coefs[k], NULL);
    }
    if (len > body)
      identity_tail(im, dst, srcs, coefs, n, body, len - body);
    return;
  }
  uint8_t *d = chunks;
  for (size_t off = 0; off < len; off += CHUNK) {
    size_t cn = len - off < CHUNK ? len - off : CHUNK;
    size_t pn = round_up(cn, im->stride);
    im->prepare(d, dst + off, cn);
    for (unsigned k = 0; k < n;) {
      unsigned g = im->multi ? im->group : 1;
      if (g > n - k)
        g = n - k;
      const void *sp[MAXGROUP];
      for (unsigned j = 0; j < g; j++) {
        uint8_t *s = chunks + (1 + j) * CHUNK;
        im->prepare(s, srcs[k + j] + off, cn);
        sp[j] = s;
      }
      if (g > 1)
        im->multi(im->scratch, g, 0, d, sp, pn, coefs + k, NULL);
      else
        im->muladd(im->scratch, d, sp[0], pn, coefs[k], NULL);
      k += g;
    }
    im->finish(d, pn);
    memcpy(dst + off, d, cn);
  }
}

void gf16_c_muladd(const gf16_impl *im, uint8_t *dst, const uint8_t *src,
                   size_t len, uint16_t coef) {
  gf16_c_muladd_multi(im, dst, &src, &coef, 1, len);
}

void *gf16_c_alloc(size_t n) {
  n = round_up(n ? n : 1, 64);
  void *p = aligned_alloc(64, n);
  if (p)
    memset(p, 0, n);
  return p;
}

void gf16_c_free(void *p) { free(p); }

size_t gf16_c_padded(const gf16_impl *im, size_t len) {
  return round_up(len, im->stride);
}

void gf16_c_prepare(const gf16_impl *im, void *dstp, const uint8_t *src,
                    size_t len, size_t padded) {
  if (im->prepare) {
    if (len)
      im->prepare(dstp, src, len);
    return;
  }
  memcpy(dstp, src, len);
  memset((uint8_t *)dstp + len, 0, padded - len);
}

void gf16_c_finish(const gf16_impl *im, uint8_t *dst, const void *srcp,
                   size_t len) {
  if (!im->prepare) {
    memcpy(dst, srcp, len);
    return;
  }
  // finish works in place and the prepared buffer must stay usable, so it
  // finishes a copy, chunk by chunk.
  for (size_t off = 0; off < len; off += CHUNK) {
    size_t cn = len - off < CHUNK ? len - off : CHUNK;
    size_t pn = round_up(cn, im->stride);
    memcpy(chunks, (const uint8_t *)srcp + off, pn);
    im->finish(chunks, pn);
    memcpy(dst + off, chunks, cn);
  }
}

void gf16_c_muladd_prepared(const gf16_impl *im, void *dstp, const void *srcp,
                            size_t padded, uint16_t coef) {
  if (padded)
    im->muladd(im->scratch, dstp, srcp, padded, coef, NULL);
}

void gf16_c_muladd_multi_prepared(const gf16_impl *im, void *dstp,
                                  const void *const *srcps,
                                  const uint16_t *coefs, unsigned n,
                                  size_t padded) {
  if (!padded)
    return;
  if (im->multi && n > 1) {
    im->multi(im->scratch, n, 0, dstp, srcps, padded, coefs, NULL);
    return;
  }
  for (unsigned k = 0; k < n; k++)
    im->muladd(im->scratch, dstp, srcps[k], padded, coefs[k], NULL);
}
