# Missing articles and the fallback server (GONZBD-115)

> **Historical record.** This page records an investigation as it stood when it
> was written. The code, defaults and numbers may have changed since; it is kept
> as the evidence behind a decision and is not updated. For current behaviour see
> [Architecture](../architecture.md) and [Configuration](../configuration.md); for
> current benchmark results see [Benchmark results](../performance.md).

In two A/B rounds of the comparison's `missing-fallback` scenario on an
8-core ARM lab node (10 files, 1 GiB, primary with 20 connections lacking 5%
of the articles, complete fallback with 20 connections) gonzbd took 15-20 s
and SABnzbd 8-14 s. The healthy scenario on the same node was within 10%.
This note records what was measured on a development machine, the cause that
reproduced and the change. The lab gap itself was not reproduced here; see
"What is not shown".

> **What these numbers are.** Synthetic data, a loopback NNTP server with a
> per-connection send cap, one Apple M5 Max laptop (18 cores, macOS, arm64)
> that other sessions were also using. They show the effect of one policy
> change on one scenario. They are not speed claims (AGENTS.md, "Performance
> claims"); no comparison with another client is made here.

## What was measured first

All with the real pipeline: `nntp.Pool` per server, `servers.Manager`,
`engine.Engine`, and the real `tuning.Tuner` (the reproduction is
`runMissing` in `internal/tuning/missing_fallback_test.go`).

1. **A 430 never stalls the pipeline.** `pconn.readLoop` pops the answered
   request and carries on with the next reply of the same connection; only a
   non-430/423 error code kills the connection. The health breaker records
   "no such article" as a success (`health.ok`), and the tuner counts it as
   neither an error nor goodput (`Counters.Failed` excludes it).
2. **No retry or backoff on a 430.** The engine settles the segment as
   `triedMissing` and routes it to the next server rank at once. Measured over
   the job below: the time from the primary's 430 to the first request of
   that article at the fallback was 4 ms on average, 60 ms at most, with the
   fallback not capacity-bound (700 MiB, loopback).
3. **Engine and pool alone are not the cause.** With the fallback given 2, 5,
   or 20 request slots in the engine alone, and with `gonzbd bench -scenario
missing-fallback` against `healthy` (1 GiB, depth 2, loopback), 5% missing
   cost 0-4% (0.37 s against 0.36 s).
4. **The tuner keeps the fallback at its start.** A fallback starts at
   `FallbackStart` = 2 connections and `policy` never raised it "while a
   primary serves work", whatever its own queue looked like. The fallback's
   share of the work is the missing articles, so with a per-connection speed
   limit or latency at the fallback provider two connections are a fixed
   ceiling on the missing share of the job, and the job ends when the
   fallback has drained its backlog.

## The reproduction

10 files, 200 MiB (365 kB articles), primary 20 connections allowed at
4 MB/s each, fallback 20 connections allowed at 0.4 MB/s each, 5% of the
primary's articles answered 430, tuner with a 2 s window, 500 ms ramp window
(`TestMissingArticlesFallBackPromptly`). Fallback connections are those the
tuner granted.

| Run                                     | Nothing missing | 5% missing | Over | Fallback connections (peak) | 430 to fallback request (mean / max) |
| --------------------------------------- | --------------- | ---------- | ---- | --------------------------- | ------------------------------------ |
| Before: fallback never raised           | 7.2 s           | 10.3 s     | +42% | 4 (after the primary ended) | 1.6 s / 3.2 s                        |
| After: fallback raised while it carries | 7.2 s           | 7.8 s      | +7%  | 20                          | 0.25 s / 1.0 s                       |

A larger variant (320 MiB, same caps) measured 11.2 s with nothing missing
against 16.7 s (+49%) before, and 11.6 s (+3%) after; the fallback sat at 2
connections the whole job before and at 20 from about 4.5 s after.

The delay is in the wait at the fallback, not in the primary's 430: the
articles queue behind a fallback that has too few connections for the share it
carries.

## The change

`internal/tuning` now reads the primaries' "no such article" counts
(`Counters.Missing`, fed from the server entries' existing missing counters).
While a primary answered one within the last ramp window and a fallback has
more queued than its connections can take (a window of real demand), the
fallback is no longer held at its start: after `ColdWindow` it jumps to the
most its ceiling and any shared account allowance allow, ahead of the other
ramp steps, and the jump is judged like a ramp step (undone when goodput did
not rise). Everything else is unchanged:

- A fallback next to primaries that have everything is still never raised
  while a primary serves (`TestTuningCoordination`, `TestFallbackCarryingMissingArticles`).
- Priority order: articles are still offered to the primary first; only the
  fallback's connection count changes.
- Connection ceilings, shared account allowances and the slot budget cap the
  jump as they cap any other change; the decision is recorded with its
  reason; no per-article telemetry was added.
- "No such article" is still never a connection failure.

## What is not shown

The lab gap was on an eMMC-bound ARM node where a 1 GiB job takes 11-17 s. On
this laptop the loopback job ends in 0.4 s and the disk is not a limit, so a
fallback with no per-connection cap is never the bottleneck at the lab's
sizes (147 missing articles, 54 MB). If the lab fallback is not capacity-bound
either, this change will not close the lab gap, and the next step is to run
`missing-fallback` on the node with `/api/v1/servers/{id}/tuning` sampled over
the job (the fallback's tuned connections, its decisions) and with a build
that stamps the 430-to-fallback delay as `runMissing` does. The A/B results
from the Sprint 10 run (disk-bound scenarios, fsync of the finished job) point
to a share of the gap that is storage, not fallback.

## Test sizing for slow runners

The first version of `TestMissingArticlesFallBackPromptly` (200 MiB, 365 kB
articles, 0.4 MB/s fallback connections, primary ramping from 4 connections)
measured +29% on a GitHub arm64 runner under `-race`. The extra time was
fixed cost, not the jump: the last missing article took 0.9 s alone on the
capped fallback, and the primary's own ramp varied by up to 20% between two
identical runs on 2 CPUs. The test now starts the primary at its ceiling (no
ramp to vary), uses 100 kB articles (0.25 s for the last one), and a
480 MiB job. With `GOMAXPROCS=2 go test -race` (Apple M5 Max, three runs):
7.15 / 7.14 / 7.06 s with nothing missing against 6.96 / 6.97 / 6.95 s with 5%
missing. With the change disabled the same test measured 7.13 s against
15.46 s.

## Lab run after the change (2026-12-12)

Raw data: `docs/benchmarks/runs/2026-12-12-arm64-emmc-sprint11/` (the ARM64 node
with eMMC storage, RK3588, eMMC; harness with per-job times and cgroup disk counters,
GONZBD-114). The same pod ran missing-fallback, concurrent and healthy, three
runs per client, first at ecb1972 (before this change) and then at 31ded95.

- **missing-fallback, median wall time:** gonzbd 4.9 s before and 4.9 s after;
  SABnzbd 4.5 s and 4.6 s; NZBGet 6.1 s and 6.4 s. On this run gonzbd took
  about 9% longer than SABnzbd, against 41% in the Sprint 10 report, where the
  same job took 12-17 s for every client. The fallback in this scenario is not
  capacity-bound, so the change made no difference here, as expected above.
- **Disk:** by the time each client reported the job complete, gonzbd had
  written 1074 MB to the block device in every run (the whole job, because it
  fsyncs before publishing), SABnzbd 735-904 MB and NZBGet 901-920 MB. When
  the eMMC slows down for sustained writes, the data a client has not yet
  written when it reports completion is time gonzbd pays and the others do
  not. That accounts for the larger gap in the slower Sprint 10 run.
- The node's disk slowed during this run as well: healthy took 8.5-10.8 s for
  all clients in the first round and 25-39 s later.
