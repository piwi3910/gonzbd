# rapidyenc (vendored)

- Source: https://github.com/animetosho/rapidyenc
- Commit: `eddee0d0b9e589ae7b88c6d8acebb40fa85f5285` (2026-12-08, library version 1.1.1)
- License: public domain, or CC0 where public domain is not recognised (upstream
  README, "License" section). The CRC folding code in `src/crc_folding*.cc` is
  adapted from zlib-ng / Intel's zlib patch and keeps its zlib-style copyright
  notice in the file header.
- Used by: `internal/yenc` (decision GONZBD-ADR-5, story GONZBD-17).

## What is vendored

`src/`, `rapidyenc.h`, `rapidyenc.cc` and `CMakeLists.txt`, unmodified.
`.clang-format` here is ours: it turns formatting off so the commit gate leaves
the upstream files alone.

Left out on purpose:

- `README.md` (its links point at left-out files; the license is quoted above).
- `tool/` (CLI and benchmark programs).
- `crcutil-1.0/` (Apache-2.0). It is only the generic x86 CRC fallback for CPUs
  without PCLMULQDQ; the build defines `YENC_DISABLE_CRCUTIL=1`, so those CPUs
  use rapidyenc's own slice-by-N table CRC instead.

Do not reformat or edit these files. To update, replace them from a new upstream
commit and update the commit above.

## How it is built

There is no CMake or Makefile step; `go build` compiles it through cgo. cgo
applies compiler flags per package, not per file, so:

- `internal/yenc/ry_*.cc` are one-line wrappers that `#include` an upstream
  source and are built with the package flags. The encoder is not built
  (`RAPIDYENC_DISABLE_ENCODE=1`).
- Each source that upstream builds with extra ISA flags lives in its own tiny
  package under `internal/yenc/internal/isa/<name>`, with the flags from
  `CMakeLists.txt`. The `yenc` package imports them for linking only. The
  upstream dispatcher (`decoder.cc`, `crc.cc`) picks the best kernel at run time.
- Where a wrapper in `internal/yenc` builds an upstream file for an
  architecture it does not target (for example `decoder_avx2.cc` on arm64), the
  file compiles to upstream's own stub, so the dispatcher still links.

| Package           | Upstream file        | Flags                       | Arch                         |
| ----------------- | -------------------- | --------------------------- | ---------------------------- |
| `yenc` (built in) | `decoder_sse2.cc`    | baseline                    | all (SSE2 is amd64 baseline) |
| `isa/ssse3`       | `decoder_ssse3.cc`   | `-mssse3`                   | amd64                        |
| `isa/avx`         | `decoder_avx.cc`     | `-march=x86-64-v2 -mavx`    | amd64                        |
| `isa/avx2`        | `decoder_avx2.cc`    | `-march=x86-64-v3`          | amd64                        |
| `isa/vbmi2`       | `decoder_vbmi2.cc`   | `-march=icelake-client`     | amd64                        |
| `isa/pclmul`      | `crc_folding.cc`     | `-march=westmere`           | amd64                        |
| `isa/vpclmul`     | `crc_folding_256.cc` | `-march=znver3`             | amd64                        |
| `yenc` (built in) | `decoder_neon64.cc`  | baseline (NEON)             | arm64                        |
| `isa/armcrc`      | `crc_arm.cc`         | `-march=armv8-a+crc`        | arm64                        |
| `isa/armpmull`    | `crc_arm_pmull.cc`   | `-march=armv8-a+crypto+crc` | arm64                        |

## Deviations from upstream's build

- cgo only accepts a fixed set of `-m` flags. `-mpopcnt`, `-mbmi`, `-mbmi2`,
  `-mlzcnt`, `-mpclmul` and `-mvpclmulqdq` are rejected, so the equivalent
  `-march=` levels are used instead (the table above). They enable the same
  features plus a few others the kernels do not use, and every CPU that passes
  rapidyenc's run-time check for a kernel supports its whole `-march` level.
  `znver3` is used for the 256-bit CRC because it has VPCLMULQDQ without
  AVX-512, unlike Intel's `icelake-client`.
- `-fwrapv` and `-mno-avx256-split-unaligned-*` are not accepted by cgo and are
  not used.
- Minimum toolchain: gcc 11 or clang 12 (for `-march=x86-64-v3` and `znver3`).
- On amd64 the `-O3 -fno-exceptions -fno-rtti` flags upstream uses are kept.
