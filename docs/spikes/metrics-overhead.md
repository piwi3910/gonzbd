# Telemetry collection overhead

> **Historical record.** This page records an investigation as it stood when it
> was written. The code, defaults and numbers may have changed since; it is kept
> as the evidence behind a decision and is not updated. For current behaviour see
> [Architecture](../architecture.md) and [Configuration](../configuration.md); for
> current benchmark results see [Benchmark results](../performance.md).

Evidence for GONZBD-81.2: collection must cost less than 2% CPU on the
healthy-download benchmark. The metrics themselves are described in
[../metrics.md](../metrics.md).

> **What these numbers are.** `gonzbd bench` against a synthetic NNTP server on
> loopback, on one developer laptop that was otherwise quiet. They measure
> what telemetry adds to gonzbd's own CPU. They are not provider numbers and
> not a speed claim (AGENTS.md, "Performance claims").

## What is being compared

The healthy scenario (6 GiB, 10 files, 1 server, 20 connections, depth 1,
servers in a child process so the CPU is gonzbd's alone) in three modes:

| Mode     | What runs                                                                                                                                                 |
| -------- | --------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `off`    | `-no-metrics`: engine and pool counters are no-ops, no sampler. The baseline.                                                                             |
| `on`     | what `gonzbd serve` runs: all counters, process/engine/server collectors, a sampler digesting them every **2 s**, and a Prometheus text scrape every 2 s. |
| `stress` | as `on`, but sampler and scrape every **100 ms** (20 times the production rate).                                                                          |

What the hot path pays when collection is on, per article: about ten atomic
adds (articles, decoded bytes, write queue depth, network bytes, request
count and latency bucket, sum and count), four `time.Now()` pairs (fetch,
decode, file write, plus one per checkpoint) and no allocation. Everything
else is read at sample time. The `off` mode skips all of it.

## Method

`internal/bench/overhead.sh ./bin/gonzbd 11` runs the three modes in turn, 11
times (33 runs), one fresh process each, so drift (thermal state, other
load) hits all modes alike. The raw rows are in
[data/metrics-overhead.tsv](data/metrics-overhead.tsv). CPU is
`getrusage(RUSAGE_SELF)` user + system over the download phase.

Go benchmark for the same comparison (in-process server, so absolute CPU
includes the synthetic server; compare the three sub-benchmarks with
benchstat): `go test ./internal/bench -run '^$' -bench HealthyDownloadMetrics -count 10`.

Hardware: Apple M5 Max, 18 cores (GOMAXPROCS 18), 48 GiB RAM, macOS 26.7.2
(Darwin 25.6.0), arm64, Go 1.27.2, loopback networking.

## Result

Medians of 11 runs per mode:

| Mode     | Wall   | Decoded   | User CPU | System CPU | Total CPU | Total CPU vs `off`                            |
| -------- | ------ | --------- | -------- | ---------- | --------- | --------------------------------------------- |
| `off`    | 2.40 s | 2687 MB/s | 2.687 s  | 2.389 s    | 5.083 s   | -                                             |
| `on`     | 2.37 s | 2718 MB/s | 2.710 s  | 2.397 s    | 5.164 s   | +1.6% median, +0.5% mean, -0.3% paired median |
| `stress` | 2.45 s | 2628 MB/s | 2.710 s  | 2.406 s    | 5.115 s   | +0.6% median, 0.0% mean, -0.1% paired median  |

User CPU, the part the counters and collectors can add to, is the stable
signal: `on` is **+0.9%** (median and paired median; mean +1.2%) and
`stress` +0.9% (mean +0.5%) over `off`. System CPU is dominated by socket
and scheduler noise (run-to-run spread of about 9% between pairs) and shows
no difference outside that noise. Total CPU has a pair-to-pair standard
deviation of 3.8% (`on`) and 4.7% (`stress`), larger than any effect, so its
point estimates range from -0.3% to +1.6% depending on the statistic.

**Conclusion.** Collection at the production cadence costs about 0.9% of user
CPU, and total CPU is within 2% of the baseline on every statistic taken
(+1.6% worst, the median of unpaired totals). Running the sampler and a
scrape 20 times as often as production does not change that, which says the
cost sits in the per-article counters, not in the collectors. The measurement
cannot resolve a difference much below 1% of total CPU on this machine; it
supports "under 2%", not a more precise figure. Throughput was unchanged
within noise (medians 2687, 2718 and 2628 MB/s).

## Reproduce

```
make build
internal/bench/overhead.sh ./bin/gonzbd 11 > overhead.tsv      # SIZE=6GiB for the figures above
```
