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

## GONZBD-120: syscalls

System time was about half of the CPU of a healthy download. This counts the
syscalls of the gonzbd process on linux/arm64 and removes the largest one.

### Method

`golang:1.27-bookworm` in Docker on the same Mac (linux/arm64, 18 cpus, the
Docker VM), `strace -f -o trace.txt` around `gonzbd bench -scenario healthy
-size 256MiB -verify=false` (700 articles, 20 connections, depth 1). The
synthetic server runs in a child process, so the trace has both; a script maps
each thread id to its process through the `clone` calls (threads carry
`CLONE_THREAD`, the server is a plain fork) and counts only the client
process. Counts are per 256 MiB and scaled to 1 GiB (x4). strace slows the
process a lot, which changes timing but not what one article costs in
syscalls; the cpu and wall figures below come from separate runs without
strace.

### Before: where the syscalls go (client process, 256 MiB)

| syscall     | origin/main       | after GONZBD-118  | share |
| ----------- | ----------------- | ----------------- | ----- |
| read        | 5726 (745 EAGAIN) | 5731 (748 EAGAIN) | 40%   |
| futex       | 2698              | 2710              | 19%   |
| pwrite64    | 1053              | 1055              | 7%    |
| sched_yield | 940               | 1055              | 7%    |
| write       | 714               | 711               | 5%    |
| epoll_pwait | 599               | 590               | 4%    |
| nanosleep   | 566               | 574               | 4%    |
| fcntl       | 447               | 443               | 3%    |
| all         | 14365             | 14446             |       |

The reads dominate: about 7 successful 64 KiB reads per 395 KB article, because
every body went through a 64 KiB `bufio` buffer and was then copied into the
article buffer. The `futex`, `sched_yield`, `nanosleep` and `epoll_pwait` rows
are the Go scheduler and netpoller waking and parking threads (about 4 futex
calls and one `read`-EAGAIN/`epoll` round per article, from the worker, the
connection's reader goroutine and the writer handing the article over);
`pwrite64` is 700 article writes plus about 290 SQLite page writes for the
progress checkpoints; `write` is the 700 `BODY` commands. None of those has a
cheap fix: fewer goroutine handoffs would mean restructuring the pipeline, and
the checkpoint writes are bounded already (GONZBD-20).

### Change

`nntp.reader` no longer uses `bufio`. Status lines and the start of a body
still go through a 64 KiB buffer; once that has no complete line left, the rest
of the body is read from the socket straight into the spare capacity of the
article buffer (`readDirect`) and the dots of dot-stuffed lines are removed in
place (`unstuff`: each stretch between stuffed lines is moved over the dot in
front of it, so the payload is copied only when a dot was removed). Nothing
changes per connection in memory: the 64 KiB buffer is the same, and no larger
socket buffer is needed. Bytes read past a body's terminating line (pipelining
depth above 1) and a body whose line endings are not CRLF go through a
temporary larger buffer that is dropped once drained, so the rare cases stay
correct (`TestReadBodyDirectMatchesLineReference`,
`TestReadBodyDirectPipelined`, `TestReadBodyOddLineEndingsLate`,
`TestReadBodyDirectErrors`, `TestReadBodyPresizedDoesNotAllocate`, plus the
existing `TestReadBodyMatchesLineReference` and the fuzz target). A line longer
than the buffer is still rejected, via a cheap window check per read.

### After

| syscall     | after GONZBD-118  | after GONZBD-120  |
| ----------- | ----------------- | ----------------- |
| read        | 5731 (748 EAGAIN) | 2295 (757 EAGAIN) |
| futex       | 2710              | 3023              |
| sched_yield | 1055              | 1289              |
| pwrite64    | 1055              | 1059              |
| write       | 711               | 720               |
| epoll_pwait | 590               | 544               |
| nanosleep   | 574               | 471               |
| all         | 14446             | 11425             |

Per GiB: 57.5k syscalls on origin/main, 57.8k after GONZBD-118, 45.7k now;
`read` from 22.9k to 9.2k per GiB (successful reads per article from 7.1 to
2.2). The futex and sched_yield counts move with scheduling noise between runs
of a run this short (about +-15 percent) and are not a result of this change.
Two more traces of the final binary gave 2299 and 2282 reads and 11390 and
10910 syscalls in total.

### CPU

`gonzbd bench -scenario healthy -size 1GiB`, same host. Medians of 10-12
alternating runs:

|                                     | user    | sys     | wall   |
| ----------------------------------- | ------- | ------- | ------ |
| macOS arm64, GONZBD-118             | 0.39 s  | 0.43 s  | 374 ms |
| macOS arm64, GONZBD-120             | 0.38 s  | 0.44 s  | 376 ms |
| linux/arm64 (Docker VM), GONZBD-118 | 0.397 s | 0.312 s | 211 ms |
| linux/arm64 (Docker VM), GONZBD-120 | 0.390 s | 0.342 s | 226 ms |

User CPU falls by 2-7 percent, which is the payload copy that is gone
(`BenchmarkReadBody` is unchanged at about 37 us per article, because its
in-memory source has no socket reads to save). System CPU does not fall
measurably: fewer, larger reads move the same bytes through the kernel, and on
loopback and in a VM the per-syscall entry cost is small next to the copy out
of the socket buffer. So the syscall count falls by a fifth in total and by
60 percent for reads, but total CPU stays within run-to-run noise (0.82 to
0.82 s per GiB on macOS, 0.71 to 0.73 s in Docker). The gain should be larger on a
real network, where reads return smaller pieces; that was not measured here.
`gonzbd bench -depth 4` is unchanged (0.77 s/GB before and after).
