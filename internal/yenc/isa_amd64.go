package yenc

// The kernels below are built in their own packages because they need ISA
// flags (see internal/isa); importing them links them in. rapidyenc picks the
// best one the CPU supports at run time.
import (
	_ "github.com/piwi3910/gonzbd/internal/yenc/internal/isa/avx"
	_ "github.com/piwi3910/gonzbd/internal/yenc/internal/isa/avx2"
	_ "github.com/piwi3910/gonzbd/internal/yenc/internal/isa/pclmul"
	_ "github.com/piwi3910/gonzbd/internal/yenc/internal/isa/ssse3"
	_ "github.com/piwi3910/gonzbd/internal/yenc/internal/isa/vbmi2"
	_ "github.com/piwi3910/gonzbd/internal/yenc/internal/isa/vpclmul"
)
