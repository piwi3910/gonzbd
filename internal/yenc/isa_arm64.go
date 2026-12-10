package yenc

// The CRC kernels below are built in their own packages because they need ISA
// flags (see internal/isa); importing them links them in. rapidyenc picks the
// best one the CPU supports at run time. The NEON decoder needs no flags on
// arm64 and is built into this package.
import (
	_ "github.com/piwi3910/gonzbd/internal/yenc/internal/isa/armcrc"
	_ "github.com/piwi3910/gonzbd/internal/yenc/internal/isa/armpmull"
)
