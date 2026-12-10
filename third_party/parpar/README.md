# ParPar GF(2^16) kernels (vendored)

- Source: https://github.com/animetosho/ParPar (the `gf16/` directory and the
  three `src/` headers it includes)
- Commit: `f4fe1cee823b77da4bb04a8fb122fb0082917518` (2026-10-05)
- License: public domain, or CC0 where public domain is not recognised
  (upstream `README.md` "License" section; `package.json` says `CC0-1.0`).
  Upstream ships no separate license file.
- Used by: `internal/gf16` (story GONZBD-45, built-in PAR2 repair; decision
  GONZBD-ADR-8, cgo wherever a mature C/C++ implementation is faster).

## What is vendored

Unmodified, copied from the commit above:

- `gf16/`: the SIMD multiply-add kernels we build (`gf16_shuffle_{ssse3,avx2,avx512,vbmi,neon}.c`,
  `gf16_clmul_{neon,sha3}.c`), the GFNI affine kernels (`gf16_affine_*.c`, not
  built yet), and every header and source they include.
- `src/{hedley.h,platform.h,stdint.h}`.

`.clang-format` here is ours: it turns formatting off so the commit gate leaves
the upstream files alone. Do not reformat or edit them. To update, replace the
files from a new upstream commit and update the commit above.

Left out on purpose: `gf16mul.{h,cpp}` (ParPar's C++ method-selection class,
which pulls in every kernel and the JIT), the XOR-JIT kernels (they need
executable memory, which a read-only-rootfs container and macOS arm64 make
awkward), the lookup, SVE, RVV and OpenCL code, the hasher, and the Node.js
bindings.

## How it is built

There is no CMake or node-gyp step; `go build` compiles it through cgo. cgo
applies compiler flags per package, not per file, so (as with rapidyenc in
`internal/yenc`):

- each kernel file that needs its own ISA flags is `#include`d by a one-line
  wrapper in its own package under `internal/gf16/internal/isa/<name>`;
- `internal/gf16/shim.c` is the only code that calls the kernels. It holds a
  table of them, hides ParPar's prepare/finish and stride requirements, and
  handles chunking; Go picks one at run time from the CPU's features.

| Package         | Upstream files                             | Flags                             | Arch  | Kernel name                  |
| --------------- | ------------------------------------------ | --------------------------------- | ----- | ---------------------------- |
| `isa/ssse3`     | `gf16_shuffle_ssse3.c`                     | `-mssse3`                         | amd64 | `ssse3-shuffle`              |
| `isa/avx2`      | `gf16_shuffle_avx2.c`                      | `-mavx2`                          | amd64 | `avx2-shuffle`               |
| `isa/avx512`    | `gf16_shuffle_avx512.c`                    | `-mavx512f -mavx512bw -mavx512vl` | amd64 | `avx512-shuffle`             |
| `isa/vbmi`      | `gf16_shuffle_vbmi.c`                      | above plus `-mavx512vbmi`         | amd64 | `avx512vbmi-shuffle`         |
| `isa/neon`      | `gf16_shuffle_neon.c`, `gf16_clmul_neon.c` | baseline (NEON)                   | arm64 | `neon-shuffle`, `neon-clmul` |
| `isa/sha3`      | `gf16_clmul_sha3.c`                        | `-march=armv8.2-a+sha3`           | arm64 | `neon-clmul-sha3`            |
| `internal/gf16` | `gfmat_coeff.c`                            | baseline                          | all   | (helper, `gf16_exp`)         |

All are built with `-DPARPAR_INVERT_SUPPORT` (the single-buffer prepare/finish
and multi-region entry points) and `-std=gnu99 -O3`.

## Deviations from upstream

- The kernel dispatch in `gf16mul.cpp` is not used; `internal/gf16` does its own
  run-time detection (`golang.org/x/sys/cpu`) and picks the fastest shuffle or
  CLMUL kernel. ParPar prefers XOR-JIT on some AMD CPUs; that is not available here.
- `gf16_copy_blocku` is defined in `internal/gf16/shim.c`, because upstream
  defines it in `gf16_lookup.c`, which is not vendored.
- On NEON, as in ParPar, the single-region multiply is the shuffle kernel even
  for the CLMUL methods; the CLMUL multi-region kernel is used from two sources up.
