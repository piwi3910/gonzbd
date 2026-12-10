// Builds upstream ParPar gf16/gfmat_coeff.c, which the kernels' packed-layout
// helpers reference (gf16_exp). We never call gfmat_init.
// See third_party/parpar/README.md.

#include "../../third_party/parpar/gf16/gfmat_coeff.c"
