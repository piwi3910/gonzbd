# Plain-download CPU profile on arm64

> **Historical record.** This page records an investigation as it stood when it
> was written. The code, defaults and numbers may have changed since; it is kept
> as the evidence behind a decision and is not updated. For current behaviour see
> [Architecture](../architecture.md) and [Configuration](../configuration.md); for
> current benchmark results see [Benchmark results](../performance.md).

Evidence for GONZBD-111. The comparison run on the RK3588 lab node (4x A76 +
4x A55, eMMC) showed gonzbd using about as much CPU per byte as the other
client in the healthy scenario. This spike profiles gonzbd's own CPU in that
scenario on arm64, removes the largest avoidable cost, and records the before
and after.

> **What these numbers are.** gonzbd's client side only (the synthetic NNTP
> server runs in a child process), on the two machines below, which are not
> the RK3588 node. They show where CPU goes per byte and how much two changes
> save on those machines. They are not provider numbers and not a throughput
> claim for any other hardware; the RK3588 re-measurement is a follow-up.

## Hardware and method

| Run      | Machine                                                                                                 |
| -------- | ------------------------------------------------------------------------------------------------------- |
| `darwin` | Apple M5 Max (18 cores), macOS 26.7, Go 1.27.2 native, loopback TCP, temp dir on APFS                   |
| `linux`  | the same machine, `golang:1.27-bookworm` (linux/arm64) in Docker Desktop, kernel `7.0.14-linuxkit` (VM) |

Both use the healthy preset (1 server, 20 connections, depth 1, 10 files,
512 MiB, no PAR2, no verify pass) through `BenchmarkHealthyDownloadClient`
in `internal/bench`. The corpus is served by `gonzbd bench -child-server`, so
CPU, allocations and profiles are the download client's alone. `ns/op`
is the download phase of the fastest iteration; `cpu-s/op` is the process CPU
(user + system) of that iteration.

Reproduce (profiles and binaries stay out of the repository):

```sh
go build -o /tmp/gonzbd ./cmd/gonzbd
GONZBD_BENCH_BIN=/tmp/gonzbd go test ./internal/bench -run '^$' \
    -bench HealthyDownloadClient -benchtime 4x -count 8 \
    -cpuprofile cpu.out -memprofile mem.out -o bench.test
go tool pprof -top -nodecount=30 bench.test cpu.out

# linux/arm64 on a mac with Docker Desktop
docker run --rm -v "$PWD":/src:ro -v /tmp/out:/out -w /src golang:1.27-bookworm sh -c \
  'go build -buildvcs=false -o /out/gonzbd ./cmd/gonzbd &&
   GONZBD_BENCH_BIN=/out/gonzbd go test -buildvcs=false ./internal/bench -run "^\$" \
   -bench HealthyDownloadClient -benchtime 4x -count 8'

# the two pieces on their own
go test ./internal/yenc -run '^$' -bench DecodeArticle/rapidyenc -count 8
go test ./internal/nntp -run '^$' -bench ReadBody -count 8
```

Compare before and after with `benchstat` on the saved output of each tree.

## Where the CPU went (linux/arm64, before)

Top of the CPU profile, 12 iterations of the download (total 6.61 s samples):

| flat  | flat% | entry                       | what it is                                                              |
| ----- | ----- | --------------------------- | ----------------------------------------------------------------------- |
| 2.11s | 31.9% | `syscall.Syscall6`          | socket reads (0.57 s), file `pwrite` (1.18 s), request writes           |
| 1.61s | 24.4% | `runtime.cgocall`           | rapidyenc decode and CRC (1.51 s); one pass, CRC is not computed twice  |
| 1.06s | 16.0% | `bytealg.IndexByteString`   | line scanning: `ReadSlice` in `readBody` (1.09 s cum) and `yenc.locate` |
| 0.22s | 3.3%  | `bufio.(*Reader).ReadSlice` | per-line call overhead                                                  |
| 0.17s | 2.6%  | `runtime.memmove`           | copy from the bufio buffer into the article buffer                      |

Two of the entries are avoidable per-line work done on every article:

1. `nntp.(*reader).readBody` called `ReadSlice`, checked for dot-stuffing and
   appended the line and a CRLF for each of the ~3000 lines of a 390 KB
   article: 1.57 s cum (23.8%), of which only 0.57 s is the socket read.
2. `yenc.locate` found the `=yend` line with
   `bytes.Index(body, "\n=yend")`. The first byte of the needle is `\n`, so
   `bytes.Index` stopped at every line end of the article, a second walk over
   all data lines: 0.62 s cum (9.4%) on a line that is in the last 100
   bytes.

Not a cost here: CRC (done once, inside the decode call), per-article
allocation (the article and decode buffers are reused; `readBody`'s buffer
growth is a one-time 20 workers x one article), GC and lock contention (no
entry above 0.3%). The decode call and the syscalls are the floor of this
design: about 55% of the profile.

On darwin the same profile is dominated by loopback syscalls (`write` of the
request 77 us each, `read`, `pwrite`), which hides the line scanning; the
Linux profile is the one to read for CPU per byte.

## What changed

1. `internal/yenc/decode.go`, new `indexYend`, used by `locate`: look for
   `\n=yend` in the last 512 bytes first and walk the data section only when
   the tail has no `=yend` line (trailing junk lines). For a body with more
   than one `\n=yend` line the first one inside the tail wins instead of the
   first one in the body; such a body is malformed and was rejected by the
   size or CRC check before, and still is.
2. `internal/nntp/reader.go`, `readBody` plus new `plainLines`: copy all the
   buffered lines that need no rewriting in one `append` instead of one line
   at a time. A chunk ends before the first line that starts with `.`
   (dot-stuffing, the terminator) and before a partial line, and is used
   only when LF and CR counts are equal (CRLF framing; yEnc data has no raw
   CR or LF). Anything else, and the lines around a `.`, go through the
   previous per-line code. Output for CRLF bodies is byte-identical;
   `TestReadBodyMatchesLineReference` checks equality with the per-line
   parse on random bodies with dot-stuffed lines, bare LF and empty lines
   at 1 to 4096 bytes per read.

Neither change touches `internal/engine`, the queues, buffer ownership or
the backpressure design.

## Results

benchstat, count 8 (end-to-end: two rounds of 4, old and new alternating).
"Old" is `origin/main` at 2961fe3 with only the benchmark added.

| Benchmark (metric)                              | machine | before   | after    | delta      |
| ----------------------------------------------- | ------- | -------- | -------- | ---------- |
| `HealthyDownloadClient` cpu-s/op, 512 MiB       | linux   | 0.399    | 0.358    | -10.3%     |
| `HealthyDownloadClient` cpu-s/op, 512 MiB       | darwin  | 0.435    | 0.396    | -8.9%      |
| `HealthyDownloadClient` B/op                    | linux   | 73.8 MiB | 71.4 MiB | -3.3%      |
| `HealthyDownloadClient` ns/op (wall)            | linux   | 205 ms   | 197 ms   | ~ (p=0.08) |
| `DecodeArticle/rapidyenc` ns/op, 750 KB article | linux   | 153.5 us | 106.3 us | -30.8%     |
| `DecodeArticle/rapidyenc` ns/op, 750 KB article | darwin  | 148.4 us | 99.0 us  | -33.3%     |
| `ReadBody` ns/op, 390 KB article                | linux   | 48.6 us  | 42.6 us  | -12.3%     |
| `ReadBody` ns/op, 390 KB article                | darwin  | 41.8 us  | 38.7 us  | -7.6%      |

The wall-clock change is within noise: the child server and the 20 download
workers saturate the VM before the client's CPU does, so the gain shows as
CPU per byte, which is what a CPU-bound node (A55 cores, eMMC) spends.

After profile (linux/arm64, 12 iterations): `IndexByteString` 1.06 s to
0.47 s (now the hunt for `.` in `plainLines`), `yenc.locate` 0.65 s cum to
0.04 s, `ReadSlice` 1.14 s cum to 0.37 s (the per-buffer refill that is
left, which includes the socket read), `CountString` (the CRLF check) 0.31 s
added, `readBody` 1.57 s cum to 1.47 s, total samples 6.61 s to 6.27 s. Most
of the saving is `locate`; the `readBody` change is the smaller one.

## Found, not fixed

- Request write per article at depth 1: one small `write` syscall and one
  wake-up per article (77 us each on darwin loopback). Pipelining depth is
  an adaptive-tuning decision, not changed here.
- `readBody` still copies every byte twice before decode (kernel to the
  bufio buffer to the article buffer). Reading straight into the article
  buffer needs the dot and CRLF handling to move into the decoder.
- The CRLF check in `plainLines` costs two counting passes; a combined
  count or a decoder that accepts raw bodies would remove one.
- The RK3588 node has not run these changes; re-run
  `BenchmarkHealthyDownloadClient` there before drawing conclusions about
  A55 cores.
