# internal/gf16

Multiply-accumulate over PAR2's GF(2^16) (polynomial 0x1100B) for the built-in
PAR2 repair (GONZBD-45). The kernels are ParPar's (see
`third_party/parpar/README.md`), chosen at run time; `Reference()` is a pure-Go
table implementation every kernel is tested against.

```go
k := gf16.Best()                       // fastest kernel this CPU supports
k.MulAdd(dst, src, coef)               // dst[i] ^= coef * src[i], little-endian uint16 words
k.MulAddMulti(dst, srcs, coefs)        // dst ^= sum(coefs[k] * srcs[k]), one pass over dst
k.Name()                               // "avx2-shuffle", "neon-clmul-sha3", "reference", ...
gf16.All()                             // every usable kernel, fastest first, ending with reference
```

Lengths must be equal and even and `dst` must not overlap a source; violations
panic. Kernels are safe for concurrent use.

## Prepared buffers (repair)

ParPar's x86 kernels work on a transformed layout (the low and high bytes of
each word are separated, in blocks of 32 to 128 bytes), so `MulAdd` and
`MulAddMulti` on plain slices prepare the inputs and transform the result back,
in 8 KiB chunks that stay in cache. That is an extra pass over every source per
call. Repair multiplies each source into many outputs, so it can pay that once:

```go
pk := gf16.Best().(gf16.PreparedKernel) // every kernel here implements it
src := pk.NewPrepared(n)                // aligned, zeroed, C memory; Free() or GC releases it
pk.Prepare(src, data)                   // transform once
out := pk.NewPrepared(n)                // zero accumulator (or Prepare existing contents into it)
pk.MulAddPrepared(out, src, coef)       // out ^= coef * src, straight on the prepared layout
pk.MulAddMultiPrepared(out, srcs, coefs)
pk.Finish(dst, out)                     // transform back; out stays valid
```

A `Prepared` belongs to the kernel that made it and is not safe for concurrent
writes. The NEON kernels use the plain layout, so there prepare and finish are
copies and the two APIs perform the same; `Reference` behaves likewise.

## Kernels

| Arch  | Kernels (fastest first)                                                 |
| ----- | ----------------------------------------------------------------------- |
| amd64 | `avx512vbmi-shuffle`, `avx512-shuffle`, `avx2-shuffle`, `ssse3-shuffle` |
| arm64 | `neon-clmul-sha3`, `neon-clmul`, `neon-shuffle`                         |
| other | `reference` only                                                        |

The order is by CPU feature, not measured at start-up. Not built: ParPar's
XOR-JIT (needs executable memory), GFNI affine (the sources are vendored; not
wired up), SVE/SVE2 and RVV.

## Benchmarks

`go test -run '^$' -bench . ./internal/gf16`. Throughput is in GB/s of source
bytes multiplied (1 GB = 10^9 bytes), single goroutine. Apple M5 Max
(`sysctl -n machdep.cpu.brand_string`), macOS arm64, Go 1.27.2, Apple clang:

| Kernel          | MulAdd 64 KiB | MulAdd 1 MiB |
| --------------- | ------------: | -----------: |
| neon-clmul-sha3 |          23.3 |         23.8 |
| neon-clmul      |          24.3 |         23.0 |
| neon-shuffle    |          23.1 |         23.0 |
| reference       |           2.5 |          2.6 |

`MulAddMulti` on plain byte slices (columns: buffer size and source count):

| Kernel          | 64 KiB x1 |  x16 |  x64 | 1 MiB x1 |  x16 |  x64 |
| --------------- | --------: | ---: | ---: | -------: | ---: | ---: |
| neon-clmul-sha3 |      23.6 | 40.8 | 35.8 |     22.8 | 37.8 | 33.9 |
| neon-clmul      |      23.2 | 34.0 | 33.9 |     22.5 | 34.3 | 34.4 |
| neon-shuffle    |      23.8 | 24.3 | 26.6 |     23.3 | 26.9 | 27.2 |
| reference       |       2.5 |  2.3 |  2.3 |      2.3 |  2.3 |  2.3 |

`MulAddMultiPrepared` (sources prepared once; equals the plain numbers on NEON
within noise, which is the point of its plain layout):

| Kernel          | 64 KiB x1 |  x16 |  x64 | 1 MiB x1 |  x16 |  x64 |
| --------------- | --------: | ---: | ---: | -------: | ---: | ---: |
| neon-clmul-sha3 |      24.0 | 40.3 | 37.2 |     22.5 | 32.3 | 31.8 |
| neon-clmul      |      23.9 | 34.4 | 33.5 |     22.7 | 31.0 | 31.2 |
| neon-shuffle    |      24.0 | 26.2 | 26.6 |     22.5 | 26.7 | 27.1 |
| reference       |       2.4 |  2.3 |  2.3 |      2.3 |  2.3 |  2.3 |

No amd64 numbers are recorded here: this machine can only run the SSSE3 kernel
under Rosetta, which is not representative. CI's Benchmarks step runs these on
amd64 and arm64 runners. These are micro-benchmarks of one kernel on one
machine, not a claim about PAR2 repair speed against par2cmdline or SABnzbd.

## Tests

`go test -race -count=3 ./internal/gf16/...`. Kernels the CPU lacks are skipped
by `All()`; the amd64 kernels beyond SSSE3 are therefore only exercised on
hardware that has them (CI).
