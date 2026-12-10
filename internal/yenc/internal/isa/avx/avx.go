// Package avx builds one rapidyenc kernel with the ISA flags it needs.
//
// cgo applies compiler flags per package, not per file, so each rapidyenc
// source that needs flags beyond the baseline gets its own package. The
// symbols it defines are resolved when the final binary is linked; the yenc
// package imports this one for that reason only.
package avx

/*
#cgo amd64 CXXFLAGS: -march=x86-64-v2 -mavx -mtune=generic -DRAPIDYENC_DISABLE_ENCODE=1 -DYENC_DISABLE_CRCUTIL=1 -O3 -fno-exceptions -fno-rtti -w
*/
import "C"
