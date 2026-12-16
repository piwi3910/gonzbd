# Download memory and syscalls (GONZBD-118, GONZBD-120)

> **Historical record.** This page records an investigation as it stood when it
> was written. The code, defaults and numbers may have changed since; it is kept
> as the evidence behind a decision and is not updated. For current behaviour see
> [Architecture](../architecture.md) and [Configuration](../configuration.md); for
> current benchmark results see [Benchmark results](../performance.md).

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

## GONZBD-121: stream articles instead of holding them

After GONZBD-118 each connection still held one whole article (a presized
buffer from the pool) from the socket to the disk. This change holds a read
buffer per connection and a small bounded set of chunk copies instead.

### Design

- `yenc.Stream` (internal/yenc/stream.go) decodes the raw NNTP body in place
  as chunks arrive, through `rapidyenc_decode_incremental` (raw mode: dot
  unstuffing, stops at `\r\n=y` and at `\r\n.\r\n`; one cgo call per chunk,
  which also returns the chunk CRC32 and the running CRC32). It finds
  `=ybegin`/`=ypart` (also when a chunk ends inside the tag or line), hands
  decoded chunks to a `Handler`, parses `=yend` and finally checks size and
  CRC32 with the same rules as `DecodeArticle` (`Result`). After any error
  (header, handler, more data than declared) it only drains to the article
  end, so the connection stays in step.
- `nntp`: `Pool.BodyStream` / `Conn.BodyStream` (`dl.StreamFetcher`). The
  connection's reader goroutine feeds the socket bytes to the decoder
  (`reader.readStream`); the decoder says where the article ends, bytes after
  that stay in the read buffer for the next pipelined reply
  (`TestReadStreamLeavesNextReply`, `TestPoolBodyStreamPipelined`). `Body`
  stays for the diagnose and bench callers; the engine falls back to it for
  fetchers without `BodyStream` (`Engine.feedBuffered`).
- engine (internal/engine/stream.go): per chunk, `segWriter.Data` copies the
  decoded bytes into a chunk buffer (the size of a read) and queues it for the
  job's 4 writers (queue depth 16), which keep the GONZBD-112 flush priority
  and write at `begin-1 + decoded so far`. The queue is the backpressure: a
  slow disk stalls the connections after a few chunks, not after articles. A
  write straight from the connection goroutine (no queue) was measured too
  and is slower (below). The segment's memory budget share is one chunk
  (`min(declared, streamHold)`), `addBuffered` counts chunks in flight.
- Correctness. Bytes are written before the article is verified, so: a
  segment is marked done, counted as `covered`, fed to the inline PAR2
  verifier and checkpointed only after size and CRC32 matched
  (`TestStreamedCRCMismatchRefetched`, `TestStreamedBadArticleNeverCounted`).
  Inline PAR2 gets `(offset, length, crc)` pieces (`Inline.FeedCRCByName`,
  chunks are cut at slice boundaries where the bytes are, a piece crossing a
  slice or overlapping earlier bytes is ignored, which leaves the slice
  incomplete for the full verify). A bad article's range holds garbage until a
  refetch overwrites it; the bitmap, never the file, tells resume and publish
  what is complete, and the post-processing verify (MD5) sees garbage as a
  damaged block. A damaged `=ypart` header could now write over another
  article's verified data, which the buffered path could not, so a segment
  claims its byte range before writing and a range that overlaps another
  segment's is rejected (`TestStreamedPartRangeCannotOverwriteAnotherPart`).
  ENOSPC mid-article puts the segment back (`TestStreamedENOSPCMidArticle`).
- Known behaviour change: bodies whose lines end in bare LF (not what NNTP
  servers send) are no longer normalised; the raw decoder looks for CRLF
  sequences, so such an article fails its CRC or runs into the 64 MiB body
  limit instead of decoding. Segments restored from a checkpoint have no
  recorded range, so they are not protected by the claim check.

### Read buffer size (measured)

The per-connection read buffer is also the read size, and on a fast loopback
smaller reads cost system time and wall time. `gonzbd bench -scenario healthy
-size 1GiB`, 20 connections, linux/arm64 in the Docker VM, three alternating
runs each, with the direct-write variant (no writer queue):

| read buffer                   | wall (median) | cpu user + sys |
| ----------------------------- | ------------- | -------------- |
| 32 KiB                        | 0.61 s        | 0.33 + 0.64 s  |
| 64 KiB                        | 0.44 s        | 0.31 + 0.53 s  |
| 128 KiB                       | 0.34 s        | 0.30 + 0.45 s  |
| 256 KiB                       | 0.31 s        | 0.29 + 0.44 s  |
| before (whole-article buffer) | 0.25 s        | 0.39 + 0.36 s  |

On macOS a 16 KiB buffer needed 5.4 s of system time and 0.85 s wall. With the
writer queue, 64 KiB gave about +30 percent wall, 128 KiB +9 to +19 percent,
256 KiB +7 percent against the before binary. 128 KiB is the chosen size: it
costs 2.5 MiB for 20 connections, 256 KiB would cost 5 MiB. This deviates from
the 64 KiB in the story, which is measurably slow here.

### Results

Same harness change for before and after (`internal/bench`): the heap baseline
is now taken before the engine starts and the heap sampler starts after that
GC. Before, the baseline GC ran with the download already under way (it
included about 10 MiB of article buffers, which made the "above corpus"
figure of the old rows look 10 MiB better than it was) and the sampler could
catch the setup garbage. "before" is c2c02b1 with the same harness patch.
Median [min-max] of alternating runs, `-size 1GiB`, 20 connections.

macOS arm64 (the host of the sections above), 8 runs each:

| scenario                            |        | wall ms          | user + sys s | peak RSS MiB | heap in use peak MiB | heap above corpus MiB | allocated MiB |
| ----------------------------------- | ------ | ---------------- | ------------ | ------------ | -------------------- | --------------------- | ------------- |
| healthy                             | before | 363 [351-451]    | 0.39 + 0.45  | 50.9         | 29.9                 | 22.1                  | 24.9          |
|                                     | after  | 370 [346-420]    | 0.36 + 0.61  | 44.0         | 21.1                 | 13.4                  | 17.0          |
| healthy, `-depth 4`                 | before | 360 [336-371]    | 0.39 + 0.44  | 74.6         | 54.0                 | 46.4                  | 46.9          |
|                                     | after  | 354 [330-366]    | 0.36 + 0.57  | 44.4         | 22.1                 | 14.4                  | 17.6          |
| healthy, `-latency 80ms -depth 4`   | before | 2936 [2901-2951] | 0.68 + 0.65  | 76.6         | 55.6                 | 47.9                  | 49.0          |
|                                     | after  | 2948 [2911-2971] | 0.62 + 0.84  | 45.2         | 23.4                 | 15.7                  | 18.9          |
| missing, 2 servers, `-missing 0.05` | before | 373 [355-391]    | 0.39 + 0.45  | 53.7         | 33.2                 | 25.6                  | 28.4          |
|                                     | after  | 384 [355-396]    | 0.36 + 0.63  | 46.5         | 25.3                 | 17.5                  | 19.7          |

linux/arm64 in the Docker VM (4 to 8 runs each; noisy host, wall figures move
10 percent between sessions):

| scenario                     |        | wall ms       | user + sys s | peak RSS MiB | heap in use peak MiB | heap above corpus MiB |
| ---------------------------- | ------ | ------------- | ------------ | ------------ | -------------------- | --------------------- |
| healthy (8 runs)             | before | 246 [231-285] | 0.40 + 0.37  | 53.7         | 29.8                 | 22.2                  |
|                              | after  | 291 [285-326] | 0.36 + 0.45  | 45.5         | 22.0                 | 14.3                  |
| `-depth 4` (4)               | before | 251 [231-261] | 0.40 + 0.36  | 76.8         | 52.7                 | 45.1                  |
|                              | after  | 291 [276-311] | 0.36 + 0.48  | 47.8         | 22.1                 | 14.5                  |
| `-latency 80ms -depth 4` (3) | before | 2900          | 0.50 + 0.48  | 78.1         | 54.5                 | 46.9                  |
|                              | after  | 2901          | 0.44 + 0.58  | 45.6         | 23.1                 | 15.5                  |
| missing, 2 servers (4)       | before | 236 [230-256] | 0.41 + 0.34  | 56.0         | 33.1                 | 25.4                  |
|                              | after  | 286 [281-295] | 0.36 + 0.44  | 49.9         | 25.3                 | 17.6                  |

Reading: the heap in use peak falls by 8 to 32 MiB (healthy 29.9 to 21.1) and
no longer depends on the pipeline depth (depth 4 held 54 MiB before, 22 now).
Wall time is unchanged on macOS and within the 80 ms-latency runs, which are
latency bound; on the linux/arm64 VM with an unthrottled loopback server it is
about 18 percent longer (the connection now does read, decode and a queue
handoff per 128 KiB instead of one handoff per article), and system CPU is
higher. That is above the 5 percent that was asked for and is not claimed as
a trade worth making; real providers deliver a few MB/s per connection,
where the wait for the network, not this, sets the rate, but that was not
measured here. The remaining 13 to 14 MiB above the corpus is not article
data: it is garbage the collector has not yet freed (17 MiB allocated per
GiB, mostly per-article bookkeeping and the NZB) plus the connection buffers
(2.5 MiB), the chunk queue (2 MiB) and per-segment state. The idle container
figure is unchanged.

Not measured: the 8-core ARM64 node with eMMC storage, real article sizes, a slow
disk with the chunk queue full.

### GONZBD-121 follow-up: zero-copy handoff, wall time recovered

The first version copied each decoded chunk into a second buffer for a pool of
4 writers sharing one queue, and was 18 percent slower on linux/arm64. Changes,
each measured in the Docker VM (linux/arm64) with 8 to 16 alternating runs
against c2c02b1 (same harness patch):

1. Zero copy. A connection reads into a pooled `dl.Chunk`; `yenc.Stream`
   decodes in place; the writer queue takes that buffer (`OwnedDecoder`:
   `FeedOwned` keeps it, the reader copies the bytes that follow the article
   out into a fresh chunk, then `Handoff` queues it) and the writer returns it
   to the pool. The bytes after the article must be copied before the hand-off,
   since the writer may reuse the buffer at once; `TestReadStreamOwnedBuffers`
   scribbles over the buffer at hand-off to check that.
2. Writers. Four writers on one queue were slower than one: they contend for
   the file lock. Chunks are now sharded by file (file index modulo writers),
   so a file has one writer and two writers never share a file; 2 writers and
   2 queued chunks each. The handoff count did not turn out to be the cost:
   `strace -c -f` for 256 MiB gives futex 5613 (c2c02b1) and 5645 (now),
   read 3750 and 4384, pwrite64 1055 and 2461, epoll_pwait 982 and 1899, all
   syscalls 20.7k and 23.1k. So batching hand-offs per article would change
   little (the futex calls per article are the same); the extra pwrite64s are
   the smaller writes (about 192 KiB instead of one per article), which a
   `pwritev` of adjacent chunks could merge. That was not done.
3. Chunk size, with the sharded writers (2 writers, queue 2), 8 runs each:

| chunk (read buffer) | wall median ms | vs before | heap in use peak MiB | heap above corpus MiB | alloc MiB |
| ------------------- | -------------- | --------- | -------------------- | --------------------- | --------- |
| before (c2c02b1)    | 246            |           | 29.1                 | 21.5                  | 23.5      |
| 64 KiB              | 268            | +9%       | 16.8                 | 9.2                   | 10.6      |
| 96 KiB              | 261            | +6%       | 18.6                 | 10.9                  | 11.5      |
| 128 KiB             | 266            | +8%       | 19.5                 | 11.9                  | 12.4      |
| 192 KiB             | 249            | +1%       | 20.0                 | 12.3                  | 14.1      |
| 256 KiB             | 246            | 0%        | 20.8                 | 13.1                  | 16.0      |

The same session's other layouts (all 256 KiB unless noted, 8 runs):
4 writers on one queue of 8: 261 ms (+12%) and 24.1 MiB; 4 writers on one
queue of 4: 254 ms (+9%) and 21.6 MiB; one writer, queue 4: +2% and +5% in two
sessions and 20.8 MiB; copies (the first version) at 128 KiB: 283 ms (+21%) and
21.4 MiB.

The session-to-session spread of the "before" binary in this VM is 226 to 246 ms
median, so a single table is good for about plus or minus 4 percent. Final
choice: 192 KiB chunks, 2 sharded writers, 2 queued chunks each. Final
comparison, linux/arm64 VM, medians [min-max]:

| scenario (runs)                         |        | wall ms         | user + sys s | peak RSS MiB | heap in use peak MiB | heap above corpus MiB |
| --------------------------------------- | ------ | --------------- | ------------ | ------------ | -------------------- | --------------------- |
| healthy (16)                            | before | 230.5 [220-271] | 0.39 + 0.35  | 53.6         | 29.7                 | 22.0                  |
|                                         | after  | 243 [236-690]   | 0.31 + 0.32  | 45.2         | 21.3                 | 13.6                  |
| healthy, 12 runs in another session     | before | 238.5           | 0.39 + 0.35  | 53.6         | 30.2                 | 22.5                  |
|                                         | after  | 256             | 0.32 + 0.34  | 45.1         | 21.5                 | 13.9                  |
| `-depth 4` (8)                          | before | 246 [231-305]   | 0.40 + 0.35  | 76.9         | 52.9                 | 45.3                  |
|                                         | after  | 253 [245-376]   | 0.30 + 0.37  | 46.7         | 22.3                 | 14.7                  |
| `-latency 80ms -depth 4` (3)            | before | 2891            | 0.53 + 0.47  | 78.1         | 53.9                 | 46.1                  |
|                                         | after  | 2900            | 0.43 + 0.49  | 47.1         | 22.6                 | 15.0                  |
| missing, 2 servers, `-missing 0.05` (8) | before | 233 [225-266]   | 0.40 + 0.37  | 56.6         | 33.7                 | 26.1                  |
|                                         | after  | 244 [241-261]   | 0.33 + 0.34  | 50.0         | 26.5                 | 18.8                  |

Where the remaining 3 to 7 percent of wall goes: user CPU fell 20 percent and
system CPU is equal or lower (0.32 against 0.35 s), so the time is not CPU. A
healthy download here is 4 GB/s through loopback, and the old path read up to
400 KB at a time into one buffer; a connection now reads at most one chunk,
so it makes about 17 percent more reads, 2.3 times as many writes and about 1.9
times as many epoll wake-ups per GiB (strace above), each a scheduling round
trip with the server process. Larger chunks trade that against heap: the
curve above is the whole trade (about 1 MiB of heap per 50 KiB of chunk for 20
connections, 0 to 9 percent of wall). The latency-bound runs are unchanged.
The heap above the corpus is still 13 to 15 MiB, of which about 5 MiB are
chunk buffers (20 connections, queues, writers) and the rest garbage waiting
for the next collection (17.6 MiB allocated per GiB, mostly per-article
bookkeeping and the NZB) and per-segment state.
