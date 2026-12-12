# Download memory and syscalls (GONZBD-118, GONZBD-120)

The healthy download held about 66 MiB of Go heap for 20 connections and
allocated 63 MiB per GiB, although the engine's real working set was a few
dozen article buffers. This note records what was measured, what changed and
what the numbers are afterwards.

Host: Apple M-series, macOS 26.x arm64 (darwin/arm64, 18 cpus, GOMAXPROCS 18),
Go 1.27.2, synthetic loopback server in a child process, files on the system
temp dir (APFS, page cache). These figures say nothing about a provider, a real
network or a slow disk, and nothing about other downloaders.

## GONZBD-118: one buffer per article

### Before

Each worker kept a `raw` receive buffer that `nntp.reader.readBody` grew with
`append`, and every article was decoded into a second buffer from a
`sync.Pool` (512 KiB each) that travelled to the writer. A heap profile at the
peak showed `readBody` receive buffers and `bytes.growSlice` garbage on top of
the decode pool, and the memory budget had no effect on the heap.

### Change

- `Engine.getBuf` hands the worker a pooled buffer presized from the segment's
  declared `bytes` plus 2 KiB for the yEnc header, `=ypart` and `=yend` lines
  (dot-stuffing only adds bytes on the wire and the reader removes them). The
  presize is capped at 4 MiB so a hostile NZB cannot make the engine allocate
  by declaring a huge segment; a larger or under-declared article still works
  because the reader grows the buffer (`TestUnderDeclaredSegmentsStillDownload`).
  A pooled buffer that is too small is dropped for a right-sized one, so a pool
  of near-uniform articles settles on one size.
- `yenc.DecodeArticleInPlace` decodes over the start of the same buffer. The
  decoded bytes are `buf[:n]`, `WriteAt` writes them, and the writer returns the
  buffer to the pool. The separate decode pool is gone.
- The write queue is 8 articles deep instead of 32. A worker that finds it full
  blocks holding its buffer, so buffers in flight are workers + queue + writers
  (20 + 8 + 2 here) rather than 54. A deeper queue only holds more memory: once
  it is full, the writers' speed sets the rate. Measured wall time is unchanged
  (below).
- Memory budget semantics (`mem.acquire` before the fetch, `release` after the
  write), the bounded queue, inline PAR2 feeding, the GONZBD-112 flush priority
  and ENOSPC handling are unchanged. `Engine.bufsOut` counts buffers taken and
  not returned; `TestArticleBuffersBalance` checks it reaches zero after a
  normal run, a corrupt article and a cancel in flight.
- A bad article (CRC, size or format error) returns an empty slice from the
  in-place decode and is never written; the buffer goes back to the pool.
- `gonzbd bench` runs a GC before the download phase and reports the heap the
  corpus and harness held at that point. The parent process of the CLI keeps
  the release templates and, until now, the encoded copies of the articles it
  made while building the NZB (about 10 MiB that only the child server uses);
  the harness now drops them (`StreamedRelease.DropCache`). So the raw "Go heap
  in use peak" of the before and after rows below differ partly by the harness,
  which is why the table also gives the "above corpus" figure, measured the same
  way for both.

### Aliasing audit of the SIMD decoder

`DecodeArticleInPlace` passes the output start (the start of the buffer) and
the input (the data lines, at least 20 bytes in, after the `=ybegin` line)
overlapping. rapidyenc's documentation does not promise this, so the vendored
kernels (`third_party/rapidyenc/src/decoder_*.cc`, `decoder_*_base.h`) were
read for hazards:

- Every kernel loads a block of input (64 bytes NEON, 32 SSE, 64 AVX2/VBMI2)
  before it stores that block's compacted output, and a store ends at most one
  block after the output cursor, which is at or before the block start. So a
  store never reaches input that a later iteration still has to load; with the
  gap of the header length the output cursor is further behind.
- The look-ahead loads (`nextData`, `src+i+offs`) are issued before the
  stores of the same iteration, and read forward only. The one load at
  `src+i-1` in `decoder_avx2_base.h` is `+1` vector, so it stays inside the
  current block.
- The scalar prologue (up to the 16/32/64 byte alignment of the source) and
  epilogue read each byte before the write cursor reaches it.
- The functions take no `restrict` qualifiers (`decoder.h`), so the compiler
  may not assume the two ranges are disjoint.

`TestDecodeInPlaceMatchesCopy` compares the in-place result with the copy
decoder (output bytes, header info, error class, CRC) for every size 0..400
with 0/3/40/100 percent escape-needing bytes, an escape (`=`, then CR) at every
offset of 150-, 700- and 4096-byte articles, 80 junk-prefix lengths (which move
the data against the output), multi-part headers, bare-LF and mixed line
endings, a missing final newline, and corrupt or truncated articles. It passes on
darwin/arm64 (NEON64 kernel), on linux/arm64 in Docker, and on linux/amd64 in
Docker under emulation, where rapidyenc picked the AVX2 kernel (0x403); the SSE2,
SSSE3, AVX, VBMI2 and RVV kernels were audited by reading only, see "Not
measured".

### Results (`gonzbd bench -scenario healthy -size 1GiB`, 20 conns, 10 files)

Three runs each, values as printed; "before" is origin/main
(706c319) with the same harness fix so the heap columns compare like for like.

|                           | wall       | cpu user + sys          | peak RSS  | heap in use peak | heap above corpus | mallocs  | allocated |
| ------------------------- | ---------- | ----------------------- | --------- | ---------------- | ----------------- | -------- | --------- |
| before (original harness) | 341-376 ms | 0.39 + 0.43-0.46 s      | 86-88 MiB | 65-67 MiB        | n/a               | 115-116k | 56-62 MiB |
| before (harness fix)      | 386-450 ms | 0.40 + 0.42 s           | 76-78 MiB | 54-58 MiB        | 28-35 MiB         | 115-116k | 31-57 MiB |
| after                     | 361-376 ms | 0.38-0.40 + 0.41-0.43 s | 52-54 MiB | 30-32 MiB        | 10-11 MiB         | 114-115k | 10-11 MiB |

Twelve alternating runs, wall time: before median 368 ms (341-400), after 373 ms
(356-436), +1.4 percent, inside the 5 percent allowed. Allocated bytes fall to
under 20 percent of before (62.5 to about 10.5 MiB); Go heap in use peak falls
from 66 to about 31 MiB, and the engine's own share of it (above the corpus)
from about 30 to about 11 MiB. Mallocs hardly move because they are not the
buffers: they are per-article bookkeeping (about 40 per article).

`go test ./internal/bench -bench 'HealthyDownload' -benchtime 3x -count 3
-benchmem` with `GONZBD_BENCH_SIZE_MIB=1024` for the `Client` variant (servers
in a child process, so the numbers are gonzbd's alone):

| benchmark                                            | before       | after        |
| ---------------------------------------------------- | ------------ | ------------ |
| `BenchmarkHealthyDownloadClient` 1 GiB, ns/op        | 375-385 ms   | 379-384 ms   |
| same, cpu-s/op                                       | 0.813-0.834  | 0.797-0.804  |
| same, B/op                                           | 79.9-81.0 MB | 27.1-27.6 MB |
| `BenchmarkHealthyDownload` 256 MiB in-process, ns/op | 105-110 ms   | 100-111 ms   |
| same, B/op                                           | 76.0-77.0 MB | 25.5-26.6 MB |

B/op there includes the benchmark's own bookkeeping, so it falls by about two
thirds rather than by four fifths.

### GC headroom

With the buffers pooled, the live set is the buffers in flight plus the
corpus. `GOGC=50` and `GOGC=25` (3 runs each) moved the heap peak by 1-3 MiB
(30-32 to 28-30 MiB) and wall time by +3 to +10 percent, so the default stays;
no `SetGCPercent` was added.

### Not measured

- x86 SSE2, SSSE3, AVX and VBMI2 kernels and the RISC-V RVV kernel: audited,
  not run (the emulated CPU selected AVX2). CI on amd64 hardware runs
  `TestDecodeInPlaceMatchesCopy` with whatever kernel the CPU gets.
- Real article sizes: the synthetic corpus uses 384000-byte articles. With
  typical 750 KB articles the same 30 buffers are about 22 MiB.
