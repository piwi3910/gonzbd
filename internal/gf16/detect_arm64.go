package gf16

import "golang.org/x/sys/cpu"

// The kernels are built per instruction set in internal/isa packages (cgo
// takes compiler flags per package); importing them links them in.
import (
	_ "github.com/piwi3910/gonzbd/internal/gf16/internal/isa/neon"
	_ "github.com/piwi3910/gonzbd/internal/gf16/internal/isa/sha3"
)

// detect returns the compiled-in kernels this CPU can run, fastest first.
func detect() []PreparedKernel {
	// NEON is part of every arm64 CPU.
	return collect(
		candidate{"neon-clmul-sha3", cpu.ARM64.HasSHA3},
		candidate{"neon-clmul", true},
		candidate{"neon-shuffle", true},
	)
}
