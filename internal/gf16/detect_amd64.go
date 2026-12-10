package gf16

import "golang.org/x/sys/cpu"

// The kernels are built per instruction set in internal/isa packages (cgo
// takes compiler flags per package); importing them links them in.
import (
	_ "github.com/piwi3910/gonzbd/internal/gf16/internal/isa/avx2"
	_ "github.com/piwi3910/gonzbd/internal/gf16/internal/isa/avx512"
	_ "github.com/piwi3910/gonzbd/internal/gf16/internal/isa/ssse3"
	_ "github.com/piwi3910/gonzbd/internal/gf16/internal/isa/vbmi"
)

// detect returns the compiled-in kernels this CPU can run, fastest first.
func detect() []PreparedKernel {
	avx512 := cpu.X86.HasAVX512F && cpu.X86.HasAVX512BW && cpu.X86.HasAVX512VL
	return collect(
		candidate{"avx512vbmi-shuffle", avx512 && cpu.X86.HasAVX512VBMI},
		candidate{"avx512-shuffle", avx512},
		candidate{"avx2-shuffle", cpu.X86.HasAVX2},
		candidate{"ssse3-shuffle", cpu.X86.HasSSSE3},
	)
}
