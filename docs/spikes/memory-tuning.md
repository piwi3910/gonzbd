# Memory budget, pipeline depth and connection tuning

> **Historical record.** This page records an investigation as it stood when it
> was written. The code, defaults and numbers may have changed since; it is kept
> as the evidence behind a decision and is not updated. For current behaviour see
> [Architecture](../architecture.md) and [Configuration](../configuration.md); for
> current benchmark results see [Benchmark results](../performance.md).

Spike for GONZBD-22. It profiles memory across buffer budgets, pipeline
depths and connection counts, proposes a strategy for the M4 adaptive tuner
(GONZBD-77) and proposes defaults. Spec reference: section 6 (adaptive
connection management), section 7 (pipeline), section 20 (open decisions:
default memory budget, connection tuning strategy, worker concurrency).

> **What these numbers are.** They come from `gonzbd bench` against a
> synthetic loopback NNTP server on the machine described in
> `docs/spikes/benchmarks.md` section 3 (Apple M5 Max, 18 cores, 48 GiB,
> macOS 26.7.2, Go 1.27.2), which was shared with other work while the sweep
> ran. They are not provider benchmarks and not speed claims. The tuner
> simulation in section 4 is a model, not a measurement.

## 1. Method

`internal/bench/sweep.sh` runs one fresh `gonzbd bench` process per
configuration, so peak RSS (a process-lifetime maximum) is exact for that
run: 512 MiB healthy release (10 files, 1400 articles of about 384 KB),
server in a child process, 120 runs:

- engine `MemoryBudget`: 32, 64, 128, 256, 512 MiB
- NNTP pipeline depth per connection: 1, 2, 4, 8
- connection ceiling: 4, 20, 50
- server latency: 0 and 20 ms

"Slots" below is connections x depth, the number of requests the engine keeps
outstanding (`dl.Server.Slots`); one worker goroutine exists per slot. The
raw rows, including Go heap in use, Go sys, mallocs and allocated MiB, are in
`docs/spikes/data/memory-sweep.tsv`. Reproduce with
`go build -o bin/gonzbd ./cmd/gonzbd && internal/bench/sweep.sh bin/gonzbd`.

Reference points on the same machine: an idle process that downloads a 1 MiB
release peaks at 32 MiB RSS (15 MiB Go heap in use).

## 2. Results

Peak RSS in MiB by budget, decoded throughput (median of the five budgets) and
CPU seconds per 512 MiB (median). Latency 0 ms:

| conns | depth | slots | peak RSS at budget 32 / 64 / 128 / 256 / 512 MiB | Go heap in use (256 MiB) | decoded MB/s | CPU s |
| ----: | ----: | ----: | ------------------------------------------------ | -----------------------: | -----------: | ----: |
|     4 |     1 |     4 | 63 / 63 / 58 / 65 / 53                           |                       47 |         2063 |  0.39 |
|     4 |     2 |     8 | 58 / 58 / 69 / 68 / 60                           |                       51 |         2185 |  0.40 |
|     4 |     4 |    16 | 80 / 77 / 77 / 75 / 79                           |                       57 |         2025 |  0.40 |
|     4 |     8 |    32 | 94 / 79 / 95 / 79 / 81                           |                       60 |         2145 |  0.40 |
|    20 |     1 |    20 | 75 / 75 / 77 / 76 / 76                           |                       46 |         2190 |  0.44 |
|    20 |     2 |    40 | 108 / 104 / 90 / 95 / 97                         |                       62 |         2137 |  0.43 |
|    20 |     4 |    80 | 132 / 120 / 126 / 141 / 129                      |                      126 |         2235 |  0.45 |
|    20 |     8 |   160 | 176 / 201 / 205 / 191 / 191                      |                      148 |         2274 |  0.52 |
|    50 |     1 |    50 | 104 / 105 / 100 / 110 / 106                      |                       60 |         2323 |  0.43 |
|    50 |     2 |   100 | 144 / 149 / 147 / 170 / 149                      |                      131 |         2137 |  0.48 |
|    50 |     4 |   200 | 223 / 278 / 220 / 230 / 244                      |                      217 |         2024 |  0.57 |
|    50 |     8 |   400 | 397 / 419 / 344 / 448 / 391                      |                      400 |         1881 |  0.75 |

Latency 20 ms:

| conns | depth | slots | peak RSS at budget 32 / 64 / 128 / 256 / 512 MiB | Go heap in use (256 MiB) | decoded MB/s | CPU s |
| ----: | ----: | ----: | ------------------------------------------------ | -----------------------: | -----------: | ----: |
|     4 |     1 |     4 | 55 / 56 / 55 / 55 / 56                           |                       38 |           71 |  0.59 |
|     4 |     2 |     8 | 60 / 60 / 58 / 60 / 61                           |                       42 |          137 |  0.56 |
|     4 |     4 |    16 | 69 / 68 / 67 / 67 / 66                           |                       50 |          258 |  0.52 |
|     4 |     8 |    32 | 83 / 84 / 79 / 81 / 86                           |                       64 |          468 |  0.49 |
|    20 |     1 |    20 | 76 / 76 / 76 / 77 / 75                           |                       59 |          306 |  0.54 |
|    20 |     2 |    40 | 88 / 88 / 90 / 93 / 92                           |                       73 |          537 |  0.52 |
|    20 |     4 |    80 | 144 / 128 / 122 / 128 / 120                      |                       76 |          933 |  0.52 |
|    20 |     8 |   160 | 181 / 180 / 179 / 184 / 185                      |                      166 |         1341 |  0.54 |
|    50 |     1 |    50 | 104 / 103 / 100 / 101 / 105                      |                       83 |          658 |  0.52 |
|    50 |     2 |   100 | 171 / 149 / 153 / 151 / 156                      |                       97 |         1041 |  0.54 |
|    50 |     4 |   200 | 215 / 258 / 267 / 226 / 221                      |                      207 |         1372 |  0.59 |
|    50 |     8 |   400 | 338 / 325 / 349 / 344 / 359                      |                      311 |         1650 |  0.70 |

Single run per cell, so differences of 10-15% in throughput or RSS between
neighbouring cells are noise.

### What the data says

1. **The memory budget does not bound RSS.** Within every row, RSS does not
   trend with the budget (32 MiB gives the same RSS as 512 MiB). It follows
   slots. A least-squares fit over all 120 runs gives
   **peak RSS ~ 62 MiB + 0.80 MiB x slots**; every run is below
   64 MiB + 1.2 MiB x slots. The 400-slot rows use 340-450 MiB under a
   32 MiB budget.
2. **Likely cause (not profiled).** Each worker keeps a reusable raw network
   buffer (`raw` in `jobRun.worker`) that grows to one article (about
   0.4 MiB) and is retained while the worker waits for budget, plus one
   buffer-pool decode buffer (512 KB initial capacity) per article in flight.
   The budget (`engine.mem`) is acquired per segment before the fetch and
   released after the write, so it limits how many articles are in flight but
   not the buffers the workers keep. 400 slots x 0.4 MiB is 160 MiB for raw
   buffers alone, which matches the size of the gap. A heap profile is the
   check that would confirm it; it was not taken.
3. **The budget does change throughput when it is smaller than the data in
   flight.** A segment is charged its declared size (about 0.4 MiB), so slots
   beyond budget / 0.4 MiB wait. At 20 ms: 50 conns x depth 4 (200 slots, 79
   MiB) gives 924 MB/s at 32 MiB and 1357-1512 MB/s at 64-512 MiB; 20 x 8 (160
   slots, 63 MiB) gives 967 at 32 MiB and 1307-1376 at 64 MiB and above; 50 x 8
   gives 925 / 1205 / 1755 / 1703 / 1650 across the five budgets. Below the
   threshold the budget costs throughput and saves no memory (point 1).
4. **Depth is the cheap way to fight latency.** At 20 ms with 4 connections,
   depth 1 to 8 takes 71 to 468 MB/s (6.6x) for +28 MiB RSS; going from 4 to 20
   connections at depth 1 takes 71 to 306 MB/s (4.3x) for +21 MiB. Per slot the
   memory cost is the same, but depth does not consume the provider's
   connection allowance. At 0 ms depth is irrelevant to throughput (about
   2.0-2.3 GB/s in every cell) and only costs memory and CPU.
5. **CPU grows with slots, not with latency.** 0.39-0.45 s per 512 MiB up to
   80 slots, 0.52 at 160, 0.75 at 400 (goroutine scheduling and GC over a
   larger heap). Latency 20 ms adds 0.1-0.2 s at few connections (more
   syscalls per byte: smaller reads while waiting).
6. **Throughput at 0 ms is flat at about 2.0-2.4 GB/s from 4 connections up**,
   limited by the loopback and the synthetic server rather than by gonzbd (the
   server child process used 0.18-0.26 s CPU, comparable to the client). More
   connections than that are pure cost on this setup.

## 3. Measured connection curve

To see what the tuner has to find, `-connbps 4000000 -servercap 40 -latency
20ms` models a provider that caps each connection (~4 MB/s) and the account
at 40 connections; 256 MiB healthy release, depth 1.

| connection ceiling | decoded MB/s | wall s | CPU s | result                                                                       |
| -----------------: | -----------: | -----: | ----: | ---------------------------------------------------------------------------- |
|                  5 |           16 |   17.1 |  0.53 | completed                                                                    |
|                 10 |           31 |    8.6 |  0.43 | completed                                                                    |
|                 20 |           60 |    4.5 |  0.40 | completed                                                                    |
|                 30 |           88 |    3.0 |  0.39 | completed                                                                    |
|                 40 |          113 |    2.4 |  0.36 | completed                                                                    |
|                 50 |          n/a |    n/a |   n/a | **failed**: "10 of 700 articles could not be fetched (errors after retries)" |

Goodput is linear in connections (about 2.8-3.2 MB/s per connection) until
the provider's cap, with no plateau before it because the synthetic link is
unlimited, and a ceiling above the cap does not merely waste connections: the
rejected connections (`502`) turn into failed articles and the job fails. Any
tuner, and the pool beneath it, must therefore treat a connection-limit reply
as a capacity signal. This is an engine/pool change outside this spike.

## 4. Tuning strategy for GONZBD-77

Constraints from the spec (section 6): configured counts are ceilings, not
targets; increase in measured steps while useful throughput improves; reduce
when more connections give no sustained benefit or cost resources; use
sampling windows and hysteresis; exclude periods with insufficient queued
work; keep providers' decisions independent; respect roles, account limits,
quotas, bandwidth limits and memory; allow manual overrides and show
decisions.

### Signals (per server entry, per window)

- **Goodput**: decoded bytes per second credited to the server, averaged over
  the window (not an EWMA: the window boundary is what makes before/after
  comparisons clean).
- **Error rate**: (failed attempts + connection rejections) / requests. Missing
  articles (430) are not errors for tuning: they are a property of the server's
  retention, not of its load.
- **Article round-trip latency** (p50), used to choose between more depth and
  more connections, never to accept a change by itself.
- **Work availability**: a window is discarded unless the queue held at least
  2 x slots articles for the whole window, no global pause was active, no
  bandwidth limit was throttling (`engine.limiter` waiting), no quota was
  reached and the write queue was not the bottleneck.

### Decision rule (what the simulation runs)

| Parameter                   | Proposed                                                                                                                                                              | Why                                                                                                     |
| --------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------- |
| Start                       | 4 connections                                                                                                                                                         | Cheap to ramp, below any account cap                                                                    |
| Ramp                        | Slow start: double while goodput gains at least the hysteresis                                                                                                        | Reaches the optimum in seconds, like TCP slow start; the measured curve is linear below the cap         |
| Latency-bound start         | After 1 s, if replies wait at least as long as they take to arrive, jump to the count that keeps every connection receiving (clamped), then judge it like a ramp step | Goodput grows with connections when they mostly wait (Little's law); undone if the gain does not follow |
| Probe step                  | +10% of connections, minimum 1, maximum 4                                                                                                                             | At the knee a +1 step is below the noise; larger steps overshoot the cap and cause rejections           |
| Settle                      | 2 s ignored after any change                                                                                                                                          | New connections need to dial, authenticate and fill their pipeline                                      |
| Sampling window             | 5 s                                                                                                                                                                   | 2 s makes twice as many changes for no goodput gain; 20 s reacts too slowly (82% vs 86% of optimum)     |
| Hysteresis                  | keep a probe only if goodput rises by at least 5%                                                                                                                     | Half the 10% gain a healthy step delivers; 0-2% lets noise drive changes                                |
| Hold after a rejected probe | 6 windows (30 s), then probe again                                                                                                                                    | 2 windows thrash (102 changes), 12 hold too long after a real change                                    |
| Error backoff               | window error rate above 2% -> connections x 0.75, hold, remember the level                                                                                            | Immediate: errors cost articles, not just speed                                                         |
| Provider cap discovery      | a connection-limit reply sets the ceiling hint to the number of connections currently established, for 10 minutes                                                     | The measured failure mode of section 3                                                                  |
| Relearn                     | while holding, goodput 20% below the held level restarts probing                                                                                                      | The environment changed (link or cap)                                                                   |
| Ceilings                    | configured per-server connections; account allowance shared by entries of one account; total slots <= MemoryBudget / 1 MiB; floor 2 connections per enabled server    | Memory ceiling from section 2                                                                           |

Depth is a second knob with the same ceilings. Rule: when article round-trip
latency exceeds about 10 ms and per-connection goodput is below what the
bandwidth-delay product allows, raise depth (up to 4) before adding
connections; leave depth at the default when latency is low (depth costs memory
and gains nothing at 0 ms). If a server turns out not to pipeline, the pool's
existing fallback to depth 1 applies and the tuner stops raising depth for
that server.

### Coordination and visibility

- Tune one account group at a time, at least two windows apart, so a change in
  one provider's goodput is not confused with another's. Entries that share an
  account allowance are tuned as one group.
- A manual per-server override pins connections and depth; the tuner then only
  reports.
- Every change is recorded with its reason ("probe +3: goodput +9%",
  "backoff: 4% errors", "provider cap 30") as an aggregated event; no
  per-article events.

### Simulation (model, not measurement)

`internal/bench/tunesim.go` models a provider as per-connection speed, link
capacity and a hidden connection cap, runs a strategy for 900 s per seed over
30 seeds, and reports the share of the optimal goodput achieved, seconds to
first reach 90% of optimum, connection-count changes per run, connections
above the optimum, and seconds with more than 1% errors. Environment: 3 MB/s
per connection, 120 MB/s link, provider cap 30, 8% per-second noise; at 300 s
the link drops to 45 MB/s, at 600 s it returns and the provider cap drops to 16. The optimum is min(cap x 3, link). Run `go test ./internal/bench -run
TestTunerStrategies -v` for the table below; it also asserts the proposed
strategy stays above 85% of optimum, makes at most 120 changes, beats a
static ceiling and reduces error time compared with no backoff.

| Strategy                 | % of optimum |           s to 90% | changes | excess conns | error s | MB/s |
| ------------------------ | -----------: | -----------------: | ------: | -----------: | ------: | ---: |
| **proposed**             |         86.2 |                 21 |    59.0 |          3.7 |      63 | 52.6 |
| static at ceiling (50)   |         76.3 |                 17 |       0 |         29.7 |     900 | 46.5 |
| static 20                |         81.0 |                300 |       0 |          3.0 |     300 | 49.4 |
| no slow start, +1 probes |         67.0 | never (before 300) |    62.9 |          1.1 |    16.5 | 40.8 |
| step +1                  |         87.7 |                 21 |    56.5 |          4.0 |    31.6 | 53.5 |
| step 25%                 |         89.0 |                 21 |    52.7 |          4.2 |   126.2 | 54.3 |
| window 2 s               |         87.3 |                 12 |   118.5 |          3.7 |      59 | 53.2 |
| window 10 s              |         84.9 |                 36 |    32.4 |          3.6 |    64.1 | 51.8 |
| window 20 s              |         82.5 |                 66 |    17.1 |          3.3 |      78 | 50.3 |
| hysteresis 0%            |         86.5 |                 21 |    73.2 |          3.8 |    98.4 | 52.8 |
| hysteresis 2%            |         86.3 |                 21 |    63.2 |          3.7 |    80.7 | 52.6 |
| hysteresis 10%           |         86.3 |                 21 |    53.0 |          3.5 |    35.4 | 52.6 |
| hold 2 windows           |         88.0 |                 21 |   102.1 |          3.9 |    93.6 | 53.7 |
| hold 12 windows          |         85.5 |                 21 |    36.2 |          3.5 |    42.1 | 52.1 |
| no error backoff         |         87.0 |                 21 |    50.3 |         13.8 |     879 | 53.1 |

How to read it honestly: the variants within a few points of each other
(steps, hysteresis, hold) are not separated by the model; the differences
that are large are the ones the proposal rests on: slow start (21 s against
never converging), any adaptation against a static ceiling above the cap (86%
against 76%, 3.7 against 29.7 excess connections, 63 s against 900 s of
errors), and the error backoff (63 s against 879 s of errors). Step +1 and
step 25% score slightly better on goodput but 25% steps cost twice the error
time and +1 steps take longer when the optimum is far; the proposal takes the
10%-with-bounds middle. The model has no memory cost, no provider-side
throttling and no correlated noise, so the proposed numbers are starting
values for GONZBD-77 to confirm against the synthetic profiles of
`docs/spikes/benchmarks.md` (per-connection cap, connection cap, latency) and
later real providers, not tuned results.

## 5. Proposed defaults

| Setting                                              | Current engine default | Proposed default                                                      | Evidence                                                                                                                                                                                                                               |
| ---------------------------------------------------- | ---------------------- | --------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `MemoryBudget`                                       | 256 MiB                | 256 MiB, and the tuner's total-slot ceiling is `MemoryBudget / 1 MiB` | Section 2: RSS is about 62 MiB + 0.8 MiB per slot, so a 256 MiB budget with 256 slots lands at about 270 MiB; below 0.4 MiB per slot the budget throttles throughput without saving memory                                             |
| NNTP pipeline depth (`servers.Server.PipelineDepth`) | per-server, 1 if unset | 2 for new servers; tuner range 1-8, raised only when latency-bound    | Section 2 point 4: 20 conns x depth 2 at 20 ms is 537 MB/s for 93 MiB; depth 1 caps 20 connections at about 300 MB/s at 20 ms (measured) and about 96 MB/s at 80 ms (computed as slots x article size / latency), below a gigabit link |
| Connections per server                               | user-set ceiling       | unchanged; tuner starts at 4 and treats the value as a ceiling        | Section 3                                                                                                                                                                                                                              |
| `MaxActiveJobs`                                      | 1                      | 1                                                                     | Slots are engine-wide per server (`slotSem`), so extra jobs add no throughput on one provider; not measured with more than one job (the harness submits one), revisit with GONZBD-97                                                   |
| `CheckpointInterval`                                 | 5 s                    | 5 s                                                                   | No measurable cost from 100 ms to 30 s (benchmarks.md finding 4)                                                                                                                                                                       |
| `CheckpointBatch`                                    | 2000 segments          | 2000                                                                  | About 780 MB of 0.4 MB segments, so the interval governs on large jobs; the batch is only a bound                                                                                                                                      |
| `MaxAttempts` / `Backoff`                            | 3 / 500 ms             | unchanged                                                             | Not part of this spike                                                                                                                                                                                                                 |

Follow-ups this spike implies (outside the owned files, to be ticketed):

1. Charge worker raw buffers to the memory budget (or size them from it) so
   `MemoryBudget` bounds RSS as documented; until then the rule is the slot
   ceiling above.
2. Make the pool/engine treat a connection-limit reply (`502`) as a capacity
   signal instead of a failed article.
3. Review the checkpoint fsync policy for releases with many files
   (benchmarks.md finding 3); fsync only files written since the last
   checkpoint.
4. Take a heap profile at 400 slots to confirm point 2 of section 2.

## ADR draft: Memory budget, pipeline depth and connection-tuning strategy

### Context

Spec section 20 leaves the default memory budget, connection tuning strategy
and worker concurrency open. A sweep of 120 runs on the benchmark machine
(synthetic loopback server, Apple M5 Max, macOS 26.7.2, Go 1.27.2) varied
memory budget (32-512 MiB), pipeline depth (1-8), connections (4-50) and
latency (0, 20 ms). Peak RSS followed connections x depth (about 62 MiB +
0.8 MiB per slot) and did not follow the budget, because the worker buffers
are outside it; the budget only lowered throughput once it fell below about
0.4 MiB per slot. Depth raised throughput at 20 ms from 71 to 468 MB/s at 4
connections and was irrelevant at 0 ms. A provider connection cap exceeded by
the configured ceiling failed the job in a measured run. A tuner simulation
(a model, not a measurement) showed that slow start, error backoff and any
adaptation against a static ceiling above the provider cap are the decisive
choices, while step size, hysteresis and hold time within the explored ranges
matter little.

### Decision

Keep `MemoryBudget` at 256 MiB and make it the total-slot ceiling for tuning
(`MemoryBudget / 1 MiB` slots, where slots = connections x depth) until the
engine charges its worker buffers to the budget; document working RSS as about
62 MiB + 0.8 MiB per slot. Default pipeline depth is 2 per server, tuner range
1-8, raised only when latency-bound and only after the memory ceiling allows;
`MaxActiveJobs` stays 1, `CheckpointInterval` 5 s and `CheckpointBatch` 2000.
The adaptive tuner (GONZBD-77) treats configured connections as ceilings and
starts at 4. It measures goodput over 5 s windows (after a 2 s settle), keeps a
probe step of +10% (minimum 1, maximum 4) only if goodput rises by at least 5%,
slow-starts by doubling while that holds, holds 6 windows after a rejected
probe, backs off to 0.75x on a window error rate above 2%, sets a ceiling hint
from any connection-limit reply, relearns when held goodput falls 20%, discards
windows without enough queued work or while throttled, tunes one account group
at a time, honours per-server manual overrides and records every decision as
an aggregated event. These are starting values to be validated against the
synthetic profiles and real providers, not tuned results.

### Consequences

- Operators get a usable memory rule today (slots determine RSS) even though
  the configured budget does not yet bound it; the follow-up to charge worker
  buffers to the budget is required before the budget can be described as a
  memory limit.
- Depth 2 raises memory by about 0.8 MiB per connection over depth 1 in return
  for roughly doubling throughput on connections with 20 ms or more of
  latency; at near-zero latency it is a small cost with no gain, and servers
  that do not pipeline fall back to depth 1.
- The tuner design depends on the pool and engine reporting connection-limit
  replies as a distinct signal; without that, a ceiling above the provider's
  cap fails jobs rather than being learned from.
- The simulated results cannot be cited as performance; they justify the
  structure of the strategy only. Defaults must be re-validated when real
  providers and the M4 comparative benchmarks exist.
- MaxActiveJobs and the checkpoint settings are unchanged for lack of
  evidence against them, not because they were shown optimal; multi-job and
  many-small-file behaviour remain open (the latter is fsync-bound on macOS).
