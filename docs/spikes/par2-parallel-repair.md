# Parallel PAR2 repair (GONZBD-104)

> **Historical record.** This page records an investigation as it stood when it
> was written. The code, defaults and numbers may have changed since; it is kept
> as the evidence behind a decision and is not updated. For current behaviour see
> [Architecture](../architecture.md) and [Configuration](../configuration.md); for
> current benchmark results see [Benchmark results](../performance.md).

Repair used to run on one core: on the 8-core RK3588 comparison host it took
15.7 s against 7.5 s (SABnzbd) and 7.4 s (NZBGet), with 16 s of CPU
(`docs/benchmarks/notes.md`). This records the design, the profile that drove
it, and how repair scales with cores.

## Design

- **Split by byte range, not by output block.** `Repair` already processes the
  slice data in chunks of `MemoryLimit/(missing+3)` bytes. Each chunk is now cut
  into one contiguous byte range per worker. A worker, for its range only:
  reads the recovery data, reads every input slice, writes the intact data into
  the output file, multiplies every input into every recovery buffer, then
  computes and writes every missing slice. Workers touch disjoint parts of the
  recovery buffers and of the output files (`pread`/`pwrite`), so there are no
  locks in the hot path, and each range stays hot in cache across all inputs.
  One fork/join per chunk.
- **Memory is unchanged.** The recovery buffers are the same size; the shared
  source and accumulator buffers became per-worker buffers of
  `chunk/workers` each, so the total is the same. The worker count is capped so
  a range is at least 8 KiB.
- **Thread count.** `RepairOptions.Threads`; 0 means `runtime.GOMAXPROCS(0)`,
  1 runs inline on the caller. No `repair_threads` config option: `go.mod`
  declares go 1.27, and since Go 1.25 the runtime's default GOMAXPROCS follows
  the cgroup CPU quota on Linux (and tracks changes), so the container's limit
  already bounds the workers. The repair worker is a re-exec of the same binary
  and inherits the cgroup and environment. This was not exercised under a real
  cgroup quota on this macOS machine.
- **Kernel reentrancy.** The ParPar kernel's only scratch is `__thread` storage
  and per-call stack buffers (`internal/gf16/shim.c`); `gf16.Kernel` documents
  concurrent use as safe. `TestParallelRepair` runs under `-race`.
- **Shared readers.** The open-file cache is now mutex-protected; files beyond
  the 128-descriptor bound are opened for one read instead of flushing the cache.
- **Verification is parallel too** (profile below). `Verify` hashes the files of
  a set concurrently (bounded by GOMAXPROCS) and the post-repair check hashes the
  rebuilt files concurrently, using only the whole-file MD5.

## Profile findings

pprof of the 256 MiB, 10 % damage benchmark with the first, compute-only
parallel version at 8 threads: repair plateaued at about 315 MB/s (1.9 s at one
thread, 0.85 s at eight). The profile showed the remaining wall time was the
post-repair `checkFile`: a serial re-read of every rebuilt file computing the
per-slice MD5, the whole-file MD5 and CRC32, about 0.6 s per repair (read
syscalls dominate over MD5 on this host; md5 was the smaller share). Fix:
whole-file MD5 only (the slice checksums add nothing once the whole file
matches), files in parallel. Repair then scaled as below. Verify, which feeds
repair in the stage, hashes the same way and is now concurrent across files.

Known limit: a single file cannot be hashed in parallel (whole-file MD5 is
sequential), so a set with fewer files than cores is bounded by its largest file
in `Verify` and in the final check. The benchmark set has 4 files, which is why
verify+repair flattens past 4 cores; releases made of many archive volumes
scale further.

## Scaling

Hardware: Apple M5 Max, 18 cores (arm64, macOS), `gf16.Best` kernel (NEON).
This is a development laptop that other sessions were using, not the comparison
host. Load average before the runs: 5-13 (1 min); at the end of the series 5.
Benchmark: `go test -run xxx -bench RepairThreads -cpu 1,2,4,8,18 -count 3
-benchtime=3x ./internal/par2`: 256 MiB in 4 files, 256 KiB slices, 10 % of
slices damaged, 20 % recovery. MB/s counts the protected data (256 MiB); values
are the median of 3 runs (spread under 6 %, except where noted). "repair" times
`Repair` alone; "verify+repair" times `Verify` and `Repair`, as the repair stage
runs them.

| cores | repair MB/s | speedup | repair s | verify+repair MB/s | speedup | CPU s (repair) |
| ----: | ----------: | ------: | -------: | -----------------: | ------: | -------------: |
|     1 |         168 |    1.0x |     1.60 |              124.5 |    1.0x |           1.55 |
|     2 |         340 |    2.0x |     0.79 |              237.7 |    1.9x |           1.53 |
|     4 |         598 |    3.6x |     0.45 |                426 |    3.4x |           1.66 |
|     8 |         885 |    5.3x |     0.30 |                557 |    4.5x |           1.89 |
|    18 |         925 |    5.5x |     0.29 |                614 |    4.9x |           2.85 |

Before this change, with one thread and the serial final check, the same
benchmark measured about 138 MB/s (repair) and 108 MB/s (verify+repair)
(single run, higher load). Total CPU stays flat to 4 cores (work is only
divided); past 8 the extra threads add little (the 18 cores are not
identical, other sessions share the machine, and the 4-file set caps the
hashing), hence the plateau. The cause of the plateau was not isolated.

Not measured here: the comparison host (worker 24); that re-run is separate
(104.3).
