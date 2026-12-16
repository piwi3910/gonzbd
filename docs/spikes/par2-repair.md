# PAR2 repair: time, CPU and peak memory baseline

> **Historical record.** This page records an investigation as it stood when it
> was written. The code, defaults and numbers may have changed since; it is kept
> as the evidence behind a decision and is not updated. For current behaviour see
> [Architecture](../architecture.md) and [Configuration](../configuration.md); for
> current benchmark results see [Benchmark results](../performance.md).

Evidence for GONZBD-45 criterion 2 (repair time, CPU and memory benchmarked
on amd64 and arm64, recorded as a baseline, with par2cmdline-turbo run once
as a reference point). The harness is described in
`docs/spikes/benchmarks.md`.

> **What these numbers are.** Synthetic data (random bytes), a synthetic
> loopback NNTP server, one developer laptop that other sessions were using,
> and shared CI runners. They show where gonzbd's own repair code stands and
> serve as a regression baseline. They are not speed claims (AGENTS.md,
> "Performance claims"). The par2cmdline-turbo run is a single reference
> point on one machine: that binary is never part of gonzbd or its image.

## What is measured

Two complementary measurements, both over the same kind of set (4 or 8 random
files, 256 KiB slices, recovery volumes sized above the damage):

1. `go test -bench Repair ./internal/par2` (`BenchmarkRepair`): parse, verify
   and repair of a damaged set on disk, in-process, once with `gf16.Best` (what
   gonzbd uses) and once with `gf16.Reference` (portable C) as the "no SIMD"
   floor. Damage overwrites whole slices at random positions (5% or 10% of all
   slices). `MB/s` counts the protected data, so a 5% and a 10% case are
   comparable only through `ns/op`. `peak-heap-B` is the highest Go heap in use
   sampled every 5 ms during the repair; the recovery buffers are on the Go
   heap, bounded by `RepairOptions.MemoryLimit` (128 MiB). CI's Benchmarks step
   runs it on `ubuntu-24.04` (amd64) and `ubuntu-24.04-arm` (arm64) and
   publishes the lines in the job summary.
2. `gonzbd bench -scenario par2-repair`: a 256 MiB release with 5% (or 10%) of
   its data articles missing is fetched over loopback through the real NNTP
   pool and yEnc decoder, and verified and repaired in a **separate process**
   (`gonzbd bench -child-repair`), so the repair's CPU and peak RSS are its
   own. The download is a direct fetch-decode-write loop, not the engine (see
   `benchmarks.md`); it is reported apart and is not the subject here.

The "repair process" figures cover parse, verify, repair and a final verify
that confirms the set is whole. The `repair` line alone is the reconstruction.

## Results: Apple M5 Max (arm64), measured locally

MacBook Pro Mac17,6, Apple M5 Max (18 cores), 48 GiB, macOS 26, Go 1.27.2,
cgo. The machine was **under load**: other sessions were building and testing
(load average 2-5 during the runs), so absolute times are pessimistic and
noisy. Kernel `best` here is `neon-clmul-sha3`.

`BenchmarkRepair` (from the saved baseline, `GOFLAGS=-p=1 procoder bench`):

| Set     | Damage | Kernel    | ns/op   | MB/s  | cpu-s/op | peak heap |
| ------- | ------ | --------- | ------- | ----- | -------- | --------- |
| 64 MiB  | 5%     | best      | 380 ms  | 176.7 | 0.382    | 5.5 MiB   |
| 64 MiB  | 5%     | reference | 707 ms  | 94.9  | 0.710    | 5.5 MiB   |
| 64 MiB  | 10%    | best      | 413 ms  | 162.5 | 0.415    | 8.8 MiB   |
| 64 MiB  | 10%    | reference | 1099 ms | 61.1  | 1.101    | 8.8 MiB   |
| 256 MiB | 5%     | best      | 1923 ms | 139.6 | 1.918    | 15.5 MiB  |
| 256 MiB | 10%    | best      | 2482 ms | 108.1 | 2.487    | 28.2 MiB  |

`gonzbd bench -scenario par2-repair` (256 MiB, 1024 slices, repair process
alone):

| Missing articles | Bad slices  | Recovery | Kernel    | verify | repair  | re-verify | CPU (all) | peak RSS |
| ---------------- | ----------- | -------- | --------- | ------ | ------- | --------- | --------- | -------- |
| 5% (35)          | 88 (8.6%)   | 17%      | best      | 0.62 s | 1.63 s  | 0.60 s    | 2.88 s    | 42.6 MiB |
| 5% (35)          | 88 (8.6%)   | 17%      | reference | 0.61 s | 10.94 s | 0.61 s    | 12.19 s   | 42.5 MiB |
| 10% (70)         | 172 (16.8%) | 32%      | best      | 0.65 s | 2.72 s  | 0.64 s    | 4.06 s    | 63.6 MiB |
| 10% (70)         | 172 (16.8%) | 32%      | reference | 0.63 s | 20.59 s | 0.64 s    | 21.69 s   | 63.9 MiB |

Observations (these describe this machine and this corpus only):

- Repair is single-threaded: CPU seconds equal wall seconds. gonzbd does not
  parallelise verification or repair yet.
- The vector kernel is 6-8x faster than the portable reference at 256 MiB
  (`reference` here is the C fallback, not a naive loop).
- Peak RSS stays at 43-64 MiB for a 256 MiB set: working memory scales with the
  number of bad slices, not with the set size.
- Verify (MD5 plus CRC32 per slice) costs about 0.6 s per 256 MiB, also
  single-threaded, and runs twice in this measurement (before and after repair).

## Results: CI runners

Filled from the first CI run of this branch (`BenchmarkRepair` lines in each
job's summary and in `bench.txt`; the `par2-repair` run in the same summary).
Shared runners: a trend, not a capability.

| Runner (arch)            | Benchmark                                         | Result     |
| ------------------------ | ------------------------------------------------- | ---------- |
| ubuntu-24.04 (amd64)     | `BenchmarkRepair/*`                               | pending CI |
| ubuntu-24.04 (amd64)     | `gonzbd bench -scenario par2-repair -size 128MiB` | pending CI |
| ubuntu-24.04-arm (arm64) | `BenchmarkRepair/*`                               | pending CI |
| ubuntu-24.04-arm (arm64) | `gonzbd bench -scenario par2-repair -size 128MiB` | pending CI |

## Reference point: par2cmdline-turbo (one-off, not shipped)

`par2cmdline-turbo` 1.5.0 (the release binary for macOS arm64, downloaded from
the project's GitHub release into a scratch directory; there is no Homebrew
formula for it) and plain `par2cmdline` 2.0.0 (`brew install par2`) repaired
a copy of the exact damaged set of the 5% run above (the set `gonzbd bench
-keep` saves in `damaged/`: 88 bad slices of 1024, 17% recovery), same
machine, same load conditions, `/usr/bin/time -l`, three runs each. gonzbd's
row is `gonzbd bench -child-repair` on the same set, which includes the
re-verify after repair.

| Tool                              | Wall (3 runs)        | User + sys CPU | Peak RSS |
| --------------------------------- | -------------------- | -------------- | -------- |
| gonzbd (`best`, 1 thread)         | 3.27 / 3.00 / 3.00 s | 3.2 / 3.0 s    | 42.5 MiB |
| par2cmdline-turbo 1.5.0 (default) | 0.70 / 0.67 / 0.73 s | 2.0 / 1.9 s    | 35.2 MiB |
| par2cmdline-turbo 1.5.0 (`-t1`)   | 1.27 / 1.20 / 1.23 s | 1.8 / 1.8 s    | 34.2 MiB |
| par2cmdline 2.0.0 (default)       | 0.61 / 0.57 / 0.61 s | 5.7 / 5.6 s    | 45.1 MiB |

Reading it honestly: on this set, with one thread each, par2cmdline-turbo is
about 2.4x faster than gonzbd end to end (1.2 s against 3.0 s; about 2x if
gonzbd's extra re-verify, 0.6 s, is discounted), and with its default threads
it finishes in a quarter of gonzbd's wall time at lower CPU. Memory is in the
same range (gonzbd 43 MiB, turbo 34-35 MiB, par2cmdline 45 MiB). The gap is not
in the GF(2^16) kernel alone: gonzbd spends 0.6 s in each of two verify passes
that run single-threaded. These figures show repair and verify as the places
to look if repair time matters; they say nothing about the other tools'
behaviour on other data or hardware. GONZBD-97 owns the comparative runs.

## Reproducing

```
go test -run '^$' -bench Repair -benchtime 2s ./internal/par2
make build
bin/gonzbd bench -scenario par2-repair -missing 0.05            # 256 MiB, kernel best
bin/gonzbd bench -scenario par2-repair -missing 0.05 -kernel reference
bin/gonzbd bench -scenario par2-repair -keep                    # prints the kept directory
/usr/bin/time -l par2 r -q <kept>/damaged/gonzbd.bench.par2     # on a copy of damaged/
```

The corpus is deterministic in `-seed`; the kept set repairs in place, so copy
`damaged/` first when running more than one tool.
