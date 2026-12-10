// Package vbmi builds ParPar GF(2^16) kernels with the ISA flags they need.
//
// cgo applies compiler flags per package, not per file, so each group of
// ParPar sources that needs its own flags gets its own package. The symbols it
// defines are resolved when the final binary is linked; the gf16 package
// imports this one for that reason only. See third_party/parpar/README.md.
package vbmi

/*
#cgo amd64 CFLAGS: -mavx512f -mavx512bw -mavx512vl -mavx512vbmi -DPARPAR_INVERT_SUPPORT -DNDEBUG -std=gnu99 -O3 -w
*/
import "C"
